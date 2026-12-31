{$I KDefs.inc}
{$IFNDEF FPC}{$O-}{$ENDIF}
unit KCore;

interface

uses KFixed;

var
  gVerbose: Boolean;

type
  TShortStr = string[20];
  TNameStr  = string[40];
  TMidStr   = string[80];
  TLineStr  = string[140];

  { Compact 32-bit xorshift* PRNG: pure integer, fast on 8088/8086 }
  TRNG = object
    State: LongInt;
    procedure Seed(s: LongInt);
    function NextRaw: LongInt;
    function IntN(n: LongInt): LongInt;
    function Range(lo, hi: LongInt): LongInt;
    function Fx01: TFixed;
    function UniformFx(lo, hi: TFixed): TFixed;
    function WeightedIdxFx(const weights: array of TFixed; count: Integer): Integer;
  end;

{ Integer math helpers }
function MinI(a, b: Integer): Integer;
function MaxI(a, b: Integer): Integer;
function ClampI(x, lo, hi: Integer): Integer;
function MinL(a, b: LongInt): LongInt;
function MaxL(a, b: LongInt): LongInt;
function ClampL(x, lo, hi: LongInt): LongInt;

{ String & formatting helpers }
function FmtInt(v: LongInt): TShortStr;
function FmtSigned(v: LongInt): TShortStr;
function FmtComma(v: LongInt): TShortStr;
function UpperStr(const s: string): string;
function LowerStr(const s: string): string;
function TrimStr(const s: string): string;
function PadR(const s: string; w: Integer): string;
function PadL(const s: string; w: Integer): string;
function RepCh(ch: Char; n: Integer): string;
function Pluralize(n: LongInt; const sing, plur: string): string;
function ParseLong(const s: string; var outVal: LongInt): Boolean;
function ToInt(v: LongInt): Integer;                 { nearest Integer; never wraps round }
function FitStr(const s: string; n: Integer): string; { cuts at a word, marking the cut }

implementation

procedure TRNG.Seed(s: LongInt);
begin
  State := s xor LongInt($9E3779B9);
  if State = 0 then State := LongInt($12345678);
end;

function TRNG.NextRaw: LongInt;
var
  x: LongInt;
begin
  x := State;
  x := x xor (x shl 13);
  x := x xor ((x shr 17) and $00007FFF);
  x := x xor (x shl 5);
  if x = 0 then x := LongInt($2468ACE1);
  State := x;
  NextRaw := (x xor ((x shr 11) and $001FFFFF)) and $7FFFFFFF;
end;

function TRNG.IntN(n: LongInt): LongInt;
begin
  if n <= 1 then IntN := 0
  else IntN := NextRaw mod n;
end;

function TRNG.Range(lo, hi: LongInt): LongInt;
begin
  if hi <= lo then Range := lo
  else Range := lo + IntN(hi - lo + 1);
end;

function TRNG.Fx01: TFixed;
begin
  { Uniform in [0 .. FX_ONE-1] }
  Fx01 := NextRaw and FX_MASK;
end;

function TRNG.UniformFx(lo, hi: TFixed): TFixed;
begin
  UniformFx := lo + FxMul(Fx01, hi - lo);
end;

function TRNG.WeightedIdxFx(const weights: array of TFixed; count: Integer): Integer;
var
  total, target, acc: TFixed;
  i: Integer;
begin
  if count <= 0 then begin WeightedIdxFx := -1; Exit; end;
  total := 0;
  for i := 0 to count - 1 do
    if weights[i] > 0 then total := total + weights[i];
  if total <= 0 then begin WeightedIdxFx := 0; Exit; end;
  target := FxMul(Fx01, total);
  acc := 0;
  for i := 0 to count - 1 do
  begin
    if weights[i] > 0 then acc := acc + weights[i];
    if target < acc then begin WeightedIdxFx := i; Exit; end;
  end;
  WeightedIdxFx := count - 1;
end;

function MinI(a, b: Integer): Integer;
begin
  if a < b then MinI := a else MinI := b;
end;

function MaxI(a, b: Integer): Integer;
begin
  if a > b then MaxI := a else MaxI := b;
end;

