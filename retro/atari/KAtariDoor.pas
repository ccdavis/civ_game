{$I KDefs.inc}
unit KAtariDoor;

{ Atari ST / STE 80-column Med-Res + 32-Color Split-Band screens for all 5 Council Doors
  (Steward, Scholars, Marshal, Envoys, Temple) plus Full-Page 19-row Interactive
  Briefing, Ledger, Chronicle, and 32-Color Fresco Art Gallery. }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KAtariGfx, KSound, KAtariUi;

procedure StDoorSteward(w: PWorld; p: PNation);
procedure StDoorWorks(w: PWorld; p: PNation);
procedure StDoorCaptives(w: PWorld; p: PNation);
procedure StDoorScholars(w: PWorld; p: PNation);
procedure StDoorMarshal(w: PWorld; p: PNation);
procedure StDoorEnvoys(w: PWorld; p: PNation; directTgt: TNationId);
procedure StDoorTemple(w: PWorld; p: PNation);

function StShowBriefing(w: PWorld; p: PNation): Char;
procedure StShowLedger(w: PWorld; p: PNation);
procedure StShowChronicle(w: PWorld; p: PNation);
procedure StShowArtGallery(w: PWorld; p: PNation);

implementation

procedure ShowStatusMsg(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);
begin
  StReport(lastOk, lastMsg, ok, msg);
end;

function DoneTag(w: PWorld; act: TTurnAction): string;
begin
  if (w <> nil) and (act in w^.Core.TurnActions) then DoneTag := ' (done)'
  else DoneTag := '';
end;

{ ---- Door 1: The Steward (Domestic Policy, Public Works, Captives) ---- }

procedure StDoorWorks(w: PWorld; p: PNation);
var
  ch: Char;
  q: TWorkQuote;
  bd: TGreerBreakdown;
  pts, coin, timb, aqCov: TFixed;
  msg, lastMsg, eff: string;
  lastOk: Boolean;
  k: TWorkKind;
  m, sub: TStMenu;
  sel: Integer;
  aqCol: Byte;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    StDrawScene(StCityArtId(p), w, p);
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
    QuoteRepairs(p, w, pts, coin, timb);
    aqCov := AqueductCoverage(p);
    if aqCov < FxPct(70) then aqCol := COL_GOLD else aqCol := COL_AQUA;
    UiText(8, 11, 'PUBLIC WORKS  |  Out:' + FmtFx1(bd.Production) +
           '  Maint:' + FmtFx1(bd.Maintenance) + '  Surplus:' + FmtSignedFx1(bd.Surplus), COL_GOLD);
    UiText(8, 20, 'Roads:' + FmtFx0(p^.Greer.Works[wkRoads]) +
           '  Canals:' + FmtFx0(p^.Greer.Works[wkCanals]) +
           '  Aqueducts:' + FmtFx0(p^.Greer.Works[wkAqueducts]) +
           ' (' + FmtFx0(FxMulI(aqCov, 100)) + '%)  Harbors:' +
           FmtFx0(p^.Greer.Works[wkHarbors]), aqCol);
    StMenuInit(m, 1, sel);
    StMenuAdd(m, 8, 30, 624, '1', '[1] Capital Stance: ' + CapStanceName(p^.Policy.CapitalStance), COL_AQUA);
    StMenuAdd(m, 8, 39, 624, '2', '[2] Works Focus:    ' + WorksFocusName(p^.Policy.WorksFocus), COL_AQUA);
    StMenuAdd(m, 8, 48, 624, '3', '[3] Commission Major Public Work' + DoneTag(w, taWorkComm), COL_IVORY);
    StMenuAdd(m, 8, 57, 624, '4', '[4] Fund Repairs (' + FmtFx0(coin) + 'c -> -' + FmtFx1(pts) +
              ' maint)' + DoneTag(w, taRepairs), COL_IVORY);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows/1-4] Select   [Enter] Order   [Esc] Back to Steward');

    ch := StMenuRun(m, '0q');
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
      StPaneClear;
      UiText(8, 12, 'COMMISSION MAJOR PUBLIC WORK (1 per year):', COL_GOLD);
      StMenuInit(sub, 1, 0);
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
          eff := eff + ' (imported)';
        StMenuAdd(sub, 8, 24 + Ord(k) * 12, 624, Chr(Ord('1') + Ord(k)),
                  '[' + FmtInt(Ord(k) + 1) + '] ' + PadR(WorkKindName(k), 11) + ' ' +
                  PadL(FmtFx0(q.CoinCost) + 'c', 5) + '  --  ' + eff, COL_IVORY);
      end;
      StFootBar('[Arrows/1-4] Select   [Enter] Commission   [Esc] Cancel');
      ch := StMenuRun(sub, '');
      if (ch >= '1') and (ch <= '4') then
        ShowStatusMsg(lastOk, lastMsg, CommissionPublicWork(p, w, TWorkKind(Ord(ch) - Ord('1')), msg), msg);
    end
    else if ch = '4' then
      ShowStatusMsg(lastOk, lastMsg, PayForRepairs(p, w, msg), msg);
  until False;
end;

procedure StDoorCaptives(w: PWorld; p: PNation);
var
  ch: Char;
  hMil, eMil: TTroops;
  hCiv, eCiv, fTot, fEl, fRest, freedK, leftK: TFixed;
  lastMsg: string;
  lastOk: Boolean;
  m: TStMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    HeldPrisonerCounts(p, hMil, hCiv);
    EligiblePrisonerCounts(p, eMil, eCiv);
    ForeignSlaveCounts(p, fTot, fEl, fRest);
    StDrawScene(StCityArtId(p), w, p);
    UiText(8, 11, 'WAR CAPTIVES & SLAVERY  |  Policy: ' + CaptivePolName(p^.Policy.CaptivePolicy), COL_GOLD);
    UiText(8, 20, 'Prisoners:' + FmtComma(hMil) + 'm/' + FmtFx1(hCiv) + 'k  (Elig:' +
           FmtComma(eMil) + 'm/' + FmtFx1(eCiv) + 'k)  Slaves:' + FmtFx1(fTot) + 'k (Elig:' +
           FmtFx1(fEl) + 'k)', COL_AQUA);
    StMenuInit(m, 2, sel);
    StMenuAddBtn(m, 8,   34, 304, '1', '[1] Cycle Captive Policy', COL_AQUA);
    StMenuAddBtn(m, 8,   50, 304, '2', '[2] Enslave Held Prisoners', COL_IVORY);
    StMenuAddBtn(m, 326, 34, 304, '3', '[3] Free Eligible Prisoners', COL_IVORY);
    StMenuAddBtn(m, 326, 50, 304, '4', '[4] Manumit Eligible Slaves', COL_IVORY);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows/1-4] Select   [Enter] Action   [Esc] Back to Steward');

    ch := StMenuRun(m, '0q');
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

