{$I KDefs.inc}
unit KAtariGfx;

{ Atari ST / STE True MFP 68901 Timer-B Mid-Screen Resolution + Palette Split Engine:
  - LAYOUT_ART  : Y=0..55  Low-Res 320px (16 custom colors palTop)
                  Y=56..111 Low-Res 320px (16 custom colors palBot -> 32 colors/fresco!)
                  Y=112..199 Med-Res 640px (80-col crisp 8x8 UI with Royal Navy bars!)
  - LAYOUT_MAP  : Y=0..159  Low-Res 320px (16-color shaded Mediterranean dynamic map)
                  Y=160..199 Med-Res 640px (80-col status bar + 7-realm legend + buttons)
  - LAYOUT_PAGE : Y=0..199  Med-Res 640px (full 22-row x 80-col crisp reader!)
  - Palette words use STE 12-bit encoding (auto-compatible with 512-color stock 520ST!). }

interface

uses KCore;

const
  GFX_TITLE         = 0;
  GFX_MAP           = 1;
  GFX_CITY_GOOD     = 2;   { +0..6 }
  GFX_CITY_RUIN     = 9;   { +0..6 }
  GFX_BATTLE_BASE   = 16;  { +0..5 }
  GFX_SCENE_MUSTER  = 22;
  GFX_SCENE_MARCH   = 23;
  GFX_SCENE_ENVOYS  = 24;
  GFX_SCENE_SCHOLAR = 25;
  GFX_SCENE_CAMP    = 26;

  LAYOUT_ART  = 0;  { UI spans Y=112..199 -> local 0..87 (88px) }
  LAYOUT_MAP  = 1;  { UI spans Y=160..199 -> local 0..39 (40px) }
  LAYOUT_PAGE = 2;  { UI spans Y=0..199   -> local 0..199 (200px) }

  UI_W       = 640;
  UI_H_ART   = 88;
  UI_H_MAP   = 40;
  UI_H_PAGE  = 200;

  { 4-color Med-Res UI logical palette:
    0 = Background (Royal Navy in top/footer bars, Deep Aegean Night in body)
    1 = Sunlit Ivory (crisp readable body text)
    2 = Classical Gold (titles, borders, active highlights, alerts)
    3 = Bright Aqua (hotkeys, links, accents) }
  COL_BG    = 0;
  COL_IVORY = 1;
  COL_GOLD  = 2;
  COL_AQUA  = 3;

  KEY_UP     = #1;
  KEY_DOWN   = #2;
  KEY_LEFT   = #3;
  KEY_RIGHT  = #4;
  KEY_ENTER  = #13;
  KEY_ESC    = #27;
  KEY_BKSP   = #8;

  MAP_SEA     = 31;
  MAP_BORDER  = 32;
  MAP_RIVER   = 33;
  MAP_GRID    = 34;
  MAP_FRAME   = 35;
  MAP_MTN     = 36;
  MAP_SHALLOW = 37;
  MAP_STIPPLE = 38;

  MAX_STX_ENTRIES = 32;

{$I ../pascal/KMapGeo.inc}

var
  gLayout: Byte;
  gScriptActive: Boolean;

function AtariGfxInit(const stxPath: string): Boolean;
procedure AtariGfxDone;
procedure AtariSetLayout(lay: Byte);
procedure AtariPresent;
procedure AtariDrawToFront(enable: Boolean);
procedure AtariSyncArtBack;
procedure AtariSyncAllBack;
function AtariUiHeight: Integer;
procedure AtariDelayVbls(n: Integer);

{ Art Region (320x112 / 320x160 Low-Res 4-plane interleaved) }
procedure AtariDrawArt(id: Word);
procedure AtariDrawDynamicMap(const provOwner: array of Byte; const natCol: array of Byte);
procedure AtariArtPixel(x, y: Integer; col: Byte);
procedure AtariArtLine(x0, y0, x1, y1: Integer; col: Byte);
procedure AtariArtArrow(x0, y0, x1, y1: Integer; col: Byte);
procedure AtariArtFillRect(x0, y0, x1, y1: Integer; col: Byte);
procedure AtariArtDot(cx, cy, r: Integer; fillCol, ringCol: Byte);
procedure AtariArtText(x, y: Integer; const s: string; col: Byte);
procedure AtariDrawSundialArt(season: Byte; yearNum: Integer; const stageText: string);

{ HiRes 640px Med-Res UI Primitives (80-col crisp 8x8 font, local Y 0..AtariUiHeight-1) }
procedure UiClear(bg: Byte);
procedure UiFillRect(x0, y0, x1, y1: Integer; col: Byte);
procedure UiFrameRect(x0, y0, x1, y1: Integer; col: Byte);
procedure UiHLine(x0, x1, y: Integer; col: Byte);
procedure UiText(x, y: Integer; const s: string; fg: Byte);
procedure UiTextBg(x, y: Integer; const s: string; fg, bg: Byte);
procedure UiTextCenter(y: Integer; const s: string; fg: Byte);
procedure UiWrapText(x, y, maxCols, maxRows: Integer; const s: string; fg: Byte; var usedRows: Integer);

{ Keyboard + Playscript Input }
function AtariPollEvent(var ch: Char): Boolean;
function AtariWaitEvent: Char;
function AtariKeyPending: Boolean;
procedure AtariScriptLoad(const path: string);

implementation

{$I KAtariFont.inc}

function xbios_physbase: pointer; syscall 14 2;
function xbios_getrez: smallint; syscall 14 4;
procedure xbios_setscreen(logloc, physloc: pointer; rez: smallint); syscall 14 5;
procedure xbios_vsync; syscall 14 37;
function xbios_supexec(fn: pointer): longint; syscall 14 38;
function bios_bconstat(dev: smallint): longint; syscall 13 1;
function bios_bconin(dev: smallint): longint; syscall 13 2;

type
  TStxDirEntry = record
    Id: Word;
    W, H: Word;
    Flags: Byte;
    SplitY: Byte;
    Off: LongInt;
    Len: LongInt;
  end;

  TByteBuf = array[0..65534] of Byte;
  PByteBuf = ^TByteBuf;
  TWordArr = array[0..15] of Word;

const
  { STE-encoded 12-bit UI palette (also degrades cleanly to ST 9-bit 512-color!)
    Linear -> STE rot(n)=((n>>1)&7)|((n&1)<<3):
      $0112 (Deep Night) -> $0881
      $0125 (Royal Navy) -> $081A
      $0FFE (Ivory)      -> $0FF7
      $0FD5 (Gold)       -> $0FEA
      $05EE (Aqua)       -> $0A77 }
  UI_BG_NIGHT = $0881;
  UI_BG_BAR   = $081A;
  UI_FG_IVORY = $0FF7;
  UI_FG_GOLD  = $0FEA;
  UI_FG_AQUA  = $0A77;

  { Sundial 16-color STE-encoded palette }
  SUNDIAL_PAL16: array[0..15] of Word = (
    $0881, $011A, $092B, $023C, $0B4E, $0357, $0FF7, $0918,
    $0291, $0BA9, $04B2, $0DC3, $0FEA, $0FF4, $0F21, $0A77
  );

