{$I KDefs.inc}
{$IFNDEF FPC}{$O-}{$ENDIF}
unit KStrPool;

interface

const
  POOL_CACHE_SIZE = 2048;
  POOL_OFF_SLOTS  = 16;

type
  TStrPool = object
    F: File;
    Opened: Boolean;
    Count: Word;
    CacheBuf: array[0..POOL_CACHE_SIZE - 1] of Byte;
    CacheStart: LongInt;
    CacheLen: Word;
    OffId: array[0..POOL_OFF_SLOTS - 1] of Word;
    OffStart: array[0..POOL_OFF_SLOTS - 1] of LongInt;
    OffEnd: array[0..POOL_OFF_SLOTS - 1] of LongInt;
    OffValid: array[0..POOL_OFF_SLOTS - 1] of Boolean;
    OffNext: Byte;
    function Open(const path: string): Boolean;
    procedure ClosePool;
    function GetRange(id: Word; var sOff, eOff: LongInt): Boolean;
    procedure ReadBytes(filePos: LongInt; var dst; len: Word);
    function GetStr(id: Word): string;
    procedure WriteStr(id: Word; addNewLine: Boolean);
  end;

var
  gStrPool: TStrPool;

function PoolInit(const path: string): Boolean;
procedure PoolDone;
function PoolS(id: Word): string;
procedure PoolWS(id: Word);
procedure PoolWL(id: Word);

{ Passthroughs so un-processed sources compile cleanly with FPC/TPC }
function PS(const s: string): string;
procedure PWS(const s: string);
procedure PWL(const s: string);

implementation

uses KPager;

function TStrPool.Open(const path: string): Boolean;
var
  hdr: array[0..7] of Byte;
  got: Word;
  i: Integer;
begin
  Opened := False;
  Count := 0;
  CacheStart := -1;
  CacheLen := 0;
  OffNext := 0;
  for i := 0 to POOL_OFF_SLOTS - 1 do OffValid[i] := False;

  Assign(F, path);
  {$I-}
  Reset(F, 1);
  {$I+}
  if IOResult <> 0 then
  begin
    Open := False;
    Exit;
  end;
  {$I-}
  BlockRead(F, hdr, 8, got);
  {$I+}
  if (IOResult <> 0) or (got <> 8) or
     (hdr[0] <> Ord('K')) or (hdr[1] <> Ord('S')) or
     (hdr[2] <> Ord('T')) or (hdr[3] <> Ord('R')) then
  begin
    {$I-} Close(F); {$I+}
    if IOResult <> 0 then ;
    Open := False;
    Exit;
  end;
  Count := Word(hdr[4]) or (Word(hdr[5]) shl 8);
  Opened := True;
  Open := True;
end;

procedure TStrPool.ClosePool;
begin
  if Opened then
  begin
    {$I-} Close(F); {$I+}
    if IOResult <> 0 then ;
    Opened := False;
  end;
end;

function TStrPool.GetRange(id: Word; var sOff, eOff: LongInt): Boolean;
var
  i: Integer;
  pair: array[0..1] of LongInt;
  got: Word;
begin
  if (not Opened) or (id >= Count) then
  begin
    GetRange := False;
    Exit;
  end;
  for i := 0 to POOL_OFF_SLOTS - 1 do
    if OffValid[i] and (OffId[i] = id) then
    begin
      sOff := OffStart[i];
      eOff := OffEnd[i];
      GetRange := True;
      Exit;
    end;
  {$I-}
  Seek(F, 8 + LongInt(id) * 4);
  BlockRead(F, pair, 8, got);
  {$I+}
  if (IOResult <> 0) or (got <> 8) then
  begin
    GetRange := False;
    Exit;
  end;
  sOff := pair[0];
  eOff := pair[1];
  OffId[OffNext] := id;
  OffStart[OffNext] := sOff;
  OffEnd[OffNext] := eOff;
  OffValid[OffNext] := True;
  OffNext := (OffNext + 1) and (POOL_OFF_SLOTS - 1);
  GetRange := True;
