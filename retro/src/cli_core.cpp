// cli_core.cpp - translation of the first part of internal/cli/cli.go (through toned) and of
// internal/cli/style.go: input and output, the title screen, new-game setup, the yearly loop.
#include "cli.h"
#if defined(KALYRIA_EXTSTR)
#include "strpool.h"
#endif

#include <time.h>
#if defined(__WATCOMC__) || defined(__TURBOC__)
#include <io.h>
#else
#include <unistd.h>
#endif

CLI *g_cli = 0;

// ---------------------------------------------------------------------------
// Style (style.go)
// ---------------------------------------------------------------------------

// NewStyle enables ANSI styling only when requested and output is a terminal.
Style NewStyle(bool useColor, FILE *out) {
    Style s;
    s.On = useColor && isTerminalWriter(out);
    return s;
}

bool isTerminalWriter(FILE *f) { return f != 0 && isatty(fileno(f)) != 0; }

bool isTerminalReader(FILE *f) { return f != 0 && isatty(fileno(f)) != 0; }

Str Style::wrap(Str code, Str text) const {
    if (!On) {
        return text;
    }
    return sfmt("\033[%sm%s\033[0m", code, text);
}

Str Style::Bold(Str t) const { return wrap("1", t); }
Str Style::Gold(Str t) const { return wrap("1;33", t); }
Str Style::Cyan(Str t) const { return wrap("36", t); }
Str Style::Green(Str t) const { return wrap("32", t); }
Str Style::Red(Str t) const { return wrap("1;31", t); }
Str Style::Dim(Str t) const { return wrap("2", t); }

// ---------------------------------------------------------------------------
// The front end and its input and output
// ---------------------------------------------------------------------------

// NewCLI creates a configured Kalyria CLI.
CLI *NewCLI(Config cfg) {
    FILE *in = cfg.In;
    if (in == 0) {
        in = stdin;
    }
    FILE *out = cfg.Out;
    if (out == 0) {
        out = stdout;
    }
    Str saveDir = cfg.SaveDir;
    if (sempty(saveDir)) {
        saveDir = "saves";
    }
    CLI *c = new CLI;
    if (!c) fatal("out of memory");
    c->Style = NewStyle(cfg.UseColor, out);
    c->SaveDir = keep(saveDir);
    c->in = in;
    c->out = out;
    c->isTTYIn = isTerminalReader(in);
    c->Verbose = cfg.Verbose;
    g_cli = c;
    return c;
}

// PORT-NOTE: all output passes through here, so that a DOS build can turn the few characters
// the game uses beyond ASCII (the dash, the bullet) into ones the PC's character set has.
LOCAL void writeText(FILE *f, Str s) {
#if defined(KALYRIA_EXTSTR)
    TmpScope scope;
    s = strResolve(s);
#endif
#if defined(__WATCOMC__) || defined(__TURBOC__)
    char obuf[128];
    unsigned olen = 0;
    for (const unsigned char *p = (const unsigned char *)s; *p; p++) {
        if (olen >= sizeof(obuf) - 2) {
            fwrite(obuf, 1, olen, f);
            olen = 0;
        }
        if (p[0] == 0xE2 && p[1] == 0x80 && (p[2] == 0x94 || p[2] == 0x93)) { // em dash, en dash
            obuf[olen++] = '-';
            if (p[2] == 0x94) obuf[olen++] = '-';
            p += 2;
        } else if (p[0] == 0xE2 && p[1] == 0x80 && p[2] == 0xA2) { // bullet
            obuf[olen++] = '*';
            p += 2;
        } else if (p[0] == 0xE2 && p[1] == 0x80 && p[2] == 0x99) { // right single quote
            obuf[olen++] = '\'';
            p += 2;
        } else if (p[0] == 0xE2 && p[1] == 0x88 && p[2] == 0x92) { // minus sign
            obuf[olen++] = '-';
            p += 2;
        } else {
            obuf[olen++] = (char)*p;
        }
    }
    if (olen > 0) fwrite(obuf, 1, olen, f);
#else
    fputs(s, f);
#endif
}

