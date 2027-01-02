{$I KDefs.inc}
unit KModels;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs;

type
  TForceTotals = record
    Troops: TTroops;
    Cavalry: TTroops;
    Chariots: Byte;
    Fleet: TFleetCount;
  end;

{ Initialization & normalization }
procedure InitDefaultReligion(nat: TNationId; var t: TTempleState);
procedure NormalizeReligion(nat: TNationId; var t: TTempleState);
procedure NormalizeFaithShares(var t: TTempleState);
procedure BlendForeignFaith(var t: TTempleState; faith: TReligionId; addedPopK, newTotalK: TFixed);
function ConvertFaithToward(var t: TTempleState; targetFaith: TReligionId; delta: TFixed): TFixed;

procedure SyncWorks(nat: TNationId; var g: TGreerState);
function AdjustWork(var g: TGreerState; kind: TWorkKind; delta: TFixed): TFixed;

function DefaultServiceTerm(doc: TDoctrineId): TServiceTerm;
function DefaultCaptivePol(nat: TNationId; slv: TSlaveryPol): TCaptivePol;

procedure InitSingleNation(id: TNationId; n: PNation);
function CreateNewWorld(playerId: TNationId; chosenDoc: TDoctrineId;
                        seed: LongInt; maxYears: Word): PWorld;
procedure NormalizeWorld(w: PWorld);

{ Troop cohorts & manpower }
function MaxLevyPool(n: PNation): TTroops;
function RivalFacts(w: PWorld; id: TNationId): string;   { strength, wars and allies in a line }
procedure EstimateMilitiaCap(n: PNation; obj: TObjective; var cap: TMilitiaCap);
procedure InitTroopCohorts(n: PNation);
procedure ReconcileTroopCohorts(n: PNation);
procedure AddTroopsToCohorts(n: PNation; cnt: TTroops; term: TServiceTerm; yrs: Byte);
procedure RemoveTroopsProp(n: PNation; cnt: TTroops);
procedure RemoveTroopsDisband(n: PNation; cnt: TTroops);
function AvgServiceYears(n: PNation): TFixed;
function VeteranCombatBonus(n: PNation): TFixed;
procedure QuoteRecruitCost(n: PNation; amt: TTroops; term: TServiceTerm;
                           var coin, grain: TFixed);
function DrawCiviliansForTroops(n: PNation; amt: TTroops; var msg: string): Boolean;
procedure ReturnSoldiersToCivs(n: PNation; amt: TTroops);

{ Captives, prisoners, slaves }
procedure SyncCaptiveMaps(w: PWorld);
procedure HeldPrisonerCounts(n: PNation; var mil: TTroops; var civK: TFixed);
procedure EligiblePrisonerCounts(n: PNation; var mil: TTroops; var civK: TFixed);
procedure ForeignSlaveCounts(n: PNation; var totalK, eligK, restiveK: TFixed);
function ForeignSlaveRestiveWeight(n: PNation): TFixed;
procedure PrisonerUpkeep(n: PNation; var coin, grain: TFixed);
procedure ScaleCaptives(n: PNation; onlyEnslaved, onlyHeld: Boolean; factor: TFixed);
procedure CaptureMilitary(w: PWorld; holder, origin: TNationId; cnt: TTroops);
procedure CaptureCivilians(w: PWorld; holder, origin: TNationId; amtK: TFixed);
procedure CapturePriests(w: PWorld; holder, origin: TNationId; cnt: Word);
procedure ReleaseMilPrisoners(w: PWorld; holder, origin: TNationId; cnt: TTroops;
                              var total, toArmy, toCiv: TTroops);
function ReleaseCivCaptives(w: PWorld; holder, origin: TNationId; amtK: TFixed): TFixed;
function ReleaseCapPriests(w: PWorld; holder, origin: TNationId; cnt: Word): Word;
procedure EnslaveHeldPrisoners(w: PWorld; nat: TNationId; var mil: TTroops; var civK: TFixed);
procedure FreeEligiblePrisoners(w: PWorld; nat: TNationId; var mil: TTroops; var civK, freedK: TFixed);
procedure ManumitForeignSlaves(w: PWorld; nat: TNationId; frac: TFixed; var freedK, leftK: TFixed);
procedure ReturnAllPrisonersBetween(w: PWorld; a, b: TNationId; var ret: TReturnedPris);

{ Deduplicated force accounting (replaces 8 separate road/home helpers!) }
procedure GetRoadHomeForces(w: PWorld; nat: TNationId; var tot: TForceTotals);
procedure GetHomeForces(w: PWorld; nat: TNationId; var tot: TForceTotals);
function HomeTroops(w: PWorld; nat: TNationId): TTroops;
function HomeFleet(w: PWorld; nat: TNationId): TFleetCount;
function HomeCav(w: PWorld; nat: TNationId): TTroops;
function HomeChariots(w: PWorld; nat: TNationId): Byte;
function GarrisonAtHome(w: PWorld; nat: TNationId): TTroops;
function FleetAtHome(w: PWorld; nat: TNationId): TFleetCount;
function CavAtHome(w: PWorld; nat: TNationId): TTroops;
function ChariotsAtHome(w: PWorld; nat: TNationId): Byte;
procedure BeginCampaignSeason(w: PWorld);
procedure EndCampaignSeason(w: PWorld);
procedure NoteHomeLosses(w: PWorld; nat: TNationId; soldiers: TTroops; ships: TFleetCount);
procedure NoteHomeMountedLosses(w: PWorld; nat: TNationId; cav: TTroops; char_: Byte);
procedure ReconcileCampaignForces(w: PWorld);
procedure DissolveNation(w: PWorld; nid: TNationId);

{ Envoy memory helpers }
function EnvoyMayAsk(n: PNation; kind: TEnvoyKind; target: TNationId; yr: TYearNum): Boolean;
procedure EnvoyRemember(n: PNation; kind: TEnvoyKind; target: TNationId; untilYr: TYearNum);

implementation

procedure NormalizeFaithShares(var t: TTempleState);
var
  i: TRelIdx;
  sum: TFixed;
begin
  sum := 0;
  for i := 0 to RELIGION_COUNT - 1 do
  begin
    if t.FaithShares[i] < 2 then t.FaithShares[i] := 0;
    sum := sum + t.FaithShares[i];
  end;
  if sum <= 2 then
  begin
    if (t.StateRel < 0) or (t.StateRel >= RELIGION_COUNT) then t.StateRel := 0;
    t.FaithShares[t.StateRel] := FX_ONE;
    Exit;
  end;
  for i := 0 to RELIGION_COUNT - 1 do
    t.FaithShares[i] := FxDiv(t.FaithShares[i], sum);
end;

procedure InitDefaultReligion(nat: TNationId; var t: TTempleState);
begin
  FillChar(t, SizeOf(t), 0);
  case nat of
    NAT_THALASSOS: begin
      t.StateRel := REL_SAR_CIVIC;
      t.FaithShares[REL_SAR_CIVIC] := FxPct(72); t.FaithShares[REL_MELQART] := FxPct(18);
      t.FaithShares[REL_SOLYMIC] := FxPct(10);
      t.Influence := FxI(38); t.Satisfaction := FxI(68); t.Wealth := FxI(45); t.Network := FxI(46);
      t.Policy := rpBalanced;
    end;
    NAT_ORESTIA: begin
      t.StateRel := REL_SAR_AUGURY;
      t.FaithShares[REL_SAR_AUGURY] := FxPct(74); t.FaithShares[REL_SYLVAN] := FxPct(14);
      t.FaithShares[REL_SAR_CIVIC] := FxPct(12);
      t.Influence := FxI(55); t.Satisfaction := FxI(70); t.Wealth := FxI(58); t.Network := FxI(54);
      t.Policy := rpBalanced;
    end;
    NAT_KRATOS: begin
      t.StateRel := REL_SAR_MART;
      t.FaithShares[REL_SAR_MART] := FxPct(76); t.FaithShares[REL_SYLVAN] := FxPct(14);
      t.FaithShares[REL_SOLYMIC] := FxPct(10);
      t.Influence := FxI(64); t.Satisfaction := FxI(72); t.Wealth := FxI(34); t.Network := FxI(48);
      t.Policy := rpPatronize;
    end;
    NAT_ARDASHA: begin
      t.StateRel := REL_FLAME;
      t.FaithShares[REL_FLAME] := FxPct(70); t.FaithShares[REL_SOLYMIC] := FxPct(18);
      t.FaithShares[REL_SAR_AUGURY] := FxPct(12);
      t.Influence := FxI(76); t.Satisfaction := FxI(66); t.Wealth := FxI(115); t.Network := FxI(74);
      t.Policy := rpPatronize;
    end;
    NAT_QART: begin
      t.StateRel := REL_MELQART;
      t.FaithShares[REL_MELQART] := FxPct(74); t.FaithShares[REL_SAR_CIVIC] := FxPct(16);
      t.FaithShares[REL_SOLYMIC] := FxPct(10);
      t.Influence := FxI(70); t.Satisfaction := FxI(68); t.Wealth := FxI(130); t.Network := FxI(68);
      t.Policy := rpPatronize;
    end;
    NAT_VELDRIA: begin
      t.StateRel := REL_SYLVAN;
      t.FaithShares[REL_SYLVAN] := FxPct(82); t.FaithShares[REL_SAR_AUGURY] := FxPct(12);
      t.FaithShares[REL_SAR_CIVIC] := FxPct(6);
      t.Influence := FxI(28); t.Satisfaction := FxI(74); t.Wealth := FxI(22); t.Network := FxI(30);
      t.Policy := rpBalanced;
    end;
    NAT_SOLYMA: begin
      t.StateRel := REL_SOLYMIC;
      t.FaithShares[REL_SOLYMIC] := FxPct(84); t.FaithShares[REL_MELQART] := FxPct(10);
      t.FaithShares[REL_FLAME] := FxPct(6);
      t.Influence := FxI(82); t.Satisfaction := FxI(74); t.Wealth := FxI(120); t.Network := FxI(82);
      t.Policy := rpPatronize;
    end;
  else
    t.StateRel := REL_SAR_CIVIC; t.FaithShares[REL_SAR_CIVIC] := FX_ONE;
    t.Influence := FxI(45); t.Satisfaction := FxI(65); t.Wealth := FxI(30); t.Network := FxI(40);
    t.Policy := rpBalanced;
  end;
  t.PriesthoodName := RelPriesthood(t.StateRel);
  NormalizeFaithShares(t);
