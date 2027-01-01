{$I KDefs.inc}
{$IFNDEF FPC}
  {$M 24576,0,655360}
{$ENDIF}
program Kalyria;

uses
  {$IFNDEF FPC}
    {$IFDEF OVERLAY}Overlay,{$ENDIF}
  {$ENDIF}
  Dos, KFixed, KCore, KPager, KStrPool, KTypes, KData, KProse, KProvs, KModels, KRelig, KEcon, KWorks,
  KMil1, KMil2, KMil3, KPol, KAI, KSim, KSave, KChron, KGfx, KSound, KArtMap, KCliBase, KCliMil,
  KGuiCore, KGuiDoor, KGuiPlay;

{$IFNDEF FPC}
  {$IFDEF OVERLAY}
    {$O KProse}
    {$O KProvs}
    {$O KModels}
    {$O KRelig}
    {$O KEcon}
    {$O KWorks}
    {$O KMil1}
    {$O KMil2}
    {$O KMil3}
    {$O KPol}
    {$O KAI}
    {$O KSim}
    {$O KSave}
    {$O KChron}
    {$O KGfx}
    {$O KSound}
    {$O KArtMap}
    {$O KCliBase}
    {$O KCliMil}
    {$O KGuiCore}
    {$O KGuiDoor}
    {$O KGuiPlay}
  {$ENDIF}
{$ENDIF}

var
  gMinMemAvail: LongInt;
  gStartMem: LongInt;
  gShowMem: Boolean;
  gFixedSeed: LongInt;
  gHasSeed: Boolean;
  gLoadPath: string;
  gGfxArgSet: Boolean;
  gSndArgSet: Boolean;
  gRunGfxTest: Boolean;
  gDumpVram: Boolean;
  gPlayScript: string;

function StdinIsTTY: Boolean;
var
  r: Registers;
begin
  {$IFDEF FPC}
  StdinIsTTY := False;
  {$ELSE}
  r.AX := $4400;
  r.BX := 0;
  Intr($21, r);
  StdinIsTTY := ((r.Flags and FCarry) = 0) and ((r.DX and $0080) <> 0);
  {$ENDIF}
end;

function StdoutIsTTY: Boolean;
var
  r: Registers;
begin
  {$IFDEF FPC}
  StdoutIsTTY := False;
  {$ELSE}
  r.AX := $4400;
  r.BX := 1;
  Intr($21, r);
  StdoutIsTTY := ((r.Flags and FCarry) = 0) and ((r.DX and $0080) <> 0);
  {$ENDIF}
end;

procedure HardwareSetupMenu;
var
  detG, detS: Byte;
  raw: string;
  v: LongInt;
begin
  detG := DetectBestGfx;
  detS := DetectBestSound;
  Hr('=', 78);
  WriteLn(PS('  KALYRIA HARDWARE SETUP (1981-1985 IBM PC / PCjr / Tandy / EGA)'));
  Hr('-', 78);
  WriteLn(PS('  Detected Display: '), GfxModeName(detG));
  if not gGfxReady then
    WriteLn(PS('  (Note: KALYRIA.GFX not found - defaulting to Text Only)'));
  WriteLn(PS('  [0] Text Only (MDA / Monochrome / Fast)'));
  WriteLn(PS('  [1] CGA 16-Color (160x100 Tweaked)    [4] Tandy/PCjr 16-Color (160x200)'));
  WriteLn(PS('  [2] CGA 4-Color  (320x200 Mode 04h)   [5] EGA/VGA 16-Color (320x200)'));
  WriteLn(PS('  [3] Tandy/PCjr 16-Color (320x200)'));
  raw := LowerStr(Ask(PS('Display mode (0-5, Enter=auto): ')));
  if Length(raw) = 0 then
  begin
    if gGfxReady then gGfxMode := detG else gGfxMode := GFX_NONE;
  end
  else if ParseLong(raw, v) and (v >= 0) and (v <= 5) then
  begin
    if (v > 0) and (not gGfxReady) then gGfxMode := GFX_NONE
    else gGfxMode := Byte(v);
  end
  else
  begin
    if gGfxReady then gGfxMode := detG else gGfxMode := GFX_NONE;
  end;

  WriteLn;
  WriteLn(PS('  Detected Sound: '), SndModeName(detS));
  WriteLn(PS('  [0] Silent   [1] IBM PC Speaker   [2] PCjr / Tandy 1000 (3-Voice PSG)'));
  raw := LowerStr(Ask(PS('Sound mode (0-2, Enter=auto): ')));
  if Length(raw) = 0 then gSndMode := detS
  else if ParseLong(raw, v) and (v >= 0) and (v <= 2) then gSndMode := Byte(v)
  else gSndMode := detS;