void CLI::outf(const char *format, ...) {
    TmpScope scope;
    va_list ap;
    va_start(ap, format);
    Str s = svfmt(format, ap);
    va_end(ap);
    writeText(out, s);
}

void CLI::outln(Str line) {
    writeText(out, line);
    fputc('\n', out);
}

// Ask prints a prompt and reads one trimmed line; returns "q" on EOF.
Str CLI::Ask(Str prompt) {
    if (sempty(prompt)) {
        prompt = "> ";
    }
    outf("%s", Style.Gold(prompt));
    fflush(out);
    // PORT-NOTE: the Go game reads a line of any length; here a line is cut at 255 characters
    // and the rest of an over-long line is thrown away.
    char buf[256];
    if (fgets(buf, sizeof buf, in) == 0) {
        return "q";
    }
    size_t n = strlen(buf);
    if (n > 0 && buf[n - 1] != '\n') {
        int ch;
        while ((ch = fgetc(in)) != EOF && ch != '\n') {
        }
    }
    return strimSpace(scat(buf, ""));
}

void CLI::pause(Str msg) {
    if (sempty(msg)) {
        msg = "Press Enter to continue...";
    }
    if (isTTYIn) {
        outf("%s", Style.Dim(msg));
        fflush(out);
        int ch;
        while ((ch = fgetc(in)) != EOF && ch != '\n') {
        }
    }
}

void CLI::hr(Str ch, Int width) {
    if (sempty(ch)) {
        ch = "=";
    }
    if (width <= 0) {
        width = 78;
    }
    outln(Style.Dim(srepeat(ch, (int)width)));
}

// atoiStrict is strconv.Atoi: the whole string must be a decimal integer.
bool atoiStrict(Str s, Int *out) {
    const char *p = s;
    bool neg = false;
    if (*p == '+' || *p == '-') {
        neg = *p == '-';
        p++;
    }
    if (*p < '0' || *p > '9') return false;
    Int v = 0;
    for (; *p >= '0' && *p <= '9'; p++) {
        if (v > 100000000L) return false;
        v = v * 10 + (*p - '0');
    }
    if (*p != 0) return false;
    *out = neg ? -v : v;
    return true;
}

// parseFloatStrict is strconv.ParseFloat(s, 64): the whole string must be a number.
bool parseFloatStrict(Str s, real *out) {
    if (s[0] == 0) return false;
#if defined(KALYRIA_FIXED)
    const char *p = s;
    bool neg = false;
    if (*p == '+' || *p == '-') {
        neg = *p == '-';
        p++;
    }
    bool haveDigit = false;
    long ip = 0;
    while (*p >= '0' && *p <= '9') {
        haveDigit = true;
        if (ip > 2000000L) return false;
        ip = ip * 10L + (*p - '0');
        p++;
    }
    long fp = 0, fdiv = 1;
    if (*p == '.') {
        p++;
        while (*p >= '0' && *p <= '9') {
            haveDigit = true;
            if (fdiv < 10000L) {
                fp = fp * 10L + (*p - '0');
                fdiv *= 10L;
            }
            p++;
        }
    }
    if (!haveDigit || *p != 0) return false;
    long raw = (ip << FX_SHIFT) + ((fp * (long)FX_ONE + (fdiv >> 1)) / fdiv);
    *out = fxRaw(neg ? -raw : raw);
    return true;
#else
    char *end = 0;
    real v = strtod(s, &end);
    if (end == s || *end != 0) return false;
    *out = v;
    return true;
#endif
}

// PickIndex prompts the user to select 1..count and returns the position chosen, from 0, or -1
// if cancelled or invalid. (Go: the generic PickIndexed, which returns the item itself.)
Int CLI::PickIndex(Str prompt, Int count) {
    if (count == 0) {
        return -1;
    }
    Str raw = Ask(prompt);
    Int idx;
    if (!atoiStrict(raw, &idx) || idx < 1 || idx > count) {
        return -1;
    }
    return idx - 1;
}

