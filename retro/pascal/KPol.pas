{$I KDefs.inc}
unit KPol;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs, KModels, KRelig, KEcon, KMil1, KMil3;

{ Politics & officer succession }
function RewardOfficer(n: PNation; w: PWorld; isGeneral: Boolean; var msg: string): Boolean;
procedure ReplaceGeneral(n: PNation; var rng: TRNG; baseLoy: TFixed);
procedure ReplaceDeputy(n: PNation; var rng: TRNG; baseLoy: TFixed);
procedure RunAnnualPolitics(n: PNation; w: PWorld; var rng: TRNG; var notes: TNoteList);

{ Espionage & covert ops }
function CovertOpAvailable(w: PWorld; actor, target: TNationId; op: TCovertOp; var msg: string): Boolean;
function PickUndermineThirdParty(w: PWorld; actor, target: TNationId): TNationId;
procedure EstimateCovertOdds(w: PWorld; actor, target: TNationId; op: TCovertOp; var odds: TCovertOdds);
procedure RunCovertOp(w: PWorld; actor, target: TNationId; op: TCovertOp;
                      thirdParty: TNationId; var rng: TRNG; var res: TCovertResult);

{ Climate, weather & random events }
function AdvanceClimate(w: PWorld; var rng: TRNG): string;
procedure RollRegionalWeather(n: PNation; w: PWorld; var rng: TRNG;
                              var wea: TWeatherKind; var mult: TFixed; var note: string);
procedure RollRandomEvents(n: PNation; w: PWorld; var rng: TRNG; var notes: TNoteList);

{ Diplomacy, peace & prisoner exchange }
procedure SendGift(w: PWorld; fromN, toN: PNation; var gain, newRel: Integer);
procedure EvaluatePeace(w: PWorld; player, target: TNationId; idem: TFixed; var ev: TPeaceEval);
procedure EvaluatePrisExch(w: PWorld; player, target: TNationId; mode: TExchMode; var ev: TPrisExchEval);
function PrisonerExchangeAction(w: PWorld; target: TNationId; mode: TExchMode; var msg: string): Boolean;
function ConcludePeace(w: PWorld; p, tgt: PNation): string;
function DiplomacyAction(w: PWorld; target: TNationId; actKind: Integer;
                         idem: TFixed; var rng: TRNG; var msg: string): Boolean;
procedure RunAIEnvoys(w: PWorld; n: PNation; var rng: TRNG;
                      prompt: TEnvoyPromptFn; var notes: TNoteList);

{ Player military/civic/captive actions }
function RecruitTroops(n: PNation; amt: TTroops; var msg: string): Boolean;
function DisbandTroops(n: PNation; w: PWorld; amt: TTroops; var msg: string): Boolean;
function SetServiceTerm(n: PNation; w: PWorld; term: TServiceTerm; var msg: string): Boolean;
function RaiseMilitia(n: PNation; w: PWorld; obj: TObjective; amt: TTroops; var msg: string): Boolean;
procedure StandDownMilitia(n: PNation; var ret: TTroops; var note: string);
function GranaryBuildCost(n: PNation; w: PWorld; var impTimber: Boolean): TFixed;
function BuildGranaries(n: PNation; w: PWorld; var msg: string): Boolean;
function InvestInAgri(n: PNation; w: PWorld; var msg: string): Boolean;
function HoldFestival(n: PNation; w: PWorld; var msg: string): Boolean;
function BuildWarships(n: PNation; cnt: Integer; w: PWorld; var msg: string): Boolean;
function StrengthenForts(n: PNation; w: PWorld; var msg: string): Boolean;
function StartMilReform(n: PNation; targetDoc: TDoctrineId; var msg: string): Boolean;
function AppointGeneral(n: PNation; idx: Integer; var msg: string): Boolean;
function AppointDeputy(n: PNation; idx: Integer; var msg: string): Boolean;

implementation

{ Shared guard & deduction helper for once-per-year civic actions }
function SpendTurnAction(w: PWorld; n: PNation; act: TTurnAction; cost: TFixed;
                         const doneMsg: string; var msg: string): Boolean;
var
  isPlayer: Boolean;
begin
  isPlayer := (w <> nil) and (n^.Id = w^.Core.PlayerId);
  if isPlayer and (act in w^.Core.TurnActions) then
  begin
    msg := doneMsg;
    SpendTurnAction := False; Exit;
  end;
  if n^.Treasury < cost then
  begin
    msg := PS('Need ') + FmtFx0(cost) + ' ' + NationCurrency(n^.Id) + '.';
    SpendTurnAction := False; Exit;
  end;
  Dec(n^.Treasury, cost);
  if isPlayer then Include(w^.Core.TurnActions, act);
  SpendTurnAction := True;
end;

function RewardOfficer(n: PNation; w: PWorld; isGeneral: Boolean; var msg: string): Boolean;
begin
  if n^.Treasury < FX_OFFICER_REWARD then
  begin
    msg := PS('Bestowing honors requires ') + FmtFx0(FX_OFFICER_REWARD) + ' ' +
           NationCurrency(n^.Id) + '.';
    RewardOfficer := False; Exit;
  end;
  Dec(n^.Treasury, FX_OFFICER_REWARD);
  n^.Prestige := FxClamp(n^.Prestige + FxPct(80), 0, FxI(100));
  if isGeneral then
  begin
    n^.General.Off.Loyalty := FxClamp(n^.General.Off.Loyalty + FxI(16), FxI(5), FxI(100));
    msg := n^.General.Off.Name + PS(' honored (-40 coin, loyalty ') +
           FmtFx0(n^.General.Off.Loyalty) + ').';
  end
  else
  begin
    n^.Deputy.Off.Loyalty := FxClamp(n^.Deputy.Off.Loyalty + FxI(16), FxI(5), FxI(100));
    msg := n^.Deputy.Off.Name + PS(' honored (-40 coin, loyalty ') +
           FmtFx0(n^.Deputy.Off.Loyalty) + ').';
  end;
  RewardOfficer := True;
end;

procedure ReplaceGeneral(n: PNation; var rng: TRNG; baseLoy: TFixed);
var
  idx: Integer;
begin
  idx := Integer(rng.IntN(6));
  n^.General.Off.Name := GenRosterName(n^.Id, idx);
  n^.General.Off.Competence := Byte(rng.Range(5, 9));
  n^.General.Off.Loyalty := FxClamp(baseLoy + rng.UniformFx(-FxI(6), FxI(8)), FxI(40), FxI(95));
  n^.General.Off.YearsInPost := 0;
  n^.General.Trait := GenTraitName(Integer(rng.IntN(5)));
  n^.General.BattlesWon := 0;
  n^.General.BattlesLost := 0;
end;

procedure ReplaceDeputy(n: PNation; var rng: TRNG; baseLoy: TFixed);
var
  idx: Integer;
begin
  idx := Integer(rng.IntN(6));
  n^.Deputy.Off.Name := DepRosterName(n^.Id, idx);
  n^.Deputy.Off.Competence := Byte(rng.Range(5, 9));
  n^.Deputy.Off.Loyalty := FxClamp(baseLoy + rng.UniformFx(-FxI(6), FxI(8)), FxI(40), FxI(95));
  n^.Deputy.Off.YearsInPost := 0;
  n^.Deputy.Personality := DepPersName(Integer(rng.IntN(5)));
end;

procedure RunAnnualPolitics(n: PNation; w: PWorld; var rng: TRNG; var notes: TNoteList);
var
  isP: Boolean;
  stolen: TFixed;
