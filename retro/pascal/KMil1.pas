{$I KDefs.inc}
unit KMil1;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs, KModels, KEcon;

{ Mounted arms }
function HasHorseTradePartner(n: PNation; w: PWorld): Boolean;
function MaxFastCavalry(n: PNation; w: PWorld): TTroops;
function MaxChariots(n: PNation): Byte;
procedure QuoteFastCavCost(n: PNation; w: PWorld; amt: TTroops; var coin, grain: TFixed);
function RecruitFastCav(n: PNation; w: PWorld; amt: TTroops; var msg: string): Boolean;
function DisbandFastCav(n: PNation; w: PWorld; amt: TTroops; var msg: string): Boolean;
function BuildChariots(n: PNation; w: PWorld; cnt: Integer; var msg: string): Boolean;
function DisbandChariots(n: PNation; w: PWorld; cnt: Integer; var msg: string): Boolean;
procedure AttachMountedToCampaign(w: PWorld; n: PNation; obj: TObjective;
                                  troops, availTroops: TTroops;
                                  var cavCommit: TTroops; var chCommit: Byte);

{ Marches, sea transport & returning armies }
function ShipsNeeded(troops: TTroops): TFleetCount;
function GoesBySea(const route: TRouteInfo; obj: TObjective): Boolean;
procedure LoadShips(troops: TTroops; ships: TFleetCount; var carried: TTroops; var sent: TFleetCount);
function AimsAtFrontier(obj: TObjective): Boolean;
procedure CampaignRoute(w: PWorld; src, dst: TNationId; obj: TObjective;
                        transitId: TNationId; var route: TRouteInfo; var isFrontier: Boolean);
procedure RulerComesHome(w: PWorld; c: PCampaign);
procedure SendHome(w: PWorld; c: PCampaign);
procedure RecallCampaign(w: PWorld; c: PCampaign);
procedure EndCampaignsBetween(w: PWorld; a, b: TNationId; keepId: Word);
procedure AdvanceMarches(w: PWorld; var notes: TNoteList);

{ Logistics & naval blockades }
function SetCampSupplyMode(w: PWorld; cid: Word; mode: TSupplyMode; var msg: string): Boolean;
procedure UpdateCampaignSupplies(w: PWorld; var rng: TRNG; var playerNotes, worldNews: TNoteList);
procedure GetNavalBlockadeInfo(n: PNation; w: PWorld; var info: TNavalBlockadeInfo);
function BreakNavalBlockade(n: PNation; w: PWorld; var msg: string): Boolean;

{ Sickness & lessons & drill & counsel }
procedure CampaignSickness(w: PWorld; var rng: TRNG; var playerNotes, worldNews: TNoteList);
function PlagueInTheRanks(n: PNation; share: TFixed): TTroops;
function RecordAttackOutcome(w: PWorld; atk, dfn: TNationId; won, lost: Boolean): string;
function ReadyToAttack(w: PWorld; atk, foe: PNation; commit: TTroops): Boolean;
function DrillCeiling(n: PNation): TFixed;
function DrillArmy(n: PNation; w: PWorld; var msg: string): Boolean;
procedure RunAIDrill(n: PNation; w: PWorld);
procedure CampaignCounsel(w: PWorld; tgt: TNationId; obj: TObjective;
                          transitId: TNationId; troops: TTroops; fleet: TFleetCount;
                          rulerLeads: Boolean; var res: TCounsel);
function MarchWords(const route: TRouteInfo): string;

implementation

function HasHorseTradePartner(n: PNation; w: PWorld): Boolean;
var
  i: TNationIdx;
  pt: PNation;
begin
  HasHorseTradePartner := False;
  if (w = nil) or (n = nil) then Exit;
  for i := 0 to NATION_COUNT - 1 do
  begin
    if (i = n^.Id) or (not (i in w^.Core.TradePacts[n^.Id])) then Continue;
    pt := w^.Nations[i];
    if (pt = nil) or (not pt^.IsAlive) then Continue;
    if (i in [NAT_ARDASHA, NAT_ORESTIA, NAT_VELDRIA]) or
       (DocSpecs[pt^.Doctrine].Cavalry >= FxPct(125)) then
    begin
      HasHorseTradePartner := True;
      Exit;
    end;
  end;
end;