procedure StDoorSteward(w: PWorld; p: PNation);
var
  ch: Char;
  msg, lastMsg, gLbl: string;
  lastOk, impT: Boolean;
  amt, gCost, sAmt, sProc, sAvg, sEnd: TFixed;
  gb: TGrainBalance;
  m, sub: TStMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    StDrawScene(StCityArtId(p), w, p);
    EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
    gCost := GranaryBuildCost(p, w, impT);
    if taGranary in w^.Core.TurnActions then gLbl := '[7] Build Granary (done)'
    else if impT then gLbl := '[7] Build Granary (' + FmtFx0(gCost) + 'c imp)'
    else gLbl := '[7] Build Granary (' + FmtFx0(gCost) + 'c)';
    UiText(8, 11, 'THE STEWARD  |  Granaries: ' + FmtFx0(p^.GrainStores) + '/' +
           FmtFx0(p^.GranaryCapacity) + 'k (net ' + FmtSignedFx1(gb.Net) + '/yr)  Stores:' +
           FmtInt(p^.Granaries) + '/12', COL_GOLD);
    StMenuInit(m, 2, sel);
    StMenuAdd(m, 8,   20, 306, '1', '[1] Tax Level:   ' + TaxName(p^.Policy.TaxLevel), COL_IVORY);
    StMenuAdd(m, 8,   29, 306, '2', '[2] Land Policy: ' + LandPolName(p^.Policy.LandPolicy), COL_IVORY);
    StMenuAdd(m, 8,   38, 306, '3', '[3] Public Works & Repairs...', COL_AQUA);
    StMenuAdd(m, 8,   47, 306, '4', '[4] Slavery:     ' + SlaveryName(p^.Policy.SlaveryPolicy), COL_IVORY);
    StMenuAdd(m, 8,   56, 306, '5', '[5] Coinage:     ' + CoinPolName(p^.Policy.CoinPolicy), COL_IVORY);
    StMenuAdd(m, 326, 20, 306, '6', '[6] Grain Market (' + FmtFx2(GrainPrice(p, w)) + 'c/k)', COL_IVORY);
    StMenuAdd(m, 326, 29, 306, '7', gLbl, COL_IVORY);
    StMenuAdd(m, 326, 38, 306, '8', '[8] Invest Agri (50c)' + DoneTag(w, taAgriInvest), COL_AQUA);
    StMenuAdd(m, 326, 47, 306, '9', '[9] Hold Festival (35c)' + DoneTag(w, taFestival), COL_IVORY);
    StMenuAdd(m, 326, 56, 306, 'c', '[C] War Captives & Slavery...', COL_IVORY);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows/1-9/C] Select   [Enter] Order   [Esc] Council Hall');

    ch := StMenuRun(m, '0q');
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
    else if ch = '3' then StDoorWorks(w, p)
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
      StPaneClear;
      UiFrameRect(36, 14, UI_W - 37, 72, COL_GOLD);
      UiTextCenter(19, 'GRAIN MARKET  |  Buy: ' + FmtFx2(GrainPrice(p, w)) +
                   'c/k   Sell: ' + FmtFx2(sAvg) + 'c/k', COL_GOLD);
      UiTextCenter(30, 'Granaries: ' + FmtFx0(p^.GrainStores) + '/' +
                   FmtFx0(p^.GranaryCapacity) + 'k  (annual net ' + FmtSignedFx1(gb.Net) + 'k)', COL_AQUA);
      StMenuInit(sub, 2, 0);
      StMenuAddBtn(sub, 128, 48, 168, '1', '[1] Buy Grain', COL_AQUA);
      StMenuAddBtn(sub, 344, 48, 168, '2', '[2] Sell Grain', COL_IVORY);
      StFootBar('[Arrows/1-2] Select   [Esc] Cancel');
      ch := StMenuRun(sub, '');
      if ch = '1' then
      begin
        if StPromptFx('Buy how many thousand grain (e.g. 20)?', amt) then
          ShowStatusMsg(lastOk, lastMsg, BuyGrain(p, w, amt, msg), msg);
      end
      else if ch = '2' then
      begin
        if StPromptFx('Sell how many thousand grain (e.g. 20)?', amt) then
          ShowStatusMsg(lastOk, lastMsg, SellGrain(p, w, amt, msg), msg);
      end;
    end
    else if ch = '7' then ShowStatusMsg(lastOk, lastMsg, BuildGranaries(p, w, msg), msg)
    else if ch = '8' then ShowStatusMsg(lastOk, lastMsg, InvestInAgri(p, w, msg), msg)
    else if ch = '9' then ShowStatusMsg(lastOk, lastMsg, HoldFestival(p, w, msg), msg)
    else if ch = 'c' then StDoorCaptives(w, p);
  until False;
end;

{ ---- Door 2: The Scholars (Technology & Patronage) ---- }

procedure StDoorScholars(w: PWorld; p: PNation);
var
  ch: Char;
  lastMsg: string;
  lastOk: Boolean;
  m: TStMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    StDrawScene(GFX_SCENE_SCHOLAR, w, p);
    UiText(8, 11, 'THE SCHOLARS  --  Invention, Learning & Royal Patronage', COL_GOLD);
    UiText(8, 21, 'Agronomy Lv.' + FmtInt(p^.Tech.Agronomy) + ' (' +
           FmtFx0(p^.Tech.AgronomyProg) + '%)   Mechanics Lv.' +
           FmtInt(p^.Tech.Mechanics) + ' (' + FmtFx0(p^.Tech.MechanicsProg) + '%)', COL_IVORY);
    UiText(8, 30, 'Civic    Lv.' + FmtInt(p^.Tech.Civic) + ' (' +
           FmtFx0(p^.Tech.CivicProg) + '%)   Philosophy Lv.' +
           FmtInt(p^.Tech.Philosophy) + ' (' + FmtFx0(p^.Tech.PhilosophyProg) + '%)', COL_IVORY);
    StMenuInit(m, 1, sel);
    StMenuAddBtn(m, 8, 41, 624, '1', '[1] Research Focus: ' + TechFocusName(p^.Tech.Focus), COL_AQUA);
    StMenuAddBtn(m, 8, 54, 624, '2', '[2] Patronage:      ' + PatronName(p^.Policy.TechPatronage) +
                 ' (' + FmtFx0(PatronageCost(p)) + ' coin/year)', COL_AQUA);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows/1-2] Cycle   [Esc] Council Hall');

    ch := StMenuRun(m, '0q');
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

