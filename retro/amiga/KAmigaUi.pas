{$I KDefs.inc}
unit KAmigaUi;

{ High-level 80-column HiRes (640px) + 64-color EHB Copper Split UI framework
  for Commodore Amiga Kalyria. Supports keyboard (arrows, Enter, Esc, hotkeys)
  AND Amiga mouse clicks on every menu item! }

interface

uses amigados, KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KSave, KAmigaGfx, KSound;

const
  AMI_ART_NONE    = 65535;
  AMI_ART_SUNDIAL = 65534;
  AMI_COLS        = 78;
  MAX_AMI_ITEMS   = 14;

type
  TAmiMenuItem = record
    X, Y, W, H: Integer;
    HotKey: Char;
    Text: string[78];
    FgCol: Byte;
    Framed: Boolean;
  end;

  TAmiMenu = record
    Count: Integer;
    Sel: Integer;
    Cols: Integer;
    Items: array[0..MAX_AMI_ITEMS - 1] of TAmiMenuItem;
  end;

var
  gWorld: PWorld;
  gSaveDir: string[64];
  gAmiLastArt: Word;
  gAmiPageRow: Integer;
  gAmiPageTitle: string[76];

procedure AmiResetArtCache;
function AmiCityArtId(p: PNation): Word;
procedure AmiTopBar(w: PWorld; p: PNation);
procedure AmiTitleBar(const title: string);
procedure AmiFootBar(const hints: string);
procedure AmiPaneClear;
procedure AmiDrawScene(artId: Word; w: PWorld; p: PNation);
procedure AmiToast(ok: Boolean; const msg: string);
procedure AmiNotice(ok: Boolean; const msg: string);
procedure AmiReport(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);

procedure AmiMenuInit(var m: TAmiMenu; cols: Integer; initSel: Integer);
procedure AmiMenuAdd(var m: TAmiMenu; x, y, w: Integer; key: Char;
                     const txt: string; fg: Byte);
procedure AmiMenuAddBtn(var m: TAmiMenu; x, y, w: Integer; key: Char;
                        const txt: string; fg: Byte);
procedure AmiMenuDrawItem(const m: TAmiMenu; idx: Integer; hi: Boolean);
procedure AmiMenuDrawAll(const m: TAmiMenu);
function AmiMenuRun(var m: TAmiMenu; const extraKeys: string): Char;

function AmiReadChoice: Char;
function AmiPromptStr(const prompt, defVal: string; var outS: string): Boolean;
function AmiPromptNum(const prompt: string; var val: LongInt): Boolean;
function AmiPromptFx(const prompt: string; var val: TFixed): Boolean;
function AmiAsk(const prompt: string; defaultNo, canEsc: Boolean): Char;
function AmiConfirm(const prompt: string): Boolean;

procedure AmiPageBegin(const title: string; w: PWorld; p: PNation);
procedure AmiPageLn(const s: string; col: Byte);
procedure AmiPageWrap(const s: string; col: Byte);
procedure AmiPageEnd(const footMsg: string);

function AmiShowMap(w: PWorld; inCamp: Boolean; var envoyNat: TNationId): Char;
function AmiTitleMenu(var sel: Integer): Char;
function AmiSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
function AmiSaveMenu(w: PWorld): Boolean;
function AmiLeaveGame(w: PWorld): Boolean;
function AmiLoadMenu: Boolean;
function AmiSaveLoadModal(w: PWorld): Boolean;
procedure AmiDrawSundial(w: PWorld; p: PNation; season: Byte; const stageText: string);

implementation

const
  { Amiga EHB Map realm palette slots 10..16 }
  MapNatCol: array[0..6] of Byte = (10, 11, 12, 13, 14, 15, 16);
  { UI 16-color approximations for legend swatches }
  UiNatCol: array[0..6] of Byte = (11, 12, 7, 14, 13, 10, 6);
  MapTag: array[0..6] of string[3] = ('THA', 'ORE', 'KRA', 'ARD', 'QAR', 'VEL', 'SOL');

function SaveFullPath(const fn: string): string;
begin
  if (Length(gSaveDir) = 0) or (gSaveDir = '.') then SaveFullPath := fn
  else if (gSaveDir[Length(gSaveDir)] = '/') or (gSaveDir[Length(gSaveDir)] = ':') then
    SaveFullPath := gSaveDir + fn
  else
    SaveFullPath := gSaveDir + '/' + fn;
end;

procedure AmiResetArtCache;
begin
  gAmiLastArt := AMI_ART_NONE;
end;

function AmiCityArtId(p: PNation): Word;
begin
  if p = nil then AmiCityArtId := GFX_TITLE
  else if p^.Greer.CollapseStage >= 3 then AmiCityArtId := GFX_CITY_RUIN + Word(p^.Id)
  else AmiCityArtId := GFX_CITY_GOOD + Word(p^.Id);
end;

procedure AmiTopBar(w: PWorld; p: PNation);
var
  s: string;
  col: Byte;
