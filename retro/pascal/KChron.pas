{$I KDefs.inc}
unit KChron;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KModels, KRelig, KEcon, KWorks, KMil1, KSound;

type
  TYearStart = record
    Treasury: TFixed;
    Grain: TFixed;
    Pop: TFixed;
    Capital: TFixed;
    Stability: TFixed;
    Troops: TTroops;
    Provinces: Byte;
    Prestige: TFixed;
    CollapseStage: TCollapseStage;
    TechSum: Word;
  end;

procedure CaptureYearStart(p: PNation; var snap: TYearStart);
procedure PrintBriefing(w: PWorld; p: PNation);
procedure PrintYearSummary(w: PWorld; p: PNation; const before: TYearStart; const sum: TYearSummary);
procedure CollectEndgameMoments(w: PWorld; maxShow: Integer; var outList: TNoteList);
procedure PrintEndgameChronicle(w: PWorld);

implementation

procedure CaptureYearStart(p: PNation; var snap: TYearStart);
begin
  snap.Treasury := p^.Treasury;
  snap.Grain := p^.GrainStores;
  snap.Pop := p^.TotalPop;
  snap.Capital := p^.Greer.Capital;
  snap.Stability := p^.Stability;
  snap.Troops := p^.StandingTroops;
  snap.Provinces := p^.Provinces;
  snap.Prestige := p^.Prestige;
  snap.CollapseStage := p^.Greer.CollapseStage;
  snap.TechSum := p^.Tech.Agronomy + p^.Tech.Mechanics + p^.Tech.Civic + p^.Tech.Philosophy;
end;

function StageLabel(st: TCollapseStage): string;
begin
  case st of
    0: StageLabel := 'Prosperous / Stable';
    1: StageLabel := 'Overextended';
    2: StageLabel := 'Maintenance Crisis';
    3: StageLabel := 'Imperial Decline I';
    4: StageLabel := 'Imperial Decline II';
  else StageLabel := 'Deep Contraction';
  end;
end;

procedure PrintBriefing(w: PWorld; p: PNation);
var
  bd: TGreerBreakdown;
  gb: TGrainBalance;
  blk: TNavalBlockadeInfo;
  printed: Boolean;
