{$I KDefs.inc}
unit KAI;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs, KModels, KRelig, KEcon, KWorks, KMil1, KMil3, KPol;

procedure RunAIDomesticPolicy(n: PNation; w: PWorld; var rng: TRNG; var notes: TNoteList);
procedure RunAIDiplomacyAndCamps(w: PWorld; var rng: TRNG;
                                 transitPrompt: TTransitPromptFn;
                                 envoyPrompt: TEnvoyPromptFn; var notes: TNoteList);
function ShouldAIRaiseMilitia(w: PWorld; dfn: PNation; c: PCampaign; const ev: TBattleEvent): TTroops;

implementation

procedure RunAIDomesticPolicy(n: PNation; w: PWorld; var rng: TRNG; var notes: TNoteList);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  sust, wantT, addT, dropT: TTroops;
  msg: string;
begin
  if (n = nil) or (not n^.IsAlive) or (n^.Id = w^.Core.PlayerId) then Exit;

  { Public works stance based on Greer margin (reuses cached w^.AnnualTrade!) }
  EstimateGreerBreakdown(n, w, FX_ONE, -FX_ONE, bd);
  if bd.Surplus < 0 then
    n^.Policy.CapitalStance := capRetrench
  else if bd.Surplus < FxMulFrac(bd.Maintenance, 6, 100) then
    n^.Policy.CapitalStance := capMaintain
  else if (bd.Surplus > FxMulFrac(bd.Maintenance, 14, 100)) and (n^.Greer.Capital < FxI(110)) then
    n^.Policy.CapitalStance := capExpand
  else
    n^.Policy.CapitalStance := capMaintain;

  { Taxes & stability }
  if (n^.Treasury < FxI(45)) and (n^.Stability > FxI(55)) then
    n^.Policy.TaxLevel := taxHeavy
  else if (n^.Stability < FxI(48)) and (n^.Treasury > FxI(110)) then
    n^.Policy.TaxLevel := taxLow
  else
    n^.Policy.TaxLevel := taxModerate;

  { Soil & land }
  if n^.Greer.SoilFertility < FxI(52) then n^.Policy.LandPolicy := landFallow
  else if n^.Smallholders < FxMulFrac(n^.TotalPop, 30, 100) then n^.Policy.LandPolicy := landFavorSmall
  else n^.Policy.LandPolicy := landBalanced;

  { Tech patronage }
  if n^.Treasury > FxI(240) then n^.Policy.TechPatronage := patGenerous
  else if n^.Treasury > FxI(95) then n^.Policy.TechPatronage := patModest
  else n^.Policy.TechPatronage := patNone;

  { Emergency grain purchase or granary }
  EstimateGrainBalance(n, w, FX_ONE, -FX_ONE, gb);
  if (n^.GrainStores < FxI(40)) and (gb.Net < 0) and (n^.Treasury > FxI(80)) then
    BuyGrain(n, w, FxI(25), msg)
  else if (n^.GrainStores > FxMulFrac(n^.GranaryCapacity, 88, 100)) and
          (n^.Treasury > FxI(140)) and (n^.Granaries < 6) then
    BuildGranaries(n, w, msg);

  { Army sizing within sustainable limit }
  sust := SustainableTroops(n, w);
  wantT := FxRound(FxMul(FxI(sust), FxPct(55) + FxMulI(FxPM(35), n^.Warlikeness)));
  if w^.AnyWar(n^.Id) then wantT := MinL(sust, FxMulFrac(wantT, 125, 100));
  if (n^.StandingTroops < wantT - 600) and (n^.Treasury > FxI(95)) and (n^.GrainStores > FxI(45)) then
  begin
    addT := MinL(1500, wantT - n^.StandingTroops);
    RecruitTroops(n, addT, msg);
  end
  else if (n^.StandingTroops > sust + 1200) and (not w^.AnyWar(n^.Id)) then
  begin
    dropT := MinL(1000, HomeTroops(w, n^.Id) div 3);
    if dropT >= 400 then DisbandTroops(n, w, dropT, msg);
  end;

  { Fleet & drill }
  if n^.IsCoastal and (n^.Fleet < 25) and (n^.Treasury > FxI(160)) and (rng.Fx01 < FxPct(25)) then
    BuildWarships(n, 4, w, msg);
  RunAIDrill(n, w);
  RunAIReligionPolicy(n, w, rng);
end;

procedure LaunchAICampaign(w: PWorld; atk, dfn: PNation; obj: TObjective;
                           var rng: TRNG; transitPrompt: TTransitPromptFn; var notes: TNoteList);
