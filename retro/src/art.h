// art.h - the words of the Go game's art package (internal/art). That package draws a picture of
// the capital and of each battle for the browser, and can describe each picture in a sentence or
// two; the text game prints only the description. The port has no pictures, so it keeps only the
// words, for the two pictures the text game describes.
#ifndef KALYRIA_ART_H
#define KALYRIA_ART_H

#include "api.h"

// CityWords is art.OfCity(w, n).Words(): the capital of realm n, described.
Str CityWords(WorldState *w, Nation *n);
// ResultWords is art.OfResult(w, r) followed by Words(): the battle described. It returns
// false, leaving *words alone, when OfResult reports there is no picture (its second result).
bool ResultWords(WorldState *w, BattleResult r, Str *words);

#endif