begin
  if not n^.IsAlive then Exit;
  isP := n^.Id = w^.Core.PlayerId;
  if n^.General.Off.YearsInPost < 250 then Inc(n^.General.Off.YearsInPost);
  if n^.Deputy.Off.YearsInPost < 250 then Inc(n^.Deputy.Off.YearsInPost);
  if (n^.General.Off.YearsInPost >= 18) and (rng.Fx01 < FxPct(25)) then
  begin
    if isP then
      notes.Add(PS('Gen. ') + n^.General.Off.Name + PS(' retired with honors; a successor took command.'));
    ReplaceGeneral(n, rng, FxI(74));
  end;
  if (n^.Deputy.Off.YearsInPost >= 18) and (rng.Fx01 < FxPct(25)) then
  begin
    if isP then
      notes.Add(n^.DeputyTitled + PS(' retired from public life; a successor took office.'));
    ReplaceDeputy(n, rng, FxI(74));
  end;
  { Loyalty drift }
  if n^.Stability < FxI(45) then
  begin
    n^.General.Off.Loyalty := FxClamp(n^.General.Off.Loyalty - FxPct(250), FxI(10), FxI(100));
    n^.Deputy.Off.Loyalty := FxClamp(n^.Deputy.Off.Loyalty - FxPct(250), FxI(10), FxI(100));
  end
  else
  begin
    n^.General.Off.Loyalty := FxClamp(n^.General.Off.Loyalty + FxPct(80), FxI(10), FxI(100));
    n^.Deputy.Off.Loyalty := FxClamp(n^.Deputy.Off.Loyalty + FxPct(80), FxI(10), FxI(100));
  end;
  if (n^.General.Off.Loyalty < FxI(24)) and (rng.Fx01 < FxPct(25)) then
  begin
    n^.Stability := FxClamp(n^.Stability - FxI(8), 0, FxI(100));
    if isP then
      notes.Add(PS('COUP ATTEMPT! Disgruntled Gen. ') + n^.General.Off.Name +
                PS(' moved against the throne before loyalists restored order (-8 Stability).'));
    ReplaceGeneral(n, rng, FxI(65));
  end;
  if (n^.Deputy.Off.Loyalty < FxI(24)) and (rng.Fx01 < FxPct(22)) then
  begin
    stolen := FxMin(FxI(35), FxMax(0, n^.Treasury) div 5);
    Dec(n^.Treasury, stolen);
    n^.Stability := FxClamp(n^.Stability - FxI(5), 0, FxI(100));
    if isP then
      notes.Add(PS('COURT SCANDAL! Disloyal ') + n^.DeputyTitled +
                PS(' embezzled ') + FmtFx0(stolen) + PS('c and intrigued against you (-5 Stability).'));
    ReplaceDeputy(n, rng, FxI(65));
  end;
end;

function CovertOpAvailable(w: PWorld; actor, target: TNationId; op: TCovertOp; var msg: string): Boolean;
var
  a, t: PNation;
  i: TNationIdx;
  found3: Boolean;
begin
  a := w^.Nations[actor]; t := w^.Nations[target];
  if (a = nil) or (t = nil) or (not t^.IsAlive) then
  begin
    msg := PS('Target realm not alive.'); CovertOpAvailable := False; Exit;
  end;
  case op of
    copSabForts:
      if t^.Fortifications <= FxI(12) then
      begin msg := PS('Walls already in ruins.'); CovertOpAvailable := False; Exit; end;
    copSabFleet:
      if (not t^.IsCoastal) or (t^.Fleet = 0) then
      begin msg := PS('No fleet to burn.'); CovertOpAvailable := False; Exit; end;
    copSabBarracks:
      if t^.StandingTroops <= 0 then
      begin msg := PS('No standing army.'); CovertOpAvailable := False; Exit; end;
    copSabInfra:
      if t^.Greer.Capital <= FxI(14) then
      begin msg := PS('Little infrastructure left.'); CovertOpAvailable := False; Exit; end;
    copUndermineAlly: begin
      found3 := False;
      for i := 0 to NATION_COUNT - 1 do
        if (i <> actor) and (i <> target) and w^.Nations[i]^.IsAlive and
           (not (i in w^.Core.Wars[target])) and
           ((i in w^.Core.Alliances[target]) or (i in w^.Core.TradePacts[target]) or
            (w^.Core.Relations[target, i] >= 10)) then
          found3 := True;
      if not found3 then
      begin msg := PS('No allies or friends to turn.'); CovertOpAvailable := False; Exit; end;
    end;
    copSpreadFaith: begin
      if t^.Religion.StateRel = a^.Religion.StateRel then
      begin msg := PS('They already hold our faith.'); CovertOpAvailable := False; Exit; end;
      if t^.Religion.FaithShares[a^.Religion.StateRel] >= FX_MAX_MISSION_SHARE then
      begin msg := PS('Preaching has reached its limit there.'); CovertOpAvailable := False; Exit; end;
    end;
    copStrikeTemples: begin
      if t^.Religion.Influence < FX_TEMPLE_SWAY_NEEDED then
      begin msg := PS('Their priests hold too little sway.'); CovertOpAvailable := False; Exit; end;
      if t^.Religion.Network <= FxI(10) then
      begin msg := PS('Few temples left to burn.'); CovertOpAvailable := False; Exit; end;
    end;
  end;
  msg := '';
  CovertOpAvailable := True;
end;

function PickUndermineThirdParty(w: PWorld; actor, target: TNationId): TNationId;
var
  i: TNationIdx;
  best: TNationId;
  bestScore, sc: Integer;
begin
  best := NAT_NONE;
  bestScore := -999;
  for i := 0 to NATION_COUNT - 1 do
  begin
    if (i = actor) or (i = target) or (not w^.Nations[i]^.IsAlive) or
       w^.AtWar(target, i) then Continue;
    sc := -1;
    if i in w^.Core.Alliances[target] then sc := 300 + w^.Core.Relations[target, i]
    else if i in w^.Core.TradePacts[target] then sc := 200 + w^.Core.Relations[target, i]
    else if w^.Core.Relations[target, i] >= 10 then sc := 100 + w^.Core.Relations[target, i];
    if sc > bestScore then begin bestScore := sc; best := i; end;
  end;
  PickUndermineThirdParty := best;
end;

procedure EstimateCovertOdds(w: PWorld; actor, target: TNationId; op: TCovertOp; var odds: TCovertOdds);
var
  a, t: PNation;
  sp: TCovertSpec;
  succ, det: TFixed;
  dg: Integer;
begin
  FillChar(odds, SizeOf(odds), 0);
  a := w^.Nations[actor]; t := w^.Nations[target];
  sp := CovertSpecs[op];
  odds.Op := op;
  odds.Cost := sp.Cost;
  odds.AtWar := w^.AtWar(actor, target);
  dg := Integer(a^.Guile) - Integer(t^.Guile);
  succ := sp.BaseSuccess + FxMulI(FxPM(35), dg);
  det := sp.BaseDetect - FxMulI(FxPct(2), dg);
  if odds.AtWar then begin Dec(succ, FxPct(18)); Inc(det, FxPct(14)); end
  else if w^.HasTrade(actor, target) then begin Inc(succ, FxPct(7)); Dec(det, FxPct(4)); end;
  if t^.Stability < FxI(50) then Inc(succ, FxPct(10));
  odds.SuccessChance := FxClamp(succ, FxPct(12), FxPct(90));
  odds.DetectOnSucc := FxClamp(FxMulFrac(det, 70, 100), FxPct(5), FxPct(85));
  odds.DetectOnFail := FxClamp(FxMulFrac(det, 130, 100), FxPct(10), FxPct(95));
  odds.Factors := PS('Cunning ') + FmtInt(a^.Guile) + ' vs ' + FmtInt(t^.Guile);
end;

procedure RunCovertOp(w: PWorld; actor, target: TNationId; op: TCovertOp;
                      thirdParty: TNationId; var rng: TRNG; var res: TCovertResult);
