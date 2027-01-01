{$I KDefs.inc}
unit KAmigaPlay;

{ Commodore Amiga 64-Color EHB + 640px HiRes Game Loop:
  - Council Hall (5 Doors + Realm Menu + Live Map + End Year)
  - Field Camp
  - All 11 Simulation Callbacks (Battle, Tactics, Envoy, Transit, Militia, Sundial)
  - Year-End Chronicle & Endgame Epitaph }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KSim, KSave, KChron,
     KAmigaGfx, KSound, KAmigaUi, KAmigaDoor;

procedure AmiAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string);

implementation

var
  gCurBattleArt: Word;
  gCurModSum: string;
  gCurNavRep: string;

{ ---- Battle & Event Simulation Callbacks ---- }

procedure AmiCbBattleAnn(const ev: TBattleEvent; camp: PCampaign);
var
  p: PNation;
  hdr: string;
  used: Integer;
begin
  gCurBattleArt := GFX_BATTLE_BASE + Word(ev.Terrain);
  gCurModSum := '';
  gCurNavRep := '';
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  AmiDrawScene(gCurBattleArt, gWorld, p);
  if Length(ev.FifthColumn) > 0 then
  begin
    UiText(8, 20, 'TREACHERY AT THE GATES!', 12);
    UiWrapText(8, 34, AMI_COLS, 6, ev.FifthColumn, 15, used);
  end
  else
  begin
    if bfMeeting in ev.Flags then hdr := 'MEETING ENGAGEMENT: '
    else if bfSurprise in ev.Flags then hdr := 'SURPRISE ATTACK: '
    else hdr := 'BATTLE DISPATCH: ';
    UiText(8, 18, hdr + UpperStr(NationName(ev.Attacker)) + ' vs ' + UpperStr(NationName(ev.Defender)), 14);
    UiText(8, 30, FmtComma(ev.AtkTroops) + ' attackers vs ' +
           FmtComma(ev.DfnTroops + ev.DfnMilitia) + ' defenders  |  Terrain: ' +
           TerrainName(ev.Terrain) + '  |  Weather: ' + WeatherName(ev.Weather), 15);
    if Length(ev.Desc) > 0 then
      UiWrapText(8, 44, AMI_COLS, 6, ev.Desc, 7, used);
  end;
  AmiFootBar('[Any key / Click] Continue to Battle');
  if AmiReadChoice = #0 then ;
end;

procedure AmiCbPreBrief(const modSum, navRep: string);
begin
  gCurModSum := modSum;
  gCurNavRep := navRep;
end;

function ShortTactic(t: TTactic): string;
begin
  case t of
    tacPhalanx:      ShortTactic := 'Advance Heavy Line';
    tacFlankCav:     ShortTactic := 'Flanking Cavalry';
    tacSkirmish:     ShortTactic := 'Skirmish & Volley';
    tacShieldWall:   ShortTactic := 'Defensive Shield Wall';
    tacFeignedRet:   ShortTactic := 'Feigned Retreat';
    tacWithdraw:     ShortTactic := 'Orderly Withdrawal';
    tacAmbush:       ShortTactic := 'Terrain Ambush';
    tacChariotShock: ShortTactic := 'Chariot Shock';
  else ShortTactic := 'Hold';
  end;
end;

procedure AmiCbRoundReport(const atkS, dfnS: TBattleSide; const rep: TBattleRoundRep;
                           playerIsAtk: Boolean);
