{$I KDefs.inc}
unit KGuiCore;

{ Persistent 320x200 graphical UI framework (Tandy 1000 / PCjr / EGA / CGA4).
  Mirrors the Go web UI: top status bar, art frieze band, interactive lower
  pane, full-page paginated reader, live interactive map, title & setup. }

interface

uses Dos, KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels,
     KSave, KGfx, KSound, KCliBase;

const
  GUI_ART_NONE    = 65535;
  GUI_ART_SUNDIAL = 65534;
  GUI_PANE_Y      = 118;
  GUI_FOOT_Y     = 189;
  GUI_COLS       = 51;
  MAX_MENU_ITEMS = 12;

type
  TGuiMenuItem = record
    X, Y, W: Integer;
    HotKey: Char;
    Text: string[52];
    FgCol: Byte;
    Framed: Boolean;
  end;

  TGuiMenu = record
    Count: Integer;
    Sel: Integer;
    Cols: Integer; { 1 = single list, 2 = 2-column grid (jump via Left/Right) }
    Items: array[0..MAX_MENU_ITEMS - 1] of TGuiMenuItem;
  end;

var
  gGuiLastArt: Word;
  gGuiSundialStep: Integer;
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
{ Shows a message of any length in a box and waits for a key }
procedure GuiNotice(ok: Boolean; const msg: string);
{ Reports an order: a short result goes in the status line, a long one in a box }
procedure GuiReport(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);

{ Arrow-key + shortcut highlight menu widget }
procedure GuiMenuInit(var m: TGuiMenu; cols: Integer; initSel: Integer);
procedure GuiMenuAdd(var m: TGuiMenu; x, y, w: Integer; key: Char;
                     const txt: string; fg: Byte);
procedure GuiMenuAddBtn(var m: TGuiMenu; x, y, w: Integer; key: Char;
                        const txt: string; fg: Byte);
procedure GuiMenuDrawItem(const m: TGuiMenu; idx: Integer; hi: Boolean);
procedure GuiMenuDrawAll(const m: TGuiMenu);
function GuiMenuRun(var m: TGuiMenu; const extraKeys: string): Char;

function GuiReadChoice: Char;
function GuiPromptStr(const prompt, defVal: string; var outS: string): Boolean;
function GuiPromptNum(const prompt: string; var val: LongInt): Boolean;
function GuiPromptFx(const prompt: string; var val: TFixed): Boolean;
{ Asks yes or no and returns 'y', 'n', or #27. Esc is ignored unless canEsc is set. }
function GuiAsk(const prompt: string; defaultNo, canEsc: Boolean): Char;
function GuiConfirm(const prompt: string): Boolean;    { Esc counts as no: for orders only }

procedure GuiPageBegin(const title: string; w: PWorld; p: PNation);
procedure GuiPageLn(const s: string; col: Byte);
procedure GuiPageWrap(const s: string; col: Byte);
procedure GuiPageEnd(const footMsg: string);

function GuiShowMap(w: PWorld; inCamp: Boolean; var envoyNat: TNationId): Char;
function GuiTitleMenu(var sel: Integer): Char;
function GuiSetupNewGame(hasSeed: Boolean; fixedSeed: LongInt): Boolean;
function GuiSaveMenu(w: PWorld): Boolean;       { True if the game was saved }
function GuiLeaveGame(w: PWorld): Boolean;      { offers to save; False if the player stays }
function GuiLoadMenu: Boolean;
function GuiSaveLoadModal(w: PWorld): Boolean;
procedure GuiDrawSundial(w: PWorld; p: PNation; season: Byte; const stageText: string);

implementation

const
  MapNatCol: array[0..6] of Byte = (11, 12, 7, 14, 13, 10, 6);
  MapTag: array[0..6] of string[3] = ('THA', 'ORE', 'KRA', 'ARD', 'QAR', 'VEL', 'SOL');

procedure GuiResetArtCache;
begin
  gGuiLastArt := GUI_ART_NONE;
  gGuiSundialStep := -1;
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
  GfxFillRect(0, 114, 319, 115, 0);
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
  if gGuiLastArt <> artId then
  begin
    GfxBeginFrame;
    GuiTopBar(w, p);
    GfxDrawArt(artId, 10);
    gGuiLastArt := artId;
    GuiPaneClear;
  end
  else
  begin
    GuiTopBar(w, p);
    GuiPaneClear;
  end;
end;

procedure GuiToast(ok: Boolean; const msg: string);
var
  col: Byte;
  tag: string[4];
begin
  GfxFillRect(0, 178, 319, 187, 0);
  if ok then begin col := 10; tag := 'OK: '; end
  else begin col := 12; tag := '!!: '; end;
  GfxText57(4, 179, FitStr(tag + msg, 52), col);
end;

procedure GuiNotice(ok: Boolean; const msg: string);
var
  n, top: Integer;
  col: Byte;
begin
  if ok then col := 15 else col := 12;
  if ok and (gWorld <> nil) then GuiTopBar(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId]);
  GfxWrapText(0, 0, 46, 6, msg, GFX_MEASURE, n);
  top := 176 - n * 8;
  GfxFillRect(0, 117, 319, 187, 0);
  GfxFillRect(14, top, 305, 185, GuiBarBgCol);
  GfxDrawBox(14, top, 305, 185, 14);
  GfxWrapText(21, top + 5, 46, 6, msg, col, n);
  GuiFootBar('[Any key] Continue');
  if GuiReadChoice = #0 then ;
end;

procedure GuiReport(var lastOk: Boolean; var lastMsg: string; ok: Boolean; const msg: string);
begin
  if ok then SfxClick;
  lastOk := ok;
  if Length(msg) <= 48 then lastMsg := msg
  else
  begin
    lastMsg := '';
    GuiNotice(ok, msg);
  end;
end;

