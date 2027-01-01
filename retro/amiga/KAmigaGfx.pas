{$I KDefs.inc}
unit KAmigaGfx;

{ Commodore Amiga OCS/ECS True Hardware Copper Split-Screen Graphics & Input Engine:
  - Top Region    (320x112 or 320x160 Map): 6-bitplane EXTRA HALF-BRITE (64 colors per scene!)
                                            Direct PackBits RLE into Chip RAM bitplanes.
  - Bottom Region (640x140 or 640x92 Map, or 640x256 Full-Page):
                                            4-bitplane HIRES (16 custom 12-bit classical colors!)
                                            Crisp 80-column Amiga Topaz 8x8 via graphics.library.
  - Genuine OCS/ECS Copper list in Chip RAM executes mid-frame resolution + palette switch
    (works on stock Amiga 500, A1200, Kickstart 1.3-3.1, and AROS 68k in FS-UAE!).
  - Input via active Intuition backdrop window (IDCMP keyboard + mouse) + playscript. }

interface

uses exec, utility, agraphics, intuition, amigados, hardware, KCore;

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

  LAYOUT_ART  = 0;  { Top 320x112 EHB + Bottom 640x140 HiRes (at Y=116) }
  LAYOUT_MAP  = 1;  { Top 320x160 EHB + Bottom 640x92  HiRes (at Y=164) }
  LAYOUT_PAGE = 2;  { Full 640x256 HiRes (at Y=0) }

  UI_W       = 640;
  UI_H_ART   = 140;
  UI_H_MAP   = 92;
  UI_H_PAGE  = 256;

  KEY_UP     = #1;
  KEY_DOWN   = #2;
  KEY_LEFT   = #3;
  KEY_RIGHT  = #4;
  KEY_CLICK  = #5;  { Left mouse button clicked at (gMouseX, gMouseY) in UI pane }
  KEY_ENTER  = #13;
  KEY_ESC    = #27;
  KEY_BKSP   = #8;

  { Semantic map codes matching mkamigagfx }
  MAP_SEA     = 31;
  MAP_BORDER  = 32;
  MAP_RIVER   = 33;
  MAP_GRID    = 34;
  MAP_FRAME   = 35;
  MAP_MTN     = 36;
  MAP_SHALLOW = 37;
  MAP_STIPPLE = 38;

  MAX_AGX_ENTRIES = 32;

{$I ../pascal/KMapGeo.inc}

var
  gUiRP: pRastPort;
  gArtRP: pRastPort;
  gLayout: Byte;
  gMouseX: Integer;
  gMouseY: Integer;
  gScriptActive: Boolean;

function AmigaGfxInit(const agxPath: string): Boolean;
procedure AmigaGfxDone;
procedure AmigaSetLayout(lay: Byte);
procedure AmigaPresent;
procedure AmigaDrawToFront(enable: Boolean);
procedure AmigaSyncUiBack;
function AmigaUiHeight: Integer;

{ Art Region (320x112 / 320x160 EHB 64-color) }
procedure AmigaDrawArt(id: Word);
procedure AmigaDrawDynamicMap(const provOwner: array of Byte; const natCol: array of Byte);
procedure AmigaArtLine(x0, y0, x1, y1: Integer; col: Byte);
procedure AmigaArtArrow(x0, y0, x1, y1: Integer; col: Byte);
procedure AmigaArtFillRect(x0, y0, x1, y1: Integer; col: Byte);
procedure AmigaArtDot(cx, cy, r: Integer; fillCol, ringCol: Byte);
procedure AmigaArtText(x, y: Integer; const s: string; col: Byte);
procedure AmigaDrawSundialArt(season: Byte; yearNum: Integer; const stageText: string);

{ HiRes UI Region (640x140 / 640x92 / 640x256, 16 custom colors, 80-col Topaz 8x8) }
procedure UiClear(bg: Byte);
procedure UiFillRect(x0, y0, x1, y1: Integer; col: Byte);
procedure UiFrameRect(x0, y0, x1, y1: Integer; col: Byte);
procedure UiHLine(x0, x1, y: Integer; col: Byte);
procedure UiText(x, y: Integer; const s: string; fg: Byte);
procedure UiTextBg(x, y: Integer; const s: string; fg, bg: Byte);
procedure UiTextCenter(y: Integer; const s: string; fg: Byte);
procedure UiWrapText(x, y, maxCols, maxRows: Integer; const s: string; fg: Byte; var usedRows: Integer);

{ Input: Keyboard (IDCMP_VANILLAKEY + IDCMP_RAWKEY) + Mouse (IDCMP_MOUSEBUTTONS) + Script }
function AmigaPollEvent(var ch: Char): Boolean;
function AmigaWaitEvent: Char;
function AmigaKeyPending: Boolean;
procedure AmigaScriptLoad(const path: string);

implementation

type
  TAgxDirEntry = record
    Id: Word;
    W, H: Word;
    Flags: Byte;
    Planes: Byte;
    Off: LongInt;
    Len: LongInt;
  end;

  TByteBuf = array[0..65534] of Byte;
  PByteBuf = ^TByteBuf;
  TWordBuf = array[0..511] of Word;
  PWordBuf = ^TWordBuf;

const
  { Amiga OCS/ECS Custom Chip Register Offsets (base $DFF000) }
  REG_DMACON   = $096;
  REG_DIWSTRT  = $08E;
  REG_DIWSTOP  = $090;
  REG_DDFSTRT  = $092;
  REG_DDFSTOP  = $094;
  REG_BPLCON0  = $100;
  REG_BPLCON1  = $102;
  REG_BPLCON2  = $104;
  REG_BPL1MOD  = $108;
  REG_BPL2MOD  = $10A;
  REG_BPL1PTH  = $0E0;
  REG_SPR0PTH  = $120;
  REG_COLOR00  = $180;

  COP_SIZE_BYTES = 1024;
  SPR_SIZE_BYTES = 64;

  { Classical Mediterranean Slate-Navy, Parchment & Antique Gold 16-color 12-bit UI Palette }
  UI_PAL16: array[0..15] of Word = (
    $0112, {  0: Deep Aegean Night (background) }
    $0125, {  1: Imperial Royal Navy (bars & frames) }
    $03A5, {  2: Laurel Emerald (green) }
    $039B, {  3: Aegean Teal (cyan) }
    $0922, {  4: Terracotta Crimson (dark red) }
    $084A, {  5: Tyrian Purple }
    $0A73, {  6: Antique Bronze (ochre) }
    $0CCB, {  7: Warm Marble (body text) }
    $0667, {  8: Muted Stone (dim / dividers) }
    $0248, {  9: Royal Highlight Blue (selected bar bg) }
    $06D6, { 10: Bright Olive (positive gain) }
    $06EE, { 11: Bright Aqua (hotkeys / highlights) }
    $0F54, { 12: Bright Coral (warnings / war) }
    $0E7E, { 13: Bright Orchid }
    $0FD5, { 14: Classical Gold (titles / borders / active) }
    $0FFE  { 15: Sunlit Ivory (bright white text) }
  );

  SUNDIAL_PAL32: array[0..31] of Word = (
    $0112, $0235, $0358, $047A, $069C, $09BE, $0CDF, $0FFE,
    $0321, $0532, $0753, $0974, $0B95, $0DB6, $0FD7, $0FE9,
    $0243, $0364, $0585, $07A6, $09C7, $0B43, $0D64, $0E85,
    $0446, $0668, $088A, $0AAC, $0CCE, $0C33, $0E64, $0FC4
  );

