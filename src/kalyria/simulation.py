"""Annual simulation orchestrator, player actions, diplomacy, and JSON save/load."""

from __future__ import annotations

import json
import random
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Callable

from kalyria.ai import run_ai_diplomacy_and_campaigns, run_ai_domestic_policy
from kalyria.economy import run_annual_economy
from kalyria.events import advance_climate, roll_random_events, roll_regional_weather
from kalyria.military import (
    BattleResult,
    BattleRoundReport,
    BattleSideState,
    apply_battle_and_campaign_outcome,
    build_battle_events,
    call_defensive_allies,
    resolve_battle,
    run_deputy_capital_turn,
)
from kalyria.models import BattleEvent, Campaign, Deputy, General, Nation, WorldState
from kalyria.world_data import DOCTRINES


def _clamp(val: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, val))


@dataclass
class YearSummary:
    year: int
    climate_announcement: str | None = None
    deputy_report: list[str] = field(default_factory=list)
    player_notes: list[str] = field(default_factory=list)
    battle_notes: list[str] = field(default_factory=list)
    world_news: list[str] = field(default_factory=list)
    battle_results: list[BattleResult] = field(default_factory=list)


# ---------------------------------------------------------------------------
# Player Capital Actions
# ---------------------------------------------------------------------------

def recruit_troops(nation: Nation, amount: int) -> tuple[bool, str]:
    doc = DOCTRINES[nation.doctrine_id]
    max_pool = nation.max_levy_pool(doc)
    if amount <= 0:
        return False, "Amount must be positive."
    if nation.standing_troops + amount > max_pool:
        return False, f"Cannot exceed manpower/mercenary ceiling of {max_pool:,} soldiers."
    cost_coin = (amount / 1000.0) * (30.0 + doc.mercenary_reliance * 22.0)
    cost_grain = (amount / 1000.0) * 6.0
    if nation.treasury < cost_coin:
        return False, f"Need {cost_coin:.0f} {nation.currency_name} (have {nation.treasury:.0f})."
    if nation.grain_stores < cost_grain:
        return False, f"Need {cost_grain:.1f}k grain to equip and ration recruits."
    nation.treasury -= cost_coin
    nation.grain_stores -= cost_grain
    nation.standing_troops += amount
    # Fresh recruits dilute training slightly
    nation.army_training = _clamp(nation.army_training - (amount / max(1, nation.standing_troops)) * 8.0, 25.0, 100.0)
    return True, f"Raised {amount:,} troops for {cost_coin:.0f} {nation.currency_name} and {cost_grain:.1f}k grain."


def disband_troops(nation: Nation, world: WorldState, amount: int) -> tuple[bool, str]:
    deployed = sum(c.troops_committed for c in world.campaigns if c.attacker_id == nation.id)
    min_keep = deployed
    if amount <= 0 or nation.standing_troops - amount < min_keep:
        return False, f"Must keep at least {min_keep:,} troops (accounting for deployed campaigns)."
    nation.standing_troops -= amount
    return True, f"Disbanded {amount:,} soldiers back to their farms and workshops, easing annual upkeep."


def buy_grain(nation: Nation, world: WorldState, amount_k: float) -> tuple[bool, str]:
    """Purchase grain shipments on the maritime/overland market to fill granaries."""
    partners = world.trade_partners_of(nation.id)
    if not nation.is_coastal and not partners:
        return False, "No coastal ports or trade pacts available to import grain."
    if amount_k <= 0:
        return False, "Grain amount must be positive."
    room = max(0.0, nation.granary_capacity - nation.grain_stores)
    if room < 1.0:
        return False, f"Granaries are already full ({nation.grain_stores:.0f}/{nation.granary_capacity:.0f}k)."
    buy_amt = min(amount_k, room)
    base_price = 1.4 if len(partners) >= 2 else 1.6
    price_per_k = base_price / max(0.55, nation.coin_purity)
    cost = round(buy_amt * price_per_k, 1)
    if nation.treasury < cost:
        return (
            False,
            f"Need {cost:.0f} {nation.currency_name} to buy {buy_amt:.0f}k grain "
            f"(at {price_per_k:.2f}/k; have {nation.treasury:.0f}).",
        )
    nation.treasury -= cost
    nation.grain_stores += buy_amt
    return (
        True,
        f"Imported {buy_amt:.0f}k grain for {cost:.0f} {nation.currency_name} "
        f"(granaries now {nation.grain_stores:.0f}/{nation.granary_capacity:.0f}k).",
    )


