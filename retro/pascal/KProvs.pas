{$I KDefs.inc}
unit KProvs;

interface

uses KCore, KTypes, KData;

function ProvLandmass(pid: TProvinceId): Byte;
function BordersByLand(w: PWorld; pid: TProvinceId; nat: TNationId): Boolean;
procedure RefreshProvCache(w: PWorld);
procedure NormalizeProvinces(w: PWorld);
function PickBorderProvToTransfer(w: PWorld; atk, dfn: TNationId): TProvinceId;
function FrontierProvince(w: PWorld; atk, dfn: TNationId): TProvinceId;
function ConquerProvince(w: PWorld; c: PCampaign): TProvinceId;
function CountProvsOfKind(w: PWorld; nat: TNationId; kind: TProvKind): Byte;
function CountProvsOf(w: PWorld; nat: TNationId): Byte;

implementation

function ProvLandmass(pid: TProvinceId): Byte;
begin
  if (pid < 0) or (pid >= PROVINCE_COUNT) then ProvLandmass := 0
  else if ProvSpecs[pid].InitialOwner = NAT_THALASSOS then ProvLandmass := 1
  else if ProvSpecs[pid].InitialOwner = NAT_QART then ProvLandmass := 2
  else ProvLandmass := 0;
end;

function BordersByLand(w: PWorld; pid: TProvinceId; nat: TNationId): Boolean;
var
  i: Integer;
  nb: TProvinceId;
  lm: Byte;
begin
  BordersByLand := False;
  if (pid < 0) or (pid >= PROVINCE_COUNT) then Exit;
  lm := ProvLandmass(pid);
  for i := 0 to ProvSpecs[pid].NbCount - 1 do
  begin
    nb := ProvSpecs[pid].Neighbors[i];
    if (nb >= 0) and (w^.Core.ProvinceOwners[nb] = nat) and (ProvLandmass(nb) = lm) then
    begin
      BordersByLand := True;
      Exit;
    end;
  end;
end;

procedure RefreshProvCache(w: PWorld);
var
  i: TProvIdx;
  o: TNationId;
begin
  FillChar(w^.ProvCache, SizeOf(w^.ProvCache), 0);
  for i := 0 to PROVINCE_COUNT - 1 do
  begin
    o := w^.Core.ProvinceOwners[i];
    if (o < 0) or (o >= NATION_COUNT) then o := ProvSpecs[i].InitialOwner;
    Inc(w^.ProvCache[o][ProvSpecs[i].Kind]);
  end;
  w^.ProvCacheDirty := False;
end;

procedure NormalizeProvinces(w: PWorld);
var
  i, iter, wi, li: Integer;
  counts: array[TNationIdx] of Byte;
  pid: TProvinceId;
  moved: Boolean;
begin
  FillChar(counts, SizeOf(counts), 0);
  for i := 0 to PROVINCE_COUNT - 1 do
  begin
    if (w^.Core.ProvinceOwners[i] < 0) or (w^.Core.ProvinceOwners[i] >= NATION_COUNT) or
       (w^.Nations[w^.Core.ProvinceOwners[i]] = nil) then
      w^.Core.ProvinceOwners[i] := ProvSpecs[i].InitialOwner;
    Inc(counts[w^.Core.ProvinceOwners[i]]);
  end;
  for iter := 0 to 31 do
  begin
    moved := False;
    for wi := 0 to NATION_COUNT - 1 do
    begin
      if (w^.Nations[wi] = nil) or (not w^.Nations[wi]^.IsAlive) then Continue;
      if w^.Nations[wi]^.Provinces <= counts[wi] then Continue;
      for li := 0 to NATION_COUNT - 1 do
      begin
        if (w^.Nations[li] = nil) or (not w^.Nations[li]^.IsAlive) then Continue;
        if counts[li] <= w^.Nations[li]^.Provinces then Continue;
        pid := PickBorderProvToTransfer(w, TNationId(wi), TNationId(li));
        if pid <> PROV_NONE then
        begin
          w^.Core.ProvinceOwners[pid] := TNationId(wi);
          Inc(counts[wi]); Dec(counts[li]);
          moved := True; Break;
        end;
      end;
      if moved then Break;
    end;
    if not moved then Break;
  end;
  RefreshProvCache(w);