end;

procedure NormalizeReligion(nat: TNationId; var t: TTempleState);
begin
  if (t.StateRel < 0) or (t.StateRel >= RELIGION_COUNT) then
  begin InitDefaultReligion(nat, t); Exit; end;
  if Length(t.PriesthoodName) = 0 then t.PriesthoodName := RelPriesthood(t.StateRel);
  t.Influence := FxClamp(t.Influence, FxI(5), FxI(98));
  t.Satisfaction := FxClamp(t.Satisfaction, FxI(5), FxI(100));
  t.Wealth := FxMax(0, t.Wealth);
  t.Network := FxClamp(t.Network, FxI(5), FxI(100));
  NormalizeFaithShares(t);
end;

procedure BlendForeignFaith(var t: TTempleState; faith: TReligionId; addedPopK, newTotalK: TFixed);
var
  w: TFixed;
  i: TRelIdx;
begin
  if (addedPopK <= 0) or (newTotalK <= 0) or (faith < 0) or (faith >= RELIGION_COUNT) then Exit;
  w := FxClamp(FxDiv(addedPopK, newTotalK), 0, FxPct(65));
  for i := 0 to RELIGION_COUNT - 1 do
    t.FaithShares[i] := FxMul(t.FaithShares[i], FX_ONE - w);
  t.FaithShares[faith] := t.FaithShares[faith] + w;
  NormalizeFaithShares(t);
end;

function ConvertFaithToward(var t: TTempleState; targetFaith: TReligionId; delta: TFixed): TFixed;
var
  otherSum, shift, share: TFixed;
  i: TRelIdx;
begin
  ConvertFaithToward := 0;
  if (delta <= 0) or (targetFaith < 0) or (targetFaith >= RELIGION_COUNT) then Exit;
  otherSum := 0;
  for i := 0 to RELIGION_COUNT - 1 do
    if i <> targetFaith then otherSum := otherSum + t.FaithShares[i];
  if otherSum <= 2 then Exit;
  shift := FxMin(delta, otherSum);
  for i := 0 to RELIGION_COUNT - 1 do
    if (i <> targetFaith) and (t.FaithShares[i] > 0) then
    begin
      share := FxDiv(t.FaithShares[i], otherSum);
      t.FaithShares[i] := FxMax(0, t.FaithShares[i] - FxMul(shift, share));
    end;
  t.FaithShares[targetFaith] := t.FaithShares[targetFaith] + shift;
  NormalizeFaithShares(t);
  ConvertFaithToward := shift;
end;

procedure SyncWorks(nat: TNationId; var g: TGreerState);
var
  target, sum, diff: TFixed;
  k, bestK: TWorkKind;
begin
  g.Capital := FxClamp(g.Capital, FxI(12), FxI(160));
  sum := 0;
  for k := wkRoads to wkHarbors do
  begin
    if g.Works[k] < 0 then g.Works[k] := 0;
    sum := sum + g.Works[k];
  end;
  target := FxMax(0, g.Capital - FxI(12));
  if target <= 2 then
  begin
    for k := wkRoads to wkHarbors do g.Works[k] := 0;
    g.Capital := FxI(12);
    Exit;
  end;
  if sum <= 2 then
  begin
    for k := wkRoads to wkHarbors do
      g.Works[k] := FxMulFrac(target, InitWorksPM[nat, k], 1000);
    sum := g.Works[wkRoads] + g.Works[wkCanals] + g.Works[wkAqueducts] + g.Works[wkHarbors];
  end
  else if FxAbs(sum - target) > 12 then
  begin
    for k := wkRoads to wkHarbors do
      g.Works[k] := FxMul(g.Works[k], FxDiv(target, sum));
    sum := g.Works[wkRoads] + g.Works[wkCanals] + g.Works[wkAqueducts] + g.Works[wkHarbors];
  end;
  diff := target - sum;
  if FxAbs(diff) > 2 then
  begin
    bestK := wkRoads;
    for k := wkCanals to wkHarbors do
      if g.Works[k] > g.Works[bestK] then bestK := k;
    g.Works[bestK] := FxMax(0, g.Works[bestK] + diff);
  end;
  g.Capital := FxClamp(FxI(12) + g.Works[wkRoads] + g.Works[wkCanals] +
                       g.Works[wkAqueducts] + g.Works[wkHarbors], FxI(12), FxI(160));
end;

function AdjustWork(var g: TGreerState; kind: TWorkKind; delta: TFixed): TFixed;
var
  before, after, room: TFixed;
begin
  if delta = 0 then begin AdjustWork := 0; Exit; end;
  before := g.Works[kind];
  if delta > 0 then
  begin
    room := FxMax(0, FxI(160) - g.Capital);
    if delta > room then delta := room;
  end;
  after := FxMax(0, before + delta);
  g.Works[kind] := after;
  g.Capital := FxClamp(FxI(12) + g.Works[wkRoads] + g.Works[wkCanals] +
                       g.Works[wkAqueducts] + g.Works[wkHarbors], FxI(12), FxI(160));
  AdjustWork := after - before;
end;

function DefaultServiceTerm(doc: TDoctrineId): TServiceTerm;
begin
  if doc in [DOC_SPARTAN, DOC_MACEDONIAN, DOC_CARTHAG] then DefaultServiceTerm := stCareer
  else DefaultServiceTerm := stShortTerm;
end;

function DefaultCaptivePol(nat: TNationId; slv: TSlaveryPol): TCaptivePol;
begin
  if slv = slvCurb then DefaultCaptivePol := capRansom
  else if (nat = NAT_KRATOS) or (nat = NAT_QART) or (slv = slvExpand) then DefaultCaptivePol := capEnslave
  else DefaultCaptivePol := capHold;
end;

