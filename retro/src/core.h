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
#if defined(__TURBOC__)
typedef unsigned char bool;
enum { false = 0, true = 1 };
inline void *operator new(size_t, void *p) { return p; }
#else
#include <new>
#endif

// ---------------------------------------------------------------------------------------------
// Numbers
// ---------------------------------------------------------------------------------------------

// Int is Go's int: 64 bits on Linux, 32 bits under DOS. Always print it with %ld.
typedef long Int;
// real is Go's float64 by default, 32-bit float under KALYRIA_COMPACT, or Q21.10 fixed-point
// under KALYRIA_FIXED (zero FPU, zero FP runtime library).
// Under KALYRIA_FIXED_AST (used only by clang++ in tools/mkfixed.py to type-check and lower
// operations), real is a strict struct Fixed; in actual DOS builds (KALYRIA_FIXED), real is a
// native 32-bit scalar `long` so 16-bit compilers keep values in DX:AX with zero wrapper bloat.
#if defined(KALYRIA_FIXED) && defined(KALYRIA_FIXED_AST)
enum { FX_SHIFT = 10, FX_ONE = 1024, FX_HALF = 512, FX_MASK = 1023 };
typedef long FixedRaw;
enum FxRawTag { FX_RAW_TAG = 0 };

struct Fixed {
    long r;
    Fixed() : r(0) {}
    Fixed(int v) : r((long)v << FX_SHIFT) {}
    Fixed(long v) : r(v << FX_SHIFT) {}
    Fixed(unsigned v) : r((long)v << FX_SHIFT) {}
    Fixed(unsigned long v) : r((long)v << FX_SHIFT) {}
    Fixed(long x, FxRawTag) : r(x) {}
    long toLong() const { return r >= 0 ? (r >> FX_SHIFT) : -((-r) >> FX_SHIFT); }

    Fixed operator-() const { return Fixed(-r, FX_RAW_TAG); }
    Fixed operator+() const { return *this; }
    Fixed &operator+=(Fixed o) { r += o.r; return *this; }
    Fixed &operator-=(Fixed o) { r -= o.r; return *this; }
    Fixed &operator*=(Fixed o);
    Fixed &operator/=(Fixed o);
};

inline Fixed fxRaw(long x) { return Fixed(x, FX_RAW_TAG); }
inline Fixed fromFixedRaw(FixedRaw x) { return Fixed(x, FX_RAW_TAG); }
inline Int realToInt(Fixed x) { return x.toLong(); }
inline Int fxKToHeadcount(Fixed k) {
    if (k.r <= 0) return 0;
    long ip = k.r >> FX_SHIFT;
    long fp = k.r & FX_MASK;
    return ip * 1000L + ((fp * 1000L) >> FX_SHIFT);
}

inline Fixed operator+(Fixed a, Fixed b) { return Fixed(a.r + b.r, FX_RAW_TAG); }
inline Fixed operator-(Fixed a, Fixed b) { return Fixed(a.r - b.r, FX_RAW_TAG); }
Fixed operator*(Fixed a, Fixed b);
Fixed operator/(Fixed a, Fixed b);
inline Fixed operator*(Fixed a, int n) { return Fixed(a.r * (long)n, FX_RAW_TAG); }
inline Fixed operator*(int n, Fixed a) { return Fixed(a.r * (long)n, FX_RAW_TAG); }
inline Fixed operator*(Fixed a, long n) { return Fixed(a.r * n, FX_RAW_TAG); }
inline Fixed operator*(long n, Fixed a) { return Fixed(a.r * n, FX_RAW_TAG); }
inline bool operator==(Fixed a, Fixed b) { return a.r == b.r; }
inline bool operator!=(Fixed a, Fixed b) { return a.r != b.r; }
inline bool operator<(Fixed a, Fixed b) { return a.r < b.r; }
inline bool operator<=(Fixed a, Fixed b) { return a.r <= b.r; }
inline bool operator>(Fixed a, Fixed b) { return a.r > b.r; }
inline bool operator>=(Fixed a, Fixed b) { return a.r >= b.r; }

typedef Fixed real;
#elif defined(KALYRIA_FIXED)
enum { FX_SHIFT = 10, FX_ONE = 1024, FX_HALF = 512, FX_MASK = 1023 };
typedef long real;
typedef long FixedRaw;

