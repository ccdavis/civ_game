{$I KDefs.inc}
unit KTypes;

interface

uses KFixed, KCore;

const
  NATION_COUNT   = 7;
  DOCTRINE_COUNT = 7;
  RELIGION_COUNT = 7;
  PROVINCE_COUNT = 31;
  TACTIC_COUNT   = 8;
  COVERT_COUNT   = 8;
  MAX_CAMPAIGNS  = 24;
  MAX_RETURNING  = 24;
  MAX_COHORTS    = 16;
  MAX_CAPTIVES   = 24;
  MAX_CHRONICLE  = 400;
  MAX_ROUNDS     = 6;
  MAX_BATTLE_RES = 16;
  MAX_ENVOY_MEM  = 16;

  NAT_NONE       = -1;
  NAT_THALASSOS  = 0;
  NAT_ORESTIA    = 1;
  NAT_KRATOS     = 2;
  NAT_ARDASHA    = 3;
  NAT_QART       = 4;
  NAT_VELDRIA    = 5;
  NAT_SOLYMA     = 6;

  DOC_NONE       = -1;
  DOC_ATHENIAN   = 0;
  DOC_SPARTAN    = 1;
  DOC_ROMAN      = 2;
  DOC_CARTHAG    = 3;
  DOC_PERSIAN    = 4;
  DOC_MACEDONIAN = 5;
  DOC_FRONTIER   = 6;

  REL_NONE       = -1;
  REL_SAR_CIVIC  = 0;
  REL_SAR_AUGURY = 1;
  REL_SAR_MART   = 2;
  REL_SOLYMIC    = 3;
  REL_FLAME      = 4;
  REL_MELQART    = 5;
  REL_SYLVAN     = 6;

  PROV_NONE      = -1;

  { Integer game constants }
  ChastenedAfter         = 3;
  SoldiersPerShip        = 100;
  AiMinSeaForce          = 2000;
  MaxDedicatedGranaries  = 12;
  ShortTermServiceYears  = 4;
  CareerServiceYears     = 25;
  MinPrisonerFreeYears   = 2;
  MinSlaveManumitYears   = 3;
  ForeignSlaveRestYears  = 4;

  { Fixed-point (Q21.10, 1.0 = 1024) game constants }
  FX_GIFT_COST           = 45 * FX_ONE;
  FX_TEMPLE_SWAY_NEEDED  = 45 * FX_ONE;
  FX_STRIFE_SHARE        = 143;          { 0.14 }
  FX_MAX_MISSION_SHARE   = 461;          { 0.45 }
  FX_DRILL_COST          = 35 * FX_ONE;
  FX_GRANARY_CAP         = 45 * FX_ONE;
  FX_GRANARY_COIN        = 55 * FX_ONE;
  FX_GRANARY_TIMBER      = 1843;         { 1.8 }
  FX_GRANARY_UPKEEP_C    = 2253;         { 2.2 }
  FX_GRANARY_UPKEEP_G    = 563;          { 0.55 }
  FX_MAX_MILITIA_FRAC    = 41;           { 0.04 }
  FX_CAV_COIN_K          = 62 * FX_ONE;
  FX_CAV_GRAIN_K         = 5 * FX_ONE;
  FX_CAV_UP_COIN_K       = 13824;        { 13.5 }
  FX_CAV_UP_GRAIN_K      = 3482;         { 3.4 }
  FX_CAV_UP_GREER_K      = 1229;         { 1.2 }
  FX_CHAR_COIN           = 16 * FX_ONE;
  FX_CHAR_TIMBER         = 461;          { 0.45 }
  FX_CHAR_ORE            = 256;          { 0.25 }
  FX_CHAR_GRAIN          = FX_ONE;       { 1.0 }
  FX_CHAR_UP_COIN        = 2662;         { 2.6 }
  FX_CHAR_UP_GRAIN       = 563;          { 0.55 }
  FX_CHAR_UP_GREER       = 287;          { 0.28 }
  FX_OFFICER_REWARD      = 40 * FX_ONE;
  FX_HOME_MISSION_COST   = 40 * FX_ONE;
  FX_SOLDIER_RANSOM      = 15 * FX_ONE;
  FX_CIVILIAN_RANSOM     = 6 * FX_ONE;
  FX_PRIEST_RANSOM       = 12 * FX_ONE;
  FX_THIN_MARGIN         = 41;           { 0.04 }
  FX_COMF_MARGIN         = 102;          { 0.10 }
  FX_SAFE_MARGIN         = 205;          { 0.20 }
  FX_REPAIR_COIN_PT      = 12 * FX_ONE;
  FX_REPAIR_TIMB_PT      = 358;          { 0.35 }
  FX_REPAIR_MIN          = FX_ONE;
  FX_REPAIR_MAX_SHARE    = 256;          { 0.25 }