begin
  WriteLn;
  WriteLn(PS('  SPRING BRIEFING FROM '), UpperStr(p^.DeputyTitled));
  printed := False;
  EstimateGreerBreakdown(p, w, FX_ONE, -FX_ONE, bd);
  EstimateGrainBalance(p, w, FX_ONE, -FX_ONE, gb);

  if p^.StandingTroops = 0 then
  begin
    WriteLn(PS('   * Urgent: We have no soldiers at all! Recruit [3] Military'));
    printed := True;
  end
  else if HomeTroops(w, p^.Id) < 1500 then
  begin
    WriteLn(PS('   * Only '), FmtComma(HomeTroops(w, p^.Id)),
            PS(' soldiers guard the homeland [3] Military'));
    printed := True;
  end;

  if bd.Surplus < 0 then
  begin
    WriteLn(PS('   * Urgent: Public works maintenance exceeds output ('), FmtFx1(bd.Production),
            ' vs ', FmtFx1(bd.Maintenance), PS(') [1] Domestic Policy'));
    if gVerbose then
      PWL('     Roads, canals, and public works are costing more than the land yields; retrench'#10 +
          '     in Public Works [1]->[3], fund extraordinary repairs, or trim military overhead.');
    printed := True;
  end
  else if bd.Surplus < FxMulFrac(bd.Maintenance, 6, 100) then
  begin
    WriteLn(PS('   * Civic margin is thin ('), FmtSignedFx1(bd.Surplus),
            PS('); consider retrenching or funding repairs [1] Domestic Policy'));
    if gVerbose then
      PWL('     A single poor harvest or long campaign could tip the realm into maintenance crisis.');
    printed := True;
  end;

  if (p^.GrainStores < FxI(30)) or (gb.Net < -FxI(8)) then
  begin
    if p^.GrainStores < FxI(30) then Write(PS('   * Urgent: Granaries are low, at '))
    else Write(PS('   * Granaries are falling, at '));
    WriteLn( FmtFx0(p^.GrainStores), 'k (net ',
            FmtSignedFx1(gb.Net), PS('/yr); import grain or sign trade pacts [1] Domestic Policy'));
    if gVerbose then
      PWL('     If stores run dry the cities will hunger; buy grain shipments, invest in farms,'#10 +
          '     open trade with breadbasket realms, or disband surplus ranks.');
    printed := True;
  end
  else if gVerbose and (p^.GrainStores >= FxMulFrac(p^.GranaryCapacity, 88, 100)) and
          (gb.Net >= FxI(15)) then
  begin
    WriteLn(PS('   * Granaries are nearly full ('), FmtFx0(p^.GrainStores), '/',
            FmtFx0(p^.GranaryCapacity), PS('k, +'), FmtFx1(gb.Net), PS('/yr); sell surplus or build granaries [1]'));
    printed := True;
  end;

  if p^.Treasury < FxI(40) then
  begin
    WriteLn(PS('   * Treasury is running low ('), FmtFx0(p^.Treasury), ' ', NationCurrency(p^.Id),
            PS(') [1] Domestic Policy'));
    if gVerbose then
      PWL('     Raise taxes, sell surplus grain, sign trade pacts, or trim standing army pay.');
    printed := True;
  end;

  if p^.Stability < FxI(48) then
  begin
    WriteLn(PS('   * Urgent: Civic stability is fragile ('), FmtFx0(p^.Stability),
            PS('/100); consider festivals or lighter taxes [1] Domestic Policy'));
    if gVerbose then
      PWL('     Low stability drags down civic output and risks officer disloyalty or coups.');
    printed := True;
  end;

  if p^.SlaveUnrest >= FxI(55) then
  begin
    WriteLn(PS('   * Servile unrest is rising ('), FmtFx0(p^.SlaveUnrest),
            PS('/100) [1] Domestic Policy'));
    if gVerbose then
      PWL('     Consider curbing slavery, manumitting foreign captives [1]->[c], or holding festivals.');
    printed := True;
  end;

  if w^.AnyWar(p^.Id) then
  begin
    WriteLn(PS('   * The realm is at war! Review garrisons, fleet, and campaigns [3] Military'));
    printed := True;
  end;

  GetNavalBlockadeInfo(p, w, blk);
  if blk.Severity >= FxPct(15) then
  begin
    WriteLn(PS('   * Urgent: '), NationShort(blk.Blockader), PS(' is blockading our ports ('),
            FmtFx0(FxMulI(blk.Severity, 100)), PS('%) [3] Military'));
    if gVerbose then
      WriteLn(PS('     Build ~'), blk.ShipsNeeded,
              PS(' more warships, attempt a harbor sortie [3]->[b], or treat for peace [4].'));
    printed := True;
  end;

  if (tfHasPending in p^.Religion.Flags) and (not p^.Religion.Pending.Accepted) then
  begin
    WriteLn(PS('   * The priesthood awaits your reply: '), p^.Religion.Pending.Title,
            PS(' [8] Religion'));
    if gVerbose and (Length(p^.Religion.Pending.Desc) > 0) then
      WriteLn('     ', p^.Religion.Pending.Desc);
    printed := True;
  end;

  if (p^.General.Off.Loyalty < FxI(40)) or (p^.Deputy.Off.Loyalty < FxI(40)) then
  begin
    WriteLn(PS('   * Urgent: Officer loyalty is low (Gen '), FmtFx0(p^.General.Off.Loyalty),
            ', Dep ', FmtFx0(p^.Deputy.Off.Loyalty), PS(') [3] Military'));
    printed := True;
  end;

  if not printed then
  begin
    if gVerbose then
      PWL('   * The realm stands in fair order; granaries, coin, public works, and borders are'#10 +
          '     steady. Now is a season for scholarship, civic stewardship, or careful statecraft.')
    else
      WriteLn(PS('   * The realm stands in fair order; granaries, coin, and borders are steady.'));
  end;
end;

procedure PrintNoteList(const nl: TNoteList; const prefix: string);
var
  nd: PNoteNode;
begin
  nd := nl.Head;
  while nd <> nil do
  begin
    WriteLn(prefix, nd^.Text);
    nd := nd^.Next;
  end;
