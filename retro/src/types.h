// types.h - every struct of the game, as the Go game defines them (same names, same fields).
// First written by tools/mkheaders.py from the Go source; maintained by hand since.
//
// Each struct's constructor sets Go's zero values. Structs kept in the world (WorldState,
// Nation, Campaign and what they hold) use FixedVec, NationMap and kept strings; the rest are
// temporaries whose lists and strings live in the tmp arena.
#ifndef KALYRIA_TYPES_H
#define KALYRIA_TYPES_H

#include "core.h"
#include "gomath.h"
#include "nations.h"
#include "rng.h"
#include "support.h"

struct Counsel;
struct GreerBreakdown;
struct GrainBalance;
struct PairTradeFlow;
struct NationTradeFlow;
struct EnvoyTradeReport;
struct domesticGrainPos;
struct EnvoyProposal;
struct WarDesign;
struct CovertOpSpec;
struct ThirdPartyTie;
struct CovertOdds;
struct CovertResult;
struct climatePhaseSpec;
struct NavalBlockadeInfo;
struct ReturningArmy;
struct TacticMeta;
struct tacticPair;
struct BattleSideState;
struct BattleRoundReport;
struct BattleResult;
struct CampaignBattlePair;
struct MilitaryDoctrine;
struct Officer;
struct General;
struct Deputy;
struct TechState;
struct GreerState;
struct PolicyState;
struct TroopCohort;
struct CaptiveCohort;
struct Campaign;
struct NationIdentity;
struct NationTraits;
struct Nation;
struct MilitiaCapability;
struct BattleEvent;
struct Tribute;
struct WorldState;
struct ReturnedPrisoners;
struct ProvinceSpec;
struct ReligionSpec;
struct ReligiousRequest;
struct TempleState;
struct campRisk;
struct YearSummary;
struct SimulateOptions;
struct OfficerCandidate;
struct PeaceEvaluation;
struct PrisonerExchangeModeMeta;
struct PrisonerExchangeEval;
struct WorkCommissionQuote;
struct WorksHelp;
struct WorksNetworkItem;
struct WorksReport;
struct RouteInfo;

// Callbacks are declared below once BattleRoundReport, BattleEvent, and MilitiaCapability are defined.

// internal/game/counsel.go
struct Counsel {
    Int Level; // json:"level"
    Str Verdict; // json:"verdict"
    Str Text; // json:"text"

    Counsel() : Level(0), Verdict(""), Text("") {}
};

// internal/game/economy.go
struct GreerBreakdown {
    real Production;
    real Maintenance;
    real Surplus;
    real OutAgrarian;
    real OutCraft;
    real OutCapital;
    real OutTrade;
    real StabMult;
    real MaintBase;
    real MaintComplexity;
    real MaintMilitary;
    real MaintPopStrain;
    real DepletionOverheadPct;

    GreerBreakdown() : Production(0), Maintenance(0), Surplus(0), OutAgrarian(0), OutCraft(0), OutCapital(0), OutTrade(0), StabMult(0), MaintBase(0), MaintComplexity(0), MaintMilitary(0), MaintPopStrain(0), DepletionOverheadPct(0) {}
};

// internal/game/economy.go
struct GrainBalance {
    real Harvest;
    real TradeInflow;
    real TradePactsGrain;
    real TradePactsCoin;
    real Fisheries;
    real PopNeed;
    real ArmyNeed;
    real PrisonerNeed;
    real TotalNeed;
    real WarDisruptionPct;
    real Net;

    GrainBalance() : Harvest(0), TradeInflow(0), TradePactsGrain(0), TradePactsCoin(0), Fisheries(0), PopNeed(0), ArmyNeed(0), PrisonerNeed(0), TotalNeed(0), WarDisruptionPct(0), Net(0) {}
};

// internal/game/economy.go
struct PairTradeFlow {
    Str PartnerID; // json:"partner_id"
    Str PartnerName; // json:"partner_name"
    real GrainFlow; // json:"grain_flow"
    real GrainPrice; // json:"grain_price"
    real GrainCoin; // json:"grain_coin"
    real MerchCoin; // json:"merch_coin"
    real NetCoin; // json:"net_coin"
    real LostCoin; // json:"lost_coin"
    StrList Resources; // json:"resources,omitempty"

    PairTradeFlow() : PartnerID(""), PartnerName(""), GrainFlow(0), GrainPrice(0), GrainCoin(0), MerchCoin(0), NetCoin(0), LostCoin(0) {}
};

// internal/game/economy.go
struct NationTradeFlow {
    real NetGrain;
    real GrainCoin;
    real MerchCoin;
    real TotalCoin;
    real LostCoin;
    NationMap<PairTradeFlow> Pairs;

    NationTradeFlow() : NetGrain(0), GrainCoin(0), MerchCoin(0), TotalCoin(0), LostCoin(0) {}
};

// internal/game/economy.go
struct EnvoyTradeReport {
    bool Active; // json:"active"
    real GrainFlow; // json:"grain_flow"
    real MerchCoin; // json:"merch_coin"
    real GrainCoin; // json:"grain_coin"
    real NetCoin; // json:"net_coin"
    real GrainPrice; // json:"grain_price"
    StrList Resources; // json:"resources,omitempty"
    Str GrainSituation; // json:"grain_situation"
    Str Summary; // json:"summary"
    Str ShortTag; // json:"short_tag"

    EnvoyTradeReport() : Active(false), GrainFlow(0), MerchCoin(0), GrainCoin(0), NetCoin(0), GrainPrice(0), GrainSituation(""), Summary(""), ShortTag("") {}
};

// internal/game/economy.go
struct domesticGrainPos {
    real Harvest;
    real Fisheries;
    real PopNeed;
    real ArmyNeed;
    real PrisonerNeed;
    real TotalNeed;
    real WarDisruptionPct;
    real DomesticNet;
    real BlockadeSev;

    domesticGrainPos() : Harvest(0), Fisheries(0), PopNeed(0), ArmyNeed(0), PrisonerNeed(0), TotalNeed(0), WarDisruptionPct(0), DomesticNet(0), BlockadeSev(0) {}
};

// internal/game/envoys.go
struct EnvoyProposal {
    Str Kind;
    Str FromID;
    Str Title;
    Str Text;
    Str Accept;
    Str Refuse;

    EnvoyProposal() : Kind(""), FromID(""), Title(""), Text(""), Accept(""), Refuse("") {}
};

// internal/game/envoys.go
struct WarDesign {
    Str TargetID; // json:"target_id"
    Int Since; // json:"since"
    Int ReadyIn; // json:"ready_in"

