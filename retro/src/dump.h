// dump.h - the world as JSON, in the Go game's save format.
#ifndef KALYRIA_DUMP_H
#define KALYRIA_DUMP_H

#include "api.h"

// DumpWorldJSON writes the world as one JSON document with the Go game's field names. Fields
// the Go game leaves out when empty are written here with their zero values.
void DumpWorldJSON(WorldState *world, FILE *f);

#endif
