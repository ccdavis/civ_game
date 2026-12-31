{$I KDefs.inc}
unit KProse;

{ Overlaid verbose prose descriptions restored verbatim from the Go/C++ game
  (excluding procedural classical-art descriptions). All long strings are
  externalized into KALYPAS.STR by mkpstr.py so they consume zero RAM. }

interface

uses KCore, KStrPool, KTypes;

function TextModeLabel: string;
function DocOrg(id: TDoctrineId): string;
procedure PrintDocDesc(id: TDoctrineId);
procedure PrintRelDesc(id: TReligionId);
function TacticDesc(t: TTactic): string;
function CovertDesc(op: TCovertOp): string;
function TaxDesc(t: TTaxLevel): string;
function LandPolDesc(l: TLandPolicy): string;
function CapStanceDesc(s: TCapitalStance): string;
function WorksFocusDesc(f: TWorksFocus; isCoastal: Boolean): string;
function SlaveryDesc(s: TSlaveryPol): string;
function CoinPolDesc(c: TCoinPolicy): string;
function CaptivePolDesc(c: TCaptivePol): string;
function PatronDesc(p: TTechPatron): string;
function ReligPolDesc(p: TReligPolicy): string;
function ServiceTermDesc(t: TServiceTerm): string;
function ExchModeDesc(m: TExchMode): string;
function ObjectiveDesc(o: TObjective): string;

implementation

function TextModeLabel: string;
begin
  if gVerbose then TextModeLabel := 'Verbose'
  else TextModeLabel := 'Brief';
end;

function DocOrg(id: TDoctrineId): string;
begin
  case id of
    0: DocOrg := PS('Citizen Hoplite Levy & Paid Oarsmen');
    1: DocOrg := PS('Sworn Brotherhood of Heavy Spearmen');
    2: DocOrg := PS('Citizen Cohorts & Camp Engineers');
    3: DocOrg := PS('Sacred Citizen Band, Hired Auxiliaries & War Fleet');
    4: DocOrg := PS('Standing Royal Guard, Noble Cavalry & Satrapal Levies');
    5: DocOrg := PS('Standing Pike Phalanx & Noble Companion Horse');
    6: DocOrg := PS('Clan Warbands, Woodsmen & Highland Skirmishers');
  else DocOrg := '';
  end;
end;

procedure PrintDocDesc(id: TDoctrineId);
begin
  case id of
    0: PWL('      A citizen levy of bronze-clad spearmen backed by swift trireme squadrons and'#10 +
           '      walled harbors. Master of the sea lanes and sudden descents upon a hostile coast,'#10 +
           '      it fields few horsemen and depends ashore upon husbandmen who must return to harvests.');
    1: PWL('      A sworn brotherhood bred from boyhood to war and drilled into an unbroken wall of'#10 +
           '      bronze shields. Peerless in close battle and narrow defiles, it is ever straitened'#10 +
           '      for citizen numbers, ships, and horse, living off the labor of bound helots at home.');
    2: PWL('      Supple lines of heavy infantry drawn from freeholding farmers, schooled as thoroughly'#10 +
           '      with pick and spade as with javelin and sword. These cohorts fortify every camp,'#10 +
           '      press sieges methodically, and endure long wars that break flashier hosts.');
    3: PWL('      A rich seafaring armament uniting a great fleet of war-galleys with hired companies'#10 +
           '      from every shore: steppe horsemen, island slingers, veteran spearmen, and war beasts.'#10 +
           '      So long as silver flows it strikes hard, but an empty chest turns its camps mutinous.');
    4: PWL('      A vast imperial host built around an armored royal guard, clouds of horse-archers,'#10 +
           '      noble lancers, and provincial levies. On wide plains it sweeps lesser armies from'#10 +
           '      the field, though its baggage trains are heavy and crowd awkwardly in mountain passes.');
    5: PWL('      A standing royal army drilled to fight as hammer and anvil: dense syntagmata of'#10 +
           '      long pikes pin the enemy line while heavy companion cavalry drive home the decisive'#10 +
           '      blow. Costly to maintain and slow to school, unmatched in set-piece open battle.');
    6: PWL('      Hardy clan warbands, bowmen, and javelineers who know every timbered ridge, hollow'#10 +
           '      road, and river ford. Light upon the treasury and ruinous to invaders in broken'#10 +
           '      country, they lack the weight of armor to stand before a phalanx on level ground.');
  end;
