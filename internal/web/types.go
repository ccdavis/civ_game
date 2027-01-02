package web

import (
	"kalyria/internal/art"
	"kalyria/internal/chronicle"
	"kalyria/internal/game"
)

// PictureDTO says where a picture is to be had and what it shows, for those who cannot see it.
type PictureDTO struct {
	Src string `json:"src"`
	Alt string `json:"alt"`
}

// Feedback holds the result message of the most recent user action.
type Feedback struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// UIState is the complete snapshot returned by /api/state and action endpoints.
type UIState struct {
	Phase     string      `json:"phase"`                // login, title, council, field_camp, prompt, summary, gameover
	GameID    string      `json:"game_id,omitempty"`    // of the game this is the state of
	Account   *AccountDTO `json:"account,omitempty"`    // on the title only
	Games     []GameDTO   `json:"games,omitempty"`      // on the title only: the player's saved games
	LinkEmail string      `json:"link_email,omitempty"` // on the login: whom the sign-in link just opened is for
	// CanSaveFile is whether a copy may be saved for the terminal game, which it may only at home.
	CanSaveFile bool            `json:"can_save_file,omitempty"`
	WorldMeta   *WorldMeta      `json:"world_meta,omitempty"`
	Player      *PlayerSnapshot `json:"player,omitempty"`
	Nations     []NationReport  `json:"nations,omitempty"`
	Chronicle   []string        `json:"chronicle,omitempty"`
	// Pictures are the scenes that may be shown now, by name: "city", "muster" and so on.
	Pictures         map[string]PictureDTO   `json:"pictures,omitempty"`
	Briefing         []chronicle.BriefItem   `json:"briefing,omitempty"`
	EndYearWarnings  []chronicle.WarningItem `json:"end_year_warnings,omitempty"`
	BattleDispatches []BattleDispatchDTO     `json:"battle_dispatches,omitempty"`
	Epitaph          *chronicle.Epitaph      `json:"epitaph,omitempty"`
	DeputyReport     []string                `json:"deputy_report,omitempty"`
	PendingPrompt    *PromptPayload          `json:"pending_prompt,omitempty"`
	LastSummary      *SummaryDTO             `json:"last_summary,omitempty"`
	Feedback         *Feedback               `json:"feedback,omitempty"`
	Catalogs         *CatalogsDTO            `json:"catalogs,omitempty"`
}

// BattleDispatchDTO announces the immediate outcome of a player-involved battle that just ended
// during the campaigning season (victory/defeat banner, casualties, morale, and battle artwork).
type BattleDispatchDTO struct {
	Title        string                 `json:"title"`
	Outcome      string                 `json:"outcome"` // won, lost, draw
	Overwhelming bool                   `json:"overwhelming,omitempty"`
	Summary      string                 `json:"summary"`
	NavalReport  string                 `json:"naval_report,omitempty"`
	RoundsFought int                    `json:"rounds_fought"`
	Terrain      string                 `json:"terrain"`
	Chart        *chronicle.BattleChart `json:"chart,omitempty"`
	PictureKey   string                 `json:"picture_key,omitempty"`
}

// AccountDTO is the player whose games these are.
type AccountDTO struct {
	Email     string `json:"email"` // empty when the game is played without signing in
	RulerName string `json:"ruler_name"`
}

// GameDTO is one line of the list of saved games.
type GameDTO struct {
	ID        string `json:"id"`
	RulerName string `json:"ruler_name"`
	Realm     string `json:"realm"`
	Year      int    `json:"year"`
	MaxYears  int    `json:"max_years"` // 0 when the player rules on without end
	Over      bool   `json:"over"`
	Outcome   string `json:"outcome,omitempty"`
	Updated   int64  `json:"updated"` // seconds since 1970
}

// WorldMeta holds top-level world state metadata.
type WorldMeta struct {
	Year          int    `json:"year"`
	MaxYears      int    `json:"max_years"`
	PlayerID      string `json:"player_id"`
	RulerName     string `json:"ruler_name,omitempty"`
	ClimatePhase  string `json:"climate_phase"`
	RulerLocation string `json:"ruler_location"`
	GameOver      bool   `json:"game_over"`
	EndlessMode   bool   `json:"endless_mode"`
	MapVersion    int    `json:"map_version"`
}