begin
  UiFillRect(0, 0, UI_W - 1, 12, 1);
  UiHLine(0, UI_W - 1, 13, 14);
  if (w = nil) or (p = nil) then
  begin
    UiTextCenter(3, 'KALYRIA: CHRONICLES OF THE LONG DESCENT  (Amiga 64-Color EHB + HiRes)', 14);
    Exit;
  end;
  s := 'YEAR ' + FmtInt(w^.Core.Year) + '  |  ' + UpperStr(NationShort(p^.Id)) +
       '  |  Gold:' + FmtFx0(p^.Treasury) + '  Grain:' + FmtFx0(p^.GrainStores) +
       'k  Army:' + FmtComma(p^.StandingTroops) + '  Stab:' + FmtFx0(p^.Stability) +
       '  Prov:' + FmtInt(p^.Provinces);
  if p^.Greer.CollapseStage >= 2 then col := 12
  else if (p^.GrainStores < FxI(30)) or (p^.Treasury < FxI(40)) then col := 14
  else col := 15;
  UiText(8, 3, Copy(s, 1, AMI_COLS), col);
end;

procedure AmiTitleBar(const title: string);
begin
  UiFillRect(0, 0, UI_W - 1, 12, 1);
  UiHLine(0, UI_W - 1, 13, 14);
  UiTextCenter(3, Copy(title, 1, AMI_COLS), 14);
end;

procedure AmiFootBar(const hints: string);
var
  fy: Integer;
begin
  fy := AmigaUiHeight - 13;
  UiHLine(0, UI_W - 1, fy - 1, 14);
  UiFillRect(0, fy, UI_W - 1, AmigaUiHeight - 1, 1);
  UiTextCenter(fy + 3, Copy(hints, 1, AMI_COLS), 14);
end;

procedure AmiPaneClear;
var
  fy: Integer;
begin
  AmigaSyncUiBack;
  fy := AmigaUiHeight - 14;
  UiFillRect(0, 14, UI_W - 1, fy, 0);
end;

procedure AmiDrawScene(artId: Word; w: PWorld; p: PNation);
begin
  AmigaSetLayout(LAYOUT_ART);
  if gAmiLastArt <> artId then
  begin
    AmigaDrawArt(artId);
    gAmiLastArt := artId;
  end;
  AmiTopBar(w, p);
  AmiPaneClear;
end;

procedure AmiToast(ok: Boolean; const msg: string);
var
  col: Byte;
  tag: string[4];
  ty: Integer;
begin
  ty := AmigaUiHeight - 25;
  UiFillRect(0, ty, UI_W - 1, ty + 10, 0);
  if ok then begin col := 10; tag := 'OK: '; end
  else begin col := 12; tag := '!!: '; end;
  UiText(8, ty + 1, FitStr(tag + msg, AMI_COLS), col);
end;

procedure AmiNotice(ok: Boolean; const msg: string);
var
  used, top, bot: Integer;
  col: Byte;
begin
  AmigaSyncUiBack;
  if ok then col := 15 else col := 12;
  if ok and (gWorld <> nil) then AmiTopBar(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId]);
  top := 28;
  bot := AmigaUiHeight - 20;
  if bot - top > 96 then top := bot - 96;
  UiFillRect(32, top, UI_W - 33, bot, 1);
  UiFrameRect(32, top, UI_W - 33, bot, 14);
  UiFrameRect(34, top + 2, UI_W - 35, bot - 2, 6);
  UiWrapText(46, top + 10, 68, 7, msg, col, used);
  AmiFootBar('[Any key / Click] Continue');
  if AmiReadChoice = #0 then ;
end;

procedure AmiReport(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);
begin
  if ok then SfxClick;
  lastOk := ok;
  if Length(msg) <= 72 then lastMsg := msg
  else
  begin
    lastMsg := '';
    AmiNotice(ok, msg);
  end;
end;

function AmiReadChoice: Char;
var
  ch: Char;
begin
  SfxPlayPending;
  ch := AmigaWaitEvent;
  if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
  AmiReadChoice := ch;
end;

{ ---- Spatial Arrow-Key + Mouse-Click + Hotkey Menu Widget ---- }

procedure AmiMenuInit(var m: TAmiMenu; cols: Integer; initSel: Integer);
begin
  m.Count := 0;
  m.Sel := initSel;
  if cols < 1 then cols := 1;
  m.Cols := cols;
end;

procedure AmiMenuAdd(var m: TAmiMenu; x, y, w: Integer; key: Char;
                     const txt: string; fg: Byte);
begin
  if m.Count >= MAX_AMI_ITEMS then Exit;
  if (key >= 'A') and (key <= 'Z') then key := Chr(Ord(key) + 32);
  m.Items[m.Count].X := x;
  m.Items[m.Count].Y := y;
  m.Items[m.Count].W := w;
  m.Items[m.Count].H := 11;
  m.Items[m.Count].HotKey := key;
  m.Items[m.Count].Text := Copy(txt, 1, AMI_COLS);
  m.Items[m.Count].FgCol := fg;
  m.Items[m.Count].Framed := False;
  Inc(m.Count);