var
  availT, commit, cavC: TTroops;
  availF, fleetC: TFleetCount;
  chC: Byte;
  route: TRouteInfo;
  isFr, okTrans, wasWar: Boolean;
  transit: TNationId;
  c: PCampaign;
  tMsg: string;
begin
  availT := HomeTroops(w, atk^.Id);
  if availT < 1600 then Exit;
  commit := FxRound(FxMul(FxI(availT), rng.UniformFx(FxPct(50), FxPct(72))));
  if not ReadyToAttack(w, atk, dfn, commit) then Exit;

  CampaignRoute(w, atk^.Id, dfn^.Id, obj, NAT_NONE, route, isFr);
  availF := HomeFleet(w, atk^.Id);
  fleetC := 0;
  if GoesBySea(route, obj) then
  begin
    if availF < 16 then Exit;
    LoadShips(commit, availF, commit, fleetC);
    if commit < AiMinSeaForce then Exit;
  end;

  transit := NAT_NONE;
  if route.TransitCount > 0 then
  begin
    transit := route.Transit[0];
    if transit = w^.Core.PlayerId then
    begin
      if @transitPrompt <> nil then
        okTrans := transitPrompt(atk^.Id, dfn^.Id, commit, False)
      else
        okTrans := False;
      if okTrans then
      begin
        w^.AdjRelation(atk^.Id, w^.Core.PlayerId, 8);
        w^.AdjRelation(dfn^.Id, w^.Core.PlayerId, -12);
      end
      else
      begin
        w^.AdjRelation(atk^.Id, w^.Core.PlayerId, -10);
        Exit;
      end;
    end
    else
    begin
      if not EvaluateTransitPermission(w, atk^.Id, dfn^.Id, transit, tMsg) then Exit;
    end;
  end;

  EnsureWarState(w, atk^.Id, dfn^.Id, wasWar, notes);
  c := w^.AllocCampaign;
  if c = nil then Exit;
  AttachMountedToCampaign(w, atk, obj, commit, availT, cavC, chC);
  c^.Attacker := atk^.Id; c^.Defender := dfn^.Id;
  c^.Objective := obj; c^.Troops := commit;
  c^.Cavalry := cavC; c^.Chariots := chC; c^.Fleet := fleetC;
  c^.DistanceYears := route.Distance; c^.Terrain := route.Terrain;
  if obj = objBesiegeCapital then c^.Terrain := terSiege;
  c^.GeneralName := atk^.General.Off.Name;
  if isFr then Include(c^.Flags, cfFrontier);
  if not wasWar then Include(c^.Flags, cfSurprise);
  if route.Distance >= 2 then c^.MarchYearsLeft := 1 else c^.MarchYearsLeft := 0;
  notes.Add(NationShort(atk^.Id) + PS(' launched a ') + ObjectiveName(obj) +
            PS(' campaign against ') + NationShort(dfn^.Id) + ' (' + FmtComma(commit) + PS(' troops).'));
end;

procedure RunAIDiplomacyAndCamps(w: PWorld; var rng: TRNG;
                                 transitPrompt: TTransitPromptFn;
                                 envoyPrompt: TEnvoyPromptFn; var notes: TNoteList);
var
  i, j, k, existing: Integer;
  drive: TFixed;
  zealous: Boolean;
  n, foe, bestTgt: PNation;
  bestScore, sc: LongInt;
  obj: TObjective;
