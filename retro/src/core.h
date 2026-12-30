// core.h - the small runtime the port stands on: Go-like integers and reals, strings that live
// in an arena, growable lists, fixed lists and small maps. No STL, no exceptions, no RTTI.
//
// Builds with Open Watcom C++ (32-bit DOS) and with g++ -std=c++98 (Linux).
#ifndef KALYRIA_CORE_H
#define KALYRIA_CORE_H

#include <stddef.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// ---------------------------------------------------------------------------------------------
// Numbers
// ---------------------------------------------------------------------------------------------

// Int is Go's int: 64 bits on Linux, 32 bits under DOS. Always print it with %ld.
typedef long Int;
// real is Go's float64.
typedef double real;

#if defined(__WATCOMC__)
typedef __int64 i64;
typedef unsigned __int64 u64;
typedef unsigned long u32;
#else
typedef long long i64;
typedef unsigned long long u64;
typedef unsigned int u32;
#endif

#if defined(__GNUC__)
#define PRINTF_LIKE(fmtIdx, argIdx) __attribute__((format(printf, fmtIdx, argIdx)))
#else
#define PRINTF_LIKE(fmtIdx, argIdx)
#endif

// LOCAL marks a function used only in its own file: write it where C would say `static`, which
// is what it means. It is a word of its own because of the 16-bit build (set aside on the git
// branch retro-dos16), where such functions could not be static; their names are still unique
// across the program, so that build can be taken up again.
#define LOCAL static

template <class T> inline T Min(T a, T b) { return b < a ? b : a; }
template <class T> inline T Max(T a, T b) { return a < b ? b : a; }
template <class T> inline T Clamp(T v, T lo, T hi) { return v < lo ? lo : (hi < v ? hi : v); }

// Go's min and max over mixed int widths come up often enough to want plain overloads.
inline Int imin(Int a, Int b) { return b < a ? b : a; }
inline Int imax(Int a, Int b) { return a < b ? b : a; }

void fatal(const char *msg);
// overflowed stops the program because a fixed-size container of the given kind and capacity
// was asked to hold one item too many: its capacity was chosen too small.
void overflowed(const char *kind, int capacity);

// goZero gives Go's zero value for a type: T() for most, but "" for a string (never null).
// Call it as goZero((T *)0).
template <class T> inline T goZero(T *) { return T(); }
inline const char *goZero(const char **) { return ""; }

// RawArr<T, N> is room for N items of T that the compiler does not construct. The containers
// below keep their items in one, and give each item a value by assignment before it is read.
//
// It exists because of the 16-bit build (set aside on the git branch retro-dos16): there Open
// Watcom's way of constructing an array of structs hung the program, so the port declares no
// array, and no `new T[n]`, of a struct that has a constructor. Declare a RawArr instead and
// assign every element (`a[i] = T();`) before using it. The 32-bit build does not need this,
// but it costs nothing and keeps the 16-bit build possible.
template <class T, int N> struct RawArr {
    union {
        char bytes[N * sizeof(T)];
        double alignReal;
        long alignLong;
        void *alignPtr;
    } raw;

    T *ptr() { return (T *)raw.bytes; }
    const T *ptr() const { return (const T *)raw.bytes; }
    T &operator[](int i) { return ((T *)raw.bytes)[i]; }
    const T &operator[](int i) const { return ((const T *)raw.bytes)[i]; }
};

// ---------------------------------------------------------------------------------------------
// Strings
// ---------------------------------------------------------------------------------------------

// Str is an immutable, NUL-terminated string: a literal, a kept string (see keep), or a
// temporary in the arena. It is never null; the empty string is "".
typedef const char *Str;

// Arena hands out memory that is released all at once.
struct Arena {
    struct Block {
        Block *next;
        unsigned used;
        unsigned cap;
    };
    Block *head;     // the block being filled
    Block *spare;    // emptied blocks kept for reuse
    unsigned blockSize;
    unsigned long total; // bytes handed out since the last reset
    unsigned long peak;
    unsigned long held;  // bytes taken from the system, in use or spare

    // A Mark remembers how full the arena is; release(mark) frees everything taken since.
    struct Mark {
        Block *block;
        unsigned used;
        unsigned long total;
    };