end;

procedure AmiMenuAddBtn(var m: TAmiMenu; x, y, w: Integer; key: Char;
                        const txt: string; fg: Byte);
begin
  AmiMenuAdd(m, x, y, w, key, txt, fg);
  if m.Count > 0 then
  begin
    m.Items[m.Count - 1].Framed := True;
    m.Items[m.Count - 1].H := 15;
  end;
end;

procedure AmiMenuDrawItem(const m: TAmiMenu; idx: Integer; hi: Boolean);
var
  it: TAmiMenuItem;
  bg, fg, brd: Byte;
begin
  if (idx < 0) or (idx >= m.Count) then Exit;
  it := m.Items[idx];
  if it.Framed then
  begin
    if hi then begin bg := 9; fg := 14; brd := 14; end
    else begin bg := 1; fg := it.FgCol; brd := 6; end;
    UiFillRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, bg);
    UiFrameRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, brd);
    UiText(it.X + 8, it.Y + 4, it.Text, fg);
  end
  else
  begin
    if hi then begin bg := 9; fg := 14; end
    else begin bg := 0; fg := it.FgCol; end;
    UiFillRect(it.X, it.Y, it.X + it.W - 1, it.Y + it.H - 1, bg);
    if hi then UiText(it.X + 2, it.Y + 2, '>' + it.Text, fg)
    else UiText(it.X + 10, it.Y + 2, it.Text, fg);
  end;
end;

procedure AmiMenuDrawAll(const m: TAmiMenu);
var
  i: Integer;
begin
  for i := 0 to m.Count - 1 do
    AmiMenuDrawItem(m, i, i = m.Sel);
end;

function MenuFindSpatial(const m: TAmiMenu; dir: Char): Integer;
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
  { Clean wrap-around }
  if (dir = KEY_UP) or (dir = KEY_LEFT) then
    MenuFindSpatial := (m.Sel + m.Count - 1) mod m.Count
  else
    MenuFindSpatial := (m.Sel + 1) mod m.Count;
end;

function AmiMenuRun(var m: TAmiMenu; const extraKeys: string): Char;
var
  ch, lc: Char;
  i, oldSel, newSel: Integer;
begin
  if m.Count <= 0 then begin AmiMenuRun := AmiReadChoice; Exit; end;
  if (m.Sel < 0) or (m.Sel >= m.Count) then m.Sel := 0;
  AmiMenuDrawAll(m);
  AmigaPresent;
  SfxPlayPending;

  repeat
    ch := AmigaWaitEvent;
    if (ch = KEY_UP) or (ch = KEY_DOWN) or (ch = KEY_LEFT) or (ch = KEY_RIGHT) then
    begin
      newSel := MenuFindSpatial(m, ch);
      if newSel <> m.Sel then
      begin
        oldSel := m.Sel;
        m.Sel := newSel;
        AmigaDrawToFront(True);
        AmiMenuDrawItem(m, oldSel, False);
        AmiMenuDrawItem(m, m.Sel, True);
        AmigaDrawToFront(False);
      end;
    end
    else if ch = KEY_CLICK then
    begin
      { Mouse click hit-test against every menu item! }
      for i := 0 to m.Count - 1 do
      begin
        if (gMouseX >= m.Items[i].X) and (gMouseX < m.Items[i].X + m.Items[i].W) and
           (gMouseY >= m.Items[i].Y) and (gMouseY < m.Items[i].Y + m.Items[i].H) then
        begin
          oldSel := m.Sel;
          m.Sel := i;
          if oldSel <> m.Sel then
          begin
            AmigaDrawToFront(True);
            AmiMenuDrawItem(m, oldSel, False);
            AmiMenuDrawItem(m, m.Sel, True);
            AmigaDrawToFront(False);
          end;
          AmiMenuRun := m.Items[m.Sel].HotKey;
          Exit;
        end;
      end;
    end
    else if (ch = KEY_ENTER) or (ch = ' ') then
    begin
      AmiMenuRun := m.Items[m.Sel].HotKey;
      Exit;
    end
    else if ch = KEY_ESC then
    begin
      AmiMenuRun := KEY_ESC;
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
            AmigaDrawToFront(True);
            AmiMenuDrawItem(m, oldSel, False);
            AmiMenuDrawItem(m, m.Sel, True);
            AmigaDrawToFront(False);
          end;
          AmiMenuRun := lc;
          Exit;
        end;
      if Pos(lc, extraKeys) > 0 then
      begin
        AmiMenuRun := lc;
        Exit;
      end;
    end;
  until False;
end;

{ ---- Modal Prompts & Confirmations ---- }

function AmiPromptStr(const prompt, defVal: string; var outS: string): Boolean;
var
  buf: string;
  ch: Char;
  top, bot: Integer;
