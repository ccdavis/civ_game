// basics.cpp - prints the same lines as "ref basics" (see ref/main.go); the two must match.
#include "../src/core.h"
#include "../src/gomath.h"
#include "../src/rng.h"

LOCAL Str bits(real f) {
    u64 u;
    memcpy(&u, &f, sizeof u);
    return sfmt("%08lx%08lx", (unsigned long)(u32)(u >> 32), (unsigned long)(u32)u);
}

LOCAL Str hex64(u64 u) { return sfmt("%08lx%08lx", (unsigned long)(u32)(u >> 32), (unsigned long)(u32)u); }

// decimal prints a 64-bit seed, which may not fit a long under DOS.
LOCAL Str decimal(i64 v) {
    char buf[24];
    int i = 23;
    buf[i] = 0;
    bool neg = v < 0;
    u64 u = neg ? (u64)0 - (u64)v : (u64)v;
    do {
        buf[--i] = (char)('0' + (int)(u % 10));
        u /= 10;
    } while (u != 0);
    if (neg) buf[--i] = '-';
    return scat(buf + i, "");
}

int main() {
    // 123456789012 and friends, built without 64-bit constant arithmetic.
    i64 big = 123456789;
    big = big * 1000 + 12;
    i64 seeds[6];
    seeds[0] = 1;
    seeds[1] = 42;
    seeds[2] = 2026;
    seeds[3] = -5;
    seeds[4] = big;
    seeds[5] = 7919L * 31L;
    int si, i, j;
    for (si = 0; si < 6; si++) {
        i64 seed = seeds[si];
        Str sd = decimal(seed);
        RNG raw(seed);
        printf("seed %s u64", sd);
        for (i = 0; i < 4; i++) printf(" %s", hex64(raw.Uint64()));
        printf("\n");

        RNG r(seed);
        printf("seed %s f64", sd);
        for (i = 0; i < 4; i++) printf(" %s", bits(r.Float64()));
        printf("\n");
        printf("seed %s intn", sd);
        static const Int ns[] = {1, 2, 3, 7, 10, 100, 1000, 65536L, 1000000L, 999900L};
        for (i = 0; i < 10; i++)
            for (j = 0; j < 3; j++) printf(" %ld", r.Range(0, ns[i] - 1));
        printf("\n");
        Int a = r.Range(3, 9);
        real b = r.Uniform(1.5, 9.25);
        Int c = r.Range(-20, 20);
        real d = r.Uniform(-1, 1);
        printf("seed %s mix %ld %s %ld %s\n", sd, a, bits(b), c, bits(d));
        static const Int items[] = {10, 20, 30, 40, 50};
        static const real weights[] = {0.5, 0, 2.5, 1, 0.25};
        printf("seed %s pick", sd);
        for (i = 0; i < 6; i++) {
            Int p = rngPickN(&r, items, 5);
            Int w = items[rngWeightedIndex(&r, 5, weights, 5)];
            printf(" %ld %ld", p, w);
        }
        printf("\n");
        tmpReset();
    }

    static const real xs[] = {0.0123, 0.5, 0.9, 1.0, 1.2, 10, 37.5, 85.3 / 85.0, 66.0 / 85.0, 123.456, 2500, 0.9999999, 4096};
    static const real ys[] = {0.65, 0.35, 0.75, 0.45, 0.6, 0.70, 1.24, 3.0, 2.0, -1.5, 0.5, 0.82, 0.9, 1.0, 0.0, 17};
    for (i = 0; i < 13; i++) {
        real x = xs[i];
        printf("pow %s", bits(x));
        for (j = 0; j < 16; j++) printf(" %s", bits(goPow(x, ys[j])));
        printf("\n");
        printf("explog %s %s %s %s\n", bits(x), bits(goLog(x)), bits(goExp(x / 7)), bits(goExp(-x / 3)));
        tmpReset();
    }
    static const real vals[] = {0, 0.5, 1.5, 2.5, -0.5, -1.5, 2.675, 1.005, 123.455, 123.445, -0.004, 0.004, 1e-9, 77.77777, 99999.995, 0.15, 0.25, 0.35, -2.5};
    for (i = 0; i < 19; i++) {
        real v = vals[i];
        printf("round %s %s %s %s %s %s\n", bits(v), bits(goRound(v)), bits(RoundTo(v, 0)), bits(RoundTo(v, 1)), bits(RoundTo(v, 2)), bits(RoundTo(v, 3)));
        printf("minmax %s %s %s %s\n", bits(fmax2(v, 0)), bits(fmin2(v, 0)), bits(fmax2(0, v)), bits(goFloor(v)));
        tmpReset();
    }
    static const real shown[] = {0, 1, -1, 0.5, 12.5, 3.0, 100, 1e5, 1e6, 123456.7, 1234567.0, 1e20, 1e21, 1e22, 0.0001, 0.00001, 1.0 / 3.0, 2.0 / 3.0, 0.1, 66.66, 1e-7, 123456789.125, -42.75, 2.5e-300, 1.5, 2.5, 6.5, -6.5, 0.25, 0.75, -0.25, 0.125, 0.375, 7.625, 99.5, 0.05, 1234.5, 0.03125, -0.5, 17.25, 3.35};
    for (i = 0; i < 41; i++) {
        real v = shown[i];
        printf("%s\n", sfmt("show %s [%s] [%.1f] [%.2f] [%.0f] [%5.1f] [%+.1f]", bits(v), fmtV(v), v, v, v, v, v));
        tmpReset();
    }
    static const Int commas[] = {0, 7, 999, 1000, 12500, -12500, 1234567L, -1, 100000L, 2147483647L};
    for (i = 0; i < 10; i++) printf("comma %ld %s\n", commas[i], fmtComma(commas[i]));
    return 0;
}
