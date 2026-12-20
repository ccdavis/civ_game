"""Greer's Catabolic Collapse economy, agriculture, monetization, and technology engine."""

from __future__ import annotations

import random

from kalyria.models import Nation, WorldState
from kalyria.world_data import DOCTRINES

PATRONAGE_COSTS: dict[str, float] = {"none": 0.0, "modest": 16.0, "generous": 38.0}


def _clamp(val: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, val))


def estimate_greer_breakdown(
    nation: Nation,
    world: WorldState,
    weather_mult: float = 1.0,
    war_disruption: float | None = None,
) -> dict[str, float]:
    """Return a detailed breakdown of Greer Production (P) and Maintenance (Mp) drivers."""
    g = nation.greer
    t = nation.tech
    doc = DOCTRINES[nation.doctrine_id]
    if war_disruption is None:
        war_disruption, _ = _compute_war_disruption(nation, world)

    soil_factor = (g.soil_fertility / 85.0) ** 0.75
    forest_factor = (g.forests / 80.0) ** 0.45
    mine_factor = 0.65 + 0.35 * ((g.mine_reserves / 80.0) ** 0.6)

    farm_labor = nation.smallholders * 0.95 + nation.slaves * (0.78 + 0.30 * nation.estate_share)
    urban_labor = nation.urban_free * (1.15 + 0.18 * t.mechanics)
    cap_productivity = (g.capital ** 0.70) * 1.45

    tech_mult = 1.0 + t.agronomy * 0.06 + t.mechanics * 0.055 + t.civic * 0.04
    trade_partners = len(world.trade_partners_of(nation.id))
    trade_bonus = trade_partners * (2.6 + nation.monetization * 3.0) * nation.coin_purity
    province_scale = 0.55 + nation.provinces * 0.12

    stab_mult = 0.72 + 0.28 * (nation.stability / 80.0)
    disrupt_mult = max(0.55, 1.0 - war_disruption)
    out_mult = tech_mult * stab_mult * disrupt_mult

    raw_agrarian = (farm_labor * 0.31) * soil_factor * weather_mult
    raw_craft = (urban_labor * 0.34) * forest_factor * mine_factor * (0.85 + 0.28 * nation.monetization)
    raw_capital = cap_productivity * province_scale

    production = (raw_agrarian + raw_craft + raw_capital + trade_bonus) * out_mult

    base_cap_maint = g.capital * 0.74
    complexity_drag = (max(0.0, g.capital - 64.0) ** 1.24) * 0.25
    mil_maint = (
        (nation.standing_troops / 1000.0) * (0.40 + doc.standing_ratio * 0.55)
        + nation.fleet * 0.11
        + nation.fortifications * 0.08
    )
    depletion_overhead = 1.0 + max(0.0, (55.0 - g.forests) * 0.004) + max(0.0, (45.0 - g.mine_reserves) * 0.003)
    maint_efficiency = max(0.80, 1.0 - t.civic * 0.03 - t.mechanics * 0.02)
    maint_mult = depletion_overhead * maint_efficiency

    maintenance = (base_cap_maint + complexity_drag + mil_maint) * maint_mult
    return {
        "production": round(production, 2),
        "maintenance": round(maintenance, 2),
        "surplus": round(production - maintenance, 2),
        "out_agrarian": round(raw_agrarian * out_mult, 1),
        "out_craft": round(raw_craft * out_mult, 1),
        "out_capital": round(raw_capital * out_mult, 1),
        "out_trade": round(trade_bonus * out_mult, 1),
        "stab_mult": round(stab_mult, 2),
        "maint_base": round(base_cap_maint * maint_mult, 1),
        "maint_complexity": round(complexity_drag * maint_mult, 1),
        "maint_military": round(mil_maint * maint_mult, 1),
        "depletion_overhead_pct": round((depletion_overhead - 1.0) * 100.0, 1),
    }


def calculate_production_and_maintenance(
    nation: Nation,
    world: WorldState,
    weather_mult: float = 1.0,
    war_disruption: float = 0.0,
) -> tuple[float, float]:
    """Compute Greer's Production (P) and Maintenance Requirements (M_p)."""
    bd = estimate_greer_breakdown(nation, world, weather_mult=weather_mult, war_disruption=war_disruption)
    return bd["production"], bd["maintenance"]


