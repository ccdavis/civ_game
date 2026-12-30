// sim.cpp - prints the same as "ref sim" (see ref/main.go): the world as JSON before the first
// year and after each year, with every realm, the player's included, left to itself.
//
//   sim <nation> <doctrine or -> <seed> <years> [trace]
//
// With "trace" the world is also printed at each stage within every year, for comparing two
// builds of the port with each other.
#include "../src/api.h"
#include "../src/dump.h"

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

// traceStage prints the world at one stage of the year (the fifth argument "trace" asks for it).
void traceStage(WorldState *w, Str where) {
    printf("== year %ld stage %s\n", w->Year, where);
    DumpWorldJSON(w, stdout);
    printf("\n");
}

int main(int argc, char **argv) {
    if (argc == 6 && seq(argv[5], "trace")) {
        g_traceHook = traceStage;
        argc = 5;
    }
#if defined(__WATCOMC__)
    // Under DOS, send error messages (the run-time library's too, such as "Stack Overflow!") to
    // the file ERR.TXT: an unattended test has no screen to read them from.
    {
        int fd = open("ERR.TXT", O_WRONLY | O_CREAT | O_TRUNC, S_IREAD | S_IWRITE);
        if (fd >= 0) dup2(fd, 2);
    }
#endif
    if (argc != 5) {
        fprintf(stderr, "usage: sim <nation> <doctrine> <seed> <years> [trace]\n");
        return 2;
    }
    Str doctrine = argv[2];
    if (seq(doctrine, "-")) doctrine = "";
    i64 seed = parseI64(argv[3]);
    long years = atol(argv[4]);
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
        // Everything the year wrote into the world must outlive the temporaries.
        tmpReset();
        dump(w);
    }
#if defined(__WATCOMC__)
    memStats(stderr);
#endif
    delete w;
    return 0;
}