// CampaignDTO describes an active campaign for UI display.
type CampaignDTO struct {
	ID                string  `json:"id"`
	AttackerID        string  `json:"attacker_id"`
	AttackerName      string  `json:"attacker_name"`
	DefenderID        string  `json:"defender_id"`
	DefenderName      string  `json:"defender_name"`
	Objective         string  `json:"objective"`
	ObjectiveLabel    string  `json:"objective_label"`
	TroopsCommitted   int     `json:"troops_committed"`
	CavalryCommitted  int     `json:"cavalry_committed,omitempty"`
	ChariotsCommitted int     `json:"chariots_committed,omitempty"`
	FleetCommitted    int     `json:"fleet_committed"`
	Progress          float64 `json:"progress"`
	DistanceYears     int     `json:"distance_years"`
	Terrain           string  `json:"terrain"`
	RulerPresent      bool    `json:"ruler_present"`
	GeneralName       string  `json:"general_name"`
	DeadOfSickness    int     `json:"dead_of_sickness"`
	MarchYearsLeft    int     `json:"march_years_left"` // above zero: still on the road, no battle yet
	SupplyLevel       float64 `json:"supply_level"`
	SupplyMode        string  `json:"supply_mode"`
}

// ReturningArmyDTO is a force of the player's on the road home from a distant campaign.
type ReturningArmyDTO struct {
	From      string `json:"from"`
	Troops    int    `json:"troops"`
	Cavalry   int    `json:"cavalry,omitempty"`
	Chariots  int    `json:"chariots,omitempty"`
	Fleet     int    `json:"fleet"`
	YearsLeft int    `json:"years_left"`
}

// FaithShareDTO represents a religion's share inside a nation.
type FaithShareDTO struct {
	ReligionID string  `json:"religion_id"`
	Name       string  `json:"name"`
	ShortName  string  `json:"short_name"`
	SharePct   float64 `json:"share_pct"`
	IsState    bool    `json:"is_state"`
	Adoptable  bool    `json:"adoptable"`
}

// CaptivePriestHolderDTO notes a foreign realm holding some of your priests.
type CaptivePriestHolderDTO struct {
	NationID   string `json:"nation_id"`
	NationName string `json:"nation_name"`
	Count      int    `json:"count"`
}

// ProvinceInfoDTO describes one controlled province and its geographic specialty.
type ProvinceInfoDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	KindLabel string `json:"kind_label"`
}

