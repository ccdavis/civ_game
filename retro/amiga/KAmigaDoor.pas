{$I KDefs.inc}
unit KAmigaDoor;

{ Commodore Amiga 80-column HiRes + 64-color EHB screens for all 5 Council Doors
  (Steward, Scholars, Marshal, Envoys, Temple) plus Full-Page 30-row Interactive
  Briefing, Ledger, Chronicle, and 64-Color EHB Art Gallery. }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KAmigaGfx, KSound, KAmigaUi;

procedure AmiDoorSteward(w: PWorld; p: PNation);
procedure AmiDoorWorks(w: PWorld; p: PNation);
procedure AmiDoorCaptives(w: PWorld; p: PNation);
procedure AmiDoorScholars(w: PWorld; p: PNation);
procedure AmiDoorMarshal(w: PWorld; p: PNation);
procedure AmiDoorEnvoys(w: PWorld; p: PNation; directTgt: TNationId);
procedure AmiDoorTemple(w: PWorld; p: PNation);

function AmiShowBriefing(w: PWorld; p: PNation): Char;
procedure AmiShowLedger(w: PWorld; p: PNation);
procedure AmiShowChronicle(w: PWorld; p: PNation);
procedure AmiShowArtGallery(w: PWorld; p: PNation);

implementation

procedure ShowStatusMsg(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);
begin
  AmiReport(lastOk, lastMsg, ok, msg);
end;

function DoneTag(w: PWorld; act: TTurnAction): string;
begin
  if (w <> nil) and (act in w^.Core.TurnActions) then DoneTag := ' (done)'
  else DoneTag := '';
end;

{ ---- Door 1: The Steward (Domestic Policy, Public Works, Captives) ---- }