end;

procedure RunGfxSmokeTest;
var
  w: PWorld;
  ev: TBattleEvent;
  tag: string[8];
begin
  gGfxNoWait := True;
  case gGfxMode of
    GFX_CGA16:    tag := 'CG16';
    GFX_CGA4:     tag := 'CGA4';
    GFX_TANDY320: tag := 'T320';
    GFX_TANDY160: tag := 'T160';
    GFX_EGA320:   tag := 'EGA3';
  else tag := 'NONE';
  end;
  w := CreateNewWorld(NAT_THALASSOS, DOC_ATHENIAN, 3, 50);
  { Simulate a couple conquered provinces and an active campaign for dynamic map check }
  w^.Core.ProvinceOwners[6] := NAT_THALASSOS;
  w^.Core.ProvinceOwners[14] := NAT_ARDASHA;
  if GfxAvailable then
  begin
    if gDumpVram then gGfxDumpFile := tag + '_TIT.BIN';
    GfxShowArt(GFX_TITLE, 'KALYRIA: THE LONG DESCENT',
               'A Chronicle of Classical States', 'and Their Long Descent');
    if gDumpVram then gGfxDumpFile := tag + '_MAP.BIN';
    GfxShowMap(w);
    if gDumpVram then gGfxDumpFile := tag + '_CTY.BIN';
    GfxShowCity(w, w^.Nations[NAT_THALASSOS]);
    FillChar(ev, SizeOf(ev), 0);
    ev.Attacker := NAT_THALASSOS;
    ev.Defender := NAT_ORESTIA;
    ev.AtkTroops := 4200;
    ev.DfnTroops := 3800;
    ev.Terrain := terSiege;
    ev.Weather := weaNormal;
    if gDumpVram then gGfxDumpFile := tag + '_BAT.BIN';
    GfxShowBattle(ev);
    GfxShowArt(GFX_SC_ENVOYS, 'FOREIGN ENVOYS', 'Republic of Thalassos', 'Smoke Test');
    if GfxUiActive then
    begin
      GfxEnter;
      GuiDrawSundial(w, w^.Nations[NAT_THALASSOS], 0, 'Weather & Foreign Courts...');
      if gDumpVram then GfxDumpVram(tag + '_SN0.BIN');
      GuiDrawSundial(w, w^.Nations[NAT_THALASSOS], 1, 'Marches & Campaigns...');
      if gDumpVram then GfxDumpVram(tag + '_SN1.BIN');
      GuiDrawSundial(w, w^.Nations[NAT_THALASSOS], 2, 'Harvest, Trade & Granaries...');
      if gDumpVram then GfxDumpVram(tag + '_SN2.BIN');
      GuiDrawSundial(w, w^.Nations[NAT_THALASSOS], 3, 'Temples, Laws & Reckoning...');
      if gDumpVram then GfxDumpVram(tag + '_SN3.BIN');
      GfxLeave;
    end;
  end;
  SfxTitle;
  SfxBattle;
  SfxVictory;
  SndSilence;
  w^.FreeAll;
  Dispose(w);
  WriteLn('GFXTEST_OK mode=', GfxModeName(gGfxMode), ' snd=', SndModeName(gSndMode));
end;

procedure TrackMem;
begin
  {$IFNDEF FPC}
  if MemAvail < gMinMemAvail then gMinMemAvail := MemAvail;
  {$ENDIF}
end;

