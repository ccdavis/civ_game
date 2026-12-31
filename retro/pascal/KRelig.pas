{$I KDefs.inc}
unit KRelig;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KModels;

function FaithWords(rel: TReligionId): string;
function ThePriesthood(const name: string): string;
function FormatFaithSummary(const t: TTempleState): string;

procedure SpreadFaith(actor, target: PNation; var rng: TRNG; var gained: TFixed; var faithName: string);
procedure StrikeTemples(w: PWorld; actor, target: PNation; var rng: TRNG; var priests: Word; var loot: TFixed);
procedure FaithFollowing(host, other: PNation; var share: TFixed; var faith: TReligionId);
function FifthColumnChance(atk, dfn: PNation): TFixed;
procedure FifthColumn(w: PWorld; atk, dfn: PNation; var defRegs: TTroops; var rng: TRNG;
                      var wallFactor: TFixed; var note: string);
procedure ReligiousStrife(n: PNation; var loss: TFixed; var worstFaith: TReligionId);

function ReligiousBattleMoraleBonus(n, enemy: PNation): TFixed;
procedure ReligiousTechModifier(n: PNation; focus: TTechFocus; var mult: TFixed; var note: string);

procedure RunAnnualReligion(n: PNation; w: PWorld; var rng: TRNG;
                            weather: TWeatherKind; weatherMult: TFixed; var notes: TNoteList);
procedure CheckConquestUrgeFulfilled(w: PWorld; conq, dfn: PNation; var note: string);
procedure RunAIReligionPolicy(n: PNation; w: PWorld; var rng: TRNG);

function SetReligiousPolicy(n: PNation; pol: TReligPolicy; var msg: string): Boolean;
function DonateToTemples(n: PNation; w: PWorld; var msg: string): Boolean;
function TempleProjectCost(n: PNation; w: PWorld; var impTimber: Boolean): TFixed;
function SponsorTempleProject(n: PNation; w: PWorld; var msg: string): Boolean;
function HoldSacredRites(n: PNation; w: PWorld; var msg: string): Boolean;
function MissionaryEffort(n: PNation; w: PWorld; var rng: TRNG; var msg: string): Boolean;
function AnswerRelRequest(n: PNation; w: PWorld; accept: Boolean; var msg: string): Boolean;
function AdoptStateReligion(n: PNation; w: PWorld; newRel: TReligionId; var msg: string): Boolean;

implementation

function FaithWords(rel: TReligionId): string;
begin
  if (rel = REL_FLAME) or (rel = REL_SOLYMIC) then FaithWords := 'the ' + RelShort(rel)
  else FaithWords := RelShort(rel);
end;

function ThePriesthood(const name: string): string;
begin
  if LowerStr(Copy(name, 1, 4)) = 'the ' then ThePriesthood := name
  else ThePriesthood := 'the ' + name;
end;

function FormatFaithSummary(const t: TTempleState): string;
var
  ord: array[TRelIdx] of TReligionId;
  cnt, i, j: Integer;
  pct: LongInt;
  tmp: TReligionId;
  res: string;
begin
  cnt := 0;
  for i := 0 to RELIGION_COUNT - 1 do
    if t.FaithShares[i] >= 10 then begin ord[cnt] := TReligionId(i); Inc(cnt); end;
  for i := 0 to cnt - 2 do
    for j := i + 1 to cnt - 1 do
      if t.FaithShares[ord[j]] > t.FaithShares[ord[i]] then
      begin tmp := ord[i]; ord[i] := ord[j]; ord[j] := tmp; end;
  res := '';
  for i := 0 to cnt - 1 do
  begin
    pct := FxRound(FxMulI(t.FaithShares[ord[i]], 100));
    if pct <= 0 then Continue;
    if Length(res) > 0 then res := res + ', ';
    res := res + RelShort(ord[i]) + ' ' + FmtInt(pct) + '%';
  end;
  FormatFaithSummary := res;
end;

procedure SpreadFaith(actor, target: PNation; var rng: TRNG; var gained: TFixed; var faithName: string);
var
  faith: TReligionId;
  sway, delta, have, room: TFixed;
begin
  faith := actor^.Religion.StateRel;
  sway := FxDivI(target^.Religion.Influence, 100);
  delta := FxMul(FxPM(25) + FxMulFrac(RelSpecs[faith].ConvPower, 35, 1000),
                 FX_ONE - FxMulFrac(sway, 55, 100));
  delta := FxMul(delta, rng.UniformFx(FxPct(80), FxPct(120)));
  if rfIntolerant in RelSpecs[target^.Religion.StateRel].Flags then
    delta := FxMulFrac(delta, 75, 100);
  have := target^.Religion.FaithShares[faith];
  delta := FxMul(delta, FxMax(0, FX_ONE - FxDiv(have, FX_MAX_MISSION_SHARE)));
  room := FxMax(0, FX_MAX_MISSION_SHARE - have);
  gained := ConvertFaithToward(target^.Religion, faith, FxMin(delta, room));
  target^.Religion.Satisfaction := FxClamp(target^.Religion.Satisfaction - (FxI(2) + FxMulI(sway, 6)), 0, FxI(100));
  target^.Stability := FxClamp(target^.Stability - FX_ONE, 0, FxI(100));
  faithName := FaithWords(faith);
