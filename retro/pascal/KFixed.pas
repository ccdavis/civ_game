{$I KDefs.inc}
{$IFNDEF FPC}{$O-}{$ENDIF}
unit KFixed;

{ Q21.10 signed 32-bit fixed-point arithmetic (1.0 = 1024).
  Range: -2,097,151.999 .. +2,097,151.999, step = 1/1024 (~0.000977).
  Pure 16/32-bit integer ops: zero FPU, zero FP runtime library, bit-exact
  across 8088/8086/286/386/486 and Free Pascal. }

interface

const
  FX_SHIFT = 10;
  FX_ONE   = 1024;
  FX_HALF  = 512;
  FX_MASK  = 1023;
  FX_ZERO  = 0;

type
  TFixed = LongInt;
  TFxStr = string[20];

{ Constructors / conversions }
function FxI(n: LongInt): TFixed;
function FxPct(pct: LongInt): TFixed;       { pct / 100  e.g. FxPct(75) = 0.75 }
function FxPM(pm: LongInt): TFixed;         { pm / 1000  e.g. FxPM(143) = 0.143 }
function FxBP(bp: LongInt): TFixed;         { bp / 10000 e.g. FxBP(55) = 0.0055 }
function FxFrac(num, den: LongInt): TFixed; { num / den }
function FxRound(x: TFixed): LongInt;
function FxTrunc(x: TFixed): LongInt;
function FxAbs(x: TFixed): TFixed;
function FxMin(a, b: TFixed): TFixed;
function FxMax(a, b: TFixed): TFixed;
function FxClamp(x, lo, hi: TFixed): TFixed;

{ Arithmetic (overflow-safe across full Q21.10 range) }
function FxMul(a, b: TFixed): TFixed;
function FxDiv(a, b: TFixed): TFixed;
function FxMulI(a: TFixed; n: LongInt): TFixed;
function FxDivI(a: TFixed; n: LongInt): TFixed;
function FxMulFrac(a: TFixed; num, den: LongInt): TFixed;
function FxSqrt(x: TFixed): TFixed;
function FxPow(base, expFx: TFixed): TFixed;
function FxRound1(x: TFixed): TFixed;       { round to 0.1 }

{ Formatting & parsing }
function FmtFx0(v: TFixed): TFxStr;
function FmtFx1(v: TFixed): TFxStr;
function FmtFx2(v: TFixed): TFxStr;
function FmtSignedFx1(v: TFixed): TFxStr;
function FmtPopK(k: TFixed): TFxStr;
function ParseFixed(const s: string; var outVal: TFixed): Boolean;

implementation

const
  { 17-entry LUT for log2(1 + i/16) * 1024, i = 0..16 }
  Log2LUT: array[0..16] of Word = (
       0,   90,  174,  254,  330,  402,  471,  537,
     600,  660,  719,  774,  828,  880,  930,  978, 1024
  );

  { 17-entry LUT for 2^(i/16) * 1024, i = 0..16 }
  Exp2LUT: array[0..16] of Word = (
    1024, 1069, 1117, 1166, 1218, 1272, 1328, 1387,
    1448, 1512, 1579, 1649, 1722, 1799, 1878, 1962, 2048
  );

function FxI(n: LongInt): TFixed;
begin
  FxI := n shl FX_SHIFT;
end;

function FxPct(pct: LongInt): TFixed;
begin
  if pct >= 0 then
    FxPct := (pct * FX_ONE + 50) div 100
  else
    FxPct := -((-pct * FX_ONE + 50) div 100);
end;

function FxPM(pm: LongInt): TFixed;
begin
  if pm >= 0 then
    FxPM := (pm * FX_ONE + 500) div 1000
  else
    FxPM := -((-pm * FX_ONE + 500) div 1000);
end;

function FxBP(bp: LongInt): TFixed;
begin
  if bp >= 0 then
    FxBP := (bp * FX_ONE + 5000) div 10000
  else
    FxBP := -((-bp * FX_ONE + 5000) div 10000);
end;

function FxFrac(num, den: LongInt): TFixed;
var
  neg: Boolean;
  q, r: LongInt;
begin
  if den = 0 then begin FxFrac := 0; Exit; end;
  neg := (num < 0) xor (den < 0);
  if num < 0 then num := -num;
  if den < 0 then den := -den;
  if num <= 2000000 then
    q := ((num shl FX_SHIFT) + (den shr 1)) div den
  else
  begin
    q := num div den;
    r := num mod den;
    q := (q shl FX_SHIFT) + (((r shl FX_SHIFT) + (den shr 1)) div den);
  end;
  if neg then FxFrac := -q else FxFrac := q;
end;

function FxRound(x: TFixed): LongInt;
begin
  if x >= 0 then FxRound := (x + FX_HALF) shr FX_SHIFT
  else FxRound := -((-x + FX_HALF) shr FX_SHIFT);
end;

function FxTrunc(x: TFixed): LongInt;
begin
  if x >= 0 then FxTrunc := x shr FX_SHIFT
  else FxTrunc := -((-x) shr FX_SHIFT);
