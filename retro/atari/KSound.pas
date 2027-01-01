{$I KDefs.inc}
unit KSound;

{ Atari ST / STE YM2149 3-voice PSG sound driver via XBIOS Giaccess (trap #14, fn 28).
  Exposes the exact same API as DOS/Amiga KSound.pas so all 19 shared simulation units
  (including KChron.pas) link cleanly with zero edits. }

interface

const
  SND_NONE    = 0;
  SND_SPEAKER = 1;  { YM2149 single-voice mode }
  SND_TANDY   = 2;  { YM2149 3-voice harmony mode }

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

function xbios_giaccess(data: smallint; regno: smallint): byte; syscall 14 28;
procedure xbios_vsync; syscall 14 37;

const
  TUNE_NONE = 0; TUNE_CLICK = 1; TUNE_TITLE = 2; TUNE_YEAR = 3; TUNE_BATTLE = 4;
  TUNE_VICTORY = 5; TUNE_DEFEAT = 6; TUNE_BREAK = 7; TUNE_CALAMITY = 8; TUNE_ENVOY = 9;

  { Atari ST YM2149 master clock = 2,000,000 Hz; tone divider = 125000 / freq }
  YM_CLOCK_DIV = 125000;

var
  gPending: Byte;
  gStop: Boolean;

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

procedure YmWrite(reg, val: Byte);
begin
  xbios_giaccess(val, reg or $80);
end;

function YmRead(reg: Byte): Byte;
begin
  YmRead := xbios_giaccess(0, reg and $7F);
end;

procedure SndInit;
var
  mix: Byte;
begin
  { Enable tone channels A, B, C while preserving upper 2 port A/B direction bits! }
  mix := (YmRead(7) and $C0) or $38;
  YmWrite(7, mix);
  SndSilence;
end;

procedure SndDone;
begin
  SndSilence;
end;

function DetectBestSound: Byte;
begin
  SndInit;
  DetectBestSound := SND_TANDY;
end;

function SndModeName(m: Byte): string;
begin
  case m of
    SND_SPEAKER: SndModeName := 'YM2149 Mono';
    SND_TANDY:   SndModeName := 'YM2149 3-Voice';
  else SndModeName := 'Mute';
  end;
end;

function SndNextMode(m: Byte): Byte;
begin
  if m = SND_NONE then SndNextMode := SND_TANDY
  else if m = SND_TANDY then SndNextMode := SND_SPEAKER
  else SndNextMode := SND_NONE;
end;

procedure SndSilence;
begin
  YmWrite(8, 0);
  YmWrite(9, 0);
  YmWrite(10, 0);
end;

procedure SetYmVoice(ch: Byte; freq: Word; vol: Byte);
var
  divVal: LongInt;
begin
  if (freq = 0) or (vol = 0) then
  begin
    YmWrite(8 + ch, 0);
    Exit;
  end;
  divVal := YM_CLOCK_DIV div LongInt(freq);
  if divVal < 1 then divVal := 1;
  if divVal > 4095 then divVal := 4095;
  YmWrite(ch * 2,     Byte(divVal and $FF));
  YmWrite(ch * 2 + 1, Byte((divVal shr 8) and $0F));
  YmWrite(8 + ch,     vol and $0F);
end;

procedure WaitMs(ms: Word);
var
  vbls, i: Integer;
begin
  { PAL/NTSC 50-60 Hz Vsync (~18-20ms per VBL) }
  vbls := (Integer(ms) + 10) div 20;
  if vbls < 1 then vbls := 1;
  for i := 1 to vbls do
  begin
    if KeyAbort then Exit;
    xbios_vsync;
  end;
end;

procedure PlayChord(f1, f2, f3: Word; durMs, gapMs: Word);
var
  mix: Byte;
begin
  if (gSndMode = SND_NONE) or gStop then Exit;
  if KeyAbort then Exit;
  mix := (YmRead(7) and $C0) or $38;
  YmWrite(7, mix);
  SetYmVoice(0, f1, 12);
  if gSndMode = SND_TANDY then
  begin
    SetYmVoice(1, f2, 10);
    SetYmVoice(2, f3, 9);
  end
  else
  begin
    SetYmVoice(1, 0, 0);
    SetYmVoice(2, 0, 0);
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
  if gSndMode = SND_NONE then Exit;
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
  gSndAbortFn := nil;
end.