// PORT-NOTE: endChronicle is called when play returns to the title screen. The Go game leaves
// the finished world to its garbage collector; here it is freed at once, with the memory its
// temporaries held, so that the next chronicle has the room.
void CLI::endChronicle() {
    setWorld(0);
    tmpGiveBack();
}

void CLI::setWorld(WorldState *w) {
    if (World != w) {
        delete World;
    }
    World = w;
}

// ---------------------------------------------------------------------------
// Startup & New Game Setup
// ---------------------------------------------------------------------------

LOCAL void Run_printTitleMenu(CLI *c) {
    c->outln("\n  [1] Begin New Chronicle");
    c->outln("  [2] Load Saved Chronicle");
    c->outln("  [3] View Reference Map of Kalyria");
#if !defined(KALYRIA_CHECK)
    c->outf("  [v] Text Detail: %s (toggle Brief / Verbose)\n", c->Verbose ? "Verbose" : "Brief");
#endif
    c->outf("  [q] Quit\n\n");
}

// Run starts the Kalyria CLI, optionally loading a save file directly or using a fixed RNG seed.
void CLI::Run(Str loadPath, i64 *seed) {
    if (!sempty(loadPath)) {
        Str err = "";
        WorldState *w = LoadWorld(loadPath, &err);
        if (!sempty(err)) {
            outln(Style.Red(sfmt("Failed to load save '%s': %s", loadPath, err)));
            return;
        }
        setWorld(w);
        outln(Style.Green(sfmt("Loaded save from %s (Year %ld).", loadPath, World->Year)));
        if (seq(mainLoop(), "quit")) {
            return;
        }
    }

    hr("=", 78);
    outln(Style.Gold("  KALYRIA: CHRONICLES OF THE LONG DESCENT"));
    outln(Style.Dim("  A Chronicle of Classical States, Their Grandeur, and Their Long Descent"));
    hr("=", 78);
    Run_printTitleMenu(this);

    for (;;) {
        TmpScope scope;
        Str choice = slower(Ask("Select option: "));
        if (seq(choice, "1") || seq(choice, "")) {
            if (!setupNewGame(seed) || seq(mainLoop(), "quit")) {
                return;
            }
            endChronicle();
            Run_printTitleMenu(this);
        } else if (seq(choice, "2")) {
            if (loadMenu() && seq(mainLoop(), "quit")) {
                return;
            }
            endChronicle();
            Run_printTitleMenu(this);
        } else if (seq(choice, "3")) {
            outln(RenderASCIIMap(0));
            // PORT-NOTE: the Go game also writes an SVG map here; the port has no SVG map.
            Run_printTitleMenu(this);
#if !defined(KALYRIA_CHECK)
        } else if (seq(choice, "v")) {
            Verbose = !Verbose;
            printResult(true, sfmt("Text detail switched to %s.", Verbose ? "Verbose" : "Brief"));
            Run_printTitleMenu(this);
#endif
        } else if (seq(choice, "q")) {
            return;
        }
    }
}