    WarDesign() : TargetID(""), Since(0), ReadyIn(0) {}
};

// internal/game/espionage.go
struct CovertOpSpec {
    Str ID;
    Str Name;
    real Cost;
    real BaseSuccess;
    real BaseDetect;
    Str Desc;

    CovertOpSpec() : ID(""), Name(""), Cost(0), BaseSuccess(0), BaseDetect(0), Desc("") {}
};

// internal/game/espionage.go
struct ThirdPartyTie {
    Str NationID;
    Str TieLabel;

    ThirdPartyTie() : NationID(""), TieLabel("") {}
};

// internal/game/espionage.go
struct CovertOdds {
    Str OpID;
    Str Name;
    real Cost;
    bool AtWar;
    real SuccessChance;
    real DetectOnSuccess;
    real DetectOnFail;
    StrList Factors;

    CovertOdds() : OpID(""), Name(""), Cost(0), AtWar(false), SuccessChance(0), DetectOnSuccess(0), DetectOnFail(0) {}
};

// internal/game/espionage.go
struct CovertResult {
    bool Attempted;
    bool Succeeded;
    bool Discovered;
    Str Message;
    Str Effect;
    StrList Fallout;
    Str OpID;
    real Cost;

    CovertResult() : Attempted(false), Succeeded(false), Discovered(false), Message(""), Effect(""), OpID(""), Cost(0) {}
};

// internal/game/events.go
struct climatePhaseSpec {
    Str Name;
    real Mult;
    real Weight;

    climatePhaseSpec() : Name(""), Mult(0), Weight(0) {}
};

// internal/game/logistics.go
struct NavalBlockadeInfo {
    real Severity;
    Str BlockaderID;
    Str BlockaderName;
    Int BlockaderFleet;
    Int HomeFleet;
    Int AwayFleet;
    Int ShipsNeededToLift;
    Str SortieOdds;

    NavalBlockadeInfo() : Severity(0), BlockaderID(""), BlockaderName(""), BlockaderFleet(0), HomeFleet(0), AwayFleet(0), ShipsNeededToLift(0), SortieOdds("") {}
};

// internal/game/marches.go
struct ReturningArmy {
    Str NationID; // json:"nation_id"
    Str From; // json:"from"
    Int Troops; // json:"troops"
    Int Cavalry; // json:"cavalry,omitempty"
    Int Chariots; // json:"chariots,omitempty"
    Int Fleet; // json:"fleet"
    Int YearsLeft; // json:"years_left"

    ReturningArmy() : NationID(""), From(""), Troops(0), Cavalry(0), Chariots(0), Fleet(0), YearsLeft(0) {}
};

// internal/game/military.go
struct TacticMeta {
    Str ID;
    Str Name;
    Str Desc;
    Str Hint;

    TacticMeta() : ID(""), Name(""), Desc(""), Hint("") {}
};

// internal/game/military.go
struct tacticPair {
    Str mine;
    Str enemy;

    tacticPair() : mine(""), enemy("") {}
};

// internal/game/military.go
struct BattleSideState {
    Str NationID;
    Str Name;
    Str DoctrineID;
    Int Troops;
    Int InitialTroops;
    Int RegularTroops;
    Int MilitiaTroops;
    Int Sick;
    real MilitiaTraining;
    real MilitiaEffectiveness;
    Int FastCavalry;
    Int Chariots;
    Int Fleet;
    real Morale;
    real Cohesion;
    real Fatigue;
    Int SkirmishRounds;
    real Training;
    Int CommanderSkill;
    Str CommanderTrait;
    Str CommanderName;
    bool RulerCommanding;
    real Fortifications;
    real Supply;
    Str Terrain;
    Str Weather;
    bool IsDefender;

    BattleSideState() : NationID(""), Name(""), DoctrineID(""), Troops(0), InitialTroops(0), RegularTroops(0), MilitiaTroops(0), Sick(0), MilitiaTraining(0), MilitiaEffectiveness(0), FastCavalry(0), Chariots(0), Fleet(0), Morale(0), Cohesion(0), Fatigue(0), SkirmishRounds(0), Training(0), CommanderSkill(0), CommanderTrait(""), CommanderName(""), RulerCommanding(false), Fortifications(0), Supply(0), Terrain(""), Weather(""), IsDefender(false) {}

    bool IsMilitiaForce() const; // military.go
};

// internal/game/military.go
struct BattleRoundReport {
    Int RoundNum;
    Str AttackerTactic;
    Str DefenderTactic;
    Int AttackerCasualties;
    Int DefenderCasualties;
    real AttackerMorale;
    real DefenderMorale;
    bool CommanderControlledPlayer;
    Str Narrative;
    Int AttackerCaptured;
    Int DefenderCaptured;
    Int AttackerReady;
    Int DefenderReady;
    Int AttackerLost;
    Int DefenderLost;
    real AttackerMoraleWas;
    real DefenderMoraleWas;
    Str Edge;

    BattleRoundReport() : RoundNum(0), AttackerTactic(""), DefenderTactic(""), AttackerCasualties(0), DefenderCasualties(0), AttackerMorale(0), DefenderMorale(0), CommanderControlledPlayer(false), Narrative(""), AttackerCaptured(0), DefenderCaptured(0), AttackerReady(0), DefenderReady(0), AttackerLost(0), DefenderLost(0), AttackerMoraleWas(0), DefenderMoraleWas(0), Edge("") {}
};

// internal/game/military.go
struct BattleResult {
    Str AttackerID;
    Str DefenderID;
    Str Terrain;
    Str WinnerSide;
    Int AttackerLosses;
    Int DefenderLosses;
    Int DefenderMilitiaInitial;
    Int DefenderMilitiaLosses;
    Int DefenderMilitiaCaptured;
    Int AttackerCavalryLosses;
    Int DefenderCavalryLosses;
    Int AttackerChariotLosses;
    Int DefenderChariotLosses;
    Int AttackerFleetLosses;
    Int DefenderFleetLosses;
    Str Weather;
    Int RoundsFought;
    bool PlayerVisitedLate;
    List<BattleRoundReport> RoundReports;
    Str Summary;
    Str NavalReport;
    Str ModifiersSummary;
    bool OverwhelmingVictory;
    Int AttackerCaptured;
    Int DefenderCaptured;
    bool IsMeetingEngagement;
    real AttackerVeteranBonus;
    real DefenderVeteranBonus;
    Int AttackerInitial;
    Int DefenderInitial;
    Int AttackerSick;
    Int DefenderSick;

