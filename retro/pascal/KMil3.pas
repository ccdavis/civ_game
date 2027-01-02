{$I KDefs.inc}
unit KMil3;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs, KModels, KRelig, KEcon, KMil1, KMil2;

type
  TCampBattlePair = record
    CampId: Word;
    CounterId: Word;
    Ev: TBattleEvent;
  end;

procedure ActionRNG(w: PWorld; salt: LongInt; var rng: TRNG);
procedure CallDefensiveAllies(w: PWorld; atk, dfn: TNationId; var notes: TNoteList);
procedure DeputySpring(w: PWorld; var notes: TNoteList);
function EvaluateTransitPermission(w: PWorld; atk, tgt, transit: TNationId; var msg: string): Boolean;
{ Finds the road to tgt and who must let us pass (NAT_NONE if nobody). False if they refuse. }
function PickTransit(w: PWorld; tgt: TNationId; obj: TObjective;
                     var transit: TNationId; var why: string): Boolean;
function TruceMsg(w: PWorld; tgt: TNationId): string;
procedure CampaignCounsel(w: PWorld; tgt: TNationId; obj: TObjective;
                          transitId: TNationId; troops: TTroops; fleet: TFleetCount;
                          rulerLeads: Boolean; var res: TCounsel);
procedure EnsureWarState(w: PWorld; atk, dfn: TNationId; var wasAtWar: Boolean; var notes: TNoteList);
function LaunchPlayerCampaign(w: PWorld; tgt: TNationId; obj: TObjective;
                              troops: TTroops; fleet: TFleetCount; rulerGoes: Boolean;
                              transitId: TNationId; forcePass: Boolean; var msg: string): Boolean;
procedure ConquerRealm(w: PWorld; atk, dfn: PNation; var notes: TNoteList);
procedure ApplyBattleAndCampOutcome(w: PWorld; c: PCampaign; const res: TBattleResult;
                                    var rng: TRNG; var notes: TNoteList);
procedure ApplyMeetingOutcome(w: PWorld; cA, cB: PCampaign; const res: TBattleResult;
                              var rng: TRNG; var notes: TNoteList);
function BuildBattleEvents(w: PWorld; var rng: TRNG;
                           var pairs: array of TCampBattlePair; maxPairs: Integer): Integer;
procedure RefreshBattleEventForces(w: PWorld; c, counter: PCampaign; var ev: TBattleEvent);
function IsMilitiaEligibleObj(obj: TObjective): Boolean;

implementation

procedure ActionRNG(w: PWorld; salt: LongInt; var rng: TRNG);
var
  p: PNation;
  s: LongInt;
begin
  s := w^.Core.RNGSeed xor (LongInt(w^.Core.Year) * 7919) xor (salt * 104729);
  p := w^.Nations[w^.Core.PlayerId];
  if p <> nil then
    s := s xor FxRound(p^.Treasury) xor p^.StandingTroops;
  rng.Seed(s);
end;

procedure CallDefensiveAllies(w: PWorld; atk, dfn: TNationId; var notes: TNoteList);
var
  i: TNationIdx;
  ally: PNation;
begin
  for i := 0 to NATION_COUNT - 1 do
  begin
    if (i = atk) or (i = dfn) then Continue;
    ally := w^.Nations[i];
    if (ally = nil) or (not ally^.IsAlive) then Continue;
    if not (i in w^.Core.Alliances[dfn]) then Continue;
    if i in w^.Core.Wars[atk] then Continue;
    if w^.AllyStrain(dfn, i) > 0 then
    begin
      w^.SetAlliance(dfn, i, False);
      notes.Add(NationShort(i) + PS(' broke its strained alliance with ') + NationShort(dfn) + '.');
      Continue;
    end;
    w^.SetWar(i, atk, True);
    w^.SetTrade(i, atk, False);
    w^.SetAlliance(i, atk, False);
    w^.AdjRelation(i, atk, -40);
    notes.Add(PS('ALLIANCE HONORED: ') + NationShort(i) + PS(' joined the war to defend ') +
              NationShort(dfn) + PS(' against ') + NationShort(atk) + '!');
  end;
end;

procedure DeputySpring(w: PWorld; var notes: TNoteList);
var
  p: PNation;
  rng: TRNG;
  gb: TGrainBalance;
  cost, buyAmt, gp: TFixed;

  procedure AddDep(const s: string);
  begin
    notes.Add(s);
    w^.DeputyLetter.Add(s);
  end;

