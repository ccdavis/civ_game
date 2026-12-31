// rng.h - the game's dice: Go's math/rand/v2 PCG generator, reproduced exactly so that a seed
// gives the same rolls here as in the Go game.
#ifndef KALYRIA_RNG_H
#define KALYRIA_RNG_H

#include "core.h"

struct RNG {
    u64 hi, lo;

    RNG() : hi(0), lo(0) {}
#if defined(__TURBOC__)
    RNG(i64 seed) { reseed(seed); }
#else
    explicit RNG(i64 seed) { reseed(seed); }
#endif

    // reseed is NewRNG(seed).
    void reseed(i64 seed);
    u64 Uint64();
    // IntN returns a number in [0, n); n must be positive.
    Int IntN(Int n);
    // Float64 returns a number in [0, 1).
    real Float64();
    // Uniform returns a number in [lo, hi].
    real Uniform(real lo, real hi);
    // Range returns an integer in [lo, hi], or lo when hi <= lo.
    Int Range(Int lo, Int hi);
};

// rngPick returns one of items, each as likely as the next; items must not be empty.
template <class T> T rngPick(RNG *r, const List<T> &items) {
    if (items.n == 0) return goZero((T *)0);
    return items.p[(int)r->IntN(items.n)];
}
template <class T> T rngPickN(RNG *r, const T *items, int n) { return items[(int)r->IntN(n)]; }
inline Str rngPickN(RNG *r, const Str *items, int n) { return items[(int)r->IntN(n)]; }

// rngWeightedIndex picks an index in proportion to its positive weight; with no positive
// weight it picks 0. This is the index RNG.WeightedPick would choose.
int rngWeightedIndex(RNG *r, int nItems, const real *weights, int nWeights);

// rngWeightedPick is RNG.WeightedPick: an item chosen in proportion to its weight.
template <class T> T rngWeightedPick(RNG *r, const List<T> &items, const List<real> &weights) {
    if (items.n == 0) return goZero((T *)0);
    return items.p[rngWeightedIndex(r, items.n, weights.p, weights.n)];
}

#endif
