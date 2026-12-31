{$I KDefs.inc}
unit KGuiDoor;

{ Persistent 320x200 graphical screens for the 5 Council Doors (Steward,
  Scholars, Marshal, Envoys, Temple) plus Briefing, Ledger, Chronicle & Art.
  Every menu supports both arrow-key highlighting (+Enter) and direct hotkeys. }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KGfx, KSound, KGuiCore;

procedure GuiDoorSteward(w: PWorld; p: PNation);
procedure GuiDoorWorks(w: PWorld; p: PNation);
procedure GuiDoorCaptives(w: PWorld; p: PNation);
procedure GuiDoorScholars(w: PWorld; p: PNation);
procedure GuiDoorMarshal(w: PWorld; p: PNation);
procedure GuiDoorEnvoys(w: PWorld; p: PNation; directTgt: TNationId);
procedure GuiDoorTemple(w: PWorld; p: PNation);

function GuiShowBriefing(w: PWorld; p: PNation): Char;
procedure GuiShowLedger(w: PWorld; p: PNation);
procedure GuiShowChronicle(w: PWorld; p: PNation);
procedure GuiShowArtGallery(w: PWorld; p: PNation);

implementation

procedure ShowStatusMsg(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);
begin
  GuiReport(lastOk, lastMsg, ok, msg);
end;

function DoneTag(w: PWorld; act: TTurnAction): string;
begin
  if (w <> nil) and (act in w^.Core.TurnActions) then DoneTag := ' (done)'
  else DoneTag := '';
end;

{ Confirms a grave order; the menu is cleared first so no half-covered row shows above the box }
function AskOverMenu(const prompt: string): Char;
begin
  GfxFillRect(0, 135, 319, 187, 0);
  AskOverMenu := GuiAsk(prompt, True, True);
end;

{ ---- Door 1: The Steward (Domestic Policy, Public Works, Captives) ---- }