function GuiReadChoice: Char;
var
  ext: Boolean;
  ch: Char;
begin
  GfxEndFrame;
  ch := GfxReadKey(ext);
  if ext then GuiReadChoice := #0
  else if (ch >= 'A') and (ch <= 'Z') then GuiReadChoice := Chr(Ord(ch) + 32)
  else GuiReadChoice := ch;
end;

{ ---- Arrow-Key + Hotkey Highlight Menu Widget ---- }

procedure GuiMenuInit(var m: TGuiMenu; cols: Integer; initSel: Integer);
begin
  m.Count := 0;
  m.Sel := initSel;
  if cols < 1 then cols := 1;
  m.Cols := cols;
end;

procedure GuiMenuAdd(var m: TGuiMenu; x, y, w: Integer; key: Char;
                     const txt: string; fg: Byte);
begin
  if m.Count >= MAX_MENU_ITEMS then Exit;
  if (key >= 'A') and (key <= 'Z') then key := Chr(Ord(key) + 32);
  m.Items[m.Count].X := x;
  m.Items[m.Count].Y := y;
  m.Items[m.Count].W := w;
  m.Items[m.Count].HotKey := key;
  m.Items[m.Count].Text := Copy(txt, 1, 52);
  m.Items[m.Count].FgCol := fg;
  m.Items[m.Count].Framed := False;
  Inc(m.Count);
end;

procedure GuiMenuAddBtn(var m: TGuiMenu; x, y, w: Integer; key: Char;
                        const txt: string; fg: Byte);
begin
  GuiMenuAdd(m, x, y, w, key, txt, fg);
  if m.Count > 0 then m.Items[m.Count - 1].Framed := True;
end;

procedure GuiMenuDrawItem(const m: TGuiMenu; idx: Integer; hi: Boolean);
var
  it: TGuiMenuItem;
  bg, fg: Byte;
  maxCh: Integer;
begin
  if (idx < 0) or (idx >= m.Count) then Exit;
  it := m.Items[idx];
  if hi then
  begin
    bg := 14; { Solid bright yellow on Tandy, EGA, AND CGA4! }
    fg := 0;  { Crisp black text on gold highlight }
  end
  else
  begin
    if it.Framed then bg := GuiBarBgCol else bg := 0;
    fg := it.FgCol;
  end;
  GfxFillRect(it.X - 2, it.Y - 1, it.X + it.W - 1, it.Y + 7, bg);
  if it.Framed then
  begin
    if hi then GfxDrawBox(it.X - 2, it.Y - 1, it.X + it.W - 1, it.Y + 7, 15)
    else GfxDrawBox(it.X - 2, it.Y - 1, it.X + it.W - 1, it.Y + 7, 14);
    maxCh := (it.W - 6) div 6;
    if maxCh < 1 then maxCh := 1;
    GfxText57(it.X + 3, it.Y, Copy(it.Text, 1, maxCh), fg);
  end
  else
  begin
    maxCh := (it.W - 1) div 6;
    if maxCh < 1 then maxCh := 1;
    GfxText57(it.X, it.Y, Copy(it.Text, 1, maxCh), fg);
  end;
end;

procedure GuiMenuDrawAll(const m: TGuiMenu);
var
  i: Integer;
begin
  if m.Count <= 0 then Exit;
  for i := 0 to m.Count - 1 do
    GuiMenuDrawItem(m, i, i = m.Sel);
end;

function MenuFindSpatial(const m: TGuiMenu; dir: Char): Integer;
var
  i, curX0, curX1, curCx, curY: Integer;
  itX0, itX1, itCx, dy, dx, ov, best, bestY, bestDx, bestVal, sc: Integer;
  sameCol, sideBySide: Boolean;