// PlayerSnapshot contains the full visual dashboard and council state for the player's nation.
type PlayerSnapshot struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	ShortName          string              `json:"short_name"`
	Capital            string              `json:"capital"`
	CurrencyName       string              `json:"currency_name"`
	RegionDesc         string              `json:"region_desc"`
	SocietyDesc        string              `json:"society_desc"`
	Color              game.NationMapColor `json:"color"`
	Alive              bool                `json:"alive"`
	IsCoastal          bool                `json:"is_coastal"`
	IsIsland           bool                `json:"is_island"`
	Provinces          int                 `json:"provinces"`
	ProvinceNames      []string            `json:"province_names"`
	ProvinceDetails    []ProvinceInfoDTO   `json:"province_details,omitempty"`
	LastWeather        string              `json:"last_weather"`
	RulerLocation      string              `json:"ruler_location"`
	RulerLocationLabel string              `json:"ruler_location_label"`
	RulerCampaign      *CampaignDTO        `json:"ruler_campaign,omitempty"`

	// Treasury & Coin
	Treasury    float64 `json:"treasury"`
	LastCoinNet float64 `json:"last_coin_net"`
	CoinPurity  float64 `json:"coin_purity"`
	GrainPriceK float64 `json:"grain_price_k"`

	// Grain & Food Balance
	GrainStores       float64 `json:"grain_stores"`
	GranaryCapacity   float64 `json:"granary_capacity"`
	Granaries         int     `json:"granaries"`
	MaxGranaries      int     `json:"max_granaries"`
	GranaryBuildCoin  float64 `json:"granary_build_coin"`
	GranaryBuildGain  float64 `json:"granary_build_gain"`
	GrainSoldThisYear float64 `json:"grain_sold_this_year"`
	GrainSell20Coin   float64 `json:"grain_sell_20_coin"`
	GrainSell40Coin   float64 `json:"grain_sell_40_coin"`
	GrainSell80Coin   float64 `json:"grain_sell_80_coin"`
	GrainMarketNote   string  `json:"grain_market_note,omitempty"`
	LastGrainNet      float64 `json:"last_grain_net"`
	GrainHarvest      float64 `json:"grain_harvest"`
	GrainTradeSea     float64 `json:"grain_trade_sea"`
	GrainTradePacts   float64 `json:"grain_trade_pacts"`
	GrainTradeCoin    float64 `json:"grain_trade_coin"`
	GrainFisheries    float64 `json:"grain_fisheries"`
	GrainPopNeed      float64 `json:"grain_pop_need"`
	GrainArmyNeed     float64 `json:"grain_army_need"`
	GrainPrisNeed     float64 `json:"grain_pris_need"`
	GrainTotalNeed    float64 `json:"grain_total_need"`
	GrainEstNet       float64 `json:"grain_est_net"`
	WarDisruptPct     float64 `json:"war_disrupt_pct"`

	// Greer Civic & Ecological Balance
	SoilFertility       float64          `json:"soil_fertility"`
	Forests             float64          `json:"forests"`
	MineReserves        float64          `json:"mine_reserves"`
	VirginLand          float64          `json:"virgin_land"`
	CapitalLevel        float64          `json:"capital_level"`
	Roads               float64          `json:"roads"`
	Canals              float64          `json:"canals"`
	Aqueducts           float64          `json:"aqueducts"`
	Harbors             float64          `json:"harbors"`
	AqueductCoveragePct float64          `json:"aqueduct_coverage_pct"`
	Waste               float64          `json:"waste"`
	LastProduction      float64          `json:"last_production"`
	LastMaintenance     float64          `json:"last_maintenance"`
	LastSurplus         float64          `json:"last_surplus"`
	EstProduction       float64          `json:"est_production"`
	EstMaintenance      float64          `json:"est_maintenance"`
	Works               game.WorksReport `json:"works"`
	EstSurplus          float64          `json:"est_surplus"`
	OutAgrarian         float64          `json:"out_agrarian"`
	OutCraft            float64          `json:"out_craft"`
	OutCapital          float64          `json:"out_capital"`
	OutTrade            float64          `json:"out_trade"`
	StabMult            float64          `json:"stab_mult"`
	MaintBase           float64          `json:"maint_base"`
	MaintComplexity     float64          `json:"maint_complexity"`
	MaintMilitary       float64          `json:"maint_military"`
	MaintPopStrain      float64          `json:"maint_pop_strain"`
	DepletionOverheadPc float64          `json:"depletion_overhead_pct"`
	CrisisStreak        int              `json:"crisis_streak"`
	CollapseStage       int              `json:"collapse_stage"`
	CollapseStageLabel  string           `json:"collapse_stage_label"`

	// Demographics & Social Structure
	TotalPop           float64 `json:"total_pop"`
	Smallholders       float64 `json:"smallholders"`
	UrbanFree          float64 `json:"urban_free"`
	Slaves             float64 `json:"slaves"`
	SlaveRatioPct      float64 `json:"slave_ratio_pct"`
	EstateSharePct     float64 `json:"estate_share_pct"`
	MonetizationPct    float64 `json:"monetization_pct"`
	Stability          float64 `json:"stability"`
	SlaveUnrest        float64 `json:"slave_unrest"`
	AssimilationUnrest float64 `json:"assimilation_unrest"`
	Prestige           float64 `json:"prestige"`
	LastBirthsK        float64 `json:"last_births_k"`
	LastDeathsK        float64 `json:"last_deaths_k"`

	// Captives & Prisoners
	HeldMilPrisoners   int     `json:"held_mil_prisoners"`
	HeldCivPrisonersK  float64 `json:"held_civ_prisoners_k"`
	EligMilPrisoners   int     `json:"elig_mil_prisoners"`
	EligCivPrisonersK  float64 `json:"elig_civ_prisoners_k"`
	PrisonerCoinUpkeep float64 `json:"prisoner_coin_upkeep"`
	PrisonerGrainUpk   float64 `json:"prisoner_grain_upkeep"`
	ForeignSlavesK     float64 `json:"foreign_slaves_k"`
	RestiveSlavesK     float64 `json:"restive_slaves_k"`
	EligSlavesFreeK    float64 `json:"elig_slaves_free_k"`

	// Policies & Tech
	Policy           game.PolicyState `json:"policy"`
	Tech             game.TechState   `json:"tech"`
	SlaveTechDragPct float64          `json:"slave_tech_drag_pct"`
	RelTechNote      string           `json:"rel_tech_note"`
	RelTechMult      float64          `json:"rel_tech_mult"`

	// Military
	DoctrineID          string                 `json:"doctrine_id"`
	DoctrineName        string                 `json:"doctrine_name"`
	ReformTargetID      string                 `json:"reform_target_id"`
	ReformTargetName    string                 `json:"reform_target_name"`
	ReformYearsLeft     int                    `json:"reform_years_left"`
	StandingTroops      int                    `json:"standing_troops"`
	MaxLevyPool         int                    `json:"max_levy_pool"`
	SustainableTroops   int                    `json:"sustainable_troops"`
	DeployedTroops      int                    `json:"deployed_troops"`
	HomeTroops          int                    `json:"home_troops"`
	FastCavalry         int                    `json:"fast_cavalry"`
	MaxFastCavalry      int                    `json:"max_fast_cavalry"`
	HomeCavalry         int                    `json:"home_cavalry"`
	DeployedCavalry     int                    `json:"deployed_cavalry"`
	CavalryCoinPer1K    float64                `json:"cavalry_coin_per_1k"`
	CavalryGrainPer1K   float64                `json:"cavalry_grain_per_1k"`
	HasHorseTrade       bool                   `json:"has_horse_trade"`
	Chariots            int                    `json:"chariots"`
	MaxChariots         int                    `json:"max_chariots"`
	HomeChariots        int                    `json:"home_chariots"`
	DeployedChariots    int                    `json:"deployed_chariots"`
	DeployedFleet       int                    `json:"deployed_fleet"`
	HomeFleet           int                    `json:"home_fleet"`
	SoldiersPerShip     int                    `json:"soldiers_per_ship"`
	ArmyTraining        float64                `json:"army_training"`
	DrillCeiling        float64                `json:"drill_ceiling"`
	Fleet               int                    `json:"fleet"`
	Fortifications      float64                `json:"fortifications"`
	ServiceTerm         string                 `json:"service_term"`
	ShortTermTroops     int                    `json:"short_term_troops"`
	CareerTroops        int                    `json:"career_troops"`
	AvgServiceYears     float64                `json:"avg_service_years"`
	VeteranBonusPct     float64                `json:"veteran_bonus_pct"`
	LastShortTermMuster int                    `json:"last_short_term_muster"`
	LastCareerRetired   int                    `json:"last_career_retired"`
	RecruitCoinPer1K    float64                `json:"recruit_coin_per_1k"`
	RecruitGrainPer1K   float64                `json:"recruit_grain_per_1k"`
	UpkeepCoinPer1K     float64                `json:"upkeep_coin_per_1k"`
	UpkeepGrainPer1K    float64                `json:"upkeep_grain_per_1k"`
	MilitiaTroops       int                    `json:"militia_troops"`
	MilitiaRaised       bool                   `json:"militia_raised"`
	MilitiaThreatObj    string                 `json:"militia_threat_obj"`
	MilitiaCapProvince  game.MilitiaCapability `json:"militia_cap_province"`
	MilitiaCapCapital   game.MilitiaCapability `json:"militia_cap_capital"`
	General             game.General           `json:"general"`
	Deputy              game.Deputy            `json:"deputy"`
	ReturningTroops     int                    `json:"returning_troops"` // on the road home from distant campaigns
	ReturningArmies     []ReturningArmyDTO     `json:"returning_armies,omitempty"`
	MyCampaigns         []CampaignDTO          `json:"my_campaigns"`
	IncomingCampaigns   []CampaignDTO          `json:"incoming_campaigns"`
	BlockadeSeverityPct float64                `json:"blockade_severity_pct"`
	BlockaderName       string                 `json:"blockader_name,omitempty"`
	BlockaderFleet      int                    `json:"blockader_fleet,omitempty"`
	BlockadeShipsNeeded int                    `json:"blockade_ships_needed,omitempty"`
	BlockadeSortieOdds  string                 `json:"blockade_sortie_odds,omitempty"`

	// Religion
	StateReligionID        string                   `json:"state_religion_id"`
	StateReligionName      string                   `json:"state_religion_name"`
	StateReligionShort     string                   `json:"state_religion_short"`
	StateReligionDesc      string                   `json:"state_religion_desc"`
	Monotheistic           bool                     `json:"monotheistic"`
	Intolerant             bool                     `json:"intolerant"`
	ScholarRelation        string                   `json:"scholar_relation"`
	BattleFervorPct        float64                  `json:"battle_fervor_pct"`
	SeasonalBeliefPct      float64                  `json:"seasonal_belief_pct"`
	PriesthoodName         string                   `json:"priesthood_name"`
	ReligiousPolicy        string                   `json:"religious_policy"`
	PatronizeCost          float64                  `json:"patronize_cost"`
	PriesthoodInfluence    float64                  `json:"priesthood_influence"`
	PriesthoodSatisfaction float64                  `json:"priesthood_satisfaction"`
	TempleNetwork          float64                  `json:"temple_network"`
	TempleWealth           float64                  `json:"temple_wealth"`
	LastPopularOfferings   float64                  `json:"last_popular_offerings"`
	RitesHeldThisYear      bool                     `json:"rites_held_this_year"`
	PendingRequest         *game.ReligiousRequest   `json:"pending_request,omitempty"`
	FaithShares            []FaithShareDTO          `json:"faith_shares"`
	CaptivePriestsTotal    int                      `json:"captive_priests_total"`
	CaptivePriestsHolders  []CaptivePriestHolderDTO `json:"captive_priests_holders,omitempty"`

	// Turn action flags
	TurnActionsUsed []string `json:"turn_actions_used"`
}