end;

function FxAbs(x: TFixed): TFixed;
begin
  if x < 0 then FxAbs := -x else FxAbs := x;
end;

function FxMin(a, b: TFixed): TFixed;
begin
  if a < b then FxMin := a else FxMin := b;
end;

function FxMax(a, b: TFixed): TFixed;
begin
  if a > b then FxMax := a else FxMax := b;
end;

function FxClamp(x, lo, hi: TFixed): TFixed;
begin
  if x < lo then FxClamp := lo
  else if x > hi then FxClamp := hi
  else FxClamp := x;
end;

function FxMul(a, b: TFixed): TFixed;
var
  neg: Boolean;
  ah, al, bh, bl, res: LongInt;
begin
  if (a = 0) or (b = 0) then begin FxMul := 0; Exit; end;
  neg := (a < 0) xor (b < 0);
  if a < 0 then a := -a;
  if b < 0 then b := -b;
  { Fast path when direct 32-bit product cannot overflow (|a|,|b| < 46340 ~ 45.2) }
  if (a < 46340) and (b < 46340) then
    res := (a * b + FX_HALF) shr FX_SHIFT
  else
  begin
    ah := a shr FX_SHIFT; al := a and FX_MASK;
    bh := b shr FX_SHIFT; bl := b and FX_MASK;
    res := ((ah * bh) shl FX_SHIFT) + ah * bl + al * bh + ((al * bl + FX_HALF) shr FX_SHIFT);
  end;
  if neg then FxMul := -res else FxMul := res;
end;

function FxDiv(a, b: TFixed): TFixed;
var
  neg: Boolean;
  q, r, res: LongInt;
begin
  if (a = 0) or (b = 0) then begin FxDiv := 0; Exit; end;
  neg := (a < 0) xor (b < 0);
  if a < 0 then a := -a;
  if b < 0 then b := -b;
  if a <= 2000000 then
    res := ((a shl FX_SHIFT) + (b shr 1)) div b
  else
  begin
    q := a div b;
    r := a mod b;
    if r <= 2000000 then
      res := (q shl FX_SHIFT) + (((r shl FX_SHIFT) + (b shr 1)) div b)
    else
      res := (q shl FX_SHIFT) + ((r div (b shr 5)) shl 5);
  end;
  if neg then FxDiv := -res else FxDiv := res;
end;

function FxMulI(a: TFixed; n: LongInt): TFixed;
begin
  FxMulI := a * n;
end;

function FxDivI(a: TFixed; n: LongInt): TFixed;
begin
  if n = 0 then FxDivI := 0
  else FxDivI := a div n;
end;

function FxMulFrac(a: TFixed; num, den: LongInt): TFixed;
var
  neg: Boolean;
  q, r, res: LongInt;
begin
  if (a = 0) or (num = 0) or (den = 0) then begin FxMulFrac := 0; Exit; end;
  neg := (a < 0) xor (num < 0) xor (den < 0);
  if a < 0 then a := -a;
  if num < 0 then num := -num;
  if den < 0 then den := -den;
  if (a < 2000000) and (num < 1000) then
    res := (a * num + (den shr 1)) div den
  else
  begin
    q := a div den;
    r := a mod den;
    res := q * num + ((r * num + (den shr 1)) div den);
  end;
  if neg then FxMulFrac := -res else FxMulFrac := res;
end;

function FxSqrt(x: TFixed): TFixed;
var
  g, ng, target: LongInt;
  i: Integer;
begin
  if x <= 0 then begin FxSqrt := 0; Exit; end;
  { Compute integer sqrt(x * 1024): if x <= 2000000, target = x shl 10 }
  if x <= 2000000 then
  begin
    target := x shl FX_SHIFT;
    g := x;
    if g < FX_ONE then g := FX_ONE;
    for i := 1 to 7 do
    begin
      if g <= 0 then g := 1;
      ng := (g + (target div g)) shr 1;
      if Abs(ng - g) <= 1 then begin g := ng; Break; end;
      g := ng;
    end;
    FxSqrt := g;
  end
  else
  begin
    { Scale down by 4 (sqrt scales by 2) }
    FxSqrt := FxSqrt(x shr 2) shl 1;
  end;
end;

function FxLog2(x: TFixed): TFixed;
var
  k, m, idx, rem, lo, hi: LongInt;
begin
  if x <= 0 then begin FxLog2 := -FxI(16); Exit; end;
  k := 0;
  m := x;
  while m >= 2048 do begin m := m shr 1; Inc(k); end;
  while m < 1024 do begin m := m shl 1; Dec(k); end;
  { m is in 1024..2047; top 4 bits of (m - 1024) index LUT }
  rem := m - 1024;
  idx := rem shr 6;
  rem := rem and 63;
  lo := Log2LUT[idx];
  hi := Log2LUT[idx + 1];
  FxLog2 := (k shl FX_SHIFT) + lo + (((hi - lo) * rem) shr 6);
end;

function FxExp2(p: TFixed): TFixed;
var
  ip, fp, idx, rem, lo, hi, v: LongInt;