    BattleResult() : AttackerID(""), DefenderID(""), Terrain(""), WinnerSide(""), AttackerLosses(0), DefenderLosses(0), DefenderMilitiaInitial(0), DefenderMilitiaLosses(0), DefenderMilitiaCaptured(0), AttackerCavalryLosses(0), DefenderCavalryLosses(0), AttackerChariotLosses(0), DefenderChariotLosses(0), AttackerFleetLosses(0), DefenderFleetLosses(0), Weather(""), RoundsFought(0), PlayerVisitedLate(false), Summary(""), NavalReport(""), ModifiersSummary(""), OverwhelmingVictory(false), AttackerCaptured(0), DefenderCaptured(0), IsMeetingEngagement(false), AttackerVeteranBonus(0), DefenderVeteranBonus(0), AttackerInitial(0), DefenderInitial(0), AttackerSick(0), DefenderSick(0) {}
};

// internal/game/models.go
struct BattleEvent {
    Str CampaignID;
    Str AttackerID;
    Str DefenderID;
    Str Terrain;
    Int AttackerTroops;
    Int DefenderTroops;
    Int DefenderMilitiaTroops;
    Int AttackerCavalry;
    Int DefenderCavalry;
    Int AttackerChariots;
    Int DefenderChariots;
    Int AttackerFleet;
    Int DefenderFleet;
    Str Weather;
    bool IsPlayerInvolved;
    Str PlayerSide;
    bool PlayerAlreadyPresent;
    bool Complicated;
    Str Description;
    bool IsSurpriseAttack;
    bool IsMeetingEngagement;
    Str DefenderCampaignID;
    Str DefenderGeneralName;
    bool DefenderRulerPresent;
    real WallsBetrayed;
    Str FifthColumn;
    Int AttackerSick;
    Int DefenderSick;
    real AttackerSupply;
    real DefenderSupply;

    BattleEvent() : CampaignID(""), AttackerID(""), DefenderID(""), Terrain(""), AttackerTroops(0), DefenderTroops(0), DefenderMilitiaTroops(0), AttackerCavalry(0), DefenderCavalry(0), AttackerChariots(0), DefenderChariots(0), AttackerFleet(0), DefenderFleet(0), Weather(""), IsPlayerInvolved(false), PlayerSide(""), PlayerAlreadyPresent(false), Complicated(false), Description(""), IsSurpriseAttack(false), IsMeetingEngagement(false), DefenderCampaignID(""), DefenderGeneralName(""), DefenderRulerPresent(false), WallsBetrayed(0), FifthColumn(""), AttackerSick(0), DefenderSick(0), AttackerSupply(0), DefenderSupply(0) {}

    Str SickWords() const; // sickness.go
};

// internal/game/military.go
struct CampaignBattlePair {
    Campaign *Camp;         // Go: Campaign (renamed: C++ forbids a member named for its type)
    Campaign *CounterCampaign;
    BattleEvent Event;

    CampaignBattlePair() : Camp(0), CounterCampaign(0) {}
};

// internal/game/models.go
struct MilitaryDoctrine {
    Str ID; // json:"id"
    Str Name; // json:"name"
    Str HistoricalInspiration; // json:"historical_inspiration"
    Str Organization; // json:"organization"
    Str Description; // json:"description"
    real HeavyInfantry; // json:"heavy_infantry"
    real LightInfantry; // json:"light_infantry"
    real Cavalry; // json:"cavalry"
    real Naval; // json:"naval"
    real Siege; // json:"siege"
    real StandingRatio; // json:"standing_ratio"
    real MercenaryReliance; // json:"mercenary_reliance"
    real UpkeepCoinPerK; // json:"upkeep_coin_per_k"
    real UpkeepGrainPerK; // json:"upkeep_grain_per_k"
    real TrainingBase; // json:"training_base"
    SMap<real, 6> TerrainBonuses; // json:"terrain_bonuses"
    Int ReformYears; // json:"reform_years"
    real ReformCostCoin; // json:"reform_cost_coin"
    Str Strengths; // json:"strengths"
    Str Weaknesses; // json:"weaknesses"

    MilitaryDoctrine() : ID(""), Name(""), HistoricalInspiration(""), Organization(""), Description(""), HeavyInfantry(0), LightInfantry(0), Cavalry(0), Naval(0), Siege(0), StandingRatio(0), MercenaryReliance(0), UpkeepCoinPerK(0), UpkeepGrainPerK(0), TrainingBase(0), ReformYears(0), ReformCostCoin(0), Strengths(""), Weaknesses("") {}
};

// internal/game/models.go
struct Officer {
    Str Name; // json:"name"
    Int Competence; // json:"competence"
    real Loyalty; // json:"loyalty"
    Int YearsInPost; // json:"years_in_post,omitempty"

    Officer() : Name(""), Competence(0), Loyalty(0), YearsInPost(0) {}
};

// internal/game/models.go
struct General : Officer {
    Str Trait; // json:"trait"
    Int BattlesWon; // json:"battles_won"
    Int BattlesLost; // json:"battles_lost"

    General() : Trait(""), BattlesWon(0), BattlesLost(0) {}
};

// internal/game/models.go
struct Deputy : Officer {
    Str Title; // json:"title"
    Str Personality; // json:"personality"

    Deputy() : Title(""), Personality("") {}

    Str Titled() const; // models.go
};

// internal/game/models.go
struct TechState {
    Int Agronomy; // json:"agronomy"
    real AgronomyProgress; // json:"agronomy_progress"
    Int Mechanics; // json:"mechanics"
    real MechanicsProgress; // json:"mechanics_progress"
    Int Civic; // json:"civic"
    real CivicProgress; // json:"civic_progress"
    Int Philosophy; // json:"philosophy"
    real PhilosophyProgress; // json:"philosophy_progress"
    Str Focus; // json:"focus"

    TechState() : Agronomy(0), AgronomyProgress(0), Mechanics(0), MechanicsProgress(0), Civic(0), CivicProgress(0), Philosophy(0), PhilosophyProgress(0), Focus("") {}

    Int TotalLevel() const; // models.go
};

// internal/game/models.go
struct GreerState {
    real SoilFertility; // json:"soil_fertility"
    real Forests; // json:"forests"
    real MineReserves; // json:"mine_reserves"
    real VirginLand; // json:"virgin_land"
    real Capital; // json:"capital"
    real Roads; // json:"roads,omitempty"
    real Canals; // json:"canals,omitempty"
    real Aqueducts; // json:"aqueducts,omitempty"
    real Harbors; // json:"harbors,omitempty"
    real Waste; // json:"waste"
    real Peak; // json:"peak_capital,omitempty"
    real LastCapital; // json:"last_capital,omitempty"
    real LastProduction; // json:"last_production"
    real LastMaintenance; // json:"last_maintenance"
    real LastSurplus; // json:"last_surplus"
    Str CrisisType; // json:"crisis_type"
    Int CollapseStage; // json:"collapse_stage"
    Int CrisisStreak; // json:"crisis_streak"