procedure AmiDoorWorks(w: PWorld; p: PNation);
var
  ch: Char;
  q: TWorkQuote;
  bd: TGreerBreakdown;
  pts, coin, timb, aqCov: TFixed;
  msg, lastMsg, eff: string;
  lastOk: Boolean;
  k: TWorkKind;
  m, sub: TAmiMenu;
  sel: Integer;
  aqCol: Byte;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    AmiDrawScene(AmiCityArtId(p), w, p);
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
    QuoteRepairs(p, w, pts, coin, timb);
    aqCov := AqueductCoverage(p);
    if aqCov < FxPct(70) then aqCol := 12 else aqCol := 7;
    UiText(8, 17, 'PUBLIC WORKS  |  Output: ' + FmtFx1(bd.Production) +
           '   Maint: ' + FmtFx1(bd.Maintenance) + '   Surplus: ' + FmtSignedFx1(bd.Surplus), 14);
    UiText(8, 28, 'Roads:' + FmtFx0(p^.Greer.Works[wkRoads]) +
           '   Canals:' + FmtFx0(p^.Greer.Works[wkCanals]) +
           '   Aqueducts:' + FmtFx0(p^.Greer.Works[wkAqueducts]) +
           ' (' + FmtFx0(FxMulI(aqCov, 100)) + '% cov)   Harbors:' +
           FmtFx0(p^.Greer.Works[wkHarbors]), aqCol);
    AmiMenuInit(m, 1, sel);
    AmiMenuAdd(m, 8, 42, 624, '1', '[1] Capital Stance: ' + CapStanceName(p^.Policy.CapitalStance), 11);
    AmiMenuAdd(m, 8, 56, 624, '2', '[2] Works Focus:    ' + WorksFocusName(p^.Policy.WorksFocus), 11);
    AmiMenuAdd(m, 8, 70, 624, '3', '[3] Commission Major Public Work' + DoneTag(w, taWorkComm), 15);
    AmiMenuAdd(m, 8, 84, 624, '4', '[4] Fund Repairs (' + FmtFx0(coin) + 'c -> -' + FmtFx1(pts) +
               ' maint)' + DoneTag(w, taRepairs), 15);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click/1-4] Select   [Enter] Order   [Esc] Back to Steward');

    ch := AmiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Policy.CapitalStance := TCapitalStance((Ord(p^.Policy.CapitalStance) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Capital Stance -> ' + CapStanceName(p^.Policy.CapitalStance));
    end
    else if ch = '2' then
    begin
      p^.Policy.WorksFocus := TWorksFocus((Ord(p^.Policy.WorksFocus) + 1) mod 5);
      ShowStatusMsg(lastOk, lastMsg, True, 'Works Focus -> ' + WorksFocusName(p^.Policy.WorksFocus));
    end
    else if ch = '3' then
    begin
      AmiPaneClear;
      UiText(8, 18, 'COMMISSION MAJOR PUBLIC WORK (1 per year):', 14);
      AmiMenuInit(sub, 1, 0);
      for k := wkRoads to wkHarbors do
      begin
        QuoteCommissionWork(p, w, k, q);
        case k of
          wkRoads:     eff := 'increases dues & muster speed';
          wkCanals:    eff := 'boosts harvest & flood control';
          wkAqueducts: eff := 'guards cities against plague';
        else eff := 'expands sea trade & harbor capacity';
        end;
        if (wfImportedTimber in q.Flags) or (wfImportedOre in q.Flags) then
          eff := eff + ' (imported materials)';
        AmiMenuAdd(sub, 8, 34 + Ord(k) * 16, 624, Chr(Ord('1') + Ord(k)),
                   '[' + FmtInt(Ord(k) + 1) + '] ' + PadR(WorkKindName(k), 11) + ' ' +
                   PadL(FmtFx0(q.CoinCost) + 'c', 5) + '  --  ' + eff, 15);
      end;
      AmiFootBar('[Arrows/Click/1-4] Select   [Enter] Commission   [Esc] Cancel');
      ch := AmiMenuRun(sub, '');
      if (ch >= '1') and (ch <= '4') then
        ShowStatusMsg(lastOk, lastMsg, CommissionPublicWork(p, w, TWorkKind(Ord(ch) - Ord('1')), msg), msg);
    end
    else if ch = '4' then
      ShowStatusMsg(lastOk, lastMsg, PayForRepairs(p, w, msg), msg);
  until False;
end;

procedure AmiDoorCaptives(w: PWorld; p: PNation);
var
  ch: Char;
  hMil, eMil: TTroops;
  hCiv, eCiv, fTot, fEl, fRest, freedK, leftK: TFixed;
  lastMsg: string;
  lastOk: Boolean;
  m: TAmiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    HeldPrisonerCounts(p, hMil, hCiv);
    EligiblePrisonerCounts(p, eMil, eCiv);
    ForeignSlaveCounts(p, fTot, fEl, fRest);
    AmiDrawScene(AmiCityArtId(p), w, p);
    UiText(8, 17, 'WAR CAPTIVES & SLAVERY  |  Policy: ' + CaptivePolName(p^.Policy.CaptivePolicy), 14);
    UiText(8, 28, 'Held Prisoners: ' + FmtComma(hMil) + ' military, ' + FmtFx1(hCiv) + 'k civilian  (Eligible: ' +
           FmtComma(eMil) + ' mil / ' + FmtFx1(eCiv) + 'k civ)', 15);
    UiText(8, 39, 'Foreign Slaves: ' + FmtFx1(fTot) + 'k  (Restive: ' + FmtFx1(fRest) +
           'k, Eligible for Manumission: ' + FmtFx1(fEl) + 'k)', 7);
    AmiMenuInit(m, 2, sel);
    AmiMenuAddBtn(m, 8,   56, 304, '1', '[1] Cycle Captive Policy', 11);
    AmiMenuAddBtn(m, 8,   76, 304, '2', '[2] Enslave Held Prisoners', 11);
    AmiMenuAddBtn(m, 326, 56, 304, '3', '[3] Free Eligible Prisoners', 11);
    AmiMenuAddBtn(m, 326, 76, 304, '4', '[4] Manumit Eligible Slaves', 11);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click/1-4] Select   [Enter] Action   [Esc] Back to Steward');

    ch := AmiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Policy.CaptivePolicy := TCaptivePol((Ord(p^.Policy.CaptivePolicy) + 1) mod 4);
      ShowStatusMsg(lastOk, lastMsg, True, 'Captive Policy -> ' + CaptivePolName(p^.Policy.CaptivePolicy));
    end
    else if ch = '2' then
    begin
      if (hMil = 0) and (hCiv <= 0) then
      begin ShowStatusMsg(lastOk, lastMsg, False, 'We hold no prisoners.'); Continue; end;
      EnslaveHeldPrisoners(w, p^.Id, hMil, hCiv);
      ShowStatusMsg(lastOk, lastMsg, True, 'Enslaved ' + FmtComma(hMil) + ' soldiers & ' + FmtFx1(hCiv) + 'k civilians.');
    end
    else if ch = '3' then
    begin
      FreeEligiblePrisoners(w, p^.Id, eMil, eCiv, freedK);
      if freedK <= 0 then
        ShowStatusMsg(lastOk, lastMsg, False, 'None have been held the two years needed.')
      else ShowStatusMsg(lastOk, lastMsg, True, 'Freed ' + FmtFx1(freedK) + 'k eligible prisoners.');
    end
    else if ch = '4' then
    begin
      ManumitForeignSlaves(w, p^.Id, FX_HALF, freedK, leftK);
      if freedK <= 0 then
        ShowStatusMsg(lastOk, lastMsg, False, 'None have been held the three years needed.')
      else ShowStatusMsg(lastOk, lastMsg, True, 'Manumitted ' + FmtFx1(freedK) + 'k foreign slaves.');
    end;
  until False;
end;

procedure AmiDoorSteward(w: PWorld; p: PNation);
var
  ch: Char;
  msg, lastMsg, gLbl: string;
  lastOk, impT: Boolean;
  amt, gCost, sAmt, sProc, sAvg, sEnd: TFixed;
  gb: TGrainBalance;
  m, sub: TAmiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    AmiDrawScene(AmiCityArtId(p), w, p);
    EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
    gCost := GranaryBuildCost(p, w, impT);
    if taGranary in w^.Core.TurnActions then gLbl := '[7] Build Granary (done)'
    else if impT then gLbl := '[7] Build Granary (' + FmtFx0(gCost) + 'c imp)'
    else gLbl := '[7] Build Granary (' + FmtFx0(gCost) + 'c)';
    UiText(8, 17, 'THE STEWARD  |  Granaries: ' + FmtFx0(p^.GrainStores) + '/' +
           FmtFx0(p^.GranaryCapacity) + 'k (net ' + FmtSignedFx1(gb.Net) + '/yr)  Stores:' +
           FmtInt(p^.Granaries) + '/12', 14);
    AmiMenuInit(m, 2, sel);
    AmiMenuAdd(m, 8,   32, 306, '1', '[1] Tax Level:   ' + TaxName(p^.Policy.TaxLevel), 15);
    AmiMenuAdd(m, 8,   46, 306, '2', '[2] Land Policy: ' + LandPolName(p^.Policy.LandPolicy), 15);
    AmiMenuAdd(m, 8,   60, 306, '3', '[3] Public Works & Repairs...', 11);
    AmiMenuAdd(m, 8,   74, 306, '4', '[4] Slavery:     ' + SlaveryName(p^.Policy.SlaveryPolicy), 15);
    AmiMenuAdd(m, 8,   88, 306, '5', '[5] Coinage:     ' + CoinPolName(p^.Policy.CoinPolicy), 15);
    AmiMenuAdd(m, 326, 32, 306, '6', '[6] Grain Market (' + FmtFx2(GrainPrice(p, w)) + 'c/k)', 15);
    AmiMenuAdd(m, 326, 46, 306, '7', gLbl, 15);
    AmiMenuAdd(m, 326, 60, 306, '8', '[8] Invest Agriculture (50c)' + DoneTag(w, taAgriInvest), 11);
    AmiMenuAdd(m, 326, 74, 306, '9', '[9] Hold Festival (35c)' + DoneTag(w, taFestival), 15);
    AmiMenuAdd(m, 326, 88, 306, 'c', '[C] War Captives & Slavery...', 15);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click/1-9/C] Select   [Enter] Order   [Esc] Council Hall');

    ch := AmiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Policy.TaxLevel := TTaxLevel((Ord(p^.Policy.TaxLevel) + 1) mod 4);
      ShowStatusMsg(lastOk, lastMsg, True, 'Tax Level -> ' + TaxName(p^.Policy.TaxLevel));
    end
    else if ch = '2' then
    begin
      p^.Policy.LandPolicy := TLandPolicy((Ord(p^.Policy.LandPolicy) + 1) mod 5);
      ShowStatusMsg(lastOk, lastMsg, True, 'Land Policy -> ' + LandPolName(p^.Policy.LandPolicy));
    end
    else if ch = '3' then AmiDoorWorks(w, p)
    else if ch = '4' then
    begin
      p^.Policy.SlaveryPolicy := TSlaveryPol((Ord(p^.Policy.SlaveryPolicy) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Slavery Policy -> ' + SlaveryName(p^.Policy.SlaveryPolicy));
    end
    else if ch = '5' then
    begin
      p^.Policy.CoinPolicy := TCoinPolicy((Ord(p^.Policy.CoinPolicy) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Coinage -> ' + CoinPolName(p^.Policy.CoinPolicy));
    end
    else if ch = '6' then
    begin
      QuoteGrainSale(p, w, FxI(10), sAmt, sProc, sAvg, sEnd);
      AmiPaneClear;
      UiFrameRect(44, 28, UI_W - 45, 114, 14);
      UiFillRect(45, 29, UI_W - 46, 113, 1);
      UiTextCenter(36, 'GRAIN MARKET  |  Buy: ' + FmtFx2(GrainPrice(p, w)) +
                   'c/k   Sell: ' + FmtFx2(sAvg) + 'c/k', 14);
      UiTextCenter(50, 'Granaries: ' + FmtFx0(p^.GrainStores) + '/' +
                   FmtFx0(p^.GranaryCapacity) + 'k  (annual net ' + FmtSignedFx1(gb.Net) + 'k)', 7);
      AmiMenuInit(sub, 2, 0);
      AmiMenuAddBtn(sub, 128, 74, 168, '1', '[1] Buy Grain', 10);
      AmiMenuAddBtn(sub, 344, 74, 168, '2', '[2] Sell Grain', 14);
      AmiFootBar('[Arrows/Click/1-2] Select   [Esc] Cancel');
      ch := AmiMenuRun(sub, '');
      if ch = '1' then
      begin
        if AmiPromptFx('Buy how many thousand grain (e.g. 20)?', amt) then
          ShowStatusMsg(lastOk, lastMsg, BuyGrain(p, w, amt, msg), msg);
      end
      else if ch = '2' then
      begin
        if AmiPromptFx('Sell how many thousand grain (e.g. 20)?', amt) then
          ShowStatusMsg(lastOk, lastMsg, SellGrain(p, w, amt, msg), msg);
      end;
    end
    else if ch = '7' then ShowStatusMsg(lastOk, lastMsg, BuildGranaries(p, w, msg), msg)
    else if ch = '8' then ShowStatusMsg(lastOk, lastMsg, InvestInAgri(p, w, msg), msg)
    else if ch = '9' then ShowStatusMsg(lastOk, lastMsg, HoldFestival(p, w, msg), msg)
    else if ch = 'c' then AmiDoorCaptives(w, p);
  until False;
end;

{ ---- Door 2: The Scholars (Technology & Patronage) ---- }

procedure AmiDoorScholars(w: PWorld; p: PNation);
var
  ch: Char;
  lastMsg: string;
  lastOk: Boolean;
  m: TAmiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    AmiDrawScene(GFX_SCENE_SCHOLAR, w, p);
    UiText(8, 17, 'THE SCHOLARS  --  Invention, Learning & Royal Patronage', 14);
    UiText(8, 31, 'Agronomy   Lv.' + FmtInt(p^.Tech.Agronomy) + ' (' +
           FmtFx0(p^.Tech.AgronomyProg) + '%)        Mechanics  Lv.' +
           FmtInt(p^.Tech.Mechanics) + ' (' + FmtFx0(p^.Tech.MechanicsProg) + '%)', 15);
    UiText(8, 43, 'Civic      Lv.' + FmtInt(p^.Tech.Civic) + ' (' +
           FmtFx0(p^.Tech.CivicProg) + '%)        Philosophy Lv.' +
           FmtInt(p^.Tech.Philosophy) + ' (' + FmtFx0(p^.Tech.PhilosophyProg) + '%)', 15);
    AmiMenuInit(m, 1, sel);
    AmiMenuAddBtn(m, 8, 60, 624, '1', '[1] Research Focus: ' + TechFocusName(p^.Tech.Focus), 11);
    AmiMenuAddBtn(m, 8, 82, 624, '2', '[2] Patronage:      ' + PatronName(p^.Policy.TechPatronage) +
                  ' (' + FmtFx0(PatronageCost(p)) + ' coin/year)', 11);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click/1-2] Cycle   [Esc] Council Hall');

    ch := AmiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Tech.Focus := TTechFocus((Ord(p^.Tech.Focus) + 1) mod 5);
      ShowStatusMsg(lastOk, lastMsg, True, 'Research Focus -> ' + TechFocusName(p^.Tech.Focus));
    end
    else if ch = '2' then
    begin
      p^.Policy.TechPatronage := TTechPatron((Ord(p^.Policy.TechPatronage) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Patronage -> ' + PatronName(p^.Policy.TechPatronage));
    end;
  until False;
end;

{ ---- Door 3: The Marshal (Military, Fleet, Campaigns, Mounted, Reform) ---- }

procedure AmiDoorMounted(w: PWorld; p: PNation);
var
  ch: Char;
  v: LongInt;
  coin, gr: TFixed;
  msg, lastMsg: string;
  lastOk: Boolean;
  m: TAmiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    QuoteFastCavCost(p, w, 500, coin, gr);
    AmiDrawScene(GFX_SCENE_MARCH, w, p);
    UiText(8, 17, 'MOUNTED ARMS  --  Fast Cavalry & War Chariots', 14);
    UiText(8, 30, 'Fast Cavalry: ' + FmtComma(p^.FastCavalry) + ' / ' +
           FmtComma(MaxFastCavalry(p, w)) + '   (500 riders = ' + FmtFx0(coin) + 'c, ' + FmtFx1(gr) + 'k grain)', 15);
    if MaxChariots(p) > 0 then
      UiText(8, 42, 'War Chariots: ' + FmtInt(p^.Chariots) + ' / ' + FmtInt(MaxChariots(p)) +
             '   (16c, 1k grain each)', 15)
    else
      UiText(8, 42, 'War Chariots: 0 / 0   (Requires Mechanics Lv.1)', 7);
    AmiMenuInit(m, 2, sel);
    AmiMenuAddBtn(m, 8,   60, 304, '1', '[1] Recruit Fast Cavalry', 11);
    AmiMenuAddBtn(m, 8,   80, 304, '2', '[2] Disband Fast Cavalry', 11);
    AmiMenuAddBtn(m, 326, 60, 304, '3', '[3] Build War Chariots', 11);
    AmiMenuAddBtn(m, 326, 80, 304, '4', '[4] Retire War Chariots', 11);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click/1-4] Select   [Enter] Order   [Esc] Back to Marshal');
    ch := AmiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if AmiPromptNum('Recruit how many horsemen?', v) then
        ShowStatusMsg(lastOk, lastMsg, RecruitFastCav(p, w, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if AmiPromptNum('Disband how many horsemen?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandFastCav(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if AmiPromptNum('Build how many war-chariots?', v) then
        ShowStatusMsg(lastOk, lastMsg, BuildChariots(p, w, ToInt(v), msg), msg);
    end
    else if ch = '4' then
    begin
      if AmiPromptNum('Retire how many war-chariots?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandChariots(p, w, ToInt(v), msg), msg);
    end;
  until False;
end;

function AmiPickTargetNation(w: PWorld; p: PNation; const title: string;
                             var tgt: TNationId): Boolean;
var
  tgts: array[TNationIdx] of TNationId;
  cnt, i: Integer;
  st: string;
  ch: Char;
  m: TAmiMenu;
begin
  AmiPickTargetNation := False;
  tgt := NAT_NONE;
  cnt := 0;
  AmiPaneClear;
  UiText(8, 17, title, 14);
  AmiMenuInit(m, 1, 0);
  for i := 0 to NATION_COUNT - 1 do
    if (i <> p^.Id) and w^.Nations[i]^.IsAlive then
    begin
      tgts[cnt] := TNationId(i);
      st := '';
      if w^.AtWar(p^.Id, TNationId(i)) then st := st + ' [WAR]';
      if w^.IsAllied(p^.Id, TNationId(i)) then st := st + ' [ALLY]';
      if w^.HasTrade(p^.Id, TNationId(i)) then st := st + ' [TRADE]';
      if w^.TruceYears(p^.Id, TNationId(i)) > 0 then
        st := st + ' [TRUCE ' + FmtInt(w^.TruceYears(p^.Id, TNationId(i))) + 'y]';
      AmiMenuAdd(m, 8, 30 + cnt * 14, 624, Chr(Ord('1') + cnt),
                 '[' + FmtInt(cnt + 1) + '] ' + PadR(NationName(TNationId(i)), 22) + ' Rel:' +
                 PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 4) +
                 '  Army:' + PadL(FmtComma(w^.Nations[i]^.StandingTroops), 6) +
                 '  Prov:' + PadL(FmtInt(w^.Nations[i]^.Provinces), 2) + st, 15);
      Inc(cnt);
    end;
  AmiFootBar('[Arrows/Click/1-' + FmtInt(cnt) + '] Select Realm   [Enter] Pick   [Esc] Cancel');
  ch := AmiMenuRun(m, '0q');
  if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
  begin
    tgt := tgts[Ord(ch) - Ord('1')];
    AmiPickTargetNation := True;
  end;
end;

procedure AmiLaunchCampaign(w: PWorld; p: PNation; var lastOk: Boolean; var lastMsg: string);
var
  tgt: TNationId;
  ch: Char;
  obj: TObjective;
  troops, availT, fv: LongInt;
  availF, fleet: TFleetCount;
  rulerGoes, forcePass, isFr: Boolean;
  route: TRouteInfo;
  cns: TCounsel;
  transit: TNationId;
  pass: Boolean;
  msg, why, rtS: string;
  used: Integer;
  m: TAmiMenu;
begin
  availT := HomeTroops(w, p^.Id);
  if availT < 300 then
  begin
    ShowStatusMsg(lastOk, lastMsg, False, 'Need at least 300 home troops to launch a campaign.');
    Exit;
  end;
  AmiDrawScene(GFX_SCENE_MARCH, w, p);
  if not AmiPickTargetNation(w, p, 'LAUNCH CAMPAIGN -- Select Target Realm:', tgt) then Exit;
  if (not w^.AtWar(p^.Id, tgt)) and (w^.TruceYears(p^.Id, tgt) > 0) then
  begin ShowStatusMsg(lastOk, lastMsg, False, TruceMsg(w, tgt)); Exit; end;

  AmiPaneClear;
  UiText(8, 17, 'CAMPAIGN OBJECTIVE AGAINST ' + UpperStr(NationName(tgt)) + ':', 14);
  AmiMenuInit(m, 2, 0);
  AmiMenuAddBtn(m, 8,   34, 304, '1', '[1] Raid Frontier (plunder & captives)', 15);
  AmiMenuAddBtn(m, 8,   56, 304, '2', '[2] Conquer Border Province', 15);
  AmiMenuAddBtn(m, 8,   78, 304, '3', '[3] Besiege Enemy Capital', 15);
  AmiMenuAddBtn(m, 326, 34, 304, '4', '[4] Subjugate Realm (tribute)', 15);
  AmiMenuAddBtn(m, 326, 56, 304, '5', '[5] Raid by Sea (coastal strike)', 11);
  AmiFootBar('[Arrows/Click/1-5] Select Objective   [Enter] Pick   [Esc] Cancel');
  ch := AmiMenuRun(m, '');
  if (ch < '1') or (ch > '5') then Exit;
  obj := TObjective(Ord(ch) - Ord('1'));
  if (obj = objNavalRaid) and ((not p^.IsCoastal) or (not w^.Nations[tgt]^.IsCoastal)) then
  begin ShowStatusMsg(lastOk, lastMsg, False, 'Coastal raids require coastal realms.'); Exit; end;

  pass := PickTransit(w, tgt, obj, transit, why);
  CampaignRoute(w, p^.Id, tgt, obj, transit, route, isFr);
  availF := HomeFleet(w, p^.Id);

  AmiPaneClear;
  rtS := 'Route: ' + MarchWords(route);
  if transit <> NAT_NONE then
  begin
    if pass then rtS := rtS + ' via ' + NationShort(transit) + ' (Passage Granted)'
    else rtS := rtS + ' via ' + NationShort(transit) + ' (DENIED)';
  end;
  UiText(8, 18, Copy(rtS, 1, AMI_COLS), 14);
  UiText(8, 30, 'Available at home: ' + FmtComma(availT) + ' troops, ' + FmtInt(availF) + ' warships', 15);
  if not AmiPromptNum('Commit how many troops (300-' + FmtComma(availT) + ')?', troops) then Exit;

  fleet := 0;
  if GoesBySea(route, obj) then
  begin
    if not AmiPromptNum('Warships to commit (need ' + FmtInt(ShipsNeeded(troops)) + ', have ' +
                        FmtInt(availF) + '):', fv) then Exit;
    if fv < 0 then Exit;
    fleet := TFleetCount(ToInt(fv));
  end;
  ch := AmiAsk('Lead this host personally as Ruler?', False, True);
  if ch = KEY_ESC then Exit;
  rulerGoes := ch = 'y';

  CampaignCounsel(w, tgt, obj, transit, troops, fleet, rulerGoes, cns);
  AmiPaneClear;
  UiText(8, 17, 'MARSHAL COUNSEL [' + cns.Verdict + ']:', 14);
  UiWrapText(8, 29, AMI_COLS, 4, cns.Text, 15, used);
  if pass then
  begin
    if not AmiConfirm('Launch this campaign?') then Exit;
  end
  else if AmiAsk('Force passage? This means WAR with ' + NationShort(transit) + '!', True, True) <> 'y' then
    Exit;
  forcePass := not pass;
  ShowStatusMsg(lastOk, lastMsg,
                LaunchPlayerCampaign(w, tgt, obj, troops, fleet, rulerGoes, transit, forcePass, msg),
                msg);
end;

procedure AmiDoorMarshal(w: PWorld; p: PNation);
var
  ch, subCh: Char;
  v, availT: LongInt;
  i, cnt, sel, retCnt: Integer;
  cp: Byte;
  nm, tr, msg, lastMsg, infoS: string;
  lastOk: Boolean;
  rcC, rcG, upf: TFixed;
  blk: TNavalBlockadeInfo;
  campIdx: array[0..4] of Integer;
  m, sub: TAmiMenu;
  c: PCampaign;
  cCol: Byte;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    availT := HomeTroops(w, p^.Id);
    GetNavalBlockadeInfo(p, w, blk);
    AmiDrawScene(GFX_SCENE_MUSTER, w, p);
    if p^.ServiceTerm = stShortTerm then nm := '4-yr' else nm := '25-yr';
    UiText(8, 16, 'THE MARSHAL  --  ' + DocName(p^.Doctrine) + ' (' + nm + ' service)', 14);
    UiText(8, 26, 'Troops: ' + FmtComma(p^.StandingTroops) + ' (Home ' + FmtComma(availT) +
           ')   Training: ' + FmtFx0(p^.ArmyTraining) + '   Fleet: ' + FmtInt(p^.Fleet) +
           '   Forts: ' + FmtFx0(p^.Fortifications), 15);
    if blk.Severity >= FxPct(15) then
      UiText(8, 36, FitStr('NAVAL BLOCKADE: ' + NationShort(blk.Blockader) + ' ' +
             FmtFx0(FxMulI(blk.Severity, 100)) + '% (need ' + FmtInt(blk.ShipsNeeded) +
             ' ships, ' + blk.SortieOdds + ')', AMI_COLS), 12)
    else if p^.ReformTarget <> DOC_NONE then
      UiText(8, 36, 'REFORMING DOCTRINE -> ' + DocShort(p^.ReformTarget) + ' (' +
             Pluralize(p^.ReformYearsLeft, 'yr left)', 'yrs left)'), 14)
    else if (p^.General.Off.Loyalty < FxI(45)) or (p^.Deputy.Off.Loyalty < FxI(45)) then
      UiText(8, 36, '! LOW LOYALTY: General ' + FmtFx0(p^.General.Off.Loyalty) +
             ' | Deputy ' + FmtFx0(p^.Deputy.Off.Loyalty) + ' -> [7] Officers', 12)
    else
      UiText(8, 36, 'General: ' + p^.General.Off.Name + ' (Skill ' +
             FmtInt(p^.General.Off.Competence) + ', Loyalty ' +
             FmtFx0(p^.General.Off.Loyalty) + ')', 7);

    AmiMenuInit(m, 3, sel);
    AmiMenuAdd(m, 8,   50, 198, '1', '[1] Recruit Troops', 11);
    AmiMenuAdd(m, 8,   64, 198, '2', '[2] Disband Troops', 11);
    AmiMenuAdd(m, 8,   78, 198, '3', '[3] Build Warships', 11);
    AmiMenuAdd(m, 8,   92, 198, '9', '[9] Term: ' + nm, 15);
    AmiMenuAdd(m, 214, 50, 202, '4', '[4] Drill / Fortify', 11);
    AmiMenuAdd(m, 214, 64, 202, '5', '[5] Launch Campaign', 14);
    AmiMenuAdd(m, 214, 78, 202, '6', '[6] Military Reform', 11);
    if blk.Severity >= FxPct(15) then
      AmiMenuAdd(m, 214, 92, 202, 'b', '[B] Break Blockade!', 12);
    AmiMenuAdd(m, 424, 50, 206, '7', '[7] Officers & Honors', 11);
    AmiMenuAdd(m, 424, 64, 206, '8', '[8] Armies Abroad', 11);
    AmiMenuAdd(m, 424, 78, 206, 'm', '[M] Mounted Arms...', 11);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click] Select   [Enter] Order   [Esc] Council Hall');

    ch := AmiMenuRun(m, '9b0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      QuoteRecruitCost(p, 1000, p^.ServiceTerm, rcC, rcG);
      if AmiPromptNum('Recruit troops (1k=' + FmtFx0(rcC) + 'c, ' + FmtFx1(rcG) + 'k gr | max ' +
                      FmtComma(MaxL(0, MaxLevyPool(p) - p^.StandingTroops)) + '):', v) then
        ShowStatusMsg(lastOk, lastMsg, RecruitTroops(p, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if AmiPromptNum('Disband how many troops (home ' + FmtComma(availT) + ')?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandTroops(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if AmiPromptNum('Build how many warships (14c each)?', v) then
        ShowStatusMsg(lastOk, lastMsg, BuildWarships(p, ToInt(v), w, msg), msg);
    end
    else if ch = '4' then
    begin
      AmiPaneClear;
      UiFrameRect(44, 28, UI_W - 45, 110, 14);
      UiFillRect(45, 29, UI_W - 46, 109, 1);
      UiTextCenter(38, 'TRAINING & FORTIFICATIONS', 14);
      AmiMenuInit(sub, 2, 0);
      AmiMenuAddBtn(sub, 72,  66, 236, '1', '[1] Drill Army (35c)' + DoneTag(w, taDrill), 15);
      AmiMenuAddBtn(sub, 332, 66, 236, '2', '[2] Fortify Borders (55c)' + DoneTag(w, taForts), 15);
      AmiFootBar('[Arrows/Click/1-2] Select   [Esc] Cancel');
      subCh := AmiMenuRun(sub, '');
      if subCh = '1' then ShowStatusMsg(lastOk, lastMsg, DrillArmy(p, w, msg), msg)
      else if subCh = '2' then ShowStatusMsg(lastOk, lastMsg, StrengthenForts(p, w, msg), msg);
    end
    else if ch = '5' then AmiLaunchCampaign(w, p, lastOk, lastMsg)
    else if ch = '6' then
    begin
      AmiPaneClear;
      UiText(8, 17, 'REFORM TOWARD WHICH MILITARY DOCTRINE? (total cost, duration)', 14);
      AmiMenuInit(sub, 2, 0);
      for i := 0 to DOCTRINE_COUNT - 1 do
        AmiMenuAdd(sub, 8 + (i div 4) * 316, 32 + (i mod 4) * 16, 306, Chr(Ord('1') + i),
                   '[' + FmtInt(i + 1) + '] ' + PadR(DocShort(TDoctrineId(i)), 16) + ' ' +
                   FmtFx0(DocSpecs[i].ReformCost) + 'c  (' + FmtInt(DocSpecs[i].ReformYears) + ' yrs)', 15);
      AmiFootBar('[Arrows/Click/1-7] Select   [Enter] Begin Reform   [Esc] Cancel');
      subCh := AmiMenuRun(sub, '');
      if (subCh >= '1') and (subCh <= '7') then
      begin
        i := Ord(subCh) - Ord('1');
        upf := FxI(FxRound(DocSpecs[i].ReformCost shr 2));
        if (i = p^.Doctrine) or (p^.ReformTarget <> DOC_NONE) or
           AmiConfirm('Reform toward ' + DocShort(TDoctrineId(i)) + ' (' + FmtFx0(upf) + 'c upfront)?') then
          ShowStatusMsg(lastOk, lastMsg, StartMilReform(p, TDoctrineId(i), msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      AmiPaneClear;
      UiText(8, 18, 'OFFICERS  |  General Loyalty: ' + FmtFx0(p^.General.Off.Loyalty) +
             '   |   Deputy Loyalty: ' + FmtFx0(p^.Deputy.Off.Loyalty), 14);
      AmiMenuInit(sub, 2, 0);
      AmiMenuAddBtn(sub, 8,   38, 304, '1', '[1] Appoint General (45c)', 15);
      AmiMenuAddBtn(sub, 8,   62, 304, '2', '[2] Appoint Deputy  (45c)', 15);
      AmiMenuAddBtn(sub, 326, 38, 304, '3', '[3] Honor General (40c)', 15);
      AmiMenuAddBtn(sub, 326, 62, 304, '4', '[4] Honor Deputy  (40c)', 15);
      AmiFootBar('[Arrows/Click/1-4] Select   [Esc] Cancel');
      subCh := AmiMenuRun(sub, '');
      if (subCh = '1') or (subCh = '2') then
      begin
        AmiPaneClear;
        UiText(8, 17, 'SELECT CANDIDATE (1-5):', 14);
        AmiMenuInit(sub, 1, 0);
        for i := 0 to 4 do
        begin
          if subCh = '1' then GetCandidateGeneral(i, nm, tr, cp)
          else GetCandidateDeputy(i, nm, tr, cp);
          AmiMenuAdd(sub, 8, 32 + i * 15, 624, Chr(Ord('1') + i),
                     '[' + FmtInt(i + 1) + '] ' + PadR(nm, 18) + '  (' + tr + ', Skill ' + FmtInt(cp) + ')', 15);
        end;
        AmiFootBar('[Arrows/Click/1-5] Select   [Enter] Appoint   [Esc] Cancel');
        ch := AmiMenuRun(sub, '');
        if (ch >= '1') and (ch <= '5') then
        begin
          if subCh = '1' then
            ShowStatusMsg(lastOk, lastMsg, AppointGeneral(p, Ord(ch) - Ord('1'), msg), msg)
          else
            ShowStatusMsg(lastOk, lastMsg, AppointDeputy(p, Ord(ch) - Ord('1'), msg), msg);
        end;
      end
      else if subCh = '3' then ShowStatusMsg(lastOk, lastMsg, RewardOfficer(p, w, True, msg), msg)
      else if subCh = '4' then ShowStatusMsg(lastOk, lastMsg, RewardOfficer(p, w, False, msg), msg);
    end
    else if ch = '8' then
    begin
      AmiPaneClear;
      UiText(8, 17, 'OUR ARMIES ABROAD:', 14);
      AmiMenuInit(sub, 1, 0);
      cnt := 0;
      for i := 0 to Integer(w^.CampCount) - 1 do
        if (cnt < 5) and (w^.Campaigns[i] <> nil) and (w^.Campaigns[i]^.Attacker = p^.Id) then
        begin
          c := w^.Campaigns[i];
          campIdx[cnt] := i;
          infoS := '[' + FmtInt(cnt + 1) + '] vs ' + NationShort(c^.Defender) + '  ' +
                   FmtComma(c^.Troops) + ' troops  (' + ObjectiveName(c^.Objective) +
                   ', Sup ' + FmtFx0(c^.SupplyLevel) + '%)';
          if c^.MarchYearsLeft > 0 then infoS := infoS + ' [March]';
          if c^.DeadOfSickness > 0 then infoS := infoS + ' [Fev -' + FmtComma(c^.DeadOfSickness) + ']';
          if c^.SupplyLevel < FxI(45) then cCol := 12 else cCol := 15;
          AmiMenuAdd(sub, 8, 32 + cnt * 15, 624, Chr(Ord('1') + cnt), Copy(infoS, 1, AMI_COLS), cCol);
          Inc(cnt);
        end;
      retCnt := 0;
      infoS := '';
      for i := 0 to Integer(w^.RetCount) - 1 do
        if w^.Returning[i].Nation = p^.Id then
        begin
          Inc(retCnt);
          if retCnt = 1 then
            infoS := 'Returning home: ' + FmtComma(w^.Returning[i].Troops) + ' troops from ' +
                     NationShort(w^.Returning[i].FromNat) + ' (' +
                     FmtInt(w^.Returning[i].YearsLeft) + 'y)';
        end;
      if (cnt = 0) and (retCnt = 0) then
        ShowStatusMsg(lastOk, lastMsg, False, 'No armies are abroad or returning.')
      else if cnt = 0 then
        AmiNotice(True, infoS)
      else
      begin
        if retCnt > 0 then UiText(8, 112, Copy(infoS, 1, AMI_COLS), 11);
        AmiFootBar('[Arrows/Click/1-' + FmtInt(cnt) + '] Manage Army   [Esc] Cancel');
        subCh := AmiMenuRun(sub, '');
        if (subCh >= '1') and (Ord(subCh) - Ord('1') < cnt) then
        begin
          i := campIdx[Ord(subCh) - Ord('1')];
          c := w^.Campaigns[i];
          AmiPaneClear;
          UiText(8, 17, 'HOST vs ' + UpperStr(NationShort(c^.Defender)) + ' (' +
                 ObjectiveName(c^.Objective) + ', Supply ' + FmtFx0(c^.SupplyLevel) + '%)', 14);
          if c^.SupplyLevel < FxI(45) then
            UiText(8, 28, '! STARVING: troops deserting. Switch to Forage or Recall.', 12)
          else if c^.MarchYearsLeft > 0 then
            UiText(8, 28, 'On the march; arrives next season.', 11)
          else
            UiText(8, 28, 'Current supply mode: ' + SupplyModeName(c^.SupplyMode), 7);
          AmiMenuInit(sub, 1, 0);
          AmiMenuAdd(sub, 8, 42, 624, '1', '[1] Recall host home', 15);
          AmiMenuAdd(sub, 8, 56, 624, '2', '[2] Supply by depot wagons (costs home grain)', 11);
          AmiMenuAdd(sub, 8, 70, 624, '3', '[3] Forage the enemy countryside', 11);
          AmiMenuAdd(sub, 8, 84, 624, '4', '[4] Tight rations', 11);
          AmiFootBar('[Arrows/Click/1-4] Select Order   [Esc] Cancel');
          subCh := AmiMenuRun(sub, '');
          if subCh = '1' then
          begin
            if AmiConfirm('Recall our host from ' + NationShort(c^.Defender) + '?') then
            begin
              RecallCampaign(w, c);
              ShowStatusMsg(lastOk, lastMsg, True, 'Campaign recalled.');
            end;
          end
          else if (subCh >= '2') and (subCh <= '4') then
            ShowStatusMsg(lastOk, lastMsg,
                          SetCampSupplyMode(w, c^.Id, TSupplyMode(Ord(subCh) - Ord('2')), msg), msg);
        end;
      end;
    end
    else if ch = '9' then
    begin
      if p^.ServiceTerm = stShortTerm then
        ShowStatusMsg(lastOk, lastMsg, SetServiceTerm(p, w, stCareer, msg), msg)
      else
        ShowStatusMsg(lastOk, lastMsg, SetServiceTerm(p, w, stShortTerm, msg), msg);
    end
    else if ch = 'm' then AmiDoorMounted(w, p)
    else if ch = 'b' then ShowStatusMsg(lastOk, lastMsg, BreakNavalBlockade(p, w, msg), msg);
  until False;
end;

{ ---- Door 4: The Envoys (Diplomacy, Covert Ops, Prisoner Exchange) ---- }

procedure AmiCovertOps(w: PWorld; p: PNation; tgt: TNationId;
                       var lastOk: Boolean; var lastMsg: string);
var
  op: TCovertOp;
  availMsg: string;
  odds: TCovertOdds;
  res: TCovertResult;
  ch: Char;
  third: TNationId;
  rng: TRNG;
  m: TAmiMenu;
begin
  AmiPaneClear;
  UiText(8, 17, 'COVERT OPERATIONS vs ' + UpperStr(NationName(tgt)) + ' (cost, success chance):', 14);
  AmiMenuInit(m, 2, 0);
  for op := copSabForts to copStrikeTemples do
  begin
    if CovertOpAvailable(w, p^.Id, tgt, op, availMsg) then
    begin
      EstimateCovertOdds(w, p^.Id, tgt, op, odds);
      availMsg := FmtFx0(FxMulI(odds.SuccessChance, 100)) + '%';
    end
    else availMsg := 'N/A';
    AmiMenuAdd(m, 8 + (Ord(op) div 4) * 316, 32 + (Ord(op) mod 4) * 16, 306,
               Chr(Ord('1') + Ord(op)),
               '[' + FmtInt(Ord(op) + 1) + '] ' + PadR(CovertShort(op), 18) + ' ' +
               PadL(FmtFx0(CovertSpecs[op].Cost) + 'c', 5) + '  ' + availMsg, 15);
  end;
  AmiFootBar('[Arrows/Click/1-8] Select   [Enter] Launch Operation   [Esc] Cancel');
  ch := AmiMenuRun(m, '');
  if (ch < '1') or (ch > '8') then Exit;
  op := TCovertOp(Ord(ch) - Ord('1'));
  third := NAT_NONE;
  if op = copUndermineAlly then
    third := PickUndermineThirdParty(w, p^.Id, tgt);
  ActionRNG(w, 73 + Ord(op), rng);
  RunCovertOp(w, p^.Id, tgt, op, third, rng, res);
  if Length(res.Fallout) > 0 then res.Msg := Copy(res.Msg + ' ' + res.Fallout, 1, 255);
  ShowStatusMsg(lastOk, lastMsg, cvSucceeded in res.Flags, res.Msg);
end;

function AmiPickOfTwo(const title, a, b: string): Char;
var
  m: TAmiMenu;
begin
  AmiPaneClear;
  UiFrameRect(44, 28, UI_W - 45, 110, 14);
  UiFillRect(45, 29, UI_W - 46, 109, 1);
  UiTextCenter(38, title, 14);
  AmiMenuInit(m, 2, 0);
  AmiMenuAddBtn(m, 72,  66, 236, '1', a, 15);
  AmiMenuAddBtn(m, 332, 66, 236, '2', b, 15);
  AmiFootBar('[Arrows/Click/1-2] Select   [Esc] Cancel');
  AmiPickOfTwo := AmiMenuRun(m, '');
end;

procedure AmiDoorEnvoys(w: PWorld; p: PNation; directTgt: TNationId);
var
  tgt: TNationId;
  ch, subCh: Char;
  msg, lastMsg, st, brk, gLbl, pA, pB, pPrompt: string;
  lastOk: Boolean;
  idem: TFixed;
  pev: TPeaceEval;
  evBuy, evSell: TPrisExchEval;
  rng: TRNG;
  m, sub: TAmiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True;
  tgt := directTgt;
  repeat
    AmiDrawScene(GFX_SCENE_ENVOYS, w, p);
    if tgt = NAT_NONE then
    begin
      if not AmiPickTargetNation(w, p, 'THE ENVOYS -- Choose Foreign Realm:', tgt) then Break;
    end;
    sel := 0;
    repeat
      AmiDrawScene(GFX_SCENE_ENVOYS, w, p);
      st := 'Rel: ' + FmtSigned(w^.Core.Relations[p^.Id, tgt]);
      if w^.AtWar(p^.Id, tgt) then st := st + ' [WAR]';
      if w^.IsAllied(p^.Id, tgt) then st := st + ' [ALLY]';
      if w^.HasTrade(p^.Id, tgt) then st := st + ' [TRADE]';
      if w^.TruceYears(p^.Id, tgt) > 0 then
        st := st + ' [TRUCE ' + FmtInt(w^.TruceYears(p^.Id, tgt)) + 'y]';
      if w^.IsAllied(p^.Id, tgt) and w^.HasTrade(p^.Id, tgt) then brk := '[6] End a Pact...'
      else if w^.IsAllied(p^.Id, tgt) then brk := '[6] End Alliance'
      else if w^.HasTrade(p^.Id, tgt) then brk := '[6] End Trade Pact'
      else brk := '[6] (No pact to end)';
      if tgt in w^.Core.GiftsSent then gLbl := '[1] Send Gift (done)'
      else gLbl := '[1] Send Gift (45c)';
      UiText(8, 17, 'ENVOYS TO ' + UpperStr(NationName(tgt)) + '   ' + st, 14);
      UiText(8, 28, FitStr(RivalFacts(w, tgt), AMI_COLS), 7);
      AmiMenuInit(m, 2, sel);
      AmiMenuAdd(m, 8,   42, 306, '1', gLbl, 15);
      AmiMenuAdd(m, 8,   56, 306, '2', '[2] Propose Trade Pact', 15);
      AmiMenuAdd(m, 8,   70, 306, '3', '[3] Propose Alliance', 11);
      AmiMenuAdd(m, 8,   84, 306, '4', '[4] Peace Negotiations...', 11);
      AmiMenuAdd(m, 326, 42, 306, '5', '[5] Declare War', 12);
      AmiMenuAdd(m, 326, 56, 306, '6', brk, 15);
      AmiMenuAdd(m, 326, 70, 306, '7', '[7] Covert Operations' + DoneTag(w, taCovert), 11);
      AmiMenuAdd(m, 326, 84, 306, '8', '[8] Prisoner Exchange...', 11);
      if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
      AmiFootBar('[Arrows/Click/1-8] Select   [Enter] Order   [Esc] Back');

      ch := AmiMenuRun(m, '0q');
      sel := m.Sel;
      if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break;
      ActionRNG(w, 41 + tgt, rng);
      if ch = '1' then ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 1, 0, rng, msg), msg)
      else if ch = '2' then ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 2, 0, rng, msg), msg)
      else if ch = '3' then ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 3, 0, rng, msg), msg)
      else if ch = '4' then
      begin
        if not w^.AtWar(p^.Id, tgt) then
          ShowStatusMsg(lastOk, lastMsg, False, 'Not at war with ' + NationShort(tgt) + '.')
        else
        begin
          EvaluatePeace(w, p^.Id, tgt, 0, pev);
          if pev.WhiteScore >= FxI(10) then pA := '[1] Offer White Peace'
          else pA := '[1] Offer (~' + FmtFx0(pev.RequiredIndem) + 'c)';
          if pev.DemandIndem > 0 then pB := '[2] Demand ' + FmtFx0(pev.DemandIndem) + 'c'
          else pB := '[2] Demand (N/A)';
          subCh := AmiPickOfTwo('PEACE TERMS WITH ' + UpperStr(NationShort(tgt)), pA, pB);
          if subCh = '2' then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 8, 0, rng, msg), msg)
          else if subCh = '1' then
          begin
            if pev.RequiredIndem > 0 then
              pPrompt := 'Offer coin (they want ~' + FmtFx0(pev.RequiredIndem) + ', 0=white peace):'
            else
              pPrompt := 'Coin we offer them (0 = white peace):';
            if AmiPromptFx(pPrompt, idem) then
              ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 4, idem, rng, msg), msg);
          end;
        end;
      end
      else if ch = '5' then
      begin
        if w^.IsAllied(p^.Id, tgt) then st := 'Betray our ally ' else st := 'Declare war on ';
        if w^.AtWar(p^.Id, tgt) or (w^.TruceYears(p^.Id, tgt) > 0) or
           AmiConfirm(st + NationShort(tgt) + '?') then
          ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 5, 0, rng, msg), msg);
      end
      else if ch = '6' then
      begin
        subCh := '1';
        if w^.IsAllied(p^.Id, tgt) then
        begin
          subCh := '2';
          if w^.HasTrade(p^.Id, tgt) then
            subCh := AmiPickOfTwo('END WHICH PACT WITH ' + UpperStr(NationShort(tgt)) + '?',
                                  '[1] Trade Pact', '[2] Alliance');
        end;
        if subCh = '2' then
        begin
          if AmiConfirm('End our alliance with ' + NationShort(tgt) + '?') then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 7, 0, rng, msg), msg);
        end
        else if subCh = '1' then
        begin
          if (not w^.HasTrade(p^.Id, tgt)) or
             AmiConfirm('End our trade pact with ' + NationShort(tgt) + '?') then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 6, 0, rng, msg), msg);
        end;
      end
      else if ch = '7' then AmiCovertOps(w, p, tgt, lastOk, lastMsg)
      else if ch = '8' then
      begin
        EvaluatePrisExch(w, p^.Id, tgt, exBuyBack, evBuy);
        EvaluatePrisExch(w, p^.Id, tgt, exSell, evSell);
        AmiPaneClear;
        UiFrameRect(24, 24, UI_W - 25, 114, 14);
        UiFillRect(25, 25, UI_W - 26, 113, 1);
        UiTextCenter(34, 'CAPTIVES  |  Ours held: ' + FmtComma(w^.Core.MilPrisoners[tgt, p^.Id]) + 'm/' +
                     FmtFx1(w^.Core.CivCaptives[tgt, p^.Id]) + 'k   Theirs held: ' +
                     FmtComma(w^.Core.MilPrisoners[p^.Id, tgt]) + 'm/' +
                     FmtFx1(w^.Core.CivCaptives[p^.Id, tgt]) + 'k', 14);
        if evBuy.Possible then pA := '[2] Buy Back (' + FmtFx0(evBuy.PlayerPaysCoin) + 'c)'
        else pA := '[2] Buy Back (none)';
        if evSell.Possible then pB := '[3] Ransom (' + FmtFx0(evSell.RansomCoin) + 'c)'
        else pB := '[3] Ransom (none)';
        AmiMenuInit(sub, 3, 0);
        AmiMenuAddBtn(sub, 36,  66, 174, '1', '[1] Swap Captives', 15);
        AmiMenuAddBtn(sub, 224, 66, 192, '2', pA, 15);
        AmiMenuAddBtn(sub, 430, 66, 174, '3', pB, 15);
        AmiFootBar('[Arrows/Click/1-3] Select   [Esc] Cancel');
        subCh := AmiMenuRun(sub, '');
        if (subCh >= '1') and (subCh <= '3') then
          ShowStatusMsg(lastOk, lastMsg,
                        PrisonerExchangeAction(w, tgt, TExchMode(Ord(subCh) - Ord('1')), msg), msg);
      end;
    until False;
    if directTgt <> NAT_NONE then Break;
    tgt := NAT_NONE;
    lastMsg := '';
  until False;
