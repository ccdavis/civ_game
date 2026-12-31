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
  IO_BUF_SZ = 512;

  { CGA Mode 04h Palette 0 (high intensity): 0=Black, 1=LtGreen, 2=LtRed, 3=Yellow }
  Cga4Even: array[0..15] of Byte = (
    0, 0, 1, 1, 2, 2, 2, 1,  0, 1, 1, 1, 2, 2, 3, 3
  );
  Cga4Odd: array[0..15] of Byte = (
    0, 1, 1, 3, 2, 0, 3, 3,  2, 0, 1, 3, 2, 3, 3, 3
  );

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
  gProvCol: array[0..36] of Byte;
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

{ ---- Low-level video mode setup & pixel/scanline primitives ---- }

procedure SetBiosMode(m: Byte);
var
  r: Registers;
begin
  r.AX := m;
  Intr($10, r);
end;

procedure GfxEnter;
var
  r: Registers;
  i: Word;
begin
  if gInGfx or (gGfxMode = GFX_NONE) then Exit;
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
        off := ((Word(y) and 3) shl 13) + (Word(y shr 2) * 160) + Word(x shr 1);
        b := Mem[$B800:off];
        if (x and 1) = 0 then
          Mem[$B800:off] := (b and $0F) or (col shl 4)
        else
          Mem[$B800:off] := (b and $F0) or col;
      end;
    GFX_TANDY160:
      begin
        x := x shr 1;
        off := ((Word(y) and 1) shl 13) + (Word(y shr 1) * 80) + Word(x shr 1);
        b := Mem[$B800:off];
        if (x and 1) = 0 then
          Mem[$B800:off] := (b and $0F) or (col shl 4)
        else
          Mem[$B800:off] := (b and $F0) or col;
      end;
    GFX_EGA320:
      begin
        off := gEgaDrawOff + Word(y) * 40 + Word(x shr 3);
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
        off := Word(y shr 1) * 160 + Word(x shr 2) * 2 + 1;
        b := Mem[$B800:off];
        if ((x shr 1) and 1) = 0 then
          Mem[$B800:off] := (b and $0F) or (col shl 4)
        else
          Mem[$B800:off] := (b and $F0) or col;
      end;
    GFX_CGA4:
      begin
        if ((x + y) and 1) = 0 then c2 := Cga4Even[col] else c2 := Cga4Odd[col];
        off := ((Word(y) and 1) shl 13) + (Word(y shr 1) * 80) + Word(x shr 2);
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
  off, i: Word;
  p0, p1, p2, p3: array[0..39] of Byte;
  b0, b1, b2, b3, c, bit, c0, c1, c2, c3: Byte;
  bx, px: Word;
begin
  if (y < 0) or (y >= 200) then Exit;
  case gGfxMode of
    GFX_TANDY320:
      begin
        off := ((Word(y) and 3) shl 13) + (Word(y shr 2) * 160);
        Move(gPairBuf[0], Mem[$B800:off], 160);
      end;
    GFX_TANDY160:
      begin
        off := ((Word(y) and 1) shl 13) + (Word(y shr 1) * 80);
        for i := 0 to 79 do
          Mem[$B800 : off + i] := (gPairBuf[i shl 1] and $F0) or (gPairBuf[(i shl 1) + 1] shr 4);
      end;
    GFX_CGA16:
      begin
        if (y and 1) <> 0 then Exit;
        off := Word(y shr 1) * 160 + 1;
        for i := 0 to 79 do
        begin
          { Take left pixel of pair 2i and left pixel of pair 2i+1 }
          Mem[$B800 : off + (i shl 1)] :=
            (gPairBuf[i shl 1] and $F0) or (gPairBuf[(i shl 1) + 1] shr 4);
        end;
      end;
    GFX_EGA320:
      begin
        for bx := 0 to 39 do
        begin
          b0 := 0; b1 := 0; b2 := 0; b3 := 0;
          px := bx shl 2; { 4 packed pairs = 8 pixels }
          for i := 0 to 3 do
          begin
            c := gPairBuf[px + i] shr 4;
            bit := $80 shr (i shl 1);
            if (c and 1) <> 0 then b0 := b0 or bit;
            if (c and 2) <> 0 then b1 := b1 or bit;
            if (c and 4) <> 0 then b2 := b2 or bit;
            if (c and 8) <> 0 then b3 := b3 or bit;
            c := gPairBuf[px + i] and $0F;
            bit := bit shr 1;
            if (c and 1) <> 0 then b0 := b0 or bit;
            if (c and 2) <> 0 then b1 := b1 or bit;
            if (c and 4) <> 0 then b2 := b2 or bit;
            if (c and 8) <> 0 then b3 := b3 or bit;
          end;
          p0[bx] := b0; p1[bx] := b1; p2[bx] := b2; p3[bx] := b3;
        end;
        off := gEgaDrawOff + Word(y) * 40;
        PortW[$3C4] := $0102; Move(p0[0], Mem[$A000:off], 40);
        PortW[$3C4] := $0202; Move(p1[0], Mem[$A000:off], 40);
        PortW[$3C4] := $0402; Move(p2[0], Mem[$A000:off], 40);
        PortW[$3C4] := $0802; Move(p3[0], Mem[$A000:off], 40);
        PortW[$3C4] := $0F02;
      end;
    GFX_CGA4:
      begin
        off := ((Word(y) and 1) shl 13) + (Word(y shr 1) * 80);
        if (y and 1) = 0 then
        begin
          for i := 0 to 79 do
          begin
            c0 := Cga4Even[gPairBuf[i shl 1] shr 4];
            c1 := Cga4Odd[gPairBuf[i shl 1] and $0F];
            c2 := Cga4Even[gPairBuf[(i shl 1) + 1] shr 4];
            c3 := Cga4Odd[gPairBuf[(i shl 1) + 1] and $0F];
            Mem[$B800 : off + i] := (c0 shl 6) or (c1 shl 4) or (c2 shl 2) or c3;
          end;
        end
        else
        begin
          for i := 0 to 79 do
          begin
            c0 := Cga4Odd[gPairBuf[i shl 1] shr 4];
            c1 := Cga4Even[gPairBuf[i shl 1] and $0F];
            c2 := Cga4Odd[gPairBuf[(i shl 1) + 1] shr 4];
            c3 := Cga4Even[gPairBuf[(i shl 1) + 1] and $0F];
            Mem[$B800 : off + i] := (c0 shl 6) or (c1 shl 4) or (c2 shl 2) or c3;
          end;
        end;
      end;
  end;
