"""Climate cycles, weather, natural disasters, plagues, crop failures, and random events."""

from __future__ import annotations

import random

from kalyria.models import Nation, WorldState

CLIMATE_PHASES = [
    ("Temperate", 1.00, 0.42),
    ("Bountiful Wet", 1.12, 0.20),
    ("Arid Drift", 0.86, 0.20),
    ("Cool & Stormy", 0.91, 0.13),
    ("Volcanic Chill", 0.78, 0.05),
]


def _clamp(val: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, val))


def advance_climate(world: WorldState, rng: random.Random) -> str | None:
    """Tick multi-year climate cycles; returns a chronicle announcement on phase change."""
    world.climate_years_left -= 1
    if world.climate_years_left > 0:
        return None

    names = [c[0] for c in CLIMATE_PHASES]
    weights = [c[2] for c in CLIMATE_PHASES]
    new_phase = rng.choices(names, weights=weights, k=1)[0]
    world.climate_phase = new_phase
    world.climate_years_left = rng.randint(3, 6) if new_phase != "Volcanic Chill" else rng.randint(2, 3)

    blurbs = {
        "Temperate": "Climate settles into mild, temperate seasons across Kalyria.",
        "Bountiful Wet": "Gentle rains and warm springs usher in a Bountiful Wet spell across the continent.",
        "Arid Drift": "Hot southern winds dry the rivers—an Arid Drift settles over Kalyria!",
        "Cool & Stormy": "Bitter gales and short summers mark a Cool & Stormy turn across the Gulf of Saron.",
        "Volcanic Chill": "Distant volcanic ash dims the sun! A harsh Volcanic Chill grips Kalyria.",
    }
    return blurbs[new_phase]


def roll_regional_weather(nation: Nation, world: WorldState, rng: random.Random) -> tuple[str, float, str | None]:
    """Roll yearly weather for a nation. Returns (weather_name, harvest_multiplier, optional_event_note)."""
    climate_base = {name: mult for name, mult, _ in CLIMATE_PHASES}.get(world.climate_phase, 1.0)
    r = rng.random()
    note: str | None = None

    if world.climate_phase == "Arid Drift":
        if r < 0.30:
            return "Severe Drought", 0.68 * climate_base, f"Severe drought parched the fields of {nation.short_name}."
        if r < 0.62:
            return "Dry Spell", 0.85 * climate_base, None
        return "Normal", 0.98 * climate_base, None

    if world.climate_phase == "Cool & Stormy":
        if r < 0.22 and nation.is_coastal and nation.fleet > 4:
            lost = max(1, int(nation.fleet * rng.uniform(0.08, 0.18)))
            nation.fleet = max(0, nation.fleet - lost)
            note = f"Autumn gales wrecked {lost} warships off the coast of {nation.short_name}."
            return "Tempestuous Seas", 0.88 * climate_base, note
        if r < 0.45:
            return "Early Frost", 0.78 * climate_base, f"Early frost cut short the autumn harvest in {nation.short_name}."
        return "Cool & Damp", 0.94 * climate_base, None

    if world.climate_phase == "Volcanic Chill":
        if r < 0.45:
            return "Ash Summer", 0.70, f"Pale ash-veiled skies caused widespread crop failure in {nation.short_name}."
        return "Bitter Chill", 0.82, None

    if world.climate_phase == "Bountiful Wet":
        if r < 0.48:
            return "Bountiful Rains", 1.18, None
        if r < 0.60:
            return "Heavy Floods", 0.92, None
        return "Mild & Fair", 1.08, None

    # Temperate default
    if r < 0.12:
        return "Drought", 0.78, f"A dry summer shrank grain yields in {nation.short_name}."
    if r < 0.24:
        return "Bountiful Rains", 1.15, None
    if r < 0.32 and nation.is_coastal and nation.fleet > 6:
        lost = max(1, int(nation.fleet * 0.10))
        nation.fleet = max(0, nation.fleet - lost)
        note = f"Sudden squalls sank {lost} ships of {nation.short_name}."
        return "Stormy", 0.93, note
    return "Normal", 1.00, None