begin
  if p >= FxI(19) then begin FxExp2 := FxI(524287); Exit; end;
  if p <= -FxI(12) then begin FxExp2 := 0; Exit; end;
  if p >= 0 then
  begin
    ip := p shr FX_SHIFT;
    fp := p and FX_MASK;
  end
  else
  begin
    ip := -((-p + FX_MASK) shr FX_SHIFT);
    fp := p - (ip shl FX_SHIFT);
  end;
  idx := fp shr 6;
  rem := fp and 63;
  lo := Exp2LUT[idx];
  hi := Exp2LUT[idx + 1];
  v := lo + (((hi - lo) * rem) shr 6);
  if ip > 0 then FxExp2 := v shl ip
  else if ip < 0 then FxExp2 := v shr (-ip)
  else FxExp2 := v;
end;

function FxPow(base, expFx: TFixed): TFixed;
begin
  if base <= 0 then
  begin
    if expFx = 0 then FxPow := FX_ONE else FxPow := 0;
    Exit;
  end;
  if expFx = 0 then begin FxPow := FX_ONE; Exit; end;
  if expFx = FX_ONE then begin FxPow := base; Exit; end;
  FxPow := FxExp2(FxMul(FxLog2(base), expFx));
end;

function FxRound1(x: TFixed): TFixed;
var
  tenths: LongInt;
begin
  if x >= 0 then
    tenths := (x * 10 + FX_HALF) shr FX_SHIFT
  else
    tenths := -((-x * 10 + FX_HALF) shr FX_SHIFT);
  FxRound1 := FxFrac(tenths, 10);
end;

function FmtFx0(v: TFixed): TFxStr;
var
  s: TFxStr;
begin
  Str(FxRound(v), s);
  FmtFx0 := s;
end;

function FmtFx1(v: TFixed): TFxStr;
var
  neg: Boolean;
  tenths, w, d: LongInt;
  sw, sd: TFxStr;
begin
  neg := v < 0;
  if neg then v := -v;
  tenths := (v * 10 + FX_HALF) shr FX_SHIFT;
  if tenths = 0 then neg := False;
  w := tenths div 10;
  d := tenths mod 10;
  Str(w, sw);
  Str(d, sd);
  if neg then FmtFx1 := '-' + sw + '.' + sd
  else FmtFx1 := sw + '.' + sd;
end;

function FmtFx2(v: TFixed): TFxStr;
var
  neg: Boolean;
  hund, w, d: LongInt;
  sw, sd: TFxStr;
begin
  neg := v < 0;
  if neg then v := -v;
  hund := (v * 100 + FX_HALF) shr FX_SHIFT;
  if hund = 0 then neg := False;
  w := hund div 100;
  d := hund mod 100;
  Str(w, sw);
  Str(d, sd);
  if d < 10 then sd := '0' + sd;
  if neg then FmtFx2 := '-' + sw + '.' + sd
  else FmtFx2 := sw + '.' + sd;
end;

function FmtSignedFx1(v: TFixed): TFxStr;
var
  s: TFxStr;
begin
  s := FmtFx1(v);
  if (v >= 0) and (s[1] <> '-') then FmtSignedFx1 := '+' + s
  else FmtSignedFx1 := s;
end;

function FmtPopK(k: TFixed): TFxStr;
begin
  if k >= FxI(1000) then
    FmtPopK := FmtFx2(FxDivI(k, 1000)) + 'M'
  else
    FmtPopK := FmtFx0(k) + 'k';
end;

function ParseFixed(const s: string; var outVal: TFixed): Boolean;
var
  i, len: Integer;
  neg: Boolean;
  intP, fracP, fracDen: LongInt;
  hasDigit: Boolean;
begin
  ParseFixed := False;
  i := 1; len := Length(s);
  while (i <= len) and (s[i] <= ' ') do Inc(i);
  while (len >= i) and (s[len] <= ' ') do Dec(len);
  if i > len then Exit;
  neg := False;
  if s[i] = '-' then begin neg := True; Inc(i); end
  else if s[i] = '+' then Inc(i);
  intP := 0; fracP := 0; fracDen := 1;
  hasDigit := False;
  while (i <= len) and (s[i] >= '0') and (s[i] <= '9') do
  begin
    hasDigit := True;
    if intP < 1000000 then intP := intP * 10 + (Ord(s[i]) - Ord('0'));
    Inc(i);
  end;
  if (i <= len) and (s[i] = '.') then
  begin
    Inc(i);
    while (i <= len) and (s[i] >= '0') and (s[i] <= '9') do
    begin
      hasDigit := True;
      if fracDen < 1000 then
      begin
        fracP := fracP * 10 + (Ord(s[i]) - Ord('0'));
        fracDen := fracDen * 10;
      end;
      Inc(i);
    end;
  end;
  if (not hasDigit) or (i <= len) then Exit;
  outVal := FxI(intP) + FxFrac(fracP, fracDen);
  if neg then outVal := -outVal;
  ParseFixed := True;
end;

end.