function MaxFastCavalry(n: PNation; w: PWorld): TTroops;
const
  PerProv: array[TNationIdx] of Word = (120, 250, 120, 320, 240, 250, 250);
var
  docM: TFixed;
  capV, stBon: TTroops;
begin
  if n = nil then begin MaxFastCavalry := 0; Exit; end;
  docM := FxClamp(DocSpecs[n^.Doctrine].Cavalry, FxPct(70), FxPct(145));
  stBon := LongInt(CountProvsOfKind(w, n^.Id, pkSteppe)) * 180;
  capV := FxRound(FxMul(FxI(LongInt(PerProv[n^.Id]) * MaxI(1, n^.Provinces)), docM)) + stBon;
  if HasHorseTradePartner(n, w) then Inc(capV, 450);
  MaxFastCavalry := ClampL(capV, 250, 3500);
end;

function MaxChariots(n: PNation): Byte;
var
  hasTrad: Boolean;
  m: Integer;
begin
  if n = nil then begin MaxChariots := 0; Exit; end;
  hasTrad := (n^.Id in [NAT_ARDASHA, NAT_SOLYMA, NAT_VELDRIA]) or
             (n^.Doctrine = DOC_PERSIAN) or (n^.Tech.Mechanics >= 1);
  if not hasTrad then begin MaxChariots := 0; Exit; end;
  m := 16 + MaxI(1, n^.Provinces) * 10 + n^.Tech.Mechanics * 10;
  if n^.Id in [NAT_ARDASHA, NAT_SOLYMA] then Inc(m, 12);
  MaxChariots := Byte(ClampI(m, 0, 100));
end;

procedure QuoteFastCavCost(n: PNation; w: PWorld; amt: TTroops; var coin, grain: TFixed);
var
  cPerK, k: TFixed;
begin
  if (n = nil) or (amt <= 0) then begin coin := 0; grain := 0; Exit; end;
  cPerK := FX_CAV_COIN_K;
  if (n^.IsIsland or (n^.Id = NAT_KRATOS)) and (not HasHorseTradePartner(n, w)) then
    cPerK := FxMulFrac(cPerK, 122, 100);
  k := FxFrac(amt, 1000);
  coin := FxRound1(FxMul(k, cPerK));
  grain := FxRound1(FxMul(k, FX_CAV_GRAIN_K));
end;

function RecruitFastCav(n: PNation; w: PWorld; amt: TTroops; var msg: string): Boolean;
var
  capC, room, draw: TTroops;
  coin, grain: TFixed;
begin
  if amt <= 0 then
  begin
    msg := PS('Enter a positive number of horsemen.');
    RecruitFastCav := False; Exit;
  end;
  capC := MaxFastCavalry(n, w);
  room := capC - n^.FastCavalry;
  if (room <= 0) or (amt > room) then
  begin
    msg := PS('Pastures and remounts support at most ') + FmtComma(capC) +
           PS(' fast horsemen (') + FmtComma(n^.FastCavalry) + PS(' now).');
    RecruitFastCav := False; Exit;
  end;
  QuoteFastCavCost(n, w, amt, coin, grain);
  if n^.Treasury < coin then
  begin
    msg := PS('Need ') + FmtFx1(coin) + ' ' + NationCurrency(n^.Id) +
           PS(' (have ') + FmtFx0(n^.Treasury) + ').';
    RecruitFastCav := False; Exit;
  end;
  if n^.GrainStores < grain then
  begin
    msg := PS('Need ') + FmtFx1(grain) + PS('k fodder grain (have ') +
           FmtFx1(n^.GrainStores) + 'k).';
    RecruitFastCav := False; Exit;
  end;
  draw := FxRound(FxMul(FxI(amt), FX_ONE - (DocSpecs[n^.Doctrine].MercReliance shr 1)));
  if (draw > 0) and (not DrawCiviliansForTroops(n, draw, msg)) then
  begin
    RecruitFastCav := False; Exit;
  end;
  Dec(n^.Treasury, coin);
  Dec(n^.GrainStores, grain);
  Inc(n^.FastCavalry, amt);
  msg := PS('Mustered ') + FmtComma(amt) + PS(' fast horsemen (-') + FmtFx1(coin) + ' ' +
         NationCurrency(n^.Id) + ', -' + FmtFx1(grain) + PS('k grain).');
  RecruitFastCav := True;
end;

