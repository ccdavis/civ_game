{$I KDefs.inc}
unit KSave;

interface

uses Dos, KCore, KStrPool, KTypes, KModels;

function SaveWorldBin(w: PWorld; const path: string; var err: string): Boolean;
function LoadWorldBin(const path: string; var err: string): PWorld;

const
  MAX_SAVE_LIST = 100;

type
  TSaveItem = record
    Name: string[12];
    Time: LongInt;
  end;
  PSaveList = ^TSaveList;
  TSaveList = record
    Count: Integer;
    Items: array[0..MAX_SAVE_LIST - 1] of TSaveItem;
  end;

procedure ListSaves(const dir: string; var lst: TSaveList);     { newest first }
function CleanSaveName(const raw: string; var nm, err: string): Boolean;
function SaveExists(const path: string): Boolean;

implementation

const
  {$IFDEF ENDIAN_BIG}
  SAVE_MAGIC: array[0..3] of Char = 'KLA2';
  {$ELSE}
  SAVE_MAGIC: array[0..3] of Char = 'KLP2';
  {$ENDIF}
  SAVE_VER: Word = 3;

function SavePathPattern(const dir: string): string;
begin
  {$IFDEF AMIGA}
  if (Length(dir) = 0) or (dir = '.') then SavePathPattern := '*.SAV'
  else if (dir[Length(dir)] = '/') or (dir[Length(dir)] = ':') then SavePathPattern := dir + '*.SAV'
  else SavePathPattern := dir + '/*.SAV';
  {$ELSE}
  if (Length(dir) = 0) or (dir = '.') then SavePathPattern := '*.SAV'
  else if (dir[Length(dir)] = '\') or (dir[Length(dir)] = ':') then SavePathPattern := dir + '*.SAV'
  else SavePathPattern := dir + '\*.SAV';
  {$ENDIF}
end;

procedure ListSaves(const dir: string; var lst: TSaveList);
var
  sr: SearchRec;
  i: Integer;

  function Newer(const a, b: TSaveItem): Boolean;
  begin
    if a.Time <> b.Time then Newer := a.Time > b.Time
    else if Length(a.Name) <> Length(b.Name) then Newer := Length(a.Name) > Length(b.Name)
    else Newer := a.Name > b.Name;
  end;

var
  it: TSaveItem;
  fits: Boolean;
begin
  lst.Count := 0;
  FindFirst(SavePathPattern(dir), Archive + ReadOnly, sr);
  while DosError = 0 do
  begin
    it.Name := sr.Name;
    it.Time := sr.Time;
    if lst.Count < MAX_SAVE_LIST then
    begin
      i := lst.Count;
      Inc(lst.Count);
      fits := True;
    end
    else
    begin
      i := MAX_SAVE_LIST - 1;               { full: only a newer file may replace the oldest }
      fits := Newer(it, lst.Items[i]);
    end;
    if fits then
    begin
      while (i > 0) and Newer(it, lst.Items[i - 1]) do
      begin
        lst.Items[i] := lst.Items[i - 1];
        Dec(i);
      end;
      lst.Items[i] := it;
    end;
    FindNext(sr);
  end;
  {$IFDEF FPC}
  FindClose(sr);
  {$ENDIF}
end;

function SaveExists(const path: string): Boolean;
var
  sr: SearchRec;
begin
  FindFirst(path, AnyFile, sr);
  SaveExists := DosError = 0;
  {$IFDEF FPC}
  FindClose(sr);
  {$ENDIF}
end;

{ Makes a typed name into a DOS file name ending in .SAV, or says what is wrong with it }
function CleanSaveName(const raw: string; var nm, err: string): Boolean;
var
  s: string;
  i: Integer;
  ok: Boolean;
begin
  s := UpperStr(TrimStr(raw));
  if (Length(s) >= 4) and (Copy(s, Length(s) - 3, 4) = '.SAV') then s := Copy(s, 1, Length(s) - 4);
  ok := (Length(s) >= 1) and (Length(s) <= 8);
  if ok then
    for i := 1 to Length(s) do
      if not (s[i] in ['A'..'Z', '0'..'9', '_', '-']) then ok := False;
  { DOS keeps these names for devices, whatever ending follows }
  if (s = 'CON') or (s = 'PRN') or (s = 'AUX') or (s = 'NUL') or
     ((Length(s) = 4) and (s[4] in ['0'..'9']) and
      ((Copy(s, 1, 3) = 'COM') or (Copy(s, 1, 3) = 'LPT'))) then ok := False;
  CleanSaveName := ok;
  if ok then begin nm := s + '.SAV'; err := ''; end
  else err := PS('Use 1 to 8 letters or digits for the name, such as KAL1.');
end;

type
  TAdler = record S1, S2: LongInt; end;
  TByteArr = array[0..65000] of Byte;
  PByteArr = ^TByteArr;

procedure AdlerInit(var a: TAdler);
begin a.S1 := 1; a.S2 := 0; end;

procedure AdlerUpdate(var a: TAdler; var buf; len: Word);
var
  p: PByteArr;
  i: Word;
begin
  p := @buf;
  for i := 0 to len - 1 do
  begin
    a.S1 := (a.S1 + p^[i]) mod 65521;
    a.S2 := (a.S2 + a.S1) mod 65521;
  end;
end;

function AdlerVal(const a: TAdler): LongInt;
begin AdlerVal := (a.S2 shl 16) or (a.S1 and $FFFF); end;

function WriteChk(var f: File; var a: TAdler; var buf; len: Word): Boolean;
var wr: Word;
begin
  AdlerUpdate(a, buf, len);
  {$I-} BlockWrite(f, buf, len, wr); {$I+}
  WriteChk := (IOResult = 0) and (wr = len);
end;

function ReadChk(var f: File; var a: TAdler; var buf; len: Word): Boolean;
var got: Word;
begin
  {$I-} BlockRead(f, buf, len, got); {$I+}
  if (IOResult <> 0) or (got <> len) then begin ReadChk := False; Exit; end;
  AdlerUpdate(a, buf, len);
  ReadChk := True;
end;

function SaveWorldBin(w: PWorld; const path: string; var err: string): Boolean;
var
  f: File;
  ad: TAdler;
  i: Integer;
  cnt, len: Word;
  chk: LongInt;
  nd: PNoteNode;
  ok: Boolean;
begin
  SaveWorldBin := False;
  if w = nil then begin err := PS('No active chronicle.'); Exit; end;
  Assign(f, path);
  {$I-} Rewrite(f, 1); {$I+}
  if IOResult <> 0 then begin err := PS('Could not write: ') + path; Exit; end;

  AdlerInit(ad);
  ok := WriteChk(f, ad, SAVE_MAGIC, 4) and
        WriteChk(f, ad, SAVE_VER, SizeOf(SAVE_VER)) and
        WriteChk(f, ad, w^.Core, SizeOf(TWorldCore));
  for i := 0 to NATION_COUNT - 1 do
    if ok then ok := WriteChk(f, ad, w^.Nations[i]^, SizeOf(TNation));
  if ok then ok := WriteChk(f, ad, w^.CampCount, SizeOf(w^.CampCount));
  for i := 0 to Integer(w^.CampCount) - 1 do
    if ok then ok := WriteChk(f, ad, w^.Campaigns[i]^, SizeOf(TCampaign));
  if ok then ok := WriteChk(f, ad, w^.RetCount, SizeOf(w^.RetCount));
  if ok and (w^.RetCount > 0) then
    ok := WriteChk(f, ad, w^.Returning[0], Word(w^.RetCount) * SizeOf(TReturningArmy));

  cnt := w^.Chronicle.Count;
  if ok then ok := WriteChk(f, ad, cnt, SizeOf(cnt));
  nd := w^.Chronicle.Head;
  while ok and (nd <> nil) do
  begin
    len := Length(nd^.Text);
    ok := WriteChk(f, ad, len, SizeOf(len));
    if ok and (len > 0) then ok := WriteChk(f, ad, nd^.Text[1], len);
    nd := nd^.Next;
  end;
  chk := AdlerVal(ad);
  if ok then begin {$I-} BlockWrite(f, chk, SizeOf(chk)); {$I+} ok := IOResult = 0; end;
  {$I-} Close(f); {$I+} if IOResult <> 0 then ;
  if ok then
    CopyChronLog(gChronLogPath, ChronSidecarPath(path));
  if not ok then err := PS('Disk write error while saving.') else err := '';
  SaveWorldBin := ok;
end;

function LoadWorldBin(const path: string; var err: string): PWorld;
var
  f: File;
  ad: TAdler;
  w: PWorld;
  magic: array[0..3] of Char;
  ver, cnt, len, got: Word;
  i: Integer;
  chk, gotChk: LongInt;
  ok: Boolean;
  s: string;
  c: PCampaign;
  nd: PNoteNode;
begin
  LoadWorldBin := nil;
  err := '';
  Assign(f, path);
  {$I-} Reset(f, 1); {$I+}
  if IOResult <> 0 then begin err := PS('Cannot open save: ') + path; Exit; end;

  New(w); w^.InitEmpty;
  for i := 0 to NATION_COUNT - 1 do New(w^.Nations[i]);

  AdlerInit(ad);
  ok := ReadChk(f, ad, magic, 4) and
        (magic[0] = SAVE_MAGIC[0]) and (magic[1] = SAVE_MAGIC[1]) and
        (magic[2] = SAVE_MAGIC[2]) and (magic[3] = SAVE_MAGIC[3]) and
        ReadChk(f, ad, ver, SizeOf(ver)) and ((ver = SAVE_VER) or (ver = 2));
  if ok then
  begin
    { Version 2 ends before GiftsSent, which InitEmpty has left empty }
    if ver = 2 then ok := ReadChk(f, ad, w^.Core, SizeOf(TWorldCore) - SizeOf(TNationSet))
    else ok := ReadChk(f, ad, w^.Core, SizeOf(TWorldCore));
  end;
  for i := 0 to NATION_COUNT - 1 do
    if ok then ok := ReadChk(f, ad, w^.Nations[i]^, SizeOf(TNation));
  if ok then ok := ReadChk(f, ad, w^.CampCount, SizeOf(w^.CampCount)) and (w^.CampCount <= MAX_CAMPAIGNS);
  for i := 0 to Integer(w^.CampCount) - 1 do
    if ok then begin New(c); ok := ReadChk(f, ad, c^, SizeOf(TCampaign)); w^.Campaigns[i] := c; end;
  if ok then ok := ReadChk(f, ad, w^.RetCount, SizeOf(w^.RetCount)) and (w^.RetCount <= MAX_RETURNING);
  if ok and (w^.RetCount > 0) then
    ok := ReadChk(f, ad, w^.Returning[0], Word(w^.RetCount) * SizeOf(TReturningArmy));
  if ok then ok := ReadChk(f, ad, cnt, SizeOf(cnt));
  gChronLogMuted := True;
  for i := 1 to Integer(cnt) do
    if ok then
    begin
      ok := ReadChk(f, ad, len, SizeOf(len)) and (len <= 255);
      if ok then
      begin
        s[0] := Chr(Byte(len));
        if len > 0 then ok := ReadChk(f, ad, s[1], len);
        if ok then w^.AddChronicle(s);
      end;
    end;
  gChronLogMuted := False;
  if ok then
  begin
    chk := AdlerVal(ad);
    {$I-} BlockRead(f, gotChk, SizeOf(gotChk), got); {$I+}
    if (IOResult <> 0) or (got <> SizeOf(gotChk)) or (gotChk <> chk) then
    begin err := PS('Save checksum mismatch.'); ok := False; end;
  end;
  {$I-} Close(f); {$I+} if IOResult <> 0 then ;
  if not ok then
  begin
    if Length(err) = 0 then err := PS('Invalid or truncated save file.');
    w^.FreeAll; Dispose(w); Exit;
  end;
  NormalizeWorld(w);
  { Restore full on-disk chronicle log from sidecar .CHR if present, else seed from saved RAM list }
  s := ChronSidecarPath(path);
  Assign(f, s);
  {$I-} Reset(f, 1); {$I+}
  if IOResult = 0 then
  begin
    {$I-} Close(f); {$I+} if IOResult <> 0 then ;
    CopyChronLog(s, gChronLogPath);
  end
  else
  begin
    ResetChronLog;
    nd := w^.Chronicle.Head;
    while nd <> nil do
    begin
      AppendChronLog(nd^.Text);
      nd := nd^.Next;
    end;
  end;
  err := '';
  LoadWorldBin := w;
end;

end.