begin
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if (n = nil) or (not n^.IsAlive) or (n^.Id = w^.Core.PlayerId) then Continue;

    RunAIEnvoys(w, n, rng, envoyPrompt, notes);

    { AI-to-AI trade pacts & peace }
    for j := i + 1 to NATION_COUNT - 1 do
    begin
      foe := w^.Nations[j];
      if (foe = nil) or (not foe^.IsAlive) or (foe^.Id = w^.Core.PlayerId) then Continue;
      if (not w^.AtWar(n^.Id, foe^.Id)) and (not w^.HasTrade(n^.Id, foe^.Id)) and
         (w^.Core.Relations[n^.Id, foe^.Id] >= 12) and (rng.Fx01 < FxPct(14)) then
        w^.SetTrade(n^.Id, foe^.Id, True);
      if w^.AtWar(n^.Id, foe^.Id) and (n^.FailedAttacks[foe^.Id] >= 2) and
         (rng.Fx01 < FxPct(25)) then
        notes.Add(ConcludePeace(w, n, foe));
    end;

    { Count existing offensive campaigns by this AI }
    existing := 0;
    for j := 0 to Integer(w^.CampCount) - 1 do
      if (w^.Campaigns[j] <> nil) and (w^.Campaigns[j]^.Attacker = n^.Id) then Inc(existing);
    if existing >= 1 then Continue;
    if (n^.Stability < FxI(45)) or (n^.GrainStores < FxI(30)) then Continue;

    { If already at war, press a campaign }
    bestTgt := nil;
    bestScore := -9999;
    for j := 0 to NATION_COUNT - 1 do
    begin
      if (j = i) or (not w^.Nations[j]^.IsAlive) then Continue;
      foe := w^.Nations[j];
      if w^.AtWar(n^.Id, foe^.Id) then
      begin
        sc := 50 + (n^.StandingTroops - foe^.StandingTroops) div 200;
        if IsDirectNeighbor(n^.Id, foe^.Id) then Inc(sc, 20);
        if sc > bestScore then begin bestScore := sc; bestTgt := foe; end;
      end;
    end;
    if bestTgt <> nil then
    begin
      if bestTgt^.Provinces <= 1 then obj := objBesiegeCapital
      else if rng.Fx01 < FxPct(60) then obj := objConquerBorder
      else if n^.IsCoastal and bestTgt^.IsCoastal and (HomeFleet(w, n^.Id) >= 20) and
              (rng.Fx01 < FxPct(45)) then obj := objNavalRaid
      else obj := objRaid;
      LaunchAICampaign(w, n, bestTgt, obj, rng, transitPrompt, notes);
      Continue;
    end;

    { Otherwise consider a war of choice, as the Go game does: hostility, strength, the
      victim's allies, and its weakness are weighed together. }
    if (w^.Core.Year < 3) or (n^.StandingTroops < 4000) or (n^.Stability <= FxI(46)) or
       (n^.GrainStores <= FxI(35)) then Continue;
    zealous := (rfUrgesConquest in RelSpecs[n^.Religion.StateRel].Flags) and
               (n^.Religion.Influence >= FxI(55));
    drive := FxMulI(FxPM(18), n^.Warlikeness);
    if (n^.Greer.CollapseStage in [1, 2]) and (n^.Warlikeness >= 6) then Inc(drive, FxPct(6));
    if zealous then Inc(drive, FxPct(4));
    if rng.Fx01 < drive then
    begin
      for j := 0 to NATION_COUNT - 1 do
      begin
        if (j = i) or (not w^.Nations[j]^.IsAlive) then Continue;
        foe := w^.Nations[j];
        if (not IsDirectNeighbor(n^.Id, foe^.Id)) or (w^.TruceYears(n^.Id, foe^.Id) > 0) or
           w^.IsAllied(n^.Id, foe^.Id) then Continue;
        sc := -LongInt(w^.Core.Relations[n^.Id, foe^.Id]) +
              (n^.StandingTroops - foe^.StandingTroops) div 300;
        for k := 0 to NATION_COUNT - 1 do
          if (k <> i) and w^.IsAllied(foe^.Id, TNationId(k)) and w^.Nations[k]^.IsAlive then
            Dec(sc, w^.Nations[k]^.StandingTroops div 450);
        if foe^.Greer.CollapseStage >= 2 then Inc(sc, 18);
        if zealous and (not RelShareParent(n^.Religion.StateRel, foe^.Religion.StateRel)) then
          Inc(sc, 14);
        if sc > bestScore then begin bestScore := sc; bestTgt := foe; end;
      end;
      if (bestTgt <> nil) and (bestScore > 6) then
      begin
        if rng.Fx01 < FxPct(60) then obj := objConquerBorder else obj := objRaid;
        LaunchAICampaign(w, n, bestTgt, obj, rng, transitPrompt, notes);
      end;
    end;
  end;
end;

function ShouldAIRaiseMilitia(w: PWorld; dfn: PNation; c: PCampaign; const ev: TBattleEvent): TTroops;
var
  cap: TMilitiaCap;
  gap, want: TTroops;
begin
  ShouldAIRaiseMilitia := 0;
  if (dfn = nil) or (not dfn^.IsAlive) or (nfMilitiaRaised in dfn^.Flags) or
     (not IsMilitiaEligibleObj(c^.Objective)) then Exit;
  EstimateMilitiaCap(dfn, c^.Objective, cap);
  if cap.MaxTroops < 400 then Exit;
  if ((c^.Objective in [objBesiegeCapital, objSubjugate]) and
      (ev.AtkTroops >= FxMulFrac(MaxL(1, ev.DfnTroops), 70, 100))) or
     ((c^.Objective = objConquerBorder) and
      (ev.AtkTroops >= FxMulFrac(MaxL(1, ev.DfnTroops), 95, 100))) then
  begin
    gap := MaxL(600, FxMulFrac(ev.AtkTroops, 135, 100) - ev.DfnTroops);
    want := MinL(cap.MaxTroops, MaxL(400, gap));
    if want >= 400 then ShouldAIRaiseMilitia := want;
  end;
end;

end.