function DisbandFastCav(n: PNation; w: PWorld; amt: TTroops; var msg: string): Boolean;
var
  away, ret: TTroops;
begin
  away := n^.FastCavalry - HomeCav(w, n^.Id);
  if (amt <= 0) or (n^.FastCavalry - amt < away) then
  begin
    msg := PS('Must retain at least ') + FmtComma(away) + PS(' horsemen on campaign.');
    DisbandFastCav := False; Exit;
  end;
  Dec(n^.FastCavalry, amt);
  ret := FxRound(FxMul(FxI(amt), FX_ONE - (DocSpecs[n^.Doctrine].MercReliance shr 1)));
  ReturnSoldiersToCivs(n, ret);
  msg := PS('Dismissed ') + FmtComma(amt) + PS(' fast horsemen to their pastures.');
  DisbandFastCav := True;
end;

function BuildChariots(n: PNation; w: PWorld; cnt: Integer; var msg: string): Boolean;
var
  maxC: Byte;
  coin, timb, ore, gr: TFixed;
begin
  if cnt <= 0 then
  begin
    msg := PS('Enter a positive number of war-chariots.');
    BuildChariots := False; Exit;
  end;
  maxC := MaxChariots(n);
  if maxC = 0 then
  begin
    msg := PS('Requires Mechanics Lv.1 or a chariot tradition.');
    BuildChariots := False; Exit;
  end;
  if cnt > Integer(maxC) - Integer(n^.Chariots) then
  begin
    msg := PS('Can field at most ') + FmtInt(maxC) + PS(' war-chariots (') +
           FmtInt(n^.Chariots) + PS(' now).');
    BuildChariots := False; Exit;
  end;
  coin := FxRound1(FxMulI(FX_CHAR_COIN, cnt));
  timb := FxRound1(FxMulI(FX_CHAR_TIMBER, cnt));
  ore := FxRound1(FxMulI(FX_CHAR_ORE, cnt));
  gr := FxRound1(FxMulI(FX_CHAR_GRAIN, cnt));
  if n^.Treasury < coin then
  begin
    msg := PS('Need ') + FmtFx0(coin) + ' ' + NationCurrency(n^.Id) + '.';
    BuildChariots := False; Exit;
  end;
  if n^.GrainStores < gr then
  begin
    msg := PS('Need ') + FmtFx1(gr) + PS('k fodder grain.');
    BuildChariots := False; Exit;
  end;
  Dec(n^.Treasury, coin);
  Dec(n^.GrainStores, gr);
  n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - timb);
  n^.Greer.MineReserves := FxMax(0, n^.Greer.MineReserves - ore);
  Inc(n^.Chariots, Byte(cnt));
  msg := PS('Built ') + FmtInt(cnt) + PS(' war-chariots (-') + FmtFx0(coin) + ' ' +
         NationCurrency(n^.Id) + ').';
  BuildChariots := True;
end;

function DisbandChariots(n: PNation; w: PWorld; cnt: Integer; var msg: string): Boolean;
var
  away: Integer;
begin
  away := Integer(n^.Chariots) - Integer(HomeChariots(w, n^.Id));
  if (cnt <= 0) or (Integer(n^.Chariots) - cnt < away) then
  begin
    msg := PS('Must retain at least ') + FmtInt(away) + PS(' war-chariots on campaign.');
    DisbandChariots := False; Exit;
  end;
  Dec(n^.Chariots, Byte(cnt));
  msg := PS('Retired ') + FmtInt(cnt) + PS(' war-chariot teams.');
  DisbandChariots := True;
end;

procedure AttachMountedToCampaign(w: PWorld; n: PNation; obj: TObjective;
                                  troops, availTroops: TTroops;
                                  var cavCommit: TTroops; var chCommit: Byte);
var
  availC: TTroops;
  availCh: Byte;
  frac: TFixed;
begin
  cavCommit := 0; chCommit := 0;
  if (availTroops <= 0) or (troops <= 0) then Exit;
  frac := FxClamp(FxFrac(troops, availTroops), FxPct(15), FX_ONE);
  availC := HomeCav(w, n^.Id);
  if availC > 0 then cavCommit := MinL(availC, FxRound(FxMul(FxI(availC), frac)));
  availCh := HomeChariots(w, n^.Id);
  if (availCh > 0) and (obj <> objRaid) then
    chCommit := Byte(MinI(availCh, Integer(FxRound(FxMul(FxI(availCh), frac)))));
