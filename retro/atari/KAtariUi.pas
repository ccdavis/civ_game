{$I KDefs.inc}
unit KAtariUi;

{ High-level 80-column Med-Res (640px) + 32-Color Split-Band Timer-B UI framework
  for Atari ST / STE Kalyria. Full spatial arrow-key + hotkey navigation! }

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KSave, KAtariGfx, KSound;

const
  ST_ART_NONE    = 65535;
  ST_ART_SUNDIAL = 65534;
  ST_COLS        = 78;
  MAX_ST_ITEMS   = 14;

type
  TStMenuItem = record
    X, Y, W, H: Integer;
    HotKey: Char;
    Text: string[78];
    FgCol: Byte;
    Framed: Boolean;
  end;

  TStMenu = record
    Count: Integer;
    Sel: Integer;
    Cols: Integer;
    Items: array[0..MAX_ST_ITEMS - 1] of TStMenuItem;
  end;

var
  gWorld: PWorld;
  gSaveDir: string[64];
  gStLastArt: Word;
  gStPageRow: Integer;
  gStPageTitle: string[76];

procedure StResetArtCache;
function StCityArtId(p: PNation): Word;
procedure StTopBar(w: PWorld; p: PNation);
procedure StTitleBar(const title: string);
procedure StFootBar(const hints: string);
procedure StPaneClear;
procedure StDrawScene(artId: Word; w: PWorld; p: PNation);
procedure StToast(ok: Boolean; const msg: string);
procedure StNotice(ok: Boolean; const msg: string);
procedure StReport(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);

procedure StMenuInit(var m: TStMenu; cols: Integer; initSel: Integer);
procedure StMenuAdd(var m: TStMenu; x, y, w: Integer; key: Char;
                    const txt: string; fg: Byte);
procedure StMenuAddBtn(var m: TStMenu; x, y, w: Integer; key: Char;
                       const txt: string; fg: Byte);
procedure StMenuDrawItem(const m: TStMenu; idx: Integer; hi: Boolean);
procedure StMenuDrawAll(const m: TStMenu);
function StMenuRun(var m: TStMenu; const extraKeys: string): Char;

function StReadChoice: Char;
function StPromptStr(const prompt, defVal: string; var outS: string): Boolean;
function StPromptNum(const prompt: string; var val: LongInt): Boolean;
function StPromptFx(const prompt: string; var val: TFixed): Boolean;
function StAsk(const prompt: string; defaultNo, canEsc: Boolean): Char;
function StConfirm(const prompt: string): Boolean;

procedure StPageBegin(const title: string; w: PWorld; p: PNation);
procedure StPageLn(const s: string; col: Byte);
procedure StPageWrap(const s: string; col: Byte);
procedure StPageEnd(const footMsg: string);

function StShowMap(w: PWorld; inCamp: Boolean; var envoyNat: TNationId): Char;
function StTitleMenu(var sel: Integer): Char;
function StSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
function StSaveMenu(w: PWorld): Boolean;
function StLeaveGame(w: PWorld): Boolean;
function StLoadMenu: Boolean;
function StSaveLoadModal(w: PWorld): Boolean;
procedure StDrawSundial(w: PWorld; p: PNation; season: Byte; const stageText: string);

implementation

const
  { Atari ST/STE 16-color map palette nation slots 9..15 }
  MapNatCol: array[0..6] of Byte = (9, 10, 11, 12, 13, 14, 15);
  MapTag: array[0..6] of string[3] = ('THA', 'ORE', 'KRA', 'ARD', 'QAR', 'VEL', 'SOL');