begin
  AmiPromptStr := False;
  buf := defVal;
  top := AmigaUiHeight - 66;
  bot := AmigaUiHeight - 16;
  if top < 18 then top := 18;
  AmigaSyncUiBack;
  UiFillRect(36, top, UI_W - 37, bot, 1);
  UiFrameRect(36, top, UI_W - 37, bot, 14);
  UiText(48, top + 8, Copy(prompt, 1, 68), 14);
  AmiFootBar('[Type] Input   [Enter] Accept   [Esc] Cancel');
  UiFillRect(48, top + 24, UI_W - 49, top + 38, 0);
  UiFrameRect(48, top + 24, UI_W - 49, top + 38, 6);
  UiText(54, top + 27, buf + '_', 15);
  AmigaPresent;
  repeat
    ch := AmigaWaitEvent;
    if ch = KEY_ESC then Exit
    else if ch = KEY_ENTER then
    begin
      outS := TrimStr(buf);
      AmiPromptStr := True;
      Exit;
    end
    else if ch = KEY_BKSP then
    begin
      if Length(buf) > 0 then
      begin
        Delete(buf, Length(buf), 1);
        AmigaDrawToFront(True);
        UiFillRect(50, top + 25, UI_W - 51, top + 37, 0);
        UiText(54, top + 27, buf + '_', 15);
        AmigaDrawToFront(False);
      end;
    end
    else if (ch >= ' ') and (ch <= '~') and (Length(buf) < 40) then
    begin
      buf := buf + ch;
      AmigaDrawToFront(True);
      UiFillRect(50, top + 25, UI_W - 51, top + 37, 0);
      UiText(54, top + 27, buf + '_', 15);
      AmigaDrawToFront(False);
    end;
  until False;
end;

function AmiPromptNum(const prompt: string; var val: LongInt): Boolean;
var
  s: string;
begin
  AmiPromptNum := False;
  if not AmiPromptStr(prompt, '', s) then Exit;
  AmiPromptNum := ParseLong(s, val);
end;

function AmiPromptFx(const prompt: string; var val: TFixed): Boolean;
var
  s: string;
begin
  AmiPromptFx := False;
  if not AmiPromptStr(prompt, '', s) then Exit;
  AmiPromptFx := ParseFixed(s, val);
end;

function AmiAsk(const prompt: string; defaultNo, canEsc: Boolean): Char;
var
  m: TAmiMenu;
  ch: Char;
  top, bot, initSel: Integer;
begin
  top := AmigaUiHeight - 62;
  bot := AmigaUiHeight - 16;
  if top < 18 then top := 18;
  AmigaSyncUiBack;
  UiFillRect(40, top, UI_W - 41, bot, 1);
  UiFrameRect(40, top, UI_W - 41, bot, 14);
  UiTextCenter(top + 8, Copy(prompt, 1, 66), 14);
  if defaultNo then initSel := 1 else initSel := 0;
  AmiMenuInit(m, 2, initSel);
  AmiMenuAddBtn(m, 168, top + 24, 130, 'y', '[Y] Yes', 10);
  AmiMenuAddBtn(m, 342, top + 24, 130, 'n', '[N] No', 12);
  if canEsc then AmiFootBar('[Arrows/Click/Y/N] Choose   [Esc] Cancel')
  else AmiFootBar('[Arrows/Click/Y/N] Choose   [Enter] Confirm');
  repeat
    ch := AmiMenuRun(m, '');
    if (ch = 'y') or (ch = 'n') then begin AmiAsk := ch; Exit; end;
    if canEsc and (ch = KEY_ESC) then begin AmiAsk := KEY_ESC; Exit; end;
  until False;
end;

function AmiConfirm(const prompt: string): Boolean;
begin
  AmiConfirm := AmiAsk(prompt, True, True) = 'y';
end;

{ ---- Full-Screen 80-Column x 30-Row Paginated Reader (LAYOUT_PAGE!) ---- }

procedure AmiPageBegin(const title: string; w: PWorld; p: PNation);
begin
  gAmiLastArt := AMI_ART_NONE;
  AmigaSetLayout(LAYOUT_PAGE);
  UiClear(0);
  AmiTopBar(w, p);
  gAmiPageTitle := Copy(title, 1, 76);
  UiText(8, 18, gAmiPageTitle, 14);
  UiHLine(8, UI_W - 9, 28, 6);
  gAmiPageRow := 32;
end;

procedure PageNextBreak;
begin
  AmiFootBar('[Any key / Click] Next Page...');
  if AmiReadChoice = #0 then ;
  AmigaSyncUiBack;
  UiFillRect(0, 14, UI_W - 1, UI_H_PAGE - 14, 0);
  UiText(8, 18, gAmiPageTitle + ' (cont.)', 14);
  UiHLine(8, UI_W - 9, 28, 6);
  gAmiPageRow := 32;
end;

