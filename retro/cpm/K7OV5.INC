{ K7OV5.INC -- Overlays 16-19: Full Tactical Battle, Economy/Religion/Politics, Events & Endgame }

overlay procedure OvBattle(ci: Byte; var outWon: Boolean; var outLA, outLD: Integer);
var
  pid, atk, dfn, ter, rd, at, dt, rec, cnt, ti, ctr: Byte;
  pAtk, pDfn, inter, isMeet, canChar, isMilD: Boolean;
  atkT, dfnT, initA, initD, atkM, dfnM, maxM, milAdd, pwrA, pwrD: Integer;
  casA, casD, lossA, lossD, fitA, fitD, fifthCh: Integer;
  ch: Char;
  recWhy: Str64;
  p1: Str76;

  function DocFit(doc, tac: Byte): Integer;
  begin
    case tac of
      TAC_PHALANX:   DocFit := DocHvy[doc];
      TAC_FLANK_CAV: DocFit := DocCav[doc];
      TAC_SKIRMISH:  DocFit := DocLgt[doc];
      TAC_SHIELD:    DocFit := (DocHvy[doc] + 100) div 2;
      TAC_FEIGNED:   DocFit := (DocCav[doc] + DocLgt[doc]) div 2;
      TAC_AMBUSH:    DocFit := DocLgt[doc] + 10;
      TAC_CHARIOT:   DocFit := DocCav[doc] + 12;
    else DocFit := 100;
    end;
  end;

