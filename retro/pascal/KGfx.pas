{$I KDefs.inc}
unit KGfx;

{ Pre-VGA 16-color raster graphics engine for Kalyria (1981-1985 IBM PC hardware):
  - GFX_NONE     : Text only (1981 MDA / Hercules / Monochrome / scripted)
  - GFX_CGA16    : 1981 IBM CGA tweaked 160x100 16-color (CRTC 6845 + 0xDE half-block)
  - GFX_CGA4     : 1981 IBM CGA Mode 04h 320x200 4-color (ordered-dithered from 16-color)
  - GFX_TANDY320 : 1983 PCjr / 1984 Tandy 1000 Mode 09h 320x200 16-color (32 KB VRAM)
  - GFX_TANDY160 : 1983 PCjr / 1984 Tandy 1000 Mode 08h 160x200 16-color (16 KB VRAM)
  - GFX_EGA320   : 1984 IBM EGA (and VGA) Mode 0Dh 320x200 16-color planar
  All 5 graphics modes stream directly from one compact RLE packfile: KALYRIA.GFX. }

interface

uses Dos, KFixed, KCore, KTypes, KData, KPager, KSound;

const
  GFX_MEASURE  = 255;  { as a GfxWrapText color: count the lines, draw nothing }

  GFX_NONE     = 0;
  GFX_CGA16    = 1;
  GFX_CGA4     = 2;
  GFX_TANDY320 = 3;
  GFX_TANDY160 = 4;
  GFX_EGA320   = 5;

  { Asset IDs in KALYRIA.GFX }
  GFX_TITLE       = 0;
  GFX_MAP         = 1;
  GFX_CITY_GOOD   = 2;   { 2..8  : Prosperous city for nation 0..6 }
  GFX_CITY_RUIN   = 9;   { 9..15 : Declining/ruined city for nation 0..6 }
  GFX_BATTLE_BASE = 16;  { 16..21: Plain, Hills, Pass, River, Coastal, Siege }
  GFX_SC_MUSTER   = 22;
  GFX_SC_MARCH    = 23;
  GFX_SC_ENVOYS   = 24;
  GFX_SC_SCHOLARS = 25;
  GFX_SC_CAMP     = 26;

var
  gGfxMode: Byte;
  gGfxReady: Boolean;
  gGfxNoWait: Boolean;  { True for automated screenshot/smoke tests }
  gGfxDumpFile: string[40];

function DetectBestGfx: Byte;
function GfxModeName(m: Byte): string;
function GfxModeHasUi(m: Byte): Boolean;   { the graphical game, not text with pictures }
function GfxNextMode(m: Byte): Byte;       { the next mode this machine can show }
function GfxOpen(const exePath: string): Boolean;
procedure GfxClose;
function GfxAvailable: Boolean;
function GfxUiActive: Boolean;
function GfxInMode: Boolean;

procedure GfxEnter;
procedure GfxLeave;
procedure GfxWaitKey;
procedure GfxDumpVram(const fname: string);

{ Persistent 320x200 graphical UI primitives }
procedure GfxClear(col: Byte);
procedure GfxPutPix(x, y: Integer; col: Byte);
procedure GfxHLine(x0, x1, y: Integer; col: Byte);
procedure GfxDrawLine(x0, y0, x1, y1: Integer; col: Byte);
procedure GfxDrawBox(x0, y0, x1, y1: Integer; col: Byte);
procedure GfxFillRect(x0, y0, x1, y1: Integer; col: Byte);
procedure GfxFadeRect(x0, y0, x1, y1: Integer; col: Byte);
procedure GfxWaitTicks(n: Word);
procedure GfxShowBusy(on: Boolean);
procedure GfxBeginFrame;
procedure GfxEndFrame;
procedure GfxText57(x, y: Integer; const s: string; fg: Byte);
procedure GfxText57Center(y: Integer; const s: string; fg: Byte);
procedure GfxText88(x, y: Integer; const s: string; fg: Byte);
procedure GfxText88Center(y: Integer; const s: string; fg: Byte);
procedure GfxWrapText(x, y, maxCols, maxLines: Integer; const s: string;
                      fg: Byte; var linesUsed: Integer);
procedure GfxDrawArt(id: Word; yStart: Integer);
procedure GfxDrawMap(w: PWorld; yStart: Integer; hlNat: TNationId; fast: Boolean);
procedure GfxDrawCapDot(nat: TNationId; yStart: Integer; col, rimCol: Byte);
function GfxKeyPressed: Boolean;
function GfxReadKey(var isExt: Boolean): Char;
procedure GfxFlushKeys;
procedure GfxOpenPlayScript(const path: string);
procedure GfxClosePlayScript;

procedure GfxShowArt(id: Word; const title, sub1, sub2: string);
procedure GfxShowCity(w: PWorld; p: PNation);
procedure GfxShowBattle(const ev: TBattleEvent);
procedure GfxShowMap(w: PWorld);

implementation

{$I KMapGeo.inc}
{$I KFont57.inc}

const
  MAX_GFX = 32;
  IO_BUF_SZ = 2048;

  { CGA Mode 04h Palette 0 (high intensity): 0=Black, 1=LtGreen, 2=LtRed, 3=Yellow }
  Cga4Even: array[0..15] of Byte = (
    0, 0, 1, 1, 2, 2, 2, 1,  0, 1, 1, 1, 2, 2, 3, 3
  );
  Cga4Odd: array[0..15] of Byte = (
    0, 1, 1, 3, 2, 0, 3, 3,  2, 0, 1, 3, 2, 3, 3, 3
  );

  { Expands 4-bit pixel mask -> 8-bit CGA 2bpp mask }
  CgaMask4: array[0..15] of Byte = (
    $00, $03, $0C, $0F, $30, $33, $3C, $3F,
    $C0, $C3, $CC, $CF, $F0, $F3, $FC, $FF
  );

  { Expands 2-bit plane pattern -> 8-bit repeating plane byte }
  EgaRep4: array[0..3] of Byte = ($00, $55, $AA, $FF);

  { Live dynamic map colors per nation (RGBI 0..15):
    Thal=LCyan, Ore=LRed, Kra=LGray, Ard=Yellow, Qart=LMag, Vel=LGrn, Sol=Brown }
  MapNatCol: array[0..6] of Byte = (11, 12, 7, 14, 13, 10, 6);

  MapNatTag: array[0..6] of string[3] = (
    'THA', 'ORE', 'KRA', 'ARD', 'QAR', 'VEL', 'SOL'
  );

type
  TImgBuf = array[0..25599] of Byte;
  PImgBuf = ^TImgBuf;

  TGfxDirEntry = record
    Id: Word;
    W, H: Word;
    Flags: Byte;
    Res: Byte;
    Off: LongInt;
    Len: LongInt;
  end;

var
  gGfxFile: File;
  gGfxOpen: Boolean;
  gGfxCount: Word;
  gGfxDir: array[0..MAX_GFX - 1] of TGfxDirEntry;
  gSavedMode: Byte;
  gInGfx: Boolean;
  gIoBuf: array[0..IO_BUF_SZ - 1] of Byte;
  gIoPos, gIoLen: Word;
  gLineBuf: array[0..319] of Byte;
  gPairBuf: array[0..159] of Byte;
  gProvCol: array[0..255] of Byte;
  gRowOff: array[0..199] of Word;
  gFont57Row: array[0..6, 0..95] of Byte;
  gTandyMaskE: array[0..31, 0..3] of Byte;
  gTandyMaskO: array[0..31, 0..3] of Byte;
  gTandyKeep4: array[0..15] of Word;
  gCgaKeepW: array[0..255] of Word;
  gCgaPairE: array[0..511] of Byte;
  gCgaPairO: array[0..511] of Byte;
  gTablesReady: Boolean;
  gPlayFile: Text;
  gPlayActive: Boolean;
  gEgaVisPage: Byte;
  gEgaDrawOff: Word;
  gInFrame: Boolean;
  gImgBuf: PImgBuf;

function DetectBestGfx: Byte;
var
  r: Registers;
  eq: Word;
  mach: Byte;
begin
  { 1. Check EGA/VGA BIOS (INT 10h AH=12h BL=10h returns BL<>10h if EGA+ present) }
  r.AH := $12;
  r.BL := $10;
  Intr($10, r);
  if r.BL <> $10 then
  begin
    DetectBestGfx := GFX_EGA320;
    Exit;
  end;

  { 2. Check IBM PCjr ($FD) or Tandy 1000 ($FF + $FC00:$0000 = $21) }
  mach := Mem[$FFFF:$000E];
  if (mach = $FD) or ((mach = $FF) and (Mem[$FC00:$0000] = $21)) then
  begin
    DetectBestGfx := GFX_TANDY320;
    Exit;
  end;

  { 3. Check BIOS equipment word bits 4..5: $30 = MDA monochrome, else CGA }
  eq := MemW[$0040:$0010] and $30;
  if eq = $30 then
    DetectBestGfx := GFX_NONE
  else
    DetectBestGfx := GFX_CGA16;
end;

function GfxModeName(m: Byte): string;
begin
  case m of
    GFX_NONE:     GfxModeName := 'Text Only (MDA / Mono)';
    GFX_CGA16:    GfxModeName := 'CGA 160x100 16-Color';
    GFX_CGA4:     GfxModeName := 'CGA 320x200 4-Color';
    GFX_TANDY320: GfxModeName := 'Tandy/PCjr 320x200 16-Col';
    GFX_TANDY160: GfxModeName := 'Tandy/PCjr 160x200 16-Col';
    GFX_EGA320:   GfxModeName := 'EGA/VGA 320x200 16-Col';
  else
    GfxModeName := 'Text Only';
  end;
end;

function GfxModeHasUi(m: Byte): Boolean;
begin
  GfxModeHasUi := m in [GFX_CGA4, GFX_TANDY320, GFX_EGA320];
end;

function GfxNextMode(m: Byte): Byte;
var
  best, tries: Byte;
  ok: Boolean;
begin
  best := DetectBestGfx;
  tries := 0;
  repeat
    m := (m + 1) mod 6;
    Inc(tries);
    case m of
      GFX_NONE:     ok := True;
      GFX_CGA16:    ok := best = GFX_CGA16;
      GFX_CGA4:     ok := best <> GFX_NONE;
      GFX_TANDY320,
      GFX_TANDY160: ok := best = GFX_TANDY320;
      GFX_EGA320:   ok := best = GFX_EGA320;
    else ok := False;
    end;
  until ok or (tries >= 6);
  GfxNextMode := m;