function SaveFullPath(const fn: string): string;
begin
  if (Length(gSaveDir) = 0) or (gSaveDir = '.') then SaveFullPath := fn
  else if (gSaveDir[Length(gSaveDir)] = '\') or (gSaveDir[Length(gSaveDir)] = '/') or
          (gSaveDir[Length(gSaveDir)] = ':') then
    SaveFullPath := gSaveDir + fn
  else
    SaveFullPath := gSaveDir + '\' + fn;
end;

procedure StResetArtCache;
begin
  gStLastArt := ST_ART_NONE;
end;

function StCityArtId(p: PNation): Word;
begin
  if p = nil then StCityArtId := GFX_TITLE
  else if p^.Greer.CollapseStage >= 3 then StCityArtId := GFX_CITY_RUIN + Word(p^.Id)
  else StCityArtId := GFX_CITY_GOOD + Word(p^.Id);
end;

procedure StTopBar(w: PWorld; p: PNation);
var
  s: string;
  col: Byte;
begin
  UiFillRect(0, 0, UI_W - 1, 8, COL_BG);
  UiHLine(0, UI_W - 1, 9, COL_GOLD);
  if (w = nil) or (p = nil) then
  begin
    UiTextCenter(1, 'KALYRIA: CHRONICLES OF THE LONG DESCENT  (Atari ST/STE 32-Color Split)', COL_GOLD);
    Exit;
  end;
  s := 'YEAR ' + FmtInt(w^.Core.Year) + '  |  ' + UpperStr(NationShort(p^.Id)) +
       '  |  Gold:' + FmtFx0(p^.Treasury) + '  Grain:' + FmtFx0(p^.GrainStores) +
       'k  Army:' + FmtComma(p^.StandingTroops) + '  Stab:' + FmtFx0(p^.Stability) +
       '  Prov:' + FmtInt(p^.Provinces);
  if (p^.Greer.CollapseStage >= 2) or (p^.GrainStores < FxI(30)) or (p^.Treasury < FxI(40)) then
    col := COL_GOLD
  else
    col := COL_IVORY;
  UiText(8, 1, Copy(s, 1, ST_COLS), col);
end;

procedure StTitleBar(const title: string);
begin
  UiFillRect(0, 0, UI_W - 1, 8, COL_BG);
  UiHLine(0, UI_W - 1, 9, COL_GOLD);
  UiTextCenter(1, Copy(title, 1, ST_COLS), COL_GOLD);
end;

procedure StFootBar(const hints: string);
var
  fy: Integer;
begin
  fy := AtariUiHeight - 11;
  UiHLine(0, UI_W - 1, fy - 1, COL_GOLD);
  UiFillRect(0, fy, UI_W - 1, AtariUiHeight - 1, COL_BG);
  UiTextCenter(fy + 2, Copy(hints, 1, ST_COLS), COL_GOLD);
end;

procedure StPaneClear;
var
  fy: Integer;
begin
  AtariSyncAllBack;
  fy := AtariUiHeight - 13;
  UiFillRect(0, 10, UI_W - 1, fy, COL_BG);
end;

procedure StDrawScene(artId: Word; w: PWorld; p: PNation);
begin
  AtariSetLayout(LAYOUT_ART);
  if gStLastArt <> artId then
  begin
    AtariDrawArt(artId);
    gStLastArt := artId;
  end
  else
    AtariSyncArtBack;
  StTopBar(w, p);
  StPaneClear;
end;

procedure StToast(ok: Boolean; const msg: string);
var
  col: Byte;
  tag: string[4];
  ty: Integer;
begin
  ty := AtariUiHeight - 21;
  UiFillRect(0, ty, UI_W - 1, ty + 8, COL_BG);
  if ok then begin col := COL_AQUA; tag := 'OK: '; end
  else begin col := COL_GOLD; tag := '!!: '; end;
  UiText(8, ty, FitStr(tag + msg, ST_COLS), col);
end;

procedure StNotice(ok: Boolean; const msg: string);
var
  used, top, bot, maxR: Integer;
  col: Byte;
begin
  AtariSyncAllBack;
  if ok then col := COL_IVORY else col := COL_GOLD;
  if ok and (gWorld <> nil) then StTopBar(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId]);
  if gLayout = LAYOUT_PAGE then
  begin
    top := 56; bot := 148; maxR := 8;
  end
  else
  begin
    top := 12; bot := AtariUiHeight - 14; maxR := 5;
  end;
  UiFillRect(24, top, UI_W - 25, bot, COL_BG);
  UiFrameRect(24, top, UI_W - 25, bot, COL_GOLD);
  UiWrapText(36, top + 6, 70, maxR, msg, col, used);
  StFootBar('[Any key] Continue');
  if StReadChoice = #0 then ;
end;

procedure StReport(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);
begin
  if ok then SfxClick;
  lastOk := ok;
  if Length(msg) <= 72 then lastMsg := msg
  else
  begin
    lastMsg := '';
    StNotice(ok, msg);
  end;
end;

function StReadChoice: Char;
var
  ch: Char;
begin
  SfxPlayPending;
  ch := AtariWaitEvent;
  if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
  StReadChoice := ch;
end;

{ ---- Spatial Arrow-Key + Hotkey Menu Widget ---- }

procedure StMenuInit(var m: TStMenu; cols: Integer; initSel: Integer);
begin
  m.Count := 0;
  m.Sel := initSel;
  if cols < 1 then cols := 1;
  m.Cols := cols;
end;

procedure StMenuAdd(var m: TStMenu; x, y, w: Integer; key: Char;
                    const txt: string; fg: Byte);
begin
  if m.Count >= MAX_ST_ITEMS then Exit;
  if (key >= 'A') and (key <= 'Z') then key := Chr(Ord(key) + 32);
  m.Items[m.Count].X := x;
  m.Items[m.Count].Y := y;
  m.Items[m.Count].W := w;
  m.Items[m.Count].H := 9;
  m.Items[m.Count].HotKey := key;
  m.Items[m.Count].Text := Copy(txt, 1, ST_COLS);
  m.Items[m.Count].FgCol := fg;
  m.Items[m.Count].Framed := False;
  Inc(m.Count);
end;

procedure StMenuAddBtn(var m: TStMenu; x, y, w: Integer; key: Char;
                       const txt: string; fg: Byte);
begin
  StMenuAdd(m, x, y, w, key, txt, fg);
  if m.Count > 0 then
  begin
    m.Items[m.Count - 1].Framed := True;
    m.Items[m.Count - 1].H := 11;
  end;
