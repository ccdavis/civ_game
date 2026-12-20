"""Tests for doctrines, reforms, visiting battlefield (misses round 1), deputies, and generals."""

from __future__ import annotations

import random

from kalyria.economy import run_annual_economy
from kalyria.military import (
    BattleRoundReport,
    BattleSideState,
    build_battle_events,
    launch_player_campaign,
    resolve_battle,
    run_deputy_capital_turn,
)
from kalyria.simulation import simulate_year, start_military_reform
from kalyria.world_data import create_new_world


def test_visiting_battlefield_misses_round_one_then_commands_round_two() -> None:
    world = create_new_world("orestia", chosen_doctrine_id="roman", seed=42)
    # Launch campaign WITHOUT ruler initially -> ruler stays in capital
    ok, _ = launch_player_campaign(world, "kratos", "conquer_border", troops=5000, fleet=0, ruler_goes_with_army=False)
    assert ok
    assert world.nations["orestia"].ruler_location == "capital"

    events = build_battle_events(world)
    assert len(events) == 1
    _, ev = events[0]
    assert ev.is_player_involved
    assert not ev.player_already_present
    assert ev.complicated

    rounds_commanded_by_player: list[int] = []

    def chooser(me: BattleSideState, enemy: BattleSideState, terrain: str, rnd: int, prev: list[BattleRoundReport]) -> str:
        rounds_commanded_by_player.append(rnd)
        return "shield_wall"

    result = resolve_battle(world, ev, random.Random(42), player_visits=True, tactic_chooser=chooser)
    assert result.player_visited_late is True
    assert result.rounds_fought >= 2
    assert 1 not in rounds_commanded_by_player, "Visiting the battlefield must miss decision-making for Round 1!"
    assert 2 in rounds_commanded_by_player, "Player should take command starting in Round 2!"
    assert result.round_reports[0].commander_controlled_player is False
    assert result.round_reports[1].commander_controlled_player is True


def test_marching_with_army_commands_round_one_and_triggers_deputy_next_year() -> None:
    world = create_new_world("orestia", chosen_doctrine_id="roman", seed=88)
    # March personally on a distant campaign (Solyma is distance 2)
    ok, _ = launch_player_campaign(world, "solyma", "conquer_border", troops=5000, fleet=0, ruler_goes_with_army=True)
    assert ok
    player = world.nations["orestia"]
    assert player.ruler_location != "capital"

    events = build_battle_events(world)
    _, ev = events[0]
    assert ev.player_already_present is True

    rounds_commanded: list[int] = []

    def chooser(me: BattleSideState, enemy: BattleSideState, terrain: str, rnd: int, prev: list[BattleRoundReport]) -> str:
        rounds_commanded.append(rnd)
        return "phalanx_push"

    result = resolve_battle(world, ev, random.Random(88), player_visits=False, tactic_chooser=chooser)
    assert 1 in rounds_commanded, "Going with the army in the first place must give command from Round 1!"

    # Now verify simulate_year triggers Deputy choices when ruler is away!
    world2 = create_new_world("orestia", chosen_doctrine_id="roman", seed=99)
    launch_player_campaign(world2, "solyma", "besiege_capital", troops=5000, fleet=0, ruler_goes_with_army=True)
    # Year 1: ruler marched out and stays away -> simulate_year runs deputy report if away at start
    # Let's simulate Year 1 (with deputy_already_ran=True since player just left from capital in Year 1),
    # then Year 2 where ruler is still away -> deputy MUST govern!
    s1 = simulate_year(world2, deputy_already_ran=True)
    assert s1.year == 1
    assert world2.nations["orestia"].ruler_location != "capital"

    s2 = simulate_year(world2, deputy_already_ran=False)
    assert len(s2.deputy_report) >= 2
    assert "DISPATCH FROM ORESTIUM" in s2.deputy_report[0]


