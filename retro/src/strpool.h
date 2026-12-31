// strpool.h - external string pool (KALYRIA.STR) for keeping prose, art descriptions,
// menus, and message templates out of resident RAM.
#ifndef KALYRIA_STRPOOL_H
#define KALYRIA_STRPOOL_H

#include "core.h"

// strPoolOpen opens KALYRIA.STR (searching next to argv0 first, then the current directory).
// Must be called once at startup before any extStr/extKeep call.
void strPoolOpen(const char *argv0);
void strPoolClose();

// extStr loads string id from KALYRIA.STR into the g_tmp arena (freed on TmpScope/tmpReset).
Str extStr(unsigned short id);

// extTmp loads an immediately-consumed string (format string, print line, search needle) into
// a small circular buffer so it uses zero g_tmp arena space.
Str extTmp(unsigned short id);

// extKeep loads string id from KALYRIA.STR and returns a lasting copy (via keep()).
Str extKeep(unsigned short id);

// strResolve resolves a 3-byte SOH-tagged external string literal ("\x01<lo><hi>") on demand,
// or returns s unchanged for ordinary strings.
Str strResolve(Str s);

#endif
