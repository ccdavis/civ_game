{$I KDefs.inc}
unit KCliBase;

interface

uses Dos, KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KRelig, KEcon, KWorks, KPol, KSave, KChron, KArtMap, KPager;

var
  gWorld: PWorld;
  gSaveDir: string[64];

procedure Hr(ch: Char; width: Integer);
function Ask(const prompt: string): string;
function PickIdx(const prompt: string; cnt: Integer): Integer;
function PickForeignNation(w: PWorld; p: PNation; showStatus: Boolean;
                           const prompt: string; var tgt: TNationId): Boolean;
procedure PrintRes(ok: Boolean; const msg: string);
procedure PrintBanner(w: PWorld; p: PNation);
procedure ShowLedger(w: PWorld; p: PNation);
procedure ShowChronicle(w: PWorld);
function SaveMenu(w: PWorld): Boolean;    { True if the game was saved }
function LoadMenu: Boolean;
function SaveOrLoadSubmenu(w: PWorld): Boolean;

{ Menus 1: Domestic, Works, Captives, Tech, Religion }
procedure MenuDomestic(w: PWorld; p: PNation);
procedure MenuWorks(w: PWorld; p: PNation);
procedure MenuCaptives(w: PWorld; p: PNation);
procedure MenuTech(p: PNation);
procedure MenuReligion(w: PWorld; p: PNation);

implementation

procedure Hr(ch: Char; width: Integer);
begin
  if width <= 0 then width := 78;
  WriteLn(RepCh(ch, width));
end;

function Ask(const prompt: string): string;
var
  s: string;
begin
  if Length(prompt) = 0 then Write('> ') else Write(prompt);
  if Eof(Input) then
  begin
    Ask := 'q';
    Exit;
  end;
  {$I-}
  ReadLn(s);
  {$I+}
  if IOResult <> 0 then
  begin
    Ask := 'q';
    Exit;
  end;
  PagerReset;
  Ask := TrimStr(s);
end;

function PickIdx(const prompt: string; cnt: Integer): Integer;
var
  v: LongInt;
begin
  PickIdx := -1;
  if cnt <= 0 then Exit;
  if ParseLong(Ask(prompt), v) and (v >= 1) and (v <= cnt) then
    PickIdx := Integer(v - 1);
end;

function PickForeignNation(w: PWorld; p: PNation; showStatus: Boolean;
                           const prompt: string; var tgt: TNationId): Boolean;
var
  tgts: array[TNationIdx] of TNationId;
  cnt, i, pick: Integer;
  status: string;
begin
  PickForeignNation := False;
  tgt := NAT_NONE;
  cnt := 0;
  for i := 0 to NATION_COUNT - 1 do
    if (i <> p^.Id) and w^.Nations[i]^.IsAlive then
    begin
      tgts[cnt] := TNationId(i);
      status := '';
      if showStatus then
      begin
        if w^.AtWar(p^.Id, TNationId(i)) then status := status + ' [WAR]';
        if w^.IsAllied(p^.Id, TNationId(i)) then status := status + ' [ALLY]';
        if w^.HasTrade(p^.Id, TNationId(i)) then status := status + ' [TRADE]';
        if w^.TruceYears(p^.Id, TNationId(i)) > 0 then
          status := status + ' [TRUCE ' + FmtInt(w^.TruceYears(p^.Id, TNationId(i))) + 'y]';
      end;
      WriteLn('    [', cnt + 1, '] ', PadR(NationShort(TNationId(i)), 14),
              ' Rel:', PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 4),
              ' Troops:', PadL(FmtComma(w^.Nations[i]^.StandingTroops), 6), status);
      Inc(cnt);
    end;
  pick := PickIdx(prompt, cnt);
  if pick >= 0 then
  begin
    tgt := tgts[pick];
    PickForeignNation := True;
  end;
end;

procedure PrintRes(ok: Boolean; const msg: string);
begin
  if ok then WriteLn('  [OK] ', msg)
  else WriteLn('  [!] ', msg);
end;

function StageBanner(st: TCollapseStage): string;
begin
  case st of
    0: StageBanner := 'Prosperous / Stable';
    1: StageBanner := 'Overextended';
    2: StageBanner := 'MAINTENANCE CRISIS';
    3: StageBanner := 'IMPERIAL DECLINE I';
    4: StageBanner := 'IMPERIAL DECLINE II';
  else StageBanner := 'DEEP CONTRACTION';
  end;
end;

procedure PrintBanner(w: PWorld; p: PNation);
var
  i: TNationIdx;
  warS, tribS: string;
  heldMil: TTroops;
  heldCiv, pC, pG, vb: TFixed;
  c: PCampaign;