begin
  MenuFindSpatial := m.Sel;
  if m.Count <= 1 then Exit;
  curX0 := m.Items[m.Sel].X;
  curX1 := curX0 + m.Items[m.Sel].W;
  curCx := curX0 + (m.Items[m.Sel].W shr 1);
  curY := m.Items[m.Sel].Y;
  best := -1;

  if dir = #72 then { Up: nearest row above overlapping horizontally, else wrap to bottom }
  begin
    bestY := -32000; bestDx := 32000;
    for i := 0 to m.Count - 1 do
    begin
      if i = m.Sel then Continue;
      itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
      itCx := itX0 + (m.Items[i].W shr 1);
      ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
      sameCol := (m.Cols = 1) or (ov > 0);
      if sameCol and (m.Items[i].Y < curY) then
      begin
        dx := Abs(itCx - curCx);
        if (m.Items[i].Y > bestY) or ((m.Items[i].Y = bestY) and (dx < bestDx)) then
        begin bestY := m.Items[i].Y; bestDx := dx; best := i; end;
      end;
    end;
    if best < 0 then
    begin
      bestY := -32000; bestDx := 32000;
      for i := 0 to m.Count - 1 do
      begin
        if i = m.Sel then Continue;
        itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
        itCx := itX0 + (m.Items[i].W shr 1);
        ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
        sameCol := (m.Cols = 1) or (ov > 0);
        if sameCol then
        begin
          dx := Abs(itCx - curCx);
          if (m.Items[i].Y > bestY) or ((m.Items[i].Y = bestY) and (dx < bestDx)) then
          begin bestY := m.Items[i].Y; bestDx := dx; best := i; end;
        end;
      end;
    end;
  end
  else if dir = #80 then { Down: nearest row below overlapping horizontally, else wrap to top }
  begin
    bestY := 32000; bestDx := 32000;
    for i := 0 to m.Count - 1 do
    begin
      if i = m.Sel then Continue;
      itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
      itCx := itX0 + (m.Items[i].W shr 1);
      ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
      sameCol := (m.Cols = 1) or (ov > 0);
      if sameCol and (m.Items[i].Y > curY) then
      begin
        dx := Abs(itCx - curCx);
        if (m.Items[i].Y < bestY) or ((m.Items[i].Y = bestY) and (dx < bestDx)) then
        begin bestY := m.Items[i].Y; bestDx := dx; best := i; end;
      end;
    end;
    if best < 0 then
    begin
      bestY := 32000; bestDx := 32000;
      for i := 0 to m.Count - 1 do
      begin
        if i = m.Sel then Continue;
        itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
        itCx := itX0 + (m.Items[i].W shr 1);
        ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
        sameCol := (m.Cols = 1) or (ov > 0);
        if sameCol then
        begin
          dx := Abs(itCx - curCx);
          if (m.Items[i].Y < bestY) or ((m.Items[i].Y = bestY) and (dx < bestDx)) then
          begin bestY := m.Items[i].Y; bestDx := dx; best := i; end;
        end;
      end;
    end;
  end
  else if dir = #77 then { Right: non-overlapping column to the right on nearest row, else wrap }
  begin
    bestVal := 32000;
    for i := 0 to m.Count - 1 do
    begin
      if i = m.Sel then Continue;
      itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
      itCx := itX0 + (m.Items[i].W shr 1);
      ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
      dx := itCx - curCx;
      sideBySide := ((m.Cols = 1) and (dx > 48)) or ((m.Cols > 1) and (ov <= 0) and (dx > 0));
      if sideBySide then
      begin
        dy := Abs(m.Items[i].Y - curY);
        sc := dy * 8 + dx;
        if sc < bestVal then begin bestVal := sc; best := i; end;
      end;
    end;
    if best < 0 then
    begin
      bestVal := 32000;
      for i := 0 to m.Count - 1 do
      begin
        if i = m.Sel then Continue;
        itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
        itCx := itX0 + (m.Items[i].W shr 1);
        ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
        sideBySide := ((m.Cols = 1) and (itCx < curCx - 48)) or
                      ((m.Cols > 1) and (ov <= 0) and (itCx < curCx));
        if sideBySide then
        begin
          dy := Abs(m.Items[i].Y - curY);
          sc := dy * 8 + itCx;
          if sc < bestVal then begin bestVal := sc; best := i; end;
        end;
      end;
    end;
  end
  else if dir = #75 then { Left: non-overlapping column to the left on nearest row, else wrap }
  begin
    bestVal := 32000;
    for i := 0 to m.Count - 1 do
    begin
      if i = m.Sel then Continue;
      itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
      itCx := itX0 + (m.Items[i].W shr 1);
      ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
      dx := curCx - itCx;
      sideBySide := ((m.Cols = 1) and (dx > 48)) or ((m.Cols > 1) and (ov <= 0) and (dx > 0));
      if sideBySide then
      begin
        dy := Abs(m.Items[i].Y - curY);
        sc := dy * 8 + dx;
        if sc < bestVal then begin bestVal := sc; best := i; end;
      end;
    end;
    if best < 0 then
    begin
      bestVal := 32000;
      for i := 0 to m.Count - 1 do
      begin
        if i = m.Sel then Continue;
        itX0 := m.Items[i].X; itX1 := itX0 + m.Items[i].W;
        itCx := itX0 + (m.Items[i].W shr 1);
        ov := MinI(curX1, itX1) - MaxI(curX0, itX0);
        sideBySide := ((m.Cols = 1) and (itCx > curCx + 48)) or
                      ((m.Cols > 1) and (ov <= 0) and (itCx > curCx));
        if sideBySide then
        begin
          dy := Abs(m.Items[i].Y - curY);
          sc := dy * 8 + (320 - itCx);
          if sc < bestVal then begin bestVal := sc; best := i; end;
        end;
      end;
    end;
  end;

  if best >= 0 then MenuFindSpatial := best;
end;

function GuiMenuRun(var m: TGuiMenu; const extraKeys: string): Char;
var
  i, oldSel: Integer;
  ch: Char;
  ext: Boolean;