    GreerState() : SoilFertility(0), Forests(0), MineReserves(0), VirginLand(0), Capital(0), Roads(0), Canals(0), Aqueducts(0), Harbors(0), Waste(0), Peak(0), LastCapital(0), LastProduction(0), LastMaintenance(0), LastSurplus(0), CrisisType(""), CollapseStage(0), CrisisStreak(0) {}

    real *workPtr(Str kind); // models.go
    void reconcileWorksRemainder(real target); // models.go
    void SyncWorks(Str nationID); // models.go
    real AdjustWork(Str kind, real delta); // models.go
};

// internal/game/models.go
struct PolicyState {
    Str TaxLevel; // json:"tax_level"
    Str LandPolicy; // json:"land_policy"
    Str CapitalStance; // json:"capital_stance"
    Str WorksFocus; // json:"works_focus,omitempty"
    Str TechPatronage; // json:"tech_patronage"
    Str SlaveryPolicy; // json:"slavery_policy"
    Str CoinPolicy; // json:"coin_policy"
    Str CaptivePolicy; // json:"captive_policy,omitempty"

    PolicyState() : TaxLevel(""), LandPolicy(""), CapitalStance(""), WorksFocus(""), TechPatronage(""), SlaveryPolicy(""), CoinPolicy(""), CaptivePolicy("") {}
};

// internal/game/models.go
struct TroopCohort {
    Int Count; // json:"count"
    Str Term; // json:"term"
    Int YearsServed; // json:"years_served"

    TroopCohort() : Count(0), Term(""), YearsServed(0) {}
};

// internal/game/models.go
struct CaptiveCohort {
    Str OriginID; // json:"origin_id"
    Str Kind; // json:"kind"
    Str Status; // json:"status"
    Int Count; // json:"count,omitempty"
    real AmountK; // json:"amount_k,omitempty"
    Int YearsHeld; // json:"years_held"
    Int ForeignRestiveYears; // json:"foreign_restive_years,omitempty"

    CaptiveCohort() : OriginID(""), Kind(""), Status(""), Count(0), AmountK(0), YearsHeld(0), ForeignRestiveYears(0) {}
};

// internal/game/models.go
struct Campaign {
    Str ID; // json:"id"
    Str AttackerID; // json:"attacker_id"
    Str DefenderID; // json:"defender_id"
    Str Objective; // json:"objective"
    Int TroopsCommitted; // json:"troops_committed"
    Int CavalryCommitted; // json:"cavalry_committed,omitempty"
    Int ChariotsCommitted; // json:"chariots_committed,omitempty"
    Int FleetCommitted; // json:"fleet_committed"
    Int DistanceYears; // json:"distance_years"
    Str Terrain; // json:"terrain"
    Str GeneralName; // json:"general_name"
    bool RulerPresent; // json:"ruler_present"
    Int TurnsActive; // json:"turns_active"
    real Progress; // json:"progress"
    real SupplyLevel; // json:"supply_level"
    Str SupplyMode; // json:"supply_mode,omitempty"
    bool Frontier; // json:"frontier,omitempty"
    Int MarchYearsLeft; // json:"march_years_left,omitempty"
    Int YearsAway; // json:"years_away,omitempty"
    bool sentHome;
    bool SurpriseAttack; // json:"surprise_attack"
    Int DeadOfSickness; // json:"dead_of_sickness,omitempty"
    Int SickThisYear; // json:"sick_this_year,omitempty"
    Int unfit;
    FixedVec<Str, 8> TransitPath; // json:"transit_path,omitempty"

    Campaign() : ID(""), AttackerID(""), DefenderID(""), Objective(""), TroopsCommitted(0), CavalryCommitted(0), ChariotsCommitted(0), FleetCommitted(0), DistanceYears(0), Terrain(""), GeneralName(""), RulerPresent(false), TurnsActive(0), Progress(0), SupplyLevel(0), SupplyMode(""), Frontier(false), MarchYearsLeft(0), YearsAway(0), sentHome(false), SurpriseAttack(false), DeadOfSickness(0), SickThisYear(0), unfit(0) {}

    bool IsDistant(); // marches.go
};

// internal/game/models.go
struct NationIdentity {
    Str ID; // json:"id"
    Str Name; // json:"name"
    Str ShortName; // json:"short_name"
    Str Capital; // json:"capital"
    Str RegionDesc; // json:"region_desc"
    Str SocietyDesc; // json:"society_desc"
    Str CurrencyName; // json:"currency_name"
    bool IsCoastal; // json:"is_coastal"
    bool IsIsland; // json:"is_island"

    NationIdentity() : ID(""), Name(""), ShortName(""), Capital(""), RegionDesc(""), SocietyDesc(""), CurrencyName(""), IsCoastal(false), IsIsland(false) {}
};

// internal/game/models.go
struct NationTraits {
    Int Attractiveness; // json:"attractiveness"
    Int Friendliness; // json:"friendliness"
    Int Warlikeness; // json:"warlikeness"
    Int Industriousness; // json:"industriousness"
    Int Guile; // json:"guile,omitempty"

    NationTraits() : Attractiveness(0), Friendliness(0), Warlikeness(0), Industriousness(0), Guile(0) {}
};

// internal/game/religion.go
struct ReligiousRequest {
    Str Kind; // json:"kind"
    Str Title; // json:"title"
    Str Description; // json:"description"
    Str TargetNationID; // json:"target_nation_id,omitempty"
    real CoinCost; // json:"coin_cost,omitempty"
    real TimberCost; // json:"timber_cost,omitempty"
    Int YearsLeft; // json:"years_left"
    bool Accepted; // json:"accepted,omitempty"

    ReligiousRequest() : Kind(""), Title(""), Description(""), TargetNationID(""), CoinCost(0), TimberCost(0), YearsLeft(0), Accepted(false) {}
};
inline ReligiousRequest *goZero(ReligiousRequest **) { return 0; }
inline void goZeroAt(ReligiousRequest **p) { *p = 0; }

