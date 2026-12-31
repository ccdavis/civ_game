{$I KDefs.inc}
unit KEcon;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs, KModels, KRelig;

procedure MountedUpkeep(n: PNation; var coin, grain, greerM: TFixed);
procedure CampaignFieldUpkeep(nat: TNationId; w: PWorld; var grain, coin: TFixed);
procedure NavalBlockadeSeverity(n: PNation; w: PWorld; var severity: TFixed; var blockader: TNationId);

function AqueductCoverage(n: PNation): TFixed;
function ApplyWorksChange(var g: TGreerState; nat: TNationId; focus: TWorksFocus; change: TFixed): TFixed;
function WorksChange(const g: TGreerState; stance: TCapitalStance; surplus, maint: TFixed): TFixed;
procedure WearResources(n: PNation; w: PWorld; activeWars: Byte);

function PatronageCost(n: PNation): TFixed;
function ReformInstalment(n: PNation): TFixed;
procedure ComputeWarDisruption(n: PNation; w: PWorld; var disrupt: TFixed; var deployed: TTroops);
procedure TradeEndowmentBonuses(n: PNation; w: PWorld; var extraGrain, extraCoin: TFixed;
                                var hasTimber, hasOre: Boolean);
function EffectiveWeather(weatherMult, canals: TFixed): TFixed;
procedure ComputeWorldTradeFlows(w: PWorld; const weatherMults: array of TFixed; var outFlows: TAnnualTrade);
procedure PrepareAnnualTrade(w: PWorld; const weatherMults: array of TFixed);
procedure ClearAnnualTrade(w: PWorld);
procedure GetNationTradeFlow(n: PNation; w: PWorld; weatherMult: TFixed; var tf: TNationTradeFlow);
procedure EstimateGreerBreakdown(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var bd: TGreerBreakdown);
procedure CalcProdAndMaint(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var prod, maint: TFixed);
procedure EstimateGrainBalance(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var gb: TGrainBalance);
function EstimateArmyCoinBudget(n: PNation; w: PWorld): TFixed;
function SustainableTroops(n: PNation; w: PWorld): TTroops;

function GrainPrice(n: PNation; w: PWorld): TFixed;
function GrainMarketDepth(n: PNation; w: PWorld): TFixed;
procedure QuoteGrainSale(n: PNation; w: PWorld; amtK: TFixed;
                         var sellAmt, proceeds, avgPrice, endFactor: TFixed);
function BuyGrain(n: PNation; w: PWorld; amtK: TFixed; var msg: string): Boolean;
function SellGrain(n: PNation; w: PWorld; amtK: TFixed; var msg: string): Boolean;

procedure RunAnnualEconomy(n: PNation; w: PWorld; var rng: TRNG;
                           weatherMult: TFixed; weather: TWeatherKind; var notes: TNoteList);

implementation

procedure MountedUpkeep(n: PNation; var coin, grain, greerM: TFixed);
var
  cavK: TFixed;
begin
  cavK := FxFrac(n^.FastCavalry, 1000);
  coin := FxMul(cavK, FX_CAV_UP_COIN_K) + FxMulI(FX_CHAR_UP_COIN, n^.Chariots);
  grain := FxMul(cavK, FX_CAV_UP_GRAIN_K) + FxMulI(FX_CHAR_UP_GRAIN, n^.Chariots);
  greerM := FxMul(cavK, FX_CAV_UP_GREER_K) + FxMulI(FX_CHAR_UP_GREER, n^.Chariots);
end;

procedure CampaignFieldUpkeep(nat: TNationId; w: PWorld; var grain, coin: TFixed);
var
  i: Integer;
  c: PCampaign;
  k, dM, gM, cM: TFixed;
begin
  grain := 0; coin := 0;
  if w = nil then Exit;
  for i := 0 to w^.CampCount - 1 do
  begin
    c := w^.Campaigns[i];
    if (c = nil) or (c^.Attacker <> nat) then Continue;
    k := FxFrac(c^.Troops, 1000);
    if c^.DistanceYears >= 2 then dM := FxPct(145) else dM := FX_ONE;
    case c^.SupplyMode of
      supForage: begin gM := FxPct(55); cM := FxPct(85); end;
      supTight:  begin gM := FxPct(72); cM := FxPct(88); end;
    else begin gM := FX_ONE; cM := FX_ONE; end;
    end;
    Inc(grain, FxMul(FxMul(FxMulFrac(k, 75, 100), dM), gM));
    Inc(coin, FxMul(FxMul(FxMulFrac(k, 22, 10), dM), cM) + FxMulFrac(FxI(c^.Fleet), 25, 100));
  end;
end;

procedure NavalBlockadeSeverity(n: PNation; w: PWorld; var severity: TFixed; var blockader: TNationId);
var
  i: TNationIdx;
  defFleet, bestFoeFleet, foeFleet: TFleetCount;
  foe: PNation;
  ratio: TFixed;
begin
  severity := 0; blockader := NAT_NONE;
  if (w = nil) or (n = nil) or (not n^.IsCoastal) or (not w^.AnyWar(n^.Id)) then Exit;
  defFleet := FleetAtHome(w, n^.Id);
  bestFoeFleet := 0;
  for i := 0 to NATION_COUNT - 1 do
  begin
    if not (i in w^.Core.Wars[n^.Id]) then Continue;
    foe := w^.Nations[i];
    if (foe = nil) or (not foe^.IsAlive) or (not foe^.IsCoastal) then Continue;
    foeFleet := FleetAtHome(w, i);
    if foeFleet > bestFoeFleet then begin bestFoeFleet := foeFleet; blockader := i; end;
  end;
  if (blockader = NAT_NONE) or (bestFoeFleet < 12) then begin blockader := NAT_NONE; Exit; end;
  if defFleet = 0 then ratio := FxI(3)
  else ratio := FxFrac(bestFoeFleet, defFleet);
  if ratio < FxPct(125) then begin blockader := NAT_NONE; Exit; end;
  severity := FxClamp(FxMulFrac(ratio - FxPct(115), 36, 100), FxPct(8), FxPct(82));
end;

function AqueductCoverage(n: PNation): TFixed;
var
  rawNeed, need: TFixed;
begin
  rawNeed := FxMulFrac(n^.UrbanFree, 34, 1000);
  if rawNeed > FxI(60) then
    rawNeed := FxI(60) + FxMin(FxI(25), FxMulFrac(rawNeed - FxI(60), 30, 100));
  need := FxMax(FxI(10), rawNeed);
  AqueductCoverage := FxClamp(FxDiv(n^.Greer.Works[wkAqueducts], need), 0, FxPct(150));
end;

function FocusToKind(focus: TWorksFocus; var k: TWorkKind): Boolean;
begin
  case focus of
    wfRoads:     begin k := wkRoads;     FocusToKind := True; end;
    wfCanals:    begin k := wkCanals;    FocusToKind := True; end;
    wfAqueducts: begin k := wkAqueducts; FocusToKind := True; end;
    wfHarbors:   begin k := wkHarbors;   FocusToKind := True; end;
  else FocusToKind := False;
  end;
end;

function ApplyWorksChange(var g: TGreerState; nat: TNationId; focus: TWorksFocus; change: TFixed): TFixed;
var
  before, add, drop, share, otherSum, rem, sum, v: TFixed;
  focused: Boolean;
  fk, k: TWorkKind;
begin
  SyncWorks(nat, g);
  if change = 0 then begin ApplyWorksChange := 0; Exit; end;
  before := g.Capital;
  focused := FocusToKind(focus, fk);
  if change > 0 then
  begin
    add := FxMin(change, FxMax(0, FxI(160) - g.Capital));
    if add <= 0 then begin ApplyWorksChange := 0; Exit; end;
    for k := wkRoads to wkHarbors do
    begin
      if focused then begin if k = fk then share := FxPct(70) else share := FxPct(10); end
      else share := FxPct(25);
      Inc(g.Works[k], FxMul(add, share));
    end;
    g.Capital := FxClamp(FxI(12) + g.Works[wkRoads] + g.Works[wkCanals] +
                         g.Works[wkAqueducts] + g.Works[wkHarbors], FxI(12), FxI(160));
    if g.Capital > g.Peak then g.Peak := g.Capital;
    ApplyWorksChange := g.Capital - before;
    Exit;
  end;

  drop := FxMin(-change, FxMax(0, g.Capital - FxI(12)));
  if drop <= 0 then begin ApplyWorksChange := 0; Exit; end;
  if focused then
  begin
    otherSum := 0;
    for k := wkRoads to wkHarbors do if k <> fk then Inc(otherSum, g.Works[k]);
    if (otherSum >= drop) and (otherSum > 0) then
    begin
      for k := wkRoads to wkHarbors do
        if k <> fk then
          g.Works[k] := FxMax(0, g.Works[k] - FxMul(drop, FxDiv(g.Works[k], otherSum)));
    end
    else
    begin
      for k := wkRoads to wkHarbors do if k <> fk then g.Works[k] := 0;
      rem := drop - otherSum;
      if rem > 0 then g.Works[fk] := FxMax(0, g.Works[fk] - rem);
    end;
  end
  else
  begin
    sum := g.Works[wkRoads] + g.Works[wkCanals] + g.Works[wkAqueducts] + g.Works[wkHarbors];
    if sum > 0 then
      for k := wkRoads to wkHarbors do
      begin
        v := g.Works[k];
        g.Works[k] := FxMax(0, v - FxMul(drop, FxDiv(v, sum)));
      end;
  end;
  g.Capital := FxClamp(FxI(12) + g.Works[wkRoads] + g.Works[wkCanals] +
                       g.Works[wkAqueducts] + g.Works[wkHarbors], FxI(12), FxI(160));
  ApplyWorksChange := g.Capital - before;
end;

function WorksChange(const g: TGreerState; stance: TCapitalStance; surplus, maint: TFixed): TFixed;
begin
  if stance = capRetrench then
    WorksChange := -FxMin(FxMax(FxPct(180), FxMulFrac(g.Capital, 45, 1000)), FxMax(0, g.Capital - FxI(12)))
  else if (stance = capExpand) and (surplus > FxI(3)) then
    WorksChange := FxMin(FxPct(420), FxMulFrac(surplus, 28, 100))
  else if (stance = capMaintain) and (surplus > FxMul(maint, FX_COMF_MARGIN)) then
    WorksChange := FxMin(g.Waste, FxMin(FxPct(80), FxMulFrac(surplus, 6, 100)))
  else
    WorksChange := 0;
end;

procedure WearResources(n: PNation; w: PWorld; activeWars: Byte);
var
  fDrain, mDrain, fRegen: TFixed;