end;

procedure PrintRelDesc(id: TReligionId);
begin
  case id of
    0: PWL('    A maritime polytheism honoring the gods of sea, craft, and the city agora. Tolerant'#10 +
           '    of foreign shrines and modest in its claims, it coexists amicably with philosophers.');
    1: PWL('    A civic rite of the Saronian pantheon rooted in bird-augury, public vows, and sacred'#10 +
           '    oaths. Ready to welcome foreign gods, its augurs readily read auspices for conquest.');
    2: PWL('    An austere warrior cult venerating hero-ancestors and battlefield omens. Its priests'#10 +
           '    hold that sacrifice decides the fate of armies, and view foreign learning warily.');
    3: PWL('    Ancient worship of the One Undying Sun. Priesthood and learned orders are one --'#10 +
           '    astronomers, physicians, and scribes alike -- fostering inquiry while brooking no rival.');
    4: PWL('    A militant fire-priesthood proclaiming eternal war between sacred order and darkness.'#10 +
           '    Zealous and exclusive, its magi urge conquest to endow fire-altars and oppose lay clinics.');
    5: PWL('    A wealthy maritime temple hierarchy enriched by merchant tithes and votive offerings.'#10 +
           '    Its sanctuaries urge profitable conquests and resist lay medicine rivaling temple rites.');
    6: PWL('    Northern reverence for ancestral hearths, cedar groves, and twin-river spirits.'#10 +
           '    Hospitable to neighboring rites and light in its demands, welcoming practical learning.');
  end;
end;

function TacticDesc(t: TTactic): string;
begin
  case t of
    tacPhalanx:
      TacticDesc := PS('Drive forward in close order with heavy spearmen; formidable for Spartan, Roman, and Macedonian lines.');
    tacFlankCav:
      TacticDesc := PS('Turn the enemy wings with horsemen and swift detachments; ruinous on open plains.');
    tacSkirmish:
      TacticDesc := PS('Gall the enemy ranks with arrows, javelins, and sling-stones to loosen their formation.');
    tacShieldWall:
      TacticDesc := PS('Lock shields and hold fast to cut losses (-25%); commanding in defiles, hills, and river fords.');
    tacFeignedRet:
      TacticDesc := PS('Give ground in seeming flight to draw the foe into a trap; decisive for drilled troops (>=62).');
    tacWithdraw:
      TacticDesc := PS('Break off battle in good order to preserve the host for another season.');
    tacAmbush:
      TacticDesc := PS('Waylay enemy columns from woods, hollow lanes, and rooftops without risking a close-order line.');
    tacChariotShock:
      TacticDesc := PS('Hurl war-chariots across level ground to shatter dense lines; crippled by mud, hills, or skirmishers.');
  end;
end;

function CovertDesc(op: TCovertOp): string;
begin
  case op of
    copSabForts:
      CovertDesc := PS('Bribe gate-wardens and undermine curtain walls and towers (-10 to -18 Forts).');
    copSabFleet:
      CovertDesc := PS('Set fire to harbor slipways and moored war-galleys (destroys 15-28% of fleet).');
    copSabBarracks:
      CovertDesc := PS('Spoil camp provisions and suborn desertion (-6 to -11 Train, -4 to -9% Troops, -Grain).');
    copSabInfra:
      CovertDesc := PS('Breach irrigation canals, fire granaries, and break causeways (-3.5 to -6.5 Capital, -Stab).');
    copFomentUnrest:
      CovertDesc := PS('Suborn rival factions, street orators, and restive bondmen (-7 to -12 Stab, +Slave Unrest).');
    copUndermineAlly:
      CovertDesc := PS('Circulate forged dispatches and stir faction clamor against a rival''s ally or trade partner.');
    copSpreadFaith:
      CovertDesc := PS('Dispatch preachers to win converts to our faith; breeds discord and may aid our armies.');
    copStrikeTemples:
      CovertDesc := PS('Night-raiders burn shrines, seize votive silver, and carry off priests from temple-led states.');
  end;
