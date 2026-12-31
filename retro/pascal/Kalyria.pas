{$I KDefs.inc}
{$IFNDEF FPC}
  {$M 24576,0,655360}
{$ENDIF}
program Kalyria;

uses
  {$IFNDEF FPC}
    {$IFDEF OVERLAY}Overlay,{$ENDIF}
  {$ENDIF}
  Dos, KFixed, KCore, KStrPool, KTypes, KData, KProse, KProvs, KModels, KRelig, KEcon, KWorks,
  KMil1, KMil2, KMil3, KPol, KAI, KSim, KSave, KChron, KArtMap, KCliBase, KCliMil;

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
    {$O KArtMap}
    {$O KCliBase}
    {$O KCliMil}
  {$ENDIF}
{$ENDIF}

var
  gMinMemAvail: LongInt;
  gStartMem: LongInt;
  gShowMem: Boolean;
  gFixedSeed: LongInt;
  gHasSeed: Boolean;
  gLoadPath: string;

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
  SetupNewGame := True;
end;

function LeavePrompt(w: PWorld; const ch: string): string;
begin
  if LowerStr(Ask(PS('Save before leaving? (y/n): '))) = 'y' then SaveMenu(w);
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
    WriteLn('  Campaign #', c^.Id, ': ', FmtComma(c^.Troops), ' troops vs ',
            NationShort(c^.Defender), ' (', ObjectiveName(c^.Objective), ', Prog ',
            FmtFx0(c^.Progress), '%, Sup ', FmtFx0(c^.SupplyLevel), '%)');
    WriteLn(PS('  [1] Stay with Army & Advance Year   [4] Reference Map   [7] Save / Load'));
    WriteLn(PS('  [2] Ride Home to Capital            [5] Realm Ledger    [t] Title Screen'));
    WriteLn(PS('  [3] Recall Campaign & March Home    [6] Chronicle       [q] Quit'));
    WriteLn(PS('  [s] Set Supply Stance (Normal / Forage / Tight)'));
    ch := LowerStr(Ask(PS('Camp choice: ')));
    if (ch = '1') or (ch = '') or (ch = '0') then begin FieldCampMenu := 'advance'; Exit; end
    else if ch = '2' then
    begin
      RulerComesHome(w, c);
      WriteLn(PS('  You hand command to '), c^.GeneralName, PS(' and ride for '),
              NationCapital(p^.Id), '.');
      FieldCampMenu := 'advance'; Exit;
    end
    else if ch = '3' then
    begin
      RecallCampaign(w, c);
      WriteLn(PS('  Bugles sound the recall! The host turns homeward.'));
      FieldCampMenu := 'advance'; Exit;
    end
    else if ch = 's' then
    begin
      pick := PickIdx(PS('  [1] Normal Depot  [2] Forage Countryside  [3] Tight Rations: '), 3);
      if pick >= 0 then PrintRes(SetCampSupplyMode(w, c^.Id, TSupplyMode(pick), msg), msg);
    end
    else if ch = '4' then PrintASCIIMap(w)
    else if ch = '5' then ShowLedger(w, p)
    else if ch = '6' then ShowChronicle(w)
    else if ch = '7' then
    begin
      if SaveOrLoadSubmenu(w) then begin FieldCampMenu := 'reload'; Exit; end;
    end
    else if (ch = 'q') or (ch = 't') then begin FieldCampMenu := LeavePrompt(w, ch); Exit; end;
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
    else if ch = 'v' then
    begin
      gVerbose := not gVerbose;
      PrintRes(True, PS('Text detail switched to ') + TextModeLabel + '.');
    end
    else if (ch = 'q') or (ch = 't') then begin CapitalCouncilMenu := LeavePrompt(w, ch); Exit; end;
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
  until False;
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
      gVerbose := True;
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

  {$IFNDEF FPC}
  if not PoolInit('KALYPAS.STR') then
  begin
    WriteLn('Fatal: cannot open KALYPAS.STR');
    Halt(1);
  end;
  {$ENDIF}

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
        {$IFNDEF FPC}PoolDone;{$ENDIF}
        if gShowMem then
          WriteLn('TP7 MEM start=', gStartMem, ' minAvail=', gMinMemAvail,
                  ' peakHeap=', gStartMem - gMinMemAvail);
        Halt(0);
      end;
    end;
  end;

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
    else if choice = 'q' then Break;
  until False;

  if gWorld <> nil then begin gWorld^.FreeAll; Dispose(gWorld); gWorld := nil; end;
  {$IFNDEF FPC}
  PoolDone;
  if gShowMem then
    WriteLn('TP7 MEM start=', gStartMem, ' minAvail=', gMinMemAvail,
            ' peakHeap=', gStartMem - gMinMemAvail);
  {$ENDIF}
end.