// internal/game/religion.go
struct TempleState {
    Str StateReligionID; // json:"state_religion_id"
    KMap<real, 8> FaithShares; // json:"faith_shares"
    Str PriesthoodName; // json:"priesthood_name"
    real PriesthoodInfluence; // json:"priesthood_influence"
    real PriesthoodSatisfaction; // json:"priesthood_satisfaction"
    real TempleWealth; // json:"temple_wealth"
    real TempleNetwork; // json:"temple_network"
    Int GreatTemples; // json:"great_temples,omitempty"
    Str Policy; // json:"policy"
    bool RitesHeldThisYear; // json:"rites_held_this_year,omitempty"
    real LastPopularOfferings; // json:"last_popular_offerings,omitempty"
    ReligiousRequest *PendingRequest; // 0 when none; points at PendingStore when set // json:"pending_request,omitempty"
    ReligiousRequest PendingStore;

    TempleState() : StateReligionID(""), PriesthoodName(""), PriesthoodInfluence(0), PriesthoodSatisfaction(0), TempleWealth(0), TempleNetwork(0), GreatTemples(0), Policy(""), RitesHeldThisYear(false), LastPopularOfferings(0), PendingRequest(0) {}

    real PatronizeAnnualCost() const; // religion.go
    void Normalize(Str nationID); // religion.go
    void NormalizeShares(); // religion.go
    real StateFaithShare() const; // religion.go
    real MinorityFaithShare() const; // religion.go
    real AlienFaithShare() const; // religion.go
    StrList OrderedFaithIDs() const; // religion.go
    Str FormatFaithSummary() const; // religion.go
    void BlendForeignPopulation(Str faithID, real addedPopK, real newTotalPopK); // religion.go
    real ConvertToward(Str targetFaithID, real delta); // religion.go
};

// internal/game/models.go
struct Nation : NationIdentity, NationTraits {
    real RepairFund; // json:"repair_fund,omitempty"
    real Smallholders; // json:"smallholders"
    real UrbanFree; // json:"urban_free"
    real Slaves; // json:"slaves"
    real EstateShare; // json:"estate_share"
    real Monetization; // json:"monetization"
    real Treasury; // json:"treasury"
    real CoinPurity; // json:"coin_purity"
    real GrainStores; // json:"grain_stores"
    Int Granaries; // json:"granaries,omitempty"
    real GrainSoldThisYear; // json:"grain_sold_this_year,omitempty"
    Int Provinces; // json:"provinces"
    Str DoctrineID; // json:"doctrine_id"
    Str ServiceTerm; // json:"service_term,omitempty"
    Int StandingTroops; // json:"standing_troops"
    HeapVec<TroopCohort> TroopCohorts; // json:"troop_cohorts,omitempty"
    Int ShortTermRaisedThisYear; // json:"short_term_raised_this_year,omitempty"
    Int LastShortTermMustered; // json:"last_short_term_mustered,omitempty"
    Int LastCareerRetired; // json:"last_career_retired,omitempty"
    Int MilitiaTroops; // json:"militia_troops,omitempty"
    Int MilitiaInitialThisYear; // json:"militia_initial_this_year,omitempty"
    bool MilitiaRaisedThisYear; // json:"militia_raised_this_year,omitempty"
    Int FastCavalry; // json:"fast_cavalry,omitempty"
    Int Chariots; // json:"chariots,omitempty"
    Int Fleet; // json:"fleet"
    real ArmyTraining; // json:"army_training"
    NationMap<Int> FailedAttacks; // json:"failed_attacks,omitempty"
    NationMap<Int> PeaceRefusedUntil; // json:"peace_refused_until,omitempty"
    WarDesign *Design;      // 0 when none; points at DesignStore when set // json:"design,omitempty"
    WarDesign DesignStore;
    KMap<Int, 12> EnvoyMemory; // json:"envoy_memory,omitempty"
    real Fortifications; // json:"fortifications"
    ::General General; // json:"general"
    ::Deputy Deputy; // json:"deputy"
    Str ReformTargetID;     // "" when none (a nil *string in Go) // json:"reform_target_id"
    Int ReformYearsLeft; // json:"reform_years_left"
    real Stability; // json:"stability"
    real SlaveUnrest; // json:"slave_unrest"
    real AssimilationUnrest; // json:"assimilation_unrest,omitempty"
    real Prestige; // json:"prestige"
    HeapVec<CaptiveCohort> Captives; // json:"captives,omitempty"
    GreerState Greer; // json:"greer"
    TechState Tech; // json:"tech"
    PolicyState Policy; // json:"policy"
    TempleState Religion; // json:"religion"
    Str RulerLocation; // json:"ruler_location"
    bool Alive; // json:"alive"
    Str ConqueredBy; // json:"conquered_by,omitempty"
    real LastCoinNet; // json:"last_coin_net"
    real LastGrainNet; // json:"last_grain_net"
    real LastBirthsK; // json:"last_births_k,omitempty"
    real LastDeathsK; // json:"last_deaths_k,omitempty"
    real BattleDeathsThisYearK; // json:"battle_deaths_this_year_k,omitempty"
    Str LastWeather; // json:"last_weather"
    Int PlagueCooldown; // json:"plague_cooldown"

    Nation() : RepairFund(0), Smallholders(0), UrbanFree(0), Slaves(0), EstateShare(0), Monetization(0), Treasury(0), CoinPurity(0), GrainStores(0), Granaries(0), GrainSoldThisYear(0), Provinces(0), DoctrineID(""), ServiceTerm(""), StandingTroops(0), ShortTermRaisedThisYear(0), LastShortTermMustered(0), LastCareerRetired(0), MilitiaTroops(0), MilitiaInitialThisYear(0), MilitiaRaisedThisYear(false), FastCavalry(0), Chariots(0), Fleet(0), ArmyTraining(0), Design(0), Fortifications(0), ReformTargetID(""), ReformYearsLeft(0), Stability(0), SlaveUnrest(0), AssimilationUnrest(0), Prestige(0), RulerLocation(""), Alive(false), ConqueredBy(""), LastCoinNet(0), LastGrainNet(0), LastBirthsK(0), LastDeathsK(0), BattleDeathsThisYearK(0), LastWeather(""), PlagueCooldown(0) {}