// TransitOptionDTO describes one possible transit route to reach a non-adjacent nation.
type TransitOptionDTO struct {
	TransitID   string `json:"transit_id"`
	TransitName string `json:"transit_name"`
	Route       string `json:"route"`
	Terrain     string `json:"terrain"`
	Distance    int    `json:"distance"`
	NeedsSea    bool   `json:"needs_sea"`
	WillAllow   bool   `json:"will_allow"`
	Reason      string `json:"reason"`
}

// CovertOpEvalDTO describes one covert operation's live odds against a target.
type CovertOpEvalDTO struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Desc            string   `json:"desc"`
	Cost            float64  `json:"cost"`
	SuccessPct      float64  `json:"success_pct"`
	DetectSuccessPc float64  `json:"detect_success_pct"`
	DetectFailPct   float64  `json:"detect_fail_pct"`
	Available       bool     `json:"available"`
	UnavailableNote string   `json:"unavailable_note,omitempty"`
	Factors         []string `json:"factors,omitempty"`
}

// ThirdPartyDTO describes an eligible third party for undermine_alliance.
type ThirdPartyDTO struct {
	NationID   string  `json:"nation_id"`
	NationName string  `json:"nation_name"`
	TieLabel   string  `json:"tie_label"`
	MutualRel  int     `json:"mutual_rel"`
	Stability  float64 `json:"stability"`
	StrainYrs  int     `json:"strain_yrs"`
}