procedure PrintTitleMenu;
begin
  WriteLn;
  WriteLn(PS('  [1] Begin New Chronicle'));
  WriteLn(PS('  [2] Load Saved Chronicle'));
  WriteLn(PS('  [3] View Reference Map of Kalyria'));
  WriteLn(PS('  [v] Text Detail: '), TextModeLabel, PS(' (toggle Brief / Verbose)'));
  WriteLn(PS('  [g] Graphics:    '), GfxModeName(gGfxMode));
  WriteLn(PS('  [s] Sound:       '), SndModeName(gSndMode));
  WriteLn(PS('  [q] Quit'));
  WriteLn;
end;

function SetupNewGame: Boolean;
var
  i: Integer;
  chosenNat: TNationId;
  chosenDoc: TDoctrineId;
  tmpN: PNation;
  raw: string;
  v: LongInt;
  hr_, mn_, sc_, hs_: Word;
  seed: LongInt;
begin
  SetupNewGame := False;
  WriteLn;
  if gVerbose then PrintWorldOverview;
  PrintASCIIMap(nil);
  WriteLn;
  WriteLn(PS('CHOOSE YOUR CIVILIZATION'));
  Hr('-', 78);
  New(tmpN);
  for i := 0 to NATION_COUNT - 1 do
  begin
    InitSingleNation(TNationId(i), tmpN);
    WriteLn('  [', i + 1, '] ', NationName(TNationId(i)), ' -- Capital: ', NationCapital(TNationId(i)),
            ' (', NationCurrency(TNationId(i)), ')');
    if gVerbose then
    begin
      WriteLn('      Region: ', NationRegionDesc(TNationId(i)));
      WriteLn('      ', NationSocietyDesc(TNationId(i)));
    end;
    WriteLn('      Prov:', tmpN^.Provinces, ' | Pop:', FmtPopK(tmpN^.TotalPop),
            ' | Soil:', FmtFx0(tmpN^.Greer.SoilFertility), ' | Cap:', FmtFx0(tmpN^.Greer.Capital),
            ' | Doctrine: ', DocName(tmpN^.Doctrine));
    if gVerbose then WriteLn;
  end;
  Dispose(tmpN);

  WriteLn(PS(' 1 Thalassos  2 Orestia  3 Kratos  4 Ardasha  5 Qart-M.  6 Veldria  7 Solyma'));
  chosenNat := NAT_NONE;
  while chosenNat = NAT_NONE do
  begin
    raw := LowerStr(Ask(PS('Pick a civilization (1-7): ')));
    if raw = 'q' then Exit;
    if ParseLong(raw, v) and (v >= 1) and (v <= NATION_COUNT) then
      chosenNat := TNationId(v - 1)
    else
      WriteLn(PS('Please enter a valid number.'));
  end;

  New(tmpN);
  InitSingleNation(chosenNat, tmpN);
  chosenDoc := tmpN^.Doctrine;
  Dispose(tmpN);

  WriteLn;
  WriteLn(PS('CHOOSE STARTING MILITARY DOCTRINE FOR '), UpperStr(NationName(chosenNat)));
  Hr('-', 78);
  for i := 0 to DOCTRINE_COUNT - 1 do
  begin
    Write('  [', i + 1, '] ', DocName(TDoctrineId(i)));
    if i = chosenDoc then Write(PS(' [NATIVE]'));
    WriteLn;
    if gVerbose then
    begin
      WriteLn('      Org: ', DocOrg(TDoctrineId(i)));
      PrintDocDesc(TDoctrineId(i));
    end;
    WriteLn('      + ', DocStrengths(TDoctrineId(i)));
    WriteLn('      - ', DocWeaknesses(TDoctrineId(i)));
  end;

  repeat
    raw := LowerStr(Ask(PS('Select doctrine (1-7, or Enter for native): ')));
    if raw = 'q' then Exit;
    if Length(raw) = 0 then Break;
    if ParseLong(raw, v) and (v >= 1) and (v <= DOCTRINE_COUNT) then
    begin
      chosenDoc := TDoctrineId(v - 1);
      Break;
    end;
    WriteLn(PS('Please enter 1-7 or press Enter.'));
  until False;

  if gHasSeed then
    seed := gFixedSeed
  else
  begin
    GetTime(hr_, mn_, sc_, hs_);
    seed := 100 + LongInt(hr_) * 3600 + LongInt(mn_) * 60 + LongInt(sc_) * 100 + hs_;
  end;

  if gWorld <> nil then
  begin
    gWorld^.FreeAll;
    Dispose(gWorld);
  end;
  gWorld := CreateNewWorld(chosenNat, chosenDoc, seed, 50);
  WriteLn;
  WriteLn(PS('You now rule '), NationName(chosenNat), PS(' under the '), DocName(chosenDoc),
          PS(' tradition!'));
  SfxNewYear;
  if GfxAvailable then
    GfxShowCity(gWorld, gWorld^.Nations[chosenNat]);
  SetupNewGame := True;
