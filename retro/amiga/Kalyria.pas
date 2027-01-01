{$I KDefs.inc}
program Kalyria;

{ Kalyria: Chronicles of the Long Descent -- Commodore Amiga OCS/ECS Port
  - 68000 native Free Pascal cross-compilation sharing 100% of the core simulation
  - Copper Split-Screen: 320x112/160 64-color Extra Half-Brite (EHB) custom-palette art
                         + 640px HiRes 80-column Topaz UI with keyboard + mouse
  - Paula 3-voice DMA classical sound (audio.device) }

uses KCore, KTypes, KAmigaGfx, KSound, KAmigaUi, KAmigaPlay;

var
  i: Integer;
  arg, loadPath, scriptPath, agxPath: string;
  hasSeed, muteArg: Boolean;
  fixedSeed: LongInt;
begin
  hasSeed := False;
  fixedSeed := 0;
  loadPath := '';
  scriptPath := '';
  agxPath := 'KALYRIA.AGX';
  muteArg := False;
  gSaveDir := '';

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
    else if (arg = '--agx') and (i < ParamCount) then
    begin
      Inc(i);
      agxPath := ParamStr(i);
    end
    else if (arg = '--savedir') and (i < ParamCount) then
    begin
      Inc(i);
      gSaveDir := ParamStr(i);
    end
    else if arg = '--mute' then
      muteArg := True;
    Inc(i);
  end;

  if not AmigaGfxInit(agxPath) then
  begin
    WriteLn('Kalyria: Failed to initialize Amiga OCS/ECS graphics.');
    Halt(1);
  end;

  if Length(scriptPath) > 0 then
    AmigaScriptLoad(scriptPath);

  gSndAbortFn := AmigaKeyPending;
  if muteArg then
    gSndMode := SND_NONE
  else
    gSndMode := DetectBestSound;

  AmiAppLoop(hasSeed, fixedSeed, loadPath);

  SndDone;
  AmigaGfxDone;
end.
