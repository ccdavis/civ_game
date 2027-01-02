{ K3OV1.INC -- Overlays 1-4: Title, Setup, Live ASCII Map & Reports }

overlay function OvTitle: Char;
begin
  TermClear;
  ShowTopBar(False);
  WriteLn;
  WriteLn('          A Strategy Game of Classical States & Their Long Descent');
  WriteLn('       Civic Stewardship, Ecology, Trade, Diplomacy & Ancient Warfare');
  WriteLn;
  Hr('-', 78);
  WriteLn('  [1] Begin a New Chronicle');
  WriteLn('  [2] Load a Saved Chronicle (*.SAV)');
  WriteLn('  [3] View ASCII Map of Kalyria');
  WriteLn('  [T] Terminal Mode : ', TermName[gTermMode],
          ' (Plain/ANSI/ADM-3A/VT52)');
  WriteLn('  [P] 22-Line Pager : ', BoolOnOff(gPaging),
          '   |  Disk Prose (KALYRIA.STR): ', BoolOnOff(gHasProse));
  WriteLn('  [Q] Quit to CP/M');
  Hr('=', 78);
  OvTitle := AskChoice('Select option [1-3/T/P/Q]: ');
end;

overlay function OvSetup: Boolean;
var
  natSel, docSel, i: Byte;
  ch: Char;
  tmp: TNation;
  done: Boolean;
  seed: Integer;
  p1, p2: Str76;

  procedure InitNation(nid: Byte; var n: TNation);
  const
    StProv:  array[0..6] of Byte    = (4, 5, 4, 6, 4, 4, 4);
    StTreas: array[0..6] of Integer = (3400, 2400, 1200, 4300, 4100, 1300, 2800);
    StGrain: array[0..6] of Integer = (1100, 1400, 950, 1850, 1200, 1300, 1750);
    StPop:   array[0..6] of Integer = (148, 176, 124, 230, 158, 124, 140);
    StArmy:  array[0..6] of Integer = (4500, 6500, 8200, 10500, 7000, 4200, 5000);
    StFleet: array[0..6] of Integer = (65, 22, 10, 30, 60, 12, 18);
    StCap:   array[0..6] of Integer = (660, 560, 400, 920, 720, 320, 800);
    StStab:  array[0..6] of Integer = (720, 740, 780, 680, 690, 750, 710);
    StTrn:   array[0..6] of Integer = (620, 740, 880, 680, 640, 580, 720);
    StSoil:  array[0..6] of Integer = (640, 780, 540, 820, 600, 740, 880);
    StFor:   array[0..6] of Integer = (580, 660, 620, 560, 480, 900, 520);
    StMine:  array[0..6] of Integer = (660, 680, 740, 780, 640, 620, 600);
    StTax:   array[0..6] of Byte    = (1, 1, 1, 2, 1, 0, 1);
  var
    k: Byte;
  begin
    FillChar(n, SizeOf(n), 0);
    n.Alive := True;
    n.Coastal := True;
    n.Provinces := StProv[nid];
    n.ConqueredBy := NAT_NONE;
    n.Doctrine := nid;
    n.RefTarget := DOC_NONE;
    if nid = 2 then n.ServTerm := 1 else n.ServTerm := 0;
    n.Granaries := StProv[nid] + 2;
    n.RulerInCap := True;
    n.RulerCamp := 255;
    n.LastWea := WEA_NORMAL;
    n.EndowMask := InitEndow[nid];

    n.TaxLv := StTax[nid];
    if nid = 3 then n.LandPol := 3 else n.LandPol := 1;
    if nid = 5 then n.SlavePol := 0 else n.SlavePol := 1;
    n.CoinPol := 0;
    n.CapStance := 1;
    n.WorksFoc := 0;
    n.CaptPol := 0;
    n.TechPat := 1;

    n.Treasury := StTreas[nid];
    n.Grain := StGrain[nid];
    n.GrainCap := n.Granaries * 350;
    n.TotalPop := StPop[nid];
    if nid = 5 then
    begin
      n.Smallhold := MulDiv(n.TotalPop, 72, 100);
      n.Estates := MulDiv(n.TotalPop, 24, 100);
    end
    else if (nid = 2) or (nid = 3) then
    begin
      n.Smallhold := MulDiv(n.TotalPop, 42, 100);
      n.Estates := MulDiv(n.TotalPop, 34, 100);
    end
    else
    begin
      n.Smallhold := MulDiv(n.TotalPop, 56, 100);
      n.Estates := MulDiv(n.TotalPop, 28, 100);
    end;
    n.Slaves := n.TotalPop - n.Smallhold - n.Estates;
    if n.Slaves < 0 then n.Slaves := 0;

    n.Stability := StStab[nid];
    n.Prestige := ClampI(StCap[nid] - 100, 300, 1000);
    if (nid = 2) or (nid = 3) then n.SlaveUnr := 240 else n.SlaveUnr := 120;
    n.WarExh := 0;
    n.Capital := StCap[nid];
    n.Soil := StSoil[nid];
    n.Forests := StFor[nid];
    n.Mines := StMine[nid];
    for k := 0 to 3 do n.Works[k] := MulDiv(StCap[nid], 8, 10);

    n.Troops := StArmy[nid];
    if (nid = 3) or (nid = 6) then n.FastCav := 1200 else n.FastCav := 400;
    if nid = 3 then n.Chariots := 12 else n.Chariots := 0;
    n.Fleet := StFleet[nid];
    n.Training := StTrn[nid];
    n.Cohesion := 860;
    n.Forts := 500 + nid * 30;

    n.GenIdx := nid mod 5;
    n.GenSkill := 6 + (nid mod 3);
    n.GenTrait := nid mod 5;
    n.GenLoy := 760;
    n.DepIdx := (nid + 2) mod 5;
    n.DepSkill := 7;
    n.DepTrait := (nid + 1) mod 5;
    n.DepLoy := 790;

    n.TechFoc := 1 + (nid and 3);
    for k := 0 to 3 do begin n.TechLv[k] := 1; n.TechProg[k] := 200; end;
    if (nid = 0) or (nid = 6) then n.TechLv[3] := 2;
    if nid = 1 then n.TechLv[2] := 2;

    n.StateRel := nid;
    n.RelPol := 1;
    n.RelInf := 620;
    n.RelSat := 660;
    n.RelNet := 640;
    if (nid = 3) or (nid = 6) then n.GreatTemp := 2 else n.GreatTemp := 1;
    for k := 0 to REL_COUNT - 1 do
      if k = nid then n.FaithSh[k] := 76 else n.FaithSh[k] := 4;
  end;

  procedure NewWorld(pid, doc: Byte; seed: Integer);
  var
    a, b: Byte;
  begin
    FillChar(gW, SizeOf(gW), 0);
    gW.Magic := SAVE_MAGIC;
    gW.Year := 1;
    gW.MaxYears := 50;
    gW.PlayerId := pid;
    gW.Climate := 1;
    if seed <= 0 then gW.Rng := 42.0 + pid * 131.0 + doc * 17.0
    else gW.Rng := 1.0 * seed;

    for a := 0 to PROV_COUNT - 1 do gW.ProvOwn[a] := InitProvOwn[a];
    for a := 0 to NAT_COUNT - 1 do
    begin
      InitNation(a, gW.Nat[a]);
      gW.TribOver[a] := NAT_NONE;
      for b := 0 to NAT_COUNT - 1 do
        if a = b then gW.Rel[a, b] := 0
        else gW.Rel[a, b] := RngRange(-22, 18);
    end;
    gW.Nat[pid].Doctrine := doc;
    gW.TradeM[0] := gW.TradeM[0] or BitMask(4);
    gW.TradeM[4] := gW.TradeM[4] or BitMask(0);
    gW.TradeM[1] := gW.TradeM[1] or BitMask(6);
    gW.TradeM[6] := gW.TradeM[6] or BitMask(1);
    gW.TradeM[5] := gW.TradeM[5] or BitMask(1);
    gW.TradeM[1] := gW.TradeM[1] or BitMask(5);
    gW.TradeImp[1] := gW.TradeImp[1] or ENDOW_TIMBER;

    ChronLogReset;
    AddChron('A new ruler ascends in ' + NatShort[pid] + '.');
  end;