end;

procedure StrikeTemples(w: PWorld; actor, target: PNation; var rng: TRNG; var priests: Word; var loot: TFixed);
var
  sway: TFixed;
begin
  sway := FxDivI(target^.Religion.Influence, 100);
  target^.Religion.Network := FxClamp(target^.Religion.Network - rng.UniformFx(FxI(6), FxI(12)), FxI(5), FxI(100));
  loot := FxRound1(FxMin(FxI(60), target^.Religion.Wealth shr 2));
  Dec(target^.Religion.Wealth, loot);
  Inc(actor^.Treasury, loot);
  priests := Word(rng.Range(2, 5));
  CapturePriests(w, actor^.Id, target^.Id, priests);
  target^.Religion.Satisfaction := FxClamp(target^.Religion.Satisfaction - FxI(6 + priests), 0, FxI(100));
  target^.Religion.Influence := FxClamp(target^.Religion.Influence - FxI(2), FxI(5), FxI(100));
  target^.Stability := FxClamp(target^.Stability - (FxI(3) + FxMulI(sway, 7)), 0, FxI(100));
end;

procedure FaithFollowing(host, other: PNation; var share: TFixed; var faith: TReligionId);
begin
  faith := other^.Religion.StateRel;
  if faith = host^.Religion.StateRel then begin share := 0; Exit; end;
  share := host^.Religion.FaithShares[faith];
  if RelShareParent(faith, host^.Religion.StateRel) then share := FxMulFrac(share, 40, 100);
end;

function FifthColumnChance(atk, dfn: PNation): TFixed;
var
  share: TFixed;
  faith: TReligionId;
begin
  FaithFollowing(dfn, atk, share, faith);
  if share < FxPct(8) then FifthColumnChance := 0
  else FifthColumnChance := FxClamp(FxMul(share shl 1, RelSpecs[faith].Zeal), 0, FxPct(55));
end;

procedure FifthColumn(w: PWorld; atk, dfn: PNation; var defRegs: TTroops; var rng: TRNG;
                      var wallFactor: TFixed; var note: string);
var
  chance, dmg, share, driven: TFixed;
  faith: TReligionId;
  act, lost: LongInt;
  who: string;