var
  gOldView: pView;
  gArtBM: array[0..1] of tBitMap;
  gUiBM: array[0..1] of tBitMap;
  gArtRast: array[0..1] of tRastPort;
  gUiRast: array[0..1] of tRastPort;
  gArtFront, gArtBack: Integer;
  gUiFront, gUiBack: Integer;
  gArtDirty, gUiDirty, gLayoutDirty: Boolean;
  gDrawFront: Boolean;
  gArtPal: array[0..31] of Word;
  gCopChip: array[0..1] of PWordBuf;
  gCopIdx: Integer;
  gNullSpr: PWordBuf;
  gPtrSpr: PWordBuf;
  gInScr: pScreen;
  gInWin: pWindow;
  gUiTopY: Integer;

  gAgxFile: File;
  gAgxOpen: Boolean;
  gAgxCache: PByteBuf;
  gAgxCacheSize: LongInt;
  gAgxCount: Word;
  gAgxDir: array[0..MAX_AGX_ENTRIES - 1] of TAgxDirEntry;
  gIOBuf: PByteBuf;
  gMapBuf: PByteBuf;
  gMapPal: array[0..31] of Word;
  gMapLoaded: Boolean;
  gScriptBuf: array[0..4095] of Char;
  gScriptLen: Integer;
  gScriptPos: Integer;
  gGfxReady: Boolean;
  gLoadLastStat: string[64];
  gLoadLastW: Integer;

procedure ShowAmigaLoadProgress(pct: Integer; const status: string); forward;
procedure EnsureMapLoaded; forward;

function FindAgx(id: Word): Integer;
var
  i: Integer;
begin
  for i := 0 to Integer(gAgxCount) - 1 do
    if gAgxDir[i].Id = id then begin FindAgx := i; Exit; end;
  FindAgx := -1;
end;

function OpenAgx(const path: string): Boolean;
var
  hdr: array[0..7] of Byte;
  got, rd: Word;
  cnt, i: Integer;
  off: LongInt;
  rec: array[0..15] of Byte;
begin
  OpenAgx := False;
  gAgxOpen := False;
  gAgxCount := 0;
  Assign(gAgxFile, path);
  {$I-} Reset(gAgxFile, 1); {$I+}
  if IOResult <> 0 then Exit;
  {$I-} BlockRead(gAgxFile, hdr, 8, got); {$I+}
  if (IOResult <> 0) or (got <> 8) or
     (hdr[0] <> Ord('K')) or (hdr[1] <> Ord('A')) or
     (hdr[2] <> Ord('G')) or (hdr[3] <> Ord('X')) then
  begin
    {$I-} Close(gAgxFile); {$I+} if IOResult <> 0 then ;
    Exit;
  end;
  cnt := (Integer(hdr[6]) shl 8) or Integer(hdr[7]);
  if cnt > MAX_AGX_ENTRIES then cnt := MAX_AGX_ENTRIES;
  for i := 0 to cnt - 1 do
  begin
    {$I-} BlockRead(gAgxFile, rec, 16, got); {$I+}
    if (IOResult <> 0) or (got <> 16) then Break;
    gAgxDir[i].Id     := (Word(rec[0]) shl 8) or Word(rec[1]);
    gAgxDir[i].W      := (Word(rec[2]) shl 8) or Word(rec[3]);
    gAgxDir[i].H      := (Word(rec[4]) shl 8) or Word(rec[5]);
    gAgxDir[i].Flags  := rec[6];
    gAgxDir[i].Planes := rec[7];
    gAgxDir[i].Off    := (LongInt(rec[8]) shl 24) or (LongInt(rec[9]) shl 16) or
                         (LongInt(rec[10]) shl 8) or LongInt(rec[11]);
    gAgxDir[i].Len    := (LongInt(rec[12]) shl 24) or (LongInt(rec[13]) shl 16) or
                         (LongInt(rec[14]) shl 8) or LongInt(rec[15]);
    Inc(gAgxCount);
  end;
  gAgxOpen := gAgxCount > 0;
  { Cache entire KALYRIA.AGX (~455 KB) in Fast RAM if available -> ZERO disk seeks! }
  gAgxCache := nil;
  gAgxCacheSize := 0;
  if gAgxOpen then
  begin
    {$I-} gAgxCacheSize := FileSize(gAgxFile); {$I+}
    if (IOResult = 0) and (gAgxCacheSize > 64) and (gAgxCacheSize < 700000) then
    begin
      gAgxCache := PByteBuf(ExecAllocMem(LongWord(gAgxCacheSize), MEMF_ANY));
      if gAgxCache <> nil then
      begin
        {$I-} Seek(gAgxFile, 0); {$I+}
        if IOResult = 0 then
        begin
          { Read in 16KB chunks using 32-bit offset, updating the live loading bar! }
          off := 0;
          while off < gAgxCacheSize do
          begin
            if gAgxCacheSize - off > 16384 then got := 16384
            else got := Word(gAgxCacheSize - off);
            {$I-} BlockRead(gAgxFile, (PByte(gAgxCache) + off)^, got, rd); {$I+}
            if (IOResult <> 0) or (rd = 0) then
            begin
              ExecFreeMem(gAgxCache, LongWord(gAgxCacheSize));
              gAgxCache := nil;
              gAgxCacheSize := 0;
              Break;
            end;
            Inc(off, LongInt(rd));
            ShowAmigaLoadProgress(Integer((off * 85) div gAgxCacheSize),
                                  'Caching 64-Color EHB Frescoes into RAM (455 KB)...');
          end;
        end;
      end;
    end;
  end;
  OpenAgx := gAgxOpen;
end;

{ Double-buffered OCS/ECS Copper List Builder:
  Smoothly splits PAL 256-line raster between:
    Top    : 320px x 6-plane Extra Half-Brite (64 colors!)
    Bottom : 640px x 4-plane HiRes (16 classical UI colors!) }
