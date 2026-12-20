"""World lore, geography, military doctrines, and initial nations of Kalyria."""

from __future__ import annotations

from collections import deque

from kalyria.models import (
    Deputy,
    General,
    GreerState,
    MilitaryDoctrine,
    Nation,
    PolicyState,
    TechState,
    WorldState,
)

# ---------------------------------------------------------------------------
# Military Doctrines (Player picks at start; can reform slowly & expensively)
# ---------------------------------------------------------------------------

DOCTRINES: dict[str, MilitaryDoctrine] = {
    "athenian": MilitaryDoctrine(
        id="athenian",
        name="Civic Hoplite & Trireme Fleet (Athenian)",
        historical_inspiration="Classical Athens",
        organization="Citizen Hoplite Militia + Professional Rowers",
        description=(
            "A proud citizen-militia backed by a supreme oared navy and fortified ports. "
            "Excels at sea control, amphibious raids, and protecting maritime trade, "
            "but fields modest cavalry and relies on seasonal citizen call-ups on land."
        ),
        heavy_infantry=1.05,
        light_infantry=0.95,
        cavalry=0.70,
        naval=1.45,
        siege=1.00,
        standing_ratio=0.35,
        mercenary_reliance=0.15,
        upkeep_coin_per_k=8.5,
        upkeep_grain_per_k=1.8,
        training_base=68.0,
        terrain_bonuses={"coastal": 0.25, "hills": 0.05, "plain": -0.05},
        reform_years=5,
        reform_cost_coin=260.0,
        strengths="Dominant navy, amphibious reach, strong coastal defense, low peacetime land upkeep.",
        weaknesses="Weak cavalry on open plains; citizen militia suffers if campaigns drag through harvest.",
    ),
    "spartan": MilitaryDoctrine(
        id="spartan",
        name="Warrior-Caste Phalanx (Spartan)",
        historical_inspiration="Classical Sparta",
        organization="Full-Time Standing Heavy Infantry Elite",
        description=(
            "A lifelong martial brotherhood drilled from youth into an unbreakable bronze phalanx. "
            "Peerless in close combat and mountain passes, yet chronically short of manpower, "
            "ships, and horsemen—and dependent on subject laborers back home."
        ),
        heavy_infantry=1.48,
        light_infantry=0.75,
        cavalry=0.55,
        naval=0.55,
        siege=0.75,
        standing_ratio=0.80,
        mercenary_reliance=0.05,
        upkeep_coin_per_k=6.0,
        upkeep_grain_per_k=2.4,
        training_base=90.0,
        terrain_bonuses={"pass": 0.30, "river": 0.15, "plain": 0.10, "siege": -0.15},
        reform_years=7,
        reform_cost_coin=320.0,
        strengths="Unmatched heavy infantry discipline and morale; deadly in passes and pitched battle.",
        weaknesses="Small manpower pool, weak navy & siegecraft, scarce cavalry, high domestic risk if away.",
    ),
    "roman": MilitaryDoctrine(
        id="roman",
        name="Manipular Citizen-Levy & Engineers (Roman)",
        historical_inspiration="Mid-to-Late Roman Republic",
        organization="Disciplined Civic Levy Cohorts + Field Engineers",
        description=(
            "Flexible infantry lines drawn from smallholding farmers, trained in entrenchment, "
            "road-building, and relentless siegecraft. Less dazzling than shock cavalry, "
            "yet brutally resilient in rough ground and prolonged wars of attrition."
        ),
        heavy_infantry=1.28,
        light_infantry=1.05,
        cavalry=0.85,
        naval=0.85,
        siege=1.35,
        standing_ratio=0.45,
        mercenary_reliance=0.05,
        upkeep_coin_per_k=7.5,
        upkeep_grain_per_k=2.1,
        training_base=78.0,
        terrain_bonuses={"hills": 0.20, "siege": 0.25, "river": 0.10, "plain": 0.08},
        reform_years=6,
        reform_cost_coin=280.0,
        strengths="Adaptable in all terrain, superior siegecraft, deep citizen reserves, rapid recovery.",
        weaknesses="Vulnerable if smallholders are displaced by latifundia estates; modest cavalry.",
    ),
    "carthaginian": MilitaryDoctrine(
        id="carthaginian",
        name="Mercenary & Naval Combine (Carthaginian)",
        historical_inspiration="Carthage",
        organization="Elite Citizen Guard + Specialist Mercenaries & Great Fleet",
        description=(
            "Wealthy maritime power combining a huge war fleet with hired specialists—"
            "steppe horsemen, island slingers, heavy shock troops, and war beasts. "
            "Devastating while the treasury flows, dangerous if pay falls into arrears."
        ),
        heavy_infantry=1.00,
        light_infantry=1.20,
        cavalry=1.25,
        naval=1.40,
        siege=1.10,
        standing_ratio=0.55,
        mercenary_reliance=0.70,
        upkeep_coin_per_k=12.5,
        upkeep_grain_per_k=1.9,
        training_base=72.0,
        terrain_bonuses={"coastal": 0.22, "plain": 0.15, "hills": 0.05},
        reform_years=5,
        reform_cost_coin=300.0,
        strengths="Versatile combined arms, top-tier navy, spares citizen farmers from fighting.",
        weaknesses="Very expensive in coin; mercenaries waver or mutiny if treasury runs dry or coin is debased.",
    ),
    "persian": MilitaryDoctrine(
        id="persian",
        name="Imperial Cavalry & Provincial Levies (Persian)",
        historical_inspiration="Achaemenid Persia",
        organization="Standing Royal Guard + Vast Horse-Archer & Levy Host",
        description=(
            "A grand imperial host anchored by armored royal guards, swarms of horse archers, "
            "shock cavalry, and massive provincial levies. Overwhelms foes on open plains, "
            "though logistics are heavy and levies struggle in narrow mountain passes."
        ),
        heavy_infantry=0.92,
        light_infantry=1.22,
        cavalry=1.45,
        naval=0.95,
        siege=1.12,
        standing_ratio=0.50,
        mercenary_reliance=0.25,
        upkeep_coin_per_k=9.5,
        upkeep_grain_per_k=2.3,
        training_base=66.0,
        terrain_bonuses={"plain": 0.28, "river": 0.05, "pass": -0.18},
        reform_years=6,
        reform_cost_coin=310.0,
        strengths="Dominant cavalry and archers, huge manpower pool, strong siege logistics.",
        weaknesses="Struggles in mountain passes; heavy grain and maintenance footprint.",
    ),
    "macedonian": MilitaryDoctrine(
        id="macedonian",
        name="Pike Phalanx & Companion Cavalry (Macedonian)",
        historical_inspiration="Philip II & Alexander",
        organization="Professional Hammer-and-Anvil Combined Arms",
        description=(
            "A tightly coordinated standing army pairing long-pike phalanxes as an immovable anvil "
            "with elite noble shock cavalry as the hammer. Expensive and demanding to train, "
            "yet lethal in decisive pitched battles."
        ),
        heavy_infantry=1.32,
        light_infantry=1.00,
        cavalry=1.35,
        naval=0.75,
        siege=1.22,
        standing_ratio=0.75,
        mercenary_reliance=0.20,
        upkeep_coin_per_k=11.0,
        upkeep_grain_per_k=2.2,
        training_base=84.0,
        terrain_bonuses={"plain": 0.22, "river": 0.12, "hills": -0.05},
        reform_years=7,
        reform_cost_coin=350.0,
        strengths="Deadly combined-arms synergy, strong siege train, high professionalism.",
        weaknesses="High standing coin upkeep; long and costly to reform into; modest navy.",
    ),
    "frontier": MilitaryDoctrine(
        id="frontier",
        name="Frontier Militia & Forest Skirmishers",
        historical_inspiration="Thracian / Samnite / Highland Confederacies",
        organization="Decentralized Regional Militia & Light Infantry",
        description=(
            "Hardy local warbands, bowmen, and javelineers who know every ridge and ford. "
            "Very cheap to maintain and punishing to invaders in rough terrain, "
            "though outmatched by heavy phalanxes on open ground."
        ),
        heavy_infantry=0.80,
        light_infantry=1.35,
        cavalry=0.95,
        naval=0.65,
        siege=0.70,
        standing_ratio=0.20,
        mercenary_reliance=0.05,
        upkeep_coin_per_k=4.5,
        upkeep_grain_per_k=1.5,
        training_base=62.0,
        terrain_bonuses={"hills": 0.28, "pass": 0.22, "river": 0.15, "plain": -0.15},
        reform_years=4,
        reform_cost_coin=190.0,
        strengths="Very low upkeep, excels in hills/passes/ambushes, minimal harvest disruption.",
        weaknesses="Weak in open-field pitched battles and formal city sieges.",
    ),
}