procedure InitSingleNation(id: TNationId; n: PNation);
begin
  FillChar(n^, SizeOf(TNation), 0);
  n^.Id := id;
  n^.Flags := [nfCoastal, nfRulerInCapital, nfAlive];
  if (id = NAT_THALASSOS) or (id = NAT_QART) then Include(n^.Flags, nfIsland);
  n^.Guile := DefaultGuileTbl[id];
  n^.General.Off.Loyalty := FxI(75);
  n^.Deputy.Off.Loyalty := FxI(75);
  n^.ReformTarget := DOC_NONE;
  n^.Policy.SlaveryPolicy := slvStatusQuo;
  n^.Policy.CoinPolicy := coinSound;
  n^.Policy.WorksFocus := wfBalanced;
  n^.ConqueredBy := NAT_NONE;
  n^.LastWeather := weaNormal;

  case id of
    NAT_THALASSOS: begin
      n^.Attractiveness := 9; n^.Friendliness := 6; n^.Warlikeness := 5; n^.Industriousness := 9;
      n^.Smallholders := FxI(520); n^.UrbanFree := FxI(620); n^.Slaves := FxI(340);
      n^.EstateShare := FxPct(25); n^.Monetization := FxPct(68);
      n^.Treasury := FxI(340); n^.CoinPurity := FxPct(98); n^.GrainStores := FxI(95);
      n^.Provinces := 4; n^.Doctrine := DOC_ATHENIAN;
      n^.StandingTroops := 4500; n^.FastCavalry := 200; n^.Chariots := 0; n^.Fleet := 65;
      n^.ArmyTraining := FxI(70); n^.Fortifications := FxI(65);
      n^.General.Off.Name := 'Nikandros of Kyme'; n^.General.Trait := 'Tactician'; n^.General.Off.Competence := 7;
      n^.Deputy.Off.Name := 'Kallias'; n^.Deputy.Title := 'First Archon';
      n^.Deputy.Personality := 'Scholarly Patron'; n^.Deputy.Off.Competence := 7;
      n^.Stability := FxI(74); n^.SlaveUnrest := FxI(18); n^.Prestige := FxI(66);
      n^.Greer.SoilFertility := FxI(66); n^.Greer.Forests := FxI(62); n^.Greer.MineReserves := FxI(68);
      n^.Greer.VirginLand := FxI(24); n^.Greer.Capital := FxI(66);
      n^.Greer.LastProduction := FxI(69); n^.Greer.LastMaintenance := FxI(63); n^.Greer.LastSurplus := FxI(6);
      n^.Tech.Mechanics := 1; n^.Tech.Civic := 1; n^.Tech.Philosophy := 1; n^.Tech.Focus := tfMechanics;
      n^.Policy.TaxLevel := taxModerate; n^.Policy.LandPolicy := landBalanced;
      n^.Policy.CapitalStance := capMaintain; n^.Policy.TechPatronage := patModest;
    end;
    NAT_ORESTIA: begin
      n^.Attractiveness := 8; n^.Friendliness := 6; n^.Warlikeness := 7; n^.Industriousness := 8;
      n^.Smallholders := FxI(980); n^.UrbanFree := FxI(400); n^.Slaves := FxI(380);
      n^.EstateShare := FxPct(35); n^.Monetization := FxPct(45);
      n^.Treasury := FxI(240); n^.CoinPurity := FxPct(95); n^.GrainStores := FxI(145);
      n^.Provinces := 5; n^.Doctrine := DOC_ROMAN;
      n^.StandingTroops := 6500; n^.FastCavalry := 500; n^.Chariots := 0; n^.Fleet := 22;
      n^.ArmyTraining := FxI(76); n^.Fortifications := FxI(62);
      n^.General.Off.Name := 'Marcus Valerios'; n^.General.Trait := 'Siegecraft'; n^.General.Off.Competence := 8;
      n^.Deputy.Off.Name := 'Gaius Tellenus'; n^.Deputy.Title := 'Proconsul';
      n^.Deputy.Personality := 'Cautious Steward'; n^.Deputy.Off.Competence := 7;
      n^.Stability := FxI(76); n^.SlaveUnrest := FxI(20); n^.Prestige := FxI(60);
      n^.Greer.SoilFertility := FxI(92); n^.Greer.Forests := FxI(78); n^.Greer.MineReserves := FxI(72);
      n^.Greer.VirginLand := FxI(48); n^.Greer.Capital := FxI(56);
      n^.Greer.LastProduction := FxI(66); n^.Greer.LastMaintenance := FxI(53); n^.Greer.LastSurplus := FxI(13);
      n^.Tech.Agronomy := 1; n^.Tech.Civic := 1; n^.Tech.Focus := tfAgronomy;
      n^.Policy.TaxLevel := taxModerate; n^.Policy.LandPolicy := landBalanced;
      n^.Policy.CapitalStance := capExpand; n^.Policy.TechPatronage := patModest;
    end;
    NAT_KRATOS: begin
      n^.Attractiveness := 3; n^.Friendliness := 2; n^.Warlikeness := 9; n^.Industriousness := 5;
      n^.Smallholders := FxI(320); n^.UrbanFree := FxI(140); n^.Slaves := FxI(780);
      n^.EstateShare := FxPct(62); n^.Monetization := FxPct(16);
      n^.Treasury := FxI(120); n^.CoinPurity := FxPct(90); n^.GrainStores := FxI(135);
      n^.Provinces := 4; n^.Doctrine := DOC_SPARTAN;
      n^.StandingTroops := 8200; n^.FastCavalry := 150; n^.Chariots := 0; n^.Fleet := 10;
      n^.ArmyTraining := FxI(92); n^.Fortifications := FxI(58);
      n^.General.Off.Name := 'Leonydas the Stern'; n^.General.Trait := 'Inspirational'; n^.General.Off.Competence := 9;
      n^.Deputy.Off.Name := 'Theron'; n^.Deputy.Title := 'Chief Ephor';
      n^.Deputy.Personality := 'Warhawk'; n^.Deputy.Off.Competence := 6;
      n^.Stability := FxI(70); n^.SlaveUnrest := FxI(38); n^.Prestige := FxI(68);
      n^.Greer.SoilFertility := FxI(78); n^.Greer.Forests := FxI(74); n^.Greer.MineReserves := FxI(76);
      n^.Greer.VirginLand := FxI(40); n^.Greer.Capital := FxI(40);
      n^.Greer.LastProduction := FxI(48); n^.Greer.LastMaintenance := FxI(39); n^.Greer.LastSurplus := FxI(9);
      n^.Tech.Focus := tfNone;
      n^.Policy.TaxLevel := taxModerate; n^.Policy.LandPolicy := landFavorEstates;
      n^.Policy.CapitalStance := capMaintain; n^.Policy.TechPatronage := patNone;
    end;
    NAT_ARDASHA: begin
      n^.Attractiveness := 8; n^.Friendliness := 5; n^.Warlikeness := 7; n^.Industriousness := 7;
      n^.Smallholders := FxI(1080); n^.UrbanFree := FxI(580); n^.Slaves := FxI(640);
      n^.EstateShare := FxPct(48); n^.Monetization := FxPct(52);
      n^.Treasury := FxI(430); n^.CoinPurity := FxPct(97); n^.GrainStores := FxI(185);
      n^.Provinces := 6; n^.Doctrine := DOC_PERSIAN;
      n^.StandingTroops := 10500; n^.FastCavalry := 1400; n^.Chariots := 24; n^.Fleet := 30;
      n^.ArmyTraining := FxI(68); n^.Fortifications := FxI(68);
      n^.General.Off.Name := 'Artaphernes'; n^.General.Trait := 'Aggressive'; n^.General.Off.Competence := 7;
      n^.Deputy.Off.Name := 'Mardonios'; n^.Deputy.Title := 'Grand Vizier';
      n^.Deputy.Personality := 'Ambitious Oligarch'; n^.Deputy.Off.Competence := 6;
      n^.Stability := FxI(68); n^.SlaveUnrest := FxI(24); n^.Prestige := FxI(82);
      n^.Greer.SoilFertility := FxI(82); n^.Greer.Forests := FxI(56); n^.Greer.MineReserves := FxI(78);
      n^.Greer.VirginLand := FxI(30); n^.Greer.Capital := FxI(92);
      n^.Greer.LastProduction := FxI(93); n^.Greer.LastMaintenance := FxI(90); n^.Greer.LastSurplus := FxI(3);
      n^.Tech.Agronomy := 1; n^.Tech.Mechanics := 1; n^.Tech.Civic := 1; n^.Tech.Focus := tfCivic;
      n^.Policy.TaxLevel := taxHeavy; n^.Policy.LandPolicy := landFavorEstates;
      n^.Policy.CapitalStance := capExpand; n^.Policy.TechPatronage := patModest;
    end;
    NAT_QART: begin
      n^.Attractiveness := 8; n^.Friendliness := 6; n^.Warlikeness := 6; n^.Industriousness := 9;
      n^.Smallholders := FxI(440); n^.UrbanFree := FxI(560); n^.Slaves := FxI(580);
      n^.EstateShare := FxPct(58); n^.Monetization := FxPct(72);
      n^.Treasury := FxI(410); n^.CoinPurity := FxPct(96); n^.GrainStores := FxI(120);
      n^.Provinces := 4; n^.Doctrine := DOC_CARTHAG;
      n^.StandingTroops := 7000; n^.FastCavalry := 900; n^.Chariots := 0; n^.Fleet := 60;
      n^.ArmyTraining := FxI(73); n^.Fortifications := FxI(72);
      n^.General.Off.Name := 'Hamilcar Barqa'; n^.General.Trait := 'Tactician'; n^.General.Off.Competence := 8;
      n^.Deputy.Off.Name := 'Hanno the Elder'; n^.Deputy.Title := 'Senior Suffete';
      n^.Deputy.Personality := 'Cautious Steward'; n^.Deputy.Off.Competence := 8;
      n^.Stability := FxI(72); n^.SlaveUnrest := FxI(28); n^.Prestige := FxI(70);
      n^.Greer.SoilFertility := FxI(74); n^.Greer.Forests := FxI(58); n^.Greer.MineReserves := FxI(88);
      n^.Greer.VirginLand := FxI(26); n^.Greer.Capital := FxI(72);
      n^.Greer.LastProduction := FxI(77); n^.Greer.LastMaintenance := FxI(70); n^.Greer.LastSurplus := FxI(7);
      n^.Tech.Agronomy := 1; n^.Tech.Mechanics := 1; n^.Tech.Civic := 1; n^.Tech.Focus := tfCivic;
      n^.Policy.TaxLevel := taxModerate; n^.Policy.LandPolicy := landFavorEstates;
      n^.Policy.CapitalStance := capMaintain; n^.Policy.TechPatronage := patModest;
    end;
    NAT_VELDRIA: begin
      n^.Attractiveness := 6; n^.Friendliness := 8; n^.Warlikeness := 4; n^.Industriousness := 7;
      n^.Smallholders := FxI(940); n^.UrbanFree := FxI(200); n^.Slaves := FxI(100);
      n^.EstateShare := FxPct(12); n^.Monetization := FxPct(22);
      n^.Treasury := FxI(130); n^.CoinPurity := FxPct(94); n^.GrainStores := FxI(130);
      n^.Provinces := 4; n^.Doctrine := DOC_FRONTIER;
      n^.StandingTroops := 4200; n^.FastCavalry := 450; n^.Chariots := 14; n^.Fleet := 12;
      n^.ArmyTraining := FxI(62); n^.Fortifications := FxI(48);
      n^.General.Off.Name := 'Brenn of the Ashwood'; n^.General.Trait := 'Cautious'; n^.General.Off.Competence := 7;
      n^.Deputy.Off.Name := 'Alden'; n^.Deputy.Title := 'High Elder';
      n^.Deputy.Personality := 'Populist Reformer'; n^.Deputy.Off.Competence := 7;
      n^.Stability := FxI(82); n^.SlaveUnrest := FxI(6); n^.Prestige := FxI(42);
      n^.Greer.SoilFertility := FxI(98); n^.Greer.Forests := FxI(112); n^.Greer.MineReserves := FxI(102);
      n^.Greer.VirginLand := FxI(82); n^.Greer.Capital := FxI(32);
      n^.Greer.LastProduction := FxI(50); n^.Greer.LastMaintenance := FxI(29); n^.Greer.LastSurplus := FxI(21);
      n^.Tech.Focus := tfAgronomy;
      n^.Policy.TaxLevel := taxLow; n^.Policy.LandPolicy := landFavorSmall;
      n^.Policy.CapitalStance := capExpand; n^.Policy.TechPatronage := patModest;
    end;
    NAT_SOLYMA: begin
      n^.Attractiveness := 9; n^.Friendliness := 8; n^.Warlikeness := 3; n^.Industriousness := 8;
      n^.Smallholders := FxI(660); n^.UrbanFree := FxI(480); n^.Slaves := FxI(260);
      n^.EstateShare := FxPct(32); n^.Monetization := FxPct(50);
      n^.Treasury := FxI(280); n^.CoinPurity := FxPct(96); n^.GrainStores := FxI(135);
      n^.Provinces := 4; n^.Doctrine := DOC_MACEDONIAN;
      n^.StandingTroops := 5000; n^.FastCavalry := 400; n^.Chariots := 28; n^.Fleet := 18;
      n^.ArmyTraining := FxI(74); n^.Fortifications := FxI(70);
      n^.General.Off.Name := 'Philon the Guardian'; n^.General.Trait := 'Cautious'; n^.General.Off.Competence := 6;
      n^.Deputy.Off.Name := 'Amasis'; n^.Deputy.Title := 'High Scribe';
      n^.Deputy.Personality := 'Scholarly Patron'; n^.Deputy.Off.Competence := 8;
      n^.Stability := FxI(78); n^.SlaveUnrest := FxI(14); n^.Prestige := FxI(78);
      n^.Greer.SoilFertility := FxI(64); n^.Greer.Forests := FxI(44); n^.Greer.MineReserves := FxI(56);
      n^.Greer.VirginLand := FxI(18); n^.Greer.Capital := FxI(80);
      n^.Greer.LastProduction := FxI(79); n^.Greer.LastMaintenance := FxI(78); n^.Greer.LastSurplus := FxI(1);
      n^.Tech.Agronomy := 1; n^.Tech.Mechanics := 1; n^.Tech.Civic := 1; n^.Tech.Philosophy := 2;
      n^.Tech.Focus := tfPhilosophy;
      n^.Policy.TaxLevel := taxModerate; n^.Policy.LandPolicy := landBalanced;
      n^.Policy.CapitalStance := capMaintain; n^.Policy.TechPatronage := patGenerous;
    end;
  end;
  n^.ServiceTerm := DefaultServiceTerm(n^.Doctrine);
  n^.Policy.CaptivePolicy := DefaultCaptivePol(id, n^.Policy.SlaveryPolicy);
  SyncWorks(id, n^.Greer);
  n^.Greer.Peak := n^.Greer.Capital;
  InitDefaultReligion(id, n^.Religion);
  InitTroopCohorts(n);
