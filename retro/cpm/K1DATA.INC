{ K1DATA.INC -- Types, Constants, Metadata & Global World State (TP 3.01A CP/M) }

const
  NAT_COUNT  = 7;
  NAT_MAX    = 6;
  NAT_NONE   = 255;
  DOC_COUNT  = 7;
  DOC_NONE   = 255;
  REL_COUNT  = 7;
  PROV_COUNT = 31;
  PROV_MAX   = 30;
  MAX_CAMPS  = 10;
  CAMP_MAX   = 9;
  MAX_CHRON  = 24;
  CHRON_MAX  = 23;
  MAX_NOTES  = 10;
  NOTE_MAX   = 9;
  MAX_NEWS   = 8;
  NEWS_MAX   = 7;
  MAX_DEPL   = 5;
  DEPL_MAX   = 4;

  OBJ_RAID       = 0;
  OBJ_CONQUER    = 1;
  OBJ_BESIEGE    = 2;
  OBJ_SUBJUGATE  = 3;
  OBJ_NAVAL_RAID = 4;

  SUP_FULL       = 0;
  SUP_FORAGE     = 1;
  SUP_TIGHT      = 2;

  TAC_PHALANX    = 0;
  TAC_FLANK_CAV  = 1;
  TAC_SKIRMISH   = 2;
  TAC_SHIELD     = 3;
  TAC_FEIGNED    = 4;
  TAC_WITHDRAW   = 5;
  TAC_AMBUSH     = 6;
  TAC_CHARIOT    = 7;

  TER_PLAIN      = 0;
  TER_HILLS      = 1;
  TER_PASS       = 2;
  TER_RIVER      = 3;
  TER_COASTAL    = 4;
  TER_SIEGE      = 5;
  TER_MEETING    = 6;

  WEA_BOUNTIFUL  = 0;
  WEA_NORMAL     = 1;
  WEA_DRY        = 2;
  WEA_DROUGHT    = 3;
  WEA_STORMY     = 4;
  WEA_FLOODS     = 5;

  ENDOW_TIMBER   = 1;
  ENDOW_ORE      = 2;
  ENDOW_GRAIN    = 4;
  ENDOW_LUXURY   = 8;

  TA_WORK_COMM   = 1;
  TA_REPAIRS     = 2;
  TA_GRANARY     = 4;
  TA_AGRI        = 8;
  TA_FESTIVAL    = 16;
  TA_DRILL       = 32;
  TA_FORTS       = 64;
  TA_COVERT      = 128;
  TA_DONATE      = 256;
  TA_TEMPLE      = 512;
  TA_RITES       = 1024;
  TA_MISSION     = 2048;

  SAVE_MAGIC     = 21409; { V2 full-featured CP/M binary save format }

