"""Covert operations, sabotage, and alliance subversion for Kalyria."""

from __future__ import annotations

import random
from typing import Any

from kalyria.military import call_defensive_allies
from kalyria.models import WorldState


def _clamp(val: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, val))


COVERT_OPS: dict[str, dict[str, Any]] = {
    "sabotage_forts": {
        "name": "Sabotage Fortifications",
        "cost": 65.0,
        "base_success": 0.62,
        "base_detect": 0.28,
        "desc": "Bribe gatekeepers & undermine walls/towers (-10 to -18 Forts, -1.5 Capital).",
    },
    "sabotage_fleet": {
        "name": "Burn Dockyards & Fleet",
        "cost": 85.0,
        "base_success": 0.56,
        "base_detect": 0.34,
        "desc": "Torch harbor slipways & warships (destroys 15-28% of fleet, -2.0 Forests).",
    },
    "sabotage_barracks": {
        "name": "Sabotage Barracks & Stores",
        "cost": 75.0,
        "base_success": 0.58,
        "base_detect": 0.32,
        "desc": "Ruin camp rations, taint wells & spur desertion (-6 to -11 Train, -4 to -9% Troops, -10 to -22k Grain).",
    },
    "sabotage_infra": {
        "name": "Sabotage Civic Infrastructure",
        "cost": 90.0,
        "base_success": 0.55,
        "base_detect": 0.35,
        "desc": "Breach canals, burn granaries & smash roads (-3.5 to -6.5 Capital into Waste, -4 to -7 Stability).",
    },
    "foment_unrest": {
        "name": "Foment Domestic Unrest",
        "cost": 60.0,
        "base_success": 0.66,
        "base_detect": 0.26,
        "desc": "Fund rival factions, agitators & restive laborers (-7 to -12 Stability, +8 to +15 Slave Unrest).",
    },
    "undermine_alliance": {
        "name": "Undermine Foreign Alliance / Ties",
        "cost": 80.0,
        "base_success": 0.64,
        "base_detect": 0.30,
        "desc": "Plant forged letters & stir public opposition against a rival's ally/partner (strains or shatters alliances).",
    },
}


def eligible_third_parties(world: WorldState, player_id: str, target_id: str) -> list[tuple[str, str]]:
    """Return (nation_id, tie_label) for third nations that share an alliance, trade pact, or warm ties with target."""
    res: list[tuple[str, str]] = []
    for nid, n in world.nations.items():
        if nid in (player_id, target_id) or not n.alive:
            continue
        if world.at_war(target_id, nid):
            continue
        if world.is_allied(target_id, nid):
            res.append((nid, "ALLY"))
        elif world.has_trade_pact(target_id, nid):
            res.append((nid, "TRADE"))
        elif world.relations[target_id][nid] >= 10:
            res.append((nid, "FRIENDLY"))
    return res


def estimate_covert_odds(
    world: WorldState,
    player_id: str,
    target_id: str,
    op_id: str,
) -> dict[str, Any]:
    """Compute transparent success chance, exposure risk, and modifier explanations for a covert operation."""
    op = COVERT_OPS[op_id]
    player = world.nations[player_id]
    target = world.nations[target_id]
    at_war = world.at_war(player_id, target_id)

    success = float(op["base_success"])
    detect = float(op["base_detect"])
    factors: list[str] = []

    if at_war:
        success -= 0.18
        detect += 0.14
        factors.append("wartime security (-18% succ, +14% risk)")
    elif world.has_trade_pact(player_id, target_id):
        success += 0.07
        detect -= 0.04
        factors.append("trade merchant cover (+7% succ)")

    if target.stability < 50.0:
        success += 0.10
        detect -= 0.05
        factors.append("low target stability (+10% succ)")
    elif target.stability >= 78.0:
        success -= 0.07
        detect += 0.06
        factors.append("high target stability (-7% succ)")

    if target.greer.collapse_stage >= 2:
        success += 0.08
        detect -= 0.04
        factors.append("weakened institutions (+8% succ)")

    if target.friendliness <= 3 and target.monetization < 0.25:
        success -= 0.08
        detect += 0.07
        factors.append("closed/xenophobic realm (-8% succ)")
    elif target.monetization >= 0.55:
        success += 0.05
        factors.append("commercial bribery (+5% succ)")

    if player.tech.civic > 0:
        success += player.tech.civic * 0.04
        detect -= player.tech.civic * 0.025
        factors.append(f"Civic Lv.{player.tech.civic} (+{player.tech.civic * 4}% succ)")

    success = round(_clamp(success, 0.15, 0.88), 2)
    detect_on_success = round(_clamp(detect, 0.12, 0.78), 2)
    detect_on_fail = round(_clamp(detect_on_success + 0.16, 0.20, 0.88), 2)

    return {
        "op_id": op_id,
        "name": op["name"],
        "cost": float(op["cost"]),
        "at_war": at_war,
        "success_chance": success,
        "detect_on_success": detect_on_success,
        "detect_on_fail": detect_on_fail,
        "factors": factors,
    }


