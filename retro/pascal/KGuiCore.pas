{$I KDefs.inc}
unit KGuiCore;

{ Persistent 320x200 graphical UI framework (Tandy 1000 / PCjr / EGA / CGA4).
  Mirrors the Go web UI: top status bar, art frieze band, interactive lower
  pane, full-page paginated reader, live interactive map, title & setup. }

interface

uses Dos, KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KSave, KGfx, KSound, KCliBase;

const
  GUI_ART_NONE = 65535;
  GUI_PANE_Y   = 118;
  GUI_FOOT_Y   = 189;
  GUI_COLS     = 51;

var
  gGuiLastArt: Word;
  gGuiPageRow: Integer;
  gGuiPageTitle: string[52];

procedure GuiResetArtCache;
function GuiCityArtId(p: PNation): Word;
function GuiBarBgCol: Byte;
procedure GuiTopBar(w: PWorld; p: PNation);
procedure GuiTitleBar(const title: string);
procedure GuiFootBar(const hints: string);
procedure GuiPaneClear;
procedure GuiFullClear;
procedure GuiDrawScene(artId: Word; w: PWorld; p: PNation);
procedure GuiToast(ok: Boolean; const msg: string);

function GuiReadChoice: Char;
function GuiPromptStr(const prompt, defVal: string; var outS: string): Boolean;
function GuiPromptNum(const prompt: string; var val: LongInt): Boolean;
function GuiPromptFx(const prompt: string; var val: TFixed): Boolean;
function GuiConfirm(const prompt: string): Boolean;

procedure GuiPageBegin(const title: string; w: PWorld; p: PNation);
procedure GuiPageLn(const s: string; col: Byte);
procedure GuiPageWrap(const s: string; col: Byte);
procedure GuiPageEnd(const footMsg: string);

procedure GuiShowMap(w: PWorld; var envoyNat: TNationId);
function GuiTitleMenu: Char;
function GuiSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
procedure GuiSaveMenu(w: PWorld);
function GuiLoadMenu: Boolean;
function GuiSaveLoadModal(w: PWorld): Boolean;

implementation

const
  MapNatCol: array[0..6] of Byte = (11, 12, 7, 14, 13, 10, 6);
  MapTag: array[0..6] of string[3] = ('THA', 'ORE', 'KRA', 'ARD', 'QAR', 'VEL', 'SOL');

procedure GuiResetArtCache;
begin
  gGuiLastArt := GUI_ART_NONE;
end;

function GuiCityArtId(p: PNation): Word;
begin
  if p = nil then GuiCityArtId := GFX_TITLE
  else if p^.Greer.CollapseStage >= 3 then GuiCityArtId := GFX_CITY_RUIN + Word(p^.Id)
  else GuiCityArtId := GFX_CITY_GOOD + Word(p^.Id);
end;

function GuiBarBgCol: Byte;
begin
  if gGfxMode = GFX_CGA4 then GuiBarBgCol := 0 else GuiBarBgCol := 1;
end;

procedure GuiTopBar(w: PWorld; p: PNation);
var
  s: string;
  col: Byte;
begin
  GfxFillRect(0, 0, 319, 8, GuiBarBgCol);
  GfxHLine(0, 319, 9, 14);
  if (w = nil) or (p = nil) then
  begin
    GfxText57Center(1, 'KALYRIA: CHRONICLES OF THE LONG DESCENT', 14);
    Exit;
  end;
  s := 'Yr ' + FmtInt(w^.Core.Year) + ' ' + UpperStr(NationShort(p^.Id)) +
       ' | ' + FmtFx0(p^.Treasury) + 'c | Gr ' + FmtFx0(p^.GrainStores) +
       'k | Stb ' + FmtFx0(p^.Stability) + ' | ' + FmtComma(p^.StandingTroops);
  if p^.Greer.CollapseStage >= 2 then col := 12
  else if (p^.GrainStores < FxI(30)) or (p^.Treasury < FxI(40)) then col := 14
  else col := 15;
  GfxText57(4, 1, Copy(s, 1, 52), col);
end;

