{ K5OV3.INC -- Overlays 9-11: Marshal, Campaign Launch (Transit/Counsel) & Save/Load }

overlay function OvMarshal: Byte;
var
  pid: Byte;
  ch, sub: Char;
  blk: TBlockInfo;
  lastMsg: Str64;
  done: Boolean;
  v, cost, gr, availT, maxAdd, shipC: Integer;
begin
  pid := gW.PlayerId;
  OvMarshal := 0;
  lastMsg := '';
  done := False;
  while not done do
  begin
    CalcBlockade(pid, blk);
    availT := HomeTroops(pid);
    if HasTimber(pid) then shipC := 140 else shipC := 180;
    TermClear;
    ShowTopBar(True);
    Write('  THE MARSHAL -- ', DocShort[gW.Nat[pid].Doctrine]);
    if gW.Nat[pid].ServTerm = 1 then Write(' (25-yr)') else Write(' (4-yr)');
    WriteLn(' | Home:', FmtComma(availT), ' Trn:', FmtFx0(gW.Nat[pid].Training),
            ' Coh:', FmtFx0(gW.Nat[pid].Cohesion), ' Flt:', gW.Nat[pid].Fleet);
    if blk.SevPct >= 15 then
      WriteLn('  ! BLOCKADED by ', NatShort[blk.Blockader], ' (', blk.SevPct,
              '%) -> Press [B] to Sortie!')
    else
      WriteLn('  Gen: ', GenNames[gW.Nat[pid].GenIdx], ' (',
              TraitName[gW.Nat[pid].GenTrait], ', Sk ', gW.Nat[pid].GenSkill,
              ', W/L ', gW.Nat[pid].GenWon, '/', gW.Nat[pid].GenLost,
              ') | Cav:', FmtComma(gW.Nat[pid].FastCav),
              ' Chr:', gW.Nat[pid].Chariots);
    Hr('-', 78);
    WriteLn('  [1] Recruit Troops       [4] Drill / Fortify        [7] Officers & Honors');
    WriteLn('  [2] Disband Troops       [5] Launch Campaign!       [8] Armies Abroad');
    WriteLn('  [3] Build Warships (', FmtFx0(shipC), 'c) [6] Military Reform        [M] Mounted Arms...');
    Write('  [9] Service Term: ');
    if gW.Nat[pid].ServTerm = 1 then Write('25-yr  ') else Write('4-yr   ');
    if blk.SevPct >= 15 then Write('[B] Break Blockade!      ');
    WriteLn('[0] Return to Council Hall');
    if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
    Hr('-', 78);

    ch := AskChoice('Marshal [1-9/M/B/0]: ');
    if (ch = '0') or (ch = 'q') or (ch = #13) then done := True
    else if ch = '5' then begin OvMarshal := 1; Exit; end
    else if ch = '1' then
    begin
      maxAdd := MaxLevy(pid) - gW.Nat[pid].Troops;
      if maxAdd < 0 then maxAdd := 0;
      if AskNum('Recruit how many troops (200-' + FmtComma(maxAdd) + ')? ', v) then
      begin
        if v < 200 then lastMsg := 'Minimum muster is 200 soldiers.'
        else if v > maxAdd then lastMsg := 'Exceeds citizen levy pool.'
        else
        begin
          if gW.Nat[pid].ServTerm = 1 then cost := MulDiv(v, 24, 100)
          else cost := MulDiv(v, 16, 100);
          if not HasOre(pid) then cost := MulDiv(cost, 115, 100);
          gr := v div 25;
          if gW.Nat[pid].Treasury < cost then lastMsg := 'Insufficient treasury.'
          else if gW.Nat[pid].Grain < gr then lastMsg := 'Insufficient grain stores.'
          else
          begin
            gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
            gW.Nat[pid].Grain := gW.Nat[pid].Grain - gr;
            gW.Nat[pid].Troops := gW.Nat[pid].Troops + v;
            gW.Nat[pid].Training := ClampI(gW.Nat[pid].Training - (v div 120), 250, 1000);
            lastMsg := 'Mustered ' + FmtComma(v) + ' soldiers (' + FmtFx0(cost) + 'c).';
          end;
        end;
      end;
    end
    else if ch = '2' then
    begin
      if AskNum('Disband how many home troops (max ' + FmtComma(availT) + ')? ', v) then
      begin
        if (v <= 0) or (v > availT) then lastMsg := 'Cannot disband more than home troops.'
        else
        begin
          gW.Nat[pid].Troops := gW.Nat[pid].Troops - v;
          if gW.Nat[pid].FastCav > gW.Nat[pid].Troops then
            gW.Nat[pid].FastCav := gW.Nat[pid].Troops;
          lastMsg := 'Disbanded ' + FmtComma(v) + ' soldiers.';
        end;
      end;
    end
    else if ch = '3' then
    begin
      if AskNum('Build how many warships (' + FmtFx0(shipC) + 'c each, max 40)? ', v) then
      begin
        if (v <= 0) or (v > 40) then lastMsg := 'Build 1 to 40 warships at once.'
        else
        begin
          cost := v * shipC;
          if gW.Nat[pid].Treasury < cost then lastMsg := 'Insufficient coin for warships.'
          else
          begin
            gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
            gW.Nat[pid].Fleet := gW.Nat[pid].Fleet + v;
            gW.Nat[pid].Forests := ClampI(gW.Nat[pid].Forests - v * 4, 0, 1000);
            lastMsg := 'Launched ' + FmtInt(v) + ' new triremes.';
          end;
        end;
      end;
    end
    else if ch = '4' then
    begin
      sub := AskChoice('[1] Drill Army (35c)  [2] Fortify Borders (55c)  [0] Cancel: ');
      if sub = '1' then
      begin
        if (gW.TurnActs and TA_DRILL) <> 0 then lastMsg := 'Already drilled this year.'
        else if gW.Nat[pid].Treasury < 350 then lastMsg := 'Need 35c to drill.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 350;
          gW.Nat[pid].Training := ClampI(gW.Nat[pid].Training + 75, 0, 1000);
          gW.Nat[pid].Cohesion := ClampI(gW.Nat[pid].Cohesion + 50, 100, 1000);
          gW.TurnActs := gW.TurnActs or TA_DRILL;
          lastMsg := 'Field maneuvers raised training (+7.5) & cohesion (+5).';
        end;
      end
      else if sub = '2' then
      begin
        if (gW.TurnActs and TA_FORTS) <> 0 then lastMsg := 'Already fortified this year.'
        else if gW.Nat[pid].Treasury < 550 then lastMsg := 'Need 55c to fortify.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 550;
          gW.Nat[pid].Forts := ClampI(gW.Nat[pid].Forts + 85, 0, 1000);
          gW.TurnActs := gW.TurnActs or TA_FORTS;
          lastMsg := 'Border citadels reinforced (+8.5 forts).';
        end;
      end;
    end
    else if ch = '6' then begin OvMarshal := 2; Exit; end
    else if ch = '7' then begin OvMarshal := 3; Exit; end
    else if ch = '8' then begin OvMarshal := 4; Exit; end
    else if ch = '9' then
    begin
      gW.Nat[pid].ServTerm := 1 - gW.Nat[pid].ServTerm;
      if gW.Nat[pid].ServTerm = 1 then lastMsg := 'Switched to 25-yr Career Army.'
      else lastMsg := 'Switched to 4-yr Citizen Levy.';
    end
    else if ch = 'm' then begin OvMarshal := 5; Exit; end
    else if ch = 'b' then
    begin
      if blk.Blockader = NAT_NONE then lastMsg := 'No hostile blockade to break.'
      else if (gW.Nat[pid].Fleet * 10 + RngRange(0, 120)) >=
              (gW.Nat[blk.Blockader].Fleet * 8) then
      begin
        v := (gW.Nat[blk.Blockader].Fleet div 3) + 3;
        gW.Nat[blk.Blockader].Fleet := ClampI(gW.Nat[blk.Blockader].Fleet - v, 0, 500);
        gW.Nat[pid].Fleet := ClampI(gW.Nat[pid].Fleet - 4, 0, 500);
        gW.Nat[pid].Prestige := ClampI(gW.Nat[pid].Prestige + 40, 0, 1000);
        lastMsg := 'SORTIE VICTORY! Broke ' + NatShort[blk.Blockader] + '''s blockade!';
      end
      else
      begin
        gW.Nat[pid].Fleet := ClampI(gW.Nat[pid].Fleet - 7, 0, 500);
        lastMsg := 'Sortie repulsed (-7 warships).';
      end;
    end;
  end;
end;

{ subKind: 2=Reform, 3=Officers, 4=Armies Abroad, 5=Mounted Arms }
overlay procedure OvMarshalSub(subKind: Byte);
var
  pid, i, cnt, slot: Byte;
  cidx: array[0..4] of Byte;
  sub: Char;
  lastMsg: Str64;
  v, cost, upf: Integer;
begin
  pid := gW.PlayerId;
  lastMsg := '';
  if subKind = 2 then
  begin
    if gW.Nat[pid].RefTarget <> DOC_NONE then
      lastMsg := 'Reform to ' + DocShort[gW.Nat[pid].RefTarget] + ' underway (' +
                 FmtInt(gW.Nat[pid].RefYears) + ' yrs, ' +
                 FmtFx0(gW.Nat[pid].RefInst) + 'c/yr).'
    else
    begin
      for i := 0 to DOC_COUNT - 1 do
        WriteLn('    [', i + 1, '] ', PadR(DocName[i], 25),
                ' Cost:', FmtFx0(DocRefCost[i]), 'c (', DocRefYrs[i], ' yrs)');
      sub := AskChoice('Reform toward doctrine [1-7, 0=Cancel]: ');
      if (sub >= '1') and (sub <= '7') then
      begin
        i := Ord(sub) - Ord('1');
        upf := DocRefCost[i] div 3;
        if i = gW.Nat[pid].Doctrine then lastMsg := 'Already following that doctrine.'
        else if gW.Nat[pid].Treasury < upf then lastMsg := 'Need ' + FmtFx0(upf) + 'c upfront.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - upf;
          gW.Nat[pid].RefTarget := i;
          gW.Nat[pid].RefYears := DocRefYrs[i];
          gW.Nat[pid].RefInst := (DocRefCost[i] - upf) div DocRefYrs[i];
          lastMsg := 'Began reform to ' + DocShort[i] + ' (' +
                     FmtFx0(gW.Nat[pid].RefInst) + 'c/yr).';
        end;
      end;
    end;
  end
  else if subKind = 3 then
  begin
    WriteLn('  General: ', GenNames[gW.Nat[pid].GenIdx], ' (',
            TraitName[gW.Nat[pid].GenTrait], ', Sk ', gW.Nat[pid].GenSkill,
            ', Loy ', FmtFx0(gW.Nat[pid].GenLoy), ', Yrs ', gW.Nat[pid].GenYrs, ')');
    WriteLn('  Deputy : ', DepNames[gW.Nat[pid].DepIdx], ' (',
            TraitName[gW.Nat[pid].DepTrait], ', Sk ', gW.Nat[pid].DepSkill,
            ', Loy ', FmtFx0(gW.Nat[pid].DepLoy), ', Yrs ', gW.Nat[pid].DepYrs, ')');
    WriteLn('  [1] Honor General (40c)   [3] Appoint New General');
    WriteLn('  [2] Honor Deputy (40c)    [4] Appoint New Deputy   [0] Cancel');
    sub := AskChoice('Officers [1-4/0]: ');
    if (sub = '1') or (sub = '2') then
    begin
      if gW.Nat[pid].Treasury < 400 then lastMsg := 'Need 40c for officer honors.'
      else
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 400;
        if sub = '1' then
        begin
          gW.Nat[pid].GenLoy := ClampI(gW.Nat[pid].GenLoy + 160, 0, 1000);
          lastMsg := 'Honored General (+16 loyalty).';
        end
        else
        begin
          gW.Nat[pid].DepLoy := ClampI(gW.Nat[pid].DepLoy + 160, 0, 1000);
          lastMsg := 'Honored Deputy (+16 loyalty).';
        end;
      end;
    end
    else if sub = '3' then
    begin
      gW.Nat[pid].GenIdx := (gW.Nat[pid].GenIdx + 1) mod 5;
      gW.Nat[pid].GenSkill := RngRange(5, 9);
      gW.Nat[pid].GenTrait := RngNext mod 5;
      gW.Nat[pid].GenLoy := 740;
      gW.Nat[pid].GenYrs := 0;
      gW.Nat[pid].GenWon := 0;
      gW.Nat[pid].GenLost := 0;
      lastMsg := 'Appointed General ' + GenNames[gW.Nat[pid].GenIdx] +
                 ' (' + TraitName[gW.Nat[pid].GenTrait] + ', Sk ' +
                 FmtInt(gW.Nat[pid].GenSkill) + ').';
    end
    else if sub = '4' then
    begin
      gW.Nat[pid].DepIdx := (gW.Nat[pid].DepIdx + 1) mod 5;
      gW.Nat[pid].DepSkill := RngRange(5, 9);
      gW.Nat[pid].DepTrait := RngNext mod 5;
      gW.Nat[pid].DepLoy := 760;
      gW.Nat[pid].DepYrs := 0;
      lastMsg := 'Appointed Deputy ' + DepNames[gW.Nat[pid].DepIdx] +
                 ' (' + TraitName[gW.Nat[pid].DepTrait] + ', Sk ' +
                 FmtInt(gW.Nat[pid].DepSkill) + ').';
    end;
  end
  else if subKind = 4 then
  begin
    cnt := 0;
    for i := 0 to MAX_CAMPS - 1 do
      if gW.Camps[i].Active and (gW.Camps[i].Attacker = pid) and (cnt < 5) then
      begin
        cidx[cnt] := i;
        cnt := cnt + 1;
        WriteLn('  [', cnt, '] vs ', NatShort[gW.Camps[i].Defender], ': ',
                ObjName[gW.Camps[i].Objective], ' (', FmtComma(gW.Camps[i].Troops),
                ', ETA ', gW.Camps[i].TurnsLeft, 'y, ',
                SupName[gW.Camps[i].SupMode], ')');
      end;
    if cnt = 0 then lastMsg := 'No armies are currently campaigning abroad.'
    else
    begin
      sub := AskChoice('Select host [1-' + FmtInt(cnt) + ', 0=Cancel]: ');
      if (sub >= '1') and ((Ord(sub) - Ord('1')) < cnt) then
      begin
        slot := cidx[Ord(sub) - Ord('1')];
        sub := AskChoice('[1] Cycle Supply Mode  [2] Recall Home  [0] Cancel: ');
        if sub = '1' then
        begin
          gW.Camps[slot].SupMode := (gW.Camps[slot].SupMode + 1) mod 3;
          lastMsg := 'Supply Mode -> ' + SupName[gW.Camps[slot].SupMode];
        end
        else if sub = '2' then
        begin
          gW.Camps[slot].Active := False;
          if gW.Camps[slot].RulerLeads then
          begin
            gW.Nat[pid].RulerInCap := True;
            gW.Nat[pid].RulerCamp := 255;
          end;
          lastMsg := 'Recalled army back to home garrisons.';
        end;
      end;
    end;
  end
  else
  begin
    WriteLn('  [1] Recruit Fast Cavalry (3.2c/10)  [3] Build War Chariots (16c)');
    WriteLn('  [2] Disband Fast Cavalry            [4] Retire War Chariots  [0] Cancel');
    sub := AskChoice('Mounted Arms [1-4/0]: ');
    if (sub >= '1') and (sub <= '4') then
    begin
      if AskNum('Enter count: ', v) then
      if v > 0 then
      begin
        if sub = '1' then
        begin
          cost := MulDiv(v, 32, 100);
          if gW.Nat[pid].Troops + v > MaxLevy(pid) then lastMsg := 'Exceeds citizen levy pool.'
          else if gW.Nat[pid].Treasury < cost then lastMsg := 'Insufficient coin.'
          else
          begin
            gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
            gW.Nat[pid].FastCav := ClampI(gW.Nat[pid].FastCav + v, 0, 15000);
            gW.Nat[pid].Troops := ClampI(gW.Nat[pid].Troops + v, 0, 30000);
            lastMsg := 'Recruited ' + FmtComma(v) + ' horsemen.';
          end;
        end
        else if sub = '2' then
        begin
          if v > gW.Nat[pid].FastCav then v := gW.Nat[pid].FastCav;
          gW.Nat[pid].FastCav := gW.Nat[pid].FastCav - v;
          gW.Nat[pid].Troops := ClampI(gW.Nat[pid].Troops - v, 0, 30000);
          lastMsg := 'Disbanded ' + FmtComma(v) + ' cavalry.';
        end
        else if sub = '3' then
        begin
          if gW.Nat[pid].Chariots + v > 100 then lastMsg := 'Maximum 100 war chariots.'
          else if gW.Nat[pid].TechLv[1] < 1 then lastMsg := 'Requires Mechanics Lv.1.'
          else
          begin
            cost := MulDiv(v, 160, 1);
            if gW.Nat[pid].Treasury < cost then lastMsg := 'Need 16c per war chariot.'
            else
            begin
              gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
              gW.Nat[pid].Chariots := gW.Nat[pid].Chariots + v;
              lastMsg := 'Built ' + FmtInt(v) + ' war chariots.';
            end;
          end;
        end
        else
        begin
          if v > gW.Nat[pid].Chariots then v := gW.Nat[pid].Chariots;
          gW.Nat[pid].Chariots := gW.Nat[pid].Chariots - v;
          lastMsg := 'Retired ' + FmtInt(v) + ' war chariots.';
        end;
      end;
    end;
  end;
  if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
end;

overlay procedure OvCampaign;
var
  pid, i, cnt, slot, tgt, obj, supM, tr, dist: Byte;
  tgts: array[0..6] of Byte;
  sub: Char;
  availT, availF, troops, ships, foeT, ratio, fieldG, fieldC: Integer;
  ok, rLeads, forceTr: Boolean;
begin
  pid := gW.PlayerId;
  availT := HomeTroops(pid);
  if availT < 300 then
  begin
    WriteLn('  Need at least 300 home troops to launch a campaign.');
    PressEnter('[Enter] Return to Marshal');
    Exit;
  end;

  TermClear;
  ShowTopBar(True);
  WriteLn('  LAUNCH CAMPAIGN -- SELECT TARGET REALM (Home Troops: ', FmtComma(availT), ')');
  Hr('-', 78);
  cnt := 0;
  for i := 0 to NAT_COUNT - 1 do
    if (i <> pid) and gW.Nat[i].Alive then
    begin
      tgts[cnt] := i;
      cnt := cnt + 1;
      PickTransit(pid, i, OBJ_CONQUER, tr, dist);
      Write('  [', cnt, '] ', PadR(NatShort[i], 13),
            ' Army:', PadL(FmtComma(gW.Nat[i].Troops), 6),
            ' Dist:', dist, 'y');
      if tr <> NAT_NONE then Write(' via ', NatShort[tr]);
      if AtWar(pid, i) then Write(' [WAR]')
      else if gW.Truce[pid, i] > 0 then Write(' [TRUCE:', gW.Truce[pid, i], 'y]');
      WriteLn;
    end;
  Hr('-', 78);
  sub := AskChoice('Campaign target [1-' + FmtInt(cnt) + ', 0=Cancel]: ');
  if not ((sub >= '1') and ((Ord(sub) - Ord('1')) < cnt)) then Exit;

  tgt := tgts[Ord(sub) - Ord('1')];
  if (not AtWar(pid, tgt)) and (gW.Truce[pid, tgt] > 0) then
  begin
    WriteLn('  Cannot attack ', NatShort[tgt], ' during an active truce.');
    PressEnter('[Enter] Return');
    Exit;
  end;

  WriteLn;
  WriteLn('  [1] Raid Frontier    [2] Conquer Province  [3] Besiege Capital');
  WriteLn('  [4] Subjugate Realm  [5] Raid by Sea (6+ ships, skips land transit)');
  sub := AskChoice('Choose objective [1-5/0]: ');
  if not ((sub >= '1') and (sub <= '5')) then Exit;
  obj := Ord(sub) - Ord('1');

  PickTransit(pid, tgt, obj, tr, dist);
  forceTr := False;
  if (tr <> NAT_NONE) and (not AtWar(pid, tr)) then
  begin
    WriteLn('  Route passes through ', NatShort[tr], ' (Rel ', FmtSgn(gW.Rel[pid, tr]), ').');
    if (gW.Rel[pid, tr] >= 10) or IsAllied(pid, tr) or (gW.TribOver[tr] = pid) then
      WriteLn('  >> ', NatShort[tr], ' grants peaceful military passage.')
    else
    begin
      WriteLn('  ! ', NatShort[tr], ' refuses peaceful transit across its roads!');
      if not AskYesNo('Force passage anyway (-35 rel, war risk)? (Y/N): ', False) then Exit;
      forceTr := True;
    end;
  end;

  if not AskNum('Commit troops (300-' + FmtComma(availT) + '): ', troops) then Exit;
  if (troops < 300) or (troops > availT) then
  begin
    WriteLn('  Invalid troop count.');
    PressEnter('[Enter] Return');
    Exit;
  end;

  ships := 0;
  availF := HomeFleet(pid);
  ok := True;
  if obj = OBJ_NAVAL_RAID then
  begin
    if not AskNum('Commit warships (6-' + FmtInt(availF) + '): ', ships) then ok := False
    else if (ships < 6) or (ships > availF) then ok := False;
  end;
  if not ok then
  begin
    WriteLn('  Raid by Sea requires at least 6 available warships.');
    PressEnter('[Enter] Return');
    Exit;
  end;

  WriteLn('  Supply Mode: [1] Depot Wagons (safe)  [2] Forage (cheap, attrition)  [3] Tight');
  sub := AskChoice('Supply mode [1-3, Enter=1]: ');
  if sub = '2' then supM := SUP_FORAGE
  else if sub = '3' then supM := SUP_TIGHT
  else supM := SUP_FULL;

  { Campaign Counsel preview }
  foeT := HomeTroops(tgt);
  if foeT < 200 then foeT := 200;
  ratio := MulDiv(troops, 100, foeT);
  fieldG := MulDiv(troops, dist * 7, 100);
  fieldC := MulDiv(troops, dist * 2, 100);
  Hr('-', 78);
  WriteLn('  CAMPAIGN COUNSEL: ', NatShort[pid], ' -> ', NatShort[tgt],
          ' (', ObjName[obj], ')');
  WriteLn('    March: ', dist, ' yr(s)  |  Strength Ratio: ', ratio,
          '%  |  Est. Upkeep: ~', FmtFx0(fieldC), 'c, ', FmtFx0(fieldG), 'k grain');
  if ratio >= 130 then WriteLn('    Counsel: Strong advantage on the field.')
  else if ratio >= 85 then WriteLn('    Counsel: Contested battle; tactics and morale will decide.')
  else WriteLn('    Counsel: WARNING -- Outnumbered! Expect fierce resistance.');
  Hr('-', 78);

  if not AskYesNo('Confirm launch of this expedition? (Y/N): ', True) then Exit;
  rLeads := AskYesNo('Lead in person? (Y=Ruler leads/Deputy regency, N=General): ', True);

  slot := 255;
  for i := 0 to MAX_CAMPS - 1 do
    if (slot = 255) and (not gW.Camps[i].Active) then slot := i;
  if slot = 255 then
  begin
    WriteLn('  Too many active campaigns in Kalyria.');
    PressEnter('[Enter] Return');
    Exit;
  end;

  if forceTr and (tr <> NAT_NONE) then
  begin
    gW.Rel[pid, tr] := ClampI(gW.Rel[pid, tr] - 35, -100, 100);
    gW.Rel[tr, pid] := gW.Rel[pid, tr];
    if RngRange(0, 99) < 45 then
    begin
      gW.AtWarM[pid] := gW.AtWarM[pid] or BitMask(tr);
      gW.AtWarM[tr] := gW.AtWarM[tr] or BitMask(pid);
      AddChron(NatShort[tr] + ' declared war over forced transit!');
    end;
  end;

  gW.Camps[slot].Active := True;
  gW.Camps[slot].Attacker := pid;
  gW.Camps[slot].Defender := tgt;
  gW.Camps[slot].Objective := obj;
  gW.Camps[slot].SupMode := supM;
  gW.Camps[slot].RulerLeads := rLeads;
  gW.Camps[slot].DistYrs := dist;
  gW.Camps[slot].TurnsLeft := dist;
  gW.Camps[slot].Transit := tr;
  gW.Camps[slot].CounterIdx := 255;
  gW.Camps[slot].SickPct := 0;
  gW.Camps[slot].Troops := troops;
  gW.Camps[slot].Fleet := ships;
  gW.Camps[slot].Progress := 0;
  gW.Camps[slot].Supply := 1000;
  if rLeads then
  begin
    gW.Nat[pid].RulerInCap := False;
    gW.Nat[pid].RulerCamp := slot;
  end;
  if not AtWar(pid, tgt) then
  begin
    gW.AtWarM[pid] := gW.AtWarM[pid] or BitMask(tgt);
    gW.AtWarM[tgt] := gW.AtWarM[tgt] or BitMask(pid);
    gW.TradeM[pid] := gW.TradeM[pid] and (not BitMask(tgt));
    gW.TradeM[tgt] := gW.TradeM[tgt] and (not BitMask(pid));
    gW.AlliedM[pid] := gW.AlliedM[pid] and (not BitMask(tgt));
    gW.AlliedM[tgt] := gW.AlliedM[tgt] and (not BitMask(pid));
    gW.Rel[pid, tgt] := ClampI(gW.Rel[pid, tgt] - 50, -100, 100);
    gW.Rel[tgt, pid] := gW.Rel[pid, tgt];
    CallDefAllies(pid, tgt);
  end;
  AddChron('Launched ' + ObjName[obj] + ' vs ' + NatShort[tgt] + ' (' + FmtInt(dist) + 'y).');
  WriteLn('  >> Host dispatched against ', NatShort[tgt], ' (ETA ', dist, ' yr).');
  PressEnter('[Enter] Return to Marshal');
end;

{ mode: 0=Menu, 1=Save directly, 2=Load directly. Returns 0=none, 1=saved, 2=loaded }
overlay function OvSaveLoad(mode: Byte): Byte;
var
  f: file;
  hdr: array[0..127] of Byte;
  m, recs: Integer;
  fn, raw: Str80;
  chrFn: Str16;
  ch: Char;
  ok: Boolean;
  ci: Integer;

  function CleanName(s: Str80): Str80;
  var
    i: Integer;
    r: Str80;
  begin
    s := UpperStr(TrimStr(s));
    r := '';
    for i := 1 to Length(s) do
      if (Length(r) < 8) and
         (((s[i] >= 'A') and (s[i] <= 'Z')) or ((s[i] >= '0') and (s[i] <= '9'))) then
        r := r + s[i];
    if Length(r) = 0 then r := 'KAL1';
    CleanName := r + '.SAV';
  end;

  procedure ListSavFiles;
  var
    fcb: array[0..35] of Byte;
    d, cnt, k, off, col: Byte;
    c: Char;
    nm: Str16;
  begin
    FillChar(fcb, 36, 0);
    for k := 1 to 8 do fcb[k] := Ord('?');
    fcb[9] := Ord('S'); fcb[10] := Ord('A'); fcb[11] := Ord('V');
    d := BDOS(26, Addr(hdr)); { Set CP/M DMA to local 128-byte buffer }
    d := BDOS(17, Addr(fcb)); { BDOS 17: Search for First *.SAV }
    Write('  Disk *.SAV:');
    cnt := 0;
    col := 13;
    while (d <= 3) and (cnt < 12) do
    begin
      off := d * 32;
      if hdr[off + 12] = 0 then
      begin
        nm := '';
        for k := 1 to 8 do
        begin
          c := Chr(hdr[off + k] and 127);
          if c <> ' ' then nm := nm + c;
        end;
        nm := nm + '.SAV';
        if col + Length(nm) + 2 > 76 then
        begin
          WriteLn;
          Write('             ');
          col := 13;
        end;
        Write('  ', nm);
        col := col + Length(nm) + 2;
        cnt := cnt + 1;
      end;
      d := BDOS(18, Addr(fcb)); { BDOS 18: Search for Next }
    end;
    d := BDOS(26, $0080); { Restore standard CP/M DMA }
    if cnt = 0 then Write('  (none)');
    WriteLn;
  end;

begin
  OvSaveLoad := 0;
  recs := (SizeOf(TWorld) + 127) div 128;
  if mode = 0 then
  begin
    WriteLn;
    WriteLn('  CHRONICLE ARCHIVES (CP/M Disk *.SAV)');
    ListSavFiles;
    ch := AskChoice('[1] Save Chronicle  [2] Load Chronicle  [0] Cancel: ');
    if ch = '1' then mode := 1
    else if ch = '2' then mode := 2
    else Exit;
  end
  else
  begin
    WriteLn;
    ListSavFiles;
  end;

  if mode = 1 then
  begin
    raw := AskLine('Save name (1-8 letters/digits, Enter=KAL1): ');
    fn := CleanName(raw);
    Assign(f, fn);
    {$I-} Rewrite(f); {$I+}
    ok := (IOResult = 0);
    if ok then
    begin
      {$I-} BlockWrite(f, gW, recs); Close(f); {$I+}
      ok := (IOResult = 0);
    end;
    if ok then
    begin
      chrFn := Copy(fn, 1, Length(fn) - 4) + '.CHR';
      if ChronLogCopy('KALYRIA.CHR', chrFn) then ;
      WriteLn('  Chronicle saved to ', fn, '.');
      OvSaveLoad := 1;
    end
    else
      WriteLn('  !! Failed to write ', fn, ' to CP/M disk.');
    PressEnter('[Enter] Continue');
  end
  else
  begin
    raw := AskLine('Load save name (e.g. KAL1, Enter=KAL1): ');
    fn := CleanName(raw);
    Assign(f, fn);
    {$I-} Reset(f); {$I+}
    ok := (IOResult = 0);
    if ok then
    begin
      {$I-} BlockRead(f, hdr, 1); {$I+}
      m := hdr[0] + hdr[1] * 256;
      if (IOResult = 0) and (m = SAVE_MAGIC) then
      begin
        {$I-} Seek(f, 0); BlockRead(f, gW, recs); Close(f); {$I+}
        ok := (IOResult = 0);
      end
      else
      begin
        {$I-} Close(f); {$I+}
        if IOResult = 0 then;
        ok := False;
      end;
    end;
    if ok then
    begin
      chrFn := Copy(fn, 1, Length(fn) - 4) + '.CHR';
      if not ChronLogCopy(chrFn, 'KALYRIA.CHR') then
      begin
        ChronLogReset;
        if gW.ChronCnt > 0 then
          for ci := 0 to gW.ChronCnt - 1 do
            ChronLogAppendRaw(gW.Chron[(gW.ChronHead + ci) mod MAX_CHRON]);
      end;
      WriteLn('  Loaded chronicle ', fn, ' (Year ', gW.Year, ', ',
              NatShort[gW.PlayerId], ').');
      OvSaveLoad := 2;
    end
    else
      WriteLn('  !! Could not load valid Kalyria save ', fn, '.');
    PressEnter('[Enter] Continue');
  end;
end;
