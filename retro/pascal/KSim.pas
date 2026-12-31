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
begin
  summary.Init(w^.Core.Year);
  rng.Seed(w^.Core.RNGSeed xor (LongInt(w^.Core.Year) * 31337));
  w^.Core.RNGSeed := rng.NextRaw;

  { 1. Deputy runs spring if ruler is away and CLI didn't already run it }
  if (not opts.DeputyAlreadyRan) and (not w^.Nations[w^.Core.PlayerId]^.RulerInCap) then
    DeputySpring(w, summary.DeputyRep);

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
  ReconcileCampaignForces(w);

  New(pairs);
  New(res);
  pCnt := BuildBattleEvents(w, rng, pairs^, MAX_CAMPAIGNS);
  for k := 0 to pCnt - 1 do
  begin
    if (pairs^[k].Camp = nil) or (not (cfActive in pairs^[k].Camp^.Flags)) then Continue;
    ev := pairs^[k].Ev;
    RefreshBattleEventForces(w, pairs^[k].Camp, pairs^[k].Counter, ev);
    if ev.AtkTroops <= 0 then Continue;

    atk := w^.Nations[ev.Attacker];
    dfn := w^.Nations[ev.Defender];
    if (atk = nil) or (dfn = nil) or (not atk^.IsAlive) or (not dfn^.IsAlive) then Continue;
    pInv := bfPlayerInvolved in ev.Flags;

    { Announce incoming battle to player }
    if pInv and (@opts.BattleAnnounce <> nil) then
      opts.BattleAnnounce(ev, pairs^[k].Camp);

    { Militia call-up for defender }
    if (pairs^[k].Counter = nil) and IsMilitiaEligibleObj(pairs^[k].Camp^.Objective) and
       (not (nfMilitiaRaised in dfn^.Flags)) then
    begin
      EstimateMilitiaCap(dfn, pairs^[k].Camp^.Objective, cap);
      if cap.MaxTroops >= 200 then
      begin
        milWant := 0;
        if (dfn^.Id = w^.Core.PlayerId) and (@opts.MilitiaPrompt <> nil) then
          milWant := opts.MilitiaPrompt(ev, pairs^[k].Camp, cap)
        else if dfn^.Id <> w^.Core.PlayerId then
          milWant := ShouldAIRaiseMilitia(w, dfn, pairs^[k].Camp, ev);
        if milWant >= 200 then
        begin
          if RaiseMilitia(dfn, w, pairs^[k].Camp^.Objective, milWant, mMsg) then
          begin
            if dfn^.Id = w^.Core.PlayerId then summary.BattleNotes.Add(mMsg);
            RefreshBattleEventForces(w, pairs^[k].Camp, pairs^[k].Counter, ev);
          end;
        end;
      end;
    end;

    { Fifth column check }
    if pairs^[k].Counter = nil then
    begin
      FifthColumn(w, atk, dfn, ev.DfnTroops, rng, wallF, fcNote);
      ev.WallsBetrayed := wallF;
      ev.FifthColumn := fcNote;
      if Length(fcNote) > 0 then
      begin
        if pInv and (@opts.BattleAnnounce <> nil) then
          opts.BattleAnnounce(ev, pairs^[k].Camp);
        summary.BattleNotes.Add(fcNote);
      end;
    end;

    { Does ruler ride out to visit battlefield? }
    visits := False;
    if pInv and (not (bfPlayerHere in ev.Flags)) and (bfComplicated in ev.Flags) and
       (@opts.VisitPrompt <> nil) then
      visits := opts.VisitPrompt(ev, pairs^[k].Camp);

    ResolveBattle(w, ev, rng, visits, opts.TacticChooser, opts.PreBattleBrief,
                  opts.RoundReport, res^);
    if pInv and (@opts.BattleAfter <> nil) then
      opts.BattleAfter(res^, bfPlayerIsAtk in ev.Flags);
    if summary.BattleCount < MAX_BATTLE_RES then
    begin
      summary.Battles[summary.BattleCount] := res^;
      Inc(summary.BattleCount);
    end;

    if pairs^[k].Counter <> nil then
      ApplyMeetingOutcome(w, pairs^[k].Camp, pairs^[k].Counter, res^, rng, summary.BattleNotes)
    else
      ApplyBattleAndCampOutcome(w, pairs^[k].Camp, res^, rng, summary.BattleNotes);

    { If player rode out to campaign, ask whether to stay in the field }
    if visits and (bfPlayerIsAtk in ev.Flags) and (pairs^[k].Camp <> nil) and
       (cfActive in pairs^[k].Camp^.Flags) and (not (cfSentHome in pairs^[k].Camp^.Flags)) and
       (@opts.PostVisitStay <> nil) then
    begin
      stay := opts.PostVisitStay(pairs^[k].Camp);
      if stay then
      begin
        p := w^.Nations[w^.Core.PlayerId];
        Exclude(p^.Flags, nfRulerInCapital);
        p^.RulerCampId := pairs^[k].Camp^.Id;
        Include(pairs^[k].Camp^.Flags, cfRulerHere);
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
        Dispose(nd);
      end;
      tmpNotes.Tail := nil; tmpNotes.Count := 0;
    end
    else
      tmpNotes.Clear;
    n^.BattleDeathsK := 0;
  end;
  ClearAnnualTrade(w);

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
