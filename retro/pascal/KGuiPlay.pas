{$I KDefs.inc}
unit KGuiPlay;

{ Persistent 320x200 graphical game loop:
  - Starts on the Live Organic Map with flashing player capital dot
  - Full-width Council Hall doors + upper-right [6] Menu button -> Realm Menu
  - Arrow-key highlighting + Enter AND direct hotkeys on every screen
  - Field Camp, Battle/Tactics/Envoy/Transit/Militia callbacks, Year-End & Endgame }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KSim, KSave, KChron,
     KGfx, KSound, KCliBase, KGuiCore, KGuiDoor;

function GuiAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string): Boolean;

implementation

var
  gCurBattleArt: Word;
  gCurModSum: string;
  gCurNavRep: string;

{ ---- Graphical Simulation Callbacks (stay cleanly inside 320x200 mode) ---- }

procedure GuiCbBattleAnn(const ev: TBattleEvent; camp: PCampaign);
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
  GuiDrawScene(gCurBattleArt, gWorld, p);
  if Length(ev.FifthColumn) > 0 then
  begin
    GfxText57(4, 119, 'TREACHERY AT THE GATES!', 12);
    GfxWrapText(4, 131, GUI_COLS, 5, ev.FifthColumn, 15, used);
  end
  else
  begin
    if bfMeeting in ev.Flags then hdr := 'MEETING ENGAGEMENT: '
    else if bfSurprise in ev.Flags then hdr := 'SURPRISE ATTACK: '
    else hdr := 'BATTLE DISPATCH: ';
    GfxText57(4, 119, hdr + NationShort(ev.Attacker) + ' vs ' + NationShort(ev.Defender), 14);
    GfxText57(4, 130, FmtComma(ev.AtkTroops) + ' vs ' +
              FmtComma(ev.DfnTroops + ev.DfnMilitia) + ' troops  |  ' +
              TerrainName(ev.Terrain) + ' / ' + WeatherName(ev.Weather), 15);
    if Length(ev.Desc) > 0 then
      GfxWrapText(4, 141, GUI_COLS, 4, ev.Desc, 7, used);
  end;
  GuiFootBar('[Any key] Continue to Battle');
  if GuiReadChoice = #0 then ;
end;

procedure GuiCbPreBrief(const modSum, navRep: string);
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

procedure GuiCbRoundReport(const atkS, dfnS: TBattleSide; const rep: TBattleRoundRep;
                           playerIsAtk: Boolean);