def _compute_war_disruption(nation: Nation, world: WorldState) -> tuple[float, int]:
    """Return (war_disruption_fraction, deployed_troops) for a nation."""
    doc = DOCTRINES[nation.doctrine_id]
    active_wars = len(world.enemies_of(nation.id))
    active_campaigns = [c for c in world.campaigns if c.attacker_id == nation.id or c.defender_id == nation.id]
    deployed_troops = sum(c.troops_committed for c in world.campaigns if c.attacker_id == nation.id)
    militia_harvest_hit = 0.0
    if deployed_troops > 0 and doc.standing_ratio < 0.6:
        militia_harvest_hit = min(
            0.16,
            (deployed_troops / max(1.0, nation.smallholders * 1000.0)) * (1.0 - doc.standing_ratio) * 0.45,
        )
    war_disruption = min(0.28, active_wars * 0.045 + len(active_campaigns) * 0.03 + militia_harvest_hit)
    return war_disruption, deployed_troops


def estimate_grain_balance(
    nation: Nation,
    world: WorldState,
    weather_mult: float = 1.0,
    war_disruption: float | None = None,
) -> dict[str, float]:
    """Compute a transparent breakdown of annual grain supply, demand, and net balance."""
    g = nation.greer
    p = nation.policy
    t = nation.tech
    doc = DOCTRINES[nation.doctrine_id]

    calc_disruption, deployed_troops = _compute_war_disruption(nation, world)
    if war_disruption is None:
        war_disruption = calc_disruption

    fallow_mult = 0.88 if p.land_policy == "fallow_restoration" else 1.0
    estate_yield_mult = 1.0 + nation.estate_share * 0.16
    grain_harvest = (
        (nation.smallholders * 1.65 + nation.slaves * (1.45 + 0.45 * nation.estate_share))
        * (g.soil_fertility / 82.0)
        * (1.0 + t.agronomy * 0.085)
        * weather_mult
        * fallow_mult
        * estate_yield_mult
        * (1.0 - war_disruption * 0.8)
    )
    trade_partners = len(world.trade_partners_of(nation.id))
    trade_grain_inflow = trade_partners * (15.0 if nation.is_coastal else 7.0) * nation.coin_purity
    coastal_fisheries = 10.0 if nation.is_coastal else 0.0
    total_trade_inflow = trade_grain_inflow + coastal_fisheries

    army_grain = (nation.standing_troops / 1000.0) * doc.upkeep_grain_per_k + (deployed_troops / 1000.0) * 1.2
    pop_grain_need = nation.total_population * 0.88
    total_need = pop_grain_need + army_grain
    net = grain_harvest + total_trade_inflow - total_need

    return {
        "harvest": round(grain_harvest, 1),
        "trade_inflow": round(total_trade_inflow, 1),
        "trade_pacts_grain": round(trade_grain_inflow, 1),
        "fisheries": round(coastal_fisheries, 1),
        "pop_need": round(pop_grain_need, 1),
        "army_need": round(army_grain, 1),
        "total_need": round(total_need, 1),
        "war_disruption_pct": round(war_disruption * 80.0, 1),
        "net": round(net, 1),
    }


