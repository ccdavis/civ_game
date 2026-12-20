"""Interactive text interface for Kalyria."""

from __future__ import annotations

import json
import random
import sys
from pathlib import Path

from kalyria.economy import PATRONAGE_COSTS, estimate_grain_balance, estimate_greer_breakdown
from kalyria.espionage import COVERT_OPS, eligible_third_parties, estimate_covert_odds, run_covert_operation
from kalyria.map_view import generate_svg_map, render_ascii_map
from kalyria.military import (
    TACTICS,
    BattleRoundReport,
    BattleSideState,
    advise_battle_tactic,
    evaluate_transit_permission,
    launch_player_campaign,
    run_deputy_capital_turn,
)
from kalyria.models import BattleEvent, Campaign, Nation, WorldState
from kalyria.simulation import (
    DEPUTY_CANDIDATE_POOL,
    GENERAL_CANDIDATE_POOL,
    PRISONER_EXCHANGE_MODES,
    YearSummary,
    appoint_new_deputy,
    appoint_new_general,
    build_warships,
    buy_grain,
    diplomacy_action,
    disband_troops,
    drill_army,
    evaluate_peace_willingness,
    evaluate_prisoner_exchange,
    hold_civic_festival,
    invest_in_agriculture,
    load_world,
    prisoner_exchange_action,
    recruit_troops,
    save_world,
    simulate_year,
    start_military_reform,
    strengthen_fortifications,
)
from kalyria.world_data import (
    DOCTRINES,
    WORLD_OVERVIEW,
    create_initial_nations,
    create_new_world,
    find_transit_routes,
    get_route_info,
    is_direct_neighbor,
)


class Style:
    """Optional ANSI terminal styling."""

    def __init__(self, use_color: bool = True) -> None:
        self.on = use_color and sys.stdout.isatty()

    def _w(self, code: str, text: str) -> str:
        return f"\033[{code}m{text}\033[0m" if self.on else text

    def bold(self, t: str) -> str:
        return self._w("1", t)

    def gold(self, t: str) -> str:
        return self._w("1;33", t)

    def cyan(self, t: str) -> str:
        return self._w("36", t)

    def green(self, t: str) -> str:
        return self._w("32", t)

    def red(self, t: str) -> str:
        return self._w("1;31", t)

    def dim(self, t: str) -> str:
        return self._w("2", t)