begin
  fDrain := FxMulFrac(n^.Greer.Capital, 20, 1000) + FxMulFrac(FxI(n^.Fleet), 16, 1000) +
            FxMin(FxPct(120), FxMulFrac(n^.UrbanFree, 11, 10000));
  mDrain := FxPct(45) + FxMulFrac(n^.Monetization, 95, 100);
  fRegen := FxI(2) + FxMulFrac(FxI(CountProvsOfKind(w, n^.Id, pkTimber)), 60, 100);
  if n^.Policy.CapitalStance = capExpand then
  begin Inc(fDrain, FxPct(150)); Inc(mDrain, FxPct(60)); end
  else if n^.Policy.CapitalStance = capRetrench then Inc(fRegen, FxPct(80));
  if n^.Policy.LandPolicy = landFallow then Inc(fRegen, FxPct(40));
  if activeWars > 0 then Inc(mDrain, FxPct(30));
  n^.Greer.Forests := FxClamp(n^.Greer.Forests + fRegen - fDrain, FxI(12), FxI(120));
  n^.Greer.MineReserves := FxClamp(n^.Greer.MineReserves - mDrain, 0, FxI(120));
end;

function TechLevelOf(const t: TTechState; f: TTechFocus): Byte;
begin
  case f of
    tfAgronomy:   TechLevelOf := t.Agronomy;
    tfMechanics:  TechLevelOf := t.Mechanics;
    tfCivic:      TechLevelOf := t.Civic;
    tfPhilosophy: TechLevelOf := t.Philosophy;
  else TechLevelOf := 99;
  end;
end;

function PatronageCost(n: PNation): TFixed;
begin
  if (n^.Tech.Focus = tfNone) or (TechLevelOf(n^.Tech, n^.Tech.Focus) >= 5) then PatronageCost := 0
  else case n^.Policy.TechPatronage of
    patNone:     PatronageCost := 0;
    patModest:   PatronageCost := FxI(16);
    patGenerous: PatronageCost := FxI(38);
  end;
end;

function ReformInstalment(n: PNation): TFixed;
begin
  if (n^.ReformTarget = DOC_NONE) or (n^.ReformYearsLeft = 0) then ReformInstalment := 0
  else ReformInstalment := FxDivI(FxMulFrac(DocSpecs[n^.ReformTarget].ReformCost, 75, 100),
                                  MaxI(1, DocSpecs[n^.ReformTarget].ReformYears));
end;

procedure ComputeWarDisruption(n: PNation; w: PWorld; var disrupt: TFixed; var deployed: TTroops);
var
  doc: TDocSpec;
  activeWars, activeCamps: Byte;
  i: Integer;
  c: PCampaign;
  forageH, milHit, emHit, capD, totFree: TFixed;
begin
  doc := DocSpecs[n^.Doctrine];
  activeWars := w^.WarCount(n^.Id);
  activeCamps := 0; deployed := 0; forageH := 0;
  for i := 0 to w^.CampCount - 1 do
  begin
    c := w^.Campaigns[i]; if c = nil then Continue;
    if (c^.Attacker = n^.Id) or (c^.Defender = n^.Id) then Inc(activeCamps);
    if c^.Attacker = n^.Id then Inc(deployed, c^.Troops);
    if (c^.Defender = n^.Id) and (c^.MarchYearsLeft = 0) and
       ((c^.SupplyMode = supForage) or ((c^.SupplyLevel > 0) and (c^.SupplyLevel < FxI(55)))) then
      Inc(forageH, FxPM(35));
  end;
  milHit := 0;
  if (deployed > 0) and (doc.StandingRatio < FxPct(60)) then
    milHit := FxMin(FxPct(16),
      FxMul(FxDiv(FxFrac(deployed, 100), FxMax(FX_ONE, n^.Smallholders)),
            FxMulFrac(FX_ONE - doc.StandingRatio, 45, 100)));
  emHit := 0;
  if n^.MilitiaInitial > 0 then
  begin
    totFree := n^.FreePop + FxFrac(n^.MilitiaInitial, 1000);
    emHit := FxMin(FxPct(22), FxMulFrac(FxDiv(FxFrac(n^.MilitiaInitial, 100), FxMax(FX_ONE, totFree)), 65, 100));
  end;
  if emHit > 0 then capD := FxPct(38) else capD := FxPct(28);
  disrupt := FxMin(capD, FxPM(LongInt(activeWars) * 45 + LongInt(activeCamps) * 30) +
                         milHit + emHit + forageH);
end;

procedure TradeEndowmentBonuses(n: PNation; w: PWorld; var extraGrain, extraCoin: TFixed;
                                var hasTimber, hasOre: Boolean);
var
  i: TNationIdx;
  pt: PNation;
begin
  extraGrain := 0; extraCoin := 0; hasTimber := False; hasOre := False;
  if (w = nil) or (n = nil) then Exit;
  for i := 0 to NATION_COUNT - 1 do
  begin
    if not (i in w^.Core.TradePacts[n^.Id]) then Continue;
    pt := w^.Nations[i];
    if (pt = nil) or (not pt^.IsAlive) then Continue;
    if pt^.Greer.SoilFertility >= FxI(82) then
    begin
      if n^.IsCoastal and pt^.IsCoastal then Inc(extraGrain, FxI(7))
      else Inc(extraGrain, FxPct(450));
    end;
    if pt^.Greer.Forests >= FxI(80) then begin hasTimber := True; Inc(extraCoin, FxI(4)); end;
    if pt^.Greer.MineReserves >= FxI(80) then begin hasOre := True; Inc(extraCoin, FxI(8)); end;
  end;
end;

function EffectiveWeather(weatherMult, canals: TFixed): TFixed;
begin
  if weatherMult < FxPct(98) then
    EffectiveWeather := weatherMult + FxMul(FxPct(98) - weatherMult, FxMin(FxPct(45), FxMulFrac(canals, 16, 1000)))
  else EffectiveWeather := weatherMult;
end;

type
  TDomGrainPos = record
    Harvest, Fisheries, PopNeed, ArmyNeed, PrisNeed, TotalNeed, WarDisPct, DomNet, BlockSev: TFixed;
  end;

procedure ComputeDomGrain(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var r: TDomGrainPos);
var
  doc: TDocSpec;
  fallowM, estM, canalY, effW, ruralW, arableCap, crowdM, effWks, soilM, baseFarm: TFixed;
  depUnused: TTroops;
  blkUnused: TNationId;
  campG, campC, mC, mG, mGr, pC, pG: TFixed;
  portCnt: Byte;
begin
  FillChar(r, SizeOf(r), 0);
  doc := DocSpecs[n^.Doctrine];
  if warDisrupt < 0 then
  begin
    if w <> nil then ComputeWarDisruption(n, w, warDisrupt, depUnused)
    else warDisrupt := 0;
  end;
  fallowM := FX_ONE;
  if n^.Policy.LandPolicy = landFallow then fallowM := FxPct(85)
  else if n^.Policy.LandPolicy = landUrbanCrafts then fallowM := FxPct(94);
  estM := FX_ONE + FxDivI(n^.EstateShare, 10);
  canalY := FX_ONE + FxMin(FxPct(16), FxMulFrac(n^.Greer.Works[wkCanals], 55, 10000));
  effW := EffectiveWeather(weatherMult, n^.Greer.Works[wkCanals]);

  ruralW := n^.Smallholders + n^.Slaves;
  arableCap := FxMax(FxI(270), FxI(LongInt(MaxI(1, n^.Provinces)) * 270));
  crowdM := FX_ONE;
  if ruralW > arableCap then
  begin
    { 10^0.35 = 2.2387 -> 2292 in Q21.10 }
    effWks := arableCap + FxMul(FxPow(ruralW - arableCap, FxPct(65)), 2292);
    crowdM := FxDiv(effWks, ruralW);
  end;
  soilM := FxPct(42) + FxMulFrac(n^.Greer.SoilFertility, 58, 8000);
  baseFarm := FxMulFrac(n^.Smallholders, 143, 1000) +
              FxMul(n^.Slaves, FxPM(122) + FxMulFrac(n^.EstateShare, 30, 1000));
  r.Harvest := FxMul(baseFarm, soilM);
  r.Harvest := FxMul(r.Harvest, FX_ONE + FxPM(LongInt(n^.Tech.Agronomy) * 55));
  r.Harvest := FxMul(r.Harvest, FxMul(canalY, effW));
  r.Harvest := FxMul(r.Harvest, FxMul(fallowM, estM));
  r.Harvest := FxMul(r.Harvest, FxMul(FX_ONE - FxMulFrac(warDisrupt, 80, 100), crowdM));

  campG := 0;
  if w <> nil then
  begin
    NavalBlockadeSeverity(n, w, r.BlockSev, blkUnused);
    if n^.IsCoastal then
    begin
      portCnt := CountProvsOfKind(w, n^.Id, pkPort);
      r.Fisheries := FxMul(FxI(6) + FxMulFrac(FxI(portCnt), 18, 10), FX_ONE - FxMulFrac(r.BlockSev, 85, 100));
    end;
    CampaignFieldUpkeep(n^.Id, w, campG, campC);
  end
  else if n^.IsCoastal then r.Fisheries := FxI(6);

  MountedUpkeep(n, mC, mG, mGr);
  r.ArmyNeed := FxMul(FxFrac(n^.StandingTroops, 1000), doc.UpkeepGrainK) + campG + mG;
  r.PopNeed := FxMulFrac(n^.Smallholders, 98, 1000) + FxMulFrac(n^.UrbanFree, 115, 1000) +
               FxMulFrac(n^.Slaves, 90, 1000);
  PrisonerUpkeep(n, pC, pG);
  r.PrisNeed := pG;
  r.TotalNeed := r.PopNeed + r.ArmyNeed + r.PrisNeed;
  r.WarDisPct := FxMulI(warDisrupt, 80);
  r.DomNet := r.Harvest + r.Fisheries - r.TotalNeed;
end;

procedure PairMerchCoin(n, pt: PNation; sev: TFixed; var merchC, lostC: TFixed);
var
  rBon, hBon, amt, extra, full, mult: TFixed;
begin
  rBon := FxMin(FxPct(26), FxMulFrac(n^.Greer.Works[wkRoads], 9, 1000));
  hBon := FxMin(FxPct(24), FxMulFrac(n^.Greer.Works[wkHarbors], 8, 1000));
  amt := FxI(22) + FxMulFrac(n^.UrbanFree, 30, 1000);
  if (not n^.IsIsland) and (not pt^.IsIsland) then amt := FxMul(amt, FX_ONE + FxMulFrac(rBon, 60, 100));
  extra := 0;
  if pt^.Greer.Forests >= FxI(80) then Inc(extra, FxI(4));
  if pt^.Greer.MineReserves >= FxI(80) then Inc(extra, FxI(8));
  full := FxMul(FxMul(amt + extra, n^.CoinPurity), FX_ONE + hBon);
  mult := FX_ONE;
  if sev > 0 then
  begin
    if n^.IsIsland or pt^.IsIsland then mult := FX_ONE - sev
    else if n^.IsCoastal then mult := FX_ONE - FxMulFrac(sev, 40, 100);
  end;
  merchC := FxMul(full, mult);
  lostC := full - merchC;
end;