def test_general_handles_battle_when_player_stays_in_capital() -> None:
    world = create_new_world("thalassos", chosen_doctrine_id="athenian", seed=17)
    launch_player_campaign(world, "orestia", "raid", troops=3500, fleet=20, ruler_goes_with_army=False)
    _, ev = build_battle_events(world)[0]

    called = False

    def chooser(*args) -> str:
        nonlocal called
        called = True
        return "phalanx_push"

    result = resolve_battle(world, ev, random.Random(17), player_visits=False, tactic_chooser=chooser)
    assert not called, "General should make all decisions when player neither marches nor visits!"
    assert result.rounds_fought >= 1


def test_military_doctrine_reform_is_slow_and_expensive() -> None:
    world = create_new_world("veldria", chosen_doctrine_id="frontier", seed=23)
    p = world.nations["veldria"]
    p.treasury = 500.0
    ok, msg = start_military_reform(p, "roman")
    assert ok, msg
    assert p.reform_target_id == "roman"
    assert p.reform_years_left == 6
    assert p.treasury < 500.0

    rng = random.Random(23)
    for _ in range(5):
        run_annual_economy(p, world, rng)
    assert p.doctrine_id == "frontier", "Reform should not finish early"

    notes = run_annual_economy(p, world, rng)
    assert p.doctrine_id == "roman", "Reform should complete after full duration"
    assert any("MILITARY REFORM COMPLETE" in line for line in notes)


def test_deputy_personalities_apply_distinct_policies() -> None:
    world = create_new_world("orestia", seed=5)
    n = world.nations["orestia"]
    n.deputy.personality = "Ambitious Oligarch"
    report = run_deputy_capital_turn(n, world, random.Random(5))
    assert n.policy.land_policy == "favor_estates"
    assert any("estates" in line.lower() for line in report)


def test_cannot_march_with_two_armies_and_cannot_visit_while_away() -> None:
    world = create_new_world("orestia", chosen_doctrine_id="roman", seed=41)
    p = world.nations["orestia"]
    p.standing_troops = 8000
    ok1, _ = launch_player_campaign(world, "kratos", "raid", troops=3500, fleet=0, ruler_goes_with_army=True)
    assert ok1
    ok2, msg2 = launch_player_campaign(world, "ardasha", "raid", troops=3500, fleet=0, ruler_goes_with_army=True)
    assert not ok2
    assert "already committed" in msg2.lower()

    # Enemy launches a simultaneous offensive against Orestia while ruler is away
    from kalyria.models import Campaign

    world.wars.append(world.pair_key("orestia", "ardasha"))
    world.campaigns.append(
        Campaign(
            id="C99",
            attacker_id="ardasha",
            defender_id="orestia",
            objective="raid",
            troops_committed=4000,
            fleet_committed=0,
            distance_years=1,
            terrain="plain",
            general_name="Artaphernes",
        )
    )
    visit_asked = False

    def visit_prompt(_ev, _camp) -> bool:
        nonlocal visit_asked
        visit_asked = True
        return True

    simulate_year(world, visit_prompt_fn=visit_prompt, deputy_already_ran=True)
    assert not visit_asked, "Ruler already away on campaign should not be offered to visit from the capital!"


def test_warhawk_deputy_respects_manpower_ceiling() -> None:
    world = create_new_world("kratos", seed=19)
    n = world.nations["kratos"]
    from kalyria.world_data import DOCTRINES

    cap = n.max_levy_pool(DOCTRINES[n.doctrine_id])
    n.standing_troops = cap
    n.treasury = 500.0
    n.deputy.personality = "Warhawk"
    run_deputy_capital_turn(n, world, random.Random(19))
    assert n.standing_troops <= cap


