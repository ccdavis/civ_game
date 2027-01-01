{ K6OV4.INC -- Overlays 12-15: Deputy Regency, Weather, Bilateral Trade, Full AI & Marches }

overlay procedure OvDeputy;
var
  pid, i, j, w: Byte;
  r, fl, grn, cost: Integer;
  gr: TGreerRep;
  gb: TGrainRep;
begin
  pid := gW.PlayerId;
  gYSum.Year := gW.Year;
  gYSum.OldTreas := gW.Nat[pid].Treasury;
  gYSum.OldGrain := gW.Nat[pid].Grain;
  gYSum.OldPop := gW.Nat[pid].TotalPop;
  gYSum.OldCap := gW.Nat[pid].Capital;
  gYSum.OldStab := gW.Nat[pid].Stability;
  gYSum.OldTroops := gW.Nat[pid].Troops;
  gYSum.OldColl := gW.Nat[pid].CollStage;
  gYSum.NoteCnt := 0;
  gYSum.NewsCnt := 0;
  gYSum.DepCnt := 0;
  gW.DepLetCnt := 0;

  TermClear;
  WriteLn;
  WriteLn('  THE WHEEL OF YEAR ', gW.Year, ' TURNS...');
  WriteLn('  [Spring] Deputy regency, regional weather & world trade flows...');

  { 1. Deputy Spring Regency when Ruler leads armies abroad }
  if not gW.Nat[pid].RulerInCap then
  begin
    CalcGreer(pid, gr);
    CalcGrain(pid, gb);
    if gW.Nat[pid].DepLoy < 420 then
    begin
      cost := ClampI(gW.Nat[pid].Treasury div 8, 80, 400);
      gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - cost;
      AddDepNote('Deputy ' + DepNames[gW.Nat[pid].DepIdx] +
                 ' skimmed ' + FmtFx0(cost) + 'c during your absence!');
    end
    else
    begin
      if (gr.Surplus < 0) and (gW.Nat[pid].Treasury > RepairsCost(pid)) then
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - RepairsCost(pid);
        gW.Nat[pid].MaintDebt := 0;
        AddDepNote('Deputy funded emergency civic repairs while you marched.');
      end
      else if (gW.Nat[pid].Grain < 450) and (gW.Nat[pid].Treasury > 450) then
      begin
        gW.Nat[pid].Treasury := gW.Nat[pid].Treasury - 360;
        gW.Nat[pid].Grain := ClampI(gW.Nat[pid].Grain + 200, 0, gW.Nat[pid].GrainCap);
        AddDepNote('Deputy bought 20k emergency grain for the granaries.');
      end
      else
        AddDepNote('Deputy ' + DepNames[gW.Nat[pid].DepIdx] +
                   ' kept courts & granaries in fair order.');
      if gW.Nat[pid].DepSkill >= 7 then
        gW.Nat[pid].Stability := ClampI(gW.Nat[pid].Stability + 15, 0, 1000);
    end;
    for i := 0 to gW.DepLetCnt - 1 do
    begin
      gYSum.DepNotes[i] := gW.DepLet[i];
      gYSum.DepCnt := gYSum.DepCnt + 1;
    end;
  end;

  { 2. Global climate + per-realm regional weather }
  r := RngRange(0, 99);
  if r < 18 then
  begin gW.Climate := 0; gYSum.ClimMsg := 'Abundant spring rains bless Kalyria.'; end
  else if r < 70 then
  begin gW.Climate := 1; gYSum.ClimMsg := 'Seasonal Mediterranean skies hold steady.'; end
  else if r < 89 then
  begin gW.Climate := 2; gYSum.ClimMsg := 'Dry winds parch the upland terraces.'; end
  else
  begin gW.Climate := 3; gYSum.ClimMsg := 'Severe drought grips the continent!'; end;

  for i := 0 to NAT_COUNT - 1 do
    if gW.Nat[i].Alive then
    begin
      r := RngRange(0, 99);
      if gW.Climate = 0 then
      begin
        if r < 45 then w := WEA_BOUNTIFUL
        else if r < 88 then w := WEA_NORMAL
        else w := WEA_FLOODS;
      end
      else if gW.Climate = 3 then
      begin
        if r < 55 then w := WEA_DROUGHT
        else if r < 85 then w := WEA_DRY
        else w := WEA_NORMAL;
      end
      else if gW.Climate = 2 then
      begin
        if r < 45 then w := WEA_DRY
        else if r < 80 then w := WEA_NORMAL
        else if r < 92 then w := WEA_DROUGHT
        else w := WEA_STORMY;
      end
      else
      begin
        if r < 14 then w := WEA_BOUNTIFUL
        else if r < 74 then w := WEA_NORMAL
        else if r < 84 then w := WEA_DRY
        else if r < 93 then w := WEA_STORMY
        else w := WEA_FLOODS;
      end;
      gW.Nat[i].LastWea := w;
      if w = WEA_FLOODS then
      begin
        gW.Nat[i].Works[0] := ClampI(gW.Nat[i].Works[0] - 25, 100, 1000);
        if i = pid then AddNote('Heavy floods damaged valley roads & thinned the harvest!')
        else AddNews('Heavy floods struck ' + NatShort[i] + '.');
      end
      else if w = WEA_DROUGHT then
      begin
        if i = pid then AddNote('Scorching drought struck our fields this year!')
        else if i < 3 then AddNews('Severe drought parched ' + NatShort[i] + '.');
      end;
    end;

  { 3. Annual bilateral trade flow solver (endowments, harbors & grain surplus) }
  for i := 0 to NAT_COUNT - 1 do
  begin
    gW.TradeFlow[i] := 0;
    gW.TradeGrain[i] := 0;
    gW.TradeImp[i] := 0;
  end;
  for i := 0 to NAT_COUNT - 1 do
    if gW.Nat[i].Alive then
    begin
      gW.TradeFlow[i] := (gW.Nat[i].Works[3] div 14);
      for j := 0 to NAT_COUNT - 1 do
        if (i <> j) and gW.Nat[j].Alive and HasTrade(i, j) then
        begin
          fl := 75 + ((gW.Nat[i].Works[3] + gW.Nat[j].Works[3]) div 35);
          if ((gW.Nat[i].EndowMask xor gW.Nat[j].EndowMask) and 15) <> 0 then
            fl := fl + 30;
          gW.TradeFlow[i] := gW.TradeFlow[i] + fl;
          { Bilateral resource imports }
          if ((gW.Nat[j].EndowMask and ENDOW_TIMBER) <> 0) or (gW.Nat[j].Forests >= 620) then
            gW.TradeImp[i] := gW.TradeImp[i] or ENDOW_TIMBER;
          if ((gW.Nat[j].EndowMask and ENDOW_ORE) <> 0) or (gW.Nat[j].Mines >= 620) then
            gW.TradeImp[i] := gW.TradeImp[i] or ENDOW_ORE;
          { Bilateral grain flow from granary-rich partners }
          grn := 45;
          if (gW.Nat[j].EndowMask and ENDOW_GRAIN) <> 0 then grn := grn + 55;
          if gW.Nat[j].Grain > 1400 then grn := grn + 35;
          if gW.Nat[j].LastWea = WEA_DROUGHT then grn := grn div 2;
          gW.TradeGrain[i] := gW.TradeGrain[i] + grn;
        end;
    end;