begin
  if m.Count <= 0 then begin GfxEndFrame; GuiMenuRun := #27; Exit; end;
  if (m.Sel < 0) or (m.Sel >= m.Count) then m.Sel := 0;
  GuiMenuDrawAll(m);
  GfxEndFrame;
  repeat
    ch := GfxReadKey(ext);
    if ext then
    begin
      oldSel := m.Sel;
      if (ch = #72) or (ch = #80) or (ch = #75) or (ch = #77) then
        m.Sel := MenuFindSpatial(m, ch);
      if m.Sel <> oldSel then
      begin
        GuiMenuDrawItem(m, oldSel, False);
        GuiMenuDrawItem(m, m.Sel, True);
        GfxFlushKeys;
      end;
      Continue;
    end;
    if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
    if (ch = #13) or (ch = ' ') then
    begin
      GuiMenuRun := m.Items[m.Sel].HotKey;
      Exit;
    end;
    if ch = #27 then
    begin
      GuiMenuRun := #27;
      Exit;
    end;
    for i := 0 to m.Count - 1 do
      if (m.Items[i].HotKey <> #0) and (ch = m.Items[i].HotKey) then
      begin
        if i <> m.Sel then
        begin
          GuiMenuDrawItem(m, m.Sel, False);
          m.Sel := i;
          GuiMenuDrawItem(m, m.Sel, True);
        end;
        GuiMenuRun := ch;
        Exit;
      end;
    if (Length(extraKeys) > 0) and (Pos(ch, extraKeys) > 0) then
    begin
      GuiMenuRun := ch;
      Exit;
    end;
  until False;
end;

function GuiPromptStr(const prompt, defVal: string; var outS: string): Boolean;
var
  s: string;
  ch: Char;
  ext: Boolean;
  cx, posX: Integer;
begin
  GuiPromptStr := False;
  s := Copy(defVal, 1, 40);

  { Draw the modal dialog frame ONCE; only the active edit cell updates while typing }
  GfxFillRect(0, 143, 319, 187, 0);
  GfxFillRect(14, 144, 305, 184, GuiBarBgCol);
  GfxDrawBox(14, 144, 305, 184, 14);
  GfxText57(20, 150, Copy(prompt, 1, 46), 14);
  GfxFillRect(20, 161, 299, 171, 0);
  GfxText57(23, 163, Copy(s + '_', 1, 45), 15);
  GfxText57(20, 174, '[Enter] Accept   [Esc] Cancel', 11);
  GfxEndFrame;

  repeat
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
      if Length(s) > 0 then
      begin
        Delete(s, Length(s), 1);
        posX := 23 + Length(s) * 6;
        GfxFillRect(posX, 162, posX + 12, 170, 0);
        GfxText57(posX, 163, '_', 15);
      end;
    end
    else if (ch >= ' ') and (ch <= '~') and (Length(s) < 40) then
    begin
      cx := Length(s);
      s := s + ch;
      posX := 23 + cx * 6;
      GfxFillRect(posX, 162, posX + 12, 170, 0);
      GfxText57(posX, 163, ch + '_', 15);
    end;
  until False;
end;

function GuiPromptNum(const prompt: string; var val: LongInt): Boolean;
var
  s: string;
begin
  GuiPromptNum := False;
  if (not GuiPromptStr(prompt, '', s)) or (Length(s) = 0) then Exit;
  if ParseLong(s, val) then GuiPromptNum := True
  else GuiNotice(False, 'Please type a whole number, such as 500.');
end;

function GuiPromptFx(const prompt: string; var val: TFixed): Boolean;
var
  s: string;
begin
  GuiPromptFx := False;
  if (not GuiPromptStr(prompt, '', s)) or (Length(s) = 0) then Exit;
  if ParseFixed(s, val) then GuiPromptFx := True
  else GuiNotice(False, 'Please type a number, such as 20.');
end;

function GuiAsk(const prompt: string; defaultNo, canEsc: Boolean): Char;
var
  ch: Char;
  m: TGuiMenu;
begin
  GfxFillRect(0, 153, 319, 187, 0);
  GfxFillRect(14, 154, 305, 185, GuiBarBgCol);
  GfxDrawBox(14, 154, 305, 185, 14);
  GfxText57Center(159, Copy(prompt, 1, 47), 14);
  if canEsc then GuiFootBar('[Arrows/Y/N] Choose  [Enter] Confirm  [Esc] Back')
  else GuiFootBar('[Arrows/Y/N] Choose  [Enter] Confirm');
  GuiMenuInit(m, 2, Ord(defaultNo));
  GuiMenuAdd(m, 84, 172, 64, 'y', '[Y] Yes', 15);
  GuiMenuAdd(m, 174, 172, 60, 'n', '[N] No', 15);
  repeat
    ch := GuiMenuRun(m, '');
  until canEsc or (ch <> #27);
  GuiAsk := ch;
end;

function GuiConfirm(const prompt: string): Boolean;
begin
  GuiConfirm := GuiAsk(prompt, False, True) = 'y';
end;

{ ---- Paginated Full-Page Text Reader (21 lines x 51 chars) ---- }

procedure GuiPageWaitMore;
var
  ch: Char;
begin
  GuiFootBar('[Space/Enter] Next Page    [Esc] Close');
  ch := GuiReadChoice;
  if ch = #27 then
  begin
    gGuiPageRow := -99;
    Exit;
  end;
  GuiFullClear;
  gGuiPageRow := 0;
end;

procedure GuiPageBegin(const title: string; w: PWorld; p: PNation);
begin
  GfxBeginFrame;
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

{ ---- Interactive Live Dynamic Map Screen (Flashing Player Capital) ---- }

function GuiShowMap(w: PWorld; inCamp: Boolean; var envoyNat: TNationId): Char;
var
  sel: TNationId;
  ch: Char;
  ext, flashOn, firstDraw: Boolean;
  i, x: Integer;
  n: PNation;
  info, st: string;
  lastTick, nowTick: LongInt;
begin
  { Returns 'h' (Council Hall), 'e' (Envoys to envoyNat), '0' (End Year), or #27 (Back) }
  if (envoyNat >= 0) and (envoyNat < NATION_COUNT) then sel := envoyNat
  else if w <> nil then sel := w^.Core.PlayerId
  else sel := NAT_THALASSOS;
  envoyNat := NAT_NONE;
  GuiShowMap := 'h';
  gGuiLastArt := GUI_ART_NONE;
  firstDraw := True;
  repeat
    GfxBeginFrame;
    GfxDrawMap(w, 0, sel, not firstDraw);
    firstDraw := False;
    GfxFillRect(0, 160, 319, 199, 0);
    GfxHLine(0, 319, 160, 14);
    x := 6;
    for i := 0 to 6 do
    begin
      if i = sel then
      begin
        GfxFillRect(x - 2, 161, x + 41, 169, 14);
        GfxFillRect(x, 162, x + 5, 167, MapNatCol[i]);
        GfxDrawBox(x, 162, x + 5, 167, 0);
        GfxText57(x + 8, 162, FmtInt(i + 1) + MapTag[i], 0);
      end
      else
      begin
        GfxFillRect(x, 162, x + 5, 167, MapNatCol[i]);
        GfxText57(x + 8, 162, FmtInt(i + 1) + MapTag[i], 15);
      end;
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
        if sel = w^.Core.PlayerId then st := ' [YOUR REALM]'
        else
        begin
          if w^.AtWar(w^.Core.PlayerId, sel) then st := st + ' WAR';
          if w^.IsAllied(w^.Core.PlayerId, sel) then st := st + ' ALLY';
          if w^.HasTrade(w^.Core.PlayerId, sel) then st := st + ' TRD';
          if w^.TruceYears(w^.Core.PlayerId, sel) > 0 then
            st := st + ' TRUCE ' + FmtInt(w^.TruceYears(w^.Core.PlayerId, sel)) + 'y';
          if w^.Core.Tributes[sel].Overlord = w^.Core.PlayerId then
            st := st + ' TRIB(' + FmtFx0(w^.Core.Tributes[sel].Amount) + 'c)'
          else if w^.Core.Tributes[w^.Core.PlayerId].Overlord = sel then
            st := st + ' OVLRD';
        end;
        info := NationShort(sel) + ' Pr:' + FmtInt(n^.Provinces) +
                ' Pop:' + FmtPopK(n^.TotalPop) + ' Arm:' + FmtComma(n^.StandingTroops) + st;
      end;
      GfxText57(4, 171, Copy(info, 1, 52), 14);
      if inCamp then
      begin
        GfxText57(4, 180, 'Yr ' + FmtInt(w^.Core.Year) + ' | ' +
                  ClimateName(w^.Core.ClimatePhase) + ' | Campaigns: ' + FmtInt(w^.CampCount), 11);
        GuiFootBar('[Arrows/1-7] Realm  [0] End Year  [Esc] Camp');
      end
      else if (sel <> w^.Core.PlayerId) and n^.IsAlive then
      begin
        GfxText57(4, 180, 'Rel:' + FmtSigned(w^.Core.Relations[w^.Core.PlayerId, sel]) +
                  ' | Cap:' + FmtFx0(n^.Greer.Capital) + ' | [Enter/E] Envoys', 11);
        GuiFootBar('[Arrows/1-7] Realm  [Enter] Envoys  [H] Council Hall');
      end
      else
      begin
        GfxText57(4, 180, 'Yr ' + FmtInt(w^.Core.Year) + ' | ' +
                  ClimateName(w^.Core.ClimatePhase) + ' | Campaigns: ' + FmtInt(w^.CampCount) +
                  ' | [Enter] Hall', 11);
        GuiFootBar('[Arrows/1-7] Realm [Enter/H] Council Hall [0] End');
      end;
    end
    else
    begin
      GfxText57Center(171, NationName(sel) + ' (' + NationCapital(sel) + ')', 14);
      GfxText57Center(180, 'The Continent of Kalyria & Gulf of Saron', 11);
      GuiFootBar('[Arrows/1-7] Browse Realms   [Esc/Enter] Back');
    end;

    { Flip completed EGA back-page before starting capital pulse }
    GfxEndFrame;
    SfxPlayPending;
    { Flash player capital dot smoothly while waiting for a key }
    flashOn := True;
    lastTick := MemL[$0040:$006C];
    while not GfxKeyPressed do
    begin
      if w <> nil then
      begin
        nowTick := MemL[$0040:$006C];
        if (nowTick - lastTick >= 6) or (nowTick < lastTick) then
        begin
          lastTick := nowTick;
          flashOn := not flashOn;
          if flashOn then GfxDrawCapDot(w^.Core.PlayerId, 0, 14, 15)
          else GfxDrawCapDot(w^.Core.PlayerId, 0, 12, 0);
        end;
      end;
    end;

    ch := GfxReadKey(ext);
    if ext then
    begin
      if (ch = #75) or (ch = #72) then sel := (sel + NATION_COUNT - 1) mod NATION_COUNT
      else if (ch = #77) or (ch = #80) then sel := (sel + 1) mod NATION_COUNT;
      Continue;
    end;
    if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
    if (ch >= '1') and (ch <= '7') then sel := TNationId(Ord(ch) - Ord('1'))
    else if inCamp and (ch in [#13, 'e']) then Exit
    else if (ch = 'e') and (w <> nil) and (sel <> w^.Core.PlayerId) and w^.Nations[sel]^.IsAlive then
    begin
      envoyNat := sel;
      GuiShowMap := 'e';
      Exit;
    end
    else if (ch = #13) and (w <> nil) and (sel <> w^.Core.PlayerId) and w^.Nations[sel]^.IsAlive then
    begin
      envoyNat := sel;
      GuiShowMap := 'e';
      Exit;
    end
    else if (ch = '0') and (w <> nil) then
    begin
      GuiShowMap := '0';
      Exit;
    end
    else if (ch = 'h') or (ch = #13) or (ch = ' ') or (ch = #27) or (ch = 'm') or (ch = 'q') then
    begin
      if ch = #27 then GuiShowMap := #27 else GuiShowMap := 'h';
      Exit;
    end;
  until False;
end;

{ ---- Title Screen (with Arrow-Key Highlight + Shortcuts) ---- }

function GuiTitleMenu(var sel: Integer): Char;
var
  m: TGuiMenu;
begin
  gGuiLastArt := GUI_ART_NONE;
  GfxBeginFrame;
  GfxClear(0);
  GfxDrawArt(GFX_TITLE, 2);
  GfxDrawBox(2, 117, 317, 187, 6);
  GfxDrawBox(4, 119, 315, 185, 14);
  GfxText88Center(123, 'KALYRIA: THE LONG DESCENT', 14);

  GuiMenuInit(m, 2, sel);
  GuiMenuAdd(m, 12, 136, 148, '1', '[1] Begin New Chronicle', 15);
  GuiMenuAdd(m, 12, 146, 148, '3', '[3] Reference Map', 15);
  GuiMenuAdd(m, 12, 156, 298, 'g', '[G] Graphics: ' + GfxModeName(gGfxMode), 11);
  GuiMenuAdd(m, 12, 166, 222, 's', '[S] Sound: ' + SndModeName(gSndMode), 11);
  GuiMenuAdd(m, 168, 136, 142, '2', '[2] Load Chronicle', 15);
  GuiMenuAdd(m, 168, 146, 142, 'v', '[V] Text: ' + TextModeLabel, 11);
  GuiMenuAdd(m, 240, 166, 70, 'q', '[Q] Quit', 12);

  GuiFootBar('[Arrows] Move  [Enter] Select  [1-3/G/S/V/Q] Key');
  GuiTitleMenu := GuiMenuRun(m, '');
  sel := m.Sel;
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
  docTitle: string;
begin
  GuiSetupNewGame := False;
  selNat := NAT_THALASSOS;
  New(tmpN);
  gGuiLastArt := GUI_ART_NONE;

  { Step 1: Browse the 7 civilizations with live City Panoramas }
  repeat
    InitSingleNation(selNat, tmpN);
    if gGuiLastArt <> GFX_CITY_GOOD + Word(selNat) then
    begin
      GfxBeginFrame;
      GuiTitleBar('CHOOSE CIVILIZATION (' + FmtInt(selNat + 1) + '/7): ' + UpperStr(NationShort(selNat)));
      GfxDrawArt(GFX_CITY_GOOD + Word(selNat), 10);
      gGuiLastArt := GFX_CITY_GOOD + Word(selNat);
    end
    else
      GuiTitleBar('CHOOSE CIVILIZATION (' + FmtInt(selNat + 1) + '/7): ' + UpperStr(NationShort(selNat)));
    GuiPaneClear;
    GfxText57(4, 119, NationName(selNat) + ' -- ' + NationCapital(selNat), 14);
    GfxText57(4, 128, 'Prov:' + FmtInt(tmpN^.Provinces) + '  Pop:' + FmtPopK(tmpN^.TotalPop) +
              '  Soil:' + FmtFx0(tmpN^.Greer.SoilFertility) + '  Cap:' + FmtFx0(tmpN^.Greer.Capital), 15);
    GfxText57(4, 137, 'Native doctrine: ' + DocShort(tmpN^.Doctrine) +
              ' | Coin: ' + NationCurrency(selNat), 11);
    GfxWrapText(4, 148, GUI_COLS, 4, NationSocietyDesc(selNat), 7, used);
    GuiFootBar('[<-/-> 1-7] Browse [M] Map [Enter] Pick [Esc] Back');
    GfxEndFrame;

    ch := GfxReadKey(ext);
    if ext then
    begin
      if ch = #75 then selNat := (selNat + NATION_COUNT - 1) mod NATION_COUNT
      else if ch = #77 then selNat := (selNat + 1) mod NATION_COUNT;
      Continue;
    end;
    if (ch >= 'A') and (ch <= 'Z') then ch := Chr(Ord(ch) + 32);
    if (ch >= '1') and (ch <= '7') then selNat := TNationId(Ord(ch) - Ord('1'))
    else if ch = 'm' then begin if GuiShowMap(nil, False, dummyEnv) = #0 then ; end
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
    docTitle := 'DOCTRINE ' + FmtInt(selDoc + 1) + '/7';
    if selDoc = natDoc then docTitle := docTitle + ' -- NATIVE TO ' + UpperStr(NationShort(selNat))
    else docTitle := docTitle + ' FOR ' + UpperStr(NationShort(selNat));
    if gGuiLastArt <> GFX_SC_MUSTER then
    begin
      GfxBeginFrame;
      GuiTitleBar(docTitle);
      GfxDrawArt(GFX_SC_MUSTER, 10);
      gGuiLastArt := GFX_SC_MUSTER;
    end
    else
      GuiTitleBar(docTitle);
    GuiPaneClear;
    GfxText57(4, 119, DocName(selDoc), 14);
    GfxWrapText(4, 128, GUI_COLS, 2, 'Org: ' + DocOrg(selDoc), 15, used);
    GfxWrapText(4, 146, GUI_COLS, 2, '+ ' + DocStrengths(selDoc), 10, used);
    GfxWrapText(4, 164, GUI_COLS, 2, '- ' + DocWeaknesses(selDoc), 12, used);
    GuiFootBar('[<-/-> 1-7] Browse  [Enter] Begin Rule  [Esc] Back');
    GfxEndFrame;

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

function GuiSaveMenu(w: PWorld): Boolean;
var
  nm, typed, path, err: string;
begin
  GuiSaveMenu := False;
  GuiEnsureSaveDir;
  typed := 'KAL' + FmtInt(w^.Core.Year);
  repeat
    if not GuiPromptStr('Name for this save (8 letters or digits):', typed, nm) then Exit;
    if Length(nm) = 0 then nm := 'KAL' + FmtInt(w^.Core.Year);
    typed := nm;
    if not CleanSaveName(typed, nm, err) then GuiNotice(False, err)
    else
    begin
      path := gSaveDir + '\' + nm;
      if (not SaveExists(path)) or (GuiAsk(nm + ' exists. Replace it?', True, True) = 'y') then
      begin
        if SaveWorldBin(w, path, err) then
        begin
          GuiSaveMenu := True;
          GuiNotice(True, 'Saved as ' + nm + '.');
          Exit;
        end;
        GuiNotice(False, 'The game was NOT saved. ' + err);
      end;
    end;
  until False;
end;

function GuiLeaveGame(w: PWorld): Boolean;
var
  ch: Char;
  m: TGuiMenu;
begin
  GfxFillRect(0, 139, 319, 187, 0);
  GfxFillRect(14, 154, 305, 185, GuiBarBgCol);
  GfxDrawBox(14, 154, 305, 185, 14);
  GfxText57Center(159, 'Save the chronicle before leaving?', 14);
  GuiFootBar('[Arrows/Y/N] Choose  [Enter] Confirm  [Esc] Stay');
  GuiMenuInit(m, 3, 0);
  GuiMenuAdd(m, 26, 172, 64, 'y', '[Y] Save', 15);
  GuiMenuAdd(m, 110, 172, 100, 'n', '[N] Do not save', 15);
  GuiMenuAdd(m, 230, 172, 64, 'c', '[C] Stay', 15);
  ch := GuiMenuRun(m, '');
  if ch = 'y' then GuiLeaveGame := GuiSaveMenu(w)
  else GuiLeaveGame := ch = 'n';
end;

function GuiLoadMenu: Boolean;
const
  PER_PAGE = 9;
var
  lst: PSaveList;
  first, cnt, i, pick: Integer;
  ch: Char;
  path, err: string;
  w2: PWorld;
  m: TGuiMenu;
begin
  GuiLoadMenu := False;
  GuiEnsureSaveDir;
  New(lst);
  ListSaves(gSaveDir, lst^);
  if lst^.Count = 0 then
  begin
    Dispose(lst);
    GfxBeginFrame;
    GuiTitleBar('LOAD SAVED CHRONICLE');
    GuiFullClear;
    GfxText57Center(90, 'There are no saved chronicles yet.', 12);
    GuiFootBar('[Any key] Back');
    if GuiReadChoice = #0 then ;
    Exit;
  end;
  first := 0;
  pick := -1;
  repeat
    cnt := MinI(PER_PAGE, lst^.Count - first);
    GfxBeginFrame;
    GuiTitleBar('LOAD SAVED CHRONICLE');
    GuiFullClear;
    GfxText57(16, 18, 'Saved chronicles, newest first (' + FmtInt(first + 1) + '-' +
              FmtInt(first + cnt) + ' of ' + FmtInt(lst^.Count) + '):', 14);
    GuiMenuInit(m, 1, 0);
    for i := 0 to cnt - 1 do
      GuiMenuAdd(m, 24, 34 + i * 12, 260, Chr(Ord('1') + i),
                 '[' + FmtInt(i + 1) + ']  ' + lst^.Items[first + i].Name, 15);
    if lst^.Count > PER_PAGE then
    begin
      if first + cnt < lst^.Count then
        GuiMenuAdd(m, 24, 148, 260, 'm', '[M]  More: older chronicles', 11)
      else
        GuiMenuAdd(m, 24, 148, 260, 'm', '[M]  Back to the newest', 11);
    end;
    GuiFootBar('[Arrows/1-' + FmtInt(cnt) + '] Select   [Enter] Load   [Esc] Cancel');
    ch := GuiMenuRun(m, '');
    if ch = 'm' then
    begin
      Inc(first, PER_PAGE);
      if first >= lst^.Count then first := 0;
    end
    else if (ch >= '1') and (ch <= '9') then
    begin
      pick := first + Ord(ch) - Ord('1');
      path := gSaveDir + '\' + lst^.Items[pick].Name;
      w2 := LoadWorldBin(path, err);
      if w2 <> nil then
      begin
        if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); end;
        gWorld := w2;
        GuiLoadMenu := True;
        Break;
      end;
      GuiNotice(False, lst^.Items[pick].Name + ' could not be loaded. ' + err);
    end;
  until ch = #27;
  Dispose(lst);
end;

function GuiSaveLoadModal(w: PWorld): Boolean;
var
  ch: Char;
  m: TGuiMenu;
begin
  GuiSaveLoadModal := False;
  GfxFillRect(0, 143, 319, 187, 0);
  GfxFillRect(30, 144, 289, 185, GuiBarBgCol);
  GfxDrawBox(30, 144, 289, 185, 14);
  GfxText57Center(149, 'SAVE / LOAD CHRONICLE', 14);
  GuiFootBar('[Arrows/1-2] Select  [Enter] Pick  [Esc] Cancel');
  GuiMenuInit(m, 2, 0);
  GuiMenuAdd(m, 44, 163, 100, '1', '[1] Save Game', 15);
  GuiMenuAdd(m, 162, 163, 100, '2', '[2] Load Game', 15);
  ch := GuiMenuRun(m, '');
  if ch = '1' then begin if GuiSaveMenu(w) then ; end
  else if ch = '2' then GuiSaveLoadModal := GuiLoadMenu;
end;

{ ---- Classical Hemicycle Sundial & Revolving Sun Arc (Year Passage) ---- }

const
  { 12 sun positions arcing East -> Zenith -> West across sky (cx=160, cy=92) }
  SunArcX: array[0..11] of Integer = (60, 72, 90, 112, 136, 160, 184, 208, 230, 248, 260, 268);
  SunArcY: array[0..11] of Integer = (82, 62, 46,  35,  29,  27,  29,  35,  46,  62,  82,  90);
  { Shadow tip on marble dial face opposite the sun (gnomon base at 160, 146) }
  ShadX: array[0..11] of Integer   = (224, 218, 206, 190, 174, 160, 146, 130, 114, 102,  96,  92);
  ShadY: array[0..11] of Integer   = (142, 130, 118, 110, 105, 103, 105, 110, 118, 130, 142, 146);
  SeasonNames: array[0..3] of string[8] = ('SPRING', 'SUMMER', 'AUTUMN', 'WINTER');

procedure DrawSunDisc(cx, cy: Integer; col: Byte);
var
  dx, dy: Integer;
begin
  for dy := -5 to 5 do
    for dx := -5 to 5 do
      if dx * dx + dy * dy <= 25 then
        GfxPutPix(cx + dx, cy + dy, col);
  GfxDrawLine(cx - 8, cy, cx - 6, cy, col);
  GfxDrawLine(cx + 6, cy, cx + 8, cy, col);
  GfxDrawLine(cx, cy - 8, cx, cy - 6, col);
  GfxDrawLine(cx, cy + 6, cx, cy + 8, col);
  GfxPutPix(cx - 6, cy - 6, col); GfxPutPix(cx + 6, cy - 6, col);
  GfxPutPix(cx - 6, cy + 6, col); GfxPutPix(cx + 6, cy + 6, col);
end;

procedure GuiDrawSundial(w: PWorld; p: PNation; season: Byte; const stageText: string);
var
  step, firstStep, lastStep, i, sx, sy: Integer;
  skyCol, sunCol: Byte;
  sFoot: string;
  inPlace: Boolean;
begin
  if season > 3 then season := 3;
  inPlace := (gGuiLastArt = GUI_ART_SUNDIAL) and (gGfxMode <> GFX_EGA320);

  if gGfxMode = GFX_CGA4 then
  begin
    case season of
      0: begin skyCol := 1; sunCol := 14; end; { Spring: green/black dither }
      1: begin skyCol := 2; sunCol := 14; end; { Summer: bright green sky }
      2: begin skyCol := 5; sunCol := 14; end; { Autumn: red/black dusk }
    else begin skyCol := 0; sunCol := 14; end; { Winter: black night }
    end;
  end
  else
  begin
    case season of
      0: begin skyCol := 3;  sunCol := 14; end; { Spring: fresh cyan morning }
      1: begin skyCol := 9;  sunCol := 14; end; { Summer: bright azure zenith }
      2: begin skyCol := 6;  sunCol := 14; end; { Autumn: warm golden amber }
    else begin skyCol := 1;  sunCol := 15; end; { Winter: deep indigo twilight }
    end;
  end;

  case season of
    0: sFoot := '[SPRING]  >   Summer    >   Autumn    >   Winter';
    1: sFoot := ' Spring   >  [SUMMER]   >   Autumn    >   Winter';
    2: sFoot := ' Spring   >   Summer    >  [AUTUMN]   >   Winter';
  else sFoot := ' Spring   >   Summer    >   Autumn    >  [WINTER]';
  end;

  firstStep := Integer(season) * 3;
  lastStep := firstStep + 2;
  if lastStep > 11 then lastStep := 11;

  for step := firstStep to lastStep do
  begin
    if (step = firstStep) or (gGfxMode = GFX_EGA320) then
    begin
      if (not inPlace) or (gGfxMode = GFX_EGA320) then
      begin
        GfxBeginFrame;
        GuiTopBar(w, p);
        { Paint ONLY the 4 thin outer margins so zero pixels are painted twice }
        GfxFillRect(0, 10, 319, 15, 0);
        GfxFillRect(0, 16, 19, 158, 0);
        GfxFillRect(300, 16, 319, 158, 0);
        GfxFillRect(0, 159, 319, 187, 0);

        { Outer classical frame }
        GfxDrawBox(20, 16, 299, 158, 6);
        GfxDrawBox(22, 18, 297, 156, 14);

        { Horizon & stepped marble sundial pedestal }
        GfxHLine(23, 296, 95, 14);
        GfxFillRect(23, 96, 296, 155, 8);
        GfxFillRect(84, 100, 236, 148, 7);
        GfxDrawBox(84, 100, 236, 148, 15);
        GfxFillRect(70, 149, 250, 154, 15);

        { Sky dome smoothly dissolves in on Tandy/PCjr/CGA4, instant on EGA }
        GfxFadeRect(23, 19, 296, 94, skyCol);
      end
      else
      begin
        { Smooth season-to-season cross-fade IN PLACE: frame & altar never redraw! }
        if (gGuiSundialStep >= 0) and (gGuiSundialStep <= 11) then
        begin
          GfxDrawLine(160, 146, ShadX[gGuiSundialStep], ShadY[gGuiSundialStep], 7);
          GfxDrawLine(161, 146, ShadX[gGuiSundialStep] + 1, ShadY[gGuiSundialStep], 7);
        end;
        GfxFadeRect(23, 19, 296, 94, skyCol);
        GfxFillRect(0, 162, 319, 186, 0);
      end;

      if (season = 3) and (gGfxMode <> GFX_CGA4) then
      begin
        { Winter twilight stars }
        GfxPutPix(48, 30, 15); GfxPutPix(96, 24, 15); GfxPutPix(140, 42, 7);
        GfxPutPix(212, 26, 15); GfxPutPix(268, 36, 15); GfxPutPix(244, 58, 7);
      end;

      GfxText88Center(164, 'YEAR ' + FmtInt(w^.Core.Year) + ' - ' + SeasonNames[season], 14);
      GfxText57Center(177, Copy(stageText, 1, 50), 15);
      GuiFootBar(sFoot);
    end
    else
    begin
      { Zero-flicker incremental step on Tandy/PCjr/CGA4: erase prior sun & shadow only }
      DrawSunDisc(SunArcX[step - 1], SunArcY[step - 1], skyCol);
      GfxDrawLine(160, 146, ShadX[step - 1], ShadY[step - 1], 7);
      GfxDrawLine(161, 146, ShadX[step - 1] + 1, ShadY[step - 1], 7);
    end;

    { Dotted celestial sun path + sun disc }
    for i := 0 to 11 do
    begin
      GfxPutPix(SunArcX[i], SunArcY[i], 7);
      GfxPutPix(SunArcX[i] + 1, SunArcY[i], 15);
    end;
    DrawSunDisc(SunArcX[step], SunArcY[step], sunCol);

    { Carved radial hour marks on the hemicycle dial }
    for i := 0 to 11 do
    begin
      sx := ShadX[i]; sy := ShadY[i];
      GfxPutPix(sx, sy, 0);
      GfxPutPix(sx, sy - 1, 8);
    end;

    { Sweeping gnomon shadow opposite the sun }
    GfxDrawLine(160, 146, ShadX[step], ShadY[step], 0);
    GfxDrawLine(161, 146, ShadX[step] + 1, ShadY[step], 0);

    { Central bronze gnomon triangle }
    GfxDrawLine(160, 146, 160, 114, 6);
    GfxDrawLine(161, 146, 161, 114, 14);
    GfxDrawLine(160, 114, 166, 146, 6);

    gGuiSundialStep := step;
    gGuiLastArt := GUI_ART_SUNDIAL;
    GfxEndFrame;
    GfxWaitTicks(2);
  end;
end;

end.