var
  a, t: PNation;
  odds: TCovertOdds;
  availMsg, fname: string;
  dmg, gained, loot: TFixed;
  lostT: TTroops;
  lostF: TFleetCount;
  priests: Word;
begin
  FillChar(res, SizeOf(res), 0);
  res.Op := op;
  if not CovertOpAvailable(w, actor, target, op, availMsg) then
  begin
    res.Msg := availMsg; Exit;
  end;
  a := w^.Nations[actor]; t := w^.Nations[target];
  EstimateCovertOdds(w, actor, target, op, odds);
  res.Cost := odds.Cost;
  if a^.Treasury < odds.Cost then
  begin
    res.Msg := PS('Need ') + FmtFx0(odds.Cost) + ' ' + NationCurrency(actor) + '.';
    Exit;
  end;
  if (actor = w^.Core.PlayerId) and (taCovert in w^.Core.TurnActions) then
  begin
    res.Msg := PS('Already mounted a covert operation this year.');
    Exit;
  end;
  Dec(a^.Treasury, odds.Cost);
  if actor = w^.Core.PlayerId then Include(w^.Core.TurnActions, taCovert);
  Include(res.Flags, cvAttempted);
  if rng.Fx01 < odds.SuccessChance then
  begin
    Include(res.Flags, cvSucceeded);
    if rng.Fx01 < odds.DetectOnSucc then Include(res.Flags, cvDiscovered);
  end
  else
  begin
    if rng.Fx01 < odds.DetectOnFail then Include(res.Flags, cvDiscovered);
  end;

  if cvSucceeded in res.Flags then
  begin
    case op of
      copSabForts: begin
        dmg := rng.UniformFx(FxI(10), FxI(18));
        t^.Fortifications := FxClamp(t^.Fortifications - dmg, FxI(10), FxI(100));
        res.Effect := PS('Undermined ') + NationShort(target) + PS('''s walls (-') +
                      FmtFx0(dmg) + PS(' Forts).');
      end;
      copSabFleet: begin
        lostF := TFleetCount(MaxI(1, Integer(FxRound(FxMul(FxI(t^.Fleet),
                                   rng.UniformFx(FxPct(15), FxPct(28)))))));
        if t^.Fleet > lostF then Dec(t^.Fleet, lostF) else t^.Fleet := 0;
        res.Effect := PS('Burned ') + FmtInt(lostF) + PS(' warships in ') +
                      NationShort(target) + PS('''s harbors.');
      end;
      copSabBarracks: begin
        lostT := MinL(t^.StandingTroops,
                      MaxL(100, FxRound(FxMul(FxI(t^.StandingTroops),
                                        rng.UniformFx(FxPct(4), FxPct(9))))));
        t^.StandingTroops := MaxL(0, t^.StandingTroops - lostT);
        RemoveTroopsProp(t, lostT);
        t^.ArmyTraining := FxClamp(t^.ArmyTraining - rng.UniformFx(FxI(6), FxI(11)),
                                   FxI(20), FxI(100));
        t^.GrainStores := FxMax(0, t^.GrainStores - rng.UniformFx(FxI(10), FxI(22)));
        res.Effect := PS('Sabotaged barracks of ') + NationShort(target) + PS(' (-') +
                      FmtComma(lostT) + PS(' troops).');
      end;
      copSabInfra: begin
        dmg := rng.UniformFx(FxPct(350), FxPct(650));
        t^.Greer.Capital := FxClamp(t^.Greer.Capital - dmg, FxI(12), FxI(160));
        SyncWorks(target, t^.Greer);
        t^.Stability := FxClamp(t^.Stability - rng.UniformFx(FxI(4), FxI(7)), 0, FxI(100));
        res.Effect := PS('Wrecked canals and granaries in ') + NationShort(target) +
                      PS(' (-') + FmtFx1(dmg) + PS(' Capital).');
      end;
      copFomentUnrest: begin
        t^.Stability := FxClamp(t^.Stability - rng.UniformFx(FxI(7), FxI(12)), 0, FxI(100));
        t^.SlaveUnrest := FxClamp(t^.SlaveUnrest + rng.UniformFx(FxI(8), FxI(15)), 0, FxI(100));
        res.Effect := PS('Stirred factional and servile unrest in ') + NationShort(target) + '.';
      end;
      copUndermineAlly: begin
        if thirdParty <> NAT_NONE then
        begin
          w^.AdjRelation(target, thirdParty, -26);
          if w^.IsAllied(target, thirdParty) then w^.SetAllyStrain(target, thirdParty, 4);
          res.Effect := PS('Poisoned ties between ') + NationShort(target) +
                        PS(' and ') + NationShort(thirdParty) + '.';
        end
        else res.Effect := PS('Stirred diplomatic mistrust.');
      end;
      copSpreadFaith: begin
        SpreadFaith(a, t, rng, gained, fname);
        res.Effect := PS('Missionaries won +') + FmtFx1(FxMulI(gained, 100)) + PS('% to ') +
                      fname + PS(' in ') + NationShort(target) + '.';
      end;
      copStrikeTemples: begin
        StrikeTemples(w, a, t, rng, priests, loot);
        res.Effect := PS('Raided shrines of ') + NationShort(target) + PS(': seized ') +
                      FmtFx0(loot) + PS(' coin and ') + FmtInt(priests) + PS(' priests.');
      end;
    end;
    res.Msg := PS('COVERT SUCCESS: ') + res.Effect;
  end
  else
    res.Msg := PS('COVERT FAILURE: Agents in ') + NationShort(target) + PS(' were thwarted.');

  if cvDiscovered in res.Flags then
  begin
    w^.AdjRelation(actor, target, -28);
    a^.Prestige := FxClamp(a^.Prestige - FxPct(250), 0, FxI(100));
    res.Fallout := PS('EXPOSED! ') + NationShort(target) + PS(' traced the plot back to ') +
                   NationShort(actor) + PS(' (-28 Relations).');
  end;
end;

function AdvanceClimate(w: PWorld; var rng: TRNG): string;
const
  Weights: array[0..4] of TFixed = (430, 205, 205, 133, 51);
var
  idx: Integer;
  np: TClimatePhase;
begin
  if w^.Core.ClimateYearsLeft > 0 then Dec(w^.Core.ClimateYearsLeft);
  if w^.Core.ClimateYearsLeft > 0 then begin AdvanceClimate := ''; Exit; end;
  idx := rng.WeightedIdxFx(Weights, 5);
  np := TClimatePhase(idx);
  w^.Core.ClimatePhase := np;
  if np = cliSevereDrought then w^.Core.ClimateYearsLeft := Byte(rng.Range(2, 3))
  else w^.Core.ClimateYearsLeft := Byte(rng.Range(3, 6));
  case np of
    cliTemperate:     AdvanceClimate := PS('Mild, temperate seasons settle across Kalyria.');
    cliWarmWet:       AdvanceClimate := PS('Soft rains usher in a Warm & Wet cycle across Kalyria.');
    cliDrySpell:      AdvanceClimate := PS('Scorching winds bring a Dry Spell across Kalyria!');
    cliCoolWet:       AdvanceClimate := PS('Fierce gales herald Cool & Stormy seasons on the Gulf.');
    cliSevereDrought: AdvanceClimate := PS('Harsh Drought grips the continent, shrinking rivers and harvests!');
  end;
end;

procedure RollRegionalWeather(n: PNation; w: PWorld; var rng: TRNG;
                              var wea: TWeatherKind; var mult: TFixed; var note: string);
var
  baseM, r: TFixed;
  lostF: TFleetCount;
begin
  note := '';
  case w^.Core.ClimatePhase of
    cliTemperate:     baseM := FX_ONE;
    cliWarmWet:       baseM := FxPct(110);
    cliDrySpell:      baseM := FxPct(86);
    cliCoolWet:       baseM := FxPct(91);
    cliSevereDrought: baseM := FxPct(78);
  end;
  r := rng.Fx01;
  case w^.Core.ClimatePhase of
    cliDrySpell, cliSevereDrought: begin
      if r < FxPct(30) then
      begin
        wea := weaSevereDrought; mult := FxMulFrac(baseM, 68, 100);
        note := PS('Severe drought parched the fields of ') + NationShort(n^.Id) + '.';
      end
      else if r < FxPct(65) then begin wea := weaDrySpell; mult := FxMulFrac(baseM, 85, 100); end
      else begin wea := weaNormal; mult := FxMulFrac(baseM, 98, 100); end;
    end;
    cliCoolWet: begin
      if (r < FxPct(20)) and n^.IsCoastal and (n^.Fleet > 4) then
      begin
        lostF := TFleetCount(MaxI(1, Integer(FxRound(FxMul(FxI(n^.Fleet),
                                   rng.UniformFx(FxPct(8), FxPct(16)))))));
        if n^.Fleet > lostF then Dec(n^.Fleet, lostF) else n^.Fleet := 0;
        wea := weaTempestuous; mult := FxMulFrac(baseM, 88, 100);
        note := PS('Autumn gales wrecked ') + FmtInt(lostF) + PS(' warships of ') +
                NationShort(n^.Id) + '.';
      end
      else if r < FxPct(45) then begin wea := weaStormy; mult := FxMulFrac(baseM, 84, 100); end
      else begin wea := weaNormal; mult := FxMulFrac(baseM, 95, 100); end;
    end;
    cliWarmWet: begin
      if r < FxPct(45) then begin wea := weaBountifulRains; mult := FxPct(114); end
      else if r < FxPct(60) then begin wea := weaHeavyFloods; mult := FxPct(86); end
      else begin wea := weaNormal; mult := FxPct(104); end;
    end;
  else
    if r < FxPct(18) then begin wea := weaBountifulRains; mult := FxPct(110); end
    else if r < FxPct(30) then begin wea := weaDrySpell; mult := FxPct(88); end
    else begin wea := weaNormal; mult := FX_ONE; end;
  end;
end;

procedure RollRandomEvents(n: PNation; w: PWorld; var rng: TRNG; var notes: TNoteList);
var
  r, cov, pChance, toll, lostPop, lossK: TFixed;
  deadRanks: TTroops;
  isP: Boolean;
begin
  if not n^.IsAlive then Exit;
  isP := n^.Id = w^.Core.PlayerId;
  cov := AqueductCoverage(n);
  pChance := FxPct(3) + FxMulFrac(FxMax(0, FxPct(70) - cov), 6, 100) -
             FxMulI(FxPM(8), n^.Tech.Philosophy);
  if (n^.PlagueCooldown = 0) and (rng.Fx01 < FxMax(FxPct(1), pChance)) then
  begin
    n^.PlagueCooldown := 6;
    toll := FxClamp(FxMul(rng.UniformFx(FxPct(3), FxPct(7)),
                          FxMax(FxPct(45), FX_ONE - FxMulI(FxPct(10), n^.Tech.Philosophy))),
                    FxPM(15), FxPct(8));
    lostPop := FxMul(n^.TotalPop, toll);
    n^.Smallholders := FxMax(FxI(40), FxMul(n^.Smallholders, FX_ONE - FxMulFrac(toll, 80, 100)));
    n^.UrbanFree := FxMax(FxI(20), FxMul(n^.UrbanFree, FX_ONE - FxMulFrac(toll, 125, 100)));
    n^.Slaves := FxMax(0, FxMul(n^.Slaves, FX_ONE - toll));
    deadRanks := PlagueInTheRanks(n, FxMulFrac(toll, 60, 100));
    n^.Stability := FxClamp(n^.Stability - FxI(5), 0, FxI(100));
    if isP then
      notes.Add(PS('PESTILENCE in ') + NationShort(n^.Id) + PS(': ') + FmtPopK(lostPop) +
                PS(' perished (and ') + FmtComma(deadRanks) + PS(' in the ranks).'));
    Exit;
  end;

  { Natural disasters, at the Go game's odds }
  r := rng.Fx01;
  if r < FxPM(45) then
  begin
    lossK := FxMin(FxMax(0, n^.Greer.Capital - FxI(12)), rng.UniformFx(FxI(3), FxPct(750)));
    Dec(n^.Greer.Capital, lossK);
    Inc(n^.Greer.Waste, lossK);
    SyncWorks(n^.Id, n^.Greer);
    n^.Fortifications := FxMax(FxI(10), n^.Fortifications - rng.UniformFx(FxI(6), FxI(14)));
    n^.Stability := FxClamp(n^.Stability - FxI(5), 0, FxI(100));
    if isP then
      notes.Add(PS('EARTHQUAKE! City walls cracked and ') + FmtFx1(lossK) +
                PS(' of public works fell to rubble (-5 Stability).'));
    Exit;
  end
  else if r < FxPM(90) then
  begin
    lossK := FxMin(FxMulFrac(FxMax(0, n^.GrainStores), 35, 100), rng.UniformFx(FxI(18), FxI(42)));
    Dec(n^.GrainStores, lossK);
    n^.Greer.SoilFertility := FxMax(FxI(15), n^.Greer.SoilFertility - FxI(3));
    if isP then
      notes.Add(PS('BLIGHT AND LOCUSTS devoured ') + FmtFx0(lossK) + PS('k of stored grain.'));
    Exit;
  end
  else if (r < FxPM(130)) and (not n^.IsIsland) then
  begin
    n^.Greer.SoilFertility := FxClamp(n^.Greer.SoilFertility + FxPct(850), FxI(15), FxI(120));
    if n^.Greer.Works[wkCanals] >= FxI(14) then
    begin
      n^.GrainStores := FxMax(0, n^.GrainStores - FxI(3));
      if isP then
        notes.Add(PS('GREAT FLOOD! Stout dikes held, and the river left rich silt on the fields.'));
    end
    else
    begin
      n^.GrainStores := FxMax(0, n^.GrainStores - FxI(15));
      lossK := FxMin(FxI(2), FxMax(0, n^.Greer.Capital - FxI(12)));
      Dec(n^.Greer.Capital, lossK);
      Inc(n^.Greer.Waste, lossK);
      SyncWorks(n^.Id, n^.Greer);
      if isP then
        notes.Add(PS('GREAT FLOOD! Dikes broke and grain was spoiled, but rich silt covers the fields.'));
    end;
    Exit;
  end;

  r := rng.Fx01;
  if r < FxPct(4) then
  begin
    Inc(n^.Treasury, FxI(45));
    if isP then
      notes.Add(PS('SILVER VEIN STRUCK! Rich new galleries yielded +45 ') +
                NationCurrency(n^.Id) + '.');
  end
  else if r < FxPct(7) then
  begin
    n^.Prestige := FxClamp(n^.Prestige + FxI(2), 0, FxI(100));
    if isP then
      notes.Add(PS('A renowned dramatist and philosopher drew visitors to ') +
                NationCapital(n^.Id) + PS(' (+2 Prestige).'));
  end;
end;

procedure SendGift(w: PWorld; fromN, toN: PNation; var gain, newRel: Integer);
begin
  Dec(fromN^.Treasury, FX_GIFT_COST);
  Inc(toN^.Treasury, FxMulFrac(FX_GIFT_COST, 80, 100));
  gain := 14;
  newRel := w^.AdjRelation(fromN^.Id, toN^.Id, gain);
end;

procedure EvaluatePeace(w: PWorld; player, target: TNationId; idem: TFixed; var ev: TPeaceEval);
var
  p, t: PNation;
  ratio, sc: TFixed;
begin
  FillChar(ev, SizeOf(ev), 0);
  p := w^.Nations[player]; t := w^.Nations[target];
  ratio := FxFrac(MaxL(500, p^.StandingTroops), MaxL(500, t^.StandingTroops));
  sc := FxMulI(ratio - FX_ONE, 35) + FxDivI(FxI(60) - t^.Stability, 2) +
        FxDivI(FxI(w^.Core.Relations[player, target]), 4) +
        FxI(LongInt(t^.FailedAttacks[player]) * 8);
  ev.WhiteScore := FxRound1(sc);
  ev.Score := FxRound1(sc + FxDivI(idem, 4));
  if ev.WhiteScore < FxI(10) then
    ev.RequiredIndem := FxI(FxRound(FxMax(FxI(30), FxMulI(FxI(10) - ev.WhiteScore, 4))));
  { They pay only if we have beaten them: they attacked and failed, or we hold their soldiers }
  if (ev.WhiteScore >= FxI(22)) and
     ((t^.FailedAttacks[player] > 0) or (w^.Core.MilPrisoners[player, target] > 0)) then
    ev.DemandIndem := FxI(FxRound(FxMin(FxMax(0, t^.Treasury) shr 1,
                      FxMax(FxI(45), FxMulFrac(ev.WhiteScore - FxI(10), 22, 10)))));
  if ev.WhiteScore >= FxI(10) then ev.Reasons := PS('They are ready for an honorable peace.')
  else ev.Reasons := PS('They demand concessions or stronger proof of arms.');
end;

procedure EvaluatePrisExch(w: PWorld; player, target: TNationId; mode: TExchMode; var ev: TPrisExchEval);
var
  p, t: PNation;
  myMil, theirMil: TTroops;
  myCiv, theirCiv, val: TFixed;
  myPr, theirPr: Word;
begin
  FillChar(ev, SizeOf(ev), 0);
  p := w^.Nations[player]; t := w^.Nations[target];
  myMil := w^.Core.MilPrisoners[target, player];
  myCiv := w^.Core.CivCaptives[target, player];
  myPr := w^.Core.CapPriests[target, player];
  theirMil := w^.Core.MilPrisoners[player, target];
  theirCiv := w^.Core.CivCaptives[player, target];
  theirPr := w^.Core.CapPriests[player, target];

  case mode of
    exMutual: begin
      if ((myMil = 0) and (myCiv < FxPct(5)) and (myPr = 0)) or
         ((theirMil = 0) and (theirCiv < FxPct(5)) and (theirPr = 0)) then
      begin ev.Reason := PS('Both sides must hold captives for a mutual swap.'); Exit; end;
      ev.Possible := True; ev.Accepted := True;
      ev.MilToPlayer := myMil; ev.CivToPlayer := myCiv; ev.PriestsToPlayer := myPr;
      ev.MilToTarget := theirMil; ev.CivToTarget := theirCiv; ev.PriestsToTarget := theirPr;
      ev.Reason := PS('Mutual exchange of all held captives.');
    end;
    exBuyBack: begin
      if (myMil = 0) and (myCiv < FxPct(5)) and (myPr = 0) then
      begin ev.Reason := PS('They hold none of our people.'); Exit; end;
      ev.Possible := True;
      ev.MilToPlayer := myMil; ev.CivToPlayer := myCiv; ev.PriestsToPlayer := myPr;
      val := FxMul(FxFrac(myMil, 1000), FX_SOLDIER_RANSOM) +
             FxMul(myCiv, FX_CIVILIAN_RANSOM) + FxMulI(FX_PRIEST_RANSOM, myPr);
      ev.PlayerPaysCoin := FxI(FxRound(FxMax(FxI(10), val)));
      ev.Accepted := p^.Treasury >= ev.PlayerPaysCoin;
      if ev.Accepted then ev.Reason := PS('Ransom accepted.')
      else ev.Reason := PS('Treasury cannot cover the ransom.');
    end;
    exSell: begin
      if (theirMil = 0) and (theirCiv < FxPct(5)) and (theirPr = 0) then
      begin ev.Reason := PS('We hold none of their people.'); Exit; end;
      ev.Possible := True;
      ev.MilToTarget := theirMil; ev.CivToTarget := theirCiv; ev.PriestsToTarget := theirPr;
      val := FxMul(FxFrac(theirMil, 1000), FX_SOLDIER_RANSOM) +
             FxMul(theirCiv, FX_CIVILIAN_RANSOM) + FxMulI(FX_PRIEST_RANSOM, theirPr);
      ev.RansomCoin := FxI(FxRound(FxMin(FxMulFrac(t^.Treasury, 70, 100), val)));
      ev.Accepted := ev.RansomCoin >= FxI(10);
      if ev.Accepted then ev.Reason := PS('They will pay silver for their captives.')
      else ev.Reason := PS('Their treasury is too bare to pay ransom.');
    end;
  end;
end;

function PrisonerExchangeAction(w: PWorld; target: TNationId; mode: TExchMode; var msg: string): Boolean;
var
  ev: TPrisExchEval;
  p, t: PNation;
  tot, toA, toC: TTroops;
begin
  p := w^.Nations[w^.Core.PlayerId]; t := w^.Nations[target];
  EvaluatePrisExch(w, p^.Id, target, mode, ev);
  if (not ev.Possible) or (not ev.Accepted) then
  begin
    msg := ev.Reason; PrisonerExchangeAction := False; Exit;
  end;
  if ev.PlayerPaysCoin > 0 then
  begin
    Dec(p^.Treasury, ev.PlayerPaysCoin);
    Inc(t^.Treasury, ev.PlayerPaysCoin);
  end;
  if ev.RansomCoin > 0 then
  begin
    t^.Treasury := FxMax(0, t^.Treasury - ev.RansomCoin);
    Inc(p^.Treasury, ev.RansomCoin);
  end;
  if ev.MilToPlayer > 0 then ReleaseMilPrisoners(w, target, p^.Id, ev.MilToPlayer, tot, toA, toC);
  if ev.CivToPlayer > 0 then ReleaseCivCaptives(w, target, p^.Id, ev.CivToPlayer);
  if ev.PriestsToPlayer > 0 then ReleaseCapPriests(w, target, p^.Id, ev.PriestsToPlayer);
  if ev.MilToTarget > 0 then ReleaseMilPrisoners(w, p^.Id, target, ev.MilToTarget, tot, toA, toC);
  if ev.CivToTarget > 0 then ReleaseCivCaptives(w, p^.Id, target, ev.CivToTarget);
  if ev.PriestsToTarget > 0 then ReleaseCapPriests(w, p^.Id, target, ev.PriestsToTarget);
  w^.AdjRelation(p^.Id, target, 6);
  msg := PS('Prisoner exchange concluded with ') + NationShort(target) + '.';
  PrisonerExchangeAction := True;
end;

function ConcludePeace(w: PWorld; p, tgt: PNation): string;
var
  ret: TReturnedPris;
begin
  w^.SetWar(p^.Id, tgt^.Id, False);
  w^.SetTruce(p^.Id, tgt^.Id, 5);
  EndCampaignsBetween(w, p^.Id, tgt^.Id, 0);
  ReturnAllPrisonersBetween(w, p^.Id, tgt^.Id, ret);
  w^.AdjRelation(p^.Id, tgt^.Id, 15);
  w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(p^.Id) +
                  PS(' and ') + NationShort(tgt^.Id) + PS(' concluded a 5-year peace.'));
  ConcludePeace := PS('Peace signed with ') + NationShort(tgt^.Id) +
                   PS(' (5-year truce; prisoners returned).');
end;

{ actKind: 1=Gift, 2=TradePact, 3=Alliance, 4=Peace, 5=DeclareWar, 6=BreakTrade, 7=BreakAlly,
  8=DemandPeaceTerms }
function DiplomacyAction(w: PWorld; target: TNationId; actKind: Integer;
                         idem: TFixed; var rng: TRNG; var msg: string): Boolean;
var
  p, t: PNation;
  gain, newRel: Integer;
  pev: TPeaceEval;
  wasWar: Boolean;
  notes: TNoteList;
begin
  p := w^.Nations[w^.Core.PlayerId]; t := w^.Nations[target];
  if (t = nil) or (not t^.IsAlive) then
  begin msg := PS('Realm not available.'); DiplomacyAction := False; Exit; end;
  case actKind of
    1: begin
      if target in w^.Core.GiftsSent then
      begin
        msg := PS('Our envoys have already taken gifts to ') + NationShort(target) + PS(' this year.');
        DiplomacyAction := False; Exit;
      end;
      if p^.Treasury < FX_GIFT_COST then
      begin
        msg := PS('Need ') + FmtFx0(FX_GIFT_COST) + ' ' + NationCurrency(p^.Id) + '.';
        DiplomacyAction := False; Exit;
      end;
      SendGift(w, p, t, gain, newRel);
      Include(w^.Core.GiftsSent, target);
      msg := PS('Gifts sent to ') + NationShort(target) + PS(' (relations now ') +
             FmtSigned(newRel) + ').';
      DiplomacyAction := True;
    end;
    2: begin
      if w^.AtWar(p^.Id, target) then
      begin msg := PS('They will not trade while we are at war.'); DiplomacyAction := False; Exit; end;
      if w^.HasTrade(p^.Id, target) then
      begin msg := PS('We already have a trade pact.'); DiplomacyAction := False; Exit; end;
      if (w^.Core.Relations[p^.Id, target] >= -5) or (t^.Friendliness >= 7) then
      begin
        w^.SetTrade(p^.Id, target, True);
        w^.AdjRelation(p^.Id, target, 10);
        msg := PS('Signed a Trade Pact with ') + NationShort(target) + '!';
        DiplomacyAction := True;
      end
      else
      begin
        msg := NationShort(target) + PS(' declined our trade overture (warm relations first).');
        DiplomacyAction := False;
      end;
    end;
    3: begin
      if w^.AtWar(p^.Id, target) then
      begin msg := PS('We cannot ally while at war.'); DiplomacyAction := False; Exit; end;
      if w^.IsAllied(p^.Id, target) then
      begin msg := PS('We are already allied.'); DiplomacyAction := False; Exit; end;
      if w^.Core.Relations[p^.Id, target] >= 35 then
      begin
        w^.SetAlliance(p^.Id, target, True);
        w^.AdjRelation(p^.Id, target, 12);
        w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(p^.Id) +
                        PS(' forged an alliance with ') + NationShort(target) + '.');
        msg := PS('Forged a Defensive Alliance with ') + NationShort(target) + '!';
        DiplomacyAction := True;
      end
      else
      begin
        msg := NationShort(target) + PS(' requires warmer ties (>= +35) for an alliance.');
        DiplomacyAction := False;
      end;
    end;
    4: begin
      if not w^.AtWar(p^.Id, target) then
      begin msg := PS('Not at war with ') + NationShort(target) + '.'; DiplomacyAction := False; Exit; end;
      if idem < 0 then
      begin msg := PS('Offer 0 coin or more.'); DiplomacyAction := False; Exit; end;
      if idem > p^.Treasury then
      begin msg := PS('Treasury lacks offered indemnity.'); DiplomacyAction := False; Exit; end;
      EvaluatePeace(w, p^.Id, target, idem, pev);
      if pev.Score >= FxI(10) then
      begin
        if idem > 0 then
        begin
          Dec(p^.Treasury, idem);
          Inc(t^.Treasury, idem);
        end;
        msg := ConcludePeace(w, p, t);
        DiplomacyAction := True;
      end
      else
      begin
        if pev.RequiredIndem > 0 then
          msg := NationShort(target) + PS(' rejected peace (need ~') +
                 FmtFx0(pev.RequiredIndem) + PS('c or stronger proof of arms).')
        else
          msg := NationShort(target) + PS(' rejected peace. ') + pev.Reasons;
        DiplomacyAction := False;
      end;
    end;
    5: begin
      if w^.AtWar(p^.Id, target) then
      begin msg := PS('Already at war.'); DiplomacyAction := False; Exit; end;
      if w^.TruceYears(p^.Id, target) > 0 then
      begin msg := TruceMsg(w, target); DiplomacyAction := False; Exit; end;
      notes.Init;
      EnsureWarState(w, p^.Id, target, wasWar, notes);
      notes.Clear;
      msg := PS('We have declared war on ') + NationShort(target) + '!';
      DiplomacyAction := True;
    end;
    6: begin
      if not w^.HasTrade(p^.Id, target) then
      begin msg := PS('We have no trade pact with them to end.'); DiplomacyAction := False; Exit; end;
      w^.SetTrade(p^.Id, target, False);
      w^.AdjRelation(p^.Id, target, -12);
      msg := PS('Ended Trade Pact with ') + NationShort(target) + '.';
      DiplomacyAction := True;
    end;
    7: begin
      if not w^.IsAllied(p^.Id, target) then
      begin msg := PS('We have no alliance with them to end.'); DiplomacyAction := False; Exit; end;
      w^.SetAlliance(p^.Id, target, False);
      w^.AdjRelation(p^.Id, target, -20);
      msg := PS('Dissolved Alliance with ') + NationShort(target) + '.';
      DiplomacyAction := True;
    end;
    8: begin
      if not w^.AtWar(p^.Id, target) then
      begin msg := PS('Not at war with ') + NationShort(target) + '.'; DiplomacyAction := False; Exit; end;
      EvaluatePeace(w, p^.Id, target, 0, pev);
      if pev.DemandIndem <= 0 then
      begin
        msg := NationShort(target) + PS(' is not beaten enough to pay for peace.');
        DiplomacyAction := False; Exit;
      end;
      Dec(t^.Treasury, pev.DemandIndem);
      Inc(p^.Treasury, pev.DemandIndem);
      p^.Prestige := FxClamp(p^.Prestige + FxI(6), 0, FxI(100));
      msg := ConcludePeace(w, p, t) + PS(' They paid ') + FmtFx0(pev.DemandIndem) + PS(' coin.');
      DiplomacyAction := True;
    end;
  else
    msg := PS('Unknown diplomatic action.');
    DiplomacyAction := False;
  end;