{ Globals accessed by 68000 VBL / Timer-B ISRs (exported via public name for clean asm!) }
var
  gIsrLayout: Byte;
  gIsrStage: Byte;
  gIsrActive: Byte;
  gVblFlip: Byte;
  gNextPhysHi: Byte;
  gNextPhysMid: Byte;
  gNextLayout: Byte;
  gPalTop: array[0..15] of Word;
  gPalBot: array[0..15] of Word;
  gNextPalTop: array[0..15] of Word;
  gNextPalBot: array[0..15] of Word;
  gOldVbl: Pointer;
  gOldTb: Pointer;
  gOldIera: Byte;
  gOldImra: Byte;
  gOldTbcr: Byte;
  gOldRez: SmallInt;
  gOldPal: array[0..15] of Word;
  gOrigPhys: PByteBuf;
  gBackRaw: Pointer;
  gFrontBuf: PByteBuf;
  gBackBuf: PByteBuf;
  gPhys: PByteBuf;
  gBackDirty: Boolean;
  gDrawFront: Boolean;
  gUiBaseY: Integer;
  gRowOff: array[0..199] of Word;

  gStxFile: File;
  gStxOpen: Boolean;
  gStxCache: PByteBuf;
  gStxCacheSize: LongInt;
  gStxCount: Word;
  gStxDir: array[0..MAX_STX_ENTRIES - 1] of TStxDirEntry;
  gIOBuf: PByteBuf;
  gMapBuf: PByteBuf;
  gMapPal: array[0..15] of Word;
  gMapLoaded: Boolean;
  gScriptBuf: array[0..4095] of Char;
  gScriptLen: Integer;
  gScriptPos: Integer;
  gGfxReady: Boolean;
  gLoadLastStat: string[64];
  gLoadLastW: Integer;

procedure ShowAtariLoadProgress(pct: Integer; const status: string); forward;
procedure EnsureMapLoaded; forward;

{ ---- 68000 MFP Timer-B Horizontal Blank ISR & VBL ISR ---- }

procedure AtariHblIsr; assembler; nostackframe;
asm
  movem.l d0-d1/a0-a2, -(sp)
  move.l  #$FFFFFA00, a2       { MFP 68901 base }
  move.l  #$FFFF8240, a1       { Shifter palette base ($20(a1) = $FF8260 rez) }
  clr.b   $1B(a2)              { Pause Timer B while reconfiguring }

  { Ultra-fast path for LAYOUT_ART stage 0 (Y=56 16-color palette swap inside HBL!) }
  tst.b   gIsrLayout
  bne     @not_art
  move.b  gIsrStage, d1
  bne     @art_later
  lea     gPalBot, a0
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.b  #1, gIsrStage
  move.b  #56, $21(a2)
  move.b  #8, $1B(a2)
  bra     @hbl_done

@not_art:
  move.b  gIsrLayout, d0
  cmp.b   #2, d0
  beq     @page_mode
  bra     @map_mode

@art_later:
  { ---- LAYOUT_ART (0): S1=Y112 Med-Res+Bar, S2=Y121 Night, S3=Y188 Bar ---- }
  cmp.b   #1, d1
  beq     @art_s1
  cmp.b   #2, d1
  beq     @art_s2

  move.w  #UI_BG_BAR, (a1)
  bra     @hbl_done

@art_s1:
  move.b  #1, $20(a1)          { Switch Shifter to 640px Med-Res! }
  move.w  #UI_BG_BAR,   0(a1)
  move.w  #UI_FG_IVORY, 2(a1)
  move.w  #UI_FG_GOLD,  4(a1)
  move.w  #UI_FG_AQUA,  6(a1)
  move.b  #2, gIsrStage
  move.b  #9, $21(a2)
  move.b  #8, $1B(a2)
  bra     @hbl_done

@art_s2:
  move.w  #UI_BG_NIGHT, (a1)
  move.b  #3, gIsrStage
  move.b  #67, $21(a2)
  move.b  #8, $1B(a2)
  bra     @hbl_done

@map_mode:
  { ---- LAYOUT_MAP (1): S0=Y160 Med-Res+Bar, S1=Y169 Night, S2=Y188 Bar ---- }
  move.b  gIsrStage, d1
  beq     @map_s0
  cmp.b   #1, d1
  beq     @map_s1
  move.w  #UI_BG_BAR, (a1)
  bra     @hbl_done

@map_s0:
  move.b  #1, $20(a1)
  move.w  #UI_BG_BAR,   0(a1)
  move.w  #UI_FG_IVORY, 2(a1)
  move.w  #UI_FG_GOLD,  4(a1)
  move.w  #UI_FG_AQUA,  6(a1)
  move.b  #1, gIsrStage
  move.b  #9, $21(a2)
  move.b  #8, $1B(a2)
  bra     @hbl_done

@map_s1:
  move.w  #UI_BG_NIGHT, (a1)
  move.b  #2, gIsrStage
  move.b  #19, $21(a2)
  move.b  #8, $1B(a2)
  bra     @hbl_done

@page_mode:
  { ---- LAYOUT_PAGE (2): S0=Y9 Night, S1=Y188 Bar ---- }
  move.b  gIsrStage, d1
  bne     @page_s1
  move.w  #UI_BG_NIGHT, (a1)
  move.b  #1, gIsrStage
  move.b  #179, $21(a2)
  move.b  #8, $1B(a2)
  bra     @hbl_done

@page_s1:
  move.w  #UI_BG_BAR, (a1)

@hbl_done:
  bclr    #0, $0F(a2)          { Acknowledge MFP Timer-B interrupt (ISRA bit 0) }
  movem.l (sp)+, d0-d1/a0-a2
  rte
end;

procedure AtariVblIsr; assembler; nostackframe;
asm
  movem.l d0-d1/a0-a2, -(sp)
  tst.b   gIsrActive
  beq     @vbl_chain

  move.l  #$FFFFFA00, a2
  move.l  #$FFFF8240, a1
  clr.b   $1B(a2)              { Stop Timer B at top of frame }
  clr.b   gIsrStage

  { Atomic Hardware Double-Buffer Flip + Palette + Layout commit during VBL! }
  tst.b   gVblFlip
  beq     @no_flip
  clr.b   gVblFlip
  move.l  #$FFFF8201, a0
  move.b  gNextPhysHi,  (a0)
  move.b  gNextPhysMid, 2(a0)
  move.b  gNextLayout,  gIsrLayout
  lea     gNextPalTop, a0
  lea     gPalTop, a1
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  lea     gNextPalBot, a0
  lea     gPalBot, a1
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  #$FFFF8240, a1
@no_flip:

  move.b  gIsrLayout, d0
  cmp.b   #2, d0
  beq     @vbl_page

  { LAYOUT_ART (0) or LAYOUT_MAP (1): Start frame in 320px Low-Res + gPalTop }
  clr.b   $20(a1)
  lea     gPalTop, a0
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+
  move.l  (a0)+, (a1)+

  cmp.b   #1, d0
  beq     @vbl_arm_map
  move.b  #56, $21(a2)
  move.b  #8, $1B(a2)
  bra     @vbl_chain

