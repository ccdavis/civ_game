{$I KDefs.inc}
unit KSound;

{ Commodore Amiga Paula 4-channel DMA audio driver (audio.device).
  Exposes the exact same API as DOS KSound.pas so all shared Pascal core units
  (including KChron.pas) link cleanly with zero edits. }

interface

uses exec, audio, amigados;

const
  SND_NONE    = 0;
  SND_SPEAKER = 1;  { Amiga single-voice lyre mode }
  SND_TANDY   = 2;  { Amiga Paula 3-voice harmony mode }

var
  gSndMode: Byte;

const
  gSndDefer: Boolean = False;

type
  TSndAbortFunc = function: Boolean;

var
  gSndAbortFn: TSndAbortFunc;

function DetectBestSound: Byte;
function SndModeName(m: Byte): string;
function SndNextMode(m: Byte): Byte;
procedure SndInit;
procedure SndDone;
procedure SndSilence;
procedure SfxPlayPending;

procedure SfxTitle;
procedure SfxNewYear;
procedure SfxBattle;
procedure SfxVictory;
procedure SfxDefeat;
procedure SfxBreakthrough;
procedure SfxCalamity;
procedure SfxEnvoy;
procedure SfxClick;

implementation

const
  TUNE_NONE = 0; TUNE_CLICK = 1; TUNE_TITLE = 2; TUNE_YEAR = 3; TUNE_BATTLE = 4;
  TUNE_VICTORY = 5; TUNE_DEFEAT = 6; TUNE_BREAK = 7; TUNE_CALAMITY = 8; TUNE_ENVOY = 9;

  WAVE_LEN = 32;
  { PAL Paula clock = 3,546,895 Hz; period = clock / (freq * WAVE_LEN) ≈ 110840 / freq }
  PAULA_NUM = 110840;

var
  gPending: Byte;
  gStop: Boolean;
  gAudReady: Boolean;
  gAudPort: pMsgPort;
  gAudMain: pIOAudio;
  gAudCh: array[0..2] of pIOAudio;
  gChMask: array[0..2] of LongWord;
  gWaveChip: PShortInt;
  gBassChip: PShortInt;

function KeyAbort: Boolean;
begin
  if gStop then begin KeyAbort := True; Exit; end;
  if Assigned(gSndAbortFn) and gSndAbortFn() then
  begin
    gStop := True;
    KeyAbort := True;
  end
  else KeyAbort := False;
end;

procedure SndInit;
var
  allocMap: array[0..3] of Byte;
  i: Integer;
  wLead: array[0..31] of ShortInt;
  wBass: array[0..31] of ShortInt;
  bit: LongWord;
  found: Integer;
const
  { Warm classical lyre/horn timbre (fundamental + soft 2nd harmonic) }
  LEAD_TBL: array[0..31] of ShortInt = (
      0,  32,  60,  82,  96, 102, 100,  90,
     74,  54,  34,  14,  -4, -18, -28, -36,
    -42, -48, -56, -66, -78, -88, -96,-100,
    -98, -90, -76, -60, -44, -28, -14,  -4
  );
  { Deep warm sine-ish bass drone }
  BASS_TBL: array[0..31] of ShortInt = (
      0,  22,  44,  64,  82,  96, 106, 112,
    114, 112, 106,  96,  82,  64,  44,  22,
      0, -22, -44, -64, -82, -96,-106,-112,
   -114,-112,-106, -96, -82, -64, -44, -22
  );
begin
  if gAudReady then Exit;
  gAudPort := CreateMsgPort;
  if gAudPort = nil then Exit;

  gAudMain := pIOAudio(CreateIORequest(gAudPort, SizeOf(tIOAudio)));
  if gAudMain = nil then
  begin
    DeleteMsgPort(gAudPort); gAudPort := nil; Exit;
  end;

  { Request 3 channels (left+right+left = $07 or $0E or $0B) or fallback to 1 channel }
  allocMap[0] := $07;
  allocMap[1] := $0E;
  allocMap[2] := $03;
  allocMap[3] := $01;

  gAudMain^.ioa_Request.io_Message.mn_Node.ln_Pri := 0;
  gAudMain^.ioa_Request.io_Command := ADCMD_ALLOCATE;
  gAudMain^.ioa_Request.io_Flags := ADIOF_NOWAIT;
  gAudMain^.ioa_AllocKey := 0;
  gAudMain^.ioa_Data := @allocMap[0];
  gAudMain^.ioa_Length := 4;

  if OpenDevice(AUDIONAME, 0, pIORequest(gAudMain), 0) <> 0 then
  begin
    DeleteIORequest(pIORequest(gAudMain)); gAudMain := nil;
    DeleteMsgPort(gAudPort); gAudPort := nil;
    Exit;
  end;

  { Allocate Chip RAM waveforms for Paula DMA }
  gWaveChip := PShortInt(ExecAllocMem(WAVE_LEN, MEMF_CHIP or MEMF_CLEAR));
  gBassChip := PShortInt(ExecAllocMem(WAVE_LEN, MEMF_CHIP or MEMF_CLEAR));
  if (gWaveChip = nil) or (gBassChip = nil) then
  begin
    SndDone; Exit;
  end;
  for i := 0 to 31 do begin wLead[i] := LEAD_TBL[i]; wBass[i] := BASS_TBL[i]; end;
  Move(wLead[0], gWaveChip^, WAVE_LEN);
  Move(wBass[0], gBassChip^, WAVE_LEN);

  { Split allocated channel bitmask across up to 3 independent voice IO requests }
  found := 0;
  for i := 0 to 3 do
  begin
    bit := LongWord(1) shl i;
    if ((LongWord(gAudMain^.ioa_Request.io_Unit) and bit) <> 0) and (found < 3) then
    begin
      gChMask[found] := bit;
      gAudCh[found] := pIOAudio(CreateIORequest(gAudPort, SizeOf(tIOAudio)));
      if gAudCh[found] <> nil then
      begin
        gAudCh[found]^ := gAudMain^;
        gAudCh[found]^.ioa_Request.io_Unit := pUnit(bit);
      end;
      Inc(found);
    end;
  end;
  gAudReady := found > 0;
