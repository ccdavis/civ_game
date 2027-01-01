{$V-,R-,C-}
program Kalyria;

{ Kalyria: Chronicles of the Long Descent -- Full-Featured CP/M-80 (Z80) Port
  Compiled with Borland Turbo Pascal 3.01A (CP/M-80) with single-group disk
  overlays (KALYRIA.COM + KALYRIA.000 + KALYRIA.STR) targeting a conservative
  TPA ceiling for broad CP/M 2.2 & CP/M 3.0 (256K+ RAM-disk M:) compatibility. }

{$I KSTRIDS.INC}
{$I K1DATA.INC}
{$I K2CORE.INC}
{$I K3OV1.INC}
{$I K4OV2.INC}
{$I K5OV3.INC}
{$I K6OV4.INC}
{$I K7OV5.INC}

{ ---- Resident Sub-Door Dispatchers (Zero Overlay-to-Overlay Calls!) ---- }

procedure DoSteward(startWorks: Boolean);
var
  act: Byte;
begin
  if startWorks then OvWorksCapt(0);
  repeat
    act := OvSteward;
    if act = 1 then OvWorksCapt(0)
    else if act = 2 then OvWorksCapt(1);
  until act = 0;
end;

procedure DoMarshal;
var
  act: Byte;
begin
  repeat
    act := OvMarshal;
    if act = 1 then OvCampaign
    else if act >= 2 then OvMarshalSub(act);
  until act = 0;
end;

procedure DoEnvoys(directTgt: Byte);
var
  act, tgt: Byte;
  fromMap: Boolean;
begin
  tgt := directTgt;
  fromMap := (directTgt <> NAT_NONE);
  repeat
    act := OvEnvoys(tgt, fromMap, tgt);
    if act > 0 then OvCovertPris(tgt, act);
  until act = 0;
end;

function RunCouncilHall(startMode: Byte): Byte;
var
  pid: Byte;
  ch, jump: Char;
  gr: TGreerRep;
  wantMap, wantBrief: Boolean;
  hl: Str80;
  d1, d2, d3, d4, d5: Str64;
  enat, act: Byte;
begin
  pid := gW.PlayerId;
  wantMap := (startMode = 1);
  wantBrief := (startMode = 2);
  RunCouncilHall := 0;

  while True do
  begin
    if wantBrief then
    begin
      wantBrief := False;
      jump := OvReports(2); { Spring Briefing }
      if jump = 'm' then wantMap := True
      else if jump = '1' then DoSteward(False)
      else if jump = 'w' then DoSteward(True)
      else if jump = '3' then DoMarshal
      else if jump = '5' then OvScholars(1);
    end;

    if wantMap then
    begin
      wantMap := False;
      enat := NAT_NONE;
      jump := OvMap(True, enat);
      if jump = '0' then begin RunCouncilHall := 1; Exit; end;
      if jump = 'b' then wantBrief := True
      else if (jump = 'e') and (enat <> NAT_NONE) then
      begin
        DoEnvoys(enat);
        wantMap := True;
      end;
    end;

    if (not wantBrief) and (not wantMap) then
    begin
      CalcGreer(pid, gr);
      TermClear;
      ShowTopBar(True);
      if gr.Surplus < 0 then
        hl := '! Maintenance crisis (' + FmtFx1(gr.Prod) + ' vs ' +
              FmtFx1(gr.Maint) + ') -> [1] Steward'
      else if gW.Nat[pid].Troops = 0 then
        hl := '! No standing army! Muster troops immediately at [3] Marshal'
      else if AnyWar(pid) then
        hl := '! Realm AT WAR! Review forces at [3] Marshal & Live Map [M]'
      else if gW.Nat[pid].Grain < 300 then
        hl := '! Granaries critically low (' + FmtFx0(gW.Nat[pid].Grain) +
              'k) -> [1] Steward'
      else if gW.Nat[pid].HasPet and (not gW.Nat[pid].PetAcc) then
        hl := '* Priesthood petition awaits your word in [5] Temple'
      else
        hl := '* Deputy ' + DepNames[gW.Nat[pid].DepIdx] +
              ': the realm stands in fair order.';

      WriteLn('  COUNCIL HALL -- Year ', gW.Year, '  |  ', NatName[pid]);
      WriteLn('  ', hl);
      Hr('-', 78);

      d1 := TaxName[gW.Nat[pid].TaxLv] + ' tax, ' + CoinName[gW.Nat[pid].CoinPol] +
            ' (net ' + FmtSFx1(gr.Surplus) + ')';
      d2 := TechName[gW.Nat[pid].TechFoc] + ' (' + PatrName[gW.Nat[pid].TechPat] + ')';
      d3 := FmtComma(gW.Nat[pid].Troops) + ' troops, ' + FmtInt(gW.Nat[pid].Fleet) + ' ships';
      if WarCount(pid) > 0 then
        d4 := 'AT WAR (' + FmtInt(WarCount(pid)) + ') | ' + FmtInt(TradeCount(pid)) + ' trade'
      else
        d4 := 'Peace (' + FmtInt(TradeCount(pid)) + ' trade pacts)';
      if gW.Nat[pid].HasPet and (not gW.Nat[pid].PetAcc) then
        d5 := 'PETITION AWAITING REPLY!'
      else
        d5 := RelShort[gW.Nat[pid].StateRel] + ' (Sat ' + FmtFx0(gW.Nat[pid].RelSat) + ')';

      WriteLn('  [1] The Steward   -- ', d1);
      WriteLn('  [2] The Scholars  -- ', d2);
      WriteLn('  [3] The Marshal   -- ', d3);
      WriteLn('  [4] The Envoys    -- ', d4);
      WriteLn('  [5] The Temple    -- ', d5);
      Hr('-', 78);
      WriteLn('  [M] Live Map   [L] Ledger   [B] Briefing   [C] Chronicle   [V] City View');
      WriteLn('  [S] Save/Load  [T] Term: ', TermName[gTermMode],
              '  [P] Page: ', BoolOnOff(gPaging), '  [0] End Year  [Q] Quit');
      Hr('=', 78);

      ch := AskChoice('Council choice [1-5/M/L/B/C/V/S/T/P/0/Q]: ');
      if ch = '0' then begin RunCouncilHall := 1; Exit; end
      else if ch = '1' then DoSteward(False)
      else if ch = '2' then OvScholars(0)
      else if ch = '3' then DoMarshal
      else if ch = '4' then DoEnvoys(NAT_NONE)
      else if ch = '5' then OvScholars(1)
      else if ch = 'm' then wantMap := True
      else if ch = 'l' then begin jump := OvReports(1); end
      else if ch = 'b' then wantBrief := True
      else if ch = 'c' then begin jump := OvReports(3); end
      else if ch = 'v' then begin jump := OvReports(4); end
      else if ch = 's' then
      begin
        act := OvSaveLoad(0);
        if act = 2 then begin RunCouncilHall := 4; Exit; end;
      end
      else if ch = 't' then
      begin
        gTermMode := (gTermMode + 1) mod 4;
        WriteLn('  Terminal mode -> ', TermName[gTermMode]);
      end
      else if ch = 'p' then
      begin
        gPaging := not gPaging;
        WriteLn('  22-line screen paging -> ', BoolOnOff(gPaging));
      end
      else if (ch = 'q') or (ch = 'x') then
      begin
        if AskYesNo('Save chronicle before leaving? (Y/N): ', False) then
          act := OvSaveLoad(1);
        if AskYesNo('Return to Title Screen? (Y=Title, N=Quit to CP/M): ', True) then
          RunCouncilHall := 2
        else
          RunCouncilHall := 3;
        Exit;
      end;
    end;
  end;