# ---------------------------------------------------------------------------
# Geography Graph of the Continent of Kalyria
# Each entry: (neighbor_id, distance_years, terrain_type, route_kind)
# distance_years: 1 = direct border / short strait; 2 = distant or deep-sea crossing
# ---------------------------------------------------------------------------

GEOGRAPHY: dict[str, dict[str, dict[str, object]]] = {
    "thalassos": {
        "veldria": {"distance": 1, "terrain": "hills", "route": "land/coast"},
        "orestia": {"distance": 1, "terrain": "coastal", "route": "land/coast"},
        "kratos": {"distance": 2, "terrain": "coastal", "route": "sea"},
        "qart_melqart": {"distance": 2, "terrain": "coastal", "route": "sea"},
        "solyma": {"distance": 2, "terrain": "coastal", "route": "sea"},
    },
    "veldria": {
        "thalassos": {"distance": 1, "terrain": "hills", "route": "land/coast"},
        "orestia": {"distance": 1, "terrain": "river", "route": "land"},
        "ardasha": {"distance": 1, "terrain": "hills", "route": "land"},
    },
    "orestia": {
        "thalassos": {"distance": 1, "terrain": "coastal", "route": "land/coast"},
        "veldria": {"distance": 1, "terrain": "river", "route": "land"},
        "ardasha": {"distance": 1, "terrain": "plain", "route": "land"},
        "kratos": {"distance": 1, "terrain": "pass", "route": "land"},
        "solyma": {"distance": 2, "terrain": "river", "route": "land"},
    },
    "kratos": {
        "orestia": {"distance": 1, "terrain": "pass", "route": "land"},
        "thalassos": {"distance": 2, "terrain": "coastal", "route": "sea"},
        "qart_melqart": {"distance": 1, "terrain": "coastal", "route": "sea"},
        "solyma": {"distance": 1, "terrain": "pass", "route": "land"},
    },
    "ardasha": {
        "veldria": {"distance": 1, "terrain": "hills", "route": "land"},
        "orestia": {"distance": 1, "terrain": "plain", "route": "land"},
        "solyma": {"distance": 1, "terrain": "plain", "route": "land"},
        "qart_melqart": {"distance": 2, "terrain": "coastal", "route": "sea"},
    },
    "qart_melqart": {
        "thalassos": {"distance": 2, "terrain": "coastal", "route": "sea"},
        "kratos": {"distance": 1, "terrain": "coastal", "route": "sea"},
        "solyma": {"distance": 1, "terrain": "coastal", "route": "sea"},
        "ardasha": {"distance": 2, "terrain": "coastal", "route": "sea"},
    },
    "solyma": {
        "orestia": {"distance": 2, "terrain": "river", "route": "land"},
        "kratos": {"distance": 1, "terrain": "pass", "route": "land"},
        "ardasha": {"distance": 1, "terrain": "plain", "route": "land"},
        "qart_melqart": {"distance": 1, "terrain": "coastal", "route": "sea"},
        "thalassos": {"distance": 2, "terrain": "coastal", "route": "sea"},
    },
}