@vbl_arm_map:
  move.b  #160, $21(a2)
  move.b  #8, $1B(a2)
  bra     @vbl_chain

@vbl_page:
  move.b  #1, $20(a1)
  move.w  #UI_BG_BAR,   0(a1)
  move.w  #UI_FG_IVORY, 2(a1)
  move.w  #UI_FG_GOLD,  4(a1)
  move.w  #UI_FG_AQUA,  6(a1)
  move.b  #9, $21(a2)
  move.b  #8, $1B(a2)

@vbl_chain:
  movem.l (sp)+, d0-d1/a0-a2
  move.l  gOldVbl, -(sp)
  rts
end;

procedure InstallIsrsSup;
var
  i: Integer;
  pPal: ^TWordArr;
  pVec: ^Pointer;
  pByte: ^Byte;
begin
  { Save original 16 ST palette entries }
  pPal := Pointer($FFFF8240);
  for i := 0 to 15 do gOldPal[i] := pPal^[i];

  { Mask interrupts cleanly during vector swap }
  asm
    ori.w #$0700, sr
  end;

  pByte := Pointer($FFFFFA07); gOldIera := pByte^;
  pByte := Pointer($FFFFFA13); gOldImra := pByte^;
  pByte := Pointer($FFFFFA1B); gOldTbcr := pByte^;

  pByte := Pointer($FFFFFA1B); pByte^ := 0; { Halt Timer B }

  pVec := Pointer($0070); gOldVbl := pVec^;
  pVec := Pointer($0120); gOldTb  := pVec^;

  pVec := Pointer($0120); pVec^ := @AtariHblIsr;
  pVec := Pointer($0070); pVec^ := @AtariVblIsr;

  { Enable MFP Timer B (bit 0 of IERA & IMRA) }
  pByte := Pointer($FFFFFA07); pByte^ := pByte^ or 1;
  pByte := Pointer($FFFFFA13); pByte^ := pByte^ or 1;
  gIsrActive := 1;

  asm
    andi.w #$F8FF, sr
    ori.w  #$0300, sr
  end;
end;

procedure RemoveIsrsSup;
var
  i: Integer;
  pPal: ^TWordArr;
  pVec: ^Pointer;
  pByte: ^Byte;
begin
  asm
    ori.w #$0700, sr
  end;
  gIsrActive := 0;
  pByte := Pointer($FFFFFA1B); pByte^ := 0;
  pVec := Pointer($0070); pVec^ := gOldVbl;
  pVec := Pointer($0120); pVec^ := gOldTb;
  pByte := Pointer($FFFFFA07); pByte^ := gOldIera;
  pByte := Pointer($FFFFFA13); pByte^ := gOldImra;
  pByte := Pointer($FFFFFA1B); pByte^ := gOldTbcr;
  asm
    andi.w #$F8FF, sr
    ori.w  #$0300, sr
  end;

  pPal := Pointer($FFFF8240);
  for i := 0 to 15 do pPal^[i] := gOldPal[i];
end;

{ ---- STX Packfile Loader ---- }

function FindStx(id: Word): Integer;
var
  i: Integer;
begin
  for i := 0 to Integer(gStxCount) - 1 do
    if gStxDir[i].Id = id then begin FindStx := i; Exit; end;
  FindStx := -1;
end;

function OpenStx(const path: string): Boolean;
var
  hdr: array[0..7] of Byte;
  got, rd: Word;
  cnt, i: Integer;
  off: LongInt;
  rec: array[0..15] of Byte;
begin
  OpenStx := False;
  gStxOpen := False;
  gStxCount := 0;
  Assign(gStxFile, path);
  {$I-} Reset(gStxFile, 1); {$I+}
  if IOResult <> 0 then Exit;
  {$I-} BlockRead(gStxFile, hdr, 8, got); {$I+}
  if (IOResult <> 0) or (got <> 8) or
     (hdr[0] <> Ord('K')) or (hdr[1] <> Ord('S')) or
     (hdr[2] <> Ord('T')) or (hdr[3] <> Ord('X')) then
  begin
    {$I-} Close(gStxFile); {$I+} if IOResult <> 0 then ;
    Exit;
  end;
  cnt := (Integer(hdr[6]) shl 8) or Integer(hdr[7]);
  if cnt > MAX_STX_ENTRIES then cnt := MAX_STX_ENTRIES;
  for i := 0 to cnt - 1 do
  begin
    {$I-} BlockRead(gStxFile, rec, 16, got); {$I+}
    if (IOResult <> 0) or (got <> 16) then Break;
    gStxDir[i].Id     := (Word(rec[0]) shl 8) or Word(rec[1]);
    gStxDir[i].W      := (Word(rec[2]) shl 8) or Word(rec[3]);
    gStxDir[i].H      := (Word(rec[4]) shl 8) or Word(rec[5]);
    gStxDir[i].Flags  := rec[6];
    gStxDir[i].SplitY := rec[7];
    gStxDir[i].Off    := (LongInt(rec[8]) shl 24) or (LongInt(rec[9]) shl 16) or
                         (LongInt(rec[10]) shl 8) or LongInt(rec[11]);
    gStxDir[i].Len    := (LongInt(rec[12]) shl 24) or (LongInt(rec[13]) shl 16) or
                         (LongInt(rec[14]) shl 8) or LongInt(rec[15]);
    Inc(gStxCount);
  end;
  gStxOpen := gStxCount > 0;
  { Cache entire KALYRIA.STX (~386 KB) in ST RAM so every scene switch has ZERO disk seeks! }
  gStxCache := nil;
  gStxCacheSize := 0;
  if gStxOpen then
  begin
    {$I-} gStxCacheSize := FileSize(gStxFile); {$I+}
    if (IOResult = 0) and (gStxCacheSize > 64) and (gStxCacheSize < 600000) then
    begin
      GetMem(gStxCache, gStxCacheSize);
      if gStxCache <> nil then
      begin
        {$I-} Seek(gStxFile, 0); {$I+}
        if IOResult = 0 then
        begin
          off := 0;
          while off < gStxCacheSize do
          begin
            if gStxCacheSize - off > 16384 then got := 16384
            else got := Word(gStxCacheSize - off);
            {$I-} BlockRead(gStxFile, (PByte(gStxCache) + off)^, got, rd); {$I+}
            if (IOResult <> 0) or (rd = 0) then
            begin
              FreeMem(gStxCache, gStxCacheSize);
              gStxCache := nil;
              gStxCacheSize := 0;
              Break;
            end;
            Inc(off, LongInt(rd));
            ShowAtariLoadProgress(Integer((off * 85) div gStxCacheSize),
                                  'Caching 32-Color Frescoes into ST RAM (386 KB)...');
          end;
        end;
      end;
    end;
  end;
  OpenStx := gStxOpen;
