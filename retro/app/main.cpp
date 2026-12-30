// main.cpp - the program: Kalyria's text game.
//
//   kalyria [--seed N] [--load FILE] [--save-dir DIR] [--color]
//
// Colour is off unless asked for: a DOS console shows ANSI colour codes only when ANSI.SYS is
// loaded, and a screen reader is better off without them.
//
// Under DOS, error messages (the run-time library's too, such as "Stack Overflow!") go to the
// screen, where an unattended test cannot read them. If the environment variable KALYERR
// names a file, they go to that file instead.
#include "../src/cli.h"

#if defined(__WATCOMC__)
#include <fcntl.h>
#include <io.h>
#include <sys/stat.h>
#endif

LOCAL i64 parseI64(const char *s, bool *ok) {
    bool neg = false;
    *ok = false;
    if (*s == '-') {
        neg = true;
        s++;
    }
    i64 v = 0;
    for (; *s >= '0' && *s <= '9'; s++) {
        v = v * 10 + (*s - '0');
        *ok = true;
    }
    if (*s != 0) *ok = false;
    return neg ? -v : v;
}

LOCAL void usage() {
    fprintf(stderr,
            "usage: kalyria [--seed N] [--load FILE] [--save-dir DIR] [--color]\n"
            "  --seed N        start new games from this seed, for a repeatable history\n"
            "  --load FILE     resume a saved chronicle\n"
            "  --save-dir DIR  where saved chronicles are kept (default: saves)\n"
            "  --color         use ANSI colours\n");
}

int main(int argc, char **argv) {
#if defined(__WATCOMC__)
    {
        const char *errFile = getenv("KALYERR");
        if (errFile && *errFile) {
            int fd = open(errFile, O_WRONLY | O_CREAT | O_TRUNC, S_IREAD | S_IWRITE);
            if (fd >= 0) dup2(fd, 2);
        }
    }
#endif
    Config cfg;
    Str loadPath = "";
    i64 seedVal = 0;
    bool seedSet = false;
    for (int i = 1; i < argc; i++) {
        Str a = argv[i];
        // Accept both -flag and --flag, as the Go game does.
        if (a[0] == '-' && a[1] == '-') a = a + 1;
        if (seq(a, "-color")) {
            cfg.UseColor = true;
        } else if (seq(a, "-no-color")) {
            cfg.UseColor = false;
        } else if (seq(a, "-seed") && i + 1 < argc) {
            bool ok;
            seedVal = parseI64(argv[++i], &ok);
            if (!ok) {
                fprintf(stderr, "kalyria: --seed needs a whole number\n");
                return 2;
            }
            seedSet = true;
        } else if (seq(a, "-load") && i + 1 < argc) {
            loadPath = argv[++i];
        } else if (seq(a, "-save-dir") && i + 1 < argc) {
            cfg.SaveDir = argv[++i];
        } else {
            usage();
            return 2;
        }
    }
    CLI *app = NewCLI(cfg);
    app->Run(loadPath, seedSet ? &seedVal : 0);
#if defined(__WATCOMC__)
    // With KALYERR set, finish with the memory figures: for sizing the program to a machine.
    {
        const char *errFile = getenv("KALYERR");
        if (errFile && *errFile) memStats(stderr);
    }
#endif
    return 0;
}