begin
  wallFactor := FX_ONE; note := '';
  chance := FifthColumnChance(atk, dfn);
  if (chance <= 0) or (rng.Fx01 >= chance) then Exit;
  faith := atk^.Religion.StateRel;
  who := PS('Followers of ') + FaithWords(faith) + PS(' inside ') + NationShort(dfn^.Id);
  act := rng.Range(1, 3);
  if (act = 2) and (defRegs <= 0) then act := 1;
  if act = 1 then
  begin
    wallFactor := FX_ONE - rng.UniformFx(FxPct(60), FxPct(120));
    note := PS('FIFTH COLUMN! ') + who + PS(' threw open a postern gate to ') +
            NationShort(atk^.Id) + PS('''s host!');
  end
  else if act = 2 then
  begin
    lost := MinL(defRegs, MaxL(100, FxRound(FxMul(FxI(defRegs), rng.UniformFx(FxPct(4), FxPct(8))))));
    Dec(defRegs, lost);
    dfn^.StandingTroops := MaxL(0, dfn^.StandingTroops - lost);
    RemoveTroopsProp(dfn, lost);
    NoteHomeLosses(w, dfn^.Id, lost, 0);
    dfn^.ArmyTraining := FxClamp(dfn^.ArmyTraining - FxI(2), FxI(20), FxI(100));
    wallFactor := FxPct(70);
    note := PS('FIFTH COLUMN! ') + who + PS(' fired the barracks, costing ') + FmtComma(lost) + PS(' soldiers.');
  end
  else
  begin
    dmg := rng.UniformFx(FxI(8), FxI(15));
    dfn^.Fortifications := FxClamp(dfn^.Fortifications - dmg, FxI(10), FxI(100));
    wallFactor := FxPct(70);
    note := PS('FIFTH COLUMN! ') + who + PS(' sapped a curtain wall from within!');
  end;
  share := dfn^.Religion.FaithShares[faith];
  driven := FxMul(share, rng.UniformFx(FxPct(15), FxPct(30)));
  dfn^.Religion.FaithShares[faith] := FxMax(0, share - driven);
  Inc(dfn^.Religion.FaithShares[dfn^.Religion.StateRel], driven);
  NormalizeFaithShares(dfn^.Religion);
  dfn^.Stability := FxClamp(dfn^.Stability - rng.UniformFx(FxI(2), FxI(4)), 0, FxI(100));
  dfn^.AssimUnrest := FxClamp(dfn^.AssimUnrest + FxPct(150), 0, FxI(25));
end;

procedure ReligiousStrife(n: PNation; var loss: TFixed; var worstFaith: TReligionId);
var
  i: TRelIdx;
  stParent: Byte;
  share, part, worst: TFixed;
begin
  loss := 0; worstFaith := REL_NONE;
  stParent := RelSpecs[n^.Religion.StateRel].ParentId;
  worst := 0;
  for i := 0 to RELIGION_COUNT - 1 do
  begin
    if (i = n^.Religion.StateRel) or (RelSpecs[i].ParentId = stParent) then Continue;
    share := n^.Religion.FaithShares[i];
    if share <= FxPct(10) then Continue;
    part := FxMulI(FxMul(share - FxPct(10), RelSpecs[i].Zeal), 10);
    Inc(loss, part);
    if (part > worst) and (share >= FX_STRIFE_SHARE) and (RelSpecs[i].Zeal >= FX_HALF) then
    begin worst := part; worstFaith := i; end;
  end;
  loss := FxMin(FxPct(350), loss);
end;

function ReligiousBattleMoraleBonus(n, enemy: PNation): TFixed;
var
  rel: TRelSpec;
  weight, sat, delta: TFixed;
begin
  if n = nil then begin ReligiousBattleMoraleBonus := 0; Exit; end;
  rel := RelSpecs[n^.Religion.StateRel];
  weight := FxMul(FxDivI(n^.Religion.Influence, 100), rel.BattleFervor);
  if weight <= 20 then begin ReligiousBattleMoraleBonus := 0; Exit; end;
  sat := n^.Religion.Satisfaction;
  delta := 0;
  if sat >= FxI(55) then
  begin
    delta := FxMul(FxMulFrac(sat - FxI(50), 8, 50), weight);
    if tfRitesHeld in n^.Religion.Flags then Inc(delta, FxMul(FxPct(350), weight));
    if (enemy <> nil) and (rfIntolerant in rel.Flags) and
       (not RelShareParent(n^.Religion.StateRel, enemy^.Religion.StateRel)) then
      Inc(delta, FxMul(FxPct(250), weight));
  end
  else if sat < FxI(35) then
    delta := -FxMul(FxMulFrac(FxI(35) - sat, 9, 35), weight);
  ReligiousBattleMoraleBonus := FxClamp(delta, -FxI(8), FxI(10));
end;

procedure ReligiousTechModifier(n: PNation; focus: TTechFocus; var mult: TFixed; var note: string);
var
  rel: TRelSpec;
  inf, sat, drag, bonus: TFixed;
begin
  mult := FX_ONE; note := '';
  if n = nil then Exit;
  rel := RelSpecs[n^.Religion.StateRel];
  inf := FxDivI(n^.Religion.Influence, 100);
  sat := n^.Religion.Satisfaction;
  case rel.ScholarRel of
    srUnified:
      if focus in [tfPhilosophy, tfAgronomy] then
      begin
        if sat >= FxI(60) then
        begin
          bonus := FxPct(10) + FxMul(FxMulFrac(sat - FxI(60), 18, 4000), inf);
          mult := FX_ONE + bonus;
        end
        else if sat < FxI(35) then
        begin
          mult := FxMax(FxPct(78), FX_ONE - FxMulFrac(inf, 22, 100));
          note := PS('Discontent among ') + n^.Religion.PriesthoodName + PS(' slowed temple scholarship.');
        end;
      end;
    srConflict:
      if (focus = tfPhilosophy) and (rfOpposesMed in rel.Flags) and (n^.Religion.Influence >= FxI(48)) then
      begin
        drag := FxPct(18) + FxMulFrac(inf - FxPct(48), 40, 100);
        if sat < FxI(50) then Inc(drag, FxPct(8));
        if n^.Religion.Policy = rpRestrain then drag := FxMulFrac(drag, 45, 100);
        drag := FxClamp(drag, FxPct(8), FxPct(40));
        mult := FX_ONE - drag;
        note := PS('Priest-scholar friction: ') + ThePriesthood(n^.Religion.PriesthoodName) +
                PS(' opposed secular medicine (-') + FmtFx0(FxMulI(drag, 100)) + PS('% speed).');
      end;
    srTraditionalist:
      if (focus = tfPhilosophy) and (n^.Religion.Influence >= FxI(55)) then
        mult := FX_ONE - FxClamp(FxDivI(inf, 10), FxPct(5), FxPct(14));
  end;
end;

procedure GeneratePriesthoodRequest(n: PNation; w: PWorld; var rng: TRNG);
var
  rel: TRelSpec;
  i: TNationIdx;
  foe: TNationId;
begin
  if (tfHasPending in n^.Religion.Flags) or (n^.Religion.Influence < FxI(40)) or
     (rng.Fx01 > FxPct(28)) then Exit;
  rel := RelSpecs[n^.Religion.StateRel];
  FillChar(n^.Religion.Pending, SizeOf(n^.Religion.Pending), 0);
  n^.Religion.Pending.TargetNat := NAT_NONE;
  n^.Religion.Pending.YearsLeft := 3;

  if (rfUrgesConquest in rel.Flags) and (rng.Fx01 < FxPct(35)) then
  begin
    foe := NAT_NONE;
    for i := 0 to NATION_COUNT - 1 do
      if (i <> n^.Id) and w^.Nations[i]^.IsAlive and
         (not RelShareParent(n^.Religion.StateRel, w^.Nations[i]^.Religion.StateRel)) and
         IsDirectNeighbor(n^.Id, i) then
      begin foe := i; Break; end;
    if foe <> NAT_NONE then
    begin
      n^.Religion.Pending.Kind := rrConquest;
      n^.Religion.Pending.TargetNat := foe;
      n^.Religion.Pending.Title := PS('Sacred Call to Arms');
      n^.Religion.Pending.Desc := ThePriesthood(n^.Religion.PriesthoodName) +
        PS(' urges a campaign against ') + NationShort(foe) + PS(' to raise new shrines.');
      Include(n^.Religion.Flags, tfHasPending);
      Exit;
    end;
  end;

  if rng.Fx01 < FX_HALF then
  begin
    n^.Religion.Pending.Kind := rrTempleBuild;
    n^.Religion.Pending.CoinCost := FxI(65);
    n^.Religion.Pending.TimberCost := FxI(2);
    n^.Religion.Pending.Title := PS('Endow a Great Sanctuary');
    n^.Religion.Pending.Desc := ThePriesthood(n^.Religion.PriesthoodName) +
      PS(' asks 65 coin and timber to raise a new sanctuary (+12 Sat, +4 Network).');
  end
  else
  begin
    n^.Religion.Pending.Kind := rrSacredRites;
    n^.Religion.Pending.CoinCost := FxI(35);
    n^.Religion.Pending.Title := PS('Proclaim Public Sacred Rites');
    n^.Religion.Pending.Desc := ThePriesthood(n^.Religion.PriesthoodName) +
      PS(' requests 35 coin for solemn rites of propitiation (+10 Sat, +2 Stability).');
  end;
  Include(n^.Religion.Flags, tfHasPending);
end;

procedure RunAnnualReligion(n: PNation; w: PWorld; var rng: TRNG;
                            weather: TWeatherKind; weatherMult: TFixed; var notes: TNoteList);
var
  rel: TRelSpec;
  faithful, medLoss, offerings, upkeep, charity, reliefG: TFixed;
  pCost, stabLoss, convRate, strifeLoss: TFixed;
  worstFaith: TReligionId;
  isPlayer: Boolean;
begin
  if not n^.IsAlive then Exit;
  isPlayer := (n^.Id = w^.Core.PlayerId);
  NormalizeReligion(n^.Id, n^.Religion);
  rel := RelSpecs[n^.Religion.StateRel];

  faithful := FxMul(n^.TotalPop, n^.StateFaithShare);
  medLoss := FX_ONE;
  if (rfOpposesMed in rel.Flags) and (n^.Tech.Philosophy > 0) then
    medLoss := FxMax(FxPct(55), FX_ONE - FxPct(LongInt(n^.Tech.Philosophy) * 9));
  offerings := FxMul(FxMulFrac(faithful, 16, 1000), rel.DonationRate);
  offerings := FxMul(offerings, FxPct(45) + FxMulFrac(n^.Religion.Influence, 55, 10000));
  offerings := FxMul(offerings, FxPct(65) + FxMulFrac(n^.Stability, 35, 10000));
  offerings := FxMul(offerings, medLoss);
  if (weatherMult < FxPct(85)) and (rel.SeasonalBelief >= FX_HALF) then
    offerings := FxMulFrac(offerings, 118, 100);
  n^.Religion.LastOfferings := FxRound1(offerings);
  Inc(n^.Religion.Wealth, offerings);

  if (n^.Religion.Wealth >= FxI(85)) and (n^.Religion.Network < FxI(96)) then
  begin
    Dec(n^.Religion.Wealth, FxI(60));
    n^.Religion.Network := FxClamp(n^.Religion.Network + FxPct(350), FxI(5), FxI(100));
    n^.Religion.Influence := FxClamp(n^.Religion.Influence + FxPct(120), FxI(5), FxI(100));
    n^.Greer.Capital := FxClamp(n^.Greer.Capital + FX_HALF, FxI(12), FxI(160));
    SyncWorks(n^.Id, n^.Greer);
    if isPlayer then
      notes.Add(PS('Temple works: ') + ThePriesthood(n^.Religion.PriesthoodName) +
        PS(' enlarged local sanctuaries from offerings (Network ') + FmtFx0(n^.Religion.Network) + ').');
  end;

  upkeep := FxMulFrac(n^.Religion.Network, 16, 100);
  n^.Religion.Wealth := FxMax(0, n^.Religion.Wealth - upkeep);
  if n^.Religion.Wealth >= FxI(180) then
  begin
    charity := FxMulFrac(n^.Religion.Wealth - FxI(120), 22, 100);
    n^.Religion.Wealth := FxMax(0, n^.Religion.Wealth - charity);
    if n^.Religion.Satisfaction >= FxI(55) then
    begin
      n^.Stability := FxClamp(n^.Stability + FxPct(150), 0, FxI(100));
      n^.Prestige := FxClamp(n^.Prestige + FxPct(80), 0, FxI(100));
      if (n^.GrainStores < FxI(40)) and (charity >= FxI(25)) then
      begin
        reliefG := FxMin(FxI(18), FxMulFrac(charity, 35, 100));
        Inc(n^.GrainStores, reliefG);
        if isPlayer then
          notes.Add(PS('Temple alms: ') + ThePriesthood(n^.Religion.PriesthoodName) +
            PS(' distributed ') + FmtFx0(reliefG) + PS('k relief grain (+1.5 Stability).'));
      end;
    end;
  end;

  case n^.Religion.Policy of
    rpPatronize: begin
      pCost := n^.PatronizeCost;
      if n^.Treasury >= pCost then
      begin
        Dec(n^.Treasury, pCost);
        Inc(n^.Religion.Wealth, FxMulFrac(pCost, 80, 100));
        n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxPct(350), 0, FxI(100));
        n^.Religion.Influence := FxClamp(n^.Religion.Influence + FxPct(80), FxI(5), FxI(100));
      end
      else
        n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction - FxPct(250), 0, FxI(100));
    end;
    rpRestrain: begin
      n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction - FxPct(450), 0, FxI(100));
      n^.Religion.Influence := FxClamp(n^.Religion.Influence - FxPct(160), FxI(5), FxI(100));
    end;
    rpBalanced:
      n^.Religion.Satisfaction := FxClamp(
        n^.Religion.Satisfaction + FxMulFrac(FxI(62) - n^.Religion.Satisfaction, 6, 100), 0, FxI(100));
  end;

  if (rfOpposesMed in rel.Flags) and (n^.Tech.Focus = tfPhilosophy) and
     (n^.Policy.TechPatronage = patGenerous) and (n^.Religion.Influence >= FxI(50)) then
  begin
    n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction - FxPct(350), 0, FxI(100));
    if isPlayer then
      notes.Add(PS('Temple healers protested generous funding for secular physicians (-3.5 Priest Sat).'));
  end;

  if (rel.SeasonalBelief >= FxPct(45)) and (n^.Religion.Influence >= FxI(35)) then
  begin
    if weatherMult >= FxPct(110) then
    begin
      n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxMul(FxPct(250), rel.SeasonalBelief), 0, FxI(100));
      n^.Stability := FxClamp(n^.Stability + FxMul(FxPct(150), rel.SeasonalBelief), 0, FxI(100));
    end
    else if weatherMult <= FxPct(80) then
    begin
      if tfRitesHeld in n^.Religion.Flags then
      begin
        if isPlayer then
          notes.Add(PS('Amid ') + WeatherName(weather) + PS(', Sacred Rites steadied the faithful against panic.'));
      end
      else
      begin
        stabLoss := FxMul(FxMul(FxPct(250), rel.SeasonalBelief), FxDivI(n^.Religion.Influence, 100));
        n^.Stability := FxClamp(n^.Stability - stabLoss, 0, FxI(100));
        n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction - (rel.SeasonalBelief shl 1), 0, FxI(100));
        if isPlayer and (stabLoss >= FX_ONE) then
          notes.Add(PS('Ill omens amid ') + WeatherName(weather) + PS(' shook devout citizens (-') +
            FmtFx1(stabLoss) + PS(' Stability).'));
      end;
    end;
  end;

  convRate := FxMul(FxMulFrac(rel.ConvPower, 4, 1000), FX_HALF + FxDivI(n^.Religion.Network, 200));
  if n^.Religion.Policy = rpPatronize then convRate := FxMulFrac(convRate, 135, 100)
  else if n^.Religion.Policy = rpRestrain then convRate := convRate shr 1;
  ConvertFaithToward(n^.Religion, n^.Religion.StateRel, convRate);

  ReligiousStrife(n, strifeLoss, worstFaith);
  if strifeLoss > 50 then
  begin
    n^.Stability := FxClamp(n^.Stability - strifeLoss, 0, FxI(100));
    if isPlayer and (worstFaith <> REL_NONE) then
      notes.Add(PS('Religious strife: zealous followers of ') + FaithWords(worstFaith) +
        PS(' clashed in the streets (-') + FmtFx1(strifeLoss) + PS(' Stability).'));
  end;

  if n^.Religion.Satisfaction < FxI(30) then
  begin
    stabLoss := FxMul(FxMulFrac(FxI(30) - n^.Religion.Satisfaction, 35, 300), FxDivI(n^.Religion.Influence, 100));
    n^.Stability := FxClamp(n^.Stability - stabLoss, 0, FxI(100));
    if isPlayer and (stabLoss >= FX_ONE) then
      notes.Add(PS('Denunciations from ') + ThePriesthood(n^.Religion.PriesthoodName) +
        PS(' unsettled the realm (-') + FmtFx1(stabLoss) + PS(' Stability).'));
  end
  else if n^.Religion.Satisfaction >= FxI(78) then
    n^.Stability := FxClamp(n^.Stability + FxMulFrac(n^.Religion.Influence, 8, 1000), 0, FxI(100));

  if tfHasPending in n^.Religion.Flags then
  begin
    if n^.Religion.Pending.YearsLeft > 1 then Dec(n^.Religion.Pending.YearsLeft)
    else
    begin
      if isPlayer and n^.Religion.Pending.Accepted and (n^.Religion.Pending.Kind = rrConquest) then
        notes.Add(ThePriesthood(n^.Religion.PriesthoodName) + PS(' rebuked our unfulfilled vow against ') +
                  NationShort(n^.Religion.Pending.TargetNat) + PS(' (-5 Priest Sat).'));
      Exclude(n^.Religion.Flags, tfHasPending);
      n^.Religion.Pending.Accepted := False;
      n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction - FxI(5), 0, FxI(100));
    end;
  end
  else if isPlayer then
    GeneratePriesthoodRequest(n, w, rng);

  Exclude(n^.Religion.Flags, tfRitesHeld);
end;

procedure CheckConquestUrgeFulfilled(w: PWorld; conq, dfn: PNation; var note: string);
begin
  note := '';
  if (conq = nil) or (dfn = nil) then Exit;
  if (tfHasPending in conq^.Religion.Flags) and (conq^.Religion.Pending.Kind = rrConquest) and
     (conq^.Religion.Pending.TargetNat = dfn^.Id) then
  begin
    Exclude(conq^.Religion.Flags, tfHasPending);
    conq^.Religion.Satisfaction := FxClamp(conq^.Religion.Satisfaction + FxI(15), 0, FxI(100));
    conq^.Prestige := FxClamp(conq^.Prestige + FxI(2), 0, FxI(100));
    note := ThePriesthood(conq^.Religion.PriesthoodName) + PS(' celebrated the victory over ') +
            NationShort(dfn^.Id) + PS(' (+15 Priest Sat, +2 Prestige).');
  end;
end;

procedure RunAIReligionPolicy(n: PNation; w: PWorld; var rng: TRNG);
begin
  if not n^.IsAlive then Exit;
  if (n^.Religion.Satisfaction < FxI(45)) and (n^.Treasury > FxI(120)) then
    n^.Religion.Policy := rpPatronize
  else if (n^.Treasury < FxI(40)) and (n^.Religion.Policy = rpPatronize) then
    n^.Religion.Policy := rpBalanced
  else if (n^.Religion.Influence > FxI(85)) and (n^.Tech.Focus = tfPhilosophy) and
          (rfOpposesMed in RelSpecs[n^.Religion.StateRel].Flags) then
    n^.Religion.Policy := rpRestrain;
  if (n^.Religion.Satisfaction < FxI(38)) and (n^.Treasury > FxI(90)) and (rng.Fx01 < FxPct(35)) then
  begin
    Dec(n^.Treasury, FxI(35));
    n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(10), 0, FxI(100));
    Include(n^.Religion.Flags, tfRitesHeld);
  end;
end;

function SetReligiousPolicy(n: PNation; pol: TReligPolicy; var msg: string): Boolean;
begin
  n^.Religion.Policy := pol;
  msg := PS('Religious policy set to ') + ReligPolName(pol) + '.';
  SetReligiousPolicy := True;
end;

function CheckRelAction(w: PWorld; n: PNation; act: TTurnAction; cost: TFixed;
                        const doneMsg: string; var msg: string): Boolean;
begin
  if act in w^.Core.TurnActions then
  begin msg := doneMsg; CheckRelAction := False; Exit; end;
  if n^.Treasury < cost then
  begin
    msg := PS('Need ') + FmtFx0(cost) + ' ' + NationCurrency(n^.Id) + '.';
    CheckRelAction := False; Exit;
  end;
  Dec(n^.Treasury, cost);
  Include(w^.Core.TurnActions, act);
  CheckRelAction := True;
end;

function DonateToTemples(n: PNation; w: PWorld; var msg: string): Boolean;
begin
  if not CheckRelAction(w, n, taDonate, FxI(40), PS('Already made a royal temple offering this year.'), msg) then
  begin DonateToTemples := False; Exit; end;
  Inc(n^.Religion.Wealth, FxI(35));
  n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(10), 0, FxI(100));
  n^.Religion.Influence := FxClamp(n^.Religion.Influence + FxI(2), FxI(5), FxI(100));
  n^.Prestige := FxClamp(n^.Prestige + FX_ONE, 0, FxI(100));
  msg := PS('Gave 40 coin to the temples (priests +10).');
  DonateToTemples := True;
end;

function TempleProjectCost(n: PNation; w: PWorld; var impTimber: Boolean): TFixed;
var
  i: TNationIdx;
  hasT: Boolean;
begin
  impTimber := False;
  if n^.Greer.Forests >= FxI(17) then
  begin
    TempleProjectCost := FxI(85);
    Exit;
  end;
  impTimber := True;
  hasT := False;
  if w <> nil then
    for i := 0 to NATION_COUNT - 1 do
      if (i in w^.Core.TradePacts[n^.Id]) and (w^.Nations[i] <> nil) and
         w^.Nations[i]^.IsAlive and (w^.Nations[i]^.Greer.Forests >= FxI(80)) then
        hasT := True;
  if hasT then TempleProjectCost := FxI(99)
  else TempleProjectCost := FxI(115);
end;

function SponsorTempleProject(n: PNation; w: PWorld; var msg: string): Boolean;
var
  cost: TFixed;
  impT: Boolean;
begin
  cost := TempleProjectCost(n, w, impT);
  if not CheckRelAction(w, n, taTempleProj, cost, PS('Already sponsored a great temple this year.'), msg) then
  begin SponsorTempleProject := False; Exit; end;
  if not impT then n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - FxI(2));
  if n^.Religion.GreatTemples < 250 then Inc(n^.Religion.GreatTemples);
  n^.Religion.Network := FxClamp(n^.Religion.Network + FxI(7), FxI(5), FxI(100));
  n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(14), 0, FxI(100));
  n^.Religion.Influence := FxClamp(n^.Religion.Influence + FxPct(350), FxI(5), FxI(100));
  n^.Prestige := FxClamp(n^.Prestige + FxPct(250), 0, FxI(100));
  n^.Stability := FxClamp(n^.Stability + FxPct(250), 0, FxI(100));
  if impT then
    msg := PS('Raised a Great Temple (-') + FmtFx0(cost) + PS('c, timber imported; +7 Net, +14 Sat).')
  else
    msg := PS('Raised a Great Temple (-85c, -2 timber; +7 Net, +14 Sat, +2.5 Prest).');
  SponsorTempleProject := True;
end;

function HoldSacredRites(n: PNation; w: PWorld; var msg: string): Boolean;
begin
  if not CheckRelAction(w, n, taRites, FxI(30), PS('Sacred rites already held this year.'), msg) then
  begin HoldSacredRites := False; Exit; end;
  Include(n^.Religion.Flags, tfRitesHeld);
  n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(8), 0, FxI(100));
  n^.Stability := FxClamp(n^.Stability + FxI(2), 0, FxI(100));
  msg := PS('Rites held (-30 coin, priests +8, stability +2).');
  HoldSacredRites := True;
end;

function MissionaryEffort(n: PNation; w: PWorld; var rng: TRNG; var msg: string): Boolean;
var
  shifted: TFixed;
begin
  if n^.StateFaithShare >= FxPct(98) then
  begin
    msg := PS('The realm is already united in our state faith.');
    MissionaryEffort := False; Exit;
  end;
  if not CheckRelAction(w, n, taMission, FX_HOME_MISSION_COST,
                        PS('Domestic missionary effort already conducted this year.'), msg) then
  begin MissionaryEffort := False; Exit; end;
  shifted := ConvertFaithToward(n^.Religion, n^.Religion.StateRel,
               FxMul(rng.UniformFx(FxPct(3), FxPct(6)),
                     FxPct(60) + FxMulFrac(RelSpecs[n^.Religion.StateRel].ConvPower, 60, 100)));
  if rfIntolerant in RelSpecs[n^.Religion.StateRel].Flags then
    n^.Stability := FxClamp(n^.Stability - FxPct(150), 0, FxI(100));
  n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(6), 0, FxI(100));
  msg := PS('Preachers won ') + FmtFx1(FxMulI(shifted, 100)) + PS('% more to our faith.');
  MissionaryEffort := True;
end;

function AnswerRelRequest(n: PNation; w: PWorld; accept: Boolean; var msg: string): Boolean;
begin
  if not (tfHasPending in n^.Religion.Flags) then
  begin msg := PS('No pending priesthood petition.'); AnswerRelRequest := False; Exit; end;
  if n^.Religion.Pending.Accepted then
  begin
    msg := PS('Already sworn to answer this call (') +
           Pluralize(n^.Religion.Pending.YearsLeft, 'year left).', 'years left).');
    AnswerRelRequest := False; Exit;
  end;
  if not accept then
  begin
    Exclude(n^.Religion.Flags, tfHasPending);
    n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction - FxI(8), 0, FxI(100));
    msg := PS('Petition refused (priests -8).');
    AnswerRelRequest := True; Exit;
  end;
  if n^.Religion.Pending.CoinCost > 0 then
  begin
    if n^.Treasury < n^.Religion.Pending.CoinCost then
    begin
      msg := PS('Treasury lacks ') + FmtFx0(n^.Religion.Pending.CoinCost) + ' ' + NationCurrency(n^.Id) + '.';
      AnswerRelRequest := False; Exit;
    end;
    Dec(n^.Treasury, n^.Religion.Pending.CoinCost);
  end;
  if n^.Religion.Pending.TimberCost > 0 then
    n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - n^.Religion.Pending.TimberCost);
  case n^.Religion.Pending.Kind of
    rrTempleBuild: begin
      n^.Religion.Network := FxClamp(n^.Religion.Network + FxI(4), FxI(5), FxI(100));
      n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(12), 0, FxI(100));
      Exclude(n^.Religion.Flags, tfHasPending);
      msg := PS('Endowed the requested sanctuary (+12 Priest Sat, +4 Network).');
    end;
    rrSacredRites: begin
      Include(n^.Religion.Flags, tfRitesHeld);
      n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(10), 0, FxI(100));
      n^.Stability := FxClamp(n^.Stability + FxI(2), 0, FxI(100));
      Exclude(n^.Religion.Flags, tfHasPending);
      msg := PS('Proclaimed the requested Sacred Rites (+10 Priest Sat, +2 Stability).');
    end;
    rrConquest: begin
      n^.Religion.Pending.Accepted := True;
      n^.Religion.Satisfaction := FxClamp(n^.Religion.Satisfaction + FxI(6), 0, FxI(100));
      msg := PS('Pledged to answer the priesthood''s call against ') +
             NationShort(n^.Religion.Pending.TargetNat) + '.';
    end;
  else
    Exclude(n^.Religion.Flags, tfHasPending);
    msg := PS('Petition fulfilled.');
  end;
  AnswerRelRequest := True;
end;

function AdoptStateReligion(n: PNation; w: PWorld; newRel: TReligionId; var msg: string): Boolean;
begin
  if (newRel < 0) or (newRel >= RELIGION_COUNT) or (newRel = n^.Religion.StateRel) then
  begin msg := PS('Choose a different religion to adopt.'); AdoptStateReligion := False; Exit; end;
  if n^.Religion.FaithShares[newRel] < FxPct(15) then
  begin msg := PS('At least 15% of the realm must follow a faith before adopting it.'); AdoptStateReligion := False; Exit; end;
  n^.Religion.StateRel := newRel;
  n^.Religion.PriesthoodName := RelPriesthood(newRel);
  n^.Religion.Satisfaction := FxI(65);
  n^.Religion.Influence := FxClamp(FxMulFrac(n^.Religion.Influence, 75, 100), FxI(15), FxI(80));
  Exclude(n^.Religion.Flags, tfHasPending);
  n^.Stability := FxClamp(n^.Stability - FxI(12), FxI(5), FxI(100));
  w^.AddChronicle('Year ' + FmtInt(w^.Core.Year) + ': ' + NationShort(n^.Id) +
                  PS(' adopted ') + RelName(newRel) + PS(' as its state faith!'));
  msg := PS('Adopted ') + RelName(newRel) + PS(' as the state faith (-12 Stability).');
  AdoptStateReligion := True;
end;

end.