begin
  if (not gW.Camps[ci].Active) or (gW.Camps[ci].TurnsLeft > 0) then Exit;
  pid := gW.PlayerId;
  atk := gW.Camps[ci].Attacker;
  dfn := gW.Camps[ci].Defender;
  ctr := gW.Camps[ci].CounterIdx;
  isMeet := (ctr <> 255) and gW.Camps[ctr].Active;
  pAtk := (atk = pid);
  pDfn := (dfn = pid);
  inter := pAtk or pDfn;

  atkT := gW.Camps[ci].Troops;
  milAdd := 0;
  isMilD := False;
  if isMeet then
  begin
    dfnT := gW.Camps[ctr].Troops;
    ter := TER_MEETING;
  end
  else
  begin
    dfnT := HomeTroops(dfn);
    if pDfn and (gW.Camps[ci].Objective <> OBJ_NAVAL_RAID) then
    begin
      maxM := ClampI(MulDiv(gW.Nat[dfn].Smallhold, 30, 1), 400, 4500);
      WriteLn;
      Hr('=', 78);
      WriteLn('  EMERGENCY DEFENSE: ', NatShort[atk], ' invades our homeland!');
      if AskYesNo('Raise up to ' + FmtComma(maxM) + ' citizen militia? (Y/N): ', True) then
      begin
        milAdd := maxM;
        gW.Nat[dfn].Militia := milAdd;
        if milAdd > dfnT then isMilD := True;
        dfnT := ClampI(dfnT + milAdd, 0, 30000);
      end;
    end;
    if gW.Camps[ci].Objective = OBJ_NAVAL_RAID then ter := TER_COASTAL
    else if gW.Camps[ci].Objective = OBJ_BESIEGE then ter := TER_SIEGE
    else ter := RngNext mod 4;
  end;

  { Fifth Column check: co-religionists inside defender's walls }
  if (not isMeet) and (gW.Nat[atk].StateRel <> gW.Nat[dfn].StateRel) then
  begin
    fifthCh := gW.Nat[dfn].FaithSh[gW.Nat[atk].StateRel];
    if (fifthCh >= 12) and (RngRange(0, 99) < fifthCh) then
    begin
      lossD := dfnT div 8;
      dfnT := ClampI(dfnT - lossD, 100, 30000);
      gW.Nat[dfn].Forts := ClampI(gW.Nat[dfn].Forts - 120, 0, 1000);
      if inter then
      begin
        WriteLn('  ! FIFTH COLUMN: ', RelShort[gW.Nat[atk].StateRel],
                ' sympathizers opened a postern gate (-', FmtComma(lossD), ' defenders)!');
      end;
      AddChron('Fifth Column aided ' + NatShort[atk] + ' at ' + NatShort[dfn] + '!');
    end;
  end;

  initA := atkT;
  initD := dfnT;
  atkM := 640 + (gW.Nat[atk].Training div 4) + (gW.Nat[atk].Cohesion div 10) -
          (gW.Nat[atk].WarExh div 6);
  dfnM := 670 + (gW.Nat[dfn].Training div 4) + (gW.Nat[dfn].Cohesion div 10) -
          (gW.Nat[dfn].WarExh div 6);
  if gW.Nat[atk].RelSat >= 720 then atkM := atkM + 45;
  if gW.Nat[dfn].RelSat >= 720 then dfnM := dfnM + 45;
  if ter = TER_SIEGE then dfnM := dfnM + (gW.Nat[dfn].Forts div 5);
  atkM := ClampI(atkM, 300, 1050);
  dfnM := ClampI(dfnM, 300, 1050);

  canChar := (gW.Nat[pid].Chariots >= 5) and (ter <> TER_PASS) and (ter <> TER_SIEGE) and
             (not (pDfn and isMilD));

  rd := 1;
  while (rd <= 4) and (atkT >= 150) and (dfnT >= 150) and (atkM >= 180) and (dfnM >= 180) do
  begin
    at := RngNext mod 5;
    if gW.Nat[atk].GenTrait = 0 then at := TAC_FLANK_CAV
    else if (gW.Nat[atk].GenTrait = 1) and (ter = TER_PASS) then at := TAC_SHIELD;
    dt := RngNext mod 5;
    if isMilD then dt := TAC_AMBUSH
    else if gW.Nat[dfn].GenTrait = 1 then dt := TAC_SHIELD;

    if inter then
    begin
      if pDfn and isMilD then
      begin rec := TAC_AMBUSH; recWhy := 'Militia excel at Ambush & Skirmish.'; end
      else if (ter = TER_SIEGE) or (ter = TER_PASS) then
      begin rec := TAC_SHIELD; recWhy := 'Narrow terrain favors Shield Wall.'; end
      else if canChar and (ter = TER_PLAIN) and (gW.Nat[dfn].LastWea <> WEA_FLOODS) then
      begin rec := TAC_CHARIOT; recWhy := 'Dry open plain suits Chariot Shock!'; end
      else if (gW.Nat[pid].FastCav > 800) and (ter = TER_PLAIN) then
      begin rec := TAC_FLANK_CAV; recWhy := 'Strong cavalry can turn their flank.'; end
      else
      begin rec := TAC_PHALANX; recWhy := 'Steady heavy line matches doctrine.'; end;

      TermClear;
      ShowTopBar(True);
      WriteLn('  BATTLE RD ', rd, ' | ', NatShort[atk], ' (', FmtComma(atkT), ', Mor ',
              FmtFx0(atkM), ') vs ', NatShort[dfn], ' (', FmtComma(dfnT), ', Mor ',
              FmtFx0(dfnM), ')');
      WriteLn('  Terrain: ', TerName[ter], ' | Weather: ', WeaName[gW.Nat[dfn].LastWea]);
      p1 := LoadProse(STR_BTER_BASE + ter);
      if (rd = 1) and (Length(p1) > 0) then WriteLn('  ', p1);
      WriteLn('  Counsel: ', TacName[rec], ' -- ', recWhy);
      Hr('-', 78);
      if pDfn and isMilD then
      begin
        WriteLn('  [1] ', TacName[TAC_SKIRMISH], '   [2] ', TacName[TAC_AMBUSH],
                '   [3] ', TacName[TAC_WITHDRAW]);
        ch := AskChoice('Militia tactic [1-3, Enter=Counsel]: ');
        if ch = '1' then ti := TAC_SKIRMISH
        else if ch = '2' then ti := TAC_AMBUSH
        else if ch = '3' then ti := TAC_WITHDRAW
        else ti := rec;
      end
      else
      begin
        if canChar then cnt := 7 else cnt := 6;
        for ti := 0 to cnt - 1 do
        begin
          if ti = 6 then WriteLn('  [7] ', TacName[TAC_CHARIOT])
          else WriteLn('  [', ti + 1, '] ', TacName[ti]);
        end;
        Hr('-', 78);
        ch := AskChoice('Choose tactic [1-' + FmtInt(cnt) + ', Enter=Counsel]: ');
        if (ch >= '1') and ((Ord(ch) - Ord('1')) < cnt) then
        begin
          ti := Ord(ch) - Ord('1');
          if ti = 6 then ti := TAC_CHARIOT;
        end
        else ti := rec;
      end;
      if pAtk then at := ti else dt := ti;
    end;

    if at = TAC_WITHDRAW then begin atkM := 0; rd := 9; end
    else if dt = TAC_WITHDRAW then begin dfnM := 0; rd := 9; end
    else
    begin
      fitA := DocFit(gW.Nat[atk].Doctrine, at);
      fitD := DocFit(gW.Nat[dfn].Doctrine, dt);
      pwrA := MulDiv(atkT, MulDiv(fitA, 60 + (gW.Nat[atk].Training div 15) + gW.Nat[atk].GenSkill * 4, 100), 100);
      pwrD := MulDiv(dfnT, MulDiv(fitD, 63 + (gW.Nat[dfn].Training div 15) + gW.Nat[dfn].GenSkill * 4, 100), 100);
      if gW.Nat[atk].GenTrait = 3 then pwrA := MulDiv(pwrA, 108, 100);
      if gW.Nat[dfn].GenTrait = 3 then pwrD := MulDiv(pwrD, 108, 100);
      if (at = TAC_FLANK_CAV) and (dt = TAC_SKIRMISH) then pwrA := MulDiv(pwrA, 5, 4);
      if (dt = TAC_FLANK_CAV) and (at = TAC_SKIRMISH) then pwrD := MulDiv(pwrD, 5, 4);
      if (dt = TAC_SHIELD) and (at = TAC_PHALANX) then pwrD := MulDiv(pwrD, 6, 5);
      if (at = TAC_SHIELD) and (dt = TAC_PHALANX) then pwrA := MulDiv(pwrA, 6, 5);
      if (dt = TAC_AMBUSH) and ((ter = TER_HILLS) or (ter = TER_PASS)) then
        pwrD := MulDiv(pwrD, 5, 4);
      if at = TAC_CHARIOT then
      begin
        if (gW.Nat[dfn].LastWea = WEA_FLOODS) or (gW.Nat[dfn].LastWea = WEA_STORMY) then
          pwrA := MulDiv(pwrA, 85, 100)
        else pwrA := MulDiv(pwrA, 5, 4);
      end;
      if dt = TAC_CHARIOT then
      begin
        if (gW.Nat[dfn].LastWea = WEA_FLOODS) or (gW.Nat[dfn].LastWea = WEA_STORMY) then
          pwrD := MulDiv(pwrD, 85, 100)
        else pwrD := MulDiv(pwrD, 5, 4);
      end;
      pwrA := pwrA + MulDiv(pwrA, RngRange(-12, 14), 100);

      casA := atkT div 9;
      if pwrD > pwrA then casA := casA + (atkT div 10);
      if casA > atkT then casA := atkT;
      casD := dfnT div 9;
      if pwrA > pwrD then casD := casD + (dfnT div 10);
      if casD > dfnT then casD := dfnT;

      atkT := atkT - casA;
      dfnT := dfnT - casD;
      if pwrA > pwrD then begin dfnM := dfnM - 160; atkM := atkM - 45; end
      else begin atkM := atkM - 165; dfnM := dfnM - 45; end;

      if inter then
      begin
        WriteLn;
        WriteLn('  DISPATCH (Rd ', rd, '): ', TacName[at], ' vs ', TacName[dt]);
        WriteLn('    ', NatShort[atk], ': ', FmtComma(atkT), ' left (slain ', FmtComma(casA),
                ', mor ', FmtFx0(atkM), ')');
        WriteLn('    ', NatShort[dfn], ': ', FmtComma(dfnT), ' left (slain ', FmtComma(casD),
                ', mor ', FmtFx0(dfnM), ')');
        if pwrA > pwrD then WriteLn('    Momentum favors ', NatShort[atk], '!')
        else WriteLn('    Momentum favors ', NatShort[dfn], '!');
        PressEnter('[Enter] Next Round');
      end;
      rd := rd + 1;
    end;
  end;

  outLA := initA - atkT;
  outLD := initD - dfnT;
  outWon := ((atkT > 0) and (atkM >= dfnM)) or (dfnT = 0);
  gW.Nat[atk].Troops := ClampI(gW.Nat[atk].Troops - outLA, 0, 30000);
  if gW.Nat[atk].FastCav > gW.Nat[atk].Troops then
    gW.Nat[atk].FastCav := gW.Nat[atk].Troops;
  if milAdd > 0 then
  begin
    if outLD > milAdd then
      gW.Nat[dfn].Troops := ClampI(gW.Nat[dfn].Troops - (outLD - milAdd), 0, 30000);
    gW.Nat[dfn].Militia := 0;
  end
  else
    gW.Nat[dfn].Troops := ClampI(gW.Nat[dfn].Troops - outLD, 0, 30000);
  if gW.Nat[dfn].FastCav > gW.Nat[dfn].Troops then
    gW.Nat[dfn].FastCav := gW.Nat[dfn].Troops;
end;

overlay procedure OvBattleEnd(ci: Byte; wonAtk: Boolean; lossA, lossD: Integer);
var
  pid, atk, dfn, ctr, pi: Byte;
  pAtk, pDfn, inter, isMeet, took: Boolean;
  loot, cap: Integer;
  sumLine: Str64;

  procedure ApplyCaptives(win, lose: Byte; rawLoss: Integer);
  var
    pol: Byte;
  begin
    cap := rawLoss div 30;
    if cap <= 0 then Exit;
    pol := gW.Nat[win].CaptPol;
    if pol = 3 then
    begin
      { Release mercifully on the field }
      gW.Nat[win].Prestige := ClampI(gW.Nat[win].Prestige + 25, 0, 1000);
      gW.Nat[win].SlaveUnr := ClampI(gW.Nat[win].SlaveUnr - 25, 0, 1000);
      gW.Rel[win, lose] := ClampI(gW.Rel[win, lose] + 8, -100, 100);
      gW.Rel[lose, win] := gW.Rel[win, lose];
    end
    else if pol = 2 then
    begin
      { Enslave war captives }
      gW.Nat[win].HeldSlaves := ClampI(gW.Nat[win].HeldSlaves + cap, 0, 1000);
      gW.Nat[win].SlaveUnr := ClampI(gW.Nat[win].SlaveUnr + cap * 2, 0, 1000);
      if cap >= 2 then
      begin
        gW.Nat[win].Slaves := ClampI(gW.Nat[win].Slaves + (cap div 2), 0, 400);
        gW.Nat[win].TotalPop := ClampI(gW.Nat[win].TotalPop + (cap div 2), 20, 900);
      end;
    end
    else
    begin
      { Ransom (0) or Hold 2yr (1): military prisoners + held captives for ransom/swap }
      gW.MilPris[win, lose] := ClampI(gW.MilPris[win, lose] + cap, 0, 1000);
      gW.Nat[win].HeldSlaves := ClampI(gW.Nat[win].HeldSlaves + cap, 0, 1000);
      if pol = 1 then
        gW.Nat[win].Prestige := ClampI(gW.Nat[win].Prestige + 8, 0, 1000);
    end;
  end;

begin
  pid := gW.PlayerId;
  atk := gW.Camps[ci].Attacker;
  dfn := gW.Camps[ci].Defender;
  ctr := gW.Camps[ci].CounterIdx;
  isMeet := (ctr <> 255) and gW.Camps[ctr].Active;
  pAtk := (atk = pid);
  pDfn := (dfn = pid);
  inter := pAtk or pDfn;

  gW.Nat[atk].WarExh := ClampI(gW.Nat[atk].WarExh + 90, 0, 1000);
  gW.Nat[dfn].WarExh := ClampI(gW.Nat[dfn].WarExh + 110, 0, 1000);

  if wonAtk then
  begin
    if gW.Nat[atk].GenWon < 250 then gW.Nat[atk].GenWon := gW.Nat[atk].GenWon + 1;
    if gW.Nat[dfn].GenLost < 250 then gW.Nat[dfn].GenLost := gW.Nat[dfn].GenLost + 1;
    ApplyCaptives(atk, dfn, lossD);
    if isMeet then
      sumLine := NatShort[atk] + ' shattered ' + NatShort[dfn] + ' on the high road'
    else if (gW.Camps[ci].Objective = OBJ_RAID) or
            (gW.Camps[ci].Objective = OBJ_NAVAL_RAID) then
    begin
      if gW.Nat[dfn].Treasury > 550 then loot := 550
      else loot := gW.Nat[dfn].Treasury div 2;
      gW.Nat[dfn].Treasury := gW.Nat[dfn].Treasury - loot;
      gW.Nat[atk].Treasury := ClampI(gW.Nat[atk].Treasury + loot, 0, 30000);
      if gW.Camps[ci].Objective = OBJ_NAVAL_RAID then
        sumLine := NatShort[atk] + ' raided coast of ' + NatShort[dfn]
      else
        sumLine := NatShort[atk] + ' raided ' + NatShort[dfn];
    end
    else if gW.Camps[ci].Objective = OBJ_SUBJUGATE then
    begin
      gW.TribOver[dfn] := atk;
      gW.TribAmt[dfn] := 450;
      gW.AtWarM[atk] := gW.AtWarM[atk] and (not BitMask(dfn));
      gW.AtWarM[dfn] := gW.AtWarM[dfn] and (not BitMask(atk));
      gW.Truce[atk, dfn] := 6;
      gW.Truce[dfn, atk] := 6;
      CancelCampsBetween(atk, dfn);
      sumLine := NatShort[dfn] + ' bent the knee as tributary to ' + NatShort[atk];
    end
    else
    begin
      took := False;
      for pi := 0 to PROV_COUNT - 1 do
        if (not took) and (gW.ProvOwn[pi] = dfn) then
        begin
          gW.ProvOwn[pi] := atk;
          gW.Nat[atk].Provinces := gW.Nat[atk].Provinces + 1;
          gW.Nat[dfn].Provinces := gW.Nat[dfn].Provinces - 1;
          took := True;
        end;
      if took and (gW.Nat[dfn].Provinces = 0) then
      begin
        gW.Nat[dfn].Alive := False;
        gW.Nat[dfn].ConqueredBy := atk;
        gW.TribOver[dfn] := NAT_NONE;
        gW.AtWarM[dfn] := 0;
        gW.TradeM[dfn] := 0;
        gW.AlliedM[dfn] := 0;
        for pi := 0 to NAT_COUNT - 1 do
        begin
          gW.AtWarM[pi] := gW.AtWarM[pi] and (not BitMask(dfn));
          gW.TradeM[pi] := gW.TradeM[pi] and (not BitMask(dfn));
          gW.AlliedM[pi] := gW.AlliedM[pi] and (not BitMask(dfn));
          if gW.TribOver[pi] = dfn then gW.TribOver[pi] := NAT_NONE;
        end;
        if dfn = pid then gW.GameOver := True;
        if (dfn = pid) or (atk = pid) then
          AddChron(NatShort[dfn] + ' fell to ' + NatShort[atk] + '!');
      end;
      sumLine := NatShort[atk] + ' seized a province from ' + NatShort[dfn];
    end;
    gW.Nat[atk].Prestige := ClampI(gW.Nat[atk].Prestige + 50, 0, 1000);
    { Fulfill Priesthood Conquest Urge vow if active! }
    if gW.Nat[atk].HasPet and gW.Nat[atk].PetAcc and (gW.Nat[atk].PetTarget = dfn) then
    begin
      gW.Nat[atk].HasPet := False;
      gW.Nat[atk].PetAcc := False;
      gW.Nat[atk].RelSat := ClampI(gW.Nat[atk].RelSat + 180, 0, 1000);
      gW.Nat[atk].Prestige := ClampI(gW.Nat[atk].Prestige + 60, 0, 1000);
      if atk = pid then AddNote('SACRED VOW FULFILLED! Temples rejoice over ' + NatShort[dfn] + '!');
    end;
  end
  else
  begin
    if gW.Nat[dfn].GenWon < 250 then gW.Nat[dfn].GenWon := gW.Nat[dfn].GenWon + 1;
    if gW.Nat[atk].GenLost < 250 then gW.Nat[atk].GenLost := gW.Nat[atk].GenLost + 1;
    ApplyCaptives(dfn, atk, lossA);
    sumLine := NatShort[dfn] + ' repulsed the host of ' + NatShort[atk];
  end;

  gW.Camps[ci].Active := False;
  if gW.Camps[ci].RulerLeads then
  begin
    gW.Nat[atk].RulerInCap := True;
    gW.Nat[atk].RulerCamp := 255;
  end;
  if isMeet then
  begin
    gW.Camps[ctr].Active := False;
    if gW.Camps[ctr].RulerLeads then
    begin
      gW.Nat[dfn].RulerInCap := True;
      gW.Nat[dfn].RulerCamp := 255;
    end;
  end;

  AddChron(sumLine);
  if inter then
  begin
    AddNote(sumLine);
    WriteLn;
    Hr('=', 78);
    if (pAtk and wonAtk) or (pDfn and (not wonAtk)) then
      WriteLn('  VICTORY ON THE FIELD!')
    else
      WriteLn('  DEFEAT ON THE FIELD');
    WriteLn('  ', sumLine);
    WriteLn('  ', NatShort[atk], ' lost ', FmtComma(lossA), '  |  ',
            NatShort[dfn], ' lost ', FmtComma(lossD));
    Hr('=', 78);
    PressEnter('[Enter] Continue Campaign Season');
  end
  else AddNews(sumLine);
end;

overlay procedure OvEconRel;
var
  pid, i, j, f: Byte;
  rev, exp, taxM, pay, dcap, grow, outM, tf, gain, tmod, strife: Integer;
  gr: TGreerRep;
  gb: TGrainRep;
begin
  pid := gW.PlayerId;
  WriteLn('  [Autumn] Harvest, coinage, classes, temples & court politics...');

  for i := 0 to NAT_COUNT - 1 do
    if gW.Nat[i].Alive then
    begin
      CalcGreer(i, gr);
      CalcGrain(i, gb);

      { Grain & Population }
      gW.Nat[i].Grain := ClampI(gW.Nat[i].Grain + gb.Net, 0, gW.Nat[i].GrainCap);
      if (gW.Nat[i].Grain = 0) and (gb.Net < 0) then
      begin
        gW.Nat[i].TotalPop := ClampI(gW.Nat[i].TotalPop - 5, 20, 900);
        gW.Nat[i].Smallhold := ClampI(gW.Nat[i].Smallhold - 3, 5, gW.Nat[i].TotalPop);
        gW.Nat[i].Estates := ClampI(gW.Nat[i].Estates - 2, 5, gW.Nat[i].TotalPop - gW.Nat[i].Smallhold);
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - 80, 0, 1000);
        if i = pid then
        begin
          AddNote('FAMINE! Empty granaries starved the countryside (-8 stab).');
          AddChron('Famine struck ' + NatShort[pid] + '.');
        end;
      end
      else
      begin
        if (gb.Net > 100) and (gr.AqCovPct >= 60) then grow := 3
        else if gb.Net > 100 then grow := 2
        else grow := 1;
        gW.Nat[i].TotalPop := ClampI(gW.Nat[i].TotalPop + grow, 20, 900);
        if gW.Nat[i].LandPol >= 3 then
          gW.Nat[i].Estates := gW.Nat[i].Estates + grow
        else
          gW.Nat[i].Smallhold := gW.Nat[i].Smallhold + grow;
      end;

      { Social Class Shifts driven by Land Policy & Slavery }
      if gW.Nat[i].LandPol <= 1 then
      begin
        if gW.Nat[i].Estates > 15 then
        begin gW.Nat[i].Estates := gW.Nat[i].Estates - 2; gW.Nat[i].Smallhold := gW.Nat[i].Smallhold + 2; end;
      end
      else if gW.Nat[i].LandPol >= 3 then
      begin
        if gW.Nat[i].Smallhold > 25 then
        begin gW.Nat[i].Smallhold := gW.Nat[i].Smallhold - 2; gW.Nat[i].Estates := gW.Nat[i].Estates + 2; end;
      end;
      if gW.Nat[i].SlavePol = 2 then
        gW.Nat[i].SlaveUnr := ClampI(gW.Nat[i].SlaveUnr + 22, 0, 1000)
      else if gW.Nat[i].SlavePol = 0 then
      begin
        gW.Nat[i].SlaveUnr := ClampI(gW.Nat[i].SlaveUnr - 20, 0, 1000);
        if gW.Nat[i].Slaves > 2 then gW.Nat[i].Smallhold := gW.Nat[i].Smallhold + 2;
      end;
      if (gW.Nat[i].SlaveUnr >= 760) and (RngRange(0, 99) < 35) then
      begin
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - 95, 0, 1000);
        gW.Nat[i].SlaveUnr := gW.Nat[i].SlaveUnr - 180;
        if i = pid then
        begin
          AddNote('SLAVE REVOLT! Rural uprising shook the estates (-9.5 stab)!');
          AddChron('Servile revolt shook ' + NatShort[pid] + '.');
        end;
      end;
      if gW.Nat[i].Smallhold + gW.Nat[i].Estates > gW.Nat[i].TotalPop then
        gW.Nat[i].Estates := ClampI(gW.Nat[i].TotalPop - gW.Nat[i].Smallhold, 0, gW.Nat[i].TotalPop);
      gW.Nat[i].Slaves := ClampI(gW.Nat[i].TotalPop - gW.Nat[i].Smallhold - gW.Nat[i].Estates, 0, 400);

      { Revenue, Debasement & Expenses }
      if gW.Nat[i].TaxLv = 0 then taxM := 75
      else if gW.Nat[i].TaxLv = 1 then taxM := 100
      else if gW.Nat[i].TaxLv = 2 then taxM := 128
      else taxM := 155;
      rev := MulDiv(gr.Prod, taxM, 240);
      if gW.Nat[i].CoinPol = 1 then
      begin
        rev := MulDiv(rev, 112, 100);
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - 15, 0, 1000);
      end
      else if gW.Nat[i].CoinPol = 2 then
      begin
        rev := MulDiv(rev, 125, 100);
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - 38, 0, 1000);
        gW.Nat[i].Capital := ClampI(gW.Nat[i].Capital - 18, 50, 1400);
      end;
      exp := (gr.MMil div 2) + (PatronCost(i) div 10) + gW.Nat[i].Provinces * 12;
      if gW.Nat[i].RefTarget <> DOC_NONE then exp := exp + gW.Nat[i].RefInst;
      gW.Nat[i].Treasury := ClampI(gW.Nat[i].Treasury + rev - exp, 0, 30000);
      if gW.Nat[i].TaxLv >= 2 then
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - gW.Nat[i].TaxLv * 12, 0, 1000);

      { Tribute }
      if gW.TribOver[i] <> NAT_NONE then
      begin
        j := gW.TribOver[i];
        if not gW.Nat[j].Alive then gW.TribOver[i] := NAT_NONE
        else
        begin
          if gW.Nat[i].Treasury > gW.TribAmt[i] then pay := gW.TribAmt[i]
          else pay := gW.Nat[i].Treasury;
          gW.Nat[i].Treasury := gW.Nat[i].Treasury - pay;
          gW.Nat[j].Treasury := ClampI(gW.Nat[j].Treasury + pay, 0, 30000);
        end;
      end;

      { Civic Capital & Works Focus }
      if gr.Surplus >= 0 then
      begin
        if gW.Nat[i].CapStance = 0 then dcap := 45
        else if gW.Nat[i].CapStance = 1 then dcap := 25
        else dcap := 10;
        gW.Nat[i].Capital := ClampI(gW.Nat[i].Capital + dcap, 0, 1400);
        if (gW.Nat[i].WorksFoc >= 1) and (gW.Nat[i].WorksFoc <= 4) then
          gW.Nat[i].Works[gW.Nat[i].WorksFoc - 1] :=
            ClampI(gW.Nat[i].Works[gW.Nat[i].WorksFoc - 1] + 22, 0, 1000);
        if (gW.Nat[i].CollStage > 0) and (gr.Surplus > 80) then
          gW.Nat[i].CollStage := gW.Nat[i].CollStage - 1;
      end
      else
      begin
        gW.Nat[i].Capital := ClampI(gW.Nat[i].Capital - 40, 50, 1400);
        gW.Nat[i].MaintDebt := ClampI(gW.Nat[i].MaintDebt + 40, 0, 2000);
        for j := 0 to 3 do
          gW.Nat[i].Works[j] := ClampI(gW.Nat[i].Works[j] - 15, 100, 1000);
        if (gW.Nat[i].MaintDebt > 120) and (gW.Nat[i].CollStage < 4) then
        begin
          gW.Nat[i].CollStage := gW.Nat[i].CollStage + 1;
          if i = pid then
          begin
            AddNote('Civic maintenance deficit deepened structural decline!');
            AddChron('Structural decline deepened in ' + NatShort[pid] + '.');
          end;
        end;
      end;

      { Ecology Wear }
      if gW.Nat[i].CapStance = 0 then
      begin
        gW.Nat[i].Soil := ClampI(gW.Nat[i].Soil - 6, 150, 1000);
        gW.Nat[i].Forests := ClampI(gW.Nat[i].Forests - 8, 100, 1000);
        gW.Nat[i].Mines := ClampI(gW.Nat[i].Mines - 5, 100, 1000);
      end
      else if gW.Nat[i].CapStance = 2 then
      begin
        gW.Nat[i].Soil := ClampI(gW.Nat[i].Soil + 5, 150, 1000);
        gW.Nat[i].Forests := ClampI(gW.Nat[i].Forests + 5, 100, 1000);
      end;

      { War exhaustion recovery & 4-yr service term }
      if not AnyWar(i) then
      begin
        gW.Nat[i].WarExh := ClampI(gW.Nat[i].WarExh - 65, 0, 1000);
        if (gW.Nat[i].ServTerm = 0) and (HomeTroops(i) > 2000) then
        begin
          outM := HomeTroops(i) div 4;
          gW.Nat[i].Troops := gW.Nat[i].Troops - outM;
          if gW.Nat[i].FastCav > gW.Nat[i].Troops then
            gW.Nat[i].FastCav := gW.Nat[i].Troops;
          if i = pid then AddNote('MUSTERED OUT: ' + FmtComma(outM) + ' finished 4-yr service.');
        end;
      end;

      { Tech with Religious Modifier }
      if (gW.Nat[i].TechFoc >= 1) and (gW.Nat[i].TechFoc <= 4) then
      begin
        tf := gW.Nat[i].TechFoc - 1;
        if gW.Nat[i].TechPat = 0 then gain := 90
        else if gW.Nat[i].TechPat = 1 then gain := 180
        else gain := 300;
        tmod := 100;
        if (gW.Nat[i].RelPol = 2) and (gW.Nat[i].TechFoc = 4) then tmod := 75
        else if gW.Nat[i].RelSat >= 700 then tmod := 115;
        gain := MulDiv(gain, tmod, 100);
        gW.Nat[i].TechProg[tf] := gW.Nat[i].TechProg[tf] + gain;
        if gW.Nat[i].TechProg[tf] >= 1000 then
        begin
          gW.Nat[i].TechProg[tf] := gW.Nat[i].TechProg[tf] - 1000;
          gW.Nat[i].TechLv[tf] := gW.Nat[i].TechLv[tf] + 1;
          if i = pid then
          begin
            AddNote('BREAKTHROUGH! Scholars advanced ' + TechName[gW.Nat[i].TechFoc] + '!');
            AddChron('Scholars advanced ' + TechName[gW.Nat[i].TechFoc] + '.');
          end;
        end;
      end;

      { Military Reform countdown }
      if gW.Nat[i].RefTarget <> DOC_NONE then
      begin
        if gW.Nat[i].RefYears > 1 then gW.Nat[i].RefYears := gW.Nat[i].RefYears - 1
        else
        begin
          gW.Nat[i].Doctrine := gW.Nat[i].RefTarget;
          gW.Nat[i].RefTarget := DOC_NONE;
          gW.Nat[i].RefYears := 0;
          gW.Nat[i].RefInst := 0;
          if i = pid then
          begin
            AddNote('Military doctrine reform completed!');
            AddChron('Reformed army to ' + DocName[gW.Nat[i].Doctrine] + ' doctrine.');
          end;
        end;
      end;

      { Religion: Faith spread, Religious Strife & Petitions }
      strife := 0;
      for f := 0 to REL_COUNT - 1 do
        if (f <> gW.Nat[i].StateRel) and (gW.Nat[i].FaithSh[f] >= 18) then
          strife := strife + gW.Nat[i].FaithSh[f];
      if (strife >= 25) and (gW.Nat[i].RelPol = 2) then
      begin
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - 35, 0, 1000);
        if i = pid then AddNote('Religious strife flared under enforced orthodoxy (-3.5 stab).');
      end;
      if gW.Nat[i].HasPet and gW.Nat[i].PetAcc then
      begin
        if gW.Nat[i].PetYears > 1 then gW.Nat[i].PetYears := gW.Nat[i].PetYears - 1
        else
        begin
          gW.Nat[i].HasPet := False;
          gW.Nat[i].PetAcc := False;
          gW.Nat[i].RelSat := ClampI(gW.Nat[i].RelSat - 160, 0, 1000);
          if i = pid then AddNote('Unfulfilled sacred vow angered the High Priesthood (-16 sat).');
        end;
      end;
      if gW.Nat[i].RelSat >= 600 then
      begin
        gW.Nat[i].RelNet := ClampI(gW.Nat[i].RelNet + 15, 0, 1000);
        if (i = pid) and ((gW.Year mod 2) = 1) then
          AddNote('Temple works: priesthood enlarged local sanctuaries.');
      end;
      if (i = pid) and (not gW.Nat[i].HasPet) and ((gW.Year mod 4) = 2) then
      begin
        f := NAT_NONE;
        for j := 1 to NAT_COUNT - 1 do
          if (f = NAT_NONE) and gW.Nat[(pid + j + 1) mod NAT_COUNT].Alive and
             (((pid + j + 1) mod NAT_COUNT) <> pid) and
             (gW.TribOver[(pid + j + 1) mod NAT_COUNT] <> pid) then
            f := (pid + j + 1) mod NAT_COUNT;
        if f <> NAT_NONE then
        begin
          gW.Nat[i].HasPet := True;
          gW.Nat[i].PetAcc := False;
          gW.Nat[i].PetTarget := f;
          gW.Nat[i].PetYears := 5;
          AddNote('The High Priesthood submitted a petition in the Temple.');
        end;
      end;

      { Annual Officer Aging, Natural Succession & Disloyalty }
      gW.Nat[i].GenYrs := gW.Nat[i].GenYrs + 1;
      gW.Nat[i].DepYrs := gW.Nat[i].DepYrs + 1;
      if gW.Nat[i].GenYrs >= 16 then
      begin
        gW.Nat[i].GenIdx := (gW.Nat[i].GenIdx + 1) mod 5;
        gW.Nat[i].GenSkill := RngRange(5, 9);
        gW.Nat[i].GenTrait := RngNext mod 5;
        gW.Nat[i].GenLoy := 760;
        gW.Nat[i].GenYrs := 0;
        if i = pid then AddNote('Veteran General retired; ' + GenNames[gW.Nat[i].GenIdx] + ' appointed.');
      end;
      if gW.Nat[i].DepYrs >= 18 then
      begin
        gW.Nat[i].DepIdx := (gW.Nat[i].DepIdx + 1) mod 5;
        gW.Nat[i].DepSkill := RngRange(5, 9);
        gW.Nat[i].DepTrait := RngNext mod 5;
        gW.Nat[i].DepLoy := 780;
        gW.Nat[i].DepYrs := 0;
        if i = pid then AddNote('Veteran Deputy retired; ' + DepNames[gW.Nat[i].DepIdx] + ' appointed.');
      end;
      if (gW.Nat[i].GenLoy < 320) and (RngRange(0, 99) < 30) then
      begin
        gW.Nat[i].Stability := ClampI(gW.Nat[i].Stability - 85, 0, 1000);
        gW.Nat[i].GenLoy := 650;
        if i = pid then AddNote('MUTINY! Disloyal general forced concessions (-8.5 stab)!');
      end;
      if (gW.Nat[i].DepLoy < 320) and (RngRange(0, 99) < 25) then
      begin
        gW.Nat[i].Treasury := ClampI(gW.Nat[i].Treasury - 250, 0, 30000);
        gW.Nat[i].DepLoy := 660;
        if i = pid then AddNote('SCANDAL! Disloyal deputy embezzled 25c before replacement.');
      end;
    end;