end;

function PickBorderProvToTransfer(w: PWorld; atk, dfn: TNationId): TProvinceId;
var
  i, j, score, bestScore: Integer;
  best: TProvinceId;
  nb: TProvinceId;
begin
  best := PROV_NONE; bestScore := -1;
  for i := 0 to PROVINCE_COUNT - 1 do
  begin
    if w^.Core.ProvinceOwners[i] <> dfn then Continue;
    if ProvSpecs[i].IsCapital and (ProvSpecs[i].InitialOwner = dfn) then Continue;
    score := 1;
    for j := 0 to ProvSpecs[i].NbCount - 1 do
    begin
      nb := ProvSpecs[i].Neighbors[j];
      if (nb >= 0) and (w^.Core.ProvinceOwners[nb] = atk) then begin Inc(score, 10); Break; end;
    end;
    if BordersByLand(w, TProvinceId(i), atk) then Inc(score);
    if ProvSpecs[i].InitialOwner = atk then Inc(score, 20);
    if score > bestScore then begin bestScore := score; best := TProvinceId(i); end;
  end;
  PickBorderProvToTransfer := best;
end;

function FrontierProvince(w: PWorld; atk, dfn: TNationId): TProvinceId;
var
  i, score, bestScore: Integer;
  best: TProvinceId;
begin
  best := PROV_NONE; bestScore := -1;
  for i := 0 to PROVINCE_COUNT - 1 do
  begin
    if w^.Core.ProvinceOwners[i] <> dfn then Continue;
    if not BordersByLand(w, TProvinceId(i), atk) then Continue;
    if ProvSpecs[i].IsCapital and (ProvSpecs[i].InitialOwner = dfn) then Continue;
    score := 10;
    if ProvSpecs[i].InitialOwner = atk then Inc(score, 20);
    if score > bestScore then begin bestScore := score; best := TProvinceId(i); end;
  end;
  FrontierProvince := best;
end;

function ConquerProvince(w: PWorld; c: PCampaign): TProvinceId;
var
  pid: TProvinceId;
begin
  NormalizeProvinces(w);
  if cfFrontier in c^.Flags then
  begin
    pid := FrontierProvince(w, c^.Attacker, c^.Defender);
    if pid <> PROV_NONE then
    begin
      w^.Core.ProvinceOwners[pid] := c^.Attacker;
      RefreshProvCache(w);
      ConquerProvince := pid; Exit;
    end;
  end;
  pid := PickBorderProvToTransfer(w, c^.Attacker, c^.Defender);
  if pid <> PROV_NONE then
  begin
    w^.Core.ProvinceOwners[pid] := c^.Attacker;
    RefreshProvCache(w);
  end;
  ConquerProvince := pid;
end;

function CountProvsOfKind(w: PWorld; nat: TNationId; kind: TProvKind): Byte;
begin
  if (w = nil) or (nat < 0) or (nat >= NATION_COUNT) then
  begin CountProvsOfKind := 0; Exit; end;
  if w^.ProvCacheDirty then RefreshProvCache(w);
  CountProvsOfKind := w^.ProvCache[nat][kind];
end;

function CountProvsOf(w: PWorld; nat: TNationId): Byte;
var
  k: TProvKind;
  s: Byte;
begin
  if (w = nil) or (nat < 0) or (nat >= NATION_COUNT) then
  begin CountProvsOf := 0; Exit; end;
  if w^.ProvCacheDirty then RefreshProvCache(w);
  s := 0;
  for k := pkBreadbasket to pkFortress do s := s + w^.ProvCache[nat][k];
  CountProvsOf := s;
end;

end.