type
  Str8   = string[8];
  Str12  = string[12];
  Str16  = string[16];
  Str24  = string[24];
  Str36  = string[36];
  Str64  = string[64];
  Str76  = string[76];
  Str80  = string[80];

  TNation = record
    Alive: Boolean;
    Coastal: Boolean;
    Provinces: Byte;
    ConqueredBy: Byte;
    Doctrine: Byte;
    RefTarget: Byte;
    RefYears: Byte;
    RefInst: Integer;
    ServTerm: Byte;       { 0=4yr, 1=25yr }
    Granaries: Byte;
    RulerInCap: Boolean;
    RulerCamp: Byte;
    LastWea: Byte;        { 0..5 regional weather }
    EndowMask: Byte;      { ENDOW_* bitmask }

    TaxLv: Byte;          { 0..3 }
    LandPol: Byte;        { 0..4 }
    SlavePol: Byte;       { 0..2 }
    CoinPol: Byte;        { 0..2 }
    CapStance: Byte;      { 0..2 }
    WorksFoc: Byte;       { 0..4 }
    CaptPol: Byte;        { 0..3 }
    TechPat: Byte;        { 0..2 }

    Treasury: Integer;    { tenths }
    Grain: Integer;       { tenths of k }
    GrainCap: Integer;    { tenths of k }
    TotalPop: Integer;    { units of 10k: 148 = 1.48M }
    Smallhold: Integer;   { units of 10k }
    Estates: Integer;     { units of 10k }
    Slaves: Integer;      { units of 10k }
    Stability: Integer;   { tenths 0..1000 }
    Prestige: Integer;    { tenths }
    SlaveUnr: Integer;    { tenths }
    WarExh: Integer;      { tenths 0..1000 }
    Capital: Integer;     { tenths }
    MaintDebt: Integer;   { tenths }
    CollStage: Byte;      { 0..4 }
    Soil: Integer;        { tenths }
    Forests: Integer;     { tenths }
    Mines: Integer;       { tenths }
    Works: array[0..3] of Integer; { Roads, Canals, Aqueducts, Harbors }

    Troops: Integer;      { direct soldier count, capped 0..30000 }
    Militia: Integer;     { active temporary levy }
    FastCav: Integer;
    Chariots: Integer;
    Fleet: Integer;
    Training: Integer;    { tenths }
    Cohesion: Integer;    { tenths 100..1000 }
    Forts: Integer;       { tenths }

    GenIdx: Byte;
    GenSkill: Byte;
    GenTrait: Byte;       { 0..4 }
    GenYrs: Byte;
    GenWon: Byte;
    GenLost: Byte;
    GenLoy: Integer;
    DepIdx: Byte;
    DepSkill: Byte;
    DepTrait: Byte;
    DepYrs: Byte;
    DepLoy: Integer;

    TechFoc: Byte;        { 0=none, 1..4 }
    TechLv: array[0..3] of Byte;
    TechProg: array[0..3] of Integer;

    StateRel: Byte;
    RelPol: Byte;
    RelInf: Integer;
    RelSat: Integer;
    RelNet: Integer;
    GreatTemp: Byte;
    FaithSh: array[0..6] of Byte;
    HasPet: Boolean;
    PetAcc: Boolean;
    PetTarget: Byte;
    PetYears: Byte;
    HeldSlaves: Integer;
    AllyStrain: array[0..NAT_MAX] of Byte;
  end;

  TCampaign = record
    Active: Boolean;
    Attacker: Byte;
    Defender: Byte;
    Objective: Byte;
    SupMode: Byte;
    RulerLeads: Boolean;
    DistYrs: Byte;
    TurnsLeft: Byte;
    Transit: Byte;
    CounterIdx: Byte;
    SickPct: Byte;
    Troops: Integer;
    Fleet: Integer;
    Progress: Integer;
    Supply: Integer;
  end;

  TWorld = record
    Magic: Integer;
    Year: Integer;
    MaxYears: Integer;
    PlayerId: Byte;
    Climate: Byte;        { 0=Bountiful, 1=Normal, 2=Dry, 3=Drought }
    GameOver: Boolean;
    Endless: Boolean;
    Rng: Real;
    TurnActs: Integer;
    GiftsSent: Byte;
    ProvOwn: array[0..PROV_MAX] of Byte;
    Nat: array[0..NAT_MAX] of TNation;
    Rel: array[0..NAT_MAX, 0..NAT_MAX] of Integer;
    AtWarM: array[0..NAT_MAX] of Byte;
    AlliedM: array[0..NAT_MAX] of Byte;
    TradeM: array[0..NAT_MAX] of Byte;
    Truce: array[0..NAT_MAX, 0..NAT_MAX] of Byte;
    TribOver: array[0..NAT_MAX] of Byte;
    TribAmt: array[0..NAT_MAX] of Integer;
    MilPris: array[0..NAT_MAX, 0..NAT_MAX] of Integer; { tens }
    Camps: array[0..CAMP_MAX] of TCampaign;
    TradeFlow: array[0..NAT_MAX] of Integer;
    TradeGrain: array[0..NAT_MAX] of Integer;
    TradeImp: array[0..NAT_MAX] of Byte;
    DepLetCnt: Byte;
    DepLet: array[0..DEPL_MAX] of Str64;
    ChronHead: Byte;
    ChronCnt: Byte;
    Chron: array[0..CHRON_MAX] of Str64;
  end;

  TGreerRep = record
    OutAgri, OutCraft, OutCap, OutTrade, Prod: Integer;
    MBase, MComp, MMil, Maint, Surplus, DepPct: Integer;
    WarDisPct, AqCovPct: Integer;
  end;

  TGrainRep = record
    Harvest, TradeIn, Need, Net: Integer;
  end;

  TBlockInfo = record
    Blockader: Byte;
    SevPct: Byte;
    ShipsNeed: Integer;
  end;

  TYearSum = record
    Year: Integer;
    OldTreas, OldGrain, OldPop, OldCap, OldStab, OldTroops: Integer;
    OldColl: Byte;
    ClimMsg: Str64;
    NoteCnt: Byte;
    Notes: array[0..NOTE_MAX] of Str64;
    NewsCnt: Byte;
    News: array[0..NEWS_MAX] of Str64;
    DepCnt: Byte;
    DepNotes: array[0..DEPL_MAX] of Str64;
  end;