def roll_random_events(nation: Nation, world: WorldState, rng: random.Random) -> list[str]:
    """Trigger stochastic historical shocks: plagues, crop failures, earthquakes, floods, revolts, windfalls."""
    notes: list[str] = []
    if not nation.alive:
        return notes

    # Tick post-plague immunity cooldown
    if nation.plague_cooldown > 0:
        nation.plague_cooldown -= 1

    # 1. Plague risk (higher in dense urban/trade centers & wartime; softened by Philosophy/Medicine tech;
    #    3-year post-plague immunity prevents unfair back-to-back plagues!)
    urban_share = nation.urban_free / max(1.0, nation.total_population)
    trade_cnt = len(world.trade_partners_of(nation.id))
    at_war = len(world.enemies_of(nation.id)) > 0
    plague_chance = (
        0.012
        + urban_share * 0.028
        + trade_cnt * 0.006
        + (0.018 if at_war else 0.0)
        - nation.tech.philosophy * 0.009
    )
    if nation.plague_cooldown == 0 and rng.random() < max(0.005, plague_chance):
        med_mitigation = 1.0 - nation.tech.philosophy * 0.12
        loss = rng.uniform(0.05, 0.12) * med_mitigation
        nation.urban_free *= 1.0 - loss * 1.25
        nation.smallholders *= 1.0 - loss * 0.75
        nation.slaves *= 1.0 - loss * 1.15
        nation.standing_troops = max(0, int(nation.standing_troops * (1.0 - loss * 0.7)))
        nation.stability = _clamp(nation.stability - 8.0 * med_mitigation, 0.0, 100.0)
        nation.plague_cooldown = 3
        notes.append(
            f"PLAGUE in {nation.capital}! Pestilence swept crowded quarters, claiming ~{loss*100:.1f}% of the populace and shaking civic morale."
        )
        return notes  # At most one major catastrophe per nation per year

    # 2. Slave / Helot Uprising
    deployed = sum(c.troops_committed for c in world.campaigns if c.attacker_id == nation.id)
    garrison_thin = deployed > nation.standing_troops * 0.55
    revolt_chance = 0.0
    if nation.slave_unrest > 40.0 and nation.slave_ratio > 0.22:
        revolt_chance = (nation.slave_unrest - 36.0) / 170.0 + (0.12 if garrison_thin else 0.0)
    if rng.random() < revolt_chance:
        # Suppression costs troops, grain, and capital
        troop_loss = min(nation.standing_troops, max(0, int(nation.slaves * 28.0)))
        nation.standing_troops = max(0, nation.standing_troops - troop_loss)
        nation.slaves *= 0.90
        nation.grain_stores = max(0.0, nation.grain_stores - 28.0)
        cap_loss = min(3.5, max(0.0, nation.greer.capital - 12.0))
        nation.greer.capital -= cap_loss
        nation.greer.waste += cap_loss
        nation.stability = _clamp(nation.stability - 10.0, 0.0, 100.0)
        nation.slave_unrest = _clamp(nation.slave_unrest - 16.0, 5.0, 100.0)
        notes.append(
            f"SLAVE UPRISING! Bound laborers burned estates across {nation.short_name}; "
            f"putting down the rising cost {troop_loss:,} soldiers and ravaged granaries."
        )
        return notes

    # 3. Natural Disasters (Earthquake, River Flood, Locusts/Blight)
    disaster_roll = rng.random()
    if disaster_roll < 0.045:
        # Earthquake
        dmg_cap = min(max(0.0, nation.greer.capital - 12.0), rng.uniform(3.0, 7.5))
        nation.greer.capital -= dmg_cap
        nation.greer.waste += dmg_cap
        nation.fortifications = max(10.0, nation.fortifications - rng.uniform(6.0, 14.0))
        nation.stability = _clamp(nation.stability - 5.0, 0.0, 100.0)
        notes.append(
            f"EARTHQUAKE shook {nation.short_name}! City walls cracked and {dmg_cap:.1f} infrastructure collapsed into rubble."
        )
        return notes
    elif disaster_roll < 0.090:
        # Locusts / Crop Blight
        lost_grain = min(nation.grain_stores * 0.35, rng.uniform(18.0, 42.0))
        nation.grain_stores = max(0.0, nation.grain_stores - lost_grain)
        nation.greer.soil_fertility = max(15.0, nation.greer.soil_fertility - 3.0)
        notes.append(
            f"CROP BLIGHT & LOCUSTS struck {nation.short_name}, devouring {lost_grain:.0f}k of grain reserves!"
        )
        return notes
    elif disaster_roll < 0.130 and not nation.is_island:
        # Great River Flood (short-term damage, long-term soil gift!)
        nation.grain_stores = max(0.0, nation.grain_stores - 15.0)
        flood_loss = min(2.0, max(0.0, nation.greer.capital - 12.0))
        nation.greer.capital -= flood_loss
        nation.greer.waste += flood_loss
        nation.greer.soil_fertility = _clamp(nation.greer.soil_fertility + 8.5, 15.0, 120.0)
        notes.append(
            f"GREAT FLOOD inundated {nation.short_name}'s valleys—damaging dikes and stores, yet depositing rich silt (+8.5 soil fertility)!"
        )
        return notes

    # 4. Positive Windfalls (keeps the world lively and unpredictable)
    windfall_roll = rng.random()
    if windfall_roll < 0.045:
        seam = rng.uniform(12.0, 22.0)
        nation.greer.mine_reserves = _clamp(nation.greer.mine_reserves + seam, 0.0, 120.0)
        bonus_coin = rng.uniform(35.0, 70.0)
        nation.treasury += bonus_coin
        notes.append(
            f"NEW ORE VEIN struck in {nation.short_name}'s hills! (+{seam:.0f} mine reserves, +{bonus_coin:.0f} {nation.currency_name})."
        )
    elif windfall_roll < 0.085 and nation.attractiveness >= 7:
        migrants = rng.uniform(2.5, 6.0)
        nation.urban_free += migrants
        nation.prestige = _clamp(nation.prestige + 2.0, 0.0, 100.0)
        notes.append(
            f"Artisans and scholars migrated to renowned {nation.capital} (+{migrants:.1f}k urban craftsmen)."
        )

    return notes
