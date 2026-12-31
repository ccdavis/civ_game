// chronicle.h - a prototype for every function of the Go chronicle package (internal/chronicle),
// which turns the engine's flat log lines into the things the game tells as a story: the
// steward's spring briefing, the year-end chronicle, and the closing epitaph.
//
// In Go these are written `chronicle.X`, and the game's own names `game.X`; here everything is
// in one namespace. The structs are in chronicle_types.h.
#ifndef KALYRIA_CHRONICLE_H
#define KALYRIA_CHRONICLE_H

#include "api.h"
#include "chronicle_types.h"

// ----- chronicle.go -----
Str ScrubMenuRefs(Str s);
Str titleCaseRun(Str run);
Str CleanNote(Str line);
// PORT-NOTE: Go's parameter is named `short`, a C++ keyword; it is `short_` here.
Str firstPerson(Str s, Str short_);
// PORT-NOTE: CleanEntry is not in the Go package: it is the body of CleanEntries' loop, cleaning
// one chronicle entry, so that a front end short of memory can clean and print the chronicle one
// entry at a time (inside a TmpScope) rather than hold every cleaned line at once.
Str CleanEntry(Str l);
StrList CleanEntries(StrList lines);
void plainDecline(Str raw, Str who, Str *out1, bool *out2);
StrList CleanLines(StrList lines);
Str joinNames(StrList names);
Str plural(Int n, Str one, Str many);
Str ObjectivePhrase(Str obj);
List<BriefItem> Briefing(WorldState *w, Nation *p);
YearStart *CaptureYearStart(WorldState *w, Nation *p);
StrList aliveIDs(WorldState *w);
SMap<Str, 32> provinceOwnersByName(WorldState *w);
Str TerrainPhrase(Str terrain);
Str lossPhrase(Int lost, Int captured);
BattleStory battleStory(WorldState *w, Str pid, BattleResult br);
bool marchingOnUs(StrList notes, Str dispatchLine);
Str foreignBattleLine(WorldState *w, BattleResult br);
extern const Str bookkeepingMarkers[];
extern const int bookkeepingMarkers_COUNT;
bool isBookkeeping(Str line);
// PORT-NOTE: Go's chronicle.containsAny; renamed because core.h and api.h each have a containsAny.
bool containsAnyOf(Str s, const StrList &subs);
void rankPlayerNote(Str raw, Nation *p, Int *out1, Str *out2);
Int rankWorldNote(Str raw);
Str fmtK(real v);
Str deltaTone(real before, real after, real slack);
List<Delta> buildDeltas(YearStart *ys, WorldState *w, Nation *p);
Story *BuildStory(WorldState *w, Nation *p, YearStart *ys, YearSummary sum);
Story *BuildCLIStory(WorldState *w, Nation *p, YearStart *ys, YearSummary sum);
Str storyHeadline(WorldState *w, Nation *p, YearStart *ys, YearSummary sum, Story *st);
Int rankMoment(Str raw);
Epitaph *BuildEpitaph(WorldState *w, Nation *p);
extern const Str collapseStageNames[];
extern const int collapseStageNames_COUNT;
Str StageLabel(Int stage);

// ----- battlechart.go -----
BattleChart *RoundChart(BattleSideState me, BattleSideState foe, List<BattleRoundReport> fought);
BattleChart *ResultChart(WorldState *w, Str pid, BattleResult br);
BattleChart *wholeBattle(Str foe, bool playerAttacks, BattleResult br);

#endif