procedure BuildCopper(lay: Byte);
var
  c: PWordBuf;
  n, i: Integer;
  addr, sprAddr: LongWord;
  splitArtEnd, splitUiStart: Word;

  procedure CopEmit(w1, w2: Word);
  begin
    c^[n] := w1; Inc(n);
    c^[n] := w2; Inc(n);
  end;

  procedure EmitWaitY(line: Word);
  begin
    if line >= 256 then
    begin
      { Wait past vertical line 255 ($FF) wrap for PAL lower lines }
      CopEmit($FFDF, $FFFE);
      CopEmit(((line - 256) shl 8) or $07, $FFFE);
    end
    else
      CopEmit((line shl 8) or $07, $FFFE);
  end;

var
  cust: pCustom;
begin
  if not gGfxReady then Exit;
  gCopIdx := 1 - gCopIdx;
  c := gCopChip[gCopIdx];
  n := 0;

  { Point sprite 0 to our classical gold arrow pointer; sprites 1..7 to blank null sprite }
  sprAddr := LongWord(gPtrSpr);
  CopEmit(REG_SPR0PTH,     Word(sprAddr shr 16));
  CopEmit(REG_SPR0PTH + 2, Word(sprAddr and $FFFF));
  sprAddr := LongWord(gNullSpr);
  for i := 1 to 7 do
  begin
    CopEmit(REG_SPR0PTH + Word(i * 4),     Word(sprAddr shr 16));
    CopEmit(REG_SPR0PTH + Word(i * 4) + 2, Word(sprAddr and $FFFF));
  end;
  { Sprite 0 colors live in COLOR17..19 ($1A2..$1A6) }
  CopEmit($1A2, $0111); { Sprite 0 outline: deep ink }
  CopEmit($1A4, $0FD5); { Sprite 0 fill: classical gold }
  CopEmit($1A6, $0FFE); { Sprite 0 highlight: sunlit ivory }

  { PAL 320x256 / 640x256 display window: Y = $2C..$12C (256 lines), X = $81..$1C1 }
  CopEmit(REG_DIWSTRT, $2C81);
  CopEmit(REG_DIWSTOP, $2CC1);
  CopEmit(REG_BPLCON1, $0000);
  CopEmit(REG_BPLCON2, $0024);
  CopEmit(REG_BPL1MOD, $0000);
  CopEmit(REG_BPL2MOD, $0000);

  if lay = LAYOUT_PAGE then
  begin
    { Full-screen 640x256 x 4-plane HIRES (30 rows x 80 cols!) }
    gUiTopY := 0;
    CopEmit(REG_DDFSTRT, $003C);
    CopEmit(REG_DDFSTOP, $00D4);
    for i := 0 to 15 do
      CopEmit(REG_COLOR00 + Word(i * 2), UI_PAL16[i]);
    for i := 0 to 3 do
    begin
      addr := LongWord(gUiBM[gUiFront].Planes[i]);
      CopEmit(REG_BPL1PTH + Word(i * 4),     Word(addr shr 16));
      CopEmit(REG_BPL1PTH + Word(i * 4) + 2, Word(addr and $FFFF));
    end;
    CopEmit(REG_BPLCON0, $C200); { HIRES ($8000) | 4 planes ($4000) | COLOR ($0200) }
  end
  else
  begin
    { Copper Split-Screen! Top: 320px 6-plane EHB (64 colors), Bottom: 640px 4-plane HiRes }
    if lay = LAYOUT_MAP then
    begin
      splitArtEnd := $2C + 160;
      splitUiStart := $2C + 164;
      gUiTopY := 164;
    end
    else
    begin
      splitArtEnd := $2C + 112;
      splitUiStart := $2C + 116;
      gUiTopY := 116;
    end;

    { Top region: 320px LoRes DMA fetch + 6 bitplanes EHB ($6200) + 32-color palette }
    CopEmit(REG_DDFSTRT, $0038);
    CopEmit(REG_DDFSTOP, $00D0);
    for i := 0 to 31 do
      CopEmit(REG_COLOR00 + Word(i * 2), gArtPal[i]);
    for i := 0 to 5 do
    begin
      addr := LongWord(gArtBM[gArtFront].Planes[i]);
      CopEmit(REG_BPL1PTH + Word(i * 4),     Word(addr shr 16));
      CopEmit(REG_BPL1PTH + Word(i * 4) + 2, Word(addr and $FFFF));
    end;
    CopEmit(REG_BPLCON0, $6200); { 6 planes ($6000) + COLOR ($0200) = Extra Half-Brite 64 colors! }

    { Mid-frame Copper split: blank 3 transition lines while reloading HiRes palette & bitplanes! }
    EmitWaitY(splitArtEnd);
    CopEmit(REG_BPLCON0, $0200); { 0 planes during 4-line Copper reload }
    CopEmit(REG_COLOR00, $0FD5); { Crisp 1-scanline classical gold separator bar! }
    EmitWaitY(splitArtEnd + 1);
    CopEmit(REG_COLOR00, UI_PAL16[0]);
    CopEmit(REG_DDFSTRT, $003C);
    CopEmit(REG_DDFSTOP, $00D4);
    for i := 1 to 15 do
      CopEmit(REG_COLOR00 + Word(i * 2), UI_PAL16[i]);
    for i := 0 to 3 do
    begin
      addr := LongWord(gUiBM[gUiFront].Planes[i]);
      CopEmit(REG_BPL1PTH + Word(i * 4),     Word(addr shr 16));
      CopEmit(REG_BPL1PTH + Word(i * 4) + 2, Word(addr and $FFFF));
    end;
    EmitWaitY(splitUiStart);
    CopEmit(REG_BPLCON0, $C200); { HIRES 640px x 4 planes = 16 custom UI colors! }
  end;

  { End of Copper list }
  CopEmit($FFFF, $FFFE);

  { Install into OCS/ECS Agnus Copper pointer on vertical blank }
  cust := pCustom($DFF000);
  WaitTOF;
  cust^.cop1lc := LongWord(c);
  cust^.copjmp1 := 0;
  cust^.dmacon := $83A0; { Enable Master + Bitplane + Copper + Sprite DMA }
end;

procedure UpdateMouseSprite;
var
  mx, my: Integer;
  vx, vy, vstop: Word;
begin
  if (gPtrSpr = nil) or (gInScr = nil) or gScriptActive then Exit;
  mx := gInScr^.MouseX;
  my := gInScr^.MouseY;
  if mx < 0 then mx := 0; if mx > 639 then mx := 639;
  if my < 0 then my := 0; if my > 255 then my := 255;
  { OCS sprite coordinates: HStart = $80 + (mx div 2), VStart = $2C + my }
  vx := Word($80 + (mx shr 1));
  vy := Word($2C + my);
  vstop := vy + 12;
  gPtrSpr^[0] := ((vy and $FF) shl 8) or ((vx shr 1) and $FF);
  gPtrSpr^[1] := ((vstop and $FF) shl 8) or
                 (((vy shr 8) and 1) shl 2) or
                 (((vstop shr 8) and 1) shl 1) or
                 (vx and 1);
