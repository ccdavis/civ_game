"""Integration tests: multi-decade world simulation, save/load, maps, and scripted CLI run."""

from __future__ import annotations

import io
import math
from contextlib import redirect_stdout
from pathlib import Path

from kalyria.cli import KalyriaCLI
from kalyria.map_view import generate_svg_map, render_ascii_map
from kalyria.simulation import load_world, save_world, simulate_year
from kalyria.world_data import create_new_world


def test_thirty_year_world_simulation_runs_cleanly() -> None:
    world = create_new_world("orestia", chosen_doctrine_id="roman", seed=2026, max_years=40)
    total_events = 0
    for _ in range(30):
        if world.game_over:
            break
        summary = simulate_year(world)
        total_events += len(summary.player_notes) + len(summary.world_news) + len(summary.battle_notes)
        for n in world.nations.values():
            assert not math.isnan(n.treasury)
            assert not math.isnan(n.greer.capital)
            assert n.treasury >= 0.0
            assert n.grain_stores >= 0.0

    assert world.year == 31
    assert total_events > 10, "A living 30-year simulation should produce rich world events and developments"


def test_save_and_load_roundtrip(tmp_path: Path) -> None:
    world = create_new_world("thalassos", chosen_doctrine_id="carthaginian", seed=314)
    simulate_year(world)
    save_file = tmp_path / "test_save.json"
    save_world(world, save_file)
    loaded = load_world(save_file)

    assert loaded.year == world.year
    assert loaded.player_id == "thalassos"
    assert loaded.nations["thalassos"].doctrine_id == "carthaginian"
    assert loaded.nations["thalassos"].greer.capital == world.nations["thalassos"].greer.capital


def test_ascii_and_svg_maps(tmp_path: Path) -> None:
    import xml.etree.ElementTree as ET
    from kalyria.models import Campaign

    world = create_new_world("veldria", seed=7)
    world.climate_phase = "Cool & Stormy"
    world.wars.append(world.pair_key("orestia", "kratos"))
    world.alliances.append(world.pair_key("veldria", "orestia"))
    world.campaigns.append(
        Campaign(
            id="C1",
            attacker_id="orestia",
            defender_id="kratos",
            objective="conquer_border",
            troops_committed=4000,
            fleet_committed=0,
            distance_years=1,
            terrain="pass",
            general_name="Marcus Valerios",
        )
    )

    ascii_out = render_ascii_map(world)
    assert "KALYRIA" in ascii_out
    assert "[YOU] Veldria" in ascii_out
    assert "Iron Pass" in ascii_out
    assert "Halyx" in ascii_out

    svg_path = generate_svg_map(tmp_path / "map.svg", world)
    svg_text = svg_path.read_text(encoding="utf-8")
    # Must parse as strictly valid XML (e.g. '&' in 'Cool & Stormy' properly escaped)
    root = ET.fromstring(svg_text)
    assert root.tag.endswith("svg")
    for expected in (
        "League of Thalassos",
        "Suffetate of Qart-Melqart",
        "Realm Border",
        "Iron Pass",
        "Halyx Delta",
        "Cool &amp; Stormy",
    ):
        assert expected in svg_text


def test_scripted_cli_session(tmp_path: Path, monkeypatch) -> None:
    # Simulate user picking: New Game (1), Nation 2 (Orestia), Native Doctrine (Enter),
    # View Map (5), End Year (0), Quit (q), Don't save (n)
    inputs = iter(["1", "2", "", "5", "0", "q", "n"])
    monkeypatch.setattr("builtins.input", lambda _prompt="": next(inputs))

    buf = io.StringIO()
    cli = KalyriaCLI(use_color=False, save_dir=tmp_path / "saves", map_dir=tmp_path / "maps")
    with redirect_stdout(buf):
        cli.run(seed=42)

    out = buf.getvalue()
    assert "KALYRIA: CHRONICLES OF THE LONG DESCENT" in out
    assert "YEAR 1" in out
    assert "CHRONICLE OF YEAR 1" in out
    assert (tmp_path / "maps" / "kalyria_map.svg").exists()


def test_cli_marching_out_year_one_keeps_player_domestic_policy(tmp_path: Path, monkeypatch) -> None:
    # Player picks Orestia (2), native doctrine, sets Domestic Tax=Low (1->1->1->0),
    # then Military -> Launch Campaign vs Kratos (3->5->2->1->3000->y->0),
    # then End Year (0), then battle tactics (4 = shield_wall, or q fallback), then quits cleanly
    inputs = iter([
        "1", "2", "",
        "1", "1", "1", "0",  # Domestic -> Tax -> Low -> Back
        "3", "5", "2", "1", "3000", "y", "0",  # Military -> Launch vs Kratos (2nd target) -> Raid -> 3000 -> March y -> Back
        "0",  # End Year 1
    ])

    def fake_input(prompt: str = "") -> str:
        if "Choose Round" in prompt:
            return "4"
        if "Save before quitting" in prompt:
            return "n"
        return next(inputs, "q")

    monkeypatch.setattr("builtins.input", fake_input)

    buf = io.StringIO()
    cli = KalyriaCLI(use_color=False, save_dir=tmp_path / "saves", map_dir=tmp_path / "maps")
    with redirect_stdout(buf):
        cli.run(seed=42)

    assert cli.world is not None
    # Deputy (Cautious Steward) would have overwritten tax_level to 'moderate' if it had wrongly run in Year 1!
    assert cli.world.nations["orestia"].policy.tax_level == "low"
    assert cli.world.year == 2