// PrisonerModeEvalDTO describes one prisoner exchange / ransom option against a target.
type PrisonerModeEvalDTO struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Desc            string  `json:"desc"`
	Possible        bool    `json:"possible"`
	Accepted        bool    `json:"accepted"`
	RansomCoin      float64 `json:"ransom_coin"`
	PlayerPaysCoin  float64 `json:"player_pays_coin"`
	MilToPlayer     int     `json:"mil_to_player"`
	MilToTarget     int     `json:"mil_to_target"`
	CivToPlayer     float64 `json:"civ_to_player"`
	CivToTarget     float64 `json:"civ_to_target"`
	PriestsToPlayer int     `json:"priests_to_player"`
	PriestsToTarget int     `json:"priests_to_target"`
}

// NationReport provides a rich comparative & diplomatic report on any realm in Kalyria.
type NationReport struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	ShortName     string              `json:"short_name"`
	Capital       string              `json:"capital"`
	CurrencyName  string              `json:"currency_name"`
	RegionDesc    string              `json:"region_desc"`
	SocietyDesc   string              `json:"society_desc"`
	Color         game.NationMapColor `json:"color"`
	IsPlayer      bool                `json:"is_player"`
	Alive         bool                `json:"alive"`
	ConqueredBy   string              `json:"conquered_by,omitempty"` // short name of the realm that conquered it
	IsCoastal     bool                `json:"is_coastal"`
	Provinces     int                 `json:"provinces"`
	ProvinceNames []string            `json:"province_names"`

	// Core stats for visual bars / comparisons
	TotalPop        float64 `json:"total_pop"`
	Smallholders    float64 `json:"smallholders"`
	UrbanFree       float64 `json:"urban_free"`
	Slaves          float64 `json:"slaves"`
	SlaveRatioPct   float64 `json:"slave_ratio_pct"`
	Treasury        float64 `json:"treasury"`
	LastCoinNet     float64 `json:"last_coin_net"`
	GrainStores     float64 `json:"grain_stores"`
	GranaryCapacity float64 `json:"granary_capacity"`
	GrainEstNet     float64 `json:"grain_est_net"`
	CapitalLevel    float64 `json:"capital_level"`
	LastProduction  float64 `json:"last_production"`
	LastMaintenance float64 `json:"last_maintenance"`
	LastSurplus     float64 `json:"last_surplus"`
	SoilFertility   float64 `json:"soil_fertility"`
	Forests         float64 `json:"forests"`
	MineReserves    float64 `json:"mine_reserves"`
	CollapseStage   int     `json:"collapse_stage"`
	CollapseLabel   string  `json:"collapse_label"`
	Stability       float64 `json:"stability"`
	SlaveUnrest     float64 `json:"slave_unrest"`
	Prestige        float64 `json:"prestige"`
	StandingTroops  int     `json:"standing_troops"`
	FastCavalry     int     `json:"fast_cavalry"`
	Chariots        int     `json:"chariots"`
	Fleet           int     `json:"fleet"`
	Fortifications  float64 `json:"fortifications"`
	ArmyTraining    float64 `json:"army_training"`
	DoctrineID      string  `json:"doctrine_id"`
	DoctrineName    string  `json:"doctrine_name"`
	Friendliness    int     `json:"friendliness"`
	Warlikeness     int     `json:"warlikeness"`
	Industriousness int     `json:"industriousness"`
	Guile           int     `json:"guile"` // shown as Cunning
	Attractiveness  int     `json:"attractiveness"`

	// Faith
	FaithName              string  `json:"faith_name"`
	FaithShortName         string  `json:"faith_short_name"`
	FaithRelation          string  `json:"faith_relation"` // Same Faith, Sister Branch, Rival Faith
	PriesthoodName         string  `json:"priesthood_name"`
	PriesthoodInfluence    float64 `json:"priesthood_influence"`
	PriesthoodSatisfaction float64 `json:"priesthood_satisfaction"`
	TempleNetwork          float64 `json:"temple_network"`
	TempleWealth           float64 `json:"temple_wealth"`

	// Diplomatic relationship with Player
	Relation       int      `json:"relation"`
	AtWar          bool     `json:"at_war"`
	HasTrade       bool     `json:"has_trade"`
	TradeGrainFlow float64  `json:"trade_grain_flow"`
	TradeMerchCoin float64  `json:"trade_merch_coin"`
	TradeGrainCoin float64  `json:"trade_grain_coin"`
	TradeNetCoin   float64  `json:"trade_net_coin"`
	TradeSummary   string   `json:"trade_summary,omitempty"`
	TradeShortTag  string   `json:"trade_short_tag,omitempty"`
	GrainSituation string   `json:"grain_situation,omitempty"`
	IsAllied       bool     `json:"is_allied"`
	TruceYears    int      `json:"truce_years"`
	IsTributary   bool     `json:"is_tributary"`
	TributeAmount float64  `json:"tribute_amount"`
	WarsWith      []string `json:"wars_with"`
	AlliesWith    []string `json:"allies_with"`

	// How many attacks in a row this realm has lost against the player (3 or more: it is holding back).
	FailedAttacksOnUs int `json:"failed_attacks_on_us"`
	// Faith as it bears on war and envoys: how many in every hundred of their people follow our
	// state faith, how many of ours follow theirs, and how much their state leans on its temples.
	OurFaithThere  float64 `json:"our_faith_there"`
	TheirFaithHere float64 `json:"their_faith_here"`
	TempleSway     float64 `json:"temple_sway"`

	// Route & Military Reach
	IsDirectNeighbor bool   `json:"is_direct_neighbor"`
	RouteDesc        string `json:"route_desc"`
	RouteKind        string `json:"route_kind"`
	RouteTerrain     string `json:"route_terrain"`
	RouteDistance    int    `json:"route_distance"`
	RouteNeedsSea    bool   `json:"route_needs_sea"`
	// A province they hold that our army can walk to, though their homeland is overseas or beyond
	// another realm. Raids and seizures go there; empty when there is none.
	FrontierProvince string             `json:"frontier_province,omitempty"`
	FrontierTerrain  string             `json:"frontier_terrain,omitempty"`
	MilitiaBorder    int                `json:"militia_border"`  // home militia they can raise to defend a province
	MilitiaCapital   int                `json:"militia_capital"` // home militia they can raise to defend the capital
	TransitOptions   []TransitOptionDTO `json:"transit_options,omitempty"`

	// Captives
	PlayerHoldsMil     int     `json:"player_holds_mil"`
	TargetHoldsMil     int     `json:"target_holds_mil"`
	PlayerHoldsCiv     float64 `json:"player_holds_civ"`
	TargetHoldsCiv     float64 `json:"target_holds_civ"`
	PlayerHoldsPriests int     `json:"player_holds_priests"`
	TargetHoldsPriests int     `json:"target_holds_priests"`
	HasCaptives        bool    `json:"has_captives"`

	// Interactive Evaluations (when not player & alive)
	GiftUsed      bool                  `json:"gift_used"`
	CovertUsed    bool                  `json:"covert_used"`
	ExchangeUsed  bool                  `json:"exchange_used"`
	PeaceEval     *game.PeaceEvaluation `json:"peace_eval,omitempty"`
	CovertOps     []CovertOpEvalDTO     `json:"covert_ops,omitempty"`
	ThirdParties  []ThirdPartyDTO       `json:"third_parties,omitempty"`
	PrisonerModes []PrisonerModeEvalDTO `json:"prisoner_modes,omitempty"`
}

