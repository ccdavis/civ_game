// cli.h - the text front end: the Go game's internal/cli package.
//
// The front end prints lines and reads lines, nothing more, so it runs unchanged on a DOS
// console, over a serial line, or under a screen reader.
#ifndef KALYRIA_CLI_H
#define KALYRIA_CLI_H

#include "api.h"
#include "chronicle.h"
#include "art.h"
#include "save.h"

// Style provides optional ANSI terminal styling.
struct Style {
    bool On;

    Style() : On(false) {}

    Str wrap(Str code, Str text) const;
    Str Bold(Str t) const;
    Str Gold(Str t) const;
    Str Cyan(Str t) const;
    Str Green(Str t) const;
    Str Red(Str t) const;
    Str Dim(Str t) const;
};

// NewStyle enables ANSI styling only when requested and output is a terminal.
Style NewStyle(bool useColor, FILE *out);
bool isTerminalWriter(FILE *f);
bool isTerminalReader(FILE *f);

struct optionChoice {
    Str key;
    Str desc;

    optionChoice() : key(""), desc("") {}
    optionChoice(Str k, Str d) : key(k), desc(d) {}
};

// Config configures a CLI instance.
struct Config {
    bool UseColor;
    bool Verbose;
    Str SaveDir;
    FILE *In;
    FILE *Out;

    Config() : UseColor(false), Verbose(true), SaveDir(""), In(0), Out(0) {}
};

// CLI runs the interactive text interface for Kalyria.
//
// Go's c.printf and c.println are outf and outln here. Go's generic PickIndexed is PickIndex,
// which returns the chosen position (from 0) or -1.
struct CLI {
    ::Style Style;
    Str SaveDir;
    WorldState *World;

    FILE *in;
    FILE *out;
    bool isTTYIn;
    bool Verbose;

    CLI() : SaveDir(""), World(0), in(0), out(0), isTTYIn(false), Verbose(true) {}

    void outf(const char *format, ...) PRINTF_LIKE(2, 3);
    void outln(Str line);
    Str Ask(Str prompt);
    void pause(Str msg);
    void hr(Str ch, Int width);
    Int PickIndex(Str prompt, Int count);
    // setWorld makes w the world being played, freeing the one before it.
    void setWorld(WorldState *w);
    // endChronicle frees the world when play returns to the title screen.
    void endChronicle();

    void Run(Str loadPath, i64 *seed);
    bool setupNewGame(i64 *seed);
    Str mainLoop();
    void printBriefing(WorldState *w, Nation *p);
    void describe(Str words);
    Str toned(Str tone, Str line);
    void printBanner(WorldState *w, Nation *p);
    Str fieldCampMenu(WorldState *w, Nation *p);
    Str leave(WorldState *w, Str choice);
    Str capitalCouncilMenu(WorldState *w, Nation *p);
    void menuDomestic(WorldState *w, Nation *p);
    void menuWorks(WorldState *w, Nation *p);
    void menuCommissionWork(WorldState *w, Nation *p);
    void printWorks(WorksReport r);
    void menuCaptives(WorldState *w, Nation *p);
    void menuTech(Nation *p);
    void menuReligion(WorldState *w, Nation *p);
    void menuMilitary(WorldState *w, Nation *p);
    void menuMountedArms(WorldState *w, Nation *p);
    void launchCampaignFlow(WorldState *w, Nation *p, Nation *target);
    void campaignSupplyFlow(WorldState *w, Nation *p);
    void recallCampaignFlow(WorldState *w, Nation *p);
    void reformDoctrineFlow(Nation *p);
    void appointOfficialFlow(WorldState *w, Nation *p);
    void menuDiplomacy(WorldState *w, Nation *p);
    void PrisonerExchangeFlow(WorldState *w, Nation *p, Nation *target, RNG *rng);
    void covertOpsFlow(WorldState *w, Nation *p, Nation *target, RNG *rng);
    void PrintPreBattleBrief(Str modifiersSummary, Str navalReport);
    bool PromptTransitRequest(Str attackerID, Str targetID, Int troops, bool canGoAround);
    bool PromptEnvoy(EnvoyProposal pr);
    void AnnounceIncomingBattle(BattleEvent ev, Campaign *camp);
    void printAway();
    Int PromptRaiseMilitia(BattleEvent ev, Campaign *camp, MilitiaCapability cap);
    bool PromptVisitBattlefield(BattleEvent ev, Campaign *camp);
    bool PromptPostVisitStay(Campaign *camp);
    Str PromptBattleTactic(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports);
    void printYearSummary(YearSummary s, Story *story);
    void showLedger(WorldState *w, Nation *p);
    void showChronicle(WorldState *w);
    bool saveOrLoadSubmenu(WorldState *w);
    void saveMenu(WorldState *w);
    bool loadMenu();
    void printEndgameChronicle(WorldState *w);
    Str pickOption(Str title, List<optionChoice> options, Str current);
    void printResult(bool ok, Str msg);
};

// NewCLI creates a configured Kalyria CLI.
CLI *NewCLI(Config cfg);

// g_cli is the one front end. The simulation's callbacks are plain function pointers, so the
// functions given to it reach the front end through this.
extern CLI *g_cli;

// atoiStrict is strconv.Atoi, and parseFloatStrict is strconv.ParseFloat(s, 64): each reports
// whether the whole string was a number.
bool atoiStrict(Str s, Int *out);
bool parseFloatStrict(Str s, real *out);

// RenderASCIIMap is in asciimap.cpp.
Str RenderASCIIMap(WorldState *world);

#endif
