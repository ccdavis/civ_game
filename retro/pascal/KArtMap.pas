{$I KDefs.inc}
unit KArtMap;

interface

uses KFixed, KCore, KStrPool, KTypes, KData, KProvs;

procedure PrintASCIIMap(w: PWorld);
procedure PrintCityView(w: PWorld; p: PNation);
procedure PrintBattleScene(const ev: TBattleEvent);

implementation

function StageWord(st: TCollapseStage): string;
begin
  case st of
    0: StageWord := 'Stable';
    1: StageWord := 'Strained';
    2: StageWord := 'Maint.Crisis';
    3: StageWord := 'Decline I';
    4: StageWord := 'Decline II';
  else StageWord := 'Contracted';
  end;
end;

procedure PrintBaseMap;
begin
  PWL(
    #10 +
    '                     THE CONTINENT OF KALYRIA & GULF OF SARON'#10 +
    '  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~'#10 +
    '   ~  MYRTOAN             _.-~~-._      _.-~~-._    ^^^ NORTHERN TIMBER ^^^'#10 +
    '     ~ OCEAN            .''  &&&   ''-..-'' && /\  ''-.    &&  /\  /\  Copper'#10 +
    '   ~               _.-''/  *Branford  &&    /  \    ''-.._ /  \/  \ Hills'#10 +
    '        _.-.     .''   |  [VELDRIA] \      /    \  Twin  ''-/   /\   ''-.__.-'''#10 +
    '   ~   ( /\ )    \     \  ~~Bran R. \    /      \ Rivers :   /  \  Eastern'#10 +
    '        ''--''      ''.   _''-._ . . . . \  / . . . .\ . . . : .''    ''. Plains'#10 +
    '     Ostrakon Isle  \ /     :         \/          \     .''         ''.'#10 +
    '       _.-~~-.       v Sound:  &&     ||   Great   |  .''   [ARDASHA]  :'#10 +
    '     .'' *Kyme \  _.-''  of   :         ||   River   : /  *Susa-Kalyr====='#10 +
    '    / [THALASSOS]     Kyme .''  [ORESTIA]   Halyx  : /=====Royal Road===='#10 +
    '    \   /\    / ~  _.-~~~-''   *Orestium    ||=====+          Steppe'#10 +
    '     ''.Cape  / ~  /  Gulf     /\     ||    ||    /:\         Marches'#10 +
    '   ~   \Lykos|   |  of Saron    \    ||  /\||/\ / : ''._'#10 +
    '     ~  ''---''  ~ |         _..--+\/\||/Iron Pass :    ''-._'#10 +
    '   ~   (.)  ~    \   /\   /  /\  :   ||    ||  \   :       ''-._'#10 +
    '     ~    ~   ~   | /  \ | [KRATOS]  || /\ || /\\   ''._ [SOLYMA]''-._'#10 +
    '       _.-~-._  ~ |/ /\ \| *Lakedor  : /  \||/  \:     *Heliopolis  ''-.'#10 +
    '   ~ .''  /\   ''-. \ Highland Basin  : / Terraced \:   ~ Oasis Canals'#10 +
    '    / *Qart-    /  \  /\      _.-.  :   Foothills :    ~~~  // || \\'#10 +
    '   |  Hadasht  / ~  ''._   _.-''    ''-:_           _:_      _//_||_\\_ ~'#10 +
    '    \ [QART-  ''-.  (.) ''-''   ~   ~    ''~-.___.-~''   ''~-..-'' Halyx Delta'#10 +
    '     ''MELQART]--''   (.)   Barrier Isles   SOUTHERN SEA'#10 +
    '  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~'#10 +
    '  Legend: * Capital  [REALM]  :..: Borders  /\/\ Mts  && Woods  === Roads'
  );
end;

procedure PrintASCIIMap(w: PWorld);
var
  i, j: Integer;
  n: PNation;
  mark: string[4];
  warS, provS: string;
  c: PCampaign;