begin
  p := w^.Nations[w^.Core.PlayerId];
  if (p = nil) or p^.RulerInCap then Exit;
  if w^.Core.DeputyYear = w^.Core.Year then Exit;
  w^.Core.DeputyYear := w^.Core.Year;
  w^.DeputyLetter.Clear;
  ActionRNG(w, 17, rng);

  AddDep(PS('DISPATCH FROM ') + UpperStr(p^.DeputyTitled) + PS(' IN ') +
         UpperStr(NationCapital(p^.Id)) + ':');
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  if (p^.GrainStores < FxI(40)) and (gb.Net < 0) and (p^.Treasury > FxI(60)) then
  begin
    gp := GrainPrice(p, w);
    buyAmt := FxMin(FxI(30), FxDiv(p^.Treasury, FxMax(FxPct(150), gp)) shr 1);
    cost := FxRound1(FxMul(buyAmt, gp));
    Dec(p^.Treasury, cost);
    Inc(p^.GrainStores, buyAmt);
    AddDep(PS('  Bought ') + FmtFx0(buyAmt) + PS('k emergency grain for ') +
           FmtFx0(cost) + ' ' + NationCurrency(p^.Id) + '.');
  end;
  if (p^.Stability < FxI(52)) and (p^.Treasury > FxI(60)) then
  begin
    Dec(p^.Treasury, FxI(30));
    p^.Stability := FxClamp(p^.Stability + FxI(5), 0, FxI(100));
    AddDep(PS('  Held civic games in your absence (-30 coin, +5 Stability).'));
  end
  else
    AddDep(PS('  Kept the magistracies, granaries, and home garrisons in order.'));
end;

function EvaluateTransitPermission(w: PWorld; atk, tgt, transit: TNationId; var msg: string): Boolean;
var
  relAtk, relTgt: Integer;
begin
  if (transit = NAT_NONE) or (not w^.Nations[transit]^.IsAlive) then
  begin
    msg := PS('Transit realm is not available.');
    EvaluateTransitPermission := False; Exit;
  end;
  if w^.AtWar(atk, transit) then
  begin
    msg := NationShort(transit) + PS(' is at war with you and bars passage.');
    EvaluateTransitPermission := False; Exit;
  end;
  if w^.IsAllied(transit, tgt) then
  begin
    msg := NationShort(transit) + PS(' is allied to ') + NationShort(tgt) +
           PS(' and refuses passage.');
    EvaluateTransitPermission := False; Exit;
  end;
  relAtk := w^.Core.Relations[transit, atk];
  relTgt := w^.Core.Relations[transit, tgt];
  if (relAtk >= 10) or w^.IsAllied(transit, atk) or w^.AtWar(transit, tgt) or
     (relAtk > relTgt + 15) then
  begin
    msg := NationShort(transit) + PS(' granted military passage across its territory.');
    EvaluateTransitPermission := True;
  end
  else
  begin
    msg := NationShort(transit) + PS(' denied passage across its borders.');
    EvaluateTransitPermission := False;
  end;
end;

function PickTransit(w: PWorld; tgt: TNationId; obj: TObjective;
                     var transit: TNationId; var why: string): Boolean;
var
  route: TRouteInfo;
  routes: array[0..7] of TRouteInfo;
  isFr: Boolean;
  n, i: Integer;
  me: TNationId;
  s: string;
begin
  PickTransit := True;
  transit := NAT_NONE;
  why := '';
  me := w^.Core.PlayerId;
  CampaignRoute(w, me, tgt, obj, NAT_NONE, route, isFr);
  if route.TransitCount = 0 then Exit;
  n := FindTransitRoutes(me, tgt, True, routes, 8);
  for i := 0 to n - 1 do
    if (routes[i].TransitCount > 0) and
       EvaluateTransitPermission(w, me, tgt, routes[i].Transit[0], s) then
    begin
      transit := routes[i].Transit[0];
      why := s;
      Exit;
    end;
  transit := route.Transit[0];
  PickTransit := EvaluateTransitPermission(w, me, tgt, transit, why);
end;

function TruceMsg(w: PWorld; tgt: TNationId): string;
begin
  TruceMsg := PS('Our sworn truce with ') + NationShort(tgt) + PS(' holds for ') +
              Pluralize(w^.TruceYears(w^.Core.PlayerId, tgt), 'more year.', 'more years.');
end;

procedure CampaignCounsel(w: PWorld; tgt: TNationId; obj: TObjective;
                          transitId: TNationId; troops: TTroops; fleet: TFleetCount;
                          rulerLeads: Boolean; var res: TCounsel);
var
  p, t: PNation;
  route: TRouteInfo;
  isFr: Boolean;
  garr, mil: TTroops;
  cap: TMilitiaCap;
  ratio: TFixed;
  s: string;

  procedure Say(level: Byte; const line: string);
  begin
    if level > res.Level then res.Level := level;
    if Length(res.Text) + Length(line) < 150 then
    begin
      if Length(res.Text) > 0 then res.Text := res.Text + ' ';
      res.Text := res.Text + line;
    end;
  end;