end;

procedure RunAIEnvoys(w: PWorld; n: PNation; var rng: TRNG;
                      prompt: TEnvoyPromptFn; var notes: TNoteList);
var
  p: PNation;
  pr: TEnvoyProposal;
begin
  p := w^.Nations[w^.Core.PlayerId];
  if (p = nil) or (not p^.IsAlive) or (n^.Id = p^.Id) or (not n^.IsAlive) then Exit;
  if @prompt = nil then Exit;

  { AI proposes trade to player }
  if (not w^.AtWar(n^.Id, p^.Id)) and (not w^.HasTrade(n^.Id, p^.Id)) and
     (w^.Core.Relations[n^.Id, p^.Id] >= 12) and EnvoyMayAsk(n, ekTrade, p^.Id, w^.Core.Year) and
     (rng.Fx01 < FxPct(16)) then
  begin
    pr.Kind := ekTrade; pr.FromNat := n^.Id;
    pr.Title := PS('Trade Overture from ') + NationShort(n^.Id);
    pr.Text := NationName(n^.Id) + PS(' proposes a bilateral Trade Pact across our routes.');
    pr.AcceptText := PS('Sign Trade Pact');
    pr.RefuseText := PS('Decline');
    if prompt(pr) then
    begin
      w^.SetTrade(n^.Id, p^.Id, True);
      w^.AdjRelation(n^.Id, p^.Id, 10);
      notes.Add(PS('Signed a Trade Pact with envoys of ') + NationShort(n^.Id) + '.');
    end
    else
      EnvoyRemember(n, ekTrade, p^.Id, w^.Core.Year + 5);
    Exit;
  end;

  { AI proposes alliance to player when relations are warm }
  if (not w^.AtWar(n^.Id, p^.Id)) and (not w^.IsAllied(n^.Id, p^.Id)) and
     (w^.Core.Relations[n^.Id, p^.Id] >= 38) and EnvoyMayAsk(n, ekAlliance, p^.Id, w^.Core.Year) and
     (rng.Fx01 < FxPct(14)) then
  begin
    pr.Kind := ekAlliance; pr.FromNat := n^.Id;
    pr.Title := PS('Alliance Embassy from ') + NationShort(n^.Id);
    pr.Text := NationName(n^.Id) + PS(' proposes a sworn Defensive Alliance between our realms.');
    pr.AcceptText := PS('Swear Alliance');
    pr.RefuseText := PS('Decline');
    if prompt(pr) then
    begin
      w^.SetAlliance(n^.Id, p^.Id, True);
      w^.AdjRelation(n^.Id, p^.Id, 12);
      w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(p^.Id) +
                      PS(' forged an alliance with ') + NationShort(n^.Id) + '.');
      notes.Add(PS('Forged a Defensive Alliance with envoys of ') + NationShort(n^.Id) + '.');
    end
    else
      EnvoyRemember(n, ekAlliance, p^.Id, w^.Core.Year + 6);
    Exit;
  end;

  { AI proposes peace to player if chastened or weak }
  if w^.AtWar(n^.Id, p^.Id) and EnvoyMayAsk(n, ekPeace, p^.Id, w^.Core.Year) and
     ((n^.FailedAttacks[p^.Id] >= 2) or (n^.StandingTroops < p^.StandingTroops div 2)) and
     (rng.Fx01 < FxPct(30)) then
  begin
    pr.Kind := ekPeace; pr.FromNat := n^.Id;
    pr.Title := PS('Peace Embassy from ') + NationShort(n^.Id);
    pr.Text := NationName(n^.Id) + PS(' offers a 5-year peace and mutual return of captives.');
    pr.AcceptText := PS('Conclude Peace');
    pr.RefuseText := PS('Fight On');
    if prompt(pr) then
      notes.Add(ConcludePeace(w, p, n))
    else
      EnvoyRemember(n, ekPeace, p^.Id, w^.Core.Year + 4);
  end;