    Int SustainableTroops(WorldState *world); // economy.go
    bool envoyMayAsk(Str key, Int year); // envoys.go
    void envoyRemember(Str key, Int untilYear); // envoys.go
    Int FailedAttacksOn(Str foeID); // lessons.go
    bool IsChastened(WorldState *world); // lessons.go
    real TotalPopulation(); // models.go
    real FreePopulation(); // models.go
    real SlaveRatio(); // models.go
    real GranaryCapacity(); // models.go
    Int MaxLevyPool(MilitaryDoctrine doc); // models.go
    MilitiaCapability EstimateMilitiaCapability(Str objective); // models.go
    void InitTroopCohorts(); // models.go
    void ReconcileTroopCohorts(); // models.go
    void AddTroopsToCohorts(Int count, Str term, Int yearsServed); // models.go
    void RemoveTroopsProportionally(Int count); // models.go
    void RemoveTroopsForDisband(Int count); // models.go
    Int ShortTermTroopCount(); // models.go
    Int CareerTroopCount(); // models.go
    real AverageServiceYears(); // models.go
    real VeteranCombatBonus(); // models.go
    void QuoteRecruitCost(Int amount, Str term, real *out1, real *out2); // models.go
    OkMsg DrawCiviliansForTroops(Int amount); // models.go
    void ReturnSoldiersToCivilians(Int amount); // models.go
    void HeldPrisonerCounts(Int *out1, real *out2); // models.go
    void EligiblePrisonerCounts(Int *out1, real *out2); // models.go
    void ForeignSlaveCounts(real *out1, real *out2, real *out3); // models.go
    real ForeignSlaveRestiveWeight(); // models.go
    void PrisonerUpkeep(real *out1, real *out2); // models.go
    void ScaleCaptives(Str statusFilter, real factor); // models.go
    void appendCaptiveCohort(CaptiveCohort cohort); // models.go
    void loseToDisease(Int dead); // sickness.go
};

// internal/game/models.go
struct MilitiaCapability {
    real MaxPopFraction;
    real ScopePopK;
    Int MaxTroops;
    real Training;
    real Effectiveness;
    Str Objective;
    Str Summary;

    MilitiaCapability() : MaxPopFraction(0), ScopePopK(0), MaxTroops(0), Training(0), Effectiveness(0), Objective(""), Summary("") {}
};

// Callbacks the front end gives the simulation.
typedef bool (*TransitPromptFn)(Str attackerID, Str targetID, Int troops, bool canGoAround);
typedef bool (*EnvoyPromptFn)(EnvoyProposal p);
typedef Str (*TacticChooserFn)(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports);
typedef void (*PreBattleBriefFn)(Str modifiersSummary, Str navalReport);
typedef Int (*MilitiaPromptFn)(BattleEvent ev, Campaign *camp, MilitiaCapability cap);

// Province specialty kind indices for O(1) cached counts under KALYRIA_COMPACT.
enum {
    PK_BREADBASKET = 0,
    PK_PORT = 1,
    PK_MINING = 2,
    PK_TIMBER = 3,
    PK_FORTRESS = 4,
    PK_STEPPE = 5,
    PK_COUNT = 6
};

// internal/game/provinces.go
struct ProvinceSpec {
    Str ID;
    Str Name;
    Str Kind;
    Str InitialOwner;
    bool IsCapital;
    FixedVec<Str, 10> Neighbors;

    ProvinceSpec() : ID(""), Name(""), Kind(""), InitialOwner(""), IsCapital(false) {}

    Str landmass() const; // provinces.go
};

// internal/game/models.go
struct Tribute {
    Str Overlord; // json:"overlord"
    real Amount; // json:"amount"

    Tribute() : Overlord(""), Amount(0) {}
};

// internal/game/models.go
struct WorldState {
    Int Year; // json:"year"
    Int MaxYears; // json:"max_years"
    Str PlayerID; // json:"player_id"
    Str RulerName; // json:"ruler_name,omitempty"
    Str ClimatePhase; // json:"climate_phase"
    Int ClimateYearsLeft; // json:"climate_years_left"
    NationTable Nations; // json:"nations"
    NationMatrix<Int> Relations; // json:"relations"
    HeapVec<NationPair> Wars; // json:"wars"
    HeapVec<NationPair> TradePacts; // json:"trade_pacts"
    HeapVec<NationPair> Alliances; // json:"alliances"
    NationMap<Tribute> Tributes; // json:"tributes"
    KMap<Int, 16> Truces; // json:"truces"
    KMap<Int, 16> UnderminedAlliances; // json:"undermined_alliances"
    NationMatrix<Int> MilitaryPrisoners; // json:"military_prisoners"
    NationMatrix<real> CivilianCaptives; // json:"civilian_captives"
    NationMatrix<Int> CapturedPriests; // json:"captured_priests,omitempty"
    KMap<Str, 32> ProvinceOwners; // json:"province_owners,omitempty"
    HeapVec<Str> TurnActionsUsed; // json:"turn_actions_used"
    HeapVec<Campaign *> Campaigns; // json:"campaigns"
    HeapVec<Campaign *> ownedCampaigns; // owns all allocated campaigns; freed by sweepCampaigns / ~WorldState
    ChronicleLog Chronicle; // json:"chronicle"
    i64 RNGSeed; // json:"rng_seed"
    Int NextCampaignNum; // json:"next_campaign_num"
    bool GameOver; // json:"game_over"
    bool EndlessMode; // json:"endless_mode"
    Int DeputyYear; // json:"deputy_year,omitempty"
    HeapVec<Str> DeputyLetter; // json:"deputy_letter,omitempty"
    Int RulesVersion; // json:"rules_version,omitempty"
    HeapVec<ReturningArmy> ReturningArmies; // json:"returning_armies,omitempty"
    NationMap<Int> seasonGarrison;
    NationMap<Int> seasonFleet;
    NationMap<Int> seasonCavalry;
    NationMap<Int> seasonChariots;
    NationMap<real> tributePaid;
    NationMap<real> unfitAtHome;
    Int tributeYear;
    NationMap<NationTradeFlow> *annualTrade;
#if defined(KALYRIA_COMPACT)
    unsigned char provKindCache[NATION_COUNT][PK_COUNT];
    bool provCacheDirty;
#endif

#if defined(KALYRIA_COMPACT)
    WorldState() : Year(0), MaxYears(0), PlayerID(""), RulerName(""), ClimatePhase(""), ClimateYearsLeft(0), RNGSeed(0), NextCampaignNum(0), GameOver(false), EndlessMode(false), DeputyYear(0), RulesVersion(0), tributeYear(0), annualTrade(0), provCacheDirty(true) {}
#else
    WorldState() : Year(0), MaxYears(0), PlayerID(""), RulerName(""), ClimatePhase(""), ClimateYearsLeft(0), RNGSeed(0), NextCampaignNum(0), GameOver(false), EndlessMode(false), DeputyYear(0), RulesVersion(0), tributeYear(0), annualTrade(0) {}
#endif
    ~WorldState();
#if defined(KALYRIA_COMPACT)
    void InvalidateProvCache() { provCacheDirty = true; }
    Int ProvinceKindCount(Str nationID, int kindIdx); // provinces.cpp
#endif