long fxMul(long a, long b);
long fxDiv(long a, long b);
inline long &fxMulEq(long &a, long b) { a = fxMul(a, b); return a; }
inline long &fxDivEq(long &a, long b) { a = fxDiv(a, b); return a; }
#define fxRaw(x) ((long)(x))
#define fromFixedRaw(x) ((long)(x))
#define fxI(n) (((long)(n)) << FX_SHIFT)
inline Int realToInt(long x) { return x >= 0 ? (x >> FX_SHIFT) : -((-x) >> FX_SHIFT); }
inline Int fxKToHeadcount(long k) {
    if (k <= 0) return 0;
    long ip = k >> FX_SHIFT;
    long fp = k & FX_MASK;
    return ip * 1000L + ((fp * 1000L) >> FX_SHIFT);
}
#elif defined(KALYRIA_COMPACT)
typedef float real;
typedef float FixedRaw;
inline real fromFixedRaw(FixedRaw x) { return x; }
inline Int realToInt(real x) { return (Int)x; }
#else
typedef double real;
typedef double FixedRaw;
inline real fromFixedRaw(FixedRaw x) { return x; }
inline Int realToInt(real x) { return (Int)x; }
#endif

#if defined(__WATCOMC__)
typedef __int64 i64;
typedef unsigned __int64 u64;
typedef unsigned long u32;
#elif defined(__TURBOC__)
typedef long i64;
typedef unsigned long u64;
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

#if defined(__WATCOMC__) && defined(__MEDIUM__)
#define STATIC_FAR __far
#elif defined(__TURBOC__) && defined(__MEDIUM__)
#define STATIC_FAR far
#else
#define STATIC_FAR
#endif

template <class T> inline T Min(T a, T b) { return b < a ? b : a; }
template <class T> inline T Max(T a, T b) { return a < b ? b : a; }
template <class T> inline T Clamp(T v, T lo, T hi) { return v < lo ? lo : (hi < v ? hi : v); }
inline Int ClampInt(Int v, Int lo, Int hi) { return v < lo ? lo : (hi < v ? hi : v); }
#if defined(KALYRIA_COMPACT)
inline real Min(real a, real b) { return b < a ? b : a; }
inline real Max(real a, real b) { return a < b ? b : a; }
inline real Clamp(real v, real lo, real hi) { return v < lo ? lo : (hi < v ? hi : v); }
#endif

// Go's min and max over mixed int widths come up often enough to want plain overloads.
inline Int imin(Int a, Int b) { return b < a ? b : a; }
inline Int imax(Int a, Int b) { return a < b ? b : a; }

void fatal(const char *msg);
// overflowed stops the program because a fixed-size container of the given kind and capacity
// was asked to hold one item too many: its capacity was chosen too small.
void overflowed(const char *kind, int capacity);

// goZero gives Go's zero value for a type: T() for most, but "" for a string (never null).
// Call it as goZero((T *)0). goZeroAt constructs the zero value in place without a stack temporary.
// Primitive overloads are explicit because Open Watcom (C++98) leaves `new (p) T()` uninitialized
// for scalar types.
template <class T> inline T goZero(T *) { return T(); }
template <class T> inline bool goEq(const T *a, const T *b) { return memcmp(a, b, sizeof(T)) == 0; }
inline const char *goZero(const char **) { return ""; }
#if !(defined(KALYRIA_FIXED) && !defined(KALYRIA_FIXED_AST))
inline real goZero(real *) { return 0; }
#endif
inline Int goZero(Int *) { return 0; }
inline int goZero(int *) { return 0; }
inline bool goZero(bool *) { return false; }
template <class T> inline void goZeroAt(T *p) { new (p) T(); }
inline void goZeroAt(const char **p) { *p = ""; }
#if !(defined(KALYRIA_FIXED) && !defined(KALYRIA_FIXED_AST))
inline void goZeroAt(real *p) { *p = 0; }
#endif
inline void goZeroAt(Int *p) { *p = 0; }
inline void goZeroAt(int *p) { *p = 0; }
inline void goZeroAt(bool *p) { *p = false; }
#if !defined(__TURBOC__)
inline void goZeroAt(i64 *p) { *p = 0; }
#endif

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
#if !defined(KALYRIA_FIXED)
        real alignReal;
#endif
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
    // allocStr allocates unaligned bytes for strings without wasting alignment padding.
    char *allocStr(unsigned n);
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
    TmpScope() { m = g_tmp.mark(); }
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

