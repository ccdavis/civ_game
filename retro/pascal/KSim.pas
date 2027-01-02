{$I KDefs.inc}
unit KSim;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs, KModels, KRelig, KEcon, KWorks, KMil1, KMil2, KMil3, KPol, KAI;

procedure SimulateYear(w: PWorld; const opts: TSimOptions; var summary: TYearSummary);

implementation

type
  TPairArr = array[0..MAX_CAMPAIGNS - 1] of TCampBattlePair;
  PPairArr = ^TPairArr;
  PBattleResult = ^TBattleResult;

procedure SimulateYear(w: PWorld; const opts: TSimOptions; var summary: TYearSummary);
var
  rng: TRNG;
  i, j, pCnt, k, aliveCnt: Integer;
  n, atk, dfn, p: PNation;
  weaKinds: array[TNationIdx] of TWeatherKind;
  weaMults: array[TNationIdx] of TFixed;
  weaNote, cMsg, fcNote, mMsg: string;
  pairs: PPairArr;
  ev: TBattleEvent;
  res: PBattleResult;
  cap: TMilitiaCap;
  wallF: TFixed;
  milWant, milRet: TTroops;
  visits, stay, pInv: Boolean;
  tmpNotes: TNoteList;
  nd: PNoteNode;
  campP, counterP: PCampaign;
  ov: TNationId;
  paid, due: TFixed;
