// gomath.cpp - see gomath.h. Each function follows Go's math package line for line; do not
// "simplify" the arithmetic, since the order of operations decides the last bit of the result.
#include "gomath.h"

#include <math.h>
#include <string.h>

// Infinity, NaN and negative zero are built from their bit patterns: computing the first two
// (1e300*1e300, inf-inf) raises a floating-point trap under the 32-bit DOS math library, and
// Open Watcom compiles the constant -0.0 as +0.
LOCAL real fromBits(u32 hiWord, u32 loWord) {
    u64 b = ((u64)hiWord << 32) | loWord;
    real r;
    memcpy(&r, &b, sizeof r);
    return r;
}

real goFloor(real x) { return floor(x); }
real goCeil(real x) { return ceil(x); }
real goTrunc(real x) {
    if (x < 0) {
        real t = ceil(x);
        return t == 0 ? fromBits(0x80000000UL, 0) : t; // some C libraries lose the sign of a zero result
    }
    return floor(x);
}
real goAbs(real x) { return fabs(x); }
real goSqrt(real x) { return sqrt(x); }
bool goIsNaN(real x) { return x != x; }

real goInf(int sign) { return fromBits(sign >= 0 ? 0x7FF00000UL : 0xFFF00000UL, 0); }

real goNaN() { return fromBits(0x7FF80000UL, 1); }

bool goIsInf(real x, int sign) {
    real inf = goInf(1);
    if (sign > 0) return x == inf;
    if (sign < 0) return x == -inf;
    return x == inf || x == -inf;
}

// signBit reads the sign from the bits; dividing by x to tell -0 from +0 would trap under DOS.
LOCAL bool signBit(real x) {
    u64 b;
    memcpy(&b, &x, sizeof b);
    return (b >> 63) != 0;
}

real fmax2(real x, real y) {
    if (goIsInf(x, 1) || goIsInf(y, 1)) return goInf(1);
    if (x != x || y != y) return goNaN();
    if (x == 0 && x == y) return signBit(x) ? y : x;
    return x > y ? x : y;
}

real fmin2(real x, real y) {
    if (goIsInf(x, -1) || goIsInf(y, -1)) return goInf(-1);
    if (x != x || y != y) return goNaN();
    if (x == 0 && x == y) return signBit(x) ? x : y;
    return x < y ? x : y;
}

real goRound(real x) {
    real t = goTrunc(x);
    if (fabs(x - t) >= 0.5) return t + (signBit(x) ? -1.0 : 1.0);
    return t;
}

real RoundTo(real val, int decimals) {
    static const real pow10[] = {1.0, 10.0, 100.0, 1000.0, 10000.0, 100000.0, 1000000.0};
    real p = (decimals >= 0 && decimals <= 6) ? pow10[decimals] : goPow(10.0, (real)decimals);
    real r = goRound(val * p) / p;
    if (r == 0) return 0;
    return r;
}

LOCAL real expmulti(real hi, real lo, int k) {
    const real P1 = 1.66666666666666657415e-01;
    const real P2 = -2.77777777770155933842e-03;
    const real P3 = 6.61375632143793436117e-05;
    const real P4 = -1.65339022054652515390e-06;
    const real P5 = 4.13813679705723846039e-08;

    real r = hi - lo;
    real t = r * r;
    real c = r - t * (P1 + t * (P2 + t * (P3 + t * (P4 + t * P5))));
    real y = 1 - ((lo - (r * c) / (2 - c)) - hi);
    return ldexp(y, k);
}

real goExp(real x) {
    const real Ln2Hi = 6.93147180369123816490e-01;
    const real Ln2Lo = 1.90821492927058770002e-10;
    const real Log2e = 1.44269504088896338700e+00;
    const real Overflow = 7.09782712893383973096e+02;
    const real Underflow = -7.45133219101941108420e+02;
    const real NearZero = 3.7252902984619140625e-09; // 2**-28

    if (x != x) return x;
    if (x > Overflow) return goInf(1);
    if (x < Underflow) return 0;
    if (-NearZero < x && x < NearZero) return 1 + x;

    int k = 0;
    if (x < 0)
        k = (int)(Log2e * x - 0.5);
    else if (x > 0)
        k = (int)(Log2e * x + 0.5);
    real hi = x - (real)k * Ln2Hi;
    real lo = (real)k * Ln2Lo;
    return expmulti(hi, lo, k);
}