begin
  p := w^.Nations[w^.Core.PlayerId];
  t := w^.Nations[tgt];
  res.Level := 0;
  res.Text := '';
  CampaignRoute(w, p^.Id, tgt, obj, transitId, route, isFr);

  if GoesBySea(route, obj) and (fleet < ShipsNeeded(troops)) then
    Say(2, PS('This army needs ') + FmtInt(ShipsNeeded(troops)) + PS(' ships to cross.'));
  if transitId <> NAT_NONE then
  begin
    if EvaluateTransitPermission(w, p^.Id, tgt, transitId, s) then
      Say(0, NationShort(transitId) + PS(' will let us pass.'))
    else
      Say(2, NationShort(transitId) + PS(' will refuse us passage.'));
  end;

  { Count the militia they will call out to defend their own land }
  garr := HomeTroops(w, tgt);
  mil := 0;
  if IsMilitiaEligibleObj(obj) then
  begin
    EstimateMilitiaCap(t, obj, cap);
    if cap.MaxTroops >= 400 then mil := cap.MaxTroops;
  end;
  if garr + mil <= 0 then ratio := FxI(3) else ratio := FxFrac(troops, garr + mil);
  s := FmtComma(garr) + PS(' soldiers');
  if mil > 0 then s := s + PS(' and up to ') + FmtComma(mil) + PS(' militia');
  if ratio < FxPct(60) then Say(2, PS('They could meet us with ') + s + PS(': far too many.'))
  else if ratio < FX_ONE then Say(1, PS('They could meet us with ') + s + PS(', and outnumber us.'))
  else Say(0, PS('We should outnumber their ') + s + '.');

  if route.Distance >= 2 then Say(0, PS('The march takes a year each way.'));
  if (obj = objBesiegeCapital) and (t^.Fortifications >= FxI(70)) then
    Say(1, PS('Their walls are strong.'));
  if not w^.AtWar(p^.Id, tgt) then
  begin
    if w^.IsAllied(p^.Id, tgt) then Say(2, PS('They are our sworn allies!'))
    else Say(0, PS('This means open war.'));
  end;
  case res.Level of
    0: res.Verdict := 'Favorable';
    1: res.Verdict := 'Caution';
  else res.Verdict := 'Danger';
  end;
end;

procedure EnsureWarState(w: PWorld; atk, dfn: TNationId; var wasAtWar: Boolean; var notes: TNoteList);
var
  n: PNation;
begin
  wasAtWar := w^.AtWar(atk, dfn);
  if wasAtWar then Exit;
  if w^.IsAllied(atk, dfn) then
  begin
    n := w^.Nations[atk];
    n^.Prestige := FxClamp(n^.Prestige - FxI(10), 0, FxI(100));
  end;
  w^.SetWar(atk, dfn, True);
  w^.SetTrade(atk, dfn, False);
  w^.SetAlliance(atk, dfn, False);
  w^.SetTruce(atk, dfn, 0);
  w^.SetRelation(atk, dfn, MinI(-40, Integer(w^.Core.Relations[atk, dfn]) - 60));
  notes.Add(PS('WAR DECLARED! ') + NationShort(atk) + PS(' marched against ') +
            NationShort(dfn) + '!');
  w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': War broke out between ' +
                  NationShort(atk) + ' and ' + NationShort(dfn) + '.');
  CallDefensiveAllies(w, atk, dfn, notes);
end;

function LaunchPlayerCampaign(w: PWorld; tgt: TNationId; obj: TObjective;
                              troops: TTroops; fleet: TFleetCount; rulerGoes: Boolean;
                              transitId: TNationId; forcePass: Boolean; var msg: string): Boolean;
var
  p, dfn: PNation;
  availT, cavC: TTroops;
  availF, needShips: TFleetCount;
  chC: Byte;
  route: TRouteInfo;
  isFr, wasAtWar, perm: Boolean;
  c: PCampaign;
  notes: TNoteList;
  tMsg: string;
