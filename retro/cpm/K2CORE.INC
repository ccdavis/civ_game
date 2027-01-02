{ K2CORE.INC -- Resident Math, Formatting, Terminal, Prose & Core Simulation Queries }

function ClampI(v, lo, hi: Integer): Integer;
begin
  if v < lo then ClampI := lo
  else if v > hi then ClampI := hi
  else ClampI := v;
end;

function MulDiv(a, b, c: Integer): Integer;
var
  r: Real;
begin
  if c = 0 then begin MulDiv := 0; Exit; end;
  r := (1.0 * a) * (1.0 * b) / (1.0 * c);
  if r > 32000.0 then MulDiv := 32000
  else if r < -32000.0 then MulDiv := -32000
  else MulDiv := Round(r);
end;

function RngNext: Integer;
var
  r, q: Real;
begin
  if gW.Rng < 1.0 then gW.Rng := 12345.0;
  r := gW.Rng * 16807.0;
  q := Int(r / 2147483647.0);
  gW.Rng := r - q * 2147483647.0;
  if gW.Rng < 1.0 then gW.Rng := 1.0;
  RngNext := Trunc(gW.Rng - Int(gW.Rng / 30000.0) * 30000.0);
end;

function RngRange(lo, hi: Integer): Integer;
begin
  if hi <= lo then RngRange := lo
  else RngRange := lo + (RngNext mod (hi - lo + 1));
end;

{ ---- Formatting & String Helpers ---- }

function FmtInt(v: Integer): Str12;
var
  s: Str12;
begin
  Str(v, s);
  FmtInt := s;
end;

function FmtComma(v: Integer): Str12;
var
  s, r: Str12;
  neg: Boolean;
  i, cnt: Integer;
begin
  neg := v < 0;
  if neg then v := -v;
  Str(v, s);
  r := '';
  cnt := 0;
  for i := Length(s) downto 1 do
  begin
    if (cnt > 0) and ((cnt mod 3) = 0) then r := ',' + r;
    r := s[i] + r;
    cnt := cnt + 1;
  end;
  if neg then r := '-' + r;
  FmtComma := r;
end;

function FmtFx0(fx: Integer): Str12;
begin
  if fx >= 0 then FmtFx0 := FmtInt((fx + 5) div 10)
  else FmtFx0 := '-' + FmtInt((-fx + 5) div 10);
end;

function FmtFx1(fx: Integer): Str12;
var
  neg: Boolean;
  w, d: Integer;
  s1, s2: Str12;
begin
  neg := fx < 0;
  if neg then fx := -fx;
  w := fx div 10;
  d := fx mod 10;
  Str(w, s1);
  Str(d, s2);
  if neg then FmtFx1 := '-' + s1 + '.' + s2
  else FmtFx1 := s1 + '.' + s2;
end;

function FmtSFx1(fx: Integer): Str12;
begin
  if fx >= 0 then FmtSFx1 := '+' + FmtFx1(fx)
  else FmtSFx1 := FmtFx1(fx);
end;

function FmtSgn(v: Integer): Str12;
begin
  if v >= 0 then FmtSgn := '+' + FmtInt(v)
  else FmtSgn := FmtInt(v);
end;

function FmtPop(pop10: Integer): Str12;
var
  m, frac: Integer;
  sm, sf: Str12;
begin
  if pop10 < 100 then FmtPop := FmtInt(pop10 * 10) + 'k'
  else
  begin
    m := pop10 div 100;
    frac := pop10 mod 100;
    Str(m, sm);
    Str(frac, sf);
    if frac < 10 then sf := '0' + sf;
    FmtPop := sm + '.' + sf + 'M';
  end;
end;

function PadR(s: Str36; w: Integer): Str36;
begin
  if Length(s) > w then s := Copy(s, 1, w);
  while Length(s) < w do s := s + ' ';
  PadR := s;
end;

function PadL(s: Str16; w: Integer): Str16;
begin
  while Length(s) < w do s := ' ' + s;
  PadL := s;
end;

function TrimStr(s: Str80): Str80;
var
  i, j: Integer;
  done: Boolean;