end;

function ShipsNeeded(troops: TTroops): TFleetCount;
begin
  if troops <= 0 then ShipsNeeded := 0
  else ShipsNeeded := TFleetCount((troops + SoldiersPerShip - 1) div SoldiersPerShip);
end;

function GoesBySea(const route: TRouteInfo; obj: TObjective): Boolean;
begin
  GoesBySea := route.NeedsSea or (route.Kind = rkSea);
end;

procedure LoadShips(troops: TTroops; ships: TFleetCount; var carried: TTroops; var sent: TFleetCount);
var
  maxT: TTroops;
begin
  maxT := LongInt(ships) * SoldiersPerShip;
  carried := MinL(troops, maxT);
  sent := TFleetCount(MinI(ships, ShipsNeeded(carried)));
end;

function AimsAtFrontier(obj: TObjective): Boolean;
begin
  AimsAtFrontier := obj in [objConquerBorder, objRaid];
end;

procedure CampaignRoute(w: PWorld; src, dst: TNationId; obj: TObjective;
                        transitId: TNationId; var route: TRouteInfo; var isFrontier: Boolean);
var
  fp: TProvinceId;
  found: Boolean;
  routes: array[0..7] of TRouteInfo;
  n, i, j: Integer;
begin
  isFrontier := False;
  if AimsAtFrontier(obj) then
  begin
    fp := FrontierProvince(w, src, dst);
    if fp <> PROV_NONE then
    begin
      FillChar(route, SizeOf(route), 0);
      route.Distance := 1;
      route.Terrain := HomeTerrainTbl[ProvSpecs[fp].InitialOwner];
      route.Kind := rkLand;
      route.NeedsSea := False;
      route.PathCount := 2;
      route.Path[0] := src; route.Path[1] := dst;
      isFrontier := True;
      Exit;
    end;
  end;
  GetDirectRoute(src, dst, route, found);
  if found then Exit;
  n := FindTransitRoutes(src, dst, True, routes, 8);
  if (transitId <> NAT_NONE) and (n > 0) then
  begin
    for i := 0 to n - 1 do
      for j := 0 to routes[i].TransitCount - 1 do
        if routes[i].Transit[j] = transitId then
        begin
          route := routes[i];
          Exit;
        end;
  end;
  if n > 0 then route := routes[0]
  else GetBestRoute(src, dst, True, route);
end;

procedure RulerComesHome(w: PWorld; c: PCampaign);
var
  atk: PNation;
begin
  if (c = nil) or (not (cfRulerHere in c^.Flags)) then Exit;
  Exclude(c^.Flags, cfRulerHere);
  atk := w^.Nations[c^.Attacker];
  if atk <> nil then
  begin
    Include(atk^.Flags, nfRulerInCapital);
    atk^.RulerCampId := 0;
  end;
end;

procedure SendHome(w: PWorld; c: PCampaign);
begin
  if (c = nil) or (cfSentHome in c^.Flags) then Exit;
  Include(c^.Flags, cfSentHome);
  RulerComesHome(w, c);
  if (c^.DistanceYears >= 2) and (c^.Troops > 0) and (w^.RetCount < MAX_RETURNING) then
  begin
    w^.Returning[w^.RetCount].Nation := c^.Attacker;
    w^.Returning[w^.RetCount].FromNat := c^.Defender;
    w^.Returning[w^.RetCount].Troops := c^.Troops;
    w^.Returning[w^.RetCount].Cavalry := c^.Cavalry;
    w^.Returning[w^.RetCount].Chariots := c^.Chariots;
    w^.Returning[w^.RetCount].Fleet := c^.Fleet;
    w^.Returning[w^.RetCount].YearsLeft := 1;
    Inc(w^.RetCount);
  end;
end;

procedure RecallCampaign(w: PWorld; c: PCampaign);
var
  i: Integer;
begin
  if c = nil then Exit;
  SendHome(w, c);
  for i := 0 to Integer(w^.CampCount) - 1 do
    if w^.Campaigns[i] = c then
    begin
      w^.RemoveCampaignIdx(i);
      Exit;
    end;
end;

procedure EndCampaignsBetween(w: PWorld; a, b: TNationId; keepId: Word);
var
  i: Integer;
  c: PCampaign;
