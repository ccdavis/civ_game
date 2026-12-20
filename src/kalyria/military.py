"""Military campaigns, Deputy governance, General AI, and multi-round tactical battle engine."""

from __future__ import annotations

import random
from dataclasses import dataclass, field
from typing import Callable

from kalyria.models import BattleEvent, Campaign, Nation, WorldState
from kalyria.world_data import DOCTRINES, get_route_info


def _clamp(val: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, val))


TACTICS: dict[str, dict[str, str]] = {
    "phalanx_push": {
        "name": "Advance Heavy Line",
        "desc": "Heavy infantry shock; excels for Spartan, Roman, and Macedonian lines.",
        "hint": "Strong vs Skirmish | Weak vs Flanking & Feigned Retreat",
    },
    "flank_cavalry": {
        "name": "Flanking Envelopment",
        "desc": "Turn enemy wings with cavalry/fast detachments; devastating on plains.",
        "hint": "Strong vs Heavy Line & Skirmish | Weak vs Defensive Anchor",
    },
    "skirmish_harass": {
        "name": "Skirmish & Missile Volley",
        "desc": "Harass enemy lines with arrows, javelins, and slings to erode cohesion.",
        "hint": "Strong vs Defensive Anchor | Weak vs Heavy Line & Flanking",
    },
    "shield_wall": {
        "name": "Defensive Anchor & Entrench",
        "desc": "Hold ground and cut losses (-25%); lethal in passes, hills, and rivers.",
        "hint": "Strong vs Flanking, Heavy Line & Ambush | Weak vs Skirmish",
    },
    "feigned_retreat": {
        "name": "Feigned Retreat & Ambush",
        "desc": "Lure foes into a trap; huge payoff if well-trained (>=62), risky if low morale.",
        "hint": "Strong vs Heavy Line & Flanking | Weak vs Defensive Anchor",
    },
    "orderly_withdraw": {
        "name": "Orderly Withdrawal",
        "desc": "Disengage cleanly to preserve the army for another season.",
        "hint": "Cedes the field immediately with light casualties",
    },
}


def call_defensive_allies(world: WorldState, attacker_id: str, defender_id: str) -> list[str]:
    """Honor defensive alliances when war is declared on defender_id; returns announcement lines."""
    notes: list[str] = []
    attacker = world.nations[attacker_id]
    defender = world.nations[defender_id]

    for ally_id in list(world.allies_of(defender_id)):
        if ally_id == attacker_id:
            continue
        ally = world.nations[ally_id]
        if not ally.alive or world.at_war(ally_id, attacker_id):
            continue

        # Check if alliance was undermined by subversion/unrest or mutual distrust!
        strain = world.alliance_strain(ally_id, defender_id)
        ally_rel = world.relations[ally_id][defender_id]
        if strain > 0 or ally_rel < 10 or ally.stability < 36.0:
            pair_def = world.pair_key(ally_id, defender_id)
            if pair_def in world.alliances:
                world.alliances.remove(pair_def)
            world.undermined_alliances.pop(world.truce_key(ally_id, defender_id), None)
            new_rel = int(_clamp(world.relations[ally_id][defender_id] - 20, -100, 100))
            world.relations[ally_id][defender_id] = new_rel
            world.relations[defender_id][ally_id] = new_rel
            notes.append(
                f"ALLIANCE UNDERMINED! Amid domestic unrest and distrust toward {defender.short_name}, "
                f"{ally.short_name} refused to join the war against {attacker.short_name} and dissolved the alliance!"
            )
            continue

        # If also allied to attacker or severely collapsing/exhausted, the ally breaks the pact instead
        if world.is_allied(ally_id, attacker_id) or ally.greer.collapse_stage >= 4 or ally.standing_troops < 1200:
            pair_def = world.pair_key(ally_id, defender_id)
            if pair_def in world.alliances:
                world.alliances.remove(pair_def)
            new_rel = int(_clamp(world.relations[ally_id][defender_id] - 25, -100, 100))
            world.relations[ally_id][defender_id] = new_rel
            world.relations[defender_id][ally_id] = new_rel
            notes.append(
                f"ALLIANCE BROKEN! {ally.short_name} declined to aid {defender.short_name} against {attacker.short_name}."
            )
            continue

        pair_atk = world.pair_key(ally_id, attacker_id)
        if pair_atk in world.trade_pacts:
            world.trade_pacts.remove(pair_atk)
        for tid in (ally_id, attacker_id):
            if tid in world.tributes and world.tributes[tid]["overlord"] in (ally_id, attacker_id):
                del world.tributes[tid]
        world.truces.pop(world.truce_key(ally_id, attacker_id), None)
        world.wars.append(pair_atk)
        new_rel = int(_clamp(min(-40, world.relations[ally_id][attacker_id] - 50), -100, 100))
        world.relations[ally_id][attacker_id] = new_rel
        world.relations[attacker_id][ally_id] = new_rel
        unrest_note = ""
        if ally.stability < 52.0:
            ally.stability = _clamp(ally.stability - 5.0, 5.0, 100.0)
            unrest_note = " (reluctant citizens protested entering a foreign war, -5 Stability)"
        notes.append(
            f"ALLIANCE HONORED! {ally.name} joined the war to defend its ally {defender.short_name} against {attacker.short_name}!{unrest_note}"
        )
    return notes

# Tactical counter matrix: (my_tactic, enemy_tactic) -> bonus multiplier
TACTIC_MATCHUPS: dict[tuple[str, str], float] = {
    ("phalanx_push", "skirmish_harass"): 0.14,
    ("phalanx_push", "feigned_retreat"): -0.18,
    ("phalanx_push", "flank_cavalry"): -0.12,
    ("flank_cavalry", "phalanx_push"): 0.16,
    ("flank_cavalry", "skirmish_harass"): 0.15,
    ("flank_cavalry", "shield_wall"): -0.14,
    ("skirmish_harass", "shield_wall"): 0.12,
    ("skirmish_harass", "phalanx_push"): -0.10,
    ("skirmish_harass", "flank_cavalry"): -0.14,
    ("shield_wall", "flank_cavalry"): 0.16,
    ("shield_wall", "phalanx_push"): 0.08,
    ("shield_wall", "feigned_retreat"): 0.14,
    ("feigned_retreat", "phalanx_push"): 0.22,
    ("feigned_retreat", "flank_cavalry"): 0.12,
    ("feigned_retreat", "shield_wall"): -0.16,
}


@dataclass
class BattleSideState:
    nation_id: str
    name: str
    doctrine_id: str
    troops: int
    initial_troops: int
    fleet: int
    morale: float
    training: float
    commander_skill: int
    commander_trait: str
    commander_name: str
    ruler_commanding: bool
    fortifications: float = 0.0