def invest_in_agriculture(nation: Nation, world: WorldState | None = None) -> tuple[bool, str]:
    """Fund irrigation, terracing, and rural smallholder resettlement to boost domestic grain production."""
    if world is not None and "ag_invest" in world.turn_actions_used:
        return False, "You have already funded a farmland & irrigation project this year."
    if nation.greer.soil_fertility >= 110.0 and nation.smallholders >= nation.urban_free:
        return False, "Your farmlands are already richly cultivated and well-staffed."
    cost_coin = 50.0
    timber_cost = 2.0
    if nation.treasury < cost_coin:
        return False, f"Need {cost_coin:.0f} {nation.currency_name} for irrigation, plows, and land reclamation."
    if nation.greer.forests < 14.0 + timber_cost:
        return False, "Your forests are too depleted to supply timber for sluices, terraces, and farmsteads."

    nation.treasury -= cost_coin
    nation.greer.forests = max(12.0, nation.greer.forests - timber_cost)
    nation.greer.soil_fertility = _clamp(nation.greer.soil_fertility + 6.0, 15.0, 120.0)
    nation.greer.virgin_land = _clamp(nation.greer.virgin_land + 3.0, 0.0, 100.0)
    nation.greer.capital = _clamp(nation.greer.capital + 1.0, 12.0, 160.0)

    resettled_msg = ""
    if nation.urban_free > nation.smallholders:
        settled = min(4.0, (nation.urban_free - nation.smallholders) * 0.18)
        if settled >= 0.5:
            nation.urban_free -= settled
            nation.smallholders += settled
            resettled_msg = f", and settled {settled:.1f}k urban families onto new smallholding plots"

    if world is not None:
        world.turn_actions_used.append("ag_invest")

    return (
        True,
        f"Built terraces & irrigation ditches (-{cost_coin:.0f} {nation.currency_name}, -{timber_cost:.1f} forests): "
        f"soil fertility rose to {nation.greer.soil_fertility:.0f}/120{resettled_msg}.",
    )


def hold_civic_festival(nation: Nation, world: WorldState | None = None) -> tuple[bool, str]:
    """Sponsor public festivals, grain doles, and debt relief to restore civic stability."""
    if world is not None and "festival" in world.turn_actions_used:
        return False, "You have already held public festivals & debt relief this year."
    cost_coin = 55.0
    cost_grain = 12.0
    if nation.treasury < cost_coin:
        return False, f"Need {cost_coin:.0f} {nation.currency_name} for public festivals and relief."
    if nation.grain_stores < cost_grain:
        return False, f"Need {cost_grain:.0f}k grain for civic distributions (have {nation.grain_stores:.0f}k)."
    nation.treasury -= cost_coin
    nation.grain_stores -= cost_grain
    nation.stability = _clamp(nation.stability + 8.0, 0.0, 100.0)
    nation.slave_unrest = _clamp(nation.slave_unrest - 4.0, 0.0, 100.0)
    nation.prestige = _clamp(nation.prestige + 1.5, 0.0, 100.0)
    if world is not None:
        world.turn_actions_used.append("festival")
    return (
        True,
        f"Sponsored civic games & grain distributions (-{cost_coin:.0f} {nation.currency_name}, -{cost_grain:.0f}k grain): "
        f"Stability rose to {nation.stability:.0f}, Slave Unrest eased to {nation.slave_unrest:.0f}.",
    )


def build_warships(nation: Nation, count: int) -> tuple[bool, str]:
    if not nation.is_coastal:
        return False, "Landlocked realms cannot construct a war fleet."
    if count <= 0:
        return False, "Ship count must be positive."
    cost_coin = count * 16.0
    timber_cost = count * 0.55
    if nation.treasury < cost_coin:
        return False, f"Need {cost_coin:.0f} {nation.currency_name} to build {count} warships."
    if nation.greer.forests < 16.0 + timber_cost:
        return False, "Your forests are too depleted to fell enough ship timber!"
    nation.treasury -= cost_coin
    nation.greer.forests = max(12.0, nation.greer.forests - timber_cost)
    nation.fleet += count
    return True, f"Launched {count} triremes/warships (-{cost_coin:.0f} {nation.currency_name}, -{timber_cost:.1f} forests)."


def strengthen_fortifications(nation: Nation, world: WorldState | None = None) -> tuple[bool, str]:
    if world is not None and "fortify" in world.turn_actions_used:
        return False, "Your engineers have already completed a fortification project this year."
    if nation.fortifications >= 95.0:
        return False, "Your walls and border forts are already formidable."
    cost_coin = 45.0
    if nation.treasury < cost_coin:
        return False, f"Need {cost_coin:.0f} {nation.currency_name}."
    nation.treasury -= cost_coin
    nation.fortifications = _clamp(nation.fortifications + 10.0, 10.0, 100.0)
    nation.greer.capital = _clamp(nation.greer.capital + 1.5, 12.0, 160.0)
    if world is not None:
        world.turn_actions_used.append("fortify")
    return True, f"Fortifications reinforced to {nation.fortifications:.0f}/100 (adds slight ongoing maintenance)."


def drill_army(nation: Nation, world: WorldState | None = None) -> tuple[bool, str]:
    if world is not None and "drill" in world.turn_actions_used:
        return False, "Your army has already completed seasonal maneuvers this year."
    if nation.standing_troops <= 0:
        return False, "You have no standing troops to drill."
    cost_coin = 35.0
    if nation.treasury < cost_coin:
        return False, f"Need {cost_coin:.0f} {nation.currency_name} for maneuvers and drill."
    doc = DOCTRINES[nation.doctrine_id]
    cap = min(98.0, doc.training_base + 14.0)
    if nation.army_training >= cap:
        return False, f"Army training is already near doctrinal peak ({cap:.0f})."
    nation.treasury -= cost_coin
    nation.army_training = _clamp(nation.army_training + 6.5, 20.0, cap)
    if world is not None:
        world.turn_actions_used.append("drill")
    return True, f"Conducted seasonal maneuvers! Army training rose to {nation.army_training:.0f}/100."