end;

function TryOpenGfx(const path: string): Boolean;
var
  hdr: array[0..7] of Byte;
  got: Word;
  ver, cnt: Word;
begin
  TryOpenGfx := False;
  Assign(gGfxFile, path);
  {$I-} Reset(gGfxFile, 1); {$I+}
  if IOResult <> 0 then Exit;
  BlockRead(gGfxFile, hdr, 8, got);
  if (got <> 8) or (hdr[0] <> Ord('K')) or (hdr[1] <> Ord('G')) or
     (hdr[2] <> Ord('F')) or (hdr[3] <> Ord('X')) then
  begin
    Close(gGfxFile);
    Exit;
  end;
  ver := hdr[4] or (Word(hdr[5]) shl 8);
  cnt := hdr[6] or (Word(hdr[7]) shl 8);
  if (ver <> 1) or (cnt = 0) or (cnt > MAX_GFX) then
  begin
    Close(gGfxFile);
    Exit;
  end;
  BlockRead(gGfxFile, gGfxDir, cnt * SizeOf(TGfxDirEntry), got);
  if got <> cnt * SizeOf(TGfxDirEntry) then
  begin
    Close(gGfxFile);
    Exit;
  end;
  gGfxCount := cnt;
  gGfxOpen := True;
  gGfxReady := True;
  TryOpenGfx := True;
end;

function GfxOpen(const exePath: string): Boolean;
var
  dir: string;
  i: Integer;