begin
  PrintBaseMap;
  if w = nil then Exit;

  WriteLn;
  WriteLn(PS('  CURRENT REALMS (Year '), w^.Core.Year, PS(' | Climate: '),
          ClimateName(w^.Core.ClimatePhase), '):');
  WriteLn('  ', RepCh('-', 74));
  for i := 0 to NATION_COUNT - 1 do
  begin
    n := w^.Nations[i];
    if i = w^.Core.PlayerId then mark := 'YOU'
    else if not n^.IsAlive then mark := ' X '
    else mark := '   ';
    warS := '';
    for j := 0 to NATION_COUNT - 1 do
      if w^.AtWar(TNationId(i), TNationId(j)) then
      begin
        if Length(warS) > 0 then warS := warS + ', ';
        warS := warS + NationShort(TNationId(j));
      end;
    if Length(warS) > 0 then warS := ' | WAR: ' + warS;
    WriteLn('  [', mark, '] ', PadR(NationShort(n^.Id), 13),
            ' Prov:', PadL(FmtInt(n^.Provinces), 2),
            '  Pop:', PadL(FmtPopK(n^.TotalPop), 6),
            '  Cap:', PadL(FmtFx0(n^.Greer.Capital), 4),
            ' (', PadR(StageWord(n^.Greer.CollapseStage), 12), ')', warS);
  end;

  WriteLn;
  WriteLn(PS('  PROVINCE HOLDINGS:'));
  for i := 0 to NATION_COUNT - 1 do
  begin
    provS := '';
    for j := 0 to PROVINCE_COUNT - 1 do
      if w^.Core.ProvinceOwners[j] = TNationId(i) then
      begin
        if Length(provS) > 0 then provS := provS + ', ';
        if Length(provS) + Length(ProvName(TProvinceId(j))) < 110 then
          provS := provS + ProvName(TProvinceId(j));
      end;
    if Length(provS) > 0 then
      WriteLn('  ', NationShort(TNationId(i)), ': ', provS);
  end;

  if w^.CampCount > 0 then
  begin
    WriteLn;
    WriteLn(PS('  ACTIVE MILITARY CAMPAIGNS:'));
    for i := 0 to Integer(w^.CampCount) - 1 do
    begin
      c := w^.Campaigns[i];
      if c = nil then Continue;
      Write('   -> ', NationShort(c^.Attacker), PS(' marching on '), NationShort(c^.Defender),
            ' (', ObjectiveName(c^.Objective), ', ', FmtComma(c^.Troops), PS(' troops, '),
            TerrainName(c^.Terrain), ')');
      if cfRulerHere in c^.Flags then Write(PS(' [RULER]'));
      WriteLn;
    end;
  end;
end;

procedure PrintCityView(w: PWorld; p: PNation);
begin
  WriteLn;
  WriteLn(RepCh('-', 78));
  WriteLn(PS('  VIEW OVER '), UpperStr(NationCapital(p^.Id)), ' (', WeatherName(p^.LastWeather), ')');
  WriteLn(RepCh('-', 78));
  if p^.Greer.CollapseStage = 0 then
    PWL('  From the citadel terrace, white-limed colonnades and tiled roofs gleam in good repair.'#10 +
        '  Wagons creak through the gates laden with barley, timber, and amphorae, while masons'#10 +
        '  dress fresh ashlar along the civic square.')
  else if p^.Greer.CollapseStage <= 2 then
    PWL('  From the citadel terrace, the city still bustles, yet weeds sprout between cracked pavers'#10 +
        '  and scaffolding leans against weathered porticoes awaiting silver and timber for repair.')
  else
    PWL('  From the citadel terrace, whole quarters stand quiet beside fallen arches and dry basins.'#10 +
        '  Workmen strip fallen stone from older monuments to patch the inner wall and granaries.');

  WriteLn(PS('  Walls: Forts '), FmtFx0(p^.Fortifications),
          PS(' | Works: Roads '), FmtFx0(p^.Greer.Works[wkRoads]),
          PS(', Canals '), FmtFx0(p^.Greer.Works[wkCanals]),
          PS(', Aqueducts '), FmtFx0(p^.Greer.Works[wkAqueducts]),
          PS(', Harbors '), FmtFx0(p^.Greer.Works[wkHarbors]));
  WriteLn(PS('  Temples of '), RelShort(p^.Religion.StateRel),
          PS(' (Network '), FmtFx0(p^.Religion.Network),
          PS(', Great Temples '), p^.Religion.GreatTemples, ')');
  if p^.IsCoastal then
    WriteLn(PS('  Harbor Basin: '), p^.Fleet, PS(' war-galleys riding at anchor beneath the sea-wall.'));
  WriteLn(RepCh('-', 78));
end;

procedure PrintBattleScene(const ev: TBattleEvent);
begin
  WriteLn(PS('  [FIELD SCENE] '), NationShort(ev.Attacker), ' (', FmtComma(ev.AtkTroops),
          PS(') faces '), NationShort(ev.Defender), ' (', FmtComma(ev.DfnTroops + ev.DfnMilitia),
          PS(') on '), TerrainName(ev.Terrain), PS(' ground under '), WeatherName(ev.Weather),
          PS(' skies.'));
  case ev.Terrain of
    terPlain:
      PWL('  Bronze spear-tips glint across open level ground as outriders wheel along the flanks.');
    terHills:
      PWL('  Skirmishers crown terraced ridges while heavy companies climb stony goat-tracks below.');
    terPass:
      PWL('  Sheer limestone walls choke the defile where only the front ranks can cross spears.');
    terRiver:
      PWL('  Both hosts line opposing gravel banks, contesting a shallow timber-bridged ford.');
    terCoastal:
      PWL('  Oar-banks churn the surf as triremes ground on the shingle beneath watching cliffs.');
    terSiege:
      PWL('  Mantlets, rams, and earth mounds press toward the ashlar towers and crenelated walls.');
  end;
end;

end.