begin
  p := w^.Nations[w^.Core.PlayerId];
  dfn := w^.Nations[tgt];
  if (dfn = nil) or (not dfn^.IsAlive) or (tgt = p^.Id) then
  begin
    msg := PS('Invalid target realm.');
    LaunchPlayerCampaign := False; Exit;
  end;
  if (obj = objNavalRaid) and ((not p^.IsCoastal) or (not dfn^.IsCoastal)) then
  begin
    msg := PS('Coastal raids require both realms to have harbors on the sea.');
    LaunchPlayerCampaign := False; Exit;
  end;
  if (not w^.AtWar(p^.Id, tgt)) and (w^.TruceYears(p^.Id, tgt) > 0) then
  begin
    msg := TruceMsg(w, tgt);
    LaunchPlayerCampaign := False; Exit;
  end;
  if w^.CampCount >= MAX_CAMPAIGNS then
  begin
    msg := PS('Too many active campaigns in the world.');
    LaunchPlayerCampaign := False; Exit;
  end;
  availT := HomeTroops(w, p^.Id);
  availF := HomeFleet(w, p^.Id);
  if (troops < 300) or (troops > availT) then
  begin
    msg := PS('Commit between 300 and ') + FmtComma(availT) + PS(' available home troops.');
    LaunchPlayerCampaign := False; Exit;
  end;
  if fleet > availF then
  begin
    msg := PS('Available home fleet is ') + FmtInt(availF) + PS(' warships.');
    LaunchPlayerCampaign := False; Exit;
  end;

  CampaignRoute(w, p^.Id, tgt, obj, transitId, route, isFr);
  if GoesBySea(route, obj) then
  begin
    needShips := ShipsNeeded(troops);
    if fleet < needShips then
    begin
      msg := PS('Sea expedition requires at least ') + FmtInt(needShips) +
             PS(' warships to carry ') + FmtComma(troops) + PS(' troops.');
      LaunchPlayerCampaign := False; Exit;
    end;
  end;

  if (route.TransitCount > 0) and (transitId = NAT_NONE) then
    transitId := route.Transit[0];
  notes.Init;
  if transitId <> NAT_NONE then
  begin
    perm := EvaluateTransitPermission(w, p^.Id, tgt, transitId, tMsg);
    if not perm then
    begin
      if not forcePass then
      begin
        msg := tMsg;
        notes.Clear;
        LaunchPlayerCampaign := False; Exit;
      end;
      if (not w^.AtWar(p^.Id, transitId)) and (w^.TruceYears(p^.Id, transitId) > 0) then
      begin
        msg := TruceMsg(w, transitId);
        notes.Clear;
        LaunchPlayerCampaign := False; Exit;
      end;
      EnsureWarState(w, p^.Id, transitId, wasAtWar, notes);
      w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(p^.Id) +
                      PS(' forced passage across ') + NationShort(transitId) + '!');
    end
    else
      w^.AdjRelation(transitId, tgt, -10);
  end;

  EnsureWarState(w, p^.Id, tgt, wasAtWar, notes);
  c := w^.AllocCampaign;
  if c = nil then
  begin
    msg := PS('Too many active campaigns in the world.');
    notes.Clear;
    LaunchPlayerCampaign := False; Exit;
  end;
  AttachMountedToCampaign(w, p, obj, troops, availT, cavC, chC);
  c^.Attacker := p^.Id;
  c^.Defender := tgt;
  c^.Objective := obj;
  c^.Troops := troops;
  c^.Cavalry := cavC;
  c^.Chariots := chC;
  c^.Fleet := fleet;
  c^.DistanceYears := route.Distance;
  c^.Terrain := route.Terrain;
  if obj = objBesiegeCapital then c^.Terrain := terSiege;
  c^.GeneralName := p^.General.Off.Name;
  if rulerGoes then Include(c^.Flags, cfRulerHere);
  if isFr then Include(c^.Flags, cfFrontier);
  if not wasAtWar then Include(c^.Flags, cfSurprise);
  if route.Distance >= 2 then c^.MarchYearsLeft := 1 else c^.MarchYearsLeft := 0;
  c^.TransitCount := route.TransitCount;
  if route.TransitCount > 0 then
    Move(route.Transit, c^.TransitPath, SizeOf(c^.TransitPath));
  if rulerGoes then
  begin
    Exclude(p^.Flags, nfRulerInCapital);
    p^.RulerCampId := c^.Id;
  end;
  notes.Clear;
  msg := PS('A host of ') + FmtComma(troops) + PS(' marches against ') + NationShort(tgt) + '.';
  LaunchPlayerCampaign := True;
end;

procedure ConquerRealm(w: PWorld; atk, dfn: PNation; var notes: TNoteList);
var
  i: TProvIdx;
  spoils, popShift: TFixed;
  relNote: string;
begin
  spoils := FxI(FxRound(FxMulFrac(dfn^.Treasury, 65, 100) + FxI(90)));
  Inc(atk^.Treasury, spoils);
  atk^.GrainStores := FxMin(atk^.GranaryCapacity, atk^.GrainStores + (dfn^.GrainStores shr 1));
  popShift := FxMulFrac(dfn^.TotalPop, 45, 100);
  Inc(atk^.Smallholders, FxMulFrac(dfn^.Smallholders, 40, 100));
  Inc(atk^.UrbanFree, FxMulFrac(dfn^.UrbanFree, 40, 100));
  Inc(atk^.Slaves, FxMulFrac(dfn^.Slaves, 35, 100));
  BlendForeignFaith(atk^.Religion, dfn^.Religion.StateRel, popShift, atk^.TotalPop);
  atk^.AssimUnrest := FxClamp(atk^.AssimUnrest + FxI(10), 0, FxI(25));
  atk^.Prestige := FxClamp(atk^.Prestige + FxI(14), 0, FxI(100));
  for i := 0 to PROVINCE_COUNT - 1 do
    if w^.Core.ProvinceOwners[i] = dfn^.Id then
      w^.Core.ProvinceOwners[i] := atk^.Id;
  w^.ProvCacheDirty := True;
  atk^.Provinces := CountProvsOf(w, atk^.Id);
  dfn^.ConqueredBy := atk^.Id;
  DissolveNation(w, dfn^.Id);
  CheckConquestUrgeFulfilled(w, atk, dfn, relNote);
  if Length(relNote) > 0 then notes.Add(relNote);
  notes.Add(PS('REALM CONQUERED! ') + NationName(dfn^.Id) + PS(' fell to ') +
            NationShort(atk^.Id) + PS(' (+') + FmtFx0(spoils) + PS(' spoils)!'));
  w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationName(dfn^.Id) +
                  PS(' was conquered by ') + NationName(atk^.Id) + '.');
  if dfn^.Id = w^.Core.PlayerId then w^.Core.GameOver := True;
end;

procedure ApplyBattleAndCampOutcome(w: PWorld; c: PCampaign; const res: TBattleResult;
                                    var rng: TRNG; var notes: TNoteList);
var
  atk, dfn: PNation;
  totAtkLoss, totDfnRegLoss, milLoss: TTroops;
  loot, grainLoot, civCap: TFixed;
  pid: TProvinceId;
  lesson, relNote, tag: string;
  ret: TReturnedPris;