begin
  GfxOpen := False;
  if gGfxOpen then begin GfxOpen := True; Exit; end;
  dir := '';
  for i := Length(exePath) downto 1 do
    if (exePath[i] = '\') or (exePath[i] = '/') or (exePath[i] = ':') then
    begin
      dir := Copy(exePath, 1, i);
      Break;
    end;
  if (Length(dir) > 0) and TryOpenGfx(dir + 'KALYRIA.GFX') then
  begin
    GfxOpen := True;
    Exit;
  end;
  if TryOpenGfx('KALYRIA.GFX') then
  begin
    GfxOpen := True;
    Exit;
  end;
end;

procedure GfxClose;
begin
  if gInGfx then GfxLeave;
  if gGfxOpen then
  begin
    Close(gGfxFile);
    gGfxOpen := False;
    gGfxReady := False;
  end;
end;

function GfxAvailable: Boolean;
begin
  GfxAvailable := (gGfxMode <> GFX_NONE) and gGfxReady;
end;

function GfxUiActive: Boolean;
begin
  GfxUiActive := GfxAvailable and
    ((gGfxMode = GFX_TANDY320) or (gGfxMode = GFX_EGA320) or (gGfxMode = GFX_CGA4));
end;

function GfxInMode: Boolean;
begin
  GfxInMode := gInGfx;
end;

{ ---- Low-level buffered stream reader from KALYRIA.GFX ---- }

procedure IoSeek(pos: LongInt);
begin
  Seek(gGfxFile, pos);
  gIoPos := 0;
  gIoLen := 0;
end;

function IoByte: Byte;
var
  got: Word;
begin
  if gIoPos >= gIoLen then
  begin
    BlockRead(gGfxFile, gIoBuf, IO_BUF_SZ, got);
    gIoPos := 0;
    gIoLen := got;
    if got = 0 then begin IoByte := 0; Exit; end;
  end;
  IoByte := gIoBuf[gIoPos];
  Inc(gIoPos);
end;

procedure IoEnsure(need: Word);
var
  rem, got: Word;
begin
  if gIoLen - gIoPos >= need then Exit;
  rem := gIoLen - gIoPos;
  if rem > 0 then Move(gIoBuf[gIoPos], gIoBuf[0], rem);
  BlockRead(gGfxFile, gIoBuf[rem], IO_BUF_SZ - rem, got);
  gIoPos := 0;
  gIoLen := rem + got;
end;

{ ---- Low-level video mode setup & pixel/scanline primitives ---- }

procedure SetBiosMode(m: Byte);
var
  r: Registers;
begin
  r.AX := m;
  Intr($10, r);
end;

procedure InitGfxTables;
var
  c, r, hi, lo: Word;
  m0, m1, m2: Byte;
begin
  if gTablesReady then Exit;
  for c := 0 to 95 do
    for r := 0 to 6 do
      gFont57Row[r, c] := Font57[c, r] shl 3;
  for c := 0 to 31 do
  begin
    { Even X keep-masks: byte0=(p0,p1), byte1=(p2,p3), byte2=(p4,-) }
    m0 := $FF; m1 := $FF; m2 := $FF;
    if (c and $10) <> 0 then m0 := m0 and $0F;
    if (c and $08) <> 0 then m0 := m0 and $F0;
    if (c and $04) <> 0 then m1 := m1 and $0F;
    if (c and $02) <> 0 then m1 := m1 and $F0;
    if (c and $01) <> 0 then m2 := $0F;
    gTandyMaskE[c, 0] := m0; gTandyMaskE[c, 1] := m1;
    gTandyMaskE[c, 2] := m2; gTandyMaskE[c, 3] := $FF;
    { Odd X keep-masks: byte0=(-,p0), byte1=(p1,p2), byte2=(p3,p4) }
    m0 := $FF; m1 := $FF; m2 := $FF;
    if (c and $10) <> 0 then m0 := $F0;
    if (c and $08) <> 0 then m1 := m1 and $0F;
    if (c and $04) <> 0 then m1 := m1 and $F0;
    if (c and $02) <> 0 then m2 := m2 and $0F;
    if (c and $01) <> 0 then m2 := m2 and $F0;
    gTandyMaskO[c, 0] := m0; gTandyMaskO[c, 1] := m1;
    gTandyMaskO[c, 2] := m2; gTandyMaskO[c, 3] := $FF;
  end;
  for c := 0 to 15 do
  begin
    m0 := $FF; m1 := $FF;
    if (c and $08) <> 0 then m0 := m0 and $0F;
    if (c and $04) <> 0 then m0 := m0 and $F0;
    if (c and $02) <> 0 then m1 := m1 and $0F;
    if (c and $01) <> 0 then m1 := m1 and $F0;
    gTandyKeep4[c] := Word(m0) or (Word(m1) shl 8);
  end;
  for c := 0 to 255 do
  begin
    hi := c shr 4;
    lo := c and $0F;
    gCgaKeepW[c] := Word(Byte(not CgaMask4[hi])) or (Word(Byte(not CgaMask4[lo])) shl 8);
    gCgaPairE[c] := (Cga4Even[hi] shl 6) or (Cga4Odd[lo] shl 4);
    gCgaPairE[c + 256] := (Cga4Even[hi] shl 2) or Cga4Odd[lo];
    gCgaPairO[c] := (Cga4Odd[hi] shl 6) or (Cga4Even[lo] shl 4);
    gCgaPairO[c + 256] := (Cga4Odd[hi] shl 2) or Cga4Even[lo];
  end;
  FillChar(gProvCol, SizeOf(gProvCol), 0);
  gTablesReady := True;
end;

procedure InitRowOffsets;
var
  y: Word;
begin
  case gGfxMode of
    GFX_TANDY320:
      for y := 0 to 199 do
        gRowOff[y] := ((y and 3) shl 13) + ((y shr 2) * 160);
    GFX_TANDY160, GFX_CGA4:
      for y := 0 to 199 do
        gRowOff[y] := ((y and 1) shl 13) + ((y shr 1) * 80);
    GFX_EGA320:
      for y := 0 to 199 do
        gRowOff[y] := y * 40;
    GFX_CGA16:
      for y := 0 to 199 do
        gRowOff[y] := (y shr 1) * 160 + 1;
  end;
end;

procedure GfxEnter;
var
  r: Registers;
  i: Word;
begin
  if gInGfx or (gGfxMode = GFX_NONE) then Exit;
  InitGfxTables;
  InitRowOffsets;
  gSavedMode := Mem[$0040:$0049];
  case gGfxMode of
    GFX_TANDY320:
      begin
        SetBiosMode($09);
        FillChar(Mem[$B800:0], 32768, 0);
        if (gImgBuf = nil) and (MaxAvail >= SizeOf(TImgBuf)) then
          GetMem(gImgBuf, SizeOf(TImgBuf));
      end;
    GFX_TANDY160:
      begin
        SetBiosMode($08);
        FillChar(Mem[$B800:0], 16384, 0);
      end;
    GFX_EGA320:
      begin
        SetBiosMode($0D);
        gEgaVisPage := 0;
        gEgaDrawOff := 0;
        gInFrame := False;
        PortW[$3C4] := $0F02;
        FillChar(Mem[$A000:0], 16384, 0);
        if (gImgBuf = nil) and (MaxAvail >= SizeOf(TImgBuf)) then
          GetMem(gImgBuf, SizeOf(TImgBuf));
      end;
    GFX_CGA16:
      begin
        { 1981 IBM CGA tweaked 160x100 16-color text-graphics mode }
        SetBiosMode($03);
        Port[$3D8] := $09;       { 80-col color, video on, blink disabled }
        Port[$3D4] := 10; Port[$3D5] := $20; { Disable hardware text cursor }
        Port[$3D4] := 4; Port[$3D5] := 127;  { Vertical Total = 128 rows }
        Port[$3D4] := 6; Port[$3D5] := 100;  { Vertical Displayed = 100 rows }
        Port[$3D4] := 7; Port[$3D5] := 112;  { Vertical Sync Pos = 112 }
        Port[$3D4] := 9; Port[$3D5] := 1;    { Max Scan Line = 1 (2 scanlines/row) }
        for i := 0 to 7999 do
        begin
          Mem[$B800 : i shl 1] := $DE;       { Right-half solid block }
          Mem[$B800 : (i shl 1) + 1] := $00; { Black/Black }
        end;
      end;
    GFX_CGA4:
      begin
        SetBiosMode($04);
        { Select Palette 0 high-intensity (Black, LtGreen, LtRed, Yellow) }
        r.AH := $0B; r.BH := 0; r.BL := 0; Intr($10, r);
        r.AH := $0B; r.BH := 1; r.BL := 0; Intr($10, r);
        Port[$3D9] := $10; { Intense palette 0 }
        FillChar(Mem[$B800:0], 16384, 0);
        if (gImgBuf = nil) and (MaxAvail >= SizeOf(TImgBuf)) then
          GetMem(gImgBuf, SizeOf(TImgBuf));
      end;
  end;
  gInGfx := True;
end;

procedure GfxLeave;
begin
  if not gInGfx then Exit;
  if gImgBuf <> nil then
  begin
    FreeMem(gImgBuf, SizeOf(TImgBuf));
    gImgBuf := nil;
  end;
  gInFrame := False;
  gEgaVisPage := 0;
  gEgaDrawOff := 0;
  if (gSavedMode = 7) or (gSavedMode = 2) or (gSavedMode = 3) then
    SetBiosMode(gSavedMode)
  else
    SetBiosMode($03);
  gInGfx := False;
  PagerReset;
end;

procedure GfxFlushKeys;
var
  r: Registers;
begin
  if gPlayActive or gGfxNoWait then Exit;
  while True do
  begin
    r.AH := $01;
    Intr($16, r);
    if (r.Flags and FZero) <> 0 then Break;
    r.AH := $00;
    Intr($16, r);
  end;
end;

procedure GfxWaitKey;
var
  r: Registers;
begin
  if Length(gGfxDumpFile) > 0 then
  begin
    GfxDumpVram(gGfxDumpFile);
    gGfxDumpFile := '';
  end;
  if gGfxNoWait then Exit;
  GfxFlushKeys;
  r.AH := $00;
  Intr($16, r);
end;

procedure GfxDumpVram(const fname: string);
var
  f: File;
  pl: Byte;
begin
  if not gInGfx then Exit;
  Assign(f, fname);
  {$I-} Rewrite(f, 1); {$I+}
  if IOResult <> 0 then Exit;
  case gGfxMode of
    GFX_TANDY320:
      BlockWrite(f, Mem[$B800:0], 32768);
    GFX_TANDY160, GFX_CGA16, GFX_CGA4:
      BlockWrite(f, Mem[$B800:0], 16384);
    GFX_EGA320:
      begin
        for pl := 0 to 3 do
        begin
          PortW[$3CE] := (Word(pl) shl 8) or $04; { Read Map Select }
          BlockWrite(f, Mem[$A000 : Word(gEgaVisPage) shl 13], 8000);
        end;
        PortW[$3CE] := $0004;
      end;
  end;
  Close(f);
end;

procedure PutPix(x, y: Integer; col: Byte);
var
  off: Word;
  b, mask, c2: Byte;
begin
  if (x < 0) or (x >= 320) or (y < 0) or (y >= 200) then Exit;
  col := col and $0F;
  case gGfxMode of
    GFX_TANDY320:
      begin
        off := gRowOff[y] + Word(x shr 1);
        b := Mem[$B800:off];
        if (x and 1) = 0 then
          Mem[$B800:off] := (b and $0F) or (col shl 4)
        else
          Mem[$B800:off] := (b and $F0) or col;
      end;
    GFX_TANDY160:
      begin
        x := x shr 1;
        off := gRowOff[y] + Word(x shr 1);
        b := Mem[$B800:off];
        if (x and 1) = 0 then
          Mem[$B800:off] := (b and $0F) or (col shl 4)
        else
          Mem[$B800:off] := (b and $F0) or col;
      end;
    GFX_EGA320:
      begin
        off := gEgaDrawOff + gRowOff[y] + Word(x shr 3);
        mask := $80 shr (x and 7);
        PortW[$3CE] := (Word(mask) shl 8) or $08; { Bit Mask }
        PortW[$3CE] := $0205;                     { Write Mode 2 }
        b := Mem[$A000:off];                      { Latch }
        Mem[$A000:off] := col;
        PortW[$3CE] := $0005;                     { Restore Write Mode 0 }
        PortW[$3CE] := $FF08;                     { Restore Bit Mask }
      end;
    GFX_CGA16:
      begin
        off := gRowOff[y] + Word(x shr 2) shl 1;
        b := Mem[$B800:off];
        if ((x shr 1) and 1) = 0 then
          Mem[$B800:off] := (b and $0F) or (col shl 4)
        else
          Mem[$B800:off] := (b and $F0) or col;
      end;
    GFX_CGA4:
      begin
        if ((x + y) and 1) = 0 then c2 := Cga4Even[col] else c2 := Cga4Odd[col];
        off := gRowOff[y] + Word(x shr 2);
        b := Mem[$B800:off];
        case x and 3 of
          0: Mem[$B800:off] := (b and $3F) or (c2 shl 6);
          1: Mem[$B800:off] := (b and $CF) or (c2 shl 4);
          2: Mem[$B800:off] := (b and $F3) or (c2 shl 2);
          3: Mem[$B800:off] := (b and $FC) or c2;
        end;
      end;
  end;
end;

procedure BlitPairScanline(y: Integer);
var
  off, tblOff, i: Word;
begin
  if (y < 0) or (y >= 200) then Exit;
  case gGfxMode of
    GFX_TANDY320:
      Move(gPairBuf[0], Mem[$B800 : gRowOff[y]], 160);
    GFX_TANDY160:
      begin
        off := gRowOff[y];
        for i := 0 to 79 do
          Mem[$B800 : off + i] :=
            (gPairBuf[i shl 1] and $F0) or (gPairBuf[(i shl 1) + 1] shr 4);
      end;
    GFX_CGA16:
      begin
        if (y and 1) <> 0 then Exit;
        off := gRowOff[y];
        for i := 0 to 79 do
          Mem[$B800 : off + (i shl 1)] :=
            (gPairBuf[i shl 1] and $F0) or (gPairBuf[(i shl 1) + 1] shr 4);
      end;
    GFX_EGA320:
      begin
        { Fast 8088 chunky-to-4-plane converter: gPairBuf[0..159] -> gLineBuf[0..159]
          (40 bytes per plane: p0 at +0, p1 at +40, p2 at +80, p3 at +120) }
        asm
          cld
          mov  si, Offset gPairBuf
          mov  di, Offset gLineBuf
          mov  cx, 40
        @ega_grp:
          mov  ax, [si]
          cmp  al, ah
          jne  @ega_full
          cmp  ax, [si+2]
          jne  @ega_full
          { All 4 bytes (8 pixels) repeat the same 2-pixel byte AL }
          add  si, 4
          or   al, al
          jnz  @ega_rep
          xor  ax, ax
          mov  [di], al
          mov  [di+40], al
          mov  [di+80], al
          mov  [di+120], al
          jmp  @ega_next
        @ega_rep:
          xor  bx, bx
          xor  dx, dx
          add  al, al; rcl dh, 1
          add  al, al; rcl dl, 1
          add  al, al; rcl bh, 1
          add  al, al; rcl bl, 1
          add  al, al; rcl dh, 1
          add  al, al; rcl dl, 1
          add  al, al; rcl bh, 1
          add  al, al; rcl bl, 1
          mov  ax, bx
          mov  bx, Offset EgaRep4
          xlat
          mov  [di], al
          mov  al, ah
          xlat
          mov  [di+40], al
          mov  al, dl
          xlat
          mov  [di+80], al
          mov  al, dh
          xlat
          mov  [di+120], al
          jmp  @ega_next
        @ega_full:
          { Unpack 4 consecutive pair bytes (8 pixels) into BL(p0),BH(p1),DL(p2),DH(p3) }
          push cx
          mov  cx, 4
        @ega_b:
          lodsb
          add  al, al; rcl dh, 1
          add  al, al; rcl dl, 1
          add  al, al; rcl bh, 1
          add  al, al; rcl bl, 1
          add  al, al; rcl dh, 1
          add  al, al; rcl dl, 1
          add  al, al; rcl bh, 1
          add  al, al; rcl bl, 1
          loop @ega_b
          pop  cx
          mov  [di], bl
          mov  [di+40], bh
          mov  [di+80], dl
          mov  [di+120], dh
        @ega_next:
          inc  di
          dec  cx
          jz   @ega_done
          jmp  @ega_grp
        @ega_done:
        end;
        off := gEgaDrawOff + gRowOff[y];
        PortW[$3C4] := $0102; Move(gLineBuf[0],   Mem[$A000:off], 40);
        PortW[$3C4] := $0202; Move(gLineBuf[40],  Mem[$A000:off], 40);
        PortW[$3C4] := $0402; Move(gLineBuf[80],  Mem[$A000:off], 40);
        PortW[$3C4] := $0802; Move(gLineBuf[120], Mem[$A000:off], 40);
        PortW[$3C4] := $0F02;
      end;
    GFX_CGA4:
      begin
        off := gRowOff[y];
        if (y and 1) = 0 then tblOff := Ofs(gCgaPairE) else tblOff := Ofs(gCgaPairO);
        asm
          cld
          mov  ax, 0B800h
          mov  es, ax
          mov  di, off
          mov  si, Offset gPairBuf
          mov  bx, tblOff
          mov  cx, 80
        @cga_row:
          lodsw
          xlat
          mov  dl, al
          mov  al, ah
          inc  bh
          xlat
          dec  bh
          or   al, dl
          stosb
          loop @cga_row
        end;
      end;
  end;
end;

{ ---- Drawing helpers (fast lines/boxes/rects + 5x7 & 8x8 fonts) ---- }

procedure FillRect(x0, y0, x1, y1: Integer; col: Byte); forward;

procedure DrawHLine(x0, x1, y: Integer; col: Byte);
begin
  if x0 <= x1 then FillRect(x0, y, x1, y, col);
end;

procedure DrawVLine(x, y0, y1: Integer; col: Byte);
var
  y: Integer;
  off, xByte, cnt: Word;
  m, keepM, vE, vO, sh: Byte;
begin
  if (x < 0) or (x >= 320) then Exit;
  if y0 < 0 then y0 := 0;
  if y1 > 199 then y1 := 199;
  if y0 > y1 then Exit;
  col := col and $0F;
  cnt := Word(y1 - y0 + 1);
  case gGfxMode of
    GFX_TANDY320:
      begin
        xByte := Word(x shr 1);
        off := gRowOff[y0] + xByte;
        if (x and 1) = 0 then begin keepM := $0F; vE := col shl 4; end
        else begin keepM := $F0; vE := col; end;
        asm
          mov  ax, 0B800h
          mov  es, ax
          mov  di, off
          mov  cx, cnt
          mov  dl, keepM
          mov  dh, vE
        @tv_lp:
          mov  al, es:[di]
          and  al, dl
          or   al, dh
          mov  es:[di], al
          add  di, 2000h
          jns  @tv_ok
          sub  di, 7F60h
        @tv_ok:
          loop @tv_lp
        end;
      end;
    GFX_EGA320:
      begin
        off := gEgaDrawOff + gRowOff[y0] + Word(x shr 3);
        m := $80 shr (x and 7);
        PortW[$3C4] := $0F02;
        PortW[$3CE] := (Word(m) shl 8) or $08;
        PortW[$3CE] := $0205;
        asm
          mov  ax, 0A000h
          mov  es, ax
          mov  di, off
          mov  cx, cnt
          mov  bl, col
        @ev_loop:
          mov  al, es:[di]
          mov  es:[di], bl
          add  di, 40
          loop @ev_loop
        end;
        PortW[$3CE] := $0005;
        PortW[$3CE] := $FF08;
      end;
    GFX_CGA4:
      begin
        xByte := Word(x shr 2);
        off := gRowOff[y0] + xByte;
        sh := (3 - (x and 3)) shl 1;
        keepM := not ($03 shl sh);
        if ((x + y0) and 1) = 0 then
        begin
          vE := Cga4Even[col] shl sh;
          vO := Cga4Odd[col] shl sh;
        end
        else
        begin
          vE := Cga4Odd[col] shl sh;
          vO := Cga4Even[col] shl sh;
        end;
        asm
          mov  ax, 0B800h
          mov  es, ax
          mov  di, off
          mov  cx, cnt
          mov  bl, keepM
          mov  dl, vE
          mov  dh, vO
        @cv_lp:
          mov  al, es:[di]
          and  al, bl
          or   al, dl
          mov  es:[di], al
          xchg dl, dh
          add  di, 2000h
          cmp  di, 4000h
          jb   @cv_ok
          sub  di, 3FB0h
        @cv_ok:
          loop @cv_lp
        end;
      end;
  else
    for y := y0 to y1 do PutPix(x, y, col);
  end;
end;

procedure DrawBox(x0, y0, x1, y1: Integer; col: Byte);
begin
  DrawHLine(x0, x1, y0, col);
  DrawHLine(x0, x1, y1, col);
  DrawVLine(x0, y0, y1, col);
  DrawVLine(x1, y0, y1, col);
end;

procedure FillRect(x0, y0, x1, y1: Integer; col: Byte);
var
  y, x, bx0, bx1, cnt: Integer;
  off: Word;
  p, cE, cO, bE, bO, lMask, rMask, keepM: Byte;
begin
  if x0 < 0 then x0 := 0;
  if y0 < 0 then y0 := 0;
  if x1 > 319 then x1 := 319;
  if y1 > 199 then y1 := 199;
  if (x0 > x1) or (y0 > y1) then Exit;
  col := col and $0F;
  if gGfxMode = GFX_TANDY320 then
  begin
    p := (col shl 4) or col;
    bx0 := (x0 + 1) shr 1;
    bx1 := (x1 - 1) shr 1;
    if (x0 and 1) <> 0 then DrawVLine(x0, y0, y1, col);
    if (x1 and 1) = 0 then DrawVLine(x1, y0, y1, col);
    if bx1 >= bx0 then
    begin
      cnt := bx1 - bx0 + 1;
      for y := y0 to y1 do
        FillChar(Mem[$B800 : gRowOff[y] + Word(bx0)], Word(cnt), p);
    end;
  end
  else if gGfxMode = GFX_EGA320 then
  begin
    bx0 := x0 shr 3;
    bx1 := x1 shr 3;
    lMask := $FF shr (x0 and 7);
    rMask := Byte($FF shl (7 - (x1 and 7)));
    PortW[$3C4] := $0F02;
    cnt := y1 - y0 + 1;
    if bx0 = bx1 then
    begin
      off := gEgaDrawOff + gRowOff[y0] + Word(bx0);
      PortW[$3CE] := (Word(lMask and rMask) shl 8) or $08;
      PortW[$3CE] := $0205;
      asm
        mov  ax, 0A000h
        mov  es, ax
        mov  di, off
        mov  cx, cnt
        mov  bl, col
      @ef_one:
        mov  al, es:[di]
        mov  es:[di], bl
        add  di, 40
        loop @ef_one
      end;
      PortW[$3CE] := $0005;
      PortW[$3CE] := $FF08;
      Exit;
    end;
    if lMask <> $FF then
    begin
      off := gEgaDrawOff + gRowOff[y0] + Word(bx0);
      PortW[$3CE] := (Word(lMask) shl 8) or $08;
      PortW[$3CE] := $0205;
      asm
        mov  ax, 0A000h
        mov  es, ax
        mov  di, off
        mov  cx, cnt
        mov  bl, col
      @ef_l:
        mov  al, es:[di]
        mov  es:[di], bl
        add  di, 40
        loop @ef_l
      end;
      Inc(bx0);
    end;
    if rMask <> $FF then
    begin
      off := gEgaDrawOff + gRowOff[y0] + Word(bx1);
      PortW[$3CE] := (Word(rMask) shl 8) or $08;
      PortW[$3CE] := $0205;
      asm
        mov  ax, 0A000h
        mov  es, ax
        mov  di, off
        mov  cx, cnt
        mov  bl, col
      @ef_r:
        mov  al, es:[di]
        mov  es:[di], bl
        add  di, 40
        loop @ef_r
      end;
      Dec(bx1);
    end;
    PortW[$3CE] := $0005;
    PortW[$3CE] := $FF08;
    if bx1 >= bx0 then
    begin
      cnt := bx1 - bx0 + 1;
      PortW[$3CE] := (Word(col) shl 8) or $00;
      PortW[$3CE] := $0F01;
      for y := y0 to y1 do
        FillChar(Mem[$A000 : gEgaDrawOff + gRowOff[y] + Word(bx0)], Word(cnt), $FF);
      PortW[$3CE] := $0001;
    end;
  end
  else if gGfxMode = GFX_CGA4 then
  begin
    cE := Cga4Even[col];
    cO := Cga4Odd[col];
    bE := (cE shl 6) or (cO shl 4) or (cE shl 2) or cO;
    bO := (cO shl 6) or (cE shl 4) or (cO shl 2) or cE;
    bx0 := x0 shr 2;
    bx1 := x1 shr 2;
    lMask := $FF shr ((x0 and 3) shl 1);
    rMask := Byte($FF shl ((3 - (x1 and 3)) shl 1));
    if bx0 = bx1 then
    begin
      lMask := lMask and rMask;
      keepM := not lMask;
      for y := y0 to y1 do
      begin
        off := gRowOff[y] + Word(bx0);
        if (y and 1) = 0 then p := bE else p := bO;
        Mem[$B800:off] := (Mem[$B800:off] and keepM) or (p and lMask);
      end;
      Exit;
    end;
    if lMask <> $FF then
    begin
      keepM := not lMask;
      for y := y0 to y1 do
      begin
        off := gRowOff[y] + Word(bx0);
        if (y and 1) = 0 then p := bE else p := bO;
        Mem[$B800:off] := (Mem[$B800:off] and keepM) or (p and lMask);
      end;
      Inc(bx0);
    end;
    if rMask <> $FF then
    begin
      keepM := not rMask;
      for y := y0 to y1 do
      begin
        off := gRowOff[y] + Word(bx1);
        if (y and 1) = 0 then p := bE else p := bO;
        Mem[$B800:off] := (Mem[$B800:off] and keepM) or (p and rMask);
      end;
      Dec(bx1);
    end;
    if bx1 >= bx0 then
    begin
      cnt := bx1 - bx0 + 1;
      for y := y0 to y1 do
      begin
        if (y and 1) = 0 then p := bE else p := bO;
        FillChar(Mem[$B800 : gRowOff[y] + Word(bx0)], Word(cnt), p);
      end;
    end;
  end
  else
    for y := y0 to y1 do
      for x := x0 to x1 do PutPix(x, y, col);
end;

procedure GfxClear(col: Byte);
begin
  FillRect(0, 0, 319, 199, col);
end;

procedure GfxPutPix(x, y: Integer; col: Byte);
begin
  PutPix(x, y, col);
end;

procedure GfxHLine(x0, x1, y: Integer; col: Byte);
begin
  DrawHLine(x0, x1, y, col);
end;

procedure GfxDrawBox(x0, y0, x1, y1: Integer; col: Byte);
begin
  DrawBox(x0, y0, x1, y1, col);
end;

procedure GfxFillRect(x0, y0, x1, y1: Integer; col: Byte);
begin
  FillRect(x0, y0, x1, y1, col);
end;

procedure GfxFadeRect(x0, y0, x1, y1: Integer; col: Byte);
const
  PassOrd: array[0..3] of Integer = (0, 2, 1, 3);
var
  pass, y, x, bx0, bx1: Integer;
  off: Word;
  p, cE, cO, bE, bO: Byte;
begin
  if x0 < 0 then x0 := 0;
  if y0 < 0 then y0 := 0;
  if x1 > 319 then x1 := 319;
  if y1 > 199 then y1 := 199;
  if (x0 > x1) or (y0 > y1) then Exit;
  if (gGfxMode = GFX_EGA320) or gGfxNoWait then
  begin
    FillRect(x0, y0, x1, y1, col);
    Exit;
  end;
  col := col and $0F;
  if gGfxMode = GFX_TANDY320 then
  begin
    p := (col shl 4) or col;
    bx0 := (x0 + 1) shr 1;
    bx1 := (x1 - 1) shr 1;
    for pass := 0 to 3 do
    begin
      y := y0 + PassOrd[pass];
      while y <= y1 do
      begin
        if (x0 and 1) <> 0 then PutPix(x0, y, col);
        if (x1 and 1) = 0 then PutPix(x1, y, col);
        if bx1 >= bx0 then
          FillChar(Mem[$B800 : gRowOff[y] + Word(bx0)], Word(bx1 - bx0 + 1), p);
        Inc(y, 4);
      end;
      if pass < 3 then GfxWaitTicks(1);
    end;
  end
  else if gGfxMode = GFX_CGA4 then
  begin
    cE := Cga4Even[col];
    cO := Cga4Odd[col];
    bE := (cE shl 6) or (cO shl 4) or (cE shl 2) or cO;
    bO := (cO shl 6) or (cE shl 4) or (cO shl 2) or cE;
    bx0 := (x0 + 3) shr 2;
    bx1 := ((x1 + 1) shr 2) - 1;
    for pass := 0 to 3 do
    begin
      y := y0 + PassOrd[pass];
      while y <= y1 do
      begin
        x := x0;
        while (x <= x1) and (x < (bx0 shl 2)) do begin PutPix(x, y, col); Inc(x); end;
        if bx1 >= bx0 then
        begin
          if (y and 1) = 0 then p := bE else p := bO;
          FillChar(Mem[$B800 : gRowOff[y] + Word(bx0)], Word(bx1 - bx0 + 1), p);
          x := (bx1 + 1) shl 2;
        end;
        while x <= x1 do begin PutPix(x, y, col); Inc(x); end;
        Inc(y, 4);
      end;
      if pass < 3 then GfxWaitTicks(1);
    end;
  end
  else
    FillRect(x0, y0, x1, y1, col);
end;

procedure GfxWaitTicks(n: Word);
var
  t0, cur: LongInt;
  left: Word;
begin
  if (n = 0) or gGfxNoWait or gPlayActive then Exit;
  left := n;
  t0 := MemL[$0040:$006C];
  while left > 0 do
  begin
    repeat
      cur := MemL[$0040:$006C];
    until cur <> t0;
    t0 := cur;
    Dec(left);
  end;
end;

{ 7x7 amber hourglass wait badge in top-right corner of visible screen }
const
  HourglassBmp: array[0..6] of Byte = ($7F, $22, $14, $08, $14, $3E, $7F);

procedure GfxShowBusy(on: Boolean);
var
  savedOff: Word;
  bg, row, col, bits: Byte;
begin
  if not gInGfx then Exit;
  savedOff := gEgaDrawOff;
  if gGfxMode = GFX_EGA320 then
    gEgaDrawOff := Word(gEgaVisPage) shl 13;
  if gGfxMode = GFX_CGA4 then bg := 0 else bg := 1;
  FillRect(309, 0, 318, 8, bg);
  if on then
  begin
    for row := 0 to 6 do
    begin
      bits := HourglassBmp[row];
      for col := 0 to 6 do
        if (bits and ($40 shr col)) <> 0 then
          PutPix(310 + col, 1 + row, 14);
    end;
  end;
  gEgaDrawOff := savedOff;
end;

procedure WaitOneTick;
var
  t0, cur: LongInt;
begin
  t0 := MemL[$0040:$006C];
  repeat
    cur := MemL[$0040:$006C];
  until (cur <> t0);
end;

procedure GfxBeginFrame;
begin
  if not gInGfx then Exit;
  if gGfxMode = GFX_EGA320 then
  begin
    if gInFrame then Exit;
    GfxShowBusy(True);
    gEgaDrawOff := Word(1 - gEgaVisPage) shl 13;
    gInFrame := True;
  end;
end;

procedure GfxEndFrame;
var
  r: Registers;
  guard: Word;
begin
  if not gInGfx then Exit;
  if (gGfxMode = GFX_EGA320) and gInFrame then
  begin
    { Wait for vertical retrace for tear-free hardware page flip }
    if (not gGfxNoWait) and (not gPlayActive) then
    begin
      guard := 0;
      while ((Port[$3DA] and 8) <> 0) and (guard < 60000) do Inc(guard);
      guard := 0;
      while ((Port[$3DA] and 8) = 0) and (guard < 60000) do Inc(guard);
    end;
    gEgaVisPage := 1 - gEgaVisPage;
    r.AH := $05;
    r.AL := gEgaVisPage;
    Intr($10, r);
    gEgaDrawOff := Word(gEgaVisPage) shl 13;
    gInFrame := False;
  end;
  { Discard any keys queued in the BIOS buffer while the screen repainted }
  GfxFlushKeys;
end;

procedure VenetianBlit(yStart: Integer; h: Word);
var
  pass, y: Word;
  sy: Integer;
begin
  for pass := 0 to 3 do
  begin
    y := pass;
    while y < h do
    begin
      sy := yStart + Integer(y);
      if (gGfxMode = GFX_TANDY320) and (sy >= 0) and (sy < 200) then
        Move(gImgBuf^[y * 160], Mem[$B800 : gRowOff[sy]], 160)
      else
      begin
        Move(gImgBuf^[y * 160], gPairBuf[0], 160);
        BlitPairScanline(sy);
      end;
      Inc(y, 4);
    end;
    if (pass < 3) and (not gGfxNoWait) and (not gPlayActive) then
      WaitOneTick;
  end;
end;

procedure DrawLine(x0, y0, x1, y1: Integer; col: Byte);
var
  dx, dy, sx, sy, err, e2: Integer;
begin
  dx := Abs(x1 - x0);
  dy := -Abs(y1 - y0);
  if x0 < x1 then sx := 1 else sx := -1;
  if y0 < y1 then sy := 1 else sy := -1;
  err := dx + dy;
  while True do
  begin
    PutPix(x0, y0, col);
    if (x0 = x1) and (y0 = y1) then Break;
    e2 := err shl 1;
    if e2 >= dy then begin Inc(err, dy); Inc(x0, sx); end;
    if e2 <= dx then begin Inc(err, dx); Inc(y0, sy); end;
  end;
end;

procedure GfxDrawLine(x0, y0, x1, y1: Integer; col: Byte);
begin
  DrawLine(x0, y0, x1, y1, col);
end;

procedure DrawChar8x8(x, y: Integer; ch: Char; fg: Byte);
var
  row, col, bits: Byte;
  fOff: Word;
begin
  if (Ord(ch) < 32) or (Ord(ch) > 127) then Exit;
  fOff := $FA6E + Word(Ord(ch)) shl 3;
  for row := 0 to 7 do
  begin
    bits := Mem[$F000 : fOff + row];
    for col := 0 to 7 do
      if (bits and ($80 shr col)) <> 0 then
      begin
        if gGfxMode = GFX_TANDY160 then
          PutPix(x + (col shl 1), y + row, fg)
        else
          PutPix(x + col, y + row, fg);
      end;
  end;
end;

{ ---- Fast 1-bit scanline blitters (gPairBuf[0..nBytes-1] -> VRAM) ---- }

{ Expects EGA already in Write Mode 2 with GC index 08h selected ($3CF = Bit Mask) }
procedure Blit1BitRowEga(vOff, nBytes: Word; fg: Byte); assembler;
asm
  cld
  mov  cx, nBytes
  jcxz @done
  mov  ax, 0A000h
  mov  es, ax
  mov  di, vOff
  mov  si, Offset gPairBuf
  mov  dx, 03CFh
  mov  bl, fg
@lp:
  lodsb
  or   al, al
  jz   @sk
  out  dx, al
  mov  al, es:[di]
  mov  es:[di], bl
@sk:
  inc  di
  loop @lp
@done:
end;

procedure Blit1BitRowCga4(vOff, nBytes: Word; colByte: Byte); assembler;
asm
  cld
  mov  cx, nBytes
  jcxz @done
  mov  ax, 0B800h
  mov  es, ax
  mov  di, vOff
  mov  si, Offset gPairBuf
  mov  dl, colByte
  mov  dh, dl
  push bp
@lp:
  lodsb
  or   al, al
  jz   @sk
  xor  ah, ah
  add  ax, ax
  add  ax, Offset gCgaKeepW
  mov  bp, ax
  mov  ax, es:[di]
  xor  ax, dx
  and  ax, ds:[bp]
  xor  ax, dx
  mov  es:[di], ax
@sk:
  add  di, 2
  loop @lp
  pop  bp
@done:
end;

procedure Blit1BitRowTandy(vOff, nBytes: Word; fg: Byte); assembler;
asm
  cld
  mov  cx, nBytes
  jcxz @done
  mov  ax, 0B800h
  mov  es, ax
  mov  di, vOff
  mov  si, Offset gPairBuf
  mov  dl, fg
  and  dl, 0Fh
  mov  dh, dl
  shl  dh, 1
  shl  dh, 1
  shl  dh, 1
  shl  dh, 1
  or   dl, dh
  mov  dh, dl
  push bp
@lp:
  lodsb
  or   al, al
  jz   @sk4
  mov  bl, al
  { High nibble -> pixels 0..3 -> es:[di] (word) }
  shr  al, 1
  shr  al, 1
  shr  al, 1
  and  al, 1Eh
  jz   @lo
  xor  ah, ah
  add  ax, Offset gTandyKeep4
  mov  bp, ax
  mov  ax, es:[di]
  xor  ax, dx
  and  ax, ds:[bp]
  xor  ax, dx
  mov  es:[di], ax
@lo:
  { Low nibble -> pixels 4..7 -> es:[di+2] (word) }
  mov  al, bl
  and  al, 0Fh
  jz   @sk4
  shl  al, 1
  xor  ah, ah
  add  ax, Offset gTandyKeep4
  mov  bp, ax
  mov  ax, es:[di+2]
  xor  ax, dx
  and  ax, ds:[bp]
  xor  ax, dx
  mov  es:[di+2], ax
@sk4:
  add  di, 4
  loop @lp
  pop  bp
@done:
end;

procedure DrawText(x, y: Integer; const s: string; fg: Byte);
var
  i, step, len, maxLen, r0, r1, row, curY: Integer;
  bx0, nBytes, vOff: Word;
  c, xShift, cE, cO, bE, bO, colB: Byte;
begin
  { CGA 160x100 has 2x2 pixels so skip tiny 8x8 body text; 320px modes have crisp 40-col text }
  if gGfxMode = GFX_CGA16 then Exit;
  len := Length(s);
  if len = 0 then Exit;
  if (gGfxMode = GFX_TANDY160) or (x < 0) then
  begin
    if gGfxMode = GFX_TANDY160 then step := 16 else step := 8;
    for i := 1 to len do
    begin
      if x + step > 320 then Break;
      DrawChar8x8(x, y, s[i], fg);
      Inc(x, step);
    end;
    Exit;
  end;
  if (x > 312) or (y > 199) or (y + 7 < 0) then Exit;
  maxLen := (320 - x) shr 3;
  if len > maxLen then len := maxLen;
  if len <= 0 then Exit;
  r0 := 0; r1 := 7;
  if y < 0 then r0 := -y;
  if y + 7 > 199 then r1 := 199 - y;
  fg := fg and $0F;

  for i := 1 to len do
  begin
    c := Ord(s[i]);
    if (c >= 32) and (c <= 127) then gLineBuf[i - 1] := c else gLineBuf[i - 1] := 32;
  end;
  bx0 := Word(x shr 3);
  xShift := Byte(x and 7);

  if gGfxMode = GFX_EGA320 then
  begin
    PortW[$3C4] := $0F02;
    PortW[$3CE] := $0205;
    Port[$3CE] := $08;
  end
  else if gGfxMode = GFX_CGA4 then
  begin
    cE := Cga4Even[fg];
    cO := Cga4Odd[fg];
    bE := (cE shl 6) or (cO shl 4) or (cE shl 2) or cO;
    bO := (cO shl 6) or (cE shl 4) or (cO shl 2) or cE;
  end;

  for row := r0 to r1 do
  begin
    { Build 1-bit scanline for this 8x8 row from IBM ROM BIOS font at $F000:$FA6E }
    if xShift = 0 then
    begin
      for i := 0 to len - 1 do
        gPairBuf[i] := Mem[$F000 : $FA6E + (Word(gLineBuf[i]) shl 3) + Word(row)];
      nBytes := Word(len);
    end
    else
    begin
      asm
        cld
        mov  ax, 0F000h
        mov  es, ax
        mov  si, Offset gLineBuf
        mov  di, Offset gPairBuf
        mov  cl, xShift
        mov  ch, Byte ptr len
        xor  dx, dx
      @r8_lp:
        lodsb
        xor  ah, ah
        shl  ax, 1
        shl  ax, 1
        shl  ax, 1
        add  ax, 0FA6Eh
        add  ax, row
        mov  bx, ax
        mov  ah, es:[bx]
        xor  al, al
        shr  ax, cl
        or   dx, ax
        mov  [di], dh
        inc  di
        mov  dh, dl
        xor  dl, dl
        dec  ch
        jnz  @r8_lp
        or   dh, dh
        jz   @r8_dn
        mov  [di], dh
        inc  di
      @r8_dn:
        sub  di, Offset gPairBuf
        mov  nBytes, di
      end;
    end;
    curY := y + row;
    case gGfxMode of
      GFX_EGA320:
        Blit1BitRowEga(gEgaDrawOff + gRowOff[curY] + bx0, nBytes, fg);
      GFX_CGA4:
        begin
          if (curY and 1) = 0 then colB := bE else colB := bO;
          Blit1BitRowCga4(gRowOff[curY] + (bx0 shl 1), nBytes, colB);
        end;
      GFX_TANDY320:
        Blit1BitRowTandy(gRowOff[curY] + (bx0 shl 2), nBytes, fg);
    end;
  end;

  if gGfxMode = GFX_EGA320 then
  begin
    PortW[$3CE] := $0005;
    PortW[$3CE] := $FF08;
  end;
end;

procedure DrawTextCenter(y: Integer; const s: string; fg: Byte);
var
  step, w, x: Integer;
  t: string;
begin
  if gGfxMode = GFX_CGA16 then Exit;
  if gGfxMode = GFX_TANDY160 then
  begin
    step := 16;
    t := Copy(s, 1, 18);
  end
  else
  begin
    step := 8;
    t := s;
  end;
  w := Length(t) * step;
  if w >= 320 then x := 0 else x := (320 - w) shr 1;
  DrawText(x, y, t, fg);
end;

procedure DrawChar57(x, y: Integer; ch: Char; fg: Byte);
var
  row, col, bits: Byte;
  idx: Byte;
begin
  if (Ord(ch) < 32) or (Ord(ch) > 127) then Exit;
  idx := Ord(ch) - 32;
  for row := 0 to 6 do
  begin
    bits := Font57[idx, row];
    if bits <> 0 then
      for col := 0 to 4 do
        if (bits and ($10 shr col)) <> 0 then
          PutPix(x + col, y + row, fg);
  end;
end;

procedure GfxText57(x, y: Integer; const s: string; fg: Byte);
var
  i, len, maxLen, r0, r1, row, curY: Integer;
  bx0, nBytes, vOff, fontOff: Word;
  xShift, cE, cO, bE, bO, colB, fgBoth, lenB: Byte;
begin
  len := Length(s);
  if len = 0 then Exit;
  if (x < 0) or ((gGfxMode <> GFX_TANDY320) and
     (gGfxMode <> GFX_CGA4) and (gGfxMode <> GFX_EGA320)) then
  begin
    for i := 1 to len do
    begin
      if x + 5 > 320 then Break;
      DrawChar57(x, y, s[i], fg);
      Inc(x, 6);
    end;
    Exit;
  end;
  if (x > 315) or (y > 199) or (y + 6 < 0) then Exit;
  maxLen := ((315 - x) div 6) + 1;
  if len > maxLen then len := maxLen;
  if len <= 0 then Exit;
  r0 := 0; r1 := 6;
  if y < 0 then r0 := -y;
  if y + 6 > 199 then r1 := 199 - y;
  fg := fg and $0F;
  lenB := Byte(len);

  { Convert s[1..len] once to 0..95 glyph indices in DS:gLineBuf }
  asm
    cld
    push ds
    mov  ax, ds
    mov  es, ax
    mov  di, Offset gLineBuf
    lds  si, s
    inc  si
    xor  ch, ch
    mov  cl, lenB
  @cv_lp:
    lodsb
    sub  al, 32
    cmp  al, 96
    jb   @cv_ok
    xor  al, al
  @cv_ok:
    stosb
    loop @cv_lp
    pop  ds
  end;

  if gGfxMode = GFX_TANDY320 then
  begin
    fgBoth := (fg shl 4) or fg;
    bx0 := Word(x shr 1);
    if (x and 1) = 0 then
    begin
      { Fast row-major XLAT + 16-bit XOR/AND/XOR renderer for even X (3 bytes/char) }
      for row := r0 to r1 do
      begin
        vOff := gRowOff[y + row] + bx0;
        fontOff := Ofs(gFont57Row) + Word(row) * 96;
        asm
          cld
          mov  ax, 0B800h
          mov  es, ax
          mov  di, vOff
          mov  si, Offset gLineBuf
          mov  bx, fontOff
          xor  ch, ch
          mov  cl, lenB
          mov  dl, fgBoth
          mov  dh, dl
          push bp
        @te_ch:
          lodsb
          xlat
          or   al, al
          jz   @te_nx
          shr  al, 1
          xor  ah, ah
          add  ax, Offset gTandyMaskE
          mov  bp, ax
          mov  ax, es:[di]
          xor  ax, dx
          and  ax, ds:[bp]
          xor  ax, dx
          mov  es:[di], ax
          cmp  Byte ptr ds:[bp+2], 0FFh
          je   @te_nx
          mov  al, es:[di+2]
          xor  al, dl
          and  al, 0Fh
          xor  al, dl
          mov  es:[di+2], al
        @te_nx:
          add  di, 3
          loop @te_ch
          pop  bp
        end;
      end;
    end
    else
    begin
      { Fast row-major XLAT + 16-bit XOR/AND/XOR renderer for odd X (3 bytes/char) }
      for row := r0 to r1 do
      begin
        vOff := gRowOff[y + row] + bx0;
        fontOff := Ofs(gFont57Row) + Word(row) * 96;
        asm
          cld
          mov  ax, 0B800h
          mov  es, ax
          mov  di, vOff
          mov  si, Offset gLineBuf
          mov  bx, fontOff
          xor  ch, ch
          mov  cl, lenB
          mov  dl, fgBoth
          mov  dh, dl
          push bp
        @to_ch:
          lodsb
          xlat
          or   al, al
          jz   @to_nx
          shr  al, 1
          xor  ah, ah
          add  ax, Offset gTandyMaskO
          mov  bp, ax
          cmp  Byte ptr ds:[bp], 0FFh
          je   @to_w
          mov  al, es:[di]
          xor  al, dl
          and  al, 0F0h
          xor  al, dl
          mov  es:[di], al
        @to_w:
          mov  ax, es:[di+1]
          xor  ax, dx
          and  ax, ds:[bp+1]
          xor  ax, dx
          mov  es:[di+1], ax
        @to_nx:
          add  di, 3
          loop @to_ch
          pop  bp
        end;
      end;
    end;
    Exit;
  end;

  { Shared 1-bit scanline packer + hardware blitter for EGA320 and CGA4 }
  bx0 := Word(x shr 3);
  xShift := Byte(x and 7);
  if gGfxMode = GFX_EGA320 then
  begin
    PortW[$3C4] := $0F02;
    PortW[$3CE] := $0205;
    Port[$3CE] := $08;
  end
  else
  begin
    cE := Cga4Even[fg];
    cO := Cga4Odd[fg];
    bE := (cE shl 6) or (cO shl 4) or (cE shl 2) or cO;
    bO := (cO shl 6) or (cE shl 4) or (cO shl 2) or cE;
  end;

  for row := r0 to r1 do
  begin
    fontOff := Ofs(gFont57Row) + Word(row) * 96;
    asm
      cld
      mov  ax, ds
      mov  es, ax
      mov  si, Offset gLineBuf
      mov  di, Offset gPairBuf
      mov  bx, fontOff
      mov  cl, xShift
      mov  ch, lenB
      xor  dx, dx
    @pk_lp:
      lodsb
      xlat
      or   al, al
      jz   @pk_adv
      mov  ah, al
      xor  al, al
      shr  ax, cl
      or   dx, ax
    @pk_adv:
      add  cl, 6
      cmp  cl, 8
      jb   @pk_nx
      mov  al, dh
      stosb
      mov  dh, dl
      xor  dl, dl
      sub  cl, 8
    @pk_nx:
      dec  ch
      jnz  @pk_lp
      or   dh, dh
      jz   @pk_dn
      mov  al, dh
      stosb
    @pk_dn:
      sub  di, Offset gPairBuf
      mov  nBytes, di
    end;
    curY := y + row;
    if gGfxMode = GFX_EGA320 then
      Blit1BitRowEga(gEgaDrawOff + gRowOff[curY] + bx0, nBytes, fg)
    else
    begin
      if (curY and 1) = 0 then colB := bE else colB := bO;
      Blit1BitRowCga4(gRowOff[curY] + (bx0 shl 1), nBytes, colB);
    end;
  end;

  if gGfxMode = GFX_EGA320 then
  begin
    PortW[$3CE] := $0005;
    PortW[$3CE] := $FF08;
  end;
end;

procedure GfxText57Center(y: Integer; const s: string; fg: Byte);
var
  w, x: Integer;
begin
  w := Length(s) * 6;
  if w >= 320 then x := 0 else x := (320 - w) shr 1;
  GfxText57(x, y, s, fg);
end;

procedure GfxText88(x, y: Integer; const s: string; fg: Byte);
begin
  DrawText(x, y, s, fg);
end;

procedure GfxText88Center(y: Integer; const s: string; fg: Byte);
begin
  DrawTextCenter(y, s, fg);
end;

procedure GfxWrapText(x, y, maxCols, maxLines: Integer; const s: string;
                      fg: Byte; var linesUsed: Integer);
var
  p, n, take, sp: Integer;
  ln: string;
begin
  linesUsed := 0;
  p := 1;
  n := Length(s);
  while (p <= n) and (linesUsed < maxLines) do
  begin
    while (p <= n) and (s[p] = ' ') do Inc(p);
    if p > n then Break;
    if p + maxCols - 1 >= n then
    begin
      ln := Copy(s, p, n - p + 1);
      p := n + 1;
    end
    else
    begin
      take := maxCols;
      sp := 0;
      while (take > 0) and (s[p + take] <> ' ') do Dec(take);
      if (take > 0) and (s[p + take] = ' ') then sp := take;
      if sp > 0 then
      begin
        ln := Copy(s, p, sp);
        p := p + sp + 1;
      end
      else
      begin
        ln := Copy(s, p, maxCols);
        p := p + maxCols;
      end;
    end;
    if fg <> GFX_MEASURE then GfxText57(x, y + linesUsed * 8, ln, fg);
    Inc(linesUsed);
  end;
end;

procedure GfxOpenPlayScript(const path: string);
begin
  if Length(path) = 0 then Exit;
  Assign(gPlayFile, path);
  {$I-} Reset(gPlayFile); {$I+}
  if IOResult = 0 then gPlayActive := True;
end;

procedure GfxClosePlayScript;
begin
  if gPlayActive then
  begin
    Close(gPlayFile);
    gPlayActive := False;
  end;
end;

function GfxKeyPressed: Boolean;
var
  r: Registers;
begin
  if gPlayActive or gGfxNoWait then
  begin
    GfxKeyPressed := True;
    Exit;
  end;
  r.AH := $01;
  Intr($16, r);
  GfxKeyPressed := (r.Flags and FZero) = 0;
end;

function GfxReadKey(var isExt: Boolean): Char;
var
  r: Registers;
  ln, cmd, arg: string;
begin
  isExt := False;
  if gPlayActive then
  begin
    while not Eof(gPlayFile) do
    begin
      ReadLn(gPlayFile, ln);
      ln := TrimStr(ln);
      if (Length(ln) = 0) or (ln[1] = '#') then Continue;
      if UpperStr(Copy(ln, 1, 5)) = 'SNAP ' then
      begin
        arg := TrimStr(Copy(ln, 6, 40));
        if Length(arg) > 0 then GfxDumpVram(arg);
        Continue;
      end;
      cmd := UpperStr(ln);
      if cmd = 'ENTER' then begin GfxReadKey := #13; Exit; end
      else if cmd = 'ESC' then begin GfxReadKey := #27; Exit; end
      else if cmd = 'SPACE' then begin GfxReadKey := ' '; Exit; end
      else if cmd = 'BS' then begin GfxReadKey := #8; Exit; end
      else if cmd = 'LEFT' then begin isExt := True; GfxReadKey := #75; Exit; end
      else if cmd = 'RIGHT' then begin isExt := True; GfxReadKey := #77; Exit; end
      else if cmd = 'UP' then begin isExt := True; GfxReadKey := #72; Exit; end
      else if cmd = 'DOWN' then begin isExt := True; GfxReadKey := #80; Exit; end
      else if Copy(cmd, 1, 4) = 'KEY ' then
      begin
        if Length(ln) >= 5 then begin GfxReadKey := ln[5]; Exit; end;
      end
      else
      begin
        GfxReadKey := ln[1];
        Exit;
      end;
    end;
    GfxClosePlayScript;
    GfxReadKey := 'q';
    Exit;
  end;
  if gGfxNoWait then begin GfxReadKey := #13; Exit; end;
  SfxPlayPending;
  r.AH := $00;
  Intr($16, r);
  if r.AL = 0 then
  begin
    isExt := True;
    GfxReadKey := Chr(r.AH);
  end
  else
    GfxReadKey := Chr(r.AL);
end;

{ ---- RLE Image Decoder ---- }

function FindEntry(id: Word): Integer;
var
  i: Integer;
begin
  for i := 0 to Integer(gGfxCount) - 1 do
    if gGfxDir[i].Id = id then begin FindEntry := i; Exit; end;
  FindEntry := -1;
end;

procedure DrawArtAt(id: Word; yStart: Integer);
var
  idx: Integer;
  w, h, y, srcOff: Word;
  useBuf: Boolean;
begin
  idx := FindEntry(id);
  if idx < 0 then Exit;
  w := gGfxDir[idx].W;
  h := gGfxDir[idx].H;
  if (w <> 320) or (gGfxDir[idx].Flags <> 0) then Exit;
  useBuf := (gImgBuf <> nil) and (h <= 160) and (gGfxMode <> GFX_EGA320);
  if useBuf and (yStart >= 10) then GfxShowBusy(True);
  IoSeek(gGfxDir[idx].Off);
  for y := 0 to h - 1 do
  begin
    if gIoLen - gIoPos < 164 then IoEnsure(164);
    srcOff := Ofs(gIoBuf) + gIoPos;
    asm
      cld
      mov  ax, ds
      mov  es, ax
      mov  si, srcOff
      mov  di, Offset gPairBuf
      mov  dx, Offset gPairBuf + 160
    @ar_lp:
      cmp  di, dx
      jae  @ar_dn
      lodsb
      test al, 80h
      jz   @ar_lit
      and  al, 7Fh
      xor  ah, ah
      add  ax, 2
      mov  cx, dx
      sub  cx, di
      cmp  ax, cx
      jbe  @ar_rk
      mov  ax, cx
    @ar_rk:
      mov  cx, ax
      lodsb
      rep  stosb
      jmp  @ar_lp
    @ar_lit:
      xor  ah, ah
      inc  ax
      mov  cx, dx
      sub  cx, di
      cmp  ax, cx
      jbe  @ar_lk
      mov  ax, cx
    @ar_lk:
      mov  cx, ax
      rep  movsb
      jmp  @ar_lp
    @ar_dn:
      sub  si, Offset gIoBuf
      mov  gIoPos, si
    end;
    if useBuf then Move(gPairBuf[0], gImgBuf^[y * 160], 160)
    else BlitPairScanline(yStart + Integer(y));
  end;
  if useBuf then
  begin
    VenetianBlit(yStart, h);
    if yStart >= 10 then GfxShowBusy(False);
  end;
end;

procedure DrawDynamicMapImage(yStart: Integer; fast: Boolean);
var
  idx, sy: Integer;
  h, y, srcOff: Word;
  useBuf: Boolean;
begin
  idx := FindEntry(GFX_MAP);
  if idx < 0 then Exit;
  h := gGfxDir[idx].H;
  if fast and (gImgBuf <> nil) and (h <= 160) then
  begin
    { Instant single-pass blit from cached RAM map buffer when changing highlighted realm }
    for y := 0 to h - 1 do
    begin
      sy := yStart + Integer(y);
      if (gGfxMode = GFX_TANDY320) and (sy >= 0) and (sy < 200) then
        Move(gImgBuf^[y * 160], Mem[$B800 : gRowOff[sy]], 160)
      else
      begin
        Move(gImgBuf^[y * 160], gPairBuf[0], 160);
        BlitPairScanline(sy);
      end;
    end;
    Exit;
  end;
  useBuf := (gImgBuf <> nil) and (h <= 160) and (gGfxMode <> GFX_EGA320);
  if useBuf and (yStart >= 10) then GfxShowBusy(True);
  IoSeek(gGfxDir[idx].Off);
  for y := 0 to h - 1 do
  begin
    if gIoLen - gIoPos < 328 then IoEnsure(328);
    srcOff := Ofs(gIoBuf) + gIoPos;
    asm
      cld
      mov  ax, ds
      mov  es, ax
      mov  si, srcOff
      mov  di, Offset gLineBuf
      mov  dx, Offset gLineBuf + 320
      mov  bx, Offset gProvCol
    @mr_lp:
      cmp  di, dx
      jae  @mr_dn
      lodsb
      test al, 80h
      jz   @mr_lit
      and  al, 7Fh
      xor  ah, ah
      add  ax, 2
      mov  cx, dx
      sub  cx, di
      cmp  ax, cx
      jbe  @mr_rk
      mov  ax, cx
    @mr_rk:
      mov  cx, ax
      lodsb
      xlat
      rep  stosb
      jmp  @mr_lp
    @mr_lit:
      xor  ah, ah
      inc  ax
      mov  cx, dx
      sub  cx, di
      cmp  ax, cx
      jbe  @mr_lk
      mov  ax, cx
    @mr_lk:
      mov  cx, ax
    @mr_ll:
      lodsb
      xlat
      stosb
      loop @mr_ll
      jmp  @mr_lp
    @mr_dn:
      sub  si, Offset gIoBuf
      mov  gIoPos, si
      { Pack 320 palette bytes in gLineBuf -> 160 nibble pairs in gPairBuf }
      mov  si, Offset gLineBuf
      mov  di, Offset gPairBuf
      mov  cx, 160
    @mp_lp:
      lodsw
      shl  al, 1
      shl  al, 1
      shl  al, 1
      shl  al, 1
      or   al, ah
      stosb
      loop @mp_lp
    end;
    if (gImgBuf <> nil) and (h <= 160) then
      Move(gPairBuf[0], gImgBuf^[y * 160], 160);
    if not useBuf then BlitPairScanline(yStart + Integer(y));
  end;
  if useBuf then
  begin
    VenetianBlit(yStart, h);
    if yStart >= 10 then GfxShowBusy(False);
  end;
end;

procedure GfxDrawArt(id: Word; yStart: Integer);
begin
  DrawArtAt(id, yStart);
end;

procedure GfxDrawCapDot(nat: TNationId; yStart: Integer; col, rimCol: Byte);
var
  cx, cy, dx, dy: Integer;
begin
  if (nat < 0) or (nat >= NATION_COUNT) then Exit;
  cx := MapCapX[nat];
  cy := Integer(MapCapY[nat]) + yStart;
  for dy := -2 to 2 do
    for dx := -2 to 2 do
      if dx * dx + dy * dy <= 5 then
      begin
        if dx * dx + dy * dy <= 2 then PutPix(cx + dx, cy + dy, col)
        else PutPix(cx + dx, cy + dy, rimCol);
      end;
end;

procedure DrawCampArrow(x0, y0, x1, y1: Integer; col, rimCol: Byte);
var
  dx, dy, len, tx, ty, bx, by, px, py: Integer;
  d2, r, bit: LongInt;
begin
  dx := x1 - x0;
  dy := y1 - y0;
  d2 := LongInt(dx) * dx + LongInt(dy) * dy;
  r := 0;
  bit := LongInt(1) shl 16;
  while bit > d2 do bit := bit shr 2;
  while bit <> 0 do
  begin
    if d2 >= r + bit then
    begin
      Dec(d2, r + bit);
      r := (r shr 1) + bit;
    end
    else
      r := r shr 1;
    bit := bit shr 2;
  end;
  len := Integer(r);
  if len < 10 then
  begin
    DrawLine(x0, y0, x1, y1, col);
    Exit;
  end;
  tx := x1 - Integer((LongInt(dx) * 6) div len);
  ty := y1 - Integer((LongInt(dy) * 6) div len);
  bx := tx - Integer((LongInt(dx) * 6) div len);
  by := ty - Integer((LongInt(dy) * 6) div len);
  px := Integer((LongInt(-dy) * 3) div len);
  py := Integer((LongInt(dx) * 3) div len);
  DrawLine(x0, y0, tx, ty, rimCol);
  DrawLine(x0 + 1, y0, tx + 1, ty, col);
  DrawLine(tx, ty, bx + px, by + py, col);
  DrawLine(tx, ty, bx - px, by - py, col);
  DrawLine(tx + 1, ty, bx + px + 1, by + py, rimCol);
  DrawLine(tx + 1, ty, bx - px + 1, by - py, rimCol);
end;

procedure GfxDrawMap(w: PWorld; yStart: Integer; hlNat: TNationId; fast: Boolean);
var
  i, cx, cy: Integer;
  own: TNationId;
  col, aCol, aRim: Byte;
  c: PCampaign;
begin
  if not fast then
  begin
    for i := 0 to PROVINCE_COUNT - 1 do
    begin
      if w <> nil then own := w^.Core.ProvinceOwners[i]
      else own := ProvSpecs[i].InitialOwner;
      if (own >= 0) and (own < NATION_COUNT) then
      begin
        if (w <> nil) and (w^.Nations[own] <> nil) and (not w^.Nations[own]^.IsAlive) then
          gProvCol[i] := 8
        else
          gProvCol[i] := MapNatCol[own];
      end
      else
        gProvCol[i] := 8;
    end;
    gProvCol[31] := 1;
    gProvCol[32] := 0;
    gProvCol[33] := 9;
    gProvCol[34] := 3;
    gProvCol[35] := 14;
    gProvCol[36] := 8;
  end;

  DrawDynamicMapImage(yStart, fast);

  if (w <> nil) and (w^.CampCount > 0) then
  begin
    for i := 0 to Integer(w^.CampCount) - 1 do
    begin
      c := w^.Campaigns[i];
      if c = nil then Continue;
      if c^.Defender = w^.Core.PlayerId then
      begin aCol := 12; aRim := 4; end
      else if c^.Attacker = w^.Core.PlayerId then
      begin aCol := 15; aRim := 11; end
      else
      begin aCol := 14; aRim := 6; end;
      DrawCampArrow(MapCapX[c^.Attacker], Integer(MapCapY[c^.Attacker]) + yStart,
                    MapCapX[c^.Defender], Integer(MapCapY[c^.Defender]) + yStart, aCol, aRim);
    end;
  end;

  for i := 0 to NATION_COUNT - 1 do
  begin
    cx := MapCapX[i];
    cy := Integer(MapCapY[i]) + yStart;
    if (hlNat >= 0) and (i = hlNat) then
      DrawBox(cx - 5, cy - 5, cx + 5, cy + 5, 14);
    if (w <> nil) and (i = w^.Core.PlayerId) then col := 14 else col := 15;
    GfxDrawCapDot(TNationId(i), yStart, col, 0);
    if gGfxMode = GFX_CGA4 then
    begin
      { Four colors cannot tell seven realms apart, so number the capitals as in the legend }
      FillRect(cx + 7, cy - 4, cx + 13, cy + 4, 0);
      GfxText57(cx + 8, cy - 3, FmtInt(i + 1), 15);
    end;
  end;
end;

{ ---- High-level In-Game Art & Map Screens ---- }

{ 160-pixel modes fit only 18 letters across, so a caption there takes up to two rows }
procedure CaptionWide(y: Integer; const s: string; col: Byte);
var
  cut: Integer;
begin
  if Length(s) <= 18 then begin DrawTextCenter(y + 4, s, col); Exit; end;
  cut := 18;
  while (cut > 1) and (s[cut + 1] <> ' ') and (s[cut] <> ' ') do Dec(cut);
  if cut <= 1 then cut := 18;
  DrawTextCenter(y, TrimStr(Copy(s, 1, cut)), col);
  DrawTextCenter(y + 8, Copy(TrimStr(Copy(s, cut + 1, 60)), 1, 18), col);
end;

procedure GfxShowArt(id: Word; const title, sub1, sub2: string);
var
  yArt, yBox: Integer;
begin
  if not GfxAvailable then Exit;
  GfxEnter;
  if gGfxMode = GFX_CGA16 then
    yArt := 44
  else if id = GFX_TITLE then
    yArt := 6
  else
    yArt := 10;
  DrawArtAt(id, yArt);
  if gGfxMode = GFX_CGA16 then
  begin
    DrawHLine(0, 319, yArt - 4, 14);
    DrawHLine(0, 319, yArt + 114, 14);
  end
  else
  begin
    yBox := yArt + 114;
    if id = GFX_TITLE then yBox := 124;
    DrawBox(2, yBox, 317, 196, 6);
    DrawBox(4, yBox + 2, 315, 194, 14);
    if gGfxMode = GFX_TANDY160 then
    begin
      CaptionWide(yBox + 5, title, 14);
      if Length(sub1) > 0 then CaptionWide(yBox + 23, sub1, 15);
      if Length(sub2) > 0 then CaptionWide(yBox + 41, sub2, 7);
      DrawTextCenter(185, '[ Press any key ]', 11);
    end
    else
    begin
      DrawTextCenter(yBox + 10, Copy(title, 1, 38), 14);
      if Length(sub1) > 0 then DrawTextCenter(yBox + 24, Copy(sub1, 1, 38), 15);
      if Length(sub2) > 0 then DrawTextCenter(yBox + 36, Copy(sub2, 1, 38), 7);
      DrawTextCenter(184, '[ Press any key to continue ]', 11);
    end;
  end;
  GfxWaitKey;
  GfxLeave;
end;

procedure GfxShowCity(w: PWorld; p: PNation);
var
  id: Word;
  t, s1, s2: string;
begin
  if (not GfxAvailable) or (p = nil) then Exit;
  if p^.Greer.CollapseStage >= 3 then
    id := GFX_CITY_RUIN + Word(p^.Id)
  else
    id := GFX_CITY_GOOD + Word(p^.Id);
  t := UpperStr(NationCapital(p^.Id)) + ' (' + WeatherName(p^.LastWeather) + ')';
  s1 := 'Pop ' + FmtPopK(p^.TotalPop) + ' | Cap ' + FmtFx0(p^.Greer.Capital) +
        ' | Forts ' + FmtFx0(p^.Fortifications);
  s2 := 'Fleet ' + FmtInt(p^.Fleet) + ' | Temples ' + FmtFx0(p^.Religion.Network);
  GfxShowArt(id, t, s1, s2);
end;

procedure GfxShowBattle(const ev: TBattleEvent);
var
  id: Word;
  t, s1, s2: string;
begin
  if not GfxAvailable then Exit;
  id := GFX_BATTLE_BASE + Word(ev.Terrain);
  t := NationShort(ev.Attacker) + ' vs ' + NationShort(ev.Defender);
  s1 := FmtComma(ev.AtkTroops) + ' vs ' + FmtComma(ev.DfnTroops + ev.DfnMilitia) + ' troops';
  s2 := TerrainName(ev.Terrain) + ' | ' + WeatherName(ev.Weather) + ' skies';
  GfxShowArt(id, t, s1, s2);
end;

procedure GfxShowMap(w: PWorld);
var
  i, x, yOff: Integer;
  hdr: string;
begin
  if not GfxAvailable then Exit;
  if gGfxMode = GFX_CGA16 then yOff := 20 else yOff := 0;
  GfxEnter;
  GfxDrawMap(w, yOff, NAT_NONE, False);

  { Bottom legend & year banner in rows 160..199 (skipped in 160x100 CGA) }
  if gGfxMode <> GFX_CGA16 then
  begin
    if w <> nil then
      hdr := 'KALYRIA - Yr ' + FmtInt(w^.Core.Year) + ' (' + ClimateName(w^.Core.ClimatePhase) + ')'
    else
      hdr := 'THE CONTINENT OF KALYRIA';
    if gGfxMode = GFX_TANDY160 then CaptionWide(164, hdr, 14)
    else DrawTextCenter(163, Copy(hdr, 1, 38), 14);
    { 7 color legend swatches }
    if gGfxMode <> GFX_TANDY160 then
    begin
      x := 10;
      for i := 0 to 6 do
      begin
        FillRect(x, 175, x + 6, 181, MapNatCol[i]);
        DrawBox(x, 175, x + 6, 181, 15);
        DrawText(x + 9, 175, MapNatTag[i], 15);
        Inc(x, 44);
      end;
    end;
    if gGfxMode = GFX_TANDY160 then
      DrawTextCenter(189, '[ Press any key ]', 11)
    else
      DrawTextCenter(189, '[ Press any key for text map ]', 11);
  end;

  GfxWaitKey;
  GfxLeave;
end;

end.