end;

overlay procedure OvAIDom;
var
  pid, i: Byte;
  gr: TGreerRep;
  gb: TGrainRep;
  sust, addT, cost: Integer;
begin
  pid := gW.PlayerId;
  for i := 0 to NAT_COUNT - 1 do
    if (i <> pid) and gW.Nat[i].Alive then
    begin
      CalcGreer(i, gr);
      CalcGrain(i, gb);
      { Capital stance }
      if gr.Surplus < 0 then gW.Nat[i].CapStance := 2
      else if (gr.Surplus > 90) and (gW.Nat[i].Capital < 1100) then gW.Nat[i].CapStance := 0
      else gW.Nat[i].CapStance := 1;

      { Tax & land policy }
      if (gW.Nat[i].Treasury < 500) and (gW.Nat[i].Stability > 550) then
        gW.Nat[i].TaxLv := 2
      else if (gW.Nat[i].Stability < 480) and (gW.Nat[i].Treasury > 1100) then
        gW.Nat[i].TaxLv := 0
      else gW.Nat[i].TaxLv := 1;

      if gW.Nat[i].Soil < 520 then gW.Nat[i].LandPol := 0
      else if gW.Nat[i].Smallhold < MulDiv(gW.Nat[i].TotalPop, 35, 100) then
        gW.Nat[i].LandPol := 1
      else gW.Nat[i].LandPol := 2;

      { Patronage }
      if gW.Nat[i].Treasury > 2400 then gW.Nat[i].TechPat := 2
      else if gW.Nat[i].Treasury > 950 then gW.Nat[i].TechPat := 1
      else gW.Nat[i].TechPat := 0;

      { Emergency grain & granaries }
      if (gW.Nat[i].Grain < 400) and (gb.Net < 0) and (gW.Nat[i].Treasury > 750) then
      begin
        gW.Nat[i].Treasury := gW.Nat[i].Treasury - 450;
        gW.Nat[i].Grain := ClampI(gW.Nat[i].Grain + 240, 0, gW.Nat[i].GrainCap);
      end
      else if (gW.Nat[i].Grain > MulDiv(gW.Nat[i].GrainCap, 85, 100)) and
              (gW.Nat[i].Granaries < 10) and (gW.Nat[i].Treasury > 1200) then
      begin
        gW.Nat[i].Treasury := gW.Nat[i].Treasury - GranaryCost(i);
        gW.Nat[i].Granaries := gW.Nat[i].Granaries + 1;
        gW.Nat[i].GrainCap := gW.Nat[i].Granaries * 350;
      end;

      { Military recruitment & ships }
      sust := ClampI(MulDiv(MaxLevy(i), 52, 100), 3000, 14000);
      if AnyWar(i) then sust := MulDiv(sust, 125, 100);
      if (gW.Nat[i].Troops < sust) and (gW.Nat[i].Treasury > 650) then
      begin
        addT := ClampI((sust - gW.Nat[i].Troops) div 2, 400, 1800);
        cost := MulDiv(addT, 18, 100);
        if gW.Nat[i].Treasury > cost + 200 then
        begin
          gW.Nat[i].Treasury := gW.Nat[i].Treasury - cost;
          gW.Nat[i].Troops := ClampI(gW.Nat[i].Troops + addT, 0, MaxLevy(i));
        end;
      end;
      if (gW.Nat[i].Fleet < 24) and (gW.Nat[i].Treasury > 1600) then
      begin
        gW.Nat[i].Treasury := gW.Nat[i].Treasury - 560;
        gW.Nat[i].Fleet := gW.Nat[i].Fleet + 4;
      end;
      if (gW.Nat[i].Treasury > 1800) and (gW.Nat[i].Works[0] < 780) then
      begin
        gW.Nat[i].Treasury := gW.Nat[i].Treasury - 500;
        gW.Nat[i].Works[0] := gW.Nat[i].Works[0] + 65;
      end;
      if (gW.Nat[i].RelSat < 520) and (gW.Nat[i].Treasury > 800) then
      begin
        gW.Nat[i].Treasury := gW.Nat[i].Treasury - 400;
        gW.Nat[i].RelSat := ClampI(gW.Nat[i].RelSat + 110, 0, 1000);
      end;
    end;
