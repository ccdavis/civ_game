{$I KDefs.inc}
unit KGuiPlay;

{ Persistent 320x200 graphical game loop: Council Hall (mirroring Web hall.js),
  Field Camp, Battle/Tactics/Envoy/Transit/Militia callbacks, Year-End & Endgame. }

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

function GuiCbVisitPrompt(const ev: TBattleEvent; camp: PCampaign): Boolean;
var
  p: PNation;
  used: Integer;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  GuiDrawScene(GFX_SC_CAMP, gWorld, p);
  GfxText57(4, 119, 'URGENT FIELD DISPATCH!', 14);
  GfxWrapText(4, 130, GUI_COLS, 3, ev.Desc, 15, used);
  GuiCbVisitPrompt := GuiConfirm('Ride out to take command from Round 2?');
end;

function GuiCbPostStay(camp: PCampaign): Boolean;
var
  p: PNation;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  GuiDrawScene(GFX_SC_CAMP, gWorld, p);
  GfxText57(4, 119, 'THE BATTLE IS OVER -- FIELD CAMP', 14);
  GfxText57(4, 130, 'If you stay, your deputy governs the capital.', 7);
  GuiCbPostStay := GuiConfirm('Stay in the field with the army next season?');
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
  GuiCbTransit := GuiConfirm('Grant military passage across our lands?');
end;