end;

{ Offers to save, then says where to go; '' means the player stays in the game }
function LeavePrompt(w: PWorld; const ch: string): string;
var
  ans: string;
begin
  LeavePrompt := '';
  ans := LowerStr(Ask(PS('Save before leaving? (y = save, n = leave unsaved, Enter = stay): ')));
  if ans = 'y' then
  begin
    if not SaveMenu(w) then Exit;
  end
  else if (ans <> 'n') and (ans <> 'q') then Exit;
  if ch = 't' then LeavePrompt := 'title'
  else LeavePrompt := 'quit';
end;

function FieldCampMenu(w: PWorld; p: PNation): string;
var
  c: PCampaign;
  ch, msg: string;
  pick: Integer;
begin
  c := w^.FindCampaignById(p^.RulerCampId);
  WriteLn;
  WriteLn(PS('  FIELD CAMP ORDERS (You are away from the capital)'));
  if c = nil then
  begin
    Include(p^.Flags, nfRulerInCapital);
    p^.RulerCampId := 0;
    FieldCampMenu := 'advance';
    Exit;
  end;
  repeat
    Write('  Campaign #', c^.Id, ': ', FmtComma(c^.Troops), ' troops vs ',
          NationShort(c^.Defender), ' (', ObjectiveName(c^.Objective), ', Prog ',
          FmtFx0(c^.Progress), '%, Sup ', FmtFx0(c^.SupplyLevel), '%');
    if c^.MarchYearsLeft > 0 then Write(PS(', Marching 1y'));
    if c^.DeadOfSickness > 0 then Write(PS(', Fever -'), FmtComma(c^.DeadOfSickness));
    WriteLn(')');
    if c^.SupplyLevel < FxI(45) then
      WriteLn(PS('  *** STARVING: Short supplies causing desertion! Switch to Forage [s] or Recall. ***'));
    WriteLn(PS('  [1] Stay with Army & Advance Year   [4] Reference Map   [7] Save / Load'));
    WriteLn(PS('  [2] Ride Home to Capital            [5] Realm Ledger    [t] Title Screen'));
    WriteLn(PS('  [3] Recall Campaign & March Home    [6] Chronicle       [q] Quit'));
    if GfxAvailable then
      WriteLn(PS('  [s] Supply Stance   [a] View Field Camp'))
    else
      WriteLn(PS('  [s] Set Supply Stance (Normal / Forage / Tight)'));
    ch := LowerStr(Ask(PS('Camp choice: ')));
    if (ch = '1') or (ch = '') or (ch = '0') then begin FieldCampMenu := 'advance'; Exit; end
    else if ch = '2' then
    begin
      if LowerStr(Ask(PS('Hand command to ') + c^.GeneralName + PS(' and ride home? (y/n): '))) = 'y' then
      begin
        RulerComesHome(w, c);
        WriteLn(PS('  You hand command to '), c^.GeneralName, PS(' and ride for '),
                NationCapital(p^.Id), '.');
        FieldCampMenu := 'advance'; Exit;
      end;
    end
    else if ch = '3' then
    begin
      if LowerStr(Ask(PS('Recall the host and end this campaign? (y/n): '))) = 'y' then
      begin
        RecallCampaign(w, c);
        WriteLn(PS('  Bugles sound the recall! The host turns homeward.'));
        FieldCampMenu := 'advance'; Exit;
      end;
    end
    else if ch = 's' then
    begin
      pick := PickIdx(PS('  [1] Normal Depot  [2] Forage Countryside  [3] Tight Rations: '), 3);
      if pick >= 0 then PrintRes(SetCampSupplyMode(w, c^.Id, TSupplyMode(pick), msg), msg);
    end
    else if (ch = 'a') and GfxAvailable then
      GfxShowArt(GFX_SC_CAMP, 'THE FIELD CAMP',
                 FmtComma(c^.Troops) + ' troops vs ' + NationShort(c^.Defender),
                 'Supply ' + FmtFx0(c^.SupplyLevel) + '% | Progress ' + FmtFx0(c^.Progress) + '%')
    else if ch = '4' then PrintASCIIMap(w)
    else if ch = '5' then ShowLedger(w, p)
    else if ch = '6' then ShowChronicle(w)
    else if ch = '7' then
    begin
      if SaveOrLoadSubmenu(w) then begin FieldCampMenu := 'reload'; Exit; end;
    end
    else if (ch = 'q') or (ch = 't') then
    begin
      msg := LeavePrompt(w, ch);
      if Length(msg) > 0 then begin FieldCampMenu := msg; Exit; end;
    end;
  until False;