type
  TNatTradePos = record
    Valid: Boolean;
    Dom: TDomGrainPos;
    Fill, Abund, ExpSup, NeedPull, MaxImp: TFixed;
  end;
  TProvGrain = record
    ExpId, ImpId: TNationIdx;
    Want, UnitPrice, LostVal: TFixed;
  end;

procedure ComputeWorldTradeFlows(w: PWorld; const weatherMults: array of TFixed; var outFlows: TAnnualTrade);
var
  pos: array[TNationIdx] of TNatTradePos;
  provs: array[0..21] of TProvGrain;
  sumOut, sumIn: array[TNationIdx] of TFixed;
  provCnt, k: Integer;
  i, j, expId, impId: TNationIdx;
  portCnt: Byte;
  n, na, nb, nExp, nImp: PNation;
  wm, capK, room, totalRoomCap, mcA, lcA, mcB, lcB, diff, pricePull, pairDem: TFixed;
  baseCap, unblkWant, blkMult, maxSev, want, scarcity, unitP, maxPay: TFixed;
  scale, moved, coinXfer, hBon, fullPort, mult: TFixed;
begin
  FillChar(outFlows, SizeOf(outFlows), 0);
  FillChar(pos, SizeOf(pos), 0);
  if w = nil then Exit;

  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if (n = nil) or (not n^.IsAlive) then Continue;
    wm := weatherMults[i]; if wm <= 0 then wm := FX_ONE;
    pos[i].Valid := True;
    ComputeDomGrain(n, w, wm, -FX_ONE, pos[i].Dom);
    capK := FxMax(FxI(40), n^.GranaryCapacity);
    pos[i].Fill := FxClamp(FxDiv(n^.GrainStores, capK), 0, FxPct(115));
    pos[i].Abund := pos[i].Dom.DomNet + FxMulI(pos[i].Fill - FX_HALF, 90);
    pos[i].ExpSup := FxMax(0, FxMulFrac(pos[i].Dom.DomNet, 48, 100) +
                              FxMulI(FxMax(0, pos[i].Fill - FxPct(35)), 55));
    pos[i].ExpSup := FxMin(pos[i].ExpSup, FxMax(0, n^.GrainStores + pos[i].Dom.DomNet - FxI(25)));
    room := FxMax(0, capK - n^.GrainStores);
    if not ((pos[i].Fill >= FxPct(92)) and (pos[i].Dom.DomNet >= FxI(10))) then
    begin
      pos[i].NeedPull := FxMax(0, FxMulFrac(-pos[i].Dom.DomNet, 85, 100)) +
                         FxMulI(FxMax(0, FxPct(58) - pos[i].Fill), 28);
      totalRoomCap := FxMax(0, FxMulFrac(-pos[i].Dom.DomNet, 105, 100)) +
                      FxMul(FxMulFrac(FxMax(0, FxPct(75) - pos[i].Fill), 18, 100), capK) + FxI(8);
      pos[i].MaxImp := FxMin(FxMax(0, room + FxMax(0, -pos[i].Dom.DomNet)), totalRoomCap);
    end;
  end;

  provCnt := 0;
  for i := 0 to NATION_COUNT - 2 do
  begin
    if not pos[i].Valid then Continue;
    for j := i + 1 to NATION_COUNT - 1 do
    begin
      if (not pos[j].Valid) or (not (j in w^.Core.TradePacts[i])) then Continue;
      na := w^.Nations[i]; nb := w^.Nations[j];
      PairMerchCoin(na, nb, pos[i].Dom.BlockSev, mcA, lcA);
      PairMerchCoin(nb, na, pos[j].Dom.BlockSev, mcB, lcB);

      Include(outFlows[i].Partners, j);
      outFlows[i].Pairs[j].Partner := j; outFlows[i].Pairs[j].MerchCoin := mcA;
      outFlows[i].Pairs[j].NetCoin := mcA; outFlows[i].Pairs[j].LostCoin := lcA;
      Inc(outFlows[i].MerchCoin, mcA); Inc(outFlows[i].LostCoin, lcA);

      Include(outFlows[j].Partners, i);
      outFlows[j].Pairs[i].Partner := i; outFlows[j].Pairs[i].MerchCoin := mcB;
      outFlows[j].Pairs[i].NetCoin := mcB; outFlows[j].Pairs[i].LostCoin := lcB;
      Inc(outFlows[j].MerchCoin, mcB); Inc(outFlows[j].LostCoin, lcB);

      if pos[j].Abund > pos[i].Abund then begin expId := j; impId := i; end
      else begin expId := i; impId := j; end;
      diff := pos[expId].Abund - pos[impId].Abund;
      if (diff <= FxI(6)) or (pos[expId].ExpSup <= FX_HALF) or (pos[impId].MaxImp <= FX_HALF) then Continue;

      pricePull := FxMul(FxMax(0, FxMulFrac(diff - FxI(30), 12, 100)),
                         FxClamp(FxDiv(FxPct(88) - pos[impId].Fill, FxPct(45)), 0, FX_ONE));
      pairDem := FxMin(pos[impId].MaxImp, pos[impId].NeedPull + pricePull);
      if pairDem <= FX_HALF then Continue;

      nExp := w^.Nations[expId]; nImp := w^.Nations[impId];
      if nExp^.IsCoastal and nImp^.IsCoastal then
      begin
        baseCap := FxMulI(FX_ONE + FxMin(FxPct(28),
          FxMulFrac(nExp^.Greer.Works[wkHarbors] + nImp^.Greer.Works[wkHarbors], 6, 1000)), 24);
        if (not nExp^.IsIsland) and (not nImp^.IsIsland) then
          baseCap := FxMul(baseCap, FX_ONE + FxMin(FxPct(16),
            FxMulFrac(nExp^.Greer.Works[wkRoads] + nImp^.Greer.Works[wkRoads], 4, 1000)));
      end
      else
        baseCap := FxMulI(FX_ONE + FxMin(FxPct(32),
          FxMulFrac(nExp^.Greer.Works[wkRoads] + nImp^.Greer.Works[wkRoads], 8, 1000)), 18);
      if nExp^.Greer.SoilFertility >= FxI(82) then baseCap := FxMulFrac(baseCap, 112, 100);

      unblkWant := FxMin(baseCap, FxMin(pos[expId].ExpSup, FxMin(pairDem, FxMulFrac(diff, 32, 100))));
      maxSev := FxMax(pos[expId].Dom.BlockSev, pos[impId].Dom.BlockSev);
      blkMult := FX_ONE;
      if maxSev > 0 then
      begin
        if nExp^.IsIsland or nImp^.IsIsland then blkMult := FX_ONE - maxSev
        else blkMult := FX_ONE - FxMulFrac(maxSev, 30, 100);
      end;
      want := FxMul(unblkWant, blkMult);
      if want <= FX_HALF then Continue;

      scarcity := FxClamp(FX_ONE + FxMulFrac(FxPct(45) - pos[impId].Fill, 55, 100) -
                                   FxMulFrac(pos[expId].Fill - FxPct(55), 40, 100), FxPct(55), FxPct(155));
      if pos[impId].Dom.DomNet < 0 then
        Inc(scarcity, FxMin(FxPct(25), FxMulFrac(-pos[impId].Dom.DomNet, 8, 1000)));
      unitP := FxMul(scarcity, FxPct(75) + (FxMin(nExp^.CoinPurity, nImp^.CoinPurity) shr 2));
      maxPay := outFlows[impId].Pairs[expId].MerchCoin + FxMax(0, nImp^.Treasury shr 2);
      if (unitP > 0) and (FxMul(want, unitP) > maxPay) then want := FxDiv(maxPay, unitP);
      if want <= FX_HALF then Continue;

      if provCnt < 22 then
      begin
        provs[provCnt].ExpId := expId; provs[provCnt].ImpId := impId;
        provs[provCnt].Want := want; provs[provCnt].UnitPrice := unitP;
        provs[provCnt].LostVal := FxMul(FxMax(0, unblkWant - want), unitP);
        Inc(provCnt);
      end;
    end;
  end;

  FillChar(sumOut, SizeOf(sumOut), 0);
  FillChar(sumIn, SizeOf(sumIn), 0);
  for k := 0 to provCnt - 1 do
  begin
    Inc(sumOut[provs[k].ExpId], provs[k].Want);
    Inc(sumIn[provs[k].ImpId], provs[k].Want);
  end;

  for k := 0 to provCnt - 1 do
  begin
    expId := provs[k].ExpId; impId := provs[k].ImpId;
    scale := FX_ONE;
    if (sumOut[expId] > pos[expId].ExpSup) and (sumOut[expId] > 0) then
      scale := FxMin(scale, FxDiv(pos[expId].ExpSup, sumOut[expId]));
    if (sumIn[impId] > pos[impId].MaxImp) and (sumIn[impId] > 0) then
      scale := FxMin(scale, FxDiv(pos[impId].MaxImp, sumIn[impId]));
    moved := FxRound1(FxMul(provs[k].Want, scale));
    if moved < FX_HALF then Continue;
    coinXfer := FxRound1(FxMul(moved, provs[k].UnitPrice));

    outFlows[expId].Pairs[impId].GrainFlow := -moved;
    outFlows[expId].Pairs[impId].GrainPrice := provs[k].UnitPrice;
    outFlows[expId].Pairs[impId].GrainCoin := coinXfer;
    outFlows[expId].Pairs[impId].NetCoin := outFlows[expId].Pairs[impId].MerchCoin + coinXfer;
    Dec(outFlows[expId].NetGrain, moved);
    Inc(outFlows[expId].GrainCoin, coinXfer);

    outFlows[impId].Pairs[expId].GrainFlow := moved;
    outFlows[impId].Pairs[expId].GrainPrice := provs[k].UnitPrice;
    outFlows[impId].Pairs[expId].GrainCoin := -coinXfer;
    outFlows[impId].Pairs[expId].NetCoin := outFlows[impId].Pairs[expId].MerchCoin - coinXfer;
    if (pos[impId].Dom.BlockSev > 0) and (provs[k].LostVal > 0) then
    begin
      Inc(outFlows[impId].Pairs[expId].LostCoin, provs[k].LostVal);
      Inc(outFlows[impId].LostCoin, provs[k].LostVal);
    end;
    Inc(outFlows[impId].NetGrain, moved);
    Dec(outFlows[impId].GrainCoin, coinXfer);
  end;

  for i := 0 to NATION_COUNT - 1 do
  begin
    if not pos[i].Valid then Continue;
    n := w^.Nations[i];
    if n^.IsCoastal then
    begin
      portCnt := CountProvsOfKind(w, i, pkPort);
      if portCnt > 0 then
      begin
        hBon := FxMin(FxPct(24), FxMulFrac(n^.Greer.Works[wkHarbors], 8, 1000));
        fullPort := FxMul(FxMulI(n^.CoinPurity, LongInt(portCnt) * 3), FX_ONE + hBon);
        mult := FX_ONE;
        if pos[i].Dom.BlockSev > 0 then
        begin
          if n^.IsIsland then mult := FX_ONE - pos[i].Dom.BlockSev
          else mult := FX_ONE - FxMulFrac(pos[i].Dom.BlockSev, 40, 100);
        end;
        Inc(outFlows[i].MerchCoin, FxMul(fullPort, mult));
        Inc(outFlows[i].LostCoin, fullPort - FxMul(fullPort, mult));
      end;
    end;
    outFlows[i].TotalCoin := outFlows[i].MerchCoin + outFlows[i].GrainCoin;
  end;