end;

procedure SndDone;
var
  i: Integer;
begin
  SndSilence;
  for i := 0 to 2 do
    if gAudCh[i] <> nil then
    begin
      DeleteIORequest(pIORequest(gAudCh[i]));
      gAudCh[i] := nil;
    end;
  if gAudMain <> nil then
  begin
    if gAudReady then CloseDevice(pIORequest(gAudMain));
    DeleteIORequest(pIORequest(gAudMain));
    gAudMain := nil;
  end;
  if gAudPort <> nil then begin DeleteMsgPort(gAudPort); gAudPort := nil; end;
  if gWaveChip <> nil then begin ExecFreeMem(gWaveChip, WAVE_LEN); gWaveChip := nil; end;
  if gBassChip <> nil then begin ExecFreeMem(gBassChip, WAVE_LEN); gBassChip := nil; end;
  gAudReady := False;
end;

function DetectBestSound: Byte;
begin
  SndInit;
  if gAudReady then DetectBestSound := SND_TANDY
  else DetectBestSound := SND_NONE;
end;

function SndModeName(m: Byte): string;
begin
  case m of
    SND_SPEAKER: SndModeName := 'Paula Mono';
    SND_TANDY:   SndModeName := 'Paula 3-Voice';
  else SndModeName := 'Mute';
  end;
end;

function SndNextMode(m: Byte): Byte;
begin
  if m = SND_NONE then SndNextMode := SND_TANDY
  else if m = SND_TANDY then SndNextMode := SND_SPEAKER
  else SndNextMode := SND_NONE;
end;

procedure StopVoice(ch: Integer);
begin
  if (not gAudReady) or (gAudCh[ch] = nil) then Exit;
  gAudCh[ch]^.ioa_Request.io_Command := CMD_FLUSH;
  gAudCh[ch]^.ioa_Request.io_Flags := IOF_QUICK;
  DoIO(pIORequest(gAudCh[ch]));
end;

procedure SndSilence;
var
  i: Integer;
begin
  if not gAudReady then Exit;
  for i := 0 to 2 do StopVoice(i);
end;

procedure StartVoice(ch: Integer; freq, vol: Word; useBass: Boolean);
var
  per: LongInt;
begin
  if (not gAudReady) or (gAudCh[ch] = nil) or (freq = 0) or (vol = 0) then
  begin
    StopVoice(ch);
    Exit;
  end;
  per := PAULA_NUM div LongInt(freq);
  if per < 128 then per := 128;
  if per > 65000 then per := 65000;
  StopVoice(ch);
  gAudCh[ch]^.ioa_Request.io_Command := CMD_WRITE;
  gAudCh[ch]^.ioa_Request.io_Flags := ADIOF_PERVOL;
  if useBass then gAudCh[ch]^.ioa_Data := gBassChip
  else gAudCh[ch]^.ioa_Data := gWaveChip;
  gAudCh[ch]^.ioa_Length := WAVE_LEN;
  gAudCh[ch]^.ioa_Period := Word(per);
  gAudCh[ch]^.ioa_Volume := vol;
  gAudCh[ch]^.ioa_Cycles := 0; { loop continuously until stopped }
  BeginIO(pIORequest(gAudCh[ch]));
end;

procedure WaitMs(ms: Word);
var
  ticks, i: Integer;
begin
  { AmigaDOS Delay uses 50 ticks/sec (20ms per tick) }
  ticks := (Integer(ms) + 10) div 20;
  if ticks < 1 then ticks := 1;
  for i := 1 to ticks do
  begin
    if KeyAbort then Exit;
    DOSDelay(1);
  end;
end;

procedure PlayChord(f1, f2, f3: Word; durMs, gapMs: Word);
begin
  if (gSndMode = SND_NONE) or (not gAudReady) or gStop then Exit;
  if KeyAbort then Exit;
  StartVoice(0, f1, 44, False);
  if gSndMode = SND_TANDY then
  begin
    StartVoice(1, f2, 32, False);
    StartVoice(2, f3, 30, True);
  end;
  WaitMs(durMs);
  SndSilence;
  if (not gStop) and (gapMs > 0) then WaitMs(gapMs);