end;

function CapitalCouncilMenu(w: PWorld; p: PNation): string;
var
  ch: string;
begin
  repeat
    WriteLn;
    WriteLn(PS('  ANNUAL COUNCIL MENU'));
    WriteLn(PS('  [1] Domestic Policy & Civic Stewardship'));
    WriteLn(PS('  [2] Technology & Invention Patronage'));
    WriteLn(PS('  [3] Military, Fleet, Campaigns & Doctrine Reform'));
    WriteLn(PS('  [4] Diplomacy & Foreign Realms'));
    WriteLn(PS('  [5] View Reference Map'));
    WriteLn(PS('  [6] Detailed Realm & Economic Ledger'));
    WriteLn(PS('  [7] Save / Load Game'));
    WriteLn(PS('  [8] Religion, Temples & Priesthood'));
    WriteLn(PS('  [9] Read the Chronicle'));
    WriteLn(PS('  [b] Hear the Spring Briefing Again'));
    WriteLn(PS('  [c] Look Out Over the City'));
    if GfxAvailable then
      WriteLn(PS('  [a] Scenes & Art Gallery'));
    WriteLn(PS('  [v] Text Detail: '), TextModeLabel);
    WriteLn(PS('  [0] End Year & Play Out Consequences'));
    WriteLn(PS('  [t] Title Screen   [q] Quit Game'));
    ch := LowerStr(Ask(PS('Council choice: ')));
    if (ch = '0') or (ch = '') then begin CapitalCouncilMenu := 'advance'; Exit; end
    else if ch = '1' then MenuDomestic(w, p)
    else if ch = '2' then MenuTech(p)
    else if ch = '3' then MenuMilitary(w, p)
    else if ch = '4' then MenuDiplomacy(w, p)
    else if ch = '5' then PrintASCIIMap(w)
    else if ch = '6' then ShowLedger(w, p)
    else if ch = '7' then
    begin
      if SaveOrLoadSubmenu(w) then begin CapitalCouncilMenu := 'reload'; Exit; end;
    end
    else if ch = '8' then MenuReligion(w, p)
    else if ch = '9' then ShowChronicle(w)
    else if ch = 'b' then PrintBriefing(w, p)
    else if ch = 'c' then PrintCityView(w, p)
    else if ch = 'a' then ShowArtGallery(w, p)
    else if ch = 'v' then
    begin
      gVerbose := not gVerbose;
      PrintRes(True, PS('Text detail switched to ') + TextModeLabel + '.');
    end
    else if (ch = 'q') or (ch = 't') then
    begin
      ch := LeavePrompt(w, ch);
      if Length(ch) > 0 then begin CapitalCouncilMenu := ch; Exit; end;
    end;
  until False;
