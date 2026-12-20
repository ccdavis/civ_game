"""Living AI competitor civilizations: domestic policies, Greer adaptation, diplomacy, and wars."""

from __future__ import annotations

import random
from typing import Callable

from kalyria.military import call_defensive_allies, evaluate_transit_permission
from kalyria.models import Campaign, Nation, WorldState
from kalyria.world_data import DOCTRINES, GEOGRAPHY, find_transit_routes, get_route_info, is_direct_neighbor


def _clamp(val: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, val))


def run_ai_domestic_policy(nation: Nation, world: WorldState, rng: random.Random) -> list[str]:
    """AI chooses yearly domestic policy based on its character and Greer economic state."""
    notes: list[str] = []
    p = nation.policy
    g = nation.greer
    doc = DOCTRINES[nation.doctrine_id]

    # 1. Capital stance (Greer reaction): industrious/prudent AI retrenches during collapse; proud empires may stall!
    if g.collapse_stage >= 3:
        if nation.industriousness >= 7 or rng.random() < 0.65:
            p.capital_stance = "retrench"
        else:
            p.capital_stance = "maintain"
    elif g.last_surplus < 2.0:
        p.capital_stance = "retrench" if g.collapse_stage >= 2 else "maintain"
    elif g.last_surplus > 10.0 and g.soil_fertility > 65.0 and g.forests > 55.0:
        p.capital_stance = "expand"
    else:
        p.capital_stance = "maintain"

    # 2. Land & Soil stewardship
    if g.soil_fertility < 55.0 and nation.grain_stores > 60.0:
        p.land_policy = "fallow_restoration"
    elif nation.id in ("kratos", "qart_melqart") and nation.grain_stores < 70.0:
        p.land_policy = "favor_estates"
    elif nation.id in ("veldria", "orestia") and nation.estate_share > 0.42:
        p.land_policy = "favor_smallholders"
    else:
        p.land_policy = "balanced"

    # 3. Taxation & Coinage
    if nation.treasury < 50.0:
        p.tax_level = "heavy"
        if nation.treasury < 20.0 and doc.mercenary_reliance >= 0.4:
            p.coin_policy = "mild_debase"
    elif nation.stability < 48.0:
        p.tax_level = "low"
        p.coin_policy = "sound_coin"
    else:
        p.tax_level = "moderate"
        p.coin_policy = "sound_coin"

    # 4. Slavery & Tech patronage
    if nation.slave_unrest > 48.0:
        p.slavery_policy = "restrict_manumit"
    elif nation.warlikeness >= 8 and nation.slave_unrest < 30.0:
        p.slavery_policy = "expand_slavery"
    else:
        p.slavery_policy = "status_quo"

    if nation.treasury > 180.0 and nation.industriousness >= 7:
        p.tech_patronage = "generous" if nation.slave_ratio < 0.32 else "modest"
    elif nation.treasury < 60.0:
        p.tech_patronage = "none"
    else:
        p.tech_patronage = "modest"

    # 5. Army recruitment & fleet building
    max_pool = nation.max_levy_pool(doc)
    desired_troops = int(min(max_pool * 0.65, 3500 + nation.warlikeness * 800 + len(world.enemies_of(nation.id)) * 2500))
    if nation.standing_troops < desired_troops and nation.treasury > 110.0 and nation.grain_stores > 50.0:
        recruit = min(1500, desired_troops - nation.standing_troops)
        cost = (recruit / 1000.0) * 32.0
        if nation.treasury > cost + 50.0:
            nation.treasury -= cost
            nation.standing_troops += recruit

    if nation.is_coastal and doc.naval >= 1.2 and nation.fleet < 55 and nation.treasury > 140.0 and g.forests > 40.0:
        ships = min(8, int((nation.treasury - 100.0) // 16.0))
        if ships > 0:
            nation.treasury -= ships * 16.0
            nation.fleet += ships
            g.forests = max(12.0, g.forests - ships * 0.4)

    # Occasional AI military reform if rich and lagging
    if not nation.reform_target_id and world.year >= 12 and nation.treasury > 360.0 and rng.random() < 0.04:
        if nation.doctrine_id == "frontier":
            nation.reform_target_id = "roman"
            nation.reform_years_left = DOCTRINES["roman"].reform_years
            notes.append(f"{nation.short_name} began sweeping military reforms toward Manipular Citizen-Levy cohorts.")

    return notes


def _declare_ai_war(world: WorldState, attacker_id: str, target_id: str) -> list[str]:
    """Establish formal war state between AI attacker and target, calling target's defensive allies."""
    pair = world.pair_key(attacker_id, target_id)
    if pair in world.trade_pacts:
        world.trade_pacts.remove(pair)
    if pair in world.alliances:
        world.alliances.remove(pair)
    for tid in (attacker_id, target_id):
        if tid in world.tributes and world.tributes[tid]["overlord"] in (attacker_id, target_id):
            del world.tributes[tid]
    if pair not in world.wars:
        world.wars.append(pair)
    new_rel = int(_clamp(min(-40, world.relations[attacker_id][target_id] - 60), -100, 100))
    world.relations[attacker_id][target_id] = new_rel
    world.relations[target_id][attacker_id] = new_rel
    return call_defensive_allies(world, attacker_id, target_id)


def _resolve_ai_transit(
    world: WorldState,
    nid: str,
    enemy_id: str,
    commit: int,
    avail_ships: int,
    rng: random.Random,
    transit_prompt_fn: Callable[[str, str, int, bool], bool] | None = None,
) -> tuple[str | None, dict[str, object] | None, list[str]]:
    """Negotiate transit permission for a non-adjacent AI campaign.

    Returns (effective_target_id, chosen_route, notes).
    effective_target_id may be None (march aborted), enemy_id (granted or went around),
    or a blocking transit nation's id (passage forced, sparking war!).
    """
    nation = world.nations[nid]
    enemy = world.nations[enemy_id]
    routes = find_transit_routes(nid, enemy_id, allow_sea=(avail_ships >= 8))
    if not routes:
        return None, None, []

    player_id = world.player_id
    player = world.nations[player_id]

    ai_only_routes = [r for r in routes if player_id not in r["transit_ids"]]  # type: ignore[operator]
    player_routes = [r for r in routes if player_id in r["transit_ids"]]  # type: ignore[operator]

    def _route_willing_ai(r: dict[str, object]) -> bool:
        mids: list[str] = list(r["transit_ids"])  # type: ignore[arg-type]
        return all(evaluate_transit_permission(world, nid, enemy_id, m)[0] for m in mids)

    def _route_rel_score(r: dict[str, object]) -> tuple[int, int]:
        mids: list[str] = list(r["transit_ids"])  # type: ignore[arg-type]
        min_rel = min(world.relations[nid][m] for m in mids if world.nations[m].alive) if any(world.nations[m].alive for m in mids) else 100
        return (0 if not r["needs_sea"] else 1, -min_rel)

    willing_ai = sorted([r for r in ai_only_routes if _route_willing_ai(r)], key=_route_rel_score)
    best_willing_ai = willing_ai[0] if willing_ai else None

    # Prefer a willing AI route if available and at least as attractive as asking the player
    if best_willing_ai is not None:
        prefer_ai_route = (
            not player_routes
            or not player.alive
            or world.at_war(nid, player_id)
            or (not best_willing_ai["needs_sea"] and all(r["needs_sea"] for r in player_routes))
        )
        if not prefer_ai_route:
            ai_mid = best_willing_ai["transit_ids"][0]  # type: ignore[index]
            if world.is_allied(nid, ai_mid) or world.relations[nid][ai_mid] >= world.relations[nid][player_id] + 10:
                prefer_ai_route = True
        if prefer_ai_route:
            living_mids = [world.nations[m].short_name for m in best_willing_ai["transit_ids"] if world.nations[m].alive]  # type: ignore[union-attr]
            via_str = f" through {', '.join(living_mids)}" if living_mids else ""
            return (
                enemy_id,
                best_willing_ai,
                [f"{nation.short_name} secured passage{via_str} to march {commit:,} troops against {enemy.short_name}."],
            )

    # Otherwise, if a route crosses the player's territory, ask the player!
    if player_routes and player.alive and not world.at_war(nid, player_id):
        p_route = player_routes[0]
        other_mids = [m for m in p_route["transit_ids"] if m != player_id]  # type: ignore[union-attr]
        if all(evaluate_transit_permission(world, nid, enemy_id, m)[0] for m in other_mids):
            can_go_around = best_willing_ai is not None
            if transit_prompt_fn is not None:
                granted = transit_prompt_fn(nid, enemy_id, commit, can_go_around)
            else:
                granted, _ = evaluate_transit_permission(world, nid, enemy_id, player_id)

            if granted:
                new_r_atk = int(_clamp(world.relations[player_id][nid] + 8, -100, 100))
                world.relations[player_id][nid] = new_r_atk
                world.relations[nid][player_id] = new_r_atk
                new_r_tgt = int(_clamp(world.relations[player_id][enemy_id] - 12, -100, 100))
                world.relations[player_id][enemy_id] = new_r_tgt
                world.relations[enemy_id][player_id] = new_r_tgt
                return (
                    enemy_id,
                    p_route,
                    [
                        f"PASSAGE GRANTED: {nation.short_name} marched {commit:,} troops through {player.short_name} "
                        f"toward {enemy.short_name} (relations: {nation.short_name} +8, {enemy.short_name} -12)."
                    ],
                )

            # Player denied passage!
            new_r_atk = int(_clamp(world.relations[player_id][nid] - 10, -100, 100))
            world.relations[player_id][nid] = new_r_atk
            world.relations[nid][player_id] = new_r_atk
            new_r_tgt = int(_clamp(world.relations[player_id][enemy_id] + 6, -100, 100))
            world.relations[player_id][enemy_id] = new_r_tgt
            world.relations[enemy_id][player_id] = new_r_tgt

            # Go around if a willing alternate route exists!
            if best_willing_ai is not None:
                alt_names = ", ".join(world.nations[m].short_name for m in best_willing_ai["transit_ids"] if world.nations[m].alive)  # type: ignore[union-attr]
                return (
                    enemy_id,
                    best_willing_ai,
                    [
                        f"PASSAGE DENIED: Barred from {player.short_name}, {nation.short_name} marched around through "
                        f"{alt_names} to reach {enemy.short_name} (relations: {nation.short_name} -10, {enemy.short_name} +6)."
                    ],
                )

            # No detour: decide rationally whether to force passage (war!) or call off the march
            player_deployed = sum(c.troops_committed for c in world.campaigns if c.attacker_id == player_id)
            player_home = max(0, player.standing_troops - player_deployed)
            direct_to_player = is_direct_neighbor(nid, player_id)
            direct_route = get_route_info(nid, player_id) if direct_to_player else None
            can_reach_player = direct_route is not None and (direct_route["route"] != "sea" or avail_ships >= 8)
            can_force = (
                can_reach_player
                and world.truce_years(nid, player_id) == 0
                and not world.is_allied(nid, player_id)
                and nation.warlikeness >= 7
                and world.relations[nid][player_id] <= -5
                and len(world.enemies_of(nid)) <= 2
                and commit >= max(2000, int(player_home * 0.90))
            )
            force_prob = 0.55 if world.relations[nid][player_id] <= -25 else 0.30
            if can_force and rng.random() < force_prob:
                ally_notes = _declare_ai_war(world, nid, player_id)
                notes = [
                    f"PASSAGE FORCED! Defying {player.short_name}'s refusal, {nation.name} violated your borders "
                    f"with {commit:,} troops under {nation.general.name}—sparking war!"
                ] + ally_notes
                return player_id, direct_route, notes

            return (
                None,
                None,
                [
                    f"PASSAGE BLOCKED: Respecting {player.short_name}'s refusal, {nation.short_name} called off its "
                    f"march against {enemy.short_name} (relations: {nation.short_name} -10, {enemy.short_name} +6)."
                ],
            )

    # All AI-only routes were denied: usually abort rationally; very warlike/strong empires may occasionally force passage
    if ai_only_routes and nation.warlikeness >= 8 and len(world.enemies_of(nid)) <= 1:
        for r in ai_only_routes:
            blocker_id = r["transit_ids"][0]  # type: ignore[index]
            blocker = world.nations[blocker_id]
            if (
                blocker.alive
                and is_direct_neighbor(nid, blocker_id)
                and not world.is_allied(nid, blocker_id)
                and world.truce_years(nid, blocker_id) == 0
                and world.relations[nid][blocker_id] <= -15
                and commit >= max(2500, int(blocker.standing_troops * 1.25))
            ):
                b_route = get_route_info(nid, blocker_id)
                if (b_route["route"] != "sea" or avail_ships >= 8) and rng.random() < 0.20:
                    ally_notes = _declare_ai_war(world, nid, blocker_id)
                    notes = [
                        f"PASSAGE FORCED: Denied transit by {blocker.short_name}, {nation.short_name} marched across "
                        f"their border with {commit:,} troops, sparking war!"
                    ] + ally_notes
                    return blocker_id, b_route, notes

    return None, None, []


def run_ai_diplomacy_and_campaigns(
    world: WorldState,
    rng: random.Random,
    transit_prompt_fn: Callable[[str, str, int, bool], bool] | None = None,
) -> list[str]:
    """AI competitor nations sign trade pacts, declare wars, make peace, and launch campaigns."""
    chronicle_notes: list[str] = []
    alive_ids = [nid for nid, n in world.nations.items() if n.alive]
    newly_declared_pairs: set[tuple[str, str]] = set()

    for nid in alive_ids:
        if nid == world.player_id:
            continue
        nation = world.nations[nid]
        neighbors = [nb for nb in GEOGRAPHY.get(nid, {}) if nb in world.nations and world.nations[nb].alive]
        if not neighbors:
            continue

        # 1. Trade pacts with friendly neighbors
        if len(world.trade_partners_of(nid)) < 3 and rng.random() < 0.18:
            candidates = [
                nb
                for nb in neighbors
                if not world.at_war(nid, nb)
                and not world.has_trade_pact(nid, nb)
                and world.relations[nid][nb] >= 12
                and nb != world.player_id  # Player handles their own trade offers
            ]
            if candidates:
                partner = rng.choice(candidates)
                world.trade_pacts.append(world.pair_key(nid, partner))
                world.relations[nid][partner] = int(_clamp(world.relations[nid][partner] + 8, -100, 100))
                world.relations[partner][nid] = world.relations[nid][partner]
                chronicle_notes.append(f"{nation.short_name} and {world.nations[partner].short_name} signed a maritime/overland trade pact.")

        # 1b. Defensive alliances with very friendly neighbors (giving players real foreign alliances to navigate or undermine!)
        if len(world.allies_of(nid)) < 2 and rng.random() < 0.14:
            ally_candidates = [
                nb
                for nb in neighbors
                if nb != world.player_id
                and not world.at_war(nid, nb)
                and not world.is_allied(nid, nb)
                and world.relations[nid][nb] >= 22
                and world.alliance_strain(nid, nb) == 0
                and len(world.allies_of(nb)) < 2
            ]
            if ally_candidates:
                partner = rng.choice(ally_candidates)
                world.alliances.append(world.pair_key(nid, partner))
                world.relations[nid][partner] = int(_clamp(world.relations[nid][partner] + 10, -100, 100))
                world.relations[partner][nid] = world.relations[nid][partner]
                chronicle_notes.append(
                    f"ALLIANCE FORGED: {nation.short_name} and {world.nations[partner].short_name} swore a Defensive Alliance!"
                )

        # 2. Consider declaring war on disliked or vulnerable neighbor
        current_enemies = world.enemies_of(nid)
        if not current_enemies and nation.stability > 46.0 and nation.standing_troops >= 4000 and nation.grain_stores > 35.0:
            war_drive = (nation.warlikeness / 10.0) * 0.18
            # Desperate empires facing early maintenance strain sometimes gamble on conquest!
            if nation.greer.collapse_stage in (1, 2) and nation.warlikeness >= 6:
                war_drive += 0.06
            if rng.random() < war_drive:
                targets = []
                for nb in neighbors:
                    if world.is_allied(nid, nb) or world.truce_years(nid, nb) > 0:
                        continue
                    rel = world.relations[nid][nb]
                    target_n = world.nations[nb]
                    # Allies deter would-be aggressors (unless their alliance has been undermined)!
                    ally_troops = sum(
                        world.nations[a].standing_troops
                        for a in world.allies_of(nb)
                        if a != nid
                        and not world.is_allied(a, nid)
                        and world.alliance_strain(nb, a) == 0
                    )
                    score = -rel + (nation.standing_troops - target_n.standing_troops) / 300.0 - ally_troops / 450.0
                    if target_n.greer.collapse_stage >= 2:
                        score += 18.0  # Opportunism against collapsing rivals!
                    if score > 6.0:
                        targets.append((score, nb))
                if targets:
                    targets.sort(reverse=True)
                    _, target_id = targets[0]
                    # Break trade pact / tribute if any
                    pair = world.pair_key(nid, target_id)
                    if pair in world.trade_pacts:
                        world.trade_pacts.remove(pair)
                    for tid in (nid, target_id):
                        if tid in world.tributes and world.tributes[tid]["overlord"] in (nid, target_id):
                            del world.tributes[tid]
                    world.wars.append(pair)
                    # War plunges relations deeply into hostile territory
                    new_rel = int(_clamp(min(-40, world.relations[nid][target_id] - 60), -100, 100))
                    world.relations[nid][target_id] = new_rel
                    world.relations[target_id][nid] = new_rel
                    pair_tuple = (pair[0], pair[1])
                    newly_declared_pairs.add(pair_tuple)

                    # Decide immediately whether this is a rare SURPRISE ATTACK or a formal war declaration
                    already_troops = sum(c.troops_committed for c in world.campaigns if c.attacker_id == nid)
                    avail_troops = max(0, nation.standing_troops - already_troops)
                    route = get_route_info(nid, target_id)
                    already_ships = sum(c.fleet_committed for c in world.campaigns if c.attacker_id == nid)
                    avail_ships = max(0, nation.fleet - already_ships)
                    can_strike_now = (
                        avail_troops >= 2500
                        and nation.grain_stores > 30.0
                        and not (route["route"] == "sea" and avail_ships < 8)
                    )
                    surprise_chance = 0.25 if nation.warlikeness >= 7 else (0.12 if nation.warlikeness >= 5 else 0.0)
                    if can_strike_now and rng.random() < surprise_chance:
                        commit = int(avail_troops * rng.uniform(0.55, 0.78))
                        fleet_commit = (
                            max(8, int(avail_ships * 0.6))
                            if route["route"] == "sea"
                            else (int(avail_ships * 0.6) if route["route"] == "land/coast" else 0)
                        )
                        fleet_commit = min(fleet_commit, avail_ships)
                        objective = "naval_raid" if (route["route"] == "sea" and rng.random() < 0.5) else rng.choice(["raid", "conquer_border"])
                        terrain = "coastal" if (objective == "naval_raid" and world.nations[target_id].is_coastal) else str(route["terrain"])
                        camp = Campaign(
                            id=f"C{world.next_campaign_num}",
                            attacker_id=nid,
                            defender_id=target_id,
                            objective=objective,
                            troops_committed=commit,
                            fleet_committed=fleet_commit,
                            distance_years=int(route["distance"]),
                            terrain=terrain,
                            general_name=nation.general.name,
                            ruler_present=False,
                            surprise_attack=True,
                        )
                        world.next_campaign_num += 1
                        world.campaigns.append(camp)
                        chronicle_notes.append(
                            f"SURPRISE ATTACK! {nation.name} broke the peace without warning and struck "
                            f"{world.nations[target_id].name} with {commit:,} troops under {nation.general.name} "
                            f"({objective.replace('_', ' ')})!"
                        )
                    else:
                        chronicle_notes.append(
                            f"WAR DECLARED! {nation.name} declared war on {world.nations[target_id].name} "
                            f"and is mustering forces!"
                        )

                    # Defensive allies of the target answer the call to arms!
                    ally_notes = call_defensive_allies(world, nid, target_id)
                    for an in ally_notes:
                        chronicle_notes.append(an)
                    for ally_id in world.allies_of(target_id):
                        ap = world.pair_key(nid, ally_id)
                        newly_declared_pairs.add((ap[0], ap[1]))

        # 3. Launch campaigns against existing enemies if none active
        for enemy_id in list(world.enemies_of(nid)):
            pair = world.pair_key(nid, enemy_id)
            if (pair[0], pair[1]) in newly_declared_pairs:
                # Formal wars declared this turn wait until next season (surprise attacks already launched above!)
                continue
            already_marching = any(c.attacker_id == nid and c.defender_id == enemy_id for c in world.campaigns)
            already_troops = sum(c.troops_committed for c in world.campaigns if c.attacker_id == nid)
            avail_troops = max(0, nation.standing_troops - already_troops)
            if not already_marching and avail_troops >= 2500 and nation.grain_stores > 30.0:
                if rng.random() >= 0.65:
                    continue

                already_ships = sum(c.fleet_committed for c in world.campaigns if c.attacker_id == nid)
                avail_ships = max(0, nation.fleet - already_ships)
                commit = int(avail_troops * rng.uniform(0.55, 0.78))

                eff_target_id = enemy_id
                transit_notes: list[str] = []
                if is_direct_neighbor(nid, enemy_id):
                    route = get_route_info(nid, enemy_id)
                    if route["route"] == "sea" and avail_ships < 8:
                        continue  # Cannot launch overseas invasion without transport fleet
                else:
                    eff_target_id, chosen_route, transit_notes = _resolve_ai_transit(
                        world, nid, enemy_id, commit, avail_ships, rng, transit_prompt_fn=transit_prompt_fn
                    )
                    chronicle_notes.extend(transit_notes)
                    if eff_target_id is None or chosen_route is None:
                        continue
                    route = chosen_route
                    if eff_target_id != enemy_id:
                        # Redirected into forced-passage clash against blocking realm; skip if already marching on them
                        if any(c.attacker_id == nid and c.defender_id == eff_target_id for c in world.campaigns):
                            continue

                needs_sea = bool(route.get("needs_sea", route["route"] == "sea"))
                fleet_commit = (
                    max(8, int(avail_ships * 0.6))
                    if needs_sea
                    else (int(avail_ships * 0.6) if route["route"] == "land/coast" else 0)
                )
                fleet_commit = min(fleet_commit, avail_ships)
                objective = rng.choice(["raid", "conquer_border", "conquer_border", "besiege_capital"])
                terrain = "coastal" if (objective == "naval_raid" and world.nations[eff_target_id].is_coastal) else str(route["terrain"])
                camp = Campaign(
                    id=f"C{world.next_campaign_num}",
                    attacker_id=nid,
                    defender_id=eff_target_id,
                    objective=objective,
                    troops_committed=commit,
                    fleet_committed=fleet_commit,
                    distance_years=int(route["distance"]),
                    terrain=terrain,
                    general_name=nation.general.name,
                    ruler_present=False,
                    surprise_attack=False,
                )
                world.next_campaign_num += 1
                world.campaigns.append(camp)
                if not transit_notes:
                    chronicle_notes.append(
                        f"{nation.short_name} dispatched {commit:,} troops under {nation.general.name} to "
                        f"{objective.replace('_', ' ')} against {world.nations[eff_target_id].short_name}."
                    )

        # 4. Consider suing for peace with AI enemies if exhausted or blocked from reaching each other
        for enemy_id in list(world.enemies_of(nid)):
            if enemy_id == world.player_id:
                continue
            pair = world.pair_key(nid, enemy_id)
            if (pair[0], pair[1]) in newly_declared_pairs:
                continue
            enemy = world.nations[enemy_id]
            exhausted = (
                nation.stability < 42.0
                or nation.grain_stores < 20.0
                or nation.standing_troops < 2500
                or nation.greer.collapse_stage >= 3
            )
            # Distant foes with no open transit corridor settle peace more readily rather than fighting phantom wars
            blocked_distant = False
            if not is_direct_neighbor(nid, enemy_id):
                cand_routes = find_transit_routes(nid, enemy_id, allow_sea=(nation.fleet >= 8))
                blocked_distant = not any(
                    all(
                        (m != world.player_id and evaluate_transit_permission(world, nid, enemy_id, m)[0])
                        for m in r["transit_ids"]  # type: ignore[union-attr]
                    )
                    for r in cand_routes
                )
            if (exhausted and rng.random() < 0.40) or (blocked_distant and rng.random() < 0.35):
                if pair in world.wars:
                    world.wars.remove(pair)
                world.set_truce(nid, enemy_id, 4)
                world.campaigns = [c for c in world.campaigns if {c.attacker_id, c.defender_id} != {nid, enemy_id}]
                world.return_all_prisoners_between(nid, enemy_id)
                reason_txt = "Unable to reach each other across neutral borders" if (blocked_distant and not exhausted) else "Exhausted by strife"
                chronicle_notes.append(
                    f"PEACE TREATY: {reason_txt}, {nation.short_name} and {enemy.short_name} agreed to lay down arms and return all prisoners (4-yr truce)."
                )

    return chronicle_notes