end;

procedure PrepareAnnualTrade(w: PWorld; const weatherMults: array of TFixed);
begin
  if w^.AnnualTrade = nil then New(w^.AnnualTrade);
  ComputeWorldTradeFlows(w, weatherMults, w^.AnnualTrade^);
end;

procedure ClearAnnualTrade(w: PWorld);
begin
  if w^.AnnualTrade <> nil then begin Dispose(w^.AnnualTrade); w^.AnnualTrade := nil; end;
end;

procedure GetNationTradeFlow(n: PNation; w: PWorld; weatherMult: TFixed; var tf: TNationTradeFlow);
var
  wm: array[TNationIdx] of TFixed;
  tmp: PAnnualTrade;
  i: TNationIdx;
begin
  FillChar(tf, SizeOf(tf), 0);
  if (w = nil) or (n = nil) then Exit;
  if w^.AnnualTrade <> nil then begin tf := w^.AnnualTrade^[n^.Id]; Exit; end;
  for i := 0 to NATION_COUNT - 1 do wm[i] := FX_ONE;
  if weatherMult > 0 then wm[n^.Id] := weatherMult;
  New(tmp);
  ComputeWorldTradeFlows(w, wm, tmp^);
  tf := tmp^[n^.Id];
  Dispose(tmp);
end;

procedure EstimateGreerBreakdown(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var bd: TGreerBreakdown);
var
  doc: TDocSpec;
  depUnused: TTroops;
  soilF, forF, mineF, farmL, urbanL, capProd, techM, tradeBon, provSc: TFixed;
  stabM, disM, outM, effW, indM, rawAg, rawCr, rawCap, prod: TFixed;
  nonAq, granM, baseCapM, compDrag, popOver, popStr, mC, mG, mGr, milM: TFixed;
  exG, exC, fScarc, mScarc, deplOv, mEff, mMult, maint: TFixed;
  hasT, hasO: Boolean;
begin
  FillChar(bd, SizeOf(bd), 0);
  doc := DocSpecs[n^.Doctrine];
  if warDisrupt < 0 then
  begin
    if w <> nil then ComputeWarDisruption(n, w, warDisrupt, depUnused)
    else warDisrupt := 0;
  end;

  soilF := FxPow(FxDivI(n^.Greer.SoilFertility, 85), FxPct(75));
  forF  := FxPow(FxDivI(n^.Greer.Forests, 80), FxPct(45));
  mineF := FxPct(65) + FxMulFrac(FxPow(FxDivI(n^.Greer.MineReserves, 80), FxPct(60)), 35, 100);

  farmL := FxMulFrac(n^.Smallholders, 95, 1000) +
           FxMul(n^.Slaves, FxPM(78) + FxMulFrac(n^.EstateShare, 30, 1000));
  urbanL := FxMul(n^.UrbanFree, FxPM(115) + FxPM(LongInt(n^.Tech.Mechanics) * 18));
  if n^.Policy.LandPolicy = landUrbanCrafts then urbanL := FxMulFrac(urbanL, 108, 100);
  capProd := FxMulFrac(FxPow(n^.Greer.Capital, FxPct(70)), 145, 100);

  techM := FX_ONE + FxPM(LongInt(n^.Tech.Agronomy) * 60 + LongInt(n^.Tech.Mechanics) * 55 +
                         LongInt(n^.Tech.Civic) * 40);
  tradeBon := FxMul(FxMulI(FxPct(260) + FxMulI(n^.Monetization, 3), w^.TradeCount(n^.Id)), n^.CoinPurity);
  provSc := FxPct(55) + FxPct(LongInt(n^.Provinces) * 12);

  stabM := FxPct(72) + FxMulFrac(n^.Stability, 28, 8000);
  disM := FxMax(FxPct(55), FX_ONE - warDisrupt);
  outM := FxMul(FxMul(techM, stabM), disM);

  effW := EffectiveWeather(weatherMult, n^.Greer.Works[wkCanals]);
  indM := FX_ONE + FxPM((LongInt(n^.Industriousness) - 6) * 25);
  rawAg := FxMul(FxMul(FxMulFrac(farmL, 31, 100), soilF), effW);
  rawCr := FxMul(FxMul(FxMulFrac(urbanL, 34, 100), FxMul(forF, mineF)),
                 FxMul(FxPct(85) + FxMulFrac(n^.Monetization, 28, 100), indM));
  rawCap := FxMul(capProd, provSc);
  prod := FxMul(rawAg + rawCr + rawCap + tradeBon, outM);

  nonAq := FxMax(0, n^.Greer.Capital - n^.Greer.Works[wkAqueducts]);
  granM := FxMulI(FX_GRANARY_UPKEEP_G, n^.Granaries);
  baseCapM := FxMulFrac(nonAq, 70, 100) + FxMulFrac(n^.Greer.Works[wkAqueducts], 96, 100) + granM;
  if n^.Greer.Capital > FxI(64) then
    compDrag := FxPow(n^.Greer.Capital - FxI(64), FxPct(124)) shr 2
  else compDrag := 0;
  popOver := FxMax(0, n^.TotalPop - FxI(LongInt(MaxI(1, n^.Provinces)) * 400));
  popStr := FxMulFrac(popOver, 45, 10000) + FxMul(popOver, FxMulFrac(n^.Greer.Capital, 8, 100000));
  MountedUpkeep(n, mC, mG, mGr);
  milM := FxMul(FxFrac(n^.StandingTroops, 1000), FxPct(40) + FxMulFrac(doc.StandingRatio, 55, 100)) +
          FxMulFrac(FxI(n^.Fleet), 11, 100) + FxMulFrac(n^.Fortifications, 8, 100) + mGr;

  TradeEndowmentBonuses(n, w, exG, exC, hasT, hasO);
  fScarc := FxMax(0, FxMulFrac(FxI(55) - n^.Greer.Forests, 4, 1000));
  if hasT then fScarc := fScarc shr 1;
  mScarc := FxMax(0, FxMulFrac(FxI(45) - n^.Greer.MineReserves, 3, 1000));
  if hasO then mScarc := mScarc shr 1;
  deplOv := FX_ONE + fScarc + mScarc;
  mEff := FxMax(FxPct(80), FX_ONE - FxPct(LongInt(n^.Tech.Civic) * 3 + LongInt(n^.Tech.Mechanics) * 2));
  mMult := FxMul(deplOv, mEff);
  maint := FxMax(0, FxMul(baseCapM + compDrag + popStr + milM, mMult) - n^.RepairFund);

  bd.Production := prod; bd.Maintenance := maint; bd.Surplus := prod - maint;
  bd.OutAgrarian := FxMul(rawAg, outM); bd.OutCraft := FxMul(rawCr, outM);
  bd.OutCapital := FxMul(rawCap, outM); bd.OutTrade := FxMul(tradeBon, outM);
  bd.StabMult := stabM;
  bd.MaintBase := FxMul(baseCapM, mMult); bd.MaintComplexity := FxMul(compDrag, mMult);
  bd.MaintMilitary := FxMul(milM, mMult); bd.MaintPopStrain := FxMul(popStr, mMult);
  bd.DepletionPct := FxMulI(deplOv - FX_ONE, 100);
end;

procedure CalcProdAndMaint(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var prod, maint: TFixed);
var bd: TGreerBreakdown;
begin
  EstimateGreerBreakdown(n, w, weatherMult, warDisrupt, bd);
  prod := bd.Production; maint := bd.Maintenance;
end;

procedure EstimateGrainBalance(n: PNation; w: PWorld; weatherMult, warDisrupt: TFixed; var gb: TGrainBalance);
var
  dom: TDomGrainPos;
  tf: TNationTradeFlow;
  totIn: TFixed;
begin
  ComputeDomGrain(n, w, weatherMult, warDisrupt, dom);
  GetNationTradeFlow(n, w, weatherMult, tf);
  totIn := tf.NetGrain + dom.Fisheries;
  gb.Harvest := dom.Harvest; gb.TradeInflow := totIn;
  gb.TradePactsGrain := tf.NetGrain; gb.TradePactsCoin := tf.GrainCoin;
  gb.Fisheries := dom.Fisheries; gb.PopNeed := dom.PopNeed;
  gb.ArmyNeed := dom.ArmyNeed; gb.PrisonerNeed := dom.PrisNeed;
  gb.TotalNeed := dom.TotalNeed; gb.WarDisruptPct := dom.WarDisPct;
  gb.Net := dom.Harvest + totIn - dom.TotalNeed;
end;

function TaxRateOf(t: TTaxLevel): TFixed;
begin
  case t of
    taxLow:      TaxRateOf := FxPct(72);
    taxModerate: TaxRateOf := FX_ONE;
    taxHeavy:    TaxRateOf := FxPct(128);
    taxPunitive: TaxRateOf := FxPct(152);
  end;
end;

{ Deduplicated domestic coin base + fixed non-army expenditures shared by Budget & AnnualEconomy }
procedure CalcBaseCoinAndFixedCosts(n: PNation; w: PWorld; taxM: TFixed;
                                    var baseTaxedCoin, fixedCosts, mountedCoin, campCoin: TFixed);
var
  rBon, hBon, indM, ucM, rC, uC, eC, mC: TFixed;
  fleetC, capSM, nonAq, capC, patC, refC, pC, pG, campG, mntG, mntGr: TFixed;