def is_direct_neighbor(src: str, dst: str) -> bool:
    """Return True if dst is directly reachable from src without crossing a third nation."""
    return dst in GEOGRAPHY.get(src, {})


def find_transit_routes(src: str, dst: str, allow_sea: bool = True) -> list[dict[str, object]]:
    """Return shortest transit routes between non-adjacent nations (empty list if direct neighbors)."""
    if src == dst or is_direct_neighbor(src, dst) or src not in GEOGRAPHY or dst not in GEOGRAPHY:
        return []

    def _bfs(sea_ok: bool) -> list[list[str]]:
        q: deque[list[str]] = deque([[src]])
        found: list[list[str]] = []
        best_len: int | None = None
        while q:
            path = q.popleft()
            if best_len is not None and len(path) > best_len:
                break
            cur = path[-1]
            if cur == dst:
                best_len = len(path)
                found.append(path)
                continue
            for nb, info in GEOGRAPHY.get(cur, {}).items():
                if nb in path:
                    continue
                if not sea_ok and info["route"] == "sea":
                    continue
                q.append(path + [nb])
        return found

    # Collect shortest paths; include land-only shortest paths first, plus sea-enabled shortest paths if allowed
    raw_paths = _bfs(sea_ok=allow_sea)
    routes: list[dict[str, object]] = []
    for path in raw_paths:
        legs = [GEOGRAPHY[path[i]][path[i + 1]] for i in range(len(path) - 1)]
        needs_sea = any(leg["route"] == "sea" for leg in legs)
        routes.append(
            {
                "path": path,
                "transit_ids": path[1:-1],
                "needs_sea": needs_sea,
                "distance": max(2, len(path) - 1),
                "terrain": str(legs[-1]["terrain"]),
                "route": "sea" if needs_sea else "land",
            }
        )
    # Prefer land-only routes over sea routes of the same length
    routes.sort(key=lambda r: (bool(r["needs_sea"]), int(r["distance"]), str(r["transit_ids"])))
    return routes