end;

procedure TStrPool.ReadBytes(filePos: LongInt; var dst; len: Word);
var
  got: Word;
begin
  if len = 0 then Exit;
  if (CacheStart >= 0) and (filePos >= CacheStart) and
     (filePos + LongInt(len) <= CacheStart + LongInt(CacheLen)) then
  begin
    Move(CacheBuf[filePos - CacheStart], dst, len);
    Exit;
  end;
  if len <= POOL_CACHE_SIZE then
  begin
    {$I-}
    Seek(F, filePos);
    BlockRead(F, CacheBuf, POOL_CACHE_SIZE, got);
    {$I+}
    if IOResult = 0 then
    begin
      CacheStart := filePos;
      CacheLen := got;
      if got >= len then
        Move(CacheBuf[0], dst, len)
      else if got > 0 then
        Move(CacheBuf[0], dst, got);
      Exit;
    end;
  end;
  {$I-}
  Seek(F, filePos);
  BlockRead(F, dst, len, got);
  {$I+}
  if IOResult <> 0 then ;
end;

function TStrPool.GetStr(id: Word): string;
var
  sOff, eOff, n: LongInt;
  s: string;
begin
  if not GetRange(id, sOff, eOff) then
  begin
    GetStr := '';
    Exit;
  end;
  n := eOff - sOff;
  if n < 0 then n := 0;
  if n > 255 then n := 255;
  s[0] := Chr(Byte(n));
  if n > 0 then
    ReadBytes(sOff, s[1], Word(n));
  GetStr := s;
end;

procedure TStrPool.WriteStr(id: Word; addNewLine: Boolean);
var
  sOff, eOff, rem: LongInt;
  chunk: array[0..255] of Char;
  take, i: Word;
  lineEnds: Boolean;   { a line has ended; how to break it depends on what comes next }
  indent: Integer;

  procedure EndTheLine(next: Char);
  begin
    lineEnds := False;
    if PagerJoins(next) then Write(' ')
    else
    begin
      WriteLn;
      while indent > 0 do begin Write(' '); Dec(indent); end;
    end;
    indent := 0;
  end;

begin
  if not GetRange(id, sOff, eOff) then
  begin
    if addNewLine then WriteLn;
    Exit;
  end;
  rem := eOff - sOff;
  lineEnds := False;
  indent := 0;
  PagerHold(True);
  while rem > 0 do
  begin
    if rem > 256 then take := 256 else take := Word(rem);
    ReadBytes(sOff, chunk, take);
    for i := 0 to take - 1 do
    begin
      if chunk[i] = #13 then Continue;
      if chunk[i] = #10 then
      begin
        if lineEnds then begin indent := 0; WriteLn; end;
        lineEnds := True;
      end
      else if lineEnds and (chunk[i] = ' ') then Inc(indent)
      else
      begin
        if lineEnds then EndTheLine(chunk[i]);
        Write(chunk[i]);
      end;
    end;
    Inc(sOff, take);
    Dec(rem, take);
  end;
  if lineEnds then WriteLn;
  PagerHold(False);
  if addNewLine then WriteLn;
end;

function PoolInit(const path: string): Boolean;
begin
  PoolInit := gStrPool.Open(path);
end;

procedure PoolDone;
begin
  gStrPool.ClosePool;
end;

function PoolS(id: Word): string;
begin
  PoolS := gStrPool.GetStr(id);
end;

procedure PoolWS(id: Word);
begin
  gStrPool.WriteStr(id, False);
end;

procedure PoolWL(id: Word);
begin
  gStrPool.WriteStr(id, True);
end;

function PS(const s: string): string;
begin
  PS := s;
end;

procedure PWS(const s: string);
var
  i: Integer;
begin
  for i := 1 to Length(s) do
    if s[i] = #10 then WriteLn
    else if s[i] <> #13 then Write(s[i]);
end;

procedure PWL(const s: string);
begin
  PWS(s);
  WriteLn;
end;

end.
