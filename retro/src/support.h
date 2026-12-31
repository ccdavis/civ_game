// support.h - the few world-level containers that are not plain templates: a pair of realms,
// the table of realms, and the chronicle's lines.
#ifndef KALYRIA_SUPPORT_H
#define KALYRIA_SUPPORT_H

#include "core.h"
#include "nations.h"

struct Nation;

// NationPair is Go's NationPair ([2]string): two realm ids in canonical order (a <= b).
struct NationPair {
    Str a, b;

    NationPair() : a(""), b("") {}
    NationPair(Str x, Str y) : a(x), b(y) {}
    Str operator[](int i) const { return i == 0 ? a : b; }
    bool operator==(const NationPair &o) const { return seq(a, o.a) && seq(b, o.b); }
    bool operator!=(const NationPair &o) const { return !(*this == o); }
};
inline bool goEq(const NationPair *x, const NationPair *y) { return *x == *y; }

// MakePair returns the pair in canonical order, holding lasting strings (safe to store).
NationPair MakePair(Str a, Str b);

// NationTable is Go's map[string]*Nation: the realms of a world, owned by the table.
struct NationTable {
    Nation *slots[NATION_COUNT];

    NationTable();
    ~NationTable();
    // get returns the realm with this id, or 0 when there is none (Go: w.Nations[id]).
    Nation *get(Str id) const {
        int i = nationIndex(id);
        return i < 0 ? 0 : slots[i];
    }
    bool has(Str id) const { return get(id) != 0; }
    int len() const;
    // add makes a new, zero-valued realm under id (replacing any already there) and returns it.
    Nation *add(Str id);
    // del removes and frees the realm with this id.
    void del(Str id);

  private:
    NationTable(const NationTable &);
    NationTable &operator=(const NationTable &);
};

// ChronicleLog is the world's Chronicle ([]string in Go): lines of history, oldest first.
// It copies what it is given, so a temporary string may be pushed.
// Under 16-bit Medium model (__MEDIUM__), line strings are kept in far memory (_fmalloc)
// so a 50-year chronicle consumes almost zero DGROUP space.
#if (defined(__WATCOMC__) || defined(__TURBOC__)) && defined(__MEDIUM__)
#if defined(__TURBOC__)
#define CHRON_FAR far
#else
#define CHRON_FAR __far
#endif
struct ChronicleLog {
    char CHRON_FAR **lines;
    int n;
    int cap;

    ChronicleLog() : lines(0), n(0), cap(0) {}
    ~ChronicleLog() { clear(); free(lines); }
    int len() const { return n; }
    Str operator[](int i) const;
    void push(Str line);
    void deleteFront(int count);
    void clear();

  private:
    ChronicleLog(const ChronicleLog &);
    ChronicleLog &operator=(const ChronicleLog &);
};
#else
struct ChronicleLog {
    char **lines;
    int n;
    int cap;

    ChronicleLog() : lines(0), n(0), cap(0) {}
    ~ChronicleLog() { clear(); free(lines); }
    int len() const { return n; }
    Str operator[](int i) const { return lines[i]; }
    void push(Str line);
    // deleteFront drops the oldest count lines.
    void deleteFront(int count);
    void clear();

  private:
    ChronicleLog(const ChronicleLog &);
    ChronicleLog &operator=(const ChronicleLog &);
};
#endif

#endif