function GuiCbMilitia(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
var
  p: PNation;
  ch: Char;
  v: LongInt;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  SfxBattle;
  GuiDrawScene(GFX_SC_MUSTER, gWorld, p);
  GfxText57(4, 119, 'EMERGENCY HOME MILITIA CALL-UP', 12);
  GfxText57(4, 130, Copy(cap.Summary, 1, GUI_COLS), 15);
  GfxText57(4, 140, 'Active 1 yr; casualties reduce free citizens.', 7);
  GfxText57(4, 154, '[Y] Raise Max (' + FmtComma(cap.MaxTroops) + ')   [N] None   [C] Custom', 14);
  GuiFootBar('[Y] Max Militia   [N] None   [C] Enter Number');
  repeat
    ch := GuiReadChoice;
    if ch = 'y' then begin GuiCbMilitia := cap.MaxTroops; Exit; end
    else if (ch = 'n') or (ch = #27) or (ch = #13) then begin GuiCbMilitia := 0; Exit; end
    else if ch = 'c' then
    begin
      if GuiPromptNum('Raise how many militia (200-' + FmtComma(cap.MaxTroops) + ')?', v) and
         (v >= 200) then
        GuiCbMilitia := MinL(v, cap.MaxTroops)
      else
        GuiCbMilitia := 0;
      Exit;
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
  GuiCbEnvoy := GuiConfirm('[Y] ' + Copy(pr.AcceptText, 1, 18) + '  /  [N] ' + Copy(pr.RefuseText, 1, 18));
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

function GuiCbTacticChooser(const me, enemy: TBattleSide; roundNum: Integer;
                            const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
var
  p: PNation;
  list: array[0..7] of TTactic;
  cnt, i: Integer;
  rec: TTactic;
  reason: string;
  ch: Char;
begin
  p := gWorld^.Nations[gWorld^.Core.PlayerId];
  GuiDrawScene(gCurBattleArt, gWorld, p);
  AdviseBattleTactic(me, enemy, roundNum, rec, reason);
  GfxText57(4, 118, 'RND ' + FmtInt(roundNum) + ' | YOU ' + FmtComma(me.Troops) +
            ' (M' + FmtFx0(me.Morale) + ') vs FOE ' + FmtComma(enemy.Troops) +
            ' (M' + FmtFx0(enemy.Morale) + ')', 14);
  if hasPrev then
    GfxText57(4, 127, Copy(prev.Narrative, 1, GUI_COLS), 7)
  else if Length(gCurModSum) > 0 then
    GfxText57(4, 127, Copy(gCurModSum, 1, GUI_COLS), 7);
  GfxText57(4, 136, 'Rec: ' + ShortTactic(rec) + ' -- ' + Copy(reason, 1, 28), 10);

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
  for i := 0 to cnt - 1 do
    GfxText57(4 + (i div 4) * 158, 146 + (i mod 4) * 10,
              '[' + FmtInt(i + 1) + '] ' + ShortTactic(list[i]), 15);
  GuiFootBar('[1-' + FmtInt(cnt) + '] Choose Tactic   [Enter] Recommended');
  repeat
    ch := GuiReadChoice;
    if (ch = #13) or (ch = ' ') or (ch = #27) or (ch = 'q') then
    begin
      GuiCbTacticChooser := rec;
      Exit;
    end;
    if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
    begin
      SfxClick;
      GuiCbTacticChooser := list[Ord(ch) - Ord('1')];
      Exit;
    end;
  until False;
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
  GuiPageEnd('[Any key] Enter Spring of Year ' + FmtInt(w^.Core.Year));
end;

function GuiEndgame(w: PWorld): Boolean;
var
  p, n: PNation;
  i: TNationIdx;
begin
  p := w^.Nations[w^.Core.PlayerId];
  if p^.IsAlive then SfxVictory else SfxDefeat;
  GuiPageBegin('THE CHRONICLE CONCLUDES -- YEAR ' + FmtInt(w^.Core.Year), w, p);
  if not p^.IsAlive then
    GuiPageWrap(NationName(p^.Id) + ' fell to ' + NationName(p^.ConqueredBy) + '.', 12)
  else
    GuiPageWrap(NationName(p^.Id) + ' endures through Year ' + FmtInt(w^.Core.Year) +
                ' with ' + FmtInt(p^.Provinces) + ' provinces, ' + FmtPopK(p^.TotalPop) +
                ' people, and Prestige ' + FmtFx0(p^.Prestige) + '.', 10);
  GuiPageLn('', 7);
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

{ ---- The Council Hall (Main Turn Screen, mirroring Web hall.js) ---- }

procedure HallHeadline(w: PWorld; p: PNation; var msg: string; var col: Byte);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  if bd.Surplus < 0 then
  begin
    msg := '! Maint crisis (' + FmtFx1(bd.Production) + ' vs ' + FmtFx1(bd.Maintenance) + ') [1]->[3]';
    col := 12;
  end
  else if (p^.GrainStores < FxI(30)) or (gb.Net < -FxI(8)) then
  begin
    msg := '! Granaries low: ' + FmtFx0(p^.GrainStores) + 'k (net ' + FmtSignedFx1(gb.Net) + 'k/yr)';
    col := 12;
  end
  else if w^.AnyWar(p^.Id) then
  begin
    msg := '! The realm is AT WAR! Review Marshal [3] & Map [M]';
    col := 12;
  end
  else if p^.Treasury < FxI(40) then
  begin
    msg := '* Treasury low (' + FmtFx0(p^.Treasury) + ' ' + NationCurrency(p^.Id) + ')';
    col := 14;
  end
  else if tfHasPending in p^.Religion.Flags then
  begin
    msg := '* Priesthood petition awaits in Temple [5]';
    col := 14;
  end
  else
  begin
    msg := '* Realm in fair order; granaries & borders steady.';
    col := 10;
  end;
end;

function GuiCouncilHall(w: PWorld; p: PNation): string;
var
  ch: Char;
  hl, stNote, scNote, maNote, enNote, tmNote: string;
  hlCol: Byte;
  envoyNat: TNationId;
begin
  repeat
    GuiDrawScene(GuiCityArtId(p), w, p);
    HallHeadline(w, p, hl, hlCol);

    case p^.Policy.TaxLevel of
      taxLow: stNote := 'Low tax';
      taxModerate: stNote := 'Mod tax';
      taxHeavy: stNote := 'Heavy tax';
    else stNote := 'Punit tax';
    end;
    if p^.Policy.CoinPolicy = coinSound then stNote := stNote + ',sound'
    else stNote := stNote + ',debas';
    if p^.Tech.Focus = tfNone then scNote := 'Paused'
    else scNote := Copy(TechFocusName(p^.Tech.Focus), 1, 14);
    maNote := FmtComma(p^.StandingTroops) + ' trp,' + FmtInt(p^.Fleet) + 'sh';
    if w^.WarCount(p^.Id) > 0 then enNote := FmtInt(w^.WarCount(p^.Id)) + ' WAR'
    else enNote := FmtInt(w^.TradeCount(p^.Id)) + ' trade';
    if tfHasPending in p^.Religion.Flags then tmNote := 'PETITION!'
    else tmNote := 'Sat ' + FmtFx0(p^.Religion.Satisfaction);

    GfxText57(4, 118, 'SPRING, YEAR ' + FmtInt(w^.Core.Year) + ' -- ' +
              Copy(p^.DeputyTitled, 1, 22) + ' reports:', 14);
    GfxText57(4, 127, Copy(hl, 1, GUI_COLS), hlCol);
    GfxHLine(4, 315, 136, 8);
    GfxText57(4, 139, '[1] Steward  ' + PadR(stNote, 16) + ' [6] Ledger', 15);
    GfxText57(4, 148, '[2] Scholars ' + PadR(scNote, 16) + ' [7] Chronicle', 15);
    GfxText57(4, 157, '[3] Marshal  ' + PadR(maNote, 16) + ' [8] Save/Load', 15);
    GfxText57(4, 166, '[4] Envoys   ' + PadR(enNote, 16) + ' [M] Live Map', 15);
    GfxText57(4, 175, '[5] Temple   ' + PadR(tmNote, 16) + ' [B] Briefing', 15);
    GuiFootBar('[0] End Year  [A] Art  [T] Title  [Q] Quit');

    ch := GuiReadChoice;
    if (ch = '0') or (ch = #13) then begin GuiCouncilHall := 'advance'; Exit; end
    else if ch = '1' then GuiDoorSteward(w, p)
    else if ch = '2' then GuiDoorScholars(w, p)
    else if ch = '3' then GuiDoorMarshal(w, p)
    else if ch = '4' then GuiDoorEnvoys(w, p, NAT_NONE)
    else if ch = '5' then GuiDoorTemple(w, p)
    else if ch = '6' then GuiShowLedger(w, p)
    else if ch = '7' then GuiShowChronicle(w, p)
    else if ch = '8' then
    begin
      if GuiSaveLoadModal(w) then begin GuiCouncilHall := 'reload'; Exit; end;
    end
    else if ch = 'm' then
    begin
      GuiShowMap(w, envoyNat);
      if envoyNat <> NAT_NONE then GuiDoorEnvoys(w, p, envoyNat);
    end
    else if ch = 'b' then GuiShowBriefing(w, p)
    else if ch = 'a' then GuiShowArtGallery(w, p)
    else if (ch = 't') or (ch = 'q') then
    begin
      if GuiConfirm('Save chronicle before leaving?') then GuiSaveMenu(w);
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
  msg, lastMsg: string;
  lastOk: Boolean;
  envoyNat: TNationId;
begin
  c := w^.FindCampaignById(p^.RulerCampId);
  if c = nil then
  begin
    Include(p^.Flags, nfRulerInCapital);
    p^.RulerCampId := 0;
    GuiFieldCamp := 'advance';
    Exit;
  end;
  lastMsg := ''; lastOk := True;
  repeat
    GuiDrawScene(GFX_SC_CAMP, w, p);
    GfxText57(4, 119, 'FIELD CAMP -- Campaign #' + FmtInt(c^.Id) + ' vs ' +
              UpperStr(NationShort(c^.Defender)), 14);
    GfxText57(4, 129, FmtComma(c^.Troops) + ' troops | ' + ObjectiveName(c^.Objective) +
              ' | Prog ' + FmtFx0(c^.Progress) + '% | Sup ' + FmtFx0(c^.SupplyLevel) + '%', 15);
    GfxText57(4, 141, '[1] Stay & Advance Year   [4] Live Map', 11);
    GfxText57(4, 151, '[2] Ride Home to Capital  [5] Ledger', 11);
    GfxText57(4, 161, '[3] Recall Host Home      [6] Chronicle   [S] Supply', 11);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[1-6/S] Camp Order  [7] Save/Load  [T] Title  [Q] Quit');

    ch := GuiReadChoice;
    if (ch = '1') or (ch = '0') or (ch = #13) then begin GuiFieldCamp := 'advance'; Exit; end
    else if ch = '2' then begin RulerComesHome(w, c); GuiFieldCamp := 'advance'; Exit; end
    else if ch = '3' then begin RecallCampaign(w, c); GuiFieldCamp := 'advance'; Exit; end
    else if ch = 's' then
    begin
      if SetCampSupplyMode(w, c^.Id, TSupplyMode((Ord(c^.SupplyMode) + 1) mod 3), msg) then
      begin lastOk := True; lastMsg := msg; SfxClick; end
      else begin lastOk := False; lastMsg := msg; end;
    end
    else if ch = '4' then GuiShowMap(w, envoyNat)
    else if ch = '5' then GuiShowLedger(w, p)
    else if ch = '6' then GuiShowChronicle(w, p)
    else if (ch = '7') or (ch = '8') then
    begin
      if GuiSaveLoadModal(w) then begin GuiFieldCamp := 'reload'; Exit; end;
    end
    else if (ch = 't') or (ch = 'q') then
    begin
      if GuiConfirm('Save chronicle before leaving?') then GuiSaveMenu(w);
      if ch = 't' then GuiFieldCamp := 'title' else GuiFieldCamp := 'quit';
      Exit;
    end;
  until False;
end;

{ ---- Main Graphical Game Loop & App Entry ---- }

function GuiMainLoop: string;
var
  p: PNation;
  outcome: string;
  before: TYearStart;
  opts: TSimOptions;
  sum: PYearSummary;
  depNotes: TNoteList;
begin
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
      outcome := GuiCouncilHall(gWorld, p);

    if (outcome = 'quit') or (outcome = 'title') then begin GuiMainLoop := outcome; Exit; end;
    if outcome = 'reload' then Continue;

    CaptureYearStart(p, before);
    FillChar(opts, SizeOf(opts), 0);
    opts.VisitPrompt := GuiCbVisitPrompt;
    opts.TacticChooser := GuiCbTacticChooser;
    opts.PostVisitStay := GuiCbPostStay;
    opts.DeputyAlreadyRan := True;
    opts.BattleAnnounce := GuiCbBattleAnn;
    opts.PreBattleBrief := GuiCbPreBrief;
    opts.TransitPrompt := GuiCbTransit;
    opts.MilitiaPrompt := GuiCbMilitia;
    opts.EnvoyPrompt := GuiCbEnvoy;

    New(sum);
    SimulateYear(gWorld, opts, sum^);
    GuiYearSummary(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], before, sum^);
    sum^.Done;
    Dispose(sum);
  until False;
end;

function GuiAppLoop(hasSeed: Boolean; fixedSeed: LongInt; const loadPath: string): Boolean;
var
  ch: Char;
  w2: PWorld;
  err: string;
  dummyNat: TNationId;
begin
  { Returns True if user quit cleanly; False if user switched to non-GUI video mode }
  GuiAppLoop := True;
  GfxEnter;
  GuiResetArtCache;

  if Length(loadPath) > 0 then
  begin
    w2 := LoadWorldBin(loadPath, err);
    if w2 <> nil then
    begin
      gWorld := w2;
      if GuiMainLoop = 'quit' then begin GfxLeave; Exit; end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else
    begin
      GuiTitleBar('LOAD ERROR');
      GuiFullClear;
      GfxText57Center(90, 'Failed to load ' + Copy(loadPath, 1, 24) + ': ' + Copy(err, 1, 22), 12);
      GuiFootBar('[Any key] Continue to Title');
      if GuiReadChoice = #0 then ;
    end;
  end;

  SfxTitle;
  repeat
    ch := GuiTitleMenu;
    if (ch = '1') or (ch = #13) then
    begin
      if GuiSetupNewGame(hasSeed, fixedSeed) then
      begin
        if GuiMainLoop = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '2' then
    begin
      if GuiLoadMenu then
      begin
        if GuiMainLoop = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
    end
    else if ch = '3' then GuiShowMap(nil, dummyNat)
    else if ch = 'v' then begin gVerbose := not gVerbose; SfxClick; end
    else if ch = 's' then begin gSndMode := (gSndMode + 1) mod 3; SfxClick; end
    else if ch = 'g' then
    begin
      GfxLeave;
      gGfxMode := (gGfxMode + 1) mod 6;
      if not GfxUiActive then
      begin
        GuiAppLoop := False;
        Exit;
      end;
      GfxEnter;
      GuiResetArtCache;
    end
    else if (ch = 'q') or (ch = #27) then Break;
  until False;

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  GfxLeave;
end;

end.
