// asciimap.cpp - the text reference map: RenderASCIIMap from internal/game/mapview.go.
// (The rest of mapview.go draws the SVG map, which the text game does not have.)
#include "api.h"

// BaseASCIIMap is the map itself, copied from the Go source by a script.
const Str BaseASCIIMap =
    "\n"
    "                     THE CONTINENT OF KALYRIA & GULF OF SARON\n"
    "  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~\n"
    "   ~  MYRTOAN             _.-~~-._      _.-~~-._     ^^^ NORTHERN TIMBERLANDS ^^^\n"
    "     ~ OCEAN            .'  &&&   '-..-' && /\\  '-.     &&  /\\  /\\   Copper\n"
    "   ~               _.-'/  *Branford  &&    /  \\    '-.._   /  \\/  \\  Hills  _.-~-.\n"
    "        _.-.     .'   |  [VELDRIA] \\      /    \\  Twin  '-/   /\\   '-.__.-'  .    '-.\n"
    "   ~   ( /\\ )    \\     \\  ~~Bran R. \\    /      \\ Rivers :   /  \\      .   .   .     \\\n"
    "        '--'      '.   _'-._ . . . . \\  / . . . .\\ . . . : .'    '.     Eastern       '-._\n"
    "     Ostrakon Isle  \\ /     :         \\/          \\     .'         '.   Plains            \\\n"
    "       _.-~~-.       v Sound:  &&     ||   Great   |  .'             :            _.-~-.  /\n"
    "     .' *Kyme \\  _.-'  of   :         ||   River   : /   [ARDASHA]    :   ====== /     '-'\n"
    "    / [THALASSOS]     Kyme .'  [ORESTIA]   Halyx  : /   *Susa-Kalyr=============/~~~~Estuary\n"
    "    \\   /\\    / ~  _.-~~~-'   *Orestium    ||=====+========Royal Road==========='-.\n"
    "     '.Cape  / ~  /  Gulf     /\\     ||    ||    /:\\                        .   .  '-.\n"
    "   ~   \\Lykos|   |  of Saron    \\    ||  /\\||/\\ / : '._     .     .    Steppe    .    \\\n"
    "     ~  '---'  ~ |         _..--+\\/\\/||/Iron Pass :    '-._     .      Marches     .   |\n"
    "   ~   (.)  ~    \\   /\\   /  /\\  :   ||    ||  \\   :       '-._    .     .     .      /\n"
    "     ~    ~   ~   | /  \\ | [KRATOS]  || /\\ || /\\\\   '._ [SOLYMA]'-._              _.-'\n"
    "       _.-~-._  ~ |/ /\\ \\| *Lakedor  : /  \\||/  \\:     *Heliopolis  '-.       _.-'\n"
    "   ~ .'  /\\   '-. \\ Highland Basin  : / Terraced \\:   ~  Oasis Canals  '-.  .'\n"
    "    / *Qart-    /  \\  /\\      _.-.  :   Foothills :     ~~~   // || \\\\    '-'\n"
    "   |  Hadasht  / ~  '._   _.-'    '-:_           _:_       _//_||_\\\\_   ~   ~\n"
    "    \\ [QART-  '-.  (.) '-'   ~   ~    '~-.___.-~'   '~-..-'  Halyx   '~-._    ~\n"
    "     'MELQART]--'   (.)   Barrier Isles   SOUTHERN SEA       Delta        '~~~\n"
    "  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~\n"
    "  Legend: * Capital  [REALM]  :..: Borders  /\\/\\ Mountains  && Forests  === Roads  ||/~~ Rivers";

// RenderASCIIMap returns the ASCII reference map, optionally annotated with current realm status & wars.
Str RenderASCIIMap(WorldState *world) {
    // strings.TrimRight(BaseASCIIMap, " \t\n\r")
    int n = slen(BaseASCIIMap);
    while (n > 0 && (BaseASCIIMap[n - 1] == ' ' || BaseASCIIMap[n - 1] == '\t' || BaseASCIIMap[n - 1] == '\n' || BaseASCIIMap[n - 1] == '\r')) n--;
    StrList lines;
    lines.push(ssub(BaseASCIIMap, 0, n));
    if (world == 0) {
        return sjoin(lines, "\n");
    }

    lines.push("");
    lines.push(sfmt("  CURRENT REALMS (Year %ld | Climate: %s):", world->Year, world->ClimatePhase));
    lines.push(scat("  ", srepeat("-", 78)));
    static const Str stageLabels[] = {"Stable", "Strained", "Maint.Crisis", "Decline I", "Decline II", "Contracted"};

    StrList ids = world->OrderedNationIDs();
    int i;
    for (i = 0; i < ids.len(); i++) {
        Str nid = ids[i];
        Nation *n = world->Nations.get(nid);
        Str marker = "   ";
        if (seq(nid, world->PlayerID)) {
            marker = "YOU";
        } else if (!n->Alive) {
            marker = " X ";
        }
        Str stage = stageLabels[(int)imin(n->Greer.CollapseStage, 6 - 1)];
        StrList enemies = world->EnemiesOf(nid);
        StrList warNames;
        for (int e = 0; e < enemies.len(); e++) {
            warNames.push(world->Nations.get(enemies[e])->ShortName);
        }
        Str warStr = "";
        if (warNames.len() > 0) {
            warStr = scat(" | WAR: ", sjoin(warNames, ", "));
        }
        lines.push(sfmt(
            "  [%s] %-13s Prov:%ld  Pop:%6s  Cap:%4.0f (%-12s)%s",
            marker, n->ShortName, n->Provinces, FormatPopK(n->TotalPopulation()), n->Greer.Capital, stage, warStr));
    }

    lines.push("");
    lines.push("  PROVINCE HOLDINGS:");
    for (i = 0; i < ids.len(); i++) {
        Str nid = ids[i];
        Nation *n = world->Nations.get(nid);
        StrList held = world->ProvincesControlledBy(nid);
        if (held.len() > 0) {
            lines.push(sfmt("  %s: %s", n->ShortName, sjoin(held, ", ")));
        }
    }

    if (world->Campaigns.len() > 0) {
        lines.push("");
        lines.push("  ACTIVE MILITARY CAMPAIGNS:");
        for (i = 0; i < world->Campaigns.len(); i++) {
            Campaign *c = world->Campaigns[i];
            Str atk = world->Nations.get(c->AttackerID)->ShortName;
            Str dfn = world->Nations.get(c->DefenderID)->ShortName;
            Str rulerTag = "";
            if (c->RulerPresent) {
                rulerTag = " [RULER WITH ARMY]";
            }
            lines.push(sfmt(
                "   -> %s marching on %s (%s, %s troops, terrain: %s)%s",
                atk, dfn, FormatObjective(c->Objective), FormatComma(c->TroopsCommitted), c->Terrain, rulerTag));
        }
    }
    return sjoin(lines, "\n");
}