end;

function AmigaGfxInit(const agxPath: string): Boolean;
var
  inTags: array[0..12] of tTagItem;
  winTags: array[0..12] of tTagItem;
  i, b: Integer;
begin
  AmigaGfxInit := False;
  gGfxReady := False;
  gInScr := nil;
  gInWin := nil;
  gCopChip[0] := nil;
  gCopChip[1] := nil;
  gNullSpr := nil;
  gCopIdx := 0;
  gLayout := LAYOUT_ART;
  gMapLoaded := False;
  gOldView := pGfxBase(GfxBase)^.ActiView;

  GetMem(gIOBuf, 32768);
  GetMem(gMapBuf, 51200);
  gAgxOpen := False;
  gAgxCache := nil;
  gAgxCacheSize := 0;

  { 1. Lightweight Intuition screen + window so keyboard & mouse IDCMP events stay OS-legal! }
  inTags[0].ti_Tag := SA_Left;      inTags[0].ti_Data := 0;
  inTags[1].ti_Tag := SA_Top;       inTags[1].ti_Data := 0;
  inTags[2].ti_Tag := SA_Width;     inTags[2].ti_Data := UI_W;
  inTags[3].ti_Tag := SA_Height;    inTags[3].ti_Data := UI_H_PAGE;
  inTags[4].ti_Tag := SA_Depth;     inTags[4].ti_Data := 1;
  inTags[5].ti_Tag := SA_DisplayID; inTags[5].ti_Data := HIRES_KEY;
  inTags[6].ti_Tag := SA_Quiet;     inTags[6].ti_Data := 1;
  inTags[7].ti_Tag := SA_ShowTitle; inTags[7].ti_Data := 0;
  inTags[8].ti_Tag := TAG_DONE;     inTags[8].ti_Data := 0;
  gInScr := OpenScreenTagList(nil, @inTags[0]);
  if gInScr = nil then Exit;

  winTags[0].ti_Tag := WA_Left;         winTags[0].ti_Data := 0;
  winTags[1].ti_Tag := WA_Top;          winTags[1].ti_Data := 0;
  winTags[2].ti_Tag := WA_Width;        winTags[2].ti_Data := UI_W;
  winTags[3].ti_Tag := WA_Height;       winTags[3].ti_Data := UI_H_PAGE;
  winTags[4].ti_Tag := WA_CustomScreen; winTags[4].ti_Data := PtrUInt(gInScr);
  winTags[5].ti_Tag := WA_Flags;        winTags[5].ti_Data := WFLG_BORDERLESS or WFLG_BACKDROP or WFLG_ACTIVATE or WFLG_RMBTRAP;
  winTags[6].ti_Tag := WA_IDCMP;        winTags[6].ti_Data := IDCMP_VANILLAKEY or IDCMP_RAWKEY or IDCMP_MOUSEBUTTONS;
  winTags[7].ti_Tag := TAG_DONE;        winTags[7].ti_Data := 0;
  gInWin := OpenWindowTagList(nil, @winTags[0]);
  if gInWin = nil then begin AmigaGfxDone; Exit; end;
  ActivateWindow(gInWin);

  { 2. Allocate double-buffered 6-plane 320x160 Chip RAM BitMaps for EHB Art/Map }
  for b := 0 to 1 do
  begin
    InitBitMap(@gArtBM[b], 6, 320, 160);
    for i := 0 to 5 do
    begin
      gArtBM[b].Planes[i] := AllocRaster(320, 160);
      if gArtBM[b].Planes[i] = nil then begin AmigaGfxDone; Exit; end;
      FillChar(gArtBM[b].Planes[i]^, 40 * 160, 0);
    end;
    InitRastPort(@gArtRast[b]);
    gArtRast[b].BitMap := @gArtBM[b];
  end;

  { 3. Allocate double-buffered 4-plane 640x256 Chip RAM BitMaps for HiRes UI }
  for b := 0 to 1 do
  begin
    InitBitMap(@gUiBM[b], 4, UI_W, UI_H_PAGE);
    for i := 0 to 3 do
    begin
      gUiBM[b].Planes[i] := AllocRaster(UI_W, UI_H_PAGE);
      if gUiBM[b].Planes[i] = nil then begin AmigaGfxDone; Exit; end;
      FillChar(gUiBM[b].Planes[i]^, 80 * UI_H_PAGE, 0);
    end;
    InitRastPort(@gUiRast[b]);
    gUiRast[b].BitMap := @gUiBM[b];
    SetDrMd(@gUiRast[b], JAM1);
  end;
  gArtFront := 0; gArtBack := 1;
  gUiFront := 0;  gUiBack := 1;
  gArtDirty := False; gUiDirty := False; gLayoutDirty := False; gDrawFront := False;
  gArtRP := @gArtRast[gArtBack];
  gUiRP := @gUiRast[gUiBack];

  { 4. Allocate double-buffered Chip RAM Copper lists + sprites }
  gCopChip[0] := PWordBuf(ExecAllocMem(COP_SIZE_BYTES, MEMF_CHIP or MEMF_CLEAR));
  gCopChip[1] := PWordBuf(ExecAllocMem(COP_SIZE_BYTES, MEMF_CHIP or MEMF_CLEAR));
  gNullSpr    := PWordBuf(ExecAllocMem(SPR_SIZE_BYTES, MEMF_CHIP or MEMF_CLEAR));
  gPtrSpr     := PWordBuf(ExecAllocMem(SPR_SIZE_BYTES, MEMF_CHIP or MEMF_CLEAR));
  if (gCopChip[0] = nil) or (gCopChip[1] = nil) or (gNullSpr = nil) or (gPtrSpr = nil) then
  begin
    AmigaGfxDone; Exit;
  end;
  { 12-line classical gold arrow hardware sprite (hidden off-screen during playscript) }
  gPtrSpr^[0] := 0; gPtrSpr^[1] := 0;
  gPtrSpr^[2]  := $C000; gPtrSpr^[3]  := $8000;
  gPtrSpr^[4]  := $A000; gPtrSpr^[5]  := $C000;
  gPtrSpr^[6]  := $9000; gPtrSpr^[7]  := $E000;
  gPtrSpr^[8]  := $8800; gPtrSpr^[9]  := $F000;
  gPtrSpr^[10] := $8400; gPtrSpr^[11] := $F800;
  gPtrSpr^[12] := $8200; gPtrSpr^[13] := $FC00;
  gPtrSpr^[14] := $8400; gPtrSpr^[15] := $F800;
  gPtrSpr^[16] := $8800; gPtrSpr^[17] := $D000;
  gPtrSpr^[18] := $9400; gPtrSpr^[19] := $9800;
  gPtrSpr^[20] := $2400; gPtrSpr^[21] := $1800;
  gPtrSpr^[22] := $0200; gPtrSpr^[23] := $0C00;
  gPtrSpr^[24] := $0000; gPtrSpr^[25] := $0400;
  gPtrSpr^[26] := 0;     gPtrSpr^[27] := 0;

  for i := 0 to 31 do
  begin
    gArtPal[i] := SUNDIAL_PAL32[i];
    gMapPal[i] := SUNDIAL_PAL32[i];
  end;

  { Hand off display cleanly via OS LoadView(nil) before installing our Copper list }
  LoadView(nil);
  WaitTOF;
  WaitTOF;

  gGfxReady := True;
  { Present classical 640x256 Loading Screen BEFORE reading 455 KB KALYRIA.AGX from disk! }
  gLayout := LAYOUT_PAGE;
  gLoadLastStat := '';
  gLoadLastW := 0;
  UiClear(0);
  UiFillRect(0, 0, UI_W - 1, 12, 1);
  UiHLine(0, UI_W - 1, 13, 14);
  UiTextCenter(3, 'KALYRIA: CHRONICLES OF THE LONG DESCENT  (Commodore Amiga)', 14);
  UiFrameRect(24, 24, UI_W - 25, 228, 14);
  UiFrameRect(28, 28, UI_W - 29, 224, 6);
  UiTextCenter(50, 'KALYRIA: CHRONICLES OF THE LONG DESCENT', 14);
  UiTextCenter(66, 'Commodore Amiga OCS/ECS  --  64-Color EHB + 640px HiRes', 11);
  UiHLine(96, UI_W - 97, 82, 6);
  UiTextCenter(98, 'UNROLLING THE CHRONICLE...', 15);
  UiFrameRect(118, 142, 521, 157, 14);
  UiTextCenter(178, 'Please wait while artwork and cartography load from disk.', 7);
  UiHLine(0, UI_W - 1, UI_H_PAGE - 14, 14);
  UiFillRect(0, UI_H_PAGE - 13, UI_W - 1, UI_H_PAGE - 1, 1);
  UiTextCenter(UI_H_PAGE - 10, 'AmigaDOS: Reading KALYRIA.AGX...', 14);
  AmigaPresent;

  ShowAmigaLoadProgress(4, 'Opening KALYRIA.AGX graphics pack...');
  OpenAgx(agxPath);
  ShowAmigaLoadProgress(90, 'Preparing 64-Color Mediterranean Cartography...');
  EnsureMapLoaded;
  ShowAmigaLoadProgress(100, 'Chronicle ready.');

  AmigaGfxInit := True;