begin
  atk := w^.Nations[c^.Attacker];
  dfn := w^.Nations[c^.Defender];
  if (atk = nil) or (dfn = nil) then Exit;

  { Apply casualties & captures }
  totAtkLoss := res.AtkLosses + res.AtkCaptured;
  c^.Troops := MaxL(0, c^.Troops - totAtkLoss);
  c^.Cavalry := MaxL(0, c^.Cavalry - res.AtkCavLoss);
  if c^.Chariots > res.AtkChariotLoss then Dec(c^.Chariots, res.AtkChariotLoss) else c^.Chariots := 0;
  if c^.Fleet > res.AtkFleetLoss then Dec(c^.Fleet, res.AtkFleetLoss) else c^.Fleet := 0;
  atk^.StandingTroops := MaxL(0, atk^.StandingTroops - totAtkLoss);
  RemoveTroopsProp(atk, totAtkLoss);
  atk^.FastCavalry := MaxL(0, atk^.FastCavalry - res.AtkCavLoss);
  if atk^.Chariots > res.AtkChariotLoss then Dec(atk^.Chariots, res.AtkChariotLoss)
  else atk^.Chariots := 0;
  if atk^.Fleet > res.AtkFleetLoss then Dec(atk^.Fleet, res.AtkFleetLoss) else atk^.Fleet := 0;
  Inc(atk^.BattleDeathsK, FxFrac(res.AtkLosses, 1000));

  milLoss := res.DfnMilitiaLoss + res.DfnMilitiaCap;
  dfn^.MilitiaTroops := MaxL(0, dfn^.MilitiaTroops - milLoss);
  totDfnRegLoss := MaxL(0, (res.DfnLosses + res.DfnCaptured) - milLoss);
  dfn^.StandingTroops := MaxL(0, dfn^.StandingTroops - totDfnRegLoss);
  RemoveTroopsProp(dfn, totDfnRegLoss);
  dfn^.FastCavalry := MaxL(0, dfn^.FastCavalry - res.DfnCavLoss);
  if dfn^.Chariots > res.DfnChariotLoss then Dec(dfn^.Chariots, res.DfnChariotLoss)
  else dfn^.Chariots := 0;
  if dfn^.Fleet > res.DfnFleetLoss then Dec(dfn^.Fleet, res.DfnFleetLoss) else dfn^.Fleet := 0;
  NoteHomeLosses(w, dfn^.Id, totDfnRegLoss, res.DfnFleetLoss);
  NoteHomeMountedLosses(w, dfn^.Id, res.DfnCavLoss, res.DfnChariotLoss);
  Inc(dfn^.BattleDeathsK, FxFrac(res.DfnLosses, 1000));

  if brWinnerAtk in res.Flags then
  begin
    if res.DfnCaptured > 0 then CaptureMilitary(w, atk^.Id, dfn^.Id, res.DfnCaptured);
    if atk^.General.BattlesWon < 250 then Inc(atk^.General.BattlesWon);
    if dfn^.General.BattlesLost < 250 then Inc(dfn^.General.BattlesLost);
    atk^.Prestige := FxClamp(atk^.Prestige + FxI(3), 0, FxI(100));
    dfn^.Prestige := FxClamp(dfn^.Prestige - FxPct(250), 0, FxI(100));
    dfn^.Stability := FxClamp(dfn^.Stability - FxPct(350), 0, FxI(100));
    lesson := RecordAttackOutcome(w, atk^.Id, dfn^.Id, True, False);

    case c^.Objective of
      objRaid, objNavalRaid: begin
        loot := FxI(FxRound(FxMin(FxMulFrac(dfn^.Treasury, 28, 100) + FxI(30), FxI(110))));
        dfn^.Treasury := FxMax(0, dfn^.Treasury - FxMulFrac(loot, 70, 100));
        Inc(atk^.Treasury, loot);
        grainLoot := FxI(FxRound(FxMin(FxMulFrac(dfn^.GrainStores, 18, 100), FxI(32))));
        if grainLoot > 0 then
        begin
          dfn^.GrainStores := FxMax(0, dfn^.GrainStores - grainLoot);
          atk^.GrainStores := FxMin(atk^.GranaryCapacity, atk^.GrainStores + grainLoot);
        end;
        civCap := FxRound1(FxMin(FxI(8), FxMulFrac(dfn^.Smallholders, 15, 1000)));
        if civCap > FxPct(20) then
        begin
          dfn^.Smallholders := FxMax(FxI(40), dfn^.Smallholders - civCap);
          CaptureCivilians(w, atk^.Id, dfn^.Id, civCap);
        end;
        if c^.Objective = objNavalRaid then tag := PS('COASTAL RAID: ')
        else tag := PS('RAID SUCCESS: ');
        notes.Add(tag + NationShort(atk^.Id) + PS(' carried off ') +
                  FmtFx0(loot) + PS(' coin, ') + FmtFx0(grainLoot) + PS('k grain & ') +
                  FmtFx1(civCap) + PS('k captives.'));
        if (atk^.Id = w^.Core.PlayerId) or (dfn^.Id = w^.Core.PlayerId) then
          w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(atk^.Id) +
                          ' raided ' + NationShort(dfn^.Id) + ' (' + FmtFx0(loot) + 'c, ' +
                          FmtFx0(grainLoot) + 'k grain).');
        SendHome(w, c);
      end;
      objConquerBorder: begin
        if dfn^.Provinces <= 1 then
          ConquerRealm(w, atk, dfn, notes)
        else
        begin
          pid := ConquerProvince(w, c);
          if pid <> PROV_NONE then
          begin
            atk^.Provinces := CountProvsOf(w, atk^.Id);
            dfn^.Provinces := CountProvsOf(w, dfn^.Id);
            Inc(atk^.Smallholders, FxI(55));
            dfn^.Smallholders := FxMax(FxI(40), dfn^.Smallholders - FxI(55));
            BlendForeignFaith(atk^.Religion, dfn^.Religion.StateRel, FxI(55), atk^.TotalPop);
            atk^.AssimUnrest := FxClamp(atk^.AssimUnrest + FxPct(450), 0, FxI(25));
            CheckConquestUrgeFulfilled(w, atk, dfn, relNote);
            if Length(relNote) > 0 then notes.Add(relNote);
            notes.Add(PS('PROVINCE SEIZED: ') + NationShort(atk^.Id) + PS(' annexed ') +
                      ProvName(pid) + PS(' from ') + NationShort(dfn^.Id) + '!');
            w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(atk^.Id) +
                            PS(' seized ') + ProvName(pid) + PS(' from ') + NationShort(dfn^.Id) + '.');
          end;
          SendHome(w, c);
        end;
      end;
      objBesiegeCapital: begin
        Inc(c^.Progress, FxI(55));
        if brOverwhelming in res.Flags then Inc(c^.Progress, FxI(50));
        dfn^.Fortifications := FxClamp(dfn^.Fortifications - FxI(12), FxI(10), FxI(100));
        if c^.Progress >= FxI(100) then
          ConquerRealm(w, atk, dfn, notes)
        else
          notes.Add(PS('SIEGE PROGRESS: ') + NationCapital(dfn^.Id) + PS(' walls battered (') +
                    FmtFx0(c^.Progress) + '%).');
      end;
      objSubjugate: begin
        Inc(c^.Progress, FxI(60));
        if (brOverwhelming in res.Flags) or (dfn^.Provinces <= 1) or (dfn^.StandingTroops < 1500) then
          Inc(c^.Progress, FxI(50));
        if c^.Progress >= FxI(100) then
        begin
          w^.Core.Tributes[dfn^.Id].Overlord := atk^.Id;
          w^.Core.Tributes[dfn^.Id].Amount :=
            FxI(FxRound(FxMax(FxI(25), FxMulFrac(dfn^.Treasury, 14, 100) + FxI(25))));
          w^.SetWar(atk^.Id, dfn^.Id, False);
          w^.SetTruce(atk^.Id, dfn^.Id, 6);
          EndCampaignsBetween(w, atk^.Id, dfn^.Id, c^.Id);
          ReturnAllPrisonersBetween(w, atk^.Id, dfn^.Id, ret);
          notes.Add(PS('SUBJUGATION: ') + NationShort(dfn^.Id) + PS(' swore tribute (') +
                    FmtFx0(w^.Core.Tributes[dfn^.Id].Amount) + PS('/yr) to ') +
                    NationShort(atk^.Id) + PS(' (6-yr truce; captives returned).'));
          w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(dfn^.Id) +
                          PS(' swore annual tribute (') +
                          FmtFx0(w^.Core.Tributes[dfn^.Id].Amount) + PS('c/yr) to ') +
                          NationShort(atk^.Id) + '.');
          SendHome(w, c);
        end
        else
          notes.Add(PS('SUBJUGATION PROGRESS: ') + NationShort(dfn^.Id) +
                    PS(' yielded ground but still resists (') + FmtFx0(c^.Progress) + '%).');
      end;
    end;
  end
  else
  begin
    if res.AtkCaptured > 0 then CaptureMilitary(w, dfn^.Id, atk^.Id, res.AtkCaptured);
    if dfn^.General.BattlesWon < 250 then Inc(dfn^.General.BattlesWon);
    if atk^.General.BattlesLost < 250 then Inc(atk^.General.BattlesLost);
    dfn^.Prestige := FxClamp(dfn^.Prestige + FxI(3), 0, FxI(100));
    atk^.Prestige := FxClamp(atk^.Prestige - FxPct(250), 0, FxI(100));
    atk^.Stability := FxClamp(atk^.Stability - FxPct(250), 0, FxI(100));
    lesson := RecordAttackOutcome(w, atk^.Id, dfn^.Id, False, True);
    if Length(lesson) > 0 then notes.Add(lesson);
    if (c^.Troops < 400) or (brOverwhelming in res.Flags) then SendHome(w, c);
  end;
  if cfSentHome in c^.Flags then RecallCampaign(w, c);