end;

function MainLoop: string;
var
  p: PNation;
  outcome: string;
  before: TYearStart;
  opts: TSimOptions;
  sum: PYearSummary;
  depNotes: TNoteList;
begin
  repeat
    TrackMem;
    p := gWorld^.Nations[gWorld^.Core.PlayerId];
    if gWorld^.Core.GameOver then
    begin
      PrintEndgameChronicle(gWorld);
      if (not p^.IsAlive) or (LowerStr(Ask(PS('Continue in Endless Mode? (y/n): '))) <> 'y') then
      begin
        MainLoop := 'title';
        Exit;
      end;
      gWorld^.Core.EndlessMode := True;
      gWorld^.Core.GameOver := False;
      Continue;
    end;

    PrintBanner(gWorld, p);
    if not p^.RulerInCap then
    begin
      depNotes.Init;
      DeputySpring(gWorld, depNotes);
      depNotes.Clear;
      outcome := FieldCampMenu(gWorld, p);
    end
    else
    begin
      PrintBriefing(gWorld, p);
      outcome := CapitalCouncilMenu(gWorld, p);
    end;

    if (outcome = 'quit') or (outcome = 'title') then
    begin
      MainLoop := outcome;
      Exit;
    end;
    if outcome = 'reload' then Continue;

    CaptureYearStart(p, before);
    FillChar(opts, SizeOf(opts), 0);
    opts.VisitPrompt := CbVisitPrompt;
    opts.TacticChooser := CbTacticChooser;
    opts.PostVisitStay := CbPostStay;
    opts.DeputyAlreadyRan := True;
    opts.BattleAnnounce := CbBattleAnn;
    opts.PreBattleBrief := CbPreBrief;
    opts.TransitPrompt := CbTransit;
    opts.MilitiaPrompt := CbMilitia;
    opts.EnvoyPrompt := CbEnvoy;

    New(sum);
    SimulateYear(gWorld, opts, sum^);
    TrackMem;
    PrintYearSummary(gWorld, gWorld^.Nations[gWorld^.Core.PlayerId], before, sum^);
    sum^.Done;
    Dispose(sum);
    PagerBreak(PS('  -- End of the year. Any key for the spring --'));
  until False;
end;

procedure ParseGfxVal(const val: string);
begin
  gGfxArgSet := True;
  if (val = 'none') or (val = 'mda') or (val = 'text') or (val = '0') then gGfxMode := GFX_NONE
  else if (val = 'cga16') or (val = '1') then gGfxMode := GFX_CGA16
  else if (val = 'cga4') or (val = 'cga') or (val = '2') then gGfxMode := GFX_CGA4
  else if (val = 'tandy') or (val = 'tandy320') or (val = 'pcjr') or (val = '3') then
    gGfxMode := GFX_TANDY320
  else if (val = 'tandy160') or (val = 'pcjr160') or (val = '4') then gGfxMode := GFX_TANDY160
  else if (val = 'ega') or (val = 'ega320') or (val = 'vga') or (val = '5') then
    gGfxMode := GFX_EGA320
  else gGfxMode := DetectBestGfx;
end;

procedure ParseSndVal(const val: string);
begin
  gSndArgSet := True;
  if (val = 'none') or (val = 'off') or (val = '0') then gSndMode := SND_NONE
  else if (val = 'spk') or (val = 'speaker') or (val = 'pc') or (val = '1') then
    gSndMode := SND_SPEAKER
  else if (val = 'tandy') or (val = 'pcjr') or (val = 'psg') or (val = '2') then
    gSndMode := SND_TANDY
  else gSndMode := DetectBestSound;
end;

procedure ParseArgs;
var
  i: Integer;
  arg: string;
  v: LongInt;
