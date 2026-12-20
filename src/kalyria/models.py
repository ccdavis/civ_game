"""Core data models for Kalyria."""

from __future__ import annotations

from dataclasses import asdict, dataclass, field
from typing import Any


@dataclass
class MilitaryDoctrine:
    id: str
    name: str
    historical_inspiration: str
    organization: str
    description: str
    heavy_infantry: float
    light_infantry: float
    cavalry: float
    naval: float
    siege: float
    standing_ratio: float  # Fraction of total force kept standing year-round
    mercenary_reliance: float  # 0.0 to 1.0
    upkeep_coin_per_k: float
    upkeep_grain_per_k: float
    training_base: float
    terrain_bonuses: dict[str, float]
    reform_years: int
    reform_cost_coin: float
    strengths: str
    weaknesses: str


@dataclass
class General:
    name: str
    competence: int  # 1..10
    trait: str  # Aggressive, Cautious, Tactician, Siegecraft, Inspirational, Reckless
    loyalty: float = 75.0
    battles_won: int = 0
    battles_lost: int = 0


@dataclass
class Deputy:
    name: str
    title: str
    competence: int  # 1..10
    personality: str  # Cautious Steward, Ambitious Oligarch, Populist Reformer, Warhawk, Scholarly Patron, Corrupt Favorite
    loyalty: float = 75.0


@dataclass
class TechState:
    agronomy: int = 0
    agronomy_progress: float = 0.0
    mechanics: int = 0
    mechanics_progress: float = 0.0
    civic: int = 0
    civic_progress: float = 0.0
    philosophy: int = 0
    philosophy_progress: float = 0.0
    focus: str = "agronomy"  # agronomy, mechanics, civic, philosophy, none

    def total_level(self) -> int:
        return self.agronomy + self.mechanics + self.civic + self.philosophy


@dataclass
class GreerState:
    """Tracks Greer's catabolic collapse variables: Resources, Capital, Maintenance, Waste."""

    # Renewable / slowly regenerating ecological base
    soil_fertility: float = 85.0  # 10..120
    forests: float = 80.0  # 10..120

    # Depletable ecological/mineral stocks
    mine_reserves: float = 80.0  # 0..120
    virgin_land: float = 50.0  # 0..100

    # Accumulated societal complexity & infrastructure (roads, canals, granaries, walls, bureaucracy)
    capital: float = 50.0  # 10..160
    waste: float = 0.0  # Cumulative abandoned/decayed capital

    # Last annual accounting
    last_production: float = 55.0
    last_maintenance: float = 48.0
    last_surplus: float = 7.0
    crisis_type: str = "none"  # none, maintenance, depletion
    collapse_stage: int = 0  # 0=Anabolic/Stable, 1=Strain, 2=Maintenance Crisis, 3=Catabolic Step I, 4=Catabolic Step II, 5=Deep Contraction
    crisis_streak: int = 0


@dataclass
class PolicyState:
    tax_level: str = "moderate"  # low, moderate, heavy, punitive
    land_policy: str = "balanced"  # favor_smallholders, balanced, favor_estates, fallow_restoration
    capital_stance: str = "maintain"  # expand, maintain, retrench
    tech_patronage: str = "modest"  # none, modest, generous
    slavery_policy: str = "status_quo"  # expand_slavery, status_quo, restrict_manumit
    coin_policy: str = "sound_coin"  # sound_coin, mild_debase, heavy_debase


@dataclass
class Campaign:
    id: str
    attacker_id: str
    defender_id: str
    objective: str  # raid, conquer_border, besiege_capital, naval_raid
    troops_committed: int
    fleet_committed: int
    distance_years: int  # 1 = adjacent border, 2 = distant/overseas
    terrain: str  # plain, hills, pass, river, coastal, siege
    general_name: str
    ruler_present: bool = False
    turns_active: int = 0
    progress: float = 0.0
    supply_level: float = 100.0
    returning_home: bool = False
    surprise_attack: bool = False