end;

procedure ApplyMeetingOutcome(w: PWorld; cA, cB: PCampaign; const res: TBattleResult;
                              var rng: TRNG; var notes: TNoteList);
var
  nA, nB: PNation;
  lossA, lossB: TTroops;
  lesson: string;
begin
  nA := w^.Nations[cA^.Attacker];
  nB := w^.Nations[cB^.Attacker];
  lossA := res.AtkLosses + res.AtkCaptured;
  lossB := res.DfnLosses + res.DfnCaptured;
  cA^.Troops := MaxL(0, cA^.Troops - lossA);
  cA^.Cavalry := MaxL(0, cA^.Cavalry - res.AtkCavLoss);
  if cA^.Chariots > res.AtkChariotLoss then Dec(cA^.Chariots, res.AtkChariotLoss) else cA^.Chariots := 0;
  if cA^.Fleet > res.AtkFleetLoss then Dec(cA^.Fleet, res.AtkFleetLoss) else cA^.Fleet := 0;
  cB^.Troops := MaxL(0, cB^.Troops - lossB);
  cB^.Cavalry := MaxL(0, cB^.Cavalry - res.DfnCavLoss);
  if cB^.Chariots > res.DfnChariotLoss then Dec(cB^.Chariots, res.DfnChariotLoss) else cB^.Chariots := 0;
  if cB^.Fleet > res.DfnFleetLoss then Dec(cB^.Fleet, res.DfnFleetLoss) else cB^.Fleet := 0;

  nA^.StandingTroops := MaxL(0, nA^.StandingTroops - lossA);
  nA^.FastCavalry := MaxL(0, nA^.FastCavalry - res.AtkCavLoss);
  if nA^.Chariots > res.AtkChariotLoss then Dec(nA^.Chariots, res.AtkChariotLoss) else nA^.Chariots := 0;
  if nA^.Fleet > res.AtkFleetLoss then Dec(nA^.Fleet, res.AtkFleetLoss) else nA^.Fleet := 0;
  Inc(nA^.BattleDeathsK, FxFrac(res.AtkLosses, 1000));

  nB^.StandingTroops := MaxL(0, nB^.StandingTroops - lossB);
  nB^.FastCavalry := MaxL(0, nB^.FastCavalry - res.DfnCavLoss);
  if nB^.Chariots > res.DfnChariotLoss then Dec(nB^.Chariots, res.DfnChariotLoss) else nB^.Chariots := 0;
  if nB^.Fleet > res.DfnFleetLoss then Dec(nB^.Fleet, res.DfnFleetLoss) else nB^.Fleet := 0;
  Inc(nB^.BattleDeathsK, FxFrac(res.DfnLosses, 1000));

  RemoveTroopsProp(nA, lossA);
  RemoveTroopsProp(nB, lossB);
  if brWinnerAtk in res.Flags then
  begin
    if res.DfnCaptured > 0 then CaptureMilitary(w, nA^.Id, nB^.Id, res.DfnCaptured);
    if nA^.General.BattlesWon < 250 then Inc(nA^.General.BattlesWon);
    if nB^.General.BattlesLost < 250 then Inc(nB^.General.BattlesLost);
    nA^.Prestige := FxClamp(nA^.Prestige + FxI(3), 0, FxI(100));
    nB^.Prestige := FxClamp(nB^.Prestige - FxPct(250), 0, FxI(100));
    nB^.Stability := FxClamp(nB^.Stability - FxPct(250), 0, FxI(100));
    lesson := RecordAttackOutcome(w, nB^.Id, nA^.Id, False, True);
    if Length(lesson) > 0 then notes.Add(lesson);
    RecallCampaign(w, cB);
  end
  else
  begin
    if res.AtkCaptured > 0 then CaptureMilitary(w, nB^.Id, nA^.Id, res.AtkCaptured);
    if nB^.General.BattlesWon < 250 then Inc(nB^.General.BattlesWon);
    if nA^.General.BattlesLost < 250 then Inc(nA^.General.BattlesLost);
    nB^.Prestige := FxClamp(nB^.Prestige + FxI(3), 0, FxI(100));
    nA^.Prestige := FxClamp(nA^.Prestige - FxPct(250), 0, FxI(100));
    nA^.Stability := FxClamp(nA^.Stability - FxPct(250), 0, FxI(100));
    lesson := RecordAttackOutcome(w, nA^.Id, nB^.Id, False, True);
    if Length(lesson) > 0 then notes.Add(lesson);
    RecallCampaign(w, cA);
  end;