def run_annual_economy(
    nation: Nation,
    world: WorldState,
    rng: random.Random,
    weather_mult: float = 1.0,
    weather_name: str = "Normal",
) -> list[str]:
    """Execute one year of Greer resource/capital flows, agriculture, coin, society, and tech."""
    notes: list[str] = []
    if not nation.alive:
        return notes

    nation.last_weather = weather_name
    g = nation.greer
    p = nation.policy
    t = nation.tech
    doc = DOCTRINES[nation.doctrine_id]

    # War & mobilization disruption
    active_wars = len(world.enemies_of(nation.id))
    war_disruption, deployed_troops = _compute_war_disruption(nation, world)

    # ------------------------------------------------------------------
    # 1. ECOLOGICAL DEPLETION & REGENERATION (Renewable vs Depletable)
    # ------------------------------------------------------------------
    estate_erosion = nation.estate_share * 2.4
    pop_pressure = (nation.total_population / max(1.0, nation.provinces * 42.0)) * 1.45
    soil_drain = estate_erosion + pop_pressure + (0.6 if p.tax_level == "punitive" else 0.0)
    soil_regen = 1.85 + t.agronomy * 0.38 + (g.virgin_land / 100.0) * 1.15
    if p.land_policy == "fallow_restoration":
        soil_regen += 2.2
        soil_drain *= 0.72
    elif p.land_policy == "favor_smallholders":
        soil_regen += 0.6
        soil_drain *= 0.90
    elif p.land_policy == "favor_estates":
        soil_drain *= 1.18

    g.soil_fertility = _clamp(g.soil_fertility + soil_regen - soil_drain, 15.0, 120.0)

    # Virgin land / frontier topsoil slowly used up if population presses land
    if soil_drain > soil_regen * 0.85 and g.virgin_land > 0:
        g.virgin_land = _clamp(g.virgin_land - (soil_drain - soil_regen * 0.7) * 0.55, 0.0, 100.0)

    # Forests (timber for fleets, capital building, fuel)
    forest_drain = (
        g.capital * 0.022
        + nation.fleet * 0.018
        + (1.6 if p.capital_stance == "expand" else 0.0)
        + (nation.urban_free * 0.018)
    )
    forest_regen = 2.0 + (0.8 if p.capital_stance == "retrench" else 0.0) + (0.4 if p.land_policy == "fallow_restoration" else 0.0)
    g.forests = _clamp(g.forests + forest_regen - forest_drain, 12.0, 120.0)

    # Mine reserves (strictly non-renewable depletion!)
    mine_drain = 0.45 + nation.monetization * 0.95 + (0.6 if p.capital_stance == "expand" else 0.0) + (0.3 if active_wars > 0 else 0.0)
    g.mine_reserves = _clamp(g.mine_reserves - mine_drain, 0.0, 120.0)

    # ------------------------------------------------------------------
    # 2. GREER PRODUCTION vs MAINTENANCE & CATABOLIC COLLAPSE LOOP
    # ------------------------------------------------------------------
    prod, maint = calculate_production_and_maintenance(nation, world, weather_mult, war_disruption)
    surplus = prod - maint
    g.last_production = prod
    g.last_maintenance = maint
    g.last_surplus = round(surplus, 2)

    avg_eco = 0.45 * g.soil_fertility + 0.30 * g.forests + 0.25 * g.mine_reserves

    if surplus >= 0:
        g.crisis_streak = 0
        g.crisis_type = "none"
        if surplus < maint * 0.07:
            g.collapse_stage = max(0, min(g.collapse_stage, 1))
            if g.collapse_stage == 0:
                g.collapse_stage = 1  # Maintenance Strain warning
        else:
            # Stable / Anabolic recovery
            if g.collapse_stage > 0 and surplus > maint * 0.12:
                g.collapse_stage -= 1

        if p.capital_stance == "expand" and surplus > 3.0:
            gain = min(4.2, surplus * 0.28)
            g.capital = _clamp(g.capital + gain, 12.0, 160.0)
            nation.prestige = _clamp(nation.prestige + 0.8, 0.0, 100.0)
        elif p.capital_stance == "retrench":
            # Voluntary simplification ("Collapse Now and Avoid the Rush"!)
            shed = max(1.8, g.capital * 0.045)
            g.capital = _clamp(g.capital - shed, 12.0, 160.0)
            g.waste += shed * 0.5
            nation.prestige = _clamp(nation.prestige - 0.9, 0.0, 100.0)
            notes.append(f"Voluntary retrenchment trims {shed:.1f} societal capital, easing future maintenance.")
        else:
            # Maintain steady state with tiny organic drift
            g.capital = _clamp(g.capital + min(0.8, surplus * 0.06), 12.0, 160.0)
    else:
        # P < M_p: CRISIS!
        deficit = abs(surplus)
        g.crisis_streak += 1
        is_depletion = avg_eco < 56.0 or g.crisis_streak >= 2

        if not is_depletion:
            # Maintenance Crisis: capital decays into waste, lowering future maintenance
            g.crisis_type = "maintenance"
            g.collapse_stage = max(g.collapse_stage, 2)
            decay = min(g.capital * 0.10, max(2.2, deficit * 0.55))
            if p.capital_stance == "retrench":
                decay *= 0.75  # Graceful shedding hurts less
            g.capital = _clamp(g.capital - decay, 12.0, 160.0)
            g.waste += decay
            nation.stability = _clamp(nation.stability - 3.5, 0.0, 100.0)
            nation.fortifications = _clamp(nation.fortifications - 2.0, 10.0, 100.0)
            notes.append(
                f"MAINTENANCE CRISIS: Output ({prod:.1f}) fell below maintenance ({maint:.1f}). "
                f"{decay:.1f} capital decayed into ruin/waste (roads, canals, estates neglected)."
            )
        else:
            # Depletion / Catabolic Collapse Crisis (stair-step descent!)
            g.crisis_type = "depletion"
            if g.collapse_stage < 3:
                g.collapse_stage = 3
            elif g.crisis_streak >= 3 and g.collapse_stage < 5:
                g.collapse_stage += 1

            step_loss = min(g.capital * 0.15, max(3.5, deficit * 0.78))
            if p.capital_stance == "retrench":
                step_loss *= 0.80
                stab_hit = 3.5
            else:
                stab_hit = 6.5

            g.capital = _clamp(g.capital - step_loss, 12.0, 160.0)
            g.waste += step_loss
            nation.stability = _clamp(nation.stability - stab_hit, 0.0, 100.0)
            nation.fortifications = _clamp(nation.fortifications - 3.5, 10.0, 100.0)
            nation.prestige = _clamp(nation.prestige - 2.5, 0.0, 100.0)
            notes.append(
                f"SEVERE DECLINE (Stage {g.collapse_stage}): Depleted resources cannot sustain your infrastructure "
                f"(Output {prod:.1f} < Maint {maint:.1f}). {step_loss:.1f} infrastructure fell into ruin!"
            )

    # ------------------------------------------------------------------
    # 3. AGRICULTURE & GRAIN BALANCE (Emergency import & famine run after
    #    annual treasury revenues arrive so solvent realms can buy food!)
    # ------------------------------------------------------------------
    grain_est = estimate_grain_balance(nation, world, weather_mult=weather_mult, war_disruption=war_disruption)
    grain_net = grain_est["harvest"] + grain_est["trade_inflow"] - grain_est["total_need"]

    # ------------------------------------------------------------------
    # 4. MONETIZED TREASURY, TAXES, COIN DEBASEMENT & UPKEEP
    # ------------------------------------------------------------------
    tax_rates = {"low": 0.72, "moderate": 1.00, "heavy": 1.28, "punitive": 1.52}
    tax_mult = tax_rates.get(p.tax_level, 1.0)

    # Rural smallholders are largely non-monetized; urban craftsmen, estates, mines, and trade pay coin
    rural_coin = nation.smallholders * 0.65 * (0.25 + 0.75 * nation.monetization)
    urban_coin = nation.urban_free * (1.75 + 0.22 * t.mechanics) * (0.45 + 0.55 * nation.monetization)
    estate_coin = nation.slaves * nation.estate_share * 1.15 * (0.35 + 0.65 * nation.monetization)
    mine_coin = (g.mine_reserves / 75.0) * 42.0 * (0.5 + 0.5 * nation.monetization)
    trade_coin = len(world.trade_partners_of(nation.id)) * (22.0 + nation.urban_free * 0.30) * nation.coin_purity

    domestic_gross_coin = (rural_coin + urban_coin + estate_coin + mine_coin) * tax_mult * (0.85 + 0.15 * nation.coin_purity) + trade_coin

    # Tribute flows (only active when both realms are alive and not at war)
    tribute_in = 0.0
    tribute_out = 0.0
    for trib_id, info in list(world.tributes.items()):
        overlord_id = info["overlord"]
        if not world.nations[trib_id].alive or not world.nations[overlord_id].alive or world.at_war(trib_id, overlord_id):
            del world.tributes[trib_id]
            continue
        if overlord_id == nation.id:
            tribute_in += info["amount"]
        elif trib_id == nation.id:
            tribute_out += info["amount"]

    gross_coin = domestic_gross_coin + tribute_in

    # Coinage policy (debasement = emergency silver/coin boost based on domestic minted revenue)
    debase_bonus = 0.0
    if p.coin_policy == "mild_debase":
        debase_bonus = max(0.0, domestic_gross_coin) * 0.18
        nation.coin_purity = _clamp(nation.coin_purity - 0.04, 0.40, 1.00)
        nation.stability = _clamp(nation.stability - 1.2, 0.0, 100.0)
        notes.append(f"Mild coin debasement raised {debase_bonus:.0f} {nation.currency_name} (purity now {nation.coin_purity*100:.0f}%).")
    elif p.coin_policy == "heavy_debase":
        debase_bonus = max(0.0, domestic_gross_coin) * 0.36
        nation.coin_purity = _clamp(nation.coin_purity - 0.09, 0.40, 1.00)
        nation.stability = _clamp(nation.stability - 3.5, 0.0, 100.0)
        notes.append(f"Heavy debasement flooded markets with base coin (+{debase_bonus:.0f}, purity {nation.coin_purity*100:.0f}%), angering merchants.")
    elif nation.coin_purity < 0.98:
        # Sound coinage gradually restores trust
        recoin_cost = 18.0
        if nation.treasury > recoin_cost * 2:
            nation.treasury -= recoin_cost
            nation.coin_purity = _clamp(nation.coin_purity + 0.03, 0.40, 1.00)

    # Expenditures
    army_coin = (nation.standing_troops / 1000.0) * doc.upkeep_coin_per_k + (deployed_troops / 1000.0) * 4.5
    fleet_coin = nation.fleet * 0.70
    capital_coin = g.capital * 0.48 * (1.25 if p.capital_stance == "expand" else (0.72 if p.capital_stance == "retrench" else 1.0))
    patronage_coin = PATRONAGE_COSTS.get(p.tech_patronage, 16.0)

    # Military reform ongoing cost
    reform_coin = 0.0
    if nation.reform_target_id and nation.reform_years_left > 0:
        target_doc = DOCTRINES[nation.reform_target_id]
        reform_coin = target_doc.reform_cost_coin / max(1, target_doc.reform_years)

    total_expenses = army_coin + fleet_coin + capital_coin + patronage_coin + reform_coin + tribute_out
    coin_net = gross_coin + debase_bonus - total_expenses
    nation.treasury += coin_net

    # Emergency grain import if deficit & coastal/trade partners & treasury available (uses this year's coin!)
    if grain_net < 0 and (nation.grain_stores + grain_net) < 15.0:
        partners = world.trade_partners_of(nation.id)
        if (partners or nation.is_coastal) and nation.treasury > 15.0:
            needed = min(75.0, abs(grain_net) + 15.0 - max(0.0, nation.grain_stores))
            import_price = 1.8 / max(0.55, nation.coin_purity)
            can_buy = min(needed, (nation.treasury * 0.70) / import_price)
            if can_buy > 2.0:
                cost = can_buy * import_price
                nation.treasury -= cost
                coin_net -= cost
                grain_net += can_buy
                notes.append(
                    f"Merchants imported {can_buy:.0f}k grain by sea/road for {cost:.0f} {nation.currency_name} to stave off hunger."
                )

    nation.grain_stores += grain_net
    nation.last_grain_net = round(grain_net, 1)

    # Excess grain above granary capacity spoils or is sold at market if monetized
    cap = nation.granary_capacity
    if nation.grain_stores > cap:
        overflow = nation.grain_stores - cap
        market_sale = overflow * nation.monetization * 1.15 * nation.coin_purity
        nation.treasury += market_sale
        coin_net += market_sale
        nation.grain_stores = cap

    nation.last_coin_net = round(coin_net, 1)

    # Famine check!
    famine = False
    if nation.grain_stores < 0:
        famine = True
        shortfall = abs(nation.grain_stores)
        nation.grain_stores = 0.0
        mortality = min(0.11, 0.025 + shortfall / max(80.0, nation.total_population * 2.5))
        nation.smallholders *= 1.0 - mortality * 0.95
        nation.urban_free *= 1.0 - mortality * 1.15
        nation.slaves *= 1.0 - mortality * 1.10
        nation.stability = _clamp(nation.stability - (6.0 + mortality * 65.0), 0.0, 100.0)
        nation.slave_unrest = _clamp(nation.slave_unrest + 7.5, 0.0, 100.0)
        notes.append(
            f"FAMINE! Granaries emptied; roughly {mortality * 100:.1f}% of the populace perished or fled, sparking unrest. "
            f"(Tip: check Food & Grain Breakdown in Domestic Policy / Ledger — buy grain, sign Trade Pacts, invest in farmlands, or cut army rations.)"
        )

    # Treasury insolvency & mercenary mutiny risk!
    if nation.treasury < 0:
        short = abs(nation.treasury)
        nation.treasury = 0.0
        nation.stability = _clamp(nation.stability - 4.5, 0.0, 100.0)
        nation.army_training = _clamp(nation.army_training - 4.0, 20.0, 100.0)
        if doc.mercenary_reliance >= 0.4 and nation.standing_troops > 0:
            deserted = min(nation.standing_troops, max(100, int(nation.standing_troops * 0.14)))
            nation.standing_troops = max(0, nation.standing_troops - deserted)
            notes.append(
                f"TREASURY EMPTY! Unpaid mercenaries deserted ({deserted:,} lost) and plundered border towns!"
            )
        else:
            notes.append(
                f"TREASURY DEFICIT ({short:.0f} {nation.currency_name} unpaid): Officials went unpaid and readiness slipped."
            )

    # ------------------------------------------------------------------
    # 5. SOCIAL DYNAMICS: SMALLHOLDERS vs ESTATES, SLAVERY & MONETIZATION
    # ------------------------------------------------------------------
    if not famine:
        growth = 0.011 + (0.005 if weather_mult >= 1.05 else 0.0) - (0.008 if active_wars > 0 else 0.0)
        nation.smallholders *= 1.0 + growth * (1.1 if p.land_policy == "favor_smallholders" else 0.9)
        nation.urban_free *= 1.0 + growth * 1.15
        nation.slaves *= 1.0 + growth * 0.55

    # Tax & land policy shifts between smallholders and large estates (late Roman Republic dynamic!)
    estate_shift = 0.0
    if p.land_policy == "favor_estates":
        estate_shift += 0.018
    elif p.land_policy == "favor_smallholders":
        estate_shift -= 0.016
        nation.stability = _clamp(nation.stability + 0.6, 0.0, 100.0)
    if p.tax_level in ("heavy", "punitive"):
        # Indebted smallholders sell farms to aristocratic estates and drift to cities!
        estate_shift += 0.012 if p.tax_level == "heavy" else 0.024
        displaced = nation.smallholders * (0.018 if p.tax_level == "heavy" else 0.032)
        nation.smallholders = max(8.0, nation.smallholders - displaced)
        nation.urban_free += displaced * 0.85
        nation.stability = _clamp(nation.stability - (1.8 if p.tax_level == "heavy" else 4.5), 0.0, 100.0)
    elif p.tax_level == "low":
        nation.stability = _clamp(nation.stability + 1.5, 0.0, 100.0)

    nation.estate_share = _clamp(nation.estate_share + estate_shift, 0.08, 0.78)

    # Slavery policy
    if p.slavery_policy == "expand_slavery":
        nation.slaves *= 1.028
        nation.slave_unrest = _clamp(nation.slave_unrest + 2.4, 0.0, 100.0)
    elif p.slavery_policy == "restrict_manumit":
        freed = nation.slaves * 0.045
        nation.slaves = max(2.0, nation.slaves - freed)
        nation.urban_free += freed * 0.55
        nation.smallholders += freed * 0.45
        nation.slave_unrest = _clamp(nation.slave_unrest - 3.0, 0.0, 100.0)
        if nation.estate_share > 0.45:
            nation.stability = _clamp(nation.stability - 1.2, 0.0, 100.0)  # Estate magnates grumble
    else:
        # Gradual drift of slave unrest based on slave ratio & military presence
        target_unrest = nation.slave_ratio * 58.0 + (8.0 if deployed_troops > nation.standing_troops * 0.6 else 0.0)
        nation.slave_unrest = _clamp(nation.slave_unrest + (target_unrest - nation.slave_unrest) * 0.14, 0.0, 100.0)

    # Gradual monetization drift (urbanization + trade + civic tech increase it; catabolic collapse reverses it!)
    target_monet = _clamp(
        0.15 + (nation.urban_free / max(1.0, nation.total_population)) * 0.65 + t.civic * 0.05 + len(world.trade_partners_of(nation.id)) * 0.04,
        0.12,
        0.82,
    )
    if g.collapse_stage >= 3:
        target_monet *= 0.75  # Re-localization & return to barter during catabolic collapse
    nation.monetization = _clamp(nation.monetization + (target_monet - nation.monetization) * 0.08, 0.10, 0.85)

    # ------------------------------------------------------------------
    # 6. SLOW TECHNOLOGY & INVENTION (With Slave-Economy Friction!)
    # ------------------------------------------------------------------
    if t.focus != "none":
        base_pts = {"none": 1.2, "modest": 6.5, "generous": 12.5}.get(p.tech_patronage, 6.5)
        # Urban craftsmen & philosophy schools help invention
        urban_bonus = (nation.urban_free / max(1.0, nation.total_population)) * 5.0 + t.philosophy * 1.5
        # Slave economy drag: cheap captive labor kills the incentive for labor-saving invention!
        slave_drag = 1.0 - _clamp((nation.slave_ratio - 0.15) * 0.95, 0.0, 0.52)
        # Catabolic collapse slows scholarship
        collapse_drag = 0.60 if g.collapse_stage >= 3 else 1.0
        noise = rng.uniform(0.82, 1.18)
        gain_pts = (base_pts + urban_bonus) * slave_drag * collapse_drag * noise

        prog_attr = f"{t.focus}_progress"
        lvl_attr = t.focus
        cur_lvl = getattr(t, lvl_attr)
        if cur_lvl < 5:
            new_prog = getattr(t, prog_attr) + gain_pts
            # Slave-economy social friction when pushing invention heavily in a slave/estate realm
            if p.tech_patronage == "generous" and nation.slave_ratio > 0.30 and nation.estate_share > 0.40:
                if rng.random() < 0.38:
                    nation.stability = _clamp(nation.stability - 2.8, 0.0, 100.0)
                    nation.slave_unrest = _clamp(nation.slave_unrest + 3.2, 0.0, 100.0)
                    notes.append(
                        "Slave-economy friction: Estate magnates and displaced laborers protested your patronage of labor-saving workshops."
                    )

            if new_prog >= 100.0:
                setattr(t, lvl_attr, cur_lvl + 1)
                setattr(t, prog_attr, new_prog - 100.0)
                nation.prestige = _clamp(nation.prestige + 4.0, 0.0, 100.0)
                tech_names = {
                    "agronomy": ["Heavy Iron Plows", "Three-Field Fallow", "Terraced Irrigation", "Selective Seed-Breeding", "Water-Lift Canals"],
                    "mechanics": ["Torsion Siege-Arms", "Water-Driven Mills", "Harbor Cranes & Winches", "Bellows Steel-Forging", "Precision Gearing"],
                    "civic": ["Standardized Weights", "Provincial Land Surveys", "Public Grain Banking", "Imperial Post Roads", "Chartered Guild Audits"],
                    "philosophy": ["Hippocratic Clinics", "Celestial Navigation", "Aqueduct Sanitation", "Botanical Treatises", "Natural Academies"],
                }
                discovery = tech_names[t.focus][min(cur_lvl, 4)]
                notes.append(f"BREAKTHROUGH! Scholars & craftsmen perfected {discovery} ({t.focus.title()} Lv.{cur_lvl + 1}).")
                if t.focus in ("agronomy", "mechanics") and nation.slave_ratio > 0.32:
                    nation.slave_unrest = _clamp(nation.slave_unrest + 5.0, 0.0, 100.0)
                    nation.stability = _clamp(nation.stability - 2.5, 0.0, 100.0)
                    notes.append(
                        "  -> Yet in a heavily enslaved economy, the new methods took hold slowly and stirred unrest among bound laborers and anxious landlords."
                    )
            else:
                setattr(t, prog_attr, round(new_prog, 1))

    # ------------------------------------------------------------------
    # 7. MILITARY REFORM PROGRESS
    # ------------------------------------------------------------------
    if nation.reform_target_id and nation.reform_years_left > 0:
        nation.reform_years_left -= 1
        # During reform, training is slightly disrupted
        nation.army_training = _clamp(nation.army_training - 1.5, 25.0, 100.0)
        if nation.reform_years_left <= 0:
            new_doc = DOCTRINES[nation.reform_target_id]
            nation.doctrine_id = new_doc.id
            nation.reform_target_id = None
            nation.army_training = _clamp((nation.army_training + new_doc.training_base) / 2.0 + 4.0, 35.0, 100.0)
            nation.prestige = _clamp(nation.prestige + 5.0, 0.0, 100.0)
            notes.append(f"MILITARY REFORM COMPLETE! Your forces now fight under the {new_doc.name} doctrine.")

    # Gentle stability drift toward baseline
    base_stab = 68.0 - nation.slave_unrest * 0.25 - g.collapse_stage * 4.5 + (6.0 if p.tax_level == "low" else 0.0)
    nation.stability = _clamp(nation.stability + (base_stab - nation.stability) * 0.10, 5.0, 100.0)

    return notes
