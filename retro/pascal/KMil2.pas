{$I KDefs.inc}
unit KMil2;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KModels, KRelig, KMil1;

function IsMilitiaForce(const side: TBattleSide): Boolean;
function CanUseChariotShock(const side: TBattleSide): Boolean;
function IsMuddyWeather(w: TWeatherKind): Boolean;
function IsHotWeather(w: TWeatherKind): Boolean;
function DoctrineTacticFit(doc: TDoctrineId; tac: TTactic): TFixed;
function ChooseGeneralTactic(const me, enemy: TBattleSide; roundNum: Integer;
                             var rng: TRNG; hasPrev: Boolean): TTactic;
procedure AdviseBattleTactic(const me, enemy: TBattleSide; roundNum: Integer;
                             var recTac: TTactic; var reason: string);
procedure ResolveBattle(w: PWorld; const ev: TBattleEvent; var rng: TRNG;
                        playerVisits: Boolean; tacticChooser: TTacticChooserFn;
                        preBrief: TPreBriefFn; roundRep: TBattleRoundFn;
                        var res: TBattleResult);

implementation

function IsMilitiaForce(const side: TBattleSide): Boolean;
begin
  IsMilitiaForce := (side.MilitiaTroops > 0) and (side.MilitiaTroops > side.RegularTroops);
end;

function CanUseChariotShock(const side: TBattleSide): Boolean;
begin
  CanUseChariotShock := (not IsMilitiaForce(side)) and (side.Chariots >= 5) and
                        (not (side.Terrain in [terPass, terSiege]));
end;

function IsMuddyWeather(w: TWeatherKind): Boolean;
begin
  IsMuddyWeather := w in [weaHeavyFloods, weaTempestuous, weaStormy, weaBountifulRains];
end;

function IsHotWeather(w: TWeatherKind): Boolean;
begin
  IsHotWeather := w in [weaSevereDrought, weaDrySpell];
end;

function EffectiveCohesion(const side: TBattleSide): TFixed;
begin
  if side.Cohesion <= 0 then EffectiveCohesion := FxI(100)
  else EffectiveCohesion := FxClamp(side.Cohesion, FxI(10), FxI(100));
end;

function DoctrineTacticFit(doc: TDoctrineId; tac: TTactic): TFixed;
var
  d: TDocSpec;
begin
  d := DocSpecs[doc];
  case tac of
    tacPhalanx:      DoctrineTacticFit := FxMulFrac(d.HeavyInf - FX_ONE, 45, 100);
    tacFlankCav:     DoctrineTacticFit := FxMulFrac(d.Cavalry - FX_ONE, 45, 100);
    tacSkirmish:     DoctrineTacticFit := FxMulFrac(d.LightInf - FX_ONE, 45, 100);
    tacShieldWall:   DoctrineTacticFit := FxMulFrac(d.HeavyInf - FX_ONE, 30, 100);
    tacFeignedRet:   DoctrineTacticFit := FxMulFrac(d.LightInf + d.Cavalry - FxI(2), 22, 100);
    tacAmbush:       DoctrineTacticFit := FxMulFrac(d.LightInf - FX_ONE, 40, 100);
    tacChariotShock: DoctrineTacticFit := FxMulFrac(d.Cavalry - FX_ONE, 35, 100);
  else DoctrineTacticFit := 0;
  end;
end;

procedure ScoreTactics(const me, enemy: TBattleSide; var scores: array of TFixed);
var
  t: TTactic;
  s: TFixed;