begin
  rBon := FxMin(FxPct(26), FxMulFrac(n^.Greer.Works[wkRoads], 9, 1000));
  hBon := FxMin(FxPct(24), FxMulFrac(n^.Greer.Works[wkHarbors], 8, 1000));
  indM := FX_ONE + FxPM((LongInt(n^.Industriousness) - 6) * 25);
  if n^.Policy.LandPolicy = landUrbanCrafts then ucM := FxPct(112) else ucM := FX_ONE;

  rC := FxMul(FxMulFrac(n^.Smallholders, 65, 1000),
              FxMul(FxPct(25) + FxMulFrac(n^.Monetization, 75, 100), FX_ONE + rBon));
  uC := FxMul(FxMul(n^.UrbanFree, FxPM(175) + FxPM(LongInt(n^.Tech.Mechanics) * 22)),
              FxMul(FxPct(45) + FxMulFrac(n^.Monetization, 55, 100), FxMul(indM, FxMul(FX_ONE + hBon, ucM))));
  eC := FxMul(FxMul(n^.Slaves, n^.EstateShare),
              FxMulFrac(FxPct(35) + FxMulFrac(n^.Monetization, 65, 100), 115, 1000));
  mC := FxMul(FxMulFrac(n^.Greer.MineReserves, 42, 75),
              FxMul(FX_HALF + (n^.Monetization shr 1), FX_ONE + rBon)) +
        FxMulFrac(FxI(CountProvsOfKind(w, n^.Id, pkMining)), 35, 10);

  baseTaxedCoin := FxMul(FxMul(rC + uC + eC + mC, taxM), FxPct(85) + FxMulFrac(n^.CoinPurity, 15, 100));

  fleetC := FxMulFrac(FxI(n^.Fleet), 70, 100);
  if n^.Policy.CapitalStance = capExpand then capSM := FxPct(125)
  else if n^.Policy.CapitalStance = capRetrench then capSM := FxPct(72)
  else capSM := FX_ONE;
  nonAq := FxMax(0, n^.Greer.Capital - n^.Greer.Works[wkAqueducts]);
  capC := FxMul(FxMulFrac(nonAq, 44, 100) + FxMulFrac(n^.Greer.Works[wkAqueducts], 68, 100), capSM) +
          FxMulI(FX_GRANARY_UPKEEP_C, n^.Granaries);
  patC := PatronageCost(n);
  refC := ReformInstalment(n);
  PrisonerUpkeep(n, pC, pG);
  CampaignFieldUpkeep(n^.Id, w, campG, campCoin);
  MountedUpkeep(n, mountedCoin, mntG, mntGr);
  fixedCosts := fleetC + capC + patC + refC + pC + campCoin + mountedCoin;
end;

function EstimateArmyCoinBudget(n: PNation; w: PWorld): TFixed;
var
  effTax, baseC, fixedC, mntC, campC, tradeC, tribIn, tribOut: TFixed;
  tf: TNationTradeFlow;
  i: TNationIdx;
  ov: TNationId;
begin
  effTax := FxMax(FX_ONE, TaxRateOf(n^.Policy.TaxLevel));
  CalcBaseCoinAndFixedCosts(n, w, effTax, baseC, fixedC, mntC, campC);
  tradeC := 0; tribIn := 0; tribOut := 0;
  if w <> nil then
  begin
    GetNationTradeFlow(n, w, FX_ONE, tf);
    tradeC := tf.MerchCoin;
    for i := 0 to NATION_COUNT - 1 do
    begin
      ov := w^.Core.Tributes[i].Overlord;
      if ov = NAT_NONE then Continue;
      if (ov = n^.Id) and w^.Nations[i]^.IsAlive and (not w^.AtWar(i, n^.Id)) then
        Inc(tribIn, w^.Core.Tributes[i].Amount)
      else if (i = n^.Id) and w^.Nations[ov]^.IsAlive and (not w^.AtWar(n^.Id, ov)) then
        Inc(tribOut, w^.Core.Tributes[i].Amount);
    end;
  end;
  EstimateArmyCoinBudget := baseC + tradeC + tribIn - fixedC - tribOut;
end;

function GrainPrice(n: PNation; w: PWorld): TFixed;
var
  sev, baseP: TFixed;
  blkUnused: TNationId;
  partners: Byte;
begin
  partners := w^.TradeCount(n^.Id);
  baseP := FxPct(165) - FxMin(FxPct(35), FxPct(LongInt(partners) * 12));
  if n^.IsCoastal then Dec(baseP, FxPct(12));
  NavalBlockadeSeverity(n, w, sev, blkUnused);
  baseP := FxMul(FxDiv(baseP, FxMax(FxPct(55), n^.CoinPurity)), FX_ONE + FxMulFrac(sev, 85, 100));
  GrainPrice := FxClamp(baseP, FxPct(90), FxPct(450));
end;

function GrainMarketDepth(n: PNation; w: PWorld): TFixed;
begin
  GrainMarketDepth := FxMax(FxI(30), FxI(25 + LongInt(w^.TradeCount(n^.Id)) * 22) +
                            FxMulFrac(n^.UrbanFree, 4, 100) + FxMulFrac(n^.Greer.Works[wkHarbors], 60, 100));
end;

procedure QuoteGrainSale(n: PNation; w: PWorld; amtK: TFixed;
                         var sellAmt, proceeds, avgPrice, endFactor: TFixed);
var
  depth, baseP, startF: TFixed;
begin
  sellAmt := FxMin(amtK, FxMax(0, n^.GrainStores));
  if sellAmt <= 100 then
  begin sellAmt := 0; proceeds := 0; avgPrice := 0; endFactor := FX_ONE; Exit; end;
  depth := GrainMarketDepth(n, w);
  baseP := FxMul(FxMulFrac(GrainPrice(n, w), 68, 100), n^.CoinPurity);
  startF := FxMax(FxPct(25), FxDiv(FX_ONE, FX_ONE + FxDiv(n^.GrainSoldThisYear, depth)));
  endFactor := FxMax(FxPct(25), FxDiv(FX_ONE, FX_ONE + FxDiv(n^.GrainSoldThisYear + sellAmt, depth)));
  avgPrice := FxMul(baseP, (startF + endFactor) shr 1);
  proceeds := FxRound1(FxMul(sellAmt, avgPrice));
end;

function BuyGrain(n: PNation; w: PWorld; amtK: TFixed; var msg: string): Boolean;
var
  price, cost, room: TFixed;
begin
  if amtK <= 0 then begin msg := PS('Enter a positive grain amount.'); BuyGrain := False; Exit; end;
  room := FxMax(0, n^.GranaryCapacity - n^.GrainStores);
  if room < FX_ONE then begin msg := PS('Granaries are already full.'); BuyGrain := False; Exit; end;
  if amtK > room then amtK := room;
  price := GrainPrice(n, w);
  cost := FxRound1(FxMul(amtK, price));
  if n^.Treasury < cost then
  begin
    msg := PS('Need ') + FmtFx0(cost) + ' ' + NationCurrency(n^.Id) + PS(' (have ') + FmtFx0(n^.Treasury) + ').';
    BuyGrain := False; Exit;
  end;
  Dec(n^.Treasury, cost);
  Inc(n^.GrainStores, amtK);
  msg := PS('Bought ') + FmtFx1(amtK) + PS('k grain at ') + FmtFx2(price) + PS('/k (-') +
         FmtFx0(cost) + PS(' coin).');
  BuyGrain := True;
end;

function SellGrain(n: PNation; w: PWorld; amtK: TFixed; var msg: string): Boolean;
var
  sellAmt, proceeds, avgP, endF: TFixed;
begin
  if amtK <= 0 then begin msg := PS('Enter a positive grain amount.'); SellGrain := False; Exit; end;
  QuoteGrainSale(n, w, amtK, sellAmt, proceeds, avgP, endF);
  if sellAmt <= 100 then begin msg := PS('No grain available in granaries.'); SellGrain := False; Exit; end;
  n^.GrainStores := FxMax(0, n^.GrainStores - sellAmt);
  Inc(n^.GrainSoldThisYear, sellAmt);
  Inc(n^.Treasury, proceeds);
  msg := PS('Sold ') + FmtFx1(sellAmt) + PS('k grain at ') + FmtFx2(avgP) +
         PS('/k (+') + FmtFx0(proceeds) + PS(' coin).');
  SellGrain := True;
end;

function SustainableTroops(n: PNation; w: PWorld): TTroops;
var
  doc: TDocSpec;
  maxPool, grainCap, coinCap, combCap: TTroops;
  gb: TGrainBalance;
  mC, mG, mGr, grainBuf, availG, coinBuf, availC, gp, effC, combUp: TFixed;
begin
  doc := DocSpecs[n^.Doctrine];
  maxPool := MaxLevyPool(n);
  if w = nil then begin SustainableTroops := maxPool; Exit; end;
  EstimateGrainBalance(n, w, FX_ONE, 0, gb);
  MountedUpkeep(n, mC, mG, mGr);
  grainBuf := FxMin(FxI(15), FxMulFrac(n^.GrainStores, 5, 100));
  availG := gb.Harvest + FxMax(gb.Fisheries, gb.TradeInflow) - gb.PopNeed - gb.PrisonerNeed - mG + grainBuf;
  if (availG > 0) and (doc.UpkeepGrainK > 0) then
    grainCap := FxRound(FxMulI(FxDiv(availG, doc.UpkeepGrainK), 1000))
  else grainCap := 0;
  coinBuf := FxMin(FxI(25), FxMulFrac(n^.Treasury, 5, 100));
  availC := EstimateArmyCoinBudget(n, w) + coinBuf;
  if (availC > 0) and (doc.UpkeepCoinK > 0) then
    coinCap := FxRound(FxMulI(FxDiv(availC, doc.UpkeepCoinK), 1000))
  else coinCap := 0;
  if (n^.IsCoastal or (w^.TradeCount(n^.Id) > 0)) and (availC > 0) then
  begin
    gp := FxMax(FX_ONE, GrainPrice(n, w));
    effC := availC + FxMul(availG, gp);
    combUp := doc.UpkeepCoinK + FxMul(doc.UpkeepGrainK, gp);
    if (effC > 0) and (combUp > 0) then
    begin
      combCap := FxRound(FxMulI(FxDiv(effC, combUp), 1000));
      if combCap > grainCap then grainCap := combCap;
    end;
  end;
  SustainableTroops := MaxL(0, MinL(maxPool, MinL(grainCap, coinCap)));
end;

function SettleTribute(w: PWorld; trib: TNationIdx; due, means: TFixed): TFixed;
var
  paid: TFixed;
begin
  if w^.TributeYear <> w^.Core.Year then
  begin
    FillChar(w^.TributePaid, SizeOf(w^.TributePaid), 0);
    w^.TributeYear := w^.Core.Year;
  end;
  if w^.TributePaid[trib] > 0 then begin SettleTribute := w^.TributePaid[trib]; Exit; end;
  paid := FxMin(due, FxMax(0, means));
  w^.TributePaid[trib] := paid;
  SettleTribute := paid;
end;

procedure AdvanceTechAndCohorts(n: PNation; w: PWorld; var rng: TRNG; isPlayer: Boolean; var notes: TNoteList);
var
  relMult, baseProg, need, gain: TFixed;
  relNote: string;
  lvl: Byte;
  i: Integer;
  shortOut, carOut: TTroops;
