{$I KDefs.inc}
unit KAtariPlay;

{ Atari ST / STE 32-Color Split-Band + 640px Med-Res Game Loop:
  - Council Hall (5 Doors + Realm Menu + Live Map + End Year)
  - Field Camp
  - All 11 Simulation Callbacks (Battle, Tactics, Envoy, Transit, Militia, Sundial)
  - Year-End Chronicle & Endgame Epitaph }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KSim, KSave, KChron,
     KAtariGfx, KSound, KAtariUi, KAtariDoor;

procedure StAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string);

implementation

var
  gCurBattleArt: Word;
  gCurModSum: string;
  gCurNavRep: string;

{ ---- Battle & Event Simulation Callbacks ---- }

procedure StCbBattleAnn(const ev: TBattleEvent; camp: PCampaign);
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
  StDrawScene(gCurBattleArt, gWorld, p);
  if Length(ev.FifthColumn) > 0 then
  begin
    UiText(8, 12, 'TREACHERY AT THE GATES!', COL_GOLD);
    UiWrapText(8, 24, ST_COLS, 5, ev.FifthColumn, COL_IVORY, used);
  end
  else
  begin
    if bfMeeting in ev.Flags then hdr := 'MEETING ENGAGEMENT: '
    else if bfSurprise in ev.Flags then hdr := 'SURPRISE ATTACK: '
    else hdr := 'BATTLE DISPATCH: ';
    UiText(8, 11, Copy(hdr + UpperStr(NationName(ev.Attacker)) + ' vs ' + UpperStr(NationName(ev.Defender)), 1, ST_COLS), COL_GOLD);
    UiText(8, 21, Copy(FmtComma(ev.AtkTroops) + ' atk vs ' +
           FmtComma(ev.DfnTroops + ev.DfnMilitia) + ' dfn  |  ' +
           TerrainName(ev.Terrain) + ' / ' + WeatherName(ev.Weather), 1, ST_COLS), COL_AQUA);
    if Length(ev.Desc) > 0 then
      UiWrapText(8, 32, ST_COLS, 4, ev.Desc, COL_IVORY, used);
  end;
  StFootBar('[Any key] Continue to Battle');
  if StReadChoice = #0 then ;
end;

procedure StCbPreBrief(const modSum, navRep: string);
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