begin
  OvSetup := False;
  natSel := 1; { Default: Orestia }
  done := False;
  while not done do
  begin
    InitNation(natSel, tmp);
    TermClear;
    ShowTopBar(False);
    WriteLn('  STEP 1 OF 2: CHOOSE YOUR REALM');
    Hr('-', 78);
    for i := 0 to NAT_COUNT - 1 do
    begin
      if i = natSel then Write('  > ') else Write('    ');
      WriteLn('[', i + 1, '] ', PadR(NatName[i], 33), '  Cap: ', NatCap[i]);
    end;
    Hr('-', 78);
    WriteLn('  SELECTED: ', UpperStr(NatName[natSel]));
    WriteLn('  Provinces:', tmp.Provinces, '  Pop:', FmtPop(tmp.TotalPop),
            '  Gold:', FmtFx0(tmp.Treasury), ' ', NatCurr[natSel],
            '  Army:', FmtComma(tmp.Troops), '  Ships:', tmp.Fleet);
    p1 := LoadProse(STR_NAT_DESC_0 + natSel);
    p2 := LoadProse(STR_NAT_ENDOW_0 + natSel);
    if Length(p1) > 0 then WriteLn('  ', p1);
    if Length(p2) > 0 then WriteLn('  ', p2);
    Hr('-', 78);
    ch := AskChoice('[1-7] Preview Realm  |  [Enter] Confirm  |  [Q] Back: ');
    if (ch >= '1') and (ch <= '7') then
    begin
      i := Ord(ch) - Ord('1');
      if i = natSel then done := True else natSel := i;
    end
    else if ch = #13 then done := True
    else if ch = 'q' then Exit;
  end;

  docSel := natSel;
  done := False;
  while not done do
  begin
    TermClear;
    ShowTopBar(False);
    WriteLn('  STEP 2 OF 2: MILITARY DOCTRINE FOR ', UpperStr(NatShort[natSel]));
    Hr('-', 78);
    for i := 0 to DOC_COUNT - 1 do
    begin
      if i = docSel then Write('  > ') else Write('    ');
      Write('[', i + 1, '] ', PadR(DocName[i], 24),
            ' Hvy:', PadL(FmtInt(DocHvy[i]), 3),
            ' Cav:', PadL(FmtInt(DocCav[i]), 3),
            ' Lgt:', PadL(FmtInt(DocLgt[i]), 3));
      if i = natSel then WriteLn(' (Native)') else WriteLn;
    end;
    Hr('-', 78);
    WriteLn('  SELECTED: ', UpperStr(DocName[docSel]));
    p1 := LoadProse(STR_DOC_BASE + docSel * 2);
    p2 := LoadProse(STR_DOC_BASE + docSel * 2 + 1);
    if Length(p1) > 0 then WriteLn('  ', p1);
    if Length(p2) > 0 then WriteLn('  ', p2);
    Hr('-', 78);
    ch := AskChoice('[1-7] Doctrine | [Enter] Begin | [Q] Back: ');
    if (ch >= '1') and (ch <= '7') then
    begin
      i := Ord(ch) - Ord('1');
      if i = docSel then done := True else docSel := i;
    end
    else if ch = #13 then done := True
    else if ch = 'q' then Exit;
  end;

  if gHasFixedSeed then seed := gFixedSeed
  else seed := 42 + natSel * 131 + docSel * 17;
  NewWorld(natSel, docSel, seed);
  OvSetup := True;