procedure GuiTitleBar(const title: string);
begin
  GfxFillRect(0, 0, 319, 8, GuiBarBgCol);
  GfxHLine(0, 319, 9, 14);
  GfxText57Center(1, Copy(title, 1, 52), 14);
end;

procedure GuiFootBar(const hints: string);
begin
  GfxHLine(0, 319, 188, 14);
  GfxFillRect(0, 189, 319, 199, GuiBarBgCol);
  GfxText57Center(191, Copy(hints, 1, 52), 14);
end;

procedure GuiPaneClear;
begin
  GfxHLine(0, 319, 116, 14);
  GfxFillRect(0, 117, 319, 187, 0);
end;

procedure GuiFullClear;
begin
  gGuiLastArt := GUI_ART_NONE;
  GfxFillRect(0, 10, 319, 187, 0);
end;

procedure GuiDrawScene(artId: Word; w: PWorld; p: PNation);
begin
  GuiTopBar(w, p);
  if gGuiLastArt <> artId then
  begin
    GfxDrawArt(artId, 10);
    gGuiLastArt := artId;
  end;
  GuiPaneClear;
end;

procedure GuiToast(ok: Boolean; const msg: string);
var
  col: Byte;
  tag: string[4];
begin
  GfxFillRect(0, 178, 319, 187, 0);
  if ok then begin col := 10; tag := 'OK: '; end
  else begin col := 12; tag := '!!: '; end;
  GfxText57(4, 179, Copy(tag + msg, 1, 52), col);
end;

function GuiReadChoice: Char;
var
  ext: Boolean;
  ch: Char;
begin
  ch := GfxReadKey(ext);
  if ext then GuiReadChoice := #0
  else if (ch >= 'A') and (ch <= 'Z') then GuiReadChoice := Chr(Ord(ch) + 32)
  else GuiReadChoice := ch;
end;

function GuiPromptStr(const prompt, defVal: string; var outS: string): Boolean;
var
  s: string;
  ch: Char;
  ext: Boolean;
begin
  GuiPromptStr := False;
  s := defVal;
  repeat
    GfxFillRect(14, 144, 305, 184, GuiBarBgCol);
    GfxDrawBox(14, 144, 305, 184, 14);
    GfxText57(20, 150, Copy(prompt, 1, 46), 14);
    GfxFillRect(20, 161, 299, 171, 0);
    GfxText57(23, 163, Copy(s + '_', 1, 45), 15);
    GfxText57(20, 174, '[Enter] Accept   [Esc] Cancel', 11);
    ch := GfxReadKey(ext);
    if ext then Continue;
    if ch = #27 then Exit
    else if ch = #13 then
    begin
      outS := TrimStr(s);
      GuiPromptStr := True;
      Exit;
    end
    else if ch = #8 then
    begin
      if Length(s) > 0 then Delete(s, Length(s), 1);
    end
    else if (ch >= ' ') and (ch <= '~') and (Length(s) < 40) then
      s := s + ch;
  until False;
end;

function GuiPromptNum(const prompt: string; var val: LongInt): Boolean;
var
  s: string;
begin
  GuiPromptNum := False;
  if not GuiPromptStr(prompt, '', s) then Exit;
  GuiPromptNum := ParseLong(s, val);
end;

function GuiPromptFx(const prompt: string; var val: TFixed): Boolean;
var
  s: string;
begin
  GuiPromptFx := False;
  if not GuiPromptStr(prompt, '', s) then Exit;
  GuiPromptFx := ParseFixed(s, val);
end;

function GuiConfirm(const prompt: string): Boolean;
var
  ch: Char;