end;

function RecruitTroops(n: PNation; amt: TTroops; var msg: string): Boolean;
var
  maxP: TTroops;
  coin, grain: TFixed;
begin
  maxP := MaxLevyPool(n);
  if amt <= 0 then begin msg := PS('Recruit amount must be positive.'); RecruitTroops := False; Exit; end;
  if amt > maxP - n^.StandingTroops then
  begin msg := PS('Cannot exceed levy ceiling of ') + FmtComma(maxP) + '.'; RecruitTroops := False; Exit; end;
  QuoteRecruitCost(n, amt, n^.ServiceTerm, coin, grain);
  if n^.Treasury < coin then
  begin msg := PS('Need ') + FmtFx0(coin) + ' ' + NationCurrency(n^.Id) + '.'; RecruitTroops := False; Exit; end;
  if n^.GrainStores < grain then
  begin msg := PS('Need ') + FmtFx1(grain) + PS('k grain.'); RecruitTroops := False; Exit; end;
  if not DrawCiviliansForTroops(n, amt, msg) then begin RecruitTroops := False; Exit; end;
  Dec(n^.Treasury, coin);
  Dec(n^.GrainStores, grain);
  Inc(n^.StandingTroops, amt);
  AddTroopsToCohorts(n, amt, n^.ServiceTerm, 0);
  if n^.ServiceTerm = stShortTerm then Inc(n^.ShortTermRaised, amt);
  n^.ArmyTraining := FxClamp(n^.ArmyTraining - FxMulI(FxFrac(amt, MaxL(1, n^.StandingTroops)), 8),
                             FxI(25), FxI(100));
  msg := PS('Levied ') + FmtComma(amt) + PS(' soldiers (-') + FmtFx0(coin) + PS(' coin, -') +
         FmtFx1(grain) + PS('k grain).');
  RecruitTroops := True;