begin
  Hr('=', 78);
  WriteLn('  YEAR ', w^.Core.Year, ' | ', NationName(p^.Id),
          ' | Climate: ', ClimateName(w^.Core.ClimatePhase),
          ' | Weather: ', WeatherName(p^.LastWeather));
  if p^.RulerInCap then
    WriteLn(PS('  Ruler: In Capital ('), NationCapital(p^.Id), ')')
  else
  begin
    c := w^.FindCampaignById(p^.RulerCampId);
    if c <> nil then
      WriteLn(PS('  Ruler: On Campaign vs '), NationShort(c^.Defender),
              PS(' (Deputy Governing '), NationCapital(p^.Id), ')')
    else
      WriteLn(PS('  Ruler: On Campaign (Deputy Governing '), NationCapital(p^.Id), ')');
  end;

  WriteLn('  Treasury: ', FmtFx0(p^.Treasury), ' ', NationCurrency(p^.Id),
          ' (', FmtSignedFx1(p^.LastCoinNet), '/yr, Purity ', FmtFx0(FxMulI(p^.CoinPurity, 100)), '%)',
          ' | Grain: ', FmtFx0(p^.GrainStores), '/', FmtFx0(p^.GranaryCapacity), 'k (',
          FmtSignedFx1(p^.LastGrainNet), '/yr)');
  Write('  Pop: ', FmtPopK(p^.TotalPop), ' [Farmers ', FmtPopK(p^.Smallholders),
        ' | Urban ', FmtPopK(p^.UrbanFree), ' | Slaves ', FmtPopK(p^.Slaves),
        ' (', FmtFx0(FxMulI(p^.SlaveRatio, 100)), '%)] | Estates: ',
        FmtFx0(FxMulI(p^.EstateShare, 100)), '%');
  if gVerbose then
    Write(' | Monetized: ', FmtFx0(FxMulI(p^.Monetization, 100)), '%');
  WriteLn;
  WriteLn('  Civic Balance: Capital ', FmtFx1(p^.Greer.Capital),
          ' | Output ', FmtFx1(p^.Greer.LastProduction),
          ' vs Maint ', FmtFx1(p^.Greer.LastMaintenance),
          ' (', FmtSignedFx1(p^.Greer.LastSurplus), ') -> ', StageBanner(p^.Greer.CollapseStage));
  WriteLn('  Ecology: Soil ', FmtFx0(p^.Greer.SoilFertility),
          ' | Forests ', FmtFx0(p^.Greer.Forests),
          ' | Mines ', FmtFx0(p^.Greer.MineReserves),
          ' | Stab ', FmtFx0(p^.Stability),
          ' | SlvUnrest ', FmtFx0(p^.SlaveUnrest),
          ' | Prest ', FmtFx0(p^.Prestige));

  warS := '';
  for i := 0 to NATION_COUNT - 1 do
    if i in w^.Core.Wars[p^.Id] then
    begin
      if Length(warS) > 0 then warS := warS + ', ';
      warS := warS + NationShort(i);
    end;
  if Length(warS) > 0 then warS := ' | AT WAR: ' + warS;

  Write('  Military: ', FmtComma(p^.StandingTroops), ' troops (Train ', FmtFx0(p^.ArmyTraining));
  if gVerbose then
  begin
    vb := VeteranCombatBonus(p);
    if vb >= FxPct(1) then Write(', Vet +', FmtFx0(FxMulI(vb, 100)), '%');
  end;
  WriteLn(') | ', p^.Fleet, ' ships | Forts ', FmtFx0(p^.Fortifications), warS);
  HeldPrisonerCounts(p, heldMil, heldCiv);
  if (heldMil > 0) or (heldCiv > 10) then
  begin
    PrisonerUpkeep(p, pC, pG);
    WriteLn(PS('  Held Prisoners: '), FmtComma(heldMil), ' mil, ', FmtFx1(heldCiv),
            'k civ (Upkeep ', FmtFx0(pC), ' coin, ', FmtFx1(pG), 'k grain)');
  end;
  Write('  Religion: ', RelShort(p^.Religion.StateRel), ' (', FmtFx0(FxMulI(p^.StateFaithShare, 100)),
        '%) | Inf ', FmtFx0(p^.Religion.Influence), ', Sat ', FmtFx0(p^.Religion.Satisfaction),
        ' | Temples ', FmtFx0(p^.Religion.Network));
  if gVerbose then Write(' (Wealth ', FmtFx0(p^.Religion.Wealth), ')');
  if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
    Write(PS(' [APPEAL PENDING]'))
  else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
    Write(PS(' [SWORN VOW]'));
  WriteLn;
  tribS := '';
  if w^.Core.Tributes[p^.Id].Overlord <> NAT_NONE then
    tribS := 'Paying ' + FmtFx0(w^.Core.Tributes[p^.Id].Amount) + 'c/yr to ' +
             NationShort(w^.Core.Tributes[p^.Id].Overlord);
  for i := 0 to NATION_COUNT - 1 do
    if w^.Core.Tributes[i].Overlord = p^.Id then
    begin
      if Length(tribS) > 0 then tribS := tribS + ' | ';
      tribS := tribS + 'Receiving ' + FmtFx0(w^.Core.Tributes[i].Amount) + 'c/yr from ' + NationShort(i);
    end;
  if Length(tribS) > 0 then WriteLn(PS('  Tribute: '), tribS);
  Hr('-', 78);
