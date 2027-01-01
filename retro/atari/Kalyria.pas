{$I KDefs.inc}
program Kalyria;

{ Kalyria: Chronicles of the Long Descent -- Atari ST / STE Port
  - 68000 native Free Pascal cross-compilation sharing 100% of the core simulation
  - MFP 68901 Timer-B Mid-Screen Resolution + Dual-Palette Raster Split:
      320x112 32-color (2x16 custom STE/ST bands) + 640px Med-Res 80-col UI
      320x160 16-color shaded dynamic Mediterranean map + 640px dashboard
      640x200 full-page 80-column paginated reader
  - YM2149 3-voice PSG classical audio via XBIOS Giaccess }

uses KCore, KTypes, KAtariGfx, KSound, KAtariUi, KAtariPlay;

var
  i: Integer;
  arg, loadPath, scriptPath, stxPath, donePath: string;
  hasSeed, muteArg: Boolean;
  fixedSeed: LongInt;
  df: Text;

procedure LoadArgsFromFile(const path: string);
var
  f: Text;
  ln: string;
  p: Integer;
  tok: string;
  toks: array[0..31] of string[64];
  cnt, k: Integer;
begin
  Assign(f, path);
  {$I-} Reset(f); {$I+}
  if IOResult <> 0 then Exit;
  cnt := 0;
  while (not Eof(f)) and (cnt < 32) do
  begin
    ReadLn(f, ln);
    ln := TrimStr(ln);
    while (Length(ln) > 0) and (cnt < 32) do
    begin
      p := Pos(' ', ln);
      if p = 0 then begin tok := ln; ln := ''; end
      else begin tok := Copy(ln, 1, p - 1); Delete(ln, 1, p); ln := TrimStr(ln); end;
      if Length(tok) > 0 then begin toks[cnt] := tok; Inc(cnt); end;
    end;
  end;
  Close(f);
  k := 0;
  while k < cnt do
  begin
    if (toks[k] = '--seed') and (k + 1 < cnt) then
    begin Inc(k); hasSeed := ParseLong(toks[k], fixedSeed); end
    else if (toks[k] = '--load') and (k + 1 < cnt) then
    begin Inc(k); loadPath := toks[k]; end
    else if (toks[k] = '--playscript') and (k + 1 < cnt) then
    begin Inc(k); scriptPath := toks[k]; end
    else if (toks[k] = '--stx') and (k + 1 < cnt) then
    begin Inc(k); stxPath := toks[k]; end
    else if (toks[k] = '--savedir') and (k + 1 < cnt) then
    begin Inc(k); gSaveDir := toks[k]; end
    else if (toks[k] = '--donefile') and (k + 1 < cnt) then
    begin Inc(k); donePath := toks[k]; end
    else if toks[k] = '--mute' then
      muteArg := True;
    Inc(k);
  end;
end;

begin
  hasSeed := False;
  fixedSeed := 0;
  loadPath := '';
  scriptPath := '';
  stxPath := 'KALYRIA.STX';
  donePath := '';
  muteArg := False;
  gSaveDir := '';

  { Support optional KALYRIA.ARG file for Hatari --auto launches (TOS AUTO passes no CLI args!) }
  LoadArgsFromFile('KALYRIA.ARG');

  i := 1;
  while i <= ParamCount do
  begin
    arg := ParamStr(i);
    if (arg = '--seed') and (i < ParamCount) then
    begin
      Inc(i);
      hasSeed := ParseLong(ParamStr(i), fixedSeed);
    end
    else if (arg = '--load') and (i < ParamCount) then
    begin
      Inc(i);
      loadPath := ParamStr(i);
    end
    else if (arg = '--playscript') and (i < ParamCount) then
    begin
      Inc(i);
      scriptPath := ParamStr(i);
    end
    else if (arg = '--stx') and (i < ParamCount) then
    begin
      Inc(i);
      stxPath := ParamStr(i);
    end
    else if (arg = '--savedir') and (i < ParamCount) then
    begin
      Inc(i);
      gSaveDir := ParamStr(i);
    end
    else if (arg = '--donefile') and (i < ParamCount) then
    begin
      Inc(i);
      donePath := ParamStr(i);
    end
    else if arg = '--mute' then
      muteArg := True;
    Inc(i);
  end;

  if not AtariGfxInit(stxPath) then
  begin
    WriteLn('Kalyria: Failed to initialize Atari ST/STE graphics.');
    Halt(1);
  end;

  if Length(scriptPath) > 0 then
    AtariScriptLoad(scriptPath);

  gSndAbortFn := AtariKeyPending;
  if muteArg then
    gSndMode := SND_NONE
  else
    gSndMode := DetectBestSound;

  StAppLoop(hasSeed, fixedSeed, loadPath);

  SndDone;
  AtariGfxDone;

  if Length(donePath) > 0 then
  begin
    Assign(df, donePath);
    {$I-} Rewrite(df); WriteLn(df, 'RC=0'); Close(df); {$I+}
    if IOResult <> 0 then ;
  end;
end.