@dataclass
class Nation:
    id: str
    name: str
    short_name: str
    capital: str
    region_desc: str
    society_desc: str
    currency_name: str
    is_coastal: bool
    is_island: bool

    # Character & diplomatic flavor (1..10)
    attractiveness: int
    friendliness: int
    warlikeness: int
    industriousness: int

    # Population in thousands
    smallholders: float
    urban_free: float
    slaves: float
    estate_share: float  # 0.05..0.75 fraction of arable land in large estates

    # Economy
    monetization: float  # 0.10..0.85
    treasury: float  # Coin reserves
    coin_purity: float  # 0.40..1.00
    grain_stores: float  # Thousands of grain units (1 unit feeds ~1k people/year roughly scaled)
    provinces: int

    # Military
    doctrine_id: str
    standing_troops: int  # Soldiers (exact count, e.g. 6000)
    fleet: int  # Warships
    army_training: float  # 20..100
    fortifications: float  # 10..100
    general: General
    deputy: Deputy
    reform_target_id: str | None = None
    reform_years_left: int = 0

    # Social & political
    stability: float = 72.0
    slave_unrest: float = 15.0
    prestige: float = 50.0

    # Sub-states
    greer: GreerState = field(default_factory=GreerState)
    tech: TechState = field(default_factory=TechState)
    policy: PolicyState = field(default_factory=PolicyState)

    # Ruler whereabouts: "capital" or campaign.id
    ruler_location: str = "capital"
    alive: bool = True

    # Last year summary deltas
    last_coin_net: float = 0.0
    last_grain_net: float = 0.0
    last_weather: str = "Normal"
    plague_cooldown: int = 0

    @property
    def total_population(self) -> float:
        return self.smallholders + self.urban_free + self.slaves

    @property
    def free_population(self) -> float:
        return self.smallholders + self.urban_free

    @property
    def slave_ratio(self) -> float:
        total = self.total_population
        return self.slaves / total if total > 0 else 0.0

    @property
    def granary_capacity(self) -> float:
        return max(40.0, self.greer.capital * 3.0 + self.tech.civic * 25.0 + self.provinces * 18.0)

    def max_levy_pool(self, doctrine: MilitaryDoctrine) -> int:
        # Smallholders and free urban citizens form citizen militia; large estates shrink smallholder levy
        citizen_base = self.smallholders * 120.0 + self.urban_free * 75.0
        # Mercenary doctrines can hire outside the citizen pool if they have coin
        merc_bonus = doctrine.mercenary_reliance * (self.treasury * 14.0)
        # Spartan-style doctrines have small citizen pool but high standing ratio
        if doctrine.id == "spartan":
            citizen_base *= 0.65
        elif doctrine.id == "persian":
            citizen_base *= 1.30
        elif doctrine.id == "roman":
            citizen_base *= 1.15
        return int(max(1500, citizen_base + merc_bonus))


@dataclass
class BattleEvent:
    campaign_id: str
    attacker_id: str
    defender_id: str
    terrain: str
    attacker_troops: int
    defender_troops: int
    attacker_fleet: int
    defender_fleet: int
    is_player_involved: bool
    player_side: str | None  # "attacker", "defender", or None
    player_already_present: bool
    complicated: bool
    description: str
    is_surprise_attack: bool = False