def get_route_info(src: str, dst: str) -> dict[str, object]:
    """Return distance_years, terrain, and route kind between two nations."""
    if dst in GEOGRAPHY.get(src, {}):
        return GEOGRAPHY[src][dst]
    # Non-adjacent nations: derive from shortest transit route if available
    transit_routes = find_transit_routes(src, dst, allow_sea=True)
    if transit_routes:
        best = transit_routes[0]
        return {
            "distance": int(best["distance"]),
            "terrain": str(best["terrain"]),
            "route": "sea" if best["needs_sea"] else "transit",
            "transit_ids": list(best["transit_ids"]),
        }
    return {"distance": 2, "terrain": "plain", "route": "distant"}


WORLD_OVERVIEW = """\
THE CONTINENT OF KALYRIA & THE GULF OF SARON
============================================
West of the endless Myrtoan Ocean lies the continent of KALYRIA—a sun-baked realm of
fertile river valleys, terraced limestone highlands, cedar-clad northern ridges, arid
southern oases, and island-studded seas.

Civilization stands at a classical crossroads: iron plows and bronze-armored phalanxes,
trireme fleets, silver coinage circulating in bustling harbors while country folk still
barter grain and olive oil, and great estates worked by enslaved captives steadily crowding
out ancient smallholding villages.

Seven realms vie for survival, prosperity, or hegemony—yet every ruler faces an older foe
than rival armies: the quiet arithmetic of soil, timber, ore, and maintenance. Build your
roads, temples, fleets, and bureaucracy beyond what your land can sustain, and even the
proudest empire begins the long, stair-step decline.
"""