procedure AmiPageLn(const s: string; col: Byte);
begin
  if gAmiPageRow > UI_H_PAGE - 24 then PageNextBreak;
  if Length(s) > 0 then UiText(8, gAmiPageRow, Copy(s, 1, AMI_COLS), col);
  Inc(gAmiPageRow, 10);
end;

procedure AmiPageWrap(const s: string; col: Byte);
var
  pos, len, cut, i: Integer;
  seg: string;
begin
  len := Length(s);
  if len = 0 then begin AmiPageLn('', col); Exit; end;
  pos := 1;
  while pos <= len do
  begin
    while (pos <= len) and (s[pos] = ' ') do Inc(pos);
    if pos > len then Break;
    if len - pos + 1 <= AMI_COLS then
    begin
      seg := Copy(s, pos, len - pos + 1);
      pos := len + 1;
    end
    else
    begin
      cut := pos + AMI_COLS;
      i := cut;
      while (i > pos) and (s[i] <> ' ') do Dec(i);
      if i = pos then cut := pos + AMI_COLS else cut := i;
      seg := Copy(s, pos, cut - pos);
      pos := cut;
    end;
    AmiPageLn(seg, col);
  end;
end;

procedure AmiPageEnd(const footMsg: string);
begin
  AmiFootBar(footMsg);
  if AmiReadChoice = #0 then ;
end;

{ ---- Live 64-Color EHB Organic Map (LAYOUT_MAP: 320x160 EHB + 640x92 HiRes) ---- }

function AmiShowMap(w: PWorld; inCamp: Boolean; var envoyNat: TNationId): Char;
var
  provOwn: array[0..PROVINCE_COUNT - 1] of Byte;
  i, cx, cy, pulse: Integer;
  ch, lc: Char;
  p: PNation;
  pid: TNationId;
  c: PCampaign;
  m: TAmiMenu;
  s: string;
