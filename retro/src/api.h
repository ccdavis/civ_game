// api.h - a prototype for every function of the Go game package, under the Go file it comes from.
// First written by tools/mkheaders.py from the Go source; maintained by hand since.
// Methods are declared in their structs in types.h.
#ifndef KALYRIA_API_H
#define KALYRIA_API_H

#include "types.h"
#include "consts.h"
#include "tables.h"

// ----- ai.go -----
StrList RunAIDomesticPolicy(Nation *nation, WorldState *world, RNG *rng);
StrList declareAIWar(WorldState *world, Str attackerID, Str targetID);
void ResolveAITransit(WorldState *world, Str nid, Str enemyID, Int commit, Int availShips, RNG *rng, TransitPromptFn transitPrompt, Str *out1, RouteInfo * *out2, StrList *out3);
StrList RunAIDiplomacyAndCampaigns(WorldState *world, RNG *rng, TransitPromptFn transitPrompt, EnvoyPromptFn envoyPrompt);

// ----- counsel.go -----
Counsel CampaignCounsel(WorldState *world, Str targetID, Str objective, Str transitID, Int troops, Int fleet, bool rulerLeads);
Str MarchWords(RouteInfo route);

// ----- economy.go -----
void computeWarDisruption(Nation *nation, WorldState *world, real *out1, Int *out2);
void TradeEndowmentBonuses(Nation *nation, WorldState *world, real *extraGrain, real *extraCoin, bool *hasTimberPartner, bool *hasOrePartner);
real effectiveWeather(real weatherMult, real canals);
domesticGrainPos computeDomesticGrain(Nation *nation, WorldState *world, real weatherMult, real warDisruption);
StrList partnerResources(Nation *partner);
void pairMerchCoin(Nation *n, Nation *partner, GreerState g, real severity, real *merchCoin, real *lostCoin);
NationMap<NationTradeFlow> ComputeWorldTradeFlows(WorldState *world, const NationMap<real> &weatherOverrides);
NationTradeFlow nationTradeFlow(Nation *nation, WorldState *world, real weatherMult);
EnvoyTradeReport EvaluateTradeWith(WorldState *world, Str nationID, Str partnerID);
real computeTradePactGrain(Nation *nation, WorldState *world, GreerState g);
void computeTradeCoinDetailed(Nation *nation, WorldState *world, GreerState g, real *tradeCoin, real *lostTradeCoin);
real computeTradeCoin(Nation *nation, WorldState *world, GreerState g);
GreerBreakdown EstimateGreerBreakdown(Nation *nation, WorldState *world, real weatherMult, real warDisruption);
void CalculateProductionAndMaintenance(Nation *nation, WorldState *world, real weatherMult, real warDisruption, real *out1, real *out2);
GrainBalance EstimateGrainBalance(Nation *nation, WorldState *world, real weatherMult, real warDisruption);
real patronageCost(Nation *nation);
real reformInstalment(Nation *nation);
real EstimateArmyCoinBudget(Nation *nation, WorldState *world);
StrList RunAnnualEconomy(Nation *nation, WorldState *world, RNG *rng, real weatherMult, Str weatherName);
void techFieldPointers(TechState *t, Str focus, Int * *out1, real * *out2);

// ----- envoys.go -----
void trace(Str kind, Str actorID, Str targetID);
bool askEnvoy(EnvoyPromptFn prompt, EnvoyProposal p);
void SendGift(WorldState *world, Nation *from, Nation *to, Int *gain, Int *newRel);
bool canSpend(Nation *n, real cost);
Str covertNote(WorldState *world, Nation *actor, Nation *target, CovertResult res, real seized);
void aiCovert(WorldState *world, Nation *actor, Nation *target, Str opID, Str thirdID, RNG *rng, StrList *out1, bool *out2);
void pickCovertOp(WorldState *world, Nation *actor, Nation *target, RNG *rng, Str *opID, Str *thirdID);
Nation *greatestThreat(WorldState *world, Nation *nation, StrList neighbors);
StrList runAIEnvoys(WorldState *world, Nation *nation, StrList neighbors, RNG *rng, EnvoyPromptFn prompt);
Str giftNote(WorldState *world, Nation *from, Nation *to);
StrList proposeTradeToPlayer(WorldState *world, Nation *nation, Nation *player, EnvoyPromptFn prompt);
StrList proposeAllianceToPlayer(WorldState *world, Nation *nation, Nation *player, EnvoyPromptFn prompt, Str why);

