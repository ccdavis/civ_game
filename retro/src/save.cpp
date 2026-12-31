// save.cpp - see save.h. SaveWorld, LoadWorld and DecodeWorld's checks follow the end of
// internal/game/simulation.go. The file itself is written and read by dump.cpp (the Go game's
// JSON) or, when KALYRIA_BINSAVE is defined, by savebin.cpp (this port's own compact format).
#include "save.h"

#include <errno.h>
#if defined(__WATCOMC__)
#include <direct.h>
#elif defined(__TURBOC__)
#include <dir.h>
#else
#include <sys/stat.h>
#include <sys/types.h>
#endif

#if defined(KALYRIA_BINSAVE)
// A DOS file name has at most eight characters before its ending: here letters, digits, '_'
// and '-' are kept and anything else is dropped.
LOCAL Str dosName(Str s, int most) {
    char buf[9];
    int n = 0;
    for (; *s && *s != '.' && n < most && n < 8; s++) {
        char ch = *s;
        bool ok = (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-';
        if (ok) buf[n++] = ch;
    }
    buf[n] = 0;
    return scat(buf, "");
}

Str saveFileName(WorldState *w) {
    // The year's digits are kept whole and the realm's name gives way: "orest12.sav".
    Str year = sfmt("%ld", w->Year);
    int room = 8 - (int)strlen(year);
    if (room < 1) room = 1;
    if (room > 5) room = 5;
    char letters[9];
    int n = 0;
    for (Str p = w->PlayerID; *p && n < room; p++) {
        if ((*p >= 'a' && *p <= 'z') || (*p >= 'A' && *p <= 'Z')) letters[n++] = *p;
    }
    letters[n] = 0;
    return sfmt("%s%s%s", dosName(scat(letters, year), 8), "", SAVE_EXT);
}

Str saveFileNameFrom(Str typed) {
    Str stem = dosName(typed, 8);
    if (sempty(stem)) stem = "game";
    return scat(stem, SAVE_EXT);
}
#else
Str saveFileName(WorldState *w) { return sfmt("%s_yr%ld.json", w->PlayerID, w->Year); }

Str saveFileNameFrom(Str typed) {
    if (!shasSuffix(typed, SAVE_EXT)) {
        typed = scat(typed, SAVE_EXT);
    }
    return typed;
}
#endif

// SaveWorld writes a world to a save file.
Str SaveWorld(WorldState *world, Str path, Str *err) {
    *err = "";
    // Written beside the old save and then moved over it, so that a failure cannot destroy it.
    int slash = slastIndex(path, "/");
#if defined(__WATCOMC__) || defined(__TURBOC__)
    int back = slastIndex(path, "\\");
    if (back > slash) slash = back;
#endif
    if (slash > 0) {
        Str dir = ssub(path, 0, slash);
#if defined(__WATCOMC__) || defined(__TURBOC__)
        mkdir(dir);
#else
        mkdir(dir, 0755);
#endif
    }
    // PORT-NOTE: the temporary is "<dir>/kalyria.tmp" (DOS file names are short), where the Go
    // game uses a random name beside the save.
    Str tmpPath = slash > 0 ? scat(ssub(path, 0, slash + 1), "kalyria.tmp") : "kalyria.tmp";
#if defined(KALYRIA_BINSAVE)
    FILE *f = fopen(tmpPath, "wb");
#else
    FILE *f = fopen(tmpPath, "w");
#endif
    if (!f) {
        *err = sfmt("cannot write %s: %s", tmpPath, strerror(errno));
        return "";
    }
#if defined(KALYRIA_BINSAVE)
    WriteWorldBin(world, f);
#else
    DumpWorldJSON(world, f);
    fputc('\n', f);
#endif
    bool bad = ferror(f) != 0;
    if (fclose(f) != 0) bad = true;
    if (bad) {
        remove(tmpPath);
        *err = sfmt("cannot write %s: the disk may be full", tmpPath);
        return "";
    }
    remove(path); // DOS rename does not replace an existing file
    if (rename(tmpPath, path) != 0) {
        *err = sfmt("cannot rename %s to %s: %s", tmpPath, path, strerror(errno));
        remove(tmpPath);
        return "";
    }
    return path;
}

// LoadWorld reads a world from a save file (a JSON one may be a legacy Python save), ready to play.
WorldState *LoadWorld(Str path, Str *err) {
    *err = "";
#if defined(KALYRIA_BINSAVE)
    FILE *f = fopen(path, "rb");
#else
    FILE *f = fopen(path, "r");
#endif
    if (!f) {
        *err = sfmt("open %s: %s", path, strerror(errno));
        return 0;
    }
    tmpGiveBack(); // make room (see core.h)
    WorldState *world = new WorldState;
    if (!world) fatal("out of memory");
#if defined(KALYRIA_BINSAVE)
    bool read = ReadWorldBin(world, f, err);
#else
    bool read = ReadWorldJSON(world, f, err);
#endif
    fclose(f);
    if (!read) {
        delete world;
        return 0;
    }
    // DecodeWorld's checks.
    if (sempty(world->PlayerID) || world->Nations.len() == 0) {
        delete world;
        *err = "invalid save file: missing player_id or nations";
        return 0;
    }
    world->Normalize();
    if (world->Nations.get(world->PlayerID) == 0) {
        *err = sfmt("invalid save file: unknown player_id \"%s\"", world->PlayerID);
        delete world;
        return 0;
    }
    world->shortenOldMarches();
    return world;
}
