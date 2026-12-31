{$I KDefs.inc}
unit KSound;

{ Pre-VGA DOS sound driver (1981-1985 IBM PC / PCjr / Tandy 1000):
  - SND_NONE    : Silent (zero port I/O, zero wait)
  - SND_SPEAKER : 1981 IBM PC Speaker via PIT 8253 channel 2 (ports $43/$42/$61)
  - SND_TANDY   : 1983 PCjr / 1984 Tandy 1000 SN76489 3-voice + noise PSG (port $C0)
  Uses 18.2 Hz BIOS tick counter ($0040:$006C) for CPU-speed-independent timing
  (zero Crt unit, immune to Runtime Error 200 on fast CPUs). }

interface

uses Dos;

const
  SND_NONE    = 0;
  SND_SPEAKER = 1;
  SND_TANDY   = 2;

var
  gSndMode: Byte;

function DetectBestSound: Byte;
function SndModeName(m: Byte): string;
procedure SndSilence;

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
  TANDY_PORT = $C0;

function DetectBestSound: Byte;
var
  mach: Byte;
begin
  mach := Mem[$FFFF:$000E];
  if (mach = $FD) or ((mach = $FF) and (Mem[$FC00:$0000] = $21)) then
    DetectBestSound := SND_TANDY
  else
    DetectBestSound := SND_SPEAKER;
end;

function SndModeName(m: Byte): string;
begin
  case m of
    SND_NONE:    SndModeName := 'Silent (No Sound)';
    SND_SPEAKER: SndModeName := 'IBM PC Speaker (1-Voice)';
    SND_TANDY:   SndModeName := 'PCjr / Tandy 1000 (3-Voice PSG)';
  else
    SndModeName := 'Silent';
  end;
end;

{ ---- CPU-speed-independent wait in 18.2 Hz BIOS ticks (~55 ms/tick) ---- }

procedure WaitTicks(n: Word);
var
  t0, cur: LongInt;
begin
  if n = 0 then Exit;
  t0 := MemL[$0040:$006C];
  repeat
    cur := MemL[$0040:$006C];
  until (cur - t0 >= LongInt(n)) or (cur < t0);
end;

{ ---- PC Speaker (PIT 8253 channel 2) ---- }

procedure SpkTone(hz: Word);
var
  divVal: Word;
begin
  if hz < 20 then
  begin
    Port[$61] := Port[$61] and $FC;
    Exit;
  end;
  divVal := Word(1193180 div LongInt(hz));
  Port[$43] := $B6;
  Port[$42] := Lo(divVal);
  Port[$42] := Hi(divVal);
  Port[$61] := Port[$61] or 3;
end;

procedure SpkOff;
begin
  Port[$61] := Port[$61] and $FC;
end;

{ ---- PCjr / Tandy 1000 SN76489 PSG (Port $C0) ---- }

procedure TandyTone(ch: Byte; hz: Word; atten: Byte);
var
  n: Word;
  cmd: Byte;
begin
  ch := ch and 3;
  if ch = 3 then Exit;
  if (hz < 110) or (atten >= 15) then
  begin
    Port[TANDY_PORT] := $90 or (ch shl 5) or $0F; { Mute channel }
    Exit;
  end;
  n := Word(111861 div LongInt(hz));
  if n > 1023 then n := 1023;
  cmd := $80 or (ch shl 5) or Byte(n and $0F);
  Port[TANDY_PORT] := cmd;
  Port[TANDY_PORT] := Byte((n shr 4) and $3F);
  Port[TANDY_PORT] := $90 or (ch shl 5) or (atten and $0F);
end;

procedure TandyNoise(modeBits, atten: Byte);
begin
  if atten >= 15 then
    Port[TANDY_PORT] := $FF
  else
  begin
    Port[TANDY_PORT] := $E0 or (modeBits and $07);
    Port[TANDY_PORT] := $F0 or (atten and $0F);
  end;