end;

function AtariGfxInit(const stxPath: string): Boolean;
var
  i: Integer;
begin
  AtariGfxInit := False;
  gGfxReady := False;
  gIsrActive := 0;
  gMapLoaded := False;
  gLayout := LAYOUT_ART;
  gIsrLayout := LAYOUT_ART;
  gUiBaseY := 112;

  gOldRez := xbios_getrez;
  gOrigPhys := PByteBuf(xbios_physbase);
  if gOrigPhys = nil then Exit;

  { Allocate 256-byte aligned second 32,000-byte hardware framebuffer for tear-free double buffering! }
  GetMem(gBackRaw, 32256);
  if gBackRaw = nil then Exit;
  gFrontBuf := gOrigPhys;
  gBackBuf  := PByteBuf((LongWord(gBackRaw) + 255) and (not LongWord(255)));
  gPhys     := gBackBuf;
  gBackDirty := False;
  gDrawFront := False;
  gVblFlip   := 0;

  for i := 0 to 199 do gRowOff[i] := Word(i) * 160;

  GetMem(gIOBuf, 32768);
  GetMem(gMapBuf, 51200);
  gStxOpen := False;
  gStxCache := nil;
  gStxCacheSize := 0;

  for i := 0 to 15 do
  begin
    gPalTop[i] := SUNDIAL_PAL16[i];
    gPalBot[i] := SUNDIAL_PAL16[i];
    gNextPalTop[i] := SUNDIAL_PAL16[i];
    gNextPalBot[i] := SUNDIAL_PAL16[i];
    gMapPal[i] := SUNDIAL_PAL16[i];
  end;

  { Clear both 32,000-byte Atari ST framebuffers cleanly }
  FillChar(gFrontBuf^[0], 32000, 0);
  FillChar(gBackBuf^[0], 32000, 0);
  { Start in LAYOUT_PAGE (640x200 Med-Res) so our classical Loading Screen is visible immediately! }
  gLayout := LAYOUT_PAGE;
  gIsrLayout := LAYOUT_PAGE;
  gUiBaseY := 0;
  xbios_setscreen(Pointer(-1), gOrigPhys, 0);
  xbios_vsync;
  xbios_supexec(@InstallIsrsSup);
  xbios_vsync;

  gGfxReady := True;
  gLoadLastStat := '';
  gLoadLastW := 0;

  { Draw & present classical 640x200 Loading Screen BEFORE reading 386 KB KALYRIA.STX from disk! }
  UiClear(COL_BG);
  UiFillRect(0, 0, UI_W - 1, 8, COL_BG);
  UiHLine(0, UI_W - 1, 9, COL_GOLD);
  UiTextCenter(1, 'KALYRIA: CHRONICLES OF THE LONG DESCENT  (Atari ST/STE)', COL_GOLD);
  UiFrameRect(24, 18, UI_W - 25, 180, COL_GOLD);
  UiFrameRect(28, 21, UI_W - 29, 177, COL_GOLD);
  UiTextCenter(34, 'KALYRIA: CHRONICLES OF THE LONG DESCENT', COL_GOLD);
  UiTextCenter(48, 'Atari ST / STE  --  32-Color Split-Band + 640px Med-Res', COL_AQUA);
  UiHLine(96, UI_W - 97, 62, COL_GOLD);
  UiTextCenter(74, 'UNROLLING THE CHRONICLE...', COL_IVORY);
  UiFrameRect(118, 110, 521, 123, COL_GOLD);
  UiTextCenter(142, 'Please wait while artwork and cartography load from disk.', COL_IVORY);
  UiHLine(0, UI_W - 1, UI_H_PAGE - 12, COL_GOLD);
  UiFillRect(0, UI_H_PAGE - 11, UI_W - 1, UI_H_PAGE - 1, COL_BG);
  UiTextCenter(UI_H_PAGE - 9, 'Atari TOS: Reading KALYRIA.STX...', COL_GOLD);
  AtariPresent;

  ShowAtariLoadProgress(4, 'Opening KALYRIA.STX graphics pack...');
  OpenStx(stxPath);
  ShowAtariLoadProgress(90, 'Preparing Mediterranean Cartography...');
  EnsureMapLoaded;
  ShowAtariLoadProgress(100, 'Chronicle ready.');

  AtariGfxInit := True;
end;

procedure ShowAtariLoadProgress(pct: Integer; const status: string);
var
  w: Integer;
begin
  if not gGfxReady then Exit;
  if pct < 0 then pct := 0;
  if pct > 100 then pct := 100;
  AtariDrawToFront(True);
  if status <> gLoadLastStat then
  begin
    gLoadLastStat := status;
    UiFillRect(36, 86, UI_W - 37, 98, COL_BG);
    UiTextCenter(88, status, COL_AQUA);
  end;
  w := (pct * 398) div 100;
  if w > gLoadLastW then
  begin
    UiFillRect(121 + gLoadLastW, 113, 120 + w, 120, COL_GOLD);
    gLoadLastW := w;
  end;
  AtariDrawToFront(False);
end;

procedure AtariGfxDone;
begin
  if gGfxReady then
  begin
    xbios_supexec(@RemoveIsrsSup);
    xbios_vsync;
    xbios_setscreen(gOrigPhys, gOrigPhys, gOldRez);
    xbios_vsync;
    gGfxReady := False;
  end;
  if gStxOpen then
  begin
    {$I-} Close(gStxFile); {$I+} if IOResult <> 0 then ;
    gStxOpen := False;
  end;
  if gStxCache <> nil then begin FreeMem(gStxCache, gStxCacheSize); gStxCache := nil; end;
  if gBackRaw <> nil then begin FreeMem(gBackRaw, 32256); gBackRaw := nil; end;
  if gIOBuf <> nil then begin FreeMem(gIOBuf, 32768); gIOBuf := nil; end;
  if gMapBuf <> nil then begin FreeMem(gMapBuf, 51200); gMapBuf := nil; end;
end;

procedure AtariSetLayout(lay: Byte);
begin
  if not gGfxReady then Exit;
  if gLayout = lay then Exit;
  gLayout := lay;
  case lay of
    LAYOUT_MAP:  gUiBaseY := 160;
    LAYOUT_PAGE: gUiBaseY := 0;
  else           gUiBaseY := 112;
  end;
  gBackDirty := True;
end;

procedure AtariDrawToFront(enable: Boolean);
begin
  gDrawFront := enable;
  if enable then gPhys := gFrontBuf else gPhys := gBackBuf;
end;

procedure AtariSyncArtBack;
begin
  if not gGfxReady then Exit;
  Move(gFrontBuf^[0], gBackBuf^[0], 112 * 160);
  gBackDirty := True;
end;