// PromptPayload describes an interactive mid-year prompt awaiting player input.
type PromptPayload struct {
	picture     art.Picture // the scene to show with it
	Kind        string      `json:"kind"`             // transit, militia, visit, tactic, post_visit, envoy
	Season      string      `json:"season,omitempty"` // spring or summer
	Title       string      `json:"title"`
	Description string      `json:"description"`
	// Envoy proposals (kind "envoy"): what is proposed, and what accepting and refusing are called.
	EnvoyKind   string   `json:"envoy_kind,omitempty"` // peace, trade, alliance, ransom
	AcceptLabel string   `json:"accept_label,omitempty"`
	RefuseLabel string   `json:"refuse_label,omitempty"`
	Alerts      []string `json:"alerts,omitempty"`
	Briefing    []string `json:"briefing,omitempty"`

	// Transit fields
	AttackerName string `json:"attacker_name,omitempty"`
	TargetName   string `json:"target_name,omitempty"`
	Troops       int    `json:"troops,omitempty"`
	CanGoAround  bool   `json:"can_go_around,omitempty"`

	// Militia fields
	MilitiaMax      int    `json:"militia_max,omitempty"`
	MilitiaSummary  string `json:"militia_summary,omitempty"`
	RegularGarrison int    `json:"regular_garrison,omitempty"`
	ObjectiveLabel  string `json:"objective_label,omitempty"`

	// Visit fields
	IsSurprise     bool   `json:"is_surprise,omitempty"`
	DistantWarning string `json:"distant_warning,omitempty"`

	// Tactic fields
	RoundNum       int                      `json:"round_num,omitempty"`
	Terrain        string                   `json:"terrain,omitempty"`
	Me             *game.BattleSideState    `json:"me,omitempty"`
	Enemy          *game.BattleSideState    `json:"enemy,omitempty"`
	IsMilitiaForce bool                     `json:"is_militia_force,omitempty"`
	Chart          *chronicle.BattleChart   `json:"chart,omitempty"`       // also on "post_visit", for the battle just over
	AwayTroops     int                      `json:"away_troops,omitempty"` // player's soldiers who cannot reach a home-defence battle
	PrevReports    []game.BattleRoundReport `json:"prev_reports,omitempty"`
	AdviceHeader   string                   `json:"advice_header,omitempty"`
	AdviceText     string                   `json:"advice_text,omitempty"`
	AdvisedTactic  string                   `json:"advised_tactic,omitempty"`
	Tactics        []TacticOptionDTO        `json:"tactics,omitempty"`
}