procedure StCbRoundReport(const atkS, dfnS: TBattleSide; const rep: TBattleRoundRep;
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

  StDrawScene(gCurBattleArt, gWorld, p);
  hdr := 'ROUND ' + FmtInt(rep.RoundNum);
  if rep.CmdControlled then hdr := hdr + ' (GENERAL)';
  UiText(8, 11, Copy(hdr + ' | YOU: ' + ShortTactic(myTac) + ' vs FOE: ' + ShortTactic(foeTac), 1, ST_COLS), COL_GOLD);
  UiWrapText(8, 21, ST_COLS, 2, rep.Narrative, COL_IVORY, used);
  y := 21 + used * 9 + 2;
  UiHLine(8, UI_W - 9, y, COL_GOLD);
  Inc(y, 3);

  UiText(8,   y, Copy('YOU (' + me.Name + '): ' + FmtComma(me.Troops) + ' ready', 1, 38), COL_AQUA);
  UiText(328, y, Copy('FOE (' + foe.Name + '): ' + FmtComma(foe.Troops) + ' ready', 1, 38), COL_GOLD);
  Inc(y, 9);
  UiText(8,   y, 'Slain:' + FmtComma(myCas) + ' Cap:' + FmtComma(myCap) +
         ' Mor:' + FmtFx0(myMorW) + '->' + FmtFx0(myMor), COL_IVORY);
  UiText(328, y, 'Slain:' + FmtComma(foeCas) + ' Cap:' + FmtComma(foeCap) +
         ' Mor:' + FmtFx0(foeMorW) + '->' + FmtFx0(foeMor), COL_IVORY);

  if (foe.Troops <= 0) or (foe.Morale < FxI(18)) then
  begin edgeS := foe.Name + '''s line is breaking!'; eCol := COL_AQUA; end
  else if (me.Troops <= 0) or (me.Morale < FxI(18)) then
  begin edgeS := 'Our line is wavering!'; eCol := COL_GOLD; end
  else if rep.Edge = me.Name then
  begin edgeS := 'Momentum: ' + me.Name + ' holds the upper hand.'; eCol := COL_AQUA; end
  else if rep.Edge = foe.Name then
  begin edgeS := 'Momentum: ' + foe.Name + ' presses the advantage.'; eCol := COL_GOLD; end
  else
  begin edgeS := 'Momentum: Evenly contested along the battle line.'; eCol := COL_IVORY; end;

  UiTextCenter(65, Copy(edgeS, 1, ST_COLS), eCol);
  StFootBar('[Any key] Continue Battle');
  if StReadChoice = #0 then ;
end;

procedure StCbBattleAfter(const res: TBattleResult; playerIsAtk: Boolean);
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

  StDrawScene(gCurBattleArt, gWorld, p);
  if pWon then
  begin
    if brOverwhelming in res.Flags then hdr := 'OVERWHELMING VICTORY ON THE FIELD!'
    else hdr := 'VICTORY ON THE FIELD!';
    hdrCol := COL_AQUA;
  end
  else
  begin
    if brOverwhelming in res.Flags then hdr := 'CRUSHING DEFEAT ON THE FIELD!'
    else hdr := 'DEFEAT ON THE FIELD';
    hdrCol := COL_GOLD;
  end;
  UiTextCenter(11, hdr + '  (Rounds: ' + FmtInt(res.RoundsFought) + ')', hdrCol);
  UiWrapText(8, 21, ST_COLS, 2, res.Summary, COL_IVORY, used);
  y := 21 + used * 9 + 2;
  UiHLine(8, UI_W - 9, y, COL_GOLD);
  Inc(y, 3);
  UiText(8,   y, 'YOUR HOST (' + myNm + '): ' + FmtComma(myInit) + ' fielded', COL_AQUA);
  UiText(328, y, 'FOE HOST (' + foeNm + '): ' + FmtComma(foeInit) + ' fielded', COL_GOLD);
  Inc(y, 9);
  UiText(8,   y, 'Slain:' + FmtComma(myLoss) + ' Cap:' + FmtComma(myCap) + ' Sick:' + FmtComma(mySick), COL_IVORY);
  UiText(328, y, 'Slain:' + FmtComma(foeLoss) + ' Cap:' + FmtComma(foeCap) + ' Sick:' + FmtComma(foeSick), COL_IVORY);
  if Length(res.NavalReport) > 0 then
    UiText(8, 65, Copy(res.NavalReport, 1, ST_COLS), COL_AQUA);
  StFootBar('[Any key] Continue Campaign Season');
  if StReadChoice = #0 then ;
end;

procedure StCbSeasonTick(season: Byte; const stageText: string);
begin
  StDrawSundial(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], season, stageText);
end;

function StCbVisitPrompt(const ev: TBattleEvent; camp: PCampaign): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  StDrawScene(GFX_SCENE_CAMP, gWorld, p);
  UiText(8, 11, 'URGENT FIELD DISPATCH!', COL_GOLD);
  UiWrapText(8, 20, ST_COLS, 2, ev.Desc, COL_IVORY, used);
  StCbVisitPrompt := StAsk('Ride out to take personal command from Round 2?', False, False) = 'y';
end;

function StCbPostStay(camp: PCampaign): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  StDrawScene(GFX_SCENE_CAMP, gWorld, p);
  UiText(8, 11, 'THE BATTLE IS OVER  --  FIELD COMMAND CAMP', COL_GOLD);
  UiText(8, 22, 'If you stay with the army, your Deputy governs the capital in spring.', COL_AQUA);
  StCbPostStay := StAsk('Stay in the field with the army next season?', False, False) = 'y';
end;

function StCbTransit(atk, tgt: TNationId; troops: TTroops; canGoAround: Boolean): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxEnvoy;
  StDrawScene(GFX_SCENE_MARCH, gWorld, p);
  UiText(8, 11, 'FOREIGN MILITARY PASSAGE REQUEST', COL_GOLD);
  UiText(8, 20, Copy(NationName(atk) + ' (' + FmtComma(troops) +
         ') asks passage vs ' + NationName(tgt) + '.', 1, ST_COLS), COL_IVORY);
  UiText(8, 28, 'Grant: +8 ' + NationShort(atk) + ', -12 ' + NationShort(tgt) +
         '  |  Deny: -10 ' + NationShort(atk), COL_AQUA);
  StCbTransit := StAsk('Grant military passage across our territory?', False, False) = 'y';
end;

function StCbMilitia(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
var
  p: PNation;
  ch: Char;
  v: LongInt;
  m: TStMenu;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  StCbMilitia := 0;
  repeat
    StDrawScene(GFX_SCENE_MUSTER, gWorld, p);
    UiText(8, 11, 'EMERGENCY HOME MILITIA CALL-UP', COL_GOLD);
    UiText(8, 20, Copy(cap.Summary, 1, ST_COLS), COL_IVORY);
    UiText(8, 29, 'Militia serve for 1 year; casualties reduce free citizen population.', COL_AQUA);
    StMenuInit(m, 1, 0);
    StMenuAdd(m, 8, 40, 624, 'y', '[Y] Raise Maximum Citizen Militia (' + FmtComma(cap.MaxTroops) + ' troops)', COL_GOLD);
    StMenuAdd(m, 8, 51, 624, 'c', '[C] Raise Custom Number of Citizens', COL_IVORY);
    StMenuAdd(m, 8, 62, 624, 'n', '[N] Keep Citizens at Home (Raise None)', COL_AQUA);
    StFootBar('[Arrows/Y/C/N] Select   [Enter] Confirm');
    ch := StMenuRun(m, '');
    if ch = 'y' then begin StCbMilitia := cap.MaxTroops; Exit; end
    else if ch = 'n' then Exit
    else if ch = 'c' then
      if StPromptNum('Raise how many militia (200-' + FmtComma(cap.MaxTroops) + ')?', v) then
      begin
        if v >= 200 then begin StCbMilitia := MinL(v, cap.MaxTroops); Exit; end;
        StNotice(False, 'The least that can be raised is 200 citizens.');
      end;
  until False;
end;

function StCbEnvoy(const pr: TEnvoyProposal): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxEnvoy;
  StDrawScene(GFX_SCENE_ENVOYS, gWorld, p);
  UiText(8, 11, UpperStr(Copy(pr.Title, 1, 74)), COL_GOLD);
  UiWrapText(8, 20, ST_COLS, 2, pr.Text, COL_IVORY, used);
  StCbEnvoy := StAsk('[Y] ' + Copy(pr.AcceptText, 1, 24) + '  /  [N] ' + Copy(pr.RefuseText, 1, 24),
                     False, False) = 'y';
end;

function StCbTacticChooser(const me, enemy: TBattleSide; roundNum: Integer;
                           const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
var
  p: PNation;
  list: array[0..7] of TTactic;
  cnt, i, recIdx: Integer;
  rec: TTactic;
  reason: string;
  ch: Char;
  m: TStMenu;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  StDrawScene(gCurBattleArt, gWorld, p);
  AdviseBattleTactic(me, enemy, roundNum, rec, reason);
  UiText(8, 11, 'RD ' + FmtInt(roundNum) + ' | YOU:' + FmtComma(me.Troops) +
         ' (Mor ' + FmtFx0(me.Morale) + ') vs FOE:' + FmtComma(enemy.Troops) +
         ' (Mor ' + FmtFx0(enemy.Morale) + ') | ' + TerrainName(me.Terrain), COL_GOLD);
  if IsMilitiaForce(me) then
    UiText(8, 20, FitStr('Militia (irregular) | Rec: ' + ShortTactic(rec), ST_COLS), COL_AQUA)
  else
    UiText(8, 20, FitStr('Counsel: ' + ShortTactic(rec) + ' -- ' + reason, ST_COLS), COL_AQUA);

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

  StMenuInit(m, 2, recIdx);
  for i := 0 to cnt - 1 do
    StMenuAdd(m, 8 + (i div 4) * 316, 30 + (i mod 4) * 10, 306, Chr(Ord('1') + i),
              '[' + FmtInt(i + 1) + '] ' + ShortTactic(list[i]), COL_IVORY);
  StFootBar('[Arrows/1-' + FmtInt(cnt) + '] Choose Tactic   [Enter] Execute');
  ch := StMenuRun(m, 'q');
  if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
  begin
    SfxClick;
    StCbTacticChooser := list[Ord(ch) - Ord('1')];
  end
  else StCbTacticChooser := rec;
end;

{ ---- Full-Page 80-Col Year-End Summary & Endgame ---- }

procedure StYearSummary(w: PWorld; p: PNation; const before: TYearStart;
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

  StPageBegin('YEAR ' + FmtInt(sum.Year) + ' CHRONICLE  --  ' + UpperStr(NationName(p^.Id)), w, p);
  if Length(sum.ClimateMsg) > 0 then
    StPageWrap('Climate: ' + sum.ClimateMsg, COL_AQUA);
  StPageLn('THE YEAR''S RECKONING:', COL_GOLD);
  StPageLn('  Treasury:   ' + FmtFx0(before.Treasury) + ' -> ' + FmtFx0(p^.Treasury) +
           ' (' + FmtSignedFx1(dTreas) + ')     Granaries: ' + FmtFx0(p^.GrainStores) +
           'k (' + FmtSignedFx1(dGrain) + 'k)', COL_IVORY);
  StPageLn('  Population: ' + FmtPopK(p^.TotalPop) + ' (' + FmtSignedFx1(dPop) +
           'k)     Civic Cap: ' + FmtFx1(p^.Greer.Capital) + ' (' + FmtSignedFx1(dCap) + ')', COL_IVORY);
  StPageLn('  Stability:  ' + FmtFx0(p^.Stability) + ' (' + FmtSignedFx1(dStab) +
           ')     Army:      ' + FmtComma(p^.StandingTroops) + ' (' + FmtSigned(dTroops) + ')', COL_IVORY);

  if sum.DeputyRep.Count > 0 then
  begin
    StPageLn('DEPUTY REPORT:', COL_GOLD);
    nd := sum.DeputyRep.Head;
    while nd <> nil do begin StPageWrap('  ' + nd^.Text, COL_AQUA); nd := nd^.Next; end;
  end;
  if sum.BattleCount > 0 then
  begin
    StPageLn('BATTLES THIS YEAR:', COL_GOLD);
    for i := 0 to Integer(sum.BattleCount) - 1 do
    begin
      StPageWrap('* ' + sum.Battles[i].Summary, COL_IVORY);
      if Length(sum.Battles[i].NavalReport) > 0 then
        StPageWrap('  ' + sum.Battles[i].NavalReport, COL_AQUA);
    end;
  end;
  if sum.BattleNotes.Count > 0 then
  begin
    nd := sum.BattleNotes.Head;
    while nd <> nil do begin StPageWrap('  ' + nd^.Text, COL_IVORY); nd := nd^.Next; end;
  end;
  if sum.PlayerNotes.Count > 0 then
  begin
    StPageLn('REALM EVENTS:', COL_GOLD);
    nd := sum.PlayerNotes.Head;
    while nd <> nil do begin StPageWrap('- ' + nd^.Text, COL_IVORY); nd := nd^.Next; end;
  end;
  if sum.WorldNews.Count > 0 then
  begin
    StPageLn('WORLD AFFAIRS:', COL_AQUA);
    nd := sum.WorldNews.Head;
    while nd <> nil do begin StPageWrap('. ' + nd^.Text, COL_IVORY); nd := nd^.Next; end;
  end;
  if not p^.IsAlive then StPageEnd('[Any key] The realm has fallen')
  else if w^.Core.GameOver then StPageEnd('[Any key] The chronicle concludes')
  else StPageEnd('[Any key] Enter Spring of Year ' + FmtInt(w^.Core.Year));
end;

function StEndgame(w: PWorld): Boolean;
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

  StPageBegin('THE CHRONICLE CONCLUDES  --  YEAR ' + FmtInt(w^.Core.Year), w, p);
  StPageLn('EPITAPH: ' + UpperStr(title), COL_GOLD);
  if not p^.IsAlive then
    StPageWrap(NationName(p^.Id) + ' fell in Year ' + FmtInt(w^.Core.Year) +
               ' to ' + NationName(p^.ConqueredBy) + '.', COL_GOLD)
  else
    StPageWrap(NationName(p^.Id) + ' endures through Year ' + FmtInt(w^.Core.Year) +
               ' with ' + FmtInt(p^.Provinces) + ' provinces, ' + FmtPopK(p^.TotalPop) +
               ' people, and Prestige ' + FmtFx0(p^.Prestige) + '.', COL_AQUA);
  StPageLn('THEN AND NOW:', COL_GOLD);
  StPageLn('  Provinces: ' + FmtInt(startN^.Provinces) + ' -> ' + FmtInt(p^.Provinces) +
           '     Population: ' + FmtPopK(startN^.TotalPop) + ' -> ' + FmtPopK(p^.TotalPop), COL_IVORY);
  StPageLn('  Capital:   ' + FmtFx0(startN^.Greer.Capital) + ' -> ' + FmtFx0(p^.Greer.Capital) +
           '     Prestige:   ' + FmtFx0(startN^.Prestige) + ' -> ' + FmtFx0(p^.Prestige), COL_IVORY);
  Dispose(startN);

  shortNm := NationShort(p^.Id);
  shown := 0;
  nd := w^.Chronicle.Head;
  while (nd <> nil) and (shown < 3) do
  begin
    if (Pos(shortNm, nd^.Text) > 0) or (Pos(NationName(p^.Id), nd^.Text) > 0) then
    begin
      if shown = 0 then StPageLn('MEMORABLE MOMENTS:', COL_GOLD);
      StPageWrap('* ' + nd^.Text, COL_IVORY);
      Inc(shown);
    end;
    nd := nd^.Next;
  end;

  StPageLn('FINAL WORLD STANDINGS:', COL_GOLD);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      StPageLn('  ' + PadR(NationShort(n^.Id), 16) + ' Prov:' + PadL(FmtInt(n^.Provinces), 2) +
               '  Pop:' + PadL(FmtPopK(n^.TotalPop), 6) + '  Cap:' + PadL(FmtFx0(n^.Greer.Capital), 4) +
               '  Prestige:' + PadL(FmtFx0(n^.Prestige), 4), COL_IVORY)
    else
      StPageLn('  ' + PadR(NationShort(n^.Id), 16) + ' [FALLEN]', COL_AQUA);
  end;
  if p^.IsAlive then StEndgame := StConfirm('Continue ruling in Endless Mode?')
  else begin StPageEnd('[Any key] Return to Title'); StEndgame := False; end;
end;

{ ---- Realm Menu, Council Hall & Field Camp ---- }

function StRealmMenuScreen(w: PWorld; p: PNation; var mapJump: Boolean): string;
var
  m: TStMenu;
  ch: Char;
  sel: Integer;
begin
  StRealmMenuScreen := '';
  mapJump := False;
  sel := 0;
  repeat
    gStLastArt := ST_ART_NONE;
    AtariSetLayout(LAYOUT_PAGE);
    UiClear(COL_BG);
    StTopBar(w, p);
    UiText(16, 14, 'REALM MENU  --  ' + UpperStr(NationName(p^.Id)), COL_GOLD);
    UiHLine(16, UI_W - 17, 23, COL_GOLD);

    StMenuInit(m, 1, sel);
    StMenuAdd(m, 24, 30,  592, 'm', '[M] Live Mediterranean Map of Kalyria (Territories & Envoys)', COL_IVORY);
    StMenuAdd(m, 24, 43,  592, 'l', '[L] Detailed Realm & Economic Ledger', COL_IVORY);
    StMenuAdd(m, 24, 56,  592, 'b', '[B] Full Spring Briefing from Deputy', COL_IVORY);
    StMenuAdd(m, 24, 69,  592, 'c', '[C] Read the Chronicle of Kalyria', COL_IVORY);
    StMenuAdd(m, 24, 82,  592, 's', '[S] Save / Load Chronicle', COL_AQUA);
    StMenuAdd(m, 24, 95,  592, 'a', '[A] 32-Color Split-Band Fresco Art Gallery', COL_AQUA);
    StMenuAdd(m, 24, 108, 592, 'p', '[P] Sound: ' + SndModeName(gSndMode) + ' (Cycle)', COL_AQUA);
    StMenuAdd(m, 24, 121, 592, 'v', '[V] Prose Detail: ' + TextModeLabel + ' (Toggle)', COL_AQUA);
    StMenuAdd(m, 24, 138, 592, '0', '[0] End Year & Play Out Consequences', COL_GOLD);
    StMenuAdd(m, 24, 155, 592, 't', '[T] Return to Title Screen', COL_GOLD);
    StMenuAdd(m, 24, 168, 592, 'q', '[Q] Quit to Atari TOS', COL_GOLD);

    StFootBar('[Arrows] Select   [Enter] Open   [Esc] Back to Council Hall');
    ch := StMenuRun(m, '');
    sel := m.Sel;
    if ch = KEY_ESC then Exit
    else if ch = 'm' then begin mapJump := True; Exit; end
    else if ch = 'l' then StShowLedger(w, p)
    else if ch = 'b' then
    begin
      if StShowBriefing(w, p) = 'm' then begin mapJump := True; Exit; end;
    end
    else if ch = 'c' then StShowChronicle(w, p)
    else if ch = 's' then
    begin
      if StSaveLoadModal(w) then begin StRealmMenuScreen := 'reload'; Exit; end;
    end
    else if ch = 'a' then StShowArtGallery(w, p)
    else if ch = 'p' then begin gSndMode := SndNextMode(gSndMode); SfxClick; end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = '0' then begin StRealmMenuScreen := 'advance'; Exit; end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not StLeaveGame(w) then Continue;
      if ch = 't' then StRealmMenuScreen := 'title' else StRealmMenuScreen := 'quit';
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
    col := COL_GOLD;
  end
  else if p^.StandingTroops = 0 then
  begin
    msg := '! We have no soldiers! Recruit immediately at [3] Marshal';
    col := COL_GOLD;
  end
  else if (gb.Net < -FxI(8)) and (p^.GrainStores >= FxI(30)) and (not w^.AnyWar(p^.Id)) then
  begin
    msg := '* Granaries falling: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := COL_GOLD;
  end
  else if p^.GrainStores < FxI(30) then
  begin
    msg := '! Granaries critically low: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := COL_GOLD;
  end
  else if w^.AnyWar(p^.Id) then
  begin
    msg := '! Realm AT WAR! Review forces at [3] Marshal & Live Map [M]';
    col := COL_GOLD;
  end
  else if p^.Treasury < FxI(40) then
  begin
    msg := '* Treasury running low (' + FmtFx0(p^.Treasury) + ' ' + NationCurrency(p^.Id) + ')';
    col := COL_GOLD;
  end
  else if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
  begin
    msg := '* Priesthood petition awaits your word in [5] Temple';
    col := COL_GOLD;
  end
  else
  begin
    msg := '* Council Hall (' + Copy(p^.DeputyTitled, 1, 24) + '): realm stands in fair order.';
    col := COL_AQUA;
  end;
end;

function StCouncilHall(w: PWorld; p: PNation; startMode: Byte): string;
var
  ch, mapAct: Char;
  hl, stNote, scNote, maNote, enNote, tmNote, subRes: string;
  hlCol: Byte;
  envoyNat: TNationId;
  m: TStMenu;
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
      if StShowBriefing(w, p) = 'm' then wantMap := True;
    end;
    if wantMap then
    begin
      wantMap := False;
      mapAct := StShowMap(w, False, envoyNat);
      if mapAct = '0' then begin StCouncilHall := 'advance'; Exit; end
      else if mapAct = 'b' then begin wantBrief := True; Continue; end
      else if (mapAct = 'e') and (envoyNat <> NAT_NONE) then
      begin
        StDoorEnvoys(w, p, envoyNat);
        wantMap := True;
        Continue;
      end;
      envoyNat := NAT_NONE;
    end;

    StDrawScene(StCityArtId(p), w, p);
    HallHeadline(w, p, hl, hlCol);
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);

    case p^.Policy.TaxLevel of
      taxLow: stNote := 'Low tax';
      taxModerate: stNote := 'Mod tax';
      taxHeavy: stNote := 'Heavy tax';
    else stNote := 'Punitive';
    end;
    if p^.Policy.CoinPolicy = coinSound then stNote := stNote + ', sound coin'
    else stNote := stNote + ', debased';
    stNote := stNote + ' (' + FmtSignedFx1(bd.Surplus) + ')';

    if p^.Tech.Focus = tfNone then scNote := 'Scholarship paused'
    else scNote := TechFocusName(p^.Tech.Focus) + ' (' + PatronName(p^.Policy.TechPatronage) + ')';

    maNote := FmtComma(p^.StandingTroops) + ' troops, ' + FmtInt(p^.Fleet) + ' ships';
    if w^.CampCount > 0 then maNote := maNote + ' [Camp]';

    if w^.WarCount(p^.Id) > 0 then
      enNote := 'At WAR (' + FmtInt(w^.WarCount(p^.Id)) + ') | ' + FmtInt(w^.TradeCount(p^.Id)) + ' trade'
    else if w^.TradeCount(p^.Id) > 0 then
      enNote := 'Peace (' + Pluralize(w^.TradeCount(p^.Id), 'trade pact', 'trade pacts') + ')'
    else
      enNote := 'At peace with all realms';

    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      tmNote := 'PETITION AWAITING REPLY!'
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      tmNote := 'Vow vs ' + NationShort(p^.Religion.Pending.TargetNat) + ' (' +
                FmtInt(p^.Religion.Pending.YearsLeft) + 'y)'
    else tmNote := RelShort(p^.Religion.StateRel) + ' (Sat ' + FmtFx0(p^.Religion.Satisfaction) + ')';

    UiText(8, 11, Copy(hl, 1, ST_COLS), hlCol);
    UiHLine(8, UI_W - 9, 20, COL_GOLD);

    StMenuInit(m, 1, sel);
    StMenuAdd(m, 8, 22, 476, '1', '[1] Steward  -- ' + Copy(stNote, 1, 39), COL_IVORY);
    StMenuAdd(m, 8, 33, 476, '2', '[2] Scholars -- ' + Copy(scNote, 1, 39), COL_IVORY);
    StMenuAdd(m, 8, 44, 476, '3', '[3] Marshal  -- ' + Copy(maNote, 1, 39), COL_IVORY);
    StMenuAdd(m, 8, 55, 476, '4', '[4] Envoys   -- ' + Copy(enNote, 1, 39), COL_IVORY);
    StMenuAdd(m, 8, 66, 476, '5', '[5] Temple   -- ' + Copy(tmNote, 1, 39), COL_IVORY);
    StMenuAddBtn(m, 496, 24, 136, 'm', '[M] Live Map', COL_AQUA);
    StMenuAddBtn(m, 496, 42, 136, '6', '[6] Realm Menu', COL_IVORY);
    StMenuAddBtn(m, 496, 60, 136, '0', '[0] End Year', COL_GOLD);

    StFootBar('[Arrows/1-5] Door   [M] Map   [6] Menu   [L] Ledger   [0] End Year');
    ch := StMenuRun(m, 'lbcastqv');
    sel := m.Sel;

    if ch = '0' then begin StCouncilHall := 'advance'; Exit; end
    else if ch = '1' then StDoorSteward(w, p)
    else if ch = '2' then StDoorScholars(w, p)
    else if ch = '3' then StDoorMarshal(w, p)
    else if ch = '4' then StDoorEnvoys(w, p, NAT_NONE)
    else if ch = '5' then StDoorTemple(w, p)
    else if (ch = '6') or (ch = KEY_ESC) then
    begin
      subRes := StRealmMenuScreen(w, p, mapJump);
      if Length(subRes) > 0 then begin StCouncilHall := subRes; Exit; end;
      if mapJump then wantMap := True;
    end
    else if ch = 'm' then wantMap := True
    else if ch = 'l' then StShowLedger(w, p)
    else if ch = 'b' then wantBrief := True
    else if ch = 'c' then StShowChronicle(w, p)
    else if ch = 'a' then StShowArtGallery(w, p)
    else if ch = 's' then
    begin
      if StSaveLoadModal(w) then begin StCouncilHall := 'reload'; Exit; end;
    end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not StLeaveGame(w) then Continue;
      if ch = 't' then StCouncilHall := 'title' else StCouncilHall := 'quit';
      Exit;
    end;
  until False;
end;

function StFieldCamp(w: PWorld; p: PNation): string;
var
  c: PCampaign;
  ch: Char;
  msg, lastMsg, stLine: string;
  lastOk: Boolean;
  envoyNat: TNationId;
  m: TStMenu;
  sel: Integer;
  stCol: Byte;
begin
  c := w^.FindCampaignById(p^.RulerCampId);
  if c = nil then
  begin
    Include(p^.Flags, nfRulerInCapital);
    p^.RulerCampId := 0;
    StFieldCamp := 'advance';
    Exit;
  end;
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    StDrawScene(GFX_SCENE_CAMP, w, p);
    UiText(8, 11, 'FIELD CAMP -- vs ' + UpperStr(NationName(c^.Defender)) +
           ' (' + ObjectiveName(c^.Objective) + ')', COL_GOLD);
    stLine := FmtComma(c^.Troops) + ' troops | Prog ' + FmtFx0(c^.Progress) +
              '% | Sup ' + FmtFx0(c^.SupplyLevel) + '%';
    if c^.MarchYearsLeft > 0 then stLine := stLine + ' | March(1y)';
    if c^.DeadOfSickness > 0 then stLine := stLine + ' | Fev -' + FmtComma(c^.DeadOfSickness);
    if c^.SupplyLevel < FxI(45) then
    begin stLine := '! STARVING: ' + stLine; stCol := COL_GOLD; end
    else stCol := COL_AQUA;
    UiText(8, 20, Copy(stLine, 1, ST_COLS), stCol);

    StMenuInit(m, 3, sel);
    StMenuAdd(m, 8,   30, 240, '1', '[1] Stay & Advance Year', COL_GOLD);
    StMenuAdd(m, 8,   39, 240, '2', '[2] Ride Home to Capital', COL_IVORY);
    StMenuAdd(m, 8,   48, 240, '3', '[3] Recall Host Home', COL_IVORY);
    StMenuAdd(m, 8,   57, 240, 's', '[S] Supply: ' + SupplyModeName(c^.SupplyMode), COL_AQUA);
    StMenuAdd(m, 260, 30, 180, '4', '[4] Live Map', COL_AQUA);
    StMenuAdd(m, 260, 39, 180, '5', '[5] Realm Ledger', COL_IVORY);
    StMenuAdd(m, 260, 48, 180, '6', '[6] Chronicle', COL_IVORY);
    StMenuAdd(m, 260, 57, 180, '7', '[7] Save / Load', COL_AQUA);
    StMenuAdd(m, 456, 30, 174, 't', '[T] Title Screen', COL_GOLD);
    StMenuAdd(m, 456, 39, 174, 'q', '[Q] Quit Game', COL_GOLD);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows] Select   [Enter] Order   [1/0] End Year');

    ch := StMenuRun(m, '08');
    sel := m.Sel;
    if (ch = '1') or (ch = '0') then begin StFieldCamp := 'advance'; Exit; end
    else if ch = '2' then
    begin
      if StConfirm('Hand command to your general and ride home?') then
      begin RulerComesHome(w, c); StFieldCamp := 'advance'; Exit; end;
    end
    else if ch = '3' then
    begin
      if StConfirm('Recall the host and end this campaign?') then
      begin RecallCampaign(w, c); StFieldCamp := 'advance'; Exit; end;
    end
    else if ch = 's' then
    begin
      lastOk := SetCampSupplyMode(w, c^.Id, TSupplyMode((Ord(c^.SupplyMode) + 1) mod 3), msg);
      StReport(lastOk, lastMsg, lastOk, msg);
    end
    else if ch = '4' then
    begin
      envoyNat := NAT_NONE;
      if StShowMap(w, True, envoyNat) = '0' then begin StFieldCamp := 'advance'; Exit; end;
    end
    else if ch = '5' then StShowLedger(w, p)
    else if ch = '6' then StShowChronicle(w, p)
    else if (ch = '7') or (ch = '8') then
    begin
      if StSaveLoadModal(w) then begin StFieldCamp := 'reload'; Exit; end;
    end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not StLeaveGame(w) then Continue;
      if ch = 't' then StFieldCamp := 'title' else StFieldCamp := 'quit';
      Exit;
    end;
  until False;
end;

function StMainLoop(startOnMap: Boolean): string;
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
      if not StEndgame(gWorld) then begin StMainLoop := 'title'; Exit; end;
      gWorld^.Core.EndlessMode := True;
      gWorld^.Core.GameOver := False;
      Continue;
    end;

    if not p^.RulerInCap then
    begin
      depNotes.Init;
      DeputySpring(gWorld, depNotes);
      depNotes.Clear;
      outcome := StFieldCamp(gWorld, p);
    end
    else
    begin
      outcome := StCouncilHall(gWorld, p, startMode);
      startMode := 0;
    end;

    if (outcome = 'quit') or (outcome = 'title') then begin StMainLoop := outcome; Exit; end;
    if outcome = 'reload' then begin startMode := 1; Continue; end;

    CaptureYearStart(p, before);
    FillChar(opts, SizeOf(opts), 0);
    opts.VisitPrompt := StCbVisitPrompt;
    opts.TacticChooser := StCbTacticChooser;
    opts.PostVisitStay := StCbPostStay;
    opts.DeputyAlreadyRan := True;
    opts.BattleAnnounce := StCbBattleAnn;
    opts.PreBattleBrief := StCbPreBrief;
    opts.RoundReport := StCbRoundReport;
    opts.BattleAfter := StCbBattleAfter;
    opts.TransitPrompt := StCbTransit;
    opts.MilitiaPrompt := StCbMilitia;
    opts.EnvoyPrompt := StCbEnvoy;
    opts.SeasonTick := StCbSeasonTick;

    New(sum);
    SimulateYear(gWorld, opts, sum^);
    StYearSummary(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], before, sum^);
    sum^.Done;
    Dispose(sum);
    startMode := 2;
  until False;
end;

procedure StAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string);
var
  ch: Char;
  w2: PWorld;
  err: string;
  dummyNat: TNationId;
  titleSel: Integer;
begin
  titleSel := 0;
  gSndDefer := True;
  StResetArtCache;

  if Length(loadPath) > 0 then
  begin
    w2 := LoadWorldBin(loadPath, err);
    if w2 <> nil then
    begin
      gWorld := w2;
      if StMainLoop(True) = 'quit' then begin gSndDefer := False; Exit; end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else
      StNotice(False, 'Failed to load ' + loadPath + ': ' + err);
  end;

  SfxTitle;
  repeat
    ch := StTitleMenu(titleSel);
    if ch = '1' then
    begin
      if StSetupNewGame(hasSeed, fixedSeed) then
      begin
        if StMainLoop(True) = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '2' then
    begin
      if StLoadMenu then
      begin
        if StMainLoop(True) = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '3' then
    begin
      if StShowMap(nil, False, dummyNat) = #0 then ;
    end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = 's' then begin gSndMode := SndNextMode(gSndMode); SfxClick; end
    else if (ch = 'q') or (ch = KEY_ESC) then Break;
  until False;

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  gSndDefer := False;
end;

end.