end;

overlay procedure OvEventsEnd;
var
  pid, i, j, ev: Byte;
  p1, p2: Str76;
begin
  pid := gW.PlayerId;
  WriteLn('  [Winter] Historical events, truces & year-end reckoning...');

  { Roll Historical Random Event for Player (45% chance per year) }
  if RngRange(0, 99) < 45 then
  begin
    ev := RngNext mod 8;
    p1 := LoadProse(STR_EVT_BASE + ev * 2);
    p2 := LoadProse(STR_EVT_BASE + ev * 2 + 1);
    case ev of
      0: gW.Nat[pid].Treasury := ClampI(gW.Nat[pid].Treasury + 450, 0, 30000);
      1: gW.Nat[pid].Treasury := ClampI(gW.Nat[pid].Treasury + 350, 0, 30000);
      2: begin
           gW.Nat[pid].TotalPop := ClampI(gW.Nat[pid].TotalPop - 3, 20, 900);
           gW.Nat[pid].Stability := ClampI(gW.Nat[pid].Stability - 45, 0, 1000);
         end;
      3: gW.Nat[pid].Works[2] := ClampI(gW.Nat[pid].Works[2] - 60, 100, 1000);
      4: if gW.Nat[pid].TechFoc >= 1 then
         begin
           j := gW.Nat[pid].TechFoc - 1;
           gW.Nat[pid].TechProg[j] := gW.Nat[pid].TechProg[j] + 250;
           if gW.Nat[pid].TechProg[j] >= 1000 then
           begin
             gW.Nat[pid].TechProg[j] := gW.Nat[pid].TechProg[j] - 1000;
             gW.Nat[pid].TechLv[j] := gW.Nat[pid].TechLv[j] + 1;
           end;
         end;
      5: gW.Nat[pid].Grain := ClampI(gW.Nat[pid].Grain + 260, 0, gW.Nat[pid].GrainCap);
      6: gW.Nat[pid].Treasury := ClampI(gW.Nat[pid].Treasury - 220, 0, 30000);
      7: gW.Nat[pid].SlaveUnr := ClampI(gW.Nat[pid].SlaveUnr + 80, 0, 1000);
    end;
    if Length(p1) > 0 then AddNote('EVENT: ' + Copy(p1, 1, 55));
    if Length(p2) > 0 then AddChron(Copy(p2, 1, 56));
  end;

  for i := 0 to NAT_COUNT - 1 do
    for j := 0 to NAT_COUNT - 1 do
      if gW.Truce[i, j] > 0 then gW.Truce[i, j] := gW.Truce[i, j] - 1;

  gW.TurnActs := 0;
  gW.GiftsSent := 0;
  gW.Year := gW.Year + 1;
  if (not gW.Endless) and (gW.Year > gW.MaxYears) then gW.GameOver := True;

  { Display Year-End Chronicle Report }
  TermClear;
  ShowTopBar(True);
  PagerReset;
  PagerLn('  YEAR ' + FmtInt(gYSum.Year) + ' CHRONICLE -- ' + UpperStr(NatName[pid]));
  PagerLn('  ' + gYSum.ClimMsg + '  (Local: ' + WeaName[gW.Nat[pid].LastWea] + ')');
  PagerLn('  --------------------------------------------------------------------------');
  PagerLn('  Treasury  : ' + FmtFx0(gYSum.OldTreas) + ' -> ' + FmtFx0(gW.Nat[pid].Treasury) +
          ' (' + FmtSFx1(gW.Nat[pid].Treasury - gYSum.OldTreas) + ')   Grain: ' +
          FmtFx0(gW.Nat[pid].Grain) + 'k (' + FmtSFx1(gW.Nat[pid].Grain - gYSum.OldGrain) + 'k)');
  PagerLn('  Population: ' + FmtPop(gW.Nat[pid].TotalPop) + '   Civic Cap: ' +
          FmtFx1(gW.Nat[pid].Capital) + ' (' + FmtSFx1(gW.Nat[pid].Capital - gYSum.OldCap) + ')');
  PagerLn('  Stability : ' + FmtFx0(gW.Nat[pid].Stability) + ' (' +
          FmtSFx1(gW.Nat[pid].Stability - gYSum.OldStab) + ')   Army: ' +
          FmtComma(gW.Nat[pid].Troops));
  if gYSum.DepCnt > 0 then
  begin
    PagerLn('  DEPUTY REGENCY:');
    for i := 0 to gYSum.DepCnt - 1 do PagerLn('    - ' + gYSum.DepNotes[i]);
  end;
  if gYSum.NoteCnt > 0 then
  begin
    PagerLn('  REALM EVENTS:');
    for i := 0 to gYSum.NoteCnt - 1 do PagerLn('    - ' + gYSum.Notes[i]);
  end;
  if gYSum.NewsCnt > 0 then
  begin
    PagerLn('  WORLD NEWS:');
    for i := 0 to gYSum.NewsCnt - 1 do PagerLn('    * ' + gYSum.News[i]);
  end;
  Hr('-', 78);
  PressEnter('[Enter] Enter Spring of Year ' + FmtInt(gW.Year));