type
  { Compact subranges & typed indices }
  TNationId      = -1..NATION_COUNT - 1;
  TNationIdx     = 0..NATION_COUNT - 1;
  TDoctrineId    = -1..DOCTRINE_COUNT - 1;
  TDocIdx        = 0..DOCTRINE_COUNT - 1;
  TReligionId    = -1..RELIGION_COUNT - 1;
  TRelIdx        = 0..RELIGION_COUNT - 1;
  TProvinceId    = -1..PROVINCE_COUNT - 1;
  TProvIdx       = 0..PROVINCE_COUNT - 1;
  TRelScore      = -100..100;
  TTraitRating   = 0..10;
  TTechLevel     = 0..5;
  TCollapseStage = 0..5;
  TYearNum       = Word;
  TFleetCount    = Word;
  TTroops        = LongInt;

  { 1-byte bitsets replacing Boolean arrays & fields }
  TNationSet     = set of TNationIdx;
  TNationFlag    = (nfCoastal, nfIsland, nfMilitiaRaised, nfRulerInCapital, nfAlive);
  TNationFlags   = set of TNationFlag;
  TCampFlag      = (cfActive, cfRulerHere, cfFrontier, cfSentHome, cfSurprise);
  TCampFlags     = set of TCampFlag;
  TRelFlag       = (rfMonotheistic, rfIntolerant, rfUrgesConquest, rfOpposesMed);
  TRelFlags      = set of TRelFlag;
  TTempleFlag    = (tfRitesHeld, tfHasPending);
  TTempleFlags   = set of TTempleFlag;
  TBattleEvFlag  = (bfPlayerInvolved, bfPlayerIsAtk, bfPlayerHere,
                    bfComplicated, bfSurprise, bfMeeting, bfDfnRulerHere);
  TBattleEvFlags = set of TBattleEvFlag;
  TBattleResFlag = (brWinnerAtk, brDraw, brVisitedLate, brOverwhelming, brMeeting);
  TBattleResFlags = set of TBattleResFlag;
  TWorkFlag      = (wfImportedTimber, wfImportedOre);
  TWorkFlags     = set of TWorkFlag;
  TCovertFlag    = (cvAttempted, cvSucceeded, cvDiscovered);
  TCovertFlags   = set of TCovertFlag;

  { Domain enums (1 byte each) }
  TTerrain       = (terPlain, terHills, terPass, terRiver, terCoastal, terSiege);
  TProvKind      = (pkBreadbasket, pkTimber, pkMining, pkSteppe, pkPort, pkFortress);
  TRouteKind     = (rkLand, rkSea, rkTransit, rkDistant);
  TTactic        = (tacPhalanx, tacFlankCav, tacSkirmish, tacShieldWall,
                    tacFeignedRet, tacWithdraw, tacAmbush, tacChariotShock);
  TObjective     = (objRaid, objConquerBorder, objBesiegeCapital, objSubjugate, objNavalRaid);
  TSupplyMode    = (supNormal, supForage, supTight);
  TTaxLevel      = (taxLow, taxModerate, taxHeavy, taxPunitive);
  TLandPolicy    = (landFavorSmall, landBalanced, landFavorEstates, landFallow, landUrbanCrafts);
  TCapitalStance = (capExpand, capMaintain, capRetrench);
  TWorksFocus    = (wfBalanced, wfRoads, wfCanals, wfAqueducts, wfHarbors);
  TTechPatron    = (patNone, patModest, patGenerous);
  TSlaveryPol    = (slvStatusQuo, slvCurb, slvExpand);
  TCoinPolicy    = (coinSound, coinMildDebase, coinHeavyDebase);
  TCaptivePol    = (capHold, capEnslave, capRansom, capRelease);
  TServiceTerm   = (stShortTerm, stCareer);
  TTechFocus     = (tfNone, tfAgronomy, tfMechanics, tfCivic, tfPhilosophy);
  TReligPolicy   = (rpPatronize, rpBalanced, rpRestrain);
  TWorkKind      = (wkRoads, wkCanals, wkAqueducts, wkHarbors);
  TCovertOp      = (copSabForts, copSabFleet, copSabBarracks, copSabInfra,
                    copFomentUnrest, copUndermineAlly, copSpreadFaith, copStrikeTemples);
  TClimatePhase  = (cliTemperate, cliWarmWet, cliDrySpell, cliCoolWet, cliSevereDrought);
  TWeatherKind   = (weaNormal, weaBountifulRains, weaDrySpell, weaSevereDrought,
                    weaHeavyFloods, weaTempestuous, weaStormy);
  TCrisisType    = (criNone, criMaintenance, criDepletion, criOverreach);
  TRelReqKind    = (rrNone, rrTempleBuild, rrSacredRites, rrConquest, rrCurbScholars, rrStipend);
  TExchMode      = (exMutual, exBuyBack, exSell);
  TEnvoyKind     = (ekPeace, ekTrade, ekAlliance, ekRansom, ekTribute);
  TScholarRel    = (srIndependent, srTraditionalist, srUnified, srConflict);
  TCaptiveKind   = (ckMilitary, ckCivilian);
  TCaptiveStatus = (csHeld, csEnslaved);

  TTurnAction    = (taServiceTerm, taFestival, taDrill, taAgriInvest, taGranary,
                    taForts, taWarships, taRites, taDonate, taTempleProj, taMission,
                    taCovert, taEnvoys, taRepairs, taWorkComm, taReform);
  TTurnActionSet = set of TTurnAction;

  { Per-nation cached province kind counts (6 bytes per nation!) }
  TProvKindCounts = array[TProvKind] of Byte;
  TWorldProvCache = array[TNationIdx] of TProvKindCounts;

  { Far-heap linked note list }
  PNoteNode = ^TNoteNode;
  TNoteNode = record
    Text: string[160];
    Next: PNoteNode;
  end;

  TNoteList = object
    Head, Tail: PNoteNode;
    Count: Word;
    procedure Init;
    procedure Clear;
    procedure Add(const s: string);
  end;

  TOfficer = record
    Name: TNameStr;
    Competence: TTraitRating;
    YearsInPost: Byte;
    Loyalty: TFixed;
  end;

  TGeneral = record
    Off: TOfficer;
    Trait: TShortStr;
    BattlesWon: Byte;
    BattlesLost: Byte;
  end;

  TDeputy = record
    Off: TOfficer;
    Title: TShortStr;
    Personality: TShortStr;
  end;

  TTechState = record
    Agronomy: TTechLevel;
    Mechanics: TTechLevel;
    Civic: TTechLevel;
    Philosophy: TTechLevel;
    Focus: TTechFocus;
    AgronomyProg: TFixed;
    MechanicsProg: TFixed;
    CivicProg: TFixed;
    PhilosophyProg: TFixed;
  end;

  TGreerState = record
    SoilFertility: TFixed;
    Forests: TFixed;
    MineReserves: TFixed;
    VirginLand: TFixed;
    Capital: TFixed;
    Works: array[TWorkKind] of TFixed;
    Waste: TFixed;
    Peak: TFixed;
    LastCapital: TFixed;
    LastProduction: TFixed;
    LastMaintenance: TFixed;
    LastSurplus: TFixed;
    CrisisType: TCrisisType;
    CollapseStage: TCollapseStage;
    CrisisStreak: Byte;
  end;

  TPolicyState = record
    TaxLevel: TTaxLevel;
    LandPolicy: TLandPolicy;
    CapitalStance: TCapitalStance;
    WorksFocus: TWorksFocus;
    TechPatronage: TTechPatron;
    SlaveryPolicy: TSlaveryPol;
    CoinPolicy: TCoinPolicy;
    CaptivePolicy: TCaptivePol;
  end;

  TTroopCohort = record
    Count: TTroops;
    Term: TServiceTerm;
    YearsServed: Byte;
  end;

  TCaptiveCohort = record
    Origin: TNationId;
    Kind: TCaptiveKind;
    Status: TCaptiveStatus;
    YearsHeld: Byte;
    RestiveYears: Byte;
    Count: TTroops;
    AmountK: TFixed;
  end;

  TReligiousRequest = record
    Kind: TRelReqKind;
    TargetNat: TNationId;
    YearsLeft: Byte;
    Accepted: Boolean;
    CoinCost: TFixed;
    TimberCost: TFixed;
    Title: TMidStr;
    Desc: TLineStr;
  end;

  TTempleState = record
    StateRel: TReligionId;
    GreatTemples: Byte;
    Policy: TReligPolicy;
    Flags: TTempleFlags;
    FaithShares: array[TRelIdx] of TFixed;
    PriesthoodName: TNameStr;
    Influence: TFixed;
    Satisfaction: TFixed;
    Wealth: TFixed;
    Network: TFixed;
    LastOfferings: TFixed;
    Pending: TReligiousRequest;
  end;

  TWarDesign = record
    Active: Boolean;
    Target: TNationId;
    ReadyIn: Byte;
    Since: TYearNum;
  end;

  TEnvoyMemEntry = record
    Kind: TEnvoyKind;
    Target: TNationId;
    UntilYear: TYearNum;
  end;

  PNation = ^TNation;
  TNation = object
    Id: TNationId;
    Flags: TNationFlags;
    Attractiveness: TTraitRating;
    Friendliness: TTraitRating;
    Warlikeness: TTraitRating;
    Industriousness: TTraitRating;
    Guile: TTraitRating;
    Granaries: Byte;
    Provinces: Byte;
    Doctrine: TDoctrineId;
    ServiceTerm: TServiceTerm;
    CohortCount: Byte;
    Chariots: Byte;
    ReformTarget: TDoctrineId;
    ReformYearsLeft: Byte;
    CaptiveCount: Byte;
    EnvoyMemCount: Byte;
    ConqueredBy: TNationId;
    LastWeather: TWeatherKind;
    PlagueCooldown: Byte;

    Fleet: TFleetCount;
    RulerCampId: Word;

    RepairFund: TFixed;
    Smallholders: TFixed;
    UrbanFree: TFixed;
    Slaves: TFixed;
    EstateShare: TFixed;
    Monetization: TFixed;
    Treasury: TFixed;
    CoinPurity: TFixed;
    GrainStores: TFixed;
    GrainSoldThisYear: TFixed;

    StandingTroops: TTroops;
    ShortTermRaised: TTroops;
    LastShortTermOut: TTroops;
    LastCareerOut: TTroops;
    MilitiaTroops: TTroops;
    MilitiaInitial: TTroops;
    FastCavalry: TTroops;
    ArmyTraining: TFixed;
    Fortifications: TFixed;
    Stability: TFixed;
    SlaveUnrest: TFixed;
    AssimUnrest: TFixed;
    Prestige: TFixed;
    LastCoinNet: TFixed;
    LastGrainNet: TFixed;
    LastBirthsK: TFixed;
    LastDeathsK: TFixed;
    BattleDeathsK: TFixed;

    FailedAttacks: array[TNationIdx] of Byte;
    PeaceRefusedUntil: array[TNationIdx] of TYearNum;
    Cohorts: array[0..MAX_COHORTS - 1] of TTroopCohort;
    Captives: array[0..MAX_CAPTIVES - 1] of TCaptiveCohort;
    EnvoyMem: array[0..MAX_ENVOY_MEM - 1] of TEnvoyMemEntry;

    Design: TWarDesign;
    General: TGeneral;
    Deputy: TDeputy;
    Greer: TGreerState;
    Tech: TTechState;
    Policy: TPolicyState;
    Religion: TTempleState;

    function IsAlive: Boolean;
    function IsCoastal: Boolean;
    function IsIsland: Boolean;
    function RulerInCap: Boolean;
    function TotalPop: TFixed;
    function FreePop: TFixed;
    function SlaveRatio: TFixed;
    function GranaryCapacity: TFixed;
    function TechTotal: Byte;
    function DeputyTitled: TMidStr;
    function StateFaithShare: TFixed;
    function MinorityFaithShare: TFixed;
    function PatronizeCost: TFixed;
  end;

  PCampaign = ^TCampaign;
  TCampaign = record
    Id: Word;
    Flags: TCampFlags;
    Attacker: TNationId;
    Defender: TNationId;
    Objective: TObjective;
    DistanceYears: Byte;
    Terrain: TTerrain;
    TurnsActive: Byte;
    SupplyMode: TSupplyMode;
    MarchYearsLeft: Byte;
    YearsAway: Byte;
    Chariots: Byte;
    TransitCount: Byte;
    Fleet: TFleetCount;
    Troops: TTroops;
    Cavalry: TTroops;
    DeadOfSickness: TTroops;
    SickThisYear: TTroops;
    Unfit: TTroops;
    Progress: TFixed;
    SupplyLevel: TFixed;
    GeneralName: TNameStr;
    TransitPath: array[TNationIdx] of TNationId;
  end;

  TReturningArmy = record
    Nation: TNationId;
    FromNat: TNationId;
    Chariots: Byte;
    YearsLeft: Byte;
    Fleet: TFleetCount;
    Troops: TTroops;
    Cavalry: TTroops;
  end;

  TTribute = record
    Overlord: TNationId;
    Amount: TFixed;
  end;

  TRouteInfo = record
    Distance: Byte;
    Terrain: TTerrain;
    Kind: TRouteKind;
    NeedsSea: Boolean;
    TransitCount: Byte;
    PathCount: Byte;
    Transit: array[TNationIdx] of TNationId;
    Path: array[TNationIdx] of TNationId;
  end;

  TGreerBreakdown = record
    Production, Maintenance, Surplus: TFixed;
    OutAgrarian, OutCraft, OutCapital, OutTrade, StabMult: TFixed;
    MaintBase, MaintComplexity, MaintMilitary, MaintPopStrain, DepletionPct: TFixed;
  end;

  TGrainBalance = record
    Harvest, TradeInflow, TradePactsGrain, TradePactsCoin, Fisheries: TFixed;
    PopNeed, ArmyNeed, PrisonerNeed, TotalNeed, WarDisruptPct, Net: TFixed;
  end;

  TPairTradeFlow = record
    Partner: TNationId;
    GrainFlow, GrainPrice, GrainCoin, MerchCoin, NetCoin, LostCoin: TFixed;
  end;

  TNationTradeFlow = record
    NetGrain, GrainCoin, MerchCoin, TotalCoin, LostCoin: TFixed;
    Partners: TNationSet;
    Pairs: array[TNationIdx] of TPairTradeFlow;
  end;

  PAnnualTrade = ^TAnnualTrade;
  TAnnualTrade = array[TNationIdx] of TNationTradeFlow;

  TNavalBlockadeInfo = record
    Severity: TFixed;
    Blockader: TNationId;
    BlockaderFleet, HomeFleet, AwayFleet, ShipsNeeded: TFleetCount;
    SortieOdds: TShortStr;
  end;

  TMilitiaCap = record
    MaxPopFrac, ScopePopK, Training, Effectiveness: TFixed;
    MaxTroops: TTroops;
    Objective: TObjective;
    Summary: TLineStr;
  end;

  TBattleSide = record
    Nat: TNationId;
    Doc: TDoctrineId;
    Terrain: TTerrain;
    Weather: TWeatherKind;
    CmdSkill: TTraitRating;
    Chariots: Byte;
    SkirmishRounds: Byte;
    IsDefender: Boolean;
    RulerCmd: Boolean;
    Fleet: TFleetCount;
    Troops, InitialTroops, RegularTroops, MilitiaTroops, Sick, FastCav: TTroops;
    MilitiaTrain, MilitiaEff, Morale, Cohesion, Fatigue, Training, Forts, Supply: TFixed;
    Name: TNameStr;
    CmdTrait: TShortStr;
    CmdName: TNameStr;
  end;

  TBattleRoundRep = record
    RoundNum: Byte;
    AtkTactic, DfnTactic: TTactic;
    CmdControlled: Boolean;
    AtkCas, DfnCas, AtkCap, DfnCap, AtkReady, DfnReady, AtkLost, DfnLost: TTroops;
    AtkMorale, DfnMorale, AtkMoraleWas, DfnMoraleWas: TFixed;
    Edge: TShortStr;
    Narrative: TLineStr;
  end;

  TBattleEvent = record
    CampId, DefCampId: Word;
    Flags: TBattleEvFlags;
    Attacker, Defender: TNationId;
    Terrain: TTerrain;
    Weather: TWeatherKind;
    AtkChariots, DfnChariots: Byte;
    AtkFleet, DfnFleet: TFleetCount;
    AtkTroops, DfnTroops, DfnMilitia, AtkCav, DfnCav, AtkSick, DfnSick: TTroops;
    WallsBetrayed, AtkSupply, DfnSupply: TFixed;
    DfnGenName: TNameStr;
    Desc, FifthColumn: TLineStr;
  end;

  TBattleResult = record
    Flags: TBattleResFlags;
    Attacker, Defender: TNationId;
    Terrain: TTerrain;
    Weather: TWeatherKind;
    RoundsFought, RoundCount: Byte;
    AtkChariotLoss, DfnChariotLoss: Byte;
    AtkFleetLoss, DfnFleetLoss: TFleetCount;
    AtkLosses, DfnLosses, DfnMilitiaInit, DfnMilitiaLoss, DfnMilitiaCap: TTroops;
    AtkCavLoss, DfnCavLoss, AtkCaptured, DfnCaptured: TTroops;
    AtkInitial, DfnInitial, AtkSick, DfnSick: TTroops;
    AtkVetBonus, DfnVetBonus: TFixed;
    Rounds: array[0..MAX_ROUNDS - 1] of TBattleRoundRep;
    Summary, NavalReport, ModSummary: TLineStr;
  end;

  TEnvoyProposal = record
    Kind: TEnvoyKind;
    FromNat: TNationId;
    Title: TMidStr;
    Text: TLineStr;
    AcceptText, RefuseText: TMidStr;
  end;

  TCovertOdds = record
    Op: TCovertOp;
    AtWar: Boolean;
    Cost, SuccessChance, DetectOnSucc, DetectOnFail: TFixed;
    Factors: TLineStr;
  end;

  TCovertResult = record
    Op: TCovertOp;
    Flags: TCovertFlags;
    Cost: TFixed;
    Msg, Effect, Fallout: TLineStr;
  end;

  TPeaceEval = record
    Score, WhiteScore, RequiredIndem, DemandIndem, DemandTribute: TFixed;
    Reasons: TLineStr;
  end;

  TPrisExchEval = record
    Possible, Accepted: Boolean;
    MilToPlayer, MilToTarget: TTroops;
    CivToPlayer, CivToTarget, RansomCoin, PlayerPaysCoin: TFixed;
    PriestsToPlayer, PriestsToTarget: Word;
    Reason: TLineStr;
  end;

  TReturnedPris = record
    MilToA, MilToAArm, MilToACiv: TTroops;
    MilToB, MilToBArm, MilToBCiv: TTroops;
    CivToA, CivToB: TFixed;
    PriestsToA, PriestsToB: Word;
  end;

  TWorkQuote = record
    Kind: TWorkKind;
    Flags: TWorkFlags;
    CoinCost, TimberCost, OreCost, Gain, PrestigeGain, SoilGain: TFixed;
    CostText, EffectNote: TMidStr;
  end;

  TCounsel = record
    Level: Byte;
    Verdict: TShortStr;
    Text: string[230];
  end;

  { Front-end callbacks passed to SimulateYear }
  TVisitPromptFn   = function(const ev: TBattleEvent; camp: PCampaign): Boolean;
  TTacticChooserFn = function(const me, enemy: TBattleSide; roundNum: Integer;
                              const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
  TPostStayFn      = function(camp: PCampaign): Boolean;
  TBattleAnnFn     = procedure(const ev: TBattleEvent; camp: PCampaign);
  TPreBriefFn      = procedure(const modSum, navRep: string);
  TBattleRoundFn   = procedure(const atkS, dfnS: TBattleSide; const rep: TBattleRoundRep;
                               playerIsAtk: Boolean);
  TBattleAfterFn   = procedure(const res: TBattleResult; playerIsAtk: Boolean);
  TTransitPromptFn = function(atk, tgt: TNationId; troops: TTroops; canGoAround: Boolean): Boolean;
  TMilitiaPromptFn = function(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
  TEnvoyPromptFn   = function(const pr: TEnvoyProposal): Boolean;
  TSeasonTickFn    = procedure(season: Byte; const stageText: string);

  TSimOptions = record
    VisitPrompt: TVisitPromptFn;
    TacticChooser: TTacticChooserFn;
    PostVisitStay: TPostStayFn;
    DeputyAlreadyRan: Boolean;
    BattleAnnounce: TBattleAnnFn;
    PreBattleBrief: TPreBriefFn;
    RoundReport: TBattleRoundFn;
    BattleAfter: TBattleAfterFn;
    TransitPrompt: TTransitPromptFn;
    MilitiaPrompt: TMilitiaPromptFn;
    EnvoyPrompt: TEnvoyPromptFn;
    SeasonTick: TSeasonTickFn;
  end;

  PYearSummary = ^TYearSummary;
  TYearSummary = object
    Year: TYearNum;
    ClimateMsg: TLineStr;
    DeputyRep, PlayerNotes, BattleNotes, WorldNews: TNoteList;
    BattleCount: Byte;
    Battles: array[0..MAX_BATTLE_RES - 1] of TBattleResult;
    procedure Init(yr: TYearNum);
    procedure Done;
  end;

  { Single contiguous POD block for instant 1-call binary save/load }
  TWorldCore = record
    Year: TYearNum;
    MaxYears: TYearNum;
    DeputyYear: TYearNum;
    NextCampId: Word;
    PlayerId: TNationId;
    ClimatePhase: TClimatePhase;
    ClimateYearsLeft: Byte;
    GameOver: Boolean;
    EndlessMode: Boolean;
    TurnActions: TTurnActionSet;
    RNGSeed: LongInt;
    RulerName: TNameStr;

    Wars: array[TNationIdx] of TNationSet;
    TradePacts: array[TNationIdx] of TNationSet;
    Alliances: array[TNationIdx] of TNationSet;
    Relations: array[TNationIdx, TNationIdx] of TRelScore;
    Truces: array[TNationIdx, TNationIdx] of Byte;
    AllianceStrain: array[TNationIdx, TNationIdx] of Byte;
    Tributes: array[TNationIdx] of TTribute;
    MilPrisoners: array[TNationIdx, TNationIdx] of TTroops;
    CivCaptives: array[TNationIdx, TNationIdx] of TFixed;
    CapPriests: array[TNationIdx, TNationIdx] of Word;
    ProvinceOwners: array[TProvIdx] of TNationId;
    { Added in save version 3. Keep new fields at the end so older saves still load. }
    GiftsSent: TNationSet;   { realms sent a gift this year }
  end;

  PWorld = ^TWorld;
  TWorld = object
    Core: TWorldCore;
    Nations: array[TNationIdx] of PNation;

    CampCount: Byte;
    Campaigns: array[0..MAX_CAMPAIGNS - 1] of PCampaign;
    RetCount: Byte;
    Returning: array[0..MAX_RETURNING - 1] of TReturningArmy;

    Chronicle: TNoteList;
    DeputyLetter: TNoteList;

    { Transient per-year caches }
    SeasonActive: Boolean;
    SeasonGarrison: array[TNationIdx] of TTroops;
    SeasonFleet: array[TNationIdx] of TFleetCount;
    SeasonCav: array[TNationIdx] of TTroops;
    SeasonChariots: array[TNationIdx] of Byte;
    TributePaid: array[TNationIdx] of TFixed;
    TributeYear: TYearNum;
    ProvCache: TWorldProvCache;
    ProvCacheDirty: Boolean;
    AnnualTrade: PAnnualTrade;

    procedure InitEmpty;
    procedure FreeAll;
    procedure AddChronicle(const s: string);
    function AllocCampaign: PCampaign;
    procedure RemoveCampaignIdx(idx: Integer);
    function FindCampaignById(cid: Word): PCampaign;
    function AtWar(a, b: TNationId): Boolean;
    function HasTrade(a, b: TNationId): Boolean;
    function IsAllied(a, b: TNationId): Boolean;
    procedure SetWar(a, b: TNationId; v: Boolean);
    procedure SetTrade(a, b: TNationId; v: Boolean);
    procedure SetAlliance(a, b: TNationId; v: Boolean);
    function SetRelation(a, b: TNationId; val: Integer): Integer;
    function AdjRelation(a, b: TNationId; delta: Integer): Integer;
    function TruceYears(a, b: TNationId): Byte;
    procedure SetTruce(a, b: TNationId; yrs: Integer);
    function AllyStrain(a, b: TNationId): Byte;
    procedure SetAllyStrain(a, b: TNationId; yrs: Integer);
    function AnyWar(n: TNationId): Boolean;
    function WarCount(n: TNationId): Byte;
    function TradeCount(n: TNationId): Byte;
  end;

var
  gChronLogPath: string[80];
  gChronLogMuted: Boolean;

procedure ResetChronLog;
procedure AppendChronLog(const s: string);
function ChronSidecarPath(const savPath: string): string;
procedure CopyChronLog(const srcPath, dstPath: string);

implementation

procedure TNoteList.Init;
begin
  Head := nil; Tail := nil; Count := 0;
end;

procedure TNoteList.Clear;
var
  p, nx: PNoteNode;
begin
  p := Head;
  while p <> nil do
  begin
    nx := p^.Next;
    Dispose(p);
    p := nx;
  end;
  Head := nil; Tail := nil; Count := 0;
end;

procedure TNoteList.Add(const s: string);
var
  p: PNoteNode;
begin
  if Length(s) = 0 then Exit;
  New(p);
  p^.Text := Copy(s, 1, 160);
  p^.Next := nil;
  if Tail = nil then begin Head := p; Tail := p; end
  else begin Tail^.Next := p; Tail := p; end;
  Inc(Count);
end;

function TNation.IsAlive: Boolean;      begin IsAlive := nfAlive in Flags; end;
function TNation.IsCoastal: Boolean;    begin IsCoastal := nfCoastal in Flags; end;
function TNation.IsIsland: Boolean;     begin IsIsland := nfIsland in Flags; end;
function TNation.RulerInCap: Boolean;   begin RulerInCap := nfRulerInCapital in Flags; end;

function TNation.TotalPop: TFixed;
begin
  TotalPop := Smallholders + UrbanFree + Slaves;
end;

function TNation.FreePop: TFixed;
begin
  FreePop := Smallholders + UrbanFree;
end;

function TNation.SlaveRatio: TFixed;
var
  t: TFixed;
begin
  t := TotalPop;
  if t <= 0 then SlaveRatio := 0
  else SlaveRatio := FxDiv(Slaves, t);
end;

function TNation.GranaryCapacity: TFixed;
begin
  GranaryCapacity := FxI(200 + LongInt(Provinces) * 40) + FxMulI(FX_GRANARY_CAP, Granaries);
end;

function TNation.TechTotal: Byte;
begin
  TechTotal := Tech.Agronomy + Tech.Mechanics + Tech.Civic + Tech.Philosophy;
end;

function TNation.DeputyTitled: TMidStr;
begin
  if Length(Deputy.Title) > 0 then DeputyTitled := Deputy.Title + ' ' + Deputy.Off.Name
  else DeputyTitled := Deputy.Off.Name;
end;

function TNation.StateFaithShare: TFixed;
begin
  if (Religion.StateRel >= 0) and (Religion.StateRel < RELIGION_COUNT) then
    StateFaithShare := Religion.FaithShares[Religion.StateRel]
  else
    StateFaithShare := FX_ONE;
end;

function TNation.MinorityFaithShare: TFixed;
begin
  MinorityFaithShare := FxMax(0, FX_ONE - StateFaithShare);
end;

function TNation.PatronizeCost: TFixed;
begin
  PatronizeCost := FxRound1(FxI(8) + FxMulFrac(Religion.Influence, 14, 100));
end;

procedure TYearSummary.Init(yr: TYearNum);
begin
  Year := yr;
  ClimateMsg := '';
  DeputyRep.Init; PlayerNotes.Init; BattleNotes.Init; WorldNews.Init;
  BattleCount := 0;
end;

procedure TYearSummary.Done;
begin
  DeputyRep.Clear; PlayerNotes.Clear; BattleNotes.Clear; WorldNews.Clear;
end;

procedure TWorld.InitEmpty;
var
  i: Integer;
begin
  FillChar(Self, SizeOf(Self), 0);
  Core.PlayerId := NAT_NONE;
  Core.NextCampId := 1;
  for i := 0 to NATION_COUNT - 1 do
    Core.Tributes[i].Overlord := NAT_NONE;
  for i := 0 to PROVINCE_COUNT - 1 do
    Core.ProvinceOwners[i] := NAT_NONE;
  Chronicle.Init;
  DeputyLetter.Init;
  ProvCacheDirty := True;
end;

procedure TWorld.FreeAll;
var
  i: Integer;
begin
  for i := 0 to NATION_COUNT - 1 do
    if Nations[i] <> nil then begin Dispose(Nations[i]); Nations[i] := nil; end;
  for i := 0 to CampCount - 1 do
    if Campaigns[i] <> nil then begin Dispose(Campaigns[i]); Campaigns[i] := nil; end;
  CampCount := 0;
  if AnnualTrade <> nil then begin Dispose(AnnualTrade); AnnualTrade := nil; end;
  Chronicle.Clear;
  DeputyLetter.Clear;
end;

procedure ResetChronLog;
var
  f: Text;
begin
  if Length(gChronLogPath) = 0 then Exit;
  Assign(f, gChronLogPath);
  {$I-} Rewrite(f); {$I+}
  if IOResult = 0 then
  begin
    {$I-} Close(f); {$I+}
    if IOResult <> 0 then ;
  end;
end;

procedure AppendChronLog(const s: string);
var
  f: Text;
begin
  if gChronLogMuted or (Length(gChronLogPath) = 0) then Exit;
  Assign(f, gChronLogPath);
  {$I-} Append(f); {$I+}
  if IOResult <> 0 then
  begin
    {$I-} Rewrite(f); {$I+}
    if IOResult <> 0 then Exit;
  end;
  {$I-} WriteLn(f, s); Close(f); {$I+}
  if IOResult <> 0 then ;
end;

function ChronSidecarPath(const savPath: string): string;
var
  l: Integer;
  ext: string[4];
begin
  l := Length(savPath);
  if l >= 4 then
  begin
    ext := Copy(savPath, l - 3, 4);
    if (ext = '.SAV') or (ext = '.sav') or (ext = '.Sav') then
    begin
      ChronSidecarPath := Copy(savPath, 1, l - 4) + '.CHR';
      Exit;
    end;
  end;
  ChronSidecarPath := savPath + '.CHR';
end;

procedure CopyChronLog(const srcPath, dstPath: string);
var
  sf, df: Text;
  ln: string;
begin
  if (Length(srcPath) = 0) or (Length(dstPath) = 0) or (srcPath = dstPath) then Exit;
  Assign(sf, srcPath);
  {$I-} Reset(sf); {$I+}
  if IOResult <> 0 then Exit;
  Assign(df, dstPath);
  {$I-} Rewrite(df); {$I+}
  if IOResult <> 0 then
  begin
    {$I-} Close(sf); {$I+}
    if IOResult <> 0 then ;
    Exit;
  end;
  while not Eof(sf) do
  begin
    {$I-} ReadLn(sf, ln); {$I+}
    if IOResult <> 0 then Break;
    {$I-} WriteLn(df, ln); {$I+}
    if IOResult <> 0 then Break;
  end;
  {$I-} Close(df); {$I+} if IOResult <> 0 then ;
  {$I-} Close(sf); {$I+} if IOResult <> 0 then ;
end;

procedure TWorld.AddChronicle(const s: string);
var
  old: PNoteNode;
begin
  Chronicle.Add(s);
  AppendChronLog(s);
  while Chronicle.Count > MAX_CHRONICLE do
  begin
    old := Chronicle.Head;
    Chronicle.Head := old^.Next;
    if Chronicle.Head = nil then Chronicle.Tail := nil;
    Dispose(old);
    Dec(Chronicle.Count);
  end;
end;

function TWorld.AllocCampaign: PCampaign;
var
  c: PCampaign;
begin
  if CampCount >= MAX_CAMPAIGNS then begin AllocCampaign := nil; Exit; end;
  New(c);
  FillChar(c^, SizeOf(TCampaign), 0);
  c^.Id := Core.NextCampId;
  Inc(Core.NextCampId);
  c^.Flags := [cfActive];
  c^.Attacker := NAT_NONE;
  c^.Defender := NAT_NONE;
  c^.SupplyLevel := FxI(100);
  Campaigns[CampCount] := c;
  Inc(CampCount);
  AllocCampaign := c;
end;

procedure TWorld.RemoveCampaignIdx(idx: Integer);
var
  i: Integer;
begin
  if (idx < 0) or (idx >= CampCount) then Exit;
  if Campaigns[idx] <> nil then Dispose(Campaigns[idx]);
  for i := idx to CampCount - 2 do Campaigns[i] := Campaigns[i + 1];
  Campaigns[CampCount - 1] := nil;
  Dec(CampCount);
end;

function TWorld.FindCampaignById(cid: Word): PCampaign;
var
  i: Integer;
begin
  for i := 0 to CampCount - 1 do
    if (Campaigns[i] <> nil) and (Campaigns[i]^.Id = cid) then
    begin FindCampaignById := Campaigns[i]; Exit; end;
  FindCampaignById := nil;
end;

function ValidPair(a, b: TNationId): Boolean;
begin
  ValidPair := (a >= 0) and (b >= 0) and (a < NATION_COUNT) and (b < NATION_COUNT) and (a <> b);
end;

function TWorld.AtWar(a, b: TNationId): Boolean;
begin
  AtWar := ValidPair(a, b) and (b in Core.Wars[a]);
end;

function TWorld.HasTrade(a, b: TNationId): Boolean;
begin
  HasTrade := ValidPair(a, b) and (b in Core.TradePacts[a]);
end;

function TWorld.IsAllied(a, b: TNationId): Boolean;
begin
  IsAllied := ValidPair(a, b) and (b in Core.Alliances[a]);
end;

procedure SetSymBit(var mat: array of TNationSet; a, b: TNationId; v: Boolean);
begin
  if not ValidPair(a, b) then Exit;
  if v then
  begin
    Include(mat[a], TNationIdx(b));
    Include(mat[b], TNationIdx(a));
  end
  else
  begin
    Exclude(mat[a], TNationIdx(b));
    Exclude(mat[b], TNationIdx(a));
  end;
end;

procedure TWorld.SetWar(a, b: TNationId; v: Boolean);
begin
  SetSymBit(Core.Wars, a, b, v);
end;

procedure TWorld.SetTrade(a, b: TNationId; v: Boolean);
begin
  SetSymBit(Core.TradePacts, a, b, v);
end;

procedure TWorld.SetAlliance(a, b: TNationId; v: Boolean);
begin
  SetSymBit(Core.Alliances, a, b, v);
end;

function TWorld.SetRelation(a, b: TNationId; val: Integer): Integer;
var
  c: TRelScore;
begin
  c := TRelScore(ClampI(val, -100, 100));
  if ValidPair(a, b) then
  begin
    Core.Relations[a, b] := c;
    Core.Relations[b, a] := c;
  end;
  SetRelation := c;
end;

function TWorld.AdjRelation(a, b: TNationId; delta: Integer): Integer;
begin
  if not ValidPair(a, b) then AdjRelation := 0
  else AdjRelation := SetRelation(a, b, Integer(Core.Relations[a, b]) + delta);
end;

function TWorld.TruceYears(a, b: TNationId): Byte;
begin
  if not ValidPair(a, b) then TruceYears := 0
  else TruceYears := Core.Truces[a, b];
end;

procedure TWorld.SetTruce(a, b: TNationId; yrs: Integer);
var
  y: Byte;
begin
  y := Byte(ClampI(yrs, 0, 250));
  if ValidPair(a, b) then
  begin
    Core.Truces[a, b] := y;
    Core.Truces[b, a] := y;
  end;
end;

function TWorld.AllyStrain(a, b: TNationId): Byte;
begin
  if not ValidPair(a, b) then AllyStrain := 0
  else AllyStrain := Core.AllianceStrain[a, b];
end;

procedure TWorld.SetAllyStrain(a, b: TNationId; yrs: Integer);
var
  y: Byte;
begin
  y := Byte(ClampI(yrs, 0, 250));
  if ValidPair(a, b) then
  begin
    Core.AllianceStrain[a, b] := y;
    Core.AllianceStrain[b, a] := y;
  end;
end;

function TWorld.AnyWar(n: TNationId): Boolean;
begin
  AnyWar := (n >= 0) and (n < NATION_COUNT) and (Core.Wars[n] <> []);
end;

function CountSetBits(s: TNationSet): Byte;
var
  i: TNationIdx;
  c: Byte;
begin
  c := 0;
  for i := 0 to NATION_COUNT - 1 do
    if i in s then Inc(c);
  CountSetBits := c;
end;

function TWorld.WarCount(n: TNationId): Byte;
begin
  if (n < 0) or (n >= NATION_COUNT) then WarCount := 0
  else WarCount := CountSetBits(Core.Wars[n]);
end;

function TWorld.TradeCount(n: TNationId): Byte;
var
  i: TNationIdx;
  c: Byte;
begin
  c := 0;
  if (n >= 0) and (n < NATION_COUNT) then
    for i := 0 to NATION_COUNT - 1 do
      if (i in Core.TradePacts[n]) and (Nations[i] <> nil) and Nations[i]^.IsAlive then
        Inc(c);
  TradeCount := c;
end;

begin
  gChronLogPath := 'KALYRIA.CHR';
  gChronLogMuted := False;
end.