procedure AtariSyncAllBack;
begin
  if (not gGfxReady) or gBackDirty then Exit;
  Move(gFrontBuf^[0], gBackBuf^[0], 32000);
  gBackDirty := True;
end;

procedure AtariPresent;
var
  tmp: PByteBuf;
begin
  if (not gGfxReady) or (not gBackDirty) then Exit;
  gNextPhysHi  := Byte((LongWord(gBackBuf) shr 16) and $FF);
  gNextPhysMid := Byte((LongWord(gBackBuf) shr 8) and $FF);
  gNextLayout  := gLayout;
  gVblFlip     := 1;
  xbios_vsync;
  tmp := gFrontBuf;
  gFrontBuf := gBackBuf;
  gBackBuf := tmp;
  gBackDirty := False;
  if gDrawFront then gPhys := gFrontBuf else gPhys := gBackBuf;
end;

function AtariUiHeight: Integer;
begin
  case gLayout of
    LAYOUT_MAP:  AtariUiHeight := UI_H_MAP;
    LAYOUT_PAGE: AtariUiHeight := UI_H_PAGE;
  else           AtariUiHeight := UI_H_ART;
  end;
end;

procedure AtariDelayVbls(n: Integer);
var
  i: Integer;
begin
  AtariPresent;
  for i := 1 to n do xbios_vsync;
end;

procedure DecodePackBits(src: PByteBuf; var sPos: LongInt; sLen: LongInt;
                         dst: PByteBuf; outBytes: LongInt);
var
  dPos: LongInt;
  cmd, v: Byte;
  cnt: Integer;
begin
  dPos := 0;
  while (dPos < outBytes) and (sPos < sLen) do
  begin
    cmd := src^[sPos]; Inc(sPos);
    if (cmd and $80) <> 0 then
    begin
      cnt := Integer(cmd and $7F) + 2;
      if sPos >= sLen then Break;
      v := src^[sPos]; Inc(sPos);
      if dPos + cnt > outBytes then cnt := Integer(outBytes - dPos);
      FillChar(dst^[dPos], cnt, v);
      Inc(dPos, cnt);
    end
    else
    begin
      cnt := Integer(cmd) + 1;
      if sPos + cnt > sLen then cnt := Integer(sLen - sPos);
      if dPos + cnt > outBytes then cnt := Integer(outBytes - dPos);
      Move(src^[sPos], dst^[dPos], cnt);
      Inc(sPos, cnt);
      Inc(dPos, cnt);
    end;
  end;
end;

procedure AtariDrawArt(id: Word);
var
  idx, i: Integer;
  got: Word;
  sPos, sLen, rawBytes: LongInt;
  srcBuf: PByteBuf;
begin
  if (not gStxOpen) or (not gGfxReady) then Exit;
  idx := FindStx(id);
  if idx < 0 then Exit;
  if gStxDir[idx].Len > 32768 then Exit;

  if gStxCache <> nil then
  begin
    srcBuf := PByteBuf(PByte(gStxCache) + gStxDir[idx].Off);
    got := Word(gStxDir[idx].Len);
  end
  else
  begin
    {$I-}
    Seek(gStxFile, gStxDir[idx].Off);
    BlockRead(gStxFile, gIOBuf^[0], Word(gStxDir[idx].Len), got);
    {$I+}
    if (IOResult <> 0) or (got < 64) then Exit;
    srcBuf := gIOBuf;
  end;

  rawBytes := LongInt(gStxDir[idx].H) * 160;
  sPos := 64;
  sLen := LongInt(got);
  { Decode native ST 4-plane interleaved RLE straight into hidden Back Buffer! }
  DecodePackBits(srcBuf, sPos, sLen, gBackBuf, rawBytes);

  for i := 0 to 15 do
  begin
    gNextPalTop[i] := (Word(srcBuf^[i * 2]) shl 8) or Word(srcBuf^[i * 2 + 1]);
    gNextPalBot[i] := (Word(srcBuf^[32 + i * 2]) shl 8) or Word(srcBuf^[32 + i * 2 + 1]);
  end;
  gBackDirty := True;
end;

procedure EnsureMapLoaded;
var
  idx, i: Integer;
  got: Word;
  sPos, sLen: LongInt;
  srcBuf: PByteBuf;
begin
  if gMapLoaded or (not gStxOpen) then Exit;
  idx := FindStx(GFX_MAP);
  if (idx < 0) or (gStxDir[idx].Len > 32768) then Exit;
  if gStxCache <> nil then
  begin
    srcBuf := PByteBuf(PByte(gStxCache) + gStxDir[idx].Off);
    got := Word(gStxDir[idx].Len);
  end
  else
  begin
    {$I-}
    Seek(gStxFile, gStxDir[idx].Off);
    BlockRead(gStxFile, gIOBuf^[0], Word(gStxDir[idx].Len), got);
    {$I+}
    if (IOResult <> 0) or (got < 64) then Exit;
    srcBuf := gIOBuf;
  end;
  for i := 0 to 15 do
    gMapPal[i] := (Word(srcBuf^[i * 2]) shl 8) or Word(srcBuf^[i * 2 + 1]);
  sPos := 64;
  sLen := LongInt(got);
  DecodePackBits(srcBuf, sPos, sLen, gMapBuf, 51200);
  gMapLoaded := True;
end;

procedure AtariDrawDynamicMap(const provOwner: array of Byte; const natCol: array of Byte);
var
  i: Integer;
  lut: array[0..39] of Byte;
  srcP, dstP, lutP: Pointer;
begin
  if not gGfxReady then Exit;
  EnsureMapLoaded;
  if not gMapLoaded then Exit;

  for i := 0 to 30 do lut[i] := natCol[provOwner[i]];
  lut[MAP_SEA]     := 0;
  lut[MAP_SHALLOW] := 1;
  lut[MAP_GRID]    := 2;
  lut[MAP_RIVER]   := 3;
  lut[MAP_BORDER]  := 4;
  lut[MAP_MTN]     := 5;
  lut[MAP_FRAME]   := 6;
  lut[MAP_STIPPLE] := 4;
  lut[39]          := 4;

  srcP := @gMapBuf^[0];
  dstP := @gPhys^[0];
  lutP := @lut[0];
  { Classic Atari ST 68000 roxr/addx chunky-to-4-plane converter (3200 groups of 16px) }
  asm
    movem.l d0-d7/a0-a3, -(sp)
    move.l  srcP, a0
    move.l  dstP, a1
    move.l  lutP, a2
    move.w  #3199, d6
  @grp_loop:
    moveq   #15, d7
    moveq   #0, d1
    moveq   #0, d2
    moveq   #0, d3
    moveq   #0, d4
  @px_loop:
    moveq   #0, d0
    move.b  (a0)+, d0
    move.l  a2, a3
    add.w   d0, a3
    move.b  (a3), d0
    roxr.b  #1, d0
    addx.w  d1, d1
    roxr.b  #1, d0
    addx.w  d2, d2
    roxr.b  #1, d0
    addx.w  d3, d3
    roxr.b  #1, d0
    addx.w  d4, d4
    dbra    d7, @px_loop
    move.w  d1, (a1)+
    move.w  d2, (a1)+
    move.w  d3, (a1)+
    move.w  d4, (a1)+
    dbra    d6, @grp_loop
    movem.l (sp)+, d0-d7/a0-a3
  end;
  for i := 0 to 15 do
  begin
    gNextPalTop[i] := gMapPal[i];
    gNextPalBot[i] := gMapPal[i];
  end;
  gBackDirty := True;