end;

function CreateNewWorld(playerId: TNationId; chosenDoc: TDoctrineId;
                        seed: LongInt; maxYears: Word): PWorld;
var
  w: PWorld;
  i, j: TNationIdx;
  p: PNation;
begin
  if maxYears = 0 then maxYears := 50;
  New(w);
  w^.InitEmpty;
  for i := 0 to NATION_COUNT - 1 do
  begin
    New(w^.Nations[i]);
    InitSingleNation(i, w^.Nations[i]);
  end;
  p := w^.Nations[playerId];
  if (chosenDoc >= 0) and (chosenDoc < DOCTRINE_COUNT) and (chosenDoc <> p^.Doctrine) then
  begin
    p^.Doctrine := chosenDoc;
    p^.ServiceTerm := DefaultServiceTerm(chosenDoc);
    p^.ArmyTraining := (p^.ArmyTraining + DocSpecs[chosenDoc].TrainBase) shr 1;
    if (DocSpecs[chosenDoc].Naval >= FxPct(130)) and p^.IsCoastal and (p^.Fleet < 35) then
      p^.Fleet := 35
    else if chosenDoc = DOC_SPARTAN then
      p^.StandingTroops := MaxL(p^.StandingTroops, 7000);
    InitTroopCohorts(p);
  end;
  w^.Core.Year := 1;
  w^.Core.MaxYears := maxYears;
  w^.Core.PlayerId := playerId;
  w^.Core.ClimatePhase := cliTemperate;
  w^.Core.ClimateYearsLeft := 4;
  for i := 0 to NATION_COUNT - 1 do
    for j := 0 to NATION_COUNT - 1 do
      w^.Core.Relations[i, j] := InitRelations[i, j];
  w^.SetTrade(NAT_THALASSOS, NAT_VELDRIA, True);
  w^.SetTrade(NAT_QART, NAT_SOLYMA, True);
  w^.SetTrade(NAT_ORESTIA, NAT_THALASSOS, True);
  w^.Core.RNGSeed := seed;
  ResetChronLog;
  w^.AddChronicle(
    'Year 1: You ascend to the rule of ' + NationName(playerId) +
    ' at ' + NationCapital(playerId) + ', marshaling its forces in the ' +
    DocName(p^.Doctrine) + ' tradition.');
  NormalizeWorld(w);
  CreateNewWorld := w;
end;

procedure NormalizeWorld(w: PWorld);
var
  i: TNationIdx;
  n: PNation;
begin
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n = nil then Continue;
    SyncWorks(n^.Id, n^.Greer);
    NormalizeReligion(n^.Id, n^.Religion);
    ReconcileTroopCohorts(n);
    if n^.Greer.Peak < n^.Greer.Capital then n^.Greer.Peak := n^.Greer.Capital;
  end;
  NormalizeProvinces(w);
  SyncCaptiveMaps(w);
end;

function MaxLevyPool(n: PNation): TTroops;
var
  doc: TDocSpec;
  baseFrac, mercMult, capK: TFixed;
begin
  doc := DocSpecs[n^.Doctrine];
  baseFrac := FxPM(12) + FxMulFrac(doc.StandingRatio, 16, 1000);
  mercMult := FX_ONE + FxMulFrac(doc.MercReliance, 55, 100);
  if n^.Doctrine = DOC_SPARTAN then baseFrac := FxMulFrac(baseFrac, 115, 100);
  { FreePop is in thousands, so cap in troops = FreePop * baseFrac * mercMult * 1000 }
  capK := FxMul(FxMul(n^.FreePop, baseFrac), mercMult);
  MaxLevyPool := MaxL(2000, FxRound(FxMulI(capK, 1000)));
end;

function RivalFacts(w: PWorld; id: TNationId): string;
var
  n: PNation;
  i: TNationIdx;
  wars, allies, trib: string;
begin
  n := w^.Nations[id];
  wars := ''; allies := ''; trib := '';
  for i := 0 to NATION_COUNT - 1 do
  begin
    if i = id then Continue;
    if w^.AtWar(id, i) then wars := wars + ' ' + UpperStr(Copy(NationShort(i), 1, 3));
    if w^.IsAllied(id, i) then allies := allies + ' ' + UpperStr(Copy(NationShort(i), 1, 3));
  end;
  if w^.Core.Tributes[id].Overlord <> NAT_NONE then
    trib := ' Trib->' + UpperStr(Copy(NationShort(w^.Core.Tributes[id].Overlord), 1, 3)) +
            '(' + FmtFx0(w^.Core.Tributes[id].Amount) + 'c)';
  if Length(wars) > 0 then wars := ' War:' + wars;
  if Length(allies) > 0 then allies := ' Ally:' + allies;
  RivalFacts := 'Stab ' + FmtFx0(n^.Stability) + ' Forts ' + FmtFx0(n^.Fortifications) +
                ' Drill ' + FmtFx0(n^.ArmyTraining) + ' Ships ' + FmtInt(n^.Fleet) + trib + wars + allies;
end;

procedure EstimateMilitiaCap(n: PNation; obj: TObjective; var cap: TMilitiaCap);
var
  scopeFrac, docEff, docTrain, eff: TFixed;
  maxT: TTroops;