real goLog(real x) {
    const real Ln2Hi = 6.93147180369123816490e-01;
    const real Ln2Lo = 1.90821492927058770002e-10;
    const real L1 = 6.666666666666735130e-01;
    const real L2 = 3.999999999940941908e-01;
    const real L3 = 2.857142874366239149e-01;
    const real L4 = 2.222219843214978396e-01;
    const real L5 = 1.818357216161805012e-01;
    const real L6 = 1.531383769920937332e-01;
    const real L7 = 1.479819860511658591e-01;
    const real HalfSqrt2 = 0.70710678118654752440084436210484903928;

    if (x != x || goIsInf(x, 1)) return x;
    if (x < 0) return goNaN();
    if (x == 0) return goInf(-1);

    int ki;
    real f1 = frexp(x, &ki);
    if (f1 < HalfSqrt2) {
        f1 *= 2;
        ki--;
    }
    real f = f1 - 1;
    real k = (real)ki;

    real s = f / (2 + f);
    real s2 = s * s;
    real s4 = s2 * s2;
    real t1 = s2 * (L1 + s4 * (L3 + s4 * (L5 + s4 * L7)));
    real t2 = s4 * (L2 + s4 * (L4 + s4 * L6));
    real R = t1 + t2;
    real hfsq = 0.5 * f * f;
    return k * Ln2Hi - ((hfsq - (s * (hfsq + R) + k * Ln2Lo)) - f);
}

LOCAL bool isOddInt(real x) {
    if (fabs(x) >= 9007199254740992.0) return false;
    real xi = goTrunc(x);
    real xf = x - xi;
    if (xf != 0) return false;
    return fmod(fabs(xi), 2.0) == 1.0;
}

real goPow(real x, real y) {
    if (y == 0 || x == 1) return 1;
    if (y == 1) return x;
    if (x != x || y != y) return goNaN();
    if (x == 0) {
        if (y < 0) {
            if (signBit(x) && isOddInt(y)) return goInf(-1);
            return goInf(1);
        }
        if (signBit(x) && isOddInt(y)) return x;
        return 0;
    }
    if (goIsInf(y, 0)) {
        if (x == -1) return 1;
        if ((fabs(x) < 1) == goIsInf(y, 1)) return 0;
        return goInf(1);
    }
    if (goIsInf(x, 0)) {
        if (goIsInf(x, -1)) return goPow(1 / x, -y);
        if (y < 0) return 0;
        return goInf(1);
    }
    if (y == 0.5) return sqrt(x);
    if (y == -0.5) return 1 / sqrt(x);

    real ay = fabs(y);
    real yi = goTrunc(ay);
    real yf = ay - yi;
    if (yf != 0 && x < 0) return goNaN();
    if (yi >= 9223372036854775808.0) {
        if (x == -1) return 1;
        if ((fabs(x) < 1) == (y > 0)) return 0;
        return goInf(1);
    }

    real a1 = 1.0;
    long ae = 0;

    if (yf != 0) {
        if (yf > 0.5) {
            yf--;
            yi++;
        }
        a1 = goExp(yf * goLog(x));
    }

    int xeInt;
    real x1 = frexp(x, &xeInt);
    long xe = xeInt;
    for (i64 i = (i64)yi; i != 0; i >>= 1) {
        if (xe < -4096 || 4096 < xe) {
            ae += xe;
            break;
        }
        if ((i & 1) == 1) {
            a1 *= x1;
            ae += xe;
        }
        x1 *= x1;
        xe <<= 1;
        if (x1 < .5) {
            x1 += x1;
            xe--;
        }
    }

    if (y < 0) {
        a1 = 1 / a1;
        ae = -ae;
    }
    if (ae > 30000) ae = 30000;
    if (ae < -30000) ae = -30000;
    return ldexp(a1, (int)ae);
}