// ----- espionage.go -----
OkMsg CovertOpAvailable(WorldState *world, Str actorID, Str targetID, Str opID);
List<ThirdPartyTie> EligibleThirdParties(WorldState *world, Str playerID, Str targetID);
CovertOdds EstimateCovertOdds(WorldState *world, Str playerID, Str targetID, Str opID);
OkMsg RunCovertOperation(WorldState *world, Str targetID, Str opID, RNG *rng, Str thirdPartyID);
CovertResult RunCovertOperationBy(WorldState *world, Str actorID, Str targetID, Str opID, RNG *rng, Str thirdPartyID);
void runCovertOperation(WorldState *world, Str actorID, Str targetID, Str opID, RNG *rng, Str thirdPartyID, bool *succeededOut, bool *discoveredOut, bool *attempted, Str *message, Str *effect, real *costOut, StrList *fallout);

// ----- events.go -----
Str Pluralize(Int n, Str singular, Str plural);
Str AdvanceClimate(WorldState *world, RNG *rng);
void RollRegionalWeather(Nation *nation, WorldState *world, RNG *rng, Str *out1, real *out2, Str *out3);
StrList RollRandomEvents(Nation *nation, WorldState *world, RNG *rng);

// ----- faithwar.go -----
Str FaithWords(Str faithID);
void spreadFaith(Nation *actor, Nation *target, RNG *rng, real *out1, Str *out2);
void strikeTemples(WorldState *world, Nation *actor, Nation *target, RNG *rng, Int *priests, real *loot);
void FaithFollowing(Nation *host, Nation *other, real *share, Str *faithID);
real FifthColumnChance(Nation *attacker, Nation *defender);
void fifthColumn(WorldState *world, Nation *attacker, Nation *defender, Int *defRegulars, RNG *rng, real *wallFactor, Str *note);
void religiousStrife(Nation *nation, real *loss, Str *worstFaith);

// ----- lessons.go -----
Str RecordAttackOutcome(WorldState *world, Str attackerID, Str defenderID, bool attackerWon, bool attackerLost);
bool ReadyToAttack(WorldState *world, Nation *atk, Nation *foe, Int commit);
bool BelievesReadyToAttack(WorldState *world, Nation *atk, Nation *foe, Int commit, RNG *rng);
real peaceChance(Nation *nation, Int failed);
real DrillCeiling(Nation *nation);
real drillCeiling(Nation *nation);
void applyDrill(Nation *nation, WorldState *world, real *gain, Int *deployed);
void runAIDrill(Nation *nation, WorldState *world);

// ----- logistics.go -----
OkMsg SetCampaignSupplyMode(WorldState *world, Str campaignID, Str mode);
void campaignFieldUpkeep(Str nationID, WorldState *world, real *grain, real *coin);
bool campaignBySea(Campaign *c, Nation *atk, Nation *dfn);
bool defenderHasSeaLifeline(WorldState *world, Campaign *camp, Nation *atk, Nation *dfn);
void NavalBlockadeSeverity(Nation *nation, WorldState *world, real *severity, Str *blockaderID);
NavalBlockadeInfo GetNavalBlockadeInfo(Nation *nation, WorldState *world);
OkMsg BreakNavalBlockade(Nation *nation, WorldState *world);

// ----- marches.go -----
Int ShipsNeeded(Int troops);
bool GoesBySea(RouteInfo route, Str objective);
bool canCarryInvasion(Int ships);
void loadShips(Int troops, Int ships, Int *carried, Int *sent);
bool AimsAtFrontier(Str objective);
Str FallVerdict(WorldState *world, Nation *n, Int year);