end;

procedure PrintBattleNarrative(const br: TBattleResult);
var
  winner, loser: string;
  winLoss, loseLoss, winCap, loseCap: TTroops;
begin
  WriteLn('    * ', br.Summary);
  if gVerbose then
  begin
    if brWinnerAtk in br.Flags then
    begin
      winner := NationShort(br.Attacker); loser := NationShort(br.Defender);
      winLoss := br.AtkLosses; loseLoss := br.DfnLosses;
      winCap := br.AtkCaptured; loseCap := br.DfnCaptured;
    end
    else
    begin
      winner := NationShort(br.Defender); loser := NationShort(br.Attacker);
      winLoss := br.DfnLosses; loseLoss := br.AtkLosses;
      winCap := br.DfnCaptured; loseCap := br.AtkCaptured;
    end;
    Write('      ');
    if brMeeting in br.Flags then Write(PS('A meeting engagement '))
    else Write(PS('Battle '));
    Write(PS('lasted '), br.RoundsFought, PS(' rounds on '), TerrainName(br.Terrain),
          PS(' ground under '), WeatherName(br.Weather), PS(' skies: '), winner);
    if brOverwhelming in br.Flags then Write(PS(' won an overwhelming victory over '))
    else Write(PS(' prevailed over '));
    WriteLn(loser, ' (', FmtComma(br.AtkInitial), ' vs ', FmtComma(br.DfnInitial), ').');
    if (winCap > 0) or (loseCap > 0) then
      WriteLn(PS('      Casualties & captives: '), winner, ' -', FmtComma(winLoss),
              ' slain/', FmtComma(winCap), ' cap; ', loser, ' -', FmtComma(loseLoss),
              ' slain/', FmtComma(loseCap), ' cap.');
    if br.DfnMilitiaInit > 0 then
      WriteLn(PS('      Home militia stood in the line: '), FmtComma(br.DfnMilitiaInit),
              PS(' called out, '), FmtComma(br.DfnMilitiaLoss), PS(' slain.'));
  end;
  if Length(br.NavalReport) > 0 then
    WriteLn('      ', br.NavalReport);
end;

procedure PrintYearSummary(w: PWorld; p: PNation; const before: TYearStart; const sum: TYearSummary);
var
  i: Integer;
  dTreas, dGrain, dPop, dCap, dStab: TFixed;
  dTroops: TTroops;
  curTech: Word;
  pWon, pLost: Boolean;