end;

function TaxDesc(t: TTaxLevel): string;
begin
  case t of
    taxLow:
      TaxDesc := PS('Low Taxes -- steadies the commons and spares smallholders from debt, though revenue is modest.');
    taxModerate:
      TaxDesc := PS('Moderate Taxes -- a steady balance between revenue and civic quiet.');
    taxHeavy:
      TaxDesc := PS('Heavy Taxes -- swells the treasury, though indebted smallholders sell plots to great estates.');
    taxPunitive:
      TaxDesc := PS('Punitive Taxes -- wrings coin from the land at the cost of bitter unrest, worn soil, and estates.');
  end;
end;

function LandPolDesc(l: TLandPolicy): string;
begin
  case l of
    landFavorSmall:
      LandPolDesc := PS('Favor Smallholders -- shields freeholding farmers, the citizen levy, and the topsoil.');
    landBalanced:
      LandPolDesc := PS('Balanced -- allows freeholding villages and senatorial estates to stand side by side.');
    landFavorEstates:
      LandPolDesc := PS('Favor Estates -- yields more grain and tax short-term, while wearing soil and swallowing farms.');
    landFallow:
      LandPolDesc := PS('Fallow & Restoration -- cuts harvest by 15%, while restoring tired soil and sparing woodlands.');
    landUrbanCrafts:
      LandPolDesc := PS('Charter Towns & Crafts -- shifts surplus farmers to crafts, lifting coin and scholarship.');
  end;
end;

function CapStanceDesc(s: TCapitalStance): string;
begin
  case s of
    capExpand:
      CapStanceDesc := PS('Build More -- expands civic works when surplus allows; every new work adds future upkeep.');
    capMaintain:
      CapStanceDesc := PS('Keep What We Have -- keeps existing works in repair and builds nothing new.');
    capRetrench:
      CapStanceDesc := PS('Let Some Go -- relinquishes lesser works each year to lighten maintenance burdens.');
  end;
end;

function WorksFocusDesc(f: TWorksFocus; isCoastal: Boolean): string;
begin
  case f of
    wfBalanced:
      WorksFocusDesc := PS('Balanced -- spread routine building or retrenchment evenly across all four networks.');
    wfRoads:
      WorksFocusDesc := PS('Paved Roads & Bridges -- build first when expanding, spare first when retrenching.');
    wfCanals:
      WorksFocusDesc := PS('Irrigation Canals & Dikes -- build first when expanding, spare first when retrenching.');
    wfAqueducts:
      WorksFocusDesc := PS('Aqueducts & Sewers -- build first when expanding, spare first when retrenching.');
    wfHarbors:
      if isCoastal then
        WorksFocusDesc := PS('Harbors, Granaries & Markets -- build first when expanding, spare first when retrenching.')
      else
        WorksFocusDesc := PS('Public Granaries & Markets -- build first when expanding, spare first when retrenching.');
  end;
end;

function SlaveryDesc(s: TSlaveryPol): string;
begin
  case s of
    slvStatusQuo:
      SlaveryDesc := PS('Status Quo -- uphold the customary laws of bondage.');
    slvCurb:
      SlaveryDesc := PS('Restrict & Manumit -- admits bondmen to the free commons, easing unrest and aiding scholarship.');
    slvExpand:
      SlaveryDesc := PS('Expand Slavery -- furnishes cheap labor for estates, breeding servile unrest and slowing tech.');
  end;