def test_no_phantom_troops_when_standing_army_is_low_or_zero() -> None:
    from kalyria.models import Campaign

    world = create_new_world("thalassos", chosen_doctrine_id="athenian", seed=51)
    player = world.nations["thalassos"]
    player.standing_troops = 400
    world.wars.append(world.pair_key("thalassos", "veldria"))
    world.campaigns.append(
        Campaign(
            id="C50",
            attacker_id="veldria",
            defender_id="thalassos",
            objective="raid",
            troops_committed=3000,
            fleet_committed=0,
            distance_years=1,
            terrain="hills",
            general_name="Brenn",
        )
    )
    _, ev = build_battle_events(world)[0]
    assert ev.defender_troops <= 400, f"Defender must not get phantom 1000 troops, got {ev.defender_troops}"

    res = resolve_battle(world, ev, random.Random(51))
    assert res.defender_losses <= 400

    # Now test 0 standing troops: attacker advances unopposed with 0 phantom defenders
    player.standing_troops = 0
    _, ev0 = build_battle_events(world)[0]
    assert ev0.defender_troops == 0
    assert not ev0.complicated
    res0 = resolve_battle(world, ev0, random.Random(51))
    assert res0.winner_side == "attacker"
    assert res0.defender_losses == 0
    assert "no standing troops" in res0.round_reports[0].narrative.lower()


def test_fortifications_ships_and_training_factor_into_battles() -> None:
    from kalyria.models import Campaign

    def run_border_avg_defender_wins(fort_level: float, train_level: float, def_fleet: int, terrain: str = "hills") -> tuple[int, str, str]:
        wins = 0
        last_naval = ""
        last_mod = ""
        for s in range(30):
            w = create_new_world("orestia", chosen_doctrine_id="roman", seed=100 + s)
            atk = w.nations["kratos"]
            dfn = w.nations["orestia"]
            atk.standing_troops = 5000
            dfn.standing_troops = 5000
            atk.army_training = 70.0
            dfn.army_training = train_level
            dfn.fortifications = fort_level
            atk.fleet = 10 if terrain == "coastal" else 0
            dfn.fleet = def_fleet
            w.wars.append(w.pair_key("kratos", "orestia"))
            w.campaigns.append(
                Campaign(
                    id="C1",
                    attacker_id="kratos",
                    defender_id="orestia",
                    objective="conquer_border",
                    troops_committed=4000,
                    fleet_committed=8 if terrain == "coastal" else 0,
                    distance_years=1,
                    terrain=terrain,
                    general_name=atk.general.name,
                )
            )
            _, ev = build_battle_events(w)[0]
            res = resolve_battle(w, ev, random.Random(200 + s))
            last_naval = res.naval_report
            last_mod = res.modifiers_summary
            if res.winner_side == "defender":
                wins += 1
        return wins, last_naval, last_mod

    low_fort_wins, _, mod_low = run_border_avg_defender_wins(fort_level=10.0, train_level=70.0, def_fleet=0)
    high_fort_wins, _, mod_high = run_border_avg_defender_wins(fort_level=95.0, train_level=70.0, def_fleet=0)
    assert high_fort_wins > low_fort_wins, "Border fortifications must help defender on non-siege battles too!"
    assert "Forts 95" in mod_high and "Training:" in mod_high

    low_train_wins, _, _ = run_border_avg_defender_wins(fort_level=50.0, train_level=45.0, def_fleet=0)
    high_train_wins, _, _ = run_border_avg_defender_wins(fort_level=50.0, train_level=95.0, def_fleet=0)
    assert high_train_wins > low_train_wins, "Higher army training must meaningfully improve battle results!"

    weak_fleet_wins, naval_weak, _ = run_border_avg_defender_wins(fort_level=50.0, train_level=70.0, def_fleet=4, terrain="coastal")
    strong_fleet_wins, naval_strong, _ = run_border_avg_defender_wins(fort_level=50.0, train_level=70.0, def_fleet=60, terrain="coastal")
    assert strong_fleet_wins > weak_fleet_wins, "Dominant defending fleet must help coastal defense!"
    assert "NAVAL CLASH:" in naval_strong and "sank transports" in naval_strong