def create_initial_nations() -> dict[str, Nation]:
    """Build the seven distinct made-up civilizations of Kalyria."""
    return {
        "thalassos": Nation(
            id="thalassos",
            name="The League of Thalassos",
            short_name="Thalassos",
            capital="Kyme-on-the-Sound",
            region_desc="Western Archipelago & Rocky Headlands on the Gulf of Saron",
            society_desc=(
                "A lively maritime merchant-republic of craftsmen, shipwrights, and silver-traders. "
                "Rich in coin and civic brilliance, yet its rocky soil cannot feed its cities alone—it "
                "depends on sea lanes, tribute, and grain imports."
            ),
            currency_name="Silver Staters",
            is_coastal=True,
            is_island=True,
            attractiveness=9,
            friendliness=6,
            warlikeness=5,
            industriousness=9,
            smallholders=52.0,
            urban_free=62.0,
            slaves=34.0,
            estate_share=0.25,
            monetization=0.68,
            treasury=340.0,
            coin_purity=0.98,
            grain_stores=95.0,
            provinces=4,
            doctrine_id="athenian",
            standing_troops=4500,
            fleet=65,
            army_training=70.0,
            fortifications=65.0,
            general=General("Nikandros of Kyme", competence=7, trait="Tactician"),
            deputy=Deputy("Kallias", title="First Archon", competence=7, personality="Scholarly Patron"),
            stability=74.0,
            slave_unrest=18.0,
            prestige=66.0,
            greer=GreerState(
                soil_fertility=66.0,
                forests=62.0,
                mine_reserves=68.0,
                virgin_land=24.0,
                capital=66.0,
                last_production=69.0,
                last_maintenance=63.0,
                last_surplus=6.0,
            ),
            tech=TechState(agronomy=0, mechanics=1, civic=1, philosophy=1, focus="mechanics"),
            policy=PolicyState(tax_level="moderate", land_policy="balanced", capital_stance="maintain", tech_patronage="modest"),
        ),
        "orestia": Nation(
            id="orestia",
            name="The Republic of Orestia",
            short_name="Orestia",
            capital="Orestium",
            region_desc="Fertile Central Valley of the Great River Halyx",
            society_desc=(
                "A sturdy, ambitious civic republic built on free farming villages—now feeling the "
                "pull of senatorial latifundia estates buying up debt-ridden farms with war captives. "
                "Balanced, resilient, and positioned at the crossroads of the continent."
            ),
            currency_name="Silver Drachms",
            is_coastal=True,
            is_island=False,
            attractiveness=8,
            friendliness=6,
            warlikeness=7,
            industriousness=8,
            smallholders=98.0,
            urban_free=40.0,
            slaves=38.0,
            estate_share=0.35,
            monetization=0.45,
            treasury=240.0,
            coin_purity=0.95,
            grain_stores=145.0,
            provinces=5,
            doctrine_id="roman",
            standing_troops=6500,
            fleet=22,
            army_training=76.0,
            fortifications=62.0,
            general=General("Marcus Valerios", competence=8, trait="Siegecraft"),
            deputy=Deputy("Gaius Tellenus", title="Proconsul", competence=7, personality="Cautious Steward"),
            stability=76.0,
            slave_unrest=20.0,
            prestige=60.0,
            greer=GreerState(
                soil_fertility=92.0,
                forests=78.0,
                mine_reserves=72.0,
                virgin_land=48.0,
                capital=56.0,
                last_production=66.0,
                last_maintenance=53.0,
                last_surplus=13.0,
            ),
            tech=TechState(agronomy=1, mechanics=0, civic=1, philosophy=0, focus="agronomy"),
            policy=PolicyState(tax_level="moderate", land_policy="balanced", capital_stance="expand", tech_patronage="modest"),
        ),
        "kratos": Nation(
            id="kratos",
            name="The Iron Ephorate of Kratos",
            short_name="Kratos",
            capital="Lakedor",
            region_desc="Fortified Highland Basin & Southern Mountain Passes",
            society_desc=(
                "An austere, xenophobic warrior-oligarchy ruling a vast bound helot population. "
                "Trade and silver are officially scorned in favor of iron tokens and barracks discipline. "
                "Feared on every battlefield, yet forever haunted by the threat of servile revolt."
            ),
            currency_name="Iron Obeloi",
            is_coastal=True,
            is_island=False,
            attractiveness=3,
            friendliness=2,
            warlikeness=9,
            industriousness=5,
            smallholders=32.0,
            urban_free=14.0,
            slaves=78.0,
            estate_share=0.62,
            monetization=0.16,
            treasury=120.0,
            coin_purity=0.90,
            grain_stores=135.0,
            provinces=4,
            doctrine_id="spartan",
            standing_troops=8200,
            fleet=10,
            army_training=92.0,
            fortifications=58.0,
            general=General("Leonydas the Stern", competence=9, trait="Inspirational"),
            deputy=Deputy("Ephor Theron", title="Chief Ephor", competence=6, personality="Warhawk"),
            stability=70.0,
            slave_unrest=38.0,
            prestige=68.0,
            greer=GreerState(
                soil_fertility=78.0,
                forests=74.0,
                mine_reserves=76.0,
                virgin_land=40.0,
                capital=40.0,
                last_production=48.0,
                last_maintenance=39.0,
                last_surplus=9.0,
            ),
            tech=TechState(agronomy=0, mechanics=0, civic=0, philosophy=0, focus="none"),
            policy=PolicyState(tax_level="moderate", land_policy="favor_estates", capital_stance="maintain", tech_patronage="none"),
        ),
        "ardasha": Nation(
            id="ardasha",
            name="The Golden Satrapy of Ardasha",
            short_name="Ardasha",
            capital="Susa-Kalyr",
            region_desc="Broad Eastern Plains, Royal Roads & Steppe Marches",
            society_desc=(
                "A glittering imperial monarchy with royal highways, irrigated estates, horse-breeding "
                "steppes, and vast tribute coffers. Enormously rich and imposing, yet its immense "
                "palaces, roads, and canals already press hard against its maintenance threshold."
            ),
            currency_name="Gold Dariks",
            is_coastal=True,
            is_island=False,
            attractiveness=8,
            friendliness=5,
            warlikeness=7,
            industriousness=7,
            smallholders=108.0,
            urban_free=58.0,
            slaves=64.0,
            estate_share=0.48,
            monetization=0.52,
            treasury=430.0,
            coin_purity=0.97,
            grain_stores=185.0,
            provinces=6,
            doctrine_id="persian",
            standing_troops=10500,
            fleet=30,
            army_training=68.0,
            fortifications=68.0,
            general=General("Artaphernes", competence=7, trait="Aggressive"),
            deputy=Deputy("Mardonios", title="Grand Vizier", competence=6, personality="Ambitious Oligarch"),
            stability=68.0,
            slave_unrest=24.0,
            prestige=82.0,
            greer=GreerState(
                soil_fertility=82.0,
                forests=56.0,
                mine_reserves=78.0,
                virgin_land=30.0,
                capital=92.0,
                last_production=93.0,
                last_maintenance=90.0,
                last_surplus=3.0,
            ),
            tech=TechState(agronomy=1, mechanics=1, civic=1, philosophy=0, focus="civic"),
            policy=PolicyState(tax_level="heavy", land_policy="favor_estates", capital_stance="expand", tech_patronage="modest"),
        ),
        "qart_melqart": Nation(
            id="qart_melqart",
            name="The Suffetate of Qart-Melqart",
            short_name="Qart-Melqart",
            capital="Qart-Hadasht",
            region_desc="Southern Barrier Isles & Fertile Cape across the Gulf of Saron",
            society_desc=(
                "A shrewd maritime plutocracy of navigators, silver-miners, and plantation lords. "
                "Its harbors overflow with foreign wares and hired mercenaries, while slave-worked "
                "coastal estates export olive oil and grain—quietly exhausting the fragile coastal topsoil."
            ),
            currency_name="Silver Shekels",
            is_coastal=True,
            is_island=True,
            attractiveness=8,
            friendliness=6,
            warlikeness=6,
            industriousness=9,
            smallholders=44.0,
            urban_free=56.0,
            slaves=58.0,
            estate_share=0.58,
            monetization=0.72,
            treasury=410.0,
            coin_purity=0.96,
            grain_stores=120.0,
            provinces=4,
            doctrine_id="carthaginian",
            standing_troops=7000,
            fleet=60,
            army_training=73.0,
            fortifications=72.0,
            general=General("Hamilcar Barqa", competence=8, trait="Tactician"),
            deputy=Deputy("Hanno the Elder", title="Senior Suffete", competence=8, personality="Cautious Steward"),
            stability=72.0,
            slave_unrest=28.0,
            prestige=70.0,
            greer=GreerState(
                soil_fertility=74.0,
                forests=58.0,
                mine_reserves=88.0,
                virgin_land=26.0,
                capital=72.0,
                last_production=77.0,
                last_maintenance=70.0,
                last_surplus=7.0,
            ),
            tech=TechState(agronomy=1, mechanics=1, civic=1, philosophy=0, focus="civic"),
            policy=PolicyState(tax_level="moderate", land_policy="favor_estates", capital_stance="maintain", tech_patronage="modest"),
        ),
        "veldria": Nation(
            id="veldria",
            name="The River Confederacy of Veldria",
            short_name="Veldria",
            capital="Branford",
            region_desc="Northern Timberlands, Twin Rivers & Copper Hills",
            society_desc=(
                "A rugged, neighborly league of free smallholding clans, river rafters, and hill-miners. "
                "Coinage is still rare outside market towns and grand monuments are few—giving Veldria "
                "abundant virgin soil, dense forests, and vast room to grow without maintenance strain."
            ),
            currency_name="Copper Talons",
            is_coastal=True,
            is_island=False,
            attractiveness=6,
            friendliness=8,
            warlikeness=4,
            industriousness=7,
            smallholders=94.0,
            urban_free=20.0,
            slaves=10.0,
            estate_share=0.12,
            monetization=0.22,
            treasury=130.0,
            coin_purity=0.94,
            grain_stores=130.0,
            provinces=4,
            doctrine_id="frontier",
            standing_troops=4200,
            fleet=12,
            army_training=62.0,
            fortifications=48.0,
            general=General("Brenn of the Ashwood", competence=7, trait="Cautious"),
            deputy=Deputy("Alden", title="High Elder", competence=7, personality="Populist Reformer"),
            stability=82.0,
            slave_unrest=6.0,
            prestige=42.0,
            greer=GreerState(
                soil_fertility=98.0,
                forests=112.0,
                mine_reserves=102.0,
                virgin_land=82.0,
                capital=32.0,
                last_production=50.0,
                last_maintenance=29.0,
                last_surplus=21.0,
            ),
            tech=TechState(agronomy=0, mechanics=0, civic=0, philosophy=0, focus="agronomy"),
            policy=PolicyState(tax_level="low", land_policy="favor_smallholders", capital_stance="expand", tech_patronage="modest"),
        ),
        "solyma": Nation(
            id="solyma",
            name="The Sun-Temples of Solyma",
            short_name="Solyma",
            capital="Heliopolis-Solyma",
            region_desc="Ancient Southern River Oasis & Terraced Foothills",
            society_desc=(
                "The oldest literate civilization in Kalyria: astronomers, physicians, stone-canal "
                "engineers, and temple scribes. Widely admired and peaceful, yet centuries of dense "
                "irrigation have salinized soils and thinned its forests, leaving a grand capital "
                "teetering close to ecological limits."
            ),
            currency_name="Electrum Minas",
            is_coastal=True,
            is_island=False,
            attractiveness=9,
            friendliness=8,
            warlikeness=3,
            industriousness=8,
            smallholders=66.0,
            urban_free=48.0,
            slaves=26.0,
            estate_share=0.32,
            monetization=0.50,
            treasury=280.0,
            coin_purity=0.96,
            grain_stores=135.0,
            provinces=4,
            doctrine_id="macedonian",
            standing_troops=5000,
            fleet=18,
            army_training=74.0,
            fortifications=70.0,
            general=General("Philon the Guardian", competence=6, trait="Cautious"),
            deputy=Deputy("Amasis", title="High Scribe", competence=8, personality="Scholarly Patron"),
            stability=78.0,
            slave_unrest=14.0,
            prestige=78.0,
            greer=GreerState(
                soil_fertility=64.0,
                forests=44.0,
                mine_reserves=56.0,
                virgin_land=18.0,
                capital=80.0,
                last_production=79.0,
                last_maintenance=78.0,
                last_surplus=1.0,
            ),
            tech=TechState(agronomy=1, mechanics=1, civic=1, philosophy=2, focus="philosophy"),
            policy=PolicyState(tax_level="moderate", land_policy="fallow_restoration", capital_stance="maintain", tech_patronage="generous"),
        ),
    }