begin
  gSaveDir := 'saves';
  gHasSeed := False;
  gShowMem := False;
  gLoadPath := '';
  gGfxArgSet := False;
  gSndArgSet := False;
  gRunGfxTest := False;
  gDumpVram := False;
  gPlayScript := '';
  i := 1;
  while i <= ParamCount do
  begin
    arg := LowerStr(ParamStr(i));
    if (arg = '--seed') or (arg = '-seed') then
    begin
      Inc(i);
      if (i <= ParamCount) and ParseLong(ParamStr(i), v) then
      begin gFixedSeed := v; gHasSeed := True; end;
    end
    else if (arg = '--load') or (arg = '-load') then
    begin
      Inc(i);
      if i <= ParamCount then gLoadPath := ParamStr(i);
    end
    else if (arg = '--save-dir') or (arg = '-savedir') then
    begin
      Inc(i);
      if i <= ParamCount then gSaveDir := ParamStr(i);
    end
    else if (arg = '--mem') or (arg = '-mem') then
      gShowMem := True
    else if (arg = '--brief') or (arg = '-brief') or (arg = '--short') or (arg = '-short') then
      gVerbose := False
    else if (arg = '--verbose') or (arg = '-verbose') then
      gVerbose := True
    else if (arg = '--nogfx') or (arg = '-nogfx') then
      ParseGfxVal('none')
    else if (arg = '--nosnd') or (arg = '-nosnd') then
      ParseSndVal('none')
    else if Copy(arg, 1, 6) = '--gfx=' then
      ParseGfxVal(Copy(arg, 7, 32))
    else if (arg = '--gfx') or (arg = '-gfx') then
    begin
      Inc(i);
      if i <= ParamCount then ParseGfxVal(LowerStr(ParamStr(i)));
    end
    else if Copy(arg, 1, 6) = '--snd=' then
      ParseSndVal(Copy(arg, 7, 32))
    else if (arg = '--snd') or (arg = '-snd') then
    begin
      Inc(i);
      if i <= ParamCount then ParseSndVal(LowerStr(ParamStr(i)));
    end
    else if (arg = '--gfxtest') or (arg = '-gfxtest') then
      gRunGfxTest := True
    else if (arg = '--dumpvram') or (arg = '-dumpvram') then
      gDumpVram := True
    else if (arg = '--gfxplay') or (arg = '-gfxplay') then
    begin
      Inc(i);
      if i <= ParamCount then gPlayScript := ParamStr(i);
    end;
    Inc(i);
  end;
end;

var
  choice, err: string;
  w2: PWorld;