// setupNewGame asks for a realm and a military tradition and begins a chronicle; false if the player left.
bool CLI::setupNewGame(i64 *seed) {
    TmpScope scope;
    if (Verbose) {
        outln(scat("\n", Style.Bold(WorldOverview)));
    }
    outln(RenderASCIIMap(0));
    // PORT-NOTE: no SVG map is written (see Run).
    pause("");
    tmpReset();
    tmpGiveBack();

    Str chosenNID = "";
    Str chosenDocID = "";
    {
        NationTable nations;
        CreateInitialNations(&nations);

        outln(scat("\n", Style.Gold("CHOOSE YOUR CIVILIZATION")));
        hr("-", 78);
        int i;
        for (i = 0; i < NATION_COUNT; i++) {
            TmpScope rowScope;
            Str nid = NationOrder[i];
            Nation *n = nations.get(nid);
            const MilitaryDoctrine &doc = Doctrines(n->DoctrineID);
            TempleState defRel = InitDefaultReligion(nid);
            const ReligionSpec &relSpec = Religions(defRel.StateReligionID);
            if (!Verbose) {
                outf("  [%d] %s -- %s | Prov:%ld Pop:%s Soil:%.0f Cap:%.0f | %s\n",
                     i + 1, Style.Bold(n->Name), n->Capital, n->Provinces,
                     FormatPopK(n->TotalPopulation()), n->Greer.SoilFertility,
                     n->Greer.Capital, doc.Name);
            } else {
                outf(
                    "  [%d] %s \xE2\x80\x94 Capital: %s (%s)\n"
                    "      Region: %s\n"
                    "      %s\n"
                    "      Provinces: %ld | Pop: %s (Slaves %.0f%%, Monetized %.0f%%) | Soil %.0f | Capital %.0f | Native Doctrine: %s\n"
                    "      Faith: %s (Inf %.0f) | Traits: Attractive %ld/10 | Friendly %ld/10 | Warlike %ld/10 | Industrious %ld/10 | Cunning %ld/10\n\n",
                    i + 1, Style.Bold(n->Name), n->Capital, n->CurrencyName,
                    n->RegionDesc, n->SocietyDesc,
                    n->Provinces, FormatPopK(n->TotalPopulation()), n->SlaveRatio() * 100, n->Monetization * 100,
                    n->Greer.SoilFertility, n->Greer.Capital, doc.Name,
                    relSpec.ShortName, defRel.PriesthoodInfluence,
                    n->Attractiveness, n->Friendliness, n->Warlikeness, n->Industriousness, n->Guile);
            }
        }

        while (sempty(chosenNID)) {
            TmpScope askScope;
            Str raw = Ask(sfmt("Pick a civilization (1-%d): ", (int)NATION_COUNT));
            if (seq(slower(raw), "q")) {
                return false;
            }
            Int idx;
            if (atoiStrict(raw, &idx) && idx >= 1 && idx <= NATION_COUNT) {
                chosenNID = NationOrder[idx - 1];
            } else {
                outln("Please enter a valid number.");
            }
        }

        Nation *chosenNation = nations.get(chosenNID);
        const MilitaryDoctrine &nativeDoc = Doctrines(chosenNation->DoctrineID);

        {
            TmpScope hdrScope;
            outln(scat("\n", Style.Gold(sfmt("CHOOSE STARTING MILITARY DOCTRINE FOR %s", supper(chosenNation->Name)))));
            outln(Style.Dim(
                "You may adopt your realm's native tradition or forge a different military model at the start.\n"
                "(Reforming your military later is possible, but takes 4\xE2\x80\x93" "7 years and heavy coin!)"));
            hr("-", 78);
        }
        for (i = 0; i < DOCTRINE_COUNT; i++) {
            TmpScope rowScope;
            Str did = DoctrineOrder[i];
            const MilitaryDoctrine &d = Doctrines(did);
            Str tag = "";
            if (seq(did, nativeDoc.ID)) {
                tag = Style.Green(" [NATIVE]");
            }
            if (!Verbose) {
                outf("  [%d] %s%s\n      + %s\n      - %s\n",
                     i + 1, Style.Bold(d.Name), tag, d.Strengths, d.Weaknesses);
            } else {
                outf(
                    "  [%d] %s%s\n"
                    "      Org: %s\n"
                    "      %s\n"
                    "      Ratings -> Heavy:%.2f Light:%.2f Cav:%.2f Navy:%.2f Siege:%.2f | Standing:%.0f%% Merc:%.0f%%\n"
                    "      + %s\n"
                    "      - %s\n\n",
                    i + 1, Style.Bold(d.Name), tag, d.Organization, d.Description,
                    d.HeavyInfantry, d.LightInfantry, d.Cavalry, d.Naval, d.Siege,
                    d.StandingRatio * 100, d.MercenaryReliance * 100, d.Strengths, d.Weaknesses);
            }
        }

        chosenDocID = nativeDoc.ID;
        for (;;) {
            TmpScope askScope;
            Str raw = Ask(sfmt("Select doctrine (1-%d, or Enter for native %s): ", (int)DOCTRINE_COUNT, nativeDoc.ID));
            if (seq(slower(raw), "q")) {
                return false;
            }
            if (sempty(raw)) {
                break;
            }
            Int idx;
            if (atoiStrict(raw, &idx) && idx >= 1 && idx <= DOCTRINE_COUNT) {
                chosenDocID = DoctrineOrder[idx - 1];
                break;
            }
            outln("Please enter a valid number or press Enter.");
        }
    }
    // Free the preview NationTable and all setup temporaries before allocating the real WorldState.
    tmpReset();
    tmpGiveBack();

    i64 gameSeed;
    if (seed != 0) {
        gameSeed = *seed;
    } else {
        // PORT-NOTE: Go draws the seed from its global random source; here it comes from the clock.
        gameSeed = (i64)(100 + (long)((unsigned long)time(0) % 999900UL));
    }
    Str err = "";
    WorldState *w = CreateNewWorld(chosenNID, chosenDocID, gameSeed, 50, &err);
    if (!sempty(err)) {
        outln(Style.Red(err));
        return false;
    }
    setWorld(w);
    outln(Style.Green(sfmt(
        "\nYou now rule %s under the %s tradition!",
        World->Nations.get(chosenNID)->Name, Doctrines(chosenDocID).Name)));
    pause("");
    return true;
}