begin
  for t := tacPhalanx to tacChariotShock do scores[Ord(t)] := -FxI(999);
  if IsMilitiaForce(me) then
  begin
    scores[Ord(tacSkirmish)] := FX_ONE + DoctrineTacticFit(me.Doc, tacSkirmish);
    scores[Ord(tacAmbush)] := FxPct(110) + DoctrineTacticFit(me.Doc, tacAmbush);
    if me.Terrain in [terHills, terPass] then
      Inc(scores[Ord(tacAmbush)], FxPct(35));
    Exit;
  end;
  for t := tacPhalanx to tacFeignedRet do
  begin
    s := FX_ONE + DoctrineTacticFit(me.Doc, t);
    if (t = tacFlankCav) and (me.Terrain = terPlain) then Inc(s, FxPct(28));
    if (t = tacFlankCav) and (me.FastCav >= 400) then Inc(s, FxPct(20));
    if (t = tacFlankCav) and (me.Terrain in [terPass, terSiege]) then Dec(s, FxPct(35));
    if (t = tacShieldWall) and (me.IsDefender or (me.Terrain in [terPass, terHills, terRiver])) then
      Inc(s, FxPct(28));
    if (t = tacPhalanx) and (me.Terrain in [terPlain, terPass]) then Inc(s, FxPct(16));
    if (t = tacFeignedRet) and (me.Training < FxI(62)) then Dec(s, FxPct(45));
    if (t = tacSkirmish) and (me.Terrain in [terHills, terCoastal]) then Inc(s, FxPct(18));
    if me.CmdTrait = 'Aggressive' then
    begin
      if t in [tacPhalanx, tacFlankCav] then Inc(s, FxPct(14));
    end
    else if me.CmdTrait = 'Cautious' then
    begin
      if t in [tacShieldWall, tacSkirmish] then Inc(s, FxPct(16));
    end;
    scores[Ord(t)] := s;
  end;
  if CanUseChariotShock(me) then
  begin
    s := FxPct(115) + DoctrineTacticFit(me.Doc, tacChariotShock);
    if me.Terrain = terPlain then Inc(s, FxPct(35)) else Dec(s, FxPct(25));
    if IsMuddyWeather(me.Weather) then Dec(s, FxPct(55));
    scores[Ord(tacChariotShock)] := s;
  end;
end;

function ChooseGeneralTactic(const me, enemy: TBattleSide; roundNum: Integer;
                             var rng: TRNG; hasPrev: Boolean): TTactic;
var
  scores: array[0..TACTIC_COUNT - 1] of TFixed;
  t, bestT: TTactic;
  bestS, noise: TFixed;
begin
  if (roundNum >= 2) and (me.Morale < FxI(26)) and (me.Troops < enemy.Troops div 2) then
  begin
    ChooseGeneralTactic := tacWithdraw;
    Exit;
  end;
  ScoreTactics(me, enemy, scores);
  bestT := tacPhalanx;
  if IsMilitiaForce(me) then bestT := tacSkirmish;
  bestS := -FxI(999);
  for t := tacPhalanx to tacChariotShock do
  begin
    if scores[Ord(t)] <= -FxI(900) then Continue;
    noise := FxMul(rng.UniformFx(-FxPct(14), FxPct(14)),
                   FxPct(120) - FxMulI(FxPct(8), me.CmdSkill));
    if scores[Ord(t)] + noise > bestS then
    begin
      bestS := scores[Ord(t)] + noise;
      bestT := t;
    end;
  end;
  ChooseGeneralTactic := bestT;
end;

procedure AdviseBattleTactic(const me, enemy: TBattleSide; roundNum: Integer;
                             var recTac: TTactic; var reason: string);
var
  scores: array[0..TACTIC_COUNT - 1] of TFixed;
  t, bestT: TTactic;
  bestS: TFixed;
begin
  ScoreTactics(me, enemy, scores);
  bestT := tacPhalanx;
  if IsMilitiaForce(me) then bestT := tacSkirmish;
  bestS := -FxI(999);
  for t := tacPhalanx to tacChariotShock do
    if scores[Ord(t)] > bestS then
    begin
      bestS := scores[Ord(t)];
      bestT := t;
    end;
  recTac := bestT;
  reason := PS('Best fit for ') + TerrainName(me.Terrain) + PS(' terrain and our ') +
            DocName(me.Doc) + PS(' doctrine.');
end;