end;

overlay function OvEndgame: Boolean;
var
  pid, i, tier, tribs: Byte;
  p1, p2: Str76;
  tot, k, idx, prevIdx, showN: Integer;
  ln: Str64;
begin
  pid := gW.PlayerId;
  tribs := 0;
  for i := 0 to NAT_COUNT - 1 do
    if gW.TribOver[i] = pid then tribs := tribs + 1;

  if not gW.Nat[pid].Alive then tier := 4
  else if (gW.Nat[pid].Provinces >= 10) or (tribs >= 2) then tier := 0
  else if (gW.Nat[pid].CollStage = 0) and (gW.Nat[pid].Stability >= 600) then tier := 1
  else if gW.Nat[pid].CollStage <= 2 then tier := 2
  else tier := 3;

  TermClear;
  ShowTopBar(True);
  WriteLn('  THE CHRONICLE CONCLUDES -- YEAR ', gW.Year);
  Hr('=', 78);
  p1 := LoadProse(STR_EPI_BASE + tier * 2);
  p2 := LoadProse(STR_EPI_BASE + tier * 2 + 1);
  if Length(p1) > 0 then WriteLn('  ', p1);
  if Length(p2) > 0 then WriteLn('  ', p2);
  WriteLn('  Provinces: ', gW.Nat[pid].Provinces, '  |  Tributaries: ', tribs,
          '  |  Pop: ', FmtPop(gW.Nat[pid].TotalPop),
          '  |  Prestige: ', FmtFx0(gW.Nat[pid].Prestige));
  tot := ChronLogCount;
  if tot = 0 then tot := gW.ChronCnt;
  if tot > 0 then
  begin
    WriteLn;
    WriteLn('  WHAT THE CHRONICLE REMEMBERS:');
    if tot <= 5 then showN := tot else showN := 5;
    prevIdx := -1;
    for k := 0 to showN - 1 do
    begin
      if showN = 1 then idx := tot - 1
      else idx := (k * (tot - 1)) div (showN - 1);
      if idx > prevIdx then
      begin
        prevIdx := idx;
        if ChronLogCount > 0 then ln := ChronLogRead(idx)
        else ln := gW.Chron[(gW.ChronHead + idx) mod MAX_CHRON];
        if Length(ln) > 0 then WriteLn('    * ', ln);
      end;
    end;
  end;
  WriteLn;
  WriteLn('  FINAL WORLD STANDINGS:');
  for i := 0 to NAT_COUNT - 1 do
    if gW.Nat[i].Alive then
      WriteLn('    ', PadR(NatShort[i], 14), ' Prv:', PadL(FmtInt(gW.Nat[i].Provinces), 2),
              '  Pop:', PadL(FmtPop(gW.Nat[i].TotalPop), 6),
              '  Cap:', PadL(FmtFx0(gW.Nat[i].Capital), 4),
              '  Prestige:', PadL(FmtFx0(gW.Nat[i].Prestige), 4))
    else
      WriteLn('    ', PadR(NatShort[i], 14), ' [FALLEN]');
  Hr('=', 78);
  if gW.Nat[pid].Alive then
    OvEndgame := AskYesNo('Continue ruling in Endless Mode? (Y/N): ', False)
  else
  begin
    PressEnter('[Enter] Return to Title');
    OvEndgame := False;
  end;
end;