begin
  FillChar(cap, SizeOf(cap), 0);
  cap.Objective := obj;
  if obj = objBesiegeCapital then scopeFrac := FxPct(55) else scopeFrac := FxPct(30);
  cap.ScopePopK := FxMul(n^.FreePop, scopeFrac);
  cap.MaxPopFrac := FX_MAX_MILITIA_FRAC;
  if n^.Doctrine = DOC_FRONTIER then
  begin cap.MaxPopFrac := FxPM(55); docTrain := FxI(52); docEff := FxPct(82); end
  else if n^.Doctrine in [DOC_ROMAN, DOC_ATHENIAN] then
  begin docTrain := FxI(42); docEff := FxPct(68); end
  else
  begin docTrain := FxI(34); docEff := FxPct(56); end;
  eff := FxClamp(docEff + FxMulFrac(n^.Stability - FxI(50), 2, 1000), FxPct(35), FxPct(90));
  maxT := MaxL(0, FxRound(FxMulI(FxMul(cap.ScopePopK, cap.MaxPopFrac), 1000)));
  cap.MaxTroops := maxT;
  cap.Training := docTrain;
  cap.Effectiveness := eff;
  cap.Summary := 'Up to ' + FmtComma(maxT) + ' citizens (Train ' + FmtFx0(docTrain) +
                 ', Eff ' + FmtFx0(FxMulI(eff, 100)) + '%)';
end;

procedure InitTroopCohorts(n: PNation);
var
  rem, part: TTroops;
  i: Integer;
begin
  n^.CohortCount := 0;
  if n^.StandingTroops <= 0 then Exit;
  rem := n^.StandingTroops;
  for i := 0 to 3 do
  begin
    if i = 3 then part := rem else part := rem div (4 - i);
    if part > 0 then
    begin
      n^.Cohorts[n^.CohortCount].Count := part;
      n^.Cohorts[n^.CohortCount].Term := n^.ServiceTerm;
      if n^.ServiceTerm = stCareer then n^.Cohorts[n^.CohortCount].YearsServed := Byte(i * 5 + 2)
      else n^.Cohorts[n^.CohortCount].YearsServed := Byte(i);
      Inc(n^.CohortCount);
      Dec(rem, part);
    end;
  end;
end;

procedure ReconcileTroopCohorts(n: PNation);
var
  i: Integer;
  sum: TTroops;
begin
  if n^.StandingTroops <= 0 then
  begin n^.StandingTroops := 0; n^.CohortCount := 0; Exit; end;
  sum := 0;
  for i := 0 to n^.CohortCount - 1 do sum := sum + n^.Cohorts[i].Count;
  if sum = n^.StandingTroops then Exit;
  if (n^.CohortCount = 0) or (sum <= 0) then begin InitTroopCohorts(n); Exit; end;
  if sum < n^.StandingTroops then
    AddTroopsToCohorts(n, n^.StandingTroops - sum, n^.ServiceTerm, 0)
  else
    RemoveTroopsProp(n, sum - n^.StandingTroops);
end;

procedure AddTroopsToCohorts(n: PNation; cnt: TTroops; term: TServiceTerm; yrs: Byte);
var
  i: Integer;
begin
  if cnt <= 0 then Exit;
  for i := 0 to n^.CohortCount - 1 do
    if (n^.Cohorts[i].Term = term) and (n^.Cohorts[i].YearsServed = yrs) then
    begin n^.Cohorts[i].Count := n^.Cohorts[i].Count + cnt; Exit; end;
  if n^.CohortCount < MAX_COHORTS then
  begin
    n^.Cohorts[n^.CohortCount].Count := cnt;
    n^.Cohorts[n^.CohortCount].Term := term;
    n^.Cohorts[n^.CohortCount].YearsServed := yrs;
    Inc(n^.CohortCount);
  end
  else n^.Cohorts[0].Count := n^.Cohorts[0].Count + cnt;
end;

procedure CompactCohorts(n: PNation);
var
  i, wr: Integer;
begin
  wr := 0;
  for i := 0 to n^.CohortCount - 1 do
    if n^.Cohorts[i].Count > 0 then
    begin
      if wr <> i then n^.Cohorts[wr] := n^.Cohorts[i];
      Inc(wr);
    end;
  n^.CohortCount := Byte(wr);
end;

procedure RemoveTroopsProp(n: PNation; cnt: TTroops);
var
  i: Integer;
  sum, rem, take: TTroops;
begin
  if (cnt <= 0) or (n^.CohortCount = 0) then Exit;
  sum := 0;
  for i := 0 to n^.CohortCount - 1 do sum := sum + n^.Cohorts[i].Count;
  if sum <= cnt then begin n^.CohortCount := 0; Exit; end;
  rem := cnt;
  for i := 0 to n^.CohortCount - 1 do
  begin
    take := FxMulFrac(n^.Cohorts[i].Count, cnt, sum);
    if take > n^.Cohorts[i].Count then take := n^.Cohorts[i].Count;
    if take > rem then take := rem;
    Dec(n^.Cohorts[i].Count, take); Dec(rem, take);
  end;
  i := 0;
  while (rem > 0) and (i < n^.CohortCount) do
  begin
    take := MinL(rem, n^.Cohorts[i].Count);
    Dec(n^.Cohorts[i].Count, take); Dec(rem, take); Inc(i);
  end;
  CompactCohorts(n);
end;

procedure RemoveTroopsDisband(n: PNation; cnt: TTroops);
var
  i: Integer;
  rem, take: TTroops;
begin
  rem := cnt;
  for i := n^.CohortCount - 1 downto 0 do
    if (rem > 0) and (n^.Cohorts[i].Term = stShortTerm) then
    begin
      take := MinL(rem, n^.Cohorts[i].Count);
      Dec(n^.Cohorts[i].Count, take); Dec(rem, take);
    end;
  for i := n^.CohortCount - 1 downto 0 do
    if rem > 0 then
    begin
      take := MinL(rem, n^.Cohorts[i].Count);
      Dec(n^.Cohorts[i].Count, take); Dec(rem, take);
    end;
  CompactCohorts(n);
end;

function AvgServiceYears(n: PNation): TFixed;
var
  i: Integer;
  tot, wy: LongInt;
begin
  tot := 0; wy := 0;
  for i := 0 to n^.CohortCount - 1 do
  begin
    tot := tot + n^.Cohorts[i].Count;
    wy := wy + n^.Cohorts[i].Count * LongInt(n^.Cohorts[i].YearsServed);
  end;
  if tot <= 0 then AvgServiceYears := 0
  else AvgServiceYears := FxFrac(wy, tot);
end;

function VeteranCombatBonus(n: PNation): TFixed;
var
  avg: TFixed;
begin
  avg := AvgServiceYears(n);
  if avg <= FxI(2) then VeteranCombatBonus := 0
  else VeteranCombatBonus := FxClamp(FxMulFrac(avg - FxI(2), 14, 1000), 0, FxPct(18));
end;

procedure QuoteRecruitCost(n: PNation; amt: TTroops; term: TServiceTerm;
                           var coin, grain: TFixed);
var
  doc: TDocSpec;
  k, mult: TFixed;
begin
  doc := DocSpecs[n^.Doctrine];
  k := FxFrac(amt, 1000);
  if term = stCareer then mult := FxPct(135) else mult := FxPct(80);
  coin := FxRound1(FxMul(FxMul(k, FxI(16) + FxMulFrac(doc.UpkeepCoinK, 14, 10)), mult));
  grain := FxRound1(FxMul(FxMul(k, FxI(3) + FxMulFrac(doc.UpkeepGrainK, 6, 10)), mult));
end;

function DrawCiviliansForTroops(n: PNation; amt: TTroops; var msg: string): Boolean;
var
  k, freeK, shShare, takeSh, takeUr: TFixed;
begin
  k := FxFrac(amt, 1000);
  freeK := n^.FreePop;
  if freeK - k < FxI(80) then
  begin
    msg := PS('Not enough free citizens left to draw from farms and workshops.');
    DrawCiviliansForTroops := False; Exit;
  end;
  if freeK > 0 then shShare := FxDiv(n^.Smallholders, freeK) else shShare := FxPct(60);
  takeSh := FxMin(n^.Smallholders, FxMul(k, shShare));
  takeUr := FxMax(0, k - takeSh);
  if takeUr > n^.UrbanFree then
  begin
    takeUr := n^.UrbanFree;
    takeSh := FxMin(n^.Smallholders, k - takeUr);
  end;
  n^.Smallholders := FxMax(0, n^.Smallholders - takeSh);
  n^.UrbanFree := FxMax(0, n^.UrbanFree - takeUr);
  msg := '';
  DrawCiviliansForTroops := True;
end;

procedure ReturnSoldiersToCivs(n: PNation; amt: TTroops);
var
  k: TFixed;
begin
  if amt <= 0 then Exit;
  k := FxFrac(amt, 1000);
  n^.Smallholders := n^.Smallholders + FxMulFrac(k, 65, 100);
  n^.UrbanFree := n^.UrbanFree + FxMulFrac(k, 35, 100);