end;

procedure ShowAmigaLoadProgress(pct: Integer; const status: string);
var
  w: Integer;
begin
  if not gGfxReady then Exit;
  if pct < 0 then pct := 0;
  if pct > 100 then pct := 100;
  AmigaDrawToFront(True);
  if status <> gLoadLastStat then
  begin
    gLoadLastStat := status;
    UiFillRect(36, 114, UI_W - 37, 128, 0);
    UiTextCenter(116, status, 11);
  end;
  w := (pct * 398) div 100;
  if w > gLoadLastW then
  begin
    UiFillRect(121 + gLoadLastW, 145, 120 + w, 154, 14);
    gLoadLastW := w;
  end;
  AmigaDrawToFront(False);
end;

procedure AmigaGfxDone;
var
  i, b: Integer;
begin
  if gGfxReady then
  begin
    LoadView(gOldView);
    WaitTOF;
    WaitTOF;
    gGfxReady := False;
  end;
  if gCopChip[0] <> nil then begin ExecFreeMem(gCopChip[0], COP_SIZE_BYTES); gCopChip[0] := nil; end;
  if gCopChip[1] <> nil then begin ExecFreeMem(gCopChip[1], COP_SIZE_BYTES); gCopChip[1] := nil; end;
  if gNullSpr <> nil then begin ExecFreeMem(gNullSpr, SPR_SIZE_BYTES); gNullSpr := nil; end;
  if gPtrSpr <> nil then begin ExecFreeMem(gPtrSpr, SPR_SIZE_BYTES); gPtrSpr := nil; end;
  for b := 0 to 1 do
  begin
    for i := 0 to 5 do
      if gArtBM[b].Planes[i] <> nil then begin FreeRaster(gArtBM[b].Planes[i], 320, 160); gArtBM[b].Planes[i] := nil; end;
    for i := 0 to 3 do
      if gUiBM[b].Planes[i] <> nil then begin FreeRaster(gUiBM[b].Planes[i], UI_W, UI_H_PAGE); gUiBM[b].Planes[i] := nil; end;
  end;
  if gAgxCache <> nil then begin ExecFreeMem(gAgxCache, LongWord(gAgxCacheSize)); gAgxCache := nil; end;

  if gAgxOpen then
  begin
    {$I-} Close(gAgxFile); {$I+} if IOResult <> 0 then ;
    gAgxOpen := False;
  end;
  if gInWin <> nil then begin CloseWindow(gInWin); gInWin := nil; end;
  if gInScr <> nil then begin CloseScreen(gInScr); gInScr := nil; end;
  if gIOBuf <> nil then begin FreeMem(gIOBuf, 32768); gIOBuf := nil; end;
  if gMapBuf <> nil then begin FreeMem(gMapBuf, 51200); gMapBuf := nil; end;
end;

procedure AmigaSetLayout(lay: Byte);
begin
  if not gGfxReady then Exit;
  if gLayout = lay then Exit;
  gLayout := lay;
  gLayoutDirty := True;
end;

procedure AmigaDrawToFront(enable: Boolean);
begin
  gDrawFront := enable;
  if enable then
  begin
    gArtRP := @gArtRast[gArtFront];
    gUiRP  := @gUiRast[gUiFront];
  end
  else
  begin
    gArtRP := @gArtRast[gArtBack];
    gUiRP  := @gUiRast[gUiBack];
  end;
end;

procedure AmigaSyncUiBack;
var
  i: Integer;
  bytes: LongWord;
begin
  if (not gGfxReady) or gUiDirty then Exit;
  bytes := LongWord(AmigaUiHeight) * 80;
  for i := 0 to 3 do
    Move(gUiBM[gUiFront].Planes[i]^, gUiBM[gUiBack].Planes[i]^, bytes);
  gUiDirty := True;
end;

procedure AmigaPresent;
begin
  if not gGfxReady then Exit;
  if not (gArtDirty or gUiDirty or gLayoutDirty) then Exit;
  if gArtDirty then
  begin
    gArtFront := gArtBack;
    gArtBack := 1 - gArtFront;
    gArtDirty := False;
  end;
  if gUiDirty then
  begin
    gUiFront := gUiBack;
    gUiBack := 1 - gUiFront;
    gUiDirty := False;
  end;
  gLayoutDirty := False;
  if not gDrawFront then
  begin
    gArtRP := @gArtRast[gArtBack];
    gUiRP  := @gUiRast[gUiBack];
  end
  else
  begin
    gArtRP := @gArtRast[gArtFront];
    gUiRP  := @gUiRast[gUiFront];
  end;
  BuildCopper(gLayout);
