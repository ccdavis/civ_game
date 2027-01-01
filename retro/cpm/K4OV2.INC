{ K4OV2.INC -- Overlays 5-8: Steward, Works/Captives, Scholars/Temple & Envoys }

overlay function OvSteward: Byte;
var
  pid: Byte;
  ch, sub: Char;
  gb: TGrainRep;
  lastMsg: Str64;
  done: Boolean;
  amt, cost, gain, price, space, avgP, depth: Integer;
begin
  pid := gW.PlayerId;
  OvSteward := 0;
  lastMsg := '';
  done := False;
  while not done do
  begin
    CalcGrain(pid, gb);
    price := GrainPrice(pid);
    depth := ClampI(600 + TradeCount(pid) * 200, 600, 1800); { 60..180k market depth }
    TermClear;
    ShowTopBar(True);
    WriteLn('  THE STEWARD | Granaries:', FmtFx0(gW.Nat[pid].Grain), '/',
            FmtFx0(gW.Nat[pid].GrainCap), 'k (net ', FmtSFx1(gb.Net), 'k/yr) Stores:',
            gW.Nat[pid].Granaries, '/12');
    WriteLn('  Classes: Smallhold ', FmtPop(gW.Nat[pid].Smallhold),
            ' | Estates ', FmtPop(gW.Nat[pid].Estates),
            ' | Slaves ', FmtPop(gW.Nat[pid].Slaves),
            ' (Unr ', FmtFx0(gW.Nat[pid].SlaveUnr), ')');
    Hr('-', 78);
    WriteLn('  [1] Tax Level   : ', PadR(TaxName[gW.Nat[pid].TaxLv], 15),
            ' [6] Grain Market (', FmtFx1(price), 'c/k, depth ', FmtFx0(depth), 'k)');
    WriteLn('  [2] Land Policy : ', PadR(LandName[gW.Nat[pid].LandPol], 15),
            ' [7] Build Granary (', FmtFx0(GranaryCost(pid)), 'c)');
    WriteLn('  [3] Public Works & Repairs...     [8] Invest Agriculture (50c)');
    WriteLn('  [4] Slavery     : ', PadR(SlaveName[gW.Nat[pid].SlavePol], 15),
            ' [9] Hold Civic Festival (35c)');
    WriteLn('  [5] Coinage     : ', PadR(CoinName[gW.Nat[pid].CoinPol], 15),
            ' [C] War Captives & Slavery...');
    WriteLn('  [0] Return to Council Hall');
    if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
    Hr('-', 78);

    ch := AskChoice('Steward [1-9/C/0]: ');
    if (ch = '0') or (ch = 'q') or (ch = #13) then done := True
    else if ch = '1' then
    begin
      gW.Nat[pid].TaxLv := (gW.Nat[pid].TaxLv + 1) mod 4;
      lastMsg := 'Taxation -> ' + TaxName[gW.Nat[pid].TaxLv];
    end
    else if ch = '2' then
    begin
      gW.Nat[pid].LandPol := (gW.Nat[pid].LandPol + 1) mod 5;
      lastMsg := 'Land Policy -> ' + LandName[gW.Nat[pid].LandPol];
    end
    else if ch = '3' then begin OvSteward := 1; Exit; end
    else if ch = '4' then
    begin
      gW.Nat[pid].SlavePol := (gW.Nat[pid].SlavePol + 1) mod 3;
      lastMsg := 'Slavery -> ' + SlaveName[gW.Nat[pid].SlavePol];
    end
    else if ch = '5' then
    begin
      gW.Nat[pid].CoinPol := (gW.Nat[pid].CoinPol + 1) mod 3;
      lastMsg := 'Coinage -> ' + CoinName[gW.Nat[pid].CoinPol];
    end
    else if ch = '6' then
    begin
      sub := AskChoice('Grain Market: [1] Buy Grain  [2] Sell Grain  [0] Cancel: ');
      if sub = '1' then
      begin
        if AskNum('Buy how many thousand grain (e.g. 20)? ', amt) then
        begin
          amt := ClampI(amt, 0, 2000) * 10;
          space := gW.Nat[pid].GrainCap - gW.Nat[pid].Grain;
          if amt > space then amt := space;
          if amt <= 0 then lastMsg := 'Granaries are already full.'
          else
          begin
            { Market slippage: large buys raise average price }
            avgP := price + MulDiv(price, amt, depth * 3);
            cost := MulDiv(amt, avgP, 10);
            if gW.Nat[pid].Treasury < cost then lastMsg := 'Not enough coin for grain.'
            else
            begin
              gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
              gW.Nat[pid].Grain := gW.Nat[pid].Grain + amt;
              lastMsg := 'Bought ' + FmtFx0(amt) + 'k grain at ' + FmtFx1(avgP) +
                         'c/k (' + FmtFx0(cost) + 'c).';
            end;
          end;
        end;
      end
      else if sub = '2' then
      begin
        if AskNum('Sell how many thousand grain (e.g. 20)? ', amt) then
        begin
          amt := ClampI(amt, 0, 2000) * 10;
          if (amt <= 0) or (amt > gW.Nat[pid].Grain) then
            lastMsg := 'Not enough grain in store.'
          else
          begin
            { Dynamic market depth: large sales soften average price }
            avgP := ClampI(MulDiv(price, 82, 100) - MulDiv(price, amt, depth * 2), 6, price);
            gain := MulDiv(amt, avgP, 10);
            gW.Nat[pid].Grain := gW.Nat[pid].Grain - amt;
            gW.Nat[pid].Treasury := ClampI(gW.Nat[pid].Treasury + gain, 0, 30000);
            lastMsg := 'Sold ' + FmtFx0(amt) + 'k grain at ' + FmtFx1(avgP) +
                       'c/k (+' + FmtFx0(gain) + 'c).';
          end;
        end;
      end;
    end
    else if ch = '7' then
    begin
      cost := GranaryCost(pid);
      if (gW.TurnActs and TA_GRANARY) <> 0 then lastMsg := 'Already built a granary this year.'
      else if gW.Nat[pid].Granaries >= 12 then lastMsg := 'Maximum 12 granaries already built.'
      else if gW.Nat[pid].Treasury < cost then lastMsg := 'Insufficient coin for granary.'
      else
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
        gW.Nat[pid].Granaries := gW.Nat[pid].Granaries + 1;
        gW.Nat[pid].GrainCap := gW.Nat[pid].Granaries * 350;
        gW.TurnActs := gW.TurnActs or TA_GRANARY;
        lastMsg := 'Built granary #' + FmtInt(gW.Nat[pid].Granaries) +
                   ' (cap ' + FmtFx0(gW.Nat[pid].GrainCap) + 'k).';
      end;
    end
    else if ch = '8' then
    begin
      if (gW.TurnActs and TA_AGRI) <> 0 then lastMsg := 'Already invested in agriculture.'
      else if gW.Nat[pid].Treasury < 500 then lastMsg := 'Need 50c for soil & irrigation.'
      else
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 500;
        gW.Nat[pid].Soil := ClampI(gW.Nat[pid].Soil + 60, 0, 1000);
        gW.Nat[pid].Works[1] := ClampI(gW.Nat[pid].Works[1] + 30, 0, 1000);
        gW.TurnActs := gW.TurnActs or TA_AGRI;
        lastMsg := 'Invested in terraces & canals (+6 soil, +3 canals).';
      end;
    end
    else if ch = '9' then
    begin
      if (gW.TurnActs and TA_FESTIVAL) <> 0 then lastMsg := 'Already held a festival this year.'
      else if gW.Nat[pid].Treasury < 350 then lastMsg := 'Need 35c to host a festival.'
      else
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 350;
        gW.Nat[pid].Stability := ClampI(gW.Nat[pid].Stability + 75, 0, 1000);
        gW.Nat[pid].Prestige := ClampI(gW.Nat[pid].Prestige + 20, 0, 1000);
        gW.TurnActs := gW.TurnActs or TA_FESTIVAL;
        lastMsg := 'Civic festival lifted spirits (+7.5 stab, +2 prestige).';
      end;
    end
    else if ch = 'c' then begin OvSteward := 2; Exit; end;
  end;
end;

{ which: 0=Public Works & Repairs, 1=War Captives & Slavery }
overlay procedure OvWorksCapt(which: Byte);
var
  pid, i: Byte;
  ch, sub: Char;
  gr: TGreerRep;
  lastMsg: Str64;
  done: Boolean;
  cost, totP, gain: Integer;
begin
  pid := gW.PlayerId;
  lastMsg := '';
  done := False;
  if which = 0 then
  begin
    while not done do
    begin
      CalcGreer(pid, gr);
      TermClear;
      ShowTopBar(True);
      WriteLn('  PUBLIC WORKS & REPAIRS | Civic Cap:', FmtFx1(gW.Nat[pid].Capital),
              ' | Net:', FmtSFx1(gr.Surplus), ' | Aqueducts:', gr.AqCovPct, '%');
      WriteLn('  Roads:', FmtFx0(gW.Nat[pid].Works[0]),
              '  Canals:', FmtFx0(gW.Nat[pid].Works[1]),
              '  Aqueducts:', FmtFx0(gW.Nat[pid].Works[2]),
              '  Harbors:', FmtFx0(gW.Nat[pid].Works[3]),
              '  Debt:', FmtFx0(gW.Nat[pid].MaintDebt));
      Hr('-', 78);
      WriteLn('  [1] Capital Stance : ', StanceName[gW.Nat[pid].CapStance], ' (cycle)');
      WriteLn('  [2] Works Focus    : ', FocusName[gW.Nat[pid].WorksFoc], ' (cycle)');
      WriteLn('  [3] Commission Work (55c): Roads / Canals / Aqueducts / Harbors');
      WriteLn('  [4] Emergency Repairs (', FmtFx0(RepairsCost(pid)), 'c, clears debt)');
      WriteLn('  [0] Return to Steward');
      if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
      Hr('-', 78);
      ch := AskChoice('Public Works [1-4/0]: ');
      if (ch = '0') or (ch = 'q') or (ch = #13) then done := True
      else if ch = '1' then
      begin
        gW.Nat[pid].CapStance := (gW.Nat[pid].CapStance + 1) mod 3;
        lastMsg := 'Capital Stance -> ' + StanceName[gW.Nat[pid].CapStance];
      end
      else if ch = '2' then
      begin
        gW.Nat[pid].WorksFoc := (gW.Nat[pid].WorksFoc + 1) mod 5;
        lastMsg := 'Works Focus -> ' + FocusName[gW.Nat[pid].WorksFoc];
      end
      else if ch = '3' then
      begin
        if (gW.TurnActs and TA_WORK_COMM) <> 0 then
          lastMsg := 'Already commissioned a public work this year.'
        else if gW.Nat[pid].Treasury < 550 then
          lastMsg := 'Need 55c to commission a major work.'
        else
        begin
          WriteLn('  [1] Roads  [2] Canals  [3] Aqueducts  [4] Harbors  [0] Cancel');
          sub := AskChoice('Commission which work (55c)? ');
          if (sub >= '1') and (sub <= '4') then
          begin
            i := Ord(sub) - Ord('1');
            gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 550;
            gW.Nat[pid].Works[i] := ClampI(gW.Nat[pid].Works[i] + 95, 0, 1000);
            gW.Nat[pid].Capital := ClampI(gW.Nat[pid].Capital + 45, 0, 1400);
            gW.TurnActs := gW.TurnActs or TA_WORK_COMM;
            lastMsg := 'Commissioned ' + FocusName[i + 1] + ' (+9.5 work, +4.5 cap).';
          end;
        end;
      end
      else if ch = '4' then
      begin
        cost := RepairsCost(pid);
        if (gW.TurnActs and TA_REPAIRS) <> 0 then
          lastMsg := 'Already funded emergency repairs this year.'
        else if gW.Nat[pid].Treasury < cost then
          lastMsg := 'Insufficient treasury for repairs.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
          gW.Nat[pid].MaintDebt := 0;
          if gW.Nat[pid].CollStage > 0 then
            gW.Nat[pid].CollStage := gW.Nat[pid].CollStage - 1;
          for i := 0 to 3 do
            gW.Nat[pid].Works[i] := ClampI(gW.Nat[pid].Works[i] + 40, 0, 1000);
          gW.TurnActs := gW.TurnActs or TA_REPAIRS;
          lastMsg := 'Emergency repairs restored roads, canals & arches.';
        end;
      end;
    end;
  end
  else
  begin
    while not done do
    begin
      totP := 0;
      for i := 0 to NAT_COUNT - 1 do totP := totP + gW.MilPris[pid, i];
      TermClear;
      ShowTopBar(True);
      WriteLn('  WAR CAPTIVES & SLAVERY | Unrest:', FmtFx0(gW.Nat[pid].SlaveUnr),
              ' | Military Captives:', FmtComma(totP * 10),
              ' | Held:', FmtComma(gW.Nat[pid].HeldSlaves * 10));
      Hr('-', 78);
      WriteLn('  [1] Captive Policy : ', CaptName[gW.Nat[pid].CaptPol], ' (cycle)');
      WriteLn('  [2] Emancipate Slaves (-18 Unrest, +4 Smallholders, -25c)');
      WriteLn('  [3] Ransom / Sell Held Captives (+coin)');
      WriteLn('  [4] Release Captives for Goodwill (+5 Prestige, -10 Unrest)');
      WriteLn('  [0] Return to Steward');
      if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
      Hr('-', 78);
      ch := AskChoice('Captives [1-4/0]: ');
      if (ch = '0') or (ch = 'q') or (ch = #13) then done := True
      else if ch = '1' then
      begin
        gW.Nat[pid].CaptPol := (gW.Nat[pid].CaptPol + 1) mod 4;
        lastMsg := 'Captive Policy -> ' + CaptName[gW.Nat[pid].CaptPol];
      end
      else if ch = '2' then
      begin
        if gW.Nat[pid].Treasury < 250 then lastMsg := 'Need 25c for emancipation grants.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 250;
          gW.Nat[pid].SlaveUnr := ClampI(gW.Nat[pid].SlaveUnr - 180, 0, 1000);
          gW.Nat[pid].Stability := ClampI(gW.Nat[pid].Stability + 40, 0, 1000);
          if gW.Nat[pid].Slaves > 4 then
          begin
            gW.Nat[pid].Slaves := gW.Nat[pid].Slaves - 4;
            gW.Nat[pid].Smallhold := gW.Nat[pid].Smallhold + 4;
          end;
          lastMsg := 'Freed bondsmen onto small farms (-18 unrest, +4 stab).';
        end;
      end
      else if ch = '3' then
      begin
        if gW.Nat[pid].HeldSlaves <= 0 then lastMsg := 'No held captives to ransom.'
        else
        begin
          gain := ClampI(gW.Nat[pid].HeldSlaves * 6, 40, 1200);
          gW.Nat[pid].Treasury := ClampI(gW.Nat[pid].Treasury + gain, 0, 30000);
          gW.Nat[pid].HeldSlaves := 0;
          lastMsg := 'Ransomed captives for +' + FmtFx0(gain) + ' coin.';
        end;
      end
      else if ch = '4' then
      begin
        if (totP <= 0) and (gW.Nat[pid].HeldSlaves <= 0) then
          lastMsg := 'No captives currently held.'
        else
        begin
          for i := 0 to NAT_COUNT - 1 do gW.MilPris[pid, i] := 0;
          gW.Nat[pid].HeldSlaves := 0;
          gW.Nat[pid].Prestige := ClampI(gW.Nat[pid].Prestige + 50, 0, 1000);
          gW.Nat[pid].SlaveUnr := ClampI(gW.Nat[pid].SlaveUnr - 100, 0, 1000);
          lastMsg := 'Merciful release won renown (+5 prestige, -10 unrest).';
        end;
      end;
    end;
  end;
end;

{ whichDoor: 0=The Scholars, 1=The Temple }
overlay procedure OvScholars(whichDoor: Byte);
var
  pid, i: Byte;
  ch, sub: Char;
  lastMsg, faithS: Str64;
  done: Boolean;
  cost, tmod: Integer;
begin
  pid := gW.PlayerId;
  lastMsg := '';
  done := False;
  if whichDoor = 0 then
  begin
    while not done do
    begin
      tmod := 100;
      if (gW.Nat[pid].RelPol = 2) and (gW.Nat[pid].TechFoc = 4) then tmod := 75
      else if gW.Nat[pid].RelSat >= 700 then tmod := 115;
      TermClear;
      ShowTopBar(True);
      WriteLn('  THE SCHOLARS | Patronage:', PatrName[gW.Nat[pid].TechPat],
              ' (', FmtFx0(PatronCost(pid)), 'c/yr) | Temple Mod:', tmod, '%');
      Hr('-', 78);
      for i := 0 to 3 do
        WriteLn('    ', PadR(TechName[i + 1], 14), ' Lv.', gW.Nat[pid].TechLv[i],
                '  Progress: ', FmtFx0(gW.Nat[pid].TechProg[i]), '%');
      Hr('-', 78);
      WriteLn('  [1] Research Focus  : ', TechName[gW.Nat[pid].TechFoc], ' (cycle)');
      WriteLn('  [2] Royal Patronage : ', PatrName[gW.Nat[pid].TechPat], ' (cycle)');
      WriteLn('  [0] Return to Council Hall');
      if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
      Hr('-', 78);
      ch := AskChoice('Scholars [1-2/0]: ');
      if (ch = '0') or (ch = 'q') or (ch = #13) then done := True
      else if ch = '1' then
      begin
        gW.Nat[pid].TechFoc := (gW.Nat[pid].TechFoc + 1) mod 5;
        lastMsg := 'Research Focus -> ' + TechName[gW.Nat[pid].TechFoc];
      end
      else if ch = '2' then
      begin
        gW.Nat[pid].TechPat := (gW.Nat[pid].TechPat + 1) mod 3;
        lastMsg := 'Patronage -> ' + PatrName[gW.Nat[pid].TechPat];
      end;
    end;
  end
  else
  begin
    while not done do
    begin
      faithS := '';
      for i := 0 to REL_COUNT - 1 do
        if gW.Nat[pid].FaithSh[i] >= 8 then
        begin
          if Length(faithS) > 0 then faithS := faithS + ', ';
          if Length(faithS) < 46 then
            faithS := faithS + RelShort[i] + ' ' + FmtInt(gW.Nat[pid].FaithSh[i]) + '%';
        end;
      TermClear;
      ShowTopBar(True);
      WriteLn('  THE TEMPLE -- ', RelName[gW.Nat[pid].StateRel],
              ' | Sat:', FmtFx0(gW.Nat[pid].RelSat),
              ' Inf:', FmtFx0(gW.Nat[pid].RelInf),
              ' Net:', FmtFx0(gW.Nat[pid].RelNet),
              ' Grt:', gW.Nat[pid].GreatTemp);
      WriteLn('  Faiths: ', faithS);
      if gW.Nat[pid].HasPet and (not gW.Nat[pid].PetAcc) then
        WriteLn('  * PETITION: Priesthood urges war or tribute against ',
                NatShort[gW.Nat[pid].PetTarget], '!')
      else if gW.Nat[pid].HasPet and gW.Nat[pid].PetAcc then
        WriteLn('  * VOW ACTIVE: Humble ', NatShort[gW.Nat[pid].PetTarget],
                ' within ', gW.Nat[pid].PetYears, ' yr(s).');
      Hr('-', 78);
      WriteLn('  [1] Religious Policy : ', PadR(RelPolName[gW.Nat[pid].RelPol], 14),
              ' [5] Missionary Effort (35c)');
      WriteLn('  [2] Donate to Temples (40c)         [6] Answer Petition');
      WriteLn('  [3] Sponsor Great Temple (', FmtFx0(TempleCost(pid)), 'c)',
              '      [7] Adopt State Religion...');
      WriteLn('  [4] Hold Sacred Rites (30c)         [0] Return to Council Hall');
      if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
      Hr('-', 78);
      ch := AskChoice('Temple [1-7/0]: ');
      if (ch = '0') or (ch = 'q') or (ch = #13) then done := True
      else if ch = '1' then
      begin
        gW.Nat[pid].RelPol := (gW.Nat[pid].RelPol + 1) mod 3;
        lastMsg := 'Religious Policy -> ' + RelPolName[gW.Nat[pid].RelPol];
      end
      else if ch = '2' then
      begin
        if (gW.TurnActs and TA_DONATE) <> 0 then lastMsg := 'Already donated this year.'
        else if gW.Nat[pid].Treasury < 400 then lastMsg := 'Need 40c for temple offerings.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 400;
          gW.Nat[pid].RelSat := ClampI(gW.Nat[pid].RelSat + 110, 0, 1000);
          gW.Nat[pid].RelNet := ClampI(gW.Nat[pid].RelNet + 40, 0, 1000);
          gW.TurnActs := gW.TurnActs or TA_DONATE;
          lastMsg := 'Temples cheered your generosity (+11 sat, +4 net).';
        end;
      end
      else if ch = '3' then
      begin
        cost := TempleCost(pid);
        if (gW.TurnActs and TA_TEMPLE) <> 0 then lastMsg := 'Already sponsored a Great Temple.'
        else if gW.Nat[pid].Treasury < cost then lastMsg := 'Insufficient coin for Great Temple.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
          gW.Nat[pid].GreatTemp := gW.Nat[pid].GreatTemp + 1;
          gW.Nat[pid].RelSat := ClampI(gW.Nat[pid].RelSat + 140, 0, 1000);
          gW.Nat[pid].Prestige := ClampI(gW.Nat[pid].Prestige + 60, 0, 1000);
          gW.TurnActs := gW.TurnActs or TA_TEMPLE;
          lastMsg := 'Dedicated Great Temple #' + FmtInt(gW.Nat[pid].GreatTemp) + '!';
        end;
      end
      else if ch = '4' then
      begin
        if (gW.TurnActs and TA_RITES) <> 0 then lastMsg := 'Sacred Rites already held.'
        else if gW.Nat[pid].Treasury < 300 then lastMsg := 'Need 30c for Sacred Rites.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 300;
          gW.Nat[pid].Stability := ClampI(gW.Nat[pid].Stability + 60, 0, 1000);
          gW.Nat[pid].RelSat := ClampI(gW.Nat[pid].RelSat + 70, 0, 1000);
          gW.TurnActs := gW.TurnActs or TA_RITES;
          lastMsg := 'Sacred Rites calmed the realm (+6 stab, +7 sat).';
        end;
      end
      else if ch = '5' then
      begin
        if (gW.TurnActs and TA_MISSION) <> 0 then lastMsg := 'Missionaries already dispatched.'
        else if gW.Nat[pid].Treasury < 350 then lastMsg := 'Need 35c for missionaries.'
        else
        begin
          WriteLn('  [0] Preach at Home  |  [1-7] Spread Faith Abroad');
          sub := AskChoice('Mission destination [0-7]: ');
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 350;
          gW.TurnActs := gW.TurnActs or TA_MISSION;
          if (sub >= '1') and (sub <= '7') then
          begin
            i := Ord(sub) - Ord('1');
            if (i <> pid) and gW.Nat[i].Alive then
            begin
              if gW.Nat[i].FaithSh[gW.Nat[pid].StateRel] < 45 then
              begin
                gW.Nat[i].FaithSh[gW.Nat[pid].StateRel] :=
                  gW.Nat[i].FaithSh[gW.Nat[pid].StateRel] + 7;
                if gW.Nat[i].FaithSh[gW.Nat[i].StateRel] > 15 then
                  gW.Nat[i].FaithSh[gW.Nat[i].StateRel] :=
                    gW.Nat[i].FaithSh[gW.Nat[i].StateRel] - 7;
              end;
              lastMsg := 'Missionaries spread ' + RelShort[gW.Nat[pid].StateRel] +
                         ' in ' + NatShort[i] + ' (+7% share)!';
            end
            else sub := '0';
          end;
          if not ((sub >= '1') and (sub <= '7')) then
          begin
            if gW.Nat[pid].FaithSh[gW.Nat[pid].StateRel] < 92 then
              gW.Nat[pid].FaithSh[gW.Nat[pid].StateRel] :=
                gW.Nat[pid].FaithSh[gW.Nat[pid].StateRel] + 6;
            gW.Nat[pid].RelNet := ClampI(gW.Nat[pid].RelNet + 50, 0, 1000);
            lastMsg := 'Home mission strengthened ' + RelShort[gW.Nat[pid].StateRel] + '.';
          end;
        end;
      end
      else if ch = '6' then
      begin
        if (not gW.Nat[pid].HasPet) or gW.Nat[pid].PetAcc then
          lastMsg := 'No unanswered petition awaits.'
        else if AskYesNo('Grant the High Priesthood''s sacred petition? (Y/N): ', True) then
        begin
          gW.Nat[pid].PetAcc := True;
          gW.Nat[pid].RelSat := ClampI(gW.Nat[pid].RelSat + 120, 0, 1000);
          lastMsg := 'Sacred vow taken! Humble ' + NatShort[gW.Nat[pid].PetTarget] + '.';
        end
        else
        begin
          gW.Nat[pid].HasPet := False;
          gW.Nat[pid].RelSat := ClampI(gW.Nat[pid].RelSat - 140, 0, 1000);
          lastMsg := 'Petition declined (-14 temple satisfaction).';
        end;
      end
      else if ch = '7' then
      begin
        for i := 0 to REL_COUNT - 1 do
          WriteLn('    [', i + 1, '] ', PadR(RelName[i], 22), ' (', gW.Nat[pid].FaithSh[i], '%)');
        sub := AskChoice('Adopt faith [1-7, 0=Cancel]: ');
        if (sub >= '1') and (sub <= '7') then
        begin
          i := Ord(sub) - Ord('1');
          if i = gW.Nat[pid].StateRel then lastMsg := 'Already our state faith.'
          else
          begin
            gW.Nat[pid].StateRel := i;
            gW.Nat[pid].Stability := ClampI(gW.Nat[pid].Stability - 120, 0, 1000);
            gW.Nat[pid].RelSat := 600;
            lastMsg := 'Adopted ' + RelName[i] + ' (-12 stab).';
            AddChron('Adopted ' + RelShort[i] + ' as state faith.');
          end;
        end;
      end;
    end;
  end;
end;

overlay function OvEnvoys(directTgt: Byte; fromMap: Boolean; var outTgt: Byte): Byte;
var
  pid, tgt, i, cnt: Byte;
  tgts: array[0..6] of Byte;
  ch: Char;
  lastMsg, syn: Str64;
  done, innerDone: Boolean;
  offer, score: Integer;
begin
  pid := gW.PlayerId;
  OvEnvoys := 0;
  outTgt := NAT_NONE;
  done := False;
  while not done do
  begin
    if directTgt <> NAT_NONE then
    begin
      tgt := directTgt;
      directTgt := NAT_NONE;
      done := fromMap;
    end
    else
    begin
      TermClear;
      ShowTopBar(True);
      WriteLn('  THE ENVOYS -- SELECT A FOREIGN COURT');
      Hr('-', 78);
      cnt := 0;
      for i := 0 to NAT_COUNT - 1 do
        if (i <> pid) and gW.Nat[i].Alive then
        begin
          tgts[cnt] := i;
          cnt := cnt + 1;
          Write('  [', cnt, '] ', PadR(NatShort[i], 14),
                ' Rel:', PadL(FmtSgn(gW.Rel[pid, i]), 4),
                '  Prv:', PadL(FmtInt(gW.Nat[i].Provinces), 2),
                '  Army:', PadL(FmtComma(gW.Nat[i].Troops), 6));
          if AtWar(pid, i) then Write(' [WAR]')
          else if IsAllied(pid, i) then Write(' [ALLY]')
          else if HasTrade(pid, i) then Write(' [TRADE]');
          if gW.TribOver[i] = pid then Write(' [TRIB]');
          WriteLn;
        end;
      Hr('-', 78);
      ch := AskChoice('Choose realm [1-' + FmtInt(cnt) + '/0]: ');
      if (ch >= '1') and ((Ord(ch) - Ord('1')) < cnt) then
        tgt := tgts[Ord(ch) - Ord('1')]
      else
        Exit;
    end;

    lastMsg := '';
    innerDone := False;
    while not innerDone do
    begin
      syn := '';
      if (gW.Nat[tgt].EndowMask and ENDOW_TIMBER) <> 0 then syn := syn + 'Timber ';
      if (gW.Nat[tgt].EndowMask and ENDOW_ORE) <> 0 then syn := syn + 'Ore ';
      if (gW.Nat[tgt].EndowMask and ENDOW_GRAIN) <> 0 then syn := syn + 'Grain ';
      if (gW.Nat[tgt].EndowMask and ENDOW_LUXURY) <> 0 then syn := syn + 'Luxury';
      TermClear;
      ShowTopBar(True);
      Write('  ENVOYS TO ', UpperStr(NatName[tgt]), ' | Rel:', FmtSgn(gW.Rel[pid, tgt]));
      if AtWar(pid, tgt) then Write(' [WAR]')
      else if IsAllied(pid, tgt) then Write(' [ALLY]')
      else if HasTrade(pid, tgt) then Write(' [TRADE]');
      WriteLn;
      WriteLn('  Army:', FmtComma(gW.Nat[tgt].Troops), '  Flt:', gW.Nat[tgt].Fleet,
              '  Exh:', FmtFx0(gW.Nat[tgt].WarExh), '  Exports:', syn);
      Hr('-', 78);
      WriteLn('  [1] Send Gift (45c)              [5] Declare War (triggers allies!)');
      WriteLn('  [2] Propose Trade Pact           [6] End Trade / Alliance');
      WriteLn('  [3] Propose Alliance             [7] Covert Operations (w/ odds)...');
      WriteLn('  [4] Peace Negotiations...        [8] Prisoner Exchange...');
      WriteLn('  [0] Back');
      if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
      Hr('-', 78);
      ch := AskChoice('Envoys [1-8/0]: ');
      if (ch = '0') or (ch = 'q') or (ch = #13) then innerDone := True
      else if ch = '1' then
      begin
        if (gW.GiftsSent and BitMask(tgt)) <> 0 then lastMsg := 'Already sent a gift this year.'
        else if gW.Nat[pid].Treasury < 450 then lastMsg := 'Need 45c for diplomatic gifts.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 450;
          gW.Nat[tgt].Treasury := ClampI(gW.Nat[tgt].Treasury + 300, 0, 30000);
          gW.GiftsSent := gW.GiftsSent or BitMask(tgt);
          gW.Rel[pid, tgt] := ClampI(gW.Rel[pid, tgt] + 14, -100, 100);
          gW.Rel[tgt, pid] := gW.Rel[pid, tgt];
          lastMsg := 'Gifts welcomed warmly (+14 relations).';
        end;
      end
      else if ch = '2' then
      begin
        if AtWar(pid, tgt) then lastMsg := 'Cannot trade while at war.'
        else if HasTrade(pid, tgt) then lastMsg := 'Trade Pact already active.'
        else if gW.Rel[pid, tgt] < -15 then lastMsg := 'Relations too cold for trade (need >= -15).'
        else
        begin
          gW.TradeM[pid] := gW.TradeM[pid] or BitMask(tgt);
          gW.TradeM[tgt] := gW.TradeM[tgt] or BitMask(pid);
          gW.Rel[pid, tgt] := ClampI(gW.Rel[pid, tgt] + 8, -100, 100);
          gW.Rel[tgt, pid] := gW.Rel[pid, tgt];
          lastMsg := 'Trade Pact signed with ' + NatShort[tgt] + '!';
          AddChron('Signed Trade Pact with ' + NatShort[tgt] + '.');
        end;
      end
      else if ch = '3' then
      begin
        if AtWar(pid, tgt) then lastMsg := 'Cannot ally while at war.'
        else if IsAllied(pid, tgt) then lastMsg := 'Already bound in alliance.'
        else if gW.Rel[pid, tgt] < 25 then lastMsg := 'Need relations >= +25 for alliance.'
        else
        begin
          gW.AlliedM[pid] := gW.AlliedM[pid] or BitMask(tgt);
          gW.AlliedM[tgt] := gW.AlliedM[tgt] or BitMask(pid);
          gW.Nat[pid].AllyStrain[tgt] := 0;
          gW.Nat[tgt].AllyStrain[pid] := 0;
          lastMsg := 'Defensive Alliance sealed with ' + NatShort[tgt] + '!';
          AddChron('Allied with ' + NatShort[tgt] + '.');
        end;
      end
      else if ch = '4' then
      begin
        if not AtWar(pid, tgt) then lastMsg := 'We are not at war with ' + NatShort[tgt] + '.'
        else
        begin
          WriteLn('  War Exhaustion: Us ', FmtFx0(gW.Nat[pid].WarExh),
                  ' | ', NatShort[tgt], ' ', FmtFx0(gW.Nat[tgt].WarExh));
          if AskNum('Offer peace indemnity coin (0 = white peace): ', offer) then
          begin
            offer := ClampI(offer, 0, 3000);
            score := (gW.Nat[tgt].WarExh div 8) + offer - 12;
            if gW.Nat[pid].Troops > gW.Nat[tgt].Troops then score := score + 22;
            if gW.Nat[pid].Treasury < offer * 10 then lastMsg := 'Insufficient coin for indemnity.'
            else if score < 18 then
              lastMsg := NatShort[tgt] + ' refused peace (offer more coin or press war).'
            else
            begin
              gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - offer * 10;
              gW.Nat[tgt].Treasury := ClampI(gW.Nat[tgt].Treasury + offer * 10, 0, 30000);
              gW.AtWarM[pid] := gW.AtWarM[pid] and (not BitMask(tgt));
              gW.AtWarM[tgt] := gW.AtWarM[tgt] and (not BitMask(pid));
              gW.Truce[pid, tgt] := 6;
              gW.Truce[tgt, pid] := 6;
              CancelCampsBetween(pid, tgt);
              lastMsg := 'Peace Treaty signed (6-yr truce)!';
              AddChron('Concluded peace with ' + NatShort[tgt] + '.');
            end;
          end;
        end;
      end
      else if ch = '5' then
      begin
        if AtWar(pid, tgt) then lastMsg := 'Already at war!'
        else if gW.Truce[pid, tgt] > 0 then
          lastMsg := 'Active truce (' + FmtInt(gW.Truce[pid, tgt]) + ' yrs left).'
        else if AskYesNo('Declare war on ' + NatShort[tgt] + '? (Y/N): ', False) then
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
          lastMsg := 'War declared on ' + NatShort[tgt] + '!';
          AddChron('Declared war upon ' + NatShort[tgt] + '.');
        end;
      end
      else if ch = '6' then
      begin
        if IsAllied(pid, tgt) then
        begin
          gW.AlliedM[pid] := gW.AlliedM[pid] and (not BitMask(tgt));
          gW.AlliedM[tgt] := gW.AlliedM[tgt] and (not BitMask(pid));
          gW.Rel[pid, tgt] := ClampI(gW.Rel[pid, tgt] - 20, -100, 100);
          gW.Rel[tgt, pid] := gW.Rel[pid, tgt];
          lastMsg := 'Ended alliance with ' + NatShort[tgt] + '.';
        end
        else if HasTrade(pid, tgt) then
        begin
          gW.TradeM[pid] := gW.TradeM[pid] and (not BitMask(tgt));
          gW.TradeM[tgt] := gW.TradeM[tgt] and (not BitMask(pid));
          lastMsg := 'Cancelled Trade Pact with ' + NatShort[tgt] + '.';
        end
        else lastMsg := 'No active Trade Pact or Alliance to end.';
      end
      else if ch = '7' then
      begin
        outTgt := tgt;
        OvEnvoys := 1;
        Exit;
      end
      else if ch = '8' then
      begin
        outTgt := tgt;
        OvEnvoys := 2;
        Exit;
      end;
    end;
  end;
end;

{ mode: 1=Covert Ops, 2=Prisoner Exchange }
overlay procedure OvCovertPris(tgt, mode: Byte);
var
  pid, i, third, bi: Byte;
  sub: Char;
  lastMsg: Str64;
  offer, ours, theirs, cost, odds, det: Integer;
begin
  pid := gW.PlayerId;
  lastMsg := '';
  if mode = 1 then
  begin
    if (gW.TurnActs and TA_COVERT) <> 0 then lastMsg := 'Already ran a covert op this year.'
    else
    begin
      odds := ClampI(52 + gW.Nat[pid].DepSkill * 3 - gW.Nat[tgt].DepSkill * 2 +
                     (gW.Nat[tgt].FaithSh[gW.Nat[pid].StateRel] div 3), 25, 88);
      det := ClampI(40 - gW.Nat[pid].DepSkill * 2, 12, 48);
      WriteLn('  COVERT OPS vs ', NatShort[tgt], ' (Est. Success ', odds,
              '% | Detect Risk ', det, '%):');
      for i := 0 to 7 do
        WriteLn('    [', i + 1, '] ', PadR(CovName[i], 17), ' (', FmtFx0(CovCost[i]), 'c)');
      sub := AskChoice('Covert op [1-8, 0=Cancel]: ');
      if (sub >= '1') and (sub <= '8') then
      begin
        i := Ord(sub) - Ord('1');
        cost := CovCost[i];
        if gW.Nat[pid].Treasury < cost then lastMsg := 'Insufficient treasury for agents.'
        else
        begin
          gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
          gW.TurnActs := gW.TurnActs or TA_COVERT;
          if RngRange(0, 99) < odds then
          begin
            case i of
              0: begin
                   gW.Nat[tgt].Forts := ClampI(gW.Nat[tgt].Forts - 90, 0, 1000);
                   lastMsg := 'Agents sabotaged ' + NatShort[tgt] + '''s border forts!';
                 end;
              1: begin
                   gW.Nat[tgt].Grain := ClampI(gW.Nat[tgt].Grain - 280, 0, gW.Nat[tgt].GrainCap);
                   lastMsg := 'Agents torched ' + NatShort[tgt] + '''s granaries!';
                 end;
              2: begin
                   gW.Nat[tgt].Stability := ClampI(gW.Nat[tgt].Stability - 85, 0, 1000);
                   lastMsg := 'Agitators stirred unrest in ' + NatShort[tgt] + '!';
                 end;
              3: begin
                   gW.Nat[tgt].GenLoy := ClampI(gW.Nat[tgt].GenLoy - 140, 0, 1000);
                   lastMsg := 'Bribed rival officers in ' + NatShort[tgt] + '!';
                 end;
              4: begin
                   third := NAT_NONE;
                   for bi := 0 to NAT_COUNT - 1 do
                     if (bi <> pid) and (bi <> tgt) and IsAllied(tgt, bi) then third := bi;
                   if third <> NAT_NONE then
                   begin
                     gW.Nat[tgt].AllyStrain[third] := gW.Nat[tgt].AllyStrain[third] + 2;
                     gW.Rel[tgt, third] := ClampI(gW.Rel[tgt, third] - 25, -100, 100);
                     lastMsg := 'Sowed discord between ' + NatShort[tgt] + ' & ' + NatShort[third] + '!';
                   end
                   else
                   begin
                     gW.Nat[tgt].Prestige := ClampI(gW.Nat[tgt].Prestige - 60, 0, 1000);
                     lastMsg := 'Spread slanders against ' + NatShort[tgt] + '''s envoys!';
                   end;
                 end;
              5: begin
                   gW.Nat[pid].TechProg[0] := gW.Nat[pid].TechProg[0] + 220;
                   if gW.Nat[pid].TechProg[0] >= 1000 then
                   begin
                     gW.Nat[pid].TechProg[0] := gW.Nat[pid].TechProg[0] - 1000;
                     gW.Nat[pid].TechLv[0] := gW.Nat[pid].TechLv[0] + 1;
                     lastMsg := 'Stolen scrolls triggered an Agronomy breakthrough!';
                   end
                   else
                     lastMsg := 'Copied secret scrolls (+22% Agronomy progress)!';
                 end;
              6: begin
                   if gW.Nat[tgt].FaithSh[gW.Nat[pid].StateRel] < 45 then
                     gW.Nat[tgt].FaithSh[gW.Nat[pid].StateRel] :=
                       gW.Nat[tgt].FaithSh[gW.Nat[pid].StateRel] + 10;
                   gW.Nat[tgt].Forts := ClampI(gW.Nat[tgt].Forts - 60, 0, 1000);
                   lastMsg := 'Fifth Columnists planted inside ' + NatShort[tgt] + '''s walls!';
                 end;
              7: begin
                   gW.Nat[tgt].RelSat := ClampI(gW.Nat[tgt].RelSat - 130, 0, 1000);
                   gW.Nat[tgt].RelNet := ClampI(gW.Nat[tgt].RelNet - 70, 0, 1000);
                   lastMsg := 'Raided ' + NatShort[tgt] + '''s sanctuaries (-13 sat)!';
                 end;
            end;
          end
          else
            lastMsg := 'Our covert agents failed to reach their target.';
          if RngRange(0, 99) < det then
          begin
            gW.Rel[pid, tgt] := ClampI(gW.Rel[pid, tgt] - 22, -100, 100);
            gW.Rel[tgt, pid] := gW.Rel[pid, tgt];
            lastMsg := lastMsg + ' (EXPOSED -22 rel!)';
          end;
        end;
      end;
    end;
  end
  else
  begin
    ours := gW.MilPris[tgt, pid];
    theirs := gW.MilPris[pid, tgt];
    WriteLn('  Prisoners: We hold ', FmtComma(theirs * 10),
            ' of theirs | They hold ', FmtComma(ours * 10), ' of ours.');
    sub := AskChoice('[1] Swap  [2] Buy Back Ours  [3] Ransom Theirs  [0] Cancel: ');
    if sub = '1' then
    begin
      if (ours <= 0) or (theirs <= 0) then lastMsg := 'Both sides must hold prisoners to swap.'
      else
      begin
        if ours < theirs then offer := ours else offer := theirs;
        gW.MilPris[tgt, pid] := gW.MilPris[tgt, pid] - offer;
        gW.MilPris[pid, tgt] := gW.MilPris[pid, tgt] - offer;
        gW.Nat[pid].Troops := ClampI(gW.Nat[pid].Troops + offer * 10, 0, 30000);
        gW.Nat[tgt].Troops := ClampI(gW.Nat[tgt].Troops + offer * 10, 0, 30000);
        lastMsg := 'Swapped ' + FmtComma(offer * 10) + ' soldiers each.';
      end;
    end
    else if sub = '2' then
    begin
      cost := MulDiv(ours, 15, 1);
      if ours <= 0 then lastMsg := 'They hold none of our soldiers.'
      else if gW.Nat[pid].Treasury < cost then lastMsg := 'Need ' + FmtFx0(cost) + 'c.'
      else
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
        gW.Nat[tgt].Treasury := ClampI(gW.Nat[tgt].Treasury + cost, 0, 30000);
        gW.Nat[pid].Troops := ClampI(gW.Nat[pid].Troops + MulDiv(ours, 10, 1), 0, 30000);
        gW.MilPris[tgt, pid] := 0;
        lastMsg := 'Ransomed home ' + FmtComma(MulDiv(ours, 10, 1)) + ' soldiers.';
      end;
    end
    else if sub = '3' then
    begin
      cost := MulDiv(theirs, 12, 1);
      if theirs <= 0 then lastMsg := 'We hold none of their soldiers.'
      else if gW.Nat[tgt].Treasury < cost then lastMsg := NatShort[tgt] + ' lacks coin to pay.'
      else
      begin
        gW.Nat[pid].Treasury := ClampI(gW.Nat[pid].Treasury + cost, 0, 30000);
        gW.Nat[tgt].Treasury := gW.Nat[tgt].Treasury - cost;
        gW.Nat[tgt].Troops := ClampI(gW.Nat[tgt].Troops + MulDiv(theirs, 10, 1), 0, 30000);
        gW.MilPris[pid, tgt] := 0;
        lastMsg := 'Collected +' + FmtFx0(cost) + 'c ransom.';
      end;
    end;
  end;
  if Length(lastMsg) > 0 then WriteLn('  >> ', lastMsg);
end;