begin
  GfxFillRect(14, 150, 305, 184, GuiBarBgCol);
  GfxDrawBox(14, 150, 305, 184, 14);
  GfxText57Center(157, Copy(prompt, 1, 46), 14);
  GfxText57Center(170, '[Y] Yes    [N] No', 15);
  repeat
    ch := GuiReadChoice;
    if ch = 'y' then begin GuiConfirm := True; Exit; end;
    if (ch = 'n') or (ch = 'q') or (ch = #27) or (ch = #13) then begin GuiConfirm := False; Exit; end;
  until False;
end;

{ ---- Paginated Full-Page Text Reader (21 lines x 51 chars) ---- }

procedure GuiPageWaitMore;
var
  ch: Char;
begin
  GuiFootBar('[Space/Enter] Next Page    [Esc] Close');
  ch := GuiReadChoice;
  GuiFullClear;
  gGuiPageRow := 0;
  if ch = #27 then gGuiPageRow := -99;
end;

procedure GuiPageBegin(const title: string; w: PWorld; p: PNation);
begin
  gGuiPageTitle := Copy(title, 1, 52);
  if (w <> nil) and (p <> nil) then GuiTopBar(w, p)
  else GuiTitleBar(gGuiPageTitle);
  GuiFullClear;
  GfxText57(4, 12, gGuiPageTitle, 14);
  GfxHLine(4, 315, 20, 6);
  gGuiPageRow := 1;
end;

procedure GuiPageLn(const s: string; col: Byte);
begin
  if gGuiPageRow < 0 then Exit;
  if gGuiPageRow >= 21 then
  begin
    GuiPageWaitMore;
    if gGuiPageRow < 0 then Exit;
    GfxText57(4, 12, gGuiPageTitle + ' (cont.)', 14);
    GfxHLine(4, 315, 20, 6);
    gGuiPageRow := 1;
  end;
  GfxText57(4, 14 + gGuiPageRow * 8, Copy(s, 1, GUI_COLS), col);
  Inc(gGuiPageRow);
end;

procedure GuiPageWrap(const s: string; col: Byte);
var
  p, n, take, sp: Integer;
  ln: string;
begin
  if gGuiPageRow < 0 then Exit;
  p := 1;
  n := Length(s);
  while p <= n do
  begin
    while (p <= n) and (s[p] = ' ') do Inc(p);
    if p > n then Break;
    if p + GUI_COLS - 1 >= n then
    begin
      ln := Copy(s, p, n - p + 1);
      p := n + 1;
    end
    else
    begin
      take := GUI_COLS;
      sp := 0;
      while (take > 0) and (s[p + take] <> ' ') do Dec(take);
      if (take > 0) and (s[p + take] = ' ') then sp := take;
      if sp > 0 then begin ln := Copy(s, p, sp); p := p + sp + 1; end
      else begin ln := Copy(s, p, GUI_COLS); p := p + GUI_COLS; end;
    end;
    GuiPageLn(ln, col);
    if gGuiPageRow < 0 then Exit;
  end;
end;

procedure GuiPageEnd(const footMsg: string);
var
  ch: Char;
begin
  if gGuiPageRow < 0 then Exit;
  if Length(footMsg) > 0 then GuiFootBar(footMsg)
  else GuiFootBar('[Any key] Continue');
  ch := GuiReadChoice;
  if ch = #0 then ;
end;

{ ---- Interactive Live Dynamic Map Screen ---- }

procedure GuiShowMap(w: PWorld; var envoyNat: TNationId);
var
  sel: TNationId;
  ch: Char;
  ext: Boolean;
  i, x: Integer;
  n: PNation;
  info, st: string;
begin
  envoyNat := NAT_NONE;
  gGuiLastArt := GUI_ART_NONE;
  if w <> nil then sel := w^.Core.PlayerId else sel := NAT_THALASSOS;
  repeat
    GfxDrawMap(w, 0, sel);
    GfxFillRect(0, 160, 319, 199, 0);
    GfxHLine(0, 319, 160, 14);
    x := 6;
    for i := 0 to 6 do
    begin
      GfxFillRect(x, 162, x + 5, 167, MapNatCol[i]);
      if i = sel then GfxDrawBox(x - 1, 161, x + 6, 168, 14);
      GfxText57(x + 8, 162, FmtInt(i + 1) + MapTag[i], 15);
      Inc(x, 45);
    end;
    if (w <> nil) and (sel >= 0) then
    begin
      n := w^.Nations[sel];
      if not n^.IsAlive then
        info := NationShort(sel) + ': CONQUERED by ' + NationShort(n^.ConqueredBy)
      else
      begin
        st := '';
        if sel = w^.Core.PlayerId then st := ' [YOU]'
        else
        begin
          if w^.AtWar(w^.Core.PlayerId, sel) then st := st + ' WAR';
          if w^.IsAllied(w^.Core.PlayerId, sel) then st := st + ' ALLY';
          if w^.HasTrade(w^.Core.PlayerId, sel) then st := st + ' TRD';
        end;
        info := NationShort(sel) + ' Pr:' + FmtInt(n^.Provinces) +
                ' Pop:' + FmtPopK(n^.TotalPop) + ' Arm:' + FmtComma(n^.StandingTroops) + st;
      end;
      GfxText57(4, 171, Copy(info, 1, 52), 14);
      if (sel <> w^.Core.PlayerId) and n^.IsAlive then
        GfxText57(4, 180, 'Rel:' + FmtSigned(w^.Core.Relations[w^.Core.PlayerId, sel]) +
                  ' | Cap:' + FmtFx0(n^.Greer.Capital) + ' | [E] Send Envoys', 11)
      else
        GfxText57(4, 180, 'Yr ' + FmtInt(w^.Core.Year) + ' | Climate: ' +
                  ClimateName(w^.Core.ClimatePhase) + ' | Campaigns: ' + FmtInt(w^.CampCount), 11);
    end
    else
    begin
      GfxText57Center(171, NationName(sel) + ' (' + NationCapital(sel) + ')', 14);
      GfxText57Center(180, 'The Continent of Kalyria & Gulf of Saron', 11);
    end;
    GuiFootBar('[1-7/<- ->] Realm  [E] Envoys  [Esc/Space] Back');

    ch := GfxReadKey(ext);
    if ext then
    begin
      if ch = #75 then sel := (sel + NATION_COUNT - 1) mod NATION_COUNT
      else if ch = #77 then sel := (sel + 1) mod NATION_COUNT;
      Continue;
    end;
    if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
    if (ch >= '1') and (ch <= '7') then sel := TNationId(Ord(ch) - Ord('1'))
    else if (ch = 'e') and (w <> nil) and (sel <> w^.Core.PlayerId) and w^.Nations[sel]^.IsAlive then
    begin
      envoyNat := sel;
      Exit;
    end
    else if (ch = #27) or (ch = ' ') or (ch = #13) or (ch = 'm') or (ch = 'q') then Exit;
  until False;
end;

{ ---- Title Screen ---- }

function GuiTitleMenu: Char;
var
  ch: Char;
begin
  gGuiLastArt := GUI_ART_NONE;
  GfxClear(0);
  GfxDrawArt(GFX_TITLE, 2);
  GfxDrawBox(2, 117, 317, 187, 6);
  GfxDrawBox(4, 119, 315, 185, 14);
  GfxText88Center(123, 'KALYRIA: THE LONG DESCENT', 14);
  GfxText57(12, 136, '[1] Begin New Chronicle', 15);
  GfxText57(168, 136, '[2] Load Chronicle', 15);
  GfxText57(12, 146, '[3] Reference Map', 15);
  GfxText57(168, 146, '[V] Text: ' + TextModeLabel, 11);
  GfxText57(12, 156, '[G] Video: ' + Copy(GfxModeName(gGfxMode), 1, 30), 11);
  GfxText57(12, 166, '[S] Sound: ' + Copy(SndModeName(gSndMode), 1, 20), 11);
  GfxText57(242, 166, '[Q] Quit', 12);
  GuiFootBar('1981-1985 DOS Edition  |  Press highlighted key');
  ch := GuiReadChoice;
  GuiTitleMenu := ch;
end;

{ ---- New Game Setup: Interactive Civ Carousel + Doctrine Picker ---- }

function GuiSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
var
  selNat: TNationId;
  selDoc, natDoc: TDoctrineId;
  tmpN: PNation;
  ch: Char;
  ext: Boolean;
  used: Integer;
  hr_, mn_, sc_, hs_: Word;
  seed: LongInt;
  dummyEnv: TNationId;
begin
  GuiSetupNewGame := False;
  selNat := NAT_THALASSOS;
  New(tmpN);
  gGuiLastArt := GUI_ART_NONE;

  { Step 1: Browse the 7 civilizations with live City Panoramas }
  repeat
    InitSingleNation(selNat, tmpN);
    GuiTitleBar('CHOOSE CIVILIZATION (' + FmtInt(selNat + 1) + '/7): ' + UpperStr(NationShort(selNat)));
    if gGuiLastArt <> GFX_CITY_GOOD + Word(selNat) then
    begin
      GfxDrawArt(GFX_CITY_GOOD + Word(selNat), 10);
      gGuiLastArt := GFX_CITY_GOOD + Word(selNat);
    end;
    GuiPaneClear;
    GfxText57(4, 119, NationName(selNat) + ' -- ' + NationCapital(selNat), 14);
    GfxText57(4, 128, 'Prov:' + FmtInt(tmpN^.Provinces) + '  Pop:' + FmtPopK(tmpN^.TotalPop) +
              '  Soil:' + FmtFx0(tmpN^.Greer.SoilFertility) + '  Cap:' + FmtFx0(tmpN^.Greer.Capital), 15);
    GfxText57(4, 137, 'Native Doctrine: ' + DocName(tmpN^.Doctrine) +
              ' (' + NationCurrency(selNat) + ')', 11);
    GfxWrapText(4, 148, GUI_COLS, 4, NationSocietyDesc(selNat), 7, used);
    GuiFootBar('[<-/-> 1-7] Browse  [M] Map  [Enter] Pick  [Esc] Back');

    ch := GfxReadKey(ext);
    if ext then
    begin
      if ch = #75 then selNat := (selNat + NATION_COUNT - 1) mod NATION_COUNT
      else if ch = #77 then selNat := (selNat + 1) mod NATION_COUNT;
      Continue;
    end;
    if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
    if (ch >= '1') and (ch <= '7') then selNat := TNationId(Ord(ch) - Ord('1'))
    else if ch = 'm' then GuiShowMap(nil, dummyEnv)
    else if ch = #27 then begin Dispose(tmpN); Exit; end
    else if (ch = #13) or (ch = ' ') then Break;
  until False;

  InitSingleNation(selNat, tmpN);
  natDoc := tmpN^.Doctrine;
  selDoc := natDoc;
  Dispose(tmpN);

  { Step 2: Choose Military Doctrine }
  gGuiLastArt := GUI_ART_NONE;
  repeat
    GuiTitleBar('MILITARY DOCTRINE FOR ' + UpperStr(NationShort(selNat)) +
                ' (' + FmtInt(selDoc + 1) + '/7)');
    if gGuiLastArt <> GFX_SC_MUSTER then
    begin
      GfxDrawArt(GFX_SC_MUSTER, 10);
      gGuiLastArt := GFX_SC_MUSTER;
    end;
    GuiPaneClear;
    if selDoc = natDoc then
      GfxText57(4, 119, DocName(selDoc) + '  [NATIVE TRADITION]', 14)
    else
      GfxText57(4, 119, DocName(selDoc), 14);
    GfxText57(4, 129, 'Org: ' + Copy(DocOrg(selDoc), 1, 46), 15);
    GfxWrapText(4, 139, GUI_COLS, 2, '+ ' + DocStrengths(selDoc), 10, used);
    GfxWrapText(4, 157, GUI_COLS, 2, '- ' + DocWeaknesses(selDoc), 12, used);
    GuiFootBar('[<-/-> 1-7] Browse  [Enter] Begin Rule  [Esc] Back');

    ch := GfxReadKey(ext);
    if ext then
    begin
      if ch = #75 then selDoc := (selDoc + DOCTRINE_COUNT - 1) mod DOCTRINE_COUNT
      else if ch = #77 then selDoc := (selDoc + 1) mod DOCTRINE_COUNT;
      Continue;
    end;
    if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
    if (ch >= '1') and (ch <= '7') then selDoc := TDoctrineId(Ord(ch) - Ord('1'))
    else if ch = #27 then Exit
    else if (ch = #13) or (ch = ' ') then Break;
  until False;

  if hasSeed then seed := fixedSeed
  else
  begin
    GetTime(hr_, mn_, sc_, hs_);
    seed := 100 + LongInt(hr_) * 3600 + LongInt(mn_) * 60 + LongInt(sc_) * 100 + hs_;
  end;
  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); end;
  gWorld := CreateNewWorld(selNat, selDoc, seed, 50);
  SfxNewYear;
  GuiSetupNewGame := True;
end;

{ ---- Save & Load Graphical Modals ---- }

procedure GuiEnsureSaveDir;
begin
  if Length(gSaveDir) = 0 then gSaveDir := 'saves';
  {$I-} MkDir(gSaveDir); {$I+}
  if IOResult <> 0 then ;
end;

procedure GuiSaveMenu(w: PWorld);
var
  nm, path, err: string;
begin
  GuiEnsureSaveDir;
  if not GuiPromptStr('Save filename (e.g. KAL1.SAV):', 'KAL' + FmtInt(w^.Core.Year) + '.SAV', nm) then Exit;
  if Length(nm) = 0 then nm := 'KAL' + FmtInt(w^.Core.Year) + '.SAV';
  if Pos('.', nm) = 0 then nm := nm + '.SAV';
  path := gSaveDir + '\' + nm;
  if SaveWorldBin(w, path, err) then GuiToast(True, 'Saved to ' + path)
  else GuiToast(False, err);
end;

function GuiLoadMenu: Boolean;
var
  sr: SearchRec;
  files: array[0..8] of string[20];
  cnt, i: Integer;
  ch: Char;
  path, err: string;
  w2: PWorld;
begin
  GuiLoadMenu := False;
  GuiEnsureSaveDir;
  cnt := 0;
  FindFirst(gSaveDir + '\*.SAV', AnyFile, sr);
  while (DosError = 0) and (cnt < 9) do
  begin
    files[cnt] := sr.Name;
    Inc(cnt);
    FindNext(sr);
  end;
  GuiTitleBar('LOAD SAVED CHRONICLE');
  GuiFullClear;
  if cnt = 0 then
  begin
    GfxText57Center(90, 'No .SAV files found in ' + gSaveDir, 12);
    GuiFootBar('[Any key] Back');
    ch := GuiReadChoice;
    if ch = #0 then ;
    Exit;
  end;
  GfxText57(16, 20, 'Select a saved chronicle to resume:', 14);
  for i := 0 to cnt - 1 do
    GfxText57(24, 34 + i * 10, '[' + FmtInt(i + 1) + ']  ' + files[i], 15);
  GuiFootBar('[1-' + FmtInt(cnt) + '] Load    [Esc] Cancel');
  repeat
    ch := GuiReadChoice;
    if (ch = #27) or (ch = '0') or (ch = 'q') then Exit;
    if (ch >= '1') and (Ord(ch) - Ord('1') < cnt) then
    begin
      path := gSaveDir + '\' + files[Ord(ch) - Ord('1')];
      w2 := LoadWorldBin(path, err);
      if w2 = nil then
      begin
        GuiToast(False, err);
        Continue;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); end;
      gWorld := w2;
      GuiLoadMenu := True;
      Exit;
    end;
  until False;
end;

function GuiSaveLoadModal(w: PWorld): Boolean;
var
  ch: Char;
begin
  GuiSaveLoadModal := False;
  GfxFillRect(30, 146, 289, 184, GuiBarBgCol);
  GfxDrawBox(30, 146, 289, 184, 14);
  GfxText57Center(153, 'SAVE / LOAD CHRONICLE', 14);
  GfxText57Center(166, '[1] Save Game   [2] Load Game   [Esc] Back', 15);
  ch := GuiReadChoice;
  if ch = '1' then GuiSaveMenu(w)
  else if ch = '2' then GuiSaveLoadModal := GuiLoadMenu;
end;

end.