begin
  pWon := False; pLost := False;
  for i := 0 to Integer(sum.BattleCount) - 1 do
  begin
    if (sum.Battles[i].Attacker = p^.Id) or (sum.Battles[i].Defender = p^.Id) then
    begin
      if ((sum.Battles[i].Attacker = p^.Id) and (brWinnerAtk in sum.Battles[i].Flags)) or
         ((sum.Battles[i].Defender = p^.Id) and (not (brWinnerAtk in sum.Battles[i].Flags))) then
        pWon := True
      else
        pLost := True;
    end;
  end;
  curTech := p^.Tech.Agronomy + p^.Tech.Mechanics + p^.Tech.Civic + p^.Tech.Philosophy;
  if pWon then SfxVictory
  else if pLost then SfxDefeat
  else if (p^.Greer.CollapseStage > before.CollapseStage) or (not p^.IsAlive) then SfxCalamity
  else if curTech > before.TechSum then SfxBreakthrough
  else SfxNewYear;

  WriteLn;
  WriteLn(RepCh('=', 78));
  WriteLn(PS('  YEAR '), sum.Year, PS(' CHRONICLE -- '), UpperStr(NationName(p^.Id)));
  WriteLn(RepCh('-', 78));

  if Length(sum.ClimateMsg) > 0 then
    WriteLn(PS('  Climate: '), sum.ClimateMsg);

  dTreas := p^.Treasury - before.Treasury;
  dGrain := p^.GrainStores - before.Grain;
  dPop := p^.TotalPop - before.Pop;
  dCap := p^.Greer.Capital - before.Capital;
  dStab := p^.Stability - before.Stability;
  dTroops := p^.StandingTroops - before.Troops;

  if gVerbose then
  begin
    WriteLn(PS('  THE YEAR''S RECKONING:'));
    WriteLn('    Treasury:  ', FmtFx0(before.Treasury), ' -> ', FmtFx0(p^.Treasury), ' ',
            NationCurrency(p^.Id), ' (', FmtSignedFx1(dTreas), ')');
    WriteLn('    Granaries: ', FmtFx0(before.Grain), 'k -> ', FmtFx0(p^.GrainStores), 'k (',
            FmtSignedFx1(dGrain), 'k) | Pop: ', FmtPopK(before.Pop), ' -> ', FmtPopK(p^.TotalPop),
            ' (', FmtSignedFx1(dPop), 'k)');
    WriteLn('    Civic Cap: ', FmtFx1(before.Capital), ' -> ', FmtFx1(p^.Greer.Capital), ' (',
            FmtSignedFx1(dCap), ') | Stability: ', FmtFx0(before.Stability), ' -> ',
            FmtFx0(p^.Stability), ' (', FmtSignedFx1(dStab), ')');
    WriteLn('    Forces:    ', FmtComma(before.Troops), ' -> ', FmtComma(p^.StandingTroops),
            ' troops (', FmtSigned(dTroops), ') | Provinces: ', before.Provinces, ' -> ',
            p^.Provinces, ' | Prestige: ', FmtFx0(p^.Prestige));
  end
  else
    WriteLn(PS('  Year Changes: Coin '), FmtSignedFx1(dTreas),
            PS(' | Grain '), FmtSignedFx1(dGrain),
            PS('k | Pop '), FmtSignedFx1(dPop),
            PS('k | Cap '), FmtSignedFx1(dCap),
            PS(' | Stab '), FmtSignedFx1(dStab),
            PS(' | Troops '), FmtSigned(dTroops));

  if sum.DeputyRep.Count > 0 then
  begin
    WriteLn(PS('  Deputy Report:'));
    PrintNoteList(sum.DeputyRep, '    ');
  end;

  if sum.BattleCount > 0 then
  begin
    WriteLn(PS('  Battles This Year:'));
    for i := 0 to Integer(sum.BattleCount) - 1 do
      PrintBattleNarrative(sum.Battles[i]);
  end;

  if sum.BattleNotes.Count > 0 then
    PrintNoteList(sum.BattleNotes, '    ');

  if sum.PlayerNotes.Count > 0 then
  begin
    WriteLn(PS('  Domestic & Realm Events:'));
    PrintNoteList(sum.PlayerNotes, '    - ');
  end;

  if sum.WorldNews.Count > 0 then
  begin
    WriteLn(PS('  World Affairs:'));
    PrintNoteList(sum.WorldNews, '    . ');
  end;
  WriteLn(RepCh('=', 78));
end;

function IsPlayerChronLine(w: PWorld; pid: TNationId; const s: string): Boolean;
var
  i: TNationIdx;
begin
  if (Pos(NationShort(pid), s) > 0) or (Pos(NationName(pid), s) > 0) or (Pos('You ', s) > 0) then
  begin
    IsPlayerChronLine := True;
    Exit;
  end;
  for i := 0 to NATION_COUNT - 1 do
    if i <> pid then
      if (Pos(NationShort(i), s) > 0) or (Pos(NationName(i), s) > 0) then
      begin
        IsPlayerChronLine := False;
        Exit;
      end;
  { Player-only domestic milestones/crises that omit the realm name }
  IsPlayerChronLine :=
    (Pos('FAMINE', s) > 0) or (Pos('MAINTENANCE CRISIS', s) > 0) or
    (Pos('SEVERE DECLINE', s) > 0) or (Pos('BREAKTHROUGH', s) > 0) or
    (Pos('SERVILE REVOLT', s) > 0) or (Pos('COUP ATTEMPT', s) > 0) or
    (Pos('PESTILENCE', s) > 0) or (Pos('EARTHQUAKE', s) > 0) or
    (Pos('GREAT FLOOD', s) > 0) or (Pos('BLIGHT AND LOCUSTS', s) > 0) or
    (Pos('Religious strife', s) > 0);
end;

function ChronBody(const s: string): string;
var
  p: Integer;