const
  NatName: array[0..6] of Str36 = (
    'Maritime League of Thalassos',
    'Republic of Orestia',
    'Kingdom of Kratos',
    'Golden Satrapy of Ardasha',
    'Mercantile City of Qart-Melqart',
    'Freeholds of Veldria',
    'Kingdom of Solyma'
  );
  NatShort: array[0..6] of Str12 = (
    'Thalassos', 'Orestia', 'Kratos', 'Ardasha', 'Qart-Melqart', 'Veldria', 'Solyma'
  );
  NatTag: array[0..6] of Str8 = ('THA', 'ORE', 'KRA', 'ARD', 'QAR', 'VEL', 'SOL');
  NatCap: array[0..6] of Str16 = (
    'Kyme', 'Orestium', 'Lakedor', 'Susa-Kalyr', 'Qart-Hadasht', 'Branford', 'Heliopolis'
  );
  NatCurr: array[0..6] of Str12 = (
    'drachmae', 'denarii', 'obols', 'darics', 'shekels', 'marks', 'talents'
  );
  DocName: array[0..6] of Str24 = (
    'Athenian Maritime', 'Roman Civic Legion', 'Spartan Hoplite',
    'Persian Imperial Host', 'Carthaginian Mercenary', 'Frontier Levy', 'Macedonian Phalanx'
  );
  DocShort: array[0..6] of Str12 = (
    'Athenian', 'Roman', 'Spartan', 'Persian', 'Carthaginian', 'Frontier', 'Macedonian'
  );
  DocRefCost: array[0..6] of Integer = (1600, 2200, 2400, 1800, 1700, 1200, 2100);
  DocRefYrs: array[0..6] of Byte = (3, 4, 5, 4, 3, 2, 4);
  { Doctrine combat ratings (% of baseline 100) }
  DocHvy: array[0..6] of Byte = (88, 122, 134, 92, 98, 86, 126);
  DocCav: array[0..6] of Byte = (92, 96, 78, 128, 114, 94, 120);
  DocLgt: array[0..6] of Byte = (118, 96, 88, 112, 108, 126, 92);

  RelName: array[0..6] of Str24 = (
    'Sea-Lords', 'Civic Pantheon', 'Hero Cults',
    'Eternal Flame', 'Temple of Melqart', 'Grove Spirits', 'Solar Canon'
  );
  RelShort: array[0..6] of Str16 = (
    'Sea-Lords', 'Civic Pantheon', 'Hero Cults',
    'Eternal Flame', 'Melqart', 'Grove Spirits', 'Solar Canon'
  );

  ObjName: array[0..4] of Str24 = (
    'Raid Frontier', 'Conquer Province', 'Besiege Capital',
    'Subjugate Realm', 'Raid by Sea'
  );
  TacName: array[0..7] of Str24 = (
    'Advance Heavy Line', 'Flanking Cavalry', 'Skirmish & Volley',
    'Defensive Shield Wall', 'Feigned Retreat', 'Orderly Withdrawal',
    'Terrain Ambush', 'Chariot Shock'
  );
  TerName: array[0..6] of Str16 = (
    'Open Plain', 'Hills', 'Mountain Pass', 'River Ford',
    'Coastal Landing', 'Walled Siege', 'High Road Clash'
  );
  ClimName: array[0..3] of Str12 = ('Bountiful', 'Normal', 'Dry Winds', 'Drought');
  WeaName: array[0..5] of Str12 = ('Bountiful', 'Normal', 'Dry Spell', 'Drought', 'Stormy', 'Floods');
  WeaMult: array[0..5] of Byte = (116, 100, 86, 68, 84, 76);
  TraitName: array[0..4] of Str12 = ('Aggressive', 'Cautious', 'Balanced', 'Brilliant', 'Stubborn');

  TaxName: array[0..3] of Str12 = ('Low', 'Moderate', 'Heavy', 'Punitive');
  LandName: array[0..4] of Str16 = ('Freeholders', 'Small Farms', 'Mixed', 'Noble Estates', 'Latifundia');
  SlaveName: array[0..2] of Str12 = ('Abolished', 'Regulated', 'Unrestricted');
  CoinName: array[0..2] of Str12 = ('Sound Coin', 'Mild Debase', 'Heavy Debase');
  StanceName: array[0..2] of Str12 = ('Expand', 'Maintain', 'Conserve');
  FocusName: array[0..4] of Str12 = ('Balanced', 'Roads', 'Canals', 'Aqueducts', 'Harbors');
  CaptName: array[0..3] of Str12 = ('Ransom', 'Hold 2yr', 'Enslave', 'Release');
  TechName: array[0..4] of Str12 = ('Paused', 'Agronomy', 'Mechanics', 'Civic', 'Philosophy');
  PatrName: array[0..2] of Str12 = ('Minimal', 'Modest', 'Lavish');
  RelPolName: array[0..2] of Str12 = ('Tolerant', 'Patronized', 'Enforced');
  SupName: array[0..2] of Str16 = ('Depot Wagons', 'Forage', 'Tight Rations');
  CovName: array[0..7] of Str16 = (
    'Sabotage Forts', 'Burn Granaries', 'Stir Unrest', 'Bribe Officers',
    'Undermine Ally', 'Steal Scrolls', 'Fifth Column', 'Strike Temples'
  );
  CovCost: array[0..7] of Integer = (450, 500, 450, 550, 400, 350, 750, 500);
  GenNames: array[0..4] of Str12 = ('Themistokles', 'Scipio', 'Leonidas', 'Artaphernes', 'Hamilcar');
  DepNames: array[0..4] of Str12 = ('Perikles', 'Cato', 'Chilon', 'Mardonios', 'Hanno');
  TermName: array[0..3] of Str12 = ('Plain TTY', 'ANSI/VT100', 'ADM-3A/Kayp', 'VT52/TRS80');

  { Resource endowments: 1=Timber, 2=Ore, 4=Grain, 8=Luxury }
  InitEndow: array[0..6] of Byte = (8, 2, 2, 12, 8, 3, 4);

  { March distance in years (1=neighbors/sea-close, 2=distant cross-continent) }
  DistMap: array[0..6, 0..6] of Byte = (
    (1, 1, 2, 2, 1, 1, 2), { 0 Thalassos }
    (1, 1, 1, 1, 2, 1, 2), { 1 Orestia }
    (2, 1, 1, 2, 1, 2, 1), { 2 Kratos }
    (2, 1, 2, 1, 2, 1, 1), { 3 Ardasha }
    (1, 2, 1, 2, 1, 2, 2), { 4 Qart-Melqart }
    (1, 1, 2, 1, 2, 1, 2), { 5 Veldria }
    (2, 2, 1, 1, 2, 2, 1)  { 6 Solyma }
  );

  { Overland transit realm between non-adjacent realms (255=direct/sea) }
  TransitMap: array[0..6, 0..6] of Byte = (
    (255, 255,   1,   1, 255, 255,   2), { Thalassos -> Kratos/Ardasha via Orestia }
    (255, 255, 255, 255,   2, 255,   3), { Orestia -> Qart via Kratos, Solyma via Ardasha }
    (  1, 255, 255,   1, 255,   1, 255), { Kratos -> Ardasha/Veldria via Orestia }
    (  1, 255,   1, 255,   6, 255, 255), { Ardasha -> Kratos via Orestia, Qart via Solyma }
    (255,   2, 255,   6, 255,   1,   2), { Qart -> Orestia/Solyma via Kratos }
    (255, 255,   1, 255,   1, 255,   3), { Veldria -> Kratos via Orestia, Solyma via Ardasha }
    (  2,   3, 255, 255,   2,   3, 255)  { Solyma -> Orestia/Veldria via Ardasha }
  );

  InitProvOwn: array[0..PROV_MAX] of Byte = (
    0,0,0,0,
    5,5,5,5,
    1,1,1,1,1,
    2,2,2,2,
    6,6,6,6,
    3,3,3,3,3,3,
    4,4,4,4
  );

var
  gW: TWorld;
  gWPad: array[0..127] of Byte; { Safe 128-byte sector pad for untyped CP/M BlockRead }
  gYSum: TYearSum;
  gTermMode: Byte;      { 0=Plain TTY, 1=ANSI, 2=ADM-3A, 3=VT52 }
  gPaging: Boolean;
  gPageLines: Integer;
  gHasFixedSeed: Boolean;
  gFixedSeed: Integer;
  gHasProse: Boolean;
  gProseF: file;
  gJumpSub: Byte;       { Overlay dispatch handoff for sub-doors }