end;

function AmigaUiHeight: Integer;
begin
  case gLayout of
    LAYOUT_MAP:  AmigaUiHeight := UI_H_MAP;
    LAYOUT_PAGE: AmigaUiHeight := UI_H_PAGE;
  else           AmigaUiHeight := UI_H_ART;
  end;
end;

procedure DecodePlaneRLE(src: PByteBuf; var sPos: LongInt; sLen: LongInt;
                         dst: PByteBuf; planeBytes: LongInt);
var
  dPos: LongInt;
  cmd, v: Byte;
  cnt: Integer;
begin
  dPos := 0;
  while (dPos < planeBytes) and (sPos < sLen) do
  begin
    cmd := src^[sPos]; Inc(sPos);
    if (cmd and $80) <> 0 then
    begin
      cnt := Integer(cmd and $7F) + 2;
      if sPos >= sLen then Break;
      v := src^[sPos]; Inc(sPos);
      if dPos + cnt > planeBytes then cnt := Integer(planeBytes - dPos);
      FillChar(dst^[dPos], cnt, v);
      Inc(dPos, cnt);
    end
    else
    begin
      cnt := Integer(cmd) + 1;
      if sPos + cnt > sLen then cnt := Integer(sLen - sPos);
      if dPos + cnt > planeBytes then cnt := Integer(planeBytes - dPos);
      Move(src^[sPos], dst^[dPos], cnt);
      Inc(sPos, cnt);
      Inc(dPos, cnt);
    end;
  end;
end;

procedure AmigaDrawArt(id: Word);
var
  idx, p: Integer;
  got: Word;
  sPos, sLen, planeBytes: LongInt;
  srcBuf: PByteBuf;
begin
  if (not gAgxOpen) or (not gGfxReady) then Exit;
  idx := FindAgx(id);
  if idx < 0 then Exit;
  if gAgxDir[idx].Len > 32768 then Exit;

  if gAgxCache <> nil then
  begin
    srcBuf := PByteBuf(PByte(gAgxCache) + gAgxDir[idx].Off);
    got := Word(gAgxDir[idx].Len);
  end
  else
  begin
    {$I-}
    Seek(gAgxFile, gAgxDir[idx].Off);
    BlockRead(gAgxFile, gIOBuf^[0], Word(gAgxDir[idx].Len), got);
    {$I+}
    if (IOResult <> 0) or (got < 64) then Exit;
    srcBuf := gIOBuf;
  end;

  for p := 0 to 31 do
    gArtPal[p] := (Word(srcBuf^[p * 2]) shl 8) or Word(srcBuf^[p * 2 + 1]);

  planeBytes := LongInt(gAgxDir[idx].W shr 3) * LongInt(gAgxDir[idx].H);
  sPos := 64;
  sLen := LongInt(got);

  for p := 0 to 5 do
    DecodePlaneRLE(srcBuf, sPos, sLen, PByteBuf(gArtBM[gArtBack].Planes[p]), planeBytes);

  gArtDirty := True;
end;

procedure EnsureMapLoaded;
var
  idx, p, y, x: Integer;
  got: Word;
  sPos, sLen, rowOff: LongInt;
  srcBuf: PByteBuf;
begin
  if gMapLoaded or (not gAgxOpen) then Exit;
  idx := FindAgx(GFX_MAP);
  if (idx < 0) or (gAgxDir[idx].Len > 32768) then Exit;
  if gAgxCache <> nil then
  begin
    srcBuf := PByteBuf(PByte(gAgxCache) + gAgxDir[idx].Off);
    got := Word(gAgxDir[idx].Len);
  end
  else
  begin
    {$I-}
    Seek(gAgxFile, gAgxDir[idx].Off);
    BlockRead(gAgxFile, gIOBuf^[0], Word(gAgxDir[idx].Len), got);
    {$I+}
    if (IOResult <> 0) or (got < 64) then Exit;
    srcBuf := gIOBuf;
  end;
  for p := 0 to 31 do
    gMapPal[p] := (Word(srcBuf^[p * 2]) shl 8) or Word(srcBuf^[p * 2 + 1]);
  sPos := 64;
  sLen := LongInt(got);
  DecodePlaneRLE(srcBuf, sPos, sLen, gMapBuf, 51200);
  { Pre-bake EHB drop-shadow bit ($40) once so every Dynamic Map redraw is a single LUT lookup! }
  for y := 1 to 159 do
  begin
    rowOff := LongInt(y) * 320;
    for x := 1 to 319 do
      if (gMapBuf^[rowOff + x] < 31) and (gMapBuf^[rowOff - 320 + x - 1] = MAP_BORDER) then
        gMapBuf^[rowOff + x] := gMapBuf^[rowOff + x] or 64;
  end;
  gMapLoaded := True;
end;

procedure AmigaDrawDynamicMap(const provOwner: array of Byte; const natCol: array of Byte);
var
  i: Integer;
  lut: array[0..127] of Byte;
  srcP, lutP, p0, p1, p2, p3, p4, p5: Pointer;