    void init(unsigned blockBytes);
    Mark mark() const;
    void release(const Mark &m);
    void *alloc(unsigned n);
    // reserve returns room for at least n bytes without taking it; commit then takes what was used.
    char *reserve(unsigned n);
    void commit(unsigned n);
    void reset();
    // trim gives the emptied blocks back to the system.
    void trim();
    bool owns(const void *p) const;
};

// tmp holds temporaries: everything sfmt and the list and string helpers make. The front end
// empties it between screens (tmpReset); nothing kept in the world may point into it.
extern Arena g_tmp;
void memStats(FILE *f);
void tmpReset();
// tmpGiveBack returns to the system the memory that freed temporaries held: call it before
// something large is made (a world), so that the room a past year's temporaries took is
// there for it.
void tmpGiveBack();
void *tmpAlloc(unsigned n);

// TmpScope frees, when it goes out of scope, every temporary made since it was declared. Use it
// around one pass of a menu loop or one large computation. Nothing made inside may be used
// after the scope ends: a string that must survive is made before the scope, or kept.
struct TmpScope {
    Arena::Mark m;
    TmpScope() : m(g_tmp.mark()) {}
    ~TmpScope() { g_tmp.release(m); }

  private:
    TmpScope(const TmpScope &);
    TmpScope &operator=(const TmpScope &);
};

// keep returns a lasting copy of s (one copy per distinct text), for strings stored in the world.
Str keep(Str s);
void keepReset();
bool isTmp(Str s);

Str sfmt(const char *fmt, ...) PRINTF_LIKE(1, 2);
Str svfmt(const char *fmt, va_list ap);

inline bool seq(Str a, Str b) { return strcmp(a, b) == 0; }
inline bool sempty(Str s) { return s[0] == 0; }
inline int slen(Str s) { return (int)strlen(s); }
int scmp(Str a, Str b);
bool scontains(Str s, Str sub);
bool shasPrefix(Str s, Str prefix);
bool shasSuffix(Str s, Str suffix);
int sindex(Str s, Str sub);     // -1 when absent
int slastIndex(Str s, Str sub); // -1 when absent
Str ssub(Str s, int from, int to); // s[from:to]
Str sfrom(Str s, int from);        // s[from:]
Str scat(Str a, Str b);
Str scat3(Str a, Str b, Str c);
Str srepeat(Str s, int count);
Str supper(Str s);
Str slower(Str s);
Str strimSpace(Str s);
Str strimPrefix(Str s, Str prefix);
Str strimSuffix(Str s, Str suffix);
Str sreplaceAll(Str s, Str from, Str to);
// stitle upper-cases the first letter of s.
Str scapitalize(Str s);

// fmtV formats a real as Go's %v does: the shortest digits that read back the same.
Str fmtV(real v);
// fmtComma formats 12500 as "12,500".
Str fmtComma(Int n);

// ---------------------------------------------------------------------------------------------
// List<T>: Go's slice. Storage is in the tmp arena, so a List is a temporary; copying one
// shares storage as copying a slice does.
// ---------------------------------------------------------------------------------------------