{ Returns side power scaled by 1/100th of troops (overflow-safe in Q21.10) }
function SidePower(const s: TBattleSide; tac: TTactic; vetBon, wallFact: TFixed): TFixed;
var
  d: TDocSpec;
  effTroops, regShare, milShare, baseQ, terB, tacFit, fortB: TFixed;
  supM, cohM, fatM, mountedB, cmdB, p: TFixed;
begin
  if s.Troops <= 0 then begin SidePower := 0; Exit; end;
  d := DocSpecs[s.Doc];
  milShare := FxClamp(FxFrac(s.MilitiaTroops, s.Troops), 0, FX_ONE);
  regShare := FX_ONE - milShare;
  effTroops := FxMul(FxFrac(s.Troops, 100),
                     regShare + FxMul(milShare, FxMax(FxPct(35), s.MilitiaEff)));
  baseQ := FxMul(FxPct(60) + FxMulFrac(FxDivI(s.Training, 100), 55, 100), FX_ONE + vetBon);
  terB := FX_ONE + d.TerBonus[s.Terrain];
  tacFit := FX_ONE + DoctrineTacticFit(s.Doc, tac);
  fortB := FX_ONE;
  if s.IsDefender and (s.Forts > 0) then
  begin
    if s.Terrain = terSiege then
      fortB := FX_ONE + FxMul(FxMulFrac(FxDivI(s.Forts, 100), 42, 100), wallFact)
    else
      fortB := FX_ONE + FxMul(FxMulFrac(FxDivI(s.Forts, 100), 16, 100), wallFact);
  end;
  supM := FxClamp(FxPct(65) + FxMulFrac(FxDivI(s.Supply, 100), 35, 100), FxPct(55), FxPct(105));
  cohM := FxPct(72) + FxMulFrac(FxDivI(EffectiveCohesion(s), 100), 28, 100);
  fatM := FxMax(FxPct(68), FX_ONE - FxMulFrac(s.Fatigue, 4, 1000));
  cmdB := FX_ONE + FxMulI(FxPM(25), Integer(s.CmdSkill) - 5);
  if s.RulerCmd then Inc(cmdB, FxPct(5));
  mountedB := FX_ONE + FxMin(FxPct(28),
                             FxMulFrac(FxFrac(s.FastCav, MaxL(1000, s.Troops)), 45, 100));
  if (s.Chariots > 0) and (not (s.Terrain in [terPass, terSiege])) then
  begin
    if (tac = tacChariotShock) and (s.Terrain = terPlain) and (not IsMuddyWeather(s.Weather)) then
      Inc(mountedB, FxMin(FxPct(32), FxMulI(FxPM(11), s.Chariots)))
    else
      Inc(mountedB, FxMin(FxPct(14), FxMulI(FxPM(4), s.Chariots)));
  end;
  p := FxMul(effTroops, baseQ);
  p := FxMul(p, terB);
  p := FxMul(p, tacFit);
  p := FxMul(p, fortB);
  p := FxMul(p, supM);
  p := FxMul(p, cohM);
  p := FxMul(p, fatM);
  p := FxMul(p, cmdB);
  SidePower := FxMul(p, mountedB);
end;

procedure ResolveBattle(w: PWorld; const ev: TBattleEvent; var rng: TRNG;
                        playerVisits: Boolean; tacticChooser: TTacticChooserFn;
                        preBrief: TPreBriefFn; roundRep: TBattleRoundFn;
                        var res: TBattleResult);
var
  atkN, dfnN: PNation;
  atkS, dfnS: TBattleSide;
  atkVet, dfnVet, wallF, atkNav, dfnNav, atkP, dfnP, matchup, ratio, sqR: TFixed;
  atkLossR, dfnLossR, atkMorDrop, dfnMorDrop: TFixed;
  atkTac, dfnTac: TTactic;
  rd, maxRd: Integer;
  atkCas, dfnCas, atkCap, dfnCap, milCas, milCap: TTroops;
  atkFLoss, dfnFLoss: TFleetCount;
  rep, prevRep: TBattleRoundRep;
  playerCtrl, pInv, pAtk, pHere: Boolean;
  edgeTxt, extraTxt: string;