end;

procedure TandyOff;
begin
  Port[TANDY_PORT] := $9F;
  Port[TANDY_PORT] := $BF;
  Port[TANDY_PORT] := $DF;
  Port[TANDY_PORT] := $FF;
end;

procedure SndSilence;
begin
  if gSndMode = SND_TANDY then TandyOff
  else if gSndMode = SND_SPEAKER then SpkOff;
end;

{ Play one chord step: f0/f1/f2 in Hz (0=off), noiseAtten (15=off), ticks in 55ms units }
procedure PlayChord(f0, f1, f2: Word; noiseMode, noiseAtten: Byte; ticks: Word);
begin
  if gSndMode = SND_NONE then Exit;
  if gSndMode = SND_TANDY then
  begin
    { On real 1983 IBM PCjr ($FD), route audio mux bits 5..6 to the SN76489 PSG }
    if Mem[$FFFF:$000E] = $FD then Port[$61] := Port[$61] or $60;
    if f0 > 0 then TandyTone(0, f0, 2) else TandyTone(0, 0, 15);
    if f1 > 0 then TandyTone(1, f1, 4) else TandyTone(1, 0, 15);
    if f2 > 0 then TandyTone(2, f2, 5) else TandyTone(2, 0, 15);
    TandyNoise(noiseMode, noiseAtten);
    WaitTicks(ticks);
  end
  else if gSndMode = SND_SPEAKER then
  begin
    if f0 > 0 then SpkTone(f0) else SpkOff;
    WaitTicks(ticks);
  end;
end;

{ ---- Musical Motifs & Sound Effects ---- }

procedure SfxTitle;
begin
  if gSndMode = SND_NONE then Exit;
  { Classical Dorian brass fanfare: D4 - A4 - D5 (3-voice chord on Tandy/PCjr) }
  PlayChord(294, 147, 220, 0, 15, 2);
  PlayChord(440, 220, 330, 0, 15, 2);
  PlayChord(523, 262, 392, 0, 15, 2);
  PlayChord(587, 294, 440, 0, 15, 5);
  SndSilence;
end;

procedure SfxNewYear;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(440, 220, 0, 0, 15, 1);
  PlayChord(587, 294, 440, 0, 15, 2);
  SndSilence;
end;

procedure SfxBattle;
begin
  if gSndMode = SND_NONE then Exit;
  { War-horn fifth + SN76489 white-noise snare percussion }
  PlayChord(220, 147, 0, 5, 4, 2);
  PlayChord(220, 147, 0, 6, 6, 1);
  PlayChord(330, 220, 165, 5, 3, 3);
  SndSilence;
end;

procedure SfxVictory;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(392, 196, 294, 0, 15, 2);
  PlayChord(494, 247, 392, 0, 15, 2);
  PlayChord(587, 294, 440, 0, 15, 2);
  PlayChord(784, 392, 587, 0, 15, 5);
  SndSilence;
end;

procedure SfxDefeat;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(330, 220, 165, 0, 15, 3);
  PlayChord(294, 196, 147, 0, 15, 3);
  PlayChord(262, 165, 131, 0, 15, 5);
  SndSilence;
end;

procedure SfxBreakthrough;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(440, 220, 0, 0, 15, 1);
  PlayChord(554, 277, 440, 0, 15, 1);
  PlayChord(659, 330, 440, 0, 15, 3);
  SndSilence;
end;

procedure SfxCalamity;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(233, 165, 0, 6, 5, 3);
  PlayChord(165, 123, 0, 6, 7, 4);
  SndSilence;
end;

procedure SfxEnvoy;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(392, 196, 0, 0, 15, 1);
  PlayChord(523, 262, 392, 0, 15, 2);
  SndSilence;
end;

procedure SfxClick;
begin
  if gSndMode = SND_NONE then Exit;
  PlayChord(660, 0, 0, 0, 15, 1);
  SndSilence;
end;

end.