begin
  p := Pos(': ', s);
  if p > 0 then ChronBody := Copy(s, p + 2, 255)
  else ChronBody := s;
end;

function ChronAlreadySeen(var list: TNoteList; const body: string): Boolean;
var
  nd: PNoteNode;
begin
  ChronAlreadySeen := False;
  nd := list.Head;
  while nd <> nil do
  begin
    if ChronBody(nd^.Text) = body then
    begin
      ChronAlreadySeen := True;
      Exit;
    end;
    nd := nd^.Next;
  end;
end;

procedure CollectEndgameMoments(w: PWorld; maxShow: Integer; var outList: TNoteList);
var
  cand: TNoteList;
  f: Text;
  ln, body: string;
  usedDisk: Boolean;
  nd: PNoteNode;
  total, k, targetIdx, curIdx, prevIdx: Integer;
begin
  outList.Init;
  if (w = nil) or (maxShow <= 0) then Exit;
  cand.Init;
  usedDisk := False;
  if Length(gChronLogPath) > 0 then
  begin
    Assign(f, gChronLogPath);
    {$I-} Reset(f); {$I+}
    if IOResult = 0 then
    begin
      usedDisk := True;
      while not Eof(f) do
      begin
        {$I-} ReadLn(f, ln); {$I+}
        if IOResult <> 0 then Break;
        if (Length(ln) > 0) and IsPlayerChronLine(w, w^.Core.PlayerId, ln) then
        begin
          body := ChronBody(ln);
          if not ChronAlreadySeen(cand, body) then cand.Add(ln);
        end;
      end;
      {$I-} Close(f); {$I+}
      if IOResult <> 0 then ;
    end;
  end;
  if (not usedDisk) or (cand.Count = 0) then
  begin
    cand.Clear;
    nd := w^.Chronicle.Head;
    while nd <> nil do
    begin
      if IsPlayerChronLine(w, w^.Core.PlayerId, nd^.Text) then
      begin
        body := ChronBody(nd^.Text);
        if not ChronAlreadySeen(cand, body) then cand.Add(nd^.Text);
      end;
      nd := nd^.Next;
    end;
  end;

  total := Integer(cand.Count);
  if total <= maxShow then
  begin
    nd := cand.Head;
    while nd <> nil do
    begin
      outList.Add(nd^.Text);
      nd := nd^.Next;
    end;
  end
  else if maxShow = 1 then
  begin
    if cand.Tail <> nil then outList.Add(cand.Tail^.Text);
  end
  else
  begin
    { Pick evenly across the entire reign: always includes first, middle, and final moment }
    prevIdx := -1;
    for k := 0 to maxShow - 1 do
    begin
      targetIdx := (LongInt(k) * LongInt(total - 1)) div LongInt(maxShow - 1);
      if targetIdx <= prevIdx then Continue;
      prevIdx := targetIdx;
      nd := cand.Head;
      curIdx := 0;
      while (nd <> nil) and (curIdx < targetIdx) do
      begin
        nd := nd^.Next;
        Inc(curIdx);
      end;
      if nd <> nil then outList.Add(nd^.Text);
    end;
  end;
  cand.Clear;
end;

procedure PrintEndgameChronicle(w: PWorld);
var
  p, n, startN: PNation;
  i: TNationIdx;
  title: string;
  nd: PNoteNode;
  moments: TNoteList;