end;

{ ---- Low-Res 320px Drawing Helpers (for Map arrows, capitals, Sundial) ---- }

procedure AtariArtPixel(x, y: Integer; col: Byte);
var
  off: Word;
  mask, inv: Byte;
begin
  if (not gGfxReady) or (x < 0) or (x > 319) or (y < 0) or (y > 159) then Exit;
  off := gRowOff[y] + Word(((x shr 4) shl 3) + ((x and 8) shr 3));
  mask := Byte($80 shr (x and 7));
  inv := not mask;
  if (col and 1) <> 0 then gPhys^[off + 0] := gPhys^[off + 0] or mask
  else gPhys^[off + 0] := gPhys^[off + 0] and inv;
  if (col and 2) <> 0 then gPhys^[off + 2] := gPhys^[off + 2] or mask
  else gPhys^[off + 2] := gPhys^[off + 2] and inv;
  if (col and 4) <> 0 then gPhys^[off + 4] := gPhys^[off + 4] or mask
  else gPhys^[off + 4] := gPhys^[off + 4] and inv;
  if (col and 8) <> 0 then gPhys^[off + 6] := gPhys^[off + 6] or mask
  else gPhys^[off + 6] := gPhys^[off + 6] and inv;
  if not gDrawFront then gBackDirty := True;
end;

procedure AtariArtLine(x0, y0, x1, y1: Integer; col: Byte);
var
  dx, dy, sx, sy, err, e2: Integer;
begin
  dx := Abs(x1 - x0); dy := -Abs(y1 - y0);
  if x0 < x1 then sx := 1 else sx := -1;
  if y0 < y1 then sy := 1 else sy := -1;
  err := dx + dy;
  while True do
  begin
    AtariArtPixel(x0, y0, col);
    if (x0 = x1) and (y0 = y1) then Break;
    e2 := err * 2;
    if e2 >= dy then begin Inc(err, dy); Inc(x0, sx); end;
    if e2 <= dx then begin Inc(err, dx); Inc(y0, sy); end;
  end;
end;

procedure AtariArtArrow(x0, y0, x1, y1: Integer; col: Byte);
var
  dx, dy, len, ux, uy, mx, my, bx, by: LongInt;
begin
  AtariArtLine(x0, y0, x1, y1, col);
  dx := LongInt(x1) - LongInt(x0);
  dy := LongInt(y1) - LongInt(y0);
  len := Abs(dx); if Abs(dy) > len then len := Abs(dy);
  if len < 4 then Exit;
  ux := (dx * 6) div len;
  uy := (dy * 6) div len;
  mx := (LongInt(x0) + LongInt(x1)) div 2;
  my := (LongInt(y0) + LongInt(y1)) div 2;
  bx := mx - ux; by := my - uy;
  AtariArtLine(Integer(mx), Integer(my), Integer(bx - (uy div 2)), Integer(by + (ux div 2)), col);
  AtariArtLine(Integer(mx), Integer(my), Integer(bx + (uy div 2)), Integer(by - (ux div 2)), col);
  bx := LongInt(x1) - ux; by := LongInt(y1) - uy;
  AtariArtLine(x1, y1, Integer(bx - (uy div 2)), Integer(by + (ux div 2)), col);
  AtariArtLine(x1, y1, Integer(bx + (uy div 2)), Integer(by - (ux div 2)), col);
end;

procedure AtariArtFillRect(x0, y0, x1, y1: Integer; col: Byte);
var
  x, y, g0, g1, g: Integer;
  v0, v1, v2, v3: Byte;
  dstP: ^Byte;
begin
  if not gGfxReady then Exit;
  if x0 < 0 then x0 := 0; if y0 < 0 then y0 := 0;
  if x1 > 319 then x1 := 319; if y1 > 159 then y1 := 159;
  if (x1 < x0) or (y1 < y0) then Exit;
  if not gDrawFront then gBackDirty := True;
  if (col and 1) <> 0 then v0 := $FF else v0 := $00;
  if (col and 2) <> 0 then v1 := $FF else v1 := $00;
  if (col and 4) <> 0 then v2 := $FF else v2 := $00;
  if (col and 8) <> 0 then v3 := $FF else v3 := $00;
  g0 := (x0 + 15) shr 4;
  g1 := (x1 + 1) shr 4;
  for y := y0 to y1 do
  begin
    if g0 >= g1 then
    begin
      for x := x0 to x1 do AtariArtPixel(x, y, col);
    end
    else
    begin
      for x := x0 to (g0 shl 4) - 1 do AtariArtPixel(x, y, col);
      dstP := @gPhys^[gRowOff[y] + Word(g0 shl 3)];
      for g := g0 to g1 - 1 do
      begin
        dstP^ := v0; Inc(dstP); dstP^ := v0; Inc(dstP);
        dstP^ := v1; Inc(dstP); dstP^ := v1; Inc(dstP);
        dstP^ := v2; Inc(dstP); dstP^ := v2; Inc(dstP);
        dstP^ := v3; Inc(dstP); dstP^ := v3; Inc(dstP);
      end;
      for x := (g1 shl 4) to x1 do AtariArtPixel(x, y, col);
    end;
  end;
end;

procedure AtariArtDot(cx, cy, r: Integer; fillCol, ringCol: Byte);
var
  dx, dy: Integer;
begin
  for dy := -r - 1 to r + 1 do
    for dx := -r - 1 to r + 1 do
    begin
      if dx * dx + dy * dy <= r * r then
        AtariArtPixel(cx + dx, cy + dy, fillCol)
      else if dx * dx + dy * dy <= (r + 1) * (r + 1) then
        AtariArtPixel(cx + dx, cy + dy, ringCol);
    end;
end;

procedure AtariArtText(x, y: Integer; const s: string; col: Byte);
var
  i, row, bit, gi: Integer;
  bits: Byte;
begin
  for i := 1 to Length(s) do
  begin
    gi := Ord(s[i]) - 32;
    if (gi < 0) or (gi > 95) then gi := 0;
    for row := 0 to 7 do
    begin
      bits := ATARI_FONT8[gi, row];
      if bits = 0 then Continue;
      for bit := 0 to 7 do
        if (bits and ($80 shr bit)) <> 0 then
          AtariArtPixel(x + (i - 1) * 8 + bit, y + row, col);
    end;
  end;
end;

