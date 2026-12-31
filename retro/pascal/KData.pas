{$I KDefs.inc}
unit KData;

interface

uses KFixed, KCore, KStrPool, KTypes;

type
  TDocSpec = record
    HeavyInf, LightInf, Cavalry, Naval, Siege: TFixed;
    StandingRatio, MercReliance: TFixed;
    UpkeepCoinK, UpkeepGrainK, TrainBase: TFixed;
    ReformYears: Byte;
    ReformCost: TFixed;
    TerBonus: array[TTerrain] of TFixed;
  end;

  TRelSpec = record
    ParentId: Byte;
    Flags: TRelFlags;
    ScholarRel: TScholarRel;
    BattleFervor, SeasonalBelief, DonationRate, ConvPower, Zeal: TFixed;
  end;

  TProvSpec = record
    Kind: TProvKind;
    InitialOwner: TNationIdx;
    IsCapital: Boolean;
    NbCount: Byte;
    Neighbors: array[0..7] of TProvinceId;
  end;

  TCovertSpec = record
    Cost, BaseSuccess, BaseDetect: TFixed;
  end;

const
  { Fixed-point tables in Q21.10 (1.0 = 1024) }
  DocSpecs: array[TDocIdx] of TDocSpec = (
    { 0: Athenian }
    (HeavyInf:1075; LightInf:973; Cavalry:717; Naval:1485; Siege:1024;
     StandingRatio:358; MercReliance:154; UpkeepCoinK:8704; UpkeepGrainK:1843;
     TrainBase:69632; ReformYears:5; ReformCost:266240;
     TerBonus:(-51, 51, 0, 0, 256, 0)),
    { 1: Spartan }
    (HeavyInf:1516; LightInf:768; Cavalry:563; Naval:563; Siege:768;
     StandingRatio:819; MercReliance:51; UpkeepCoinK:6144; UpkeepGrainK:2458;
     TrainBase:92160; ReformYears:7; ReformCost:327680;
     TerBonus:(102, 0, 307, 154, 0, -154)),
    { 2: Roman }
    (HeavyInf:1311; LightInf:1075; Cavalry:870; Naval:870; Siege:1382;
     StandingRatio:461; MercReliance:51; UpkeepCoinK:7680; UpkeepGrainK:2150;
     TrainBase:79872; ReformYears:6; ReformCost:286720;
     TerBonus:(82, 205, 0, 102, 0, 256)),
    { 3: Carthaginian }
    (HeavyInf:1024; LightInf:1229; Cavalry:1280; Naval:1434; Siege:1126;
     StandingRatio:563; MercReliance:717; UpkeepCoinK:12800; UpkeepGrainK:1946;
     TrainBase:73728; ReformYears:5; ReformCost:307200;
     TerBonus:(154, 51, 0, 0, 225, 0)),
    { 4: Persian }
    (HeavyInf:942; LightInf:1249; Cavalry:1485; Naval:973; Siege:1147;
     StandingRatio:512; MercReliance:256; UpkeepCoinK:9728; UpkeepGrainK:2355;
     TrainBase:67584; ReformYears:6; ReformCost:317440;
     TerBonus:(287, 0, -184, 51, 0, 0)),
    { 5: Macedonian }
    (HeavyInf:1352; LightInf:1024; Cavalry:1382; Naval:768; Siege:1249;
     StandingRatio:768; MercReliance:205; UpkeepCoinK:11264; UpkeepGrainK:2253;
     TrainBase:86016; ReformYears:7; ReformCost:358400;
     TerBonus:(225, -51, 0, 123, 0, 0)),
    { 6: Frontier }
    (HeavyInf:819; LightInf:1382; Cavalry:973; Naval:666; Siege:717;
     StandingRatio:205; MercReliance:51; UpkeepCoinK:4608; UpkeepGrainK:1536;
     TrainBase:63488; ReformYears:4; ReformCost:194560;
     TerBonus:(-154, 287, 225, 154, 0, 0))
  );

  RelSpecs: array[TRelIdx] of TRelSpec = (
    { 0: saronian_civic }
    (ParentId:0; Flags:[]; ScholarRel:srIndependent;
     BattleFervor:307; SeasonalBelief:410; DonationRate:870; ConvPower:410; Zeal:154),
    { 1: saronian_augury }
    (ParentId:0; Flags:[rfUrgesConquest]; ScholarRel:srIndependent;
     BattleFervor:614; SeasonalBelief:563; DonationRate:1024; ConvPower:563; Zeal:410),
    { 2: saronian_martial }
    (ParentId:0; Flags:[rfUrgesConquest]; ScholarRel:srTraditionalist;
     BattleFervor:922; SeasonalBelief:461; DonationRate:768; ConvPower:461; Zeal:563),
    { 3: solymic_solar }
    (ParentId:1; Flags:[rfMonotheistic, rfIntolerant]; ScholarRel:srUnified;
     BattleFervor:666; SeasonalBelief:973; DonationRate:1280; ConvPower:870; Zeal:512),
    { 4: flame_ardasha }
    (ParentId:2; Flags:[rfMonotheistic, rfIntolerant, rfUrgesConquest, rfOpposesMed]; ScholarRel:srConflict;
     BattleFervor:870; SeasonalBelief:819; DonationRate:1331; ConvPower:1075; Zeal:922),
    { 5: melqart_covenant }
    (ParentId:3; Flags:[rfMonotheistic, rfIntolerant, rfUrgesConquest, rfOpposesMed]; ScholarRel:srConflict;
     BattleFervor:768; SeasonalBelief:870; DonationRate:1485; ConvPower:768; Zeal:768),
    { 6: sylvan_hearth }
    (ParentId:4; Flags:[]; ScholarRel:srIndependent;
     BattleFervor:256; SeasonalBelief:512; DonationRate:563; ConvPower:307; Zeal:102)
  );

  CovertSpecs: array[TCovertOp] of TCovertSpec = (
    (Cost:66560; BaseSuccess:635; BaseDetect:287),
    (Cost:87040; BaseSuccess:573; BaseDetect:348),
    (Cost:76800; BaseSuccess:594; BaseDetect:328),
    (Cost:92160; BaseSuccess:563; BaseDetect:358),
    (Cost:61440; BaseSuccess:676; BaseDetect:266),
    (Cost:81920; BaseSuccess:655; BaseDetect:307),
    (Cost:56320; BaseSuccess:717; BaseDetect:102),
    (Cost:81920; BaseSuccess:563; BaseDetect:369)
  );

  { Direct-neighbor geography matrix: 0=none, 1=land, 2=sea }
  GeoKind: array[TNationIdx, TNationIdx] of Byte = (
    ( 0,  2,  2,  0,  2,  2,  2),
    ( 2,  0,  1,  1,  0,  1,  1),
    ( 2,  1,  0,  0,  2,  0,  1),
    ( 0,  1,  0,  0,  2,  1,  1),
    ( 2,  0,  2,  2,  0,  0,  2),
    ( 2,  1,  0,  1,  0,  0,  0),
    ( 2,  1,  1,  1,  2,  0,  0)
  );

  GeoTerrain: array[TNationIdx, TNationIdx] of TTerrain = (
    (terCoastal, terCoastal, terCoastal, terPlain,   terCoastal, terCoastal, terCoastal),
    (terCoastal, terPlain,   terPass,    terPlain,   terPlain,   terRiver,   terRiver),
    (terCoastal, terPass,    terPass,    terPlain,   terCoastal, terHills,   terPass),
    (terPlain,   terPlain,   terPlain,   terPlain,   terCoastal, terHills,   terPlain),
    (terCoastal, terPlain,   terCoastal, terCoastal, terCoastal, terPlain,   terCoastal),
    (terCoastal, terRiver,   terHills,   terHills,   terPlain,   terHills,   terPlain),
    (terCoastal, terRiver,   terPass,    terPlain,   terCoastal, terPlain,   terRiver)
  );

  { 31 provinces indexed 0..30 }
  ProvSpecs: array[TProvIdx] of TProvSpec = (
    (Kind:pkMining;      InitialOwner:0; IsCapital:False; NbCount:3; Neighbors:(1,2,4,-1,-1,-1,-1,-1)),
    (Kind:pkPort;        InitialOwner:0; IsCapital:False; NbCount:4; Neighbors:(0,2,4,8,-1,-1,-1,-1)),
    (Kind:pkPort;        InitialOwner:0; IsCapital:True;  NbCount:4; Neighbors:(0,1,3,8,-1,-1,-1,-1)),
    (Kind:pkFortress;    InitialOwner:0; IsCapital:False; NbCount:4; Neighbors:(2,8,13,27,-1,-1,-1,-1)),
    (Kind:pkTimber;      InitialOwner:5; IsCapital:False; NbCount:4; Neighbors:(5,8,1,0,-1,-1,-1,-1)),
    (Kind:pkTimber;      InitialOwner:5; IsCapital:True;  NbCount:4; Neighbors:(4,6,8,9,-1,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:5; IsCapital:False; NbCount:4; Neighbors:(5,7,9,21,-1,-1,-1,-1)),
    (Kind:pkMining;      InitialOwner:5; IsCapital:False; NbCount:3; Neighbors:(6,21,22,-1,-1,-1,-1,-1)),
    (Kind:pkPort;        InitialOwner:1; IsCapital:False; NbCount:8; Neighbors:(9,10,12,4,5,13,2,1)),
    (Kind:pkBreadbasket; InitialOwner:1; IsCapital:False; NbCount:6; Neighbors:(8,10,11,5,6,21,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:1; IsCapital:True;  NbCount:4; Neighbors:(8,9,11,12,-1,-1,-1,-1)),
    (Kind:pkSteppe;      InitialOwner:1; IsCapital:False; NbCount:5; Neighbors:(9,10,12,21,17,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:1; IsCapital:False; NbCount:6; Neighbors:(8,10,11,13,14,17,-1,-1)),
    (Kind:pkMining;      InitialOwner:2; IsCapital:False; NbCount:5; Neighbors:(14,15,8,12,3,-1,-1,-1)),
    (Kind:pkFortress;    InitialOwner:2; IsCapital:False; NbCount:5; Neighbors:(13,15,16,12,17,-1,-1,-1)),
    (Kind:pkFortress;    InitialOwner:2; IsCapital:True;  NbCount:5; Neighbors:(13,14,16,30,29,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:2; IsCapital:False; NbCount:4; Neighbors:(14,15,17,19,-1,-1,-1,-1)),
    (Kind:pkMining;      InitialOwner:6; IsCapital:False; NbCount:6; Neighbors:(18,19,11,12,14,16,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:6; IsCapital:True;  NbCount:5; Neighbors:(17,19,20,26,25,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:6; IsCapital:False; NbCount:5; Neighbors:(17,18,20,16,30,-1,-1,-1)),
    (Kind:pkSteppe;      InitialOwner:6; IsCapital:False; NbCount:3; Neighbors:(18,19,26,-1,-1,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:3; IsCapital:False; NbCount:7; Neighbors:(22,23,25,6,7,9,11,-1)),
    (Kind:pkSteppe;      InitialOwner:3; IsCapital:False; NbCount:4; Neighbors:(21,23,24,7,-1,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:3; IsCapital:True;  NbCount:4; Neighbors:(21,22,24,25,-1,-1,-1,-1)),
    (Kind:pkPort;        InitialOwner:3; IsCapital:False; NbCount:3; Neighbors:(22,23,26,-1,-1,-1,-1,-1)),
    (Kind:pkSteppe;      InitialOwner:3; IsCapital:False; NbCount:4; Neighbors:(21,23,26,18,-1,-1,-1,-1)),
    (Kind:pkMining;      InitialOwner:3; IsCapital:False; NbCount:4; Neighbors:(24,25,20,30,-1,-1,-1,-1)),
    (Kind:pkPort;        InitialOwner:4; IsCapital:False; NbCount:2; Neighbors:(28,3,-1,-1,-1,-1,-1,-1)),
    (Kind:pkPort;        InitialOwner:4; IsCapital:True;  NbCount:2; Neighbors:(27,29,-1,-1,-1,-1,-1,-1)),
    (Kind:pkBreadbasket; InitialOwner:4; IsCapital:False; NbCount:3; Neighbors:(28,30,15,-1,-1,-1,-1,-1)),
    (Kind:pkMining;      InitialOwner:4; IsCapital:False; NbCount:4; Neighbors:(29,15,19,26,-1,-1,-1,-1))
  );

  DefaultGuileTbl: array[TNationIdx] of TTraitRating = (8, 6, 4, 7, 9, 5, 6);

  HomeTerrainTbl: array[TNationIdx] of TTerrain = (
    terHills, terPlain, terPass, terPlain, terPlain, terHills, terRiver
  );

  { Initial works weights in per-mille (sum = 1000) -- 28 bytes instead of 168! }
  InitWorksPM: array[TNationIdx, TWorkKind] of Word = (
    (220, 150, 260, 370),
    (340, 200, 250, 210),
    (430, 250, 110, 210),
    (325, 300, 200, 175),
    (180, 180, 240, 400),
    (350, 300,  50, 300),
    (150, 380, 265, 205)
  );

  InitRelations: array[TNationIdx, TNationIdx] of TRelScore = (
    (  0,  15, -35, -10, -25,  28,  22),
    ( 15,   0, -18, -22, -12,  20,  18),
    (-35, -18,   0, -10,   5,  -8, -15),
    (-10, -22, -10,   0,  14, -12, -15),
    (-25, -12,   5,  14,   0,   5,  24),
    ( 28,  20,  -8, -12,   5,   0,  20),
    ( 22,  18, -15, -15,  24,  20,   0)
  );

  { Tactic matchup matrix in signed percentage points (-22..+24) -- 64 bytes instead of 384! }
  TacticMatchupPct: array[TTactic, TTactic] of ShortInt = (
    (  0, -12,  14,   0, -18,   0,  -6, -20),
    ( 16,   0,  15, -14,   0,   0,  -4,  -6),
    (-10, -14,   0,  12,   0,   0,  12,  20),
    (  8,  16,   0,   0,  14,   0,  10,   6),
    ( 22,  12,   0, -16,   0,   0,  14,  12),
    (  0,   0,   0,   0,   0,   0,   0,   0),
    ( 10,   6, -10,  -8, -12,   0,   0,  16),
    ( 24,   8, -22,  -6, -12,   0, -18,   0)
  );

function NationName(id: TNationId): string;
function NationShort(id: TNationId): string;
function NationCapital(id: TNationId): string;
function NationCurrency(id: TNationId): string;
function NationRegionDesc(id: TNationId): string;
function NationSocietyDesc(id: TNationId): string;

function DocName(id: TDoctrineId): string;
function DocShort(id: TDoctrineId): string;
function DocStrengths(id: TDoctrineId): string;
function DocWeaknesses(id: TDoctrineId): string;

function RelName(id: TReligionId): string;
function RelShort(id: TReligionId): string;
function RelPriesthood(id: TReligionId): string;
function RelShareParent(a, b: TReligionId): Boolean;

function ProvName(id: TProvinceId): string;
function TerrainName(t: TTerrain): string;
function ObjectiveName(o: TObjective): string;
function TacticName(t: TTactic): string;
function TacticHint(t: TTactic): string;
function CovertName(op: TCovertOp): string;
function CovertShort(op: TCovertOp): string;
function WeatherName(w: TWeatherKind): string;
function ClimateName(c: TClimatePhase): string;
function TaxName(t: TTaxLevel): string;
function LandPolName(l: TLandPolicy): string;
function CapStanceName(s: TCapitalStance): string;
function WorksFocusName(f: TWorksFocus): string;
function WorkKindName(k: TWorkKind): string;
function PatronName(p: TTechPatron): string;
function SlaveryName(s: TSlaveryPol): string;
function CoinPolName(c: TCoinPolicy): string;
function CaptivePolName(c: TCaptivePol): string;
function ServiceTermName(t: TServiceTerm): string;
function TechFocusName(f: TTechFocus): string;
function ReligPolName(p: TReligPolicy): string;
function SupplyModeName(m: TSupplyMode): string;

function GenRosterName(n: TNationId; idx: Integer): string;
function DepRosterName(n: TNationId; idx: Integer): string;
function GenTraitName(idx: Integer): string;
function DepPersName(idx: Integer): string;
procedure GetCandidateGeneral(idx: Integer; var name, trait: string; var comp: Byte);
procedure GetCandidateDeputy(idx: Integer; var name, pers: string; var comp: Byte);

procedure PrintWorldOverview;

function IsDirectNeighbor(src, dst: TNationId): Boolean;
procedure GetDirectRoute(src, dst: TNationId; var r: TRouteInfo; var found: Boolean);
procedure GetBestRoute(src, dst: TNationId; allowSea: Boolean; var r: TRouteInfo);
function FindTransitRoutes(src, dst: TNationId; allowSea: Boolean;
                           var outRoutes: array of TRouteInfo; maxOut: Integer): Integer;

implementation

function NationName(id: TNationId): string;
begin
  case id of
    0: NationName := PS('The League of Thalassos');
    1: NationName := PS('The Republic of Orestia');
    2: NationName := PS('The Iron Ephorate of Kratos');
    3: NationName := PS('The Golden Satrapy of Ardasha');
    4: NationName := PS('The Suffetate of Qart-Melqart');
    5: NationName := PS('The River Confederacy of Veldria');
    6: NationName := PS('The Sun-Temples of Solyma');
  else NationName := PS('Unknown');
  end;
end;

function NationShort(id: TNationId): string;
begin
  case id of
    0: NationShort := 'Thalassos';
    1: NationShort := 'Orestia';
    2: NationShort := 'Kratos';
    3: NationShort := 'Ardasha';
    4: NationShort := 'Qart-Melqart';
    5: NationShort := 'Veldria';
    6: NationShort := 'Solyma';
  else NationShort := 'Unknown';
  end;
end;

function NationCapital(id: TNationId): string;
begin
  case id of
    0: NationCapital := 'Kyme-on-the-Sound';
    1: NationCapital := 'Orestium';
    2: NationCapital := 'Lakedor';
    3: NationCapital := 'Susa-Kalyr';
    4: NationCapital := 'Qart-Hadasht';
    5: NationCapital := 'Branford';
    6: NationCapital := 'Heliopolis-Solyma';
  else NationCapital := 'Capital';
  end;
end;

function NationCurrency(id: TNationId): string;
begin
  case id of
    0: NationCurrency := 'Silver Staters';
    1: NationCurrency := 'Silver Drachms';
    2: NationCurrency := 'Iron Obeloi';
    3: NationCurrency := 'Gold Dariks';
    4: NationCurrency := 'Silver Shekels';
    5: NationCurrency := 'Copper Talons';
    6: NationCurrency := 'Electrum Minas';
  else NationCurrency := 'Coin';
  end;
end;

function NationRegionDesc(id: TNationId): string;
begin
  case id of
    0: NationRegionDesc := PS('Western Archipelago & Rocky Headlands on the Gulf of Saron');
    1: NationRegionDesc := PS('Fertile Central Valley of the Great River Halyx');
    2: NationRegionDesc := PS('Fortified Highland Basin & Southern Mountain Passes');
    3: NationRegionDesc := PS('Broad Eastern Plains, Royal Roads & Steppe Marches');
    4: NationRegionDesc := PS('Southern Barrier Isles & Fertile Cape across the Gulf of Saron');
    5: NationRegionDesc := PS('Northern Timberlands, Twin Rivers & Copper Hills');
    6: NationRegionDesc := PS('Ancient Southern River Oasis & Terraced Foothills');
  else NationRegionDesc := '';
  end;
end;

function NationSocietyDesc(id: TNationId): string;
begin
  case id of
    0: NationSocietyDesc := PS('A seafaring merchant league of shipwrights, potters, and silver-changers. Stony headlands cannot feed its ports; Thalassos lives by its oars, trade pacts, and grain brought over water.');
    1: NationSocietyDesc := PS('A vigorous civic republic raised upon freeholding country towns along the Halyx, even as senatorial grandees buy up indebted plots to work broad estates with war captives.');
    2: NationSocietyDesc := PS('A stern warrior oligarchy set over a subjected multitude of bound helots. Silver is spurned by law for iron spits and barrack discipline, yet it lives in dread of a rising among its bondmen.');
    3: NationSocietyDesc := PS('A splendid eastern monarchy of royal post-roads, watered gardens, horse plains, and full tribute-chests, though the yearly upkeep of palaces and canals already strains its domains.');
    4: NationSocietyDesc := PS('A mercantile commonwealth of master mariners, silver-factors, and coastal planters. Hired companies throng its harbors while slave-worked plantations tax the thin soils of the cape.');
    5: NationSocietyDesc := PS('A loose confederacy of freeholding clans, timber-rafters, and hill-miners in the north. Coin is scarce and stone monuments few, leaving unbroken soil, tall timber, and room to grow.');
    6: NationSocietyDesc := PS('The oldest seat of letters in Kalyria, governed from ancient temple-precincts by astronomers, physicians, and scribes; yet fields grown salt from ages of irrigation leave scant margin.');
  else NationSocietyDesc := '';
  end;
end;

function DocName(id: TDoctrineId): string;
begin
  case id of
    0: DocName := PS('Civic Hoplite & Trireme Fleet (Athenian)');
    1: DocName := PS('Warrior-Caste Phalanx (Spartan)');
    2: DocName := PS('Manipular Citizen-Levy & Engineers (Roman)');
    3: DocName := PS('Mercenary & Naval Combine (Carthaginian)');
    4: DocName := PS('Imperial Cavalry & Provincial Levies (Persian)');
    5: DocName := PS('Pike Phalanx & Companion Cavalry (Macedonian)');
    6: DocName := PS('Frontier Militia & Forest Skirmishers');
  else DocName := 'Unknown';
  end;
end;

function DocShort(id: TDoctrineId): string;
begin
  case id of
    0: DocShort := 'Athenian';
    1: DocShort := 'Spartan';
    2: DocShort := 'Roman';
    3: DocShort := 'Carthaginian';
    4: DocShort := 'Persian';
    5: DocShort := 'Macedonian';
    6: DocShort := 'Frontier';
  else DocShort := 'Unknown';
  end;
end;

function DocStrengths(id: TDoctrineId): string;
begin
  case id of
    0: DocStrengths := PS('Mastery at sea, swift coastal raids, stout harbor defenses, modest land upkeep.');
    1: DocStrengths := PS('Unmatched discipline and nerve in heavy line; formidable in defiles and pitched battle.');
    2: DocStrengths := PS('Steady on every ground, masterful in siegeworks and camps, deep citizen reserves.');
    3: DocStrengths := PS('Supple combined arms and formidable sea power sparing citizen husbandmen.');
    4: DocStrengths := PS('Commanding cavalry and archery, deep provincial levies, ample siege engineers.');
    5: DocStrengths := PS('Deadly concert of pike and heavy horse, seasoned regular ranks, siege engines.');
    6: DocStrengths := PS('Lightest upkeep of all traditions, deadly in hills and passes, sparing of harvest.');
  else DocStrengths := '';
  end;
end;

function DocWeaknesses(id: TDoctrineId): string;
begin
  case id of
    0: DocWeaknesses := PS('Thin cavalry on open plains; citizen levies chafe on long campaigns.');
    1: DocWeaknesses := PS('Scant citizen reserves, weak fleet and siegecraft, peril of helot unrest.');
    2: DocWeaknesses := PS('Modest cavalry; recruiting base withers if great estates swallow smallholders.');
    3: DocWeaknesses := PS('Costly in coin; hired companies waver when pay falls into arrears.');
    4: DocWeaknesses := PS('Cramped in mountain passes; demands heavy grain and coin in the field.');
    5: DocWeaknesses := PS('Heavy standing outlay in silver, slow to school, modest war fleet.');
    6: DocWeaknesses := PS('Ill-suited to pitched battle on open plains or slow sieges of walled cities.');
  else DocWeaknesses := '';
  end;
end;

function RelName(id: TReligionId): string;
begin
  case id of
    0: RelName := PS('Saronian Civic Cult (Sea & Agora Branch)');
    1: RelName := PS('Saronian State Augury (Halyx Rite)');
    2: RelName := PS('Saronian Hero-Cult (Iron Rite)');
    3: RelName := PS('The Solar Canon (Sun-Temples of Solyma)');
    4: RelName := PS('Order of the Eternal Flame');
    5: RelName := PS('Covenant of Ba''al-Melqart');
    6: RelName := PS('Old Hearth & Twin-River Lore');
  else RelName := 'Unknown';
  end;
end;

function RelShort(id: TReligionId): string;
begin
  case id of
    0: RelShort := 'Saronian Civic';
    1: RelShort := 'Saronian Augury';
    2: RelShort := 'Saronian Iron Rite';
    3: RelShort := 'Solar Canon';
    4: RelShort := 'Eternal Flame';
    5: RelShort := 'Ba''al-Melqart';
    6: RelShort := 'Hearth & River';
  else RelShort := 'Unknown';
  end;
end;

function RelPriesthood(id: TReligionId): string;
begin
  case id of
    0: RelPriesthood := PS('Oracle-Wardens of the Gulf');
    1: RelPriesthood := PS('College of Halyx Augurs');
    2: RelPriesthood := PS('Priests of the Twin Heroes');
    3: RelPriesthood := PS('College of Sun-Scribes');
    4: RelPriesthood := PS('High Magi of the Eternal Flame');
    5: RelPriesthood := PS('High Sanctuary of Melqart');
    6: RelPriesthood := PS('Keepers of the Sacred Ash');
  else RelPriesthood := 'Priesthood';
  end;
end;

function RelShareParent(a, b: TReligionId): Boolean;
begin
  if (a < 0) or (b < 0) or (a >= RELIGION_COUNT) or (b >= RELIGION_COUNT) then
    RelShareParent := False
  else
    RelShareParent := RelSpecs[a].ParentId = RelSpecs[b].ParentId;
end;

function ProvName(id: TProvinceId): string;
begin
  case id of
    0:  ProvName := 'Ostrakon Isle';
    1:  ProvName := 'Sound of Kyme';
    2:  ProvName := 'Kyme-on-the-Sound';
    3:  ProvName := 'Cape Lykos';
    4:  ProvName := 'West Timberlands';
    5:  ProvName := 'Branford';
    6:  ProvName := 'Twin Rivers';
    7:  ProvName := 'Copper Hills';
    8:  ProvName := 'Saronian Coast';
    9:  ProvName := 'Upper Halyx';
    10: ProvName := 'Orestium';
    11: ProvName := 'Royal Road Marches';
    12: ProvName := 'Lower Halyx Vale';
    13: ProvName := 'West Crags';
    14: ProvName := 'Iron Pass';
    15: ProvName := 'Lakedor';
    16: ProvName := 'Highland Basin';
    17: ProvName := 'Terraced Foothills';
    18: ProvName := 'Heliopolis-Solyma';
    19: ProvName := 'Halyx Delta';
    20: ProvName := 'Oasis Terraces';
    21: ProvName := 'Western Plains';
    22: ProvName := 'Northern Steppe';
    23: ProvName := 'Susa-Kalyr';
    24: ProvName := 'Eastern Estuary';
    25: ProvName := 'Central Steppe';
    26: ProvName := 'Steppe Marches';
    27: ProvName := 'Western Harbor';
    28: ProvName := 'Qart-Hadasht';
    29: ProvName := 'Eastern Promontory';
    30: ProvName := 'Barrier Isles';
  else ProvName := 'Province';
  end;
end;

function TerrainName(t: TTerrain): string;
begin
  case t of
    terPlain:   TerrainName := 'plain';
    terHills:   TerrainName := 'hills';
    terPass:    TerrainName := 'pass';
    terRiver:   TerrainName := 'river';
    terCoastal: TerrainName := 'coastal';
    terSiege:   TerrainName := 'siege';
  end;
end;

function ObjectiveName(o: TObjective): string;
begin
  case o of
    objRaid:           ObjectiveName := 'raid';
    objConquerBorder:  ObjectiveName := 'border conquest';
    objBesiegeCapital: ObjectiveName := 'siege';
    objSubjugate:      ObjectiveName := 'subjugation';
    objNavalRaid:      ObjectiveName := 'coastal raid';
  end;
end;

function TacticName(t: TTactic): string;
begin
  case t of
    tacPhalanx:      TacticName := PS('Advance Heavy Line');
    tacFlankCav:     TacticName := PS('Flanking Envelopment');
    tacSkirmish:     TacticName := PS('Skirmish & Missile Volley');
    tacShieldWall:   TacticName := PS('Defensive Anchor & Entrench');
    tacFeignedRet:   TacticName := PS('Feigned Retreat & Ambush');
    tacWithdraw:     TacticName := PS('Orderly Withdrawal');
    tacAmbush:       TacticName := PS('Local Ambush & Swarm');
    tacChariotShock: TacticName := PS('War-Chariot Shock Charge');
  end;
end;

function TacticHint(t: TTactic): string;
begin
  case t of
    tacPhalanx:      TacticHint := PS('Strong vs Skirmish | Weak vs Flanking & Feigned Retreat');
    tacFlankCav:     TacticHint := PS('Strong vs Heavy Line & Skirmish | Weak vs Defensive Anchor');
    tacSkirmish:     TacticHint := PS('Strong vs Defensive Anchor | Weak vs Heavy Line & Flanking');
    tacShieldWall:   TacticHint := PS('Strong vs Flanking, Heavy Line & Ambush | Weak vs Skirmish');
    tacFeignedRet:   TacticHint := PS('Strong vs Heavy Line & Flanking | Weak vs Defensive Anchor');
    tacWithdraw:     TacticHint := PS('Cedes the field immediately with light casualties');
    tacAmbush:       TacticHint := PS('Strong vs Heavy Line & Flanking | Weak vs Skirmish & Shield Wall');
    tacChariotShock: TacticHint := PS('Shatters Heavy Line on Plains | Countered by Skirmishers, Hills & Mud');
  end;
end;

function CovertName(op: TCovertOp): string;
begin
  case op of
    copSabForts:      CovertName := PS('Sabotage Fortifications');
    copSabFleet:      CovertName := PS('Burn Dockyards & Fleet');
    copSabBarracks:   CovertName := PS('Sabotage Barracks & Stores');
    copSabInfra:      CovertName := PS('Sabotage Civic Infrastructure');
    copFomentUnrest:  CovertName := PS('Foment Domestic Unrest');
    copUndermineAlly: CovertName := PS('Undermine Foreign Alliance / Ties');
    copSpreadFaith:   CovertName := PS('Send Missionaries of Our Faith');
    copStrikeTemples: CovertName := PS('Burn Temples & Seize Priests');
  end;
end;

function CovertShort(op: TCovertOp): string;
begin
  case op of
    copSabForts:      CovertShort := 'Forts';
    copSabFleet:      CovertShort := 'Dockyards';
    copSabBarracks:   CovertShort := 'Barracks';
    copSabInfra:      CovertShort := 'Civic works';
    copFomentUnrest:  CovertShort := 'Stir unrest';
    copUndermineAlly: CovertShort := 'Split allies';
    copSpreadFaith:   CovertShort := 'Preachers';
    copStrikeTemples: CovertShort := 'Temples';
  end;
end;

function WeatherName(w: TWeatherKind): string;
begin
  case w of
    weaNormal:         WeatherName := 'Normal';
    weaBountifulRains: WeatherName := 'Bountiful Rains';
    weaDrySpell:       WeatherName := 'Dry Spell';
    weaSevereDrought:  WeatherName := 'Severe Drought';
    weaHeavyFloods:    WeatherName := 'Heavy Floods';
    weaTempestuous:    WeatherName := 'Tempestuous Seas';
    weaStormy:         WeatherName := 'Stormy';
  end;
end;

function ClimateName(c: TClimatePhase): string;
begin
  case c of
    cliTemperate:     ClimateName := 'Temperate';
    cliWarmWet:       ClimateName := 'Warm & Wet';
    cliDrySpell:      ClimateName := 'Dry Spell';
    cliCoolWet:       ClimateName := 'Cool & Stormy';
    cliSevereDrought: ClimateName := 'Severe Drought';
  end;
end;

function TaxName(t: TTaxLevel): string;
begin
  case t of
    taxLow:      TaxName := 'low';
    taxModerate: TaxName := 'moderate';
    taxHeavy:    TaxName := 'heavy';
    taxPunitive: TaxName := 'punitive';
  end;
end;

function LandPolName(l: TLandPolicy): string;
begin
  case l of
    landFavorSmall:   LandPolName := 'smallholders';
    landBalanced:     LandPolName := 'balanced';
    landFavorEstates: LandPolName := 'great estates';
    landFallow:       LandPolName := 'resting fallow';
    landUrbanCrafts:  LandPolName := 'towns & crafts';
  end;
end;

function CapStanceName(s: TCapitalStance): string;
begin
  case s of
    capExpand:   CapStanceName := 'expand';
    capMaintain: CapStanceName := 'maintain';
    capRetrench: CapStanceName := 'retrench';
  end;
end;

function WorksFocusName(f: TWorksFocus): string;
begin
  case f of
    wfBalanced:  WorksFocusName := 'balanced';
    wfRoads:     WorksFocusName := 'roads';
    wfCanals:    WorksFocusName := 'canals';
    wfAqueducts: WorksFocusName := 'aqueducts';
    wfHarbors:   WorksFocusName := 'harbors';
  end;
end;

function WorkKindName(k: TWorkKind): string;
begin
  case k of
    wkRoads:     WorkKindName := 'Roads';
    wkCanals:    WorkKindName := 'Canals';
    wkAqueducts: WorkKindName := 'Aqueducts';
    wkHarbors:   WorkKindName := 'Harbors';
  end;
end;

function PatronName(p: TTechPatron): string;
begin
  case p of
    patNone:     PatronName := 'none';
    patModest:   PatronName := 'modest';
    patGenerous: PatronName := 'generous';
  end;
end;

function SlaveryName(s: TSlaveryPol): string;
begin
  case s of
    slvStatusQuo: SlaveryName := 'status quo';
    slvCurb:      SlaveryName := 'curb it';
    slvExpand:    SlaveryName := 'expand it';
  end;
end;

function CoinPolName(c: TCoinPolicy): string;
begin
  case c of
    coinSound:       CoinPolName := 'sound';
    coinMildDebase:  CoinPolName := 'mildly debased';
    coinHeavyDebase: CoinPolName := 'heavily debased';
  end;
end;

function CaptivePolName(c: TCaptivePol): string;
begin
  case c of
    capHold:    CaptivePolName := 'hold';
    capEnslave: CaptivePolName := 'enslave';
    capRansom:  CaptivePolName := 'ransom';
    capRelease: CaptivePolName := 'release';
  end;
end;

function ServiceTermName(t: TServiceTerm): string;
begin
  case t of
    stShortTerm: ServiceTermName := 'short term (4 yr)';
    stCareer:    ServiceTermName := 'career (25 yr)';
  end;
end;

function TechFocusName(f: TTechFocus): string;
begin
  case f of
    tfNone:       TechFocusName := 'none';
    tfAgronomy:   TechFocusName := 'agronomy';
    tfMechanics:  TechFocusName := 'mechanics';
    tfCivic:      TechFocusName := 'civic';
    tfPhilosophy: TechFocusName := 'philosophy';
  end;
end;

function ReligPolName(p: TReligPolicy): string;
begin
  case p of
    rpPatronize: ReligPolName := 'patronize';
    rpBalanced:  ReligPolName := 'balanced';
    rpRestrain:  ReligPolName := 'restrain';
  end;
end;

function SupplyModeName(m: TSupplyMode): string;
begin
  case m of
    supNormal: SupplyModeName := 'depot wagons';
    supForage: SupplyModeName := 'foraging';
    supTight:  SupplyModeName := 'tight rations';
  end;
end;

function GenRosterName(n: TNationId; idx: Integer): string;
var
  k: Integer;
begin
  k := idx mod 6; if k < 0 then Inc(k, 6);
  case n * 6 + k of
    0: GenRosterName := 'Timotheos of Kyme';   1: GenRosterName := 'Chabrias';
    2: GenRosterName := 'Iphikrates';          3: GenRosterName := 'Phokion';
    4: GenRosterName := 'Alkibiades';          5: GenRosterName := 'Konon';
    6: GenRosterName := 'Lucius Aemilius';     7: GenRosterName := 'Gaius Claudius';
    8: GenRosterName := 'Publius Scipio';      9: GenRosterName := 'Tiberius Sempronius';
   10: GenRosterName := 'Quintus Fabius';     11: GenRosterName := 'Marcus Marcellus';
   12: GenRosterName := 'Agesilaos';          13: GenRosterName := 'Kallikratidas';
   14: GenRosterName := 'Gylippos of Lakedor';15: GenRosterName := 'Kleomenes';
   16: GenRosterName := 'Brasidas the Younger';17: GenRosterName := 'Nikomachos';
   18: GenRosterName := 'Megabyzos';          19: GenRosterName := 'Gobryas';
   20: GenRosterName := 'Pharnabazos';        21: GenRosterName := 'Mithradates';
   22: GenRosterName := 'Ariobarzanes';       23: GenRosterName := 'Bagoas';
   24: GenRosterName := 'Mago Barqa';         25: GenRosterName := 'Himilco';
   26: GenRosterName := 'Bomilcar';           27: GenRosterName := 'Adherbal';
   28: GenRosterName := 'Carthalo';           29: GenRosterName := 'Hanno the Navigator';
   30: GenRosterName := 'Cadoc of the Ford';  31: GenRosterName := 'Gareth Ash-Spear';
   32: GenRosterName := 'Taranis';            33: GenRosterName := 'Brynjar';
   34: GenRosterName := 'Ronan of Twin Rivers';35: GenRosterName := 'Maelgwyn';
   36: GenRosterName := 'Khnumhotep';         37: GenRosterName := 'Merneptah';
   38: GenRosterName := 'Ahmose';             39: GenRosterName := 'Psamtik';
   40: GenRosterName := 'Nekau';              41: GenRosterName := 'Khaemwaset';
  else GenRosterName := 'Kalyros';
  end;
end;

function DepRosterName(n: TNationId; idx: Integer): string;
var
  k: Integer;
begin
  k := idx mod 6; if k < 0 then Inc(k, 6);
  case n * 6 + k of
    0: DepRosterName := 'Aristeides';          1: DepRosterName := 'Themistokles';
    2: DepRosterName := 'Euboulos';            3: DepRosterName := 'Lycurgos';
    4: DepRosterName := 'Hyperides';           5: DepRosterName := 'Demades';
    6: DepRosterName := 'Appius Claudius';     7: DepRosterName := 'Marcus Porcius';
    8: DepRosterName := 'Titus Manlius';       9: DepRosterName := 'Servius Sulpicius';
   10: DepRosterName := 'Aulus Postumius';    11: DepRosterName := 'Gnaeus Domitius';
   12: DepRosterName := 'Chilon';             13: DepRosterName := 'Sthenelaidas';
   14: DepRosterName := 'Endios';             15: DepRosterName := 'Antalkidas';
   16: DepRosterName := 'Epitadeus';          17: DepRosterName := 'Agis';
   18: DepRosterName := 'Otanes';             19: DepRosterName := 'Artaxerxes the Scribe';
   20: DepRosterName := 'Bardiya';            21: DepRosterName := 'Tissaphernes';
   22: DepRosterName := 'Orontes';            23: DepRosterName := 'Autophradates';
   24: DepRosterName := 'Bostar';             25: DepRosterName := 'Gisgo the Elder';
   26: DepRosterName := 'Malchus';            27: DepRosterName := 'Hasdrubal the Fair';
   28: DepRosterName := 'Hamilcar the Wise';  29: DepRosterName := 'Hannibal the Scribe';
   30: DepRosterName := 'Oswin';              31: DepRosterName := 'Eadric of Branford';
   32: DepRosterName := 'Bram';               33: DepRosterName := 'Cedric';
   34: DepRosterName := 'Torvald';            35: DepRosterName := 'Dunstan';
   36: DepRosterName := 'Imhotep';            37: DepRosterName := 'Hemiunu';
   38: DepRosterName := 'Ptahhotep';          39: DepRosterName := 'Rekhmire';
   40: DepRosterName := 'Senenmut';           41: DepRosterName := 'Amenhotep';
  else DepRosterName := 'Kallistratos';
  end;
end;

function GenTraitName(idx: Integer): string;
begin
  case idx mod 5 of
    0: GenTraitName := 'Tactician';
    1: GenTraitName := 'Aggressive';
    2: GenTraitName := 'Cautious';
    3: GenTraitName := 'Siegecraft';
    4: GenTraitName := 'Inspirational';
  else GenTraitName := 'Tactician';
  end;
end;

function DepPersName(idx: Integer): string;
begin
  case idx mod 5 of
    0: DepPersName := 'Cautious Steward';
    1: DepPersName := 'Scholarly Patron';
    2: DepPersName := 'Populist Reformer';
    3: DepPersName := 'Warhawk';
    4: DepPersName := 'Ambitious Oligarch';
  else DepPersName := 'Cautious Steward';
  end;
end;

procedure GetCandidateGeneral(idx: Integer; var name, trait: string; var comp: Byte);
begin
  case idx of
    0: begin name := 'Klearchos of Saron';   trait := 'Tactician';     comp := 8; end;
    1: begin name := 'Drakon the Bold';      trait := 'Aggressive';    comp := 7; end;
    2: begin name := 'Fabius the Watcher';   trait := 'Cautious';      comp := 8; end;
    3: begin name := 'Demetrios Poliorket';  trait := 'Siegecraft';    comp := 8; end;
    4: begin name := 'Brasidas of the Pass'; trait := 'Inspirational'; comp := 7; end;
  else begin name := 'Kalyros'; trait := 'Tactician'; comp := 6; end;
  end;
end;

procedure GetCandidateDeputy(idx: Integer; var name, pers: string; var comp: Byte);
begin
  case idx of
    0: begin name := 'Euboulos of the Treasury'; pers := 'Cautious Steward';   comp := 8; end;
    1: begin name := 'Theophrastos the Wise';    pers := 'Scholarly Patron';   comp := 8; end;
    2: begin name := 'Tiberius Gracchos';        pers := 'Populist Reformer';  comp := 7; end;
    3: begin name := 'Gorgias the Hawk';         pers := 'Warhawk';            comp := 7; end;
    4: begin name := 'Crassus the Factor';       pers := 'Ambitious Oligarch'; comp := 7; end;
  else begin name := 'Kallistratos'; pers := 'Cautious Steward'; comp := 6; end;
  end;
end;

procedure PrintWorldOverview;
begin
  PWL(
    'THE CONTINENT OF KALYRIA & THE GULF OF SARON'#10 +
    '============================================'#10 +
    'Bounded on the west by the wide Myrtoan Ocean lies the continent of KALYRIA, a land of'#10 +
    'alluvial river valleys, terraced limestone highlands, cedar-clad northern ridges, arid'#10 +
    'southern oases, and island-strewn inner seas.'#10 +
    #10 +
    'Its peoples stand in the full tide of a classical age. Iron shares break the valley loam,'#10 +
    'bronze-clad spearmen and trireme fleets contest the straits, and stamped silver passes'#10 +
    'from hand to hand in the harbor markets while upland villages still reckon their dues in'#10 +
    'barley and oil. Across the older plains, senator and grandee buy up indebted crofts to'#10 +
    'work wide estates with captives taken in war.'#10 +
    #10 +
    'Seven powers contend for primacy around the Gulf of Saron, yet every throne answers to an'#10 +
    'older reckoning than rival spears. Roads, canals, granaries, fleets, and magistracies must'#10 +
    'all be kept in repair out of the yearly yield of soil, forest, and mine. When a state''s'#10 +
    'works outgrow the land that feeds them, its splendors become its burden, and the long'#10 +
    'descent into ruin begins.'#10
  );
end;

function IsDirectNeighbor(src, dst: TNationId): Boolean;
begin
  if (src < 0) or (dst < 0) or (src >= NATION_COUNT) or (dst >= NATION_COUNT) then
    IsDirectNeighbor := False
  else
    IsDirectNeighbor := GeoKind[src, dst] <> 0;
end;

procedure GetDirectRoute(src, dst: TNationId; var r: TRouteInfo; var found: Boolean);
begin
  FillChar(r, SizeOf(r), 0);
  if not IsDirectNeighbor(src, dst) then begin found := False; Exit; end;
  found := True;
  r.Distance := 1;
  r.Terrain := GeoTerrain[src, dst];
  if GeoKind[src, dst] = 2 then begin r.Kind := rkSea; r.NeedsSea := True; end
  else begin r.Kind := rkLand; r.NeedsSea := False; end;
  r.PathCount := 2; r.Path[0] := src; r.Path[1] := dst;
end;

type
  TBfsPath = record
    Nodes: array[TNationIdx] of Byte;
    Len: Byte;
  end;

function FindTransitRoutes(src, dst: TNationId; allowSea: Boolean;
                           var outRoutes: array of TRouteInfo; maxOut: Integer): Integer;
var
  q: array[0..63] of TBfsPath;
  qHead, qTail, bestLen, outCnt, curNode, nb, j, landLegs: Integer;
  curP, nextP: TBfsPath;
  seen, needsSea, swapped: Boolean;
  lastTer: TTerrain;
  r, tmp: TRouteInfo;
begin
  FindTransitRoutes := 0;
  if (src = dst) or IsDirectNeighbor(src, dst) or (maxOut <= 0) then Exit;
  if (src < 0) or (dst < 0) or (src >= NATION_COUNT) or (dst >= NATION_COUNT) then Exit;

  qHead := 0; qTail := 1;
  q[0].Nodes[0] := Byte(src); q[0].Len := 1;
  bestLen := -1; outCnt := 0;

  while qHead < qTail do
  begin
    curP := q[qHead]; Inc(qHead);
    if (bestLen >= 0) and (Integer(curP.Len) > bestLen) then Break;
    curNode := curP.Nodes[curP.Len - 1];
    if curNode = dst then
    begin
      bestLen := curP.Len;
      if outCnt < maxOut then
      begin
        FillChar(r, SizeOf(r), 0);
        r.PathCount := curP.Len;
        for j := 0 to curP.Len - 1 do r.Path[j] := TNationId(curP.Nodes[j]);
        needsSea := False; landLegs := 0; lastTer := terPlain;
        for j := 0 to curP.Len - 2 do
        begin
          if GeoKind[r.Path[j], r.Path[j + 1]] = 2 then needsSea := True
          else Inc(landLegs);
          lastTer := GeoTerrain[r.Path[j], r.Path[j + 1]];
        end;
        if landLegs >= 2 then r.Distance := 2 else r.Distance := 1;
        r.Terrain := lastTer; r.NeedsSea := needsSea;
        if needsSea then r.Kind := rkSea else r.Kind := rkTransit;
        r.TransitCount := curP.Len - 2;
        for j := 1 to curP.Len - 2 do r.Transit[j - 1] := r.Path[j];
        outRoutes[outCnt] := r; Inc(outCnt);
      end;
      Continue;
    end;
    if (bestLen >= 0) and (Integer(curP.Len) >= bestLen) then Continue;
    for nb := 0 to NATION_COUNT - 1 do
    begin
      if GeoKind[curNode, nb] = 0 then Continue;
      if (not allowSea) and (GeoKind[curNode, nb] = 2) then Continue;
      seen := False;
      for j := 0 to curP.Len - 1 do
        if curP.Nodes[j] = Byte(nb) then begin seen := True; Break; end;
      if seen then Continue;
      if (curP.Len < NATION_COUNT) and (qTail < 64) then
      begin
        nextP := curP; nextP.Nodes[nextP.Len] := Byte(nb); Inc(nextP.Len);
        q[qTail] := nextP; Inc(qTail);
      end;
    end;
  end;

  repeat
    swapped := False;
    for j := 0 to outCnt - 2 do
      if (outRoutes[j].NeedsSea and (not outRoutes[j + 1].NeedsSea)) or
         ((outRoutes[j].NeedsSea = outRoutes[j + 1].NeedsSea) and
          (outRoutes[j].Distance > outRoutes[j + 1].Distance)) then
      begin
        tmp := outRoutes[j]; outRoutes[j] := outRoutes[j + 1]; outRoutes[j + 1] := tmp;
        swapped := True;
      end;
  until not swapped;
  FindTransitRoutes := outCnt;
end;

procedure GetBestRoute(src, dst: TNationId; allowSea: Boolean; var r: TRouteInfo);
var
  found: Boolean;
  routes: array[0..7] of TRouteInfo;
begin
  GetDirectRoute(src, dst, r, found);
  if found then Exit;
  if FindTransitRoutes(src, dst, allowSea, routes, 8) > 0 then begin r := routes[0]; Exit; end;
  FillChar(r, SizeOf(r), 0);
  r.Distance := 2; r.Terrain := terPlain; r.Kind := rkDistant;
end;

end.