end;

{ ---- Drawing helpers (8x8 IBM ROM BIOS font at $F000:$FA6E + Bresenham lines) ---- }

procedure DrawHLine(x0, x1, y: Integer; col: Byte);
var
  x: Integer;
begin
  for x := x0 to x1 do PutPix(x, y, col);
end;

procedure DrawBox(x0, y0, x1, y1: Integer; col: Byte);
var
  y: Integer;
begin
  DrawHLine(x0, x1, y0, col);
  DrawHLine(x0, x1, y1, col);
  for y := y0 to y1 do
  begin
    PutPix(x0, y, col);
    PutPix(x1, y, col);
  end;
end;

procedure FillRect(x0, y0, x1, y1: Integer; col: Byte);
var
  y, x, bx0, bx1, cnt: Integer;
  off: Word;
  p, cE, cO, bE, bO: Byte;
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
    for y := y0 to y1 do
    begin
      if (x0 and 1) <> 0 then PutPix(x0, y, col);
      if (x1 and 1) = 0 then PutPix(x1, y, col);
      if bx1 >= bx0 then
      begin
        off := ((Word(y) and 3) shl 13) + (Word(y shr 2) * 160) + Word(bx0);
        FillChar(Mem[$B800:off], Word(bx1 - bx0 + 1), p);
      end;
    end;
  end
  else if gGfxMode = GFX_EGA320 then
  begin
    bx0 := (x0 + 7) shr 3;
    bx1 := ((x1 + 1) shr 3) - 1;
    if bx1 >= bx0 then
    begin
      cnt := bx1 - bx0 + 1;
      PortW[$3C4] := $0F02;
      PortW[$3CE] := (Word(col) shl 8) or $00;
      PortW[$3CE] := $0F01;
      PortW[$3CE] := $FF08;
      for y := y0 to y1 do
      begin
        off := gEgaDrawOff + Word(y) * 40 + Word(bx0);
        FillChar(Mem[$A000:off], Word(cnt), $FF);
      end;
      PortW[$3CE] := $0001;
    end;
    for y := y0 to y1 do
    begin
      x := x0;
      while (x <= x1) and (x < (bx0 shl 3)) do begin PutPix(x, y, col); Inc(x); end;
      { A narrow box may hold no whole byte; then every pixel is drawn one by one }
      if bx1 >= bx0 then x := (bx1 + 1) shl 3;
      while x <= x1 do begin PutPix(x, y, col); Inc(x); end;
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
    for y := y0 to y1 do
    begin
      x := x0;
      while (x <= x1) and (x < (bx0 shl 2)) do begin PutPix(x, y, col); Inc(x); end;
      if bx1 >= bx0 then
      begin
        off := ((Word(y) and 1) shl 13) + (Word(y shr 1) * 80) + Word(bx0);
        if (y and 1) = 0 then p := bE else p := bO;
        FillChar(Mem[$B800:off], Word(bx1 - bx0 + 1), p);
        x := (bx1 + 1) shl 2;
      end;
      while x <= x1 do begin PutPix(x, y, col); Inc(x); end;
    end;
  end
  else
    for y := y0 to y1 do DrawHLine(x0, x1, y, col);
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
        begin
          off := ((Word(y) and 3) shl 13) + (Word(y shr 2) * 160) + Word(bx0);
          FillChar(Mem[$B800:off], Word(bx1 - bx0 + 1), p);
        end;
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
          off := ((Word(y) and 1) shl 13) + (Word(y shr 1) * 80) + Word(bx0);
          if (y and 1) = 0 then p := bE else p := bO;
          FillChar(Mem[$B800:off], Word(bx1 - bx0 + 1), p);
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
begin
  for pass := 0 to 3 do
  begin
    y := pass;
    while y < h do
    begin
      Move(gImgBuf^[y * 160], gPairBuf[0], 160);
      BlitPairScanline(yStart + Integer(y));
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