procedure AtariDrawSundialArt(season: Byte; yearNum: Integer; const stageText: string);
const
  SNAMES: array[0..3] of string[8] = ('SPRING', 'SUMMER', 'AUTUMN', 'WINTER');
  SX: array[0..3] of Integer = (56, 160, 264, 160);
  SY: array[0..3] of Integer = (42, 22, 42, 66);
var
  sky, i: Integer;
  yrStr: string;
begin
  if not gGfxReady then Exit;
  case season of
    0: sky := 2;
    1: sky := 3;
    2: sky := 8;
  else sky := 1;
  end;
  AtariArtFillRect(0, 0, 319, 28, Byte(sky));
  AtariArtFillRect(0, 29, 319, 56, Byte(sky + 1));
  AtariArtFillRect(0, 57, 319, 78, Byte(sky + 2));
  AtariArtFillRect(0, 79, 319, 111, 8);
  AtariArtFillRect(0, 79, 319, 80, 12);
  AtariArtFillRect(0, 0, 319, 1, 12);
  AtariArtFillRect(0, 110, 319, 111, 12);
  AtariArtDot(SX[season and 3], SY[season and 3], 7, 13, 12);
  AtariArtFillRect(128, 66, 192, 78, 10);
  AtariArtFillRect(136, 58, 184, 65, 12);
  AtariArtLine(160, 58, 160, 44, 0);
  AtariArtLine(160, 58, 160 + (Integer(season) - 1) * 18, 64, 0);
  for i := 0 to 3 do
    if i = season then AtariArtText(18 + i * 76, 86, SNAMES[i], 6)
    else AtariArtText(18 + i * 76, 86, SNAMES[i], 11);
  yrStr := 'YEAR ' + FmtInt(yearNum) + ' BC';
  AtariArtText(160 - (Length(yrStr) * 4), 10, yrStr, 6);
  if Length(stageText) > 0 then
    AtariArtText(160 - (Length(stageText) * 4), 98, stageText, 12);
  for i := 0 to 15 do
  begin
    gNextPalTop[i] := SUNDIAL_PAL16[i];
    gNextPalBot[i] := SUNDIAL_PAL16[i];
  end;
  gBackDirty := True;
end;

{ ---- 640px Med-Res 2-Bitplane UI Drawing Primitives (80 crisp columns!) ---- }

procedure UiPixel(x, y: Integer; col: Byte);
var
  sy: Integer;
  off: Word;
  mask, inv: Byte;
begin
  sy := gUiBaseY + y;
  if (x < 0) or (x >= UI_W) or (sy < 0) or (sy >= 200) then Exit;
  off := gRowOff[sy] + Word(((x shr 4) shl 2) + ((x and 8) shr 3));
  mask := Byte($80 shr (x and 7));
  inv := not mask;
  if (col and 1) <> 0 then gPhys^[off] := gPhys^[off] or mask
  else gPhys^[off] := gPhys^[off] and inv;
  if (col and 2) <> 0 then gPhys^[off + 2] := gPhys^[off + 2] or mask
  else gPhys^[off + 2] := gPhys^[off + 2] and inv;
end;

procedure UiClear(bg: Byte);
begin
  UiFillRect(0, 0, UI_W - 1, AtariUiHeight - 1, bg);
end;

procedure UiFillRect(x0, y0, x1, y1: Integer; col: Byte);
var
  y, sy, c0, c1, b, x: Integer;
  off: Word;
  v0, v1: Byte;
begin
  if not gGfxReady then Exit;
  if x0 < 0 then x0 := 0; if y0 < 0 then y0 := 0;
  if x1 >= UI_W then x1 := UI_W - 1;
  if y1 >= AtariUiHeight then y1 := AtariUiHeight - 1;
  if (x1 < x0) or (y1 < y0) then Exit;
  if not gDrawFront then gBackDirty := True;

  if (col = 0) and (x0 = 0) and (x1 = UI_W - 1) then
  begin
    sy := gUiBaseY + y0;
    if sy < 0 then sy := 0;
    if sy < 200 then
      FillChar(gPhys^[gRowOff[sy]], Word(y1 - y0 + 1) * 160, 0);
    Exit;
  end;

  if (col and 1) <> 0 then v0 := $FF else v0 := $00;
  if (col and 2) <> 0 then v1 := $FF else v1 := $00;

  { Fast byte-aligned interior fill (8 pixels at a time!) }
  c0 := (x0 + 7) shr 3;
  c1 := (x1 + 1) shr 3;
  for y := y0 to y1 do
  begin
    sy := gUiBaseY + y;
    if (sy < 0) or (sy >= 200) then Continue;
    if c0 >= c1 then
    begin
      for x := x0 to x1 do UiPixel(x, y, col);
    end
    else
    begin
      for x := x0 to (c0 shl 3) - 1 do UiPixel(x, y, col);
      off := gRowOff[sy];
      for b := c0 to c1 - 1 do
      begin
        gPhys^[off + Word(((b shr 1) shl 2) + (b and 1))] := v0;
        gPhys^[off + Word(((b shr 1) shl 2) + (b and 1) + 2)] := v1;
      end;
      for x := (c1 shl 3) to x1 do UiPixel(x, y, col);
    end;
  end;
end;

procedure UiHLine(x0, x1, y: Integer; col: Byte);
begin
  UiFillRect(x0, y, x1, y, col);
end;

procedure UiFrameRect(x0, y0, x1, y1: Integer; col: Byte);
var
  y: Integer;
begin
  UiFillRect(x0, y0, x1, y0, col);
  UiFillRect(x0, y1, x1, y1, col);
  for y := y0 to y1 do
  begin
    UiPixel(x0, y, col);
    UiPixel(x1, y, col);
  end;
end;

{ Ultra-fast 8x8 Med-Res text renderer (zero multiplies, pointer-stepped!) }
procedure DrawCharMed(x, y: Integer; ch: Char; fg, bg: Byte; opaque: Boolean);
var
  gi, row, sy, b, bit: Integer;
  bits, inv, p0, p1: Byte;
  off: Word;
begin
  gi := Ord(ch) - 32;
  if (gi < 0) or (gi > 95) then gi := 0;
  if (x and 7) = 0 then
  begin
    b := x shr 3;
    if (b < 0) or (b >= 80) then Exit;
    sy := gUiBaseY + y;
    if (sy < 0) or (sy + 7 >= 200) then Exit;
    off := gRowOff[sy] + Word(((b shr 1) shl 2) + (b and 1));
    for row := 0 to 7 do
    begin
      bits := ATARI_FONT8[gi, row];
      if opaque then
      begin
        inv := not bits;
        p0 := 0; p1 := 0;
        if (fg and 1) <> 0 then p0 := p0 or bits;
        if (bg and 1) <> 0 then p0 := p0 or inv;
        if (fg and 2) <> 0 then p1 := p1 or bits;
        if (bg and 2) <> 0 then p1 := p1 or inv;
        gPhys^[off] := p0;
        gPhys^[off + 2] := p1;
      end
      else if bits <> 0 then
      begin
        inv := not bits;
        if (fg and 1) <> 0 then gPhys^[off] := gPhys^[off] or bits
        else gPhys^[off] := gPhys^[off] and inv;
        if (fg and 2) <> 0 then gPhys^[off + 2] := gPhys^[off + 2] or bits
        else gPhys^[off + 2] := gPhys^[off + 2] and inv;
      end;
      Inc(off, 160);
    end;
  end
  else
  begin
    for row := 0 to 7 do
    begin
      bits := ATARI_FONT8[gi, row];
      for bit := 0 to 7 do
        if (bits and ($80 shr bit)) <> 0 then UiPixel(x + bit, y + row, fg)
        else if opaque then UiPixel(x + bit, y + row, bg);
    end;
  end;