procedure StDoorMounted(w: PWorld; p: PNation);
var
  ch: Char;
  v: LongInt;
  coin, gr: TFixed;
  msg, lastMsg: string;
  lastOk: Boolean;
  m: TStMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    QuoteFastCavCost(p, w, 500, coin, gr);
    StDrawScene(GFX_SCENE_MARCH, w, p);
    UiText(8, 11, 'MOUNTED ARMS  --  Fast Cavalry & War Chariots', COL_GOLD);
    if MaxChariots(p) > 0 then
      UiText(8, 21, 'Cavalry:' + FmtComma(p^.FastCavalry) + '/' + FmtComma(MaxFastCavalry(p, w)) +
             ' (500=' + FmtFx0(coin) + 'c)   Chariots:' + FmtInt(p^.Chariots) + '/' +
             FmtInt(MaxChariots(p)) + ' (16c ea)', COL_AQUA)
    else
      UiText(8, 21, 'Cavalry:' + FmtComma(p^.FastCavalry) + '/' + FmtComma(MaxFastCavalry(p, w)) +
             ' (500=' + FmtFx0(coin) + 'c)   Chariots: Need Mechanics Lv.1', COL_AQUA);
    StMenuInit(m, 2, sel);
    StMenuAddBtn(m, 8,   34, 304, '1', '[1] Recruit Fast Cavalry', COL_IVORY);
    StMenuAddBtn(m, 8,   50, 304, '2', '[2] Disband Fast Cavalry', COL_IVORY);
    StMenuAddBtn(m, 326, 34, 304, '3', '[3] Build War Chariots', COL_IVORY);
    StMenuAddBtn(m, 326, 50, 304, '4', '[4] Retire War Chariots', COL_IVORY);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows/1-4] Select   [Enter] Order   [Esc] Back to Marshal');
    ch := StMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if StPromptNum('Recruit how many horsemen?', v) then
        ShowStatusMsg(lastOk, lastMsg, RecruitFastCav(p, w, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if StPromptNum('Disband how many horsemen?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandFastCav(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if StPromptNum('Build how many war-chariots?', v) then
        ShowStatusMsg(lastOk, lastMsg, BuildChariots(p, w, ToInt(v), msg), msg);
    end
    else if ch = '4' then
    begin
      if StPromptNum('Retire how many war-chariots?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandChariots(p, w, ToInt(v), msg), msg);
    end;
  until False;
end;

function StPickTargetNation(w: PWorld; p: PNation; const title: string;
                            var tgt: TNationId): Boolean;
var
  tgts: array[TNationIdx] of TNationId;
  cnt, i: Integer;
  st: string;
  ch: Char;
  m: TStMenu;
begin
  StPickTargetNation := False;
  tgt := NAT_NONE;
  cnt := 0;
  StPaneClear;
  UiText(8, 11, title, COL_GOLD);
  StMenuInit(m, 2, 0);
  for i := 0 to NATION_COUNT - 1 do
    if (i <> p^.Id) and w^.Nations[i]^.IsAlive then
    begin
      tgts[cnt] := TNationId(i);
      st := '';
      if w^.AtWar(p^.Id, TNationId(i)) then st := ' [WAR]'
      else if w^.IsAllied(p^.Id, TNationId(i)) then st := ' [ALY]'
      else if w^.HasTrade(p^.Id, TNationId(i)) then st := ' [TRD]';
      if w^.TruceYears(p^.Id, TNationId(i)) > 0 then st := st + ' [TRC]';
      StMenuAdd(m, 8 + (cnt div 3) * 316, 24 + (cnt mod 3) * 14, 308, Chr(Ord('1') + cnt),
                '[' + FmtInt(cnt + 1) + '] ' + PadR(NationShort(TNationId(i)), 12) +
                ' R:' + PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 4) +
                ' A:' + PadL(FmtComma(w^.Nations[i]^.StandingTroops), 6) + st, COL_IVORY);
      Inc(cnt);
    end;
  StFootBar('[Arrows/1-' + FmtInt(cnt) + '] Select Realm   [Enter] Pick   [Esc] Cancel');
  ch := StMenuRun(m, '0q');
  if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
  begin
    tgt := tgts[Ord(ch) - Ord('1')];
    StPickTargetNation := True;
  end;
end;

procedure StLaunchCampaign(w: PWorld; p: PNation; var lastOk: Boolean; var lastMsg: string);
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
  m: TStMenu;
begin
  availT := HomeTroops(w, p^.Id);
  if availT < 300 then
  begin
    ShowStatusMsg(lastOk, lastMsg, False, 'Need at least 300 home troops to launch a campaign.');
    Exit;
  end;
  StDrawScene(GFX_SCENE_MARCH, w, p);
  if not StPickTargetNation(w, p, 'LAUNCH CAMPAIGN -- Select Target Realm:', tgt) then Exit;
  if (not w^.AtWar(p^.Id, tgt)) and (w^.TruceYears(p^.Id, tgt) > 0) then
  begin ShowStatusMsg(lastOk, lastMsg, False, TruceMsg(w, tgt)); Exit; end;

  StPaneClear;
  UiText(8, 11, 'CAMPAIGN OBJECTIVE vs ' + UpperStr(NationName(tgt)) + ':', COL_GOLD);
  StMenuInit(m, 2, 0);
  StMenuAddBtn(m, 8,   24, 304, '1', '[1] Raid Frontier (plunder)', COL_IVORY);
  StMenuAddBtn(m, 8,   40, 304, '2', '[2] Conquer Border Province', COL_IVORY);
  StMenuAddBtn(m, 8,   56, 304, '3', '[3] Besiege Enemy Capital', COL_IVORY);
  StMenuAddBtn(m, 326, 24, 304, '4', '[4] Subjugate Realm (tribute)', COL_IVORY);
  StMenuAddBtn(m, 326, 40, 304, '5', '[5] Raid by Sea (coastal)', COL_AQUA);
  StFootBar('[Arrows/1-5] Select Objective   [Enter] Pick   [Esc] Cancel');
  ch := StMenuRun(m, '');
  if (ch < '1') or (ch > '5') then Exit;
  obj := TObjective(Ord(ch) - Ord('1'));
  if (obj = objNavalRaid) and ((not p^.IsCoastal) or (not w^.Nations[tgt]^.IsCoastal)) then
  begin ShowStatusMsg(lastOk, lastMsg, False, 'Coastal raids require coastal realms.'); Exit; end;

  pass := PickTransit(w, tgt, obj, transit, why);
  CampaignRoute(w, p^.Id, tgt, obj, transit, route, isFr);
  availF := HomeFleet(w, p^.Id);

  StPaneClear;
  rtS := 'Route: ' + MarchWords(route);
  if transit <> NAT_NONE then
  begin
    if pass then rtS := rtS + ' via ' + NationShort(transit) + ' (Granted)'
    else rtS := rtS + ' via ' + NationShort(transit) + ' (DENIED)';
  end;
  UiText(8, 11, Copy(rtS, 1, ST_COLS), COL_GOLD);
  if not StPromptNum('Troops to commit (300-' + FmtComma(availT) + ', ships ' + FmtInt(availF) + '):', troops) then Exit;

  fleet := 0;
  if GoesBySea(route, obj) then
  begin
    if not StPromptNum('Warships (need ' + FmtInt(ShipsNeeded(troops)) + ', have ' +
                       FmtInt(availF) + '):', fv) then Exit;
    if fv < 0 then Exit;
    fleet := TFleetCount(ToInt(fv));
  end;
  ch := StAsk('Lead this host personally as Ruler?', False, True);
  if ch = KEY_ESC then Exit;
  rulerGoes := ch = 'y';

  CampaignCounsel(w, tgt, obj, transit, troops, fleet, rulerGoes, cns);
  StPaneClear;
  UiText(8, 11, 'MARSHAL COUNSEL [' + cns.Verdict + ']:', COL_GOLD);
  UiWrapText(8, 20, ST_COLS, 2, cns.Text, COL_IVORY, used);
  if pass then
  begin
    if not StConfirm('Launch this campaign?') then Exit;
  end
  else if StAsk('Force passage? WAR with ' + NationShort(transit) + '!', True, True) <> 'y' then
    Exit;
  forcePass := not pass;
  ShowStatusMsg(lastOk, lastMsg,
                LaunchPlayerCampaign(w, tgt, obj, troops, fleet, rulerGoes, transit, forcePass, msg),
                msg);
end;

procedure StDoorMarshal(w: PWorld; p: PNation);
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
  m, sub: TStMenu;
  c: PCampaign;
  cCol: Byte;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    availT := HomeTroops(w, p^.Id);
    GetNavalBlockadeInfo(p, w, blk);
    StDrawScene(GFX_SCENE_MUSTER, w, p);
    if p^.ServiceTerm = stShortTerm then nm := '4-yr' else nm := '25-yr';
    UiText(8, 11, 'MARSHAL -- ' + DocShort(p^.Doctrine) + ' (' + nm + ') | Home:' +
           FmtComma(availT) + ' Trn:' + FmtFx0(p^.ArmyTraining) + ' Flt:' +
           FmtInt(p^.Fleet) + ' Frt:' + FmtFx0(p^.Fortifications), COL_GOLD);
    if blk.Severity >= FxPct(15) then
      UiText(8, 20, FitStr('BLOCKADE: ' + NationShort(blk.Blockader) + ' ' +
             FmtFx0(FxMulI(blk.Severity, 100)) + '% (need ' + FmtInt(blk.ShipsNeeded) +
             ' ships, ' + blk.SortieOdds + ')', ST_COLS), COL_GOLD)
    else if p^.ReformTarget <> DOC_NONE then
      UiText(8, 20, 'REFORMING -> ' + DocShort(p^.ReformTarget) + ' (' +
             Pluralize(p^.ReformYearsLeft, 'yr left)', 'yrs left)'), COL_GOLD)
    else if (p^.General.Off.Loyalty < FxI(45)) or (p^.Deputy.Off.Loyalty < FxI(45)) then
      UiText(8, 20, '! LOW LOYALTY: Gen ' + FmtFx0(p^.General.Off.Loyalty) +
             ' | Dep ' + FmtFx0(p^.Deputy.Off.Loyalty) + ' -> [7] Officers', COL_GOLD)
    else
      UiText(8, 20, 'General: ' + p^.General.Off.Name + ' (Skill ' +
             FmtInt(p^.General.Off.Competence) + ', Loyalty ' +
             FmtFx0(p^.General.Off.Loyalty) + ')', COL_AQUA);

    StMenuInit(m, 3, sel);
    StMenuAdd(m, 8,   30, 198, '1', '[1] Recruit Troops', COL_IVORY);
    StMenuAdd(m, 8,   39, 198, '2', '[2] Disband Troops', COL_IVORY);
    StMenuAdd(m, 8,   48, 198, '3', '[3] Build Warships', COL_IVORY);
    StMenuAdd(m, 8,   57, 198, '9', '[9] Term: ' + nm, COL_AQUA);
    StMenuAdd(m, 214, 30, 202, '4', '[4] Drill / Fortify', COL_IVORY);
    StMenuAdd(m, 214, 39, 202, '5', '[5] Launch Campaign', COL_GOLD);
    StMenuAdd(m, 214, 48, 202, '6', '[6] Military Reform', COL_IVORY);
    if blk.Severity >= FxPct(15) then
      StMenuAdd(m, 214, 57, 202, 'b', '[B] Break Blockade!', COL_GOLD);
    StMenuAdd(m, 424, 30, 206, '7', '[7] Officers & Honors', COL_IVORY);
    StMenuAdd(m, 424, 39, 206, '8', '[8] Armies Abroad', COL_IVORY);
    StMenuAdd(m, 424, 48, 206, 'm', '[M] Mounted Arms...', COL_AQUA);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows] Select   [Enter] Order   [Esc] Council Hall');

    ch := StMenuRun(m, '9b0q');
    sel := m.Sel;
    if (ch = '0') or (ch = KEY_ESC) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      QuoteRecruitCost(p, 1000, p^.ServiceTerm, rcC, rcG);
      if StPromptNum('Recruit (1k=' + FmtFx0(rcC) + 'c,' + FmtFx1(rcG) + 'k gr | max ' +
                     FmtComma(MaxL(0, MaxLevyPool(p) - p^.StandingTroops)) + '):', v) then
        ShowStatusMsg(lastOk, lastMsg, RecruitTroops(p, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if StPromptNum('Disband how many troops (home ' + FmtComma(availT) + ')?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandTroops(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if StPromptNum('Build how many warships (14c each)?', v) then
        ShowStatusMsg(lastOk, lastMsg, BuildWarships(p, ToInt(v), w, msg), msg);
    end
    else if ch = '4' then
    begin
      StPaneClear;
      UiFrameRect(36, 16, UI_W - 37, 70, COL_GOLD);
      UiTextCenter(22, 'TRAINING & FORTIFICATIONS', COL_GOLD);
      StMenuInit(sub, 2, 0);
      StMenuAddBtn(sub, 64,  44, 240, '1', '[1] Drill Army (35c)' + DoneTag(w, taDrill), COL_IVORY);
      StMenuAddBtn(sub, 336, 44, 240, '2', '[2] Fortify Borders (55c)' + DoneTag(w, taForts), COL_IVORY);
      StFootBar('[Arrows/1-2] Select   [Esc] Cancel');
      subCh := StMenuRun(sub, '');
      if subCh = '1' then ShowStatusMsg(lastOk, lastMsg, DrillArmy(p, w, msg), msg)
      else if subCh = '2' then ShowStatusMsg(lastOk, lastMsg, StrengthenForts(p, w, msg), msg);
    end
    else if ch = '5' then StLaunchCampaign(w, p, lastOk, lastMsg)
    else if ch = '6' then
    begin
      StPaneClear;
      UiText(8, 11, 'REFORM TOWARD WHICH MILITARY DOCTRINE? (total cost, duration)', COL_GOLD);
      StMenuInit(sub, 2, 0);
      for i := 0 to DOCTRINE_COUNT - 1 do
        StMenuAdd(sub, 8 + (i div 4) * 316, 24 + (i mod 4) * 12, 306, Chr(Ord('1') + i),
                  '[' + FmtInt(i + 1) + '] ' + PadR(DocShort(TDoctrineId(i)), 16) + ' ' +
                  FmtFx0(DocSpecs[i].ReformCost) + 'c (' + FmtInt(DocSpecs[i].ReformYears) + 'y)', COL_IVORY);
      StFootBar('[Arrows/1-7] Select   [Enter] Begin Reform   [Esc] Cancel');
      subCh := StMenuRun(sub, '');
      if (subCh >= '1') and (subCh <= '7') then
      begin
        i := Ord(subCh) - Ord('1');
        upf := FxI(FxRound(DocSpecs[i].ReformCost shr 2));
        if (i = p^.Doctrine) or (p^.ReformTarget <> DOC_NONE) or
           StConfirm('Reform toward ' + DocShort(TDoctrineId(i)) + ' (' + FmtFx0(upf) + 'c upfront)?') then
          ShowStatusMsg(lastOk, lastMsg, StartMilReform(p, TDoctrineId(i), msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      StPaneClear;
      UiText(8, 12, 'OFFICERS  |  Gen Loyalty: ' + FmtFx0(p^.General.Off.Loyalty) +
             '   |   Dep Loyalty: ' + FmtFx0(p^.Deputy.Off.Loyalty), COL_GOLD);
      StMenuInit(sub, 2, 0);
      StMenuAddBtn(sub, 8,   28, 304, '1', '[1] Appoint General (45c)', COL_IVORY);
      StMenuAddBtn(sub, 8,   48, 304, '2', '[2] Appoint Deputy  (45c)', COL_IVORY);
      StMenuAddBtn(sub, 326, 28, 304, '3', '[3] Honor General (40c)', COL_AQUA);
      StMenuAddBtn(sub, 326, 48, 304, '4', '[4] Honor Deputy  (40c)', COL_AQUA);
      StFootBar('[Arrows/1-4] Select   [Esc] Cancel');
      subCh := StMenuRun(sub, '');
      if (subCh = '1') or (subCh = '2') then
      begin
        StPaneClear;
        UiText(8, 11, 'SELECT CANDIDATE (1-5):', COL_GOLD);
        StMenuInit(sub, 1, 0);
        for i := 0 to 4 do
        begin
          if subCh = '1' then GetCandidateGeneral(i, nm, tr, cp)
          else GetCandidateDeputy(i, nm, tr, cp);
          StMenuAdd(sub, 8, 22 + i * 10, 624, Chr(Ord('1') + i),
                    '[' + FmtInt(i + 1) + '] ' + PadR(nm, 18) + ' (' + tr + ', Skill ' + FmtInt(cp) + ')', COL_IVORY);
        end;
        StFootBar('[Arrows/1-5] Select   [Enter] Appoint   [Esc] Cancel');
        ch := StMenuRun(sub, '');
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
      StPaneClear;
      UiText(8, 11, 'OUR ARMIES ABROAD:', COL_GOLD);
      StMenuInit(sub, 1, 0);
      cnt := 0;
      for i := 0 to Integer(w^.CampCount) - 1 do
        if (cnt < 5) and (w^.Campaigns[i] <> nil) and (w^.Campaigns[i]^.Attacker = p^.Id) then
        begin
          c := w^.Campaigns[i];
          campIdx[cnt] := i;
          infoS := '[' + FmtInt(cnt + 1) + '] vs ' + NationShort(c^.Defender) + ' ' +
                   FmtComma(c^.Troops) + ' (' + ObjectiveName(c^.Objective) +
                   ', Sup ' + FmtFx0(c^.SupplyLevel) + '%)';
          if c^.MarchYearsLeft > 0 then infoS := infoS + ' [March]';
          if c^.DeadOfSickness > 0 then infoS := infoS + ' [Fev-' + FmtComma(c^.DeadOfSickness) + ']';
          if c^.SupplyLevel < FxI(45) then cCol := COL_GOLD else cCol := COL_IVORY;
          StMenuAdd(sub, 8, 21 + cnt * 9, 624, Chr(Ord('1') + cnt), Copy(infoS, 1, ST_COLS), cCol);
          Inc(cnt);
        end;
      retCnt := 0;
      infoS := '';
      for i := 0 to Integer(w^.RetCount) - 1 do
        if w^.Returning[i].Nation = p^.Id then
        begin
          Inc(retCnt);
          if retCnt = 1 then
            infoS := 'Returning: ' + FmtComma(w^.Returning[i].Troops) + ' from ' +
                     NationShort(w^.Returning[i].FromNat) + ' (' +
                     FmtInt(w^.Returning[i].YearsLeft) + 'y)';
        end;
      if (cnt = 0) and (retCnt = 0) then
        ShowStatusMsg(lastOk, lastMsg, False, 'No armies are abroad or returning.')
      else if cnt = 0 then
        StNotice(True, infoS)
      else
      begin
        if retCnt > 0 then UiText(8, 66, Copy(infoS, 1, ST_COLS), COL_AQUA);
        StFootBar('[Arrows/1-' + FmtInt(cnt) + '] Manage Army   [Esc] Cancel');
        subCh := StMenuRun(sub, '');
        if (subCh >= '1') and (Ord(subCh) - Ord('1') < cnt) then
        begin
          i := campIdx[Ord(subCh) - Ord('1')];
          c := w^.Campaigns[i];
          StPaneClear;
          UiText(8, 11, 'HOST vs ' + UpperStr(NationShort(c^.Defender)) + ' (' +
                 ObjectiveName(c^.Objective) + ', Supply ' + FmtFx0(c^.SupplyLevel) + '%)', COL_GOLD);
          if c^.SupplyLevel < FxI(45) then
            UiText(8, 20, '! STARVING: troops deserting. Switch to Forage or Recall.', COL_GOLD)
          else if c^.MarchYearsLeft > 0 then
            UiText(8, 20, 'On the march; arrives next season.', COL_AQUA)
          else
            UiText(8, 20, 'Current supply mode: ' + SupplyModeName(c^.SupplyMode), COL_AQUA);
          StMenuInit(sub, 1, 0);
          StMenuAdd(sub, 8, 30, 624, '1', '[1] Recall host home', COL_IVORY);
          StMenuAdd(sub, 8, 39, 624, '2', '[2] Supply by depot wagons (costs home grain)', COL_AQUA);
          StMenuAdd(sub, 8, 48, 624, '3', '[3] Forage the enemy countryside', COL_AQUA);
          StMenuAdd(sub, 8, 57, 624, '4', '[4] Tight rations', COL_AQUA);
          StFootBar('[Arrows/1-4] Select Order   [Esc] Cancel');
          subCh := StMenuRun(sub, '');
          if subCh = '1' then
          begin
            if StConfirm('Recall our host from ' + NationShort(c^.Defender) + '?') then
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
    else if ch = 'm' then StDoorMounted(w, p)
    else if ch = 'b' then ShowStatusMsg(lastOk, lastMsg, BreakNavalBlockade(p, w, msg), msg);
  until False;
end;

{ ---- Door 4: The Envoys (Diplomacy, Covert Ops, Prisoner Exchange) ---- }

procedure StCovertOps(w: PWorld; p: PNation; tgt: TNationId;
                      var lastOk: Boolean; var lastMsg: string);
var
  op: TCovertOp;
  availMsg: string;
  odds: TCovertOdds;
  res: TCovertResult;
  ch: Char;
  third: TNationId;
  rng: TRNG;
  m: TStMenu;
begin
  StPaneClear;
  UiText(8, 11, 'COVERT OPS vs ' + UpperStr(NationName(tgt)) + ' (cost, odds):', COL_GOLD);
  StMenuInit(m, 2, 0);
  for op := copSabForts to copStrikeTemples do
  begin
    if CovertOpAvailable(w, p^.Id, tgt, op, availMsg) then
    begin
      EstimateCovertOdds(w, p^.Id, tgt, op, odds);
      availMsg := FmtFx0(FxMulI(odds.SuccessChance, 100)) + '%';
    end
    else availMsg := 'N/A';
    StMenuAdd(m, 8 + (Ord(op) div 4) * 316, 22 + (Ord(op) mod 4) * 12, 306,
              Chr(Ord('1') + Ord(op)),
              '[' + FmtInt(Ord(op) + 1) + '] ' + PadR(CovertShort(op), 18) + ' ' +
              PadL(FmtFx0(CovertSpecs[op].Cost) + 'c', 5) + ' ' + availMsg, COL_IVORY);
  end;
  StFootBar('[Arrows/1-8] Select   [Enter] Launch Operation   [Esc] Cancel');
  ch := StMenuRun(m, '');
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

function StPickOfTwo(const title, a, b: string): Char;
var
  m: TStMenu;
begin
  StPaneClear;
  UiFrameRect(36, 16, UI_W - 37, 70, COL_GOLD);
  UiTextCenter(22, title, COL_GOLD);
  StMenuInit(m, 2, 0);
  StMenuAddBtn(m, 64,  44, 240, '1', a, COL_IVORY);
  StMenuAddBtn(m, 336, 44, 240, '2', b, COL_IVORY);
  StFootBar('[Arrows/1-2] Select   [Esc] Cancel');
  StPickOfTwo := StMenuRun(m, '');
end;

procedure StDoorEnvoys(w: PWorld; p: PNation; directTgt: TNationId);
var
  tgt: TNationId;
  ch, subCh: Char;
  msg, lastMsg, st, brk, gLbl, pA, pB, pPrompt: string;
  lastOk: Boolean;
  idem: TFixed;
  pev: TPeaceEval;
  evBuy, evSell: TPrisExchEval;
  rng: TRNG;
  m, sub: TStMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True;
  tgt := directTgt;
  repeat
    StDrawScene(GFX_SCENE_ENVOYS, w, p);
    if tgt = NAT_NONE then
    begin
      if not StPickTargetNation(w, p, 'THE ENVOYS -- Choose Foreign Realm:', tgt) then Break;
    end;
    sel := 0;
    repeat
      StDrawScene(GFX_SCENE_ENVOYS, w, p);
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
      UiText(8, 11, 'ENVOYS TO ' + UpperStr(NationName(tgt)) + '   ' + st, COL_GOLD);
      UiText(8, 20, FitStr(RivalFacts(w, tgt), ST_COLS), COL_AQUA);
      StMenuInit(m, 2, sel);
      StMenuAdd(m, 8,   30, 306, '1', gLbl, COL_IVORY);
      StMenuAdd(m, 8,   39, 306, '2', '[2] Propose Trade Pact', COL_IVORY);
      StMenuAdd(m, 8,   48, 306, '3', '[3] Propose Alliance', COL_AQUA);
      StMenuAdd(m, 8,   57, 306, '4', '[4] Peace Negotiations...', COL_AQUA);
      StMenuAdd(m, 326, 30, 306, '5', '[5] Declare War', COL_GOLD);
      StMenuAdd(m, 326, 39, 306, '6', brk, COL_IVORY);
      StMenuAdd(m, 326, 48, 306, '7', '[7] Covert Ops' + DoneTag(w, taCovert), COL_AQUA);
      StMenuAdd(m, 326, 57, 306, '8', '[8] Prisoner Exchange...', COL_AQUA);
      if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
      StFootBar('[Arrows/1-8] Select   [Enter] Order   [Esc] Back');

      ch := StMenuRun(m, '0q');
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
          subCh := StPickOfTwo('PEACE TERMS WITH ' + UpperStr(NationShort(tgt)), pA, pB);
          if subCh = '2' then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 8, 0, rng, msg), msg)
          else if subCh = '1' then
          begin
            if pev.RequiredIndem > 0 then
              pPrompt := 'Offer coin (want ~' + FmtFx0(pev.RequiredIndem) + ', 0=white):'
            else
              pPrompt := 'Coin we offer them (0 = white peace):';
            if StPromptFx(pPrompt, idem) then
              ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 4, idem, rng, msg), msg);
          end;
        end;
      end
      else if ch = '5' then
      begin
        if w^.IsAllied(p^.Id, tgt) then st := 'Betray our ally ' else st := 'Declare war on ';
        if w^.AtWar(p^.Id, tgt) or (w^.TruceYears(p^.Id, tgt) > 0) or
           StConfirm(st + NationShort(tgt) + '?') then
          ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 5, 0, rng, msg), msg);
      end
      else if ch = '6' then
      begin
        subCh := '1';
        if w^.IsAllied(p^.Id, tgt) then
        begin
          subCh := '2';
          if w^.HasTrade(p^.Id, tgt) then
            subCh := StPickOfTwo('END WHICH PACT WITH ' + UpperStr(NationShort(tgt)) + '?',
                                 '[1] Trade Pact', '[2] Alliance');
        end;
        if subCh = '2' then
        begin
          if StConfirm('End our alliance with ' + NationShort(tgt) + '?') then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 7, 0, rng, msg), msg);
        end
        else if subCh = '1' then
        begin
          if (not w^.HasTrade(p^.Id, tgt)) or
             StConfirm('End our trade pact with ' + NationShort(tgt) + '?') then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 6, 0, rng, msg), msg);
        end;
      end
      else if ch = '7' then StCovertOps(w, p, tgt, lastOk, lastMsg)
      else if ch = '8' then
      begin
        EvaluatePrisExch(w, p^.Id, tgt, exBuyBack, evBuy);
        EvaluatePrisExch(w, p^.Id, tgt, exSell, evSell);
        StPaneClear;
        UiFrameRect(16, 14, UI_W - 17, 72, COL_GOLD);
        UiTextCenter(20, 'CAPTIVES  |  Ours:' + FmtComma(w^.Core.MilPrisoners[tgt, p^.Id]) + 'm/' +
                     FmtFx1(w^.Core.CivCaptives[tgt, p^.Id]) + 'k   Theirs:' +
                     FmtComma(w^.Core.MilPrisoners[p^.Id, tgt]) + 'm/' +
                     FmtFx1(w^.Core.CivCaptives[p^.Id, tgt]) + 'k', COL_GOLD);
        if evBuy.Possible then pA := '[2] Buy Back (' + FmtFx0(evBuy.PlayerPaysCoin) + 'c)'
        else pA := '[2] Buy Back (none)';
        if evSell.Possible then pB := '[3] Ransom (' + FmtFx0(evSell.RansomCoin) + 'c)'
        else pB := '[3] Ransom (none)';
        StMenuInit(sub, 3, 0);
        StMenuAddBtn(sub, 28,  44, 180, '1', '[1] Swap Captives', COL_IVORY);
        StMenuAddBtn(sub, 220, 44, 198, '2', pA, COL_IVORY);
        StMenuAddBtn(sub, 430, 44, 182, '3', pB, COL_IVORY);
        StFootBar('[Arrows/1-3] Select   [Esc] Cancel');
        subCh := StMenuRun(sub, '');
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