// ----- military.go -----
bool isMuddyWeather(Str weather);
bool isHotWeather(Str weather);
Str muddyWeatherPhrase(Str weather);
Str hotWeatherPhrase(Str weather);
real effectiveCohesion(BattleSideState side);
bool CanUseChariotShock(BattleSideState side);
StrList AllowedTacticsForSide(BattleSideState side);
StrList AllowedCombatTacticsForSide(BattleSideState side);
StrList CallDefensiveAllies(WorldState *world, Str attackerID, Str defenderID);
StrList DeputySpring(WorldState *world);
RNG ActionRNG(WorldState *world, Str kind); // returns the generator by value (Go returns *RNG)
Str MilitiaThreat(WorldState *world, Str nationID);
StrList RunDeputyCapitalTurn(Nation *nation, WorldState *world, RNG *rng);
Str PickCampaignCommander(WorldState *world, Nation *nation);
real doctrineTacticFit(Str docID, Str tactic);
Str bestKeyByScore(StrList order, const SMap<real, 16> &scores);
SMap<real, 16> scoreGeneralTactics(BattleSideState me, BattleSideState enemy, Str terrain, List<BattleRoundReport> prevReports);
Str ChooseGeneralTactic(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, RNG *rng, List<BattleRoundReport> prevReports);
Str titleFirst(Str s);
void AdviseBattleTactic(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports, Str *out1, Str *out2);
BattleResult ResolveBattle(WorldState *world, BattleEvent event, RNG *rng, bool playerVisits, TacticChooserFn tacticChooser, PreBattleBriefFn preBattleBrief);
Str liberateVictorsCaptives(WorldState *world, Nation *victor, Nation *defeated);
void endCampaignAndReturnRuler(WorldState *world, Campaign *camp, StrList *notes);
StrList ApplyBattleAndCampaignOutcome(WorldState *world, Campaign *campaign, BattleResult result, RNG *rng);
StrList ConquerRealm(WorldState *world, Nation *atk, Nation *dfn);
StrList ApplyMeetingEngagementOutcome(WorldState *world, Campaign *campA, Campaign *campB, BattleResult result, RNG *rng);
StrList campaignPathNodes(Campaign *c);
void CampaignInterceptionChance(WorldState *world, Campaign *c1, Campaign *c2, real *out1, Str *out2);
bool isMilitiaEligibleObjective(Str objective);
void RefreshBattleEventForces(WorldState *world, Campaign *camp, Campaign *counterCamp, BattleEvent *ev);
void RefreshDefenderMilitiaOnEvent(WorldState *world, Campaign *camp, BattleEvent *ev);
CampaignBattlePair buildSingleCampaignBattlePair(WorldState *world, Campaign *camp);
CampaignBattlePair buildMeetingEngagementPair(WorldState *world, Campaign *c1, Campaign *c2, Str sharedTerrain);
List<CampaignBattlePair> BuildBattleEvents(WorldState *world);
List<CampaignBattlePair> BuildBattleEventsWithInterceptions(WorldState *world, RNG *rng);
OkMsg EvaluateTransitPermission(WorldState *world, Str attackerID, Str targetID, Str transitID);
void ensureWarState(WorldState *world, Str attackerID, Str defenderID, bool *out1, Str *out2, StrList *out3);
OkMsg LaunchPlayerCampaign(WorldState *world, Str targetID, Str objective, Int troops, Int fleet, bool rulerGoesWithArmy, Str transitID, bool forcePassage);

// ----- models.go -----
bool ValidWorksFocus(Str v);
void initialWorksWeights(Str nationID, real *roads, real *canals, real *aqueducts, real *harbors);
Str FormatPopK(real k);
Str DefaultServiceTerm(Str doctrineID);
Str DefaultCaptivePolicy(Str nationID, Str slaveryPolicy);
NationPair MakePair(Str a, Str b);
Str CleanRulerName(Str name);

