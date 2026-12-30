// nations.h - the seven realms as map keys. The Go game keys its maps by nation id strings;
// here those maps are arrays indexed by the realm's place in NationOrder, behind the same
// get / set / has / del vocabulary, so the game code reads as the Go code does.
#ifndef KALYRIA_NATIONS_H
#define KALYRIA_NATIONS_H

#include "core.h"

enum { NATION_COUNT = 7 };

// NationOrder is the canonical display and simulation order of the realms.
extern const Str NationOrder[NATION_COUNT];

// nationIndex returns id's place in NationOrder, or -1 for a string that names no realm.
int nationIndex(Str id);
// nationKey returns the canonical (literal) string for a realm id, or "" for no realm; use it
// when storing an id that was read from a file or built at run time.
Str nationKey(Str id);

// NationMap<V> is a Go map[string]V keyed by nation id. Ranging over it visits realms in
// NationOrder: for (int i = 0; i < NATION_COUNT; i++) if (m.hasAt(i)) { ... NationOrder[i], m.vals[i] ... }
template <class V> struct NationMap {
    RawArr<V, NATION_COUNT> vals; // an entry is in use only while its bit in present is set
    unsigned char present; // bit i is set when NationOrder[i] has a value
    bool made;             // false for a nil map

    NationMap() : present(0), made(false) {}

    void make() {
        present = 0;
        made = true;
    }
    void setNil() {
        present = 0;
        made = false;
    }
    bool isNil() const { return !made; }
    void clear() { present = 0; }
    int len() const {
        int c = 0;
        for (int i = 0; i < NATION_COUNT; i++)
            if ((present >> i) & 1) c++;
        return c;
    }
    bool hasAt(int i) const { return i >= 0 && ((present >> i) & 1) != 0; }
    bool has(Str id) const { return hasAt(nationIndex(id)); }
    // get returns the value for id, or V's zero value when absent, as a Go map does.
    V get(Str id) const {
        int i = nationIndex(id);
        if (!hasAt(i)) return goZero((V *)0);
        return vals[i];
    }
    // at returns the place for id, making it (zeroed) when absent.
    V &at(Str id) {
        int i = nationIndex(id);
        if (i < 0) fatal("NationMap: unknown realm");
        if (!((present >> i) & 1)) {
            vals[i] = goZero((V *)0);
            present = (unsigned char)(present | (1u << i));
            made = true;
        }
        return vals[i];
    }
    void set(Str id, const V &v) { at(id) = v; }
    void del(Str id) {
        int i = nationIndex(id);
        if (i >= 0) present = (unsigned char)(present & ~(1u << i));
    }
};

// NationMatrix<V> is a Go map[string]map[string]V keyed twice by nation id.
template <class V> struct NationMatrix {
    RawArr<NationMap<V>, NATION_COUNT> rows; // a row is in use only while its bit in present is set
    unsigned char present;
    bool made;

    NationMatrix() : present(0), made(false) {
        for (int i = 0; i < NATION_COUNT; i++) {
            rows[i].present = 0;
            rows[i].made = false;
        }
    }

    void make() {
        present = 0;
        made = true;
    }
    void setNil() {
        present = 0;
        made = false;
    }
    bool isNil() const { return !made; }
    int len() const {
        int c = 0;
        for (int i = 0; i < NATION_COUNT; i++)
            if ((present >> i) & 1) c++;
        return c;
    }
    bool hasRowAt(int i) const { return i >= 0 && ((present >> i) & 1) != 0; }
    // hasRow reports whether m[a] exists (the Go test `inner, ok := m[a]`).
    bool hasRow(Str a) const { return hasRowAt(nationIndex(a)); }
    // row returns m[a], making it when absent.
    NationMap<V> &row(Str a) {
        int i = nationIndex(a);
        if (i < 0) fatal("NationMatrix: unknown realm");
        if (!((present >> i) & 1)) {
            rows[i].make();
            present = (unsigned char)(present | (1u << i));
            made = true;
        }
        return rows[i];
    }
    void delRow(Str a) {
        int i = nationIndex(a);
        if (i >= 0) present = (unsigned char)(present & ~(1u << i));
    }
    // has reports whether m[a][b] exists.
    bool has(Str a, Str b) const {
        int i = nationIndex(a);
        return hasRowAt(i) && rows[i].has(b);
    }
    // get returns m[a][b], or V's zero value when either key is absent.
    V get(Str a, Str b) const {
        int i = nationIndex(a);
        if (!hasRowAt(i)) return goZero((V *)0);
        return rows[i].get(b);
    }
    V &at(Str a, Str b) { return row(a).at(b); }
    void set(Str a, Str b, const V &v) { row(a).at(b) = v; }
};

#endif