end;

overlay function OvMap(inGame: Boolean; var envoyNat: Byte): Char;
var
  i, j: Byte;
  ch: Char;
  pid: Byte;
  mark: Str8;
  warS: Str36;
  hasCamp: Boolean;

  procedure PrintAsciiMap;
  begin
    PagerLn('                     THE CONTINENT OF KALYRIA & GULF OF SARON');
    PagerLn('  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~');
    PagerLn('   ~  MYRTOAN             _.-~~-._      _.-~~-._    ^^^ NORTHERN TIMBER ^^^');
    PagerLn('     ~ OCEAN            .''  &&&   ''-..-'' && /\  ''-.    &&  /\  /\  Copper');
    PagerLn('   ~               _.-''/  *Branford  &&    /  \    ''-.._ /  \/  \ Hills');
    PagerLn('        _.-.     .''   |  [VELDRIA] \      /    \  Twin  ''-/   /\   ''-.__.-''');
    PagerLn('   ~   ( /\ )    \     \  ~~Bran R. \    /      \ Rivers :   /  \  Eastern');
    PagerLn('        ''--''      ''.   _''-._ . . . . \  / . . . .\ . . . : .''    ''. Plains');
    PagerLn('     Ostrakon Isle  \ /     :         \/          \     .''         ''.');
    PagerLn('       _.-~~-.       v Sound:  &&     ||   Great   |  .''   [ARDASHA]  :');
    PagerLn('     .'' *Kyme \  _.-''  of   :         ||   River   : /  *Susa-Kalyr=====');
    PagerLn('    / [THALASSOS]     Kyme .''  [ORESTIA]   Halyx  : /=====Royal Road====');
    PagerLn('    \   /\    / ~  _.-~~~-''   *Orestium    ||=====+          Steppe');
    PagerLn('     ''.Cape  / ~  /  Gulf     /\     ||    ||    /:\         Marches');
    PagerLn('   ~   \Lykos|   |  of Saron    \    ||  /\||/\ / : ''._');
    PagerLn('     ~  ''---''  ~ |         _..--+\/\||/Iron Pass :    ''-._');
    PagerLn('   ~   (.)  ~    \   /\   /  /\  :   ||    ||  \   :       ''-._');
    PagerLn('     ~    ~   ~   | /  \ | [KRATOS]  || /\ || /\\   ''._ [SOLYMA]''-._');
    PagerLn('       _.-~-._  ~ |/ /\ \| *Lakedor  : /  \||/  \:     *Heliopolis  ''-.');
    PagerLn('   ~ .''  /\   ''-. \ Highland Basin  : / Terraced \:   ~ Oasis Canals');
    PagerLn('    / *Qart-    /  \  /\      _.-.  :   Foothills :    ~~~  // || \\');
    PagerLn('   |  Hadasht  / ~  ''._   _.-''    ''-:_           _:_      _//_||_\\_ ~');
    PagerLn('    \ [QART-  ''-.  (.) ''-''   ~   ~    ''~-.___.-~''   ''~-..-'' Halyx Delta');
    PagerLn('     ''MELQART]--''   (.)   Barrier Isles   SOUTHERN SEA');
    PagerLn('  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~');
    PagerLn('  Legend: * Capital  [REALM]  :..: Borders  /\/\ Mts  && Woods  === Roads');
  end;