end;

procedure StMenuDrawItem(const m: TStMenu; idx: Integer; hi: Boolean);
var
  it: TStMenuItem;
  tx: Integer;
begin
  if (idx < 0) or (idx >= m.Count) then Exit;
  it := m.Items[idx];
  if it.Framed then
  begin
    if hi then
    begin
      UiFillRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, COL_GOLD);
      tx := (it.X + 8) and (not 7);
      UiTextBg(tx, it.Y + 2, it.Text, COL_BG, COL_GOLD);
    end
    else
    begin
      UiFillRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, COL_BG);
      UiFrameRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, COL_GOLD);
      tx := (it.X + 8) and (not 7);
      UiText(tx, it.Y + 2, it.Text, it.FgCol);
    end;
  end
  else
  begin
    if hi then
    begin
      UiFillRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, COL_GOLD);
      tx := (it.X + 4) and (not 7);
      if tx < it.X then Inc(tx, 8);
      UiTextBg(tx, it.Y + 1, '>' + it.Text, COL_BG, COL_GOLD);
    end
    else
    begin
      UiFillRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, COL_BG);
      tx := (it.X + 4) and (not 7);
      if tx < it.X then Inc(tx, 8);
      UiText(tx, it.Y + 1, ' ' + it.Text, it.FgCol);
    end;
  end;
end;

procedure StMenuDrawAll(const m: TStMenu);
var
  i: Integer;
begin
  for i := 0 to m.Count - 1 do
    StMenuDrawItem(m, i, i = m.Sel);
end;

function MenuFindSpatial(const m: TStMenu; dir: Char): Integer;
var
  i, best: Integer;
  cx, cy, ix, iy, dx, dy: LongInt;
  curL, curR, itL, itR: LongInt;
  score, bestScore: LongInt;
  ok: Boolean;
begin
  MenuFindSpatial := m.Sel;
  if m.Count <= 1 then Exit;
  if (m.Sel < 0) or (m.Sel >= m.Count) then Exit;

  curL := m.Items[m.Sel].X;
  curR := curL + m.Items[m.Sel].W;
  cx := curL + (m.Items[m.Sel].W div 2);
  cy := m.Items[m.Sel].Y + (m.Items[m.Sel].H div 2);

  best := -1;
  bestScore := 2000000000;
  for i := 0 to m.Count - 1 do
  begin
    if i = m.Sel then Continue;
    itL := m.Items[i].X;
    itR := itL + m.Items[i].W;
    ix := itL + (m.Items[i].W div 2);
    iy := m.Items[i].Y + (m.Items[i].H div 2);
    dx := ix - cx;
    dy := iy - cy;
    ok := False;
    score := 0;
    if dir = KEY_UP then
    begin
      if (dy < -3) and ((Abs(dx) < 80) or ((itL < curR) and (itR > curL))) then
      begin ok := True; score := (-dy) * 4 + Abs(dx); end;
    end
    else if dir = KEY_DOWN then
    begin
      if (dy > 3) and ((Abs(dx) < 80) or ((itL < curR) and (itR > curL))) then
      begin ok := True; score := dy * 4 + Abs(dx); end;
    end
    else if dir = KEY_LEFT then
    begin
      if dx < -24 then begin ok := True; score := (-dx) + Abs(dy) * 6; end;
    end
    else if dir = KEY_RIGHT then
    begin
      if dx > 24 then begin ok := True; score := dx + Abs(dy) * 6; end;
    end;
    if ok and (score < bestScore) then
    begin
      bestScore := score;
      best := i;
    end;
  end;

  if best >= 0 then begin MenuFindSpatial := best; Exit; end;
  if (dir = KEY_UP) or (dir = KEY_LEFT) then
    MenuFindSpatial := (m.Sel + m.Count - 1) mod m.Count
  else
    MenuFindSpatial := (m.Sel + 1) mod m.Count;
end;

function StMenuRun(var m: TStMenu; const extraKeys: string): Char;
var
  ch, lc: Char;
  i, oldSel, newSel: Integer;