class KalyriaCLI:
    def __init__(self, use_color: bool = True, save_dir: str | Path = "saves", map_dir: str | Path = "maps") -> None:
        self.s = Style(use_color=use_color)
        self.save_dir = Path(save_dir)
        self.map_dir = Path(map_dir)
        self.world: WorldState | None = None

    def ask(self, prompt: str = "> ") -> str:
        try:
            return input(self.s.gold(prompt)).strip()
        except EOFError:
            return "q"

    def pause(self, msg: str = "Press Enter to continue...") -> None:
        if sys.stdin.isatty():
            try:
                input(self.s.dim(msg))
            except EOFError:
                pass

    def hr(self, ch: str = "=", width: int = 78) -> None:
        print(self.s.dim(ch * width))

    # -----------------------------------------------------------------------
    # Startup & New Game Setup
    # -----------------------------------------------------------------------

    def run(self, load_path: str | None = None, seed: int | None = None) -> None:
        if load_path:
            try:
                self.world = load_world(load_path)
            except (OSError, json.JSONDecodeError, KeyError, TypeError, ValueError) as exc:
                print(self.s.red(f"Failed to load save '{load_path}': {exc}"))
                return
            print(self.s.green(f"Loaded save from {load_path} (Year {self.world.year})."))
            self.main_loop()
            return

        self.hr()
        print(self.s.gold("  KALYRIA: CHRONICLES OF THE LONG DESCENT"))
        print(self.s.dim("  An Ancient Civilization Strategy Simulation of Growth & Decline"))
        self.hr()
        print("\n  [1] Begin New Chronicle")
        print("  [2] Load Saved Chronicle")
        print("  [3] View Reference Map of Kalyria")
        print("  [q] Quit\n")

        while True:
            choice = self.ask("Select option: ").lower()
            if choice in ("1", ""):
                self.setup_new_game(seed=seed)
                if self.world is not None:
                    self.main_loop()
                return
            if choice == "2":
                if self.load_menu():
                    self.main_loop()
                    return
            elif choice == "3":
                print(render_ascii_map(None))
                svg = generate_svg_map(self.map_dir / "kalyria_map.svg", None)
                print(self.s.cyan(f"Reference SVG map saved to: {svg.resolve()}\n"))
            elif choice == "q":
                return

    def setup_new_game(self, seed: int | None = None) -> None:
        print("\n" + self.s.bold(WORLD_OVERVIEW))
        print(render_ascii_map(None))
        svg_path = generate_svg_map(self.map_dir / "kalyria_map.svg", None)
        print(self.s.cyan(f"  [Parchment reference map written to {svg_path}]"))
        self.pause()

        nations = create_initial_nations()
        ordered_ids = list(nations.keys())

        print("\n" + self.s.gold("CHOOSE YOUR CIVILIZATION"))
        self.hr("-")
        for idx, nid in enumerate(ordered_ids, 1):
            n = nations[nid]
            doc = DOCTRINES[n.doctrine_id]
            print(
                f"  [{idx}] {self.s.bold(n.name)} — Capital: {n.capital} ({n.currency_name})\n"
                f"      Region: {n.region_desc}\n"
                f"      {n.society_desc}\n"
                f"      Pop: {n.total_population:.0f}k (Slaves {n.slave_ratio*100:.0f}%, Monetized {n.monetization*100:.0f}%) | "
                f"Soil {n.greer.soil_fertility:.0f} | Capital {n.greer.capital:.0f} | "
                f"Native Doctrine: {doc.name}\n"
                f"      Traits: Attractive {n.attractiveness}/10 | Friendly {n.friendliness}/10 | "
                f"Warlike {n.warlikeness}/10 | Industrious {n.industriousness}/10\n"
            )

        chosen_nid: str | None = None
        while chosen_nid is None:
            raw = self.ask(f"Pick a civilization (1-{len(ordered_ids)}): ")
            if raw.lower() == "q":
                return
            if raw.isdigit() and 1 <= int(raw) <= len(ordered_ids):
                chosen_nid = ordered_ids[int(raw) - 1]
            else:
                print("Please enter a valid number.")

        chosen_nation = nations[chosen_nid]
        native_doc = DOCTRINES[chosen_nation.doctrine_id]

        print("\n" + self.s.gold(f"CHOOSE STARTING MILITARY DOCTRINE FOR {chosen_nation.name.upper()}"))
        print(
            self.s.dim(
                "You may adopt your realm's native tradition or forge a different military model at the start.\n"
                "(Reforming your military later is possible, but takes 4–7 years and heavy coin!)"
            )
        )
        self.hr("-")
        doc_ids = list(DOCTRINES.keys())
        for idx, did in enumerate(doc_ids, 1):
            d = DOCTRINES[did]
            tag = self.s.green(" [NATIVE]") if did == native_doc.id else ""
            print(
                f"  [{idx}] {self.s.bold(d.name)}{tag}\n"
                f"      Org: {d.organization}\n"
                f"      {d.description}\n"
                f"      Ratings -> Heavy:{d.heavy_infantry:.2f} Light:{d.light_infantry:.2f} "
                f"Cav:{d.cavalry:.2f} Navy:{d.naval:.2f} Siege:{d.siege:.2f} | "
                f"Standing:{d.standing_ratio*100:.0f}% Merc:{d.mercenary_reliance*100:.0f}%\n"
                f"      + {d.strengths}\n"
                f"      - {d.weaknesses}\n"
            )

        chosen_doc_id = native_doc.id
        while True:
            raw = self.ask(f"Select doctrine (1-{len(doc_ids)}, or Enter for native {native_doc.id}): ")
            if raw.lower() == "q":
                return
            if raw == "":
                break
            if raw.isdigit() and 1 <= int(raw) <= len(doc_ids):
                chosen_doc_id = doc_ids[int(raw) - 1]
                break
            print("Please enter a valid number or press Enter.")

        game_seed = seed if seed is not None else random.randint(100, 999999)
        self.world = create_new_world(chosen_nid, chosen_doc_id, seed=game_seed, max_years=50)
        generate_svg_map(self.map_dir / "kalyria_map.svg", self.world)
        print(
            self.s.green(
                f"\nYou now rule {self.world.nations[chosen_nid].name} under the {DOCTRINES[chosen_doc_id].name} tradition!"
            )
        )
        self.pause()

    # -----------------------------------------------------------------------
    # Main Annual Loop
    # -----------------------------------------------------------------------

    def main_loop(self) -> None:
        assert self.world is not None
        while not self.world.game_over:
            w = self.world
            p = w.nations[w.player_id]
            self.print_banner(w, p)

            started_in_capital = p.ruler_location == "capital"
            deputy_ran = False
            deputy_lines: list[str] = []

            if not started_in_capital:
                # Ruler is away with the army or returning home -> Deputy runs the capital!
                rng = random.Random(w.rng_seed + w.year * 7919)
                deputy_lines = run_deputy_capital_turn(p, w, rng)
                deputy_ran = True
                print("\n" + self.s.cyan("\n".join(deputy_lines)))
                keep_playing = self.field_camp_menu(w, p)
                if not keep_playing:
                    return
            else:
                outcome = self.capital_council_menu(w, p)
                if outcome == "quit":
                    return
                if outcome == "reload":
                    continue

            # Simulate the year and play out consequences.
            # If the ruler started the year in the capital and chose to march out with an army,
            # their own council choices apply this year; the deputy takes over starting NEXT year.
            summary = simulate_year(
                world=w,
                visit_prompt_fn=self.prompt_visit_battlefield,
                tactic_chooser_fn=self.prompt_battle_tactic,
                post_visit_stay_fn=self.prompt_post_visit_stay,
                deputy_already_ran=(deputy_ran or started_in_capital),
                battle_announce_fn=self.announce_incoming_battle,
                pre_battle_brief_fn=self.print_pre_battle_brief,
                transit_prompt_fn=self.prompt_transit_request,
            )
            if deputy_ran:
                summary.deputy_report = deputy_lines
            self.print_year_summary(summary)
            generate_svg_map(self.map_dir / "kalyria_map.svg", w)

            if w.game_over:
                self.print_endgame_chronicle(w)
                if p.alive and not w.endless_mode:
                    ans = self.ask("Continue governing in Endless Mode? (y/n): ").lower()
                    if ans == "y":
                        w.endless_mode = True
                        w.game_over = False

    def print_banner(self, w: WorldState, p: Nation) -> None:
        self.hr("=")
        g = p.greer
        stage_names = [
            self.s.green("Prosperous / Stable"),
            self.s.gold("Overextended"),
            self.s.red("MAINTENANCE CRISIS"),
            self.s.red("IMPERIAL DECLINE I"),
            self.s.red("IMPERIAL DECLINE II"),
            self.s.red("DEEP CONTRACTION"),
        ]
        stage_txt = stage_names[min(g.collapse_stage, len(stage_names) - 1)]

        loc_txt = (
            self.s.green(f"In Capital ({p.capital})")
            if p.ruler_location == "capital"
            else (
                self.s.gold("On Return Road to Capital (Deputy Governing)")
                if p.ruler_location == "returning"
                else self.s.red(f"On Campaign [{p.ruler_location}] (Deputy Governing {p.capital})")
            )
        )
        print(
            f"  {self.s.gold(f'YEAR {w.year}')} | {self.s.bold(p.name)} | "
            f"Climate: {self.s.cyan(w.climate_phase)} | Weather: {p.last_weather}"
        )
        print(f"  Ruler: {loc_txt}")
        grain_str = f"{p.grain_stores:.0f}/{p.granary_capacity:.0f}k ({p.last_grain_net:+.0f}/yr)"
        if p.grain_stores < 25.0 or p.last_grain_net < -5.0:
            grain_str = self.s.red(grain_str)
        elif p.last_grain_net < 0:
            grain_str = self.s.gold(grain_str)
        print(
            f"  Treasury: {self.s.gold(f'{p.treasury:.0f} {p.currency_name}')} "
            f"({p.last_coin_net:+.0f}/yr, Purity {p.coin_purity*100:.0f}%) | "
            f"Grain: {grain_str}"
        )
        print(
            f"  Pop: {p.total_population:.0f}k "
            f"[Farmers {p.smallholders:.0f}k | Urban {p.urban_free:.0f}k | Slaves {p.slaves:.0f}k ({p.slave_ratio*100:.0f}%)] | "
            f"Estates: {p.estate_share*100:.0f}% | Monetized: {p.monetization*100:.0f}%"
        )
        print(
            f"  Civic Balance: Capital {g.capital:.1f} | Output {g.last_production:.1f} vs Maint {g.last_maintenance:.1f} "
            f"({g.last_surplus:+.1f}) -> {stage_txt}"
        )
        print(
            f"  Ecology: Soil {g.soil_fertility:.0f} | Forests {g.forests:.0f} | Mines {g.mine_reserves:.0f} | "
            f"Stability {p.stability:.0f} | Slave Unrest {p.slave_unrest:.0f} | Prestige {p.prestige:.0f}"
        )
        doc = DOCTRINES[p.doctrine_id]
        reform_str = f" [Reforming -> {DOCTRINES[p.reform_target_id].id} ({p.reform_years_left}y)]" if p.reform_target_id else ""
        wars = [w.nations[e].short_name for e in w.enemies_of(p.id)]
        war_str = self.s.red(f" | AT WAR: {', '.join(wars)}") if wars else ""
        print(
            f"  Military: {p.standing_troops:,} troops (Train {p.army_training:.0f}) | {p.fleet} ships | "
            f"Forts {p.fortifications:.0f} | {doc.name.split('(')[0].strip()}{reform_str}{war_str}"
        )
        self.hr("-")

    # -----------------------------------------------------------------------
    # Capital Council Menu vs Field Camp Menu
    # -----------------------------------------------------------------------

    def field_camp_menu(self, w: WorldState, p: Nation) -> bool:
        camp = next((c for c in w.campaigns if c.id == p.ruler_location), None)
        print("\n  " + self.s.gold("FIELD CAMP ORDERS (You are away from the capital)"))
        if camp is None:
            print("  You are traveling back toward your capital. Your deputy manages domestic affairs this year.")
            print("  [1] View Reference Map")
            print("  [2] View Realm & Economic Ledger")
            print("  [0] Continue March Home & Advance Year")
            print("  [q] Save & Quit")
            while True:
                ch = self.ask("Camp choice: ").lower()
                if ch in ("0", ""):
                    return True
                if ch == "1":
                    print(render_ascii_map(w))
                elif ch == "2":
                    self.show_ledger(w, p)
                elif ch == "q":
                    ans = self.ask("Save before quitting? (y/n): ").lower()
                    if ans == "y":
                        self.save_menu(w)
                    return False
        else:
            dfn = w.nations[camp.defender_id]
            print(
                f"  Active Campaign {camp.id}: {camp.troops_committed:,} troops vs {dfn.short_name} "
                f"({camp.objective.replace('_', ' ')}, progress {camp.progress:.0f}%)."
            )
            print("  [1] Stay with the Army & Press the Campaign (you command Round 1 of battles)")
            print(f"  [2] Ride Home to {p.capital} (leave army to Gen. {camp.general_name}; govern directly next year)")
            print("  [3] Recall Entire Campaign & March Home")
            print("  [4] View Reference Map")
            print("  [5] View Realm & Economic Ledger")
            print("  [q] Save & Quit")
            while True:
                ch = self.ask("Camp choice: ").lower()
                if ch in ("1", ""):
                    return True
                if ch == "2":
                    camp.ruler_present = False
                    p.ruler_location = "capital" if camp.distance_years <= 1 else "returning"
                    print(self.s.green(f"You hand field command to {camp.general_name} and ride for {p.capital}."))
                    return True
                if ch == "3":
                    w.campaigns.remove(camp)
                    p.ruler_location = "capital" if camp.distance_years <= 1 else "returning"
                    print(self.s.gold("Bugles sound the recall! The host turns homeward."))
                    return True
                if ch == "4":
                    print(render_ascii_map(w))
                elif ch == "5":
                    self.show_ledger(w, p)
                elif ch == "q":
                    ans = self.ask("Save before quitting? (y/n): ").lower()
                    if ans == "y":
                        self.save_menu(w)
                    return False

    def capital_council_menu(self, w: WorldState, p: Nation) -> str:
        while True:
            print(
                "\n  " + self.s.bold("ANNUAL COUNCIL MENU") + "\n"
                "  [1] Domestic Policy & Civic Stewardship (Taxes, Land, Infrastructure, Slavery, Coin)\n"
                "  [2] Technology & Invention Patronage\n"
                "  [3] Military, Fleet, Campaigns & Doctrine Reform\n"
                "  [4] Diplomacy & Foreign Realms\n"
                "  [5] View Reference Map (ASCII & SVG)\n"
                "  [6] Detailed Realm & Economic Ledger\n"
                "  [7] Save / Load Game\n"
                "  [0] End Year & Play Out Consequences\n"
                "  [q] Quit Game"
            )
            ch = self.ask("Council order: ").lower()
            if ch == "0":
                return "advance"
            if ch == "1":
                self.menu_domestic(w, p)
            elif ch == "2":
                self.menu_tech(p)
            elif ch == "3":
                self.menu_military(w, p)
            elif ch == "4":
                self.menu_diplomacy(w, p)
            elif ch == "5":
                print(render_ascii_map(w))
                svg = generate_svg_map(self.map_dir / "kalyria_map.svg", w)
                print(self.s.cyan(f"Updated parchment SVG map saved to: {svg.resolve()}"))
            elif ch == "6":
                self.show_ledger(w, p)
            elif ch == "7":
                if self.save_or_load_submenu(w):
                    return "reload"
            elif ch == "q":
                ans = self.ask("Save before quitting? (y/n): ").lower()
                if ans == "y":
                    self.save_menu(w)
                return "quit"

    # -----------------------------------------------------------------------
    # Submenus
    # -----------------------------------------------------------------------

    def menu_domestic(self, w: WorldState, p: Nation) -> None:
        pol = p.policy
        while True:
            gb = estimate_grain_balance(p, w)
            net_color = self.s.red if gb["net"] < 0 else self.s.green
            net_str = net_color(f"{gb['net']:+.1f}k/yr")
            print("\n  " + self.s.gold("DOMESTIC POLICY, FOOD & CIVIC STEWARDSHIP"))
            print(
                f"  Est. Grain/yr: Harvest +{gb['harvest']:.1f}k + Trade/Sea +{gb['trade_inflow']:.1f}k "
                f"- Pop {gb['pop_need']:.1f}k - Army {gb['army_need']:.1f}k = {net_str} "
                f"(Stores: {p.grain_stores:.0f}/{p.granary_capacity:.0f}k)"
            )
            if gb["war_disruption_pct"] > 0:
                print(self.s.gold(f"    (War & mobilization currently disrupt domestic harvests by -{gb['war_disruption_pct']:.0f}%.)"))
            if gb["net"] < 0 or p.grain_stores < 30.0:
                print(
                    self.s.dim(
                        "    Food levers: Buy Grain [6], Invest in Farmlands [7], sign Trade Pacts, research Agronomy, "
                        "restore Coin Purity, end wars, or disband excess troops."
                    )
                )
            ag_done = self.s.dim(" (done this yr)") if "ag_invest" in w.turn_actions_used else ""
            fest_done = self.s.dim(" (done this yr)") if "festival" in w.turn_actions_used else ""
            print(f"  [1] Tax Level:        {self.s.bold(pol.tax_level)}  (low / moderate / heavy / punitive)")
            print(f"  [2] Land & Farms:     {self.s.bold(pol.land_policy)}  (favor_smallholders / balanced / favor_estates / fallow_restoration)")
            print(f"  [3] Capital Stance:   {self.s.bold(pol.capital_stance)}  (expand / maintain / retrench)")
            print(f"  [4] Slavery Policy:   {self.s.bold(pol.slavery_policy)}  (expand_slavery / status_quo / restrict_manumit)")
            print(f"  [5] Coinage Standard: {self.s.bold(pol.coin_policy)}  (sound_coin / mild_debase / heavy_debase)")
            print(f"  [6] Buy Grain Shipments (market import; have {p.treasury:.0f} {p.currency_name})")
            print(f"  [7] Invest in Farmlands & Irrigation (50 coin, 2 timber -> +6 soil & farm plots; 1/yr){ag_done}")
            print(f"  [8] Hold Civic Festivals & Relief (55 coin, 12k grain -> +8 Stability, -4 Unrest; 1/yr){fest_done}")
            print("  [0] Back to Council")
            ch = self.ask("Change policy: ").lower()
            if ch in ("0", "", "q"):
                return
            if ch == "1":
                pol.tax_level = self._pick_option(
                    "Tax Level",
                    [
                        ("low", "Low Taxes — boosts stability and keeps smallholders out of debt; less coin."),
                        ("moderate", "Moderate Taxes — balanced revenue and civic calm."),
                        ("heavy", "Heavy Taxes — more coin, but indebted smallholders sell land to estates."),
                        ("punitive", "Punitive Taxes — emergency coin; severe unrest, soil pressure, estate consolidation."),
                    ],
                    pol.tax_level,
                )
            elif ch == "2":
                pol.land_policy = self._pick_option(
                    "Land & Agriculture Policy",
                    [
                        ("favor_smallholders", "Favor Smallholders — protects free farmers, citizen levies, and soil."),
                        ("balanced", "Balanced — let small farms and aristocratic estates coexist."),
                        ("favor_estates", "Favor Large Estates — higher short-term grain & tax, faster soil erosion & slave growth."),
                        ("fallow_restoration", "Fallow & Soil Restoration — -12% grain this year, strongly restores soil fertility & forests!"),
                    ],
                    pol.land_policy,
                )
            elif ch == "3":
                pol.capital_stance = self._pick_option(
                    "Civic Infrastructure Stance",
                    [
                        ("expand", "Expand Infrastructure — invest surplus into roads, canals, cities (raises future maintenance!)."),
                        ("maintain", "Maintain Steady State — keep existing capital repaired without overreaching."),
                        ("retrench", "Voluntary Retrenchment — gracefully abandon excess complexity to slash maintenance & avoid collapse!"),
                    ],
                    pol.capital_stance,
                )
            elif ch == "4":
                pol.slavery_policy = self._pick_option(
                    "Slavery Policy",
                    [
                        ("expand_slavery", "Expand Slavery — boosts estate labor, raises slave unrest & drags down invention."),
                        ("status_quo", "Status Quo — maintain traditional laws."),
                        ("restrict_manumit", "Restrict & Manumit — frees captives into farmers/craftsmen; lowers unrest, aids tech, annoys magnates."),
                    ],
                    pol.slavery_policy,
                )
            elif ch == "5":
                pol.coin_policy = self._pick_option(
                    "Coinage Standard",
                    [
                        ("sound_coin", "Sound Coinage — preserves trade & mercenary trust; gradually restores coin purity."),
                        ("mild_debase", "Mild Debasement — +18% emergency coin, lowers purity by 4%."),
                        ("heavy_debase", "Heavy Debasement — +36% emergency coin, lowers purity by 9%, hurts trade & mercenaries!"),
                    ],
                    pol.coin_policy,
                )
            elif ch == "6":
                partners = w.trade_partners_of(p.id)
                base_price = 1.4 if len(partners) >= 2 else 1.6
                price_per_k = base_price / max(0.55, p.coin_purity)
                raw = self.ask(
                    f"Buy how much grain in thousands (e.g. 20, 40; price {price_per_k:.2f} {p.currency_name}/k)? "
                )
                try:
                    amt = float(raw)
                except ValueError:
                    continue
                ok, msg = buy_grain(p, w, amt)
                print(self.s.green(msg) if ok else self.s.red(msg))
            elif ch == "7":
                ok, msg = invest_in_agriculture(p, w)
                print(self.s.green(msg) if ok else self.s.red(msg))
            elif ch == "8":
                ok, msg = hold_civic_festival(p, w)
                print(self.s.green(msg) if ok else self.s.red(msg))

    def menu_tech(self, p: Nation) -> None:
        t = p.tech
        pol = p.policy
        while True:
            slave_drag_pct = max(0.0, min(52.0, (p.slave_ratio - 0.15) * 95.0))
            print("\n  " + self.s.gold("TECHNOLOGY & INVENTION PATRONAGE") + f"  (Treasury: {p.treasury:.0f} {p.currency_name})")
            print(
                f"  Agronomy Lv.{t.agronomy} ({t.agronomy_progress:.0f}%) | "
                f"Mechanics Lv.{t.mechanics} ({t.mechanics_progress:.0f}%) | "
                f"Civic Lv.{t.civic} ({t.civic_progress:.0f}%) | "
                f"Philosophy Lv.{t.philosophy} ({t.philosophy_progress:.0f}%)"
            )
            print(
                f"  Current Focus: {self.s.bold(t.focus)} | Patronage: {self.s.bold(pol.tech_patronage)} | "
                f"Slave-Economy Drag: {self.s.red(f'-{slave_drag_pct:.0f}%') if slave_drag_pct > 15 else f'-{slave_drag_pct:.0f}%'}"
            )
            if p.slave_ratio > 0.30 and p.estate_share > 0.40:
                print(
                    self.s.dim(
                        "  Note: High slavery & estate dominance slow adoption and may spark unrest under generous patronage."
                    )
                )
            print("  [1] Change Research Focus")
            print("  [2] Change Patronage Level (none / modest / generous)")
            print("  [0] Back to Council")
            ch = self.ask("Tech choice: ").lower()
            if ch in ("0", "", "q"):
                return
            if ch == "1":
                t.focus = self._pick_option(
                    "Research Focus",
                    [
                        ("agronomy", "Agronomy — plows, crop rotation, irrigation (boosts grain & soil recovery)."),
                        ("mechanics", "Mechanics & Craft — watermills, cranes, siegecraft, metallurgy (boosts craft & lowers maint)."),
                        ("civic", "Civic & Finance — surveying, granaries, coinage, roads (boosts monetization & cuts maint)."),
                        ("philosophy", "Natural Philosophy & Medicine — clinics, sanitation, navigation (softens plagues, aids research)."),
                        ("none", "None — pause state scholarship."),
                    ],
                    t.focus,
                )
            elif ch == "2":
                pol.tech_patronage = self._pick_option(
                    "Patronage Level",
                    [
                        ("none", f"None ({PATRONAGE_COSTS['none']:.0f} coin/yr) — only tiny organic drift."),
                        ("modest", f"Modest ({PATRONAGE_COSTS['modest']:.0f} coin/yr) — steady slow progress, minimal social friction."),
                        ("generous", f"Generous ({PATRONAGE_COSTS['generous']:.0f} coin/yr) — fastest progress; risks estate/labor friction in slave societies."),
                    ],
                    pol.tech_patronage,
                )

    def menu_military(self, w: WorldState, p: Nation) -> None:
        while True:
            doc = DOCTRINES[p.doctrine_id]
            max_pool = p.max_levy_pool(doc)
            deployed = sum(c.troops_committed for c in w.campaigns if c.attacker_id == p.id)
            recruit_coin_k = 30.0 + doc.mercenary_reliance * 22.0
            print("\n  " + self.s.gold("MILITARY, FLEET, CAMPAIGNS & REFORM"))
            print(
                f"  Treasury: {self.s.gold(f'{p.treasury:.0f} {p.currency_name}')} | "
                f"Grain: {p.grain_stores:.0f}k | Forests: {p.greer.forests:.0f} | "
                f"Doctrine: {self.s.bold(doc.name)}"
            )
            print(
                f"  Troops: {p.standing_troops:,} / {max_pool:,} max ({deployed:,} on campaign, {max(0, p.standing_troops - deployed):,} at home) | "
                f"Train: {p.army_training:.0f} | Fleet: {p.fleet} ships | Forts: {p.fortifications:.0f}"
            )
            print(
                self.s.dim(
                    f"  Recruit cost: {recruit_coin_k:.0f} coin & 6k grain per 1,000 troops | "
                    f"Upkeep: {doc.upkeep_coin_per_k:.1f} coin & {doc.upkeep_grain_per_k:.1f}k grain per 1,000/yr"
                )
            )
            print(f"  General: {p.general.name} ({p.general.trait}, Skill {p.general.competence}/10, W:{p.general.battles_won}/L:{p.general.battles_lost})")
            print(f"  Deputy:  {p.deputy.title} {p.deputy.name} ({p.deputy.personality}, Skill {p.deputy.competence}/10)")
            if p.reform_target_id:
                print(self.s.cyan(f"  Active Reform -> {DOCTRINES[p.reform_target_id].name} ({p.reform_years_left} yrs left)"))
            my_camps = [c for c in w.campaigns if c.attacker_id == p.id]
            if my_camps:
                print("  Your Active Campaigns:")
                for c in my_camps:
                    print(
                        f"    - {c.id}: vs {w.nations[c.defender_id].short_name} ({c.objective.replace('_',' ')}, "
                        f"{c.troops_committed:,} troops, progress {c.progress:.0f}%, ruler_present={c.ruler_present})"
                    )
            incoming = [c for c in w.campaigns if c.defender_id == p.id]
            if incoming:
                print(self.s.red("  Incoming Enemy Campaigns:"))
                for c in incoming:
                    print(
                        self.s.red(
                            f"    ! {w.nations[c.attacker_id].short_name} ({c.troops_committed:,} troops, "
                            f"{c.objective.replace('_',' ')}, progress {c.progress:.0f}%)"
                        )
                    )

            print(
                "  [1] Recruit Troops          [5] Launch Military Campaign (with or without Ruler)\n"
                "  [2] Disband Troops          [6] Initiate Military Doctrine Reform\n"
                "  [3] Build Warships          [7] Appoint New Deputy or General\n"
                "  [4] Drill Army / Fortify    [8] Recall Active Campaign\n"
                "  [0] Back to Council"
            )
            ch = self.ask("Military order: ").lower()
            if ch in ("0", "", "q"):
                return
            if ch == "1":
                raw = self.ask("Recruit how many troops (e.g. 1000, 2000)? ")
                if raw.isdigit():
                    ok, msg = recruit_troops(p, int(raw))
                    print(self.s.green(msg) if ok else self.s.red(msg))
            elif ch == "2":
                raw = self.ask("Disband how many troops (e.g. 1000)? ")
                if raw.isdigit():
                    ok, msg = disband_troops(p, w, int(raw))
                    print(self.s.green(msg) if ok else self.s.red(msg))
            elif ch == "3":
                raw = self.ask("Build how many warships (16 coin & 0.55 timber each)? ")
                if raw.isdigit():
                    ok, msg = build_warships(p, int(raw))
                    print(self.s.green(msg) if ok else self.s.red(msg))
            elif ch == "4":
                drill_tag = " [done]" if "drill" in w.turn_actions_used else ""
                fort_tag = " [done]" if "fortify" in w.turn_actions_used else ""
                sub = self.ask(
                    f"  [1] Drill Army (35 coin, 1/yr){drill_tag}  [2] Strengthen Fortifications (45 coin, 1/yr){fort_tag}: "
                )
                if sub == "1":
                    ok, msg = drill_army(p, w)
                    print(self.s.green(msg) if ok else self.s.red(msg))
                elif sub == "2":
                    ok, msg = strengthen_fortifications(p, w)
                    print(self.s.green(msg) if ok else self.s.red(msg))
            elif ch == "5":
                self._launch_campaign_flow(w, p)
            elif ch == "6":
                self._reform_doctrine_flow(p)
            elif ch == "7":
                self._appoint_official_flow(p)
            elif ch == "8":
                self._recall_campaign_flow(w, p)

    def _launch_campaign_flow(self, w: WorldState, p: Nation) -> None:
        targets = [n for nid, n in w.nations.items() if nid != p.id and n.alive]
        print("\n  Select target realm:")
        for idx, t in enumerate(targets, 1):
            route = get_route_info(p.id, t.id)
            war_tag = self.s.red(" [AT WAR]") if w.at_war(p.id, t.id) else ""
            if is_direct_neighbor(p.id, t.id):
                route_desc = f"{route['route']} ({route['distance']} yr, {route['terrain']})"
            else:
                t_routes = find_transit_routes(p.id, t.id, allow_sea=True)
                via_opts = "/".join(
                    w.nations[r["transit_ids"][0]].short_name  # type: ignore[index]
                    for r in t_routes
                    if r["transit_ids"]
                )
                route_desc = f"via {via_opts} ({route['distance']} yr, {route['terrain']})"
            print(
                f"  [{idx}] {t.short_name:<13} | Route: {route_desc:<34} "
                f"| Army ~{t.standing_troops:,} | Fleet {t.fleet}{war_tag}"
            )
        raw = self.ask("Target number (or 0 to cancel): ")
        if not raw.isdigit() or not (1 <= int(raw) <= len(targets)):
            return
        target = targets[int(raw) - 1]

        chosen_transit_id: str | None = None
        selected_needs_sea = False
        if not is_direct_neighbor(p.id, target.id):
            t_routes = find_transit_routes(p.id, target.id, allow_sea=True)
            if not t_routes:
                print(self.s.red(f"  No route exists to reach {target.short_name}."))
                return
            print(f"\n  {self.s.gold(f'MILITARY TRANSIT REQUIRED TO REACH {target.short_name.upper()}')}")
            print("  Your forces must cross another realm's territory (permission required):")
            for r_idx, r in enumerate(t_routes, 1):
                mid_id = r["transit_ids"][0]  # type: ignore[index]
                mid = w.nations[mid_id]
                allowed, reason = evaluate_transit_permission(w, p.id, target.id, mid_id)
                stance = self.s.green("Will Allow") if allowed else self.s.red("Will Deny")
                sea_note = " [needs >= 8 ships]" if r["needs_sea"] else ""
                print(f"  [{r_idx}] Cross {mid.short_name:<13} ({r['route']}, {r['terrain']}){sea_note} — {stance} ({reason})")
            if len(t_routes) == 1:
                chosen_route = t_routes[0]
            else:
                raw_r = self.ask(f"Choose transit route (1-{len(t_routes)}, or 0 to cancel): ")
                if not raw_r.isdigit() or not (1 <= int(raw_r) <= len(t_routes)):
                    return
                chosen_route = t_routes[int(raw_r) - 1]
            chosen_transit_id = str(chosen_route["transit_ids"][0])  # type: ignore[index]
            selected_needs_sea = bool(chosen_route["needs_sea"])

        objective = self._pick_option(
            "Campaign Objective",
            [
                ("raid", "Border Raid — plunder coin, grain & captives quickly."),
                ("conquer_border", "Conquer Border Province — annex territory (may take 1–2 seasons)."),
                ("besiege_capital", "Besiege Capital — humble rival & force annual tribute (long, bloody)."),
                ("naval_raid", "Coastal / Naval Raid — strike harbors and shipping."),
            ],
            "conquer_border",
        )
        already = sum(c.troops_committed for c in w.campaigns if c.attacker_id == p.id)
        avail = max(0, p.standing_troops - already)
        raw_t = self.ask(f"Troops to commit (1000 to {avail:,}; remaining stay home to defend borders): ")
        if not raw_t.isdigit():
            return
        troops = int(raw_t)

        route = get_route_info(p.id, target.id)
        already_fleet = sum(c.fleet_committed for c in w.campaigns if c.attacker_id == p.id)
        avail_fleet = max(0, p.fleet - already_fleet)
        fleet = 0
        if avail_fleet > 0 and (selected_needs_sea or route["route"] in ("sea", "land/coast") or objective == "naval_raid"):
            raw_f = self.ask(f"Warships to commit (0 to {avail_fleet}; sea routes need >= 8): ")
            fleet = int(raw_f) if raw_f.isdigit() else 0

        march_ans = "n"
        if p.ruler_location == "capital":
            march_ans = self.ask(
                f"March personally with the army? (y = you command from Round 1, but {p.deputy.title} {p.deputy.name} "
                f"governs if still away next year / n = Gen. {p.general.name} commands, you may visit later): "
            ).lower()
        ok, msg = launch_player_campaign(
            w,
            target.id,
            objective,
            troops,
            fleet,
            ruler_goes_with_army=(march_ans == "y"),
            transit_id=chosen_transit_id,
        )
        if not ok and msg.startswith("TRANSIT DENIED") and chosen_transit_id is not None:
            print(self.s.red(msg))
            blocker = w.nations[chosen_transit_id]
            force_ans = self.ask(
                f"Force passage anyway—declaring war on {blocker.short_name} and marching into their realm? (y/n): "
            ).lower()
            if force_ans == "y":
                ok, msg = launch_player_campaign(
                    w,
                    target.id,
                    objective,
                    troops,
                    fleet,
                    ruler_goes_with_army=(march_ans == "y"),
                    transit_id=chosen_transit_id,
                    force_passage=True,
                )
            else:
                return
        print(self.s.green(msg) if ok else self.s.red(msg))

    def _recall_campaign_flow(self, w: WorldState, p: Nation) -> None:
        my_camps = [c for c in w.campaigns if c.attacker_id == p.id]
        if not my_camps:
            print(self.s.dim("  You have no active offensive campaigns to recall."))
            return
        for idx, c in enumerate(my_camps, 1):
            print(f"  [{idx}] {c.id}: vs {w.nations[c.defender_id].short_name} ({c.troops_committed:,} troops)")
        raw = self.ask("Recall which campaign (or 0 to cancel)? ")
        if raw.isdigit() and 1 <= int(raw) <= len(my_camps):
            camp = my_camps[int(raw) - 1]
            w.campaigns.remove(camp)
            if p.ruler_location == camp.id:
                p.ruler_location = "capital"
            print(self.s.gold(f"Campaign {camp.id} recalled home."))

    def _reform_doctrine_flow(self, p: Nation) -> None:
        doc_ids = [did for did in DOCTRINES if did != p.doctrine_id]
        print("\n  Available Military Doctrines to Reform Into:")
        for idx, did in enumerate(doc_ids, 1):
            d = DOCTRINES[did]
            print(
                f"  [{idx}] {d.name} — {d.reform_years} years, {d.reform_cost_coin:.0f} total coin "
                f"(25% upfront: {d.reform_cost_coin*0.25:.0f})\n      + {d.strengths}"
            )
        raw = self.ask("Select doctrine (or 0 to cancel): ")
        if raw.isdigit() and 1 <= int(raw) <= len(doc_ids):
            ok, msg = start_military_reform(p, doc_ids[int(raw) - 1])
            print(self.s.green(msg) if ok else self.s.red(msg))

    def _appoint_official_flow(self, p: Nation) -> None:
        sub = self.ask("  [1] Appoint New Deputy (30 coin)  [2] Commission New General (35 coin): ")
        if sub == "1":
            for idx, (name, pers, comp) in enumerate(DEPUTY_CANDIDATE_POOL, 1):
                print(f"  [{idx}] {name} — {pers} (Skill {comp}/10)")
            raw = self.ask("Pick deputy (or 0 to cancel): ")
            if raw.isdigit() and 1 <= int(raw) <= len(DEPUTY_CANDIDATE_POOL):
                ok, msg = appoint_new_deputy(p, int(raw) - 1)
                print(self.s.green(msg) if ok else self.s.red(msg))
        elif sub == "2":
            for idx, (name, trait, comp) in enumerate(GENERAL_CANDIDATE_POOL, 1):
                print(f"  [{idx}] {name} — {trait} (Skill {comp}/10)")
            raw = self.ask("Pick general (or 0 to cancel): ")
            if raw.isdigit() and 1 <= int(raw) <= len(GENERAL_CANDIDATE_POOL):
                ok, msg = appoint_new_general(p, int(raw) - 1)
                print(self.s.green(msg) if ok else self.s.red(msg))

    def menu_diplomacy(self, w: WorldState, p: Nation) -> None:
        rng = random.Random(w.rng_seed + w.year * 31 + int(p.treasury))
        while True:
            others = [n for nid, n in w.nations.items() if nid != p.id]
            print(
                "\n  "
                + self.s.gold("DIPLOMACY & COMPETITOR CIVILIZATIONS")
                + f"  (Treasury: {p.treasury:.0f} {p.currency_name})"
            )
            for idx, n in enumerate(others, 1):
                rel = w.relations[p.id][n.id]
                tags = []
                if not n.alive:
                    tags.append("COLLAPSED")
                if w.at_war(p.id, n.id):
                    tags.append(self.s.red("WAR"))
                elif w.truce_years(p.id, n.id) > 0:
                    tags.append(self.s.gold(f"TRUCE {w.truce_years(p.id, n.id)}y"))
                if w.has_trade_pact(p.id, n.id):
                    tags.append(self.s.cyan("TRADE"))
                if w.is_allied(p.id, n.id):
                    tags.append(self.s.green("ALLY"))
                if n.id in w.tributes and w.tributes[n.id]["overlord"] == p.id:
                    tags.append(self.s.gold("TRIBUTARY"))
                tag_str = " [" + ", ".join(tags) + "]" if tags else ""
                stages = ["Stable", "Strained", "Maint.Crisis", "Decline I", "Decline II", "Contracted"]
                st = stages[min(n.greer.collapse_stage, len(stages) - 1)]
                print(
                    f"  [{idx}] {n.short_name:<13} | Rel:{rel:+4d} | Prov:{n.provinces} | Pop:{n.total_population:4.0f}k "
                    f"| Army:{n.standing_troops:6,} | Ships:{n.fleet:2d} | State:{st:<12}{tag_str}"
                )
            raw = self.ask("Select nation to engage (or 0 to go back): ")
            if not raw.isdigit() or not (1 <= int(raw) <= len(others)):
                return
            target = others[int(raw) - 1]
            if not target.alive:
                print(self.s.dim(f"  {target.name} has collapsed and no longer maintains envoys."))
                continue
            at_war_now = w.at_war(p.id, target.id)
            truce_left = w.truce_years(p.id, target.id)
            t_wars = [w.nations[e].short_name for e in w.enemies_of(target.id)]
            t_allies = []
            for a in w.allies_of(target.id):
                strain = w.alliance_strain(target.id, a)
                t_allies.append(f"{w.nations[a].short_name} (UNDERMINED {strain}y)" if strain > 0 else w.nations[a].short_name)
            intel_parts = [
                f"Stability {target.stability:.0f}",
                f"Forts {target.fortifications:.0f}",
                f"Train {target.army_training:.0f}",
                f"Fleet {target.fleet} ships",
            ]
            if t_wars:
                intel_parts.append(f"At war with: {', '.join(t_wars)}")
            if t_allies:
                intel_parts.append(f"Allied with: {', '.join(t_allies)}")
            print(
                f"\n  {self.s.bold(target.name)} ({target.capital}, {target.currency_name})\n"
                f"  {target.society_desc}\n"
                f"  Doctrine: {DOCTRINES[target.doctrine_id].name} | Friendly {target.friendliness}/10 | Warlike {target.warlikeness}/10\n"
                f"  Intel: {' | '.join(intel_parts)}"
            )
            p_mil = w.get_military_prisoners(p.id, target.id)
            t_mil = w.get_military_prisoners(target.id, p.id)
            p_civ = w.get_civilian_captives(p.id, target.id)
            t_civ = w.get_civilian_captives(target.id, p.id)
            has_prisoners = (p_mil + t_mil) > 0 or (p_civ + t_civ) > 0.01
            if has_prisoners:
                print(
                    self.s.cyan(
                        f"  Prisoners: You hold {p_mil:,} {target.short_name} soldiers & {p_civ:.1f}k civilians | "
                        f"{target.short_name} holds {t_mil:,} of your soldiers & {t_civ:.1f}k civilians"
                    )
                )
            gift_done = " (sent this yr)" if f"gift:{target.id}" in w.turn_actions_used else ""
            covert_done = " (used this yr)" if f"covert:{target.id}" in w.turn_actions_used else ""
            exch_done = " (used this yr)" if f"exchange:{target.id}" in w.turn_actions_used else ""
            if at_war_now:
                pinfo = evaluate_peace_willingness(w, p.id, target.id)
                outlook = self.s.green("Favorable") if pinfo["score"] >= 0 else self.s.red("Resistant")
                reasons_txt = f" ({', '.join(pinfo['reasons'])})" if pinfo["reasons"] else ""
                print(
                    f"  {self.s.red('STATUS: AT WAR')} | White Peace Outlook: {outlook} (score {pinfo['score']:+.1f}, need >= 0){reasons_txt}"
                )
                indem = max(60.0, float(pinfo["required_indemnity"]))
                opts = [
                    f"  [1] Send Wartime Appeasement Gifts (40 coin, small +rel){gift_done}",
                    "  [5] Sue for White Peace",
                    f"  [6] Offer Peace with War Indemnity ({indem:.0f} {p.currency_name})",
                    f"  [7] Covert Operations & Sabotage (harder during war){covert_done}",
                ]
                if has_prisoners:
                    opts.append(f"  [8] Prisoner Exchange (military & civilian captives){exch_done}")
                opts.append("  [0] Back")
                print("\n".join(opts))
            else:
                opts = [f"  [1] Send Diplomatic Gifts (40 coin, 1/yr){gift_done}"]
                if not w.has_trade_pact(p.id, target.id):
                    opts.append("  [2] Propose Trade Pact (coin & grain)")
                if not w.is_allied(p.id, target.id):
                    opts.append("  [3] Propose Defensive Alliance (need Rel >= 35)")
                if truce_left > 0:
                    opts.append(self.s.dim(f"  [4] Declare War (blocked by {truce_left}-yr Peace Truce)"))
                else:
                    opts.append("  [4] Declare War")
                opts.append(f"  [7] Covert Operations & Sabotage (risk of discovery & blow-back){covert_done}")
                if has_prisoners:
                    opts.append(f"  [8] Prisoner Exchange (military & civilian captives){exch_done}")
                opts.append("  [0] Back")
                print("\n".join(opts))
            act = self.ask("Diplomatic action: ")
            if act == "7":
                self._covert_ops_flow(w, p, target, rng)
                continue
            if act == "8" and has_prisoners:
                self._prisoner_exchange_flow(w, p, target, rng)
                continue
            act_map = {
                "1": "gift",
                "2": "trade",
                "3": "alliance",
                "4": "declare_war",
                "5": "peace",
                "6": "peace_indemnity",
            }
            if act in act_map:
                ok, msg = diplomacy_action(w, target.id, act_map[act], rng)
                print(self.s.green(msg) if ok else self.s.red(msg))

    def _prisoner_exchange_flow(self, w: WorldState, p: Nation, target: Nation, rng: random.Random) -> None:
        if f"exchange:{target.id}" in w.turn_actions_used:
            print(self.s.red(f"  You have already negotiated a prisoner exchange with {target.short_name} this year."))
            return

        p_mil = w.get_military_prisoners(p.id, target.id)
        t_mil = w.get_military_prisoners(target.id, p.id)
        p_civ = w.get_civilian_captives(p.id, target.id)
        t_civ = w.get_civilian_captives(target.id, p.id)

        print(f"\n  {self.s.gold(f'PRISONER EXCHANGE WITH {target.name.upper()}')}")
        print(
            f"  You hold:            {p_mil:,} {target.short_name} soldiers | {p_civ:.1f}k raided civilians\n"
            f"  {target.short_name:<12} holds: {t_mil:,} {p.short_name} soldiers | {t_civ:.1f}k raided civilians"
        )
        modes = list(PRISONER_EXCHANGE_MODES.keys())
        for idx, m_id in enumerate(modes, 1):
            info = evaluate_prisoner_exchange(w, p.id, target.id, m_id)
            meta = PRISONER_EXCHANGE_MODES[m_id]
            if not info["possible"]:
                status = self.s.dim("[unavailable]")
            else:
                outlook = self.s.green("Will Accept") if info["accepted"] else self.s.red("Likely Refused")
                parts = []
                if info["mil_to_player"] or info["mil_to_target"]:
                    parts.append(f"soldiers +{info['mil_to_player']:,} / -{info['mil_to_target']:,}")
                if info["civ_to_player"] > 0 or info["civ_to_target"] > 0:
                    parts.append(f"civilians +{info['civ_to_player']:.1f}k / -{info['civ_to_target']:.1f}k")
                status = f"({'; '.join(parts)}) — {outlook}"
            print(f"  [{idx}] {self.s.bold(meta['name'])} {status}\n      {meta['desc']}")
        print("  [0] Cancel")

        raw = self.ask(f"Select exchange proposal (1-{len(modes)}, or 0 to cancel): ")
        if not raw.isdigit() or not (1 <= int(raw) <= len(modes)):
            return
        ok, msg = prisoner_exchange_action(w, target.id, modes[int(raw) - 1], rng)
        print(self.s.green(msg) if ok else self.s.red(msg))

    def _covert_ops_flow(self, w: WorldState, p: Nation, target: Nation, rng: random.Random) -> None:
        if f"covert:{target.id}" in w.turn_actions_used:
            print(self.s.red(f"  Your agents have already conducted an operation against {target.short_name} this year."))
            return

        print(
            f"\n  "
            + self.s.gold(f"COVERT OPERATIONS & SABOTAGE vs {target.name.upper()}")
            + f"  (Treasury: {p.treasury:.0f} {p.currency_name})"
        )
        print(
            f"  Target Intel: Forts {target.fortifications:.0f} | Fleet {target.fleet} ships | "
            f"Army {target.standing_troops:,} (Train {target.army_training:.0f}) | "
            f"Capital {target.greer.capital:.1f} | Stability {target.stability:.0f} | Slave Unrest {target.slave_unrest:.0f}"
        )
        op_ids = list(COVERT_OPS.keys())
        thirds = eligible_third_parties(w, p.id, target.id)
        for idx, op_id in enumerate(op_ids, 1):
            odds = estimate_covert_odds(w, p.id, target.id, op_id)
            op = COVERT_OPS[op_id]
            extra = ""
            if op_id == "sabotage_fleet" and (not target.is_coastal or target.fleet <= 0):
                extra = self.s.dim(" [no fleet]")
            elif op_id == "undermine_alliance" and not thirds:
                extra = self.s.dim(" [no foreign alliances/warm ties]")
            print(
                f"  [{idx}] {self.s.bold(op['name'])} ({odds['cost']:.0f} coin | "
                f"Success {odds['success_chance']*100:.0f}% | Exposure {odds['detect_on_success']*100:.0f}%/"
                f"{odds['detect_on_fail']*100:.0f}% on fail){extra}\n"
                f"      {op['desc']}"
            )
        sample_odds = estimate_covert_odds(w, p.id, target.id, op_ids[0])
        if sample_odds["factors"]:
            print(self.s.dim(f"  Active modifiers: {', '.join(sample_odds['factors'])}"))
        print("  [0] Cancel")

        raw = self.ask(f"Select covert operation (1-{len(op_ids)}, or 0 to cancel): ")
        if not raw.isdigit() or not (1 <= int(raw) <= len(op_ids)):
            return
        chosen_op = op_ids[int(raw) - 1]

        third_party_id: str | None = None
        if chosen_op == "undermine_alliance":
            if not thirds:
                print(self.s.red(f"  {target.short_name} has no foreign alliances or warm partnerships to undermine."))
                return
            print(f"\n  Choose which foreign tie of {target.short_name} to undermine:")
            for idx, (nid, tie_label) in enumerate(thirds, 1):
                n = w.nations[nid]
                strain = w.alliance_strain(target.id, nid)
                strain_txt = f" [already strained {strain}y]" if strain > 0 else ""
                print(
                    f"  [{idx}] {n.short_name:<13} ({tie_label}, mutual Rel {w.relations[target.id][nid]:+d}, "
                    f"Stability {n.stability:.0f}){strain_txt}"
                )
            raw_t = self.ask(f"Select third party (1-{len(thirds)}, or 0 to cancel): ")
            if not raw_t.isdigit() or not (1 <= int(raw_t) <= len(thirds)):
                return
            third_party_id = thirds[int(raw_t) - 1][0]

        ok, msg = run_covert_operation(w, target.id, chosen_op, rng, third_party_id=third_party_id)
        if ok and ("EXPOSED!" in msg or "BLOW-BACK" in msg):
            print(self.s.gold(msg))
        elif ok:
            print(self.s.green(msg))
        else:
            print(self.s.red(msg))

    # -----------------------------------------------------------------------
    # Battle Prompts (Visiting Battlefield & Tactical Command!)
    # -----------------------------------------------------------------------

    def print_pre_battle_brief(self, modifiers_summary: str, naval_report: str) -> None:
        self.hr("-")
        if modifiers_summary:
            print("  " + self.s.dim(modifiers_summary))
        if naval_report:
            print("  " + self.s.cyan(naval_report))

    def prompt_transit_request(self, attacker_id: str, target_id: str, troops: int, can_go_around: bool) -> bool:
        assert self.world is not None
        w = self.world
        p = w.nations[w.player_id]
        atk = w.nations[attacker_id]
        tgt = w.nations[target_id]
        rel_atk = w.relations[p.id][attacker_id]
        rel_tgt = w.relations[p.id][target_id]
        tgt_tags = []
        if w.is_allied(p.id, target_id):
            tgt_tags.append("YOUR ALLY")
        if w.has_trade_pact(p.id, target_id):
            tgt_tags.append("TRADE PARTNER")
        if w.at_war(p.id, target_id):
            tgt_tags.append("YOUR ENEMY")
        tgt_tag_str = f" [{', '.join(tgt_tags)}]" if tgt_tags else ""

        self.hr("*")
        print(self.s.gold("  *** FOREIGN MILITARY PASSAGE REQUEST ***"))
        print(
            f"  {atk.name} ({troops:,} troops, Warlike {atk.warlikeness}/10, Rel {rel_atk:+d}) "
            f"requests permission to march through {p.short_name} to invade {tgt.name} (Rel {rel_tgt:+d}){tgt_tag_str}."
        )
        if can_go_around:
            print(
                f"  - Granting passage warms ties with {atk.short_name} (+8) but angers {tgt.short_name} (-12).\n"
                f"  - Denying cools ties with {atk.short_name} (-10); they have an alternate route and will likely go around."
            )
        else:
            print(
                f"  - Granting passage warms ties with {atk.short_name} (+8) but angers {tgt.short_name} (-12).\n"
                f"  - Denying cools ties with {atk.short_name} (-10); with no other open route, they may back down—or force passage and spark war!"
            )
        self.hr("*")
        ans = self.ask(f"Grant {atk.short_name} military passage across your realm? (y = allow / n = deny): ").lower()
        return ans == "y"

    def announce_incoming_battle(self, ev: BattleEvent, camp: Campaign) -> None:
        assert self.world is not None
        atk = self.world.nations[ev.attacker_id]
        self.hr("!")
        if ev.is_surprise_attack:
            print(self.s.red("  *** SURPRISE ATTACK! ***"))
            print(
                self.s.red(
                    f"  Without warning, {atk.name} has broken the peace and struck your realm "
                    f"with {ev.attacker_troops:,} troops ({camp.objective.replace('_', ' ')})!"
                )
            )
        else:
            print(self.s.gold("  *** ENEMY INVASION REPORT ***"))
            print(
                f"  {atk.name} (at war with you) has marched {ev.attacker_troops:,} troops against your realm "
                f"({camp.objective.replace('_', ' ')} on {ev.terrain} terrain)."
            )
        self.hr("!")

    def prompt_visit_battlefield(self, ev: BattleEvent, camp: Campaign) -> bool:
        assert self.world is not None
        p = self.world.nations[self.world.player_id]
        self.hr("*")
        header = (
            "  SURPRISE ATTACK — COMPLICATED CONFRONTATION!"
            if ev.is_surprise_attack
            else "  URGENT MILITARY DISPATCH — COMPLICATED CONFRONTATION!"
        )
        print(self.s.red(header))
        print(f"  {ev.description}")
        print(
            f"  You are currently in {p.capital}. If you ride/sail out to visit the battlefield:\n"
            f"    - You will MISS decision-making for Round 1 (Gen. {p.general.name} directs Round 1).\n"
            f"    - You will take personal tactical command from Round 2 onward!"
        )
        if camp.distance_years >= 2 and ev.player_side == "attacker":
            print(
                self.s.gold(
                    f"    - Warning: This front is distant ({camp.distance_years} yrs). Visiting means "
                    f"{p.deputy.title} {p.deputy.name} will run {p.capital} next spring while you travel home!"
                )
            )
        ans = self.ask("Ride out to visit the battlefield? (y/n): ").lower()
        return ans == "y"

    def prompt_post_visit_stay(self, camp: Campaign) -> bool:
        ans = self.ask("Stay in the field with the army into next season? (y = stay / n = begin journey home): ").lower()
        return ans == "y"

    def prompt_battle_tactic(
        self,
        me: BattleSideState,
        enemy: BattleSideState,
        terrain: str,
        round_num: int,
        prev_reports: list[BattleRoundReport],
    ) -> str:
        self.hr("-")
        if prev_reports:
            print(self.s.dim(f"  Previous: {prev_reports[-1].narrative}"))
        my_extra = f" | Ships {me.fleet}" if me.fleet > 0 else ""
        my_extra += f" | Forts {me.fortifications:.0f}" if me.fortifications > 0 else ""
        foe_extra = f" | Ships {enemy.fleet}" if enemy.fleet > 0 else ""
        foe_extra += f" | Forts {enemy.fortifications:.0f}" if enemy.fortifications > 0 else ""
        print(
            f"  {self.s.gold(f'BATTLE COMMAND — ROUND {round_num}')} (Terrain: {terrain.upper()})\n"
            f"  YOUR HOST ({me.name}):  {me.troops:,} troops | Train {me.training:.0f} | Morale {me.morale:.0f}{my_extra} | Doctrine: {DOCTRINES[me.doctrine_id].id}\n"
            f"  FOE HOST  ({enemy.name}): {enemy.troops:,} troops | Train {enemy.training:.0f} | Morale {enemy.morale:.0f}{foe_extra} | Doctrine: {DOCTRINES[enemy.doctrine_id].id}"
        )
        tac_keys = list(TACTICS.keys())
        rec_tac, advice_text = advise_battle_tactic(me, enemy, terrain, round_num, prev_reports)
        rec_num = tac_keys.index(rec_tac) + 1 if rec_tac in tac_keys else 1
        rec_name = TACTICS[rec_tac]["name"]
        advice_hdr = f"Gen. {me.commander_name} ({me.commander_trait}, Skill {me.commander_skill}/10) advises [{rec_num}] {rec_name}:"
        print(
            f"  {self.s.cyan(advice_hdr)}\n"
            f'    "{advice_text}"'
        )
        for idx, k in enumerate(tac_keys, 1):
            rec_tag = self.s.cyan(" [advised]") if k == rec_tac else ""
            print(f"  [{idx}] {self.s.bold(TACTICS[k]['name']):<30} — {TACTICS[k]['desc']}{rec_tag}")
            if "hint" in TACTICS[k]:
                print(self.s.dim(f"      ({TACTICS[k]['hint']})"))
        while True:
            raw = self.ask(f"Choose Round {round_num} tactic (1-{len(tac_keys)}): ")
            if raw.lower() == "q":
                return "shield_wall"
            if raw.isdigit() and 1 <= int(raw) <= len(tac_keys):
                return tac_keys[int(raw) - 1]
            print("Enter a valid tactic number.")

    # -----------------------------------------------------------------------
    # Reports, Ledger, Save/Load, Endgame
    # -----------------------------------------------------------------------

    def print_year_summary(self, s: YearSummary) -> None:
        self.hr("=")
        print(self.s.gold(f"  CHRONICLE OF YEAR {s.year} — CONSEQUENCES"))
        self.hr("-")
        if s.climate_announcement:
            print(self.s.cyan(f"  CLIMATE: {s.climate_announcement}"))
        if s.battle_results:
            for br in s.battle_results:
                assert self.world is not None
                if self.world.player_id in (br.attacker_id, br.defender_id):
                    atk_name = self.world.nations[br.attacker_id].short_name
                    def_name = self.world.nations[br.defender_id].short_name
                    if br.attacker_id == self.world.player_id:
                        b_title = f"BATTLE REPORT — OFFENSIVE IN {def_name.upper()} ({br.terrain.upper()})"
                    else:
                        b_title = f"BATTLE REPORT — HOME DEFENSE VS {atk_name.upper()} ({br.terrain.upper()})"
                    print("\n  " + self.s.bold(b_title))
                    if br.modifiers_summary:
                        print("   " + self.s.dim(br.modifiers_summary))
                    if br.naval_report:
                        print("   " + self.s.cyan(br.naval_report))
                    for rr in br.round_reports:
                        print("   " + rr.narrative)
                    print("   " + self.s.gold(br.summary))
        if s.battle_notes:
            print("\n  " + self.s.bold("CAMPAIGN OUTCOMES:"))
            for line in s.battle_notes:
                print(f"   * {line}")
        if s.player_notes:
            print("\n  " + self.s.bold("REALM DEVELOPMENTS:"))
            for line in s.player_notes:
                color_line = (
                    self.s.red(line)
                    if any(
                        k in line
                        for k in (
                            "CRISIS",
                            "SEVERE DECLINE",
                            "CATABOLIC",
                            "FAMINE",
                            "PLAGUE",
                            "UPRISING",
                            "EMPTY",
                            "WAR DECLARED",
                            "SURPRISE ATTACK",
                            "ALLIANCE BROKEN",
                            "PASSAGE FORCED",
                        )
                    )
                    else (self.s.green(line) if any(k in line for k in ("ALLIANCE HONORED", "PASSAGE BLOCKED")) else line)
                )
                print(f"   * {color_line}")
        if s.world_news:
            print("\n  " + self.s.dim("NEWS FROM ACROSS KALYRIA:"))
            for line in s.world_news[:8]:
                print(self.s.dim(f"   - {line}"))
        self.hr("=")
        self.pause()

    def show_ledger(self, w: WorldState, p: Nation) -> None:
        g = p.greer
        gb = estimate_grain_balance(p, w)
        greer_bd = estimate_greer_breakdown(p, w)
        self.hr("=")
        print(self.s.gold(f"  REALM & ECONOMIC LEDGER — {p.name.upper()} (Year {w.year})"))
        self.hr("-")
        print(
            f"  Ecological Base:\n"
            f"    Soil Fertility: {g.soil_fertility:5.1f}/120  (regenerates slowly; eroded by large estates & overpopulation)\n"
            f"    Forests/Timber: {g.forests:5.1f}/120  (drained by shipbuilding, cities & capital expansion)\n"
            f"    Mine Reserves:  {g.mine_reserves:5.1f}/120  (non-renewable ore seams; lower reserves raise extraction cost)\n"
            f"    Virgin Land:    {g.virgin_land:5.1f}/100  (frontier topsoil buffer; helps soil recover)\n"
            f"  Food & Grain Balance (Est. Annual at Normal Weather):\n"
            f"    Domestic Harvest:   +{gb['harvest']:5.1f}k  (farmers + slaves, Soil {g.soil_fertility:.0f}, Agronomy Lv.{p.tech.agronomy}, War hit -{gb['war_disruption_pct']:.0f}%)\n"
            f"    Trade & Sea Food:   +{gb['trade_inflow']:5.1f}k  (Trade Pacts +{gb['trade_pacts_grain']:.1f}k at {p.coin_purity*100:.0f}% purity + Fisheries +{gb['fisheries']:.1f}k)\n"
            f"    Consumption:        -{gb['total_need']:5.1f}k  (Population -{gb['pop_need']:.1f}k | Army Rations -{gb['army_need']:.1f}k)\n"
            f"    Estimated Net:      {gb['net']:+6.1f}k/yr  (Granaries: {p.grain_stores:.0f}/{p.granary_capacity:.0f}k)\n"
            f"  Civic Infrastructure & Maintenance:\n"
            f"    Active Capital:         {g.capital:6.1f}  | Ruined / Neglected: {g.waste:6.1f}\n"
            f"    Est. Production:        {greer_bd['production']:6.1f}  (Agrarian {greer_bd['out_agrarian']:.1f} | Craft {greer_bd['out_craft']:.1f} | Capital {greer_bd['out_capital']:.1f} | Trade {greer_bd['out_trade']:.1f}; Stab x{greer_bd['stab_mult']:.2f})\n"
            f"    Est. Maintenance:       {greer_bd['maintenance']:6.1f}  (Base Cap {greer_bd['maint_base']:.1f} | Complexity Drag {greer_bd['maint_complexity']:.1f} | Military {greer_bd['maint_military']:.1f}; Depletion +{greer_bd['depletion_overhead_pct']:.0f}%)\n"
            f"    Last Year Actual:       Output {g.last_production:5.1f} vs Maint {g.last_maintenance:5.1f} ({g.last_surplus:+5.1f}) | Crisis Streak: {g.crisis_streak} | Decline Stage: {g.collapse_stage}\n"
            f"  Social & Monetary Structure:\n"
            f"    Smallholders: {p.smallholders:.1f}k | Urban Free: {p.urban_free:.1f}k | Slaves: {p.slaves:.1f}k ({p.slave_ratio*100:.1f}%)\n"
            f"    Large-Estate Land Share: {p.estate_share*100:.1f}% | Economy Monetized: {p.monetization*100:.1f}% | Coin Purity: {p.coin_purity*100:.0f}%\n"
        )
        prisoner_lines: list[str] = []
        for other_id, other in w.nations.items():
            if other_id == p.id:
                continue
            pm = w.get_military_prisoners(p.id, other_id)
            tm = w.get_military_prisoners(other_id, p.id)
            pc = w.get_civilian_captives(p.id, other_id)
            tc = w.get_civilian_captives(other_id, p.id)
            if (pm + tm) > 0 or (pc + tc) > 0.01:
                prisoner_lines.append(
                    f"    {other.short_name:<13}: You hold {pm:,} soldiers & {pc:.1f}k civ | They hold {tm:,} soldiers & {tc:.1f}k civ"
                )
        if prisoner_lines:
            print("  Prisoners & Raid Captives:\n" + "\n".join(prisoner_lines))
        print("  Recent Historical Chronicle:")
        for entry in w.chronicle[-8:]:
            print(f"    • {entry}")
        self.hr("-")
        self.pause()

    def save_or_load_submenu(self, w: WorldState) -> bool:
        sub = self.ask("  [1] Save Game  [2] Load Game  [0] Cancel: ")
        if sub == "1":
            self.save_menu(w)
            return False
        if sub == "2":
            return self.load_menu()
        return False

    def save_menu(self, w: WorldState) -> None:
        default_name = f"{w.player_id}_yr{w.year}.json"
        fname = self.ask(f"Save filename (Enter for {default_name}): ") or default_name
        fname = Path(fname).name
        if not fname.endswith(".json"):
            fname += ".json"
        path = save_world(w, self.save_dir / fname)
        print(self.s.green(f"Saved chronicle to {path}"))

    def load_menu(self) -> bool:
        self.save_dir.mkdir(parents=True, exist_ok=True)
        files = sorted(self.save_dir.glob("*.json"))
        if not files:
            print(self.s.red("No saved games found in saves/."))
            return False
        for idx, f in enumerate(files, 1):
            print(f"  [{idx}] {f.name}")
        raw = self.ask("Select save number (or 0 to cancel): ")
        if raw.isdigit() and 1 <= int(raw) <= len(files):
            try:
                self.world = load_world(files[int(raw) - 1])
            except (OSError, json.JSONDecodeError, KeyError, TypeError, ValueError) as exc:
                print(self.s.red(f"Could not load save file: {exc}"))
                return False
            print(self.s.green(f"Loaded {files[int(raw) - 1].name} (Year {self.world.year})."))
            return True
        return False

    def print_endgame_chronicle(self, w: WorldState) -> None:
        p = w.nations[w.player_id]
        self.hr("=")
        print(self.s.gold(f"  THE CHRONICLE CONCLUDES — YEAR {w.year - 1}"))
        self.hr("-")
        if not p.alive:
            print(self.s.red(f"  {p.name} has succumbed to the Long Descent, leaving only ruins and memory."))
        else:
            score = (
                p.provinces * 18
                + p.greer.capital * 0.8
                + p.greer.soil_fertility * 0.7
                + p.tech.total_level() * 14
                + p.prestige * 0.9
                - p.greer.collapse_stage * 18
            )
            if p.provinces >= 8 and p.greer.collapse_stage <= 1:
                epitaph = "HEGEMON OF KALYRIA — You forged an enduring empire without breaking the earth beneath it!"
            elif p.greer.collapse_stage <= 1 and p.greer.soil_fertility >= 70:
                epitaph = "STEWARD OF THE GOLDEN BALANCE — Wise restraint spared your people from overextension and decline."
            elif p.greer.collapse_stage >= 3:
                epitaph = "SURVIVOR OF THE LONG DESCENT — Your monuments fell to grass, yet your people endured."
            else:
                epitaph = "A RESPECTED CLASSICAL POWER — Remembered in marble, coinage, and song."
            print(f"  {self.s.bold(epitaph)}")
            print(
                f"  Final Tally: Provinces {p.provinces} | Pop {p.total_population:.0f}k | "
                f"Capital {p.greer.capital:.1f} (Waste {p.greer.waste:.1f}) | Tech Lv.{p.tech.total_level()} | "
                f"Legacy Score: {score:.0f}"
            )
        self.hr("=")

    def _pick_option(self, title: str, options: list[tuple[str, str]], current: str) -> str:
        print(f"\n  Select {title}:")
        for idx, (key, desc) in enumerate(options, 1):
            mark = self.s.green(" (current)") if key == current else ""
            print(f"  [{idx}] {desc}{mark}")
        raw = self.ask(f"Choice (1-{len(options)}, Enter to keep): ")
        if raw.isdigit() and 1 <= int(raw) <= len(options):
            return options[int(raw) - 1][0]
        return current