begin
  envoyNat := NAT_NONE;
  OvMap := 'h';
  TermClear;
  ShowTopBar(inGame);
  PagerReset;
  PrintAsciiMap;
  if not inGame then
  begin
    PressEnter('[Enter] Return to Title');
    Exit;
  end;

  pid := gW.PlayerId;
  PagerLn('');
  PagerLn('  REALMS (Year ' + FmtInt(gW.Year) + ' | Climate: ' + ClimName[gW.Climate] +
          ') -- Press 1-7 for Envoys:');
  for i := 0 to NAT_COUNT - 1 do
  begin
    if i = pid then mark := 'YOU'
    else if not gW.Nat[i].Alive then mark := ' X '
    else mark := ' ' + FmtInt(i + 1) + ' ';
    warS := '';
    if gW.TribOver[i] <> NAT_NONE then warS := ' TRB:' + NatTag[gW.TribOver[i]];
    for j := 0 to NAT_COUNT - 1 do
      if AtWar(i, j) then
      begin
        if Length(warS) < 22 then warS := warS + ' W:' + NatTag[j];
      end;
    PagerLn('  [' + mark + '] ' + PadR(NatShort[i], 12) +
            ' P:' + PadL(FmtInt(gW.Nat[i].Provinces), 2) +
            ' Pop:' + PadL(FmtPop(gW.Nat[i].TotalPop), 5) +
            ' Arm:' + PadL(FmtComma(gW.Nat[i].Troops), 6) +
            ' Rel:' + PadL(FmtSgn(gW.Rel[pid, i]), 4) + warS);
  end;

  hasCamp := False;
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active then
    begin
      if not hasCamp then
      begin
        PagerLn('');
        PagerLn('  ACTIVE CAMPAIGNS:');
        hasCamp := True;
      end;
      PagerLn('   -> ' + NatShort[gW.Camps[i].Attacker] + ' vs ' +
              NatShort[gW.Camps[i].Defender] + ' (' + ObjName[gW.Camps[i].Objective] +
              ', ' + FmtComma(gW.Camps[i].Troops) + ', ETA ' +
              FmtInt(gW.Camps[i].TurnsLeft) + 'y)');
    end;

  Hr('-', 78);
  ch := AskChoice('[Enter/H] Council  [1-7] Envoys  [B] Brief  [0] EndYr: ');
  if ch = '0' then OvMap := '0'
  else if ch = 'b' then OvMap := 'b'
  else if (ch >= '1') and (ch <= '7') then
  begin
    i := Ord(ch) - Ord('1');
    if (i <> pid) and gW.Nat[i].Alive then
    begin
      envoyNat := i;
      OvMap := 'e';
    end;
  end;