end;

procedure ShowLedger(w: PWorld; p: PNation);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  i: TNationIdx;
  n: PNation;
begin
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
  WriteLn;
  Hr('=', 78);
  WriteLn(PS('  REALM & ECONOMIC LEDGER -- '), UpperStr(NationName(p^.Id)),
          ' (Year ', w^.Core.Year, ')');
  Hr('-', 78);
  WriteLn(PS('  GREER PRODUCTION vs MAINTENANCE:'));
  WriteLn('    Production:  ', FmtFx1(bd.Production), ' (Agrarian ', FmtFx1(bd.OutAgrarian),
          ', Craft ', FmtFx1(bd.OutCraft), ', Works ', FmtFx1(bd.OutCapital),
          ', Trade ', FmtFx1(bd.OutTrade), ')');
  WriteLn('    Maintenance: ', FmtFx1(bd.Maintenance), ' (Works ', FmtFx1(bd.MaintBase),
          ', Complexity ', FmtFx1(bd.MaintComplexity), ', Military ', FmtFx1(bd.MaintMilitary),
          ', PopStrain ', FmtFx1(bd.MaintPopStrain), ')');
  WriteLn('    Net Surplus: ', FmtSignedFx1(bd.Surplus), ' | Depletion Overhead: +',
          FmtFx1(bd.DepletionPct), '%');
  if gVerbose then
    WriteLn(PS('    Stability Multiplier: '), FmtFx2(bd.StabMult),
            PS(' | Trade Pacts: '), w^.TradeCount(p^.Id),
            PS(' | Wars: '), w^.WarCount(p^.Id));
  WriteLn(PS('  FOOD & GRAIN BALANCE:'));
  WriteLn('    Harvest ', FmtFx1(gb.Harvest), 'k + Trade/Fish ', FmtSignedFx1(gb.TradeInflow),
          'k - Need ', FmtFx1(gb.TotalNeed), 'k (Pop ', FmtFx1(gb.PopNeed), ', Army ',
          FmtFx1(gb.ArmyNeed), ') = ', FmtSignedFx1(gb.Net), 'k/yr');
  if gVerbose and (gb.WarDisruptPct >= FX_ONE) then
    WriteLn(PS('    War & mobilization currently disrupt harvests by -'),
            FmtFx0(gb.WarDisruptPct), '%.');
  for i := 0 to NATION_COUNT - 1 do
    if w^.Core.Tributes[i].Overlord <> NAT_NONE then
      WriteLn(PS('  TRIBUTE: '), NationShort(i), ' -> ',
              NationShort(w^.Core.Tributes[i].Overlord), ' (',
              FmtFx0(w^.Core.Tributes[i].Amount), 'c/yr)');
  WriteLn(PS('  WORLD COMPARISON:'));
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      WriteLn('    ', PadR(NationShort(n^.Id), 13), ' Pr:', PadL(FmtInt(n^.Provinces), 2),
              ' Pop:', PadL(FmtPopK(n^.TotalPop), 6), ' Tr:', PadL(FmtFx0(n^.Treasury), 5),
              ' Arm:', PadL(FmtComma(n^.StandingTroops), 6), ' Fl:', PadL(FmtInt(n^.Fleet), 3),
              ' Cap:', PadL(FmtFx0(n^.Greer.Capital), 4),
              ' Rel:', PadL(FmtSigned(w^.Core.Relations[p^.Id, i]), 4))
    else
      WriteLn('    ', PadR(NationShort(n^.Id), 13), PS(' [CONQUERED]'));
  end;
  Hr('=', 78);
end;

procedure ShowChronicle(w: PWorld);
var
  nd: PNoteNode;
  buf: array[0..24] of PNoteNode;
  skip, idx, cnt, i: Integer;
begin
  WriteLn;
  Hr('=', 78);
  WriteLn(PS('  CHRONICLE OF KALYRIA (newest first, '), w^.Chronicle.Count, PS(' entries)'));
  Hr('-', 78);
  skip := MaxI(0, Integer(w^.Chronicle.Count) - 25);
  nd := w^.Chronicle.Head;
  idx := 0; cnt := 0;
  while nd <> nil do
  begin
    if (idx >= skip) and (cnt < 25) then begin buf[cnt] := nd; Inc(cnt); end;
    nd := nd^.Next;
    Inc(idx);
  end;
  for i := cnt - 1 downto 0 do
    WriteLn('  ', buf[i]^.Text);
  Hr('=', 78);