@dataclass
class BattleRoundReport:
    round_num: int
    attacker_tactic: str
    defender_tactic: str
    attacker_casualties: int
    defender_casualties: int
    attacker_morale: float
    defender_morale: float
    commander_controlled_player: bool
    narrative: str


@dataclass
class BattleResult:
    attacker_id: str
    defender_id: str
    terrain: str
    winner_side: str  # "attacker", "defender", "draw"
    attacker_losses: int
    defender_losses: int
    attacker_fleet_losses: int
    defender_fleet_losses: int
    rounds_fought: int
    player_visited_late: bool
    round_reports: list[BattleRoundReport] = field(default_factory=list)
    summary: str = ""
    naval_report: str = ""
    modifiers_summary: str = ""


# ---------------------------------------------------------------------------
# Deputy Decision-Making (When Ruler is Away with the Army!)
# ---------------------------------------------------------------------------

def run_deputy_capital_turn(nation: Nation, world: WorldState, rng: random.Random) -> list[str]:
    """Your Deputy runs the capital when you are still away on campaign at year start."""
    dep = nation.deputy
    p = nation.policy
    g = nation.greer
    actions: list[str] = [
        f"DISPATCH FROM {nation.capital.upper()}: While you remained in the field, "
        f"{dep.title} {dep.name} ({dep.personality}, Skill {dep.competence}/10) governed in your stead:"
    ]

    pers = dep.personality
    if pers == "Cautious Steward":
        if g.last_surplus < 2.0 or g.collapse_stage >= 2:
            p.capital_stance = "retrench"
            actions.append("  - Ordered prudent retrenchment to protect the treasury and halt infrastructure decay.")
        else:
            p.capital_stance = "maintain"
            actions.append("  - Maintained existing roads, granaries, and civic offices without risky expansion.")
        if g.soil_fertility < 62.0 and nation.grain_stores > 50.0:
            p.land_policy = "fallow_restoration"
            actions.append("  - Enforced fallow soil restoration across overworked estates.")
        p.tax_level = "moderate"
        p.coin_policy = "sound_coin"

    elif pers == "Ambitious Oligarch":
        p.land_policy = "favor_estates"
        p.slavery_policy = "expand_slavery"
        p.capital_stance = "expand" if nation.treasury > 90.0 else "maintain"
        p.tax_level = "heavy" if nation.treasury < 150.0 else "moderate"
        actions.append("  - Favored noble latifundia estates and raised levies on smallholders to fill aristocratic coffers.")
        if p.capital_stance == "expand":
            actions.append("  - Commissioned grand monuments in the capital, increasing maintenance burdens.")

    elif pers == "Populist Reformer":
        p.land_policy = "favor_smallholders"
        p.tax_level = "low" if nation.treasury > 120.0 else "moderate"
        p.slavery_policy = "restrict_manumit"
        p.coin_policy = "sound_coin"
        actions.append("  - Distributed debt relief to free smallholders and eased taxes, winning popular cheers.")

    elif pers == "Warhawk":
        p.tax_level = "heavy"
        p.tech_patronage = "none"
        p.capital_stance = "maintain"
        # Raises extra troops up to manpower pool ceiling
        doc = DOCTRINES[nation.doctrine_id]
        headroom = max(0, nation.max_levy_pool(doc) - nation.standing_troops)
        if nation.treasury > 80.0 and headroom >= 500:
            affordable = int((nation.treasury - 40.0) // 32.0) * 500
            add_troops = min(1500, affordable, (headroom // 500) * 500)
            if add_troops >= 500:
                nation.treasury -= (add_troops / 1000.0) * 32.0
                nation.standing_troops += add_troops
                actions.append(f"  - Levied {add_troops:,} fresh soldiers and raised war taxes to press the conflict.")
            else:
                actions.append("  - Imposed war taxes and diverted funds from scholars to military readiness.")
        else:
            actions.append("  - Tightened war taxes and drilled home garrisons.")

    elif pers == "Scholarly Patron":
        p.tech_patronage = "generous" if nation.treasury > 100.0 else "modest"
        p.capital_stance = "maintain"
        p.tax_level = "moderate"
        actions.append(f"  - Funded academies and workshops ({p.tech_patronage} patronage) focused on {nation.tech.focus}.")

    else:  # Corrupt Favorite
        skimmed = min(nation.treasury * 0.18, 45.0)
        nation.treasury = max(0.0, nation.treasury - skimmed)
        nation.stability = _clamp(nation.stability - 3.0, 0.0, 100.0)
        p.tax_level = "heavy"
        if nation.treasury < 60.0:
            p.coin_policy = "mild_debase"
            actions.append("  - Quietly debased the coinage while enriching palace cronies!")
        else:
            actions.append(f"  - Siphoned ~{skimmed:.0f} {nation.currency_name} in 'administrative fees' and raised taxes.")

    # Competence effect: low competence deputies can make minor blunders; high competence steadies stability
    if dep.competence >= 8:
        nation.stability = _clamp(nation.stability + 1.5, 0.0, 100.0)
        actions.append(f"  - {dep.name}'s steady hand kept the council calm (+1.5 stability).")
    elif dep.competence <= 4 and rng.random() < 0.5:
        nation.stability = _clamp(nation.stability - 2.5, 0.0, 100.0)
        actions.append(f"  - Rumors of {dep.name}'s fumbling administration unsettled citizens (-2.5 stability).")

    return actions


# ---------------------------------------------------------------------------
# General AI Tactical Choice
# ---------------------------------------------------------------------------

def choose_general_tactic(
    me: BattleSideState,
    enemy: BattleSideState,
    terrain: str,
    round_num: int,
    rng: random.Random,
) -> str:
    """Choose a battle tactic based on general's trait, doctrine, terrain, and battle state."""
    doc = DOCTRINES[me.doctrine_id]

    # Retreat if gravely losing and commander isn't reckless
    if round_num >= 2 and (me.morale < 28.0 or me.troops < me.initial_troops * 0.42):
        if me.commander_trait != "Reckless" and (me.commander_trait == "Cautious" or rng.random() < 0.55):
            return "orderly_withdraw"

    weights: dict[str, float] = {
        "phalanx_push": 1.0 * doc.heavy_infantry,
        "flank_cavalry": 1.0 * doc.cavalry,
        "skirmish_harass": 1.0 * doc.light_infantry,
        "shield_wall": 0.9,
        "feigned_retreat": 0.35 + (me.commander_skill / 20.0),
    }

    # Terrain adjustments
    if terrain in ("pass", "river", "siege"):
        weights["shield_wall"] += 0.65
        weights["flank_cavalry"] *= 0.45
    elif terrain == "plain":
        weights["flank_cavalry"] += 0.55
    elif terrain == "hills":
        weights["skirmish_harass"] += 0.45
        weights["shield_wall"] += 0.30

    # General trait bias
    trait = me.commander_trait
    if trait == "Aggressive":
        weights["phalanx_push"] += 0.7
        weights["flank_cavalry"] += 0.5
        weights["shield_wall"] *= 0.4
    elif trait == "Cautious":
        weights["shield_wall"] += 0.9
        weights["skirmish_harass"] += 0.5
        weights["feigned_retreat"] *= 0.3
    elif trait == "Tactician":
        weights["feigned_retreat"] += 0.65
        weights["flank_cavalry"] += 0.4
    elif trait == "Inspirational":
        weights["phalanx_push"] += 0.6
    elif trait == "Reckless":
        weights["phalanx_push"] += 0.8
        weights["feigned_retreat"] += 0.4
        weights["shield_wall"] *= 0.2

    # Smarter generals pick higher-weight options more consistently
    if me.commander_skill >= 8 and rng.random() < 0.65:
        return max(weights, key=weights.get)  # type: ignore[arg-type]

    choices = list(weights.keys())
    probs = [max(0.05, weights[c]) for c in choices]
    return rng.choices(choices, weights=probs, k=1)[0]


# ---------------------------------------------------------------------------
# Multi-Round Tactical Battle Resolver
# ---------------------------------------------------------------------------

def _doctrine_tactic_fit(doc_id: str, tactic: str) -> float:
    doc = DOCTRINES[doc_id]
    if tactic == "phalanx_push":
        return doc.heavy_infantry
    if tactic == "flank_cavalry":
        return doc.cavalry * 0.75 + doc.light_infantry * 0.25
    if tactic == "skirmish_harass":
        return doc.light_infantry * 0.80 + doc.cavalry * 0.20
    if tactic == "shield_wall":
        return doc.heavy_infantry * 0.65 + 0.45
    if tactic == "feigned_retreat":
        return (doc.cavalry + doc.light_infantry) * 0.52
    return 0.85


def resolve_battle(
    world: WorldState,
    event: BattleEvent,
    rng: random.Random,
    player_visits: bool = False,
    tactic_chooser: Callable[[BattleSideState, BattleSideState, str, int, list[BattleRoundReport]], str] | None = None,
    pre_battle_brief_fn: Callable[[str, str], None] | None = None,
) -> BattleResult:
    """
    Resolve a multi-round ancient battle.

    - If the player is already with the army (`event.player_already_present`), the player chooses
      tactics starting on Round 1.
    - If the player was in the capital and chooses to visit (`player_visits=True`), the player
      MISSES Round 1 (their General handles Round 1) and takes command from Round 2 onward!
    - If the player stays in the capital (`player_visits=False`), their General handles all rounds.
    """
    atk_n = world.nations[event.attacker_id]
    def_n = world.nations[event.defender_id]
    atk_doc = DOCTRINES[atk_n.doctrine_id]
    def_doc = DOCTRINES[def_n.doctrine_id]

    def init_morale(n: Nation, doc_id: str, ruler_here: bool) -> float:
        doc = DOCTRINES[doc_id]
        m = 62.0 + (n.army_training - 60.0) * 0.35 + (n.stability - 60.0) * 0.20
        if ruler_here:
            m += 7.0
        # Mercenary morale penalty if coin is debased or treasury is dry!
        if doc.mercenary_reliance >= 0.35:
            if n.coin_purity < 0.78:
                m -= (0.78 - n.coin_purity) * 45.0
            if n.treasury < 30.0:
                m -= 12.0
        return _clamp(m, 35.0, 98.0)

    atk_ruler = event.player_side == "attacker" and event.player_already_present
    def_ruler = event.player_side == "defender" and event.player_already_present

    atk = BattleSideState(
        nation_id=atk_n.id,
        name=atk_n.short_name,
        doctrine_id=atk_n.doctrine_id,
        troops=max(0, event.attacker_troops),
        initial_troops=max(0, event.attacker_troops),
        fleet=event.attacker_fleet,
        morale=init_morale(atk_n, atk_n.doctrine_id, atk_ruler),
        training=atk_n.army_training,
        commander_skill=atk_n.general.competence,
        commander_trait=atk_n.general.trait,
        commander_name=atk_n.general.name,
        ruler_commanding=atk_ruler,
        fortifications=0.0,
    )
    dfn = BattleSideState(
        nation_id=def_n.id,
        name=def_n.short_name,
        doctrine_id=def_n.doctrine_id,
        troops=max(0, event.defender_troops),
        initial_troops=max(0, event.defender_troops),
        fleet=event.defender_fleet,
        morale=init_morale(def_n, def_n.doctrine_id, def_ruler),
        training=def_n.army_training,
        commander_skill=def_n.general.competence,
        commander_trait=def_n.general.trait,
        commander_name=def_n.general.name,
        ruler_commanding=def_ruler,
        fortifications=def_n.fortifications,
    )

    # Coastal / naval prelude (active whenever fleets engage!)
    atk_fleet_loss = 0
    def_fleet_loss = 0
    naval_edge_atk = 0.0
    naval_report = ""
    if atk.fleet > 0 or dfn.fleet > 0:
        atk_sea = atk.fleet * atk_doc.naval * rng.uniform(0.85, 1.15)
        def_sea = dfn.fleet * def_doc.naval * rng.uniform(0.85, 1.15)
        if atk_sea > def_sea * 1.15:
            ratio_sea = atk_sea / max(1.0, def_sea)
            naval_edge_atk = min(0.24, 0.12 + min(0.12, (ratio_sea - 1.15) * 0.06))
            def_loss_frac = min(0.55, 0.22 + (ratio_sea - 1.15) * 0.08)
            def_fleet_loss = min(dfn.fleet, max(1, int(round(dfn.fleet * def_loss_frac)))) if dfn.fleet > 0 else 0
            # Winner losses scale with enemy naval threat, not winner's own fleet size!
            atk_fleet_loss = (
                min(atk.fleet, int(round((def_sea / max(1.0, atk_sea)) * min(atk.fleet, dfn.fleet) * 0.28)))
                if dfn.fleet > 0
                else 0
            )
            naval_report = (
                f"NAVAL CLASH: {atk.name}'s fleet ({atk.fleet} ships) swept {dfn.name}'s squadron ({dfn.fleet} ships) "
                f"[ships lost: {atk.name} -{atk_fleet_loss}, {dfn.name} -{def_fleet_loss}], "
                f"securing +{naval_edge_atk * 100:.0f}% coastal/supply combat edge!"
            )
        elif def_sea > atk_sea * 1.15:
            ratio_sea = def_sea / max(1.0, atk_sea)
            naval_edge_atk = -min(0.24, 0.12 + min(0.12, (ratio_sea - 1.15) * 0.06))
            atk_loss_frac = min(0.55, 0.22 + (ratio_sea - 1.15) * 0.08)
            atk_fleet_loss = min(atk.fleet, max(1, int(round(atk.fleet * atk_loss_frac)))) if atk.fleet > 0 else 0
            def_fleet_loss = (
                min(dfn.fleet, int(round((atk_sea / max(1.0, def_sea)) * min(atk.fleet, dfn.fleet) * 0.28)))
                if atk.fleet > 0
                else 0
            )
            landing_note = ""
            if event.terrain == "coastal" and ratio_sea >= 1.35 and atk.troops > 0:
                sink_rate = min(0.12, 0.04 + (ratio_sea - 1.35) * 0.03)
                sunk_troops = min(atk.troops, max(50, int(atk.troops * sink_rate)))
                atk.troops = max(0, atk.troops - sunk_troops)
                atk.morale = _clamp(atk.morale - 6.0, 0.0, 100.0)
                landing_note = f" and sank transports carrying {sunk_troops:,} troops before landing"
            naval_report = (
                f"NAVAL CLASH: {dfn.name}'s fleet ({dfn.fleet} ships) outfought {atk.name}'s squadron ({atk.fleet} ships) "
                f"[ships lost: {dfn.name} -{def_fleet_loss}, {atk.name} -{atk_fleet_loss}], "
                f"giving {dfn.name} +{abs(naval_edge_atk) * 100:.0f}% combat edge{landing_note}!"
            )
        else:
            min_fleet = min(atk.fleet, dfn.fleet) if (atk.fleet > 0 and dfn.fleet > 0) else max(atk.fleet, dfn.fleet)
            atk_fleet_loss = min(atk.fleet, max(1, int(round(min_fleet * 0.15)))) if atk.fleet > 0 else 0
            def_fleet_loss = min(dfn.fleet, max(1, int(round(min_fleet * 0.15)))) if dfn.fleet > 0 else 0
            naval_report = (
                f"NAVAL CLASH: {atk.name} ({atk.fleet} ships) and {dfn.name} ({dfn.fleet} ships) fought an indecisive "
                f"sea skirmish [ships lost: {atk.name} -{atk_fleet_loss}, {dfn.name} -{def_fleet_loss}]."
            )

        # Reflect surviving ships during subsequent tactical rounds
        atk.fleet = max(0, atk.fleet - atk_fleet_loss)
        dfn.fleet = max(0, dfn.fleet - def_fleet_loss)

    # Compute transparent battle modifiers (Training, Fortifications, Fleet)
    if event.terrain == "siege":
        fort_bonus = max(0.0, (def_n.fortifications / 200.0) - (atk_doc.siege - 1.0) * 0.25)
    else:
        fort_bonus = def_n.fortifications / 500.0
    atk_train_mult = 0.65 + atk.training / 160.0
    def_train_mult = 0.65 + dfn.training / 160.0
    modifiers_summary = (
        f"Battle Factors -> Training: {atk.name} {atk.training:.0f} (x{atk_train_mult:.2f}) vs "
        f"{dfn.name} {dfn.training:.0f} (x{def_train_mult:.2f}) | "
        f"{dfn.name} Forts {def_n.fortifications:.0f} (+{fort_bonus * 100:.0f}% def)"
    )
    if event.attacker_fleet > 0 or event.defender_fleet > 0:
        modifiers_summary += f" | Fleet: {event.attacker_fleet} vs {event.defender_fleet} ships"

    # Brief player on modifiers & naval clash BEFORE tactical command rounds begin!
    will_player_command = (
        event.is_player_involved
        and tactic_chooser is not None
        and (event.player_already_present or player_visits)
        and dfn.troops > 0
        and atk.troops > 0
    )
    if will_player_command and pre_battle_brief_fn is not None:
        pre_battle_brief_fn(modifiers_summary, naval_report)

    reports: list[BattleRoundReport] = []
    max_rounds = 4
    winner_side = "draw"
    visited_late = bool(event.is_player_involved and not event.player_already_present and player_visits)

    # Handle undefended realm (0 standing defending troops!) without spawning phantom soldiers
    if dfn.troops <= 0:
        wall_attrition = 0
        if def_n.fortifications >= 25.0 and atk.troops > 0:
            wall_attrition = min(atk.troops, int(atk.troops * (def_n.fortifications / (600.0 if event.terrain == "siege" else 1400.0))))
            atk.troops = max(0, atk.troops - wall_attrition)
        winner_side = "attacker" if atk.troops > 0 else "draw"
        wall_msg = (
            f" Local watchmen behind fortifications ({def_n.fortifications:.0f}) inflicted {wall_attrition:,} casualties before yielding."
            if wall_attrition > 0
            else ""
        )
        reports.append(
            BattleRoundReport(
                round_num=1,
                attacker_tactic="phalanx_push",
                defender_tactic="shield_wall",
                attacker_casualties=wall_attrition,
                defender_casualties=0,
                attacker_morale=round(atk.morale, 1),
                defender_morale=0.0,
                commander_controlled_player=False,
                narrative=f"{dfn.name} had no standing troops left to take the field! {atk.name} advanced virtually unopposed.{wall_msg}",
            )
        )
    elif atk.troops <= 0:
        winner_side = "defender"
        reports.append(
            BattleRoundReport(
                round_num=1,
                attacker_tactic="orderly_withdraw",
                defender_tactic="shield_wall",
                attacker_casualties=0,
                defender_casualties=0,
                attacker_morale=0.0,
                defender_morale=round(dfn.morale, 1),
                commander_controlled_player=False,
                narrative=f"{atk.name}'s landing force was shattered at sea before reaching the shore!",
            )
        )
    else:
        for rnd in range(1, max_rounds + 1):
            # Determine if player has direct command this round
            player_commands_this_round = False
            if event.is_player_involved and tactic_chooser is not None:
                if event.player_already_present:
                    player_commands_this_round = True
                elif visited_late and rnd >= 2:
                    player_commands_this_round = True

            # Update ruler presence on arrival in Round 2
            if visited_late and rnd == 2:
                if event.player_side == "attacker":
                    atk.ruler_commanding = True
                    atk.morale = _clamp(atk.morale + 5.0, 0.0, 100.0)
                elif event.player_side == "defender":
                    dfn.ruler_commanding = True
                    dfn.morale = _clamp(dfn.morale + 5.0, 0.0, 100.0)

            # Pick tactics for attacker & defender
            if player_commands_this_round and event.player_side == "attacker":
                atk_tac = tactic_chooser(atk, dfn, event.terrain, rnd, reports)
            else:
                atk_tac = choose_general_tactic(atk, dfn, event.terrain, rnd, rng)

            if player_commands_this_round and event.player_side == "defender":
                def_tac = tactic_chooser(dfn, atk, event.terrain, rnd, reports)
            else:
                def_tac = choose_general_tactic(dfn, atk, event.terrain, rnd, rng)

            # Handle withdrawal
            if atk_tac == "orderly_withdraw" or def_tac == "orderly_withdraw":
                if atk_tac == "orderly_withdraw" and def_tac != "orderly_withdraw":
                    atk_cas = min(atk.troops, int(atk.troops * rng.uniform(0.04, 0.08)))
                    def_cas = min(dfn.troops, int(dfn.troops * rng.uniform(0.01, 0.03)))
                    atk.troops = max(0, atk.troops - atk_cas)
                    dfn.troops = max(0, dfn.troops - def_cas)
                    winner_side = "defender"
                    narr = f"Round {rnd}: {atk.name} executed an orderly withdrawal from the field, ceding victory to {dfn.name}."
                elif def_tac == "orderly_withdraw" and atk_tac != "orderly_withdraw":
                    def_cas = min(dfn.troops, int(dfn.troops * rng.uniform(0.04, 0.08)))
                    atk_cas = min(atk.troops, int(atk.troops * rng.uniform(0.01, 0.03)))
                    atk.troops = max(0, atk.troops - atk_cas)
                    dfn.troops = max(0, dfn.troops - def_cas)
                    winner_side = "attacker"
                    narr = f"Round {rnd}: {dfn.name} withdrew in good order, leaving {atk.name} masters of the field."
                else:
                    atk_cas = min(atk.troops, int(atk.troops * 0.02))
                    def_cas = min(dfn.troops, int(dfn.troops * 0.02))
                    atk.troops = max(0, atk.troops - atk_cas)
                    dfn.troops = max(0, dfn.troops - def_cas)
                    winner_side = "draw"
                    narr = f"Round {rnd}: Both armies broke off contact simultaneously after an indecisive standoff."

                reports.append(
                    BattleRoundReport(
                        round_num=rnd,
                        attacker_tactic=atk_tac,
                        defender_tactic=def_tac,
                        attacker_casualties=atk_cas,
                        defender_casualties=def_cas,
                        attacker_morale=round(atk.morale, 1),
                        defender_morale=round(dfn.morale, 1),
                        commander_controlled_player=player_commands_this_round,
                        narrative=narr,
                    )
                )
                break

            # Compute combat effectiveness for this round
            atk_terrain = atk_doc.terrain_bonuses.get(event.terrain, 0.0)
            def_terrain = def_doc.terrain_bonuses.get(event.terrain, 0.0)
            # Defender gets natural terrain advantage + fortifications bonus on ALL home defense (stronger on sieges)
            def_home_edge = {"siege": 0.22, "pass": 0.16, "river": 0.12, "hills": 0.10}.get(event.terrain, 0.03) + fort_bonus

            atk_match = TACTIC_MATCHUPS.get((atk_tac, def_tac), 0.0)
            def_match = TACTIC_MATCHUPS.get((def_tac, atk_tac), 0.0)

            atk_cmd = (atk.commander_skill - 5) * 0.025 + (0.06 if atk.ruler_commanding else 0.0)
            def_cmd = (dfn.commander_skill - 5) * 0.025 + (0.06 if dfn.ruler_commanding else 0.0)

            atk_power = (
                (max(1, atk.troops) ** 0.88)
                * _doctrine_tactic_fit(atk.doctrine_id, atk_tac)
                * atk_train_mult
                * (0.75 + atk.morale / 240.0)
                * (1.0 + atk_terrain + atk_match + atk_cmd + naval_edge_atk)
                * rng.uniform(0.88, 1.14)
            )
            def_power = (
                (max(1, dfn.troops) ** 0.88)
                * _doctrine_tactic_fit(dfn.doctrine_id, def_tac)
                * def_train_mult
                * (0.75 + dfn.morale / 240.0)
                * (1.0 + def_terrain + def_match + def_cmd + def_home_edge - naval_edge_atk)
                * rng.uniform(0.88, 1.14)
            )

            # Feigned retreat backfire chance if poorly trained/low morale
            if atk_tac == "feigned_retreat" and (atk.morale < 48.0 or atk.training < 62.0) and rng.random() < 0.35:
                atk_power *= 0.65
            if def_tac == "feigned_retreat" and (dfn.morale < 48.0 or dfn.training < 62.0) and rng.random() < 0.35:
                def_power *= 0.65

            ratio = atk_power / max(1.0, def_power)
            # Casualties (defensive shield_wall softens raw losses)
            atk_loss_rate = _clamp(0.11 / max(0.45, ratio), 0.03, 0.26)
            def_loss_rate = _clamp(0.11 * min(2.2, ratio), 0.03, 0.26)
            if atk_tac == "shield_wall":
                atk_loss_rate *= 0.75
            if def_tac == "shield_wall":
                def_loss_rate *= 0.75

            atk_cas = min(atk.troops, max(1, int(atk.troops * atk_loss_rate)))
            def_cas = min(dfn.troops, max(1, int(dfn.troops * def_loss_rate)))
            atk.troops = max(0, atk.troops - atk_cas)
            dfn.troops = max(0, dfn.troops - def_cas)

            # Morale shift
            atk_morale_delta = (ratio - 1.0) * 16.0 - atk_loss_rate * 48.0
            def_morale_delta = ((1.0 / max(0.3, ratio)) - 1.0) * 16.0 - def_loss_rate * 48.0
            atk.morale = _clamp(atk.morale + atk_morale_delta, 0.0, 100.0)
            dfn.morale = _clamp(dfn.morale + def_morale_delta, 0.0, 100.0)

            atk_label = TACTICS[atk_tac]["name"]
            def_label = TACTICS[def_tac]["name"]
            if ratio > 1.15:
                edge_text = f"{atk.name} seized the initiative and drove {dfn.name} back!"
            elif ratio < 0.85:
                edge_text = f"{dfn.name} held the upper hand and bloodied {atk.name}'s ranks!"
            else:
                edge_text = "Shield clashed on shield in a brutal, swaying struggle."

            late_tag = ""
            if visited_late and rnd == 1:
                late_tag = " [You were still riding to the field; your general directed Round 1.]"
            elif visited_late and rnd == 2:
                late_tag = " [You galloped onto the field and assumed direct command!]"

            narr = (
                f"Round {rnd}: {atk.name} used {atk_label} vs {dfn.name}'s {def_label}. "
                f"{edge_text} Losses: {atk.name} -{atk_cas:,}, {dfn.name} -{def_cas:,}.{late_tag}"
            )
            reports.append(
                BattleRoundReport(
                    round_num=rnd,
                    attacker_tactic=atk_tac,
                    defender_tactic=def_tac,
                    attacker_casualties=atk_cas,
                    defender_casualties=def_cas,
                    attacker_morale=round(atk.morale, 1),
                    defender_morale=round(dfn.morale, 1),
                    commander_controlled_player=player_commands_this_round,
                    narrative=narr,
                )
            )

            # Check for rout / break
            if dfn.troops <= 0 or dfn.morale < 18.0 or dfn.troops < dfn.initial_troops * 0.25:
                winner_side = "attacker"
                rout_extra = min(dfn.troops, int(dfn.troops * 0.14))
                dfn.troops = max(0, dfn.troops - rout_extra)
                reports[-1].narrative += f" {dfn.name}'s line broke in rout!"
                break
            if atk.troops <= 0 or atk.morale < 18.0 or atk.troops < atk.initial_troops * 0.25:
                winner_side = "defender"
                rout_extra = min(atk.troops, int(atk.troops * 0.14))
                atk.troops = max(0, atk.troops - rout_extra)
                reports[-1].narrative += f" {atk.name}'s line shattered in retreat!"
                break
        else:
            # Decide after final round by remaining morale & casualty ratio
            atk_score = atk.morale + (atk.troops / max(1, atk.initial_troops)) * 35.0
            def_score = dfn.morale + (dfn.troops / max(1, dfn.initial_troops)) * 35.0
            if atk_score > def_score + 6.0:
                winner_side = "attacker"
            elif def_score > atk_score + 6.0:
                winner_side = "defender"
            else:
                winner_side = "draw"

    atk_total_loss = max(0, atk.initial_troops - atk.troops)
    def_total_loss = max(0, dfn.initial_troops - dfn.troops)

    if winner_side == "attacker":
        summary = (
            f"VICTORY FOR {atk.name.upper()} on {event.terrain} ground! "
            f"({atk.name} lost {atk_total_loss:,}; {dfn.name} lost {def_total_loss:,})."
        )
    elif winner_side == "defender":
        summary = (
            f"VICTORY FOR {dfn.name.upper()} on {event.terrain} ground! "
            f"({dfn.name} lost {def_total_loss:,}; {atk.name} lost {atk_total_loss:,})."
        )
    else:
        summary = (
            f"BLOODY STALEMATE between {atk.name} and {dfn.name}! "
            f"({atk.name} lost {atk_total_loss:,}; {dfn.name} lost {def_total_loss:,})."
        )

    return BattleResult(
        attacker_id=atk.nation_id,
        defender_id=dfn.nation_id,
        terrain=event.terrain,
        winner_side=winner_side,
        attacker_losses=atk_total_loss,
        defender_losses=def_total_loss,
        attacker_fleet_losses=atk_fleet_loss,
        defender_fleet_losses=def_fleet_loss,
        rounds_fought=len(reports),
        player_visited_late=visited_late,
        round_reports=reports,
        summary=summary,
        naval_report=naval_report,
        modifiers_summary=modifiers_summary,
    )


def apply_battle_and_campaign_outcome(
    world: WorldState,
    campaign: Campaign,
    result: BattleResult,
    rng: random.Random,
) -> list[str]:
    """Apply casualties, plunder, province conquest, tribute, and campaign progress to WorldState."""
    notes: list[str] = []
    atk = world.nations[campaign.attacker_id]
    dfn = world.nations[campaign.defender_id]

    # Apply casualties to standing troops and population (no phantom troop floor!)
    atk.standing_troops = max(0, atk.standing_troops - int(result.attacker_losses * 0.72))
    dfn.standing_troops = max(0, dfn.standing_troops - int(result.defender_losses * 0.72))
    atk.smallholders = max(6.0, atk.smallholders - result.attacker_losses / 1800.0)
    dfn.smallholders = max(6.0, dfn.smallholders - result.defender_losses / 1800.0)
    atk.fleet = max(0, atk.fleet - result.attacker_fleet_losses)
    dfn.fleet = max(0, dfn.fleet - result.defender_fleet_losses)

    campaign.troops_committed = min(atk.standing_troops, max(0, campaign.troops_committed - result.attacker_losses))
    campaign.fleet_committed = min(atk.fleet, max(0, campaign.fleet_committed - result.attacker_fleet_losses))
    campaign.turns_active += 1
    campaign.surprise_attack = False

    # Ongoing combat deepens wartime bitterness
    cur_rel = world.relations[atk.id][dfn.id]
    new_rel = int(_clamp(cur_rel - 6, -100, 100))
    world.relations[atk.id][dfn.id] = new_rel
    world.relations[dfn.id][atk.id] = new_rel

    # General & morale records
    if result.winner_side == "attacker":
        atk.general.battles_won += 1
        dfn.general.battles_lost += 1
        atk.prestige = _clamp(atk.prestige + 4.5, 0.0, 100.0)
        dfn.prestige = _clamp(dfn.prestige - 4.0, 0.0, 100.0)
        dfn.stability = _clamp(dfn.stability - 4.5, 0.0, 100.0)
        campaign.progress += 55.0 if campaign.objective == "raid" else 48.0
    elif result.winner_side == "defender":
        dfn.general.battles_won += 1
        atk.general.battles_lost += 1
        dfn.prestige = _clamp(dfn.prestige + 4.5, 0.0, 100.0)
        atk.prestige = _clamp(atk.prestige - 4.0, 0.0, 100.0)
        atk.stability = _clamp(atk.stability - 4.5, 0.0, 100.0)
        campaign.progress -= 35.0
    else:
        campaign.progress += 15.0

    # Check if campaign fails or achieves its objective
    campaign_ended = False

    if result.winner_side == "defender" or campaign.troops_committed < 900:
        notes.append(f"{atk.short_name}'s campaign against {dfn.short_name} was repulsed and withdrew!")
        campaign_ended = True
    elif campaign.objective in ("raid", "naval_raid") and result.winner_side == "attacker":
        plunder_coin = min(dfn.treasury * 0.25, rng.uniform(35.0, 85.0))
        plunder_grain = min(dfn.grain_stores * 0.22, rng.uniform(18.0, 42.0))
        captives = min(rng.uniform(1.8, 4.5), max(0.0, dfn.smallholders - 5.0))
        dfn.treasury = max(0.0, dfn.treasury - plunder_coin)
        atk.treasury += plunder_coin
        dfn.grain_stores = max(0.0, dfn.grain_stores - plunder_grain)
        atk.grain_stores += plunder_grain
        dfn.smallholders -= captives
        atk.slaves += captives
        raid_cap_loss = min(2.5, max(0.0, dfn.greer.capital - 12.0))
        dfn.greer.capital -= raid_cap_loss
        dfn.greer.waste += raid_cap_loss
        notes.append(
            f"RAID SUCCEEDED! {atk.short_name} carried off {plunder_coin:.0f} {atk.currency_name}, "
            f"{plunder_grain:.0f}k grain, and {captives:.1f}k captives from {dfn.short_name}."
        )
        campaign_ended = True
    elif campaign.objective == "conquer_border" and campaign.progress >= 75.0:
        if dfn.provinces > 1:
            dfn.provinces -= 1
            atk.provinces += 1
            shifted_farmers = dfn.smallholders * 0.16
            dfn.smallholders = max(6.0, dfn.smallholders - shifted_farmers)
            atk.smallholders += shifted_farmers * 0.65
            atk.slaves += shifted_farmers * 0.35
            # Capturing fresh land eases ecological strain slightly for the victor!
            atk.greer.virgin_land = _clamp(atk.greer.virgin_land + 10.0, 0.0, 100.0)
            atk.greer.soil_fertility = _clamp(atk.greer.soil_fertility + 4.0, 15.0, 120.0)
            atk.prestige = _clamp(atk.prestige + 8.0, 0.0, 100.0)
            dfn.stability = _clamp(dfn.stability - 8.0, 0.0, 100.0)
            notes.append(
                f"PROVINCE CONQUERED! {atk.short_name} annexed a border province from {dfn.short_name} "
                f"(now {atk.provinces} vs {dfn.provinces} provinces)!"
            )
        else:
            # Forced vassalage/tribute if down to capital province
            tribute_amt = round(max(25.0, dfn.treasury * 0.15 + 22.0), 1)
            world.tributes[dfn.id] = {"overlord": atk.id, "amount": tribute_amt}
            notes.append(
                f"{dfn.short_name} bowed before {atk.short_name}, agreeing to pay {tribute_amt:.0f} annual tribute!"
            )
            pair = world.pair_key(atk.id, dfn.id)
            if pair in world.wars:
                world.wars.remove(pair)
            world.set_truce(atk.id, dfn.id, 4)
            world.campaigns = [c for c in world.campaigns if c is campaign or {c.attacker_id, c.defender_id} != {atk.id, dfn.id}]
        campaign_ended = True
    elif campaign.objective == "besiege_capital" and campaign.progress >= 85.0:
        plunder = min(dfn.treasury * 0.40, 150.0)
        dfn.treasury = max(0.0, dfn.treasury - plunder)
        atk.treasury += plunder
        tribute_amt = round(max(28.0, 20.0 + dfn.provinces * 7.0), 1)
        world.tributes[dfn.id] = {"overlord": atk.id, "amount": tribute_amt}
        siege_cap_loss = min(6.0, max(0.0, dfn.greer.capital - 12.0))
        dfn.greer.capital -= siege_cap_loss
        dfn.greer.waste += siege_cap_loss
        dfn.fortifications = max(15.0, dfn.fortifications - 15.0)
        atk.prestige = _clamp(atk.prestige + 12.0, 0.0, 100.0)
        notes.append(
            f"{dfn.capital.upper()} HUMBLED! {atk.short_name} took {plunder:.0f} in spoils and imposed "
            f"{tribute_amt:.0f}/yr tribute on {dfn.short_name}!"
        )
        pair = world.pair_key(atk.id, dfn.id)
        if pair in world.wars:
            world.wars.remove(pair)
        world.set_truce(atk.id, dfn.id, 4)
        world.campaigns = [c for c in world.campaigns if c is campaign or {c.attacker_id, c.defender_id} != {atk.id, dfn.id}]
        campaign_ended = True
    else:
        notes.append(
            f"The campaign in {dfn.short_name} continues into the next season (progress {campaign.progress:.0f}%, "
            f"{campaign.troops_committed:,} troops holding the field)."
        )

    if campaign_ended:
        if campaign in world.campaigns:
            world.campaigns.remove(campaign)
        # If the ruler marched with a 1-year border campaign that ended, they return home;
        # if distant (distance_years >= 2), they are still on the road unless returning_home!
        if atk.ruler_location == campaign.id:
            if campaign.distance_years <= 1 or campaign.returning_home:
                atk.ruler_location = "capital"
                notes.append(f"The ruler of {atk.short_name} marched back to {atk.capital} with the returning host.")
            else:
                # Distant campaign just wrapped up: ruler is traveling home (away 1 more turn)
                atk.ruler_location = "returning"
                notes.append(
                    f"The distant campaign ended, but the long journey home means {atk.short_name}'s ruler "
                    f"will not reach {atk.capital} before next spring's council!"
                )
    else:
        # Campaign persists into next year: if ruler marched with it, they remain away in the field!
        if campaign.ruler_present and atk.ruler_location == campaign.id:
            notes.append(
                f"With the campaign ongoing in {dfn.short_name}, {atk.short_name}'s ruler winters in the field camp!"
            )

    return notes


def build_battle_events(world: WorldState) -> list[tuple[Campaign, BattleEvent]]:
    """Build battle events for all active campaigns this year."""
    events: list[tuple[Campaign, BattleEvent]] = []
    for camp in list(world.campaigns):
        atk = world.nations[camp.attacker_id]
        dfn = world.nations[camp.defender_id]
        if not atk.alive or not dfn.alive or not world.at_war(atk.id, dfn.id):
            world.campaigns.remove(camp)
            if atk.ruler_location == camp.id:
                atk.ruler_location = "capital"
            continue

        # Ensure committed forces stay consistent after plagues, uprisings, or storms
        camp.troops_committed = min(camp.troops_committed, atk.standing_troops)
        camp.fleet_committed = min(camp.fleet_committed, atk.fleet)
        if camp.troops_committed < 500:
            world.campaigns.remove(camp)
            if atk.ruler_location == camp.id:
                atk.ruler_location = "capital"
            continue

        # Defender commits strictly available home garrison & ships (never double-counting deployed forces!)
        dfn_deployed_elsewhere = sum(c.troops_committed for c in world.campaigns if c.attacker_id == dfn.id)
        dfn_troops = max(0, dfn.standing_troops - dfn_deployed_elsewhere)
        dfn_fleet_deployed = sum(c.fleet_committed for c in world.campaigns if c.attacker_id == dfn.id)
        is_naval_context = camp.terrain == "coastal" or camp.objective == "naval_raid" or camp.fleet_committed > 0
        dfn_fleet = max(0, dfn.fleet - dfn_fleet_deployed) if (is_naval_context and dfn.is_coastal) else 0

        is_player = world.player_id in (atk.id, dfn.id)
        player_side = "attacker" if world.player_id == atk.id else ("defender" if world.player_id == dfn.id else None)
        player_already_present = False
        if player_side == "attacker":
            player_already_present = camp.ruler_present and atk.ruler_location == camp.id
        elif player_side == "defender":
            # Defending ruler is at home if in capital and enemy besieges capital or invades home borders?
            # Even on defense, border battles happen at the frontier—ruler in capital can choose to ride out (visit)!
            # If besieging the capital itself and ruler is in capital, ruler is already present!
            player_already_present = camp.objective == "besiege_capital" and dfn.ruler_location == "capital" and dfn_troops > 0

        # A confrontation is "complicated" when significant forces clash, rough terrain/siege, or close odds
        total_men = camp.troops_committed + dfn_troops
        complicated = dfn_troops > 0 and (
            total_men >= 4000
            or camp.terrain in ("pass", "river", "siege", "coastal")
            or camp.objective in ("conquer_border", "besiege_capital")
            or camp.surprise_attack
        )
        terrain = "siege" if (camp.objective == "besiege_capital" and camp.progress >= 35.0) else camp.terrain

        prefix = "[SURPRISE ATTACK!] " if camp.surprise_attack else ""
        fleet_txt = f" | Ships: {camp.fleet_committed} vs {dfn_fleet}" if (camp.fleet_committed > 0 or dfn_fleet > 0) else ""
        desc = (
            f"{prefix}{atk.name} ({camp.troops_committed:,} troops, Train {atk.army_training:.0f}, Gen. {camp.general_name}) "
            f"clashes with {dfn.name} ({dfn_troops:,} troops, Train {dfn.army_training:.0f}, Forts {dfn.fortifications:.0f}, "
            f"Gen. {dfn.general.name}) on {terrain} terrain [{camp.objective.replace('_', ' ')}]{fleet_txt}."
        )
        ev = BattleEvent(
            campaign_id=camp.id,
            attacker_id=atk.id,
            defender_id=dfn.id,
            terrain=terrain,
            attacker_troops=camp.troops_committed,
            defender_troops=dfn_troops,
            attacker_fleet=camp.fleet_committed,
            defender_fleet=dfn_fleet,
            is_player_involved=is_player,
            player_side=player_side,
            player_already_present=player_already_present,
            complicated=complicated,
            description=desc,
            is_surprise_attack=camp.surprise_attack,
        )
        events.append((camp, ev))
    return events


def launch_player_campaign(
    world: WorldState,
    target_id: str,
    objective: str,
    troops: int,
    fleet: int,
    ruler_goes_with_army: bool,
) -> tuple[bool, str]:
    """Create a player military campaign; optionally declare war if not yet at war."""
    player = world.nations[world.player_id]
    target = world.nations[target_id]
    if not target.alive:
        return False, f"{target.short_name} is no longer an active power."

    if ruler_goes_with_army and player.ruler_location != "capital":
        return False, f"You are already committed to field operations ({player.ruler_location}) and cannot march with a second army!"

    already_committed = sum(c.troops_committed for c in world.campaigns if c.attacker_id == player.id)
    avail = max(0, player.standing_troops - already_committed)
    if troops < 1000 or troops > avail:
        return False, f"Invalid troop commitment (available standing/levied troops: {avail:,})."
    already_fleet = sum(c.fleet_committed for c in world.campaigns if c.attacker_id == player.id)
    avail_fleet = max(0, player.fleet - already_fleet)
    if fleet < 0 or fleet > avail_fleet:
        return False, f"Invalid fleet commitment (available ships: {avail_fleet})."

    route = get_route_info(player.id, target_id)
    if route["route"] == "sea" and fleet < 8:
        return False, f"An overseas campaign against {target.short_name} requires at least 8 warships to transport troops!"

    # Ensure war state (respecting Peace Truces!)
    ally_msgs: list[str] = []
    if not world.at_war(player.id, target_id):
        truce_left = world.truce_years(player.id, target_id)
        if truce_left > 0:
            return False, f"Cannot attack {target.short_name}: a Peace Truce holds for {truce_left} more year(s)."
        pair = world.pair_key(player.id, target_id)
        if pair in world.trade_pacts:
            world.trade_pacts.remove(pair)
        if pair in world.alliances:
            world.alliances.remove(pair)
            player.prestige = _clamp(player.prestige - 10.0, 0.0, 100.0)
        # Void any tribute between warring parties
        for tid in (player.id, target_id):
            if tid in world.tributes and world.tributes[tid]["overlord"] in (player.id, target_id):
                del world.tributes[tid]
        world.wars.append(pair)
        new_rel = max(-100, min(-40, world.relations[player.id][target_id] - 60))
        world.relations[player.id][target_id] = new_rel
        world.relations[target_id][player.id] = new_rel
        ally_msgs = call_defensive_allies(world, player.id, target_id)
        for am in ally_msgs:
            world.chronicle.append(f"Year {world.year}: {am}")

    terrain = "coastal" if (objective == "naval_raid" and target.is_coastal) else str(route["terrain"])
    camp = Campaign(
        id=f"C{world.next_campaign_num}",
        attacker_id=player.id,
        defender_id=target_id,
        objective=objective,
        troops_committed=troops,
        fleet_committed=fleet,
        distance_years=int(route["distance"]),
        terrain=terrain,
        general_name=player.general.name,
        ruler_present=ruler_goes_with_army,
    )
    world.next_campaign_num += 1
    world.campaigns.append(camp)

    home_troops = max(0, avail - troops)
    home_ships = max(0, avail_fleet - fleet)
    ally_suffix = (" " + " ".join(ally_msgs)) if ally_msgs else ""
    garrison_note = f" (Leaving {home_troops:,} troops and {home_ships} ships to guard home.)"

    if ruler_goes_with_army:
        player.ruler_location = camp.id
        return (
            True,
            f"You take personal command of {troops:,} troops marching on {target.short_name} ({objective.replace('_', ' ')}).{garrison_note} "
            f"If the campaign stretches into next year, {player.deputy.title} {player.deputy.name} will govern {player.capital}!{ally_suffix}",
        )
    return (
        True,
        f"General {player.general.name} departs with {troops:,} troops toward {target.short_name} ({objective.replace('_', ' ')}).{garrison_note} "
        f"You remain in {player.capital}.{ally_suffix}",
    )