end;

{ ---- Door 5: The Temple (Religion & Priesthood) ---- }

procedure AmiDoorTemple(w: PWorld; p: PNation);
var
  ch, subCh: Char;
  msg, lastMsg, tLbl, mLbl: string;
  lastOk, impT: Boolean;
  tCost: TFixed;
  i, sel: Integer;
  rng: TRNG;
  m, sub: TAmiMenu;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    AmiDrawScene(AmiCityArtId(p), w, p);
    tCost := TempleProjectCost(p, w, impT);
    if taTempleProj in w^.Core.TurnActions then tLbl := '[3] Great Temple (done)'
    else if impT then tLbl := '[3] Great Temple (' + FmtFx0(tCost) + 'c imp)'
    else tLbl := '[3] Great Temple (' + FmtFx0(tCost) + 'c)';
    if p^.StateFaithShare >= FxPct(98) then mLbl := '[5] Missionaries (unified)'
    else if taMission in w^.Core.TurnActions then mLbl := '[5] Missionaries (done)'
    else mLbl := '[5] Missionaries (40c)';
    UiText(8, 16, 'THE TEMPLE  |  State Faith: ' + RelName(p^.Religion.StateRel) + ' (' +
           FmtFx0(FxMulI(p^.StateFaithShare, 100)) + '%)', 14);
    UiText(8, 26, 'Influence:' + FmtFx0(p^.Religion.Influence) +
           '  Satisfaction:' + FmtFx0(p^.Religion.Satisfaction) +
           '  Network:' + FmtFx0(p^.Religion.Network) +
           '  Great Temples:' + FmtInt(p^.Religion.GreatTemples) +
           '  Policy:' + ReligPolName(p^.Religion.Policy), 15);
    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      UiText(8, 36, 'PETITION AWAITING REPLY: ' + Copy(p^.Religion.Pending.Title, 1, 52), 14)
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      UiText(8, 36, 'SWORN VOW: against ' + NationShort(p^.Religion.Pending.TargetNat) + ' (' +
             Pluralize(p^.Religion.Pending.YearsLeft, 'yr left)', 'yrs left)'), 11)
    else
      UiText(8, 36, FitStr(FormatFaithSummary(p^.Religion), AMI_COLS), 7);

    AmiMenuInit(m, 2, sel);
    AmiMenuAdd(m, 8,   50, 306, '1', '[1] Cycle Policy (' + ReligPolName(p^.Religion.Policy) + ')', 11);
    AmiMenuAdd(m, 8,   64, 306, '2', '[2] Donate to Temples (40c)' + DoneTag(w, taDonate), 11);
    AmiMenuAdd(m, 8,   78, 306, '3', tLbl, 11);
    AmiMenuAdd(m, 8,   92, 306, '7', '[7] Adopt New State Faith...', 15);
    AmiMenuAdd(m, 326, 50, 306, '4', '[4] Hold Sacred Rites (30c)' + DoneTag(w, taRites), 11);
    AmiMenuAdd(m, 326, 64, 306, '5', mLbl, 11);
    AmiMenuAdd(m, 326, 78, 306, '6', '[6] Answer Priesthood Petition', 14);
    if Length(lastMsg) > 0 then AmiToast(lastOk, lastMsg);
    AmiFootBar('[Arrows/Click/1-7] Select   [Enter] Order   [Esc] Council Hall');

    ch := AmiMenuRun(m, '70q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
      ShowStatusMsg(lastOk, lastMsg,
                    SetReligiousPolicy(p, TReligPolicy((Ord(p^.Religion.Policy) + 1) mod 3), msg), msg)
    else if ch = '2' then ShowStatusMsg(lastOk, lastMsg, DonateToTemples(p, w, msg), msg)
    else if ch = '3' then ShowStatusMsg(lastOk, lastMsg, SponsorTempleProject(p, w, msg), msg)
    else if ch = '4' then ShowStatusMsg(lastOk, lastMsg, HoldSacredRites(p, w, msg), msg)
    else if ch = '5' then
    begin
      rng.Seed(w^.Core.RNGSeed xor LongInt(w^.Core.Year) * 997);
      ShowStatusMsg(lastOk, lastMsg, MissionaryEffort(p, w, rng, msg), msg);
    end
    else if ch = '6' then
    begin
      if not (tfHasPending in p^.Religion.Flags) then
        ShowStatusMsg(lastOk, lastMsg, False, 'No pending priesthood petition.')
      else if p^.Religion.Pending.Accepted then
        ShowStatusMsg(lastOk, lastMsg, False, 'Already sworn against ' +
                      NationShort(p^.Religion.Pending.TargetNat) + ' (' +
                      Pluralize(p^.Religion.Pending.YearsLeft, 'yr left).', 'yrs left).'))
      else
      begin
        AmiPageBegin('PRIESTHOOD PETITION', w, p);
        AmiPageLn(p^.Religion.Pending.Title, 14);
        AmiPageLn('', 7);
        AmiPageWrap(p^.Religion.Pending.Desc, 15);
        subCh := AmiAsk('Grant this petition? (Esc to decide later)', False, True);
        if subCh <> KEY_ESC then
          ShowStatusMsg(lastOk, lastMsg, AnswerRelRequest(p, w, subCh = 'y', msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      AmiPaneClear;
      UiText(8, 17, 'ADOPT STATE FAITH (1-7, costs -12 Stability):', 14);
      AmiMenuInit(sub, 2, 0);
      for i := 0 to RELIGION_COUNT - 1 do
        AmiMenuAdd(sub, 8 + (i div 4) * 316, 32 + (i mod 4) * 16, 306, Chr(Ord('1') + i),
                   '[' + FmtInt(i + 1) + '] ' + PadR(RelShort(TReligionId(i)), 20) + ' ' +
                   FmtFx0(FxMulI(p^.Religion.FaithShares[i], 100)) + '%', 15);
      AmiFootBar('[Arrows/Click/1-7] Select   [Enter] Adopt   [Esc] Cancel');
      subCh := AmiMenuRun(sub, '');
      if (subCh >= '1') and (subCh <= '7') then
      begin
        i := Ord(subCh) - Ord('1');
        if (i = p^.Religion.StateRel) or (p^.Religion.FaithShares[i] < FxPct(15)) or
           AmiConfirm('Adopt ' + RelShort(TReligionId(i)) + ' (-12 Stability)?') then
          ShowStatusMsg(lastOk, lastMsg, AdoptStateReligion(p, w, TReligionId(i), msg), msg);
      end;
    end;
  until False;
end;

{ ---- Full-Screen Interactive Spring Briefing (80-col x 256px HiRes!) ---- }

const
  ACT_WORKS   = 1;
  ACT_STEWARD = 2;
  ACT_CAPTIVE = 3;
  ACT_MARSHAL = 4;
  ACT_TEMPLE  = 5;
  ACT_HALL    = 6;
  ACT_MAP     = 7;

function AmiShowBriefing(w: PWorld; p: PNation): Char;
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  blk: TNavalBlockadeInfo;
  m: TAmiMenu;
  acts: array[0..MAX_AMI_ITEMS - 1] of Byte;
  cnt, y, sel, picked: Integer;
  ch: Char;

  procedure AddAlert(act: Byte; const txt: string; col: Byte);
  begin
    if cnt >= 10 then Exit;
    acts[cnt] := act;
    AmiMenuAdd(m, 12, y, 616, Chr(Ord('1') + cnt),
               '[' + FmtInt(cnt + 1) + '] ' + Copy(txt, 1, 70), col);
    Inc(cnt);
    Inc(y, 15);
  end;

begin
  AmiShowBriefing := 'h';
  sel := 0;
  repeat
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
    EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
    GetNavalBlockadeInfo(p, w, blk);

    gAmiLastArt := AMI_ART_NONE;
    AmigaSetLayout(LAYOUT_PAGE);
    UiClear(0);
    AmiTopBar(w, p);
    UiText(12, 20, 'YEAR ' + FmtInt(w^.Core.Year) + ' SPRING BRIEFING  --  ' + p^.DeputyTitled, 14);
    UiHLine(12, UI_W - 13, 31, 6);

    AmiMenuInit(m, 1, sel);
    cnt := 0;
    y := 40;

    if p^.StandingTroops = 0 then
      AddAlert(ACT_MARSHAL, 'We have no soldiers at all! Recruit immediately -> Marshal', 12)
    else if HomeTroops(w, p^.Id) < 1500 then
      AddAlert(ACT_MARSHAL, 'Only ' + FmtComma(HomeTroops(w, p^.Id)) +
               ' soldiers guard our homeland -> Marshal', 14);

    if bd.Surplus < 0 then
      AddAlert(ACT_WORKS, 'Maintenance crisis (' + FmtFx1(bd.Production) + ' vs ' +
               FmtFx1(bd.Maintenance) + ') -> Public Works', 12)
    else if bd.Surplus < FxMulFrac(bd.Maintenance, 6, 100) then
      AddAlert(ACT_WORKS, 'Civic surplus is thin (' + FmtSignedFx1(bd.Surplus) +
               ') -> Public Works', 14);

    if p^.GrainStores < FxI(30) then
      AddAlert(ACT_STEWARD, 'Granaries critically low (' + FmtFx0(p^.GrainStores) + 'k, ' +
               FmtSignedFx1(gb.Net) + '/yr) -> Steward', 12)
    else if gb.Net < -FxI(8) then
      AddAlert(ACT_STEWARD, 'Granaries falling (' + FmtFx0(p^.GrainStores) + 'k, ' +
               FmtSignedFx1(gb.Net) + '/yr) -> Steward', 14)
    else if (p^.GrainStores >= FxMulFrac(p^.GranaryCapacity, 88, 100)) and
            (gb.Net >= FxI(15)) then
      AddAlert(ACT_STEWARD, 'Granaries nearly full (' + FmtFx0(p^.GrainStores) +
               'k) -> Sell surplus grain', 11);

    if p^.Treasury < FxI(40) then
      AddAlert(ACT_STEWARD, 'Treasury running low (' + FmtFx0(p^.Treasury) +
               ' ' + NationCurrency(p^.Id) + ') -> Steward', 14);

    if p^.Stability < FxI(48) then
      AddAlert(ACT_STEWARD, 'Stability fragile (' + FmtFx0(p^.Stability) +
               '/100) -> Hold Festival', 12);

    if p^.SlaveUnrest >= FxI(55) then
      AddAlert(ACT_CAPTIVE, 'Servile unrest rising (' + FmtFx0(p^.SlaveUnrest) +
               '/100) -> War Captives', 14);

    if w^.AnyWar(p^.Id) then
      AddAlert(ACT_MARSHAL, 'The realm is AT WAR! Review forces -> Marshal', 12);

    if blk.Severity >= FxPct(15) then
      AddAlert(ACT_MARSHAL, 'Blockaded by ' + NationShort(blk.Blockader) +
               ' (' + FmtFx0(FxMulI(blk.Severity, 100)) + '%) -> Sortie', 12);

    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      AddAlert(ACT_TEMPLE, 'Petition: ' + Copy(p^.Religion.Pending.Title, 1, 40) +
               ' -> Temple', 14);

    if (p^.General.Off.Loyalty < FxI(40)) or (p^.Deputy.Off.Loyalty < FxI(40)) then
      AddAlert(ACT_MARSHAL, 'Officer loyalty low (Gen ' + FmtFx0(p^.General.Off.Loyalty) +
               ' / Dep ' + FmtFx0(p^.Deputy.Off.Loyalty) + ') -> Marshal', 12);

    if cnt = 0 then
    begin
      UiText(12, 46, '* The realm stands in fair order; granaries, treasury,', 10);
      UiText(12, 58, '  public works, and borders are steady this spring.', 10);
      y := 86;
    end
    else Inc(y, 12);

    if y > 196 then y := 196;
    acts[cnt] := ACT_HALL;
    AmiMenuAddBtn(m, 12,  y, 296, 'h', '[H] Enter the Council Hall', 10);
    Inc(cnt);
    acts[cnt] := ACT_MAP;
    AmiMenuAddBtn(m, 332, y, 296, 'm', '[M] View Live Map of Kalyria', 11);
    Inc(cnt);

    AmiFootBar('[Arrows/Click] Select Alert   [Enter] Go   [H/Esc] Council Hall');
    ch := AmiMenuRun(m, '0');
    sel := m.Sel;

    if (ch = KEY_ESC) or (ch = 'h') or (ch = '0') then
    begin AmiShowBriefing := 'h'; Exit; end
    else if ch = 'm' then
    begin AmiShowBriefing := 'm'; Exit; end
    else if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
    begin
      picked := Ord(ch) - Ord('1');
      case acts[picked] of
        ACT_WORKS:   AmiDoorWorks(w, p);
        ACT_STEWARD: AmiDoorSteward(w, p);
        ACT_CAPTIVE: AmiDoorCaptives(w, p);
        ACT_MARSHAL: AmiDoorMarshal(w, p);
        ACT_TEMPLE:  AmiDoorTemple(w, p);
        ACT_HALL:    begin AmiShowBriefing := 'h'; Exit; end;
        ACT_MAP:     begin AmiShowBriefing := 'm'; Exit; end;
      end;
      sel := 0;
    end;
  until False;
end;

procedure AmiShowLedger(w: PWorld; p: PNation);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  i: TNationIdx;
  n: PNation;
  tribS: string;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  AmiPageBegin('REALM & ECONOMIC LEDGER  --  Year ' + FmtInt(w^.Core.Year), w, p);
  AmiPageLn('CIVIC OUTPUT vs MAINTENANCE:', 14);
  AmiPageLn('  Output: ' + FmtFx1(bd.Production) + '  (Agrarian ' + FmtFx1(bd.OutAgrarian) +
            ' | Craft ' + FmtFx1(bd.OutCraft) + ' | Works ' + FmtFx1(bd.OutCapital) +
            ' | Trade ' + FmtFx1(bd.OutTrade) + ')', 15);
  AmiPageLn('  Maint:  ' + FmtFx1(bd.Maintenance) + '  (Works ' + FmtFx1(bd.MaintBase) +
            ' | Complexity ' + FmtFx1(bd.MaintComplexity) + ' | Military ' + FmtFx1(bd.MaintMilitary) + ')', 15);
  AmiPageLn('  Net:    ' + FmtSignedFx1(bd.Surplus) + '  |  Resource Depletion: +' + FmtFx1(bd.DepletionPct) + '%', 11);
  AmiPageLn('', 7);
  AmiPageLn('GRAIN & ECOLOGY:', 14);
  AmiPageLn('  Harvest ' + FmtFx1(gb.Harvest) + 'k + Sea/Trade ' + FmtSignedFx1(gb.TradeInflow) +
            'k - Need ' + FmtFx1(gb.TotalNeed) + 'k = ' + FmtSignedFx1(gb.Net) + 'k/year', 15);
  AmiPageLn('  Soil:' + FmtFx0(p^.Greer.SoilFertility) + '   Forests:' + FmtFx0(p^.Greer.Forests) +
            '   Mines:' + FmtFx0(p^.Greer.MineReserves) + '   Servile Unrest:' + FmtFx0(p^.SlaveUnrest) +
            '   Prestige:' + FmtFx0(p^.Prestige), 7);
  tribS := '';
  if w^.Core.Tributes[p^.Id].Overlord <> NAT_NONE then
    tribS := 'Paying ' + FmtFx0(w^.Core.Tributes[p^.Id].Amount) + 'c/yr -> ' +
             NationShort(w^.Core.Tributes[p^.Id].Overlord);
  for i := 0 to NATION_COUNT - 1 do
    if w^.Core.Tributes[i].Overlord = p^.Id then
    begin
      if Length(tribS) > 0 then tribS := tribS + '  |  ';
      tribS := tribS + '+' + FmtFx0(w^.Core.Tributes[i].Amount) + 'c/yr from ' + NationShort(i);
    end;
  if Length(tribS) > 0 then AmiPageLn('TRIBUTE: ' + Copy(tribS, 1, 68), 14);
  AmiPageLn('', 7);
  AmiPageLn('WORLD COMPARISON:', 14);
  AmiPageLn('  Realm              Prov    Pop     Coin     Army   Fleet    Cap    Rel', 11);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      AmiPageLn('  ' + PadR(NationShort(n^.Id), 18) + ' ' + PadL(FmtInt(n^.Provinces), 4) +
                '  ' + PadL(FmtPopK(n^.TotalPop), 6) + '  ' + PadL(FmtFx0(n^.Treasury), 7) +
                '  ' + PadL(FmtComma(n^.StandingTroops), 7) + '  ' + PadL(FmtInt(n^.Fleet), 6) +
                '  ' + PadL(FmtFx0(n^.Greer.Capital), 5) + '  ' +
                PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 5), 15)
    else
      AmiPageLn('  ' + PadR(NationShort(n^.Id), 18) + '  [CONQUERED]', 8);
  end;
  AmiPageEnd('[Any key / Click] Return');
end;

procedure AmiShowChronicle(w: PWorld; p: PNation);
var
  nd: PNoteNode;
  buf: array[0..47] of PNoteNode;
  skip, idx, cnt, i: Integer;
begin
  AmiPageBegin('CHRONICLE OF KALYRIA (newest first, ' + FmtInt(w^.Chronicle.Count) + ' entries)', w, p);
  skip := MaxI(0, Integer(w^.Chronicle.Count) - 48);
  nd := w^.Chronicle.Head;
  idx := 0; cnt := 0;
  while nd <> nil do
  begin
    if (idx >= skip) and (cnt < 48) then begin buf[cnt] := nd; Inc(cnt); end;
    nd := nd^.Next;
    Inc(idx);
  end;
  for i := cnt - 1 downto 0 do
    AmiPageWrap('* ' + buf[i]^.Text, 15);
  AmiPageEnd('[Any key / Click] Return');
end;

procedure AmiShowArtGallery(w: PWorld; p: PNation);
const
  GALLERY_CNT = 13;
var
  idx: Integer;
  ch: Char;
  artId: Word;
  ttl: string;
begin
  idx := 0;
  gAmiLastArt := AMI_ART_NONE;
  repeat
    case idx of
      0: begin artId := AmiCityArtId(p); ttl := UpperStr(NationCapital(p^.Id)) + ' Panorama'; end;
      1: begin artId := GFX_SCENE_MUSTER;   ttl := 'The Royal Army Muster'; end;
      2: begin artId := GFX_SCENE_MARCH;    ttl := 'Host on the March'; end;
      3: begin artId := GFX_SCENE_ENVOYS;   ttl := 'Foreign Envoys in Council'; end;
      4: begin artId := GFX_SCENE_SCHOLAR;  ttl := 'Scholars at Study'; end;
      5: begin artId := GFX_SCENE_CAMP;     ttl := 'The Field Command Camp'; end;
      6: begin artId := GFX_BATTLE_BASE;    ttl := 'Battle on the Open Plain'; end;
      7: begin artId := GFX_BATTLE_BASE+1;  ttl := 'Skirmish in the Hills'; end;
      8: begin artId := GFX_BATTLE_BASE+2;  ttl := 'Defense of the Mountain Pass'; end;
      9: begin artId := GFX_BATTLE_BASE+3;  ttl := 'Battle at the River Ford'; end;
     10: begin artId := GFX_BATTLE_BASE+4;  ttl := 'Amphibious Coastal Landing'; end;
     11: begin artId := GFX_BATTLE_BASE+5;  ttl := 'Siege of the Walled City'; end;
    else begin artId := GFX_TITLE;          ttl := 'Kalyria: Title Banner'; end;
    end;
    AmiDrawScene(artId, w, p);
    UiTextCenter(36, UpperStr(ttl), 14);
    UiTextCenter(56, '64-Color Extra Half-Brite Fresco  (' + FmtInt(idx + 1) + ' of ' + FmtInt(GALLERY_CNT) + ')', 11);
    AmiFootBar('[Left/Right] Browse Frescoes   [Esc/Click] Back');
    ch := AmigaWaitEvent;
    if (ch = KEY_LEFT) then idx := (idx + GALLERY_CNT - 1) mod GALLERY_CNT
    else if (ch = KEY_RIGHT) or (ch = ' ') or (ch = KEY_ENTER) then idx := (idx + 1) mod GALLERY_CNT
    else if (ch = KEY_ESC) or (ch = 'q') or (ch = '0') or (ch = KEY_CLICK) then Break;
  until False;
end;

end.