def test_cli_reload_save_switches_world_cleanly(tmp_path: Path, monkeypatch) -> None:
    saved = create_new_world("veldria", seed=77)
    saved.year = 9
    save_file = tmp_path / "saves" / "veldria_yr9.json"
    save_world(saved, save_file)

    # Start Orestia Yr1, then Council [7] Save/Load -> [2] Load -> [1] veldria_yr9.json -> Quit [q] -> [n]
    inputs = iter(["1", "2", "", "7", "2", "1", "q", "n"])
    monkeypatch.setattr("builtins.input", lambda _prompt="": next(inputs, "q"))

    buf = io.StringIO()
    cli = KalyriaCLI(use_color=False, save_dir=tmp_path / "saves", map_dir=tmp_path / "maps")
    with redirect_stdout(buf):
        cli.run(seed=42)

    out = buf.getvalue()
    assert cli.world is not None
    assert cli.world.player_id == "veldria"
    assert cli.world.year == 9
    assert "YEAR 9" in out


def test_cli_missing_load_file_handles_error_gracefully(tmp_path: Path) -> None:
    buf = io.StringIO()
    cli = KalyriaCLI(use_color=False, save_dir=tmp_path / "saves", map_dir=tmp_path / "maps")
    with redirect_stdout(buf):
        cli.run(load_path=str(tmp_path / "does_not_exist.json"))
    assert "Failed to load save" in buf.getvalue()


def test_wartime_diplomacy_relations_gifts_peace_factors_and_indemnity() -> None:
    import random
    from kalyria.simulation import diplomacy_action, evaluate_peace_willingness

    world = create_new_world("thalassos", seed=61)
    p = world.nations["thalassos"]
    v = world.nations["veldria"]
    # Start friendly (+28); declaring war must plunge relations deeply negative (<= -40)
    assert world.relations["thalassos"]["veldria"] == 28
    ok, _ = diplomacy_action(world, "veldria", "declare_war", random.Random(1))
    assert ok
    war_rel = world.relations["thalassos"]["veldria"]
    assert war_rel <= -40, f"War declaration must plunge relations to <= -40, got {war_rel}"

    # Wartime gifts give small gains (< 10) instead of huge peacetime jumps
    p.treasury = 500.0
    ok_g, msg_g = diplomacy_action(world, "veldria", "gift", random.Random(1))
    assert ok_g
    gain = world.relations["thalassos"]["veldria"] - war_rel
    assert 0 < gain <= 8, f"Wartime gifts should yield small gains, got +{gain}"
    assert "Wartime appeasement" in msg_g

    # Make Veldria much stronger -> white peace fails with clear explanation & required indemnity
    p.standing_troops = 500
    v.standing_troops = 8000
    info_bad = evaluate_peace_willingness(world, "thalassos", "veldria")
    assert info_bad["score"] < 0 and info_bad["required_indemnity"] >= 60.0
    ok_p, msg_p = diplomacy_action(world, "veldria", "peace", random.Random(1))
    assert not ok_p
    assert "stronger enemy army" in msg_p
    assert "War Indemnity" in msg_p

    # Relations genuinely improve peace willingness score
    world.relations["thalassos"]["veldria"] = 20
    world.relations["veldria"]["thalassos"] = 20
    info_better = evaluate_peace_willingness(world, "thalassos", "veldria")
    assert info_better["score"] > info_bad["score"]

    # Buying peace with War Indemnity succeeds when player has the coin
    p.treasury = 450.0
    ok_ind, msg_ind = diplomacy_action(world, "veldria", "peace_indemnity", random.Random(1))
    assert ok_ind, msg_ind
    assert not world.at_war("thalassos", "veldria")
    assert "PEACE BOUGHT WITH INDEMNITY" in msg_ind


def test_legacy_save_loads_and_simulates_cleanly() -> None:
    save_path = Path("saves/thalassos_yr12.json")
    if save_path.exists():
        world = load_world(save_path)
        assert world.player_id == "thalassos"
        assert world.year == 12
        summary = simulate_year(world)
        assert summary.year == 12
        assert world.year == 13


def test_defensive_alliances_and_peace_truces() -> None:
    import random
    from kalyria.simulation import diplomacy_action

    world = create_new_world("thalassos", seed=73)
    # Forge a genuine alliance between Orestia and Kratos (+40 relations) -> Orestia joins against Thalassos!
    world.alliances.append(world.pair_key("orestia", "kratos"))
    world.relations["orestia"]["kratos"] = 40
    world.relations["kratos"]["orestia"] = 40
    ok, msg = diplomacy_action(world, "kratos", "declare_war", random.Random(1))
    assert ok
    assert world.at_war("thalassos", "orestia"), "Defensive ally Orestia must join the war!"
    assert "ALLIANCE HONORED" in msg

    # Pay indemnity for peace with Kratos -> sets a 4-year truce preventing immediate re-declaration
    world.nations["thalassos"].treasury = 500.0
    ok_p, _ = diplomacy_action(world, "kratos", "peace_indemnity", random.Random(1))
    assert ok_p
    assert world.truce_years("thalassos", "kratos") == 4
    ok_w, msg_w = diplomacy_action(world, "kratos", "declare_war", random.Random(1))
    assert not ok_w and "Truce" in msg_w

    # Simulate 1 year -> truce ticks down to 3 and per-turn actions reset
    world.turn_actions_used.append("drill")
    simulate_year(world)
    assert world.truce_years("thalassos", "kratos") == 3
    assert world.turn_actions_used == []