var
  p: PNation;
  me, foe: TBattleSide;
  myCas, myCap, foeCas, foeCap: TTroops;
  myMorW, myMor, foeMorW, foeMor: TFixed;
  myTac, foeTac: TTactic;
  used, y: Integer;
  hdr, edgeS: string;
  eCol: Byte;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  if playerIsAtk then
  begin
    me := atkS; foe := dfnS;
    myCas := rep.AtkCas; myCap := rep.AtkCap;
    foeCas := rep.DfnCas; foeCap := rep.DfnCap;
    myMorW := rep.AtkMoraleWas; myMor := rep.AtkMorale;
    foeMorW := rep.DfnMoraleWas; foeMor := rep.DfnMorale;
    myTac := rep.AtkTactic; foeTac := rep.DfnTactic;
  end
  else
  begin
    me := dfnS; foe := atkS;
    myCas := rep.DfnCas; myCap := rep.DfnCap;
    foeCas := rep.AtkCas; foeCap := rep.AtkCap;
    myMorW := rep.DfnMoraleWas; myMor := rep.DfnMorale;
    foeMorW := rep.AtkMoraleWas; foeMor := rep.AtkMorale;
    myTac := rep.DfnTactic; foeTac := rep.AtkTactic;
  end;

  { Keep the 64-color EHB battle fresco LIVE on top while showing full 80-col dispatch below! }
  AmiDrawScene(gCurBattleArt, gWorld, p);
  hdr := 'FIELD DISPATCH -- ROUND ' + FmtInt(rep.RoundNum);
  if rep.CmdControlled then hdr := hdr + ' (GENERAL LED)';
  UiText(8, 16, hdr + '   |   YOU: ' + ShortTactic(myTac) + '   vs   FOE: ' + ShortTactic(foeTac), 14);
  UiWrapText(8, 28, AMI_COLS, 2, rep.Narrative, 15, used);
  y := 28 + used * 9 + 4;
  UiHLine(8, UI_W - 9, y, 6);
  Inc(y, 5);

  { Side-by-side 2-column casualty & morale ledger }
  UiText(8, y, 'YOUR HOST (' + me.Name + '): ' + FmtComma(me.Troops) + ' ready', 14);
  UiText(328, y, 'FOE HOST (' + foe.Name + '): ' + FmtComma(foe.Troops) + ' ready', 12);
  Inc(y, 11);
  UiText(8, y, 'Slain:' + FmtComma(myCas) + '  Capt:' + FmtComma(myCap) +
         '  Mor:' + FmtFx0(myMorW) + '->' + FmtFx0(myMor), 12);
  UiText(328, y, 'Slain:' + FmtComma(foeCas) + '  Capt:' + FmtComma(foeCap) +
         '  Mor:' + FmtFx0(foeMorW) + '->' + FmtFx0(foeMor), 10);
  Inc(y, 12);

  if (rep.RoundNum = 1) and (Length(gCurNavRep) > 0) then
  begin
    UiText(8, y, Copy(gCurNavRep, 1, AMI_COLS), 11);
    Inc(y, 11);
  end;

  if (foe.Troops <= 0) or (foe.Morale < FxI(18)) then
  begin edgeS := foe.Name + '''s line is breaking!'; eCol := 10; end
  else if (me.Troops <= 0) or (me.Morale < FxI(18)) then
  begin edgeS := 'Our line is wavering!'; eCol := 12; end
  else if rep.Edge = me.Name then
  begin edgeS := 'Momentum: ' + me.Name + ' holds the upper hand.'; eCol := 10; end
  else if rep.Edge = foe.Name then
  begin edgeS := 'Momentum: ' + foe.Name + ' presses the advantage.'; eCol := 12; end
  else
  begin edgeS := 'Momentum: Evenly contested along the battle line.'; eCol := 14; end;

  UiTextCenter(112, Copy(edgeS, 1, AMI_COLS), eCol);
  AmiFootBar('[Any key / Click] Continue Battle');
  if AmiReadChoice = #0 then ;
end;

procedure AmiCbBattleAfter(const res: TBattleResult; playerIsAtk: Boolean);
var
  p: PNation;
  pWon: Boolean;
  hdr, myNm, foeNm: string;
  myInit, myLoss, myCap, mySick: TTroops;
  foeInit, foeLoss, foeCap, foeSick: TTroops;
  hdrCol: Byte;
  used, y: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  pWon := (playerIsAtk and (brWinnerAtk in res.Flags)) or
          ((not playerIsAtk) and (not (brWinnerAtk in res.Flags)));
  if pWon then SfxVictory else SfxDefeat;

  if playerIsAtk then
  begin
    myNm := NationShort(res.Attacker); foeNm := NationShort(res.Defender);
    myInit := res.AtkInitial; myLoss := res.AtkLosses;
    myCap := res.AtkCaptured; mySick := res.AtkSick;
    foeInit := res.DfnInitial; foeLoss := res.DfnLosses;
    foeCap := res.DfnCaptured; foeSick := res.DfnSick;
  end
  else
  begin
    myNm := NationShort(res.Defender); foeNm := NationShort(res.Attacker);
    myInit := res.DfnInitial; myLoss := res.DfnLosses;
    myCap := res.DfnCaptured; mySick := res.DfnSick;
    foeInit := res.AtkInitial; foeLoss := res.AtkLosses;
    foeCap := res.AtkCaptured; foeSick := res.AtkSick;
  end;

  AmiDrawScene(gCurBattleArt, gWorld, p);
  if pWon then
  begin
    if brOverwhelming in res.Flags then hdr := 'OVERWHELMING VICTORY ON THE FIELD!'
    else hdr := 'VICTORY ON THE FIELD!';
    hdrCol := 10;
  end
  else
  begin
    if brOverwhelming in res.Flags then hdr := 'CRUSHING DEFEAT ON THE FIELD!'
    else hdr := 'DEFEAT ON THE FIELD';
    hdrCol := 12;
  end;
  UiTextCenter(17, hdr + '  (Rounds fought: ' + FmtInt(res.RoundsFought) + ')', hdrCol);
  UiWrapText(8, 29, AMI_COLS, 2, res.Summary, 15, used);
  y := 29 + used * 9 + 3;
  if Length(res.NavalReport) > 0 then
  begin
    UiText(8, y, Copy(res.NavalReport, 1, AMI_COLS), 11);
    Inc(y, 11);
  end;
  UiHLine(8, UI_W - 9, y, 6);
  Inc(y, 5);
  UiText(8, y, 'YOUR HOST (' + myNm + '): ' + FmtComma(myInit) + ' fielded', 14);
  UiText(328, y, 'FOE HOST (' + foeNm + '): ' + FmtComma(foeInit) + ' fielded', 12);
  Inc(y, 11);
  UiText(8, y, 'Slain:' + FmtComma(myLoss) + '  Capt:' + FmtComma(myCap) + '  Sick:' + FmtComma(mySick), 12);
  UiText(328, y, 'Slain:' + FmtComma(foeLoss) + '  Capt:' + FmtComma(foeCap) + '  Sick:' + FmtComma(foeSick), 10);
  AmiFootBar('[Any key / Click] Continue Campaign Season');
  if AmiReadChoice = #0 then ;
end;

procedure AmiCbSeasonTick(season: Byte; const stageText: string);
begin
  AmiDrawSundial(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], season, stageText);
end;

function AmiCbVisitPrompt(const ev: TBattleEvent; camp: PCampaign): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  AmiDrawScene(GFX_SCENE_CAMP, gWorld, p);
  UiText(8, 17, 'URGENT FIELD DISPATCH!', 14);
  UiWrapText(8, 29, AMI_COLS, 3, ev.Desc, 15, used);
  AmiCbVisitPrompt := AmiAsk('Ride out to take personal command from Round 2?', False, False) = 'y';
end;

function AmiCbPostStay(camp: PCampaign): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  AmiDrawScene(GFX_SCENE_CAMP, gWorld, p);
  UiText(8, 18, 'THE BATTLE IS OVER  --  FIELD COMMAND CAMP', 14);
  UiText(8, 32, 'If you stay with the army, your Deputy governs the capital in spring.', 7);
  AmiCbPostStay := AmiAsk('Stay in the field with the army next season?', False, False) = 'y';
end;

function AmiCbTransit(atk, tgt: TNationId; troops: TTroops; canGoAround: Boolean): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxEnvoy;
  AmiDrawScene(GFX_SCENE_MARCH, gWorld, p);
  UiText(8, 17, 'FOREIGN MILITARY PASSAGE REQUEST', 14);
  UiText(8, 30, NationName(atk) + ' (' + FmtComma(troops) +
         ' troops) requests passage across our lands vs ' + NationName(tgt) + '.', 15);
  UiText(8, 42, 'Grant: +8 ' + NationShort(atk) + ', -12 ' + NationShort(tgt) +
         '   |   Deny: -10 ' + NationShort(atk), 7);
  AmiCbTransit := AmiAsk('Grant military passage across our territory?', False, False) = 'y';
end;

function AmiCbMilitia(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
var
  p: PNation;
  ch: Char;
  v: LongInt;
  m: TAmiMenu;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  AmiCbMilitia := 0;
  repeat
    AmiDrawScene(GFX_SCENE_MUSTER, gWorld, p);
    UiText(8, 17, 'EMERGENCY HOME MILITIA CALL-UP', 12);
    UiText(8, 29, Copy(cap.Summary, 1, AMI_COLS), 15);
    UiText(8, 40, 'Militia serve for 1 year; casualties reduce free citizen population.', 7);
    AmiMenuInit(m, 1, 0);
    AmiMenuAdd(m, 8, 56, 624, 'y', '[Y] Raise Maximum Citizen Militia (' + FmtComma(cap.MaxTroops) + ' troops)', 14);
    AmiMenuAdd(m, 8, 70, 624, 'c', '[C] Raise Custom Number of Citizens', 15);
    AmiMenuAdd(m, 8, 84, 624, 'n', '[N] Keep Citizens at Home (Raise None)', 11);
    AmiFootBar('[Arrows/Click/Y/C/N] Select   [Enter] Confirm');
    ch := AmiMenuRun(m, '');
    if ch = 'y' then begin AmiCbMilitia := cap.MaxTroops; Exit; end
    else if ch = 'n' then Exit
    else if ch = 'c' then
      if AmiPromptNum('Raise how many militia (200-' + FmtComma(cap.MaxTroops) + ')?', v) then
      begin
        if v >= 200 then begin AmiCbMilitia := MinL(v, cap.MaxTroops); Exit; end;
        AmiNotice(False, 'The least that can be raised is 200 citizens.');
      end;
  until False;
end;

function AmiCbEnvoy(const pr: TEnvoyProposal): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxEnvoy;
  AmiDrawScene(GFX_SCENE_ENVOYS, gWorld, p);
  UiText(8, 17, UpperStr(Copy(pr.Title, 1, 74)), 14);
  UiWrapText(8, 29, AMI_COLS, 4, pr.Text, 15, used);
  AmiCbEnvoy := AmiAsk('[Y] ' + Copy(pr.AcceptText, 1, 24) + '  /  [N] ' + Copy(pr.RefuseText, 1, 24),
                       False, False) = 'y';
end;

function AmiCbTacticChooser(const me, enemy: TBattleSide; roundNum: Integer;
                            const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
var
  p: PNation;
  list: array[0..7] of TTactic;
  cnt, i, recIdx: Integer;
  rec: TTactic;
  reason, infoLine: string;
  ch: Char;
  m: TAmiMenu;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  AmiDrawScene(gCurBattleArt, gWorld, p);
  AdviseBattleTactic(me, enemy, roundNum, rec, reason);
  UiText(8, 16, 'ROUND ' + FmtInt(roundNum) + '  |  YOU: ' + FmtComma(me.Troops) +
         ' (Morale ' + FmtFx0(me.Morale) + ')  vs  FOE: ' + FmtComma(enemy.Troops) +
         ' (Morale ' + FmtFx0(enemy.Morale) + ')', 14);
  infoLine := 'Training ' + FmtFx0(me.Training) + '/' + FmtFx0(enemy.Training) + '  |  ' +
              TerrainName(me.Terrain) + ' / ' + WeatherName(me.Weather);
  if me.Sick > 0 then infoLine := infoLine + '  |  Sick ' + FmtComma(me.Sick);
  if me.FastCav > 0 then infoLine := infoLine + '  |  Cav ' + FmtComma(me.FastCav);
  if me.Chariots > 0 then infoLine := infoLine + '  |  Chariots ' + FmtInt(me.Chariots);
  UiText(8, 27, FitStr(infoLine, AMI_COLS), 7);
  if IsMilitiaForce(me) then
    UiText(8, 38, FitStr('Militia force (irregular tactics)  |  Recommended: ' + ShortTactic(rec), AMI_COLS), 10)
  else
    UiText(8, 38, FitStr('Counsel: ' + ShortTactic(rec) + ' -- ' + reason, AMI_COLS), 10);

  cnt := 0;
  if IsMilitiaForce(me) then
  begin
    list[0] := tacSkirmish; list[1] := tacAmbush; list[2] := tacWithdraw; cnt := 3;
  end
  else
  begin
    list[0] := tacPhalanx; list[1] := tacFlankCav; list[2] := tacSkirmish;
    list[3] := tacShieldWall; list[4] := tacFeignedRet; list[5] := tacWithdraw; cnt := 6;
    if CanUseChariotShock(me) then begin list[6] := tacChariotShock; cnt := 7; end;
  end;
  recIdx := 0;
  for i := 0 to cnt - 1 do
    if list[i] = rec then recIdx := i;

  AmiMenuInit(m, 2, recIdx);
  for i := 0 to cnt - 1 do
    AmiMenuAdd(m, 8 + (i div 4) * 316, 52 + (i mod 4) * 14, 306, Chr(Ord('1') + i),
               '[' + FmtInt(i + 1) + '] ' + ShortTactic(list[i]), 15);
  AmiFootBar('[Arrows/Click/1-' + FmtInt(cnt) + '] Choose Tactic   [Enter] Execute');
  ch := AmiMenuRun(m, 'q');
  if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
  begin
    SfxClick;
    AmiCbTacticChooser := list[Ord(ch) - Ord('1')];
  end
  else AmiCbTacticChooser := rec;
end;

{ ---- Full-Page 80-Col Year-End Summary & Endgame ---- }

procedure AmiYearSummary(w: PWorld; p: PNation; const before: TYearStart;
                         const sum: TYearSummary);
var
  i: Integer;
  dTreas, dGrain, dPop, dCap, dStab: TFixed;
  dTroops: TTroops;
  curTech: Word;
  pWon, pLost: Boolean;
  nd: PNoteNode;
begin
  pWon := False; pLost := False;
  for i := 0 to Integer(sum.BattleCount) - 1 do
    if (sum.Battles[i].Attacker = p^.Id) or (sum.Battles[i].Defender = p^.Id) then
    begin
      if ((sum.Battles[i].Attacker = p^.Id) and (brWinnerAtk in sum.Battles[i].Flags)) or
         ((sum.Battles[i].Defender = p^.Id) and (not (brWinnerAtk in sum.Battles[i].Flags))) then
        pWon := True
      else pLost := True;
    end;
  curTech := p^.Tech.Agronomy + p^.Tech.Mechanics + p^.Tech.Civic + p^.Tech.Philosophy;
  if pWon then SfxVictory
  else if pLost then SfxDefeat
  else if (p^.Greer.CollapseStage > before.CollapseStage) or (not p^.IsAlive) then SfxCalamity
  else if curTech > before.TechSum then SfxBreakthrough
  else SfxNewYear;

  dTreas := p^.Treasury - before.Treasury;
  dGrain := p^.GrainStores - before.Grain;
  dPop := p^.TotalPop - before.Pop;
  dCap := p^.Greer.Capital - before.Capital;
  dStab := p^.Stability - before.Stability;
  dTroops := p^.StandingTroops - before.Troops;

  AmiPageBegin('YEAR ' + FmtInt(sum.Year) + ' CHRONICLE  --  ' + UpperStr(NationName(p^.Id)), w, p);
  if Length(sum.ClimateMsg) > 0 then
    AmiPageWrap('Climate: ' + sum.ClimateMsg, 11);
  AmiPageLn('THE YEAR''S RECKONING:', 14);
  AmiPageLn('  Treasury:   ' + FmtFx0(before.Treasury) + ' -> ' + FmtFx0(p^.Treasury) +
            ' (' + FmtSignedFx1(dTreas) + ')     Granaries: ' + FmtFx0(p^.GrainStores) +
            'k (' + FmtSignedFx1(dGrain) + 'k)', 15);
  AmiPageLn('  Population: ' + FmtPopK(p^.TotalPop) + ' (' + FmtSignedFx1(dPop) +
            'k)     Civic Cap: ' + FmtFx1(p^.Greer.Capital) + ' (' + FmtSignedFx1(dCap) + ')', 15);
  AmiPageLn('  Stability:  ' + FmtFx0(p^.Stability) + ' (' + FmtSignedFx1(dStab) +
            ')     Army:      ' + FmtComma(p^.StandingTroops) + ' (' + FmtSigned(dTroops) + ')', 15);

  if sum.DeputyRep.Count > 0 then
  begin
    AmiPageLn('', 7);
    AmiPageLn('DEPUTY REPORT:', 14);
    nd := sum.DeputyRep.Head;
    while nd <> nil do begin AmiPageWrap('  ' + nd^.Text, 11); nd := nd^.Next; end;
  end;
  if sum.BattleCount > 0 then
  begin
    AmiPageLn('', 7);
    AmiPageLn('BATTLES THIS YEAR:', 12);
    for i := 0 to Integer(sum.BattleCount) - 1 do
    begin
      AmiPageWrap('* ' + sum.Battles[i].Summary, 15);
      if Length(sum.Battles[i].NavalReport) > 0 then
        AmiPageWrap('  ' + sum.Battles[i].NavalReport, 11);
    end;
  end;
  if sum.BattleNotes.Count > 0 then
  begin
    nd := sum.BattleNotes.Head;
    while nd <> nil do begin AmiPageWrap('  ' + nd^.Text, 7); nd := nd^.Next; end;
  end;
  if sum.PlayerNotes.Count > 0 then
  begin
    AmiPageLn('', 7);
    AmiPageLn('REALM EVENTS:', 14);
    nd := sum.PlayerNotes.Head;
    while nd <> nil do begin AmiPageWrap('- ' + nd^.Text, 15); nd := nd^.Next; end;
  end;
  if sum.WorldNews.Count > 0 then
  begin
    AmiPageLn('', 7);
    AmiPageLn('WORLD AFFAIRS:', 11);
    nd := sum.WorldNews.Head;
    while nd <> nil do begin AmiPageWrap('. ' + nd^.Text, 7); nd := nd^.Next; end;
  end;
  if not p^.IsAlive then AmiPageEnd('[Any key / Click] The realm has fallen')
  else if w^.Core.GameOver then AmiPageEnd('[Any key / Click] The chronicle concludes')
  else AmiPageEnd('[Any key / Click] Enter Spring of Year ' + FmtInt(w^.Core.Year));
end;

function AmiEndgame(w: PWorld): Boolean;
var
  p, n, startN: PNation;
  i: TNationIdx;
  title, shortNm: string;
  nd: PNoteNode;
  shown: Integer;
begin
  p := w^.Nations[w^.Core.PlayerId];
  if p^.IsAlive then SfxVictory else SfxDefeat;
  New(startN);
  InitSingleNation(p^.Id, startN);
  if not p^.IsAlive then title := 'The Last Ruler of ' + NationShort(p^.Id)
  else if p^.Provinces >= startN^.Provinces + 3 then title := 'The Conqueror'
  else if (p^.Provinces > startN^.Provinces) and (p^.Greer.CollapseStage <= 1) then
    title := 'The Builder'
  else if (p^.Provinces >= startN^.Provinces) and (p^.Greer.CollapseStage = 0) and
          (p^.Stability >= FxI(55)) then title := 'The Good Steward'
  else if (p^.Provinces < startN^.Provinces) or (p^.Greer.CollapseStage >= 3) then
    title := 'The Diminished'
  else title := 'The Survivor';

  AmiPageBegin('THE CHRONICLE CONCLUDES  --  YEAR ' + FmtInt(w^.Core.Year), w, p);
  AmiPageLn('EPITAPH: ' + UpperStr(title), 14);
  if not p^.IsAlive then
    AmiPageWrap(NationName(p^.Id) + ' fell in Year ' + FmtInt(w^.Core.Year) +
                ' to ' + NationName(p^.ConqueredBy) + '.', 12)
  else
    AmiPageWrap(NationName(p^.Id) + ' endures through Year ' + FmtInt(w^.Core.Year) +
                ' with ' + FmtInt(p^.Provinces) + ' provinces, ' + FmtPopK(p^.TotalPop) +
                ' people, and Prestige ' + FmtFx0(p^.Prestige) + '.', 10);
  AmiPageLn('', 7);
  AmiPageLn('THEN AND NOW:', 14);
  AmiPageLn('  Provinces: ' + FmtInt(startN^.Provinces) + ' -> ' + FmtInt(p^.Provinces) +
            '     Population: ' + FmtPopK(startN^.TotalPop) + ' -> ' + FmtPopK(p^.TotalPop), 15);
  AmiPageLn('  Capital:   ' + FmtFx0(startN^.Greer.Capital) + ' -> ' + FmtFx0(p^.Greer.Capital) +
            '     Prestige:   ' + FmtFx0(startN^.Prestige) + ' -> ' + FmtFx0(p^.Prestige), 15);
  Dispose(startN);

  shortNm := NationShort(p^.Id);
  shown := 0;
  nd := w^.Chronicle.Head;
  while (nd <> nil) and (shown < 4) do
  begin
    if (Pos(shortNm, nd^.Text) > 0) or (Pos(NationName(p^.Id), nd^.Text) > 0) then
    begin
      if shown = 0 then begin AmiPageLn('', 7); AmiPageLn('MEMORABLE MOMENTS:', 14); end;
      AmiPageWrap('* ' + nd^.Text, 7);
      Inc(shown);
    end;
    nd := nd^.Next;
  end;

  AmiPageLn('', 7);
  AmiPageLn('FINAL WORLD STANDINGS:', 14);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      AmiPageLn('  ' + PadR(NationShort(n^.Id), 16) + ' Prov:' + PadL(FmtInt(n^.Provinces), 2) +
                '  Pop:' + PadL(FmtPopK(n^.TotalPop), 6) + '  Cap:' + PadL(FmtFx0(n^.Greer.Capital), 4) +
                '  Prestige:' + PadL(FmtFx0(n^.Prestige), 4), 15)
    else
      AmiPageLn('  ' + PadR(NationShort(n^.Id), 16) + ' [FALLEN]', 8);
  end;
  if p^.IsAlive then AmiEndgame := AmiConfirm('Continue ruling in Endless Mode?')
  else begin AmiPageEnd('[Any key / Click] Return to Title'); AmiEndgame := False; end;
end;

{ ---- Realm Menu, Council Hall & Field Camp ---- }

function AmiRealmMenuScreen(w: PWorld; p: PNation; var mapJump: Boolean): string;
var
  m: TAmiMenu;
  ch: Char;
  sel: Integer;
begin
  AmiRealmMenuScreen := '';
  mapJump := False;
  sel := 0;
  repeat
    gAmiLastArt := AMI_ART_NONE;
    AmigaSetLayout(LAYOUT_PAGE);
    UiClear(0);
    AmiTopBar(w, p);
    UiText(16, 20, 'REALM MENU  --  ' + UpperStr(NationName(p^.Id)), 14);
    UiHLine(16, UI_W - 17, 31, 6);

    AmiMenuInit(m, 1, sel);
    AmiMenuAdd(m, 24, 40,  592, 'm', '[M] Live 64-Color Map of Kalyria (Territories & Envoys)', 15);
    AmiMenuAdd(m, 24, 56,  592, 'l', '[L] Detailed Realm & Economic Ledger', 15);
    AmiMenuAdd(m, 24, 72,  592, 'b', '[B] Full Spring Briefing from Deputy', 15);
    AmiMenuAdd(m, 24, 88,  592, 'c', '[C] Read the Chronicle of Kalyria', 15);
    AmiMenuAdd(m, 24, 104, 592, 's', '[S] Save / Load Chronicle', 11);
    AmiMenuAdd(m, 24, 120, 592, 'a', '[A] 64-Color EHB Fresco Art Gallery', 11);
    AmiMenuAdd(m, 24, 136, 592, 'p', '[P] Sound: ' + SndModeName(gSndMode) + ' (Cycle)', 11);
    AmiMenuAdd(m, 24, 152, 592, 'v', '[V] Prose Detail: ' + TextModeLabel + ' (Toggle)', 11);
    AmiMenuAdd(m, 24, 174, 592, '0', '[0] End Year & Play Out Consequences', 10);
    AmiMenuAdd(m, 24, 196, 592, 't', '[T] Return to Title Screen', 14);
    AmiMenuAdd(m, 24, 212, 592, 'q', '[Q] Quit to AmigaDOS', 12);

    AmiFootBar('[Arrows/Click] Select   [Enter] Open   [Esc] Back to Council Hall');
    ch := AmiMenuRun(m, '');
    sel := m.Sel;
    if ch = KEY_ESC then Exit
    else if ch = 'm' then begin mapJump := True; Exit; end
    else if ch = 'l' then AmiShowLedger(w, p)
    else if ch = 'b' then
    begin
      if AmiShowBriefing(w, p) = 'm' then begin mapJump := True; Exit; end;
    end
    else if ch = 'c' then AmiShowChronicle(w, p)
    else if ch = 's' then
    begin
      if AmiSaveLoadModal(w) then begin AmiRealmMenuScreen := 'reload'; Exit; end;
    end
    else if ch = 'a' then AmiShowArtGallery(w, p)
    else if ch = 'p' then begin gSndMode := SndNextMode(gSndMode); SfxClick; end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = '0' then begin AmiRealmMenuScreen := 'advance'; Exit; end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not AmiLeaveGame(w) then Continue;
      if ch = 't' then AmiRealmMenuScreen := 'title' else AmiRealmMenuScreen := 'quit';
      Exit;
    end;
  until False;
end;

procedure HallHeadline(w: PWorld; p: PNation; var msg: string; var col: Byte);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  if bd.Surplus < 0 then
  begin
    msg := '! Maintenance crisis (' + FmtFx1(bd.Production) + ' vs ' + FmtFx1(bd.Maintenance) + ') -> [1] Steward';
    col := 12;
  end
  else if p^.StandingTroops = 0 then
  begin
    msg := '! We have no soldiers! Recruit immediately at [3] Marshal';
    col := 12;
  end
  else if (gb.Net < -FxI(8)) and (p^.GrainStores >= FxI(30)) and (not w^.AnyWar(p^.Id)) then
  begin
    msg := '* Granaries falling: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := 14;
  end
  else if p^.GrainStores < FxI(30) then
  begin
    msg := '! Granaries critically low: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := 12;
  end
  else if w^.AnyWar(p^.Id) then
  begin
    msg := '! Realm AT WAR! Review forces at [3] Marshal & Live Map [M]';
    col := 12;
  end
  else if p^.Treasury < FxI(40) then
  begin
    msg := '* Treasury running low (' + FmtFx0(p^.Treasury) + ' ' + NationCurrency(p^.Id) + ')';
    col := 14;
  end
  else if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
  begin
    msg := '* Priesthood petition awaits your word in [5] Temple';
    col := 14;
  end
  else
  begin
    msg := '* The realm stands in fair order; granaries, works & borders steady.';
    col := 10;
  end;
end;

function AmiCouncilHall(w: PWorld; p: PNation; startMode: Byte): string;
var
  ch, mapAct: Char;
  hl, stNote, scNote, maNote, enNote, tmNote, subRes: string;
  hlCol: Byte;
  envoyNat: TNationId;
  m: TAmiMenu;
  sel: Integer;
  bd: TGreerBreakdown;
  wantMap, wantBrief, mapJump: Boolean;
begin
  sel := 0;
  envoyNat := NAT_NONE;
  wantMap := (startMode = 1);
  wantBrief := (startMode = 2);
  repeat
    if wantBrief then
    begin
      wantBrief := False;
      if AmiShowBriefing(w, p) = 'm' then wantMap := True;
    end;
    if wantMap then
    begin
      wantMap := False;
      mapAct := AmiShowMap(w, False, envoyNat);
      if mapAct = '0' then begin AmiCouncilHall := 'advance'; Exit; end
      else if mapAct = 'b' then begin wantBrief := True; Continue; end
      else if (mapAct = 'e') and (envoyNat <> NAT_NONE) then
      begin
        AmiDoorEnvoys(w, p, envoyNat);
        wantMap := True;
        Continue;
      end;
      envoyNat := NAT_NONE;
    end;

    AmiDrawScene(AmiCityArtId(p), w, p);
    HallHeadline(w, p, hl, hlCol);
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);

    case p^.Policy.TaxLevel of
      taxLow: stNote := 'Low tax';
      taxModerate: stNote := 'Moderate tax';
      taxHeavy: stNote := 'Heavy tax';
    else stNote := 'Punitive tax';
    end;
    if p^.Policy.CoinPolicy = coinSound then stNote := stNote + ', sound coin'
    else stNote := stNote + ', debased';
    stNote := stNote + '  (net ' + FmtSignedFx1(bd.Surplus) + ')';

    if p^.Tech.Focus = tfNone then scNote := 'Scholarship paused'
    else scNote := 'Studying ' + TechFocusName(p^.Tech.Focus) + ' (' + PatronName(p^.Policy.TechPatronage) + ')';

    maNote := FmtComma(p^.StandingTroops) + ' troops, ' + FmtInt(p^.Fleet) + ' warships';
    if w^.CampCount > 0 then maNote := maNote + '  [Active Campaign]';

    if w^.WarCount(p^.Id) > 0 then
      enNote := 'At WAR (' + FmtInt(w^.WarCount(p^.Id)) + ')  |  ' + FmtInt(w^.TradeCount(p^.Id)) + ' trade'
    else if w^.TradeCount(p^.Id) > 0 then
      enNote := 'At peace  (' + Pluralize(w^.TradeCount(p^.Id), 'trade pact', 'trade pacts') + ')'
    else
      enNote := 'At peace with all realms';

    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      tmNote := 'PETITION AWAITING REPLY!'
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      tmNote := 'Sworn vow vs ' + NationShort(p^.Religion.Pending.TargetNat) + ' (' +
                FmtInt(p^.Religion.Pending.YearsLeft) + 'y)'
    else tmNote := RelName(p^.Religion.StateRel) + '  (Sat ' + FmtFx0(p^.Religion.Satisfaction) + ')';

    UiText(8, 17, 'COUNCIL HALL  --  Year ' + FmtInt(w^.Core.Year) + '  |  ' + Copy(p^.DeputyTitled, 1, 34), 14);
    UiText(8, 28, Copy(hl, 1, AMI_COLS), hlCol);
    UiHLine(8, UI_W - 9, 39, 6);

    AmiMenuInit(m, 1, sel);
    AmiMenuAdd(m, 8, 42, 470, '1', '[1] The Steward   -- ' + Copy(stNote, 1, 37), 15);
    AmiMenuAdd(m, 8, 55, 470, '2', '[2] The Scholars  -- ' + Copy(scNote, 1, 37), 15);
    AmiMenuAdd(m, 8, 68, 470, '3', '[3] The Marshal   -- ' + Copy(maNote, 1, 37), 15);
    AmiMenuAdd(m, 8, 81, 470, '4', '[4] The Envoys    -- ' + Copy(enNote, 1, 37), 15);
    AmiMenuAdd(m, 8, 94, 470, '5', '[5] The Temple    -- ' + Copy(tmNote, 1, 37), 15);
    AmiMenuAddBtn(m, 492, 42, 138, 'm', '[M] Live Map', 11);
    AmiMenuAddBtn(m, 492, 62, 138, '6', '[6] Realm Menu', 14);
    AmiMenuAddBtn(m, 492, 82, 138, '0', '[0] End Year', 10);

    AmiFootBar('[Arrows/Click/1-5] Door   [M] Map   [6] Menu   [L] Ledger   [0] End Year');
    ch := AmiMenuRun(m, 'lbcastqv');
    sel := m.Sel;

    if ch = '0' then begin AmiCouncilHall := 'advance'; Exit; end
    else if ch = '1' then AmiDoorSteward(w, p)
    else if ch = '2' then AmiDoorScholars(w, p)
    else if ch = '3' then AmiDoorMarshal(w, p)
    else if ch = '4' then AmiDoorEnvoys(w, p, NAT_NONE)
    else if ch = '5' then AmiDoorTemple(w, p)
    else if (ch = '6') or (ch = KEY_ESC) then
    begin
      subRes := AmiRealmMenuScreen(w, p, mapJump);
      if Length(subRes) > 0 then begin AmiCouncilHall := subRes; Exit; end;
      if mapJump then wantMap := True;
    end
    else if ch = 'm' then wantMap := True
    else if ch = 'l' then AmiShowLedger(w, p)
    else if ch = 'b' then wantBrief := True
    else if ch = 'c' then AmiShowChronicle(w, p)
    else if ch = 'a' then AmiShowArtGallery(w, p)
    else if ch = 's' then
    begin
      if AmiSaveLoadModal(w) then begin AmiCouncilHall := 'reload'; Exit; end;
    end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not AmiLeaveGame(w) then Continue;
      if ch = 't' then AmiCouncilHall := 'title' else AmiCouncilHall := 'quit';
      Exit;
    end;
  until False;
end;

function AmiFieldCamp(w: PWorld; p: PNation): string;
var
  c: PCampaign;
  ch: Char;
  msg, lastMsg, stLine: string;
  lastOk: Boolean;
  envoyNat: TNationId;
  m: TAmiMenu;
  sel: Integer;
  stCol: Byte;
begin
  c := w^.FindCampaignById(p^.RulerCampId);
  if c = nil then
  begin
    Include(p^.Flags, nfRulerInCapital);
    p^.RulerCampId := 0;
    AmiFieldCamp := 'advance';
    Exit;
  end;
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    AmiDrawScene(GFX_SCENE_CAMP, w, p);
    UiText(8, 17, 'FIELD CAMP  --  Host vs ' + UpperStr(NationName(c^.Defender)) +
           ' (' + ObjectiveName(c^.Objective) + ')', 14);
    stLine := FmtComma(c^.Troops) + ' troops  |  Progress ' + FmtFx0(c^.Progress) +
              '%  |  Supply ' + FmtFx0(c^.SupplyLevel) + '%';
    if c^.MarchYearsLeft > 0 then stLine := stLine + '  |  On March (1y)';
    if c^.DeadOfSickness > 0 then stLine := stLine + '  |  Fever -' + FmtComma(c^.DeadOfSickness);
    if c^.SupplyLevel < FxI(45) then
    begin stLine := '! STARVING: ' + stLine; stCol := 12; end
    else stCol := 15;
    UiText(8, 28, Copy(stLine, 1, AMI_COLS), stCol);

    AmiMenuInit(m, 3, sel);
    AmiMenuAdd(m, 8,   44, 240, '1', '[1] Stay & Advance Year', 10);
    AmiMenuAdd(m, 8,   58, 240, '2', '[2] Ride Home to Capital', 11);
    AmiMenuAdd(m, 8,   72, 240, '3', '[3] Recall Host Home', 11);
    AmiMenuAdd(m, 8,   86, 240, 's', '[S] Supply: ' + SupplyModeName(c^.SupplyMode), 15);
    AmiMenuAdd(m, 260, 44, 180, '4', '[4] Live Map', 11);
    AmiMenuAdd(m, 260, 58, 180, '5', '[5] Realm Ledger', 11);
    AmiMenuAdd(m, 260, 72, 180, '6', '[6] Chronicle', 11);
    AmiMenuAdd(m, 260, 86, 180, '7', '[7] Save / Load', 11);
    AmiMenuAdd(m, 456, 44, 174, 't', '[T] Title Screen', 14);
    AmiMenuAdd(m, 456, 58, 174, 'q', '[Q] Quit Game', 12);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click] Select   [Enter] Order   [1/0] End Year');

    ch := AmiMenuRun(m, '08');
    sel := m.Sel;
    if (ch = '1') or (ch = '0') then begin AmiFieldCamp := 'advance'; Exit; end
    else if ch = '2' then
    begin
      if AmiConfirm('Hand command to your general and ride home?') then
      begin RulerComesHome(w, c); AmiFieldCamp := 'advance'; Exit; end;
    end
    else if ch = '3' then
    begin
      if AmiConfirm('Recall the host and end this campaign?') then
      begin RecallCampaign(w, c); AmiFieldCamp := 'advance'; Exit; end;
    end
    else if ch = 's' then
    begin
      lastOk := SetCampSupplyMode(w, c^.Id, TSupplyMode((Ord(c^.SupplyMode) + 1) mod 3), msg);
      AmiReport(lastOk, lastMsg, lastOk, msg);
    end
    else if ch = '4' then
    begin
      envoyNat := NAT_NONE;
      if AmiShowMap(w, True, envoyNat) = '0' then begin AmiFieldCamp := 'advance'; Exit; end;
    end
    else if ch = '5' then AmiShowLedger(w, p)
    else if ch = '6' then AmiShowChronicle(w, p)
    else if (ch = '7') or (ch = '8') then
    begin
      if AmiSaveLoadModal(w) then begin AmiFieldCamp := 'reload'; Exit; end;
    end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not AmiLeaveGame(w) then Continue;
      if ch = 't' then AmiFieldCamp := 'title' else AmiFieldCamp := 'quit';
      Exit;
    end;
  until False;
end;

function AmiMainLoop(startOnMap: Boolean): string;
var
  p: PNation;
  outcome: string;
  before: TYearStart;
  opts: TSimOptions;
  sum: PYearSummary;
  depNotes: TNoteList;
  startMode: Byte;
begin
  if startOnMap then startMode := 1 else startMode := 0;
  repeat
    p := gWorld^.Nations[gWorld^.Core.PlayerId];
    if gWorld^.Core.GameOver then
    begin
      if not AmiEndgame(gWorld) then begin AmiMainLoop := 'title'; Exit; end;
      gWorld^.Core.EndlessMode := True;
      gWorld^.Core.GameOver := False;
      Continue;
    end;

    if not p^.RulerInCap then
    begin
      depNotes.Init;
      DeputySpring(gWorld, depNotes);
      depNotes.Clear;
      outcome := AmiFieldCamp(gWorld, p);
    end
    else
    begin
      outcome := AmiCouncilHall(gWorld, p, startMode);
      startMode := 0;
    end;

    if (outcome = 'quit') or (outcome = 'title') then begin AmiMainLoop := outcome; Exit; end;
    if outcome = 'reload' then begin startMode := 1; Continue; end;

    CaptureYearStart(p, before);
    FillChar(opts, SizeOf(opts), 0);
    opts.VisitPrompt := AmiCbVisitPrompt;
    opts.TacticChooser := AmiCbTacticChooser;
    opts.PostVisitStay := AmiCbPostStay;
    opts.DeputyAlreadyRan := True;
    opts.BattleAnnounce := AmiCbBattleAnn;
    opts.PreBattleBrief := AmiCbPreBrief;
    opts.RoundReport := AmiCbRoundReport;
    opts.BattleAfter := AmiCbBattleAfter;
    opts.TransitPrompt := AmiCbTransit;
    opts.MilitiaPrompt := AmiCbMilitia;
    opts.EnvoyPrompt := AmiCbEnvoy;
    opts.SeasonTick := AmiCbSeasonTick;

    New(sum);
    SimulateYear(gWorld, opts, sum^);
    AmiYearSummary(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], before, sum^);
    sum^.Done;
    Dispose(sum);
    startMode := 2;
  until False;
end;

procedure AmiAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string);
var
  ch: Char;
  w2: PWorld;
  err: string;
  dummyNat: TNationId;
  titleSel: Integer;
begin
  titleSel := 0;
  gSndDefer := True;
  AmiResetArtCache;

  if Length(loadPath) > 0 then
  begin
    w2 := LoadWorldBin(loadPath, err);
    if w2 <> nil then
    begin
      gWorld := w2;
      if AmiMainLoop(True) = 'quit' then begin gSndDefer := False; Exit; end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else
      AmiNotice(False, 'Failed to load ' + loadPath + ': ' + err);
  end;

  SfxTitle;
  repeat
    ch := AmiTitleMenu(titleSel);
    if ch = '1' then
    begin
      if AmiSetupNewGame(hasSeed, fixedSeed) then
      begin
        if AmiMainLoop(True) = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '2' then
    begin
      if AmiLoadMenu then
      begin
        if AmiMainLoop(True) = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '3' then
    begin
      if AmiShowMap(nil, False, dummyNat) = #0 then ;
    end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = 's' then begin gSndMode := SndNextMode(gSndMode); SfxClick; end
    else if (ch = 'q') or (ch = KEY_ESC) then Break;
  until False;

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  gSndDefer := False;
end;

end.