// TacticOptionDTO represents a selectable battlefield tactic.
type TacticOptionDTO struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Hint    string `json:"hint"`
	Advised bool   `json:"advised"`
}

// SummaryDTO wraps YearSummary for the web chronicle view.
type SummaryDTO struct {
	Year                int                 `json:"year"`
	ClimateAnnouncement string              `json:"climate_announcement"`
	DeputyReport        []string            `json:"deputy_report"`
	BattleResults       []game.BattleResult `json:"battle_results"`
	BattleNotes         []string            `json:"battle_notes"`
	PlayerNotes         []string            `json:"player_notes"`
	WorldNews           []string            `json:"world_news"`
	Story               *chronicle.Story    `json:"story,omitempty"`
}

// SetupNationDTO summarizes a playable realm on the New Chronicle setup screen.
type SetupNationDTO struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	ShortName       string              `json:"short_name"`
	Capital         string              `json:"capital"`
	CurrencyName    string              `json:"currency_name"`
	RegionDesc      string              `json:"region_desc"`
	SocietyDesc     string              `json:"society_desc"`
	Color           game.NationMapColor `json:"color"`
	TotalPop        float64             `json:"total_pop"`
	SlavePct        float64             `json:"slave_pct"`
	MonetizedPct    float64             `json:"monetized_pct"`
	Soil            float64             `json:"soil"`
	CapitalLevel    float64             `json:"capital_level"`
	Provinces       int                 `json:"provinces"`
	NativeDoctrine  string              `json:"native_doctrine"`
	DoctrineName    string              `json:"doctrine_name"`
	FaithName       string              `json:"faith_name"`
	FaithInfluence  float64             `json:"faith_influence"`
	Attractiveness  int                 `json:"attractiveness"`
	Friendliness    int                 `json:"friendliness"`
	Warlikeness     int                 `json:"warlikeness"`
	Industriousness int                 `json:"industriousness"`
	Guile           int                 `json:"guile"`
}

// CatalogsDTO carries static reference catalogs for Setup & action pickers.
type CatalogsDTO struct {
	WorldOverview  string                  `json:"world_overview"`
	DefaultSeed    *int64                  `json:"default_seed,omitempty"`
	SetupNations   []SetupNationDTO        `json:"setup_nations"`
	Doctrines      []game.MilitaryDoctrine `json:"doctrines"`
	DeputyPool     []game.OfficerCandidate `json:"deputy_pool"`
	GeneralPool    []game.OfficerCandidate `json:"general_pool"`
	PatronageCosts map[string]float64      `json:"patronage_costs"`
}
