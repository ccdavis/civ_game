{$I KDefs.inc}
unit KCliMil;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProse, KModels, KEcon,
     KMil1, KMil2, KMil3, KPol, KArtMap, KCliBase, KGfx, KSound;

procedure MenuMilitary(w: PWorld; p: PNation);
procedure MenuDiplomacy(w: PWorld; p: PNation);

{ Simulation callbacks }
function CbVisitPrompt(const ev: TBattleEvent; camp: PCampaign): Boolean;
function CbTacticChooser(const me, enemy: TBattleSide; roundNum: Integer;
                         const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
function CbPostStay(camp: PCampaign): Boolean;
procedure CbBattleAnn(const ev: TBattleEvent; camp: PCampaign);
procedure CbPreBrief(const modSum, navRep: string);
function CbTransit(atk, tgt: TNationId; troops: TTroops; canGoAround: Boolean): Boolean;
function CbMilitia(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
function CbEnvoy(const pr: TEnvoyProposal): Boolean;

implementation

procedure MenuMounted(w: PWorld; p: PNation);
var
  ch, msg: string;
  v: LongInt;
  coin, gr: TFixed;
begin
  repeat
    QuoteFastCavCost(p, w, 500, coin, gr);
    WriteLn;
    WriteLn(PS('  MOUNTED ARMS: Fast Cavalry '), FmtComma(p^.FastCavalry), ' / ',
            FmtComma(MaxFastCavalry(p, w)), PS(' | War Chariots '), p^.Chariots, ' / ',
            MaxChariots(p));
    if gVerbose then
      PWL('    Fast horsemen excel at flanking on plains and screening retreats; war-chariots'#10 +
          '    shatter dense lines on dry plains but falter in mud, hills, passes, or sieges.');
    WriteLn(PS('  [1] Recruit Fast Cavalry (500 = '), FmtFx0(coin), ' coin, ', FmtFx1(gr), 'k grain)');
    WriteLn(PS('  [2] Disband Fast Cavalry  [3] Build War Chariots  [4] Retire Chariots  [0] Back'));
    ch := LowerStr(Ask(PS('Mounted choice: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if ParseLong(Ask(PS('Recruit how many horsemen? ')), v) then
        PrintRes(RecruitFastCav(p, w, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if ParseLong(Ask(PS('Disband how many horsemen? ')), v) then
        PrintRes(DisbandFastCav(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if ParseLong(Ask(PS('Build how many war-chariots? ')), v) then
        PrintRes(BuildChariots(p, w, ToInt(v), msg), msg);
    end
    else if ch = '4' then
    begin
      if ParseLong(Ask(PS('Retire how many war-chariots? ')), v) then
        PrintRes(DisbandChariots(p, w, ToInt(v), msg), msg);
    end;
  until False;
end;

procedure LaunchCampaignFlow(w: PWorld; p: PNation);
var
  tgt: TNationId;
  objPick: Integer;
  ob: TObjective;
  troops, availT, fv: LongInt;
  availF, fleet: TFleetCount;
  rulerGoes, forcePass, isFr: Boolean;
  route: TRouteInfo;
  cns: TCounsel;
  transit: TNationId;
  pass: Boolean;
  msg, why: string;
begin
  availT := HomeTroops(w, p^.Id);
  if availT < 300 then
  begin PrintRes(False, PS('Need at least 300 home troops to launch a campaign.')); Exit; end;
  if not PickForeignNation(w, p, True, PS('Target realm (0 to cancel): '), tgt) then Exit;

  if gVerbose then
    for ob := objRaid to objNavalRaid do
      WriteLn('    [', Ord(ob) + 1, '] ', ObjectiveDesc(ob));
  WriteLn(PS('  [1] Raid  [2] Conquer Border  [3] Besiege Capital  [4] Subjugate  [5] Raid by Sea'));
  objPick := PickIdx(PS('Objective (1-5): '), 5);
  if objPick < 0 then Exit;

  if (not w^.AtWar(p^.Id, tgt)) and (w^.TruceYears(p^.Id, tgt) > 0) then
  begin PrintRes(False, TruceMsg(w, tgt)); Exit; end;
  pass := PickTransit(w, tgt, TObjective(objPick), transit, why);
  CampaignRoute(w, p^.Id, tgt, TObjective(objPick), transit, route, isFr);

  availF := HomeFleet(w, p^.Id);
  Write(PS('  Route: '), MarchWords(route));
  if transit <> NAT_NONE then
  begin
    Write(PS(' via '), NationShort(transit));
    if pass then Write(PS(' (allowed)')) else Write(PS(' (DENIED)'));
  end;
  WriteLn;
  WriteLn(PS('  Available at home: '), FmtComma(availT), PS(' troops, '), availF, PS(' warships.'));
  if not ParseLong(Ask(PS('Commit how many troops? ')), troops) then Exit;
  fleet := 0;
  if GoesBySea(route, TObjective(objPick)) then
  begin
    WriteLn(PS('  Sea route requires '), ShipsNeeded(troops), PS(' warships.'));
    if (not ParseLong(Ask(PS('Commit how many ships (q to cancel)? ')), fv)) or (fv < 0) then Exit;
    fleet := TFleetCount(ToInt(fv));
  end;
  rulerGoes := LowerStr(Ask(PS('Lead this host personally as Ruler? (y/n): '))) = 'y';
  CampaignCounsel(w, tgt, TObjective(objPick), transit, troops, fleet, rulerGoes, cns);
  WriteLn(PS('  Marshal Counsel ['), cns.Verdict, ']: ', cns.Text);
  if pass then
  begin
    if LowerStr(Ask(PS('Confirm launch? (y/n): '))) <> 'y' then Exit;
  end
  else
  begin
    WriteLn('  ', why);
    if LowerStr(Ask(PS('Force the passage, making war on ') + NationShort(transit) +
                    PS('? (y/n): '))) <> 'y' then Exit;
  end;
  forcePass := not pass;
  PrintRes(LaunchPlayerCampaign(w, tgt, TObjective(objPick), troops, fleet, rulerGoes,
                                transit, forcePass, msg), msg);
end;

procedure MenuMilitary(w: PWorld; p: PNation);
var
  ch, msg, nm, tr: string;
  v, availT: LongInt;
  pick, i, cCnt: Integer;
  cp: Byte;
  st: TServiceTerm;
  rcC, rcG: TFixed;
  c: PCampaign;
  blk: TNavalBlockadeInfo;
  cMap: array[0..MAX_CAMPAIGNS - 1] of Integer;
begin
  repeat
    availT := HomeTroops(w, p^.Id);
    WriteLn;
    WriteLn(PS('  MILITARY, FLEET, CAMPAIGNS & REFORM'));
    WriteLn('    Doctrine: ', DocName(p^.Doctrine), ' | Service: ', ServiceTermName(p^.ServiceTerm));
    if p^.ReformTarget <> DOC_NONE then
      WriteLn(PS('    REFORMING toward '), DocShort(p^.ReformTarget), ' (',
              Pluralize(p^.ReformYearsLeft, 'year left)', 'years left)'));
    if gVerbose then
    begin
      WriteLn('    Organization: ', DocOrg(p^.Doctrine));
      QuoteRecruitCost(p, 1000, p^.ServiceTerm, rcC, rcG);
      WriteLn(PS('    Recruit 1,000: '), FmtFx0(rcC), ' ', NationCurrency(p^.Id), ' & ',
              FmtFx1(rcG), PS('k grain | Upkeep: '), FmtFx1(DocSpecs[p^.Doctrine].UpkeepCoinK),
              ' coin & ', FmtFx1(DocSpecs[p^.Doctrine].UpkeepGrainK), PS('k grain/1k/yr'));
      WriteLn(PS('    Avg Service: '), FmtFx1(AvgServiceYears(p)), PS(' yrs | Vet Bonus: +'),
              FmtFx0(FxMulI(VeteranCombatBonus(p), 100)), '%');
    end;
    WriteLn('    Troops: ', FmtComma(p^.StandingTroops), ' / ', FmtComma(MaxLevyPool(p)),
            ' (Home ', FmtComma(availT), ', Sust ~', FmtComma(SustainableTroops(p, w)),
            ') | Train ', FmtFx0(p^.ArmyTraining), ' | Fleet ', p^.Fleet,
            ' | Forts ', FmtFx0(p^.Fortifications));
    Write('    General: ', p^.General.Off.Name, ' (', p^.General.Trait, ', Skill ',
          p^.General.Off.Competence, ', Loy ', FmtFx0(p^.General.Off.Loyalty));
    if gVerbose then
      Write(', ', p^.General.Off.YearsInPost, 'y, W:', p^.General.BattlesWon,
            '/L:', p^.General.BattlesLost);
    WriteLn(')');
    if gVerbose then
      WriteLn('    Deputy:  ', p^.DeputyTitled, ' (', p^.Deputy.Personality, ', Skill ',
              p^.Deputy.Off.Competence, ', Loy ', FmtFx0(p^.Deputy.Off.Loyalty),
              ', ', p^.Deputy.Off.YearsInPost, 'y)');
    if (p^.General.Off.Loyalty < FxI(45)) or (p^.Deputy.Off.Loyalty < FxI(45)) then
      WriteLn(PS('    *** WARNING: Low officer loyalty (Gen '), FmtFx0(p^.General.Off.Loyalty),
              ', Dep ', FmtFx0(p^.Deputy.Off.Loyalty), PS(') -- honor or replace [7]! ***'));
    GetNavalBlockadeInfo(p, w, blk);
    if blk.Severity >= FxPct(15) then
    begin
      WriteLn(PS('    *** BLOCKADED by '), NationShort(blk.Blockader), ' (',
              FmtFx0(FxMulI(blk.Severity, 100)), '%) ***');
      if gVerbose then
        WriteLn(PS('    Build ~'), blk.ShipsNeeded,
                PS(' warships, sally out [b] (odds: '), blk.SortieOdds, PS('), or sign peace.'));
    end;
    for i := 0 to Integer(w^.CampCount) - 1 do
    begin
      c := w^.Campaigns[i];
      if (c <> nil) and (c^.Attacker = p^.Id) then
      begin
        Write('    Campaign #', c^.Id, ': vs ', NationShort(c^.Defender), ' (',
              ObjectiveName(c^.Objective), ', ', FmtComma(c^.Troops), ' troops, Sup ',
              FmtFx0(c^.SupplyLevel), '%');
        if c^.MarchYearsLeft > 0 then Write(PS(', Marching 1y'));
        if c^.DeadOfSickness > 0 then Write(PS(', Fever -'), FmtComma(c^.DeadOfSickness));
        WriteLn(')');
        if c^.SupplyLevel < FxI(45) then
          WriteLn(PS('      *** STARVING: low supply causing desertion! Set Forage [8] or Recall. ***'));
      end;
    end;
    for i := 0 to Integer(w^.RetCount) - 1 do
      if w^.Returning[i].Nation = p^.Id then
        WriteLn(PS('    Returning host from '), NationShort(w^.Returning[i].FromNat), ': ',
                FmtComma(w^.Returning[i].Troops), PS(' troops ('),
                Pluralize(w^.Returning[i].YearsLeft, 'year)', 'years)'));
    WriteLn(PS('  [1] Recruit Troops          [6] Initiate Doctrine Reform'));
    WriteLn(PS('  [2] Disband Troops          [7] Appoint / Honor Officers'));
    WriteLn(PS('  [3] Build Warships          [8] Armies: Recall / Supply'));
    WriteLn(PS('  [4] Drill Army / Fortify    [9] Change Service Term'));
    WriteLn(PS('  [5] Launch Campaign         [10] Mounted Arms   [b] Break Blockade  [0] Back'));
    ch := LowerStr(Ask(PS('Military order: ')));
    if (ch = '0') or (ch = '') or (ch = 'q') then Break
    else if ch = '1' then
    begin
      if ParseLong(Ask(PS('Recruit how many troops? ')), v) then
        PrintRes(RecruitTroops(p, v, msg), msg);
    end
    else if ch = '2' then
    begin
      if ParseLong(Ask(PS('Disband how many troops? ')), v) then
        PrintRes(DisbandTroops(p, w, v, msg), msg);
    end
    else if ch = '3' then
    begin
      if ParseLong(Ask(PS('Build how many warships (14 coin each)? ')), v) then
        PrintRes(BuildWarships(p, ToInt(v), w, msg), msg);
    end
    else if ch = '4' then
    begin
      ch := Ask(PS('  [1] Drill Army (35 coin)  [2] Strengthen Forts (55 coin): '));
      if ch = '1' then PrintRes(DrillArmy(p, w, msg), msg)
      else if ch = '2' then PrintRes(StrengthenForts(p, w, msg), msg);
    end
    else if ch = '5' then LaunchCampaignFlow(w, p)
    else if ch = '6' then
    begin
      for i := 0 to DOCTRINE_COUNT - 1 do
      begin
        WriteLn('    [', i + 1, '] ', DocName(TDoctrineId(i)),
                ' (', DocSpecs[i].ReformYears, ' yrs, ', FmtFx0(DocSpecs[i].ReformCost), ' coin)');
        if gVerbose then
        begin
          WriteLn('      Org: ', DocOrg(TDoctrineId(i)));
          PrintDocDesc(TDoctrineId(i));
        end;
      end;
      pick := PickIdx(PS('Reform toward which doctrine (1-7)? '), DOCTRINE_COUNT);
      if pick >= 0 then
      begin
        if (pick = p^.Doctrine) or (p^.ReformTarget <> DOC_NONE) or
           (LowerStr(Ask(PS('Begin reform to ') + DocShort(TDoctrineId(pick)) + PS('? (y/n): '))) = 'y') then
          PrintRes(StartMilReform(p, TDoctrineId(pick), msg), msg);
      end;
    end
    else if ch = '7' then
    begin
      ch := Ask(PS('  [1] Appoint General (45)  [2] Appoint Deputy (45)  [3] Honor Gen (40)  [4] Honor Dep (40): '));
      if ch = '1' then
      begin
        for i := 0 to 4 do
        begin
          GetCandidateGeneral(i, nm, tr, cp);
          WriteLn('    [', i + 1, '] ', nm, ' (', tr, ', ', cp, ')');
        end;
        pick := PickIdx(PS('Choose general (1-5): '), 5);
        if pick >= 0 then PrintRes(AppointGeneral(p, pick, msg), msg);
      end
      else if ch = '2' then
      begin
        for i := 0 to 4 do
        begin
          GetCandidateDeputy(i, nm, tr, cp);
          WriteLn('    [', i + 1, '] ', nm, ' (', tr, ', ', cp, ')');
        end;
        pick := PickIdx(PS('Choose deputy (1-5): '), 5);
        if pick >= 0 then PrintRes(AppointDeputy(p, pick, msg), msg);
      end
      else if ch = '3' then PrintRes(RewardOfficer(p, w, True, msg), msg)
      else if ch = '4' then PrintRes(RewardOfficer(p, w, False, msg), msg);
    end
    else if ch = '8' then
    begin
      cCnt := 0;
      for i := 0 to Integer(w^.CampCount) - 1 do
        if (w^.Campaigns[i] <> nil) and (w^.Campaigns[i]^.Attacker = p^.Id) then
        begin
          cMap[cCnt] := i;
          WriteLn('    [', cCnt + 1, '] vs ', NationShort(w^.Campaigns[i]^.Defender),
                  ' (', FmtComma(w^.Campaigns[i]^.Troops), ', Sup ',
                  FmtFx0(w^.Campaigns[i]^.SupplyLevel), '%, ',
                  SupplyModeName(w^.Campaigns[i]^.SupplyMode), ')');
          Inc(cCnt);
        end;
      if cCnt = 0 then PrintRes(False, PS('No armies are currently abroad.'))
      else
      begin
        pick := PickIdx(PS('Which army (0 cancel): '), cCnt);
        if pick >= 0 then
        begin
          c := w^.Campaigns[cMap[pick]];
          ch := LowerStr(Ask(PS('  [1] Recall  [2] Depot wagons  [3] Forage  [4] Tight rations: ')));
          if ch = '1' then
          begin
            if LowerStr(Ask(PS('Recall host from ') + NationShort(c^.Defender) + PS('? (y/n): '))) = 'y' then
            begin
              RecallCampaign(w, c);
              PrintRes(True, PS('Campaign recalled.'));
            end;
          end
          else if (ch = '2') or (ch = '3') or (ch = '4') then
            PrintRes(SetCampSupplyMode(w, c^.Id,
                                       TSupplyMode(Ord(ch[1]) - Ord('2')), msg), msg);
        end;
      end;
    end
    else if ch = '9' then
    begin
      if gVerbose then
        for st := stShortTerm to stCareer do
          WriteLn('    [', Ord(st) + 1, '] ', ServiceTermDesc(st));
      pick := PickIdx(PS('  [1] Short-Term (4 yr)  [2] Career (25 yr): '), 2);
      if pick >= 0 then PrintRes(SetServiceTerm(p, w, TServiceTerm(pick), msg), msg);
    end
    else if ch = '10' then MenuMounted(w, p)
    else if ch = 'b' then PrintRes(BreakNavalBlockade(p, w, msg), msg);
  until False;
end;

procedure CovertOpsFlow(w: PWorld; p: PNation; tgt: TNationId);
var
  op: TCovertOp;
  availMsg: string;
  odds: TCovertOdds;
  res: TCovertResult;
  pick, i: Integer;
  third: TNationId;
  rng: TRNG;
begin
  WriteLn(PS('  COVERT OPERATIONS AGAINST '), UpperStr(NationShort(tgt)));
  for op := copSabForts to copStrikeTemples do
  begin
    Write('    [', Ord(op) + 1, '] ', PadR(CovertName(op), 32), ' (',
          FmtFx0(CovertSpecs[op].Cost), ' coin)');
    if not CovertOpAvailable(w, p^.Id, tgt, op, availMsg) then
      WriteLn(' [', availMsg, ']')
    else
    begin
      EstimateCovertOdds(w, p^.Id, tgt, op, odds);
      WriteLn(' Succ ', FmtFx0(FxMulI(odds.SuccessChance, 100)), '%');
    end;
    if gVerbose then WriteLn('        ', CovertDesc(op));
  end;
  pick := PickIdx(PS('Choose operation (1-8, 0 cancel): '), COVERT_COUNT);
  if pick < 0 then Exit;
  third := NAT_NONE;
  if TCovertOp(pick) = copUndermineAlly then
    third := PickUndermineThirdParty(w, p^.Id, tgt);
  ActionRNG(w, 73 + pick, rng);
  RunCovertOp(w, p^.Id, tgt, TCovertOp(pick), third, rng, res);
  PrintRes(cvSucceeded in res.Flags, res.Msg);
  if Length(res.Fallout) > 0 then WriteLn('    ', res.Fallout);
end;

procedure MenuDiplomacy(w: PWorld; p: PNation);
var
  mPick: Integer;
  em: TExchMode;
  tgt: TNationId;
  ch, act, msg, brk: string;
  idem: TFixed;
  pev: TPeaceEval;
  evBuy, evSell: TPrisExchEval;
  rng: TRNG;
begin
  repeat
    WriteLn;
    WriteLn(PS('  DIPLOMACY & FOREIGN REALMS'));
    if not PickForeignNation(w, p, True, PS('Select realm (0 back): '), tgt) then Break;
    if w^.IsAllied(p^.Id, tgt) and w^.HasTrade(p^.Id, tgt) then brk := '[6] End Trade/Ally'
    else if w^.IsAllied(p^.Id, tgt) then brk := '[6] End Alliance  '
    else if w^.HasTrade(p^.Id, tgt) then brk := '[6] End Trade Pact'
    else brk := '[6] (No pact)     ';
    WriteLn(PS('  Envoys to '), NationName(tgt), ':');
    WriteLn('    ', RivalFacts(w, tgt));
    WriteLn(PS('    [1] Send Gift (45 coin)   [4] Peace Terms        [7] Covert Operations'));
    WriteLn(PS('    [2] Propose Trade Pact    [5] Declare War        [8] Prisoner Exchange'));
    WriteLn(PS('    [3] Propose Alliance      '), brk, PS('   [0] Back'));
    ch := LowerStr(Ask(PS('Diplomatic order: ')));
    ActionRNG(w, 41 + tgt, rng);
    if ch = '1' then PrintRes(DiplomacyAction(w, tgt, 1, 0, rng, msg), msg)
    else if ch = '2' then PrintRes(DiplomacyAction(w, tgt, 2, 0, rng, msg), msg)
    else if ch = '3' then PrintRes(DiplomacyAction(w, tgt, 3, 0, rng, msg), msg)
    else if ch = '4' then
    begin
      if not w^.AtWar(p^.Id, tgt) then
        PrintRes(False, PS('Not at war with ') + NationShort(tgt) + '.')
      else
      begin
        EvaluatePeace(w, p^.Id, tgt, 0, pev);
        if pev.WhiteScore >= FxI(10) then WriteLn(PS('    Status: Ready for white peace.'))
        else WriteLn(PS('    Status: Demands ~'), FmtFx0(pev.RequiredIndem), PS(' coin or stronger proof of arms.'));
        if pev.DemandIndem > 0 then
          WriteLn(PS('    Demand available: up to '), FmtFx0(pev.DemandIndem), PS(' coin.'));
        act := Ask(PS('    [1] Offer Peace   [2] Demand Coin for Peace: '));
        if act = '2' then PrintRes(DiplomacyAction(w, tgt, 8, 0, rng, msg), msg)
        else if act = '1' then
        begin
          if not ParseFixed(Ask(PS('Indemnity offered (0 for white peace): ')), idem) then idem := 0;
          PrintRes(DiplomacyAction(w, tgt, 4, idem, rng, msg), msg);
        end;
      end;
    end
    else if ch = '5' then
    begin
      if w^.IsAllied(p^.Id, tgt) then act := PS('Betray our ally ') else act := PS('Declare war on ');
      if w^.AtWar(p^.Id, tgt) or (w^.TruceYears(p^.Id, tgt) > 0) or
         (LowerStr(Ask(act + NationShort(tgt) + PS('? (y/n): '))) = 'y') then
        PrintRes(DiplomacyAction(w, tgt, 5, 0, rng, msg), msg);
    end
    else if ch = '6' then
    begin
      act := 't';
      if w^.IsAllied(p^.Id, tgt) then
      begin
        act := 'a';
        if w^.HasTrade(p^.Id, tgt) then
          act := LowerStr(Ask(PS('End which: [t]rade pact or [a]lliance? ')));
      end;
      if (act = 'a') and w^.IsAllied(p^.Id, tgt) then
      begin
        if LowerStr(Ask(PS('End our alliance with ') + NationShort(tgt) + PS('? (y/n): '))) = 'y' then
          PrintRes(DiplomacyAction(w, tgt, 7, 0, rng, msg), msg);
      end
      else if act = 't' then
      begin
        if (not w^.HasTrade(p^.Id, tgt)) or
           (LowerStr(Ask(PS('End our trade pact with ') + NationShort(tgt) + PS('? (y/n): '))) = 'y') then
          PrintRes(DiplomacyAction(w, tgt, 6, 0, rng, msg), msg);
      end;
    end
    else if ch = '7' then CovertOpsFlow(w, p, tgt)
    else if ch = '8' then
    begin
      EvaluatePrisExch(w, p^.Id, tgt, exBuyBack, evBuy);
      EvaluatePrisExch(w, p^.Id, tgt, exSell, evSell);
      WriteLn(PS('    Held captives -- Ours: '), FmtComma(w^.Core.MilPrisoners[tgt, p^.Id]), 'm/',
              FmtFx1(w^.Core.CivCaptives[tgt, p^.Id]), 'k | Theirs: ',
              FmtComma(w^.Core.MilPrisoners[p^.Id, tgt]), 'm/',
              FmtFx1(w^.Core.CivCaptives[p^.Id, tgt]), 'k');
      if gVerbose then
        for em := exMutual to exSell do WriteLn('      [', Ord(em) + 1, '] ', ExchModeDesc(em));
      Write(PS('    [1] Mutual Swap   [2] Buy Ours'));
      if evBuy.Possible then Write(' (', FmtFx0(evBuy.PlayerPaysCoin), 'c)');
      Write(PS('   [3] Sell Theirs'));
      if evSell.Possible then Write(' (', FmtFx0(evSell.RansomCoin), 'c)');
      WriteLn;
      mPick := PickIdx(PS('Exchange mode (1-3): '), 3);
      if mPick >= 0 then PrintRes(PrisonerExchangeAction(w, tgt, TExchMode(mPick), msg), msg);
    end;
  until False;
end;

{ --- Simulation Callbacks --- }

procedure CbBattleAnn(const ev: TBattleEvent; camp: PCampaign);
begin
  if Length(ev.FifthColumn) > 0 then
  begin
    WriteLn(PS('  *** '), ev.FifthColumn);
    Exit;
  end;
  Hr('!', 78);
  if bfMeeting in ev.Flags then WriteLn(PS('  *** FIELD INTERCEPTION -- MEETING ENGAGEMENT! ***'))
  else if bfSurprise in ev.Flags then WriteLn(PS('  *** SURPRISE ATTACK! ***'))
  else WriteLn(PS('  *** BATTLE DISPATCH ***'));
  PrintBattleScene(ev);
  Hr('!', 78);
end;

procedure CbPreBrief(const modSum, navRep: string);
begin
  Hr('-', 78);
  if Length(modSum) > 0 then WriteLn('  ', modSum);
  if Length(navRep) > 0 then WriteLn('  ', navRep);
end;

function CbVisitPrompt(const ev: TBattleEvent; camp: PCampaign): Boolean;
begin
  SfxBattle;
  if GfxAvailable then
    GfxShowArt(GFX_SC_CAMP, 'URGENT FIELD DISPATCH',
               NationShort(ev.Attacker) + ' vs ' + NationShort(ev.Defender),
               'Ride out to take tactical command?');
  WriteLn(PS('  URGENT DISPATCH: '), ev.Desc);
  if gVerbose then
    PWL('  If you ride out to take command, your general directs Round 1 and you choose'#10 +
        '  tactics from Round 2 onward (your deputy will govern the capital if you stay).');
  CbVisitPrompt := LowerStr(Ask(PS('Ride out to take tactical command from Round 2? (y/n): '))) = 'y';
end;

function CbPostStay(camp: PCampaign): Boolean;
begin
  CbPostStay := LowerStr(Ask(PS('Stay in the field with the army next season? (y/n): '))) = 'y';
end;

function CbTransit(atk, tgt: TNationId; troops: TTroops; canGoAround: Boolean): Boolean;
begin
  SfxEnvoy;
  if GfxAvailable then
    GfxShowArt(GFX_SC_MARCH, 'FOREIGN PASSAGE REQUEST',
               NationShort(atk) + ' marching on ' + NationShort(tgt),
               FmtComma(troops) + ' troops at the frontier');
  Hr('*', 78);
  WriteLn(PS('  *** FOREIGN PASSAGE REQUEST: '), NationName(atk), ' (', FmtComma(troops),
          PS(' troops) asks passage to invade '), NationName(tgt), ' ***');
  if gVerbose then
  begin
    WriteLn(PS('  - Granting warms ties with '), NationShort(atk), PS(' (+8) and angers '),
            NationShort(tgt), ' (-12).');
    WriteLn(PS('  - Denying cools ties with '), NationShort(atk), PS(' (-10).'));
  end;
  CbTransit := LowerStr(Ask(PS('Grant passage? (y/n): '))) = 'y';
end;

function CbMilitia(const ev: TBattleEvent; camp: PCampaign; const cap: TMilitiaCap): TTroops;
var
  raw: string;
  v: LongInt;
begin
  SfxBattle;
  if GfxAvailable then
    GfxShowArt(GFX_SC_MUSTER, 'EMERGENCY HOME MILITIA', cap.Summary,
               'Citizens arm for the defense of the realm');
  Hr('*', 78);
  WriteLn(PS('  *** EMERGENCY HOME MILITIA CALL-UP ('), cap.Summary, ') ***');
  if gVerbose then
    PWL('  - Active for 1 year only; surviving citizens return home at year''s end.'#10 +
        '  - High morale, lower training, limited to irregular tactics (Skirmish / Ambush).'#10 +
        '  - Drawn from your free civilian population; casualties reduce your populace.');
  repeat
    raw := LowerStr(Ask(PS('Raise militia? (y=max / n=none / number): ')));
    if (raw = 'y') or (raw = 'yes') then begin CbMilitia := cap.MaxTroops; Exit; end
    else if (raw = 'n') or (raw = 'no') or (raw = '0') or (raw = '') or (raw = 'q') then
    begin CbMilitia := 0; Exit; end
    else if ParseLong(raw, v) then
    begin
      if v >= 200 then begin CbMilitia := MinL(v, cap.MaxTroops); Exit; end;
      WriteLn(PS('  The least that can be raised is 200 (or enter n for none).'));
    end
    else begin CbMilitia := 0; Exit; end;
  until False;
end;

function CbEnvoy(const pr: TEnvoyProposal): Boolean;
begin
  SfxEnvoy;
  if GfxAvailable then
    GfxShowArt(GFX_SC_ENVOYS, UpperStr(pr.Title), NationName(pr.FromNat),
               'Foreign envoys await your reply');
  Hr('*', 78);
  WriteLn('  *** ', UpperStr(pr.Title), ' ***');
  WriteLn('  ', pr.Text);
  if gVerbose then
    WriteLn('  [y] ', pr.AcceptText, '   [n] ', pr.RefuseText,
            PS(' (they will not ask again for some years)'))
  else
    WriteLn('  [y] ', pr.AcceptText, '   [n] ', pr.RefuseText);
  CbEnvoy := LowerStr(Ask(PS('Your answer (y/n): '))) = 'y';
end;

function CbTacticChooser(const me, enemy: TBattleSide; roundNum: Integer;
                         const prev: TBattleRoundRep; hasPrev: Boolean): TTactic;
var
  list: array[0..7] of TTactic;
  cnt, i, pick: Integer;
  rec: TTactic;
  reason: string;
begin
  Hr('-', 78);
  if hasPrev then WriteLn(PS('  Previous: '), prev.Narrative);
  WriteLn(PS('  ROUND '), roundNum, ' | ', me.Name, ': ', FmtComma(me.Troops),
          ' (Mor ', FmtFx0(me.Morale), ') vs ', enemy.Name, ': ', FmtComma(enemy.Troops),
          ' (Mor ', FmtFx0(enemy.Morale), ')');
  AdviseBattleTactic(me, enemy, roundNum, rec, reason);
  WriteLn(PS('  Advisor recommends: '), TacticName(rec), ' -- ', reason);

  cnt := 0;
  if IsMilitiaForce(me) then
  begin
    list[0] := tacSkirmish; list[1] := tacAmbush; list[2] := tacWithdraw; cnt := 3;
  end
  else
  begin
    list[0] := tacPhalanx; list[1] := tacFlankCav; list[2] := tacSkirmish;
    list[3] := tacShieldWall; list[4] := tacFeignedRet; list[5] := tacWithdraw; cnt := 6;
    if CanUseChariotShock(me) then begin list[6] := tacChariotShock; cnt := 7; end;
  end;
  for i := 0 to cnt - 1 do
  begin
    WriteLn('    [', i + 1, '] ', TacticName(list[i]), ' -- ', TacticHint(list[i]));
    if gVerbose then WriteLn('        ', TacticDesc(list[i]));
  end;
  pick := PickIdx(PS('Choose tactic (Enter for recommended): '), cnt);
  if pick < 0 then CbTacticChooser := rec
  else CbTacticChooser := list[pick];
end;

end.