def start_military_reform(nation: Nation, target_doctrine_id: str) -> tuple[bool, str]:
    if target_doctrine_id not in DOCTRINES:
        return False, "Unknown military doctrine."
    if target_doctrine_id == nation.doctrine_id:
        return False, "Your army already follows that doctrine."
    if nation.reform_target_id:
        return False, f"Already reforming toward {DOCTRINES[nation.reform_target_id].name} ({nation.reform_years_left} yrs left)."
    doc = DOCTRINES[target_doctrine_id]
    upfront = doc.reform_cost_coin * 0.25
    if nation.treasury < upfront:
        return False, f"Need {upfront:.0f} {nation.currency_name} upfront to begin reforms (total {doc.reform_cost_coin:.0f} over {doc.reform_years} years)."
    nation.treasury -= upfront
    nation.reform_target_id = target_doctrine_id
    nation.reform_years_left = doc.reform_years
    nation.stability = _clamp(nation.stability - 4.0, 0.0, 100.0)
    return (
        True,
        f"Initiated sweeping military reform toward {doc.name} ({doc.reform_years} years, {doc.reform_cost_coin:.0f} total coin). "
        f"Old officers grumble (-4 stability).",
    )


DEPUTY_CANDIDATE_POOL = [
    ("Diodoros", "Cautious Steward", 8),
    ("Praxiteles", "Scholarly Patron", 7),
    ("Kriton", "Populist Reformer", 7),
    ("Kleon", "Warhawk", 7),
    ("Megakles", "Ambitious Oligarch", 6),
    ("Sostratos", "Cautious Steward", 6),
]

GENERAL_CANDIDATE_POOL = [
    ("Thrasyboulos", "Tactician", 8),
    ("Brasidas", "Aggressive", 8),
    ("Fabius Kalyros", "Cautious", 8),
    ("Demetrios", "Siegecraft", 7),
    ("Xanthippos", "Inspirational", 7),
    ("Gylippos", "Tactician", 7),
]


def appoint_new_deputy(nation: Nation, idx: int) -> tuple[bool, str]:
    if not (0 <= idx < len(DEPUTY_CANDIDATE_POOL)):
        return False, "Invalid candidate."
    cost = 30.0
    if nation.treasury < cost:
        return False, f"Need {cost:.0f} {nation.currency_name} for transition and patronage."
    name, pers, comp = DEPUTY_CANDIDATE_POOL[idx]
    nation.treasury -= cost
    nation.deputy = Deputy(name=name, title=nation.deputy.title, competence=comp, personality=pers)
    return True, f"Appointed {nation.deputy.title} {name} ({pers}, Skill {comp}/10)."


def appoint_new_general(nation: Nation, idx: int) -> tuple[bool, str]:
    if not (0 <= idx < len(GENERAL_CANDIDATE_POOL)):
        return False, "Invalid candidate."
    cost = 35.0
    if nation.treasury < cost:
        return False, f"Need {cost:.0f} {nation.currency_name} to commission a new commander."
    name, trait, comp = GENERAL_CANDIDATE_POOL[idx]
    nation.treasury -= cost
    nation.general = General(name=name, competence=comp, trait=trait)
    return True, f"Commissioned General {name} ({trait}, Skill {comp}/10)."


# ---------------------------------------------------------------------------
# Diplomacy Actions
# ---------------------------------------------------------------------------

def evaluate_peace_willingness(
    world: WorldState,
    player_id: str,
    target_id: str,
    indemnity: float = 0.0,
) -> dict[str, Any]:
    """Compute transparent peace negotiation score, reasons for resistance, and required war indemnity."""
    player = world.nations[player_id]
    target = world.nations[target_id]
    rel = world.relations[player_id][target_id]

    military_factor = (player.standing_troops - target.standing_troops) / 350.0
    exhaustion_factor = (
        target.greer.collapse_stage * 10.0
        + (65.0 - target.stability) * 0.7
        + (10.0 if target.grain_stores < 25.0 else 0.0)
    )
    prestige_factor = (player.prestige - target.prestige) * 0.25
    relation_factor = rel * 0.25
    indemnity_bonus = indemnity * 0.22

    white_score = military_factor + exhaustion_factor + prestige_factor + relation_factor
    total_score = white_score + indemnity_bonus

    reasons: list[str] = []
    if military_factor < -3.0:
        reasons.append(f"stronger enemy army ({target.standing_troops:,} vs {player.standing_troops:,})")
    if relation_factor < -4.0:
        reasons.append(f"bitter wartime relations ({rel:+d})")
    if exhaustion_factor < -2.0:
        reasons.append(f"high enemy stability ({target.stability:.0f}) and low war exhaustion")
    if prestige_factor < -4.0:
        reasons.append("higher enemy prestige")

    required_indemnity = 0.0
    if white_score < 0.0:
        required_indemnity = min(400.0, round(max(60.0, (-white_score + 3.0) * 5.0)))

    return {
        "score": round(total_score, 1),
        "white_score": round(white_score, 1),
        "military_factor": round(military_factor, 1),
        "exhaustion_factor": round(exhaustion_factor, 1),
        "prestige_factor": round(prestige_factor, 1),
        "relation_factor": round(relation_factor, 1),
        "indemnity_bonus": round(indemnity_bonus, 1),
        "required_indemnity": required_indemnity,
        "reasons": reasons,
    }