begin
  if m.Count <= 0 then begin StMenuRun := StReadChoice; Exit; end;
  if (m.Sel < 0) or (m.Sel >= m.Count) then m.Sel := 0;
  StMenuDrawAll(m);
  AtariPresent;
  SfxPlayPending;

  repeat
    ch := AtariWaitEvent;
    if (ch = KEY_UP) or (ch = KEY_DOWN) or (ch = KEY_LEFT) or (ch = KEY_RIGHT) then
    begin
      newSel := MenuFindSpatial(m, ch);
      if newSel <> m.Sel then
      begin
        oldSel := m.Sel;
        m.Sel := newSel;
        AtariDrawToFront(True);
        StMenuDrawItem(m, oldSel, False);
        StMenuDrawItem(m, m.Sel, True);
        AtariDrawToFront(False);
      end;
    end
    else if (ch = KEY_ENTER) or (ch = ' ') then
    begin
      StMenuRun := m.Items[m.Sel].HotKey;
      Exit;
    end
    else if ch = KEY_ESC then
    begin
      StMenuRun := KEY_ESC;
      Exit;
    end
    else
    begin
      if (ch >= 'A') and (ch <= 'Z') then lc := Chr(Ord(ch) + 32) else lc := ch;
      for i := 0 to m.Count - 1 do
        if m.Items[i].HotKey = lc then
        begin
          oldSel := m.Sel;
          m.Sel := i;
          if oldSel <> m.Sel then
          begin
            AtariDrawToFront(True);
            StMenuDrawItem(m, oldSel, False);
            StMenuDrawItem(m, m.Sel, True);
            AtariDrawToFront(False);
          end;
          StMenuRun := lc;
          Exit;
        end;
      if Pos(lc, extraKeys) > 0 then
      begin
        StMenuRun := lc;
        Exit;
      end;
    end;
  until False;
end;

{ ---- Modal Prompts & Confirmations ---- }

function StPromptStr(const prompt, defVal: string; var outS: string): Boolean;
var
  buf: string;
  ch: Char;
  top, bot: Integer;
begin
  StPromptStr := False;
  buf := defVal;
  if gLayout = LAYOUT_PAGE then begin top := 130; bot := 174; end
  else begin top := 20; bot := 68; end;
  AtariSyncAllBack;
  UiFillRect(32, top, UI_W - 33, bot, COL_BG);
  UiFrameRect(32, top, UI_W - 33, bot, COL_GOLD);
  UiText(48, top + 6, Copy(prompt, 1, 68), COL_GOLD);
  UiFillRect(48, top + 20, UI_W - 49, top + 34, COL_BG);
  UiFrameRect(48, top + 20, UI_W - 49, top + 34, COL_AQUA);
  UiText(56, top + 23, buf + '_', COL_IVORY);
  StFootBar('[Type] Input   [Enter] Accept   [Esc] Cancel');
  AtariPresent;
  repeat
    ch := AtariWaitEvent;
    if ch = KEY_ESC then Exit
    else if ch = KEY_ENTER then
    begin
      outS := TrimStr(buf);
      StPromptStr := True;
      Exit;
    end
    else if ch = KEY_BKSP then
    begin
      if Length(buf) > 0 then
      begin
        Delete(buf, Length(buf), 1);
        AtariDrawToFront(True);
        UiFillRect(50, top + 21, UI_W - 51, top + 33, COL_BG);
        UiText(56, top + 23, buf + '_', COL_IVORY);
        AtariDrawToFront(False);
      end;
    end
    else if (ch >= ' ') and (ch <= '~') and (Length(buf) < 40) then
    begin
      buf := buf + ch;
      AtariDrawToFront(True);
      UiFillRect(50, top + 21, UI_W - 51, top + 33, COL_BG);
      UiText(56, top + 23, buf + '_', COL_IVORY);
      AtariDrawToFront(False);
    end;
  until False;
end;

function StPromptNum(const prompt: string; var val: LongInt): Boolean;
var
  s: string;
begin
  StPromptNum := False;
  if not StPromptStr(prompt, '', s) then Exit;
  StPromptNum := ParseLong(s, val);
end;

function StPromptFx(const prompt: string; var val: TFixed): Boolean;
var
  s: string;
begin
  StPromptFx := False;
  if not StPromptStr(prompt, '', s) then Exit;
  StPromptFx := ParseFixed(s, val);
end;

function StAsk(const prompt: string; defaultNo, canEsc: Boolean): Char;
var
  m: TStMenu;
  ch: Char;
  top, bot, initSel: Integer;
begin
  if gLayout = LAYOUT_PAGE then begin top := 134; bot := 178; end
  else begin top := 38; bot := 74; end;
  AtariSyncAllBack;
  UiFillRect(32, top, UI_W - 33, bot, COL_BG);
  UiFrameRect(32, top, UI_W - 33, bot, COL_GOLD);
  UiTextCenter(top + 4, Copy(prompt, 1, 68), COL_GOLD);
  if defaultNo then initSel := 1 else initSel := 0;
  StMenuInit(m, 2, initSel);
  StMenuAddBtn(m, 160, top + 18, 136, 'y', '[Y] Yes', COL_AQUA);
  StMenuAddBtn(m, 344, top + 18, 136, 'n', '[N] No', COL_IVORY);
  if canEsc then StFootBar('[Arrows/Y/N] Choose   [Enter] Confirm   [Esc] Cancel')
  else StFootBar('[Arrows/Y/N] Choose   [Enter] Confirm');
  repeat
    ch := StMenuRun(m, '');
    if (ch = 'y') or (ch = 'n') then begin StAsk := ch; Exit; end;
    if canEsc and (ch = KEY_ESC) then begin StAsk := KEY_ESC; Exit; end;
  until False;
end;

function StConfirm(const prompt: string): Boolean;
begin
  StConfirm := StAsk(prompt, True, True) = 'y';
end;

