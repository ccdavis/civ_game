// rng.cpp - see rng.h. Follows math/rand/v2 (pcg.go, rand.go) exactly.
#include "rng.h"

#if defined(KALYRIA_COMPACT)
// Fast 32-bit xorshift* PRNG under KALYRIA_COMPACT to avoid 128-bit software multiplies on 8086.
void RNG::reseed(i64 seed) {
#if defined(__TURBOC__)
    u32 s = (u32)seed ^ 0x9E3779B9UL;
#else
    u32 s = (u32)((u64)seed ^ ((u64)seed >> 32)) ^ 0x9E3779B9UL;
#endif
    if (s == 0) s = 0x12345678UL;
    lo = s;
    hi = s ^ 0xA5A55A5AUL;
}

LOCAL u32 nextU32(RNG *r) {
    u32 x = (u32)r->lo;
    x ^= x << 13;
    x ^= x >> 17;
    x ^= x << 5;
    r->lo = x;
    return x * 0x2545F491UL;
}

u64 RNG::Uint64() {
    u32 a = nextU32(this);
#if defined(__TURBOC__)
    return a;
#else
    u32 b = nextU32(this);
    return ((u64)a << 32) | (u64)b;
#endif
}

Int RNG::IntN(Int n) {
    if (n <= 0) fatal("IntN: n must be positive");
    return (Int)(nextU32(this) % (u32)n);
}

real RNG::Float64() {
#if defined(KALYRIA_FIXED)
    return fxRaw((long)((nextU32(this) >> 16) & 1023UL));
#else
    return (real)(nextU32(this) >> 8) * (1.0f / 16777216.0f);
#endif
}
#else
// mul64 is bits.Mul64: the 128-bit product of a and b.
LOCAL void mul64(u64 a, u64 b, u64 *hi, u64 *lo) {
    u64 a0 = a & 0xffffffffUL, a1 = a >> 32;
    u64 b0 = b & 0xffffffffUL, b1 = b >> 32;
    u64 w0 = a0 * b0;
    u64 t = a1 * b0 + (w0 >> 32);
    u64 w1 = t & 0xffffffffUL;
    u64 w2 = t >> 32;
    w1 += a0 * b1;
    *hi = a1 * b1 + w2 + (w1 >> 32);
    *lo = a * b;
}

void RNG::reseed(i64 seed) {
    // The constants are held in variables: Open Watcom folds a product of two 64-bit constants to 0.
    u64 golden = 0x9e3779b97f4a7c15ULL;
    u64 mul = 6364136223846793005ULL;
    u64 inc = 1442695040888963407ULL;
    u64 s = (u64)seed;
    hi = s ^ golden;
    lo = s * mul + inc;
}

u64 RNG::Uint64() {
    u64 mulHi = 2549297995355413924ULL;
    u64 mulLo = 4865540595714422341ULL;
    u64 incHi = 6364136223846793005ULL;
    u64 incLo = 1442695040888963407ULL;
    u64 cheapMul = 0xda942042e4dd58b5ULL;

    // state = state * mul + inc
    u64 h, l;
    mul64(lo, mulLo, &h, &l);
    h += hi * mulLo + lo * mulHi;
    u64 l2 = l + incLo;
    u64 carry = l2 < l ? 1 : 0;
    h = h + incHi + carry;
    lo = l2;
    hi = h;

    // DXSM output
    h ^= h >> 32;
    h *= cheapMul;
    h ^= h >> 48;
    h *= (l2 | 1);
    return h;
}

// uint32n is (*Rand).uint32n, which gives the sequence Go gives on every machine.
LOCAL u32 uint32n(RNG *r, u32 n) {
    if ((n & (n - 1)) == 0) return (u32)r->Uint64() & (n - 1);
    u64 x = r->Uint64();
    u64 p0 = (u64)(u32)x * n;
    u64 p1 = (u64)(u32)(x >> 32) * n;
    u32 lo0 = (u32)p0;
    u32 lo1a = (u32)(p0 >> 32);
    u32 hi = (u32)(p1 >> 32);
    u32 lo1b = (u32)p1;
    u32 lo1 = lo1a + lo1b;
    if (lo1 < lo1a) hi++;
    if (lo1 == 0 && lo0 < n) {
        u64 n64 = n;
        u64 neg = (u64)0 - n64;
        u32 thresh = (u32)(neg % n64);
        while (lo1 == 0 && lo0 < thresh) {
            x = r->Uint64();
            p0 = (u64)(u32)x * n;
            p1 = (u64)(u32)(x >> 32) * n;
            lo0 = (u32)p0;
            lo1a = (u32)(p0 >> 32);
            hi = (u32)(p1 >> 32);
            lo1b = (u32)p1;
            lo1 = lo1a + lo1b;
            if (lo1 < lo1a) hi++;
        }
    }
    return hi;
}

Int RNG::IntN(Int n) {
    if (n <= 0) fatal("IntN: n must be positive");
    if ((u64)n > 0xffffffffUL) fatal("IntN: n too large");
    return (Int)uint32n(this, (u32)n);
}

real RNG::Float64() {
    u64 v = Uint64() << 11 >> 11;
    return (real)(i64)v / 9007199254740992.0;
}
#endif

real RNG::Uniform(real lo_, real hi_) {
#if defined(KALYRIA_FIXED) && !defined(KALYRIA_FIXED_AST)
    return lo_ + fxMul(Float64(), hi_ - lo_);
#else
    return lo_ + Float64() * (hi_ - lo_);
#endif
}

Int RNG::Range(Int lo_, Int hi_) {
    if (hi_ <= lo_) return lo_;
    return lo_ + IntN(hi_ - lo_ + 1);
}

int rngWeightedIndex(RNG *r, int nItems, const real *weights, int nWeights) {
    if (nItems == 0) return -1;
    real total = 0;
    int i;
    for (i = 0; i < nItems; i++) {
        real w = 0;
        if (i < nWeights && weights[i] > 0) w = weights[i];
        total += w;
    }
    if (total <= 0) return 0;
#if defined(KALYRIA_FIXED) && !defined(KALYRIA_FIXED_AST)
    real target = fxMul(r->Float64(), total);
#else
    real target = r->Float64() * total;
#endif
    real acc = 0;
    for (i = 0; i < nItems; i++) {
        if (i < nWeights && weights[i] > 0) acc += weights[i];
        if (target < acc) return i;
    }
    return nItems - 1;
}