end;

procedure EnsureSaveDir;
begin
  if Length(gSaveDir) = 0 then gSaveDir := 'saves';
  {$I-} MkDir(gSaveDir); {$I+}
  if IOResult <> 0 then ;
end;

function SaveMenu(w: PWorld): Boolean;
var
  nm, path, err, dflt: string;
begin
  SaveMenu := False;
  EnsureSaveDir;
  dflt := 'KAL' + FmtInt(w^.Core.Year);
  repeat
    nm := Ask(PS('Save filename (blank for ') + dflt + PS(', q to cancel): '));
    if LowerStr(nm) = 'q' then Exit;
    if Length(nm) = 0 then nm := dflt;
    if not CleanSaveName(nm, nm, err) then
    begin
      PrintRes(False, err);
      Continue;
    end;
    path := gSaveDir + '\' + nm;
    {$IFDEF UNIX}
    path := gSaveDir + '/' + nm;
    {$ENDIF}
    if SaveExists(path) then
      if LowerStr(Ask(nm + PS(' already exists. Replace it? (y/n): '))) <> 'y' then Continue;
    if SaveWorldBin(w, path, err) then
    begin
      PrintRes(True, PS('Saved chronicle to ') + path);
      SaveMenu := True;
      Exit;
    end;
    PrintRes(False, err);
  until False;
end;

function LoadMenu: Boolean;
const
  PER_PAGE = 15;
var
  lst: PSaveList;
  i, first: Integer;
  v: LongInt;
  raw, path, err: string;
  w2: PWorld;
begin
  LoadMenu := False;
  EnsureSaveDir;
  New(lst);
  ListSaves(gSaveDir, lst^);
  if lst^.Count = 0 then
  begin
    WriteLn(PS('  No .SAV files found in '), gSaveDir, '.');
    Dispose(lst);
    Exit;
  end;
  first := 0;
  path := '';
  repeat
    WriteLn(PS('  Saved chronicles, newest first ('), lst^.Count, '):');
    for i := first to MinI(first + PER_PAGE, lst^.Count) - 1 do
      WriteLn('    [', i + 1, '] ', lst^.Items[i].Name);
    if lst^.Count > PER_PAGE then
      raw := LowerStr(Ask(PS('Select save (number, m for more, 0 to cancel): ')))
    else
      raw := LowerStr(Ask(PS('Select save (0 to cancel): ')));
    if raw = 'm' then
    begin
      Inc(first, PER_PAGE);
      if first >= lst^.Count then first := 0;
    end
    else
    begin
      if ParseLong(raw, v) and (v >= 1) and (v <= lst^.Count) then
        path := gSaveDir + '\' + lst^.Items[Integer(v) - 1].Name;
      Break;
    end;
  until False;
  Dispose(lst);
  if Length(path) = 0 then Exit;
  w2 := LoadWorldBin(path, err);
  if w2 = nil then
  begin
    PrintRes(False, err);
    Exit;
  end;
  if gWorld <> nil then
  begin
    gWorld^.FreeAll;
    Dispose(gWorld);
  end;
  gWorld := w2;
  PrintRes(True, PS('Loaded ') + path + ' (Year ' + FmtInt(gWorld^.Core.Year) + ').');
  LoadMenu := True;
end;

function SaveOrLoadSubmenu(w: PWorld): Boolean;
var
  ch: string;
begin
  SaveOrLoadSubmenu := False;
  WriteLn(PS('  [1] Save Chronicle   [2] Load Chronicle   [0] Back'));
  ch := LowerStr(Ask(PS('Save/Load choice: ')));
  if ch = '1' then SaveMenu(w)
  else if ch = '2' then SaveOrLoadSubmenu := LoadMenu;
end;

procedure MenuWorks(w: PWorld; p: PNation);
var
  ch, msg: string;
  q: TWorkQuote;
  pts, coin, timb: TFixed;
  k: TWorkKind;
  st: TCapitalStance;
  wf: TWorksFocus;
  pick: Integer;