// ---------------------------------------------------------------------------
// Main Annual Loop
// ---------------------------------------------------------------------------

// The simulation calls the front end through plain function pointers.
// PORT-NOTE: each of these frees the temporaries it made (TmpScope) before it returns: the
// screens they print make many, and over a year with several battles they would pile up.
// What they return is a number, a yes or no, or (the tactic) a string from the game's
// tables, so nothing they made is needed afterwards.
LOCAL bool cbVisitPrompt(BattleEvent ev, Campaign *camp) {
    TmpScope scope;
    return g_cli->PromptVisitBattlefield(ev, camp);
}
LOCAL Str cbTacticChooser(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports) {
    TmpScope scope;
    return g_cli->PromptBattleTactic(me, enemy, terrain, roundNum, prevReports);
}
LOCAL bool cbPostVisitStay(Campaign *camp) {
    TmpScope scope;
    return g_cli->PromptPostVisitStay(camp);
}
LOCAL void cbBattleAnnounce(BattleEvent ev, Campaign *camp) {
    TmpScope scope;
    g_cli->AnnounceIncomingBattle(ev, camp);
}
LOCAL void cbPreBattleBrief(Str modifiersSummary, Str navalReport) {
    TmpScope scope;
    g_cli->PrintPreBattleBrief(modifiersSummary, navalReport);
}
LOCAL bool cbTransitPrompt(Str attackerID, Str targetID, Int troops, bool canGoAround) {
    TmpScope scope;
    return g_cli->PromptTransitRequest(attackerID, targetID, troops, canGoAround);
}
LOCAL Int cbMilitiaPrompt(BattleEvent ev, Campaign *camp, MilitiaCapability cap) {
    TmpScope scope;
    return g_cli->PromptRaiseMilitia(ev, camp, cap);
}
LOCAL bool cbEnvoyPrompt(EnvoyProposal p) {
    TmpScope scope;
    return g_cli->PromptEnvoy(p);
}