def create_initial_relations() -> dict[str, dict[str, int]]:
    """Initial diplomatic relations (-100 to +100) reflecting lore rivalries & friendships."""
    ids = ["thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma"]
    rel: dict[str, dict[str, int]] = {a: {b: 0 for b in ids if b != a} for a in ids}

    def set_pair(a: str, b: str, val: int) -> None:
        rel[a][b] = val
        rel[b][a] = val

    # Maritime commercial rivals
    set_pair("thalassos", "qart_melqart", -25)
    # Ideological rivals (like Athens & Sparta)
    set_pair("thalassos", "kratos", -35)
    # Friendly northern trade
    set_pair("thalassos", "veldria", 28)
    set_pair("thalassos", "orestia", 15)
    set_pair("thalassos", "solyma", 22)
    set_pair("thalassos", "ardasha", -10)

    # Central power tensions
    set_pair("orestia", "veldria", 20)
    set_pair("orestia", "kratos", -18)
    set_pair("orestia", "ardasha", -22)
    set_pair("orestia", "qart_melqart", -12)
    set_pair("orestia", "solyma", 18)

    # Spartan isolation / border friction
    set_pair("kratos", "solyma", -15)
    set_pair("kratos", "qart_melqart", 5)
    set_pair("kratos", "ardasha", -10)
    set_pair("kratos", "veldria", -8)

    # Imperial East
    set_pair("ardasha", "solyma", -15)
    set_pair("ardasha", "veldria", -12)
    set_pair("ardasha", "qart_melqart", 14)

    # Southern commerce & learning
    set_pair("qart_melqart", "solyma", 24)
    set_pair("qart_melqart", "veldria", 5)
    set_pair("veldria", "solyma", 20)
    return rel


