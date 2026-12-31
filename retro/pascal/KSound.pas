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

{ Preset here, not in a unit start-up block: an overlaid unit cannot have one. }
const
  { In the graphical game a tune waits here until the next screen is drawn. }
  gSndDefer: Boolean = False;

function DetectBestSound: Byte;
function SndModeName(m: Byte): string;
function SndNextMode(m: Byte): Byte;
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
  TANDY_PORT = $C0;

  TUNE_NONE = 0; TUNE_CLICK = 1; TUNE_TITLE = 2; TUNE_YEAR = 3; TUNE_BATTLE = 4;
  TUNE_VICTORY = 5; TUNE_DEFEAT = 6; TUNE_BREAK = 7; TUNE_CALAMITY = 8; TUNE_ENVOY = 9;

const
  gPending: Byte = 0;
  gStop: Boolean = False;   { a key was pressed: cut the tune short }

function KeyWaiting: Boolean;
var
  r: Registers;
begin
  r.AH := $01;
  Intr($16, r);
  KeyWaiting := (r.Flags and FZero) = 0;
end;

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
    SND_TANDY:   SndModeName := 'PCjr/Tandy 3-Voice PSG';
  else
    SndModeName := 'Silent';
  end;
end;

function SndNextMode(m: Byte): Byte;
begin
  if DetectBestSound = SND_TANDY then
    SndNextMode := (m + 1) mod 3
  else if m = SND_NONE then
    SndNextMode := SND_SPEAKER
  else
    SndNextMode := SND_NONE;
end;

{ ---- CPU-speed-independent wait in 18.2 Hz BIOS ticks (~55 ms/tick) ---- }

procedure WaitTicks(n: Word);
var
  t0, cur: LongInt;
  left: Word;
begin
  if (n = 0) or gStop then Exit;
  { Step tick-by-tick so WaitTicks(1) is always a full tick edge, never 1-2 ms }
  left := n;
  t0 := MemL[$0040:$006C];
  while left > 0 do
  begin
    repeat
      if KeyWaiting then begin gStop := True; Exit; end;
      cur := MemL[$0040:$006C];
    until cur <> t0;
    t0 := cur;
    Dec(left);
  end;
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

{ Play one chord step: f0/f1/f2 in Hz (0=off), noiseAtten (15=off), ticks in 55ms units.
  On Tandy/PCjr SN76489, applies a warm per-tick volume decay envelope across held notes. }
procedure PlayChord(f0, f1, f2: Word; noiseMode, noiseAtten: Byte; ticks: Word);
var
  step, a0, a1, a2, an: Byte;
begin
  if (gSndMode = SND_NONE) or (ticks = 0) or gStop then Exit;
  if gSndMode = SND_TANDY then
  begin
    { On real 1983 IBM PCjr ($FD), route audio mux bits 5..6 to the SN76489 PSG }
    if Mem[$FFFF:$000E] = $FD then Port[$61] := Port[$61] or $60;
    if f0 > 0 then TandyTone(0, f0, 1) else TandyTone(0, 0, 15);
    if f1 > 0 then TandyTone(1, f1, 3) else TandyTone(1, 0, 15);
    if f2 > 0 then TandyTone(2, f2, 4) else TandyTone(2, 0, 15);
    TandyNoise(noiseMode, noiseAtten);
    WaitTicks(1);
    for step := 2 to Byte(ticks) do
    begin
      if ticks >= 3 then
      begin
        a0 := 1 + step; if a0 > 12 then a0 := 12;
        a1 := 3 + step; if a1 > 13 then a1 := 13;
        a2 := 4 + step; if a2 > 14 then a2 := 14;
        if f0 > 0 then Port[TANDY_PORT] := $90 or a0;
        if f1 > 0 then Port[TANDY_PORT] := $B0 or a1;
        if f2 > 0 then Port[TANDY_PORT] := $D0 or a2;
        if noiseAtten < 15 then
        begin
          an := noiseAtten + step * 2;
          if an > 15 then an := 15;
          Port[TANDY_PORT] := $F0 or an;
        end;
      end;
      WaitTicks(1);
    end;
  end
  else if gSndMode = SND_SPEAKER then
  begin
    if f0 > 0 then SpkTone(f0) else SpkOff;
    WaitTicks(ticks);
  end;