end;

overlay procedure OvAIDiplo;
var
  pid, i, j, tgt, slot, tr, dist, obj: Byte;
  sendT: Integer;
  hasC, okTr: Boolean;
begin
  pid := gW.PlayerId;
  for i := 0 to NAT_COUNT - 1 do
    if (i <> pid) and gW.Nat[i].Alive then
    begin
      { 1. Foreign Envoy overtures to Player (Trade / Alliance / Peace) }
      if (i = ((gW.Year + 3) mod NAT_COUNT)) then
      begin
        if (not AtWar(pid, i)) and (not HasTrade(pid, i)) and (gW.Rel[pid, i] >= -15) then
        begin
          WriteLn;
          Hr('-', 78);
          WriteLn('  FOREIGN ENVOY: ', NatName[i], ' proposes a Trade Pact.');
          if AskYesNo('Accept this Trade Pact? (Y/N): ', True) then
          begin
            gW.TradeM[pid] := gW.TradeM[pid] or BitMask(i);
            gW.TradeM[i] := gW.TradeM[i] or BitMask(pid);
            AddNote('Signed a Trade Pact with envoys of ' + NatShort[i] + '.');
            AddChron('Trade Pact signed with ' + NatShort[i] + '.');
          end;
        end
        else if AtWar(pid, i) and (gW.Nat[i].WarExh >= 240) then
        begin
          WriteLn;
          Hr('-', 78);
          WriteLn('  PEACE ENVOY: ', NatName[i], ' sues for White Peace (6-yr truce).');
          if AskYesNo('Accept peace with ' + NatShort[i] + '? (Y/N): ', False) then
          begin
            gW.AtWarM[pid] := gW.AtWarM[pid] and (not BitMask(i));
            gW.AtWarM[i] := gW.AtWarM[i] and (not BitMask(pid));
            gW.Truce[pid, i] := 6;
            gW.Truce[i, pid] := 6;
            CancelCampsBetween(pid, i);
            AddNote('Accepted White Peace with ' + NatShort[i] + '.');
            AddChron('Concluded peace with ' + NatShort[i] + '.');
          end;
        end;
      end;

      { 2. AI-vs-AI peace when exhausted }
      for j := i + 1 to NAT_COUNT - 1 do
        if (j <> pid) and gW.Nat[j].Alive and AtWar(i, j) then
        begin
          if ((gW.Nat[i].WarExh + gW.Nat[j].WarExh) > 650) and (RngRange(0, 99) < 35) then
          begin
            gW.AtWarM[i] := gW.AtWarM[i] and (not BitMask(j));
            gW.AtWarM[j] := gW.AtWarM[j] and (not BitMask(i));
            gW.Truce[i, j] := 5;
            gW.Truce[j, i] := 5;
            CancelCampsBetween(i, j);
            AddNews(NatShort[i] + ' & ' + NatShort[j] + ' signed peace.');
          end;
        end;

      { 3. AI-vs-AI Trade & Alliances }
      j := (i + gW.Year) mod NAT_COUNT;
      if (j <> i) and (j <> pid) and gW.Nat[j].Alive and (not AtWar(i, j)) then
      begin
        if (not HasTrade(i, j)) and (gW.Rel[i, j] >= 0) and (RngRange(0, 99) < 25) then
        begin
          gW.TradeM[i] := gW.TradeM[i] or BitMask(j);
          gW.TradeM[j] := gW.TradeM[j] or BitMask(i);
        end
        else if (not IsAllied(i, j)) and (gW.Rel[i, j] >= 22) and (RngRange(0, 99) < 18) then
        begin
          gW.AlliedM[i] := gW.AlliedM[i] or BitMask(j);
          gW.AlliedM[j] := gW.AlliedM[j] or BitMask(i);
          AddNews(NatShort[i] + ' & ' + NatShort[j] + ' sealed an alliance.');
        end;
      end;

      { 4. AI Campaign Launch (if at war or aggressive against rival) }
      hasC := False;
      for slot := 0 to MAX_CAMPS - 1 do
        if gW.Camps[slot].Active and (gW.Camps[slot].Attacker = i) then hasC := True;

      if (not hasC) and (HomeTroops(i) >= 3600) and (gW.Nat[i].WarExh < 500) then
      begin
        tgt := NAT_NONE;
        for j := 0 to NAT_COUNT - 1 do
          if (j <> i) and gW.Nat[j].Alive and AtWar(i, j) then tgt := j;
        { Opportunistic war declaration }
        if (tgt = NAT_NONE) and (gW.Year >= 3) and (RngRange(0, 99) < 14) then
        begin
          j := (i + 2 + gW.Year) mod NAT_COUNT;
          if (j <> i) and gW.Nat[j].Alive and (gW.Truce[i, j] = 0) and
             (not IsAllied(i, j)) and (gW.Rel[i, j] <= -12) and
             (gW.Nat[i].Troops > MulDiv(gW.Nat[j].Troops, 9, 10)) then
          begin
            tgt := j;
            gW.AtWarM[i] := gW.AtWarM[i] or BitMask(tgt);
            gW.AtWarM[tgt] := gW.AtWarM[tgt] or BitMask(i);
            gW.TradeM[i] := gW.TradeM[i] and (not BitMask(tgt));
            gW.TradeM[tgt] := gW.TradeM[tgt] and (not BitMask(i));
            gW.Rel[i, tgt] := ClampI(gW.Rel[i, tgt] - 45, -100, 100);
            gW.Rel[tgt, i] := gW.Rel[i, tgt];
            if tgt = pid then
              AddNote('WAR! ' + NatShort[i] + ' declared war against us!')
            else
              AddNews(NatShort[i] + ' declared war on ' + NatShort[tgt] + '!');
            AddChron(NatShort[i] + ' declared war on ' + NatShort[tgt] + '.');
            CallDefAllies(i, tgt);
          end;
        end;

        if tgt <> NAT_NONE then
        begin
          if (gW.Nat[i].Fleet >= 16) and (RngRange(0, 99) < 28) then obj := OBJ_NAVAL_RAID
          else if gW.Nat[i].Troops > MulDiv(gW.Nat[tgt].Troops, 115, 100) then obj := OBJ_CONQUER
          else obj := OBJ_RAID;
          PickTransit(i, tgt, obj, tr, dist);
          okTr := True;
          { Ask Player for Military Transit if AI crosses player territory }
          if (tr = pid) and (not AtWar(i, pid)) then
          begin
            WriteLn;
            Hr('-', 78);
            WriteLn('  TRANSIT REQUEST: ', NatShort[i], ' asks passage across our roads vs ',
                    NatShort[tgt], '.');
            if AskYesNo('Grant military transit (+10 rel with ' + NatShort[i] + ')? (Y/N): ', False) then
            begin
              gW.Rel[pid, i] := ClampI(gW.Rel[pid, i] + 10, -100, 100);
              gW.Rel[i, pid] := gW.Rel[pid, i];
            end
            else
            begin
              gW.Rel[pid, i] := ClampI(gW.Rel[pid, i] - 12, -100, 100);
              gW.Rel[i, pid] := gW.Rel[pid, i];
              okTr := False;
            end;
          end;

          if okTr then
          begin
            slot := 255;
            for j := 0 to MAX_CAMPS - 1 do
              if (slot = 255) and (not gW.Camps[j].Active) then slot := j;
            if slot <> 255 then
            begin
              sendT := ClampI(MulDiv(HomeTroops(i), 55, 100), 1200, 12000);
              gW.Camps[slot].Active := True;
              gW.Camps[slot].Attacker := i;
              gW.Camps[slot].Defender := tgt;
              gW.Camps[slot].Objective := obj;
              gW.Camps[slot].SupMode := SUP_FULL;
              gW.Camps[slot].RulerLeads := False;
              gW.Camps[slot].DistYrs := dist;
              gW.Camps[slot].TurnsLeft := dist;
              gW.Camps[slot].Transit := tr;
              gW.Camps[slot].CounterIdx := 255;
              gW.Camps[slot].SickPct := 0;
              gW.Camps[slot].Troops := sendT;
              if obj = OBJ_NAVAL_RAID then gW.Camps[slot].Fleet := 12
              else gW.Camps[slot].Fleet := 0;
              gW.Camps[slot].Supply := 1000;
              if tgt = pid then
                AddNote('WARNING: ' + NatShort[i] + ' marches ' + FmtComma(sendT) +
                        ' troops on us (ETA ' + FmtInt(dist) + 'y)!')
              else
                AddNews(NatShort[i] + ' launched ' + ObjName[obj] + ' vs ' + NatShort[tgt] + '.');
            end;
          end;
        end;
      end;
    end;