end;

{ mode: 1=Ledger, 2=Spring Briefing, 3=Chronicle, 4=City View }
overlay function OvReports(mode: Byte): Char;
var
  pid, i, cnt, idx: Byte;
  gr: TGreerRep;
  gb: TGrainRep;
  blk: TBlockInfo;
  acts: array[0..8] of Char;
  ch: Char;
  k, mc, mg, mm, cc, cg: Integer;
  tribS, impS: Str64;
  p1, p2: Str76;
begin
  pid := gW.PlayerId;
  OvReports := 'h';
  TermClear;
  ShowTopBar(True);
  PagerReset;

  if mode = 1 then
  begin
    CalcGreer(pid, gr);
    CalcGrain(pid, gb);
    CalcMountedUpkeep(pid, mc, mg, mm);
    CalcCampUpkeep(pid, cc, cg);
    PagerLn('  REALM & ECONOMIC LEDGER -- Year ' + FmtInt(gW.Year) +
            ' | Weather: ' + WeaName[gW.Nat[pid].LastWea]);
    PagerLn('  --------------------------------------------------------------------------');
    PagerLn('  CIVIC OUTPUT vs MAINTENANCE (WarDis -' + FmtInt(gr.WarDisPct) +
            '% | Aqueducts ' + FmtInt(gr.AqCovPct) + '%):');
    PagerLn('    Output: ' + FmtFx1(gr.Prod) + ' (Agri ' + FmtFx1(gr.OutAgri) +
            ' | Craft ' + FmtFx1(gr.OutCraft) + ' | Works ' + FmtFx1(gr.OutCap) +
            ' | Trade ' + FmtFx1(gr.OutTrade) + ')');
    PagerLn('    Maint:  ' + FmtFx1(gr.Maint) + ' (Base ' + FmtFx1(gr.MBase) +
            ' | Comp ' + FmtFx1(gr.MComp) + ' | Mil ' + FmtFx1(gr.MMil) + ')');
    PagerLn('    Net:    ' + FmtSFx1(gr.Surplus) + ' | Depletion +' +
            FmtFx1(gr.DepPct) + '% | WarExh ' + FmtFx0(gW.Nat[pid].WarExh));
    PagerLn('  POPULATION & SUPPLIES:');
    PagerLn('    Classes: Smallhold ' + FmtPop(gW.Nat[pid].Smallhold) +
            ' | Estates ' + FmtPop(gW.Nat[pid].Estates) +
            ' | Slaves ' + FmtPop(gW.Nat[pid].Slaves));
    PagerLn('    Harvest ' + FmtFx1(gb.Harvest) + 'k + Trade ' + FmtSFx1(gb.TradeIn) +
            'k - Need ' + FmtFx1(gb.Need) + 'k = ' + FmtSFx1(gb.Net) + 'k/yr');
    impS := 'Timber:';
    if HasTimber(pid) then impS := impS + 'OK' else impS := impS + 'SCARCE';
    impS := impS + '  Ore:';
    if HasOre(pid) then impS := impS + 'OK' else impS := impS + 'SCARCE';
    PagerLn('    Soil:' + FmtFx0(gW.Nat[pid].Soil) + ' For:' + FmtFx0(gW.Nat[pid].Forests) +
            ' Min:' + FmtFx0(gW.Nat[pid].Mines) + ' Unr:' + FmtFx0(gW.Nat[pid].SlaveUnr) +
            ' | ' + impS);
    if (mc > 0) or (cc > 0) then
      PagerLn('    Field/Mounted Upkeep: Coin ' + FmtFx1(mc + cc) +
              'c/yr | Grain ' + FmtFx1(mg + cg) + 'k/yr');
    tribS := '';
    if gW.TribOver[pid] <> NAT_NONE then
      tribS := 'Paying ' + FmtFx0(gW.TribAmt[pid]) + 'c/yr -> ' + NatShort[gW.TribOver[pid]];
    for i := 0 to NAT_COUNT - 1 do
      if gW.TribOver[i] = pid then
      begin
        if Length(tribS) > 0 then tribS := tribS + ' | ';
        tribS := tribS + '+' + FmtFx0(gW.TribAmt[i]) + 'c/yr from ' + NatShort[i];
      end;
    if Length(tribS) > 0 then PagerLn('  TRIBUTE: ' + tribS);
    PagerLn('  WORLD COMPARISON:');
    PagerLn('    Realm          Prv   Pop    Coin    Army  Fleet  Cap  Rel');
    for i := 0 to NAT_COUNT - 1 do
      if not gW.Nat[i].Alive then
        PagerLn('    ' + PadR(NatShort[i], 14) + ' [CONQUERED]')
      else
        PagerLn('    ' + PadR(NatShort[i], 14) +
                PadL(FmtInt(gW.Nat[i].Provinces), 4) +
                PadL(FmtPop(gW.Nat[i].TotalPop), 7) +
                PadL(FmtFx0(gW.Nat[i].Treasury), 7) +
                PadL(FmtComma(gW.Nat[i].Troops), 8) +
                PadL(FmtInt(gW.Nat[i].Fleet), 6) +
                PadL(FmtFx0(gW.Nat[i].Capital), 5) +
                PadL(FmtSgn(gW.Rel[pid, i]), 5));
    PressEnter('[Enter] Return to Council Hall');
  end
  else if mode = 2 then
  begin
    CalcGreer(pid, gr);
    CalcGrain(pid, gb);
    CalcBlockade(pid, blk);
    WriteLn('  YEAR ', gW.Year, ' SPRING BRIEFING -- Deputy ',
            DepNames[gW.Nat[pid].DepIdx], ' | Weather: ', WeaName[gW.Nat[pid].LastWea]);
    Hr('-', 78);
    if gW.DepLetCnt > 0 then
    begin
      WriteLn('  DEPUTY REGENCY DISPATCH (while you led the field):');
      for i := 0 to gW.DepLetCnt - 1 do WriteLn('    - ', gW.DepLet[i]);
      Hr('-', 78);
    end;
    cnt := 0;
    if gW.Nat[pid].Troops = 0 then
    begin
      acts[cnt] := '3'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] ! No soldiers! Recruit immediately -> Marshal');
    end;
    if gr.Surplus < 0 then
    begin
      acts[cnt] := 'w'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] ! Maintenance crisis -> Public Works');
    end;
    if (gW.Nat[pid].Grain < 300) or (gb.Net < -80) then
    begin
      acts[cnt] := '1'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] ! Granaries falling -> The Steward');
    end;
    if gW.Nat[pid].Treasury < 400 then
    begin
      acts[cnt] := '1'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] * Treasury running low -> The Steward');
    end;
    if gW.Nat[pid].Stability < 480 then
    begin
      acts[cnt] := '1'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] ! Stability fragile -> Hold Festival');
    end;
    if AnyWar(pid) then
    begin
      acts[cnt] := '3'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] ! Realm AT WAR! Review armies -> Marshal');
    end;
    if blk.SevPct >= 15 then
    begin
      acts[cnt] := '3'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] ! Naval blockade active -> Sortie at Marshal');
    end;
    if gW.Nat[pid].HasPet and (not gW.Nat[pid].PetAcc) then
    begin
      acts[cnt] := '5'; cnt := cnt + 1;
      WriteLn('  [', cnt, '] * Priesthood petition awaits -> The Temple');
    end;
    if cnt = 0 then
      WriteLn('  * The realm stands in fair order; granaries, works, and borders are steady.');
    Hr('-', 78);
    if cnt = 1 then
      ch := AskChoice('[Enter/H] Council  [M] Map  [1] Open Alert: ')
    else if cnt > 1 then
      ch := AskChoice('[Enter/H] Council  [M] Map  [1-' + FmtInt(cnt) + '] Open Alert: ')
    else
      ch := AskChoice('[Enter/H] Council Hall  [M] Live Map: ');
    if ch = 'm' then OvReports := 'm'
    else if (ch >= '1') and ((Ord(ch) - Ord('1')) < cnt) then
      OvReports := acts[Ord(ch) - Ord('1')];
  end
  else if mode = 3 then
  begin
    PagerLn('  CHRONICLE OF KALYRIA (newest first)');
    PagerLn('  --------------------------------------------------------------------------');
    mc := ChronLogCount;
    if mc > 0 then
    begin
      for k := mc - 1 downto 0 do
        PagerLn('  * ' + ChronLogRead(k));
    end
    else if gW.ChronCnt = 0 then
      PagerLn('  The chronicle is yet unwritten.')
    else
      for k := gW.ChronCnt - 1 downto 0 do
      begin
        idx := (gW.ChronHead + k) mod MAX_CHRON;
        PagerLn('  * ' + gW.Chron[idx]);
      end;
    PressEnter('[Enter] Return to Council Hall');
  end
  else
  begin
    WriteLn('  VIEW OVER ', UpperStr(NatCap[pid]),
            ' (Weather: ', WeaName[gW.Nat[pid].LastWea],
            ', Stage ', gW.Nat[pid].CollStage, ')');
    Hr('-', 78);
    p1 := LoadProse(STR_CITY_BASE + gW.Nat[pid].CollStage * 2);
    p2 := LoadProse(STR_CITY_BASE + gW.Nat[pid].CollStage * 2 + 1);
    if Length(p1) > 0 then WriteLn('  ', p1);
    if Length(p2) > 0 then WriteLn('  ', p2);
    p1 := LoadProse(STR_WEA_BASE + gW.Nat[pid].LastWea);
    if Length(p1) > 0 then
    begin
      WriteLn;
      WriteLn('  ', p1);
    end;
    WriteLn;
    WriteLn('  Forts:', FmtFx0(gW.Nat[pid].Forts),
            '  Roads:', FmtFx0(gW.Nat[pid].Works[0]),
            '  Canals:', FmtFx0(gW.Nat[pid].Works[1]),
            '  Aqueducts:', FmtFx0(gW.Nat[pid].Works[2]),
            '  Harbors:', FmtFx0(gW.Nat[pid].Works[3]));
    WriteLn('  Temples of ', RelShort[gW.Nat[pid].StateRel],
            ' (Network ', FmtFx0(gW.Nat[pid].RelNet),
            ', Great Temples ', gW.Nat[pid].GreatTemp, ')');
    PressEnter('[Enter] Return to Council Hall');
  end;
end;