void *rawListGrow(void *p, int n, int *cap, int want, unsigned elemSize);
void rawListAppend(void **p, int *n, int *cap, const void *op, int on, unsigned elemSize);
void rawVecRemoveAt(void *p, int *n, int i, unsigned elemSize);
void *rawHeapReserve(void *p, int *cap, int want, unsigned elemSize);
int smapFind(const Str *keys, int n, Str k);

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
        p = (T *)rawListGrow(p, n, &cap, want, (unsigned)sizeof(T));
    }
    void push(const T &v) {
        if (n == cap) grow(n + 1);
        p[n++] = v;
    }
    void append(const List<T> &o) {
        if (o.n > 0) rawListAppend((void **)&p, &n, &cap, o.p, o.n, (unsigned)sizeof(T));
    }
    void clear() { n = 0; }
    // resize makes the list count items long; new items take T's zero value (Go: make([]T, count)).
    void resize(int count) {
        grow(count);
        for (int i = n; i < count; i++) goZeroAt(&p[i]);
        n = count;
    }
    void removeAt(int i) { rawVecRemoveAt(p, &n, i, (unsigned)sizeof(T)); }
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
            if (goEq((const T *)&p[i], &v)) return i;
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
    TmpCarry() { m = g_tmp.mark(); }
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
inline StrList listOfN(const Str *items, int count) {
    StrList r;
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
// HeapVec<T>: a growable heap-allocated list for world structs. Holds 0 bytes on the heap when
// empty, freeing memory in its destructor. Elements must be trivially destructible (POD-like).
// ---------------------------------------------------------------------------------------------

template <class T> struct HeapVec {
    T *p;
    int n;
    int cap;

    HeapVec() : p(0), n(0), cap(0) {}
    HeapVec(const HeapVec<T> &o) : p(0), n(0), cap(0) {
        if (o.n > 0) {
            p = (T *)malloc((size_t)o.n * sizeof(T));
            if (!p) fatal("out of memory");
            for (int i = 0; i < o.n; i++) p[i] = o.p[i];
            n = o.n;
            cap = o.n;
        }
    }
    ~HeapVec() { free(p); }
    HeapVec<T> &operator=(const HeapVec<T> &o) {
        if (this == &o) return *this;
        if (o.n == 0) {
            n = 0;
            return *this;
        }
        if (o.n > cap) {
            T *np = (T *)realloc(p, (size_t)o.n * sizeof(T));
            if (!np) fatal("out of memory");
            p = np;
            cap = o.n;
        }
        for (int i = 0; i < o.n; i++) p[i] = o.p[i];
        n = o.n;
        return *this;
    }

    int len() const { return n; }
    bool empty() const { return n == 0; }
    T &operator[](int i) { return p[i]; }
    const T &operator[](int i) const { return p[i]; }
    T &last() { return p[n - 1]; }
    void reserve(int want) {
        if (want <= cap) return;
        p = (T *)rawHeapReserve(p, &cap, want, (unsigned)sizeof(T));
    }
    void push(const T &v) {
        if (n == cap) reserve(n + 1);
        p[n++] = v;
    }
    void clear() { n = 0; }
    void removeAt(int i) { rawVecRemoveAt(p, &n, i, (unsigned)sizeof(T)); }
    int indexOf(const T &v) const {
        for (int i = 0; i < n; i++)
            if (goEq((const T *)&p[i], &v)) return i;
        return -1;
    }
    bool contains(const T &v) const { return indexOf(v) >= 0; }
    void insertAt(int i, const T &v) {
        if (n == cap) reserve(n + 1);
        for (int j = n; j > i; j--) p[j] = p[j - 1];
        p[i] = v;
        n++;
    }
    List<T> toList() const {
        List<T> r;
        r.grow(n);
        for (int i = 0; i < n; i++) r.p[i] = p[i];
        r.n = n;
        return r;
    }
    void assign(const List<T> &l) {
        if (l.n > cap) reserve(l.n);
        for (int i = 0; i < l.n; i++) p[i] = l.p[i];
        n = l.n;
    }
};

// ---------------------------------------------------------------------------------------------
// FixedVec<T, N>: a list with room for N items held in place, for lists kept in the world.
// ---------------------------------------------------------------------------------------------

template <class T, int N> struct FixedVec {
    RawArr<T, N> items; // only the first n are in use
    int n;

    FixedVec() : n(0) {}

    int len() const { return n; }
    int cap() const { return N; }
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
            if (goEq((const T *)&items[i], &v)) return i;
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

template <class V, int N> struct SMap {
    Str keys[N];
    RawArr<V, N> vals; // only the first n are in use
    int n;
    bool made;
    bool keeps;

    SMap() : n(0), made(false), keeps(false) {}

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
    int cap() const { return N; }
    int find(Str k) const { return smapFind(keys, n, k); }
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
        keys[n] = keeps ? keep(k) : k;
        goZeroAt(&vals[n]);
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
// keys are built at run time.
template <class V, int N> struct KMap : public SMap<V, N> {
    KMap() { this->keeps = true; }
};

// OkMsg is Go's common (bool, string) result.
struct OkMsg {
    bool ok;
    Str msg;
    OkMsg() : ok(false), msg("") {}
    OkMsg(bool o, Str m) : ok(o), msg(m) {}
};

#endif