end;

function IsMilitiaEligibleObj(obj: TObjective): Boolean;
begin
  IsMilitiaEligibleObj := obj in [objConquerBorder, objBesiegeCapital, objSubjugate];
end;

procedure RefreshBattleEventForces(w: PWorld; c, counter: PCampaign; var ev: TBattleEvent);
var
  dfn: PNation;
begin
  if c = nil then Exit;
  ev.AtkTroops := c^.Troops;
  ev.AtkCav := c^.Cavalry;
  ev.AtkChariots := c^.Chariots;
  ev.AtkFleet := c^.Fleet;
  ev.AtkSick := c^.Unfit;
  ev.AtkSupply := c^.SupplyLevel;
  if counter <> nil then
  begin
    ev.DfnTroops := counter^.Troops;
    ev.DfnMilitia := 0;
    ev.DfnCav := counter^.Cavalry;
    ev.DfnChariots := counter^.Chariots;
    ev.DfnFleet := counter^.Fleet;
    ev.DfnSick := counter^.Unfit;
    ev.DfnSupply := counter^.SupplyLevel;
  end
  else
  begin
    dfn := w^.Nations[c^.Defender];
    ev.DfnTroops := GarrisonAtHome(w, dfn^.Id);
    ev.DfnMilitia := dfn^.MilitiaTroops;
    ev.DfnCav := CavAtHome(w, dfn^.Id);
    ev.DfnChariots := ChariotsAtHome(w, dfn^.Id);
    ev.DfnFleet := FleetAtHome(w, dfn^.Id);
    ev.DfnSupply := FxI(95);
  end;