procedure DrawText(x, y: Integer; const s: string; fg: Byte);
var
  i, step: Integer;
begin
  { CGA 160x100 has 2x2 pixels so skip tiny 8x8 body text; 320px modes have crisp 40-col text }
  if gGfxMode = GFX_CGA16 then Exit;
  if gGfxMode = GFX_TANDY160 then step := 16 else step := 8;
  for i := 1 to Length(s) do
  begin
    if x + step > 320 then Break;
    DrawChar8x8(x, y, s[i], fg);
    Inc(x, step);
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
  i: Integer;
begin
  for i := 1 to Length(s) do
  begin
    if x + 5 > 320 then Break;
    DrawChar57(x, y, s[i], fg);
    Inc(x, 6);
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
  w, h, y, pairs, pos, cnt, k: Word;
  cmd, v: Byte;
  useBuf: Boolean;
begin
  idx := FindEntry(id);
  if idx < 0 then Exit;
  w := gGfxDir[idx].W;
  h := gGfxDir[idx].H;
  if (w <> 320) or (gGfxDir[idx].Flags <> 0) then Exit;
  pairs := w shr 1; { 160 packed pixel pairs per scanline }
  useBuf := (gImgBuf <> nil) and (h <= 160);
  if useBuf and (yStart >= 10) then GfxShowBusy(True);
  IoSeek(gGfxDir[idx].Off);
  for y := 0 to h - 1 do
  begin
    pos := 0;
    while pos < pairs do
    begin
      cmd := IoByte;
      if (cmd and $80) <> 0 then
      begin
        cnt := (cmd and $7F) + 2;
        v := IoByte;
        if pos + cnt > pairs then cnt := pairs - pos;
        FillChar(gPairBuf[pos], cnt, v);
        Inc(pos, cnt);
      end
      else
      begin
        cnt := (cmd and $7F) + 1;
        if pos + cnt > pairs then cnt := pairs - pos;
        for k := 0 to cnt - 1 do
          gPairBuf[pos + k] := IoByte;
        Inc(pos, cnt);
      end;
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
  idx: Integer;
  h, y, pos, cnt, k: Word;
  cmd, v, c1, c2: Byte;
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
      Move(gImgBuf^[y * 160], gPairBuf[0], 160);
      BlitPairScanline(yStart + Integer(y));
    end;
    Exit;
  end;
  useBuf := (gImgBuf <> nil) and (h <= 160);
  if useBuf and (yStart >= 10) then GfxShowBusy(True);
  IoSeek(gGfxDir[idx].Off);
  for y := 0 to h - 1 do
  begin
    pos := 0;
    while pos < 320 do
    begin
      cmd := IoByte;
      if (cmd and $80) <> 0 then
      begin
        cnt := (cmd and $7F) + 2;
        v := IoByte;
        if v <= 36 then v := gProvCol[v] else v := 0;
        if pos + cnt > 320 then cnt := 320 - pos;
        FillChar(gLineBuf[pos], cnt, v);
        Inc(pos, cnt);
      end
      else
      begin
        cnt := (cmd and $7F) + 1;
        if pos + cnt > 320 then cnt := 320 - pos;
        for k := 0 to cnt - 1 do
        begin
          v := IoByte;
          if v <= 36 then gLineBuf[pos + k] := gProvCol[v] else gLineBuf[pos + k] := 0;
        end;
        Inc(pos, cnt);
      end;
    end;
    for k := 0 to 159 do
    begin
      c1 := gLineBuf[k shl 1];
      c2 := gLineBuf[(k shl 1) + 1];
      gPairBuf[k] := (c1 shl 4) or c2;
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

procedure GfxDrawMap(w: PWorld; yStart: Integer; hlNat: TNationId; fast: Boolean);
var
  i, cx, cy: Integer;
  own: TNationId;
  col: Byte;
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
      DrawLine(MapCapX[c^.Attacker], Integer(MapCapY[c^.Attacker]) + yStart,
               MapCapX[c^.Defender], Integer(MapCapY[c^.Defender]) + yStart, 4);
      DrawLine(MapCapX[c^.Attacker] + 1, Integer(MapCapY[c^.Attacker]) + yStart,
               MapCapX[c^.Defender] + 1, Integer(MapCapY[c^.Defender]) + yStart, 15);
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