begin
  i := 1;
  done := False;
  while (i <= Length(s)) and (not done) do
  begin
    if (s[i] = ' ') or (s[i] = #9) then i := i + 1
    else done := True;
  end;
  j := Length(s);
  done := False;
  while (j >= i) and (not done) do
  begin
    if (s[j] = ' ') or (s[j] = #9) or (s[j] = #13) then j := j - 1
    else done := True;
  end;
  if j < i then TrimStr := ''
  else TrimStr := Copy(s, i, j - i + 1);
end;

function LowerStr(s: Str80): Str80;
var
  i: Integer;
begin
  for i := 1 to Length(s) do
    if (s[i] >= 'A') and (s[i] <= 'Z') then
      s[i] := Chr(Ord(s[i]) + 32);
  LowerStr := s;
end;

function UpperStr(s: Str80): Str80;
var
  i: Integer;
begin
  for i := 1 to Length(s) do
    if (s[i] >= 'a') and (s[i] <= 'z') then
      s[i] := Chr(Ord(s[i]) - 32);
  UpperStr := s;
end;

function ParseInt(s: Str80; var outV: Integer): Boolean;
var
  i, v: Integer;
  neg, ok, done: Boolean;
begin
  s := TrimStr(s);
  ParseInt := False;
  if Length(s) = 0 then Exit;
  i := 1;
  neg := False;
  if s[1] = '-' then begin neg := True; i := 2; end
  else if s[1] = '+' then i := 2;
  if i > Length(s) then Exit;
  v := 0;
  ok := False;
  done := False;
  while (i <= Length(s)) and (not done) do
  begin
    if (s[i] >= '0') and (s[i] <= '9') then
    begin
      if v < 3200 then v := v * 10 + (Ord(s[i]) - Ord('0'));
      ok := True;
      i := i + 1;
    end
    else done := True;
  end;
  if not ok then Exit;
  if neg then v := -v;
  outV := v;
  ParseInt := True;
end;

function BoolOnOff(b: Boolean): Str8;
begin
  if b then BoolOnOff := 'On' else BoolOnOff := 'Off';
end;

{ ---- External Disk Prose Reader (KALYRIA.STR, 0 bytes TPA!) ---- }

procedure OpenProseFile;
begin
  gHasProse := False;
  Assign(gProseF, 'KALYRIA.STR');
  {$I-} Reset(gProseF); {$I+}
  if IOResult = 0 then gHasProse := True;
end;

procedure CloseProseFile;
begin
  if gHasProse then
  begin
    {$I-} Close(gProseF); {$I+}
    if IOResult = 0 then;
    gHasProse := False;
  end;
end;

function LoadProse(idx: Integer): Str76;
var
  buf: array[0..127] of Byte;
  s: Str76;
  n: Byte;
begin
  s := '';
  if gHasProse and (idx >= 0) and (idx < STR_REC_COUNT) then
  begin
    {$I-}
    Seek(gProseF, idx);
    BlockRead(gProseF, buf, 1);
    {$I+}
    if IOResult = 0 then
    begin
      n := buf[0];
      if n > 76 then n := 76;
      buf[0] := n;
      Move(buf, s, n + 1);
    end;
  end;
  LoadProse := s;
end;

{ ---- Universal CP/M Terminal & Pager ---- }

procedure TermClear;
begin
  if gTermMode = 1 then Write(#27'[2J'#27'[H')
  else if gTermMode = 2 then Write(#26)
  else if gTermMode = 3 then Write(#27'H'#27'J')
  else WriteLn;
  gPageLines := 0;
end;

procedure Hr(ch: Char; n: Integer);
var
  i: Integer;
begin
  for i := 1 to n do Write(ch);
  WriteLn;
end;

procedure PressEnter(msg: Str64);
var
  s: Str80;
begin
  Write('  ', msg, ' ');
  ReadLn(s);
  gPageLines := 0;
end;

procedure PagerReset;
begin
  gPageLines := 0;
end;

procedure PagerLn(s: Str80);
begin
  WriteLn(s);
  gPageLines := gPageLines + 1;
  if gPaging and (gPageLines >= 20) then
    PressEnter('-- More (Enter) --');
end;

function AskLine(prompt: Str64): Str80;
var
  s: Str80;
begin
  Write('  ', prompt);
  ReadLn(s);
  gPageLines := 0;
  AskLine := TrimStr(s);
end;

function AskChoice(prompt: Str64): Char;
var
  s: Str80;
begin
  s := LowerStr(AskLine(prompt));
  if Length(s) = 0 then AskChoice := #13
  else AskChoice := s[1];
end;

function AskYesNo(prompt: Str64; defYes: Boolean): Boolean;
var
  ch: Char;
begin
  ch := AskChoice(prompt);
  if ch = #13 then AskYesNo := defYes
  else AskYesNo := (ch = 'y');
end;

function AskNum(prompt: Str64; var val: Integer): Boolean;
var
  s: Str80;
begin
  s := AskLine(prompt);
  if Length(s) = 0 then AskNum := False
  else AskNum := ParseInt(s, val);
end;

procedure ShowTopBar(inGame: Boolean);
var
  p: Byte;
begin
  Hr('=', 78);
  if not inGame then
    WriteLn('  KALYRIA: CHRONICLES OF THE LONG DESCENT  (CP/M-80 Z80 Edition)')
  else
  begin
    p := gW.PlayerId;
    Write('  YR ', gW.Year, ' | ', NatShort[p],
          ' | Gold:', FmtFx0(gW.Nat[p].Treasury),
          ' Grn:', FmtFx0(gW.Nat[p].Grain), 'k',
          ' Arm:', FmtComma(gW.Nat[p].Troops),
          ' Stb:', FmtFx0(gW.Nat[p].Stability),
          ' Prv:', gW.Nat[p].Provinces);
    if not gW.Nat[p].RulerInCap then Write(' [AWAY]');
    WriteLn;
  end;
  Hr('=', 78);
end;

procedure ChronLogReset;
var
  f: File;
begin
  Assign(f, 'KALYRIA.CHR');
  {$I-} Rewrite(f); {$I+}
  if IOResult = 0 then
  begin
    {$I-} Close(f); {$I+}
    if IOResult = 0 then ;
  end;
end;

procedure ChronLogAppendRaw(line: Str64);
var
  f: File;
  rec: array[0..127] of Byte;
  ok: Boolean;
begin
  Assign(f, 'KALYRIA.CHR');
  {$I-} Reset(f); {$I+}
  ok := (IOResult = 0);
  if not ok then
  begin
    {$I-} Rewrite(f); {$I+}
    ok := (IOResult = 0);
  end;
  if ok then
  begin
    FillChar(rec, 128, 0);
    Move(line, rec, SizeOf(line));
    {$I-} Seek(f, FileSize(f)); BlockWrite(f, rec, 1); Close(f); {$I+}
    if IOResult = 0 then ;
  end;
end;

function ChronLogCopy(srcFn, dstFn: Str16): Boolean;
var
  sf, df: File;
  rec: array[0..127] of Byte;
  n, i: Integer;
begin
  ChronLogCopy := False;
  Assign(sf, srcFn);
  {$I-} Reset(sf); {$I+}
  if IOResult <> 0 then Exit;
  Assign(df, dstFn);
  {$I-} Rewrite(df); {$I+}
  if IOResult <> 0 then
  begin
    {$I-} Close(sf); {$I+} if IOResult = 0 then ;
    Exit;
  end;
  n := FileSize(sf);
  for i := 0 to n - 1 do
  begin
    {$I-} BlockRead(sf, rec, 1); BlockWrite(df, rec, 1); {$I+}
    if IOResult <> 0 then ;
  end;
  {$I-} Close(df); Close(sf); {$I+}
  if IOResult = 0 then ;
  ChronLogCopy := True;
end;

function ChronLogCount: Integer;
var
  f: File;
begin
  ChronLogCount := 0;
  Assign(f, 'KALYRIA.CHR');
  {$I-} Reset(f); {$I+}
  if IOResult <> 0 then Exit;
  ChronLogCount := FileSize(f);
  {$I-} Close(f); {$I+}
  if IOResult = 0 then ;
end;

function ChronLogRead(idx: Integer): Str64;
var
  f: File;
  rec: array[0..127] of Byte;
  s: Str64;
begin
  s := '';
  Assign(f, 'KALYRIA.CHR');
  {$I-} Reset(f); {$I+}
  if IOResult = 0 then
  begin
    if (idx >= 0) and (idx < FileSize(f)) then
    begin
      {$I-} Seek(f, idx); BlockRead(f, rec, 1); {$I+}
      if IOResult = 0 then Move(rec, s, SizeOf(s));
    end;
    {$I-} Close(f); {$I+}
    if IOResult = 0 then ;
  end;
  ChronLogRead := s;
end;

procedure AddChron(txt: Str64);
var
  slot: Byte;
  line: Str64;
begin
  line := 'Yr ' + FmtInt(gW.Year) + ': ' + txt;
  slot := (gW.ChronHead + gW.ChronCnt) mod MAX_CHRON;
  if gW.ChronCnt < MAX_CHRON then gW.ChronCnt := gW.ChronCnt + 1
  else gW.ChronHead := (gW.ChronHead + 1) mod MAX_CHRON;
  gW.Chron[slot] := line;
  ChronLogAppendRaw(line);
end;

procedure AddNote(s: Str64);
begin
  if gYSum.NoteCnt < MAX_NOTES then
  begin
    gYSum.Notes[gYSum.NoteCnt] := s;
    gYSum.NoteCnt := gYSum.NoteCnt + 1;
  end;
end;

procedure AddNews(s: Str64);
begin
  if gYSum.NewsCnt < MAX_NEWS then
  begin
    gYSum.News[gYSum.NewsCnt] := s;
    gYSum.NewsCnt := gYSum.NewsCnt + 1;
  end;
end;

procedure AddDepNote(s: Str64);
begin
  if gW.DepLetCnt < MAX_DEPL then
  begin
    gW.DepLet[gW.DepLetCnt] := s;
    gW.DepLetCnt := gW.DepLetCnt + 1;
  end;
end;

{ ---- Shared Simulation Queries ---- }

function BitMask(b: Byte): Byte;
begin
  BitMask := 1 shl b;
end;

function AtWar(a, b: Byte): Boolean;
begin
  AtWar := (gW.AtWarM[a] and BitMask(b)) <> 0;
end;

function AnyWar(a: Byte): Boolean;
begin
  AnyWar := gW.AtWarM[a] <> 0;
end;

function IsAllied(a, b: Byte): Boolean;
begin
  IsAllied := (gW.AlliedM[a] and BitMask(b)) <> 0;
end;

function HasTrade(a, b: Byte): Boolean;
begin
  HasTrade := (gW.TradeM[a] and BitMask(b)) <> 0;
end;

function WarCount(a: Byte): Byte;
var
  i, c: Byte;
begin
  c := 0;
  for i := 0 to NAT_COUNT - 1 do
    if AtWar(a, i) then c := c + 1;
  WarCount := c;
end;

function TradeCount(a: Byte): Byte;
var
  i, c: Byte;
begin
  c := 0;
  for i := 0 to NAT_COUNT - 1 do
    if HasTrade(a, i) then c := c + 1;
  TradeCount := c;
end;

function HasTimber(nid: Byte): Boolean;
begin
  HasTimber := ((gW.Nat[nid].EndowMask and ENDOW_TIMBER) <> 0) or
               (gW.Nat[nid].Forests >= 480) or
               ((gW.TradeImp[nid] and ENDOW_TIMBER) <> 0);
end;

function HasOre(nid: Byte): Boolean;
begin
  HasOre := ((gW.Nat[nid].EndowMask and ENDOW_ORE) <> 0) or
            (gW.Nat[nid].Mines >= 520) or
            ((gW.TradeImp[nid] and ENDOW_ORE) <> 0);
end;

function HomeTroops(nid: Byte): Integer;
var
  i: Byte;
  ab, h: Integer;
begin
  ab := 0;
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active and (gW.Camps[i].Attacker = nid) then
      ab := ab + gW.Camps[i].Troops;
  h := gW.Nat[nid].Troops - ab;
  if h < 0 then HomeTroops := 0 else HomeTroops := h;
end;

function HomeFleet(nid: Byte): Integer;
var
  i: Byte;
  ab, h: Integer;
begin
  ab := 0;
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active and (gW.Camps[i].Attacker = nid) then
      ab := ab + gW.Camps[i].Fleet;
  h := gW.Nat[nid].Fleet - ab;
  if h < 0 then HomeFleet := 0 else HomeFleet := h;
end;

function MaxLevy(nid: Byte): Integer;
var
  b: Integer;
begin
  b := MulDiv(gW.Nat[nid].Smallhold * 130 + gW.Nat[nid].Estates * 65, 1, 1);
  if b < 1000 then b := MulDiv(gW.Nat[nid].TotalPop, 95, 1);
  if gW.Nat[nid].Doctrine = 3 then b := MulDiv(b, 5, 4);
  if gW.Nat[nid].Doctrine = 2 then b := MulDiv(b, 4, 5);
  MaxLevy := ClampI(b, 1000, 29000);
end;

procedure PickTransit(atk, tgt, obj: Byte; var tr: Byte; var dist: Byte);
begin
  dist := DistMap[atk, tgt];
  if obj = OBJ_NAVAL_RAID then
  begin
    tr := NAT_NONE;
    dist := 1;
    Exit;
  end;
  tr := TransitMap[atk, tgt];
  if (tr <> NAT_NONE) and (not gW.Nat[tr].Alive) then tr := NAT_NONE;
end;

function GrainPrice(nid: Byte): Integer;
var
  p: Integer;
begin
  p := 18;
  if gW.Nat[nid].LastWea = WEA_DRY then p := p + 5
  else if gW.Nat[nid].LastWea = WEA_DROUGHT then p := p + 12
  else if gW.Nat[nid].LastWea = WEA_FLOODS then p := p + 7;
  if gW.Nat[nid].Grain < 500 then p := p + 6;
  if gW.Nat[nid].Grain > 1800 then p := p - 3;
  GrainPrice := ClampI(p, 10, 48);
end;

function GranaryCost(nid: Byte): Integer;
begin
  if HasTimber(nid) then GranaryCost := 450
  else GranaryCost := 600;
end;

function RepairsCost(nid: Byte): Integer;
begin
  RepairsCost := ClampI(250 + (gW.Nat[nid].Capital div 5), 250, 700);
end;

function TempleCost(nid: Byte): Integer;
var
  c: Integer;
begin
  c := 750 + gW.Nat[nid].GreatTemp * 200;
  if not HasTimber(nid) then c := c + 150;
  TempleCost := c;
end;

function PatronCost(nid: Byte): Integer;
begin
  if gW.Nat[nid].TechPat = 0 then PatronCost := 100
  else if gW.Nat[nid].TechPat = 1 then PatronCost := 300
  else PatronCost := 650;
end;

function WeaEff(nid: Byte): Integer;
var
  w, m, damp: Integer;
begin
  w := gW.Nat[nid].LastWea;
  if w > 5 then w := 1;
  m := WeaMult[w];
  { Canals dampen drought & flood swings }
  if m < 100 then
  begin
    damp := MulDiv(100 - m, gW.Nat[nid].Works[1], 2400);
    m := m + damp;
  end;
  WeaEff := ClampI(m, 55, 125);
end;

procedure CalcMountedUpkeep(nid: Byte; var coin, grain, greerM: Integer);
begin
  coin   := MulDiv(gW.Nat[nid].FastCav, 18, 100) + gW.Nat[nid].Chariots * 15;
  grain  := MulDiv(gW.Nat[nid].FastCav, 22, 100) + gW.Nat[nid].Chariots * 12;
  greerM := MulDiv(gW.Nat[nid].FastCav, 14, 100) + gW.Nat[nid].Chariots * 10;
end;

procedure CalcCampUpkeep(nid: Byte; var coin, grain: Integer);
var
  i: Byte;
  dm, cm, gm: Integer;
begin
  coin := 0; grain := 0;
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active and (gW.Camps[i].Attacker = nid) then
    begin
      if gW.Camps[i].DistYrs >= 2 then dm := 14 else dm := 10;
      if gW.Camps[i].SupMode = SUP_FORAGE then begin gm := 55; cm := 85; end
      else if gW.Camps[i].SupMode = SUP_TIGHT then begin gm := 72; cm := 88; end
      else begin gm := 100; cm := 100; end;
      grain := grain + MulDiv(gW.Camps[i].Troops, MulDiv(dm, gm, 100), 140);
      coin  := coin + MulDiv(gW.Camps[i].Troops, MulDiv(dm, cm, 100), 460) +
               MulDiv(gW.Camps[i].Fleet, 25, 10);
    end;
end;

procedure CalcBlockade(nid: Byte; var b: TBlockInfo);
var
  i: Byte;
  myF, ef, sev: Integer;
begin
  b.Blockader := NAT_NONE;
  b.SevPct := 0;
  b.ShipsNeed := 0;
  if not gW.Nat[nid].Coastal then Exit;
  myF := HomeFleet(nid);
  for i := 0 to NAT_COUNT - 1 do
    if AtWar(nid, i) and gW.Nat[i].Alive then
    begin
      ef := HomeFleet(i);
      if ef > myF + 12 then
      begin
        sev := ClampI((ef - myF) * 2, 15, 85);
        if sev > b.SevPct then
        begin
          b.Blockader := i;
          b.SevPct := sev;
          b.ShipsNeed := MulDiv(ef, 8, 10);
        end;
      end;
    end;
end;

procedure CalcGreer(nid: Byte; var r: TGreerRep);
var
  avgW, depl, mc, mg, mm, cc, cg, dis, tr: Integer;
  blk: TBlockInfo;
begin
  avgW := (gW.Nat[nid].Works[0] + gW.Nat[nid].Works[1] +
           gW.Nat[nid].Works[2] + gW.Nat[nid].Works[3]) div 4;
  CalcMountedUpkeep(nid, mc, mg, mm);
  CalcCampUpkeep(nid, cc, cg);
  CalcBlockade(nid, blk);

  { War disruption reduces output when mobilized or fighting }
  dis := WarCount(nid) * 4 + (gW.Nat[nid].WarExh div 80);
  if gW.Nat[nid].Militia > 0 then dis := dis + 6;
  dis := ClampI(dis, 0, 28);
  r.WarDisPct := dis;
  r.AqCovPct := ClampI(MulDiv(gW.Nat[nid].Works[2], 120, gW.Nat[nid].TotalPop + 40), 15, 100);

  r.OutAgri  := MulDiv(gW.Nat[nid].TotalPop, gW.Nat[nid].Soil, 340) + gW.Nat[nid].TechLv[0] * 35;
  r.OutAgri  := MulDiv(r.OutAgri, WeaEff(nid), 100);
  r.OutCraft := MulDiv(gW.Nat[nid].Smallhold * 13 + gW.Nat[nid].Estates * 9 + gW.Nat[nid].Slaves * 7, 1, 10) +
                gW.Nat[nid].TechLv[1] * 30;
  r.OutCap   := MulDiv(avgW, 6, 10) + gW.Nat[nid].Provinces * 25;
  tr := gW.TradeFlow[nid];
  if tr = 0 then tr := TradeCount(nid) * 90 + (gW.Nat[nid].Works[3] div 12);
  if blk.SevPct > 0 then tr := MulDiv(tr, 100 - blk.SevPct, 100);
  r.OutTrade := tr;

  r.Prod := MulDiv(r.OutAgri + r.OutCraft + r.OutCap + r.OutTrade, 100 - dis, 100);

  depl := (3000 - (gW.Nat[nid].Soil + gW.Nat[nid].Forests + gW.Nat[nid].Mines)) div 10;
  if depl < 0 then depl := 0;
  r.DepPct := depl;

  r.MBase := MulDiv(gW.Nat[nid].Capital, 68, 100);
  r.MComp := MulDiv(gW.Nat[nid].Capital, gW.Nat[nid].Capital, 5600) + gW.Nat[nid].Provinces * 18;
  r.MMil  := (gW.Nat[nid].Troops div 45) + gW.Nat[nid].Fleet * 2 + (mm div 4) + (cc div 6);
  r.Maint := r.MBase + r.MComp + r.MMil + MulDiv(r.MBase, depl, 1000);
  r.Surplus := r.Prod - r.Maint;
end;

procedure CalcGrain(nid: Byte; var r: TGrainRep);
var
  h, mc, mg, mm, cc, cg, trG: Integer;
  blk: TBlockInfo;
begin
  CalcMountedUpkeep(nid, mc, mg, mm);
  CalcCampUpkeep(nid, cc, cg);
  CalcBlockade(nid, blk);

  h := MulDiv(gW.Nat[nid].Provinces * 420 + MulDiv(gW.Nat[nid].Works[1], 12, 10),
              gW.Nat[nid].Soil, 780);
  h := MulDiv(h, WeaEff(nid), 100) + gW.Nat[nid].TechLv[0] * 120;
  r.Harvest := h;
  trG := gW.TradeGrain[nid];
  if trG = 0 then
  begin
    trG := TradeCount(nid) * 75;
    if gW.Nat[nid].Coastal then trG := trG + (gW.Nat[nid].Works[3] div 12);
  end;
  if (blk.SevPct > 0) and (trG > 0) then
    trG := MulDiv(trG, 100 - blk.SevPct, 100);
  r.TradeIn := trG;
  r.Need := gW.Nat[nid].TotalPop * 11 + (gW.Nat[nid].Troops div 28) + (mg div 4) + (cg div 4);
  r.Net := r.Harvest + r.TradeIn - r.Need;
end;

procedure CancelCampsBetween(a, b: Byte);
var
  i: Byte;
begin
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active and
       (((gW.Camps[i].Attacker = a) and (gW.Camps[i].Defender = b)) or
        ((gW.Camps[i].Attacker = b) and (gW.Camps[i].Defender = a))) then
    begin
      gW.Camps[i].Active := False;
      if gW.Camps[i].RulerLeads then
      begin
        gW.Nat[gW.Camps[i].Attacker].RulerInCap := True;
        gW.Nat[gW.Camps[i].Attacker].RulerCamp := 255;
      end;
    end;
end;

procedure CallDefAllies(atk, dfn: Byte);
var
  i: Byte;
begin
  for i := 0 to NAT_COUNT - 1 do
    if (i <> atk) and (i <> dfn) and gW.Nat[i].Alive and
       IsAllied(dfn, i) and (not AtWar(i, atk)) then
    begin
      if gW.Nat[dfn].AllyStrain[i] > 2 then
      begin
        gW.AlliedM[dfn] := gW.AlliedM[dfn] and (not BitMask(i));
        gW.AlliedM[i] := gW.AlliedM[i] and (not BitMask(dfn));
        AddNews(NatShort[i] + ' broke strained alliance with ' + NatShort[dfn] + '!');
      end
      else
      begin
        gW.AtWarM[i] := gW.AtWarM[i] or BitMask(atk);
        gW.AtWarM[atk] := gW.AtWarM[atk] or BitMask(i);
        gW.TradeM[i] := gW.TradeM[i] and (not BitMask(atk));
        gW.TradeM[atk] := gW.TradeM[atk] and (not BitMask(i));
        gW.AlliedM[i] := gW.AlliedM[i] and (not BitMask(atk));
        gW.AlliedM[atk] := gW.AlliedM[atk] and (not BitMask(i));
        gW.Rel[i, atk] := ClampI(gW.Rel[i, atk] - 40, -100, 100);
        gW.Rel[atk, i] := gW.Rel[i, atk];
        AddNews('ALLIANCE: ' + NatShort[i] + ' joined war defending ' + NatShort[dfn] + '!');
        AddChron(NatShort[i] + ' honored alliance with ' + NatShort[dfn] + '.');
      end;
    end;
end;