PRISONER_EXCHANGE_MODES: dict[str, dict[str, str]] = {
    "equal_military": {
        "name": "Equal-Number Military Exchange",
        "desc": "Swap an equal number of captured soldiers 1-for-1 (fair even during war).",
    },
    "equal_civilian": {
        "name": "Equal-Number Civilian Exchange",
        "desc": "Swap an equal number of raided civilian captives 1-for-1.",
    },
    "all_military": {
        "name": "All-for-All Military Exchange",
        "desc": "Both sides return every captured soldier they hold.",
    },
    "all_civilian": {
        "name": "All-for-All Civilian Exchange",
        "desc": "Both sides return every raided civilian captive they hold.",
    },
    "all_both": {
        "name": "All-for-All Exchange (Military & Civilian)",
        "desc": "Both sides release all captured soldiers AND all raided civilians together.",
    },
}


def evaluate_prisoner_exchange(
    world: WorldState,
    player_id: str,
    target_id: str,
    mode: str,
) -> dict[str, Any]:
    """Evaluate a proposed prisoner exchange between player_id and target_id."""
    target = world.nations[target_id]
    p_holds_mil = world.get_military_prisoners(player_id, target_id)
    t_holds_mil = world.get_military_prisoners(target_id, player_id)
    p_holds_civ = world.get_civilian_captives(player_id, target_id)
    t_holds_civ = world.get_civilian_captives(target_id, player_id)

    mil_to_player = 0
    mil_to_target = 0
    civ_to_player = 0.0
    civ_to_target = 0.0

    if mode == "equal_military":
        swap = min(p_holds_mil, t_holds_mil)
        mil_to_player = swap
        mil_to_target = swap
    elif mode == "equal_civilian":
        swap_c = round(min(p_holds_civ, t_holds_civ), 2)
        civ_to_player = swap_c
        civ_to_target = swap_c
    elif mode == "all_military":
        mil_to_player = t_holds_mil
        mil_to_target = p_holds_mil
    elif mode == "all_civilian":
        civ_to_player = round(t_holds_civ, 2)
        civ_to_target = round(p_holds_civ, 2)
    elif mode == "all_both":
        mil_to_player = t_holds_mil
        mil_to_target = p_holds_mil
        civ_to_player = round(t_holds_civ, 2)
        civ_to_target = round(p_holds_civ, 2)

    has_anything = (mil_to_player + mil_to_target) > 0 or (civ_to_player + civ_to_target) > 0.01
    if not has_anything:
        return {
            "possible": False,
            "accepted": False,
            "mil_to_player": 0,
            "mil_to_target": 0,
            "civ_to_player": 0.0,
            "civ_to_target": 0.0,
            "reason": "no eligible prisoners held for this exchange type",
        }

    rel = world.relations[player_id][target_id]
    # Compare value target receives vs value target gives up (500 soldiers ~ 1.0k civilians)
    target_gain = mil_to_target / 500.0 + civ_to_target
    target_give = mil_to_player / 500.0 + civ_to_player

    if mode in ("equal_military", "equal_civilian"):
        # Strictly 1-for-1 exchanges are mutually fair and almost always accepted!
        accepted = True
        reason = "equal 1-for-1 exchange"
    else:
        # All-for-all: target accepts readily if getting at least ~85% of what it releases,
        # or if relations are warm / target is desperate for manpower/stability.
        if target_give <= 0.001 or target_gain >= target_give * 0.85:
            accepted = True
            reason = "favorable or balanced exchange"
        else:
            gap = target_give - target_gain
            score = (
                rel * 0.45
                + (target.friendliness - 5) * 3.0
                + (12.0 if target.standing_troops < 3000 and mil_to_target > 0 else 0.0)
                + (10.0 if target.greer.collapse_stage >= 2 else 0.0)
                - gap * 18.0
                - (12.0 if world.at_war(player_id, target_id) else 0.0)
            )
            accepted = score >= 0.0
            reason = (
                "diplomatic goodwill bridged the gap"
                if accepted
                else "they hold far more of your captives than you hold of theirs"
            )

    return {
        "possible": True,
        "accepted": accepted,
        "mil_to_player": mil_to_player,
        "mil_to_target": mil_to_target,
        "civ_to_player": civ_to_player,
        "civ_to_target": civ_to_target,
        "reason": reason,
    }