{ ---- Full-Screen 80-Column x 19-Row Paginated Reader (LAYOUT_PAGE!) ---- }

procedure StPageBegin(const title: string; w: PWorld; p: PNation);
begin
  gStLastArt := ST_ART_NONE;
  AtariSetLayout(LAYOUT_PAGE);
  UiClear(COL_BG);
  StTopBar(w, p);
  gStPageTitle := Copy(title, 1, 76);
  UiText(8, 12, gStPageTitle, COL_GOLD);
  UiHLine(8, UI_W - 9, 21, COL_GOLD);
  gStPageRow := 24;
end;

procedure PageNextBreak;
begin
  StFootBar('[Any key] Next Page...');
  if StReadChoice = #0 then ;
  AtariSyncAllBack;
  UiFillRect(0, 10, UI_W - 1, UI_H_PAGE - 13, COL_BG);
  UiText(8, 12, gStPageTitle + ' (cont.)', COL_GOLD);
  UiHLine(8, UI_W - 9, 21, COL_GOLD);
  gStPageRow := 24;
end;

procedure StPageLn(const s: string; col: Byte);
begin
  if gStPageRow > UI_H_PAGE - 22 then PageNextBreak;
  if Length(s) > 0 then UiText(8, gStPageRow, Copy(s, 1, ST_COLS), col);
  Inc(gStPageRow, 9);
end;

procedure StPageWrap(const s: string; col: Byte);
var
  pos, len, cut, i: Integer;
  seg: string;
begin
  len := Length(s);
  if len = 0 then begin StPageLn('', col); Exit; end;
  pos := 1;
  while pos <= len do
  begin
    while (pos <= len) and (s[pos] = ' ') do Inc(pos);
    if pos > len then Break;
    if len - pos + 1 <= ST_COLS then
    begin
      seg := Copy(s, pos, len - pos + 1);
      pos := len + 1;
    end
    else
    begin
      cut := pos + ST_COLS;
      i := cut;
      while (i > pos) and (s[i] <> ' ') do Dec(i);
      if i = pos then cut := pos + ST_COLS else cut := i;
      seg := Copy(s, pos, cut - pos);
      pos := cut;
    end;
    StPageLn(seg, col);
  end;
end;

procedure StPageEnd(const footMsg: string);
begin
  StFootBar(footMsg);
  if StReadChoice = #0 then ;
end;

{ ---- Live 16-Color Mediterranean Map (LAYOUT_MAP: 320x160 Low-Res + 640x40 Med-Res) ---- }

function StShowMap(w: PWorld; inCamp: Boolean; var envoyNat: TNationId): Char;
var
  provOwn: array[0..PROVINCE_COUNT - 1] of Byte;
  i, cx, cy, pulse: Integer;
  ch, lc: Char;
  p: PNation;
  pid: TNationId;
  c: PCampaign;
  m: TStMenu;
  s: string;