begin
  AmiShowMap := 'h';
  envoyNat := NAT_NONE;
  gAmiLastArt := AMI_ART_NONE;
  AmigaSetLayout(LAYOUT_MAP);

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

  AmigaDrawDynamicMap(provOwn, MapNatCol);

  { Draw active campaigns with directional arrowheads! }
  if w <> nil then
  begin
    for i := 0 to Integer(w^.CampCount) - 1 do
    begin
      c := w^.Campaigns[i];
      if c = nil then Continue;
      if (c^.Attacker = pid) or (c^.Defender = pid) then
        AmigaArtArrow(MapCapX[c^.Attacker], MapCapY[c^.Attacker],
                      MapCapX[c^.Defender], MapCapY[c^.Defender], 8)
      else
        AmigaArtArrow(MapCapX[c^.Attacker], MapCapY[c^.Attacker],
                      MapCapX[c^.Defender], MapCapY[c^.Defender], 5);
    end;
  end;

  { Draw capital dots & shadowed 3-letter tags for crisp contrast on all realms }
  for i := 0 to NATION_COUNT - 1 do
  begin
    if (w <> nil) and (not w^.Nations[i]^.IsAlive) then Continue;
    cx := MapCapX[i]; cy := MapCapY[i];
    AmigaArtDot(cx, cy, 2, 7, 32);
    AmigaArtText(cx - 9, cy - 10, MapTag[i], 32);
    if i = pid then AmigaArtText(cx - 10, cy - 11, MapTag[i], 7)
    else AmigaArtText(cx - 10, cy - 11, MapTag[i], 5);
  end;

  { HiRes 640x92 lower dashboard }
  UiClear(0);
  AmiTopBar(w, p);
  if w = nil then
  begin
    UiTextCenter(22, 'THE SEVEN REALMS OF KALYRIA  --  64-Color EHB Shaded Cartography', 14);
    for i := 0 to 6 do
    begin
      UiFillRect(16 + i * 88, 38, 26 + i * 88, 46, UiNatCol[i]);
      UiText(30 + i * 88, 38, MapTag[i], 15);
    end;
    UiTextCenter(56, 'Organic Mediterranean Coastline, Halyx River Delta & Mountain Passes', 7);
    AmiFootBar('[Any key / Click] Return to Title');
    if AmiReadChoice = #0 then ;
    Exit;
  end;

  { Color-coded clickable 7-realm strip + action buttons }
  UiText(8, 17, 'REALMS (Click or press 1-7 for Envoys):', 14);
  for i := 0 to 6 do
  begin
    cx := 8 + i * 90;
    UiFillRect(cx, 29, cx + 10, 37, UiNatCol[i]);
    if w^.Nations[i]^.IsAlive then
    begin
      s := FmtInt(i + 1) + ':' + MapTag[i] + '(' + FmtInt(w^.Nations[i]^.Provinces) + ')';
      if i = pid then UiText(cx + 13, 29, s, 14)
      else if w^.AtWar(pid, TNationId(i)) then UiText(cx + 13, 29, s, 12)
      else UiText(cx + 13, 29, s, 15);
    end
    else UiText(cx + 13, 29, MapTag[i] + ' --', 8);
  end;

  AmiMenuInit(m, 3, 0);
  if inCamp then
  begin
    AmiMenuAddBtn(m, 8, 44, 200, 'h', '[Enter] Return to Field Camp', 10);
    AmiMenuAddBtn(m, 220, 44, 200, '0', '[0] Advance Year', 14);
  end
  else
  begin
    AmiMenuAddBtn(m, 8, 44, 198, 'h', '[Enter] Council Hall', 10);
    AmiMenuAddBtn(m, 214, 44, 198, 'b', '[B] Spring Briefing', 11);
    AmiMenuAddBtn(m, 420, 44, 210, '0', '[0] End Year & Simulate', 14);
  end;
  AmiMenuDrawAll(m);
  if inCamp then
    AmiFootBar('[Enter/Click] Field Camp   [0] End Year   [Esc] Back')
  else
    AmiFootBar('[Enter/Click] Council Hall   [1-7] Envoys   [B] Briefing   [0] End Year');

  AmigaPresent;
  SfxPlayPending;
  pulse := 0;
  repeat
    { Gently pulse player's capital dot while waiting for input! }
    if (pid <> NAT_NONE) and (not gScriptActive) then
    begin
      Inc(pulse);
      if (pulse and 15) = 0 then
      begin
        AmigaDrawToFront(True);
        AmigaArtDot(MapCapX[pid], MapCapY[pid], 3, 7, 9);
        AmigaDrawToFront(False);
      end
      else if (pulse and 15) = 8 then
      begin
        AmigaDrawToFront(True);
        AmigaArtDot(MapCapX[pid], MapCapY[pid], 3, 8, 7);
        AmigaDrawToFront(False);
      end;
    end;

    if AmigaPollEvent(ch) then
    begin
      if (ch = KEY_LEFT) or (ch = KEY_RIGHT) or (ch = KEY_UP) or (ch = KEY_DOWN) then
      begin
        i := MenuFindSpatial(m, ch);
        if i <> m.Sel then
        begin
          AmigaDrawToFront(True);
          AmiMenuDrawItem(m, m.Sel, False);
          m.Sel := i;
          AmiMenuDrawItem(m, m.Sel, True);
          AmigaDrawToFront(False);
        end;
      end
      else if ch = KEY_CLICK then
      begin
        { Check realm legend click first }
        if (not inCamp) and (gMouseY >= 26) and (gMouseY <= 40) then
        begin
          i := (gMouseX - 8) div 90;
          if (i >= 0) and (i < 7) and (i <> pid) and w^.Nations[i]^.IsAlive then
          begin
            envoyNat := TNationId(i);
            AmiShowMap := 'e';
            Exit;
          end;
        end;
        for i := 0 to m.Count - 1 do
          if (gMouseX >= m.Items[i].X) and (gMouseX < m.Items[i].X + m.Items[i].W) and
             (gMouseY >= m.Items[i].Y) and (gMouseY < m.Items[i].Y + m.Items[i].H) then
          begin
            AmiShowMap := m.Items[i].HotKey;
            Exit;
          end;
      end
      else if (ch = KEY_ENTER) or (ch = ' ') then
      begin
        AmiShowMap := m.Items[m.Sel].HotKey;
        Exit;
      end
      else if ch = KEY_ESC then begin AmiShowMap := 'h'; Exit; end
      else
      begin
        if (ch >= 'A') and (ch <= 'Z') then lc := Chr(Ord(ch) + 32) else lc := ch;
        if (lc = '0') or (lc = 'h') or (lc = 'b') then begin AmiShowMap := lc; Exit; end;
        if (not inCamp) and (lc >= '1') and (lc <= '7') then
        begin
          i := Ord(lc) - Ord('1');
          if (i <> pid) and w^.Nations[i]^.IsAlive then
          begin
            envoyNat := TNationId(i);
            AmiShowMap := 'e';
            Exit;
          end;
        end;
      end;
    end
    else
      DOSDelay(2);
  until False;
end;

{ ---- Title Screen & New Game Setup ---- }

function AmiTitleMenu(var sel: Integer): Char;
var
  m: TAmiMenu;
begin
  AmiDrawScene(GFX_TITLE, nil, nil);
  UiTextCenter(20, 'KALYRIA: CHRONICLES OF THE LONG DESCENT', 14);
  UiTextCenter(32, 'An Ancient World Strategy Game of Civic Stewardship, Ecology & Empire', 11);
  UiHLine(40, UI_W - 41, 44, 6);

  AmiMenuInit(m, 2, sel);
  AmiMenuAddBtn(m, 40,  52, 266, '1', '[1] Begin a New Chronicle', 15);
  AmiMenuAddBtn(m, 40,  72, 266, '2', '[2] Load a Saved Chronicle', 15);
  AmiMenuAddBtn(m, 40,  92, 266, '3', '[3] View Map of Kalyria', 11);
  AmiMenuAddBtn(m, 334, 52, 266, 's', '[S] Sound: ' + SndModeName(gSndMode), 11);
  AmiMenuAddBtn(m, 334, 72, 266, 'v', '[V] Prose: ' + TextModeLabel, 11);
  AmiMenuAddBtn(m, 334, 92, 266, 'q', '[Q] Quit to AmigaDOS', 12);

  AmiFootBar('[Arrows/Click] Select   [Enter] Confirm   [1-3/S/V/Q] Shortcut');
  AmiTitleMenu := AmiMenuRun(m, '');
  sel := m.Sel;
end;

function AmiSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
var
  natSel, docSel, i, used, y: Integer;
  ch: Char;
  m: TAmiMenu;
  seed: LongInt;
  nid: TNationId;
  did, natDoc: TDoctrineId;
  tmpN: PNation;
begin
  AmiSetupNewGame := False;
  natSel := 1; { Default Orestia }
  New(tmpN);
  repeat
    nid := TNationId(natSel);
    InitSingleNation(nid, tmpN);
    AmiDrawScene(GFX_CITY_GOOD + Word(nid), nil, nil);
    AmiTitleBar('CHOOSE YOUR REALM -- ' + UpperStr(NationName(nid)));

    AmiMenuInit(m, 2, natSel);
    for i := 0 to NATION_COUNT - 1 do
      AmiMenuAdd(m, 8 + (i div 4) * 164, 18 + (i mod 4) * 14, 158, Chr(Ord('1') + i),
                 '[' + FmtInt(i + 1) + '] ' + NationShort(TNationId(i)), 15);

    { Right-hand rich realm dossier in 80-col HiRes! }
    UiFrameRect(342, 18, 631, 122, 6);
    UiText(350, 22, UpperStr(NationName(nid)), 14);
    UiText(350, 33, 'Capital: ' + NationCapital(nid) + ' (' + NationCurrency(nid) + ')', 11);
    UiText(350, 44, 'Prov:' + FmtInt(tmpN^.Provinces) + ' Pop:' + FmtPopK(tmpN^.TotalPop) +
           ' Doc:' + DocShort(tmpN^.Doctrine), 15);
    UiWrapText(350, 56, 34, 7, NationSocietyDesc(nid), 7, used);

    AmiFootBar('[Arrows/1-7/Click] Preview Realm   [Enter] Choose   [Esc] Back');
    AmiMenuDrawAll(m);
    ch := AmigaWaitEvent;
    if (ch = KEY_UP) or (ch = KEY_DOWN) or (ch = KEY_LEFT) or (ch = KEY_RIGHT) then
      natSel := MenuFindSpatial(m, ch)
    else if ch = KEY_CLICK then
    begin
      for i := 0 to m.Count - 1 do
        if (gMouseX >= m.Items[i].X) and (gMouseX < m.Items[i].X + m.Items[i].W) and
           (gMouseY >= m.Items[i].Y) and (gMouseY < m.Items[i].Y + m.Items[i].H) then
        begin
          if i = natSel then begin ch := KEY_ENTER; Break; end
          else natSel := i;
        end;
      if ch = KEY_ENTER then Break;
    end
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
    AmiDrawScene(GFX_SCENE_MUSTER, nil, nil);
    AmiTitleBar('MILITARY DOCTRINE FOR ' + UpperStr(NationShort(nid)));

    AmiMenuInit(m, 2, docSel);
    for i := 0 to DOCTRINE_COUNT - 1 do
      AmiMenuAdd(m, 8 + (i div 4) * 164, 18 + (i mod 4) * 14, 158, Chr(Ord('1') + i),
                 '[' + FmtInt(i + 1) + '] ' + DocShort(TDoctrineId(i)), 15);

    UiFrameRect(342, 18, 631, 122, 6);
    UiText(350, 22, UpperStr(DocName(did)), 14);
    if did = natDoc then
      UiText(350, 33, '(Native Doctrine of ' + NationShort(nid) + ')', 10)
    else
      UiText(350, 33, '(Custom Starting Doctrine)', 11);
    UiWrapText(350, 45, 34, 2, DocOrg(did), 15, used);
    y := 45 + used * 9 + 2;
    UiWrapText(350, y, 34, 3, '+ ' + DocStrengths(did), 10, used);
    Inc(y, used * 9 + 2);
    if y < 110 then UiWrapText(350, y, 34, 2, '- ' + DocWeaknesses(did), 12, used);

    AmiFootBar('[Arrows/1-7/Click] Preview Doctrine   [Enter] Begin Chronicle   [Esc] Back');
    AmiMenuDrawAll(m);
    ch := AmigaWaitEvent;
    if (ch = KEY_UP) or (ch = KEY_DOWN) or (ch = KEY_LEFT) or (ch = KEY_RIGHT) then
      docSel := MenuFindSpatial(m, ch)
    else if ch = KEY_CLICK then
    begin
      for i := 0 to m.Count - 1 do
        if (gMouseX >= m.Items[i].X) and (gMouseX < m.Items[i].X + m.Items[i].W) and
           (gMouseY >= m.Items[i].Y) and (gMouseY < m.Items[i].Y + m.Items[i].H) then
        begin
          if i = docSel then begin ch := KEY_ENTER; Break; end
          else docSel := i;
        end;
      if ch = KEY_ENTER then Break;
    end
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
  AmiSetupNewGame := True;
end;

{ ---- Save / Load / Leave Modals ---- }

function AmiSaveMenu(w: PWorld): Boolean;
var
  raw, nm, err, full: string;
begin
  AmiSaveMenu := False;
  if not AmiPromptStr('Save name (1-8 letters/digits, e.g. KAL1):', 'KAL1', raw) then Exit;
  if not CleanSaveName(raw, nm, err) then
  begin
    AmiNotice(False, err);
    Exit;
  end;
  full := SaveFullPath(nm);
  if SaveExists(full) then
    if not AmiConfirm('Overwrite existing save ' + nm + '?') then Exit;
  if SaveWorldBin(w, full, err) then
  begin
    AmiNotice(True, 'Chronicle saved to ' + nm);
    AmiSaveMenu := True;
  end
  else
    AmiNotice(False, err);
end;

function AmiLeaveGame(w: PWorld): Boolean;
var
  ch: Char;
begin
  AmiLeaveGame := False;
  ch := AmiAsk('Save this chronicle before leaving?', False, True);
  if ch = KEY_ESC then Exit;
  if ch = 'y' then
    if not AmiSaveMenu(w) then Exit;
  AmiLeaveGame := True;
end;

function AmiLoadMenu: Boolean;
var
  lst: PSaveList;
  m: TAmiMenu;
  i, showCnt: Integer;
  ch: Char;
  w2: PWorld;
  err: string;
begin
  AmiLoadMenu := False;
  New(lst);
  ListSaves(gSaveDir, lst^);
  if lst^.Count = 0 then
  begin
    Dispose(lst);
    AmiNotice(False, 'No saved chronicles (*.SAV) found.');
    Exit;
  end;

  AmigaSetLayout(LAYOUT_PAGE);
  UiClear(0);
  AmiTitleBar('LOAD SAVED CHRONICLE (' + FmtInt(lst^.Count) + ' found)');
  showCnt := lst^.Count;
  if showCnt > 12 then showCnt := 12;
  AmiMenuInit(m, 2, 0);
  for i := 0 to showCnt - 1 do
    AmiMenuAddBtn(m, 24 + (i div 6) * 304, 28 + (i mod 6) * 28, 288,
                  Chr(Ord('1') + i),
                  '[' + FmtInt(i + 1) + '] ' + lst^.Items[i].Name, 15);
  AmiFootBar('[Arrows/Click] Select Save   [Enter] Load   [Esc] Cancel');
  ch := AmiMenuRun(m, '');
  if (ch <> KEY_ESC) and (m.Sel >= 0) and (m.Sel < showCnt) then
  begin
    w2 := LoadWorldBin(SaveFullPath(lst^.Items[m.Sel].Name), err);
    if w2 <> nil then
    begin
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); end;
      gWorld := w2;
      AmiLoadMenu := True;
    end
    else AmiNotice(False, err);
  end;
  Dispose(lst);
