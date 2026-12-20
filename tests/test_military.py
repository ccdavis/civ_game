"""Tests for doctrines, reforms, visiting battlefield (misses round 1), deputies, and generals."""

from __future__ import annotations

import random

from kalyria.economy import run_annual_economy
from kalyria.military import (
    BattleRoundReport,
    BattleSideState,
    advise_battle_tactic,
    build_battle_events,
    choose_general_tactic,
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
            atk.standing_troops = 6000
            dfn.standing_troops = 4000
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
                    troops_committed=5500,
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


def test_skilled_roman_general_prefers_infantry_tactics_on_plains_not_cavalry() -> None:
    rng = random.Random(101)
    roman = BattleSideState(
        nation_id="orestia",
        name="Orestia",
        doctrine_id="roman",
        troops=6000,
        initial_troops=6000,
        fleet=0,
        morale=70.0,
        training=90.0,
        commander_skill=8,
        commander_trait="Siegecraft",
        commander_name="Marcus Valerios",
        ruler_commanding=False,
        fortifications=85.0,
    )
    persian = BattleSideState(
        nation_id="ardasha",
        name="Ardasha",
        doctrine_id="persian",
        troops=7500,
        initial_troops=7500,
        fleet=0,
        morale=62.0,
        training=60.0,
        commander_skill=7,
        commander_trait="Aggressive",
        commander_name="Artaphernes",
        ruler_commanding=False,
        fortifications=0.0,
    )
    picks = [choose_general_tactic(roman, persian, "plain", 1, rng) for _ in range(300)]
    infantry_rate = (picks.count("shield_wall") + picks.count("phalanx_push")) / len(picks)
    cavalry_rate = picks.count("flank_cavalry") / len(picks)
    assert infantry_rate >= 0.75, f"Skilled Roman general should favor infantry tactics on plains, got {infantry_rate:.2f}"
    assert cavalry_rate <= 0.10, f"Roman general should not spam flank_cavalry on plains, got {cavalry_rate:.2f}"

    # Undertrained Persian general (training < 62) should rarely gamble on feigned_retreat
    persian_picks = [choose_general_tactic(persian, roman, "plain", 1, rng) for _ in range(300)]
    assert persian_picks.count("flank_cavalry") > persian_picks.count("phalanx_push")
    assert persian_picks.count("feigned_retreat") / len(persian_picks) <= 0.15


def test_fortified_well_trained_roman_general_holds_against_ardasha_invasion() -> None:
    from kalyria.models import Campaign

    def_wins = 0
    for s in range(40):
        w = create_new_world("orestia", chosen_doctrine_id="roman", seed=300 + s)
        atk = w.nations["ardasha"]
        dfn = w.nations["orestia"]
        atk.standing_troops = 7500
        atk.army_training = 60.0
        dfn.standing_troops = 5500
        dfn.army_training = 90.0
        dfn.fortifications = 88.0
        w.wars.append(w.pair_key("ardasha", "orestia"))
        w.campaigns.append(
            Campaign(
                id="C1",
                attacker_id="ardasha",
                defender_id="orestia",
                objective="conquer_border",
                troops_committed=7500,
                fleet_committed=0,
                distance_years=1,
                terrain="plain",
                general_name=atk.general.name,
            )
        )
        _, ev = build_battle_events(w)[0]
        res = resolve_battle(w, ev, random.Random(400 + s))
        if res.winner_side == "defender":
            def_wins += 1
    assert def_wins >= 24, f"Expected well-trained, fortified Roman general to hold majority of battles, won only {def_wins}/40"


def test_general_battle_advice_explains_doctrine_terrain_forces_and_displays_in_cli(monkeypatch) -> None:
    import io
    from contextlib import redirect_stdout
    from kalyria.cli import KalyriaCLI

    orestia = BattleSideState(
        nation_id="orestia",
        name="Orestia",
        doctrine_id="roman",
        troops=5500,
        initial_troops=5500,
        fleet=0,
        morale=65.0,
        training=90.0,
        commander_skill=8,
        commander_trait="Siegecraft",
        commander_name="Marcus Valerios",
        ruler_commanding=True,
        fortifications=88.0,
    )
    ardasha = BattleSideState(
        nation_id="ardasha",
        name="Ardasha",
        doctrine_id="persian",
        troops=7500,
        initial_troops=7500,
        fleet=0,
        morale=61.0,
        training=60.0,
        commander_skill=7,
        commander_trait="Aggressive",
        commander_name="Artaphernes",
        ruler_commanding=False,
        fortifications=0.0,
    )

    rec, advice = advise_battle_tactic(orestia, ardasha, "plain", 1, [])
    assert rec == "shield_wall"
    assert "Persian doctrine" in advice and "open plains" in advice
    assert "lacks strong cavalry" in advice
    assert "outnumbered" in advice and "fortifications" in advice

    # Round 2 with critical morale recommends orderly withdrawal
    broken = BattleSideState(
        nation_id="orestia",
        name="Orestia",
        doctrine_id="roman",
        troops=1500,
        initial_troops=5500,
        fleet=0,
        morale=22.0,
        training=90.0,
        commander_skill=8,
        commander_trait="Siegecraft",
        commander_name="Marcus Valerios",
        ruler_commanding=True,
        fortifications=88.0,
    )
    rec_w, advice_w = advise_battle_tactic(broken, ardasha, "plain", 2, [])
    assert rec_w == "orderly_withdraw"
    assert "Orderly Withdrawal" in advice_w

    # Verify CLI battle prompt prints the general's advice and tags the advised option
    monkeypatch.setattr("builtins.input", lambda _prompt="": "4")
    buf = io.StringIO()
    cli = KalyriaCLI(use_color=False)
    with redirect_stdout(buf):
        chosen = cli.prompt_battle_tactic(orestia, ardasha, "plain", 1, [])
    out = buf.getvalue()
    assert chosen == "shield_wall"
    assert "Gen. Marcus Valerios (Siegecraft, Skill 8/10) advises [4] Defensive Anchor & Entrench:" in out
    assert "[advised]" in out
    assert "Ardasha's Persian doctrine excels on open plains" in out


def test_overwhelming_force_shatters_tiny_conventional_attacker_and_finishes_sieges() -> None:
    from kalyria.military import apply_battle_and_campaign_outcome
    from kalyria.models import Campaign

    # 1. Tiny 1,000-man host attacking 8,000 defenders conventionally gets shattered quickly
    w = create_new_world("orestia", chosen_doctrine_id="roman", seed=42)
    w.nations["orestia"].standing_troops = 1000
    w.nations["ardasha"].standing_troops = 8000
    w.wars.append(w.pair_key("orestia", "ardasha"))
    c = Campaign("C1", "orestia", "ardasha", "raid", 1000, 0, 1, "plain", "Marcus Valerios", ruler_present=True)
    w.nations["orestia"].ruler_location = "C1"
    w.campaigns.append(c)
    _, ev = build_battle_events(w)[0]
    res = resolve_battle(w, ev, random.Random(15), tactic_chooser=lambda *a: "phalanx_push")
    assert res.winner_side == "defender"
    assert res.overwhelming_victory is True
    assert res.rounds_fought == 1
    assert res.attacker_losses >= 750, f"1,000 vs 8,000 conventional clash should shatter tiny force, lost only {res.attacker_losses}"
    assert res.defender_losses <= 240, f"8,000 host should take light losses vs 1,000, lost {res.defender_losses}"
    apply_battle_and_campaign_outcome(w, c, res, random.Random(15))
    assert w.nations["orestia"].standing_troops <= 250

    # General advice on Round 1 warns player to withdraw when hopelessly outnumbered
    tiny = BattleSideState("orestia", "Orestia", "roman", 1000, 1000, 0, 70.0, 85.0, 8, "Siegecraft", "Marcus Valerios", True, 0.0)
    huge = BattleSideState("ardasha", "Ardasha", "persian", 8000, 8000, 0, 65.0, 65.0, 7, "Aggressive", "Artaphernes", False, 65.0)
    rec, advice = advise_battle_tactic(tiny, huge, "plain", 1, [])
    assert rec == "orderly_withdraw"
    assert "hopelessly outnumbered" in advice.lower()

    # 2. Overwhelming 8,000 host against 600 remaining defenders finishes capital siege without stalling for years
    w2 = create_new_world("orestia", chosen_doctrine_id="roman", seed=42)
    w2.nations["orestia"].standing_troops = 8000
    w2.nations["veldria"].standing_troops = 600
    w2.nations["veldria"].fortifications = 48.0
    w2.wars.append(w2.pair_key("orestia", "veldria"))
    c2 = Campaign("C2", "orestia", "veldria", "besiege_capital", 8000, 0, 1, "river", "Marcus Valerios", ruler_present=True)
    w2.nations["orestia"].ruler_location = "C2"
    w2.campaigns.append(c2)
    _, ev2 = build_battle_events(w2)[0]
    res2 = resolve_battle(w2, ev2, random.Random(16), tactic_chooser=lambda *a: "phalanx_push")
    assert res2.winner_side == "attacker"
    assert res2.overwhelming_victory is True
    assert res2.attacker_losses <= 180
    notes2 = apply_battle_and_campaign_outcome(w2, c2, res2, random.Random(16))
    assert any("DECISIVE COLLAPSE" in n for n in notes2)
    assert any("HUMBLED" in n for n in notes2)
    assert c2 not in w2.campaigns


def test_narrow_frontage_in_pass_and_siege_helps_outnumbered_defenders() -> None:
    from kalyria.models import BattleEvent

    def defender_wins_on(terrain: str) -> int:
        wins = 0
        for s in range(40):
            w = create_new_world("orestia", chosen_doctrine_id="roman", seed=600 + s)
            w.nations["orestia"].army_training = 75.0
            w.nations["orestia"].fortifications = 70.0
            w.nations["ardasha"].doctrine_id = "roman"
            w.nations["ardasha"].army_training = 75.0
            ev = BattleEvent("C1", "ardasha", "orestia", terrain, 6800, 4000, 0, 0, False, None, False, True, "")
            res = resolve_battle(w, ev, random.Random(700 + s))
            if res.winner_side == "defender":
                wins += 1
        return wins

    plain_wins = defender_wins_on("plain")
    pass_wins = defender_wins_on("pass")
    siege_wins = defender_wins_on("siege")
    assert pass_wins > plain_wins, f"Pass frontage should outperform open plain ({pass_wins} vs {plain_wins})"
    assert siege_wins > plain_wins, f"Siege frontage should outperform open plain ({siege_wins} vs {plain_wins})"


def test_player_transit_permission_allow_deny_and_force_passage() -> None:
    from kalyria.world_data import find_transit_routes, is_direct_neighbor

    # Direct neighbors need no transit; Veldria -> Kratos must cross Orestia (land) or Thalassos (sea)
    assert is_direct_neighbor("orestia", "kratos") is True
    assert find_transit_routes("orestia", "kratos") == []
    assert is_direct_neighbor("veldria", "kratos") is False
    routes = find_transit_routes("veldria", "kratos", allow_sea=True)
    assert any(r["transit_ids"] == ["orestia"] and not r["needs_sea"] for r in routes)

    # 1. Orestia hostile -> denies Veldria passage to Kratos
    w = create_new_world("veldria", seed=42)
    w.nations["veldria"].standing_troops = 4000
    w.relations["orestia"]["veldria"] = -20
    w.relations["veldria"]["orestia"] = -20
    ok_deny, msg_deny = launch_player_campaign(
        w, "kratos", "raid", troops=3000, fleet=0, ruler_goes_with_army=False, transit_id="orestia"
    )
    assert not ok_deny
    assert "TRANSIT DENIED" in msg_deny
    assert not w.campaigns

    # 2a. Forcing passage while under Peace Truce with blocker fails cleanly without mutating chronicle
    w.set_truce("veldria", "orestia", 3)
    chron_len = len(w.chronicle)
    ok_truce, msg_truce = launch_player_campaign(
        w, "kratos", "raid", troops=3000, fleet=0, ruler_goes_with_army=False, transit_id="orestia", force_passage=True
    )
    assert not ok_truce and "Peace Truce" in msg_truce
    assert len(w.chronicle) == chron_len
    w.truces.clear()

    # 2b. Forcing passage redirects campaign into war against Orestia!
    ok_force, msg_force = launch_player_campaign(
        w, "kratos", "raid", troops=3000, fleet=0, ruler_goes_with_army=False, transit_id="orestia", force_passage=True
    )
    assert ok_force, msg_force
    assert "PASSAGE FORCED" in msg_force
    assert w.at_war("veldria", "orestia")
    assert w.campaigns[0].defender_id == "orestia"

    # 3. Friendly Orestia grants Veldria passage to Kratos
    w2 = create_new_world("veldria", seed=42)
    w2.nations["veldria"].standing_troops = 4000
    w2.relations["orestia"]["veldria"] = 45
    w2.relations["veldria"]["orestia"] = 45
    ok_allow, msg_allow = launch_player_campaign(
        w2, "kratos", "raid", troops=3000, fleet=0, ruler_goes_with_army=False, transit_id="orestia"
    )
    assert ok_allow, msg_allow
    assert "Granted military passage through Orestia" in msg_allow
    assert w2.campaigns[0].defender_id == "kratos"


def test_ai_transit_through_player_grant_detour_block_and_force(monkeypatch) -> None:
    import io
    from contextlib import redirect_stdout
    from kalyria.ai import _resolve_ai_transit
    from kalyria.cli import KalyriaCLI

    # Setup: Player is Orestia; Kratos and Ardasha are at war (routes: via Orestia or via Solyma)
    def setup_world() -> object:
        w = create_new_world("orestia", seed=55)
        w.wars.append(w.pair_key("kratos", "ardasha"))
        # Make Solyma hostile to Kratos by default so Orestia is the only open route unless changed
        w.relations["solyma"]["kratos"] = -40
        w.relations["kratos"]["solyma"] = -40
        w.relations["orestia"]["kratos"] = -15
        w.relations["kratos"]["orestia"] = -15
        w.nations["kratos"].standing_troops = 8000
        w.nations["kratos"].fleet = 0
        w.nations["orestia"].standing_troops = 3000
        return w

    # 1. Player GRANTS passage -> Kratos marches on Ardasha, relations shift (+8 Kratos, -12 Ardasha)
    w1 = setup_world()
    prompted = []
    eff, route, notes = _resolve_ai_transit(
        w1,
        "kratos",
        "ardasha",
        commit=5000,
        avail_ships=0,
        rng=random.Random(1),
        transit_prompt_fn=lambda a, t, tr, detour: (prompted.append((a, t, tr, detour)) or True),
    )
    assert prompted == [("kratos", "ardasha", 5000, False)]
    assert eff == "ardasha" and route is not None
    assert any("PASSAGE GRANTED" in n for n in notes)
    assert w1.relations["orestia"]["kratos"] == -7
    assert w1.relations["orestia"]["ardasha"] == -34

    # 2. Player DENIES and Solyma IS willing -> Kratos goes around through Solyma!
    w2 = setup_world()
    w2.relations["solyma"]["kratos"] = 10
    w2.relations["kratos"]["solyma"] = 10
    w2.relations["solyma"]["ardasha"] = -50
    w2.relations["ardasha"]["solyma"] = -50
    # Keep Orestia relation closer than Solyma+10 so Kratos asks Orestia first
    w2.relations["orestia"]["kratos"] = 8
    w2.relations["kratos"]["orestia"] = 8
    eff2, route2, notes2 = _resolve_ai_transit(
        w2,
        "kratos",
        "ardasha",
        commit=5000,
        avail_ships=0,
        rng=random.Random(1),
        transit_prompt_fn=lambda a, t, tr, detour: False,
    )
    assert eff2 == "ardasha" and route2 is not None
    assert route2["transit_ids"] == ["solyma"]
    assert any("marched around through Solyma" in n for n in notes2)

    # 3. Player DENIES, no detour, peaceful/weaker attacker (Veldria -> Kratos) -> backs down cleanly
    w3 = create_new_world("orestia", seed=55)
    w3.wars.append(w3.pair_key("veldria", "kratos"))
    w3.nations["veldria"].fleet = 0
    w3.nations["orestia"].standing_troops = 7000
    eff3, route3, notes3 = _resolve_ai_transit(
        w3,
        "veldria",
        "kratos",
        commit=3000,
        avail_ships=0,
        rng=random.Random(1),
        transit_prompt_fn=lambda a, t, tr, detour: False,
    )
    assert eff3 is None and route3 is None
    assert any("PASSAGE BLOCKED" in n for n in notes3)
    assert not w3.at_war("veldria", "orestia")

    # 4. Player DENIES, no detour, hostile warlike much stronger Kratos -> can force passage & spark war!
    forced_happened = False
    for seed in range(20):
        w4 = setup_world()
        w4.relations["orestia"]["kratos"] = -40
        w4.relations["kratos"]["orestia"] = -40
        eff4, route4, notes4 = _resolve_ai_transit(
            w4,
            "kratos",
            "ardasha",
            commit=6000,
            avail_ships=0,
            rng=random.Random(seed),
            transit_prompt_fn=lambda a, t, tr, detour: False,
        )
        if eff4 == "orestia":
            forced_happened = True
            assert w4.at_war("kratos", "orestia")
            assert any("PASSAGE FORCED!" in n for n in notes4)
            break
    assert forced_happened, "Hostile, warlike, stronger Kratos with no detour should sometimes force passage!"

    # 5. CLI transit prompt renders cleanly and returns player's choice
    cli = KalyriaCLI(use_color=False)
    cli.world = setup_world()
    monkeypatch.setattr("builtins.input", lambda _prompt="": "n")
    buf = io.StringIO()
    with redirect_stdout(buf):
        ans = cli.prompt_transit_request("kratos", "ardasha", 5000, can_go_around=False)
    assert ans is False
    out = buf.getvalue()
    assert "FOREIGN MILITARY PASSAGE REQUEST" in out
    assert "Kratos" in out and "Ardasha" in out


def test_battle_captures_scale_with_training_morale_and_outnumbered_surrender() -> None:
    from kalyria.military import apply_battle_and_campaign_outcome
    from kalyria.models import BattleEvent, Campaign

    def avg_captured_by_attacker(def_train: float, def_stab: float, atk_troops: int, def_troops: int) -> float:
        total_cap = 0
        for s in range(25):
            w = create_new_world("orestia", chosen_doctrine_id="roman", seed=800 + s)
            w.nations["orestia"].army_training = 90.0
            w.nations["orestia"].stability = 85.0
            w.nations["ardasha"].army_training = def_train
            w.nations["ardasha"].stability = def_stab
            ev = BattleEvent("C1", "orestia", "ardasha", "plain", atk_troops, def_troops, 0, 0, False, None, False, True, "")
            res = resolve_battle(w, ev, random.Random(900 + s))
            total_cap += res.defender_captured
        return total_cap / 25.0

    # Low training & low stability (low morale) yields far more prisoners than elite high-morale troops
    cap_weak = avg_captured_by_attacker(def_train=42.0, def_stab=20.0, atk_troops=6500, def_troops=4000)
    cap_strong = avg_captured_by_attacker(def_train=88.0, def_stab=85.0, atk_troops=6500, def_troops=4000)
    assert cap_weak > cap_strong * 1.5, f"Expected low-morale/low-training host to lose far more to capture ({cap_weak:.0f} vs {cap_strong:.0f})"

    # Standing against a larger force with low morale produces surrenders & records prisoners in WorldState
    w = create_new_world("orestia", chosen_doctrine_id="roman", seed=42)
    w.nations["orestia"].standing_troops = 7000
    w.nations["orestia"].army_training = 88.0
    w.nations["ardasha"].standing_troops = 2500
    w.nations["ardasha"].army_training = 45.0
    w.nations["ardasha"].stability = 15.0
    w.wars.append(w.pair_key("orestia", "ardasha"))
    camp = Campaign("C1", "orestia", "ardasha", "raid", 7000, 0, 1, "plain", "Marcus Valerios", ruler_present=True)
    w.nations["orestia"].ruler_location = "C1"
    w.campaigns.append(camp)
    _, ev = build_battle_events(w)[0]
    res = resolve_battle(w, ev, random.Random(77), tactic_chooser=lambda *a: "shield_wall")
    assert res.defender_captured > 200
    apply_battle_and_campaign_outcome(w, camp, res, random.Random(77))
    assert w.get_military_prisoners("orestia", "ardasha") == res.defender_captured
    # Raid also records civilian captives!
    assert w.get_civilian_captives("orestia", "ardasha") > 0.0


def test_prisoner_exchange_modes_peace_return_and_siege_liberation(tmp_path, monkeypatch) -> None:
    import io
    from contextlib import redirect_stdout
    from kalyria.cli import KalyriaCLI
    from kalyria.military import BattleResult, apply_battle_and_campaign_outcome
    from kalyria.models import Campaign
    from kalyria.simulation import diplomacy_action, load_world, prisoner_exchange_action, save_world

    # 1. Equal military & equal civilian exchanges swap 1-for-1 and leave remainders
    w = create_new_world("orestia", seed=42)
    w.wars.append(w.pair_key("orestia", "ardasha"))
    w.add_military_prisoners("orestia", "ardasha", 300)
    w.add_military_prisoners("ardasha", "orestia", 900)
    w.add_civilian_captives("orestia", "ardasha", 4.0)
    w.add_civilian_captives("ardasha", "orestia", 2.0)

    o_troops_before = w.nations["orestia"].standing_troops
    a_troops_before = w.nations["ardasha"].standing_troops
    ok_em, msg_em = prisoner_exchange_action(w, "ardasha", "equal_military", random.Random(1))
    assert ok_em, msg_em
    assert w.nations["orestia"].standing_troops == o_troops_before + 300
    assert w.nations["ardasha"].standing_troops == a_troops_before + 300
    assert w.get_military_prisoners("orestia", "ardasha") == 0
    assert w.get_military_prisoners("ardasha", "orestia") == 600

    # Clear per-turn limit to test equal_civilian & all_military / all_both
    w.turn_actions_used.clear()
    o_small_before = w.nations["orestia"].smallholders
    a_small_before = w.nations["ardasha"].smallholders
    ok_ec, _ = prisoner_exchange_action(w, "ardasha", "equal_civilian", random.Random(1))
    assert ok_ec
    assert round(w.nations["orestia"].smallholders - o_small_before, 2) == 2.0
    assert round(w.nations["ardasha"].smallholders - a_small_before, 2) == 2.0
    assert round(w.get_civilian_captives("orestia", "ardasha"), 2) == 2.0
    assert w.get_civilian_captives("ardasha", "orestia") == 0.0

    # 2. Lopsided all_military is refused (Ardasha holds 600 vs Orestia holds 0),
    #    and does NOT lock the player out of following up with all_both in the same year!
    w.turn_actions_used.clear()
    ok_am, msg_am = prisoner_exchange_action(w, "ardasha", "all_military", random.Random(1))
    assert not ok_am and "declined" in msg_am.lower()

    ok_ab, msg_ab = prisoner_exchange_action(w, "ardasha", "all_both", random.Random(1))
    assert ok_ab, msg_ab
    assert w.get_military_prisoners("ardasha", "orestia") == 0
    assert w.get_civilian_captives("orestia", "ardasha") == 0.0

    # 3. Peace returns ALL prisoners (military & civilian) on BOTH sides
    w2 = create_new_world("orestia", seed=42)
    w2.wars.append(w2.pair_key("orestia", "veldria"))
    w2.relations["orestia"]["veldria"] = 10
    w2.relations["veldria"]["orestia"] = 10
    w2.nations["orestia"].standing_troops = 9000
    w2.nations["veldria"].standing_troops = 2000
    w2.add_military_prisoners("orestia", "veldria", 450)
    w2.add_military_prisoners("veldria", "orestia", 250)
    w2.add_civilian_captives("orestia", "veldria", 1.5)
    w2.add_civilian_captives("veldria", "orestia", 3.0)
    # Save/load roundtrip check with prisoners populated!
    save_path = tmp_path / "prisoners_test.json"
    save_world(w2, save_path)
    w2 = load_world(save_path)
    assert w2.get_military_prisoners("veldria", "orestia") == 250
    assert w2.get_civilian_captives("veldria", "orestia") == 3.0

    o_tr = w2.nations["orestia"].standing_troops
    v_tr = w2.nations["veldria"].standing_troops
    o_sm = w2.nations["orestia"].smallholders
    v_sm = w2.nations["veldria"].smallholders
    ok_p, msg_p = diplomacy_action(w2, "veldria", "peace", random.Random(1))
    assert ok_p, msg_p
    assert "All prisoners returned" in msg_p
    assert w2.nations["orestia"].standing_troops == o_tr + 250
    assert w2.nations["veldria"].standing_troops == v_tr + 450
    assert round(w2.nations["orestia"].smallholders - o_sm, 2) == 3.0
    assert round(w2.nations["veldria"].smallholders - v_sm, 2) == 1.5
    assert w2.get_military_prisoners("orestia", "veldria") == 0
    assert w2.get_civilian_captives("veldria", "orestia") == 0.0

    # 4. Successful siege & tribute liberates ALL of winner's military prisoners AND raid civilians!
    w3 = create_new_world("orestia", seed=42)
    w3.wars.append(w3.pair_key("orestia", "ardasha"))
    w3.add_military_prisoners("ardasha", "orestia", 500)
    w3.add_civilian_captives("ardasha", "orestia", 3.5)
    w3.add_military_prisoners("orestia", "ardasha", 200)  # Winner keeps its own captives!
    o_tr3 = w3.nations["orestia"].standing_troops
    o_sm3 = w3.nations["orestia"].smallholders
    a_sl3 = w3.nations["ardasha"].slaves
    camp = Campaign("C9", "orestia", "ardasha", "besiege_capital", 6000, 0, 1, "siege", "Marcus Valerios", progress=50.0)
    w3.campaigns.append(camp)
    fake_res = BattleResult("orestia", "ardasha", "siege", "attacker", 0, 0, 0, 0, 1, False)
    notes = apply_battle_and_campaign_outcome(w3, camp, fake_res, random.Random(1))
    assert any("CAPTIVES LIBERATED!" in n for n in notes)
    assert w3.nations["orestia"].standing_troops == o_tr3 + 500
    assert round(w3.nations["orestia"].smallholders - o_sm3, 2) == 3.5
    assert round(a_sl3 - w3.nations["ardasha"].slaves, 2) == 3.5
    assert w3.get_military_prisoners("ardasha", "orestia") == 0
    assert w3.get_civilian_captives("ardasha", "orestia") == 0.0
    assert w3.get_military_prisoners("orestia", "ardasha") == 200

    # 5. CLI prisoner exchange flow executes cleanly
    cli = KalyriaCLI(use_color=False)
    cli.world = create_new_world("orestia", seed=42)
    cli.world.add_military_prisoners("orestia", "ardasha", 200)
    cli.world.add_military_prisoners("ardasha", "orestia", 200)
    monkeypatch.setattr("builtins.input", lambda _prompt="": "1")
    buf = io.StringIO()
    with redirect_stdout(buf):
        cli._prisoner_exchange_flow(cli.world, cli.world.nations["orestia"], cli.world.nations["ardasha"], random.Random(1))
    out = buf.getvalue()
    assert "PRISONER EXCHANGE WITH" in out
    assert "PRISONER EXCHANGE COMPLETE" in out
    assert cli.world.get_military_prisoners("ardasha", "orestia") == 0