end;

function RunGameLoop(startMap: Boolean): Byte;
var
  mode, res, ci: Byte;
  wonA: Boolean;
  lA, lD: Integer;
begin
  if startMap then mode := 1 else mode := 0;
  RunGameLoop := 2;
  while True do
  begin
    if gW.GameOver then
    begin
      if not OvEndgame then begin RunGameLoop := 2; Exit; end;
      gW.Endless := True;
      gW.GameOver := False;
    end;
    res := RunCouncilHall(mode);
    mode := 0;
    if (res = 2) or (res = 3) then begin RunGameLoop := res; Exit; end;
    if res = 4 then mode := 1
    else
    begin
      OvDeputy;
      OvAIDom;
      OvAIDiplo;
      OvMarch;
      for ci := 0 to MAX_CAMPS - 1 do
        if gW.Camps[ci].Active and (gW.Camps[ci].TurnsLeft = 0) then
        begin
          OvBattle(ci, wonA, lA, lD);
          OvBattleEnd(ci, wonA, lA, lD);
        end;
      OvEconRel;
      OvEventsEnd;
      mode := 2; { Spring Briefing on new year }
    end;
  end;
end;

procedure ShowLoadingBanner;
var
  i: Integer;
begin
  WriteLn;
  WriteLn('==============================================================================');
  WriteLn('                  KALYRIA: CHRONICLES OF THE LONG DESCENT                     ');
  WriteLn('      Full-Featured CP/M-80 (Z80) Edition -- Turbo Pascal 3.01A               ');
  WriteLn('==============================================================================');
  WriteLn;
  WriteLn('  UNROLLING THE CHRONICLE FROM DISK...');
  Write('  Loading KALYRIA.000 overlays & KALYRIA.STR [');
  for i := 1 to 20 do Write('#');
  WriteLn('] 100%');
  WriteLn('  CP/M 2.2 (52K+ TPA) & CP/M 3.0 / 256K+ RAM-disk (M:) ready');
  WriteLn;
end;

var
  titleAct: Char;
  dummyNat, glRes: Byte;
  running: Boolean;
  pi: Integer;
  arg: Str80;
begin
  gTermMode := 0;  { Default: Universal Plain TTY }
  gPaging := True;
  gPageLines := 0;
  gHasFixedSeed := False;
  gFixedSeed := 42;
  gJumpSub := 0;

  for pi := 1 to ParamCount do
  begin
    arg := UpperStr(ParamStr(pi));
    if arg = 'NOPAGE' then gPaging := False
    else if ParseInt(arg, gFixedSeed) then gHasFixedSeed := True;
  end;

  OpenProseFile;
  ShowLoadingBanner;

  running := True;
  while running do
  begin
    titleAct := OvTitle;
    if titleAct = '1' then
    begin
      if OvSetup then
      begin
        glRes := RunGameLoop(True);
        if glRes = 3 then running := False;
      end;
    end
    else if titleAct = '2' then
    begin
      if OvSaveLoad(2) = 2 then
      begin
        glRes := RunGameLoop(True);
        if glRes = 3 then running := False;
      end;
    end
    else if titleAct = '3' then
    begin
      dummyNat := NAT_NONE;
      titleAct := OvMap(False, dummyNat);
    end
    else if titleAct = 't' then
      gTermMode := (gTermMode + 1) mod 4
    else if titleAct = 'p' then
      gPaging := not gPaging
    else if titleAct = 'q' then
      running := False;
  end;

  CloseProseFile;
  WriteLn;
  WriteLn('Chronicle closed. Returning to CP/M.');
end.
