"""Tests for covert operations, sabotage, alliance subversion, discovery, and blow-back."""

from __future__ import annotations

import io
import random
from contextlib import redirect_stdout
from pathlib import Path

from kalyria.cli import KalyriaCLI
from kalyria.espionage import COVERT_OPS, estimate_covert_odds, run_covert_operation
from kalyria.simulation import diplomacy_action, simulate_year
from kalyria.world_data import create_new_world


class _FixedRandom(random.Random):
    """Deterministic RNG returning preset rolls for random() calls."""

    def __init__(self, rolls: list[float]) -> None:
        super().__init__(1)
        self._rolls = list(rolls)

    def random(self) -> float:
        return self._rolls.pop(0) if self._rolls else 0.5


def test_wartime_makes_sabotage_harder_and_riskier() -> None:
    world = create_new_world("thalassos", seed=11)
    peace_odds = estimate_covert_odds(world, "thalassos", "qart_melqart", "sabotage_fleet")

    world.wars.append(world.pair_key("thalassos", "qart_melqart"))
    war_odds = estimate_covert_odds(world, "thalassos", "qart_melqart", "sabotage_fleet")

    assert war_odds["success_chance"] < peace_odds["success_chance"] - 0.10
    assert war_odds["detect_on_success"] > peace_odds["detect_on_success"]


def test_sabotage_forts_fleet_barracks_infra_and_unrest() -> None:
    world = create_new_world("thalassos", seed=12)
    p = world.nations["thalassos"]
    t = world.nations["qart_melqart"]
    p.treasury = 1000.0

    # 1. Sabotage Fortifications (clean success: roll 0.01 < success, roll 0.99 >= detect)
    forts_before = t.fortifications
    ok, msg = run_covert_operation(world, "qart_melqart", "sabotage_forts", _FixedRandom([0.01, 0.99]))
    assert ok and "undetected" in msg.lower()
    assert t.fortifications < forts_before - 9.0

    # 1/target/year limit blocks immediate second operation
    ok_dup, msg_dup = run_covert_operation(world, "qart_melqart", "sabotage_fleet", _FixedRandom([0.01, 0.99]))
    assert not ok_dup and "already" in msg_dup.lower()

    # Clear turn limit to test the remaining operations cleanly
    world.turn_actions_used.clear()
    fleet_before = t.fleet
    ok, _ = run_covert_operation(world, "qart_melqart", "sabotage_fleet", _FixedRandom([0.01, 0.99]))
    assert ok and t.fleet < fleet_before

    world.turn_actions_used.clear()
    train_before, troops_before, grain_before = t.army_training, t.standing_troops, t.grain_stores
    ok, _ = run_covert_operation(world, "qart_melqart", "sabotage_barracks", _FixedRandom([0.01, 0.99]))
    assert ok
    assert t.army_training < train_before
    assert t.standing_troops < troops_before
    assert t.grain_stores < grain_before

    world.turn_actions_used.clear()
    cap_before, waste_before = t.greer.capital, t.greer.waste
    ok, _ = run_covert_operation(world, "qart_melqart", "sabotage_infra", _FixedRandom([0.01, 0.99]))
    assert ok
    assert t.greer.capital < cap_before and t.greer.waste > waste_before

    world.turn_actions_used.clear()
    stab_before, slave_before = t.stability, t.slave_unrest
    ok, _ = run_covert_operation(world, "qart_melqart", "foment_unrest", _FixedRandom([0.01, 0.99]))
    assert ok
    assert t.stability < stab_before and t.slave_unrest > slave_before


def test_discovery_and_blowback_at_peace() -> None:
    world = create_new_world("thalassos", seed=13)
    p = world.nations["thalassos"]
    t = world.nations["orestia"]  # Starts with Trade Pact and +15 relations
    p.treasury = 500.0
    t_treasury_before = t.treasury
    p_stab_before = p.stability
    rel_before = world.relations["thalassos"]["orestia"]

    # Botched & exposed failure (roll 0.99 >= success, roll 0.01 < detect_on_fail)
    ok, msg = run_covert_operation(world, "orestia", "sabotage_infra", _FixedRandom([0.99, 0.01]))
    assert not ok
    assert "EXPOSED!" in msg and "BLOW-BACK" in msg
    assert world.relations["thalassos"]["orestia"] <= rel_before - 30
    assert not world.has_trade_pact("thalassos", "orestia"), "Exposed peacetime sabotage should cancel trade pact"
    assert t.treasury > t_treasury_before, "Target should seize part of the bribe coin"
    assert p.stability < p_stab_before, "Domestic scandal should lower player stability"


def test_undermine_alliance_prevents_ally_from_joining_defensive_war() -> None:
    world = create_new_world("thalassos", seed=14)
    p = world.nations["thalassos"]
    p.treasury = 500.0

    # Establish strong alliance between Orestia and Veldria (+45 mutual relations)
    world.alliances.append(world.pair_key("orestia", "veldria"))
    world.relations["orestia"]["veldria"] = 45
    world.relations["veldria"]["orestia"] = 45

    # Cleanly undermine the Orestia-Veldria alliance
    ok, msg = run_covert_operation(
        world,
        "orestia",
        "undermine_alliance",
        _FixedRandom([0.01, 0.99]),
        third_party_id="veldria",
    )
    assert ok
    assert "ALLIANCE" in msg
    assert world.relations["orestia"]["veldria"] < 45
    assert world.alliance_strain("orestia", "veldria") == 3

    # Even if alliance survived on paper, invading Orestia now causes Veldria to refuse the call to arms!
    ok_war, war_msg = diplomacy_action(world, "orestia", "declare_war", random.Random(1))
    assert ok_war
    assert not world.at_war("thalassos", "veldria"), "Undermined ally must NOT join the defensive war!"
    assert not world.is_allied("orestia", "veldria")
    if "ALLIANCE UNDERMINED" in war_msg:
        assert "refused" in war_msg.lower()

    # Verify alliance strain ticks down across years
    world.set_alliance_strain("qart_melqart", "solyma", 2)
    simulate_year(world)
    assert world.alliance_strain("qart_melqart", "solyma") == 1


def test_cli_covert_operations_menu_flow(tmp_path: Path, monkeypatch) -> None:
    # Start Thalassos (1), Native Athenian (Enter), Diplomacy (4), pick Qart-Melqart (4),
    # Covert Ops (7), Sabotage Forts (1), Back (0), Quit (q), No save (n)
    inputs = iter(["1", "1", "", "4", "4", "7", "1", "0", "q", "n"])

    def fake_input(prompt: str = "") -> str:
        if "Press Enter" in prompt:
            return ""
        return next(inputs, "q")

    monkeypatch.setattr("builtins.input", fake_input)
    buf = io.StringIO()
    cli = KalyriaCLI(use_color=False, save_dir=tmp_path / "saves", map_dir=tmp_path / "maps")
    with redirect_stdout(buf):
        cli.run(seed=42)

    out = buf.getvalue()
    assert "COVERT OPERATIONS & SABOTAGE" in out
    assert COVERT_OPS["sabotage_forts"]["name"] in out
    assert COVERT_OPS["undermine_alliance"]["name"] in out
    assert "Active modifiers:" in out