end;

const
  N_D3 = 147; N_F3 = 175; N_G3 = 196; N_A3 = 220; N_B3 = 247;
  N_C4 = 262; N_D4 = 294; N_E4 = 330; N_F4 = 349; N_G4 = 392; N_A4 = 440; N_B4 = 494;
  N_C5 = 523; N_D5 = 587; N_E5 = 659; N_F5 = 698; N_A5 = 880;

procedure RunTune(id: Byte);
begin
  if (gSndMode = SND_NONE) or (not gAudReady) then Exit;
  gStop := False;
  case id of
    TUNE_CLICK:
      PlayChord(N_A5, 0, 0, 20, 0);
    TUNE_TITLE: begin
      PlayChord(N_D4, N_A3, N_D3, 180, 20);
      PlayChord(N_F4, N_A3, N_D3, 120, 20);
      PlayChord(N_G4, N_B3, N_G3, 120, 20);
      PlayChord(N_A4, N_D4, N_D3, 240, 30);
      PlayChord(N_C5, N_G4, N_C4, 160, 20);
      PlayChord(N_A4, N_F4, N_D3, 280, 0);
    end;
    TUNE_YEAR: begin
      PlayChord(N_D4, N_A3, N_D3, 100, 20);
      PlayChord(N_A4, N_E4, N_D3, 180, 0);
    end;
    TUNE_BATTLE: begin
      PlayChord(N_D4, N_A3, N_D3, 100, 20);
      PlayChord(N_D4, N_A3, N_D3, 80, 20);
      PlayChord(N_F4, N_C4, N_D3, 120, 20);
      PlayChord(N_A4, N_D4, N_D3, 220, 0);
    end;
    TUNE_VICTORY: begin
      PlayChord(N_D4, N_A3, N_D3, 100, 20);
      PlayChord(N_F4, N_A3, N_D3, 100, 20);
      PlayChord(N_A4, N_E4, N_D3, 120, 20);
      PlayChord(N_D5, N_A4, N_D3, 280, 0);
    end;
    TUNE_DEFEAT: begin
      PlayChord(N_A4, N_F4, N_D3, 180, 20);
      PlayChord(N_G4, N_E4, N_C4, 180, 20);
      PlayChord(N_F4, N_D4, N_D3, 220, 20);
      PlayChord(N_D4, N_A3, N_D3, 300, 0);
    end;
    TUNE_BREAK: begin
      PlayChord(N_C4, N_G3, N_C4, 100, 20);
      PlayChord(N_E4, N_B3, N_G3, 100, 20);
      PlayChord(N_G4, N_D4, N_G3, 120, 20);
      PlayChord(N_C5, N_G4, N_C4, 240, 0);
    end;
    TUNE_CALAMITY: begin
      PlayChord(N_F4, N_B3, N_D3, 160, 20);
      PlayChord(N_E4, N_B3, N_D3, 180, 20);
      PlayChord(N_D4, N_A3, N_D3, 280, 0);
    end;
    TUNE_ENVOY: begin
      PlayChord(N_G4, N_D4, N_G3, 100, 20);
      PlayChord(N_B4, N_G4, N_G3, 120, 20);
      PlayChord(N_D5, N_A4, N_D3, 200, 0);
    end;
  end;
  SndSilence;
end;

procedure QueueOrPlay(id: Byte);
begin
  if gSndMode = SND_NONE then Exit;
  if gSndDefer then gPending := id
  else RunTune(id);
end;

procedure SfxPlayPending;
var
  id: Byte;
begin
  id := gPending;
  gPending := TUNE_NONE;
  if id <> TUNE_NONE then RunTune(id);
end;

procedure SfxTitle;        begin QueueOrPlay(TUNE_TITLE); end;
procedure SfxNewYear;      begin QueueOrPlay(TUNE_YEAR); end;
procedure SfxBattle;       begin QueueOrPlay(TUNE_BATTLE); end;
procedure SfxVictory;      begin QueueOrPlay(TUNE_VICTORY); end;
procedure SfxDefeat;       begin QueueOrPlay(TUNE_DEFEAT); end;
procedure SfxBreakthrough; begin QueueOrPlay(TUNE_BREAK); end;
procedure SfxCalamity;     begin QueueOrPlay(TUNE_CALAMITY); end;
procedure SfxEnvoy;        begin QueueOrPlay(TUNE_ENVOY); end;
procedure SfxClick;        begin if gSndMode <> SND_NONE then RunTune(TUNE_CLICK); end;

begin
  gSndMode := SND_NONE;
  gPending := TUNE_NONE;
  gStop := False;
  gAudReady := False;
  gAudPort := nil;
  gAudMain := nil;
  gAudCh[0] := nil; gAudCh[1] := nil; gAudCh[2] := nil;
  gWaveChip := nil; gBassChip := nil;
  gSndAbortFn := nil;
end.