begin
  FillChar(res, SizeOf(res), 0);
  res.Attacker := ev.Attacker;
  res.Defender := ev.Defender;
  res.Terrain := ev.Terrain;
  res.Weather := ev.Weather;
  pInv := bfPlayerInvolved in ev.Flags;
  pAtk := bfPlayerIsAtk in ev.Flags;
  pHere := bfPlayerHere in ev.Flags;
  if bfMeeting in ev.Flags then Include(res.Flags, brMeeting);
  if playerVisits and (not pHere) then Include(res.Flags, brVisitedLate);

  atkN := w^.Nations[ev.Attacker];
  dfnN := w^.Nations[ev.Defender];
  atkVet := VeteranCombatBonus(atkN);
  dfnVet := VeteranCombatBonus(dfnN);
  res.AtkVetBonus := atkVet;
  res.DfnVetBonus := dfnVet;
  wallF := ev.WallsBetrayed;
  if wallF = 0 then wallF := FX_ONE;

  { Setup battle sides }
  FillChar(atkS, SizeOf(atkS), 0);
  atkS.Nat := atkN^.Id; atkS.Name := NationShort(atkN^.Id); atkS.Doc := atkN^.Doctrine;
  atkS.Troops := ev.AtkTroops; atkS.InitialTroops := ev.AtkTroops; atkS.RegularTroops := ev.AtkTroops;
  atkS.Sick := ev.AtkSick; atkS.FastCav := ev.AtkCav; atkS.Chariots := ev.AtkChariots;
  atkS.Fleet := ev.AtkFleet;
  atkS.Training := atkN^.ArmyTraining;
  atkS.Morale := FxClamp(FxI(74) + ReligiousBattleMoraleBonus(atkN, dfnN) +
                         FxMulFrac(atkN^.Stability - FxI(60), 15, 100), FxI(35), FxI(98));
  atkS.Cohesion := FxI(95);
  atkS.CmdSkill := atkN^.General.Off.Competence;
  atkS.CmdTrait := atkN^.General.Trait;
  atkS.CmdName := atkN^.General.Off.Name;
  atkS.RulerCmd := pAtk and (pHere or playerVisits);
  atkS.Supply := ev.AtkSupply; if atkS.Supply <= 0 then atkS.Supply := FxI(85);
  atkS.Terrain := ev.Terrain; atkS.Weather := ev.Weather; atkS.IsDefender := False;

  FillChar(dfnS, SizeOf(dfnS), 0);
  dfnS.Nat := dfnN^.Id; dfnS.Name := NationShort(dfnN^.Id); dfnS.Doc := dfnN^.Doctrine;
  dfnS.RegularTroops := ev.DfnTroops;
  dfnS.MilitiaTroops := ev.DfnMilitia;
  dfnS.Troops := ev.DfnTroops + ev.DfnMilitia;
  dfnS.InitialTroops := dfnS.Troops;
  dfnS.Sick := ev.DfnSick; dfnS.FastCav := ev.DfnCav; dfnS.Chariots := ev.DfnChariots;
  dfnS.Fleet := ev.DfnFleet;
  dfnS.MilitiaTrain := FxI(42); dfnS.MilitiaEff := FxPct(68);
  if dfnN^.Doctrine = DOC_FRONTIER then
  begin
    dfnS.MilitiaTrain := FxI(52); dfnS.MilitiaEff := FxPct(82);
  end;
  dfnS.Training := dfnN^.ArmyTraining;
  dfnS.Morale := FxClamp(FxI(78) + ReligiousBattleMoraleBonus(dfnN, atkN) +
                         FxMulFrac(dfnN^.Stability - FxI(60), 15, 100), FxI(40), FxI(99));
  if dfnS.MilitiaTroops > 0 then dfnS.Morale := FxMax(dfnS.Morale, atkS.Morale + FxI(4));
  dfnS.Cohesion := FxI(95);
  dfnS.CmdSkill := dfnN^.General.Off.Competence;
  dfnS.CmdTrait := dfnN^.General.Trait;
  dfnS.CmdName := dfnN^.General.Off.Name;
  dfnS.RulerCmd := (not pAtk) and pInv and (pHere or playerVisits);
  dfnS.Forts := dfnN^.Fortifications;
  dfnS.Supply := ev.DfnSupply; if dfnS.Supply <= 0 then dfnS.Supply := FxI(95);
  dfnS.Terrain := ev.Terrain; dfnS.Weather := ev.Weather; dfnS.IsDefender := True;

  res.AtkInitial := atkS.InitialTroops;
  res.DfnInitial := dfnS.InitialTroops;
  res.DfnMilitiaInit := dfnS.MilitiaTroops;
  res.AtkSick := ev.AtkSick;
  res.DfnSick := ev.DfnSick;

  { Naval clash if coastal/sea with both fleets }
  if (atkS.Fleet > 0) and (dfnS.Fleet > 0) and (ev.Terrain = terCoastal) then
  begin
    atkNav := FxMul(FxMul(FxI(atkS.Fleet), DocSpecs[atkS.Doc].Naval),
                    rng.UniformFx(FxPct(85), FxPct(115)));
    dfnNav := FxMul(FxMul(FxI(dfnS.Fleet), DocSpecs[dfnS.Doc].Naval),
                    rng.UniformFx(FxPct(85), FxPct(115)));
    if atkNav >= dfnNav then
    begin
      atkFLoss := TFleetCount(MaxI(1, Integer(FxMulFrac(atkS.Fleet, 10, 100))));
      dfnFLoss := TFleetCount(MaxI(1, Integer(FxMulFrac(dfnS.Fleet, 24, 100))));
      atkS.Morale := FxClamp(atkS.Morale + FxI(5), FxI(20), FxI(100));
      res.NavalReport := PS('Naval clash: ') + atkS.Name + PS(' won the waters (sank ') +
                         FmtInt(dfnFLoss) + PS(', lost ') + FmtInt(atkFLoss) + ').';
    end
    else
    begin
      atkFLoss := TFleetCount(MaxI(1, Integer(FxMulFrac(atkS.Fleet, 24, 100))));
      dfnFLoss := TFleetCount(MaxI(1, Integer(FxMulFrac(dfnS.Fleet, 10, 100))));
      atkS.Morale := FxClamp(atkS.Morale - FxI(6), FxI(20), FxI(100));
      dfnS.Morale := FxClamp(dfnS.Morale + FxI(5), FxI(20), FxI(100));
      res.NavalReport := PS('Naval clash: ') + dfnS.Name + PS(' contested the landing (sank ') +
                         FmtInt(atkFLoss) + PS(', lost ') + FmtInt(dfnFLoss) + ').';
    end;
    res.AtkFleetLoss := TFleetCount(MinI(atkS.Fleet, atkFLoss));
    res.DfnFleetLoss := TFleetCount(MinI(dfnS.Fleet, dfnFLoss));
    Dec(atkS.Fleet, res.AtkFleetLoss);
    Dec(dfnS.Fleet, res.DfnFleetLoss);
  end;

  res.ModSummary := PS('Ground: ') + TerrainName(ev.Terrain) + PS(' | Weather: ') +
                    WeatherName(ev.Weather) + PS(' | Vet +') +
                    FmtFx0(FxMulI(atkVet, 100)) + '% vs +' + FmtFx0(FxMulI(dfnVet, 100)) + '%';
  if pInv and (@preBrief <> nil) then
    preBrief(res.ModSummary, res.NavalReport);

  { Up to 5 tactical battle rounds }
  maxRd := 5;
  FillChar(prevRep, SizeOf(prevRep), 0);
  for rd := 1 to maxRd do
  begin
    if (atkS.Troops <= 0) or (dfnS.Troops <= 0) then Break;
    if (atkS.Morale < FxI(18)) or (dfnS.Morale < FxI(18)) then Break;

    playerCtrl := pInv and (@tacticChooser <> nil) and
                  (pHere or (playerVisits and (rd >= 2)));

    if playerCtrl and pAtk then
      atkTac := tacticChooser(atkS, dfnS, rd, prevRep, rd > 1)
    else
      atkTac := ChooseGeneralTactic(atkS, dfnS, rd, rng, rd > 1);

    if playerCtrl and (not pAtk) then
      dfnTac := tacticChooser(dfnS, atkS, rd, prevRep, rd > 1)
    else
      dfnTac := ChooseGeneralTactic(dfnS, atkS, rd, rng, rd > 1);

    FillChar(rep, SizeOf(rep), 0);
    rep.RoundNum := Byte(rd);
    rep.AtkTactic := atkTac;
    rep.DfnTactic := dfnTac;
    rep.CmdControlled := not playerCtrl;
    rep.AtkReady := atkS.Troops;
    rep.DfnReady := dfnS.Troops;
    rep.AtkMoraleWas := atkS.Morale;
    rep.DfnMoraleWas := dfnS.Morale;

    if (atkTac = tacWithdraw) or (dfnTac = tacWithdraw) then
    begin
      if atkTac = tacWithdraw then
      begin
        atkCas := MinL(atkS.Troops, FxMulFrac(atkS.Troops, 5, 100));
        dfnCas := MinL(dfnS.Troops, FxMulFrac(dfnS.Troops, 2, 100));
        atkS.Morale := FxI(10);
        rep.Narrative := atkS.Name + PS(' broke off in an orderly withdrawal.');
      end
      else
      begin
        dfnCas := MinL(dfnS.Troops, FxMulFrac(dfnS.Troops, 5, 100));
        atkCas := MinL(atkS.Troops, FxMulFrac(atkS.Troops, 2, 100));
        dfnS.Morale := FxI(10);
        rep.Narrative := dfnS.Name + PS(' withdrew from the field in good order.');
      end;
      atkS.Troops := MaxL(0, atkS.Troops - atkCas);
      dfnS.Troops := MaxL(0, dfnS.Troops - dfnCas);
      Inc(res.AtkLosses, atkCas);
      Inc(res.DfnLosses, dfnCas);
      rep.AtkCas := atkCas; rep.DfnCas := dfnCas;
      rep.AtkMorale := atkS.Morale; rep.DfnMorale := dfnS.Morale;
      if res.RoundCount < MAX_ROUNDS then
      begin
        res.Rounds[res.RoundCount] := rep;
        Inc(res.RoundCount);
      end;
      res.RoundsFought := Byte(rd);
      if pInv and (@roundRep <> nil) then roundRep(atkS, dfnS, rep, pAtk);
      Break;
    end;

    atkP := FxMul(SidePower(atkS, atkTac, atkVet, FX_ONE),
                  rng.UniformFx(FxPct(88), FxPct(112)));
    dfnP := FxMul(SidePower(dfnS, dfnTac, dfnVet, wallF),
                  rng.UniformFx(FxPct(88), FxPct(112)));
    matchup := FxPct(TacticMatchupPct[atkTac, dfnTac]);
    atkP := FxMul(atkP, FX_ONE + matchup);
    dfnP := FxMul(dfnP, FX_ONE - FxMulFrac(matchup, 85, 100));
    if dfnP <= 10 then ratio := FxI(4)
    else ratio := FxClamp(FxDiv(atkP, dfnP), FxPct(25), FxI(4));

    sqR := FxSqrt(ratio);
    if sqR < 64 then sqR := 64;
    atkLossR := FxClamp(FxDiv(FxPM(85), sqR), FxPM(25), FxPct(26));
    dfnLossR := FxClamp(FxMul(FxPM(85), sqR), FxPM(25), FxPct(26));
    if atkTac = tacShieldWall then atkLossR := FxMulFrac(atkLossR, 75, 100);
    if dfnTac = tacShieldWall then dfnLossR := FxMulFrac(dfnLossR, 75, 100);
    if atkTac = tacSkirmish then
    begin
      atkLossR := FxMulFrac(atkLossR, 72, 100);
      dfnLossR := FxMulFrac(dfnLossR, 78, 100);
    end;
    if dfnTac = tacSkirmish then
    begin
      dfnLossR := FxMulFrac(dfnLossR, 72, 100);
      atkLossR := FxMulFrac(atkLossR, 78, 100);
    end;

    atkCas := MinL(atkS.Troops, MaxL(10, FxRound(FxMul(FxI(atkS.Troops), atkLossR))));
    dfnCas := MinL(dfnS.Troops, MaxL(10, FxRound(FxMul(FxI(dfnS.Troops), dfnLossR))));
    atkCap := FxMulFrac(atkCas, 14, 100);
    dfnCap := FxMulFrac(dfnCas, 14, 100);
    Dec(atkCas, atkCap);
    Dec(dfnCas, dfnCap);

    atkS.Troops := MaxL(0, atkS.Troops - atkCas - atkCap);
    dfnS.Troops := MaxL(0, dfnS.Troops - dfnCas - dfnCap);
    if dfnS.MilitiaTroops > 0 then
    begin
      milCas := MinL(dfnS.MilitiaTroops,
        FxMulFrac(dfnCas, dfnS.MilitiaTroops, MaxL(1, dfnS.Troops + dfnCas + dfnCap)));
      milCap := MinL(dfnS.MilitiaTroops - milCas, FxMulFrac(dfnCap, 40, 100));
      dfnS.MilitiaTroops := MaxL(0, dfnS.MilitiaTroops - milCas - milCap);
      dfnS.RegularTroops := MaxL(0, dfnS.Troops - dfnS.MilitiaTroops);
      Inc(res.DfnMilitiaLoss, milCas);
      Inc(res.DfnMilitiaCap, milCap);
    end
    else
      dfnS.RegularTroops := dfnS.Troops;
    atkS.RegularTroops := atkS.Troops;

    Inc(res.AtkLosses, atkCas);
    Inc(res.DfnLosses, dfnCas);
    Inc(res.AtkCaptured, atkCap);
    Inc(res.DfnCaptured, dfnCap);

    atkMorDrop := FxI(8) + FxMulI(FxFrac(atkCas + atkCap, MaxL(100, atkS.InitialTroops)), 75);
    dfnMorDrop := FxI(8) + FxMulI(FxFrac(dfnCas + dfnCap, MaxL(100, dfnS.InitialTroops)), 75);
    if ratio > FxPct(115) then Inc(dfnMorDrop, FxI(6))
    else if ratio < FxPct(85) then Inc(atkMorDrop, FxI(6));
    if atkTac = tacChariotShock then dfnS.Cohesion := FxMax(FxI(25), dfnS.Cohesion - FxI(18));
    if dfnTac = tacChariotShock then atkS.Cohesion := FxMax(FxI(25), atkS.Cohesion - FxI(18));

    atkS.Morale := FxClamp(atkS.Morale - atkMorDrop, 0, FxI(100));
    dfnS.Morale := FxClamp(dfnS.Morale - dfnMorDrop, 0, FxI(100));
    atkS.Fatigue := FxMin(FxI(80), atkS.Fatigue + FxI(12));
    dfnS.Fatigue := FxMin(FxI(80), dfnS.Fatigue + FxI(12));
    if IsHotWeather(ev.Weather) then
    begin
      atkS.Fatigue := FxMin(FxI(85), atkS.Fatigue + FxI(6));
      dfnS.Fatigue := FxMin(FxI(85), dfnS.Fatigue + FxI(6));
    end;

    rep.AtkCas := atkCas; rep.DfnCas := dfnCas;
    rep.AtkCap := atkCap; rep.DfnCap := dfnCap;
    rep.AtkLost := atkCas + atkCap; rep.DfnLost := dfnCas + dfnCap;
    rep.AtkMorale := atkS.Morale; rep.DfnMorale := dfnS.Morale;
    if ratio > FxPct(115) then
    begin
      rep.Edge := atkS.Name;
      edgeTxt := atkS.Name + PS(' seized the initiative and drove ') + dfnS.Name + PS(' back!');
    end
    else if ratio < FxPct(85) then
    begin
      rep.Edge := dfnS.Name;
      edgeTxt := dfnS.Name + PS(' held the upper hand and bloodied ') + atkS.Name + PS('''s ranks!');
    end
    else
    begin
      rep.Edge := 'even';
      edgeTxt := PS('Shield clashed on shield in a brutal, swaying struggle.');
    end;
    extraTxt := '';
    if (atkTac = tacChariotShock) or (dfnTac = tacChariotShock) then
      extraTxt := PS(' Chariot shock shook enemy cohesion.');
    if playerVisits and (rd = 1) then
      extraTxt := extraTxt + PS(' [General led Rd 1 while you rode out.]')
    else if playerVisits and (rd = 2) then
      extraTxt := extraTxt + PS(' [You rode onto the field and took command!]');
    rep.Narrative := edgeTxt + extraTxt;
    if res.RoundCount < MAX_ROUNDS then
    begin
      res.Rounds[res.RoundCount] := rep;
      Inc(res.RoundCount);
    end;
    prevRep := rep;
    res.RoundsFought := Byte(rd);
    if pInv and (@roundRep <> nil) then roundRep(atkS, dfnS, rep, pAtk);
  end;

  { Determine winner & mounted losses }
  if (dfnS.Troops <= 0) or ((dfnS.Morale < atkS.Morale) and (atkS.Troops > 0)) then
  begin
    Include(res.Flags, brWinnerAtk);
    if (atkS.Troops > dfnS.Troops * 2) or (dfnS.Morale < FxI(15)) then
      Include(res.Flags, brOverwhelming);
  end
  else
  begin
    if (dfnS.Troops > atkS.Troops * 2) or (atkS.Morale < FxI(15)) then
      Include(res.Flags, brOverwhelming);
  end;
  if res.AtkInitial > 0 then
  begin
    res.AtkCavLoss := MinL(ev.AtkCav,
      FxMulFrac(FxMulFrac(ev.AtkCav, res.AtkLosses, res.AtkInitial), 90, 100));
    res.AtkChariotLoss := Byte(MinI(ev.AtkChariots,
      Integer(FxMulFrac(FxMulFrac(ev.AtkChariots, res.AtkLosses, res.AtkInitial), 110, 100))));
  end;
  if res.DfnInitial > 0 then
  begin
    res.DfnCavLoss := MinL(ev.DfnCav,
      FxMulFrac(FxMulFrac(ev.DfnCav, res.DfnLosses, res.DfnInitial), 90, 100));
    res.DfnChariotLoss := Byte(MinI(ev.DfnChariots,
      Integer(FxMulFrac(FxMulFrac(ev.DfnChariots, res.DfnLosses, res.DfnInitial), 110, 100))));
  end;

  if brWinnerAtk in res.Flags then
    res.Summary := atkS.Name + PS(' defeated ') + dfnS.Name + PS(' on ') + TerrainName(ev.Terrain) +
      PS(' ground (') + FmtComma(res.AtkLosses) + PS(' vs ') + FmtComma(res.DfnLosses) + PS(' slain).')
  else
    res.Summary := dfnS.Name + PS(' repulsed ') + atkS.Name + PS(' on ') + TerrainName(ev.Terrain) +
      PS(' ground (') + FmtComma(res.DfnLosses) + PS(' vs ') + FmtComma(res.AtkLosses) + PS(' slain).');
end;

end.