// mainLoop plays the chronicle year by year. It returns "quit" to leave the game, or "title" when the
// chronicle has ended or the player goes back to the title screen.
Str CLI::mainLoop() {
    for (;;) {
        // Return any spare arena blocks from the previous year to the heap.
        tmpGiveBack();
        // PORT-NOTE: each year's temporaries are freed when the year is over.
        TmpScope scope;
        WorldState *w = World;
        Nation *p = w->Nations.get(w->PlayerID);
        if (w->GameOver) {
            printEndgameChronicle(w);
            if (!p->Alive || !seq(slower(Ask("Continue governing in Endless Mode? (y/n): ")), "y")) {
                return "title";
            }
            w->EndlessMode = true;
            w->GameOver = false;
            continue;
        }
        Str outcome = "";
        {
            // PORT-NOTE: the spring's temporaries are freed before the year is simulated, to
            // leave the year more room. The menus answer with one of a few fixed words
            // ("advance", "reload", "title", "quit"), never a temporary.
            TmpScope spring;
            printBanner(w, p);
            if (!seq(p->RulerLocation, "capital")) {
                StrList deputyLines = DeputySpring(w);
                outln(scat("\n", Style.Cyan(sjoin(deputyLines, "\n"))));
                outcome = fieldCampMenu(w, p);
            } else {
                printBriefing(w, p);
                outcome = capitalCouncilMenu(w, p);
            }
        }
        tmpGiveBack();
        if (seq(outcome, "quit")) {
            return "quit";
        }
        if (seq(outcome, "title")) {
            return "title";
        }
        if (seq(outcome, "reload")) {
            continue;
        }

        YearStart *before = CaptureYearStart(w, p);
        SimulateOptions opts;
        opts.VisitPrompt = cbVisitPrompt;
        opts.TacticChooser = cbTacticChooser;
        opts.PostVisitStay = cbPostVisitStay;
        opts.DeputyAlreadyRan = true; // this spring, above, if the ruler was away
        opts.BattleAnnounce = cbBattleAnnounce;
        opts.PreBattleBrief = cbPreBattleBrief;
        opts.TransitPrompt = cbTransitPrompt;
        opts.MilitiaPrompt = cbMilitiaPrompt;
        opts.EnvoyPrompt = cbEnvoyPrompt;
        YearSummary summary = SimulateYear(w, opts);
        printYearSummary(summary, BuildCLIStory(w, p, before, summary));
        // PORT-NOTE: no SVG map is written (see Run).
    }
}

// doorMenus says which council menu deals with each matter in the spring briefing.
LOCAL Str doorMenus(Str door) {
    if (seq(door, "steward")) return "[1] Domestic Policy";
    if (seq(door, "scholars")) return "[2] Technology";
    if (seq(door, "marshal")) return "[3] Military";
    if (seq(door, "envoys")) return "[4] Diplomacy";
    if (seq(door, "temple")) return "[8] Religion";
    return "";
}

// printBriefing gives the steward's spring report: what needs the ruler, most urgent first.
void CLI::printBriefing(WorldState *w, Nation *p) {
    TmpScope scope;
    outln(scat("\n  ", Style.Gold(sfmt("SPRING BRIEFING FROM %s", supper(p->Deputy.Titled())))));
    List<BriefItem> items = Briefing(w, p);
    for (int i = 0; i < items.len(); i++) {
        const BriefItem &item = items[i];
        Str line = "   * ";
        if (seq(item.Tone, "bad")) {
            line = scat(line, "Urgent: ");
        }
        line = scat(line, item.Text);
        Str menu = doorMenus(item.Door);
        if (!sempty(menu)) {
            line = scat3(line, " ", menu);
        }
        outln(toned(item.Tone, line));
    }
}

// describe tells in words what the browser shows as a picture.
void CLI::describe(Str words) { outln(scat("  ", Style.Cyan(words))); }

// toned colours a line by its tone: good, warn, bad or none.
Str CLI::toned(Str tone, Str line) {
    if (seq(tone, "good")) {
        return Style.Green(line);
    }
    if (seq(tone, "warn")) {
        return Style.Gold(line);
    }
    if (seq(tone, "bad")) {
        return Style.Red(line);
    }
    return line;
}