end;

function DisbandTroops(n: PNation; w: PWorld; amt: TTroops; var msg: string): Boolean;
var
  deployed: TTroops;
begin
  deployed := n^.StandingTroops - HomeTroops(w, n^.Id);
  if amt <= 0 then
  begin msg := PS('Enter a positive number of soldiers.'); DisbandTroops := False; Exit; end;
  if n^.StandingTroops - amt < deployed then
  begin
    if deployed = 0 then msg := PS('We have only ') + FmtComma(n^.StandingTroops) + PS(' soldiers.')
    else msg := PS('Only ') + FmtComma(n^.StandingTroops - deployed) +
                PS(' soldiers are at home; the rest are on campaign.');
    DisbandTroops := False; Exit;
  end;
  ReconcileTroopCohorts(n);
  RemoveTroopsDisband(n, amt);
  Dec(n^.StandingTroops, amt);
  ReturnSoldiersToCivs(n, amt);
  msg := FmtComma(amt) + PS(' soldiers went home.');
  DisbandTroops := True;
end;

function SetServiceTerm(n: PNation; w: PWorld; term: TServiceTerm; var msg: string): Boolean;
begin
  if n^.ServiceTerm = term then
  begin msg := PS('Already under that service term.'); SetServiceTerm := False; Exit; end;
  if (w <> nil) and (taServiceTerm in w^.Core.TurnActions) then
  begin msg := PS('Service term edict already changed this year.'); SetServiceTerm := False; Exit; end;
  n^.ServiceTerm := term;
  if w <> nil then Include(w^.Core.TurnActions, taServiceTerm);
  msg := PS('Service term set to ') + ServiceTermName(term) + '.';
  SetServiceTerm := True;