procedure GuiDoorWorks(w: PWorld; p: PNation);
var
  ch: Char;
  q: TWorkQuote;
  bd: TGreerBreakdown;
  pts, coin, timb, aqCov: TFixed;
  msg, lastMsg, eff: string;
  lastOk: Boolean;
  k: TWorkKind;
  m, sub: TGuiMenu;
  sel: Integer;
  aqCol: Byte;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    GuiDrawScene(GuiCityArtId(p), w, p);
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
    QuoteRepairs(p, w, pts, coin, timb);
    aqCov := AqueductCoverage(p);
    if aqCov < FxPct(70) then aqCol := 12 else aqCol := 7;
    GfxText57(4, 118, 'WORKS | Out:' + FmtFx1(bd.Production) +
              ' Mnt:' + FmtFx1(bd.Maintenance) + ' (' + FmtSignedFx1(bd.Surplus) + ')', 14);
    GfxText57(4, 127, 'Rd:' + FmtFx0(p^.Greer.Works[wkRoads]) +
              ' Cn:' + FmtFx0(p^.Greer.Works[wkCanals]) +
              ' Aq:' + FmtFx0(p^.Greer.Works[wkAqueducts]) +
              '(' + FmtFx0(FxMulI(aqCov, 100)) + '%) Hb:' +
              FmtFx0(p^.Greer.Works[wkHarbors]), aqCol);
    GuiMenuInit(m, 1, sel);
    GuiMenuAdd(m, 4, 138, 312, '1', '[1] Capital Stance: ' + CapStanceName(p^.Policy.CapitalStance), 11);
    GuiMenuAdd(m, 4, 148, 312, '2', '[2] Works Focus:    ' + WorksFocusName(p^.Policy.WorksFocus), 11);
    GuiMenuAdd(m, 4, 158, 312, '3', '[3] Commission Major Public Work' + DoneTag(w, taWorkComm), 15);
    GuiMenuAdd(m, 4, 168, 312, '4', '[4] Fund Repairs (' + FmtFx0(coin) + 'c -> -' + FmtFx1(pts) +
               ' mnt)' + DoneTag(w, taRepairs), 15);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows/1-4] Select  [Enter] Order  [Esc] Steward');

    ch := GuiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Policy.CapitalStance := TCapitalStance((Ord(p^.Policy.CapitalStance) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Stance -> ' + CapStanceName(p^.Policy.CapitalStance));
    end
    else if ch = '2' then
    begin
      p^.Policy.WorksFocus := TWorksFocus((Ord(p^.Policy.WorksFocus) + 1) mod 5);
      ShowStatusMsg(lastOk, lastMsg, True, 'Focus -> ' + WorksFocusName(p^.Policy.WorksFocus));
    end
    else if ch = '3' then
    begin
      GuiPaneClear;
      GfxText57(4, 119, 'COMMISSION MAJOR PUBLIC WORK (1/yr):', 14);
      GuiMenuInit(sub, 1, 0);
      for k := wkRoads to wkHarbors do
      begin
        QuoteCommissionWork(p, w, k, q);
        case k of
          wkRoads:     eff := 'dues & muster';
          wkCanals:    eff := 'harvest & flood';
          wkAqueducts: eff := 'plague guard';
        else eff := 'sea trade';
        end;
        if (wfImportedTimber in q.Flags) or (wfImportedOre in q.Flags) then
          eff := eff + ' (imp)';
        GuiMenuAdd(sub, 4, 131 + Ord(k) * 10, 312, Chr(Ord('1') + Ord(k)),
                   '[' + FmtInt(Ord(k) + 1) + '] ' + PadR(WorkKindName(k), 9) + ' ' +
                   PadL(FmtFx0(q.CoinCost) + 'c', 4) + ' -- ' + eff, 15);
      end;
      GuiFootBar('[Arrows/1-4] Select  [Enter] Build  [Esc] Cancel');
      ch := GuiMenuRun(sub, '');
      if (ch >= '1') and (ch <= '4') then
        ShowStatusMsg(lastOk, lastMsg, CommissionPublicWork(p, w, TWorkKind(Ord(ch) - Ord('1')), msg), msg);
    end
    else if ch = '4' then
      ShowStatusMsg(lastOk, lastMsg, PayForRepairs(p, w, msg), msg);
  until False;
end;

procedure GuiDoorCaptives(w: PWorld; p: PNation);
var
  ch: Char;
  hMil, eMil: TTroops;
  hCiv, eCiv, fTot, fEl, fRest, freedK, leftK: TFixed;
  lastMsg: string;
  lastOk: Boolean;
  m: TGuiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    HeldPrisonerCounts(p, hMil, hCiv);
    EligiblePrisonerCounts(p, eMil, eCiv);
    ForeignSlaveCounts(p, fTot, fEl, fRest);
    GuiDrawScene(GuiCityArtId(p), w, p);
    GfxText57(4, 118, 'CAPTIVES & SLAVERY | Policy: ' + CaptivePolName(p^.Policy.CaptivePolicy), 14);
    GfxText57(4, 127, 'Held: ' + FmtComma(hMil) + ' mil, ' + FmtFx1(hCiv) + 'k civ (Elig ' +
              FmtComma(eMil) + '/' + FmtFx1(eCiv) + 'k)', 15);
    GfxText57(4, 136, 'Foreign Slaves: ' + FmtFx1(fTot) + 'k (Restive ' + FmtFx1(fRest) +
              'k, Elig ' + FmtFx1(fEl) + 'k)', 7);
    GuiMenuInit(m, 2, sel);
    GuiMenuAdd(m, 4, 148, 148, '1', '[1] Cycle Policy', 11);
    GuiMenuAdd(m, 4, 159, 148, '2', '[2] Enslave Held', 11);
    GuiMenuAdd(m, 158, 148, 158, '3', '[3] Free Elig. Prisoners', 11);
    GuiMenuAdd(m, 158, 159, 158, '4', '[4] Manumit Elig. Slaves', 11);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows/1-4] Select  [Enter] Action  [Esc] Steward');

    ch := GuiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Policy.CaptivePolicy := TCaptivePol((Ord(p^.Policy.CaptivePolicy) + 1) mod 4);
      ShowStatusMsg(lastOk, lastMsg, True, 'Policy -> ' + CaptivePolName(p^.Policy.CaptivePolicy));
    end
    else if ch = '2' then
    begin
      if (hMil = 0) and (hCiv <= 0) then
      begin ShowStatusMsg(lastOk, lastMsg, False, 'We hold no prisoners.'); Continue; end;
      EnslaveHeldPrisoners(w, p^.Id, hMil, hCiv);
      ShowStatusMsg(lastOk, lastMsg, True, 'Enslaved ' + FmtComma(hMil) + ' mil & ' + FmtFx1(hCiv) + 'k civ.');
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

procedure GuiDoorSteward(w: PWorld; p: PNation);
var
  ch: Char;
  msg, lastMsg, gLbl: string;
  lastOk, impT: Boolean;
  amt, gCost, sAmt, sProc, sAvg, sEnd: TFixed;
  gb: TGrainBalance;
  m, sub: TGuiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    GuiDrawScene(GuiCityArtId(p), w, p);
    EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
    gCost := GranaryBuildCost(p, w, impT);
    if taGranary in w^.Core.TurnActions then gLbl := '[7] Granary (done)'
    else if impT then gLbl := '[7] Granary (' + FmtFx0(gCost) + 'c imp)'
    else gLbl := '[7] Granary (' + FmtFx0(gCost) + 'c)';
    GfxText57(4, 118, 'STEWARD | Gr:' + FmtFx0(p^.GrainStores) + '/' + FmtFx0(p^.GranaryCapacity) +
              'k (' + FmtSignedFx1(gb.Net) + '/y) Grn:' + FmtInt(p^.Granaries) + '/12', 14);
    GuiMenuInit(m, 2, sel);
    GuiMenuAdd(m, 4, 129, 148, '1', '[1] Tax: ' + Copy(TaxName(p^.Policy.TaxLevel), 1, 12), 15);
    GuiMenuAdd(m, 4, 139, 148, '2', '[2] Land: ' + LandPolName(p^.Policy.LandPolicy), 15);
    GuiMenuAdd(m, 4, 149, 148, '3', '[3] Public Works...', 11);
    GuiMenuAdd(m, 4, 159, 148, '4', '[4] Slavery: ' + SlaveryName(p^.Policy.SlaveryPolicy), 15);
    GuiMenuAdd(m, 4, 169, 152, '5', '[5] Coin: ' + CoinPolName(p^.Policy.CoinPolicy), 15);
    GuiMenuAdd(m, 158, 129, 158, '6', '[6] Grain (' + FmtFx2(GrainPrice(p, w)) + '/k)', 15);
    GuiMenuAdd(m, 158, 139, 158, '7', gLbl, 15);
    GuiMenuAdd(m, 158, 149, 158, '8', '[8] Invest Agri (50c)' + DoneTag(w, taAgriInvest), 11);
    GuiMenuAdd(m, 158, 159, 158, '9', '[9] Festival (35c)' + DoneTag(w, taFestival), 15);
    GuiMenuAdd(m, 158, 169, 158, 'c', '[C] War Captives...', 15);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows/1-9/C] Select  [Enter] Order  [Esc] Hall');

    ch := GuiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Policy.TaxLevel := TTaxLevel((Ord(p^.Policy.TaxLevel) + 1) mod 4);
      ShowStatusMsg(lastOk, lastMsg, True, 'Tax -> ' + TaxName(p^.Policy.TaxLevel));
    end
    else if ch = '2' then
    begin
      p^.Policy.LandPolicy := TLandPolicy((Ord(p^.Policy.LandPolicy) + 1) mod 5);
      ShowStatusMsg(lastOk, lastMsg, True, 'Land -> ' + LandPolName(p^.Policy.LandPolicy));
    end
    else if ch = '3' then GuiDoorWorks(w, p)
    else if ch = '4' then
    begin
      p^.Policy.SlaveryPolicy := TSlaveryPol((Ord(p^.Policy.SlaveryPolicy) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Slavery -> ' + SlaveryName(p^.Policy.SlaveryPolicy));
    end
    else if ch = '5' then
    begin
      p^.Policy.CoinPolicy := TCoinPolicy((Ord(p^.Policy.CoinPolicy) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Coinage -> ' + CoinPolName(p^.Policy.CoinPolicy));
    end
    else if ch = '6' then
    begin
      QuoteGrainSale(p, w, FxI(10), sAmt, sProc, sAvg, sEnd);
      GfxFillRect(0, 126, 319, 187, 0);
      GfxFillRect(16, 144, 303, 185, GuiBarBgCol);
      GfxDrawBox(16, 144, 303, 185, 14);
      GfxText57Center(149, 'GRAIN: Buy ' + FmtFx2(GrainPrice(p, w)) + '/k | Sell ' +
                      FmtFx2(sAvg) + '/k', 14);
      GfxText57Center(158, 'Stores ' + FmtFx0(p^.GrainStores) + '/' +
                      FmtFx0(p^.GranaryCapacity) + 'k (net ' + FmtSignedFx1(gb.Net) + '/yr)', 7);
      GuiFootBar('[Arrows/1-2] Select  [Enter] Pick  [Esc] Cancel');
      GuiMenuInit(sub, 2, 0);
      GuiMenuAdd(sub, 44, 170, 100, '1', '[1] Buy Grain', 15);
      GuiMenuAdd(sub, 162, 170, 100, '2', '[2] Sell Grain', 15);
      ch := GuiMenuRun(sub, '');
      if ch = '1' then
      begin
        if GuiPromptFx('Buy how many thousand grain (e.g. 20)?', amt) then
          ShowStatusMsg(lastOk, lastMsg, BuyGrain(p, w, amt, msg), msg);
      end
      else if ch = '2' then
      begin
        if GuiPromptFx('Sell how many thousand grain (e.g. 20)?', amt) then
          ShowStatusMsg(lastOk, lastMsg, SellGrain(p, w, amt, msg), msg);
      end;
    end
    else if ch = '7' then ShowStatusMsg(lastOk, lastMsg, BuildGranaries(p, w, msg), msg)
    else if ch = '8' then ShowStatusMsg(lastOk, lastMsg, InvestInAgri(p, w, msg), msg)
    else if ch = '9' then ShowStatusMsg(lastOk, lastMsg, HoldFestival(p, w, msg), msg)
    else if ch = 'c' then GuiDoorCaptives(w, p);
  until False;
end;

{ ---- Door 2: The Scholars (Technology & Patronage) ---- }

procedure GuiDoorScholars(w: PWorld; p: PNation);
var
  ch: Char;
  lastMsg: string;
  lastOk: Boolean;
  m: TGuiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    GuiDrawScene(GFX_SC_SCHOLARS, w, p);
    GfxText57(4, 118, 'THE SCHOLARS -- Invention & Patronage', 14);
    GfxText57(4, 129, 'Agronomy   Lv.' + FmtInt(p^.Tech.Agronomy) + ' (' +
              FmtFx0(p^.Tech.AgronomyProg) + '%)   Mechanics Lv.' +
              FmtInt(p^.Tech.Mechanics) + ' (' + FmtFx0(p^.Tech.MechanicsProg) + '%)', 15);
    GfxText57(4, 139, 'Civic      Lv.' + FmtInt(p^.Tech.Civic) + ' (' +
              FmtFx0(p^.Tech.CivicProg) + '%)   Philosoph Lv.' +
              FmtInt(p^.Tech.Philosophy) + ' (' + FmtFx0(p^.Tech.PhilosophyProg) + '%)', 15);
    GuiMenuInit(m, 1, sel);
    GuiMenuAdd(m, 4, 152, 312, '1', '[1] Research Focus: ' + TechFocusName(p^.Tech.Focus), 11);
    GuiMenuAdd(m, 4, 163, 312, '2', '[2] Patronage:      ' + PatronName(p^.Policy.TechPatronage) +
               ' (' + FmtFx0(PatronageCost(p)) + ' coin/yr)', 11);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows/1-2] Select  [Enter] Cycle  [Esc] Hall');

    ch := GuiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      p^.Tech.Focus := TTechFocus((Ord(p^.Tech.Focus) + 1) mod 5);
      ShowStatusMsg(lastOk, lastMsg, True, 'Focus -> ' + TechFocusName(p^.Tech.Focus));
    end
    else if ch = '2' then
    begin
      p^.Policy.TechPatronage := TTechPatron((Ord(p^.Policy.TechPatronage) + 1) mod 3);
      ShowStatusMsg(lastOk, lastMsg, True, 'Patronage -> ' + PatronName(p^.Policy.TechPatronage));
    end;
  until False;
end;

{ ---- Door 3: The Marshal (Military, Fleet, Campaigns, Mounted, Reform) ---- }

procedure GuiDoorMounted(w: PWorld; p: PNation);
var
  ch: Char;
  v: LongInt;
  coin, gr: TFixed;
  msg, lastMsg: string;
  lastOk: Boolean;
  m: TGuiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    QuoteFastCavCost(p, w, 500, coin, gr);
    GuiDrawScene(GFX_SC_MARCH, w, p);
    GfxText57(4, 118, 'MOUNTED ARMS -- Cavalry & War Chariots', 14);
    GfxText57(4, 129, 'Fast Cavalry: ' + FmtComma(p^.FastCavalry) + ' / ' +
              FmtComma(MaxFastCavalry(p, w)) + ' (500=' + FmtFx0(coin) + 'c,' + FmtFx1(gr) + 'k)', 15);
    if MaxChariots(p) > 0 then
      GfxText57(4, 139, 'War Chariots: ' + FmtInt(p^.Chariots) + ' / ' + FmtInt(MaxChariots(p)) +
                ' (16c, 1k gr each)', 15)
    else
      GfxText57(4, 139, 'War Chariots: 0 / 0 (Requires Mechanics Lv.1)', 7);
    GuiMenuInit(m, 2, sel);
    GuiMenuAdd(m, 4, 151, 148, '1', '[1] Recruit Cavalry', 11);
    GuiMenuAdd(m, 4, 162, 148, '2', '[2] Disband Cavalry', 11);
    GuiMenuAdd(m, 158, 151, 158, '3', '[3] Build Chariots', 11);
    GuiMenuAdd(m, 158, 162, 158, '4', '[4] Retire Chariots', 11);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows/1-4] Select  [Enter] Order  [Esc] Marshal');
    ch := GuiMenuRun(m, '0q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if GuiPromptNum('Recruit how many horsemen?', v) then
        ShowStatusMsg(lastOk, lastMsg, RecruitFastCav(p, w, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if GuiPromptNum('Disband how many horsemen?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandFastCav(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if GuiPromptNum('Build how many war-chariots?', v) then
        ShowStatusMsg(lastOk, lastMsg, BuildChariots(p, w, ToInt(v), msg), msg);
    end
    else if ch = '4' then
    begin
      if GuiPromptNum('Retire how many war-chariots?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandChariots(p, w, ToInt(v), msg), msg);
    end;
  until False;
end;

function GuiPickTargetNation(w: PWorld; p: PNation; const title: string;
                             var tgt: TNationId): Boolean;
var
  tgts: array[TNationIdx] of TNationId;
  cnt, i: Integer;
  st: string;
  ch: Char;
  m: TGuiMenu;
begin
  GuiPickTargetNation := False;
  tgt := NAT_NONE;
  cnt := 0;
  GuiPaneClear;
  GfxText57(4, 118, title, 14);
  GuiMenuInit(m, 1, 0);
  for i := 0 to NATION_COUNT - 1 do
    if (i <> p^.Id) and w^.Nations[i]^.IsAlive then
    begin
      tgts[cnt] := TNationId(i);
      st := '';
      if w^.AtWar(p^.Id, TNationId(i)) then st := st + ' WAR';
      if w^.IsAllied(p^.Id, TNationId(i)) then st := st + ' ALLY';
      if w^.HasTrade(p^.Id, TNationId(i)) then st := st + ' TRD';
      if w^.TruceYears(p^.Id, TNationId(i)) > 0 then
        st := st + ' TRUCE ' + FmtInt(w^.TruceYears(p^.Id, TNationId(i))) + 'y';
      GuiMenuAdd(m, 4, 129 + cnt * 9, 312, Chr(Ord('1') + cnt),
                 '[' + FmtInt(cnt + 1) + '] ' + PadR(NationShort(TNationId(i)), 12) + ' Rel:' +
                 PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 4) +
                 ' Arm:' + PadL(FmtComma(w^.Nations[i]^.StandingTroops), 6) + st, 15);
      Inc(cnt);
    end;
  GuiFootBar('[Arrows/1-' + FmtInt(cnt) + '] Select  [Enter] Pick  [Esc] Cancel');
  ch := GuiMenuRun(m, '0q');
  if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
  begin
    tgt := tgts[Ord(ch) - Ord('1')];
    GuiPickTargetNation := True;
  end;
end;

procedure GuiLaunchCampaign(w: PWorld; p: PNation; var lastOk: Boolean; var lastMsg: string);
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
  m: TGuiMenu;
begin
  availT := HomeTroops(w, p^.Id);
  if availT < 300 then
  begin
    ShowStatusMsg(lastOk, lastMsg, False, 'Need at least 300 home troops to launch a campaign.');
    Exit;
  end;
  GuiDrawScene(GFX_SC_MARCH, w, p);
  if not GuiPickTargetNation(w, p, 'LAUNCH CAMPAIGN -- Select Target:', tgt) then Exit;
  if (not w^.AtWar(p^.Id, tgt)) and (w^.TruceYears(p^.Id, tgt) > 0) then
  begin ShowStatusMsg(lastOk, lastMsg, False, TruceMsg(w, tgt)); Exit; end;

  GuiPaneClear;
  GfxText57(4, 118, 'OBJECTIVE AGAINST ' + UpperStr(NationShort(tgt)) + ':', 14);
  GuiMenuInit(m, 2, 0);
  GuiMenuAdd(m, 4, 130, 148, '1', '[1] Raid Frontier', 15);
  GuiMenuAdd(m, 4, 141, 148, '2', '[2] Conquer Border', 15);
  GuiMenuAdd(m, 4, 152, 148, '3', '[3] Besiege Capital', 15);
  GuiMenuAdd(m, 158, 130, 158, '4', '[4] Subjugate Realm', 15);
  GuiMenuAdd(m, 158, 141, 158, '5', '[5] Raid by Sea', 11);
  GuiFootBar('[Arrows/1-5] Objective  [Enter] Pick  [Esc] Cancel');
  ch := GuiMenuRun(m, '');
  if (ch < '1') or (ch > '5') then Exit;
  obj := TObjective(Ord(ch) - Ord('1'));
  if (obj = objNavalRaid) and ((not p^.IsCoastal) or (not w^.Nations[tgt]^.IsCoastal)) then
  begin ShowStatusMsg(lastOk, lastMsg, False, 'Coastal raids require coastal realms.'); Exit; end;

  pass := PickTransit(w, tgt, obj, transit, why);
  CampaignRoute(w, p^.Id, tgt, obj, transit, route, isFr);
  availF := HomeFleet(w, p^.Id);

  GuiPaneClear;
  rtS := 'Route: ' + MarchWords(route);
  if transit <> NAT_NONE then
  begin
    if pass then rtS := rtS + ' via ' + NationShort(transit) + ' (OK)'
    else rtS := rtS + ' via ' + NationShort(transit) + ' (DENIED)';
  end;
  GfxText57(4, 119, Copy(rtS, 1, GUI_COLS), 14);
  GfxText57(4, 129, 'Home: ' + FmtComma(availT) + ' troops, ' + FmtInt(availF) + ' warships', 15);
  if not GuiPromptNum('Commit troops (300-' + FmtComma(availT) + '):', troops) then Exit;

  fleet := 0;
  if GoesBySea(route, obj) then
  begin
    if not GuiPromptNum('Warships (need ' + FmtInt(ShipsNeeded(troops)) + ', have ' +
                        FmtInt(availF) + '):', fv) then Exit;
    if fv < 0 then Exit;
    fleet := TFleetCount(ToInt(fv));
  end;
  ch := GuiAsk('Lead this host personally as Ruler?', False, True);
  if ch = #27 then Exit;
  rulerGoes := ch = 'y';

  CampaignCounsel(w, tgt, obj, transit, troops, fleet, rulerGoes, cns);
  GuiPaneClear;
  GfxText57(4, 118, 'MARSHAL COUNSEL [' + cns.Verdict + ']:', 14);
  GfxWrapText(4, 128, GUI_COLS, 3, cns.Text, 15, used);
  if pass then
  begin
    if not GuiConfirm('Launch this campaign?') then Exit;
  end
  else if GuiAsk('Force passage? It means war with ' + NationShort(transit) + '.', True, True) <> 'y' then
    Exit;
  forcePass := not pass;
  ShowStatusMsg(lastOk, lastMsg,
                LaunchPlayerCampaign(w, tgt, obj, troops, fleet, rulerGoes, transit, forcePass, msg),
                msg);
end;

procedure GuiDoorMarshal(w: PWorld; p: PNation);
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
  m, sub: TGuiMenu;
  c: PCampaign;
  cCol: Byte;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    availT := HomeTroops(w, p^.Id);
    GetNavalBlockadeInfo(p, w, blk);
    GuiDrawScene(GFX_SC_MUSTER, w, p);
    if p^.ServiceTerm = stShortTerm then nm := '4-yr' else nm := '25-yr';
    GfxText57(4, 118, 'MARSHAL -- ' + DocShort(p^.Doctrine) + ' (' + nm + ' service)', 14);
    GfxText57(4, 126, 'Tr:' + FmtComma(p^.StandingTroops) + ' (Hm ' + FmtComma(availT) +
              ') Trn:' + FmtFx0(p^.ArmyTraining) + ' Fl:' + FmtInt(p^.Fleet) +
              ' Frt:' + FmtFx0(p^.Fortifications), 15);
    if blk.Severity >= FxPct(15) then
      GfxText57(4, 134, FitStr('BLOCKADE: ' + NationShort(blk.Blockader) + ' ' +
                FmtFx0(FxMulI(blk.Severity, 100)) + '% (need ' + FmtInt(blk.ShipsNeeded) +
                'sh, ' + blk.SortieOdds + ')', GUI_COLS), 12)
    else if p^.ReformTarget <> DOC_NONE then
      GfxText57(4, 134, 'REFORMING -> ' + DocShort(p^.ReformTarget) + ' (' +
                Pluralize(p^.ReformYearsLeft, 'yr left)', 'yrs left)'), 14)
    else if (p^.General.Off.Loyalty < FxI(45)) or (p^.Deputy.Off.Loyalty < FxI(45)) then
      GfxText57(4, 134, '! LOW LOYALTY: Gen ' + FmtFx0(p^.General.Off.Loyalty) +
                ' | Dep ' + FmtFx0(p^.Deputy.Off.Loyalty) + ' -> [7] Officers', 12)
    else
      GfxText57(4, 134, 'Gen: ' + p^.General.Off.Name + ' (Sk ' +
                FmtInt(p^.General.Off.Competence) + ', Loy ' +
                FmtFx0(p^.General.Off.Loyalty) + ')', 7);

    GuiMenuInit(m, 3, sel);
    GuiMenuAdd(m, 4, 143, 94, '1', '[1] Recruit', 11);
    GuiMenuAdd(m, 4, 152, 94, '2', '[2] Disband', 11);
    GuiMenuAdd(m, 4, 161, 94, '3', '[3] Warships', 11);
    GuiMenuAdd(m, 4, 170, 94, '9', '[9] Term:' + nm, 15);
    GuiMenuAdd(m, 102, 143, 102, '4', '[4] Drill/Fort', 11);
    GuiMenuAdd(m, 102, 152, 102, '5', '[5] Campaign', 11);
    GuiMenuAdd(m, 102, 161, 102, '6', '[6] Reform', 11);
    if blk.Severity >= FxPct(15) then
      GuiMenuAdd(m, 102, 170, 102, 'b', '[B] Break Blk', 12);
    GuiMenuAdd(m, 208, 143, 108, '7', '[7] Officers', 11);
    GuiMenuAdd(m, 208, 152, 108, '8', '[8] Armies', 11);
    GuiMenuAdd(m, 208, 161, 108, 'm', '[M] Mounted', 11);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows] Move  [Enter] Pick  [Esc] Hall');

    ch := GuiMenuRun(m, '9b0q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
    else if ch = '1' then
    begin
      QuoteRecruitCost(p, 1000, p^.ServiceTerm, rcC, rcG);
      if GuiPromptNum('Recruit (1k=' + FmtFx0(rcC) + 'c,' + FmtFx1(rcG) + 'k | max ' +
                      FmtComma(MaxL(0, MaxLevyPool(p) - p^.StandingTroops)) + '):', v) then
        ShowStatusMsg(lastOk, lastMsg, RecruitTroops(p, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if GuiPromptNum('Disband how many troops (home ' + FmtComma(availT) + ')?', v) then
        ShowStatusMsg(lastOk, lastMsg, DisbandTroops(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if GuiPromptNum('Build how many warships (14c each)?', v) then
        ShowStatusMsg(lastOk, lastMsg, BuildWarships(p, ToInt(v), w, msg), msg);
    end
    else if ch = '4' then
    begin
      GfxFillRect(0, 143, 319, 187, 0);
      GfxFillRect(14, 146, 305, 185, GuiBarBgCol);
      GfxDrawBox(14, 146, 305, 185, 14);
      GfxText57Center(151, 'TRAINING & FORTIFICATIONS', 14);
      GuiFootBar('[Arrows/1-2] Select  [Enter] Order  [Esc] Cancel');
      GuiMenuInit(sub, 2, 0);
      GuiMenuAdd(sub, 20, 166, 138, '1', '[1] Drill (35c)' + DoneTag(w, taDrill), 15);
      GuiMenuAdd(sub, 164, 166, 138, '2', '[2] Fortify (55c)' + DoneTag(w, taForts), 15);
      subCh := GuiMenuRun(sub, '');
      if subCh = '1' then ShowStatusMsg(lastOk, lastMsg, DrillArmy(p, w, msg), msg)
      else if subCh = '2' then ShowStatusMsg(lastOk, lastMsg, StrengthenForts(p, w, msg), msg);
    end
    else if ch = '5' then GuiLaunchCampaign(w, p, lastOk, lastMsg)
    else if ch = '6' then
    begin
      GuiPaneClear;
      GfxText57(4, 118, 'REFORM TOWARD WHICH DOCTRINE? (cost, years)', 14);
      GuiMenuInit(sub, 2, 0);
      for i := 0 to DOCTRINE_COUNT - 1 do
        GuiMenuAdd(sub, 4 + (i div 4) * 158, 130 + (i mod 4) * 11, 152, Chr(Ord('1') + i),
                   '[' + FmtInt(i + 1) + '] ' + PadR(DocShort(TDoctrineId(i)), 12) + ' ' +
                   FmtFx0(DocSpecs[i].ReformCost) + 'c ' + FmtInt(DocSpecs[i].ReformYears) + 'y', 15);
      GuiFootBar('[Arrows/1-7] Select  [Enter] Reform  [Esc] Cancel');
      subCh := GuiMenuRun(sub, '');
      if (subCh >= '1') and (subCh <= '7') then
      begin
        i := Ord(subCh) - Ord('1');
        upf := FxI(FxRound(DocSpecs[i].ReformCost shr 2));
        if (i = p^.Doctrine) or (p^.ReformTarget <> DOC_NONE) or
           (AskOverMenu('Reform to ' + DocShort(TDoctrineId(i)) + ' (' + FmtFx0(upf) + 'c now)?') = 'y') then
          ShowStatusMsg(lastOk, lastMsg, StartMilReform(p, TDoctrineId(i), msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      GuiPaneClear;
      GfxText57(4, 118, 'OFFICERS | Gen Loy:' + FmtFx0(p^.General.Off.Loyalty) +
                ' | Dep Loy:' + FmtFx0(p^.Deputy.Off.Loyalty), 14);
      GuiMenuInit(sub, 2, 0);
      GuiMenuAdd(sub, 4, 131, 154, '1', '[1] Appoint General (45c)', 15);
      GuiMenuAdd(sub, 4, 143, 154, '2', '[2] Appoint Deputy  (45c)', 15);
      GuiMenuAdd(sub, 164, 131, 152, '3', '[3] Honor General (40c)', 15);
      GuiMenuAdd(sub, 164, 143, 152, '4', '[4] Honor Deputy  (40c)', 15);
      GuiFootBar('[Arrows/1-4] Select  [Enter] Order  [Esc] Cancel');
      subCh := GuiMenuRun(sub, '');
      if (subCh = '1') or (subCh = '2') then
      begin
        GuiPaneClear;
        GfxText57(4, 118, 'SELECT CANDIDATE (1-5):', 14);
        GuiMenuInit(sub, 1, 0);
        for i := 0 to 4 do
        begin
          if subCh = '1' then GetCandidateGeneral(i, nm, tr, cp)
          else GetCandidateDeputy(i, nm, tr, cp);
          GuiMenuAdd(sub, 4, 129 + i * 10, 312, Chr(Ord('1') + i),
                     '[' + FmtInt(i + 1) + '] ' + nm + ' (' + tr + ', Sk ' + FmtInt(cp) + ')', 15);
        end;
        GuiFootBar('[Arrows/1-5] Select  [Enter] Appoint  [Esc] Cancel');
        ch := GuiMenuRun(sub, '');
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
      GuiPaneClear;
      GfxText57(4, 118, 'OUR ARMIES ABROAD:', 14);
      GuiMenuInit(sub, 1, 0);
      cnt := 0;
      for i := 0 to Integer(w^.CampCount) - 1 do
        if (cnt < 5) and (w^.Campaigns[i] <> nil) and (w^.Campaigns[i]^.Attacker = p^.Id) then
        begin
          c := w^.Campaigns[i];
          campIdx[cnt] := i;
          infoS := '[' + FmtInt(cnt + 1) + '] vs ' + NationShort(c^.Defender) + ' ' +
                   FmtComma(c^.Troops) + ' Sup:' + FmtFx0(c^.SupplyLevel) + '%';
          if c^.MarchYearsLeft > 0 then infoS := infoS + ' March';
          if c^.DeadOfSickness > 0 then infoS := infoS + ' Fev-' + FmtComma(c^.DeadOfSickness);
          if c^.SupplyLevel < FxI(45) then cCol := 12 else cCol := 15;
          GuiMenuAdd(sub, 4, 129 + cnt * 10, 312, Chr(Ord('1') + cnt), Copy(infoS, 1, GUI_COLS), cCol);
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
        GuiNotice(True, infoS)
      else
      begin
        if retCnt > 0 then GfxText57(4, 179, Copy(infoS, 1, GUI_COLS), 11);
        GuiFootBar('[Arrows/1-' + FmtInt(cnt) + '] Select  [Enter] Pick  [Esc] Cancel');
        subCh := GuiMenuRun(sub, '');
        if (subCh >= '1') and (Ord(subCh) - Ord('1') < cnt) then
        begin
          i := campIdx[Ord(subCh) - Ord('1')];
          c := w^.Campaigns[i];
          GuiPaneClear;
          GfxText57(4, 118, 'HOST vs ' + UpperStr(NationShort(c^.Defender)) + ' (' +
                    ObjectiveName(c^.Objective) + ', Sup ' + FmtFx0(c^.SupplyLevel) + '%)', 14);
          if c^.SupplyLevel < FxI(45) then
            GfxText57(4, 127, '! STARVING: troops deserting. Switch to Forage or Recall.', 12)
          else if c^.MarchYearsLeft > 0 then
            GfxText57(4, 127, 'On the march; arrives next season.', 11)
          else
            GfxText57(4, 127, 'Current supply: ' + SupplyModeName(c^.SupplyMode), 7);
          GuiMenuInit(sub, 1, 0);
          GuiMenuAdd(sub, 4, 138, 312, '1', '[1] Recall host home', 15);
          GuiMenuAdd(sub, 4, 148, 312, '2', '[2] Supply by depot wagons (costs home grain)', 11);
          GuiMenuAdd(sub, 4, 158, 312, '3', '[3] Forage the enemy countryside', 11);
          GuiMenuAdd(sub, 4, 168, 312, '4', '[4] Tight rations', 11);
          GuiFootBar('[Arrows/1-4] Select  [Enter] Order  [Esc] Cancel');
          subCh := GuiMenuRun(sub, '');
          if subCh = '1' then
          begin
            if AskOverMenu('Recall our host from ' + NationShort(c^.Defender) + '?') = 'y' then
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
    else if ch = 'm' then GuiDoorMounted(w, p)
    else if ch = 'b' then ShowStatusMsg(lastOk, lastMsg, BreakNavalBlockade(p, w, msg), msg);
  until False;
end;

{ ---- Door 4: The Envoys (Diplomacy, Covert Ops, Prisoner Exchange) ---- }

procedure GuiCovertOps(w: PWorld; p: PNation; tgt: TNationId;
                       var lastOk: Boolean; var lastMsg: string);
var
  op: TCovertOp;
  availMsg: string;
  odds: TCovertOdds;
  res: TCovertResult;
  ch: Char;
  third: TNationId;
  i: Integer;
  rng: TRNG;
  m: TGuiMenu;
begin
  GuiPaneClear;
  GfxText57(4, 118, 'COVERT OPS vs ' + UpperStr(NationShort(tgt)) + ' (cost, chance):', 14);
  GuiMenuInit(m, 2, 0);
  for op := copSabForts to copStrikeTemples do
  begin
    if CovertOpAvailable(w, p^.Id, tgt, op, availMsg) then
    begin
      EstimateCovertOdds(w, p^.Id, tgt, op, odds);
      availMsg := FmtFx0(FxMulI(odds.SuccessChance, 100)) + '%';
    end
    else availMsg := 'N/A';
    GuiMenuAdd(m, 4 + (Ord(op) div 4) * 158, 130 + (Ord(op) mod 4) * 11, 152,
               Chr(Ord('1') + Ord(op)),
               '[' + FmtInt(Ord(op) + 1) + '] ' + PadR(CovertShort(op), 12) + ' ' +
               FmtFx0(CovertSpecs[op].Cost) + 'c ' + availMsg, 15);
  end;
  GuiFootBar('[Arrows/1-8] Select  [Enter] Launch  [Esc] Cancel');
  ch := GuiMenuRun(m, '');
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

function GuiPickOfTwo(const title, a, b: string): Char;
var
  m: TGuiMenu;
begin
  GfxFillRect(0, 135, 319, 187, 0);
  GfxFillRect(14, 146, 305, 185, GuiBarBgCol);
  GfxDrawBox(14, 146, 305, 185, 14);
  GfxText57Center(151, title, 14);
  GuiFootBar('[Arrows/1-2] Select  [Enter] Pick  [Esc] Cancel');
  GuiMenuInit(m, 2, 0);
  GuiMenuAdd(m, 20, 166, 136, '1', a, 15);
  GuiMenuAdd(m, 162, 166, 136, '2', b, 15);
  GuiPickOfTwo := GuiMenuRun(m, '');
end;

procedure GuiDoorEnvoys(w: PWorld; p: PNation; directTgt: TNationId);
var
  tgt: TNationId;
  ch, subCh: Char;
  msg, lastMsg, st, brk, gLbl, pA, pB, pPrompt: string;
  lastOk: Boolean;
  idem: TFixed;
  pev: TPeaceEval;
  evBuy, evSell: TPrisExchEval;
  rng: TRNG;
  m, sub: TGuiMenu;
  sel: Integer;
begin
  lastMsg := ''; lastOk := True;
  tgt := directTgt;
  repeat
    GuiDrawScene(GFX_SC_ENVOYS, w, p);
    if tgt = NAT_NONE then
    begin
      if not GuiPickTargetNation(w, p, 'THE ENVOYS -- Choose Foreign Realm:', tgt) then Break;
    end;
    sel := 0;
    repeat
      GuiDrawScene(GFX_SC_ENVOYS, w, p);
      st := 'Rel:' + FmtSigned(w^.Core.Relations[p^.Id, tgt]);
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
      GfxText57(4, 118, 'ENVOYS TO ' + UpperStr(NationShort(tgt)) + '  ' + st, 14);
      GfxText57(4, 127, FitStr(RivalFacts(w, tgt), GUI_COLS), 7);
      GuiMenuInit(m, 2, sel);
      GuiMenuAdd(m, 4, 137, 148, '1', gLbl, 15);
      GuiMenuAdd(m, 4, 147, 148, '2', '[2] Propose Trade', 15);
      GuiMenuAdd(m, 4, 157, 148, '3', '[3] Propose Alliance', 11);
      GuiMenuAdd(m, 4, 167, 148, '4', '[4] Peace Terms...', 11);
      GuiMenuAdd(m, 158, 137, 158, '5', '[5] Declare War', 15);
      GuiMenuAdd(m, 158, 147, 158, '6', brk, 15);
      GuiMenuAdd(m, 158, 157, 158, '7', '[7] Covert Ops' + DoneTag(w, taCovert), 11);
      GuiMenuAdd(m, 158, 167, 158, '8', '[8] Prisoner Exchange', 11);
      if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
      GuiFootBar('[Arrows/1-8] Select  [Enter] Order  [Esc] Back');

      ch := GuiMenuRun(m, '0q');
      sel := m.Sel;
      if (ch = '0') or (ch = #27) or (ch = 'q') then Break;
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
          if pev.WhiteScore >= FxI(10) then pA := '[1] White Peace OK'
          else pA := '[1] Offer (~' + FmtFx0(pev.RequiredIndem) + 'c)';
          if pev.DemandIndem > 0 then pB := '[2] Demand ' + FmtFx0(pev.DemandIndem) + 'c'
          else pB := '[2] Demand (N/A)';
          subCh := GuiPickOfTwo('PEACE WITH ' + UpperStr(NationShort(tgt)), pA, pB);
          if subCh = '2' then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 8, 0, rng, msg), msg)
          else if subCh = '1' then
          begin
            if pev.RequiredIndem > 0 then
              pPrompt := 'Offer coin (want ~' + FmtFx0(pev.RequiredIndem) + ', 0=none):'
            else
              pPrompt := 'Coin we offer them (0 = white peace):';
            if GuiPromptFx(pPrompt, idem) then
              ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 4, idem, rng, msg), msg);
          end;
        end;
      end
      else if ch = '5' then
      begin
        if w^.IsAllied(p^.Id, tgt) then st := 'Betray our ally ' else st := 'Declare war on ';
        if w^.AtWar(p^.Id, tgt) or (w^.TruceYears(p^.Id, tgt) > 0) or
           (AskOverMenu(st + NationShort(tgt) + '?') = 'y') then
          ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 5, 0, rng, msg), msg);
      end
      else if ch = '6' then
      begin
        subCh := '1';
        if w^.IsAllied(p^.Id, tgt) then
        begin
          subCh := '2';
          if w^.HasTrade(p^.Id, tgt) then
            subCh := GuiPickOfTwo('END WHICH PACT WITH ' + UpperStr(NationShort(tgt)) + '?',
                                  '[1] Trade Pact', '[2] Alliance');
        end;
        if subCh = '2' then
        begin
          if AskOverMenu('End our alliance with ' + NationShort(tgt) + '?') = 'y' then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 7, 0, rng, msg), msg);
        end
        else if subCh = '1' then
        begin
          if (not w^.HasTrade(p^.Id, tgt)) or
             (AskOverMenu('End our trade pact with ' + NationShort(tgt) + '?') = 'y') then
            ShowStatusMsg(lastOk, lastMsg, DiplomacyAction(w, tgt, 6, 0, rng, msg), msg);
        end;
      end
      else if ch = '7' then GuiCovertOps(w, p, tgt, lastOk, lastMsg)
      else if ch = '8' then
      begin
        EvaluatePrisExch(w, p^.Id, tgt, exBuyBack, evBuy);
        EvaluatePrisExch(w, p^.Id, tgt, exSell, evSell);
        GfxFillRect(0, 135, 319, 187, 0);
        GfxFillRect(10, 140, 309, 185, GuiBarBgCol);
        GfxDrawBox(10, 140, 309, 185, 14);
        GfxText57Center(145, 'CAPTIVES: Ours ' + FmtComma(w^.Core.MilPrisoners[tgt, p^.Id]) + 'm/' +
                        FmtFx1(w^.Core.CivCaptives[tgt, p^.Id]) + 'k | Theirs ' +
                        FmtComma(w^.Core.MilPrisoners[p^.Id, tgt]) + 'm/' +
                        FmtFx1(w^.Core.CivCaptives[p^.Id, tgt]) + 'k', 14);
        if evBuy.Possible then pA := '[2] Buy ' + FmtFx0(evBuy.PlayerPaysCoin) + 'c'
        else pA := '[2] Buy (none)';
        if evSell.Possible then pB := '[3] Sell ' + FmtFx0(evSell.RansomCoin) + 'c'
        else pB := '[3] Sell (none)';
        GuiFootBar('[Arrows/1-3] Select  [Enter] Pick  [Esc] Cancel');
        GuiMenuInit(sub, 3, 0);
        GuiMenuAdd(sub, 16, 166, 70, '1', '[1] Swap', 15);
        GuiMenuAdd(sub, 92, 166, 102, '2', pA, 15);
        GuiMenuAdd(sub, 198, 166, 106, '3', pB, 15);
        subCh := GuiMenuRun(sub, '');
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

procedure GuiDoorTemple(w: PWorld; p: PNation);
var
  ch, subCh: Char;
  msg, lastMsg, tLbl, mLbl: string;
  lastOk, impT: Boolean;
  tCost: TFixed;
  i, sel: Integer;
  rng: TRNG;
  m, sub: TGuiMenu;
begin
  lastMsg := ''; lastOk := True; sel := 0;
  repeat
    GuiDrawScene(GuiCityArtId(p), w, p);
    tCost := TempleProjectCost(p, w, impT);
    if taTempleProj in w^.Core.TurnActions then tLbl := '[3] Great Temple (done)'
    else if impT then tLbl := '[3] Temple (' + FmtFx0(tCost) + 'c imp)'
    else tLbl := '[3] Great Temple (' + FmtFx0(tCost) + 'c)';
    if p^.StateFaithShare >= FxPct(98) then mLbl := '[5] Mission (unified)'
    else if taMission in w^.Core.TurnActions then mLbl := '[5] Missionaries (done)'
    else mLbl := '[5] Missionaries (40c)';
    GfxText57(4, 118, 'THE TEMPLE | ' + RelShort(p^.Religion.StateRel) + ' (' +
              FmtFx0(FxMulI(p^.StateFaithShare, 100)) + '%)', 14);
    GfxText57(4, 126, 'Inf:' + FmtFx0(p^.Religion.Influence) +
              ' Sat:' + FmtFx0(p^.Religion.Satisfaction) +
              ' Net:' + FmtFx0(p^.Religion.Network) +
              ' Gt:' + FmtInt(p^.Religion.GreatTemples) +
              ' Pol:' + ReligPolName(p^.Religion.Policy), 15);
    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      GfxText57(4, 134, 'PETITION: ' + Copy(p^.Religion.Pending.Title, 1, 40), 14)
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      GfxText57(4, 134, 'SWORN VOW: vs ' + NationShort(p^.Religion.Pending.TargetNat) + ' (' +
                Pluralize(p^.Religion.Pending.YearsLeft, 'yr left)', 'yrs left)'), 11)
    else
      GfxText57(4, 134, FitStr(FormatFaithSummary(p^.Religion), GUI_COLS), 7);

    GuiMenuInit(m, 2, sel);
    GuiMenuAdd(m, 4, 143, 148, '1', '[1] Cycle Policy', 11);
    GuiMenuAdd(m, 4, 152, 148, '2', '[2] Donate (40c)' + DoneTag(w, taDonate), 11);
    GuiMenuAdd(m, 4, 161, 148, '3', tLbl, 11);
    GuiMenuAdd(m, 4, 170, 148, '7', '[7] Adopt State Faith', 15);
    GuiMenuAdd(m, 158, 143, 158, '4', '[4] Rites (30c)' + DoneTag(w, taRites), 11);
    GuiMenuAdd(m, 158, 152, 158, '5', mLbl, 11);
    GuiMenuAdd(m, 158, 161, 158, '6', '[6] Answer Petition', 11);
    if Length(lastMsg) > 0 then GuiToast(lastOk, lastMsg);
    GuiFootBar('[Arrows/1-7] Select  [Enter] Order  [Esc] Hall');

    ch := GuiMenuRun(m, '70q');
    sel := m.Sel;
    if (ch = '0') or (ch = #27) or (ch = 'q') then Break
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
        GuiPageBegin('PRIESTHOOD PETITION', w, p);
        GuiPageLn(p^.Religion.Pending.Title, 14);
        GuiPageLn('', 7);
        GuiPageWrap(p^.Religion.Pending.Desc, 15);
        subCh := GuiAsk('Grant it? (Esc to decide later)', False, True);
        if subCh <> #27 then
          ShowStatusMsg(lastOk, lastMsg, AnswerRelRequest(p, w, subCh = 'y', msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      GuiPaneClear;
      GfxText57(4, 118, 'ADOPT STATE FAITH (1-7, -12 Stability):', 14);
      GuiMenuInit(sub, 2, 0);
      for i := 0 to RELIGION_COUNT - 1 do
        GuiMenuAdd(sub, 4 + (i div 4) * 158, 130 + (i mod 4) * 11, 152, Chr(Ord('1') + i),
                   '[' + FmtInt(i + 1) + '] ' + Copy(RelShort(TReligionId(i)), 1, 14) + ' ' +
                   FmtFx0(FxMulI(p^.Religion.FaithShares[i], 100)) + '%', 15);
      GuiFootBar('[Arrows/1-7] Select  [Enter] Adopt  [Esc] Cancel');
      subCh := GuiMenuRun(sub, '');
      if (subCh >= '1') and (subCh <= '7') then
      begin
        i := Ord(subCh) - Ord('1');
        if (i = p^.Religion.StateRel) or (p^.Religion.FaithShares[i] < FxPct(15)) or
           (AskOverMenu('Adopt ' + RelShort(TReligionId(i)) + ' (-12 Stability)?') = 'y') then
          ShowStatusMsg(lastOk, lastMsg, AdoptStateReligion(p, w, TReligionId(i), msg), msg);
      end;
    end;
  until False;
end;

{ ---- Interactive Spring Briefing with Urgent Action Links (mirrors Web hall.js) ---- }

const
  ACT_NONE    = 0;
  ACT_WORKS   = 1;
  ACT_STEWARD = 2;
  ACT_CAPTIVE = 3;
  ACT_MARSHAL = 4;
  ACT_TEMPLE  = 5;
  ACT_HALL    = 6;
  ACT_MAP     = 7;

function GuiShowBriefing(w: PWorld; p: PNation): Char;
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  blk: TNavalBlockadeInfo;
  m: TGuiMenu;
  acts: array[0..MAX_MENU_ITEMS - 1] of Byte;
  cnt, y, sel, picked: Integer;
  ch: Char;

  procedure AddAlert(act: Byte; const txt: string; col: Byte);
  begin
    if cnt >= 9 then Exit;
    acts[cnt] := act;
    GuiMenuAdd(m, 4, y, 312, Chr(Ord('1') + cnt),
               '[' + FmtInt(cnt + 1) + '] ' + Copy(txt, 1, 47), col);
    Inc(cnt);
    Inc(y, 12);
  end;

begin
  { Returns 'h' (Council Hall) or 'm' (Live Map) }
  GuiShowBriefing := 'h';
  sel := 0;
  repeat
    EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
    EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
    GetNavalBlockadeInfo(p, w, blk);

    GfxBeginFrame;
    GuiTopBar(w, p);
    GuiFullClear;
    GfxText57(4, 13, 'YEAR ' + FmtInt(w^.Core.Year) + ' BRIEFING -- ' +
              Copy(p^.DeputyTitled, 1, 32), 14);
    GfxHLine(4, 315, 22, 14);

    GuiMenuInit(m, 1, sel);
    cnt := 0;
    y := 30;

    if p^.StandingTroops = 0 then
      AddAlert(ACT_MARSHAL, 'We have no soldiers at all! -> Marshal', 12)
    else if HomeTroops(w, p^.Id) < 1500 then
      AddAlert(ACT_MARSHAL, 'Only ' + FmtComma(HomeTroops(w, p^.Id)) +
               ' soldiers guard our homes -> Marshal', 14);

    if bd.Surplus < 0 then
      AddAlert(ACT_WORKS, 'Maint crisis (' + FmtFx1(bd.Production) + '/' +
               FmtFx1(bd.Maintenance) + ') -> Public Works', 12)
    else if bd.Surplus < FxMulFrac(bd.Maintenance, 6, 100) then
      AddAlert(ACT_WORKS, 'Civic surplus thin (' + FmtSignedFx1(bd.Surplus) +
               ') -> Public Works', 14);

    if p^.GrainStores < FxI(30) then
      AddAlert(ACT_STEWARD, 'Granaries low (' + FmtFx0(p^.GrainStores) + 'k, ' +
               FmtSignedFx1(gb.Net) + '/yr) -> Steward', 12)
    else if gb.Net < -FxI(8) then
      AddAlert(ACT_STEWARD, 'Granaries falling (' + FmtFx0(p^.GrainStores) + 'k, ' +
               FmtSignedFx1(gb.Net) + '/yr) -> Steward', 14)
    else if (p^.GrainStores >= FxMulFrac(p^.GranaryCapacity, 88, 100)) and
            (gb.Net >= FxI(15)) then
      AddAlert(ACT_STEWARD, 'Granaries nearly full (' + FmtFx0(p^.GrainStores) +
               'k) -> Sell Grain', 11);

    if p^.Treasury < FxI(40) then
      AddAlert(ACT_STEWARD, 'Treasury running low (' + FmtFx0(p^.Treasury) +
               'c) -> Steward', 14);

    if p^.Stability < FxI(48) then
      AddAlert(ACT_STEWARD, 'Stability fragile (' + FmtFx0(p^.Stability) +
               '/100) -> Hold Festival', 12);

    if p^.SlaveUnrest >= FxI(55) then
      AddAlert(ACT_CAPTIVE, 'Servile unrest rising (' + FmtFx0(p^.SlaveUnrest) +
               '/100) -> Captives', 14);

    if w^.AnyWar(p^.Id) then
      AddAlert(ACT_MARSHAL, 'The realm is AT WAR! -> See Marshal', 12);

    if blk.Severity >= FxPct(15) then
      AddAlert(ACT_MARSHAL, 'Blockaded by ' + NationShort(blk.Blockader) +
               ' (' + FmtFx0(FxMulI(blk.Severity, 100)) + '%) -> Sortie', 12);

    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      AddAlert(ACT_TEMPLE, 'Petition: ' + Copy(p^.Religion.Pending.Title, 1, 26) +
               ' -> Temple', 14);

    if (p^.General.Off.Loyalty < FxI(40)) or (p^.Deputy.Off.Loyalty < FxI(40)) then
      AddAlert(ACT_MARSHAL, 'Officer loyalty low (Gen ' + FmtFx0(p^.General.Off.Loyalty) +
               '/Dep ' + FmtFx0(p^.Deputy.Off.Loyalty) + ') -> Marshal', 12);

    if cnt = 0 then
    begin
      GfxText57(4, 34, '* The realm stands in fair order; granaries, coin,', 10);
      GfxText57(4, 44, '  public works, and borders are steady this spring.', 10);
      y := 64;
    end
    else
      Inc(y, 6);

    if y > 152 then y := 152;
    acts[cnt] := ACT_HALL;
    GuiMenuAdd(m, 4, y, 312, 'h', '[H] Enter the Council Hall', 10);
    Inc(cnt);
    acts[cnt] := ACT_MAP;
    GuiMenuAdd(m, 4, y + 12, 312, 'm', '[M] View Live Map of Kalyria', 11);
    Inc(cnt);

    GuiFootBar('[Arrows] Select  [Enter] Go to Action  [H/Esc] Hall');
    ch := GuiMenuRun(m, '0');
    sel := m.Sel;

    if (ch = #27) or (ch = 'h') or (ch = '0') then
    begin
      GuiShowBriefing := 'h';
      Exit;
    end
    else if ch = 'm' then
    begin
      GuiShowBriefing := 'm';
      Exit;
    end
    else if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
    begin
      picked := Ord(ch) - Ord('1');
      case acts[picked] of
        ACT_WORKS:   GuiDoorWorks(w, p);
        ACT_STEWARD: GuiDoorSteward(w, p);
        ACT_CAPTIVE: GuiDoorCaptives(w, p);
        ACT_MARSHAL: GuiDoorMarshal(w, p);
        ACT_TEMPLE:  GuiDoorTemple(w, p);
        ACT_HALL:    begin GuiShowBriefing := 'h'; Exit; end;
        ACT_MAP:     begin GuiShowBriefing := 'm'; Exit; end;
      end;
      sel := 0; { Re-evaluate alerts after taking action! }
    end;
  until False;
end;

procedure GuiShowLedger(w: PWorld; p: PNation);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  i: TNationIdx;
  n: PNation;
  tribS: string;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  GuiPageBegin('REALM & ECONOMIC LEDGER -- Year ' + FmtInt(w^.Core.Year), w, p);
  GuiPageLn('CIVIC OUTPUT vs MAINTENANCE:', 14);
  GuiPageLn('  Output: ' + FmtFx1(bd.Production) + ' (Agr ' + FmtFx1(bd.OutAgrarian) +
            ' Crf ' + FmtFx1(bd.OutCraft) + ' Wrk ' + FmtFx1(bd.OutCapital) +
            ' Trd ' + FmtFx1(bd.OutTrade) + ')', 15);
  GuiPageLn('  Maint:  ' + FmtFx1(bd.Maintenance) + ' (Wrk ' + FmtFx1(bd.MaintBase) +
            ' Cmp ' + FmtFx1(bd.MaintComplexity) + ' Mil ' + FmtFx1(bd.MaintMilitary) + ')', 15);
  GuiPageLn('  Net:    ' + FmtSignedFx1(bd.Surplus) + ' | Depletion +' + FmtFx1(bd.DepletionPct) + '%', 11);
  GuiPageLn('GRAIN & ECOLOGY:', 14);
  GuiPageLn('  Harv ' + FmtFx1(gb.Harvest) + 'k + Sea/Trd ' + FmtSignedFx1(gb.TradeInflow) +
            'k - Need ' + FmtFx1(gb.TotalNeed) + 'k = ' + FmtSignedFx1(gb.Net) + 'k/yr', 15);
  GuiPageLn('  Soil:' + FmtFx0(p^.Greer.SoilFertility) + ' For:' + FmtFx0(p^.Greer.Forests) +
            ' Min:' + FmtFx0(p^.Greer.MineReserves) + ' SlvUnr:' + FmtFx0(p^.SlaveUnrest) +
            ' Prst:' + FmtFx0(p^.Prestige), 7);
  tribS := '';
  if w^.Core.Tributes[p^.Id].Overlord <> NAT_NONE then
    tribS := 'Pay ' + FmtFx0(w^.Core.Tributes[p^.Id].Amount) + 'c/yr -> ' +
             NationShort(w^.Core.Tributes[p^.Id].Overlord);
  for i := 0 to NATION_COUNT - 1 do
    if w^.Core.Tributes[i].Overlord = p^.Id then
    begin
      if Length(tribS) > 0 then tribS := tribS + ' | ';
      tribS := tribS + '+' + FmtFx0(w^.Core.Tributes[i].Amount) + 'c ' + NationShort(i);
    end;
  if Length(tribS) > 0 then GuiPageLn('TRIBUTE: ' + Copy(tribS, 1, 42), 14);
  GuiPageLn('WORLD COMPARISON:', 14);
  GuiPageLn('  Realm        Pr  Pop    Coin  Army   Fl  Cap  Rel', 11);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      GuiPageLn('  ' + PadR(NationShort(n^.Id), 12) + ' ' + PadL(FmtInt(n^.Provinces), 2) +
                ' ' + PadL(FmtPopK(n^.TotalPop), 6) + ' ' + PadL(FmtFx0(n^.Treasury), 5) +
                ' ' + PadL(FmtComma(n^.StandingTroops), 6) + ' ' + PadL(FmtInt(n^.Fleet), 3) +
                ' ' + PadL(FmtFx0(n^.Greer.Capital), 4) + ' ' +
                PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 4), 15)
    else
      GuiPageLn('  ' + PadR(NationShort(n^.Id), 12) + ' [CONQUERED]', 8);
  end;
  GuiPageEnd('[Any key] Return');
end;

procedure GuiShowChronicle(w: PWorld; p: PNation);
var
  nd: PNoteNode;
  buf: array[0..35] of PNoteNode;
  skip, idx, cnt, i: Integer;
begin
  GuiPageBegin('CHRONICLE OF KALYRIA (newest first, ' + FmtInt(w^.Chronicle.Count) + ')', w, p);
  skip := MaxI(0, Integer(w^.Chronicle.Count) - 36);
  nd := w^.Chronicle.Head;
  idx := 0; cnt := 0;
  while nd <> nil do
  begin
    if (idx >= skip) and (cnt < 36) then begin buf[cnt] := nd; Inc(cnt); end;
    nd := nd^.Next;
    Inc(idx);
  end;
  for i := cnt - 1 downto 0 do
    GuiPageWrap('* ' + buf[i]^.Text, 15);
  GuiPageEnd('[Any key] Return');
end;

procedure GuiShowArtGallery(w: PWorld; p: PNation);
var
  idx: Integer;
  ch: Char;
  ext: Boolean;
  artId: Word;
  ttl: string;
begin
  idx := 0;
  gGuiLastArt := GUI_ART_NONE;
  repeat
    case idx of
      0: begin artId := GuiCityArtId(p); ttl := UpperStr(NationCapital(p^.Id)) + ' Panorama'; end;
      1: begin artId := GFX_SC_MUSTER;   ttl := 'The Royal Army Muster'; end;
      2: begin artId := GFX_SC_MARCH;    ttl := 'Host on the March'; end;
      3: begin artId := GFX_SC_ENVOYS;   ttl := 'Foreign Envoys in Council'; end;
      4: begin artId := GFX_SC_SCHOLARS; ttl := 'Scholars at Study'; end;
      5: begin artId := GFX_SC_CAMP;     ttl := 'The Field Command Camp'; end;
    else begin artId := GFX_TITLE;       ttl := 'Kalyria: Title Banner'; end;
    end;
    if artId = GFX_TITLE then
    begin
      GfxBeginFrame;
      GfxClear(0);
      GfxDrawArt(GFX_TITLE, 4);
      gGuiLastArt := GUI_ART_NONE;
      GuiPaneClear;
    end
    else
      GuiDrawScene(artId, w, p);
    GfxText88Center(136, Copy(ttl, 1, 36), 14);
    GfxText57Center(154, 'Scene ' + FmtInt(idx + 1) + ' of 7', 11);
    GuiFootBar('[<-/->] Next Scene   [Esc/Space] Back to Hall');
    GfxEndFrame;
    ch := GfxReadKey(ext);
    if ext then
    begin
      if ch = #75 then idx := (idx + 6) mod 7
      else if ch = #77 then idx := (idx + 1) mod 7;
    end
    else if (ch = #27) or (ch = ' ') or (ch = 'q') or (ch = '0') then Break
    else idx := (idx + 1) mod 7;
  until False;
end;

end.
