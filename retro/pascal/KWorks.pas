{$I KDefs.inc}
unit KWorks;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KModels, KEcon;

procedure QuoteCommissionWork(n: PNation; w: PWorld; kind: TWorkKind; var q: TWorkQuote);
function CommissionPublicWork(n: PNation; w: PWorld; kind: TWorkKind; var msg: string): Boolean;
procedure QuoteRepairs(n: PNation; w: PWorld; var pts, coin, timber: TFixed);
function PayForRepairs(n: PNation; w: PWorld; var msg: string): Boolean;
function NetworkExtentWord(v: TFixed): string;

implementation

procedure QuoteCommissionWork(n: PNation; w: PWorld; kind: TWorkKind; var q: TWorkQuote);
var
  exG, exC: TFixed;
  hasT, hasO: Boolean;
begin
  FillChar(q, SizeOf(q), 0);
  q.Kind := kind;
  case kind of
    wkRoads: begin
      q.CoinCost := FxI(55); q.TimberCost := FxPct(150); q.Gain := FxPct(450); q.PrestigeGain := FX_HALF;
      q.EffectNote := PS('rural/mining dues flow freely, armies muster faster');
    end;
    wkCanals: begin
      q.CoinCost := FxI(55); q.TimberCost := FxI(2); q.Gain := FxPct(450);
      q.SoilGain := FxPct(250); q.PrestigeGain := FX_HALF;
      q.EffectNote := PS('richer harvests and drought/flood resilience');
    end;
    wkHarbors: begin
      q.CoinCost := FxI(60); q.TimberCost := FxI(2); q.Gain := FxPct(450); q.PrestigeGain := FX_HALF;
      q.EffectNote := PS('harbor commerce thrives and sea grain grows cheaper');
    end;
    wkAqueducts: begin
      q.CoinCost := FxI(95); q.TimberCost := FxPct(250); q.OreCost := FxPct(150);
      q.Gain := FxI(5); q.PrestigeGain := FxPct(120);
      q.EffectNote := PS('clean water guards towns from plague (higher upkeep)');
    end;
  end;
  TradeEndowmentBonuses(n, w, exG, exC, hasT, hasO);
  if n^.Greer.Forests < FxI(14) + q.TimberCost then
  begin
    Include(q.Flags, wfImportedTimber);
    if hasT then Inc(q.CoinCost, FxMulI(q.TimberCost, 7))
    else Inc(q.CoinCost, FxMulI(q.TimberCost, 18));
    q.TimberCost := 0;
  end;
  if (q.OreCost > 0) and (n^.Greer.MineReserves < FxI(5)) then
  begin
    Include(q.Flags, wfImportedOre);
    if hasO then Inc(q.CoinCost, FxI(12)) else Inc(q.CoinCost, FxI(25));
    q.OreCost := 0;
  end;
  q.CostText := FmtFx0(q.CoinCost) + ' coin';
  if q.TimberCost > 0 then q.CostText := q.CostText + ', ' + FmtFx1(q.TimberCost) + ' timber'
  else if wfImportedTimber in q.Flags then q.CostText := q.CostText + ' (timber imported)';
  if q.OreCost > 0 then q.CostText := q.CostText + ', ' + FmtFx1(q.OreCost) + ' ore'
  else if wfImportedOre in q.Flags then q.CostText := q.CostText + ' (ore imported)';
end;

function CommissionPublicWork(n: PNation; w: PWorld; kind: TWorkKind; var msg: string): Boolean;
var
  q: TWorkQuote;
  added: TFixed;
begin
  if (w <> nil) and (n^.Id = w^.Core.PlayerId) and (taWorkComm in w^.Core.TurnActions) then
  begin
    msg := PS('Your master builders have already undertaken a major public work this year.');
    CommissionPublicWork := False; Exit;
  end;
  SyncWorks(n^.Id, n^.Greer);
  QuoteCommissionWork(n, w, kind, q);
  if n^.Treasury < q.CoinCost then
  begin
    msg := PS('Need ') + FmtFx0(q.CoinCost) + ' ' + NationCurrency(n^.Id) + PS(' (have ') + FmtFx0(n^.Treasury) + ').';
    CommissionPublicWork := False; Exit;
  end;
  Dec(n^.Treasury, q.CoinCost);
  if q.TimberCost > 0 then n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - q.TimberCost);
  if q.OreCost > 0 then n^.Greer.MineReserves := FxClamp(n^.Greer.MineReserves - q.OreCost, 0, FxI(120));
  if q.SoilGain > 0 then n^.Greer.SoilFertility := FxClamp(n^.Greer.SoilFertility + q.SoilGain, FxI(15), FxI(120));
  added := AdjustWork(n^.Greer, kind, q.Gain);
  n^.Prestige := FxClamp(n^.Prestige + q.PrestigeGain, 0, FxI(100));
  if (w <> nil) and (n^.Id = w^.Core.PlayerId) then Include(w^.Core.TurnActions, taWorkComm);
  msg := PS('Commissioned ') + WorkKindName(kind) + ' (-' + q.CostText + '; +' + FmtFx1(added) + PS(' works).');
  CommissionPublicWork := True;
end;

procedure QuoteRepairs(n: PNation; w: PWorld; var pts, coin, timber: TFixed);
var
  bd: TGreerBreakdown;
begin
  EstimateGreerBreakdown(n, w, FX_ONE, -FX_ONE, bd);
  pts := FxRound1(FxClamp(FxMul(bd.Maintenance, FX_SAFE_MARGIN) - bd.Surplus,
                  FX_REPAIR_MIN, FxMax(FX_REPAIR_MIN, FxMul(bd.Maintenance, FX_REPAIR_MAX_SHARE))));
  coin := FxI(FxRound(FxMul(pts, FX_REPAIR_COIN_PT)));
  timber := FxRound1(FxMul(pts, FX_REPAIR_TIMB_PT));
end;

function PayForRepairs(n: PNation; w: PWorld; var msg: string): Boolean;
var
  pts, coin, timber: TFixed;
begin
  if (w <> nil) and (taRepairs in w^.Core.TurnActions) then
  begin msg := PS('Extraordinary repairs already funded this year.'); PayForRepairs := False; Exit; end;
  QuoteRepairs(n, w, pts, coin, timber);
  if n^.Treasury < coin then
  begin msg := PS('Hiring masons requires ') + FmtFx0(coin) + ' ' + NationCurrency(n^.Id) + '.'; PayForRepairs := False; Exit; end;
  Dec(n^.Treasury, coin);
  if n^.Greer.Forests > FxI(14) + timber then
    n^.Greer.Forests := FxMax(FxI(12), n^.Greer.Forests - timber);
  Inc(n^.RepairFund, pts);
  if w <> nil then Include(w^.Core.TurnActions, taRepairs);
  msg := PS('Funded extraordinary repairs (-') + FmtFx0(coin) + ' ' + NationCurrency(n^.Id) +
         PS('; relieves ') + FmtFx1(pts) + PS(' maintenance this year).');
  PayForRepairs := True;
end;

function NetworkExtentWord(v: TFixed): string;
begin
  if v < FxI(8) then NetworkExtentWord := 'sparse'
  else if v < FxI(18) then NetworkExtentWord := 'modest'
  else if v < FxI(30) then NetworkExtentWord := 'substantial'
  else NetworkExtentWord := 'grand';
end;

end.