begin
  repeat
    WriteLn;
    WriteLn(PS('  PUBLIC WORKS & MAINTENANCE (Capital '), FmtFx1(p^.Greer.Capital), ')');
    WriteLn('    Roads: ', FmtFx1(p^.Greer.Works[wkRoads]),
            ' (', NetworkExtentWord(p^.Greer.Works[wkRoads]),
            ') | Canals: ', FmtFx1(p^.Greer.Works[wkCanals]),
            ' | Aqueducts: ', FmtFx1(p^.Greer.Works[wkAqueducts]),
            ' | Harbors: ', FmtFx1(p^.Greer.Works[wkHarbors]));
    WriteLn('    Stance: ', CapStanceName(p^.Policy.CapitalStance),
            ' | Focus: ', WorksFocusName(p^.Policy.WorksFocus));
    QuoteRepairs(p, w, pts, coin, timb);
    WriteLn(PS('  [1] Set Stance (Expand / Maintain / Retrench)'));
    WriteLn(PS('  [2] Set Works Focus (Balanced / Roads / Canals / Aqueducts / Harbors)'));
    WriteLn(PS('  [3] Commission Major Public Work (1/yr)'));
    WriteLn(PS('  [4] Fund Extraordinary Repairs ('), FmtFx0(coin), ' coin -> -', FmtFx1(pts),
            PS(' maint, 1/yr)'));
    WriteLn(PS('  [0] Back'));
    ch := LowerStr(Ask(PS('Works choice: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if gVerbose then
        for st := capExpand to capRetrench do
          WriteLn('    [', Ord(st) + 1, '] ', CapStanceDesc(st));
      pick := PickIdx(PS('  [1] Expand  [2] Maintain  [3] Retrench: '), 3);
      if pick >= 0 then
      begin
        p^.Policy.CapitalStance := TCapitalStance(pick);
        PrintRes(True, PS('Capital stance set to ') + CapStanceName(p^.Policy.CapitalStance));
      end;
    end
    else if ch = '2' then
    begin
      if gVerbose then
        for wf := wfBalanced to wfHarbors do
          WriteLn('    [', Ord(wf) + 1, '] ', WorksFocusDesc(wf, p^.IsCoastal));
      pick := PickIdx(PS('  [1] Balanced  [2] Roads  [3] Canals  [4] Aqueducts  [5] Harbors: '), 5);
      if pick >= 0 then
      begin
        p^.Policy.WorksFocus := TWorksFocus(pick);
        PrintRes(True, PS('Works focus set to ') + WorksFocusName(p^.Policy.WorksFocus));
      end;
    end
    else if ch = '3' then
    begin
      for k := wkRoads to wkHarbors do
      begin
        QuoteCommissionWork(p, w, k, q);
        WriteLn('    [', Ord(k) + 1, '] ', WorkKindName(k), ' (', q.CostText, ') -- ', q.EffectNote);
      end;
      pick := PickIdx(PS('Commission which work (1-4)? '), 4);
      if pick >= 0 then
        PrintRes(CommissionPublicWork(p, w, TWorkKind(pick), msg), msg);
    end
    else if ch = '4' then
      PrintRes(PayForRepairs(p, w, msg), msg);
  until False;
end;

procedure MenuCaptives(w: PWorld; p: PNation);
var
  ch: string;
  hMil, eMil: TTroops;
  hCiv, eCiv, fTot, fEl, fRest, freedK, leftK: TFixed;
  cp: TCaptivePol;
  pick: Integer;
begin
  repeat
    HeldPrisonerCounts(p, hMil, hCiv);
    EligiblePrisonerCounts(p, eMil, eCiv);
    ForeignSlaveCounts(p, fTot, fEl, fRest);
    WriteLn;
    WriteLn(PS('  WAR CAPTIVES & SLAVERY MANAGEMENT (Policy: '),
            CaptivePolName(p^.Policy.CaptivePolicy), ')');
    WriteLn('    Held Prisoners: ', FmtComma(hMil), ' soldiers, ', FmtFx1(hCiv),
            'k civ (Eligible: ', FmtComma(eMil), ' / ', FmtFx1(eCiv), 'k)');
    WriteLn('    Foreign Slaves: ', FmtFx1(fTot), 'k (Restive ', FmtFx1(fRest),
            'k, Eligible ', FmtFx1(fEl), 'k)');
    if gVerbose then
      PWL('    Held prisoners cost coin and grain to guard; enslaving swells servile unrest, while'#10 +
          '    ransoming or freeing eligible captives eases unrest and strengthens the free commons.');
    WriteLn(PS('  [1] Set Captive Policy (Hold / Enslave / Ransom / Release)'));
    WriteLn(PS('  [2] Enslave All Held Prisoners'));
    WriteLn(PS('  [3] Free Eligible Prisoners (held >= 2 yrs)'));
    WriteLn(PS('  [4] Manumit Eligible Foreign Slaves (held >= 3 yrs)'));
    WriteLn(PS('  [0] Back'));
    ch := LowerStr(Ask(PS('Captives choice: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if gVerbose then
        for cp := capHold to capRelease do
          WriteLn('    [', Ord(cp) + 1, '] ', CaptivePolDesc(cp));
      pick := PickIdx(PS('  [1] Hold  [2] Enslave  [3] Ransom  [4] Release: '), 4);
      if pick >= 0 then
      begin
        p^.Policy.CaptivePolicy := TCaptivePol(pick);
        PrintRes(True, PS('Captive policy set to ') + CaptivePolName(p^.Policy.CaptivePolicy));
      end;
    end
    else if ch = '2' then
    begin
      if (hMil = 0) and (hCiv <= 0) then
      begin PrintRes(False, PS('We hold no prisoners.')); Continue; end;
      EnslaveHeldPrisoners(w, p^.Id, hMil, hCiv);
      PrintRes(True, PS('Enslaved ') + FmtComma(hMil) + ' soldiers & ' + FmtFx1(hCiv) + 'k civ.');
    end
    else if ch = '3' then
    begin
      FreeEligiblePrisoners(w, p^.Id, eMil, eCiv, freedK);
      if freedK <= 0 then PrintRes(False, PS('No prisoners have been held the two years needed.'))
      else PrintRes(True, PS('Freed ') + FmtFx1(freedK) + PS('k eligible prisoners into the citizenry.'));
    end
    else if ch = '4' then
    begin
      ManumitForeignSlaves(w, p^.Id, FX_HALF, freedK, leftK);
      if freedK <= 0 then PrintRes(False, PS('No foreign slaves have been held the three years needed.'))
      else PrintRes(True, PS('Manumitted ') + FmtFx1(freedK) + PS('k foreign slaves (') +
               FmtFx1(leftK) + 'k remain).');
    end;
  until False;
end;

procedure MenuDomestic(w: PWorld; p: PNation);
var
  ch, msg: string;
  pick: Integer;
  amt, gCost, sAmt, sProc, sAvg, sEnd: TFixed;
  impT: Boolean;
  gb: TGrainBalance;
  tl: TTaxLevel;
  lp: TLandPolicy;
  sp: TSlaveryPol;
  cp: TCoinPolicy;
begin
  repeat
    gCost := GranaryBuildCost(p, w, impT);
    QuoteGrainSale(p, w, FxI(10), sAmt, sProc, sAvg, sEnd);
    WriteLn;
    WriteLn(PS('  DOMESTIC POLICY & STEWARDSHIP'));
    if gVerbose then
    begin
      EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);
      WriteLn('    Est. Grain/yr: Harvest +', FmtFx1(gb.Harvest), 'k | Trade/Sea ',
              FmtSignedFx1(gb.TradeInflow), 'k - Need ', FmtFx1(gb.TotalNeed), 'k = ',
              FmtSignedFx1(gb.Net), 'k/yr (Stores ', FmtFx0(p^.GrainStores), '/',
              FmtFx0(p^.GranaryCapacity), 'k)');
      if (gb.Net < 0) or (p^.GrainStores < FxI(30)) then
        PWL('    Food levers: Buy Grain [6], Invest in Agri [8], sign Trade Pacts, research Agronomy.')
      else if (p^.GrainStores >= FxMulFrac(p^.GranaryCapacity, 88, 100)) and (gb.Net >= FxI(15)) then
        PWL('    Surplus levers: Sell Excess Grain [6], Build Granaries [7], or shift Land Policy [2].');
    end;
    WriteLn('    Tax: ', TaxName(p^.Policy.TaxLevel),
            ' | Land: ', LandPolName(p^.Policy.LandPolicy),
            ' | Slavery: ', SlaveryName(p^.Policy.SlaveryPolicy),
            ' | Coin: ', CoinPolName(p^.Policy.CoinPolicy));
    WriteLn(PS('  [1] Tax Level            [6] Grain (Buy '), FmtFx2(GrainPrice(p, w)),
            '/k, Sell ', FmtFx2(sAvg), '/k)');
    Write(PS('  [2] Land Policy          [7] Build Granary ('), FmtFx0(gCost), 'c');
    if impT then Write(PS(' imp timber'));
    WriteLn(', ', p^.Granaries, '/12, 1/yr)');
    WriteLn(PS('  [3] Public Works Menu    [8] Invest in Agriculture (50 coin, 1/yr)'));
    WriteLn(PS('  [4] Slavery Policy       [9] Hold Civic Festival (35 coin, 1/yr)'));
    WriteLn(PS('  [5] Coinage Policy       [c] War Captives & Prisoners   [0] Back'));
    ch := LowerStr(Ask(PS('Domestic choice: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if gVerbose then
        for tl := taxLow to taxPunitive do WriteLn('    [', Ord(tl) + 1, '] ', TaxDesc(tl));
      pick := PickIdx(PS('  [1] Low  [2] Moderate  [3] Heavy  [4] Punitive: '), 4);
      if pick >= 0 then begin p^.Policy.TaxLevel := TTaxLevel(pick); PrintRes(True, PS('Tax updated.')); end;
    end
    else if ch = '2' then
    begin
      if gVerbose then
        for lp := landFavorSmall to landUrbanCrafts do
          WriteLn('    [', Ord(lp) + 1, '] ', LandPolDesc(lp));
      pick := PickIdx(PS('  [1] Favor Smallholders  [2] Balanced  [3] Favor Estates  [4] Fallow  [5] Urban Crafts: '), 5);
      if pick >= 0 then
      begin
        p^.Policy.LandPolicy := TLandPolicy(pick);
        PrintRes(True, PS('Land policy updated.'));
      end;
    end
    else if ch = '3' then MenuWorks(w, p)
    else if ch = '4' then
    begin
      if gVerbose then
        for sp := slvStatusQuo to slvExpand do WriteLn('    [', Ord(sp) + 1, '] ', SlaveryDesc(sp));
      pick := PickIdx(PS('  [1] Status Quo  [2] Curb / Manumit  [3] Expand Slavery: '), 3);
      if pick >= 0 then
      begin
        p^.Policy.SlaveryPolicy := TSlaveryPol(pick);
        PrintRes(True, PS('Slavery policy updated.'));
      end;
    end
    else if ch = '5' then
    begin
      if gVerbose then
        for cp := coinSound to coinHeavyDebase do
          WriteLn('    [', Ord(cp) + 1, '] ', CoinPolDesc(cp));
      pick := PickIdx(PS('  [1] Sound Coin  [2] Mild Debasement  [3] Heavy Debasement: '), 3);
      if pick >= 0 then
      begin
        p^.Policy.CoinPolicy := TCoinPolicy(pick);
        PrintRes(True, PS('Coinage policy updated.'));
      end;
    end
    else if ch = '6' then
    begin
      ch := LowerStr(Ask(PS('  [1] Buy Grain  [2] Sell Grain: ')));
      if ch = '1' then
      begin
        if ParseFixed(Ask(PS('Buy how many thousand (e.g. 20)? ')), amt) then
          PrintRes(BuyGrain(p, w, amt, msg), msg);
      end
      else if ch = '2' then
      begin
        if ParseFixed(Ask(PS('Sell how many thousand (e.g. 20)? ')), amt) then
          PrintRes(SellGrain(p, w, amt, msg), msg);
      end;
    end
    else if ch = '7' then PrintRes(BuildGranaries(p, w, msg), msg)
    else if ch = '8' then PrintRes(InvestInAgri(p, w, msg), msg)
    else if ch = '9' then PrintRes(HoldFestival(p, w, msg), msg)
    else if ch = 'c' then MenuCaptives(w, p);
  until False;
end;

procedure MenuTech(p: PNation);
var
  ch: string;
  pick: Integer;
  pt: TTechPatron;
begin
  repeat
    WriteLn;
    WriteLn(PS('  TECHNOLOGY & INVENTION PATRONAGE'));
    WriteLn('    Agronomy Lv.', p^.Tech.Agronomy, ' (', FmtFx0(p^.Tech.AgronomyProg), ')',
            ' | Mechanics Lv.', p^.Tech.Mechanics, ' (', FmtFx0(p^.Tech.MechanicsProg), ')');
    WriteLn('    Civic    Lv.', p^.Tech.Civic, ' (', FmtFx0(p^.Tech.CivicProg), ')',
            ' | Philosophy Lv.', p^.Tech.Philosophy, ' (', FmtFx0(p^.Tech.PhilosophyProg), ')');
    WriteLn('    Focus: ', TechFocusName(p^.Tech.Focus),
            ' | Patronage: ', PatronName(p^.Policy.TechPatronage),
            ' (', FmtFx0(PatronageCost(p)), ' coin/yr)');
    if gVerbose then
      PWL('    Agronomy lifts harvests & soil; Mechanics unlocks chariots & aids works; Civic eases'#10 +
          '    complexity maintenance; Philosophy & medicine curb plagues and camp fever.');
    WriteLn(PS('  [1] Set Research Focus   [2] Set Patronage Level   [0] Back'));
    ch := LowerStr(Ask(PS('Tech choice: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      pick := PickIdx(PS('  [1] None  [2] Agronomy  [3] Mechanics  [4] Civic  [5] Philosophy: '), 5);
      if pick >= 0 then begin p^.Tech.Focus := TTechFocus(pick); PrintRes(True, PS('Focus updated.')); end;
    end
    else if ch = '2' then
    begin
      if gVerbose then
        for pt := patNone to patGenerous do WriteLn('    [', Ord(pt) + 1, '] ', PatronDesc(pt));
      pick := PickIdx(PS('  [1] None (0)  [2] Modest (16/yr)  [3] Generous (38/yr): '), 3);
      if pick >= 0 then
      begin
        p^.Policy.TechPatronage := TTechPatron(pick);
        PrintRes(True, PS('Patronage updated.'));
      end;
    end;
  until False;
end;

procedure MenuReligion(w: PWorld; p: PNation);
var
  ch, msg: string;
  pick, i: Integer;
  tCost: TFixed;
  impT: Boolean;
  rp: TReligPolicy;
  rng: TRNG;
begin
  repeat
    tCost := TempleProjectCost(p, w, impT);
    WriteLn;
    WriteLn(PS('  RELIGION, TEMPLES & PRIESTHOOD'));
    WriteLn('    State Faith: ', RelName(p^.Religion.StateRel));
    if gVerbose then PrintRelDesc(p^.Religion.StateRel);
    WriteLn('    Breakdown:   ', FormatFaithSummary(p^.Religion));
    WriteLn('    Priesthood:  ', p^.Religion.PriesthoodName,
            ' (Inf ', FmtFx0(p^.Religion.Influence), ', Sat ', FmtFx0(p^.Religion.Satisfaction), ')');
    WriteLn('    Temples:     Network ', FmtFx0(p^.Religion.Network),
            ', Great Temples ', p^.Religion.GreatTemples,
            ', Wealth ', FmtFx0(p^.Religion.Wealth),
            ' | Policy: ', ReligPolName(p^.Religion.Policy));
    if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
      WriteLn(PS('    PENDING PETITION: '), p^.Religion.Pending.Title, ' -- ',
              p^.Religion.Pending.Desc)
    else if (tfHasPending in p^.Religion.Flags) and p^.Religion.Pending.Accepted then
      WriteLn(PS('    SWORN VOW: Campaign against '), NationShort(p^.Religion.Pending.TargetNat),
              ' (', Pluralize(p^.Religion.Pending.YearsLeft, 'year left)', 'years left)'));
    WriteLn(PS('  [1] Set Religious Policy      [5] Domestic Missionary Effort (40 coin)'));
    WriteLn(PS('  [2] Donate to Temples (40)    [6] Answer Priesthood Petition'));
    Write(PS('  [3] Sponsor Great Temple ('), FmtFx0(tCost));
    if impT then Write(PS(' imp'));
    WriteLn(PS(') [7] Adopt New State Religion'));
    WriteLn(PS('  [4] Hold Sacred Rites (30)    [0] Back'));
    ch := LowerStr(Ask(PS('Religion choice: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if gVerbose then
        for rp := rpPatronize to rpRestrain do
          WriteLn('    [', Ord(rp) + 1, '] ', ReligPolDesc(rp));
      pick := PickIdx(PS('  [1] Patronize  [2] Balanced  [3] Restrain: '), 3);
      if pick >= 0 then PrintRes(SetReligiousPolicy(p, TReligPolicy(pick), msg), msg);
    end
    else if ch = '2' then PrintRes(DonateToTemples(p, w, msg), msg)
    else if ch = '3' then PrintRes(SponsorTempleProject(p, w, msg), msg)
    else if ch = '4' then PrintRes(HoldSacredRites(p, w, msg), msg)
    else if ch = '5' then
    begin
      rng.Seed(w^.Core.RNGSeed xor LongInt(w^.Core.Year) * 997);
      PrintRes(MissionaryEffort(p, w, rng, msg), msg);
    end
    else if ch = '6' then
    begin
      if not (tfHasPending in p^.Religion.Flags) then PrintRes(False, PS('No pending petition.'))
      else if p^.Religion.Pending.Accepted then
        PrintRes(False, PS('Already sworn against ') + NationShort(p^.Religion.Pending.TargetNat) + '.')
      else
      begin
        ch := LowerStr(Ask(PS('Accept priesthood petition? (y/n, or Enter to decide later): ')));
        if (ch = 'y') or (ch = 'n') then PrintRes(AnswerRelRequest(p, w, ch = 'y', msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      for i := 0 to RELIGION_COUNT - 1 do
      begin
        WriteLn('    [', i + 1, '] ', RelShort(TReligionId(i)), ' (',
                FmtFx0(FxMulI(p^.Religion.FaithShares[i], 100)), '%)');
        if gVerbose then PrintRelDesc(TReligionId(i));
      end;
      pick := PickIdx(PS('Adopt which faith (1-7)? '), RELIGION_COUNT);
      if pick >= 0 then
      begin
        if (pick = p^.Religion.StateRel) or (p^.Religion.FaithShares[pick] < FxPct(15)) or
           (LowerStr(Ask(PS('Adopt ') + RelShort(TReligionId(pick)) + PS(' (-12 Stability)? (y/n): '))) = 'y') then
          PrintRes(AdoptStateReligion(p, w, TReligionId(pick), msg), msg);
      end;
    end;
  until False;
end;

end.
