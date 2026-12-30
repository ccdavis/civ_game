// gomath.h - the handful of math functions the game uses, computed step for step as Go's
// pure-Go math package computes them, so that the port reaches the same numbers as the Go game
// built for a 32-bit target (GOARCH=386), where Go uses no assembly for Exp, Log or Pow.
#ifndef KALYRIA_GOMATH_H
#define KALYRIA_GOMATH_H

#include "core.h"

real goFloor(real x);
real goCeil(real x);
real goTrunc(real x);
// goRound rounds half away from zero, as math.Round does.
real goRound(real x);
real goAbs(real x);
real goExp(real x);
real goLog(real x);
real goPow(real x, real y);
real goSqrt(real x);
bool goIsNaN(real x);
// goIsInf reports whether x is an infinity: either when sign is 0, else the one of that sign.
bool goIsInf(real x, int sign);
real goInf(int sign);
real goNaN();

// fmax2 and fmin2 are math.Max and math.Min, including their treatment of NaN and signed zero.
real fmax2(real a, real b);
real fmin2(real a, real b);

// RoundTo rounds val to the given number of decimal places and turns -0 into 0.
real RoundTo(real val, int decimals);

#endif