var
  p: PNation;
  me, foe: TBattleSide;
  myCas, myCap, foeCas, foeCap: TTroops;
  myMorW, myMor, foeMorW, foeMor: TFixed;
  myTac, foeTac: TTactic;
  used, y: Integer;
  hdr, ln, edgeS: string;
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

  { Ensure battle artwork is visible behind the courier dispatch card }
  if gGuiLastArt <> gCurBattleArt then
  begin
    GfxBeginFrame;
    GuiTopBar(gWorld, p);
    GfxDrawArt(gCurBattleArt, 10);
    GuiPaneClear;
  end
  else if gGfxMode = GFX_EGA320 then
  begin
    GfxBeginFrame;
    GuiTopBar(gWorld, p);
    GfxDrawArt(gCurBattleArt, 10);
    GuiPaneClear;
  end;

  { Framed courier note from the field overlaid on top of the battlefield }
  GfxFillRect(8, 16, 311, 184, GuiBarBgCol);
  GfxDrawBox(8, 16, 311, 184, 6);
  GfxDrawBox(10, 18, 309, 182, 14);

  hdr := 'FIELD DISPATCH -- ROUND ' + FmtInt(rep.RoundNum);
  if rep.CmdControlled then hdr := hdr + ' (GENERAL LED)';
  GfxText57Center(22, hdr, 14);
  GfxHLine(14, 305, 31, 6);

  GfxText57(15, 34, Copy('YOUR ORDER: ' + ShortTactic(myTac), 1, 48), 11);
  GfxText57(15, 43, Copy('FOE ORDER:  ' + ShortTactic(foeTac), 1, 48), 7);

  { Full narrative assessment from the field }
  GfxWrapText(15, 54, 48, 3, rep.Narrative, 15, used);
  y := 54 + used * 8 + 3;
  if y < 74 then y := 74;
  GfxHLine(14, 305, y, 8);
  Inc(y, 4);

  { Player host casualties, prisoners, morale & camp sickness }
  GfxText57(15, y, Copy('YOUR HOST (' + me.Name + '): ' + FmtComma(me.Troops) + ' ready', 1, 48), 14);
  Inc(y, 9);
  GfxText57(19, y, Copy('Slain ' + FmtComma(myCas) + ' | Capt ' + FmtComma(myCap) +
            ' | Mor ' + FmtFx0(myMorW) + '->' + FmtFx0(myMor), 1, 47), 12);
  Inc(y, 9);
  ln := '';
  if me.Sick > 0 then ln := 'Sick out: ' + FmtComma(me.Sick);
  if me.MilitiaTroops > 0 then
  begin
    if Length(ln) > 0 then ln := ln + ' | ';
    ln := ln + 'Mil: ' + FmtComma(me.MilitiaTroops);
  end;
  if me.Fatigue >= FxI(20) then
  begin
    if Length(ln) > 0 then ln := ln + ' | ';
    ln := ln + 'Fatigue ' + FmtFx0(me.Fatigue) + '%';
  end;
  if Length(ln) > 0 then
  begin
    GfxText57(19, y, Copy(ln, 1, 47), 7);
    Inc(y, 9);
  end;

  Inc(y, 2);
  { Enemy host casualties, prisoners, morale & camp sickness }
  GfxText57(15, y, Copy('FOE HOST (' + foe.Name + '): ' + FmtComma(foe.Troops) + ' ready', 1, 48), 12);
  Inc(y, 9);
  GfxText57(19, y, Copy('Slain ' + FmtComma(foeCas) + ' | Capt ' + FmtComma(foeCap) +
            ' | Mor ' + FmtFx0(foeMorW) + '->' + FmtFx0(foeMor), 1, 47), 10);
  Inc(y, 9);
  ln := '';
  if foe.Sick > 0 then ln := 'Sick out: ' + FmtComma(foe.Sick);
  if foe.MilitiaTroops > 0 then
  begin
    if Length(ln) > 0 then ln := ln + ' | ';
    ln := ln + 'Mil: ' + FmtComma(foe.MilitiaTroops);
  end;
  if foe.Fatigue >= FxI(20) then
  begin
    if Length(ln) > 0 then ln := ln + ' | ';
    ln := ln + 'Fatigue ' + FmtFx0(foe.Fatigue) + '%';
  end;
  if Length(ln) > 0 then
  begin
    GfxText57(19, y, Copy(ln, 1, 47), 7);
    Inc(y, 9);
  end;

  if (rep.RoundNum = 1) and (Length(gCurNavRep) > 0) and (y <= 144) then
  begin
    Inc(y, 2);
    GfxWrapText(15, y, 48, 2, gCurNavRep, 11, used);
    Inc(y, used * 8);
  end;

  { Battlefield edge / breaking status }
  if (foe.Troops <= 0) or (foe.Morale < FxI(18)) then
  begin edgeS := foe.Name + '''s line is breaking!'; eCol := 10; end
  else if (me.Troops <= 0) or (me.Morale < FxI(18)) then
  begin edgeS := 'Our line is wavering!'; eCol := 12; end
  else if rep.Edge = me.Name then
  begin edgeS := 'Edge: ' + me.Name + ' holds the momentum.'; eCol := 10; end
  else if rep.Edge = foe.Name then
  begin edgeS := 'Edge: ' + foe.Name + ' presses the advantage.'; eCol := 12; end
  else
  begin edgeS := 'Edge: Evenly contested along the line.'; eCol := 14; end;

  GfxHLine(14, 305, 162, 8);
  GfxText57Center(166, Copy(edgeS, 1, 48), eCol);
  if (myTac = tacWithdraw) or (foeTac = tacWithdraw) or
     (foe.Troops <= 0) or (foe.Morale < FxI(18)) or
     (me.Troops <= 0) or (me.Morale < FxI(18)) or (rep.RoundNum >= 5) then
    GfxText57Center(174, '[Press any key for battle report]', 14)
  else
    GfxText57Center(174, '[Press any key for next round]', 14);
  GuiFootBar('[Any key] Continue Battle');
  gGuiLastArt := GUI_ART_NONE;
  if GuiReadChoice = #0 then ;
end;

procedure GuiCbBattleAfter(const res: TBattleResult; playerIsAtk: Boolean);
var
  p: PNation;
  pWon: Boolean;
  hdr, myNm, foeNm, extra: string;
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

  if gGfxMode = GFX_EGA320 then
  begin
    GfxBeginFrame;
    GuiTopBar(gWorld, p);
    GfxDrawArt(gCurBattleArt, 10);
    GuiPaneClear;
  end
  else
    GuiTopBar(gWorld, p);

  GfxFillRect(8, 16, 311, 184, GuiBarBgCol);
  GfxDrawBox(8, 16, 311, 184, 6);
  GfxDrawBox(10, 18, 309, 182, 14);

  if pWon then
  begin
    if brOverwhelming in res.Flags then hdr := 'OVERWHELMING VICTORY!'
    else hdr := 'VICTORY ON THE FIELD!';
    hdrCol := 10;
  end
  else
  begin
    if brOverwhelming in res.Flags then hdr := 'CRUSHING DEFEAT!'
    else hdr := 'DEFEAT ON THE FIELD';
    hdrCol := 12;
  end;
  GfxText88Center(23, hdr, hdrCol);
  GfxHLine(14, 305, 34, 6);

  GfxWrapText(15, 38, 48, 3, res.Summary, 15, used);
  y := 38 + used * 8 + 4;
  if Length(res.NavalReport) > 0 then
  begin
    GfxWrapText(15, y, 48, 2, res.NavalReport, 11, used);
    Inc(y, used * 8 + 3);
  end;
  GfxHLine(14, 305, y, 8);
  Inc(y, 5);

  GfxText57(15, y, Copy('YOUR HOST (' + myNm + '): ' + FmtComma(myInit) + ' fielded', 1, 48), 14);
  Inc(y, 9);
  GfxText57(19, y, Copy('Slain: ' + FmtComma(myLoss) + ' | Captured: ' + FmtComma(myCap), 1, 47), 12);
  Inc(y, 9);
  if mySick > 0 then
  begin
    GfxText57(19, y, 'Kept out by camp sickness: ' + FmtComma(mySick), 7);
    Inc(y, 9);
  end;

  Inc(y, 3);
  GfxText57(15, y, Copy('FOE HOST (' + foeNm + '): ' + FmtComma(foeInit) + ' fielded', 1, 48), 12);
  Inc(y, 9);
  GfxText57(19, y, Copy('Slain: ' + FmtComma(foeLoss) + ' | Captured: ' + FmtComma(foeCap), 1, 47), 10);
  Inc(y, 9);
  if foeSick > 0 then
  begin
    GfxText57(19, y, 'Kept out by camp sickness: ' + FmtComma(foeSick), 7);
    Inc(y, 9);
  end;

  extra := '';
  if res.DfnMilitiaInit > 0 then
    extra := 'Militia: ' + FmtComma(res.DfnMilitiaLoss) + ' slain, ' + FmtComma(res.DfnMilitiaCap) + ' capt';
  if (res.AtkCavLoss > 0) or (res.DfnCavLoss > 0) then
  begin
    if Length(extra) > 0 then extra := extra + ' | ';
    extra := extra + 'Cav lost: ' + FmtComma(res.AtkCavLoss) + '/' + FmtComma(res.DfnCavLoss);
  end;
  if (res.AtkChariotLoss > 0) or (res.DfnChariotLoss > 0) then
  begin
    if Length(extra) > 0 then extra := extra + ' | ';
    extra := extra + 'Chr: ' + FmtInt(res.AtkChariotLoss) + '/' + FmtInt(res.DfnChariotLoss);
  end;
  if (Length(extra) > 0) and (y <= 154) then
  begin
    Inc(y, 3);
    GfxText57(15, y, Copy(extra, 1, 48), 7);
  end;

  GfxHLine(14, 305, 165, 8);
  GfxText57Center(170, 'Rounds fought: ' + FmtInt(res.RoundsFought) + '  |  [Press any key]', 14);
  GuiFootBar('[Any key] Continue Campaign Season');
  gGuiLastArt := GUI_ART_NONE;
  if GuiReadChoice = #0 then ;
end;

procedure GuiCbSeasonTick(season: Byte; const stageText: string);
begin
  GuiDrawSundial(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], season, stageText);
end;

function GuiCbVisitPrompt(const ev: TBattleEvent; camp: PCampaign): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  GuiDrawScene(GFX_SC_CAMP, gWorld, p);
  GfxText57(4, 119, 'URGENT FIELD DISPATCH!', 14);
  GfxWrapText(4, 130, GUI_COLS, 2, ev.Desc, 15, used);
  GuiCbVisitPrompt := GuiAsk('Ride out to take command from Round 2?', False, False) = 'y';
end;

function GuiCbPostStay(camp: PCampaign): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  GuiDrawScene(GFX_SC_CAMP, gWorld, p);
  GfxText57(4, 119, 'THE BATTLE IS OVER -- FIELD CAMP', 14);
  GfxText57(4, 130, 'If you stay, your deputy governs the capital.', 7);
  GuiCbPostStay := GuiAsk('Stay in the field with the army next season?', False, False) = 'y';
end;

function GuiCbTransit(atk, tgt: TNationId; troops: TTroops; canGoAround: Boolean): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxEnvoy;
  GuiDrawScene(GFX_SC_MARCH, gWorld, p);
  GfxText57(4, 119, 'FOREIGN PASSAGE REQUEST', 14);
  GfxText57(4, 130, NationShort(atk) + ' (' + FmtComma(troops) +
            ' troops) asks passage vs ' + NationShort(tgt), 15);
  GfxText57(4, 140, 'Grant: +8 ' + NationShort(atk) + ', -12 ' + NationShort(tgt) +
            ' | Deny: -10 ' + NationShort(atk), 7);
  GuiCbTransit := GuiAsk('Grant military passage across our lands?', False, False) = 'y';
end;

function GuiCbMilitia(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
var
  p: PNation;
  ch: Char;
  v: LongInt;
  m: TGuiMenu;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  GuiCbMilitia := 0;
  repeat
    GuiDrawScene(GFX_SC_MUSTER, gWorld, p);
    GfxText57(4, 118, 'EMERGENCY HOME MILITIA CALL-UP', 12);
    GfxText57(4, 128, Copy(cap.Summary, 1, GUI_COLS), 15);
    GfxText57(4, 138, 'Active 1 yr; casualties reduce free citizens.', 7);
    GuiMenuInit(m, 1, 0);
    GuiMenuAdd(m, 4, 150, 312, 'y', '[Y] Raise Maximum Militia (' + FmtComma(cap.MaxTroops) + ')', 14);
    GuiMenuAdd(m, 4, 160, 312, 'c', '[C] Raise Custom Number of Citizens', 15);
    GuiMenuAdd(m, 4, 170, 312, 'n', '[N] Keep Citizens at Home (None)', 11);
    GuiFootBar('[Arrows/Y/C/N] Select  [Enter] Confirm');
    ch := GuiMenuRun(m, '');
    if ch = 'y' then begin GuiCbMilitia := cap.MaxTroops; Exit; end
    else if ch = 'n' then Exit
    else if ch = 'c' then
      if GuiPromptNum('Raise how many (200-' + FmtComma(cap.MaxTroops) + ')?', v) then
      begin
        if v >= 200 then begin GuiCbMilitia := MinL(v, cap.MaxTroops); Exit; end;
        GuiNotice(False, 'The least that can be raised is 200.');
      end;
  until False;
end;

function GuiCbEnvoy(const pr: TEnvoyProposal): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxEnvoy;
  GuiDrawScene(GFX_SC_ENVOYS, gWorld, p);
  GfxText57(4, 119, UpperStr(Copy(pr.Title, 1, 50)), 14);
  GfxWrapText(4, 129, GUI_COLS, 3, pr.Text, 15, used);
  GuiCbEnvoy := GuiAsk('[Y] ' + Copy(pr.AcceptText, 1, 18) + '  /  [N] ' + Copy(pr.RefuseText, 1, 18),
                       False, False) = 'y';
end;

function GuiCbTacticChooser(const me, enemy: TBattleSide; roundNum: Integer;
                            const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
var
  p: PNation;
  list: array[0..7] of TTactic;
  cnt, i, recIdx: Integer;
  rec: TTactic;
  reason, infoLine: string;
  ch: Char;
  m: TGuiMenu;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  GuiDrawScene(gCurBattleArt, gWorld, p);
  AdviseBattleTactic(me, enemy, roundNum, rec, reason);
  GfxText57(4, 118, 'RND ' + FmtInt(roundNum) + ' | YOU ' + FmtComma(me.Troops) +
            ' (M' + FmtFx0(me.Morale) + ') vs FOE ' + FmtComma(enemy.Troops) +
            ' (M' + FmtFx0(enemy.Morale) + ')', 14);
  infoLine := 'Trn ' + FmtFx0(me.Training) + '/' + FmtFx0(enemy.Training) + ' | ' +
              TerrainName(me.Terrain) + '/' + WeatherName(me.Weather);
  if me.Sick > 0 then infoLine := infoLine + ' | Sck ' + FmtComma(me.Sick);
  if me.FastCav > 0 then infoLine := infoLine + ' | Cav ' + FmtComma(me.FastCav);
  if me.Chariots > 0 then infoLine := infoLine + ' | Chr ' + FmtInt(me.Chariots);
  GfxText57(4, 127, FitStr(infoLine, GUI_COLS), 7);
  if IsMilitiaForce(me) then
    GfxText57(4, 136, FitStr('Militia force (irregular tactics) | Rec: ' + ShortTactic(rec), GUI_COLS), 10)
  else
    GfxText57(4, 136, FitStr('Rec: ' + ShortTactic(rec) + ' -- ' + reason, GUI_COLS), 10);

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

  GuiMenuInit(m, 2, recIdx);
  for i := 0 to cnt - 1 do
    GuiMenuAdd(m, 4 + (i div 4) * 158, 146 + (i mod 4) * 10, 152, Chr(Ord('1') + i),
               '[' + FmtInt(i + 1) + '] ' + ShortTactic(list[i]), 15);
  GuiFootBar('[Arrows/1-' + FmtInt(cnt) + '] Select  [Enter] Execute Tactic');
  ch := GuiMenuRun(m, 'q');
  if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
  begin
    SfxClick;
    GuiCbTacticChooser := list[Ord(ch) - Ord('1')];
  end
  else
    GuiCbTacticChooser := rec;
end;

{ ---- Graphical Year-End Summary & Endgame ---- }

procedure GuiYearSummary(w: PWorld; p: PNation; const before: TYearStart;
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

  GuiPageBegin('YEAR ' + FmtInt(sum.Year) + ' CHRONICLE -- ' + UpperStr(NationShort(p^.Id)), w, p);
  if Length(sum.ClimateMsg) > 0 then
    GuiPageWrap('Climate: ' + sum.ClimateMsg, 11);
  GuiPageLn('THE YEAR''S RECKONING:', 14);
  GuiPageLn('  Coin: ' + FmtFx0(before.Treasury) + '->' + FmtFx0(p^.Treasury) +
            ' (' + FmtSignedFx1(dTreas) + ') | Grain: ' + FmtFx0(p^.GrainStores) +
            'k (' + FmtSignedFx1(dGrain) + 'k)', 15);
  GuiPageLn('  Pop:  ' + FmtPopK(p^.TotalPop) + ' (' + FmtSignedFx1(dPop) +
            'k) | Cap: ' + FmtFx1(p^.Greer.Capital) + ' (' + FmtSignedFx1(dCap) + ')', 15);
  GuiPageLn('  Stab: ' + FmtFx0(p^.Stability) + ' (' + FmtSignedFx1(dStab) +
            ') | Army: ' + FmtComma(p^.StandingTroops) + ' (' + FmtSigned(dTroops) + ')', 15);

  if sum.DeputyRep.Count > 0 then
  begin
    GuiPageLn('DEPUTY REPORT:', 14);
    nd := sum.DeputyRep.Head;
    while nd <> nil do begin GuiPageWrap('  ' + nd^.Text, 11); nd := nd^.Next; end;
  end;
  if sum.BattleCount > 0 then
  begin
    GuiPageLn('BATTLES THIS YEAR:', 12);
    for i := 0 to Integer(sum.BattleCount) - 1 do
    begin
      GuiPageWrap('* ' + sum.Battles[i].Summary, 15);
      if Length(sum.Battles[i].NavalReport) > 0 then
        GuiPageWrap('  ' + sum.Battles[i].NavalReport, 11);
    end;
  end;
  if sum.BattleNotes.Count > 0 then
  begin
    nd := sum.BattleNotes.Head;
    while nd <> nil do begin GuiPageWrap('  ' + nd^.Text, 7); nd := nd^.Next; end;
  end;
  if sum.PlayerNotes.Count > 0 then
  begin
    GuiPageLn('REALM EVENTS:', 14);
    nd := sum.PlayerNotes.Head;
    while nd <> nil do begin GuiPageWrap('- ' + nd^.Text, 15); nd := nd^.Next; end;
  end;
  if sum.WorldNews.Count > 0 then
  begin
    GuiPageLn('WORLD AFFAIRS:', 11);
    nd := sum.WorldNews.Head;
    while nd <> nil do begin GuiPageWrap('. ' + nd^.Text, 7); nd := nd^.Next; end;
  end;
  if not p^.IsAlive then GuiPageEnd('[Any key] The realm has fallen')
  else if w^.Core.GameOver then GuiPageEnd('[Any key] The chronicle concludes')
  else GuiPageEnd('[Any key] Enter Spring of Year ' + FmtInt(w^.Core.Year));
end;

function GuiEndgame(w: PWorld): Boolean;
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

  GuiPageBegin('THE CHRONICLE CONCLUDES -- YEAR ' + FmtInt(w^.Core.Year), w, p);
  GuiPageLn('EPITAPH: ' + UpperStr(title), 14);
  if not p^.IsAlive then
    GuiPageWrap(NationName(p^.Id) + ' fell in Year ' + FmtInt(w^.Core.Year) +
                ' to ' + NationName(p^.ConqueredBy) + '.', 12)
  else
    GuiPageWrap(NationName(p^.Id) + ' endures through Year ' + FmtInt(w^.Core.Year) +
                ' with ' + FmtInt(p^.Provinces) + ' provinces, ' + FmtPopK(p^.TotalPop) +
                ' people, and Prestige ' + FmtFx0(p^.Prestige) + '.', 10);
  GuiPageLn('THEN AND NOW:', 14);
  GuiPageLn('  Provinces: ' + FmtInt(startN^.Provinces) + ' -> ' + FmtInt(p^.Provinces) +
            ' | Pop: ' + FmtPopK(startN^.TotalPop) + ' -> ' + FmtPopK(p^.TotalPop), 15);
  GuiPageLn('  Capital:   ' + FmtFx0(startN^.Greer.Capital) + ' -> ' + FmtFx0(p^.Greer.Capital) +
            ' | Renown: ' + FmtFx0(startN^.Prestige) + ' -> ' + FmtFx0(p^.Prestige), 15);
  Dispose(startN);

  shortNm := NationShort(p^.Id);
  shown := 0;
  nd := w^.Chronicle.Head;
  while (nd <> nil) and (shown < 4) do
  begin
    if (Pos(shortNm, nd^.Text) > 0) or (Pos(NationName(p^.Id), nd^.Text) > 0) then
    begin
      if shown = 0 then GuiPageLn('MEMORABLE MOMENTS:', 14);
      GuiPageWrap('* ' + nd^.Text, 7);
      Inc(shown);
    end;
    nd := nd^.Next;
  end;

  GuiPageLn('FINAL STANDINGS:', 14);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      GuiPageLn('  ' + PadR(NationShort(n^.Id), 13) + ' Pr:' + PadL(FmtInt(n^.Provinces), 2) +
                ' Pop:' + PadL(FmtPopK(n^.TotalPop), 6) + ' Cap:' + PadL(FmtFx0(n^.Greer.Capital), 4) +
                ' Prst:' + PadL(FmtFx0(n^.Prestige), 4), 15)
    else
      GuiPageLn('  ' + PadR(NationShort(n^.Id), 13) + ' [FALLEN]', 8);
  end;
  if p^.IsAlive then GuiEndgame := GuiConfirm('Continue ruling in Endless Mode?')
  else begin GuiPageEnd('[Any key] Return to Title'); GuiEndgame := False; end;
end;

{ ---- Expanded Realm Menu Screen (opened via [6] Menu button in Hall) ---- }

function GuiRealmMenuScreen(w: PWorld; p: PNation; var mapJump: Boolean): string;
var
  m: TGuiMenu;
  ch: Char;
  sel: Integer;
begin
  GuiRealmMenuScreen := '';
  mapJump := False;
  sel := 0;
  repeat
    GfxBeginFrame;
    GuiTopBar(w, p);
    GuiFullClear;
    GfxText57(4, 14, 'REALM MENU -- ' + UpperStr(NationName(p^.Id)), 14);
    GfxHLine(4, 315, 23, 14);

    GuiMenuInit(m, 1, sel);
    GuiMenuAdd(m, 12, 30, 296, 'm', '[M] Live Map of Kalyria (Territories & Envoys)', 15);
    GuiMenuAdd(m, 12, 43, 296, 'l', '[L] Detailed Realm & Economic Ledger', 15);
    GuiMenuAdd(m, 12, 56, 296, 'b', '[B] Full Spring Briefing from Deputy', 15);
    GuiMenuAdd(m, 12, 69, 296, 'c', '[C] Read the Chronicle of Kalyria', 15);
    GuiMenuAdd(m, 12, 82, 296, 's', '[S] Save / Load Chronicle', 11);
    GuiMenuAdd(m, 12, 95, 296, 'a', '[A] Scenes & Art Gallery', 11);
    GuiMenuAdd(m, 12, 108, 296, 'v', '[V] Text Detail: ' + TextModeLabel + ' (Toggle)', 11);
    GuiMenuAdd(m, 12, 125, 296, '0', '[0] End Year & Play Out Consequences', 10);
    GuiMenuAdd(m, 12, 142, 296, 't', '[T] Return to Title Screen', 14);
    GuiMenuAdd(m, 12, 155, 296, 'q', '[Q] Quit Game', 12);

    GuiFootBar('[Arrows] Move  [Enter] Select  [Esc] Back to Hall');
    ch := GuiMenuRun(m, '');
    sel := m.Sel;
    if ch = #27 then Exit
    else if ch = 'm' then begin mapJump := True; Exit; end
    else if ch = 'l' then GuiShowLedger(w, p)
    else if ch = 'b' then
    begin
      if GuiShowBriefing(w, p) = 'm' then begin mapJump := True; Exit; end;
    end
    else if ch = 'c' then GuiShowChronicle(w, p)
    else if ch = 's' then
    begin
      if GuiSaveLoadModal(w) then begin GuiRealmMenuScreen := 'reload'; Exit; end;
    end
    else if ch = 'a' then GuiShowArtGallery(w, p)
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = '0' then begin GuiRealmMenuScreen := 'advance'; Exit; end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not GuiLeaveGame(w) then Continue;
      if ch = 't' then GuiRealmMenuScreen := 'title' else GuiRealmMenuScreen := 'quit';
      Exit;
    end;
  until False;
end;

{ ---- The Council Hall (Full-width Doors + Upper-Right [6] Menu Button) ---- }

procedure HallHeadline(w: PWorld; p: PNation; var msg: string; var col: Byte);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  if bd.Surplus < 0 then
  begin
    msg := '! Maint crisis (' + FmtFx1(bd.Production) + ' vs ' + FmtFx1(bd.Maintenance) + ') [Steward]';
    col := 12;
  end
  else if p^.StandingTroops = 0 then
  begin
    msg := '! We have no soldiers! Recruit at Marshal [3]';
    col := 12;
  end
  else if (gb.Net < -FxI(8)) and (p^.GrainStores >= FxI(30)) and (not w^.AnyWar(p^.Id)) then
  begin
    msg := '* Granaries falling: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := 14;
  end
  else if p^.GrainStores < FxI(30) then
  begin
    msg := '! Granaries low: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := 12;
  end
  else if w^.AnyWar(p^.Id) then
  begin
    msg := '! Realm AT WAR! Review Marshal [3] & Live Map [M]';
    col := 12;
  end
  else if p^.Treasury < FxI(40) then
  begin
    msg := '* Treasury low (' + FmtFx0(p^.Treasury) + ' ' + NationCurrency(p^.Id) + ')';
    col := 14;
  end
  else if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
  begin
    msg := '* Priesthood petition awaits in The Temple [5]';
    col := 14;
  end
  else
  begin
    msg := '* Realm in fair order; granaries & borders steady.';
    col := 10;
  end;
end;

function GuiCouncilHall(w: PWorld; p: PNation; startMode: Byte): string;
var
  ch, mapAct: Char;
  hl, stNote, scNote, maNote, enNote, tmNote, subRes: string;
  hlCol: Byte;
  envoyNat: TNationId;
  m: TGuiMenu;
  sel: Integer;
  bd: TGreerBreakdown;
  wantMap, wantBrief, mapJump: Boolean;
begin
  { startMode: 0 = Council Hall, 1 = Live Map (new game), 2 = Spring Briefing (after year end) }
  sel := 0;
  envoyNat := NAT_NONE;
  wantMap := (startMode = 1);
  wantBrief := (startMode = 2);
  repeat
    if wantBrief then
    begin
      wantBrief := False;
      if GuiShowBriefing(w, p) = 'm' then wantMap := True;
    end;
    if wantMap then
    begin
      wantMap := False;
      mapAct := GuiShowMap(w, False, envoyNat);
      if mapAct = '0' then begin GuiCouncilHall := 'advance'; Exit; end
      else if (mapAct = 'e') and (envoyNat <> NAT_NONE) then
      begin
        GuiDoorEnvoys(w, p, envoyNat);
        wantMap := True; { Return to map with same nation selected }
        Continue;
      end;
      envoyNat := NAT_NONE;
    end;

    GuiDrawScene(GuiCityArtId(p), w, p);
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
    else scNote := 'Studying ' + TechFocusName(p^.Tech.Focus) + ' (' + PatronName(p^.Policy.TechPatronage) + ')';

    maNote := FmtComma(p^.StandingTroops) + ' troops, ' + FmtInt(p^.Fleet) + ' ships';
    if w^.CampCount > 0 then maNote := maNote + ' (Active)';

    if w^.WarCount(p^.Id) > 0 then
      enNote := 'At WAR (' + FmtInt(w^.WarCount(p^.Id)) + ') | ' + FmtInt(w^.TradeCount(p^.Id)) + ' trade'
    else if w^.TradeCount(p^.Id) > 0 then
      enNote := 'At peace (' + Pluralize(w^.TradeCount(p^.Id), 'trade pact', 'trade pacts') + ')'
    else
      enNote := 'At peace with all realms';

    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      tmNote := 'PETITION AWAITING REPLY!'
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      tmNote := 'Vow vs ' + NationShort(p^.Religion.Pending.TargetNat) + ' (' +
                FmtInt(p^.Religion.Pending.YearsLeft) + 'y)'
    else tmNote := RelShort(p^.Religion.StateRel) + ' (Sat ' + FmtFx0(p^.Religion.Satisfaction) + ')';

    GfxText57(4, 119, 'Year ' + FmtInt(w^.Core.Year) + ' -- ' +
              Copy(p^.DeputyTitled, 1, 28), 14);
    GfxText57(4, 129, Copy(hl, 1, GUI_COLS), hlCol);
    GfxHLine(4, 315, 138, 8);

    { Full-width 5 Council Doors + upper-right [6] Menu button }
    GuiMenuInit(m, 1, sel);
    GuiMenuAdd(m, 4, 141, 312, '1', '[1] Steward   ' + Copy(stNote, 1, 36), 15);
    GuiMenuAdd(m, 4, 150, 312, '2', '[2] Scholars  ' + Copy(scNote, 1, 36), 15);
    GuiMenuAdd(m, 4, 159, 312, '3', '[3] Marshal   ' + Copy(maNote, 1, 36), 15);
    GuiMenuAdd(m, 4, 168, 312, '4', '[4] Envoys    ' + Copy(enNote, 1, 36), 15);
    GuiMenuAdd(m, 4, 177, 312, '5', '[5] Temple    ' + Copy(tmNote, 1, 36), 15);
    GuiMenuAddBtn(m, 256, 119, 60, '6', '[6] Menu', 14);

    GuiFootBar('[Arrows/1-5] Door  [6] Menu  [M] Map  [0] End Year');
    ch := GuiMenuRun(m, 'm0lbcastqv');
    sel := m.Sel;

    if ch = '0' then begin GuiCouncilHall := 'advance'; Exit; end
    else if ch = '1' then GuiDoorSteward(w, p)
    else if ch = '2' then GuiDoorScholars(w, p)
    else if ch = '3' then GuiDoorMarshal(w, p)
    else if ch = '4' then GuiDoorEnvoys(w, p, NAT_NONE)
    else if ch = '5' then GuiDoorTemple(w, p)
    else if (ch = '6') or (ch = #27) then
    begin
      subRes := GuiRealmMenuScreen(w, p, mapJump);
      if Length(subRes) > 0 then begin GuiCouncilHall := subRes; Exit; end;
      if mapJump then wantMap := True;
    end
    else if ch = 'm' then wantMap := True
    else if ch = 'l' then GuiShowLedger(w, p)
    else if ch = 'b' then wantBrief := True
    else if ch = 'c' then GuiShowChronicle(w, p)
    else if ch = 'a' then GuiShowArtGallery(w, p)
    else if ch = 's' then
    begin
      if GuiSaveLoadModal(w) then begin GuiCouncilHall := 'reload'; Exit; end;
    end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not GuiLeaveGame(w) then Continue;
      if ch = 't' then GuiCouncilHall := 'title' else GuiCouncilHall := 'quit';
      Exit;
    end;
  until False;
end;

{ ---- Field Camp Screen ---- }

function GuiFieldCamp(w: PWorld; p: PNation): string;
var
  c: PCampaign;
  ch: Char;
  msg, lastMsg, stLine: string;
  lastOk: Boolean;
  envoyNat: TNationId;
  m: TGuiMenu;
  sel: Integer;
  stCol: Byte;
begin
  c := w^.FindCampaignById(p^.RulerCampId);
  if c = nil then
  begin
    Include(p^.Flags, nfRulerInCapital);
    p^.RulerCampId := 0;
    GuiFieldCamp := 'advance';
    Exit;
  end;
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    GuiDrawScene(GFX_SC_CAMP, w, p);
    GfxText57(4, 118, 'FIELD CAMP -- Host vs ' + UpperStr(NationShort(c^.Defender)) +
              ' (' + ObjectiveName(c^.Objective) + ')', 14);
    stLine := FmtComma(c^.Troops) + ' tr | Prog ' + FmtFx0(c^.Progress) +
              '% | Sup ' + FmtFx0(c^.SupplyLevel) + '%';
    if c^.MarchYearsLeft > 0 then stLine := stLine + ' | March 1y';
    if c^.DeadOfSickness > 0 then stLine := stLine + ' | Fev -' + FmtComma(c^.DeadOfSickness);
    if c^.SupplyLevel < FxI(45) then
    begin stLine := '! STARVING: ' + stLine; stCol := 12; end
    else stCol := 15;
    GfxText57(4, 127, Copy(stLine, 1, GUI_COLS), stCol);
    GuiMenuInit(m, 3, sel);
    GuiMenuAdd(m, 4, 138, 148, '1', '[1] Stay & Advance Yr', 10);
    GuiMenuAdd(m, 4, 148, 148, '2', '[2] Ride Home', 11);
    GuiMenuAdd(m, 4, 158, 148, '3', '[3] Recall Host Home', 11);
    GuiMenuAdd(m, 4, 168, 148, 's', '[S] Sup:' + SupplyModeName(c^.SupplyMode), 15);
    GuiMenuAdd(m, 156, 138, 86, '4', '[4] Map', 11);
    GuiMenuAdd(m, 156, 148, 86, '5', '[5] Ledger', 11);
    GuiMenuAdd(m, 156, 158, 86, '6', '[6] Chron', 11);
    GuiMenuAdd(m, 156, 168, 86, '7', '[7] Save', 11);
    GuiMenuAdd(m, 246, 138, 70, 't', '[T] Title', 14);
    GuiMenuAdd(m, 246, 148, 70, 'q', '[Q] Quit', 12);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows] Move  [Enter] Select  [1/0] End Year');

    ch := GuiMenuRun(m, '08');
    sel := m.Sel;
    if (ch = '1') or (ch = '0') then begin GuiFieldCamp := 'advance'; Exit; end
    else if ch = '2' then
    begin
      GfxFillRect(0, 135, 319, 187, 0);
      if GuiAsk('Hand command to general & ride home?', True, True) = 'y' then
      begin RulerComesHome(w, c); GuiFieldCamp := 'advance'; Exit; end;
    end
    else if ch = '3' then
    begin
      GfxFillRect(0, 135, 319, 187, 0);
      if GuiAsk('Recall the host and end this campaign?', True, True) = 'y' then
      begin RecallCampaign(w, c); GuiFieldCamp := 'advance'; Exit; end;
    end
    else if ch = 's' then
    begin
      lastOk := SetCampSupplyMode(w, c^.Id, TSupplyMode((Ord(c^.SupplyMode) + 1) mod 3), msg);
      GuiReport(lastOk, lastMsg, lastOk, msg);
    end
    else if ch = '4' then
    begin
      envoyNat := NAT_NONE;
      if GuiShowMap(w, True, envoyNat) = '0' then begin GuiFieldCamp := 'advance'; Exit; end;
    end
    else if ch = '5' then GuiShowLedger(w, p)
    else if ch = '6' then GuiShowChronicle(w, p)
    else if (ch = '7') or (ch = '8') then
    begin
      if GuiSaveLoadModal(w) then begin GuiFieldCamp := 'reload'; Exit; end;
    end
    else if (ch = 't') or (ch = 'q') then
    begin
      if not GuiLeaveGame(w) then Continue;
      if ch = 't' then GuiFieldCamp := 'title' else GuiFieldCamp := 'quit';
      Exit;
    end;
  until False;
end;

{ ---- Main Graphical Game Loop & App Entry ---- }

function GuiMainLoop(startOnMap: Boolean): string;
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
      if not GuiEndgame(gWorld) then begin GuiMainLoop := 'title'; Exit; end;
      gWorld^.Core.EndlessMode := True;
      gWorld^.Core.GameOver := False;
      Continue;
    end;

    if not p^.RulerInCap then
    begin
      depNotes.Init;
      DeputySpring(gWorld, depNotes);
      depNotes.Clear;
      outcome := GuiFieldCamp(gWorld, p);
    end
    else
    begin
      outcome := GuiCouncilHall(gWorld, p, startMode);
      startMode := 0;
    end;

    if (outcome = 'quit') or (outcome = 'title') then begin GuiMainLoop := outcome; Exit; end;
    if outcome = 'reload' then begin startMode := 1; Continue; end;

    CaptureYearStart(p, before);
    FillChar(opts, SizeOf(opts), 0);
    opts.VisitPrompt := GuiCbVisitPrompt;
    opts.TacticChooser := GuiCbTacticChooser;
    opts.PostVisitStay := GuiCbPostStay;
    opts.DeputyAlreadyRan := True;
    opts.BattleAnnounce := GuiCbBattleAnn;
    opts.PreBattleBrief := GuiCbPreBrief;
    opts.RoundReport := GuiCbRoundReport;
    opts.BattleAfter := GuiCbBattleAfter;
    opts.TransitPrompt := GuiCbTransit;
    opts.MilitiaPrompt := GuiCbMilitia;
    opts.EnvoyPrompt := GuiCbEnvoy;
    opts.SeasonTick := GuiCbSeasonTick;

    New(sum);
    SimulateYear(gWorld, opts, sum^);
    GuiYearSummary(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], before, sum^);
    sum^.Done;
    Dispose(sum);
    { Present the interactive Spring Briefing with urgent action links after each year }
    startMode := 2;
  until False;
end;

function GuiAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string): Boolean;
var
  ch: Char;
  w2: PWorld;
  err: string;
  dummyNat: TNationId;
  titleSel: Integer;
  nextMode: Byte;
begin
  { Returns True if user quit cleanly; False if user switched to non-GUI video mode }
  GuiAppLoop := True;
  titleSel := 0;
  gSndDefer := True;
  GfxEnter;
  GuiResetArtCache;

  { Classical 320x200 Loading Screen while savegame / title artwork load from floppy }
  GuiTitleBar('KALYRIA: CHRONICLES OF THE LONG DESCENT');
  GuiFullClear;
  GfxDrawBox(8, 16, 311, 182, 6);
  GfxDrawBox(10, 18, 309, 180, 14);
  GfxText57Center(36, 'KALYRIA: THE LONG DESCENT', 14);
  GfxText57Center(49, GfxModeName(gGfxMode) + ' Edition', 11);
  GfxHLine(32, 287, 63, 6);
  GfxText57Center(76, 'UNROLLING THE CHRONICLE...', 15);
  GfxText57Center(92, 'Loading artwork & chronicle data...', 11);
  GfxDrawBox(48, 112, 271, 125, 14);
  GfxFillRect(51, 115, 160, 122, 14);
  GfxText57Center(144, 'Please wait while the disk loads.', 7);
  GuiFootBar('Reading KALYRIA.GFX...');
  if Length(loadPath) = 0 then
    GfxFillRect(51, 115, 268, 122, 14);

  if Length(loadPath) > 0 then
  begin
    w2 := LoadWorldBin(loadPath, err);
    if w2 <> nil then
    begin
      gWorld := w2;
      if GuiMainLoop(True) = 'quit' then begin GfxLeave; gSndDefer := False; Exit; end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else
    begin
      GuiTitleBar('LOAD ERROR');
      GuiFullClear;
      GfxText57Center(80, 'Failed to load ' + Copy(loadPath, 1, 36), 12);
      GfxText57Center(92, Copy(err, 1, 52), 12);
      GuiFootBar('[Any key] Continue to Title');
      if GuiReadChoice = #0 then ;
    end;
  end;

  SfxTitle;
  repeat
    ch := GuiTitleMenu(titleSel);
    if ch = '1' then
    begin
      if GuiSetupNewGame(hasSeed, fixedSeed) then
      begin
        if GuiMainLoop(True) = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '2' then
    begin
      if GuiLoadMenu then
      begin
        if GuiMainLoop(True) = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '3' then
    begin
      if GuiShowMap(nil, False, dummyNat) = #0 then ;
    end
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = 's' then begin gSndMode := SndNextMode(gSndMode); SfxClick; end
    else if ch = 'g' then
    begin
      { Offer only what this machine can show, and say so before leaving the graphical game }
      nextMode := GfxNextMode(gGfxMode);
      if not GfxModeHasUi(nextMode) then
      begin
        ch := GuiAsk(GfxModeName(nextMode) + ': text game only. OK?', True, True);
        if ch = #27 then nextMode := gGfxMode
        else if ch = 'n' then
          repeat nextMode := GfxNextMode(nextMode); until GfxModeHasUi(nextMode);
      end;
      if nextMode <> gGfxMode then
      begin
        GfxLeave;
        gGfxMode := nextMode;
        if not GfxUiActive then
        begin
          gSndDefer := False;
          GuiAppLoop := False;
          Exit;
        end;
        GfxEnter;
        GuiResetArtCache;
      end;
    end
    else if (ch = 'q') or (ch = #27) then Break;
  until False;

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  GfxLeave;
  gSndDefer := False;
end;

end.