procedure StDoorTemple(w: PWorld; p: PNation);
var
  ch, subCh: Char;
  msg, lastMsg, tLbl, mLbl: string;
  lastOk, impT: Boolean;
  tCost: TFixed;
  i, sel: Integer;
  rng: TRNG;
  m, sub: TStMenu;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    StDrawScene(StCityArtId(p), w, p);
    tCost := TempleProjectCost(p, w, impT);
    if taTempleProj in w^.Core.TurnActions then tLbl := '[3] Great Temple (done)'
    else if impT then tLbl := '[3] Great Temple (' + FmtFx0(tCost) + 'c imp)'
    else tLbl := '[3] Great Temple (' + FmtFx0(tCost) + 'c)';
    if p^.StateFaithShare >= FxPct(98) then mLbl := '[5] Missionaries (unified)'
    else if taMission in w^.Core.TurnActions then mLbl := '[5] Missionaries (done)'
    else mLbl := '[5] Missionaries (40c)';
    UiText(8, 11, 'TEMPLE | ' + RelShort(p^.Religion.StateRel) + ' (' +
           FmtFx0(FxMulI(p^.StateFaithShare, 100)) + '%) Inf:' + FmtFx0(p^.Religion.Influence) +
           ' Sat:' + FmtFx0(p^.Religion.Satisfaction) + ' GT:' +
           FmtInt(p^.Religion.GreatTemples), COL_GOLD);
    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      UiText(8, 20, 'PETITION AWAITING REPLY: ' + Copy(p^.Religion.Pending.Title, 1, 50), COL_GOLD)
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      UiText(8, 20, 'SWORN VOW vs ' + NationShort(p^.Religion.Pending.TargetNat) + ' (' +
             Pluralize(p^.Religion.Pending.YearsLeft, 'yr left)', 'yrs left)'), COL_AQUA)
    else
      UiText(8, 20, FitStr(FormatFaithSummary(p^.Religion), ST_COLS), COL_AQUA);

    StMenuInit(m, 2, sel);
    StMenuAdd(m, 8,   30, 306, '1', '[1] Policy: ' + ReligPolName(p^.Religion.Policy), COL_AQUA);
    StMenuAdd(m, 8,   39, 306, '2', '[2] Donate Temples (40c)' + DoneTag(w, taDonate), COL_IVORY);
    StMenuAdd(m, 8,   48, 306, '3', tLbl, COL_IVORY);
    StMenuAdd(m, 8,   57, 306, '7', '[7] Adopt New State Faith...', COL_IVORY);
    StMenuAdd(m, 326, 30, 306, '4', '[4] Sacred Rites (30c)' + DoneTag(w, taRites), COL_IVORY);
    StMenuAdd(m, 326, 39, 306, '5', mLbl, COL_IVORY);
    StMenuAdd(m, 326, 48, 306, '6', '[6] Answer Priesthood Petition', COL_GOLD);
    if Length(lastMsg) > 0 then StToast(lastOk, lastMsg);
    StFootBar('[Arrows/1-7] Select   [Enter] Order   [Esc] Council Hall');

    ch := StMenuRun(m, '70q');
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
        StPageBegin('PRIESTHOOD PETITION', w, p);
        StPageLn(p^.Religion.Pending.Title, COL_GOLD);
        StPageLn('', COL_IVORY);
        StPageWrap(p^.Religion.Pending.Desc, COL_IVORY);
        subCh := StAsk('Grant this petition? (Esc to decide later)', False, True);
        if subCh <> KEY_ESC then
          ShowStatusMsg(lastOk, lastMsg, AnswerRelRequest(p, w, subCh = 'y', msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      StPaneClear;
      UiText(8, 11, 'ADOPT STATE FAITH (1-7, costs -12 Stability):', COL_GOLD);
      StMenuInit(sub, 2, 0);
      for i := 0 to RELIGION_COUNT - 1 do
        StMenuAdd(sub, 8 + (i div 4) * 316, 24 + (i mod 4) * 12, 306, Chr(Ord('1') + i),
                  '[' + FmtInt(i + 1) + '] ' + PadR(RelShort(TReligionId(i)), 20) + ' ' +
                  FmtFx0(FxMulI(p^.Religion.FaithShares[i], 100)) + '%', COL_IVORY);
      StFootBar('[Arrows/1-7] Select   [Enter] Adopt   [Esc] Cancel');
      subCh := StMenuRun(sub, '');
      if (subCh >= '1') and (subCh <= '7') then
      begin
        i := Ord(subCh) - Ord('1');
        if (i = p^.Religion.StateRel) or (p^.Religion.FaithShares[i] < FxPct(15)) or
           StConfirm('Adopt ' + RelShort(TReligionId(i)) + ' (-12 Stability)?') then
          ShowStatusMsg(lastOk, lastMsg, AdoptStateReligion(p, w, TReligionId(i), msg), msg);
      end;
    end;
  until False;
end;

{ ---- Full-Screen Interactive Spring Briefing (80-col x 200px Med-Res!) ---- }

const
  ACT_WORKS   = 1;
  ACT_STEWARD = 2;
  ACT_CAPTIVE = 3;
  ACT_MARSHAL = 4;
  ACT_TEMPLE  = 5;
  ACT_HALL    = 6;
  ACT_MAP     = 7;

function StShowBriefing(w: PWorld; p: PNation): Char;
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  blk: TNavalBlockadeInfo;
  m: TStMenu;
  acts: array[0..MAX_ST_ITEMS - 1] of Byte;
  cnt, y, sel, picked: Integer;
  ch: Char;

  procedure AddAlert(act: Byte; const txt: string; col: Byte);
  begin
    if cnt >= 10 then Exit;
    acts[cnt] := act;
    StMenuAdd(m, 12, y, 616, Chr(Ord('1') + cnt),
              '[' + FmtInt(cnt + 1) + '] ' + Copy(txt, 1, 70), col);
    Inc(cnt);
    Inc(y, 12);
  end;

begin
  StShowBriefing := 'h';
  sel := 0;
  repeat
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
    EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
    GetNavalBlockadeInfo(p, w, blk);

    gStLastArt := ST_ART_NONE;
    AtariSetLayout(LAYOUT_PAGE);
    UiClear(COL_BG);
    StTopBar(w, p);
    UiText(12, 13, 'YEAR ' + FmtInt(w^.Core.Year) + ' SPRING BRIEFING  --  ' + p^.DeputyTitled, COL_GOLD);
    UiHLine(12, UI_W - 13, 22, COL_GOLD);

    StMenuInit(m, 1, sel);
    cnt := 0;
    y := 28;

    if p^.StandingTroops = 0 then
      AddAlert(ACT_MARSHAL, 'We have no soldiers at all! Recruit immediately -> Marshal', COL_GOLD)
    else if HomeTroops(w, p^.Id) < 1500 then
      AddAlert(ACT_MARSHAL, 'Only ' + FmtComma(HomeTroops(w, p^.Id)) +
               ' soldiers guard our homeland -> Marshal', COL_GOLD);

    if bd.Surplus < 0 then
      AddAlert(ACT_WORKS, 'Maintenance crisis (' + FmtFx1(bd.Production) + ' vs ' +
               FmtFx1(bd.Maintenance) + ') -> Public Works', COL_GOLD)
    else if bd.Surplus < FxMulFrac(bd.Maintenance, 6, 100) then
      AddAlert(ACT_WORKS, 'Civic surplus is thin (' + FmtSignedFx1(bd.Surplus) +
               ') -> Public Works', COL_IVORY);

    if p^.GrainStores < FxI(30) then
      AddAlert(ACT_STEWARD, 'Granaries critically low (' + FmtFx0(p^.GrainStores) + 'k, ' +
               FmtSignedFx1(gb.Net) + '/yr) -> Steward', COL_GOLD)
    else if gb.Net < -FxI(8) then
      AddAlert(ACT_STEWARD, 'Granaries falling (' + FmtFx0(p^.GrainStores) + 'k, ' +
               FmtSignedFx1(gb.Net) + '/yr) -> Steward', COL_IVORY)
    else if (p^.GrainStores >= FxMulFrac(p^.GranaryCapacity, 88, 100)) and
            (gb.Net >= FxI(15)) then
      AddAlert(ACT_STEWARD, 'Granaries nearly full (' + FmtFx0(p^.GrainStores) +
               'k) -> Sell surplus grain', COL_AQUA);

    if p^.Treasury < FxI(40) then
      AddAlert(ACT_STEWARD, 'Treasury running low (' + FmtFx0(p^.Treasury) +
               ' ' + NationCurrency(p^.Id) + ') -> Steward', COL_GOLD);

    if p^.Stability < FxI(48) then
      AddAlert(ACT_STEWARD, 'Stability fragile (' + FmtFx0(p^.Stability) +
               '/100) -> Hold Festival', COL_GOLD);

    if p^.SlaveUnrest >= FxI(55) then
      AddAlert(ACT_CAPTIVE, 'Servile unrest rising (' + FmtFx0(p^.SlaveUnrest) +
               '/100) -> War Captives', COL_GOLD);

    if w^.AnyWar(p^.Id) then
      AddAlert(ACT_MARSHAL, 'The realm is AT WAR! Review forces -> Marshal', COL_GOLD);

    if blk.Severity >= FxPct(15) then
      AddAlert(ACT_MARSHAL, 'Blockaded by ' + NationShort(blk.Blockader) +
               ' (' + FmtFx0(FxMulI(blk.Severity, 100)) + '%) -> Sortie', COL_GOLD);

    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      AddAlert(ACT_TEMPLE, 'Petition: ' + Copy(p^.Religion.Pending.Title, 1, 40) +
               ' -> Temple', COL_GOLD);

    if (p^.General.Off.Loyalty < FxI(40)) or (p^.Deputy.Off.Loyalty < FxI(40)) then
      AddAlert(ACT_MARSHAL, 'Officer loyalty low (Gen ' + FmtFx0(p^.General.Off.Loyalty) +
               ' / Dep ' + FmtFx0(p^.Deputy.Off.Loyalty) + ') -> Marshal', COL_GOLD);

    if cnt = 0 then
    begin
      UiText(12, 36, '* The realm stands in fair order; granaries, treasury,', COL_AQUA);
      UiText(12, 48, '  public works, and borders are steady this spring.', COL_AQUA);
      y := 74;
    end
    else Inc(y, 10);

    if y > 168 then y := 168;
    acts[cnt] := ACT_HALL;
    StMenuAddBtn(m, 12,  y, 296, 'h', '[H] Enter the Council Hall', COL_AQUA);
    Inc(cnt);
    acts[cnt] := ACT_MAP;
    StMenuAddBtn(m, 332, y, 296, 'm', '[M] View Live Map of Kalyria', COL_IVORY);
    Inc(cnt);

    StFootBar('[Arrows] Select Alert   [Enter] Go   [H/Esc] Council Hall');
    ch := StMenuRun(m, '0');
    sel := m.Sel;

    if (ch = KEY_ESC) or (ch = 'h') or (ch = '0') then
    begin StShowBriefing := 'h'; Exit; end
    else if ch = 'm' then
    begin StShowBriefing := 'm'; Exit; end
    else if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
    begin
      picked := Ord(ch) - Ord('1');
      case acts[picked] of
        ACT_WORKS:   StDoorWorks(w, p);
        ACT_STEWARD: StDoorSteward(w, p);
        ACT_CAPTIVE: StDoorCaptives(w, p);
        ACT_MARSHAL: StDoorMarshal(w, p);
        ACT_TEMPLE:  StDoorTemple(w, p);
        ACT_HALL:    begin StShowBriefing := 'h'; Exit; end;
        ACT_MAP:     begin StShowBriefing := 'm'; Exit; end;
      end;
      sel := 0;
    end;
  until False;
end;

procedure StShowLedger(w: PWorld; p: PNation);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  i: TNationIdx;
  n: PNation;
  tribS: string;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  StPageBegin('REALM & ECONOMIC LEDGER  --  Year ' + FmtInt(w^.Core.Year), w, p);
  StPageLn('CIVIC OUTPUT vs MAINTENANCE:', COL_GOLD);
  StPageLn('  Output: ' + FmtFx1(bd.Production) + '  (Agrarian ' + FmtFx1(bd.OutAgrarian) +
           ' | Craft ' + FmtFx1(bd.OutCraft) + ' | Works ' + FmtFx1(bd.OutCapital) +
           ' | Trade ' + FmtFx1(bd.OutTrade) + ')', COL_IVORY);
  StPageLn('  Maint:  ' + FmtFx1(bd.Maintenance) + '  (Works ' + FmtFx1(bd.MaintBase) +
           ' | Complexity ' + FmtFx1(bd.MaintComplexity) + ' | Military ' + FmtFx1(bd.MaintMilitary) + ')', COL_IVORY);
  StPageLn('  Net:    ' + FmtSignedFx1(bd.Surplus) + '  |  Resource Depletion: +' + FmtFx1(bd.DepletionPct) + '%', COL_AQUA);
  StPageLn('GRAIN & ECOLOGY:', COL_GOLD);
  StPageLn('  Harvest ' + FmtFx1(gb.Harvest) + 'k + Sea/Trade ' + FmtSignedFx1(gb.TradeInflow) +
           'k - Need ' + FmtFx1(gb.TotalNeed) + 'k = ' + FmtSignedFx1(gb.Net) + 'k/year', COL_IVORY);
  StPageLn('  Soil:' + FmtFx0(p^.Greer.SoilFertility) + '  Forests:' + FmtFx0(p^.Greer.Forests) +
           '  Mines:' + FmtFx0(p^.Greer.MineReserves) + '  Unrest:' + FmtFx0(p^.SlaveUnrest) +
           '  Prestige:' + FmtFx0(p^.Prestige), COL_AQUA);
  tribS := '';
  if w^.Core.Tributes[p^.Id].Overlord <> NAT_NONE then
    tribS := 'Paying ' + FmtFx0(w^.Core.Tributes[p^.Id].Amount) + 'c/yr -> ' +
             NationShort(w^.Core.Tributes[p^.Id].Overlord);
  for i := 0 to NATION_COUNT - 1 do
    if w^.Core.Tributes[i].Overlord = p^.Id then
    begin
      if Length(tribS) > 0 then tribS := tribS + ' | ';
      tribS := tribS + '+' + FmtFx0(w^.Core.Tributes[i].Amount) + 'c/yr from ' + NationShort(i);
    end;
  if Length(tribS) > 0 then StPageLn('TRIBUTE: ' + Copy(tribS, 1, 68), COL_GOLD);
  StPageLn('WORLD COMPARISON:', COL_GOLD);
  StPageLn('  Realm              Prov    Pop     Coin     Army   Fleet    Cap    Rel', COL_AQUA);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      StPageLn('  ' + PadR(NationShort(n^.Id), 18) + ' ' + PadL(FmtInt(n^.Provinces), 4) +
               '  ' + PadL(FmtPopK(n^.TotalPop), 6) + '  ' + PadL(FmtFx0(n^.Treasury), 7) +
               '  ' + PadL(FmtComma(n^.StandingTroops), 7) + '  ' + PadL(FmtInt(n^.Fleet), 6) +
               '  ' + PadL(FmtFx0(n^.Greer.Capital), 5) + '  ' +
               PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 5), COL_IVORY)
    else
      StPageLn('  ' + PadR(NationShort(n^.Id), 18) + '  [CONQUERED]', COL_AQUA);
  end;
  StPageEnd('[Any key] Return');
end;

procedure StShowChronicle(w: PWorld; p: PNation);
var
  nd: PNoteNode;
  buf: array[0..47] of PNoteNode;
  skip, idx, cnt, i: Integer;
begin
  StPageBegin('CHRONICLE OF KALYRIA (newest first, ' + FmtInt(w^.Chronicle.Count) + ' entries)', w, p);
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
    StPageWrap('* ' + buf[i]^.Text, COL_IVORY);
  StPageEnd('[Any key] Return');
end;

procedure StShowArtGallery(w: PWorld; p: PNation);
const
  GALLERY_CNT = 13;
var
  idx: Integer;
  ch: Char;
  artId: Word;
  ttl: string;
begin
  idx := 0;
  gStLastArt := ST_ART_NONE;
  repeat
    case idx of
      0: begin artId := StCityArtId(p); ttl := UpperStr(NationCapital(p^.Id)) + ' Panorama'; end;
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
    StDrawScene(artId, w, p);
    UiTextCenter(26, UpperStr(ttl), COL_GOLD);
    UiTextCenter(44, 'Atari ST/STE 32-Color Split-Band Fresco  (' + FmtInt(idx + 1) + ' of ' + FmtInt(GALLERY_CNT) + ')', COL_AQUA);
    StFootBar('[Left/Right] Browse Frescoes   [Esc] Back');
    ch := AtariWaitEvent;
    if ch = KEY_LEFT then idx := (idx + GALLERY_CNT - 1) mod GALLERY_CNT
    else if (ch = KEY_RIGHT) or (ch = ' ') or (ch = KEY_ENTER) then idx := (idx + 1) mod GALLERY_CNT
    else if (ch = KEY_ESC) or (ch = 'q') or (ch = '0') then Break;
  until False;
end;

end.