    void PrepareAnnualTrade(const NationMap<real> &weatherMap); // economy.go
    void ClearAnnualTrade(); // economy.go
    real settleTribute(Str tribID, real due, real means); // economy.go
    Int HomeTroops(Str nationID); // lessons.go
    void updateCampaignSupplies(RNG *rng, StrList *playerNotes, StrList *worldNews); // logistics.go
    Int canLand(Str srcID, Str dstID, Int troops, Int ships); // marches.go
    void FrontierRoute(Str srcID, Str dstID, RouteInfo *route, Str *province, bool *ok); // marches.go
    void frontierProvince(Str srcID, Str dstID, ProvinceSpec *found, bool *ok); // marches.go
    RouteInfo CampaignRoute(Str srcID, Str dstID, Str objective, Str transitID); // marches.go
    void rulerComesHome(Campaign *c); // marches.go
    void endCampaignsBetween(Str a, Str b, Campaign *keep); // marches.go
    void shortenOldMarches(); // marches.go
    Int TroopsOnRoadHome(Str nationID); // marches.go
    Int CavalryOnRoadHome(Str nationID); // marches.go
    Int ChariotsOnRoadHome(Str nationID); // marches.go
    Int FleetOnRoadHome(Str nationID); // marches.go
    void trimReturningArmies(); // marches.go
    void sendHome(Campaign *c); // marches.go
    void RecallCampaign(Campaign *c); // marches.go
    StrList advanceMarches(List<Campaign *> startOfYear); // marches.go
    void BeginCampaignSeason(); // models.go
    void EndCampaignSeason(); // models.go
    void NoteHomeLosses(Str nationID, Int soldiers, Int ships); // models.go
    void NoteHomeMountedLosses(Str nationID, Int cavalry, Int chariots); // models.go
    Int HomeCavalry(Str nationID); // models.go
    Int CavalryAtHome(Str nationID); // models.go
    Int HomeChariots(Str nationID); // models.go
    Int ChariotsAtHome(Str nationID); // models.go
    Int homeFleet(Str nationID); // models.go
    Int GarrisonAtHome(Str nationID); // models.go
    Int FleetAtHome(Str nationID); // models.go
    void Normalize(); // models.go
    StrList OrderedNationIDs(); // models.go
    Campaign *allocCampaign(); // a zero-valued campaign from the pool (Go: &Campaign{...})
    void sweepCampaigns();     // frees pool slots no longer listed in Campaigns; call only between years
    StrList AliveNationIDs(); // Go: AliveNations(); range over the ids and look each realm up
    bool AtWar(Str a, Str b); // models.go
    bool HasTradePact(Str a, Str b); // models.go
    bool IsAllied(Str a, Str b); // models.go
    void RemoveWar(Str a, Str b); // models.go
    void RemoveTradePact(Str a, Str b); // models.go
    void RemoveAlliance(Str a, Str b); // models.go
    Str TruceKey(Str a, Str b); // models.go
    Int TruceYears(Str a, Str b); // models.go
    void SetTruce(Str a, Str b, Int years); // models.go
    Int AllianceStrain(Str a, Str b); // models.go
    void SetAllianceStrain(Str a, Str b, Int years); // models.go
    StrList EnemiesOf(Str nationID); // models.go
    StrList AlliesOf(Str nationID); // models.go
    StrList TradePartnersOf(Str nationID); // models.go
    void SyncCaptiveMaps(); // models.go
    Int GetMilitaryPrisoners(Str holderID, Str originID); // models.go
    real GetCivilianCaptives(Str holderID, Str originID); // models.go
    Int GetCapturedPriests(Str holderID, Str originID); // models.go
    Int TotalCapturedPriestsOf(Str originID); // models.go
    void CapturePriests(Str holderID, Str originID, Int count); // models.go
    Int ReleaseCapturedPriests(Str holderID, Str originID, Int count); // models.go
    void AddMilitaryPrisoners(Str holderID, Str originID, Int count); // models.go
    void AddCivilianCaptives(Str holderID, Str originID, real amountK); // models.go
    bool CaptureMilitary(Str holderID, Str originID, Int count); // models.go
    bool CaptureCivilians(Str holderID, Str originID, real amountK); // models.go
    void ReleaseMilitaryPrisonersDetailed(Str holderID, Str originID, Int count, Int *total, Int *toArmy, Int *toCivilians); // models.go
    Int ReleaseMilitaryPrisoners(Str holderID, Str originID, Int count); // models.go
    real ReleaseCivilianCaptives(Str holderID, Str originID, real amountK); // models.go
    void EnslaveHeldPrisoners(Str nationID, Int *out1, real *out2); // models.go
    void FreeEligiblePrisoners(Str nationID, Int *out1, real *out2, real *out3); // models.go
    void ManumitEligibleForeignSlaves(Str nationID, real fraction, real *out1, real *out2); // models.go
    ReturnedPrisoners ReturnAllPrisonersBetween(Str aID, Str bID); // models.go
    Int SetRelation(Str a, Str b, Int val); // models.go
    Int AdjustRelation(Str a, Str b, Int delta); // models.go
    void ReconcileCampaignForces(); // models.go
    void DissolveNation(Str nid); // models.go
    void CleanupCollapsedNation(Str nid); // models.go
    bool bordersByLand(ProvinceSpec p, Str nationID); // provinces.go
    void NormalizeProvinces(); // provinces.go
    Str pickBorderProvinceToTransfer(Str attackerID, Str defenderID); // provinces.go
    Str TransferBorderProvince(Str attackerID, Str defenderID); // provinces.go
    void conquerProvinceSpec(Campaign *c, ProvinceSpec *out1, bool *out2); // provinces.go
    Str conquerProvince(Campaign *c); // provinces.go
    SMap<Int, 8> ProvinceCountsByKind(Str nationID); // provinces.go
    List<ProvinceSpec> ProvincesSpecControlledBy(Str nationID); // provinces.go
    StrList ProvincesControlledBy(Str nationID); // provinces.go
    void campaignSickness(StrList *player, StrList *news); // sickness.go
    void battleFought(Campaign *c); // sickness.go
    Int plagueInTheRanks(Nation *n, real share); // sickness.go
};

// internal/game/models.go
struct ReturnedPrisoners {
    Int MilToA;
    Int MilToAArm;
    Int MilToACiv;
    Int MilToB;
    Int MilToBArm;
    Int MilToBCiv;
    real CivToA;
    real CivToB;
    Int PriestsToA;
    Int PriestsToB;