begin
  StShowMap := 'h';
  envoyNat := NAT_NONE;
  gStLastArt := ST_ART_NONE;
  AtariSetLayout(LAYOUT_MAP);

  if w <> nil then
  begin
    p := w^.Nations[w^.Core.PlayerId];
    pid := p^.Id;
    for i := 0 to PROVINCE_COUNT - 1 do
      provOwn[i] := Byte(w^.Core.ProvinceOwners[i]);
  end
  else
  begin
    p := nil;
    pid := NAT_NONE;
    for i := 0 to PROVINCE_COUNT - 1 do
      provOwn[i] := Byte(ProvSpecs[i].InitialOwner);
  end;

  AtariDrawDynamicMap(provOwn, MapNatCol);

  { Draw active campaigns with directional arrowheads! }
  if w <> nil then
  begin
    for i := 0 to Integer(w^.CampCount) - 1 do
    begin
      c := w^.Campaigns[i];
      if c = nil then Continue;
      if (c^.Attacker = pid) or (c^.Defender = pid) then
        AtariArtArrow(MapCapX[c^.Attacker], MapCapY[c^.Attacker],
                      MapCapX[c^.Defender], MapCapY[c^.Defender], 8)
      else
        AtariArtArrow(MapCapX[c^.Attacker], MapCapY[c^.Attacker],
                      MapCapX[c^.Defender], MapCapY[c^.Defender], 6);
    end;
  end;

  { Draw capital dots & shadowed 3-letter tags }
  for i := 0 to NATION_COUNT - 1 do
  begin
    if (w <> nil) and (not w^.Nations[i]^.IsAlive) then Continue;
    cx := MapCapX[i]; cy := MapCapY[i];
    AtariArtDot(cx, cy, 2, 7, 4);
    AtariArtText(cx - 9, cy - 10, MapTag[i], 4);
    if i = pid then AtariArtText(cx - 10, cy - 11, MapTag[i], 6)
    else AtariArtText(cx - 10, cy - 11, MapTag[i], 7);
  end;

  { Crisp 640x40 Med-Res dashboard below map }
  UiClear(COL_BG);
  StTopBar(w, p);
  if w = nil then
  begin
    UiTextCenter(11, 'THE SEVEN REALMS OF KALYRIA  --  Organic Mediterranean Cartography', COL_GOLD);
    UiTextCenter(20, '1:THA  2:ORE  3:KRA  4:ARD  5:QAR  6:VEL  7:SOL   (Atari ST/STE)', COL_AQUA);
    StFootBar('[Any key] Return to Title');
    if StReadChoice = #0 then ;
    Exit;
  end;

  { Row 1 (Y=10): Compact 7-realm live province strip }
  for i := 0 to 6 do
  begin
    cx := 8 + i * 88;
    if w^.Nations[i]^.IsAlive then
    begin
      s := FmtInt(i + 1) + ':' + MapTag[i] + '(' + FmtInt(w^.Nations[i]^.Provinces) + ')';
      if i = pid then UiText(cx, 10, s, COL_GOLD)
      else if w^.AtWar(pid, TNationId(i)) then UiText(cx, 10, s, COL_AQUA)
      else UiText(cx, 10, s, COL_IVORY);
    end
    else UiText(cx, 10, MapTag[i] + ' --', COL_AQUA);
  end;

  { Row 2 (Y=19): Selectable action strip }
  StMenuInit(m, 3, 0);
  if inCamp then
  begin
    StMenuAdd(m, 8,   19, 280, 'h', '[Enter] Return to Field Camp', COL_AQUA);
    StMenuAdd(m, 320, 19, 280, '0', '[0] Advance Year', COL_GOLD);
  end
  else
  begin
    StMenuAdd(m, 8,   19, 200, 'h', '[Enter] Council Hall', COL_AQUA);
    StMenuAdd(m, 216, 19, 200, 'b', '[B] Spring Briefing', COL_IVORY);
    StMenuAdd(m, 424, 19, 208, '0', '[0] End Year & Sim', COL_GOLD);
  end;
  StMenuDrawAll(m);
  if inCamp then
    StFootBar('[Enter] Field Camp   [0] End Year   [Esc] Back')
  else
    StFootBar('[Enter] Council Hall   [1-7] Envoys   [B] Briefing   [0] End Year');

  AtariPresent;
  SfxPlayPending;
  pulse := 0;
  repeat
    if (pid <> NAT_NONE) and (not gScriptActive) then
    begin
      Inc(pulse);
      if (pulse and 15) = 0 then
      begin
        AtariDrawToFront(True);
        AtariArtDot(MapCapX[pid], MapCapY[pid], 3, 7, 8);
        AtariDrawToFront(False);
      end
      else if (pulse and 15) = 8 then
      begin
        AtariDrawToFront(True);
        AtariArtDot(MapCapX[pid], MapCapY[pid], 3, 6, 4);
        AtariDrawToFront(False);
      end;
    end;

    if AtariPollEvent(ch) then
    begin
      if (ch = KEY_LEFT) or (ch = KEY_RIGHT) or (ch = KEY_UP) or (ch = KEY_DOWN) then
      begin
        i := MenuFindSpatial(m, ch);
        if i <> m.Sel then
        begin
          AtariDrawToFront(True);
          StMenuDrawItem(m, m.Sel, False);
          m.Sel := i;
          StMenuDrawItem(m, m.Sel, True);
          AtariDrawToFront(False);
        end;
      end
      else if (ch = KEY_ENTER) or (ch = ' ') then
      begin
        StShowMap := m.Items[m.Sel].HotKey;
        Exit;
      end
      else if ch = KEY_ESC then begin StShowMap := 'h'; Exit; end
      else
      begin
        if (ch >= 'A') and (ch <= 'Z') then lc := Chr(Ord(ch) + 32) else lc := ch;
        if (lc = '0') or (lc = 'h') or (lc = 'b') then begin StShowMap := lc; Exit; end;
        if (not inCamp) and (lc >= '1') and (lc <= '7') then
        begin
          i := Ord(lc) - Ord('1');
          if (i <> pid) and w^.Nations[i]^.IsAlive then
          begin
            envoyNat := TNationId(i);
            StShowMap := 'e';
            Exit;
          end;
        end;
      end;
    end
    else
      AtariDelayVbls(2);
  until False;
end;

{ ---- Title Screen & New Game Setup ---- }

function StTitleMenu(var sel: Integer): Char;
var
  m: TStMenu;
begin
  StDrawScene(GFX_TITLE, nil, nil);
  UiTextCenter(12, 'KALYRIA: CHRONICLES OF THE LONG DESCENT', COL_GOLD);
  UiTextCenter(22, 'Ancient World Strategy  --  Atari ST/STE 32-Color + 640px Timer-B Split', COL_AQUA);
  UiHLine(32, UI_W - 33, 32, COL_GOLD);

  StMenuInit(m, 2, sel);
  StMenuAddBtn(m, 32,  36, 272, '1', '[1] Begin a New Chronicle', COL_IVORY);
  StMenuAddBtn(m, 32,  49, 272, '2', '[2] Load a Saved Chronicle', COL_IVORY);
  StMenuAddBtn(m, 32,  62, 272, '3', '[3] View Map of Kalyria', COL_AQUA);
  StMenuAddBtn(m, 336, 36, 272, 's', '[S] Sound: ' + SndModeName(gSndMode), COL_AQUA);
  StMenuAddBtn(m, 336, 49, 272, 'v', '[V] Prose: ' + TextModeLabel, COL_AQUA);
  StMenuAddBtn(m, 336, 62, 272, 'q', '[Q] Quit to Atari TOS', COL_GOLD);

  StFootBar('[Arrows] Select   [Enter] Confirm   [1-3/S/V/Q] Shortcut');
  StTitleMenu := StMenuRun(m, '');
  sel := m.Sel;