begin
  summary.Init(w^.Core.Year);
  rng.Seed(w^.Core.RNGSeed xor (LongInt(w^.Core.Year) * 31337));
  w^.Core.RNGSeed := rng.NextRaw;

  { 1. Deputy runs spring if ruler is away; preserve spring dispatch for year-end summary }
  if not w^.Nations[w^.Core.PlayerId]^.RulerInCap then
  begin
    if w^.Core.DeputyYear <> w^.Core.Year then
      DeputySpring(w, summary.DeputyRep)
    else if w^.DeputyLetter.Count > 0 then
    begin
      nd := w^.DeputyLetter.Head;
      while nd <> nil do
      begin
        summary.DeputyRep.Add(nd^.Text);
        nd := nd^.Next;
      end;
    end;
    w^.DeputyLetter.Clear;
  end;

  { 2. Climate & regional weather }
  if @opts.SeasonTick <> nil then opts.SeasonTick(0, 'Weather & Foreign Courts...');
  cMsg := AdvanceClimate(w, rng);
  summary.ClimateMsg := cMsg;
  if Length(cMsg) > 0 then
    w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + cMsg);

  for i := 0 to NATION_COUNT - 1 do
  begin
    weaKinds[i] := weaNormal;
    weaMults[i] := FX_ONE;
    n := w^.Nations[i];
    if (n = nil) or (not n^.IsAlive) then Continue;
    RollRegionalWeather(n, w, rng, weaKinds[i], weaMults[i], weaNote);
    n^.LastWeather := weaKinds[i];
    if Length(weaNote) > 0 then
    begin
      if i = w^.Core.PlayerId then summary.PlayerNotes.Add(weaNote)
      else summary.WorldNews.Add(weaNote);
    end;
  end;

  { 3. Precompute world trade ONCE for all 6 AIs (eliminates ~20 redundant trade passes!) }
  PrepareAnnualTrade(w, weaMults);
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if (n <> nil) and n^.IsAlive and (i <> w^.Core.PlayerId) then
      RunAIDomesticPolicy(n, w, rng, summary.WorldNews);
  end;
  RunAIDiplomacyAndCamps(w, rng, opts.TransitPrompt, opts.EnvoyPrompt, summary.WorldNews);

  { 4. Marches, campaign supplies, sickness & battles }
  if @opts.SeasonTick <> nil then opts.SeasonTick(1, 'Marches & Campaigns...');
  BeginCampaignSeason(w);
  AdvanceMarches(w, summary.PlayerNotes);
  UpdateCampaignSupplies(w, rng, summary.PlayerNotes, summary.WorldNews);
  CampaignSickness(w, rng, summary.PlayerNotes, summary.WorldNews);
  for i := 0 to Integer(w^.CampCount) - 1 do
    if (w^.Campaigns[i] <> nil) and (w^.Campaigns[i]^.Troops <= 0) and
       (w^.Campaigns[i]^.Attacker = w^.Core.PlayerId) then
      summary.PlayerNotes.Add(PS('Your campaign army against ') +
                              NationShort(w^.Campaigns[i]^.Defender) +
                              PS(' perished in the field from hunger and camp fever.'));
  ReconcileCampaignForces(w);

  New(pairs);
  New(res);
  pCnt := BuildBattleEvents(w, rng, pairs^, MAX_CAMPAIGNS);
  for k := 0 to pCnt - 1 do
  begin
    campP := w^.FindCampaignById(pairs^[k].CampId);
    if (campP = nil) or (not (cfActive in campP^.Flags)) then Continue;
    if pairs^[k].CounterId <> 0 then
    begin
      counterP := w^.FindCampaignById(pairs^[k].CounterId);
      if counterP = nil then Continue;
    end
    else
      counterP := nil;
    ev := pairs^[k].Ev;
    RefreshBattleEventForces(w, campP, counterP, ev);
    if ev.AtkTroops <= 0 then Continue;

    atk := w^.Nations[ev.Attacker];
    dfn := w^.Nations[ev.Defender];
    if (atk = nil) or (dfn = nil) or (not atk^.IsAlive) or (not dfn^.IsAlive) then Continue;
    pInv := bfPlayerInvolved in ev.Flags;

    { Announce incoming battle to player }
    if pInv and (@opts.BattleAnnounce <> nil) then
      opts.BattleAnnounce(ev, campP);

    { Militia call-up for defender }
    if (counterP = nil) and IsMilitiaEligibleObj(campP^.Objective) and
       (not (nfMilitiaRaised in dfn^.Flags)) then
    begin
      EstimateMilitiaCap(dfn, campP^.Objective, cap);
      if cap.MaxTroops >= 200 then
      begin
        milWant := 0;
        if (dfn^.Id = w^.Core.PlayerId) and (@opts.MilitiaPrompt <> nil) then
          milWant := opts.MilitiaPrompt(ev, campP, cap)
        else if dfn^.Id <> w^.Core.PlayerId then
          milWant := ShouldAIRaiseMilitia(w, dfn, campP, ev);
        if milWant >= 200 then
        begin
          if RaiseMilitia(dfn, w, campP^.Objective, milWant, mMsg) then
          begin
            if dfn^.Id = w^.Core.PlayerId then summary.BattleNotes.Add(mMsg);
            RefreshBattleEventForces(w, campP, counterP, ev);
          end;
        end;
      end;
    end;

    { Fifth column check }
    if counterP = nil then
    begin
      FifthColumn(w, atk, dfn, ev.DfnTroops, rng, wallF, fcNote);
      ev.WallsBetrayed := wallF;
      ev.FifthColumn := fcNote;
      if Length(fcNote) > 0 then
      begin
        if pInv and (@opts.BattleAnnounce <> nil) then
          opts.BattleAnnounce(ev, campP);
        summary.BattleNotes.Add(fcNote);
      end;
    end;

    { Does ruler ride out to visit battlefield? }
    visits := False;
    if pInv and (not (bfPlayerHere in ev.Flags)) and (bfComplicated in ev.Flags) and
       (@opts.VisitPrompt <> nil) then
      visits := opts.VisitPrompt(ev, campP);

    ResolveBattle(w, ev, rng, visits, opts.TacticChooser, opts.PreBattleBrief,
                  opts.RoundReport, res^);
    if pInv and (@opts.BattleAfter <> nil) then
      opts.BattleAfter(res^, bfPlayerIsAtk in ev.Flags);
    if summary.BattleCount < MAX_BATTLE_RES then
    begin
      summary.Battles[summary.BattleCount] := res^;
      Inc(summary.BattleCount);
    end;

    if counterP <> nil then
      ApplyMeetingOutcome(w, campP, counterP, res^, rng, summary.BattleNotes)
    else
      ApplyBattleAndCampOutcome(w, campP, res^, rng, summary.BattleNotes);

    { Look up campP fresh: ApplyBattleAndCampOutcome/ApplyMeetingOutcome may have freed it! }
    campP := w^.FindCampaignById(pairs^[k].CampId);
    if visits and (bfPlayerIsAtk in ev.Flags) and (campP <> nil) and
       (cfActive in campP^.Flags) and (not (cfSentHome in campP^.Flags)) and
       (@opts.PostVisitStay <> nil) then
    begin
      stay := opts.PostVisitStay(campP);
      if stay then
      begin
        p := w^.Nations[w^.Core.PlayerId];
        Exclude(p^.Flags, nfRulerInCapital);
        p^.RulerCampId := campP^.Id;
        Include(campP^.Flags, cfRulerHere);
      end;
    end;
  end;
  Dispose(res);
  Dispose(pairs);
  EndCampaignSeason(w);

  { Stand down emergency militia }
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if (n <> nil) and n^.IsAlive then
    begin
      StandDownMilitia(n, milRet, mMsg);
      if (i = w^.Core.PlayerId) and (Length(mMsg) > 0) then summary.PlayerNotes.Add(mMsg);
    end;
  end;

  { 5. Refresh annual trade after AI/battles, then run economy, religion, politics, events }
  if @opts.SeasonTick <> nil then opts.SeasonTick(2, 'Harvest, Trade & Granaries...');
  PrepareAnnualTrade(w, weaMults);
  tmpNotes.Init;
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if (n = nil) or (not n^.IsAlive) then Continue;
    tmpNotes.Clear;
    RunAnnualEconomy(n, w, rng, weaMults[i], weaKinds[i], tmpNotes);
    RunAnnualReligion(n, w, rng, weaKinds[i], weaMults[i], tmpNotes);
    RunAnnualPolitics(n, w, rng, tmpNotes);
    RollRandomEvents(n, w, rng, tmpNotes);
    if i = w^.Core.PlayerId then
    begin
      while tmpNotes.Head <> nil do
      begin
        nd := tmpNotes.Head;
        tmpNotes.Head := nd^.Next;
        summary.PlayerNotes.Add(nd^.Text);
        if (Pos('FAMINE', nd^.Text) > 0) or (Pos('MAINTENANCE CRISIS', nd^.Text) > 0) or
           (Pos('SEVERE DECLINE', nd^.Text) > 0) or (Pos('BREAKTHROUGH', nd^.Text) > 0) or
           (Pos('SERVILE REVOLT', nd^.Text) > 0) or (Pos('COUP ATTEMPT', nd^.Text) > 0) or
           (Pos('PESTILENCE', nd^.Text) > 0) or (Pos('EARTHQUAKE', nd^.Text) > 0) or
           (Pos('GREAT FLOOD', nd^.Text) > 0) or (Pos('BLIGHT AND LOCUSTS', nd^.Text) > 0) or
           (Pos('Religious strife', nd^.Text) > 0) then
          w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + nd^.Text);
        Dispose(nd);
      end;
      tmpNotes.Tail := nil; tmpNotes.Count := 0;
    end
    else
      tmpNotes.Clear;
    n^.BattleDeathsK := 0;
  end;
  ClearAnnualTrade(w);

  { 5b. Settle annual tributes cleanly once all treasuries have collected taxes }
  for i := 0 to NATION_COUNT - 1 do
  begin
    ov := w^.Core.Tributes[i].Overlord;
    if ov = NAT_NONE then Continue;
    if (w^.Nations[i] = nil) or (not w^.Nations[i]^.IsAlive) or
       (w^.Nations[ov] = nil) or (not w^.Nations[ov]^.IsAlive) or
       w^.AtWar(TNationId(i), ov) then
    begin
      w^.Core.Tributes[i].Overlord := NAT_NONE;
      w^.Core.Tributes[i].Amount := 0;
      Continue;
    end;
    due := w^.Core.Tributes[i].Amount;
    paid := FxMin(due, FxMax(0, w^.Nations[i]^.Treasury));
    if paid > 0 then
    begin
      Dec(w^.Nations[i]^.Treasury, paid);
      Dec(w^.Nations[i]^.LastCoinNet, paid);
      Inc(w^.Nations[ov]^.Treasury, paid);
      Inc(w^.Nations[ov]^.LastCoinNet, paid);
    end;
    if ov = w^.Core.PlayerId then
    begin
      if paid >= due then
        summary.PlayerNotes.Add(PS('TRIBUTE RECEIVED: ') + NationShort(TNationId(i)) +
                                PS(' sent ') + FmtFx0(paid) + ' ' + NationCurrency(ov) + '.')
      else
        summary.PlayerNotes.Add(PS('TRIBUTE SHORTFALL: ') + NationShort(TNationId(i)) +
                                PS(' paid only ') + FmtFx0(paid) + ' of ' + FmtFx0(due) + 'c.');
    end
    else if i = w^.Core.PlayerId then
      summary.PlayerNotes.Add(PS('TRIBUTE PAID: Sent ') + FmtFx0(paid) + ' ' +
                              NationCurrency(TNationId(i)) + PS(' to ') + NationShort(ov) + '.');
  end;

  { 6. Tick truces & alliance strain }
  if @opts.SeasonTick <> nil then opts.SeasonTick(3, 'Temples, Laws & Reckoning...');
  for i := 0 to NATION_COUNT - 2 do
    for j := i + 1 to NATION_COUNT - 1 do
    begin
      if w^.Core.Truces[i, j] > 0 then
        w^.SetTruce(TNationId(i), TNationId(j), w^.Core.Truces[i, j] - 1);
      if w^.Core.AllianceStrain[i, j] > 0 then
        w^.SetAllyStrain(TNationId(i), TNationId(j), w^.Core.AllianceStrain[i, j] - 1);
    end;

  { 7. Reset turn actions & advance year }
  w^.Core.TurnActions := [];
  w^.Core.GiftsSent := [];
  Inc(w^.Core.Year);
  NormalizeWorld(w);

  { 8. Check victory / defeat / end of chronicle }
  p := w^.Nations[w^.Core.PlayerId];
  aliveCnt := 0;
  for i := 0 to NATION_COUNT - 1 do
    if (w^.Nations[i] <> nil) and w^.Nations[i]^.IsAlive then Inc(aliveCnt);
  if (not p^.IsAlive) or (aliveCnt <= 1) or
     ((not w^.Core.EndlessMode) and (w^.Core.Year > w^.Core.MaxYears)) then
    w^.Core.GameOver := True;
end;

end.