end;

procedure CompactCaptives(n: PNation);
var
  i, wr: Integer;
begin
  wr := 0;
  for i := 0 to n^.CaptiveCount - 1 do
    if ((n^.Captives[i].Kind = ckMilitary) and (n^.Captives[i].Count > 0)) or
       ((n^.Captives[i].Kind = ckCivilian) and (n^.Captives[i].AmountK > 10)) then
    begin
      if wr <> i then n^.Captives[wr] := n^.Captives[i];
      Inc(wr);
    end;
  n^.CaptiveCount := Byte(wr);
end;

procedure AppendCaptive(n: PNation; const c: TCaptiveCohort);
var
  i: Integer;
begin
  for i := 0 to n^.CaptiveCount - 1 do
    if (n^.Captives[i].Origin = c.Origin) and (n^.Captives[i].Kind = c.Kind) and
       (n^.Captives[i].Status = c.Status) and (n^.Captives[i].YearsHeld = c.YearsHeld) then
    begin
      n^.Captives[i].Count := n^.Captives[i].Count + c.Count;
      n^.Captives[i].AmountK := n^.Captives[i].AmountK + c.AmountK;
      Exit;
    end;
  if n^.CaptiveCount < MAX_CAPTIVES then
  begin n^.Captives[n^.CaptiveCount] := c; Inc(n^.CaptiveCount); end
  else
  begin
    n^.Captives[0].Count := n^.Captives[0].Count + c.Count;
    n^.Captives[0].AmountK := n^.Captives[0].AmountK + c.AmountK;
  end;
end;

procedure SyncCaptiveMaps(w: PWorld);
var
  h, i: Integer;
  o: TNationId;
  n: PNation;
begin
  FillChar(w^.Core.MilPrisoners, SizeOf(w^.Core.MilPrisoners), 0);
  FillChar(w^.Core.CivCaptives, SizeOf(w^.Core.CivCaptives), 0);
  for h := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[h];
    if n = nil then Continue;
    for i := 0 to n^.CaptiveCount - 1 do
      if n^.Captives[i].Status = csHeld then
      begin
        o := n^.Captives[i].Origin;
        if (o >= 0) and (o < NATION_COUNT) then
        begin
          if n^.Captives[i].Kind = ckMilitary then
            Inc(w^.Core.MilPrisoners[h, o], n^.Captives[i].Count)
          else
            Inc(w^.Core.CivCaptives[h, o], n^.Captives[i].AmountK);
        end;
      end;
  end;
end;

procedure HeldPrisonerCounts(n: PNation; var mil: TTroops; var civK: TFixed);
var
  i: Integer;
begin
  mil := 0; civK := 0;
  for i := 0 to n^.CaptiveCount - 1 do
    if n^.Captives[i].Status = csHeld then
    begin
      if n^.Captives[i].Kind = ckMilitary then Inc(mil, n^.Captives[i].Count)
      else Inc(civK, n^.Captives[i].AmountK);
    end;
end;

procedure EligiblePrisonerCounts(n: PNation; var mil: TTroops; var civK: TFixed);
var
  i: Integer;
begin
  mil := 0; civK := 0;
  for i := 0 to n^.CaptiveCount - 1 do
    if (n^.Captives[i].Status = csHeld) and (n^.Captives[i].YearsHeld >= MinPrisonerFreeYears) then
    begin
      if n^.Captives[i].Kind = ckMilitary then Inc(mil, n^.Captives[i].Count)
      else Inc(civK, n^.Captives[i].AmountK);
    end;
end;

procedure ForeignSlaveCounts(n: PNation; var totalK, eligK, restiveK: TFixed);
var
  i: Integer;
  k: TFixed;
begin
  totalK := 0; eligK := 0; restiveK := 0;
  for i := 0 to n^.CaptiveCount - 1 do
    if n^.Captives[i].Status = csEnslaved then
    begin
      if n^.Captives[i].Kind = ckMilitary then k := FxFrac(n^.Captives[i].Count, 1000)
      else k := n^.Captives[i].AmountK;
      Inc(totalK, k);
      if n^.Captives[i].YearsHeld >= MinSlaveManumitYears then Inc(eligK, k);
      if n^.Captives[i].RestiveYears > 0 then Inc(restiveK, k);
    end;
end;

function ForeignSlaveRestiveWeight(n: PNation): TFixed;
var
  tot, el, rest: TFixed;
begin
  ForeignSlaveCounts(n, tot, el, rest);
  if n^.Slaves <= 0 then ForeignSlaveRestiveWeight := 0
  else ForeignSlaveRestiveWeight := FxClamp(FxDiv(rest, FxMax(FxI(10), n^.Slaves)), 0, FX_ONE);
end;

procedure PrisonerUpkeep(n: PNation; var coin, grain: TFixed);
var
  mil: TTroops;
  civK, k: TFixed;
begin
  HeldPrisonerCounts(n, mil, civK);
  k := FxFrac(mil, 1000) + civK;
  coin := FxMulFrac(k, 14, 10);
  grain := FxMulFrac(k, 85, 100);
end;

procedure ScaleCaptives(n: PNation; onlyEnslaved, onlyHeld: Boolean; factor: TFixed);
var
  i: Integer;
begin
  for i := 0 to n^.CaptiveCount - 1 do
  begin
    if onlyEnslaved and (n^.Captives[i].Status <> csEnslaved) then Continue;
    if onlyHeld and (n^.Captives[i].Status <> csHeld) then Continue;
    if n^.Captives[i].Kind = ckMilitary then
      n^.Captives[i].Count := FxRound(FxMul(FxI(n^.Captives[i].Count), factor))
    else
      n^.Captives[i].AmountK := FxMul(n^.Captives[i].AmountK, factor);
  end;
  CompactCaptives(n);
end;

procedure CaptureMilitary(w: PWorld; holder, origin: TNationId; cnt: TTroops);
var
  n: PNation;
  c: TCaptiveCohort;
  k: TFixed;
begin
  if (cnt <= 0) or (holder < 0) or (origin < 0) or (holder = origin) then Exit;
  n := w^.Nations[holder];
  if n = nil then Exit;
  FillChar(c, SizeOf(c), 0);
  c.Origin := origin; c.Kind := ckMilitary; c.Count := cnt;
  if n^.Policy.CaptivePolicy = capEnslave then
  begin
    c.Status := csEnslaved; c.RestiveYears := ForeignSlaveRestYears;
    k := FxFrac(cnt, 1000);
    Inc(n^.Slaves, k);
    BlendForeignFaith(n^.Religion, w^.Nations[origin]^.Religion.StateRel, k, n^.TotalPop);
  end
  else c.Status := csHeld;
  AppendCaptive(n, c);
  SyncCaptiveMaps(w);
end;

procedure CaptureCivilians(w: PWorld; holder, origin: TNationId; amtK: TFixed);
var
  n: PNation;
  c: TCaptiveCohort;
begin
  if (amtK <= 10) or (holder < 0) or (origin < 0) or (holder = origin) then Exit;
  n := w^.Nations[holder];
  if n = nil then Exit;
  FillChar(c, SizeOf(c), 0);
  c.Origin := origin; c.Kind := ckCivilian; c.AmountK := amtK;
  if n^.Policy.CaptivePolicy = capEnslave then
  begin
    c.Status := csEnslaved; c.RestiveYears := ForeignSlaveRestYears;
    Inc(n^.Slaves, amtK);
    BlendForeignFaith(n^.Religion, w^.Nations[origin]^.Religion.StateRel, amtK, n^.TotalPop);
  end
  else c.Status := csHeld;
  AppendCaptive(n, c);
  SyncCaptiveMaps(w);
end;

procedure CapturePriests(w: PWorld; holder, origin: TNationId; cnt: Word);
begin
  if (cnt = 0) or (holder < 0) or (origin < 0) or (holder = origin) then Exit;
  Inc(w^.Core.CapPriests[holder, origin], cnt);
end;

procedure ReleaseMilPrisoners(w: PWorld; holder, origin: TNationId; cnt: TTroops;
                              var total, toArmy, toCiv: TTroops);
var
  hn, onat: PNation;
  i: Integer;
  rem, take, maxPool, space: TTroops;
begin
  total := 0; toArmy := 0; toCiv := 0;
  if (cnt <= 0) or (holder < 0) or (origin < 0) then Exit;
  hn := w^.Nations[holder]; onat := w^.Nations[origin];
  if (hn = nil) or (onat = nil) then Exit;
  rem := cnt;
  for i := 0 to hn^.CaptiveCount - 1 do
    if (rem > 0) and (hn^.Captives[i].Origin = origin) and
       (hn^.Captives[i].Kind = ckMilitary) and (hn^.Captives[i].Status = csHeld) then
    begin
      take := MinL(rem, hn^.Captives[i].Count);
      Dec(hn^.Captives[i].Count, take); Inc(total, take); Dec(rem, take);
    end;
  CompactCaptives(hn);
  SyncCaptiveMaps(w);
  if (total > 0) and onat^.IsAlive then
  begin
    maxPool := MaxLevyPool(onat);
    space := MaxL(0, maxPool - onat^.StandingTroops);
    toArmy := MinL(total, space); toCiv := total - toArmy;
    if toArmy > 0 then
    begin Inc(onat^.StandingTroops, toArmy); AddTroopsToCohorts(onat, toArmy, onat^.ServiceTerm, 1); end;
    if toCiv > 0 then ReturnSoldiersToCivs(onat, toCiv);
  end;