template <class T> struct List {
    T *p;
    int n;
    int cap;

    List() : p(0), n(0), cap(0) {}

    int len() const { return n; }
    bool empty() const { return n == 0; }
    T &operator[](int i) { return p[i]; }
    const T &operator[](int i) const { return p[i]; }
    T &last() { return p[n - 1]; }

    void grow(int want) {
        if (want <= cap) return;
        int c = cap < 4 ? 4 : cap * 2;
        if (c < want) c = want;
        T *np = (T *)tmpAlloc((unsigned)(c * sizeof(T)));
        for (int i = 0; i < n; i++) np[i] = p[i];
        p = np;
        cap = c;
    }
    void push(const T &v) {
        if (n == cap) grow(n + 1);
        p[n++] = v;
    }
    void append(const List<T> &o) {
        grow(n + o.n);
        for (int i = 0; i < o.n; i++) p[n++] = o.p[i];
    }
    void clear() { n = 0; }
    // resize makes the list count items long; new items take T's zero value (Go: make([]T, count)).
    void resize(int count) {
        grow(count);
        for (int i = n; i < count; i++) p[i] = goZero((T *)0);
        n = count;
    }
    void removeAt(int i) {
        for (int j = i + 1; j < n; j++) p[j - 1] = p[j];
        n--;
    }
    void insertAt(int i, const T &v) {
        grow(n + 1);
        for (int j = n; j > i; j--) p[j] = p[j - 1];
        p[i] = v;
        n++;
    }
    List<T> clone() const {
        List<T> r;
        r.grow(n);
        for (int i = 0; i < n; i++) r.p[i] = p[i];
        r.n = n;
        return r;
    }
    // slice returns p[from:to] sharing storage.
    List<T> slice(int from, int to) const {
        List<T> r;
        r.p = p + from;
        r.n = to - from;
        r.cap = to - from;
        return r;
    }
    int indexOf(const T &v) const {
        for (int i = 0; i < n; i++)
            if (p[i] == v) return i;
        return -1;
    }
    bool contains(const T &v) const { return indexOf(v) >= 0; }
};

typedef List<Str> StrList;

// TmpCarry frees every temporary made since it was declared except one list of strings, which
// it hands on: for a step of a long computation that makes many temporaries and whose only
// result is a list of notes.
//
//     StrList notes;
//     {
//         TmpCarry carry;
//         notes = carry.out(RunAnnualEconomy(...));
//     }
//
// As with TmpScope, nothing else made since the declaration may be used after out(); and no
// list that was made before the declaration may be added to in between, since adding moves
// a list's items to new room that out() then frees.
struct TmpCarry {
    Arena::Mark m;
    TmpCarry() : m(g_tmp.mark()) {}
    StrList out(const StrList &l);

  private:
    TmpCarry(const TmpCarry &);
    TmpCarry &operator=(const TmpCarry &);
};

// listOfN copies an array into a List (for Go slice literals).
template <class T> List<T> listOfN(const T *items, int count) {
    List<T> r;
    r.grow(count);
    for (int i = 0; i < count; i++) r.p[i] = items[i];
    r.n = count;
    return r;
}
// strList builds a list of strings; end the arguments with 0: strList("a", "b", (Str)0).
StrList strList(Str first, ...);

// SB is Go's strings.Builder: add pieces, then take the whole.
struct SB {
    StrList parts;
    void add(Str s) { parts.push(s); }
    void addf(const char *fmt, ...) PRINTF_LIKE(2, 3);
    void addByte(char c);
    int len() const;
    Str str() const;
};

bool slContains(const StrList &l, Str s);
int slIndex(const StrList &l, Str s);
Str sjoin(const StrList &l, Str sep);
StrList ssplit(Str s, Str sep);
StrList sfields(Str s);
// containsAny reports whether s contains any of the given substrings; end the list with 0.
bool containsAny(Str s, ...);

// Insertion sort: stable, and what Go's sort does for the short lists this game has. less(a, b)
// says whether a must come before b.
template <class T> void sortStable(T *p, int n, bool (*less)(const T &, const T &)) {
    for (int i = 1; i < n; i++) {
        T v = p[i];
        int j = i;
        while (j > 0 && less(v, p[j - 1])) {
            p[j] = p[j - 1];
            j--;
        }
        p[j] = v;
    }
}
// The same with a context pointer, for comparisons that need more than the two items.
template <class T> void sortStableCtx(T *p, int n, bool (*less)(const T &, const T &, void *), void *ctx) {
    for (int i = 1; i < n; i++) {
        T v = p[i];
        int j = i;
        while (j > 0 && less(v, p[j - 1], ctx)) {
            p[j] = p[j - 1];
            j--;
        }
        p[j] = v;
    }
}
void sortStrs(StrList &l);

// ---------------------------------------------------------------------------------------------
// FixedVec<T, N>: a list with room for N items held in place, for lists kept in the world.
// ---------------------------------------------------------------------------------------------