begin
  i := 0;
  while i < w^.CampCount do
  begin
    c := w^.Campaigns[i];
    if (c <> nil) and (c^.Id <> keepId) and
       (((c^.Attacker = a) and (c^.Defender = b)) or
        ((c^.Attacker = b) and (c^.Defender = a))) then
    begin
      SendHome(w, c);
      w^.RemoveCampaignIdx(i);
    end
    else
      Inc(i);
  end;
end;

procedure AdvanceMarches(w: PWorld; var notes: TNoteList);
var
  i, wr: Integer;
  c: PCampaign;
begin
  wr := 0;
  for i := 0 to Integer(w^.RetCount) - 1 do
  begin
    if w^.Returning[i].YearsLeft > 0 then Dec(w^.Returning[i].YearsLeft);
    if w^.Returning[i].YearsLeft = 0 then
    begin
      if w^.Returning[i].Nation = w^.Core.PlayerId then
        notes.Add(PS('Your returning host from ') + NationShort(w^.Returning[i].FromNat) +
                  ' (' + FmtComma(w^.Returning[i].Troops) + PS(' troops) marched home safely.'));
    end
    else
    begin
      if wr <> i then w^.Returning[wr] := w^.Returning[i];
      Inc(wr);
    end;
  end;
  w^.RetCount := Byte(wr);

  for i := 0 to Integer(w^.CampCount) - 1 do
  begin
    c := w^.Campaigns[i];
    if c = nil then Continue;
    if c^.YearsAway < 250 then Inc(c^.YearsAway);
    if c^.MarchYearsLeft > 0 then
    begin
      Dec(c^.MarchYearsLeft);
      if (c^.MarchYearsLeft = 0) and (c^.Attacker = w^.Core.PlayerId) then
        notes.Add(PS('Your campaign army arrived at the borders of ') +
                  NationShort(c^.Defender) + '.');
    end;
  end;
end;

function SetCampSupplyMode(w: PWorld; cid: Word; mode: TSupplyMode; var msg: string): Boolean;
var
  c: PCampaign;
begin
  c := w^.FindCampaignById(cid);
  if c = nil then
  begin
    msg := PS('Campaign not found.');
    SetCampSupplyMode := False; Exit;
  end;
  c^.SupplyMode := mode;
  msg := PS('Supply mode for campaign against ') + NationShort(c^.Defender) +
         PS(' set to ') + SupplyModeName(mode) + '.';
  SetCampSupplyMode := True;
end;

procedure UpdateCampaignSupplies(w: PWorld; var rng: TRNG; var playerNotes, worldNews: TNoteList);
var
  i: Integer;
  c: PCampaign;
  atk, dfn: PNation;
  delta: TFixed;
  attr: TTroops;
begin
  for i := 0 to Integer(w^.CampCount) - 1 do
  begin
    c := w^.Campaigns[i];
    if c = nil then Continue;
    atk := w^.Nations[c^.Attacker];
    dfn := w^.Nations[c^.Defender];
    if (atk = nil) or (dfn = nil) then Continue;
    delta := 0;
    if atk^.GrainStores < FxI(20) then Dec(delta, FxI(16))
    else Inc(delta, FxI(6));
    if c^.DistanceYears >= 2 then Dec(delta, FxI(10));
    if c^.SupplyMode = supForage then Inc(delta, FxI(8))
    else if c^.SupplyMode = supTight then Dec(delta, FxI(6));
    if (c^.Terrain = terCoastal) and (dfn^.Fleet > c^.Fleet * 2) then Dec(delta, FxI(12));
    c^.SupplyLevel := FxClamp(c^.SupplyLevel + delta, FxI(15), FxI(100));
    if c^.SupplyLevel < FxI(45) then
    begin
      attr := MinL(c^.Troops div 4,
                   FxRound(FxMul(FxI(c^.Troops), rng.UniformFx(FxPct(3), FxPct(8)))));
      if attr > 0 then
      begin
        c^.Troops := MaxL(0, c^.Troops - attr);
        atk^.StandingTroops := MaxL(0, atk^.StandingTroops - attr);
        RemoveTroopsProp(atk, attr);
        if c^.Attacker = w^.Core.PlayerId then
          playerNotes.Add(PS('Short supplies on campaign against ') + NationShort(c^.Defender) +
                          PS(' cost ') + FmtComma(attr) + PS(' troops to hunger and desertion.'));
      end;
    end;
  end;