end;

overlay procedure OvMarch;
var
  pid, i, j, atk, dfn: Byte;
  loss, sick, fNeed: Integer;
begin
  pid := gW.PlayerId;
  WriteLn('  [Summer] Armies march, supply trains roll & fleets sail...');

  { 1. Advance marches, supplies & camp sickness }
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active then
    begin
      gW.Camps[i].CounterIdx := 255;
      atk := gW.Camps[i].Attacker;
      dfn := gW.Camps[i].Defender;
      if (not gW.Nat[atk].Alive) or (not gW.Nat[dfn].Alive) then
      begin
        gW.Camps[i].Active := False;
        if gW.Camps[i].RulerLeads then
        begin
          gW.Nat[atk].RulerInCap := True;
          gW.Nat[atk].RulerCamp := 255;
        end;
      end
      else
      begin
        if gW.Camps[i].TurnsLeft > 0 then
          gW.Camps[i].TurnsLeft := gW.Camps[i].TurnsLeft - 1;

        { Supply & forage attrition }
        fNeed := (gW.Camps[i].Troops div 45);
        if gW.Camps[i].SupMode = SUP_FORAGE then
        begin
          gW.Camps[i].Supply := ClampI(gW.Camps[i].Supply - 140, 200, 1000);
          gW.Rel[atk, dfn] := ClampI(gW.Rel[atk, dfn] - 8, -100, 100);
        end
        else if gW.Camps[i].SupMode = SUP_TIGHT then
          gW.Camps[i].Supply := ClampI(gW.Camps[i].Supply - 90, 250, 1000)
        else if gW.Nat[atk].Grain < fNeed then
          gW.Camps[i].Supply := ClampI(gW.Camps[i].Supply - 280, 150, 1000);

        { Camp sickness on long marches or low supply }
        sick := 2;
        if gW.Camps[i].DistYrs >= 2 then sick := sick + 4;
        if gW.Camps[i].Supply < 700 then sick := sick + 7;
        if gW.Nat[atk].LastWea = WEA_FLOODS then sick := sick + 4;
        gW.Camps[i].SickPct := sick;
        loss := MulDiv(gW.Camps[i].Troops, sick, 100);
        if loss > 0 then
        begin
          gW.Camps[i].Troops := ClampI(gW.Camps[i].Troops - loss, 0, 30000);
          gW.Nat[atk].Troops := ClampI(gW.Nat[atk].Troops - loss, 0, 30000);
          if gW.Nat[atk].FastCav > gW.Nat[atk].Troops then
            gW.Nat[atk].FastCav := gW.Nat[atk].Troops;
          if (atk = pid) and (loss >= 120) then
            AddNote('Camp fever & march attrition claimed ' + FmtComma(loss) +
                    ' troops vs ' + NatShort[dfn] + '.');
        end;

        if gW.Camps[i].Troops < 100 then
        begin
          gW.Camps[i].Active := False;
          if gW.Camps[i].RulerLeads then
          begin
            gW.Nat[atk].RulerInCap := True;
            gW.Nat[atk].RulerCamp := 255;
          end;
          if atk = pid then
            AddNote('Campaign vs ' + NatShort[dfn] + ' collapsed from hunger & fever!');
        end
        else if (atk = pid) and (gW.Camps[i].TurnsLeft > 0) then
          AddNote('Host vs ' + NatShort[dfn] + ' camps en route (arrives next summer).');
      end;
    end;

  { 2. Detect Meeting Engagements (land hosts crossing on the same front) }
  for i := 0 to MAX_CAMPS - 1 do
    if gW.Camps[i].Active and (gW.Camps[i].TurnsLeft = 0) and
       (gW.Camps[i].CounterIdx = 255) and
       (gW.Camps[i].Objective <> OBJ_NAVAL_RAID) then
    begin
      for j := i + 1 to MAX_CAMPS - 1 do
        if gW.Camps[j].Active and (gW.Camps[j].TurnsLeft = 0) and
           (gW.Camps[j].CounterIdx = 255) and
           (gW.Camps[j].Objective <> OBJ_NAVAL_RAID) and
           (gW.Camps[i].Attacker = gW.Camps[j].Defender) and
           (gW.Camps[i].Defender = gW.Camps[j].Attacker) then
        begin
          gW.Camps[i].CounterIdx := j;
          gW.Camps[j].CounterIdx := i;
        end;
    end;
end;