template <class T, int N> struct FixedVec {
    RawArr<T, N> items; // only the first n are in use
    int n;

    FixedVec() : n(0) {}

    int len() const { return n; }
    bool empty() const { return n == 0; }
    bool full() const { return n >= N; }
    T &operator[](int i) { return items[i]; }
    const T &operator[](int i) const { return items[i]; }
    T &last() { return items[n - 1]; }
    // push appends v; a full list is a bug in the capacity chosen, so it stops the program.
    void push(const T &v) {
        if (n >= N) overflowed("FixedVec", N);
        items[n++] = v;
    }
    void clear() { n = 0; }
    void removeAt(int i) {
        for (int j = i + 1; j < n; j++) items[j - 1] = items[j];
        n--;
    }
    int indexOf(const T &v) const {
        for (int i = 0; i < n; i++)
            if (items[i] == v) return i;
        return -1;
    }
    bool contains(const T &v) const { return indexOf(v) >= 0; }
    void insertAt(int i, const T &v) {
        if (n >= N) overflowed("FixedVec", N);
        for (int j = n; j > i; j--) items[j] = items[j - 1];
        items[i] = v;
        n++;
    }
    // toList copies the items into a temporary List (Go: slices.Clone, or passing the slice on).
    List<T> toList() const {
        List<T> r;
        r.grow(n);
        for (int i = 0; i < n; i++) r.p[i] = items[i];
        r.n = n;
        return r;
    }
    // assign replaces the contents with those of a List.
    void assign(const List<T> &l) {
        if (l.n > N) overflowed("FixedVec", N);
        for (int i = 0; i < l.n; i++) items[i] = l.p[i];
        n = l.n;
    }
};

// ---------------------------------------------------------------------------------------------
// SMap<V, N>: a small map from strings to V, kept in the order keys were first set. Lookup is
// a linear search, which is right for the handful of keys these maps hold. Keys are not
// copied: they must be literals or kept strings, or else live as long as the map (see KMap).
//
// A Go map is nil until made; isNil() tells the two apart where the Go code does. Setting a
// key makes the map. With the third template argument true, the map keeps its keys.
// ---------------------------------------------------------------------------------------------

template <class V, int N, bool KEEPS = false> struct SMap {
    Str keys[N];
    RawArr<V, N> vals; // only the first n are in use
    int n;
    bool made;

    SMap() : n(0), made(false) {}

    void make() {
        n = 0;
        made = true;
    }
    void setNil() {
        n = 0;
        made = false;
    }
    bool isNil() const { return !made; }
    int len() const { return n; }
    int find(Str k) const {
        for (int i = 0; i < n; i++)
            if (keys[i] == k || seq(keys[i], k)) return i;
        return -1;
    }
    bool has(Str k) const { return find(k) >= 0; }
    // get returns the value for k, or V's zero value when k is absent, as a Go map does.
    V get(Str k) const {
        int i = find(k);
        if (i < 0) return goZero((V *)0);
        return vals[i];
    }
    // at returns the place for k, making it (zeroed) when absent.
    V &at(Str k) {
        int i = find(k);
        if (i >= 0) return vals[i];
        if (n >= N) overflowed("SMap", N);
        made = true;
        keys[n] = KEEPS ? keep(k) : k;
        vals[n] = goZero((V *)0);
        return vals[n++];
    }
    void set(Str k, const V &v) { at(k) = v; }
    void del(Str k) { delAt(find(k)); }
    void delAt(int i) {
        if (i < 0) return;
        for (int j = i + 1; j < n; j++) {
            keys[j - 1] = keys[j];
            vals[j - 1] = vals[j];
        }
        n--;
    }
    void clear() { n = 0; }
};

// KMap<V, N> is an SMap that keeps (see keep) each new key, for maps stored in the world whose
// keys are built at run time. It adds nothing of its own to SMap<V, N, true>: an earlier
// version that overrode at() and set() was miscompiled by Open Watcom for 16-bit DOS (a build
// now set aside on the git branch retro-dos16).
template <class V, int N> struct KMap : SMap<V, N, true> {};

// OkMsg is Go's common (bool, string) result.
struct OkMsg {
    bool ok;
    Str msg;
    OkMsg() : ok(false), msg("") {}
    OkMsg(bool o, Str m) : ok(o), msg(m) {}
};

#endif