def create_new_world(player_id: str, chosen_doctrine_id: str | None = None, seed: int = 42, max_years: int = 50) -> WorldState:
    """Create a fresh WorldState for a new game."""
    nations = create_initial_nations()
    if player_id not in nations:
        raise ValueError(f"Unknown nation id: {player_id}")

    player = nations[player_id]
    if chosen_doctrine_id and chosen_doctrine_id in DOCTRINES:
        player.doctrine_id = chosen_doctrine_id
        doc = DOCTRINES[chosen_doctrine_id]
        player.army_training = round((player.army_training + doc.training_base) / 2.0, 1)
        if doc.naval >= 1.3 and player.is_coastal and player.fleet < 35:
            player.fleet = 35
        elif doc.id == "spartan":
            player.standing_troops = max(player.standing_troops, 7000)

    relations = create_initial_relations()
    initial_pacts = [
        sorted(["thalassos", "veldria"]),
        sorted(["qart_melqart", "solyma"]),
        sorted(["orestia", "thalassos"]),
    ]

    world = WorldState(
        year=1,
        max_years=max_years,
        player_id=player_id,
        climate_phase="Temperate",
        climate_years_left=4,
        nations=nations,
        relations=relations,
        wars=[],
        trade_pacts=initial_pacts,
        alliances=[],
        tributes={},
        campaigns=[],
        chronicle=[
            f"Year 1: You ascend to lead {player.name} from {player.capital} "
            f"under the {DOCTRINES[player.doctrine_id].name} tradition."
        ],
        rng_seed=seed,
    )
    # Sync initial Greer P / M_p / Surplus with the live economy formulas
    from kalyria.economy import calculate_production_and_maintenance

    for n in world.nations.values():
        prod, maint = calculate_production_and_maintenance(n, world)
        n.greer.last_production = prod
        n.greer.last_maintenance = maint
        n.greer.last_surplus = round(prod - maint, 2)
    return world