end;

function BuildBattleEvents(w: PWorld; var rng: TRNG;
                           var pairs: array of TCampBattlePair; maxPairs: Integer): Integer;
var
  used: array[0..MAX_CAMPAIGNS - 1] of Boolean;
  i, j, cnt: Integer;
  c, c2: PCampaign;
  ev: TBattleEvent;
  dfn: PNation;
  pAtk: Boolean;
begin
  cnt := 0;
  for i := 0 to Integer(w^.CampCount) - 1 do used[i] := False;

  { Check opposing campaigns for meeting engagement }
  for i := 0 to Integer(w^.CampCount) - 1 do
  begin
    if used[i] or (cnt >= maxPairs) then Continue;
    c := w^.Campaigns[i];
    if (c = nil) or (c^.MarchYearsLeft > 0) or (c^.Troops <= 0) then Continue;
    for j := i + 1 to Integer(w^.CampCount) - 1 do
    begin
      if used[j] then Continue;
      c2 := w^.Campaigns[j];
      if (c2 = nil) or (c2^.MarchYearsLeft > 0) or (c2^.Troops <= 0) then Continue;
      if (c^.Attacker = c2^.Defender) and (c^.Defender = c2^.Attacker) and
         (rng.Fx01 < FxPct(55)) then
      begin
        used[i] := True; used[j] := True;
        FillChar(ev, SizeOf(ev), 0);
        ev.CampId := c^.Id; ev.DefCampId := c2^.Id;
        ev.Attacker := c^.Attacker; ev.Defender := c2^.Attacker;
        ev.Terrain := c^.Terrain;
        ev.Weather := w^.Nations[c^.Defender]^.LastWeather;
        ev.Flags := [bfMeeting, bfComplicated];
        pAtk := c^.Attacker = w^.Core.PlayerId;
        if pAtk or (c2^.Attacker = w^.Core.PlayerId) then Include(ev.Flags, bfPlayerInvolved);
        if pAtk then Include(ev.Flags, bfPlayerIsAtk);
        if (pAtk and (cfRulerHere in c^.Flags)) or
           ((not pAtk) and (cfRulerHere in c2^.Flags)) then
          Include(ev.Flags, bfPlayerHere);
        ev.Desc := NationShort(c^.Attacker) + PS(' met ') + NationShort(c2^.Attacker) +
                   PS(' on the march!');
        RefreshBattleEventForces(w, c, c2, ev);
        pairs[cnt].CampId := c^.Id; pairs[cnt].CounterId := c2^.Id; pairs[cnt].Ev := ev;
        Inc(cnt);
        Break;
      end;
    end;
  end;

  { Standard campaign battles }
  for i := 0 to Integer(w^.CampCount) - 1 do
  begin
    if used[i] or (cnt >= maxPairs) then Continue;
    c := w^.Campaigns[i];
    if (c = nil) or (c^.MarchYearsLeft > 0) or (c^.Troops <= 0) then Continue;
    dfn := w^.Nations[c^.Defender];
    if (dfn = nil) or (not dfn^.IsAlive) then Continue;
    FillChar(ev, SizeOf(ev), 0);
    ev.CampId := c^.Id; ev.DefCampId := 0;
    ev.Attacker := c^.Attacker; ev.Defender := c^.Defender;
    ev.Terrain := c^.Terrain;
    ev.Weather := dfn^.LastWeather;
    if cfSurprise in c^.Flags then
    begin
      Include(ev.Flags, bfSurprise);
      Exclude(c^.Flags, cfSurprise);
    end;
    pAtk := c^.Attacker = w^.Core.PlayerId;
    if pAtk or (c^.Defender = w^.Core.PlayerId) then Include(ev.Flags, bfPlayerInvolved);
    if pAtk then Include(ev.Flags, bfPlayerIsAtk);
    if (pAtk and (cfRulerHere in c^.Flags)) or ((not pAtk) and dfn^.RulerInCap) then
      Include(ev.Flags, bfPlayerHere);
    if (c^.Troops >= 1500) or (not (c^.Objective in [objRaid, objNavalRaid])) then
      Include(ev.Flags, bfComplicated);
    ev.Desc := NationShort(c^.Attacker) + PS(' (') + FmtComma(c^.Troops) + PS(') vs ') +
               NationShort(c^.Defender) + PS(' (') + ObjectiveName(c^.Objective) + PS(', ') +
               TerrainName(c^.Terrain) + PS(' ground).');
    RefreshBattleEventForces(w, c, nil, ev);
    pairs[cnt].CampId := c^.Id; pairs[cnt].CounterId := 0; pairs[cnt].Ev := ev;
    Inc(cnt);
  end;
  BuildBattleEvents := cnt;
end;

end.