end;

procedure GetNavalBlockadeInfo(n: PNation; w: PWorld; var info: TNavalBlockadeInfo);
var
  sev, ratio: TFixed;
  blk: TNationId;
  need: LongInt;
begin
  FillChar(info, SizeOf(info), 0);
  info.Blockader := NAT_NONE;
  NavalBlockadeSeverity(n, w, sev, blk);
  info.Severity := sev;
  info.Blockader := blk;
  info.HomeFleet := FleetAtHome(w, n^.Id);
  if n^.Fleet > info.HomeFleet then info.AwayFleet := n^.Fleet - info.HomeFleet
  else info.AwayFleet := 0;
  if blk <> NAT_NONE then
  begin
    info.BlockaderFleet := FleetAtHome(w, blk);
    need := FxMulFrac(info.BlockaderFleet, 85, 100) - LongInt(info.HomeFleet);
    if need < 1 then need := 1;
    info.ShipsNeeded := TFleetCount(need);
    if info.BlockaderFleet > 0 then
      ratio := FxFrac(info.HomeFleet, info.BlockaderFleet)
    else ratio := FX_ONE;
    if ratio >= FxPct(85) then info.SortieOdds := 'favorable'
    else if ratio >= FxPct(60) then info.SortieOdds := 'contested'
    else info.SortieOdds := 'desperate';
  end;
end;

function BreakNavalBlockade(n: PNation; w: PWorld; var msg: string): Boolean;
var
  info: TNavalBlockadeInfo;
  foe: PNation;
  myP, foeP: TFixed;
  myLoss, foeLoss: TFleetCount;
