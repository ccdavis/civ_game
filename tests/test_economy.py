"""Tests for Greer's Catabolic Collapse economy, monetization, and slave-economy tech friction."""

from __future__ import annotations

import random

from kalyria.economy import calculate_production_and_maintenance, run_annual_economy
from kalyria.world_data import create_new_world


def test_greer_maintenance_and_depletion_catabolic_collapse() -> None:
    world = create_new_world("ardasha", seed=101)
    n = world.nations["ardasha"]
    # Push Ardasha into severe ecological depletion and bloated capital -> triggers Catabolic Descent
    n.greer.capital = 125.0
    n.greer.soil_fertility = 38.0
    n.greer.forests = 35.0
    n.greer.mine_reserves = 25.0
    n.policy.capital_stance = "expand"

    rng = random.Random(101)
    start_cap = n.greer.capital
    all_notes: list[str] = []
    for _ in range(4):
        all_notes.extend(run_annual_economy(n, world, rng, weather_mult=0.95))

    assert n.greer.capital < start_cap, "Overextended depleted empire should shed capital into waste"
    assert n.greer.waste > 0.0, "Decayed capital should be recorded as Greer waste"
    assert n.greer.collapse_stage >= 3, f"Expected catabolic descent stage >= 3, got {n.greer.collapse_stage}"
    assert any("SEVERE DECLINE" in note for note in all_notes)


def test_voluntary_retrenchment_lowers_maintenance() -> None:
    world = create_new_world("solyma", seed=77)
    n = world.nations["solyma"]
    _, maint_before = calculate_production_and_maintenance(n, world)
    n.policy.capital_stance = "retrench"
    n.policy.land_policy = "fallow_restoration"
    soil_before = n.greer.soil_fertility

    rng = random.Random(77)
    for _ in range(3):
        run_annual_economy(n, world, rng, weather_mult=1.05)

    _, maint_after = calculate_production_and_maintenance(n, world)
    assert maint_after < maint_before, "Voluntary retrenchment should reduce ongoing maintenance burden"
    assert n.greer.soil_fertility > soil_before, "Fallow restoration should rebuild soil fertility"


def test_slave_economy_drags_down_technology_speed() -> None:
    # Compare tech progress in a free-smallholder society vs a heavily enslaved society
    w_free = create_new_world("veldria", seed=55)
    w_slave = create_new_world("kratos", seed=55)

    n_free = w_free.nations["veldria"]
    n_slave = w_slave.nations["kratos"]

    # Equalize urban share, philosophy, and patronage so only slave ratio differs significantly
    for n in (n_free, n_slave):
        n.urban_free = 30.0
        n.tech.philosophy = 0
        n.tech.focus = "mechanics"
        n.policy.tech_patronage = "generous"

    n_free.smallholders = 80.0
    n_free.slaves = 5.0
    n_slave.smallholders = 25.0
    n_slave.slaves = 60.0

    run_annual_economy(n_free, w_free, random.Random(10))
    run_annual_economy(n_slave, w_slave, random.Random(10))

    assert n_free.tech.mechanics_progress > n_slave.tech.mechanics_progress * 1.25


def test_coin_debasement_raises_cash_but_lowers_purity() -> None:
    world = create_new_world("qart_melqart", seed=12)
    n = world.nations["qart_melqart"]
    purity_before = n.coin_purity
    n.policy.coin_policy = "heavy_debase"
    notes = run_annual_economy(n, world, random.Random(12))

    assert n.coin_purity < purity_before
    assert any("debasement" in line.lower() for line in notes)


def test_tribute_does_not_cause_negative_debasement_and_clears_on_war_or_death() -> None:
    world = create_new_world("kratos", seed=33)
    n = world.nations["kratos"]
    # Huge tribute outflow exceeding domestic gross coin
    world.tributes["kratos"] = {"overlord": "ardasha", "amount": 500.0}
    n.policy.coin_policy = "mild_debase"
    notes = run_annual_economy(n, world, random.Random(33))
    debase_notes = [line for line in notes if "debasement" in line.lower()]
    assert debase_notes and "-" not in debase_notes[0].split("raised ")[1].split(" ")[0]

    # When overlord dies, tribute is automatically purged
    world.nations["ardasha"].alive = False
    run_annual_economy(n, world, random.Random(34))
    assert "kratos" not in world.tributes


def test_initial_greer_metrics_match_live_formula() -> None:
    world = create_new_world("solyma", seed=9)
    for n in world.nations.values():
        prod, maint = calculate_production_and_maintenance(n, world)
        assert n.greer.last_production == prod
        assert n.greer.last_maintenance == maint
        assert n.greer.last_surplus == round(prod - maint, 2)


def test_grain_breakdown_buy_grain_and_agricultural_investment() -> None:
    from kalyria.economy import estimate_grain_balance
    from kalyria.simulation import buy_grain, invest_in_agriculture

    world = create_new_world("thalassos", seed=21)
    p = world.nations["thalassos"]
    p.grain_stores = 40.0
    p.treasury = 200.0
    gb_before = estimate_grain_balance(p, world)
    assert gb_before["harvest"] > 0 and gb_before["trade_inflow"] > 0

    ok, msg = buy_grain(p, world, 30.0)
    assert ok, msg
    assert p.grain_stores == 70.0
    assert p.treasury < 200.0

    soil_before = p.greer.soil_fertility
    farmers_before = p.smallholders
    ok2, msg2 = invest_in_agriculture(p)
    assert ok2, msg2
    assert p.greer.soil_fertility > soil_before
    assert p.smallholders > farmers_before, "Urban-heavy Thalassos should resettle some urban families to farms"
    gb_after = estimate_grain_balance(p, world)
    assert gb_after["harvest"] > gb_before["harvest"]


def test_emergency_grain_import_uses_current_year_tax_income() -> None:
    world = create_new_world("thalassos", seed=22)
    p = world.nations["thalassos"]
    # Start year with almost empty granary and treasury below 15, but positive annual coin revenue
    p.grain_stores = 2.0
    p.treasury = 5.0
    p.smallholders = 22.0
    p.urban_free = 80.0
    p.slaves = 15.0
    p.standing_troops = 500
    notes = run_annual_economy(p, world, random.Random(22), weather_mult=0.80)
    assert any("Merchants imported" in line for line in notes), "Should use this year's taxes to import emergency grain"
    assert not any("FAMINE!" in line for line in notes), "Solvent coastal nation should not starve when earning tax surplus"


def test_greer_breakdown_civic_festival_and_plague_cooldown() -> None:
    from kalyria.economy import estimate_greer_breakdown
    from kalyria.events import roll_random_events
    from kalyria.simulation import hold_civic_festival

    world = create_new_world("ardasha", seed=44)
    p = world.nations["ardasha"]
    bd = estimate_greer_breakdown(p, world)
    assert bd["production"] > 0 and bd["maintenance"] > 0
    assert bd["maint_complexity"] > 0  # Ardasha starts at Capital 92 > 64

    p.stability = 30.0
    ok, msg = hold_civic_festival(p, world)
    assert ok, msg
    assert p.stability == 38.0
    # Second festival same year must be blocked by 1/yr seasonal limit
    ok2, msg2 = hold_civic_festival(p, world)
    assert not ok2 and "already" in msg2.lower()

    # Post-plague cooldown prevents back-to-back plagues
    p.plague_cooldown = 3
    for s in range(50):
        p.plague_cooldown = 3
        notes = roll_random_events(p, world, random.Random(s))
        assert not any("PLAGUE" in line for line in notes)