def run_covert_operation(
    world: WorldState,
    target_id: str,
    op_id: str,
    rng: random.Random,
    third_party_id: str | None = None,
) -> tuple[bool, str]:
    """Execute a covert sabotage or subversion operation against target_id with discovery & blow-back risks."""
    if op_id not in COVERT_OPS:
        return False, "Unknown covert operation."
    player = world.nations[world.player_id]
    if target_id == player.id:
        return False, "Cannot conduct covert operations against your own realm."
    target = world.nations[target_id]
    if not target.alive:
        return False, f"{target.short_name} is no longer active."

    action_key = f"covert:{target_id}"
    if action_key in world.turn_actions_used:
        return False, f"Your agents have already run a covert operation against {target.short_name} this year."

    # Operation-specific validation
    if op_id == "sabotage_forts" and target.fortifications <= 12.0:
        return False, f"{target.short_name}'s fortifications are already minimal ({target.fortifications:.0f})."
    if op_id == "sabotage_fleet":
        if not target.is_coastal or target.fleet <= 0:
            return False, f"{target.short_name} has no warships or naval dockyards to sabotage."
    if op_id == "sabotage_barracks" and target.standing_troops <= 0:
        return False, f"{target.short_name} has no standing army barracks to sabotage."
    if op_id == "sabotage_infra" and target.greer.capital <= 14.0:
        return False, f"{target.short_name} has little civic infrastructure left to sabotage."
    if op_id == "undermine_alliance":
        valid_thirds = {nid for nid, _ in eligible_third_parties(world, player.id, target_id)}
        if not third_party_id or third_party_id not in valid_thirds:
            return False, f"{target.short_name} has no eligible foreign alliance or warm partnership with that realm to undermine."

    odds = estimate_covert_odds(world, player.id, target_id, op_id)
    cost = odds["cost"]
    if player.treasury < cost:
        return False, f"Need {cost:.0f} {player.currency_name} to fund {odds['name']} (have {player.treasury:.0f})."

    player.treasury -= cost
    world.turn_actions_used.append(action_key)

    succeeded = rng.random() < odds["success_chance"]
    detect_prob = odds["detect_on_success"] if succeeded else odds["detect_on_fail"]
    discovered = rng.random() < detect_prob
    at_war = odds["at_war"]

    parts: list[str] = []

    if succeeded:
        if op_id == "sabotage_forts":
            dmg = rng.uniform(10.0, 18.0)
            old_f = target.fortifications
            target.fortifications = _clamp(target.fortifications - dmg, 10.0, 100.0)
            actual = old_f - target.fortifications
            cap_loss = min(1.5, max(0.0, target.greer.capital - 12.0))
            target.greer.capital -= cap_loss
            target.greer.waste += cap_loss
            parts.append(
                f"SABOTAGE SUCCEEDED! Paid sappers and bribed watchmen crippled {target.short_name}'s walls "
                f"(-{actual:.0f} Forts, now {target.fortifications:.0f})."
            )

        elif op_id == "sabotage_fleet":
            lost = min(target.fleet, 14, max(2, int(round(target.fleet * rng.uniform(0.15, 0.28)))))
            target.fleet = max(0, target.fleet - lost)
            target.greer.forests = max(12.0, target.greer.forests - 2.0)
            parts.append(
                f"DOCKYARD FIRE SUCCEEDED! Arsonists burned {lost} of {target.short_name}'s warships at anchor "
                f"({target.fleet} ships left) and scorched timber yards."
            )

        elif op_id == "sabotage_barracks":
            train_loss = rng.uniform(6.0, 11.0)
            target.army_training = _clamp(target.army_training - train_loss, 20.0, 100.0)
            troop_loss = min(target.standing_troops, max(150, int(target.standing_troops * rng.uniform(0.04, 0.09))))
            target.standing_troops = max(0, target.standing_troops - troop_loss)
            grain_loss = min(target.grain_stores, rng.uniform(10.0, 22.0))
            target.grain_stores = max(0.0, target.grain_stores - grain_loss)
            parts.append(
                f"BARRACKS SABOTAGE SUCCEEDED! Tainted stores and bribed deserters cost {target.short_name} "
                f"{troop_loss:,} soldiers, -{train_loss:.0f} Training (now {target.army_training:.0f}), and -{grain_loss:.0f}k grain!"
            )

        elif op_id == "sabotage_infra":
            cap_dmg = min(max(0.0, target.greer.capital - 12.0), rng.uniform(3.5, 6.5))
            target.greer.capital -= cap_dmg
            target.greer.waste += cap_dmg
            stab_dmg = rng.uniform(4.0, 7.0)
            target.stability = _clamp(target.stability - stab_dmg, 5.0, 100.0)
            parts.append(
                f"INFRASTRUCTURE SABOTAGE SUCCEEDED! Breached canals and torched granaries ruined {cap_dmg:.1f} "
                f"of {target.short_name}'s capital into waste and shook stability (-{stab_dmg:.0f})."
            )

        elif op_id == "foment_unrest":
            stab_dmg = rng.uniform(7.0, 12.0)
            target.stability = _clamp(target.stability - stab_dmg, 5.0, 100.0)
            slave_msg = ""
            if target.slaves >= 5.0:
                unrest_add = rng.uniform(8.0, 15.0)
                target.slave_unrest = _clamp(target.slave_unrest + unrest_add, 0.0, 100.0)
                slave_msg = f" and inflamed servile unrest (+{unrest_add:.0f}, now {target.slave_unrest:.0f})"
            parts.append(
                f"SUBVERSION SUCCEEDED! Funded factions and agitators shook {target.short_name} "
                f"(-{stab_dmg:.0f} Stability, now {target.stability:.0f}){slave_msg}."
            )

        elif op_id == "undermine_alliance":
            assert third_party_id is not None
            third = world.nations[third_party_id]
            rel_drop = rng.randint(25, 40)
            old_t_rel = world.relations[target_id][third_party_id]
            new_t_rel = int(_clamp(old_t_rel - rel_drop, -100, 100))
            world.relations[target_id][third_party_id] = new_t_rel
            world.relations[third_party_id][target_id] = new_t_rel

            # Domestic anti-ally unrest in both realms
            target.stability = _clamp(target.stability - rng.uniform(4.0, 7.0), 5.0, 100.0)
            third.stability = _clamp(third.stability - rng.uniform(2.0, 4.0), 5.0, 100.0)
            world.set_alliance_strain(target_id, third_party_id, 3)

            pair_t3 = world.pair_key(target_id, third_party_id)
            if world.is_allied(target_id, third_party_id):
                if new_t_rel < 12 or (target.stability < 50.0 and rng.random() < 0.65):
                    world.alliances.remove(pair_t3)
                    msg = (
                        f"ALLIANCE SHATTERED! Forged dispatches and paid orators turned {target.short_name} and "
                        f"{third.short_name} against each other (mutual Rel {new_t_rel:+d})—their Defensive Alliance collapsed!"
                    )
                    parts.append(msg)
                    world.chronicle.append(
                        f"Year {world.year}: Amid faction unrest and mutual suspicion, the alliance between "
                        f"{target.short_name} and {third.short_name} collapsed!"
                    )
                else:
                    parts.append(
                        f"ALLIANCE UNDERMINED! Anti-war unrest and suspicion now divide {target.short_name} and "
                        f"{third.short_name} (mutual Rel {new_t_rel:+d}). For the next 3 years, they are likely to refuse "
                        f"to aid each other if attacked!"
                    )
            elif world.has_trade_pact(target_id, third_party_id) and new_t_rel < 0:
                world.trade_pacts.remove(pair_t3)
                parts.append(
                    f"DISCORD SOWN! Paid agitators poisoned ties between {target.short_name} and {third.short_name} "
                    f"(mutual Rel {new_t_rel:+d}), breaking their Trade Pact and blocking any alliance!"
                )
            else:
                parts.append(
                    f"DISCORD SOWN! Forged rumors chilled ties between {target.short_name} and {third.short_name} "
                    f"(mutual Rel {new_t_rel:+d}) and stirred domestic opposition against cooperation."
                )
    else:
        parts.append(f"COVERT OPERATION FAILED! Your agents could not carry out {odds['name']} in {target.short_name}.")

    # Discovery & Blow-back handling!
    if discovered:
        pair_pt = world.pair_key(player.id, target_id)
        if not at_war:
            rel_pen = 24 if succeeded else 34
            pres_pen = 4.0 if succeeded else 6.5
            new_rel = int(_clamp(world.relations[player.id][target_id] - rel_pen, -100, 100))
            world.relations[player.id][target_id] = new_rel
            world.relations[target_id][player.id] = new_rel
            player.prestige = _clamp(player.prestige - pres_pen, 0.0, 100.0)

            blowback_notes = [
                f"EXPOSED! {target.short_name}'s watchmen traced the plot to {player.capital} "
                f"(Rel -{rel_pen} to {new_rel:+d}, Prestige -{pres_pen:.0f})."
            ]
            # Peacetime diplomatic fallout
            if pair_pt in world.alliances:
                world.alliances.remove(pair_pt)
                blowback_notes.append(f"{target.short_name} tore up its Alliance with you in outrage!")
            elif pair_pt in world.trade_pacts and (not succeeded or new_rel < 0):
                world.trade_pacts.remove(pair_pt)
                blowback_notes.append(f"{target.short_name} cancelled its Trade Pact with you!")

            # Heavy blow-back on botched & exposed failure
            if not succeeded:
                seized = round(cost * 0.40, 1)
                target.treasury += seized
                player.stability = _clamp(player.stability - 4.0, 5.0, 100.0)
                blowback_notes.append(
                    f"BLOW-BACK: Captured agents confessed—{target.short_name} seized {seized:.0f} in bribe coin "
                    f"and domestic scandal shook your council (-4 Stability)!"
                )
                if op_id == "undermine_alliance" and third_party_id:
                    third = world.nations[third_party_id]
                    t3_rel = int(_clamp(world.relations[player.id][third_party_id] - 18, -100, 100))
                    world.relations[player.id][third_party_id] = t3_rel
                    world.relations[third_party_id][player.id] = t3_rel
                    blowback_notes.append(f"{third.short_name} also learned of your plot (Rel -18, now {t3_rel:+d})!")

                # Extreme blow-back: warlike rival declares war in retaliation if no truce holds!
                if target.warlikeness >= 7 and new_rel <= -55 and world.truce_years(player.id, target_id) == 0 and rng.random() < 0.35:
                    if pair_pt in world.trade_pacts:
                        world.trade_pacts.remove(pair_pt)
                    for tid in (player.id, target_id):
                        if tid in world.tributes and world.tributes[tid]["overlord"] in (player.id, target_id):
                            del world.tributes[tid]
                    world.wars.append(pair_pt)
                    world.relations[player.id][target_id] = min(-60, new_rel)
                    world.relations[target_id][player.id] = world.relations[player.id][target_id]
                    blowback_notes.append(f"RETALIATION! Enraged by your sabotage, {target.name} DECLARED WAR on you!")
                    world.chronicle.append(
                        f"Year {world.year}: Exposed sabotage provoked {target.name} to declare war on {player.name}!"
                    )
                    ally_notes = call_defensive_allies(world, target_id, player.id)
                    for an in ally_notes:
                        world.chronicle.append(f"Year {world.year}: {an}")
                    blowback_notes.extend(ally_notes)
            else:
                world.chronicle.append(
                    f"Year {world.year}: {player.short_name}'s agents were exposed sabotaging {target.short_name}!"
                )
            parts.extend(blowback_notes)
        else:
            # Discovered while already at war
            pres_pen = 3.0 if succeeded else 5.0
            player.prestige = _clamp(player.prestige - pres_pen, 0.0, 100.0)
            new_rel = int(_clamp(world.relations[player.id][target_id] - 10, -100, 100))
            world.relations[player.id][target_id] = new_rel
            world.relations[target_id][player.id] = new_rel
            if not succeeded:
                seized = round(cost * 0.35, 1)
                target.treasury += seized
                player.stability = _clamp(player.stability - 3.0, 5.0, 100.0)
                parts.append(
                    f"CAPTURED & BLOW-BACK! Wartime guards caught your agents, seized {seized:.0f} coin, "
                    f"and paraded captives (-{pres_pen:.0f} Prestige, -3 Stability)."
                )
            else:
                parts.append(
                    f"EXPOSED! Enemy sentries identified {player.short_name}'s hand behind the strike (-{pres_pen:.0f} Prestige)."
                )
    else:
        if succeeded:
            parts.append("Your agents slipped away undetected—no trail leads back to your council.")
        else:
            parts.append("Your agents aborted quietly and escaped before the watch could identify them.")

    return succeeded, " ".join(parts)