@dataclass
class WorldState:
    year: int
    max_years: int
    player_id: str
    climate_phase: str
    climate_years_left: int
    nations: dict[str, Nation]
    relations: dict[str, dict[str, int]]
    wars: list[list[str]] = field(default_factory=list)
    trade_pacts: list[list[str]] = field(default_factory=list)
    alliances: list[list[str]] = field(default_factory=list)
    tributes: dict[str, dict[str, Any]] = field(default_factory=dict)  # tributary -> {overlord, amount}
    truces: dict[str, int] = field(default_factory=dict)  # "a:b" -> years remaining
    undermined_alliances: dict[str, int] = field(default_factory=dict)  # "a:b" -> years of alliance discord/unrest
    military_prisoners: dict[str, dict[str, int]] = field(default_factory=dict)  # holder_id -> {origin_id: soldiers}
    civilian_captives: dict[str, dict[str, float]] = field(default_factory=dict)  # holder_id -> {origin_id: pop_k}
    turn_actions_used: list[str] = field(default_factory=list)
    campaigns: list[Campaign] = field(default_factory=list)
    chronicle: list[str] = field(default_factory=list)
    rng_seed: int = 42
    next_campaign_num: int = 1
    game_over: bool = False
    endless_mode: bool = False

    def pair_key(self, a: str, b: str) -> list[str]:
        return sorted([a, b])

    def at_war(self, a: str, b: str) -> bool:
        return self.pair_key(a, b) in self.wars

    def has_trade_pact(self, a: str, b: str) -> bool:
        return self.pair_key(a, b) in self.trade_pacts

    def is_allied(self, a: str, b: str) -> bool:
        return self.pair_key(a, b) in self.alliances

    def truce_key(self, a: str, b: str) -> str:
        x, y = self.pair_key(a, b)
        return f"{x}:{y}"

    def truce_years(self, a: str, b: str) -> int:
        return int(self.truces.get(self.truce_key(a, b), 0))

    def set_truce(self, a: str, b: str, years: int = 4) -> None:
        self.truces[self.truce_key(a, b)] = years

    def alliance_strain(self, a: str, b: str) -> int:
        return int(self.undermined_alliances.get(self.truce_key(a, b), 0))

    def set_alliance_strain(self, a: str, b: str, years: int = 3) -> None:
        self.undermined_alliances[self.truce_key(a, b)] = max(self.alliance_strain(a, b), years)

    def enemies_of(self, nation_id: str) -> list[str]:
        res = []
        for a, b in self.wars:
            if a == nation_id and self.nations[b].alive:
                res.append(b)
            elif b == nation_id and self.nations[a].alive:
                res.append(a)
        return res

    def allies_of(self, nation_id: str) -> list[str]:
        res = []
        for a, b in self.alliances:
            if a == nation_id and self.nations[b].alive:
                res.append(b)
            elif b == nation_id and self.nations[a].alive:
                res.append(a)
        return res

    def trade_partners_of(self, nation_id: str) -> list[str]:
        res = []
        for a, b in self.trade_pacts:
            if a == nation_id and self.nations[b].alive:
                res.append(b)
            elif b == nation_id and self.nations[a].alive:
                res.append(a)
        return res

    def get_military_prisoners(self, holder_id: str, origin_id: str) -> int:
        return int(self.military_prisoners.get(holder_id, {}).get(origin_id, 0))

    def get_civilian_captives(self, holder_id: str, origin_id: str) -> float:
        return float(self.civilian_captives.get(holder_id, {}).get(origin_id, 0.0))

    def add_military_prisoners(self, holder_id: str, origin_id: str, count: int) -> None:
        if count <= 0 or holder_id == origin_id:
            return
        bucket = self.military_prisoners.setdefault(holder_id, {})
        bucket[origin_id] = int(bucket.get(origin_id, 0)) + int(count)

    def add_civilian_captives(self, holder_id: str, origin_id: str, amount_k: float) -> None:
        if amount_k <= 0.0 or holder_id == origin_id:
            return
        bucket = self.civilian_captives.setdefault(holder_id, {})
        bucket[origin_id] = round(float(bucket.get(origin_id, 0.0)) + float(amount_k), 3)

    def release_military_prisoners(self, holder_id: str, origin_id: str, count: int | None = None) -> int:
        """Release up to `count` (or all if None) military prisoners held by holder_id back to origin_id."""
        held = self.get_military_prisoners(holder_id, origin_id)
        if held <= 0:
            return 0
        to_release = held if count is None else max(0, min(held, int(count)))
        if to_release <= 0:
            return 0
        rem = held - to_release
        if rem > 0:
            self.military_prisoners[holder_id][origin_id] = rem
        else:
            self.military_prisoners.get(holder_id, {}).pop(origin_id, None)
            if holder_id in self.military_prisoners and not self.military_prisoners[holder_id]:
                del self.military_prisoners[holder_id]
        origin = self.nations.get(origin_id)
        if origin is not None and origin.alive:
            origin.standing_troops += to_release
        return to_release

    def release_civilian_captives(self, holder_id: str, origin_id: str, amount_k: float | None = None) -> float:
        """Release up to `amount_k` (or all if None) civilian captives held by holder_id back to origin_id."""
        held = self.get_civilian_captives(holder_id, origin_id)
        if held <= 0.0:
            return 0.0
        to_release = held if amount_k is None else max(0.0, min(held, float(amount_k)))
        if to_release <= 0.0:
            return 0.0
        rem = round(max(0.0, held - to_release), 3)
        if rem > 0.01:
            self.civilian_captives[holder_id][origin_id] = rem
        else:
            self.civilian_captives.get(holder_id, {}).pop(origin_id, None)
            if holder_id in self.civilian_captives and not self.civilian_captives[holder_id]:
                del self.civilian_captives[holder_id]
        holder = self.nations.get(holder_id)
        origin = self.nations.get(origin_id)
        actual = to_release
        if holder is not None:
            actual = min(to_release, max(0.0, holder.slaves))
            holder.slaves = max(0.0, holder.slaves - actual)
        if origin is not None and origin.alive and actual > 0.0:
            origin.smallholders += actual
        return round(actual, 2)

    def return_all_prisoners_between(self, a_id: str, b_id: str) -> dict[str, Any]:
        """Return all military and civilian prisoners held on both sides between a_id and b_id."""
        return {
            "mil_to_a": self.release_military_prisoners(b_id, a_id),
            "mil_to_b": self.release_military_prisoners(a_id, b_id),
            "civ_to_a": self.release_civilian_captives(b_id, a_id),
            "civ_to_b": self.release_civilian_captives(a_id, b_id),
        }

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)

    @classmethod
    def from_dict(cls, data: dict[str, Any]) -> WorldState:
        nations = {}
        for nid, ndata in data["nations"].items():
            nd = dict(ndata)
            nd["general"] = General(**nd["general"])
            nd["deputy"] = Deputy(**nd["deputy"])
            nd["greer"] = GreerState(**nd["greer"])
            nd["tech"] = TechState(**nd["tech"])
            nd["policy"] = PolicyState(**nd["policy"])
            nations[nid] = Nation(**nd)
        campaigns = [Campaign(**c) for c in data.get("campaigns", [])]
        return cls(
            year=data["year"],
            max_years=data["max_years"],
            player_id=data["player_id"],
            climate_phase=data["climate_phase"],
            climate_years_left=data["climate_years_left"],
            nations=nations,
            relations=data["relations"],
            wars=data.get("wars", []),
            trade_pacts=data.get("trade_pacts", []),
            alliances=data.get("alliances", []),
            tributes=data.get("tributes", {}),
            truces=data.get("truces", {}),
            undermined_alliances=data.get("undermined_alliances", {}),
            military_prisoners={
                h: {o: int(v) for o, v in inner.items()}
                for h, inner in data.get("military_prisoners", {}).items()
            },
            civilian_captives={
                h: {o: float(v) for o, v in inner.items()}
                for h, inner in data.get("civilian_captives", {}).items()
            },
            turn_actions_used=data.get("turn_actions_used", []),
            campaigns=campaigns,
            chronicle=data.get("chronicle", []),
            rng_seed=data.get("rng_seed", 42),
            next_campaign_num=data.get("next_campaign_num", 1),
            game_over=data.get("game_over", False),
            endless_mode=data.get("endless_mode", False),
        )