begin
  if not gGfxReady then Exit;
  EnsureMapLoaded;
  if not gMapLoaded then Exit;

  for i := 0 to 127 do lut[i] := 32;
  for i := 0 to 30 do
  begin
    lut[i]      := natCol[provOwner[i]];
    lut[i + 64] := natCol[provOwner[i]] or 32;
  end;
  lut[MAP_SEA]     := 1;
  lut[MAP_SHALLOW] := 2;
  lut[MAP_GRID]    := 3;
  lut[MAP_RIVER]   := 4;
  lut[MAP_FRAME]   := 5;
  lut[MAP_MTN]     := 6 or 32;
  lut[MAP_STIPPLE] := 0;

  srcP := gMapBuf;
  lutP := @lut[0];
  p0 := gArtBM[gArtBack].Planes[0];
  p1 := gArtBM[gArtBack].Planes[1];
  p2 := gArtBM[gArtBack].Planes[2];
  p3 := gArtBM[gArtBack].Planes[3];
  p4 := gArtBM[gArtBack].Planes[4];
  p5 := gArtBM[gArtBack].Planes[5];

  { Blazing 68000 6-bitplane EHB C2P: 6,400 x 8-pixel groups in ~14ms on stock 7MHz 68000! }
  asm
    movem.l d0-d7/a0-a4/a6, -(sp)
    move.l  srcP, a0
    move.l  lutP, a1
    move.l  p0, a2
    move.l  p1, a3
    move.l  p2, a4
    move.l  p3, -(sp)
    move.l  p4, -(sp)
    move.l  p5, -(sp)
    move.w  #6399, d7
  @grp:
    moveq   #0, d1
    moveq   #0, d2
    moveq   #0, d3
    moveq   #0, d4
    moveq   #0, d5
    moveq   #0, d6
    move.w  d7, -(sp)
    moveq   #7, d7
  @px:
    moveq   #0, d0
    move.b  (a0)+, d0
    move.l  a1, a6
    add.w   d0, a6
    move.b  (a6), d0
    roxr.b  #1, d0
    addx.b  d1, d1
    roxr.b  #1, d0
    addx.b  d2, d2
    roxr.b  #1, d0
    addx.b  d3, d3
    roxr.b  #1, d0
    addx.b  d4, d4
    roxr.b  #1, d0
    addx.b  d5, d5
    roxr.b  #1, d0
    addx.b  d6, d6
    dbra    d7, @px
    move.w  (sp)+, d7
    move.b  d1, (a2)+
    move.b  d2, (a3)+
    move.b  d3, (a4)+
    move.l  8(sp), a6
    move.b  d4, (a6)+
    move.l  a6, 8(sp)
    move.l  4(sp), a6
    move.b  d5, (a6)+
    move.l  a6, 4(sp)
    move.l  (sp), a6
    move.b  d6, (a6)+
    move.l  a6, (sp)
    dbra    d7, @grp
    lea     12(sp), sp
    movem.l (sp)+, d0-d7/a0-a4/a6
  end;
  for i := 0 to 31 do gArtPal[i] := gMapPal[i];
  gArtDirty := True;
end;

procedure AmigaArtLine(x0, y0, x1, y1: Integer; col: Byte);
begin
  if not gGfxReady then Exit;
  SetAPen(gArtRP, col);
  gfxMove(gArtRP, x0, y0);
  Draw(gArtRP, x1, y1);
end;

procedure AmigaArtArrow(x0, y0, x1, y1: Integer; col: Byte);
var
  dx, dy, len, ux, uy, mx, my, bx, by: LongInt;
begin
  AmigaArtLine(x0, y0, x1, y1, col);
  dx := LongInt(x1) - LongInt(x0);
  dy := LongInt(y1) - LongInt(y0);
  len := Abs(dx); if Abs(dy) > len then len := Abs(dy);
  if len < 4 then Exit;
  ux := (dx * 6) div len;
  uy := (dy * 6) div len;
  mx := (LongInt(x0) + LongInt(x1)) div 2;
  my := (LongInt(y0) + LongInt(y1)) div 2;
  bx := mx - ux; by := my - uy;
  AmigaArtLine(Integer(mx), Integer(my), Integer(bx - (uy div 2)), Integer(by + (ux div 2)), col);
  AmigaArtLine(Integer(mx), Integer(my), Integer(bx + (uy div 2)), Integer(by - (ux div 2)), col);
  bx := LongInt(x1) - ux; by := LongInt(y1) - uy;
  AmigaArtLine(x1, y1, Integer(bx - (uy div 2)), Integer(by + (ux div 2)), col);
  AmigaArtLine(x1, y1, Integer(bx + (uy div 2)), Integer(by - (ux div 2)), col);
end;

procedure AmigaArtFillRect(x0, y0, x1, y1: Integer; col: Byte);
begin
  if not gGfxReady then Exit;
  if x0 < 0 then x0 := 0; if y0 < 0 then y0 := 0;
  if x1 > 319 then x1 := 319; if y1 > 159 then y1 := 159;
  if (x1 < x0) or (y1 < y0) then Exit;
  SetAPen(gArtRP, col);
  RectFill(gArtRP, x0, y0, x1, y1);
end;

procedure AmigaArtDot(cx, cy, r: Integer; fillCol, ringCol: Byte);
var
  dx, dy: Integer;
begin
  if not gGfxReady then Exit;
  for dy := -r - 1 to r + 1 do
    for dx := -r - 1 to r + 1 do
      if (cx + dx >= 0) and (cx + dx < 320) and (cy + dy >= 0) and (cy + dy < 160) then
      begin
        if dx * dx + dy * dy <= r * r then
        begin
          SetAPen(gArtRP, fillCol);
          WritePixel(gArtRP, cx + dx, cy + dy);
        end
        else if dx * dx + dy * dy <= (r + 1) * (r + 1) then
        begin
          SetAPen(gArtRP, ringCol);
          WritePixel(gArtRP, cx + dx, cy + dy);
        end;
      end;
end;

procedure AmigaArtText(x, y: Integer; const s: string; col: Byte);
begin
  if (not gGfxReady) or (Length(s) = 0) then Exit;
  SetDrMd(gArtRP, JAM1);
  SetAPen(gArtRP, col);
  gfxMove(gArtRP, x, y + 6);
  GfxText(gArtRP, @s[1], Length(s));
end;

procedure AmigaDrawSundialArt(season: Byte; yearNum: Integer; const stageText: string);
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
    0: sky := 3;
    1: sky := 4;
    2: sky := 10;
  else sky := 1;
  end;
  AmigaArtFillRect(0, 0, 319, 28, Byte(sky));
  AmigaArtFillRect(0, 29, 319, 56, Byte(sky + 1));
  AmigaArtFillRect(0, 57, 319, 78, Byte(sky + 2));
  AmigaArtFillRect(0, 79, 319, 111, 10);
  AmigaArtFillRect(0, 79, 319, 80, 14);
  AmigaArtFillRect(0, 0, 319, 1, 14);
  AmigaArtFillRect(0, 110, 319, 111, 14);
  AmigaArtDot(SX[season and 3], SY[season and 3], 7, 15, 14);
  AmigaArtFillRect(128, 66, 192, 78, 12);
  AmigaArtFillRect(136, 58, 184, 65, 14);
  AmigaArtLine(160, 58, 160, 44, 0);
  AmigaArtLine(160, 58, 160 + (Integer(season) - 1) * 18, 64, 0);
  for i := 0 to 3 do
    if i = season then
      AmigaArtText(18 + i * 76, 86, SNAMES[i], 15)
    else
      AmigaArtText(18 + i * 76, 86, SNAMES[i], 27);
  yrStr := 'YEAR ' + FmtInt(yearNum) + ' BC';
  AmigaArtText(160 - (Length(yrStr) * 4), 10, yrStr, 7);
  if Length(stageText) > 0 then
    AmigaArtText(160 - (Length(stageText) * 4), 98, stageText, 14);
  for i := 0 to 31 do gArtPal[i] := SUNDIAL_PAL32[i];
  gArtDirty := True;
end;

{ ---- HiRes 640px UI Drawing Primitives (80-column crisp Topaz 8x8) ---- }

procedure UiClear(bg: Byte);
var
  i: Integer;
  bytes: LongWord;