end;

function RaiseMilitia(n: PNation; w: PWorld; obj: TObjective; amt: TTroops; var msg: string): Boolean;
var
  cap: TMilitiaCap;
  ratG: TFixed;
begin
  if not IsMilitiaEligibleObj(obj) then
  begin msg := PS('Militia can only be raised for homeland defense.'); RaiseMilitia := False; Exit; end;
  if nfMilitiaRaised in n^.Flags then
  begin msg := PS('Militia already called out this year.'); RaiseMilitia := False; Exit; end;
  EstimateMilitiaCap(n, obj, cap);
  if (amt < 200) or (amt > cap.MaxTroops) then
  begin msg := PS('Raise between 200 and ') + FmtComma(cap.MaxTroops) + PS(' militia.'); RaiseMilitia := False; Exit; end;
  if not DrawCiviliansForTroops(n, amt, msg) then begin RaiseMilitia := False; Exit; end;
  ratG := FxMin(n^.GrainStores, FxRound1(FxMulFrac(FxFrac(amt, 1000), 120, 100)));
  n^.GrainStores := FxMax(0, n^.GrainStores - ratG);
  n^.MilitiaTroops := amt;
  n^.MilitiaInitial := amt;
  Include(n^.Flags, nfMilitiaRaised);
  msg := PS('MILITIA CALLED OUT! Raised ') + FmtComma(amt) + PS(' home-defense citizens.');
  RaiseMilitia := True;
end;