begin
  {$IFNDEF FPC}
    {$IFDEF OVERLAY}
      OvrInit('KALYRIA.OVR');
      if OvrResult <> ovrOk then
      begin
        WriteLn('Overlay init failed: ', OvrResult);
        Halt(1);
      end;
      OvrSetBuf(98304);
    {$ENDIF}
    gStartMem := MemAvail;
    gMinMemAvail := gStartMem;
  {$ENDIF}

  gWorld := nil;
  ParseArgs;

  if StdoutIsTTY and (not gRunGfxTest) and (Length(gPlayScript) = 0) then
  begin
    WriteLn('KALYRIA: CHRONICLES OF THE LONG DESCENT  (IBM PC / DOS)');
    WriteLn('Unrolling the chronicle... loading overlays, strings & artwork.');
  end;

  {$IFNDEF FPC}
  if not PoolInit('KALYPAS.STR') then
  begin
    WriteLn('Fatal: cannot open KALYPAS.STR');
    Halt(1);
  end;
  {$ENDIF}

  if StdinIsTTY and StdoutIsTTY then PagerInstall;

  GfxOpen(ParamStr(0));
  if not gGfxReady then gGfxMode := GFX_NONE;

  if gRunGfxTest then
  begin
    if not gGfxArgSet then
    begin
      if gGfxReady then gGfxMode := DetectBestGfx else gGfxMode := GFX_NONE;
    end;
    if not gSndArgSet then gSndMode := DetectBestSound;
    RunGfxSmokeTest;
    GfxClose;
    SndSilence;
    {$IFNDEF FPC}PoolDone;{$ENDIF}
    Halt(0);
  end;

  if (Length(gLoadPath) = 0) and (Length(gPlayScript) = 0) and
     StdinIsTTY and (not gGfxArgSet) and (not gSndArgSet) then
    HardwareSetupMenu;

  if Length(gPlayScript) > 0 then
  begin
    if not gGfxArgSet then
    begin
      if gGfxReady then gGfxMode := DetectBestGfx else gGfxMode := GFX_NONE;
    end;
    GfxOpenPlayScript(gPlayScript);
  end;

  if GfxUiActive then
  begin
    if GuiAppLoop(gHasSeed, gFixedSeed, gLoadPath) then
    begin
      GfxClosePlayScript;
      GfxClose;
      SndSilence;
      {$IFNDEF FPC}
      PoolDone;
      if gShowMem then
        WriteLn('TP7 MEM start=', gStartMem, ' minAvail=', gMinMemAvail,
                ' peakHeap=', gStartMem - gMinMemAvail);
      {$ENDIF}
      Halt(0);
    end;
  end;

  if Length(gLoadPath) > 0 then
  begin
    w2 := LoadWorldBin(gLoadPath, err);
    if w2 = nil then
      WriteLn('Failed to load ', gLoadPath, ': ', err)
    else
    begin
      gWorld := w2;
      WriteLn(PS('Loaded save from '), gLoadPath, ' (Year ', gWorld^.Core.Year, ').');
      if MainLoop = 'quit' then
      begin
        gWorld^.FreeAll; Dispose(gWorld); gWorld := nil;
        GfxClose; SndSilence;
        {$IFNDEF FPC}PoolDone;{$ENDIF}
        if gShowMem then
          WriteLn('TP7 MEM start=', gStartMem, ' minAvail=', gMinMemAvail,
                  ' peakHeap=', gStartMem - gMinMemAvail);
        Halt(0);
      end;
    end;
  end;

  SfxTitle;
  if GfxAvailable then
    GfxShowArt(GFX_TITLE, 'KALYRIA: THE LONG DESCENT',
               'A Chronicle of Classical States', 'and Their Long Descent');

  Hr('=', 78);
  WriteLn(PS('  KALYRIA: CHRONICLES OF THE LONG DESCENT (Turbo Pascal 7.0 16-bit)'));
  WriteLn(PS('  A Chronicle of Classical States, Their Grandeur, and Their Long Descent'));
  Hr('=', 78);
  PrintTitleMenu;

  repeat
    choice := LowerStr(Ask(PS('Select option: ')));
    if (choice = '1') or (choice = '') then
    begin
      if SetupNewGame then
      begin
        if MainLoop = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
      PrintTitleMenu;
    end
    else if choice = '2' then
    begin
      if LoadMenu then
      begin
        if MainLoop = 'quit' then Break;
      end;
      if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
      PrintTitleMenu;
    end
    else if choice = '3' then
    begin
      PrintASCIIMap(nil);
      PrintTitleMenu;
    end
    else if choice = 'v' then
    begin
      gVerbose := not gVerbose;
      PrintRes(True, PS('Text detail switched to ') + TextModeLabel + '.');
      PrintTitleMenu;
    end
    else if choice = 'g' then
    begin
      if not gGfxReady then
        PrintRes(False, PS('KALYRIA.GFX not found; graphics unavailable.'))
      else
      begin
        gGfxMode := GfxNextMode(gGfxMode);
        if GfxUiActive then
        begin
          if GuiAppLoop(gHasSeed, gFixedSeed, '') then Break;
        end;
        PrintRes(True, PS('Graphics switched to ') + GfxModeName(gGfxMode) + '.');
      end;
      PrintTitleMenu;
    end
    else if choice = 's' then
    begin
      gSndMode := SndNextMode(gSndMode);
      PrintRes(True, PS('Sound switched to ') + SndModeName(gSndMode) + '.');
      SfxClick;
      PrintTitleMenu;
    end
    else if choice = 'q' then Break;
  until False;

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  GfxClose;
  SndSilence;
  {$IFNDEF FPC}
  PoolDone;
  if gShowMem then
    WriteLn('TP7 MEM start=', gStartMem, ' minAvail=', gMinMemAvail,
            ' peakHeap=', gStartMem - gMinMemAvail);
  {$ENDIF}
end.