def prisoner_exchange_action(
    world: WorldState,
    target_id: str,
    mode: str,
    rng: random.Random,
) -> tuple[bool, str]:
    """Propose a prisoner exchange (equal military, equal civilian, all military, all civilian, or all both)."""
    player = world.nations[world.player_id]
    target = world.nations[target_id]
    if not target.alive:
        return False, f"{target.short_name} is no longer active."
    if mode not in PRISONER_EXCHANGE_MODES:
        return False, "Unknown prisoner exchange mode."

    exch_key = f"exchange:{target_id}"
    if exch_key in world.turn_actions_used:
        return False, f"You have already negotiated a prisoner exchange with {target.short_name} this year."

    info = evaluate_prisoner_exchange(world, player.id, target_id, mode)
    if not info["possible"]:
        return False, f"Cannot propose {PRISONER_EXCHANGE_MODES[mode]['name']}: {info['reason']}."

    if not info["accepted"]:
        return (
            False,
            f"{target.short_name} declined the {PRISONER_EXCHANGE_MODES[mode]['name']} ({info['reason']}). "
            f"Consider an equal-number exchange or offering both military and civilian captives together.",
        )

    world.turn_actions_used.append(exch_key)
    all_mil = mode in ("all_military", "all_both")
    all_civ = mode in ("all_civilian", "all_both")
    got_mil = world.release_military_prisoners(target_id, player.id, None if all_mil else info["mil_to_player"]) if info["mil_to_player"] > 0 else 0
    gave_mil = world.release_military_prisoners(player.id, target_id, None if all_mil else info["mil_to_target"]) if info["mil_to_target"] > 0 else 0
    got_civ = world.release_civilian_captives(target_id, player.id, None if all_civ else info["civ_to_player"]) if info["civ_to_player"] > 0 else 0.0
    gave_civ = world.release_civilian_captives(player.id, target_id, None if all_civ else info["civ_to_target"]) if info["civ_to_target"] > 0 else 0.0

    rel = world.relations[player.id][target_id]
    new_rel = int(_clamp(rel + 4, -100, 100))
    world.relations[player.id][target_id] = new_rel
    world.relations[target_id][player.id] = new_rel

    got_parts: list[str] = []
    if got_mil > 0:
        got_parts.append(f"{got_mil:,} soldiers")
    if got_civ > 0.0:
        got_parts.append(f"{got_civ:.1f}k civilians")
    gave_parts: list[str] = []
    if gave_mil > 0:
        gave_parts.append(f"{gave_mil:,} soldiers")
    if gave_civ > 0.0:
        gave_parts.append(f"{gave_civ:.1f}k civilians")

    got_str = " and ".join(got_parts) if got_parts else "none"
    gave_str = " and ".join(gave_parts) if gave_parts else "none"
    summary = (
        f"PRISONER EXCHANGE COMPLETE with {target.short_name}! "
        f"{player.short_name} recovered {got_str}; {target.short_name} recovered {gave_str} (relations +4)."
    )
    world.chronicle.append(f"Year {world.year}: {summary}")
    return True, summary


def _conclude_peace(world: WorldState, player: Nation, target: Nation, pair: list[str]) -> str:
    if pair in world.wars:
        world.wars.remove(pair)
    world.set_truce(player.id, target.id, 4)
    world.campaigns = [c for c in world.campaigns if {c.attacker_id, c.defender_id} != {player.id, target.id}]
    if player.ruler_location != "capital" and not any(c.id == player.ruler_location for c in world.campaigns):
        player.ruler_location = "capital"
    rel = world.relations[player.id][target.id]
    new_rel = int(_clamp(rel + 15, -100, 100))
    world.relations[player.id][target.id] = new_rel
    world.relations[target.id][player.id] = new_rel

    # Return all prisoners on both sides when peace is declared!
    returned = world.return_all_prisoners_between(player.id, target.id)
    p_parts: list[str] = []
    if returned["mil_to_a"] > 0:
        p_parts.append(f"{returned['mil_to_a']:,} soldiers")
    if returned["civ_to_a"] > 0.0:
        p_parts.append(f"{returned['civ_to_a']:.1f}k civilians")
    t_parts: list[str] = []
    if returned["mil_to_b"] > 0:
        t_parts.append(f"{returned['mil_to_b']:,} soldiers")
    if returned["civ_to_b"] > 0.0:
        t_parts.append(f"{returned['civ_to_b']:.1f}k civilians")
    if not p_parts and not t_parts:
        return ""
    return (
        f" All prisoners returned on both sides "
        f"({player.short_name} recovered {' & '.join(p_parts) or 'none'}; "
        f"{target.short_name} recovered {' & '.join(t_parts) or 'none'})."
    )