begin
  p := w^.Nations[w^.Core.PlayerId];
  if p^.IsAlive then SfxVictory else SfxDefeat;
  WriteLn;
  WriteLn(RepCh('=', 78));
  WriteLn(PS('  THE CHRONICLE CONCLUDES -- YEAR '), w^.Core.Year);
  WriteLn(RepCh('=', 78));

  if gVerbose then
  begin
    New(startN);
    InitSingleNation(p^.Id, startN);
    if not p^.IsAlive then title := PS('The Last Ruler of ') + NationShort(p^.Id)
    else if p^.Provinces >= startN^.Provinces + 3 then title := PS('The Conqueror')
    else if (p^.Provinces > startN^.Provinces) and (p^.Greer.CollapseStage <= 1) then
      title := PS('The Builder')
    else if (p^.Provinces >= startN^.Provinces) and (p^.Greer.CollapseStage = 0) and
            (p^.Stability >= FxI(55)) then title := PS('The Good Steward')
    else if (p^.Provinces < startN^.Provinces) or (p^.Greer.CollapseStage >= 3) then
      title := PS('The Diminished')
    else title := PS('The Survivor');

    WriteLn(PS('  EPITAPH: '), UpperStr(title));
    WriteLn(RepCh('-', 78));
    if not p^.IsAlive then
      WriteLn('  ', NationName(p^.Id), PS(' fell in Year '), w^.Core.Year,
              PS(', its cities and provinces absorbed by '), NationName(p^.ConqueredBy), '.')
    else
    begin
      Write('  ', NationName(p^.Id), PS(' endured. '));
      if p^.Provinces > startN^.Provinces then
        WriteLn(PS('Its dominion grew from '), startN^.Provinces, PS(' provinces to '),
                p^.Provinces, '.')
      else if p^.Provinces < startN^.Provinces then
        WriteLn(PS('Its territory shrank from '), startN^.Provinces, PS(' provinces to '),
                p^.Provinces, '.')
      else
        WriteLn(PS('It held fast to the '), p^.Provinces, PS(' provinces you inherited.'));
      if p^.TotalPop > FxMulFrac(startN^.TotalPop, 108, 100) then
        WriteLn(PS('  Its people are more numerous than at your accession.'))
      else if p^.TotalPop < FxMulFrac(startN^.TotalPop, 92, 100) then
        WriteLn(PS('  Its people are fewer than when you took up the rule.'));
      case p^.Greer.CollapseStage of
        0: PWL('  Its roads, aqueducts, and granaries remain sound, within the means of the land.');
        1: PWL('  Its public works now stand at the outer limit of what the land can sustain.');
      else
        PWL('  Yet its works now exceed what the land can maintain, leaving the marks of ruin.');
      end;
    end;

    WriteLn;
    WriteLn(PS('  THEN AND NOW:'));
    WriteLn('    Provinces: ', PadL(FmtInt(startN^.Provinces), 8), ' -> ', p^.Provinces);
    WriteLn('    People:    ', PadL(FmtPopK(startN^.TotalPop), 8), ' -> ', FmtPopK(p^.TotalPop));
    WriteLn('    Condition: ', PadR(StageLabel(0), 20), ' -> ', StageLabel(p^.Greer.CollapseStage));
    WriteLn('    Renown:    ', PadL(FmtFx0(startN^.Prestige), 8), ' -> ', FmtFx0(p^.Prestige));
    Dispose(startN);

    { Print up to 6 key moments reconstructed across the entire reign }
    CollectEndgameMoments(w, 6, moments);
    if moments.Count > 0 then
    begin
      WriteLn;
      WriteLn(PS('  MEMORABLE MOMENTS OF THE REIGN:'));
      nd := moments.Head;
      while nd <> nil do
      begin
        WriteLn('    * ', nd^.Text);
        nd := nd^.Next;
      end;
    end;
    moments.Clear;
  end
  else
  begin
    if not p^.IsAlive then
      WriteLn(PS('  '), NationName(p^.Id), PS(' has fallen to '), NationName(p^.ConqueredBy), '.')
    else
      WriteLn(PS('  '), NationName(p^.Id), PS(' endures through Year '), w^.Core.Year,
              PS(' with '), p^.Provinces, PS(' provinces, '), FmtPopK(p^.TotalPop),
              PS(' people, and Prestige '), FmtFx0(p^.Prestige), '.');
  end;

  WriteLn;
  WriteLn(PS('  FINAL STANDINGS OF KALYRIA:'));
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if n^.IsAlive then
      WriteLn('    ', PadR(NationShort(n^.Id), 14),
              ' Prov:', PadL(FmtInt(n^.Provinces), 2),
              '  Pop:', PadL(FmtPopK(n^.TotalPop), 7),
              '  Cap:', PadL(FmtFx0(n^.Greer.Capital), 4),
              '  Prest:', PadL(FmtFx0(n^.Prestige), 4))
    else
      WriteLn('    ', PadR(NationShort(n^.Id), 14), PS('  [FALLEN]'));
  end;
  WriteLn(RepCh('=', 78));
end;

end.