def test_surprise_attack_announces_before_visit_prompt() -> None:
    from kalyria.models import Campaign

    world = create_new_world("thalassos", chosen_doctrine_id="athenian", seed=71)
    world.wars.append(world.pair_key("thalassos", "kratos"))
    world.campaigns.append(
        Campaign(
            id="C77",
            attacker_id="kratos",
            defender_id="thalassos",
            objective="raid",
            troops_committed=4000,
            fleet_committed=10,
            distance_years=2,
            terrain="coastal",
            general_name="Leonydas",
            surprise_attack=True,
        )
    )
    order: list[str] = []

    def announce(ev, camp) -> None:
        assert ev.is_surprise_attack is True
        order.append("announce")

    def visit(ev, camp) -> bool:
        order.append("visit")
        return False

    simulate_year(world, visit_prompt_fn=visit, battle_announce_fn=announce, deputy_already_ran=True)
    assert order == ["announce", "visit"]


def test_home_defense_does_not_double_count_deployed_troops_or_ships() -> None:
    from kalyria.models import Campaign

    world = create_new_world("thalassos", chosen_doctrine_id="athenian", seed=82)
    p = world.nations["thalassos"]
    p.standing_troops = 5000
    p.fleet = 50
    # Deploy 4,000 troops and 35 ships overseas against Kratos -> only 1,000 troops and 15 ships left at home!
    ok, _ = launch_player_campaign(world, "kratos", "raid", troops=4000, fleet=35, ruler_goes_with_army=False)
    assert ok

    # Kratos simultaneously raids Thalassos
    world.campaigns.append(
        Campaign(
            id="C90",
            attacker_id="kratos",
            defender_id="thalassos",
            objective="naval_raid",
            troops_committed=3000,
            fleet_committed=8,
            distance_years=2,
            terrain="coastal",
            general_name="Leonydas",
        )
    )
    events = dict((ev.campaign_id, ev) for _, ev in build_battle_events(world))
    home_ev = events["C90"]
    assert home_ev.defender_troops == 1000, f"Expected strictly 1000 home troops, got {home_ev.defender_troops}"
    assert home_ev.defender_fleet == 15, f"Expected strictly 15 home ships, got {home_ev.defender_fleet}"


def test_overwhelming_fleet_takes_minimal_losses_and_briefs_before_tactics() -> None:
    from kalyria.models import Campaign

    world = create_new_world("thalassos", chosen_doctrine_id="athenian", seed=93)
    world.wars.append(world.pair_key("thalassos", "kratos"))
    world.nations["thalassos"].fleet = 48
    world.nations["kratos"].fleet = 8
    world.campaigns.append(
        Campaign(
            id="C91",
            attacker_id="kratos",
            defender_id="thalassos",
            objective="naval_raid",
            troops_committed=4000,
            fleet_committed=8,
            distance_years=2,
            terrain="coastal",
            general_name="Leonydas",
        )
    )
    _, ev = build_battle_events(world)[0]
    ev.player_already_present = True

    sequence: list[str] = []

    def brief(mod_str: str, nav_str: str) -> None:
        assert "NAVAL CLASH:" in nav_str
        sequence.append("brief")

    def chooser(me: BattleSideState, enemy: BattleSideState, terrain: str, rnd: int, prev: list[BattleRoundReport]) -> str:
        sequence.append(f"round_{rnd}")
        return "shield_wall"

    res = resolve_battle(world, ev, random.Random(93), tactic_chooser=chooser, pre_battle_brief_fn=brief)
    assert sequence[0] == "brief" and sequence[1] == "round_1"
    assert res.defender_fleet_losses <= 1, f"48 Athenian triremes shouldn't lose {res.defender_fleet_losses} ships to 8 Spartan ships"
    assert res.attacker_fleet_losses >= 3, f"8 outclassed ships should take heavy losses, lost only {res.attacker_fleet_losses}"
