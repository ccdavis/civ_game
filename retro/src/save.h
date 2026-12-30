// save.h - saving and loading a world.
//
// There are two formats. The Go game's JSON (dump.cpp) lets a game be carried between this
// port and the Go game, and is what the tests compare. The port's own binary format
// (savebin.cpp) is several times smaller and quicker to read and write, which matters on a
// floppy disk and a slow machine; it is used when KALYRIA_BINSAVE is defined, as it is for DOS. A
// program built that way cannot read JSON saves, and need not be linked with dump.cpp.
#ifndef KALYRIA_SAVE_H
#define KALYRIA_SAVE_H

#include "api.h"
#include "dump.h"

#if defined(__WATCOMC__) && !defined(KALYRIA_JSONSAVE) && !defined(KALYRIA_BINSAVE)
#define KALYRIA_BINSAVE
#endif

// SAVE_EXT is the ending of a save file's name, and saveFileName the name the game offers for a
// world: Go's "<realm>_yr<year>.json", or a name DOS can hold such as "orest12.sav".
#if defined(KALYRIA_BINSAVE)
#define SAVE_EXT ".sav"
#else
#define SAVE_EXT ".json"
#endif
Str saveFileName(WorldState *w);
// saveFileNameFrom makes what the player typed into a save file's name: without any directory,
// with the right ending and, for the binary format, cut to the eight characters DOS allows.
Str saveFileNameFrom(Str typed);

// JsonIn reads JSON from a file, one value at a time, without building a tree.
struct JsonIn {
    FILE *f;
    int c;    // the next character, or EOF
    Str err;  // "" until something goes wrong; then every read does nothing

    void init(FILE *file);
    bool ok() const { return err[0] == 0; }
    void fail(Str msg);
    void ws();
    // eat consumes ch (after white space) and reports whether it was there.
    bool eat(char ch);
    // expect is eat, failing when ch is not there.
    void expect(char ch);
    // readNull consumes the word null if it is next.
    bool readNull();
    // readString reads a string into buf (cut at cap-1 bytes), with escapes resolved.
    void readString(char *buf, int cap);
    real readNumber();
    i64 readInt64();
    bool readBool();
    // skipValue reads and discards one value of any kind.
    void skipValue();
};

// ReadWorldJSON fills w from JSON (dump.cpp). It does not Normalize; LoadWorld does.
bool ReadWorldJSON(WorldState *w, FILE *f, Str *err);

// WriteWorldBin and ReadWorldBin write and read the binary format (savebin.cpp). Like
// ReadWorldJSON, ReadWorldBin does not Normalize.
void WriteWorldBin(WorldState *world, FILE *f);
bool ReadWorldBin(WorldState *w, FILE *f, Str *err);

// SaveWorld writes a world to a save file and returns the path; *err is "" on success.
Str SaveWorld(WorldState *world, Str path, Str *err);
// LoadWorld reads a world from a save file, ready to play; on failure it returns 0 and sets *err.
WorldState *LoadWorld(Str path, Str *err);

#endif