end;

procedure UiText(x, y: Integer; const s: string; fg: Byte);
var
  i: Integer;
begin
  if not gGfxReady then Exit;
  if not gDrawFront then gBackDirty := True;
  for i := 1 to Length(s) do
    DrawCharMed(x + (i - 1) * 8, y, s[i], fg, 0, False);
end;

procedure UiTextBg(x, y: Integer; const s: string; fg, bg: Byte);
var
  i: Integer;
begin
  if not gGfxReady then Exit;
  if not gDrawFront then gBackDirty := True;
  for i := 1 to Length(s) do
    DrawCharMed(x + (i - 1) * 8, y, s[i], fg, bg, True);
end;

procedure UiTextCenter(y: Integer; const s: string; fg: Byte);
var
  x: Integer;
begin
  x := ((UI_W - Length(s) * 8) div 2) and (not 7);
  if x < 8 then x := 8;
  UiText(x, y, s, fg);
end;

procedure UiWrapText(x, y, maxCols, maxRows: Integer; const s: string; fg: Byte; var usedRows: Integer);
var
  pos, len, cut, i, row: Integer;
  seg: string;
begin
  usedRows := 0;
  len := Length(s);
  pos := 1;
  row := 0;
  while (pos <= len) and (row < maxRows) do
  begin
    while (pos <= len) and (s[pos] = ' ') do Inc(pos);
    if pos > len then Break;
    if len - pos + 1 <= maxCols then
    begin
      seg := Copy(s, pos, len - pos + 1);
      pos := len + 1;
    end
    else
    begin
      cut := pos + maxCols;
      i := cut;
      while (i > pos) and (s[i] <> ' ') do Dec(i);
      if i = pos then cut := pos + maxCols else cut := i;
      seg := Copy(s, pos, cut - pos);
      pos := cut;
    end;
    UiText(x, y + row * 9, seg, fg);
    Inc(row);
  end;
  usedRows := row;
end;

{ ---- Scripted Input + Atari TOS Keyboard Input ---- }

procedure AtariScriptLoad(const path: string);
var
  f: Text;
  ln: string;
  i: Integer;
  ch: Char;
begin
  gScriptActive := False;
  gScriptLen := 0;
  gScriptPos := 0;
  Assign(f, path);
  {$I-} Reset(f); {$I+}
  if IOResult <> 0 then Exit;
  while (not Eof(f)) and (gScriptLen < 4090) do
  begin
    ReadLn(f, ln);
    if (Length(ln) > 0) and (ln[1] = '#') then Continue;
    i := 1;
    while (i <= Length(ln)) and (gScriptLen < 4090) do
    begin
      if (ln[i] = '\') and (i < Length(ln)) then
      begin
        Inc(i);
        case ln[i] of
          'n', 'r': ch := KEY_ENTER;
          'e': ch := KEY_ESC;
          'u': ch := KEY_UP;
          'd': ch := KEY_DOWN;
          'l': ch := KEY_LEFT;
          'g': ch := KEY_RIGHT;
          'b': ch := KEY_BKSP;
          'w': ch := #6;
        else ch := ln[i];
        end;
      end
      else ch := ln[i];
      gScriptBuf[gScriptLen] := ch;
      Inc(gScriptLen);
      Inc(i);
    end;
  end;
  Close(f);
  gScriptActive := gScriptLen > 0;
end;

function AtariKeyPending: Boolean;
begin
  if gScriptActive and (gScriptPos < gScriptLen) then
    AtariKeyPending := True
  else
    AtariKeyPending := bios_bconstat(2) <> 0;
end;

function AtariPollEvent(var ch: Char): Boolean;
var
  raw: LongInt;
  scan, asc: Byte;
  tag: string;
  mf: Text;
begin
  AtariPresent;
  AtariPollEvent := False;
  ch := #0;
  if gScriptActive and (gScriptPos < gScriptLen) then
  begin
    ch := gScriptBuf[gScriptPos];
    Inc(gScriptPos);
    if ch = #6 then
    begin
      AtariDelayVbls(30);
      AtariPollEvent := AtariPollEvent(ch);
      Exit;
    end;
    if ch = '@' then
    begin
      tag := '';
      while (gScriptPos < gScriptLen) and (gScriptBuf[gScriptPos] <> ';') do
      begin
        tag := tag + gScriptBuf[gScriptPos];
        Inc(gScriptPos);
      end;
      if (gScriptPos < gScriptLen) and (gScriptBuf[gScriptPos] = ';') then Inc(gScriptPos);
      if Length(tag) > 0 then
      begin
        Assign(mf, tag + '.MRK');
        {$I-} Rewrite(mf); WriteLn(mf, 'READY'); Close(mf); {$I+}
        if IOResult <> 0 then ;
        { Wait cleanly until host removes .MRK after capturing screenshot (or 3000 VBL cap) }
        raw := 0;
        while raw < 3000 do
        begin
          AtariDelayVbls(5);
          Inc(raw, 5);
          Assign(mf, tag + '.MRK');
          {$I-} Reset(mf); {$I+}
          if IOResult <> 0 then Break;
          {$I-} Close(mf); {$I+}
          if IOResult <> 0 then ;
        end;
      end;
      AtariPollEvent := AtariPollEvent(ch);
      Exit;
    end;
    AtariDelayVbls(2);
    AtariPollEvent := True;
    Exit;
  end;
  if bios_bconstat(2) = 0 then Exit;
  raw := bios_bconin(2);
  scan := Byte((raw shr 16) and $FF);
  asc  := Byte(raw and $FF);
  case scan of
    $48: begin ch := KEY_UP;    AtariPollEvent := True; Exit; end;
    $50: begin ch := KEY_DOWN;  AtariPollEvent := True; Exit; end;
    $4B: begin ch := KEY_LEFT;  AtariPollEvent := True; Exit; end;
    $4D: begin ch := KEY_RIGHT; AtariPollEvent := True; Exit; end;
  end;
  if asc <> 0 then
  begin
    ch := Chr(asc);
    AtariPollEvent := True;
  end;
end;

function AtariWaitEvent: Char;
var
  ch: Char;
begin
  AtariPresent;
  while not AtariPollEvent(ch) do
    xbios_vsync;
  AtariWaitEvent := ch;
end;

end.