procedure StandDownMilitia(n: PNation; var ret: TTroops; var note: string);
begin
  ret := n^.MilitiaTroops;
  if ret > 0 then ReturnSoldiersToCivs(n, ret);
  if ret > 0 then
    note := PS('Home militia stood down: ') + FmtComma(ret) + PS(' citizens returned home.')
  else if nfMilitiaRaised in n^.Flags then
    note := PS('The emergency home militia perished in defense of the realm.')
  else note := '';
  n^.MilitiaTroops := 0;
  n^.MilitiaInitial := 0;
  Exclude(n^.Flags, nfMilitiaRaised);
end;

function GranaryBuildCost(n: PNation; w: PWorld; var impTimber: Boolean): TFixed;
var
  exG, exC: TFixed;
  hasT, hasO: Boolean;
begin
  impTimber := False;
  if n^.Greer.Forests >= FxI(16) then
  begin
    GranaryBuildCost := FX_GRANARY_COIN;
    Exit;
  end;
  impTimber := True;
  TradeEndowmentBonuses(n, w, exG, exC, hasT, hasO);
  if hasT then GranaryBuildCost := FX_GRANARY_COIN + FxI(12)
  else GranaryBuildCost := FX_GRANARY_COIN + FxI(25);
end;

function BuildGranaries(n: PNation; w: PWorld; var msg: string): Boolean;
var
  cost: TFixed;
  impT: Boolean;
begin
  if n^.Granaries >= MaxDedicatedGranaries then
  begin msg := PS('Maximum granary complexes already built.'); BuildGranaries := False; Exit; end;
  cost := GranaryBuildCost(n, w, impT);
  if not SpendTurnAction(w, n, taGranary, cost,
                         PS('Already built a granary complex this year.'), msg) then
  begin BuildGranaries := False; Exit; end;
  if not impT then n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - FX_GRANARY_TIMBER);
  Inc(n^.Granaries);
  if impT then
    msg := PS('Granary built (-') + FmtFx0(cost) + PS('c, timber imported; cap ') +
           FmtFx0(n^.GranaryCapacity) + 'k).'
  else
    msg := PS('Granary built (-55c; room for ') + FmtFx0(n^.GranaryCapacity) + 'k).';
  BuildGranaries := True;
end;

function InvestInAgri(n: PNation; w: PWorld; var msg: string): Boolean;
begin
  if not SpendTurnAction(w, n, taAgriInvest, FxI(50),
                         PS('Already funded land reclamation this year.'), msg) then
  begin InvestInAgri := False; Exit; end;
  n^.Greer.SoilFertility := FxClamp(n^.Greer.SoilFertility + FxPct(450), FxI(15), FxI(120));
  msg := PS('Fields improved (-50 coin, soil +4.5).');
  InvestInAgri := True;
end;

function HoldFestival(n: PNation; w: PWorld; var msg: string): Boolean;
begin
  if not SpendTurnAction(w, n, taFestival, FxI(35),
                         PS('Civic games already held this year.'), msg) then
  begin HoldFestival := False; Exit; end;
  n^.Stability := FxClamp(n^.Stability + FxPct(550), 0, FxI(100));
  n^.Prestige := FxClamp(n^.Prestige + FxPct(120), 0, FxI(100));
  msg := PS('Festival held (-35 coin, stability +5.5).');
  HoldFestival := True;
end;

function BuildWarships(n: PNation; cnt: Integer; w: PWorld; var msg: string): Boolean;
var
  coin, timb: TFixed;
begin
  if (not n^.IsCoastal) or (cnt <= 0) then
  begin msg := PS('Enter a positive ship count for a coastal realm.'); BuildWarships := False; Exit; end;
  coin := FxI(LongInt(cnt) * 14);
  timb := FxMulI(FxPct(45), cnt);
  if n^.Treasury < coin then
  begin
    msg := PS('Building ') + FmtInt(cnt) + PS(' warships requires ') + FmtFx0(coin) + ' ' +
           NationCurrency(n^.Id) + '.';
    BuildWarships := False; Exit;
  end;
  Dec(n^.Treasury, coin);
  n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - timb);
  Inc(n^.Fleet, TFleetCount(cnt));
  msg := PS('Launched ') + FmtInt(cnt) + PS(' warships (-') + FmtFx0(coin) + PS(' coin).');
  BuildWarships := True;
end;

function StrengthenForts(n: PNation; w: PWorld; var msg: string): Boolean;
begin
  if n^.Fortifications >= FxI(95) then
  begin msg := PS('Fortifications are already near maximum strength.'); StrengthenForts := False; Exit; end;
  if not SpendTurnAction(w, n, taForts, FxI(55),
                         PS('Already strengthened fortifications this year.'), msg) then
  begin StrengthenForts := False; Exit; end;
  n^.Fortifications := FxClamp(n^.Fortifications + FxPct(750), FxI(10), FxI(98));
  msg := PS('Walls strengthened (-55 coin, forts now ') +
         FmtFx0(n^.Fortifications) + ').';
  StrengthenForts := True;
end;

function StartMilReform(n: PNation; targetDoc: TDoctrineId; var msg: string): Boolean;
var
  upfront: TFixed;
begin
  if (targetDoc < 0) or (targetDoc >= DOCTRINE_COUNT) or (targetDoc = n^.Doctrine) then
  begin msg := PS('Choose a different military doctrine.'); StartMilReform := False; Exit; end;
  if n^.ReformTarget <> DOC_NONE then
  begin msg := PS('A military reform is already underway.'); StartMilReform := False; Exit; end;
  upfront := FxI(FxRound(DocSpecs[targetDoc].ReformCost shr 2));
  if n^.Treasury < upfront then
  begin
    msg := PS('Need ') + FmtFx0(upfront) + ' ' + NationCurrency(n^.Id) + PS(' upfront.');
    StartMilReform := False; Exit;
  end;
  Dec(n^.Treasury, upfront);
  n^.ReformTarget := targetDoc;
  n^.ReformYearsLeft := DocSpecs[targetDoc].ReformYears;
  msg := DocShort(targetDoc) + PS(' reform begun: ') + FmtInt(n^.ReformYearsLeft) + PS(' years.');
  StartMilReform := True;
end;

function AppointGeneral(n: PNation; idx: Integer; var msg: string): Boolean;
var
  nm, tr: string;
  cp: Byte;
begin
  if (idx < 0) or (idx > 4) then begin msg := PS('Invalid candidate.'); AppointGeneral := False; Exit; end;
  if n^.Treasury < FxI(45) then
  begin msg := PS('Appointing a new general costs 45 coin.'); AppointGeneral := False; Exit; end;
  GetCandidateGeneral(idx, nm, tr, cp);
  Dec(n^.Treasury, FxI(45));
  n^.General.Off.Name := nm; n^.General.Trait := tr; n^.General.Off.Competence := cp;
  n^.General.Off.Loyalty := FxI(78); n^.General.Off.YearsInPost := 0;
  n^.General.BattlesWon := 0; n^.General.BattlesLost := 0;
  msg := nm + PS(' takes command.');
  AppointGeneral := True;
end;

function AppointDeputy(n: PNation; idx: Integer; var msg: string): Boolean;
var
  nm, pr: string;
  cp: Byte;
begin
  if (idx < 0) or (idx > 4) then begin msg := PS('Invalid candidate.'); AppointDeputy := False; Exit; end;
  if n^.Treasury < FxI(45) then
  begin msg := PS('Appointing a new deputy costs 45 coin.'); AppointDeputy := False; Exit; end;
  GetCandidateDeputy(idx, nm, pr, cp);
  Dec(n^.Treasury, FxI(45));
  n^.Deputy.Off.Name := nm; n^.Deputy.Personality := pr; n^.Deputy.Off.Competence := cp;
  n^.Deputy.Off.Loyalty := FxI(78); n^.Deputy.Off.YearsInPost := 0;
  msg := nm + PS(' is now deputy.');
  AppointDeputy := True;
end;

end.