end;

procedure RestGap;
begin
  if gSndMode = SND_NONE then Exit;
  SndSilence;
  WaitTicks(1);
end;

{ True if this tune should not sound now: there is no sound, or it must wait for the screen }
function Held(tune: Byte): Boolean;
begin
  Held := True;
  if gSndMode = SND_NONE then Exit;
  if gSndDefer then
  begin
    if (tune <> TUNE_CLICK) or (gPending = TUNE_NONE) then gPending := tune;
    Exit;
  end;
  gStop := False;
  Held := False;
end;

{ ---- Musical Motifs & Sound Effects (true classical tempo ~110-120 BPM) ---- }

procedure SfxTitle;
begin
  if Held(TUNE_TITLE) then Exit;
  { Classical Dorian brass fanfare: D4 - A4 - C5 - D5 }
  PlayChord(294, 147, 220, 0, 15, 4);
  PlayChord(440, 220, 330, 0, 15, 4);
  PlayChord(523, 262, 392, 0, 15, 3);
  PlayChord(587, 294, 440, 0, 15, 8);
  SndSilence;
end;

procedure SfxNewYear;
begin
  if Held(TUNE_YEAR) then Exit;
  PlayChord(440, 220, 0, 0, 15, 3);
  PlayChord(587, 294, 440, 0, 15, 5);
  SndSilence;
end;

procedure SfxBattle;
begin
  if Held(TUNE_BATTLE) then Exit;
  { War-horn fifth + SN76489 white-noise snare cadence }
  PlayChord(220, 147, 0, 5, 3, 4);
  RestGap;
  PlayChord(220, 147, 0, 6, 4, 2);
  PlayChord(330, 220, 165, 5, 2, 6);
  SndSilence;
end;

procedure SfxVictory;
begin
  if Held(TUNE_VICTORY) then Exit;
  PlayChord(392, 196, 294, 0, 15, 3);
  PlayChord(494, 247, 392, 0, 15, 3);
  PlayChord(587, 294, 440, 0, 15, 3);
  PlayChord(784, 392, 587, 0, 15, 7);
  SndSilence;
end;

procedure SfxDefeat;
begin
  if Held(TUNE_DEFEAT) then Exit;
  PlayChord(330, 220, 165, 0, 15, 5);
  PlayChord(294, 196, 147, 0, 15, 5);
  PlayChord(262, 165, 131, 0, 15, 8);
  SndSilence;
end;

procedure SfxBreakthrough;
begin
  if Held(TUNE_BREAK) then Exit;
  PlayChord(440, 220, 0, 0, 15, 3);
  PlayChord(554, 277, 440, 0, 15, 3);
  PlayChord(659, 330, 440, 0, 15, 6);
  SndSilence;
end;

procedure SfxCalamity;
begin
  if Held(TUNE_CALAMITY) then Exit;
  PlayChord(233, 165, 0, 6, 4, 5);
  PlayChord(165, 123, 0, 6, 5, 7);
  SndSilence;
end;

procedure SfxEnvoy;
begin
  if Held(TUNE_ENVOY) then Exit;
  PlayChord(392, 196, 0, 0, 15, 3);
  PlayChord(523, 262, 392, 0, 15, 5);
  SndSilence;
end;

procedure SfxClick;
begin
  if Held(TUNE_CLICK) then Exit;
  PlayChord(660, 0, 0, 0, 15, 1);
  SndSilence;
end;

procedure SfxPlayPending;
var
  t: Byte;
begin
  t := gPending;
  gPending := TUNE_NONE;
  if t = TUNE_NONE then Exit;
  gSndDefer := False;
  case t of
    TUNE_CLICK:    SfxClick;
    TUNE_TITLE:    SfxTitle;
    TUNE_YEAR:     SfxNewYear;
    TUNE_BATTLE:   SfxBattle;
    TUNE_VICTORY:  SfxVictory;
    TUNE_DEFEAT:   SfxDefeat;
    TUNE_BREAK:    SfxBreakthrough;
    TUNE_CALAMITY: SfxCalamity;
    TUNE_ENVOY:    SfxEnvoy;
  end;
  gSndDefer := True;
end;

end.