    ReturnedPrisoners() : MilToA(0), MilToAArm(0), MilToACiv(0), MilToB(0), MilToBArm(0), MilToBCiv(0), CivToA(0), CivToB(0), PriestsToA(0), PriestsToB(0) {}
};

// internal/game/religion.go
struct ReligionSpec {
    Str ID;
    Str ParentID;
    Str Name;
    Str ShortName;
    Str PriesthoodTitle;
    bool Monotheistic;
    bool Intolerant;
    bool UrgesConquest;
    Str ScholarRelation;
    bool OpposesMedicine;
    real BattleFervor;
    real SeasonalBelief;
    real DonationRate;
    real ConversionPower;
    real Zeal;
    Str Description;

    ReligionSpec() : ID(""), ParentID(""), Name(""), ShortName(""), PriesthoodTitle(""), Monotheistic(false), Intolerant(false), UrgesConquest(false), ScholarRelation(""), OpposesMedicine(false), BattleFervor(0), SeasonalBelief(0), DonationRate(0), ConversionPower(0), Zeal(0), Description("") {}
};

// internal/game/sickness.go
struct campRisk {
    real low;
    real high;
    real outbreak;
    real laidUp;

    campRisk() : low(0), high(0), outbreak(0), laidUp(0) {}
};

// internal/game/simulation.go
struct YearSummary {
    Int Year;
    Str ClimateAnnouncement;
    StrList DeputyReport;
    StrList PlayerNotes;
    StrList BattleNotes;
    StrList WorldNews;
    List<BattleResult> BattleResults;

    YearSummary() : Year(0), ClimateAnnouncement("") {}
};

// internal/game/simulation.go
struct SimulateOptions {
    bool (*VisitPrompt)(BattleEvent ev, Campaign *camp);
    TacticChooserFn TacticChooser;
    bool (*PostVisitStay)(Campaign *camp);
    bool DeputyAlreadyRan;
    void (*BattleAnnounce)(BattleEvent ev, Campaign *camp);
    void (*BattleStart)(BattleEvent ev);
    void (*BattleEnd)(BattleResult result);
    PreBattleBriefFn PreBattleBrief;
    TransitPromptFn TransitPrompt;
    MilitiaPromptFn MilitiaPrompt;
    EnvoyPromptFn EnvoyPrompt;

    SimulateOptions() : VisitPrompt(0), TacticChooser(0), PostVisitStay(0), DeputyAlreadyRan(false), BattleAnnounce(0), BattleStart(0), BattleEnd(0), PreBattleBrief(0), TransitPrompt(0), MilitiaPrompt(0), EnvoyPrompt(0) {}
};

// internal/game/simulation.go
struct OfficerCandidate {
    Str Name;
    Str RoleTrait;
    Int Competence;

    OfficerCandidate() : Name(""), RoleTrait(""), Competence(0) {}
};

// internal/game/simulation.go
struct PeaceEvaluation {
    real Score;
    real WhiteScore;
    real MilitaryFactor;
    real ExhaustionFactor;
    real PrestigeFactor;
    real RelationFactor;
    real IndemnityBonus;
    real RequiredIndemnity;
    real DemandIndemnity;
    real DemandTribute;
    StrList Reasons;

    PeaceEvaluation() : Score(0), WhiteScore(0), MilitaryFactor(0), ExhaustionFactor(0), PrestigeFactor(0), RelationFactor(0), IndemnityBonus(0), RequiredIndemnity(0), DemandIndemnity(0), DemandTribute(0) {}
};

// internal/game/simulation.go
struct PrisonerExchangeModeMeta {
    Str ID;
    Str Name;
    Str Desc;

    PrisonerExchangeModeMeta() : ID(""), Name(""), Desc("") {}
};

// internal/game/simulation.go
struct PrisonerExchangeEval {
    bool Possible;
    bool Accepted;
    Int MilToPlayer;
    Int MilToTarget;
    real CivToPlayer;
    real CivToTarget;
    Int PriestsToPlayer;
    Int PriestsToTarget;
    real RansomCoin;
    real PlayerPaysCoin;
    Str Reason;

    PrisonerExchangeEval() : Possible(false), Accepted(false), MilToPlayer(0), MilToTarget(0), CivToPlayer(0), CivToTarget(0), PriestsToPlayer(0), PriestsToTarget(0), RansomCoin(0), PlayerPaysCoin(0), Reason("") {}
};

// internal/game/works.go
struct WorkCommissionQuote {
    Str Kind;
    Str Label;
    Str EffectNote;
    real CoinCost;
    real TimberCost;
    real OreCost;
    bool ImportedTimber;
    bool ImportedOre;
    real Gain;
    real PrestigeGain;
    real SoilGain;
    Str CostText;

    WorkCommissionQuote() : Kind(""), Label(""), EffectNote(""), CoinCost(0), TimberCost(0), OreCost(0), ImportedTimber(false), ImportedOre(false), Gain(0), PrestigeGain(0), SoilGain(0), CostText("") {}
};

// internal/game/works.go
struct WorksHelp {
    Str Text; // json:"text"
    Str Size; // json:"size"
    real gain;

    WorksHelp() : Text(""), Size(""), gain(0) {}
};

// internal/game/works.go
struct WorksNetworkItem {
    Str ID; // json:"id"
    Str Name; // json:"name"
    real Extent; // json:"extent"
    Str Note; // json:"note"
    Str CommissionCost; // json:"commission_cost,omitempty"

    WorksNetworkItem() : ID(""), Name(""), Extent(0), Note(""), CommissionCost("") {}
};

// internal/game/works.go
struct WorksReport {
    Str Tone; // json:"tone"
    Str State; // json:"state"
    Str Weighs; // json:"weighs"
    Str Highlight; // json:"highlight,omitempty"
    Str Breakdown; // json:"breakdown,omitempty"
    List<WorksNetworkItem> Networks; // json:"networks,omitempty"
    List<WorksHelp> Help; // json:"help,omitempty"
    SMap<Str, 8> Stances; // json:"stances"
    real RepairCoin; // json:"repair_coin"
    Str RepairNote; // json:"repair_note"

    WorksReport() : Tone(""), State(""), Weighs(""), Highlight(""), Breakdown(""), RepairCoin(0), RepairNote("") {}

    void stanceHints(WorldState *world, Nation *n, real now, real surplus); // works.go
};

// internal/game/world_data.go
struct RouteInfo {
    Int Distance;
    Str Terrain;
    Str Route;
    StrList TransitIDs;
    StrList Path;
    bool NeedsSea;

    RouteInfo() : Distance(0), Terrain(""), Route(""), NeedsSea(false) {}
};

#endif