end;

function ReleaseCivCaptives(w: PWorld; holder, origin: TNationId; amtK: TFixed): TFixed;
var
  hn, onat: PNation;
  i: Integer;
  rem, take, got: TFixed;
begin
  got := 0;
  if (amtK <= 10) or (holder < 0) or (origin < 0) then begin ReleaseCivCaptives := 0; Exit; end;
  hn := w^.Nations[holder]; onat := w^.Nations[origin];
  if (hn = nil) or (onat = nil) then begin ReleaseCivCaptives := 0; Exit; end;
  rem := amtK;
  for i := 0 to hn^.CaptiveCount - 1 do
    if (rem > 5) and (hn^.Captives[i].Origin = origin) and
       (hn^.Captives[i].Kind = ckCivilian) and (hn^.Captives[i].Status = csHeld) then
    begin
      take := FxMin(rem, hn^.Captives[i].AmountK);
      Dec(hn^.Captives[i].AmountK, take); Inc(got, take); Dec(rem, take);
    end;
  CompactCaptives(hn);
  SyncCaptiveMaps(w);
  if (got > 0) and onat^.IsAlive then
  begin
    Inc(onat^.Smallholders, FxMulFrac(got, 65, 100));
    Inc(onat^.UrbanFree, FxMulFrac(got, 35, 100));
  end;
  ReleaseCivCaptives := got;
end;

function ReleaseCapPriests(w: PWorld; holder, origin: TNationId; cnt: Word): Word;
var
  have, take: Word;
begin
  have := w^.Core.CapPriests[holder, origin];
  if cnt < have then take := cnt else take := have;
  Dec(w^.Core.CapPriests[holder, origin], take);
  ReleaseCapPriests := take;
end;

procedure EnslaveHeldPrisoners(w: PWorld; nat: TNationId; var mil: TTroops; var civK: TFixed);
var
  n: PNation;
  i: Integer;
  addK: TFixed;
begin
  mil := 0; civK := 0;
  n := w^.Nations[nat]; if n = nil then Exit;
  for i := 0 to n^.CaptiveCount - 1 do
    if n^.Captives[i].Status = csHeld then
    begin
      n^.Captives[i].Status := csEnslaved;
      n^.Captives[i].RestiveYears := ForeignSlaveRestYears;
      if n^.Captives[i].Kind = ckMilitary then
      begin Inc(mil, n^.Captives[i].Count); addK := FxFrac(n^.Captives[i].Count, 1000); end
      else begin Inc(civK, n^.Captives[i].AmountK); addK := n^.Captives[i].AmountK; end;
      Inc(n^.Slaves, addK);
      if (n^.Captives[i].Origin >= 0) and (n^.Captives[i].Origin < NATION_COUNT) then
        BlendForeignFaith(n^.Religion, w^.Nations[n^.Captives[i].Origin]^.Religion.StateRel, addK, n^.TotalPop);
    end;
  SyncCaptiveMaps(w);
end;

procedure FreeEligiblePrisoners(w: PWorld; nat: TNationId; var mil: TTroops; var civK, freedK: TFixed);
var
  n: PNation;
  i: Integer;
  k: TFixed;
begin
  mil := 0; civK := 0; freedK := 0;
  n := w^.Nations[nat]; if n = nil then Exit;
  for i := 0 to n^.CaptiveCount - 1 do
    if (n^.Captives[i].Status = csHeld) and (n^.Captives[i].YearsHeld >= MinPrisonerFreeYears) then
    begin
      if n^.Captives[i].Kind = ckMilitary then
      begin Inc(mil, n^.Captives[i].Count); k := FxFrac(n^.Captives[i].Count, 1000); n^.Captives[i].Count := 0; end
      else begin Inc(civK, n^.Captives[i].AmountK); k := n^.Captives[i].AmountK; n^.Captives[i].AmountK := 0; end;
      Inc(freedK, k);
      Inc(n^.Smallholders, FxMulFrac(k, 55, 100));
      Inc(n^.UrbanFree, FxMulFrac(k, 45, 100));
      if (n^.Captives[i].Origin >= 0) and (n^.Captives[i].Origin < NATION_COUNT) then
        BlendForeignFaith(n^.Religion, w^.Nations[n^.Captives[i].Origin]^.Religion.StateRel, k, n^.TotalPop);
    end;
  CompactCaptives(n);
  SyncCaptiveMaps(w);
end;

procedure ManumitForeignSlaves(w: PWorld; nat: TNationId; frac: TFixed; var freedK, leftK: TFixed);
var
  n: PNation;
  i: Integer;
  k, take: TFixed;
begin
  freedK := 0; leftK := 0;
  n := w^.Nations[nat]; if n = nil then Exit;
  for i := 0 to n^.CaptiveCount - 1 do
    if (n^.Captives[i].Status = csEnslaved) and (n^.Captives[i].YearsHeld >= MinSlaveManumitYears) then
    begin
      if n^.Captives[i].Kind = ckMilitary then
      begin
        k := FxFrac(n^.Captives[i].Count, 1000); take := FxMul(k, frac);
        n^.Captives[i].Count := MaxL(0, n^.Captives[i].Count - FxRound(FxMulI(take, 1000)));
      end
      else
      begin
        k := n^.Captives[i].AmountK; take := FxMul(k, frac);
        n^.Captives[i].AmountK := FxMax(0, n^.Captives[i].AmountK - take);
      end;
      take := FxMin(take, n^.Slaves);
      n^.Slaves := FxMax(0, n^.Slaves - take);
      Inc(n^.UrbanFree, FxMulFrac(take, 60, 100));
      Inc(n^.Smallholders, FxMulFrac(take, 40, 100));
      Inc(freedK, take);
    end;
  CompactCaptives(n);
  for i := 0 to n^.CaptiveCount - 1 do
    if n^.Captives[i].Status = csEnslaved then
    begin
      if n^.Captives[i].Kind = ckMilitary then Inc(leftK, FxFrac(n^.Captives[i].Count, 1000))
      else Inc(leftK, n^.Captives[i].AmountK);
    end;
end;

procedure ReturnAllPrisonersBetween(w: PWorld; a, b: TNationId; var ret: TReturnedPris);
begin
  FillChar(ret, SizeOf(ret), 0);
  ReleaseMilPrisoners(w, b, a, w^.Core.MilPrisoners[b, a], ret.MilToA, ret.MilToAArm, ret.MilToACiv);
  ReleaseMilPrisoners(w, a, b, w^.Core.MilPrisoners[a, b], ret.MilToB, ret.MilToBArm, ret.MilToBCiv);
  ret.CivToA := ReleaseCivCaptives(w, b, a, w^.Core.CivCaptives[b, a]);
  ret.CivToB := ReleaseCivCaptives(w, a, b, w^.Core.CivCaptives[a, b]);
  ret.PriestsToA := ReleaseCapPriests(w, b, a, w^.Core.CapPriests[b, a]);
  ret.PriestsToB := ReleaseCapPriests(w, a, b, w^.Core.CapPriests[a, b]);
end;

procedure GetRoadHomeForces(w: PWorld; nat: TNationId; var tot: TForceTotals);
var
  i: Integer;
begin
  FillChar(tot, SizeOf(tot), 0);
  for i := 0 to w^.RetCount - 1 do
    if w^.Returning[i].Nation = nat then
    begin
      Inc(tot.Troops, w^.Returning[i].Troops);
      Inc(tot.Cavalry, w^.Returning[i].Cavalry);
      tot.Chariots := Byte(MinI(255, Integer(tot.Chariots) + w^.Returning[i].Chariots));
      Inc(tot.Fleet, w^.Returning[i].Fleet);
    end;
end;

procedure GetHomeForces(w: PWorld; nat: TNationId; var tot: TForceTotals);
var
  away: TForceTotals;
  i: Integer;
  c: PCampaign;
  n: PNation;
begin
  FillChar(tot, SizeOf(tot), 0);
  if (w = nil) or (nat < 0) or (nat >= NATION_COUNT) then Exit;
  n := w^.Nations[nat]; if n = nil then Exit;
  GetRoadHomeForces(w, nat, away);
  for i := 0 to w^.CampCount - 1 do
  begin
    c := w^.Campaigns[i];
    if (c <> nil) and (c^.Attacker = nat) then
    begin
      Inc(away.Troops, c^.Troops);
      Inc(away.Cavalry, c^.Cavalry);
      away.Chariots := Byte(MinI(255, Integer(away.Chariots) + c^.Chariots));
      Inc(away.Fleet, c^.Fleet);
    end;
  end;
  tot.Troops := MaxL(0, n^.StandingTroops - away.Troops);
  tot.Cavalry := MaxL(0, n^.FastCavalry - away.Cavalry);
  if n^.Chariots > away.Chariots then tot.Chariots := n^.Chariots - away.Chariots else tot.Chariots := 0;
  if n^.Fleet > away.Fleet then tot.Fleet := n^.Fleet - away.Fleet else tot.Fleet := 0;