begin
  if (n^.Tech.Focus <> tfNone) and (TechLevelOf(n^.Tech, n^.Tech.Focus) < 5) then
  begin
    case n^.Policy.TechPatronage of
      patNone:     baseProg := FxPct(350);
      patModest:   baseProg := FxI(12);
      patGenerous: baseProg := FxI(24);
    end;
    baseProg := FxMul(baseProg, FxPct(75) + FxDivI(n^.UrbanFree, 900));
    baseProg := FxMul(baseProg, FxPct(85) + FxDivI(n^.Stability, 250));
    if n^.Tech.Focus = tfPhilosophy then
      baseProg := FxMul(baseProg, FX_ONE + FxPct(LongInt(n^.Tech.Civic) * 5));
    ReligiousTechModifier(n, n^.Tech.Focus, relMult, relNote);
    if isPlayer and (Length(relNote) > 0) then notes.Add(relNote);
    gain := FxMul(FxMul(baseProg, relMult), rng.UniformFx(FxPct(85), FxPct(115)));
    lvl := TechLevelOf(n^.Tech, n^.Tech.Focus);
    need := FxI(55 + LongInt(lvl) * 35);
    case n^.Tech.Focus of
      tfAgronomy: begin
        Inc(n^.Tech.AgronomyProg, gain);
        if n^.Tech.AgronomyProg >= need then
        begin
          Inc(n^.Tech.Agronomy); n^.Tech.AgronomyProg := 0;
          n^.Prestige := FxClamp(n^.Prestige + FxI(3), 0, FxI(100));
          if isPlayer then notes.Add(PS('BREAKTHROUGH: Agronomy reached Level ') + FmtInt(n^.Tech.Agronomy) + '!');
        end;
      end;
      tfMechanics: begin
        Inc(n^.Tech.MechanicsProg, gain);
        if n^.Tech.MechanicsProg >= need then
        begin
          Inc(n^.Tech.Mechanics); n^.Tech.MechanicsProg := 0;
          n^.Prestige := FxClamp(n^.Prestige + FxI(3), 0, FxI(100));
          if isPlayer then notes.Add(PS('BREAKTHROUGH: Mechanics reached Level ') + FmtInt(n^.Tech.Mechanics) + '!');
        end;
      end;
      tfCivic: begin
        Inc(n^.Tech.CivicProg, gain);
        if n^.Tech.CivicProg >= need then
        begin
          Inc(n^.Tech.Civic); n^.Tech.CivicProg := 0;
          n^.Prestige := FxClamp(n^.Prestige + FxI(3), 0, FxI(100));
          if isPlayer then notes.Add(PS('BREAKTHROUGH: Civic Admin reached Level ') + FmtInt(n^.Tech.Civic) + '!');
        end;
      end;
      tfPhilosophy: begin
        Inc(n^.Tech.PhilosophyProg, gain);
        if n^.Tech.PhilosophyProg >= need then
        begin
          Inc(n^.Tech.Philosophy); n^.Tech.PhilosophyProg := 0;
          n^.Prestige := FxClamp(n^.Prestige + FxPct(350), 0, FxI(100));
          if isPlayer then notes.Add(PS('BREAKTHROUGH: Natural Philosophy reached Level ') + FmtInt(n^.Tech.Philosophy) + '!');
        end;
      end;
    end;
  end;

  if (n^.ReformTarget <> DOC_NONE) and (n^.ReformYearsLeft > 0) then
  begin
    Dec(n^.ReformYearsLeft);
    if n^.ReformYearsLeft = 0 then
    begin
      n^.Doctrine := n^.ReformTarget; n^.ReformTarget := DOC_NONE;
      n^.ArmyTraining := FxClamp((n^.ArmyTraining + DocSpecs[n^.Doctrine].TrainBase) shr 1, FxI(30), FxI(95));
      if isPlayer then
        notes.Add(PS('MILITARY REFORM COMPLETE: Army now fights in the ') + DocName(n^.Doctrine) + PS(' tradition!'));
    end;
  end;

  shortOut := 0; carOut := 0;
  for i := 0 to n^.CohortCount - 1 do
  begin
    if n^.Cohorts[i].YearsServed < 250 then Inc(n^.Cohorts[i].YearsServed);
    if (n^.Cohorts[i].Term = stShortTerm) and (n^.Cohorts[i].YearsServed >= ShortTermServiceYears) then
    begin Inc(shortOut, n^.Cohorts[i].Count); n^.Cohorts[i].Count := 0; end
    else if (n^.Cohorts[i].Term = stCareer) and (n^.Cohorts[i].YearsServed >= CareerServiceYears) then
    begin Inc(carOut, n^.Cohorts[i].Count); n^.Cohorts[i].Count := 0; end;
  end;
  if shortOut + carOut > 0 then
  begin
    n^.StandingTroops := MaxL(0, n^.StandingTroops - (shortOut + carOut));
    ReturnSoldiersToCivs(n, shortOut + carOut);
    ReconcileTroopCohorts(n);
    ReconcileCampaignForces(w);
    if isPlayer and (shortOut > 0) then
      notes.Add(PS('MUSTERED OUT: ') + FmtComma(shortOut) +
                PS(' soldiers finished their 4 years of service and went home.'));
    if isPlayer and (carOut > 0) then
      notes.Add(PS('MUSTERED OUT: ') + FmtComma(carOut) +
                PS(' veterans retired after 25 years of service.'));
  end;
  n^.LastShortTermOut := shortOut; n^.LastCareerOut := carOut; n^.ShortTermRaised := 0;
  n^.ArmyTraining := FxClamp(
    n^.ArmyTraining + FxMulFrac(DocSpecs[n^.Doctrine].TrainBase - n^.ArmyTraining, 8, 100), FxI(25), FxI(98));
end;

procedure RunAnnualEconomy(n: PNation; w: PWorld; var rng: TRNG;
                           weatherMult: TFixed; weather: TWeatherKind; var notes: TNoteList);
var
  doc: TDocSpec;
  activeWars: Byte;
  i: TNationIdx;
  ci: Integer;
  isPlayer, famine, insolv: Boolean;
  warDisrupt: TFixed;
  deployed, deserted, lostCav: TTroops;
  lostCh: Byte;
  soilD, soilR, prod, maint, surplus, avgEco, chg, act, deficit, decay, stepL, stabH: TFixed;
  gb: TGrainBalance;
  tf: TNationTradeFlow;
  grainNet, preOverNet, baseC, fixedC, mntC, campC, armyC, blkSev, prizeC: TFixed;
  blkId, ov: TNationId;
  domGrossC, tribIn, tribOut, grossC, debaseB, recoinC, coinNet: TFixed;
  needed, impP, canBuy, cost, capLim, overf, expShare, exported, spoiled, satD, satM, mSale: TFixed;
  famDeathsK, shortf, mort, lostS, lostU, lostSl, shortBy: TFixed;
  fbR, fdR, abBoost, fillR, surpR, popPerP, sbBon, slbR, sldR, cov, uDAdj: TFixed;
  bS, dS, bU, dU, bSl, dSl, rDens, migR, mig, estShift, latF, disp, dispF, stabDrop: TFixed;
  fSlK, elSlK, restSlK, restW, restP, domSl, freedD, freedF, leftF, targetMon: TFixed;