// ----- mounted.go -----
bool HasHorseTradePartner(Nation *nation, WorldState *world);
Int MaxFastCavalry(Nation *nation, WorldState *world);
Int MaxChariots(Nation *nation);
void MountedUpkeep(Nation *nation, real *coin, real *grain, real *greerMaint);
void QuoteFastCavalryCost(Nation *nation, WorldState *world, Int amount, real *out1, real *out2);
OkMsg RecruitFastCavalry(Nation *nation, WorldState *world, Int amount);
OkMsg DisbandFastCavalry(Nation *nation, WorldState *world, Int amount);
OkMsg BuildChariots(Nation *nation, WorldState *world, Int count);
OkMsg DisbandChariots(Nation *nation, WorldState *world, Int count);
void attachMountedToCampaign(WorldState *world, Nation *nation, Str objective, Int troops, Int availTroops, Int *cavCommit, Int *chCommit);

// ----- politics.go -----
OkMsg RewardOfficer(Nation *nation, WorldState *world, Str role);
General replaceFallenOrRetiredGeneral(Nation *nation, RNG *rng, real baseLoyalty);
Deputy replaceRetiredOrOustedDeputy(Nation *nation, RNG *rng, real baseLoyalty);
StrList applyPostBattleGeneralPolitics(Nation *winner, Nation *loser, bool winnerRulerPresent, bool loserRulerPresent, Str winnerGeneralName, Str loserGeneralName, bool overwhelming, RNG *rng);
StrList handleCareerVeteranRetirement(Nation *nation, Int careerOut);
StrList RunAnnualPolitics(Nation *nation, WorldState *world, RNG *rng);

// ----- provinces.go -----
Str ProvinceKindLabel(Str kind);
bool isProvinceOwnerAlive(WorldState *world, Str ownerID);

// ----- religion.go -----
Str thePriesthood(Str name);
TempleState InitDefaultReligion(Str nationID);
bool ReligionsShareParent(Str a, Str b);
real ReligiousBattleMoraleBonus(Nation *n, Nation *enemy);
void ReligiousTechModifier(Nation *n, Str focus, real *out1, Str *out2);
StrList RunAnnualReligion(Nation *nation, WorldState *world, RNG *rng, Str weatherName, real weatherMult);
ReligiousRequest *generatePriesthoodRequest(Nation *nation, WorldState *world, RNG *rng);
Str CheckConquestUrgeFulfilled(WorldState *world, Nation *conqueror, Nation *defeated);
OkMsg SetReligiousPolicyAction(Nation *nation, Str policy);
OkMsg DonateToTemplesAction(Nation *nation, WorldState *world);
OkMsg SponsorTempleProjectAction(Nation *nation, WorldState *world);
OkMsg HoldSacredRitesAction(Nation *nation, WorldState *world);
OkMsg MissionaryEffortAction(Nation *nation, WorldState *world, RNG *rng);
OkMsg AnswerReligiousRequestAction(Nation *nation, WorldState *world, bool accept);
OkMsg AdoptStateReligionAction(Nation *nation, WorldState *world, Str newRelID);
void sponsorHomeMission(Nation *nation, RNG *rng, real *shifted, real *stabHit);
void RunAIReligionPolicy(Nation *nation, WorldState *world, RNG *rng);

// ----- rng.go -----
inline Str FormatComma(Int n) { return fmtComma(n); }
Str FormatObjective(Str obj);

// ----- sickness.go -----
campRisk riskFor(Campaign *c);
real campCare(Nation *n);