def diplomacy_action(world: WorldState, target_id: str, action: str, rng: random.Random) -> tuple[bool, str]:
    player = world.nations[world.player_id]
    target = world.nations[target_id]
    if not target.alive:
        return False, f"{target.short_name} is no longer active."

    rel = world.relations[player.id][target_id]
    pair = world.pair_key(player.id, target_id)

    if action == "gift":
        gift_key = f"gift:{target_id}"
        if gift_key in world.turn_actions_used:
            return False, f"You have already sent diplomatic envoys with gifts to {target.short_name} this year."
        cost = 40.0
        if player.treasury < cost:
            return False, f"Need {cost:.0f} {player.currency_name} for diplomatic gifts."
        player.treasury -= cost
        target.treasury += cost * 0.8
        world.turn_actions_used.append(gift_key)
        if world.at_war(player.id, target_id):
            gain = 4 + (target.friendliness // 4)
            world.relations[player.id][target_id] = int(_clamp(rel + gain, -100, 100))
            world.relations[target_id][player.id] = world.relations[player.id][target_id]
            return (
                True,
                f"Wartime appeasement gifts delivered to {target.capital} (relations +{gain}, now {world.relations[player.id][target_id]:+d}). "
                f"While war rages, gifts only slowly thaw hostility—peace also depends on army balance, enemy exhaustion, or a War Indemnity.",
            )
        gain = 14 + (target.friendliness // 2)
        world.relations[player.id][target_id] = int(_clamp(rel + gain, -100, 100))
        world.relations[target_id][player.id] = world.relations[player.id][target_id]
        return True, f"Envoys delivered lavish gifts to {target.capital} (relations +{gain}, now {world.relations[player.id][target_id]:+d})."

    if action == "trade":
        if world.at_war(player.id, target_id):
            return False, "Cannot sign a trade pact while at war."
        if world.has_trade_pact(player.id, target_id):
            return False, "A trade pact is already active."
        threshold = 12 - target.friendliness + (10 if target.id == "kratos" else 0)
        if rel >= threshold or rng.random() < (rel - threshold + 25) / 50.0:
            world.trade_pacts.append(pair)
            world.relations[player.id][target_id] = int(_clamp(rel + 10, -100, 100))
            world.relations[target_id][player.id] = world.relations[player.id][target_id]
            return True, f"{target.name} agreed to a Trade Pact! Merchants now ply routes between your realms (bringing coin & grain)."
        return False, f"{target.short_name} declined our trade overture (relations: {rel:+d}; try sending gifts first)."

    if action == "alliance":
        if world.at_war(player.id, target_id):
            return False, "Cannot ally while at war."
        if world.is_allied(player.id, target_id):
            return False, "Already allied."
        if rel >= 35:
            world.alliances.append(pair)
            world.relations[player.id][target_id] = int(_clamp(rel + 12, -100, 100))
            world.relations[target_id][player.id] = world.relations[player.id][target_id]
            return True, f"DEFENSIVE ALLIANCE FORGED with {target.name}! They will deter rivals and join your defense if attacked."
        return False, f"{target.short_name} does not trust us enough for an alliance (need relations >= 35, current {rel:+d})."

    if action == "declare_war":
        if world.at_war(player.id, target_id):
            return False, "Already at war!"
        truce_left = world.truce_years(player.id, target_id)
        if truce_left > 0:
            return False, f"Cannot declare war on {target.short_name}: a Peace Truce holds for {truce_left} more year(s)."
        if pair in world.trade_pacts:
            world.trade_pacts.remove(pair)
        if pair in world.alliances:
            world.alliances.remove(pair)
            player.prestige = _clamp(player.prestige - 10.0, 0.0, 100.0)
        for tid in (player.id, target_id):
            if tid in world.tributes and world.tributes[tid]["overlord"] in (player.id, target_id):
                del world.tributes[tid]
        world.wars.append(pair)
        new_rel = int(_clamp(min(-40, rel - 60), -100, 100))
        world.relations[player.id][target_id] = new_rel
        world.relations[target_id][player.id] = new_rel
        world.chronicle.append(f"Year {world.year}: {player.name} declared war on {target.name}.")
        ally_msgs = call_defensive_allies(world, player.id, target_id)
        for am in ally_msgs:
            world.chronicle.append(f"Year {world.year}: {am}")
        ally_suffix = (" " + " ".join(ally_msgs)) if ally_msgs else ""
        return True, f"War declared upon {target.name} (relations plunged to {new_rel:+d})! You may now launch campaigns from the Military menu.{ally_suffix}"

    if action == "peace":
        if not world.at_war(player.id, target_id):
            return False, "You are not at war with them."
        info = evaluate_peace_willingness(world, player.id, target_id)
        score = info["score"]
        accepted = score >= 0.0 or (score >= -8.0 and rng.random() < (score + 10.0) / 25.0)
        if accepted:
            prisoner_note = _conclude_peace(world, player, target, pair)
            world.chronicle.append(
                f"Year {world.year}: Peace concluded between {player.short_name} and {target.short_name} (4-yr truce).{prisoner_note}"
            )
            return True, f"PEACE TREATY signed with {target.name} (4-year truce)! Armies stand down.{prisoner_note}"
        reason_str = "; ".join(info["reasons"]) if info["reasons"] else "they believe they can still win more"
        indemnity_hint = (
            f" Offering a War Indemnity of {info['required_indemnity']:.0f} {player.currency_name} would secure peace."
            if info["required_indemnity"] > 0
            else ""
        )
        return (
            False,
            f"{target.short_name} rejected white peace (peace score {score:+.1f}, need >= 0): {reason_str}.{indemnity_hint}",
        )

    if action == "peace_indemnity":
        if not world.at_war(player.id, target_id):
            return False, "You are not at war with them."
        info = evaluate_peace_willingness(world, player.id, target_id)
        cost = max(60.0, float(info["required_indemnity"]))
        if player.treasury < cost:
            return (
                False,
                f"{target.short_name} demands {cost:.0f} {player.currency_name} in war indemnity to lay down arms "
                f"(you have {player.treasury:.0f}).",
            )
        player.treasury -= cost
        target.treasury += cost
        prisoner_note = _conclude_peace(world, player, target, pair)
        world.chronicle.append(
            f"Year {world.year}: {player.short_name} paid {cost:.0f} {player.currency_name} war indemnity for peace with {target.short_name} (4-yr truce).{prisoner_note}"
        )
        return (
            True,
            f"PEACE BOUGHT WITH INDEMNITY! Paid {cost:.0f} {player.currency_name} to {target.name} (4-year truce); armies stand down.{prisoner_note}",
        )

    return False, "Unknown diplomatic action."


# ---------------------------------------------------------------------------
# Full Annual Turn Simulation
# ---------------------------------------------------------------------------

def simulate_year(
    world: WorldState,
    visit_prompt_fn: Callable[[BattleEvent, Campaign], bool] | None = None,
    tactic_chooser_fn: Callable[[BattleSideState, BattleSideState, str, int, list[BattleRoundReport]], str] | None = None,
    post_visit_stay_fn: Callable[[Campaign], bool] | None = None,
    deputy_already_ran: bool = False,
    battle_announce_fn: Callable[[BattleEvent, Campaign], None] | None = None,
    pre_battle_brief_fn: Callable[[str, str], None] | None = None,
    transit_prompt_fn: Callable[[str, str, int, bool], bool] | None = None,
) -> YearSummary:
    """
    Advance the entire world by 1 year:
    1. If player is away from capital (and deputy hasn't already run this turn), deputy makes choices.
    2. Climate shifts & weather rolls.
    3. AI domestic policy, diplomacy, and campaign launches.
    4. Active campaign battles resolve (announcing invasions/surprise attacks and offering player visit/command!).
    5. Greer economy, agriculture, coin, society, tech, and random events run for every nation.
    6. Tick truces, reset per-turn action limits, advance year counter, and check endgame milestones.
    """
    rng = random.Random(world.rng_seed + world.year * 7919)
    summary = YearSummary(year=world.year)
    player = world.nations[world.player_id]
    was_returning_at_start = player.ruler_location == "returning"

    # 1. Deputy turn if ruler is away and CLI didn't already run it before showing camp menu
    if player.ruler_location != "capital" and not deputy_already_ran:
        summary.deputy_report = run_deputy_capital_turn(player, world, rng)

    # 2. Climate cycle
    climate_msg = advance_climate(world, rng)
    if climate_msg:
        summary.climate_announcement = climate_msg
        world.chronicle.append(f"Year {world.year}: {climate_msg}")

    # 3. AI policies & diplomacy/campaigns
    for nid, nation in world.nations.items():
        if nid != world.player_id and nation.alive:
            ai_notes = run_ai_domestic_policy(nation, world, rng)
            summary.world_news.extend(ai_notes)
    diplo_notes = run_ai_diplomacy_and_campaigns(world, rng, transit_prompt_fn=transit_prompt_fn)
    for note in diplo_notes:
        if (player.name in note or player.short_name in note) and any(
            k in note
            for k in (
                "WAR DECLARED",
                "SURPRISE ATTACK",
                "ALLIANCE HONORED",
                "ALLIANCE BROKEN",
                "ALLIANCE UNDERMINED",
                "PASSAGE GRANTED",
                "PASSAGE DENIED",
                "PASSAGE BLOCKED",
                "PASSAGE FORCED",
                "dispatched",
            )
        ):
            summary.player_notes.append(note)
            if any(
                k in note
                for k in (
                    "WAR DECLARED",
                    "SURPRISE ATTACK",
                    "ALLIANCE HONORED",
                    "ALLIANCE BROKEN",
                    "ALLIANCE UNDERMINED",
                    "PASSAGE FORCED",
                )
            ):
                world.chronicle.append(f"Year {world.year}: {note}")
        else:
            summary.world_news.append(note)

    # 4. Resolve Battles for all active campaigns
    battle_pairs = build_battle_events(world)
    ruler_busy_this_season = player.ruler_location != "capital"
    for camp, ev in battle_pairs:
        if camp not in world.campaigns or not world.at_war(camp.attacker_id, camp.defender_id):
            continue
        if battle_announce_fn is not None and ev.is_player_involved and (ev.player_side == "defender" or ev.is_surprise_attack):
            battle_announce_fn(ev, camp)

        player_visits = False
        # Can only ride out to visit a battlefield if in the capital and not already fighting another front this season!
        can_visit = (
            ev.is_player_involved
            and not ev.player_already_present
            and ev.complicated
            and player.ruler_location == "capital"
            and not ruler_busy_this_season
            and visit_prompt_fn is not None
        )
        if can_visit:
            player_visits = visit_prompt_fn(ev, camp)
        if ev.is_player_involved and (ev.player_already_present or player_visits):
            ruler_busy_this_season = True

        result = resolve_battle(
            world=world,
            event=ev,
            rng=rng,
            player_visits=player_visits,
            tactic_chooser=tactic_chooser_fn if ev.is_player_involved else None,
            pre_battle_brief_fn=pre_battle_brief_fn if ev.is_player_involved else None,
        )
        summary.battle_results.append(result)

        outcome_notes = apply_battle_and_campaign_outcome(world, camp, result, rng)
        if ev.is_player_involved:
            summary.battle_notes.extend(outcome_notes)
            world.chronicle.append(f"Year {world.year}: {result.summary}")
        else:
            summary.world_news.append(result.summary)

        # Handle ruler return/stay after visiting a distant battlefield
        if player_visits and ev.player_side == "attacker" and camp.distance_years >= 2:
            if camp in world.campaigns and post_visit_stay_fn is not None and post_visit_stay_fn(camp):
                camp.ruler_present = True
                player.ruler_location = camp.id
                summary.player_notes.append(
                    f"You chose to remain in the field camp with campaign {camp.id}; "
                    f"{player.deputy.title} {player.deputy.name} will govern {player.capital} next spring."
                )
            else:
                # Visiting a distant front still takes time to return home
                player.ruler_location = "returning"
                summary.player_notes.append(
                    f"Having ridden out to the distant front in {world.nations[camp.defender_id].short_name}, "
                    f"you will still be on the return road when next year's council convenes!"
                )

    # If ruler began this year on the return journey home, they arrive in the capital by winter
    if was_returning_at_start and player.ruler_location == "returning":
        player.ruler_location = "capital"
        summary.player_notes.append(
            f"You completed the journey home and re-entered {player.capital} in time for next spring's council."
        )

    # 5. Run economy, Greer catabolic collapse, weather, and random events for all nations
    for nid, nation in world.nations.items():
        if not nation.alive:
            continue
        w_name, w_mult, w_note = roll_regional_weather(nation, world, rng)
        econ_notes = run_annual_economy(nation, world, rng, weather_mult=w_mult, weather_name=w_name)
        evt_notes = roll_random_events(nation, world, rng)

        all_n_notes = ([w_note] if w_note else []) + econ_notes + evt_notes
        if nid == world.player_id:
            summary.player_notes.extend(all_n_notes)
            for n_line in all_n_notes:
                if any(k in n_line for k in ("SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "BREAKTHROUGH", "REFORM COMPLETE")):
                    world.chronicle.append(f"Year {world.year}: {n_line}")
        else:
            # Share major competitor news with the world
            for n_line in all_n_notes:
                if any(k in n_line for k in ("SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE")):
                    summary.world_news.append(f"[{nation.short_name}] {n_line}")

        # Check extreme societal collapse / extinction
        if nation.total_population < 12.0 or (nation.provinces <= 0):
            nation.alive = False
            # Release any military or civilian prisoners held by the collapsed realm back to living homes
            for orig_id in list(world.military_prisoners.get(nid, {}).keys()):
                world.release_military_prisoners(nid, orig_id)
            for orig_id in list(world.civilian_captives.get(nid, {}).keys()):
                world.release_civilian_captives(nid, orig_id)
            msg = f"{nation.name} has fractured into scattered villages and vanished as a great power!"
            world.chronicle.append(f"Year {world.year}: {msg}")
            if nid == world.player_id:
                world.game_over = True
                summary.player_notes.append(msg)
            else:
                summary.world_news.append(msg)

    # Tick peace truces, alliance strain timers, and clear per-turn seasonal action limits
    for tkey in list(world.truces.keys()):
        world.truces[tkey] -= 1
        if world.truces[tkey] <= 0:
            del world.truces[tkey]
    for akey in list(world.undermined_alliances.keys()):
        world.undermined_alliances[akey] -= 1
        if world.undermined_alliances[akey] <= 0:
            del world.undermined_alliances[akey]
    world.turn_actions_used.clear()

    # Advance year
    world.year += 1
    if not world.endless_mode and world.year > world.max_years:
        world.game_over = True

    return summary


# ---------------------------------------------------------------------------
# Save / Load JSON
# ---------------------------------------------------------------------------

def save_world(world: WorldState, filepath: str | Path) -> Path:
    path = Path(filepath)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(world.to_dict(), indent=2), encoding="utf-8")
    return path


def load_world(filepath: str | Path) -> WorldState:
    path = Path(filepath)
    data = json.loads(path.read_text(encoding="utf-8"))
    return WorldState.from_dict(data)