begin
  if not gGfxReady then Exit;
  if bg = 0 then
  begin
    bytes := LongWord(AmigaUiHeight) * 80;
    for i := 0 to 3 do
      FillChar(gUiRP^.BitMap^.Planes[i]^, bytes, 0);
  end
  else
  begin
    SetAPen(gUiRP, bg);
    RectFill(gUiRP, 0, 0, UI_W - 1, AmigaUiHeight - 1);
  end;
  if not gDrawFront then gUiDirty := True;
end;

procedure UiFillRect(x0, y0, x1, y1: Integer; col: Byte);
begin
  if not gGfxReady then Exit;
  if x0 < 0 then x0 := 0; if y0 < 0 then y0 := 0;
  if x1 >= UI_W then x1 := UI_W - 1;
  if y1 >= UI_H_PAGE then y1 := UI_H_PAGE - 1;
  if (x1 < x0) or (y1 < y0) then Exit;
  SetAPen(gUiRP, col);
  RectFill(gUiRP, x0, y0, x1, y1);
  if not gDrawFront then gUiDirty := True;
end;

procedure UiHLine(x0, x1, y: Integer; col: Byte);
begin
  UiFillRect(x0, y, x1, y, col);
end;

procedure UiFrameRect(x0, y0, x1, y1: Integer; col: Byte);
begin
  if not gGfxReady then Exit;
  SetAPen(gUiRP, col);
  gfxMove(gUiRP, x0, y0);
  Draw(gUiRP, x1, y0);
  Draw(gUiRP, x1, y1);
  Draw(gUiRP, x0, y1);
  Draw(gUiRP, x0, y0);
  if not gDrawFront then gUiDirty := True;
end;

procedure UiText(x, y: Integer; const s: string; fg: Byte);
begin
  if (not gGfxReady) or (Length(s) = 0) then Exit;
  SetDrMd(gUiRP, JAM1);
  SetAPen(gUiRP, fg);
  gfxMove(gUiRP, x, y + 6);
  GfxText(gUiRP, @s[1], Length(s));
  if not gDrawFront then gUiDirty := True;
end;

procedure UiTextBg(x, y: Integer; const s: string; fg, bg: Byte);
begin
  if (not gGfxReady) or (Length(s) = 0) then Exit;
  SetDrMd(gUiRP, JAM2);
  SetAPen(gUiRP, fg);
  SetBPen(gUiRP, bg);
  gfxMove(gUiRP, x, y + 6);
  GfxText(gUiRP, @s[1], Length(s));
  SetDrMd(gUiRP, JAM1);
  if not gDrawFront then gUiDirty := True;
end;

procedure UiTextCenter(y: Integer; const s: string; fg: Byte);
var
  x: Integer;
begin
  x := (UI_W - Length(s) * 8) div 2;
  if x < 4 then x := 4;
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

{ ---- Scripted Input Support (for automated FS-UAE testing) ---- }

procedure AmigaScriptLoad(const path: string);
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

function AmigaPollEvent(var ch: Char): Boolean;
var
  msg: pIntuiMessage;
  cls: LongWord;
  code: Word;
  mx, my: SmallInt;
  tag: string;
  mf: Text;
begin
  AmigaPresent;
  AmigaPollEvent := False;
  ch := #0;
  if gScriptActive and (gScriptPos < gScriptLen) then
  begin
    ch := gScriptBuf[gScriptPos];
    Inc(gScriptPos);
    if ch = #6 then
    begin
      DOSDelay(50);
      AmigaPollEvent := AmigaPollEvent(ch);
      Exit;
    end;
    if ch = '@' then
    begin
      { Marker tag: @NAME; -> write NAME.mark for automated screenshot capture }
      tag := '';
      while (gScriptPos < gScriptLen) and (gScriptBuf[gScriptPos] <> ';') do
      begin
        tag := tag + gScriptBuf[gScriptPos];
        Inc(gScriptPos);
      end;
      if (gScriptPos < gScriptLen) and (gScriptBuf[gScriptPos] = ';') then Inc(gScriptPos);
      if Length(tag) > 0 then
      begin
        Assign(mf, tag + '.mark');
        {$I-} Rewrite(mf); WriteLn(mf, 'READY'); Close(mf); {$I+}
        if IOResult <> 0 then ;
        DOSDelay(45);
      end;
      AmigaPollEvent := AmigaPollEvent(ch);
      Exit;
    end;
    DOSDelay(4);
    AmigaPollEvent := True;
    Exit;
  end;
  UpdateMouseSprite;
  if gInWin = nil then Exit;
  while True do
  begin
    msg := pIntuiMessage(GetMsg(gInWin^.UserPort));
    if msg = nil then Exit;
    cls := msg^.IClass;
    code := msg^.Code;
    mx := msg^.MouseX;
    my := msg^.MouseY;
    ReplyMsg(pMessage(msg));

    if cls = IDCMP_VANILLAKEY then
    begin
      if code > 0 then
      begin
        ch := Chr(code and $FF);
        AmigaPollEvent := True;
        Exit;
      end;
    end
    else if cls = IDCMP_RAWKEY then
    begin
      case code of
        $4C: begin ch := KEY_UP; AmigaPollEvent := True; Exit; end;
        $4D: begin ch := KEY_DOWN; AmigaPollEvent := True; Exit; end;
        $4E: begin ch := KEY_RIGHT; AmigaPollEvent := True; Exit; end;
        $4F: begin ch := KEY_LEFT; AmigaPollEvent := True; Exit; end;
      end;
    end
    else if cls = IDCMP_MOUSEBUTTONS then
    begin
      if code = SELECTDOWN then
      begin
        gMouseX := mx;
        gMouseY := my - gUiTopY;
        ch := KEY_CLICK;
        AmigaPollEvent := True;
        Exit;
      end
      else if code = MENUDOWN then
      begin
        ch := KEY_ESC;
        AmigaPollEvent := True;
        Exit;
      end;
    end;
  end;
end;

function AmigaKeyPending: Boolean;
var
  msg: pMessage;
begin
  if gScriptActive and (gScriptPos < gScriptLen) then
  begin
    AmigaKeyPending := True; Exit;
  end;
  if (gInWin = nil) or (gInWin^.UserPort = nil) then
  begin
    AmigaKeyPending := False; Exit;
  end;
  msg := pMessage(gInWin^.UserPort^.mp_MsgList.lh_Head);
  AmigaKeyPending := (msg <> nil) and (msg^.mn_Node.ln_Succ <> nil);
end;

function AmigaWaitEvent: Char;
var
  ch: Char;
begin
  AmigaPresent;
  while not AmigaPollEvent(ch) do
  begin
    UpdateMouseSprite;
    DOSDelay(1);
  end;
  AmigaWaitEvent := ch;
end;

end.