end;

function StSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
var
  natSel, docSel, i, used, y: Integer;
  ch: Char;
  m: TStMenu;
  seed: LongInt;
  nid: TNationId;
  did, natDoc: TDoctrineId;
  tmpN: PNation;
begin
  StSetupNewGame := False;
  natSel := 1; { Default Orestia }
  New(tmpN);
  repeat
    nid := TNationId(natSel);
    InitSingleNation(nid, tmpN);
    StDrawScene(GFX_CITY_GOOD + Word(nid), nil, nil);
    StTitleBar('CHOOSE YOUR REALM -- ' + UpperStr(NationName(nid)));

    StMenuInit(m, 2, natSel);
    for i := 0 to NATION_COUNT - 1 do
      StMenuAdd(m, 8 + (i div 4) * 156, 15 + (i mod 4) * 14, 150, Chr(Ord('1') + i),
                '[' + FmtInt(i + 1) + '] ' + NationShort(TNationId(i)), COL_IVORY);

    UiFrameRect(326, 12, 631, 74, COL_GOLD);
    UiText(336, 15, UpperStr(NationName(nid)), COL_GOLD);
    UiText(336, 25, Copy('Cap:' + NationCapital(nid) + ' Prov:' + FmtInt(tmpN^.Provinces) +
           ' Pop:' + FmtPopK(tmpN^.TotalPop), 1, 36), COL_AQUA);
    UiWrapText(336, 36, 36, 4, NationSocietyDesc(nid), COL_IVORY, used);

    StFootBar('[Arrows/1-7] Preview Realm   [Enter] Choose   [Esc] Back');
    StMenuDrawAll(m);
    ch := AtariWaitEvent;
    if (ch = KEY_UP) or (ch = KEY_DOWN) or (ch = KEY_LEFT) or (ch = KEY_RIGHT) then
      natSel := MenuFindSpatial(m, ch)
    else if (ch >= '1') and (ch <= '7') then
    begin
      i := Ord(ch) - Ord('1');
      if i = natSel then Break else natSel := i;
    end
    else if (ch = KEY_ENTER) or (ch = ' ') then Break
    else if ch = KEY_ESC then begin Dispose(tmpN); Exit; end;
  until False;
  nid := TNationId(natSel);
  InitSingleNation(nid, tmpN);
  natDoc := tmpN^.Doctrine;
  Dispose(tmpN);

  { Step 2: Choose Military Doctrine }
  docSel := Ord(natDoc);
  repeat
    did := TDoctrineId(docSel);
    StDrawScene(GFX_SCENE_MUSTER, nil, nil);
    StTitleBar('MILITARY DOCTRINE FOR ' + UpperStr(NationShort(nid)));

    StMenuInit(m, 2, docSel);
    for i := 0 to DOCTRINE_COUNT - 1 do
      StMenuAdd(m, 8 + (i div 4) * 156, 15 + (i mod 4) * 14, 150, Chr(Ord('1') + i),
                '[' + FmtInt(i + 1) + '] ' + DocShort(TDoctrineId(i)), COL_IVORY);

    UiFrameRect(326, 12, 631, 74, COL_GOLD);
    UiText(336, 15, UpperStr(Copy(DocName(did), 1, 35)), COL_GOLD);
    if did = natDoc then
      UiText(336, 25, '(Native Doctrine of ' + NationShort(nid) + ')', COL_AQUA)
    else
      UiText(336, 25, '(Custom Starting Doctrine)', COL_AQUA);
    UiWrapText(336, 35, 36, 2, '+ ' + DocStrengths(did), COL_IVORY, used);
    y := 35 + used * 9 + 1;
    if y <= 63 then UiWrapText(336, y, 36, 2, '- ' + DocWeaknesses(did), COL_GOLD, used);

    StFootBar('[Arrows/1-7] Preview Doctrine   [Enter] Begin Chronicle   [Esc] Back');
    StMenuDrawAll(m);
    ch := AtariWaitEvent;
    if (ch = KEY_UP) or (ch = KEY_DOWN) or (ch = KEY_LEFT) or (ch = KEY_RIGHT) then
      docSel := MenuFindSpatial(m, ch)
    else if (ch >= '1') and (ch <= '7') then
    begin
      i := Ord(ch) - Ord('1');
      if i = docSel then Break else docSel := i;
    end
    else if (ch = KEY_ENTER) or (ch = ' ') then Break
    else if ch = KEY_ESC then Exit;
  until False;
  did := TDoctrineId(docSel);

  if hasSeed then seed := fixedSeed
  else seed := LongInt(1200) * 31337 xor LongInt(natSel * 7919 + docSel * 101);

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  gWorld := CreateNewWorld(nid, did, seed, 50);
  SfxNewYear;
  StSetupNewGame := True;