end;

function HomeTroops(w: PWorld; nat: TNationId): TTroops;
var t: TForceTotals; begin GetHomeForces(w, nat, t); HomeTroops := t.Troops; end;

function HomeFleet(w: PWorld; nat: TNationId): TFleetCount;
var t: TForceTotals; begin GetHomeForces(w, nat, t); HomeFleet := t.Fleet; end;

function HomeCav(w: PWorld; nat: TNationId): TTroops;
var t: TForceTotals; begin GetHomeForces(w, nat, t); HomeCav := t.Cavalry; end;

function HomeChariots(w: PWorld; nat: TNationId): Byte;
var t: TForceTotals; begin GetHomeForces(w, nat, t); HomeChariots := t.Chariots; end;

function GarrisonAtHome(w: PWorld; nat: TNationId): TTroops;
begin
  if w^.SeasonActive then GarrisonAtHome := MinL(w^.SeasonGarrison[nat], w^.Nations[nat]^.StandingTroops)
  else GarrisonAtHome := HomeTroops(w, nat);
end;

function FleetAtHome(w: PWorld; nat: TNationId): TFleetCount;
begin
  if w^.SeasonActive then
  begin
    if w^.SeasonFleet[nat] < w^.Nations[nat]^.Fleet then FleetAtHome := w^.SeasonFleet[nat]
    else FleetAtHome := w^.Nations[nat]^.Fleet;
  end
  else FleetAtHome := HomeFleet(w, nat);
end;

function CavAtHome(w: PWorld; nat: TNationId): TTroops;
begin
  if w^.SeasonActive then CavAtHome := MinL(w^.SeasonCav[nat], w^.Nations[nat]^.FastCavalry)
  else CavAtHome := HomeCav(w, nat);
end;

function ChariotsAtHome(w: PWorld; nat: TNationId): Byte;
begin
  if w^.SeasonActive then
  begin
    if w^.SeasonChariots[nat] < w^.Nations[nat]^.Chariots then ChariotsAtHome := w^.SeasonChariots[nat]
    else ChariotsAtHome := w^.Nations[nat]^.Chariots;
  end
  else ChariotsAtHome := HomeChariots(w, nat);
end;

procedure BeginCampaignSeason(w: PWorld);
var
  i: TNationIdx;
  t: TForceTotals;
begin
  for i := 0 to NATION_COUNT - 1 do
  begin
    GetHomeForces(w, i, t);
    w^.SeasonGarrison[i] := t.Troops;
    w^.SeasonFleet[i] := t.Fleet;
    w^.SeasonCav[i] := t.Cavalry;
    w^.SeasonChariots[i] := t.Chariots;
  end;
  w^.SeasonActive := True;
end;

procedure EndCampaignSeason(w: PWorld);
begin
  w^.SeasonActive := False;
end;

procedure NoteHomeLosses(w: PWorld; nat: TNationId; soldiers: TTroops; ships: TFleetCount);
begin
  if not w^.SeasonActive then Exit;
  w^.SeasonGarrison[nat] := MaxL(0, w^.SeasonGarrison[nat] - soldiers);
  if w^.SeasonFleet[nat] > ships then Dec(w^.SeasonFleet[nat], ships)
  else w^.SeasonFleet[nat] := 0;
end;

procedure NoteHomeMountedLosses(w: PWorld; nat: TNationId; cav: TTroops; char_: Byte);
begin
  if not w^.SeasonActive then Exit;
  w^.SeasonCav[nat] := MaxL(0, w^.SeasonCav[nat] - cav);
  if w^.SeasonChariots[nat] > char_ then Dec(w^.SeasonChariots[nat], char_)
  else w^.SeasonChariots[nat] := 0;
end;

procedure ReconcileCampaignForces(w: PWorld);
var
  i: Integer;
  nid: TNationIdx;
  road, campTot: TForceTotals;
  availT, availC: TTroops;
  availF: TFleetCount;
  availCh: Byte;
  c: PCampaign;
  n: PNation;
begin
  for nid := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[nid];
    if (n = nil) or (not n^.IsAlive) then Continue;
    FillChar(campTot, SizeOf(campTot), 0);
    for i := 0 to w^.CampCount - 1 do
    begin
      c := w^.Campaigns[i];
      if (c <> nil) and (c^.Attacker = nid) then
      begin
        Inc(campTot.Troops, c^.Troops);
        Inc(campTot.Cavalry, c^.Cavalry);
        Inc(campTot.Fleet, c^.Fleet);
        campTot.Chariots := Byte(MinI(255, Integer(campTot.Chariots) + c^.Chariots));
      end;
    end;
    GetRoadHomeForces(w, nid, road);
    availT := MaxL(0, n^.StandingTroops - road.Troops);
    availC := MaxL(0, n^.FastCavalry - road.Cavalry);
    if n^.Fleet > road.Fleet then availF := n^.Fleet - road.Fleet else availF := 0;
    if n^.Chariots > road.Chariots then availCh := n^.Chariots - road.Chariots else availCh := 0;

    for i := 0 to w^.CampCount - 1 do
    begin
      c := w^.Campaigns[i];
      if (c = nil) or (c^.Attacker <> nid) then Continue;
      if (campTot.Troops > availT) and (campTot.Troops > 0) then
        c^.Troops := FxMulFrac(c^.Troops, availT, campTot.Troops);
      if (campTot.Cavalry > availC) and (campTot.Cavalry > 0) then
        c^.Cavalry := FxMulFrac(c^.Cavalry, availC, campTot.Cavalry);
      if (campTot.Fleet > availF) and (campTot.Fleet > 0) then
        c^.Fleet := Word(FxMulFrac(c^.Fleet, availF, campTot.Fleet));
      if (campTot.Chariots > availCh) and (campTot.Chariots > 0) then
        c^.Chariots := Byte(FxMulFrac(c^.Chariots, availCh, campTot.Chariots));
    end;
  end;

  i := 0;
  while i < w^.CampCount do
  begin
    c := w^.Campaigns[i];
    if (c = nil) or (c^.Troops <= 0) or
       (not w^.Nations[c^.Attacker]^.IsAlive) or (not w^.Nations[c^.Defender]^.IsAlive) then
    begin
      if (c <> nil) and (cfRulerHere in c^.Flags) then
      begin
        Include(w^.Nations[c^.Attacker]^.Flags, nfRulerInCapital);
        w^.Nations[c^.Attacker]^.RulerCampId := 0;
      end;
      w^.RemoveCampaignIdx(i);
    end
    else Inc(i);
  end;
end;

procedure DissolveNation(w: PWorld; nid: TNationId);
var
  i: TNationIdx;
  n: PNation;
begin
  n := w^.Nations[nid]; if n = nil then Exit;
  Exclude(n^.Flags, nfAlive);
  Include(n^.Flags, nfRulerInCapital);
  n^.StandingTroops := 0; n^.CohortCount := 0;
  n^.FastCavalry := 0; n^.Chariots := 0; n^.Fleet := 0; n^.Provinces := 0;
  for i := 0 to NATION_COUNT - 1 do
  begin
    w^.SetWar(nid, i, False);
    w^.SetTrade(nid, i, False);
    w^.SetAlliance(nid, i, False);
    w^.SetTruce(nid, i, 0);
    if w^.Core.Tributes[i].Overlord = nid then
    begin w^.Core.Tributes[i].Overlord := NAT_NONE; w^.Core.Tributes[i].Amount := 0; end;
  end;
  w^.Core.Tributes[nid].Overlord := NAT_NONE; w^.Core.Tributes[nid].Amount := 0;
  ReconcileCampaignForces(w);
end;

function EnvoyMayAsk(n: PNation; kind: TEnvoyKind; target: TNationId; yr: TYearNum): Boolean;
var
  i: Integer;
begin
  for i := 0 to n^.EnvoyMemCount - 1 do
    if (n^.EnvoyMem[i].Kind = kind) and (n^.EnvoyMem[i].Target = target) then
    begin EnvoyMayAsk := yr >= n^.EnvoyMem[i].UntilYear; Exit; end;
  EnvoyMayAsk := True;
end;

procedure EnvoyRemember(n: PNation; kind: TEnvoyKind; target: TNationId; untilYr: TYearNum);
var
  i: Integer;
begin
  for i := 0 to n^.EnvoyMemCount - 1 do
    if (n^.EnvoyMem[i].Kind = kind) and (n^.EnvoyMem[i].Target = target) then
    begin n^.EnvoyMem[i].UntilYear := untilYr; Exit; end;
  if n^.EnvoyMemCount < MAX_ENVOY_MEM then
  begin
    i := n^.EnvoyMemCount; Inc(n^.EnvoyMemCount);
  end
  else i := 0;
  n^.EnvoyMem[i].Kind := kind;
  n^.EnvoyMem[i].Target := target;
  n^.EnvoyMem[i].UntilYear := untilYr;
end;

end.