end;

function AmiSaveLoadModal(w: PWorld): Boolean;
var
  m: TAmiMenu;
  ch: Char;
begin
  AmiSaveLoadModal := False;
  AmiPaneClear;
  UiTextCenter(26, 'CHRONICLE ARCHIVES -- SAVE OR LOAD', 14);
  AmiMenuInit(m, 2, 0);
  AmiMenuAddBtn(m, 84,  52, 210, '1', '[1] Save Current Game', 10);
  AmiMenuAddBtn(m, 346, 52, 210, '2', '[2] Load Saved Game', 11);
  AmiFootBar('[Arrows/Click/1-2] Choose   [Esc] Cancel');
  ch := AmiMenuRun(m, '');
  if ch = '1' then begin if AmiSaveMenu(w) then ; end
  else if ch = '2' then AmiSaveLoadModal := AmiLoadMenu;
end;

procedure AmiDrawSundial(w: PWorld; p: PNation; season: Byte; const stageText: string);
begin
  AmigaSetLayout(LAYOUT_ART);
  gAmiLastArt := AMI_ART_SUNDIAL;
  AmigaDrawSundialArt(season, w^.Core.Year, stageText);
  AmiTopBar(w, p);
  AmiPaneClear;
  UiTextCenter(42, 'THE WHEEL OF THE YEAR TURNS...', 14);
  UiTextCenter(60, Copy(stageText, 1, 70), 11);
  AmiFootBar('Simulating Year ' + FmtInt(w^.Core.Year) + '...');
  AmigaPresent;
  if not gScriptActive then DOSDelay(14);
end;

begin
  gWorld := nil;
  gSaveDir := '';
  gAmiLastArt := AMI_ART_NONE;
end.