begin
  GetNavalBlockadeInfo(n, w, info);
  if (info.Blockader = NAT_NONE) or (info.Severity <= 0) then
  begin
    msg := PS('No enemy fleet is blockading our ports.');
    BreakNavalBlockade := False; Exit;
  end;
  if info.HomeFleet < 5 then
  begin
    msg := PS('Too few warships in home harbors to attempt a sortie.');
    BreakNavalBlockade := False; Exit;
  end;
  foe := w^.Nations[info.Blockader];
  myP := FxMul(FxMul(FxI(info.HomeFleet), DocSpecs[n^.Doctrine].Naval),
               FxPct(70) + FxDivI(n^.ArmyTraining, 200));
  foeP := FxMul(FxMul(FxI(info.BlockaderFleet), DocSpecs[foe^.Doctrine].Naval),
                FxPct(70) + FxDivI(foe^.ArmyTraining, 200));
  if myP >= FxMulFrac(foeP, 90, 100) then
  begin
    myLoss := TFleetCount(MaxI(1, info.HomeFleet div 7));
    foeLoss := TFleetCount(MaxI(2, info.BlockaderFleet div 4));
    if n^.Fleet > myLoss then Dec(n^.Fleet, myLoss) else n^.Fleet := 0;
    if foe^.Fleet > foeLoss then Dec(foe^.Fleet, foeLoss) else foe^.Fleet := 0;
    NoteHomeLosses(w, n^.Id, 0, myLoss);
    NoteHomeLosses(w, foe^.Id, 0, foeLoss);
    msg := PS('SORTIE VICTORY! Broke ') + NationShort(foe^.Id) + PS('''s blockade (lost ') +
           FmtInt(myLoss) + PS(' ships, sank ') + FmtInt(foeLoss) + ').';
    BreakNavalBlockade := True;
  end
  else
  begin
    myLoss := TFleetCount(MaxI(2, info.HomeFleet div 4));
    foeLoss := TFleetCount(MaxI(1, info.BlockaderFleet div 8));
    if n^.Fleet > myLoss then Dec(n^.Fleet, myLoss) else n^.Fleet := 0;
    if foe^.Fleet > foeLoss then Dec(foe^.Fleet, foeLoss) else foe^.Fleet := 0;
    NoteHomeLosses(w, n^.Id, 0, myLoss);
    NoteHomeLosses(w, foe^.Id, 0, foeLoss);
    msg := PS('SORTIE REPULSED! Lost ') + FmtInt(myLoss) + PS(' warships (sank ') +
           FmtInt(foeLoss) + PS('); blockade holds.');
    BreakNavalBlockade := True;
  end;
end;

procedure CampaignSickness(w: PWorld; var rng: TRNG; var playerNotes, worldNews: TNoteList);
var
  i: Integer;
  c: PCampaign;
  atk: PNation;
  care, baseR, deadF: TFixed;
  dead: TTroops;
begin
  for i := 0 to Integer(w^.CampCount) - 1 do
  begin
    c := w^.Campaigns[i];
    if (c = nil) or (c^.Troops <= 0) then Continue;
    c^.SickThisYear := 0;
    c^.Unfit := 0;
    atk := w^.Nations[c^.Attacker];
    if atk = nil then Continue;
    care := FxMax(FxPct(45), FX_ONE - FxMulI(FxPct(11), atk^.Tech.Philosophy));
    baseR := FxPM(15);
    if c^.DistanceYears >= 2 then Inc(baseR, FxPM(18));
    if c^.SupplyLevel < FxI(60) then Inc(baseR, FxPM(25));
    if c^.Terrain in [terRiver, terSiege] then Inc(baseR, FxPM(15));
    deadF := FxMul(FxMul(baseR, care), rng.UniformFx(FxPct(50), FxPct(150)));
    dead := MinL(c^.Troops div 5, FxRound(FxMul(FxI(c^.Troops), deadF)));
    if dead > 0 then
    begin
      c^.SickThisYear := dead;
      Inc(c^.DeadOfSickness, dead);
      c^.Troops := MaxL(0, c^.Troops - dead);
      atk^.StandingTroops := MaxL(0, atk^.StandingTroops - dead);
      RemoveTroopsProp(atk, dead);
      c^.Unfit := MinL(c^.Troops div 6, dead * 2);
      if (c^.Attacker = w^.Core.PlayerId) and (dead >= 60) then
        playerNotes.Add(PS('Camp fever claimed ') + FmtComma(dead) +
                        PS(' soldiers on campaign against ') + NationShort(c^.Defender) + '.');
    end;
  end;
end;

function PlagueInTheRanks(n: PNation; share: TFixed): TTroops;
var
  dead: TTroops;
begin
  if (n = nil) or (n^.StandingTroops <= 0) or (share <= 0) then
  begin
    PlagueInTheRanks := 0; Exit;
  end;
  dead := MinL(n^.StandingTroops, FxRound(FxMul(FxI(n^.StandingTroops), share)));
  n^.StandingTroops := MaxL(0, n^.StandingTroops - dead);
  RemoveTroopsProp(n, dead);
  PlagueInTheRanks := dead;
end;

function RecordAttackOutcome(w: PWorld; atk, dfn: TNationId; won, lost: Boolean): string;
var
  n: PNation;
begin
  RecordAttackOutcome := '';
  n := w^.Nations[atk];
  if n = nil then Exit;
  if won then
    n^.FailedAttacks[dfn] := 0
  else if lost then
  begin
    if n^.FailedAttacks[dfn] < 20 then Inc(n^.FailedAttacks[dfn]);
    if n^.FailedAttacks[dfn] = ChastenedAfter then
      RecordAttackOutcome := NationShort(atk) + PS(' has been chastened by repeated defeats against ') +
                             NationShort(dfn) + '.';
  end;
end;

function ReadyToAttack(w: PWorld; atk, foe: PNation; commit: TTroops): Boolean;
var
  foeHome: TTroops;
  ratio: TFixed;
begin
  if (atk = nil) or (foe = nil) or (commit <= 0) then begin ReadyToAttack := False; Exit; end;
  foeHome := MaxL(500, HomeTroops(w, foe^.Id));
  ratio := FxFrac(commit, foeHome);
  if atk^.FailedAttacks[foe^.Id] >= ChastenedAfter then
    ReadyToAttack := ratio >= FxPct(145)
  else
    ReadyToAttack := ratio >= FxPct(90);
end;

function DrillCeiling(n: PNation): TFixed;
begin
  DrillCeiling := FxClamp(DocSpecs[n^.Doctrine].TrainBase + FxI(14) +
                          FxMulI(FxPct(120), n^.General.Off.Competence),
                          FxI(65), FxI(98));
end;

function DrillArmy(n: PNation; w: PWorld; var msg: string): Boolean;
var
  ceilV, gain: TFixed;
begin
  if (w <> nil) and (taDrill in w^.Core.TurnActions) then
  begin
    msg := PS('Your army has already held field maneuvers this year.');
    DrillArmy := False; Exit;
  end;
  if n^.StandingTroops <= 0 then
  begin
    msg := PS('No standing troops to drill.');
    DrillArmy := False; Exit;
  end;
  if n^.Treasury < FX_DRILL_COST then
  begin
    msg := PS('Drilling the army requires ') + FmtFx0(FX_DRILL_COST) + ' ' +
           NationCurrency(n^.Id) + '.';
    DrillArmy := False; Exit;
  end;
  ceilV := DrillCeiling(n);
  if n^.ArmyTraining >= ceilV - FX_HALF then
  begin
    msg := PS('Army training is already at its peak (') + FmtFx0(n^.ArmyTraining) + ').';
    DrillArmy := False; Exit;
  end;
  Dec(n^.Treasury, FX_DRILL_COST);
  gain := FxMin(ceilV - n^.ArmyTraining, FxPct(350) + FxMulI(FxPct(45), n^.General.Off.Competence));
  n^.ArmyTraining := FxRound1(n^.ArmyTraining + gain);
  if w <> nil then Include(w^.Core.TurnActions, taDrill);
  msg := PS('Drilled the army (-') + FmtFx0(FX_DRILL_COST) + ' ' + NationCurrency(n^.Id) +
         PS('; Training +') + FmtFx1(gain) + PS(' -> ') + FmtFx1(n^.ArmyTraining) + ').';
  DrillArmy := True;
end;

procedure RunAIDrill(n: PNation; w: PWorld);
var
  ceilV: TFixed;
begin
  if (n = nil) or (not n^.IsAlive) or (n^.StandingTroops < 1500) then Exit;
  ceilV := DrillCeiling(n);
  if (n^.ArmyTraining < ceilV - FxI(6)) and (n^.Treasury > FxI(110)) then
  begin
    Dec(n^.Treasury, FX_DRILL_COST);
    n^.ArmyTraining := FxRound1(FxMin(ceilV, n^.ArmyTraining + FxPct(450)));
  end;
end;

function MarchWords(const route: TRouteInfo): string;
begin
  if route.NeedsSea then
  begin
    if route.Distance >= 2 then MarchWords := PS('long sea voyage')
    else MarchWords := PS('sea crossing');
  end
  else if route.Distance >= 2 then MarchWords := PS('two-season overland march')
  else MarchWords := PS('direct border march');
end;

procedure CampaignCounsel(w: PWorld; tgt: TNationId; obj: TObjective;
                          transitId: TNationId; troops: TTroops; fleet: TFleetCount;
                          rulerLeads: Boolean; var res: TCounsel);
var
  p: PNation;
  route: TRouteInfo;
  isFr: Boolean;
  dfnGarr: TTroops;
  ratio: TFixed;
begin
  p := w^.Nations[w^.Core.PlayerId];
  CampaignRoute(w, p^.Id, tgt, obj, transitId, route, isFr);
  dfnGarr := HomeTroops(w, tgt);
  if dfnGarr <= 0 then ratio := FxI(3) else ratio := FxFrac(troops, dfnGarr);
  if GoesBySea(route, obj) and (fleet < ShipsNeeded(troops)) then
  begin
    res.Level := 2;
    res.Verdict := 'Danger';
    res.Text := PS('Fleet cannot carry this army across the water (need ') +
                FmtInt(ShipsNeeded(troops)) + PS(' ships).');
  end
  else if (obj = objBesiegeCapital) and (ratio < FxPct(135)) then
  begin
    res.Level := 2;
    res.Verdict := 'Perilous';
    res.Text := PS('Storming ') + NationCapital(tgt) + PS(' with only ') + FmtComma(troops) +
                PS(' against ~') + FmtComma(dfnGarr) + PS(' defenders risks heavy loss.');
  end
  else if ratio < FxPct(85) then
  begin
    res.Level := 1;
    res.Verdict := 'Caution';
    res.Text := PS('Our force is outnumbered on a ') + MarchWords(route) + '.';
  end
  else
  begin
    res.Level := 0;
    res.Verdict := 'Favorable';
    res.Text := PS('Force looks sound for a ') + MarchWords(route) + PS(' over ') +
                TerrainName(route.Terrain) + PS(' ground.');
  end;
end;

end.