// ----- simulation.go -----
// simTurnActionUsed reports whether key is among the actions taken this year (port helper, used
// by both halves of the translation).
bool simTurnActionUsed(WorldState *world, Str key);
// g_traceHook, when set, is called with the world at each stage of SimulateYear (a test aid).
extern void (*g_traceHook)(WorldState *world, Str where);
OkMsg RecruitTroops(Nation *nation, Int amount);
OkMsg DisbandTroops(Nation *nation, WorldState *world, Int amount);
OkMsg SetServiceTerm(Nation *nation, WorldState *world, Str term);
OkMsg RaiseMilitia(Nation *nation, WorldState *world, Str objective, Int amount);
void StandDownMilitia(Nation *nation, Int *out1, Str *out2);
Int ShouldAIRaiseMilitia(WorldState *world, Nation *dfn, Campaign *camp, BattleEvent ev);
OkMsg EnslavePrisonersAction(WorldState *world, Str nationID);
OkMsg FreeEligiblePrisonersAction(WorldState *world, Str nationID);
OkMsg ManumitForeignSlavesAction(WorldState *world, Str nationID);
real GrainPrice(Nation *nation, WorldState *world);
OkMsg BuyGrain(Nation *nation, WorldState *world, real amountK);
real grainMarketDepth(Nation *nation, WorldState *world);
real baseGrainSellPrice(Nation *nation, WorldState *world);
void QuoteGrainSale(Nation *nation, WorldState *world, real amountK, real *sellAmt, real *proceeds, real *avgPrice, real *endFactor);
Str GrainMarketNote(Nation *nation, WorldState *world);
OkMsg SellGrain(Nation *nation, WorldState *world, real amountK);
OkMsg BuildGranaries(Nation *nation, WorldState *world);
OkMsg InvestInAgriculture(Nation *nation, WorldState *world);
OkMsg HoldCivicFestival(Nation *nation, WorldState *world);
OkMsg BuildWarships(Nation *nation, Int count, WorldState *world = 0);
OkMsg StrengthenFortifications(Nation *nation, WorldState *world);
OkMsg DrillArmy(Nation *nation, WorldState *world);
OkMsg StartMilitaryReform(Nation *nation, Str targetDoctrineID);
OkMsg AppointNewDeputy(Nation *nation, Int idx);
OkMsg AppointNewGeneral(Nation *nation, Int idx);
PeaceEvaluation EvaluatePeaceWillingness(WorldState *world, Str playerID, Str targetID, real indemnity);
PrisonerExchangeEval EvaluatePrisonerExchange(WorldState *world, Str playerID, Str targetID, Str mode);
OkMsg PrisonerExchangeAction(WorldState *world, Str targetID, Str mode, RNG *rng);
Str concludePeace(WorldState *world, Nation *player, Nation *target);
OkMsg DiplomacyAction(WorldState *world, Str targetID, Str action, RNG *rng);
bool firstAsking(WorldState *world, Str request);
bool containsAny(Str s, StrList keywords);
YearSummary SimulateYear(WorldState *world, SimulateOptions opts);

// ----- works.go -----
real AqueductCoverage(Nation *n);
real applyWorksChange(GreerState *g, Str nationID, Str focus, real change);
void QuoteCommissionPublicWork(Nation *nation, WorldState *world, Str kind, WorkCommissionQuote *out1, bool *out2);
OkMsg CommissionPublicWork(Nation *nation, WorldState *world, Str kind);
real worksChange(GreerState g, Str stance, real surplus, real maint);
void wearResources(Nation *nation, WorldState *world, Int activeWars);
void quoteRepairs(Nation *nation, WorldState *world, real *points, real *coin, real *timber);
OkMsg fundRepairs(Nation *nation, WorldState *world);
OkMsg PayForRepairs(Nation *nation, WorldState *world);
real margin(Nation *nation, WorldState *world);
List<real> projectMargins(Nation *nation, WorldState *world, Str stance, Int years);
Str networkExtentWord(real v);
WorksReport ReportOnWorks(WorldState *world, Nation *nation);
List<WorksHelp> worksHelp(WorldState *world, Nation *n, GreerBreakdown now);
real rankGain(real gain, bool slow);
Str sizeWord(real share);

// ----- world_data.go -----
StrList OrderedNeighbors(Str src);
bool IsDirectNeighbor(Str src, Str dst);
List<RouteInfo> FindTransitRoutes(Str src, Str dst, bool allowSea);
RouteInfo GetRouteInfo(Str src, Str dst);
void CreateInitialNations(NationTable *nations);
void initialNations(NationTable *nations);
void CreateInitialRelations(NationMatrix<Int> *rel);
WorldState *CreateNewWorld(Str playerID, Str chosenDoctrineID, i64 seed, Int maxYears, Str *err);

#endif
