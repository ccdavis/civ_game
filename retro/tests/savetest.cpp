// savetest.cpp - prints the same as "sim" (see sim.cpp), but saves the world to a file after
// every year, throws it away, and carries on with the world read back from the file. If the
// save file loses nothing the game needs, the history is the one the Go game simulates
// without saving at all.
//
//   savetest <nation> <doctrine or -> <seed> <years> [file]
//
// The save format is the one save.cpp was compiled for: the Go game's JSON, or the port's
// binary format with -DKALYRIA_BINSAVE (the default for DOS). At the end the size of the last
// save is reported on the error stream.
#include "../src/api.h"
#include "../src/dump.h"
#include "../src/save.h"

#if defined(__WATCOMC__)
#include <fcntl.h>
#include <io.h>
#include <sys/stat.h>
#endif

LOCAL i64 parseI64(const char *s) {
    bool neg = false;
    if (*s == '-') {
        neg = true;
        s++;
    }
    i64 v = 0;
    for (; *s >= '0' && *s <= '9'; s++) v = v * 10 + (*s - '0');
    return neg ? -v : v;
}

LOCAL void dump(WorldState *w) {
    printf("== year %ld\n", w->Year);
    DumpWorldJSON(w, stdout);
    printf("\n");
}

LOCAL long fileSize(Str path) {
    FILE *f = fopen(path, "rb");
    if (!f) return -1;
    long n = 0;
    while (fgetc(f) != EOF) n++;
    fclose(f);
    return n;
}

int main(int argc, char **argv) {
#if defined(__WATCOMC__)
    {
        int fd = open("ERR.TXT", O_WRONLY | O_CREAT | O_TRUNC, S_IREAD | S_IWRITE);
        if (fd >= 0) dup2(fd, 2);
    }
#endif
    if (argc != 5 && argc != 6) {
        fprintf(stderr, "usage: savetest <nation> <doctrine> <seed> <years> [file]\n");
        return 2;
    }
    Str doctrine = argv[2];
    if (seq(doctrine, "-")) doctrine = "";
    i64 seed = parseI64(argv[3]);
    long years = atol(argv[4]);
    Str path = argc == 6 ? argv[5] : "savetest" SAVE_EXT;
    Str err = "";
    WorldState *w = CreateNewWorld(argv[1], doctrine, seed, 50, &err);
    if (!w) {
        fprintf(stderr, "%s\n", err);
        return 1;
    }
    tmpReset();
    dump(w);
    for (long i = 0; i < years && !w->GameOver; i++) {
        SimulateOptions opts;
        SimulateYear(w, opts);
        tmpReset();
        SaveWorld(w, path, &err);
        if (!sempty(err)) {
            fprintf(stderr, "save: %s\n", err);
            return 1;
        }
        delete w;
        w = LoadWorld(path, &err);
        if (!w) {
            fprintf(stderr, "load: %s\n", err);
            return 1;
        }
        tmpReset();
        dump(w);
    }
    fprintf(stderr, "savetest: the last save file (%s) holds %ld bytes\n", SAVE_EXT, fileSize(path));
    delete w;
    return 0;
}