end;

{ ---- Save / Load / Leave Modals ---- }

function StSaveMenu(w: PWorld): Boolean;
var
  raw, nm, err, full: string;
begin
  StSaveMenu := False;
  if not StPromptStr('Save name (1-8 letters/digits, e.g. KAL1):', 'KAL1', raw) then Exit;
  if not CleanSaveName(raw, nm, err) then
  begin
    StNotice(False, err);
    Exit;
  end;
  full := SaveFullPath(nm);
  if SaveExists(full) then
    if not StConfirm('Overwrite existing save ' + nm + '?') then Exit;
  if SaveWorldBin(w, full, err) then
  begin
    StNotice(True, 'Chronicle saved to ' + nm);
    StSaveMenu := True;
  end
  else
    StNotice(False, err);
end;

function StLeaveGame(w: PWorld): Boolean;
var
  ch: Char;
begin
  StLeaveGame := False;
  ch := StAsk('Save this chronicle before leaving?', False, True);
  if ch = KEY_ESC then Exit;
  if ch = 'y' then
    if not StSaveMenu(w) then Exit;
  StLeaveGame := True;
end;

function StLoadMenu: Boolean;
var
  lst: PSaveList;
  m: TStMenu;
  i, showCnt: Integer;
  ch: Char;
  w2: PWorld;
  err: string;
begin
  StLoadMenu := False;
  New(lst);
  ListSaves(gSaveDir, lst^);
  if lst^.Count = 0 then
  begin
    Dispose(lst);
    StNotice(False, 'No saved chronicles (*.SAV) found.');
    Exit;
  end;

  AtariSetLayout(LAYOUT_PAGE);
  UiClear(COL_BG);
  StTitleBar('LOAD SAVED CHRONICLE (' + FmtInt(lst^.Count) + ' found)');
  showCnt := lst^.Count;
  if showCnt > 12 then showCnt := 12;
  StMenuInit(m, 2, 0);
  for i := 0 to showCnt - 1 do
    StMenuAddBtn(m, 24 + (i div 6) * 304, 24 + (i mod 6) * 24, 288,
                 Chr(Ord('1') + i),
                 '[' + FmtInt(i + 1) + '] ' + lst^.Items[i].Name, COL_IVORY);
  StFootBar('[Arrows] Select Save   [Enter] Load   [Esc] Cancel');
  ch := StMenuRun(m, '');
  if (ch <> KEY_ESC) and (m.Sel >= 0) and (m.Sel < showCnt) then
  begin
    w2 := LoadWorldBin(SaveFullPath(lst^.Items[m.Sel].Name), err);
    if w2 <> nil then
    begin
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); end;
      gWorld := w2;
      StLoadMenu := True;
    end
    else StNotice(False, err);
  end;
  Dispose(lst);
end;

function StSaveLoadModal(w: PWorld): Boolean;
var
  m: TStMenu;
  ch: Char;
  baseY: Integer;
begin
  StSaveLoadModal := False;
  StPaneClear;
  if gLayout = LAYOUT_PAGE then baseY := 60 else baseY := 20;
  UiTextCenter(baseY, 'CHRONICLE ARCHIVES -- SAVE OR LOAD', COL_GOLD);
  StMenuInit(m, 2, 0);
  StMenuAddBtn(m, 80,  baseY + 20, 216, '1', '[1] Save Current Game', COL_AQUA);
  StMenuAddBtn(m, 344, baseY + 20, 216, '2', '[2] Load Saved Game', COL_IVORY);
  StFootBar('[Arrows/1-2] Choose   [Esc] Cancel');
  ch := StMenuRun(m, '');
  if ch = '1' then begin if StSaveMenu(w) then ; end
  else if ch = '2' then StSaveLoadModal := StLoadMenu;
end;

procedure StDrawSundial(w: PWorld; p: PNation; season: Byte; const stageText: string);
begin
  AtariSetLayout(LAYOUT_ART);
  gStLastArt := ST_ART_SUNDIAL;
  AtariDrawSundialArt(season, w^.Core.Year, stageText);
  StTopBar(w, p);
  StPaneClear;
  UiTextCenter(26, 'THE WHEEL OF THE YEAR TURNS...', COL_GOLD);
  UiTextCenter(42, Copy(stageText, 1, 70), COL_AQUA);
  StFootBar('Simulating Year ' + FmtInt(w^.Core.Year) + '...');
  AtariPresent;
  if not gScriptActive then AtariDelayVbls(16);
end;

begin
  gWorld := nil;
  gSaveDir := '';
  gStLastArt := ST_ART_NONE;
end.