function ClampI(x, lo, hi: Integer): Integer;
begin
  if x < lo then ClampI := lo
  else if x > hi then ClampI := hi
  else ClampI := x;
end;

function MinL(a, b: LongInt): LongInt;
begin
  if a < b then MinL := a else MinL := b;
end;

function MaxL(a, b: LongInt): LongInt;
begin
  if a > b then MaxL := a else MaxL := b;
end;

function ClampL(x, lo, hi: LongInt): LongInt;
begin
  if x < lo then ClampL := lo
  else if x > hi then ClampL := hi
  else ClampL := x;
end;

function FmtInt(v: LongInt): TShortStr;
var
  s: TShortStr;
begin
  Str(v, s);
  FmtInt := s;
end;

function FmtSigned(v: LongInt): TShortStr;
var
  s: TShortStr;
begin
  Str(v, s);
  if v >= 0 then FmtSigned := '+' + s
  else FmtSigned := s;
end;

function FmtComma(v: LongInt): TShortStr;
var
  s, res: TShortStr;
  neg: Boolean;
  i, cnt: Integer;
begin
  neg := v < 0;
  if neg then v := -v;
  Str(v, s);
  res := '';
  cnt := 0;
  for i := Length(s) downto 1 do
  begin
    if (cnt > 0) and ((cnt mod 3) = 0) then res := ',' + res;
    res := s[i] + res;
    Inc(cnt);
  end;
  if neg then res := '-' + res;
  FmtComma := res;
end;

function UpperStr(const s: string): string;
var
  r: string;
  i: Integer;
begin
  r := s;
  for i := 1 to Length(r) do r[i] := UpCase(r[i]);
  UpperStr := r;
end;

function LowerStr(const s: string): string;
var
  r: string;
  i: Integer;
begin
  r := s;
  for i := 1 to Length(r) do
    if (r[i] >= 'A') and (r[i] <= 'Z') then
      r[i] := Chr(Ord(r[i]) + 32);
  LowerStr := r;
end;

function TrimStr(const s: string): string;
var
  a, b: Integer;
begin
  a := 1; b := Length(s);
  while (a <= b) and (s[a] <= ' ') do Inc(a);
  while (b >= a) and (s[b] <= ' ') do Dec(b);
  if a > b then TrimStr := ''
  else TrimStr := Copy(s, a, b - a + 1);
end;

function PadR(const s: string; w: Integer): string;
var
  r: string;
begin
  r := s;
  while Length(r) < w do r := r + ' ';
  PadR := r;
end;

function PadL(const s: string; w: Integer): string;
var
  r: string;
begin
  r := s;
  while Length(r) < w do r := ' ' + r;
  PadL := r;
end;

function RepCh(ch: Char; n: Integer): string;
var
  r: string;
begin
  if n < 0 then n := 0;
  if n > 255 then n := 255;
  r[0] := Chr(n);
  if n > 0 then FillChar(r[1], n, ch);
  RepCh := r;
end;

function Pluralize(n: LongInt; const sing, plur: string): string;
begin
  if n = 1 then Pluralize := FmtComma(n) + ' ' + sing
  else Pluralize := FmtComma(n) + ' ' + plur;
end;

function ParseLong(const s: string; var outVal: LongInt): Boolean;
var
  t: string;
  v: LongInt;
  code: Integer;
begin
  t := TrimStr(s);
  if Length(t) = 0 then begin ParseLong := False; Exit; end;
  Val(t, v, code);
  if code <> 0 then ParseLong := False
  else begin outVal := v; ParseLong := True; end;
end;

function ToInt(v: LongInt): Integer;
begin
  ToInt := Integer(ClampL(v, -32767, 32767));
end;

function FitStr(const s: string; n: Integer): string;
var
  i: Integer;
begin
  if Length(s) <= n then begin FitStr := s; Exit; end;
  i := n - 2;
  while (i > n div 2) and (s[i] <> ' ') do Dec(i);
  while (i > 1) and (s[i] in [' ', ',', '|', '(', '-']) do Dec(i);
  FitStr := Copy(s, 1, i) + '...';
end;

begin
  gVerbose := True;
end.