begin
  if not n^.IsAlive then Exit;
  isPlayer := (n^.Id = w^.Core.PlayerId);
  n^.LastWeather := weather;
  doc := DocSpecs[n^.Doctrine];
  activeWars := w^.WarCount(n^.Id);
  ComputeWarDisruption(n, w, warDisrupt, deployed);

  { 1. Ecological depletion & regen }
  soilD := FxMulFrac(n^.EstateShare, 24, 10) +
           FxMulFrac(FxDivI(n^.TotalPop, MaxI(1, n^.Provinces) * 420), 145, 100);
  if n^.Policy.TaxLevel = taxPunitive then Inc(soilD, FxPct(60));
  soilR := FxPct(185) + FxPct(LongInt(n^.Tech.Agronomy) * 38) +
           FxMulFrac(n^.Greer.VirginLand, 115, 10000) +
           FxMulFrac(FxI(CountProvsOfKind(w, n^.Id, pkBreadbasket)), 25, 100);
  case n^.Policy.LandPolicy of
    landFallow:       begin Inc(soilR, FxPct(220)); soilD := FxMulFrac(soilD, 72, 100); end;
    landFavorSmall:   begin Inc(soilR, FxPct(60));  soilD := FxMulFrac(soilD, 90, 100); end;
    landUrbanCrafts:  soilD := FxMulFrac(soilD, 94, 100);
    landFavorEstates: soilD := FxMulFrac(soilD, 118, 100);
  end;
  n^.Greer.SoilFertility := FxClamp(n^.Greer.SoilFertility + soilR - soilD, FxI(15), FxI(120));
  if (soilD > FxMulFrac(soilR, 85, 100)) and (n^.Greer.VirginLand > 0) then
    n^.Greer.VirginLand := FxClamp(n^.Greer.VirginLand - FxMulFrac(soilD - FxMulFrac(soilR, 70, 100), 55, 100),
                                   0, FxI(100));
  WearResources(n, w, activeWars);

  { 2. Greer production vs maintenance }
  CalcProdAndMaint(n, w, weatherMult, warDisrupt, prod, maint);
  surplus := prod - maint;
  n^.RepairFund := 0;
  n^.Greer.LastProduction := prod; n^.Greer.LastMaintenance := maint; n^.Greer.LastSurplus := surplus;
  avgEco := FxMulFrac(n^.Greer.SoilFertility, 45, 100) + FxMulFrac(n^.Greer.Forests, 30, 100) +
            (n^.Greer.MineReserves shr 2);

  if surplus >= 0 then
  begin
    n^.Greer.CrisisStreak := 0; n^.Greer.CrisisType := criNone;
    if surplus < FxMul(maint, FX_THIN_MARGIN) then n^.Greer.CollapseStage := 1
    else if (n^.Greer.CollapseStage > 0) and (surplus > FxMul(maint, FX_COMF_MARGIN)) then
      Dec(n^.Greer.CollapseStage);
    chg := WorksChange(n^.Greer, n^.Policy.CapitalStance, surplus, maint);
    act := ApplyWorksChange(n^.Greer, n^.Id, n^.Policy.WorksFocus, chg);
    if (n^.Policy.CapitalStance = capExpand) and (act > 0) then
      n^.Prestige := FxClamp(n^.Prestige + FxPct(80), 0, FxI(100))
    else if n^.Policy.CapitalStance = capRetrench then
    begin
      Inc(n^.Greer.Waste, FxMax(0, -act) shr 1);
      n^.Prestige := FxClamp(n^.Prestige - FxPct(90), 0, FxI(100));
      if isPlayer then notes.Add(PS('As ordered, some public works were let go, easing upkeep.'));
    end
    else n^.Greer.Waste := FxMax(0, n^.Greer.Waste - FxMax(0, act));
  end
  else
  begin
    deficit := -surplus;
    if n^.Greer.CrisisStreak < 250 then Inc(n^.Greer.CrisisStreak);
    if (avgEco >= FxI(56)) and (n^.Greer.CrisisStreak < 2) then
    begin
      n^.Greer.CrisisType := criMaintenance;
      if n^.Greer.CollapseStage < 2 then n^.Greer.CollapseStage := 2;
      decay := FxMin(FxDivI(n^.Greer.Capital, 10), FxMax(FxPct(220), FxMulFrac(deficit, 55, 100)));
      if n^.Policy.CapitalStance = capRetrench then
        ApplyWorksChange(n^.Greer, n^.Id, n^.Policy.WorksFocus,
          -FxMax(FxMulFrac(decay, 75, 100), -WorksChange(n^.Greer, capRetrench, surplus, maint)))
      else
      begin
        n^.Greer.Capital := FxClamp(n^.Greer.Capital - decay, FxI(12), FxI(160));
        SyncWorks(n^.Id, n^.Greer);
      end;
      Inc(n^.Greer.Waste, decay);
      n^.Stability := FxClamp(n^.Stability - FxPct(350), 0, FxI(100));
      n^.Fortifications := FxClamp(n^.Fortifications - FxI(2), FxI(10), FxI(100));
      if isPlayer then
        notes.Add(PS('MAINTENANCE CRISIS: Output (') + FmtFx1(prod) + PS(') < Maint (') + FmtFx1(maint) +
                  PS('); ') + FmtFx1(decay) + PS(' of works decayed.'));
    end
    else
    begin
      n^.Greer.CrisisType := criDepletion;
      if n^.Greer.CollapseStage < 3 then n^.Greer.CollapseStage := 3
      else if (n^.Greer.CrisisStreak >= 3) and (n^.Greer.CollapseStage < 5) then Inc(n^.Greer.CollapseStage);
      stepL := FxMin(FxMulFrac(n^.Greer.Capital, 15, 100), FxMax(FxPct(350), FxMulFrac(deficit, 78, 100)));
      stabH := FxPct(650);
      if n^.Policy.CapitalStance = capRetrench then
      begin
        stabH := FxPct(350);
        ApplyWorksChange(n^.Greer, n^.Id, n^.Policy.WorksFocus,
          -FxMax(FxMulFrac(stepL, 80, 100), -WorksChange(n^.Greer, capRetrench, surplus, maint)));
      end
      else
      begin
        n^.Greer.Capital := FxClamp(n^.Greer.Capital - stepL, FxI(12), FxI(160));
        SyncWorks(n^.Id, n^.Greer);
      end;
      Inc(n^.Greer.Waste, stepL);
      n^.Stability := FxClamp(n^.Stability - stabH, 0, FxI(100));
      n^.Fortifications := FxClamp(n^.Fortifications - FxPct(350), FxI(10), FxI(100));
      n^.Prestige := FxClamp(n^.Prestige - FxPct(250), 0, FxI(100));
      if isPlayer then
        notes.Add(PS('SEVERE DECLINE (Stage ') + FmtInt(n^.Greer.CollapseStage) +
                  PS('): Depleted lands lost ') + FmtFx1(stepL) + PS(' infrastructure!'));
    end;
  end;

  { 3. Grain balance }
  EstimateGrainBalance(n, w, weatherMult, warDisrupt, gb);
  grainNet := gb.Harvest + gb.TradeInflow - gb.TotalNeed;

  { 4. Treasury, taxes, coinage, upkeep (shared base calculation!) }
  CalcBaseCoinAndFixedCosts(n, w, TaxRateOf(n^.Policy.TaxLevel), baseC, fixedC, mntC, campC);
  GetNationTradeFlow(n, w, weatherMult, tf);
  NavalBlockadeSeverity(n, w, blkSev, blkId);
  if (blkSev > 0) and (blkId <> NAT_NONE) and w^.Nations[blkId]^.IsAlive then
  begin
    prizeC := FxRound1(FxMulFrac(tf.LostCoin, 30, 100));
    if prizeC >= FxI(3) then Inc(w^.Nations[blkId]^.Treasury, prizeC);
    if isPlayer and (blkSev >= FxPct(15)) then
      notes.Add(PS('NAVAL BLOCKADE: Warships of ') + NationShort(blkId) +
                PS(' choked sea trade (') + FmtFx0(FxMulI(blkSev, 100)) + PS('% blockade).'));
  end;
  domGrossC := baseC + tf.TotalCoin;

  tribIn := 0; tribOut := 0;
  for i := 0 to NATION_COUNT - 1 do
  begin
    ov := w^.Core.Tributes[i].Overlord;
    if ov = NAT_NONE then Continue;
    if (not w^.Nations[i]^.IsAlive) or (not w^.Nations[ov]^.IsAlive) or w^.AtWar(i, ov) then
    begin w^.Core.Tributes[i].Overlord := NAT_NONE; w^.Core.Tributes[i].Amount := 0; end
    else if ov = n^.Id then
      Inc(tribIn, SettleTribute(w, i, w^.Core.Tributes[i].Amount, w^.Nations[i]^.Treasury))
    else if i = n^.Id then
      Inc(tribOut, SettleTribute(w, i, w^.Core.Tributes[i].Amount, n^.Treasury + domGrossC));
  end;
  grossC := domGrossC + tribIn;

  debaseB := 0; recoinC := 0;
  case n^.Policy.CoinPolicy of
    coinMildDebase: begin
      debaseB := FxMulFrac(FxMax(0, domGrossC), 18, 100);
      n^.CoinPurity := FxClamp(n^.CoinPurity - FxPct(4), FxPct(40), FX_ONE);
      n^.Stability := FxClamp(n^.Stability - FxPct(120), 0, FxI(100));
    end;
    coinHeavyDebase: begin
      debaseB := FxMulFrac(FxMax(0, domGrossC), 36, 100);
      n^.CoinPurity := FxClamp(n^.CoinPurity - FxPct(9), FxPct(40), FX_ONE);
      n^.Stability := FxClamp(n^.Stability - FxPct(350), 0, FxI(100));
    end;
    coinSound:
      if (n^.CoinPurity < FxPct(98)) and (n^.Treasury > FxI(36)) then
      begin
        recoinC := FxI(18);
        n^.CoinPurity := FxClamp(n^.CoinPurity + FxPct(3), FxPct(40), FX_ONE);
      end;
  end;

  armyC := FxMul(FxFrac(n^.StandingTroops, 1000), doc.UpkeepCoinK);
  coinNet := grossC + debaseB - (armyC + fixedC + tribOut + recoinC);
  Inc(n^.Treasury, coinNet);

  { Emergency grain import }
  if (grainNet < 0) and (n^.GrainStores + grainNet < FxI(15)) and
     ((w^.TradeCount(n^.Id) > 0) or n^.IsCoastal) and (n^.Treasury > FxI(15)) then
  begin
    needed := FxMin(FxI(75), -grainNet + FxI(15) - FxMax(0, n^.GrainStores));
    if n^.IsIsland and (blkSev >= FxPct(55)) then needed := FxMin(needed, FxI(25));
    impP := FxMul(FxDiv(FxPct(180), FxMax(FxPct(55), n^.CoinPurity)),
                  FX_ONE + FxMulFrac(blkSev, 110, 100));
    canBuy := FxMin(needed, FxDiv(FxMulFrac(n^.Treasury, 70, 100), impP));
    if canBuy > FxI(2) then
    begin
      cost := FxMul(canBuy, impP);
      Dec(n^.Treasury, cost); Dec(coinNet, cost); Inc(grainNet, canBuy);
      if isPlayer then
        notes.Add(PS('Merchants imported ') + FmtFx0(canBuy) + PS('k grain for ') +
                  FmtFx0(cost) + ' ' + NationCurrency(n^.Id) + PS(' to stave off hunger.'));
    end;
  end;

  preOverNet := grainNet;
  Inc(n^.GrainStores, grainNet);
  n^.LastGrainNet := FxRound1(grainNet);
  capLim := n^.GranaryCapacity;
  if n^.GrainStores > capLim then
  begin
    overf := n^.GrainStores - capLim;
    expShare := FxClamp(FxPct(12) + FxPct(LongInt(w^.TradeCount(n^.Id)) * 18) +
                        FxMulFrac(n^.Greer.Works[wkHarbors], 10, 1000) +
                        FxMulFrac(n^.Greer.Works[wkRoads], 5, 1000), FxPct(12), FxPct(78));
    if (activeWars > 0) and (w^.TradeCount(n^.Id) = 0) then expShare := expShare shr 1;
    exported := FxMul(overf, expShare);
    spoiled := overf - exported;
    satD := GrainMarketDepth(n, w);
    satM := FxMax(FxPct(30), FxDiv(FX_ONE, FX_ONE + FxDiv(n^.GrainSoldThisYear, FxMax(FX_ONE, satD))));
    mSale := FxMul(FxMul(FxMulFrac(exported, 110, 100), n^.Monetization), FxMul(n^.CoinPurity, satM));
    Inc(n^.Treasury, mSale); Inc(coinNet, mSale);
    n^.GrainStores := capLim;
    if isPlayer and (spoiled >= FxI(12)) then
      notes.Add(PS('Granary overflow: ') + FmtFx0(spoiled) + PS('k spoiled (') + FmtFx0(exported) +
                PS('k sold for ') + FmtFx0(mSale) + ' ' + NationCurrency(n^.Id) + ').');
  end;
  n^.GrainSoldThisYear := 0;
  n^.LastCoinNet := FxRound1(coinNet);

  { Famine & insolvency }
  famine := False; famDeathsK := 0;
  if n^.GrainStores < 0 then
  begin
    famine := True;
    shortf := -n^.GrainStores; n^.GrainStores := 0;
    mort := FxMin(FxPct(11), FxPM(25) + FxDiv(shortf, FxMax(FxI(80), n^.TotalPop shr 2)));
    lostS := FxMul(n^.Smallholders, FxMulFrac(mort, 95, 100));
    lostU := FxMul(n^.UrbanFree, FxMulFrac(mort, 115, 100));
    lostSl := FxMul(n^.Slaves, FxMulFrac(mort, 110, 100));
    n^.Smallholders := FxMax(FxI(20), n^.Smallholders - lostS);
    n^.UrbanFree := FxMax(FxI(10), n^.UrbanFree - lostU);
    n^.Slaves := FxMax(0, n^.Slaves - lostSl);
    famDeathsK := lostS + lostU + lostSl;
    ScaleCaptives(n, False, False, FX_ONE - mort);
    SyncCaptiveMaps(w);
    n^.Stability := FxClamp(n^.Stability - (FxI(6) + FxMulI(mort, 65)), 0, FxI(100));
    n^.SlaveUnrest := FxClamp(n^.SlaveUnrest + FxPct(750), 0, FxI(100));
    if isPlayer then
      notes.Add(PS('FAMINE! Granaries emptied; ') + FmtFx1(FxMulI(mort, 100)) + PS('% perished or fled!'));
  end;

  insolv := False;
  if n^.Treasury < 0 then
  begin
    insolv := True; shortBy := -n^.Treasury; n^.Treasury := 0;
    n^.Stability := FxClamp(n^.Stability - FxPct(450), 0, FxI(100));
    n^.ArmyTraining := FxClamp(n^.ArmyTraining - FxI(4), FxI(20), FxI(100));
    if (doc.MercReliance >= FxPct(40)) and (n^.StandingTroops > 0) then
    begin
      deserted := MinL(n^.StandingTroops, MaxL(100, (n^.StandingTroops * 14) div 100));
      n^.StandingTroops := MaxL(0, n^.StandingTroops - deserted);
      RemoveTroopsProp(n, deserted);
      if isPlayer then
        notes.Add(PS('TREASURY EMPTY! Unpaid mercenaries deserted (') + FmtComma(deserted) + PS(' lost)!'));
    end
    else if isPlayer then
      notes.Add(PS('TREASURY DEFICIT (') + FmtFx0(shortBy) + PS(' unpaid): order and readiness slipped.'));
  end;

  if (famine or insolv) and ((n^.FastCavalry > 0) or (n^.Chariots > 0)) then
  begin
    lostCav := MinL(n^.FastCavalry, (n^.FastCavalry * 12) div 100);
    lostCh := Byte(MinI(n^.Chariots, (Integer(n^.Chariots) * 15) div 100));
    Dec(n^.FastCavalry, lostCav); Dec(n^.Chariots, lostCh);
    ReconcileCampaignForces(w);
  end;

  { 5. Demographics & social shifts (rates in Q21.10 / per-mille) }
  fbR := FxPM(31);
  fdR := FxMax(FxPM(14), FxPM(22) - FxBP(LongInt(n^.Tech.Philosophy) * 12));
  if weatherMult >= FxPct(105) then Inc(fbR, FxPM(3));
  if activeWars > 0 then begin Dec(fbR, FxPM(4)); Inc(fdR, FxPM(4)); end;
  if n^.Greer.CollapseStage >= 3 then begin Dec(fbR, FxPM(4)); Inc(fdR, FxPM(4)); end;
  abBoost := 0;
  if not famine then
  begin
    fillR := FxClamp(FxDiv(n^.GrainStores, FxMax(FX_ONE, capLim)), 0, FX_ONE);
    surpR := FxDiv(preOverNet, FxMax(FxI(20), gb.PopNeed));
    if (surpR > FxPct(6)) or (fillR > FxPct(55)) then
    begin
      abBoost := FxClamp(FxMulFrac(FxMax(0, surpR - FxPct(6)), 28, 1000), 0, FxPM(12)) +
                 FxClamp(FxMulFrac(FxMax(0, fillR - FxPct(55)), 15, 1000), 0, FxPM(6));
      Inc(fbR, abBoost);
      fdR := FxMax(FxPM(12), fdR - FxClamp(FxMulFrac(FxMax(0, surpR - FxPct(6)), 5, 1000), 0, FxBP(25)));
    end;
  end;
  popPerP := FxDivI(n^.TotalPop, MaxI(1, n^.Provinces));
  if popPerP > FxI(520) then
    fbR := FxMax(FxPM(16), fbR - FxClamp(FxMulFrac(popPerP - FxI(520), 38, 1000000), 0, FxPM(18)));
  if famine then fbR := fbR shr 1;
  if n^.Policy.LandPolicy = landFavorSmall then sbBon := FxBP(25) else sbBon := 0;
  slbR := FxPM(20) + (abBoost shr 2);
  if famine then slbR := FxMulFrac(slbR, 45, 100);
  sldR := FxPM(19);
  if n^.Policy.SlaveryPolicy = slvExpand then Inc(sldR, FxPM(4));
  cov := AqueductCoverage(n);
  uDAdj := FxBP(25) - FxMulFrac(FxMin(FxPct(110), cov), 38, 10000);
  bS := FxMul(n^.Smallholders, fbR + sbBon); dS := FxMul(n^.Smallholders, fdR);
  bU := FxMul(n^.UrbanFree, fbR + FxBP(15)); dU := FxMul(n^.UrbanFree, FxMax(FxPM(10), fdR + uDAdj));
  bSl := FxMul(n^.Slaves, slbR);             dSl := FxMul(n^.Slaves, sldR);

  if not famine then
  begin
    n^.Smallholders := FxMax(FxI(40), n^.Smallholders + bS - dS);
    n^.UrbanFree := FxMax(FxI(20), n^.UrbanFree + bU - dU);
    n^.Slaves := FxMax(0, n^.Slaves + bSl - dSl);
    rDens := FxDivI(n^.Smallholders + n^.Slaves, MaxI(1, n^.Provinces));
    migR := 0;
    if abBoost >= FxPM(5) then Inc(migR, FxMulFrac(abBoost, 65, 100));
    if rDens > FxI(240) then Inc(migR, FxMin(FxPM(14), FxMulFrac(rDens - FxI(240), 12, 100000)));
    if n^.Policy.LandPolicy = landUrbanCrafts then Inc(migR, FxPM(22));
    if (migR > 0) and (n^.Smallholders > FxI(120)) then
    begin
      mig := FxMin(n^.Smallholders - FxI(120), FxMul(n^.Smallholders, FxMul(migR, FxClamp(cov, FxPct(15), FxPct(115)))));
      Dec(n^.Smallholders, mig); Inc(n^.UrbanFree, mig);
    end;
    n^.LastBirthsK := FxRound1(bS + bU + bSl);
    n^.LastDeathsK := FxRound1(dS + dU + dSl);
  end
  else begin n^.LastBirthsK := 0; n^.LastDeathsK := FxRound1(famDeathsK); end;

  { Estates, taxes, slavery }
  estShift := 0;
  if n^.Policy.LandPolicy = landFavorEstates then Inc(estShift, FxPM(18))
  else if n^.Policy.LandPolicy = landFavorSmall then
  begin Dec(estShift, FxPM(16)); n^.Stability := FxClamp(n^.Stability + FxPct(60), 0, FxI(100)); end;
  if n^.SlaveRatio > FxPct(35) then Inc(estShift, FxPM(12));
  latF := 0;
  if n^.Policy.LandPolicy = landFavorEstates then Inc(latF, FxPM(12));
  if n^.SlaveRatio > FxPct(35) then Inc(latF, FxPM(8));
  if latF > 0 then
  begin
    disp := FxMin(FxMul(n^.Smallholders, latF), FxMax(0, n^.Smallholders - FxI(80)));
    Dec(n^.Smallholders, disp); Inc(n^.UrbanFree, FxMulFrac(disp, 92, 100));
  end;
  if n^.Policy.TaxLevel in [taxHeavy, taxPunitive] then
  begin
    if n^.Policy.TaxLevel = taxHeavy then
    begin Inc(estShift, FxPM(12)); dispF := FxPM(18); stabDrop := FxPct(180); end
    else
    begin Inc(estShift, FxPM(24)); dispF := FxPM(32); stabDrop := FxPct(450); end;
    disp := FxMin(FxMul(n^.Smallholders, dispF), FxMax(0, n^.Smallholders - FxI(80)));
    Dec(n^.Smallholders, disp); Inc(n^.UrbanFree, FxMulFrac(disp, 85, 100));
    n^.Stability := FxClamp(n^.Stability - stabDrop, 0, FxI(100));
  end
  else if n^.Policy.TaxLevel = taxLow then
    n^.Stability := FxClamp(n^.Stability + FxPct(150), 0, FxI(100));
  n^.EstateShare := FxClamp(n^.EstateShare + estShift, FxPct(8), FxPct(78));

  ForeignSlaveCounts(n, fSlK, elSlK, restSlK);
  restW := ForeignSlaveRestiveWeight(n);
  if restW > FxPct(5) then restP := FxMin(FxI(36), FxMulI(restW, 110)) else restP := 0;
  case n^.Policy.SlaveryPolicy of
    slvExpand: begin
      n^.Slaves := FxMulFrac(n^.Slaves, 1028, 1000);
      n^.SlaveUnrest := FxClamp(n^.SlaveUnrest + FxPct(240) + FxMulFrac(restP, 22, 100), 0, FxI(100));
    end;
    slvCurb: begin
      domSl := FxMax(0, n^.Slaves - fSlK);
      if domSl > FxI(20) then
      begin
        freedD := FxMin(domSl - FxI(20), FxMulFrac(domSl, 45, 1000));
        n^.Slaves := FxMax(0, n^.Slaves - freedD);
        Inc(n^.UrbanFree, FxMulFrac(freedD, 55, 100));
        Inc(n^.Smallholders, FxMulFrac(freedD, 45, 100));
      end;
      ManumitForeignSlaves(w, n^.Id, FxPct(30), freedF, leftF);
      n^.SlaveUnrest := FxClamp(n^.SlaveUnrest - FxI(3) + FxMulFrac(restP, 16, 100), 0, FxI(100));
      if n^.EstateShare > FxPct(45) then n^.Stability := FxClamp(n^.Stability - FxPct(120), 0, FxI(100));
    end;
    slvStatusQuo: begin
      if deployed > (n^.StandingTroops * 6) div 10 then Inc(restP, FxI(8));
      n^.SlaveUnrest := FxClamp(n^.SlaveUnrest +
        FxMulFrac(FxMulI(n^.SlaveRatio, 58) + restP - n^.SlaveUnrest, 16, 100), 0, FxI(100));
    end;
  end;

  if (n^.SlaveUnrest >= FxI(72)) and (rng.Fx01 < FxMulFrac(n^.SlaveUnrest - FxI(65), 12, 1000)) then
  begin
    n^.Stability := FxClamp(n^.Stability - FxI(11), 0, FxI(100));
    n^.SlaveUnrest := FxClamp(n^.SlaveUnrest - FxI(22), FxI(10), FxI(100));
    n^.Slaves := FxMulFrac(n^.Slaves, 90, 100);
    if isPlayer then
      notes.Add(PS('SERVILE REVOLT! Bondmen rose across the estates (-11 Stability).'));
  end;

  for ci := 0 to n^.CaptiveCount - 1 do
  begin
    if n^.Captives[ci].YearsHeld < 250 then Inc(n^.Captives[ci].YearsHeld);
    if (n^.Captives[ci].Status = csEnslaved) and (n^.Captives[ci].RestiveYears > 0) then
      Dec(n^.Captives[ci].RestiveYears);
  end;
  SyncCaptiveMaps(w);

  targetMon := FxClamp(FxPct(15) + FxMulFrac(FxDiv(n^.UrbanFree, FxMax(FX_ONE, n^.TotalPop)), 65, 100) +
                       FxPct(LongInt(n^.Tech.Civic) * 5 + LongInt(w^.TradeCount(n^.Id)) * 4) +
                       FxMin(FxPct(9), FxMulFrac(n^.Greer.Works[wkRoads], 3, 1000)), FxPct(12), FxPct(82));
  n^.Monetization := FxClamp(n^.Monetization + FxMulFrac(targetMon - n^.Monetization, 8, 100), FxPct(10), FxPct(85));
  if n^.AssimUnrest > 0 then
  begin
    n^.Stability := FxClamp(n^.Stability - FxMulFrac(n^.AssimUnrest, 12, 100), 0, FxI(100));
    n^.AssimUnrest := FxMax(0, n^.AssimUnrest - FxPct(120));
  end;
  if n^.PlagueCooldown > 0 then Dec(n^.PlagueCooldown);

  AdvanceTechAndCohorts(n, w, rng, isPlayer, notes);
end;

end.