end;

function CoinPolDesc(c: TCoinPolicy): string;
begin
  case c of
    coinSound:
      CoinPolDesc := PS('Sound Coinage -- upholds trust of merchants and mercenaries while slowly restoring purity.');
    coinMildDebase:
      CoinPolDesc := PS('Mild Debasement -- mints 18% extra coin for pressing needs, lowering purity by 4%.');
    coinHeavyDebase:
      CoinPolDesc := PS('Heavy Debasement -- floods treasury (+36% coin, -9% purity), shaking trade and merc loyalty.');
  end;
end;

function CaptivePolDesc(c: TCaptivePol): string;
begin
  case c of
    capHold:
      CaptivePolDesc := PS('Hold Captives -- keep prisoners under guard for ransom, exchange, or peace terms.');
    capEnslave:
      CaptivePolDesc := PS('Enslave -- put war captives directly into the slave pools (raises servile unrest).');
    capRansom:
      CaptivePolDesc := PS('Ransom -- prefer ransoming captives for coin whenever foreign treasuries can pay.');
    capRelease:
      CaptivePolDesc := PS('Release -- release captives on oath to warm relations and avoid upkeep.');
  end;
end;

function PatronDesc(p: TTechPatron): string;
begin
  case p of
    patNone:
      PatronDesc := PS('No Patronage (0 coin/yr) -- scholars and workshops advance only on private initiative.');
    patModest:
      PatronDesc := PS('Modest Patronage (16 coin/yr) -- stipends for civic engineers, scribes, and schools.');
    patGenerous:
      PatronDesc := PS('Generous Patronage (38 coin/yr) -- royal academies, libraries, and master craftsmen.');
  end;
end;

function ReligPolDesc(p: TReligPolicy): string;
begin
  case p of
    rpPatronize:
      ReligPolDesc := PS('Patronize Temples -- generous stipends raise temple sway, offerings, and priestly loyalty.');
    rpBalanced:
      ReligPolDesc := PS('Balanced -- uphold ancestral rites without surrendering civic independence.');
    rpRestrain:
      ReligPolDesc := PS('Restrain Priesthood -- curb temple claims and wealth; angers priests, frees lay scholars.');
  end;
end;

function ServiceTermDesc(t: TServiceTerm): string;
begin
  case t of
    stShortTerm:
      ServiceTermDesc := PS('Short-Term (4-yr citizen levy) -- lower coin outlay; cohorts muster out after 4 years.');
    stCareer:
      ServiceTermDesc := PS('Career (25-yr professional) -- costlier to raise, builds seasoned veterans (+combat bonus).');
  end;
end;

function ExchModeDesc(m: TExchMode): string;
begin
  case m of
    exMutual:
      ExchModeDesc := PS('Mutual Swap -- exchange all held soldiers, civilians, and priests between both realms.');
    exBuyBack:
      ExchModeDesc := PS('Ransom Our Captives -- pay silver to bring our captured people home.');
    exSell:
      ExchModeDesc := PS('Ransom Their Captives -- release their captives in return for silver from their chest.');
  end;
end;

function ObjectiveDesc(o: TObjective): string;
begin
  case o of
    objRaid:
      ObjectiveDesc := PS('Raid -- plunder coin and captives from borderlands without annexing territory.');
    objConquerBorder:
      ObjectiveDesc := PS('Conquer Border -- fight for control of a contiguous or coastal border province.');
    objBesiegeCapital:
      ObjectiveDesc := PS('Besiege Capital -- batter the enemy capital walls to topple and annex the entire realm.');
    objSubjugate:
      ObjectiveDesc := PS('Subjugate -- force the enemy to swear annual tribute and lay down arms.');
    objNavalRaid:
      ObjectiveDesc := PS('Raid by Sea -- strike a coastal foe directly by ship, bypassing land borders and passes.');
  end;
end;

end.
