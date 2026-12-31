// core.cpp - arena, kept strings, and the string helpers of core.h.
#include "core.h"
#if defined(KALYRIA_EXTSTR)
#include "strpool.h"
#define RESOLVE(s) strResolve(s)
#else
#define RESOLVE(s) (s)
#endif

#include <ctype.h>
#if !defined(KALYRIA_FIXED)
#include <math.h>
#endif

void fatal(const char *msg) {
    if (strcmp(msg, "out of memory") == 0) memStats(stderr);
    fprintf(stderr, "kalyria: %s\n", msg);
    exit(3);
}

void overflowed(const char *kind, int capacity) {
    fprintf(stderr, "kalyria: a %s with room for %d is full\n", kind, capacity);
    exit(3);
}

// ---------------------------------------------------------------------------------------------
// Arena
// ---------------------------------------------------------------------------------------------

void Arena::init(unsigned blockBytes) {
    head = 0;
    spare = 0;
    blockSize = blockBytes;
    total = 0;
    peak = 0;
    held = 0;
}

LOCAL Arena::Block *newBlock(Arena *a, unsigned need) {
    // Reuse an emptied block when one is big enough.
    Arena::Block **pp = &a->spare;
    while (*pp) {
        if ((*pp)->cap >= need) {
            Arena::Block *b = *pp;
            *pp = b->next;
            b->used = 0;
            return b;
        }
        pp = &(*pp)->next;
    }
    unsigned cap = a->blockSize;
    if (cap < need) cap = need;
    Arena::Block *b = (Arena::Block *)malloc(sizeof(Arena::Block) + cap);
    if (!b) {
        // Blocks that are spare but too small for this may, once freed, join into room for it.
        tmpGiveBack();
        b = (Arena::Block *)malloc(sizeof(Arena::Block) + cap);
    }
    if (!b) fatal("out of memory");
    a->held += sizeof(Arena::Block) + cap;
    b->cap = cap;
    b->used = 0;
    return b;
}

char *Arena::reserve(unsigned n) {
    if (!head || head->cap - head->used < n) {
        Block *b = newBlock(this, n);
        b->next = head;
        head = b;
    }
    return (char *)(head + 1) + head->used;
}

void Arena::commit(unsigned n) {
    // Keep every allocation aligned for reals and far pointers.
    n = (n + 7u) & ~7u;
    if (n > head->cap - head->used) n = head->cap - head->used;
    head->used += n;
    total += n;
    if (total > peak) peak = total;
}

void *Arena::alloc(unsigned n) {
    if (n == 0) n = 1;
    // Align current offset before reserving for structured allocations.
    if (head) {
        unsigned align = (8u - (head->used & 7u)) & 7u;
        if (head->used + align <= head->cap) {
            head->used += align;
            total += align;
        }
    }
    char *p = reserve(n);
    commit(n);
    return p;
}

char *Arena::allocStr(unsigned n) {
    if (n == 0) n = 1;
    char *p = reserve(n);
    head->used += n;
    total += n;
    if (total > peak) peak = total;
    return p;
}

Arena::Mark Arena::mark() const {
    Mark m;
    m.block = head;
    m.used = head ? head->used : 0;
    m.total = total;
    return m;
}

void Arena::release(const Mark &m) {
    while (head && head != m.block) {
        Block *b = head;
        head = b->next;
#ifdef KALYRIA_CHECK
        memset(b + 1, 0x5A, b->cap);
#endif
        b->next = spare;
        spare = b;
    }
    if (head) {
#ifdef KALYRIA_CHECK
        memset((char *)(head + 1) + m.used, 0x5A, head->used - m.used);
#endif
        head->used = m.used;
    }
    total = m.total;
}

void Arena::reset() {
    while (head) {
        Block *b = head;
        head = b->next;
#ifdef KALYRIA_CHECK
        memset(b + 1, 0x5A, b->cap); // make a stale pointer show itself
#endif
        b->next = spare;
        spare = b;
    }
    total = 0;
}

void Arena::trim() {
    while (spare) {
        Block *b = spare;
        spare = b->next;
        held -= sizeof(Block) + b->cap;
        free(b);
    }
}

bool Arena::owns(const void *p) const {
    const char *c = (const char *)p;
    for (const Block *b = head; b; b = b->next) {
        const char *base = (const char *)(b + 1);
        if (c >= base && c < base + b->cap) return true;
    }
    return false;
}

#if defined(KALYRIA_COMPACT)
Arena g_tmp = {0, 0, 512, 0, 0, 0};
#else
Arena g_tmp = {0, 0, 2048, 0, 0, 0};
#endif

void tmpReset() { g_tmp.reset(); }
void tmpGiveBack() { g_tmp.trim(); }
void *tmpAlloc(unsigned n) { return g_tmp.alloc(n); }
bool isTmp(Str s) { return g_tmp.owns(s); }

void *rawListGrow(void *p, int n, int *cap, int want, unsigned elemSize) {
    int c = *cap < 4 ? 4 : *cap * 2;
    if (c < want) c = want;
    void *np = tmpAlloc((unsigned)c * elemSize);
    if (n > 0) memcpy(np, p, (size_t)n * elemSize);
    *cap = c;
    return np;
}

void rawListAppend(void **p, int *n, int *cap, const void *op, int on, unsigned elemSize) {
    int want = *n + on;
    if (want > *cap) *p = rawListGrow(*p, *n, cap, want, elemSize);
    memcpy((char *)(*p) + (size_t)(*n) * elemSize, op, (size_t)on * elemSize);
    *n = want;
}

void rawVecRemoveAt(void *p, int *n, int i, unsigned elemSize) {
    int count = *n;
    if (i < 0 || i >= count) return;
    if (i + 1 < count) {
        memmove((char *)p + (size_t)i * elemSize,
                (char *)p + (size_t)(i + 1) * elemSize,
                (size_t)(count - i - 1) * elemSize);
    }
    *n = count - 1;
}

void *rawHeapReserve(void *p, int *cap, int want, unsigned elemSize) {
    int c = *cap < 4 ? 4 : *cap * 2;
    if (c < want) c = want;
    void *np = realloc(p, (size_t)c * elemSize);
    if (!np) fatal("out of memory");
    *cap = c;
    return np;
}

int smapFind(const Str *keys, int n, Str k) {
    for (int i = 0; i < n; i++)
        if (keys[i] == k || strcmp(keys[i], k) == 0) return i;
    return -1;
}

StrList TmpCarry::out(const StrList &l) {
    // The strings are copied aside, the temporaries freed, and the list made again.
    unsigned long total = 0;
    int i;
    for (i = 0; i < l.len(); i++) total += (unsigned long)strlen(l[i]) + 1;
    char *aside = 0;
    if (total > 0) {
        if (total > 60000UL) return l; // too much to set aside in one piece: free nothing
        aside = (char *)malloc((size_t)total);
        if (!aside) return l; // no room to set them aside: free nothing
    }
    int count = l.len();
    char *p = aside;
    for (i = 0; i < count; i++) {
        size_t n = strlen(l[i]) + 1;
        memcpy(p, l[i], n);
        p += n;
    }
    g_tmp.release(m);
    StrList r;
    p = aside;
    for (i = 0; i < count; i++) {
        size_t n = strlen(p) + 1;
        char *copy = g_tmp.allocStr((unsigned)n);
        memcpy(copy, p, n);
        r.push(copy);
        p += n;
    }
    if (aside) free(aside);
    return r;
}

// ---------------------------------------------------------------------------------------------
// Kept strings: one lasting copy of each distinct text.
// ---------------------------------------------------------------------------------------------

struct KeepNode {
    KeepNode *next;
    // the text follows
};

#if defined(KALYRIA_COMPACT)
enum { KEEP_BUCKETS = 61 };
#else
enum { KEEP_BUCKETS = 127 };
#endif
static KeepNode *g_keepTable[KEEP_BUCKETS];
// PORT-NOTE: the table is cleared by hand on first use, and not left to start as zeros: a
// precaution taken for the 16-bit build (set aside on the git branch retro-dos16) and kept.
static bool g_keepTableReady = false;

LOCAL void keepTableInit() {
    if (!g_keepTableReady) {
        for (int i = 0; i < KEEP_BUCKETS; i++) g_keepTable[i] = 0;
        g_keepTableReady = true;
    }
}
#if defined(KALYRIA_COMPACT)
static Arena g_keepArena = {0, 0, 512, 0, 0, 0};
#else
static Arena g_keepArena = {0, 0, 2048, 0, 0, 0};
#endif

LOCAL unsigned hashStr(Str s) {
    unsigned h = 5381u;
    for (; *s; s++) h = h * 33u + (unsigned char)*s;
    return h;
}

Str keep(Str s) {
    s = RESOLVE(s);
    if (s[0] == 0) return "";
    keepTableInit();
    unsigned b = hashStr(s) % KEEP_BUCKETS;
    KeepNode *k;
    for (k = g_keepTable[b]; k; k = k->next) {
        Str text = (Str)(k + 1);
        if (strcmp(text, s) == 0) return text;
    }
    unsigned len = (unsigned)strlen(s);
    k = (KeepNode *)g_keepArena.alloc((unsigned)sizeof(KeepNode) + len + 1);
    memcpy(k + 1, s, len + 1);
    k->next = g_keepTable[b];
    g_keepTable[b] = k;
    return (Str)(k + 1);
}

void keepReset() {
    g_keepTableReady = true;
    for (int i = 0; i < KEEP_BUCKETS; i++) g_keepTable[i] = 0;
    g_keepArena.reset();
}

// memStats says how much memory the temporaries and the kept strings hold: for sizing the
// program to a machine's memory.
void memStats(FILE *f) {
    fprintf(f, "kalyria: temporaries peaked at %lu bytes and hold %lu from the system; kept strings hold %lu\n",
            g_tmp.peak, g_tmp.held, g_keepArena.held);
}

// ---------------------------------------------------------------------------------------------
// Formatting
// ---------------------------------------------------------------------------------------------

// One formatting buffer for the program; the result is copied out at its true length.
#if defined(KALYRIA_COMPACT)
enum { FMT_ROOM = 768 };
#else
enum { FMT_ROOM = 2048 };
#endif
static char g_fmtBuf[FMT_ROOM];

#if defined(KALYRIA_FIXED)
// Pure integer formatter for Q21.10 fixed-point values (eliminates FP printf runtime).
LOCAL int fmtFixed(char *out, int room, long raw, int prec, bool plus, bool space,
                   bool left, bool zero, int width, bool trimTrail) {
    bool neg = raw < 0;
    unsigned long u = neg ? (unsigned long)(-(raw + 1L)) + 1UL : (unsigned long)raw;
    unsigned long ip = u >> 10;
    unsigned long fp = u & 1023UL;
    if (prec < 0) prec = trimTrail ? 3 : 6;
    if (prec > 4) prec = 4;
    static const unsigned long pow10[5] = {1UL, 10UL, 100UL, 1000UL, 10000UL};
    unsigned long scale = pow10[prec];
    unsigned long fd = (fp * scale + 512UL) >> 10;
    if (fd >= scale) {
        fd -= scale;
        ip++;
    }
    if (ip == 0 && fd == 0) neg = false;

    char num[32];
    int nl = sprintf(num, "%lu", ip);
    if (prec > 0) {
        num[nl++] = '.';
        char fbuf[8];
        int i;
        for (i = prec - 1; i >= 0; i--) {
            fbuf[i] = (char)('0' + (fd % 10UL));
            fd /= 10UL;
        }
        memcpy(num + nl, fbuf, (size_t)prec);
        nl += prec;
        if (trimTrail) {
            while (nl > 0 && num[nl - 1] == '0') nl--;
            if (nl > 0 && num[nl - 1] == '.') nl--;
        }
    }
    num[nl] = 0;

    char signCh = 0;
    if (neg) signCh = '-';
    else if (plus) signCh = '+';
    else if (space) signCh = ' ';
    int blen = nl + (signCh ? 1 : 0);
    int pad = width > blen ? width - blen : 0;
    if (pad > 40) pad = 40;
    int n = 0;
    if (left) {
        if (signCh && n < room) out[n++] = signCh;
        int cpy = nl < room - n ? nl : room - n;
        if (cpy > 0) { memcpy(out + n, num, (size_t)cpy); n += cpy; }
        while (pad-- > 0 && n < room) out[n++] = ' ';
    } else if (zero) {
        if (signCh && n < room) out[n++] = signCh;
        while (pad-- > 0 && n < room) out[n++] = '0';
        int cpy = nl < room - n ? nl : room - n;
        if (cpy > 0) { memcpy(out + n, num, (size_t)cpy); n += cpy; }
    } else {
        while (pad-- > 0 && n < room) out[n++] = ' ';
        if (signCh && n < room) out[n++] = signCh;
        int cpy = nl < room - n ? nl : room - n;
        if (cpy > 0) { memcpy(out + n, num, (size_t)cpy); n += cpy; }
    }
    return n;
}

LOCAL int fmtFixedSpec(char *out, int room, const char *spec, char conv, long raw) {
    bool left = false, plus = false, space = false, zero = false;
    int width = 0, prec = -1;
    const char *q = spec + 1;
    while (*q == '-' || *q == '+' || *q == ' ' || *q == '0' || *q == '#') {
        if (*q == '-') left = true;
        else if (*q == '+') plus = true;
        else if (*q == ' ') space = true;
        else if (*q == '0') zero = true;
        q++;
    }
    while (*q >= '0' && *q <= '9') { width = width * 10 + (*q - '0'); q++; }
    if (*q == '.') {
        q++;
        prec = 0;
        while (*q >= '0' && *q <= '9') { prec = prec * 10 + (*q - '0'); q++; }
    }
    bool trimTrail = (conv == 'g' || conv == 'G');
    return fmtFixed(out, room, raw, prec, plus, space, left, zero, width, trimTrail);
}
#endif

#if defined(KALYRIA_COMPACT)
Str svfmt(const char *fmt, va_list ap) {
    fmt = RESOLVE(fmt);
#if !defined(KALYRIA_EXTSTR) && !defined(KALYRIA_FIXED)
    int n = vsnprintf(g_fmtBuf, FMT_ROOM, fmt, ap);
    if (n < 0) n = 0;
    if (n >= FMT_ROOM) n = FMT_ROOM - 1;
    g_fmtBuf[n] = 0;
    char *r = g_tmp.allocStr((unsigned)n + 1);
    memcpy(r, g_fmtBuf, (size_t)n + 1);
    return r;
#else
    char *o = g_fmtBuf;
    char *limit = g_fmtBuf + FMT_ROOM - 1;
    const char *p = fmt;
    while (*p && o < limit) {
        if (*p != '%') {
            *o++ = *p++;
            continue;
        }
        p++;
        if (*p == '%') {
            *o++ = '%';
            p++;
            continue;
        }
        char spec[24];
        char *sp = spec;
        *sp++ = '%';
        while (*p == '-' || *p == '+' || *p == ' ' || *p == '0' || *p == '#') *sp++ = *p++;
        if (*p == '*') {
            sp += sprintf(sp, "%d", va_arg(ap, int));
            p++;
        } else {
            while (*p >= '0' && *p <= '9') *sp++ = *p++;
        }
        if (*p == '.') {
            *sp++ = *p++;
            if (*p == '*') {
                sp += sprintf(sp, "%d", va_arg(ap, int));
                p++;
            } else {
                while (*p >= '0' && *p <= '9') *sp++ = *p++;
            }
        }
        bool isLong = false;
        while (*p == 'l' || *p == 'h' || *p == 'L') {
            if (*p == 'l') isLong = true;
            *sp++ = *p++;
        }
        char conv = *p;
        if (!conv) break;
        p++;
        *sp++ = conv;
        *sp = 0;
        int room = (int)(limit - o);
        int n = 0;
#if defined(__TURBOC__)
        if (conv == 's') {
            const char *str = va_arg(ap, const char *);
            str = str ? RESOLVE(str) : "(null)";
            int sl = (int)strlen(str);
            // Parse optional width and left-align from spec (e.g. "%-13s", "%6s").
            bool left = false;
            int width = 0;
            const char *q = spec + 1;
            if (*q == '-') { left = true; q++; }
            while (*q >= '0' && *q <= '9') { width = width * 10 + (*q - '0'); q++; }
            int pad = width > sl ? width - sl : 0;
            if (!left) {
                while (pad > 0 && n < room) { o[n++] = ' '; pad--; }
            }
            int take = sl < (room - n) ? sl : (room - n);
            if (take > 0) { memcpy(o + n, str, (size_t)take); n += take; }
            if (left) {
                while (pad > 0 && n < room) { o[n++] = ' '; pad--; }
            }
        } else {
            char nb[80];
            int nl = 0;
            if (conv == 'd' || conv == 'i') {
                nl = isLong ? sprintf(nb, spec, va_arg(ap, long))
                            : sprintf(nb, spec, va_arg(ap, int));
            } else if (conv == 'u' || conv == 'x' || conv == 'X' || conv == 'o') {
                nl = isLong ? sprintf(nb, spec, va_arg(ap, unsigned long))
                            : sprintf(nb, spec, va_arg(ap, unsigned));
            } else if (conv == 'c') {
                nl = sprintf(nb, spec, va_arg(ap, int));
            } else if (conv == 'f' || conv == 'F' || conv == 'e' || conv == 'E' || conv == 'g' || conv == 'G') {
#if defined(KALYRIA_FIXED)
                nl = fmtFixedSpec(nb, (int)sizeof(nb) - 1, spec, conv, va_arg(ap, long));
#else
                nl = sprintf(nb, spec, va_arg(ap, double));
#endif
            }
            if (nl < 0) nl = 0;
            n = nl < room ? nl : room;
            if (n > 0) memcpy(o, nb, (size_t)n);
        }
#else
        if (conv == 's') {
            const char *str = va_arg(ap, const char *);
            str = str ? RESOLVE(str) : "(null)";
            n = snprintf(o, (size_t)room + 1, spec, str);
        } else if (conv == 'd' || conv == 'i') {
            n = isLong ? snprintf(o, (size_t)room + 1, spec, va_arg(ap, long))
                       : snprintf(o, (size_t)room + 1, spec, va_arg(ap, int));
        } else if (conv == 'u' || conv == 'x' || conv == 'X' || conv == 'o') {
            n = isLong ? snprintf(o, (size_t)room + 1, spec, va_arg(ap, unsigned long))
                       : snprintf(o, (size_t)room + 1, spec, va_arg(ap, unsigned));
        } else if (conv == 'c') {
            n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, int));
        } else if (conv == 'f' || conv == 'F' || conv == 'e' || conv == 'E' || conv == 'g' || conv == 'G') {
#if defined(KALYRIA_FIXED)
            n = fmtFixedSpec(o, room, spec, conv, va_arg(ap, long));
#else
            n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, double));
#endif
        }
#endif
        if (n < 0) n = 0;
        if (n > room) n = room;
        o += n;
    }
    *o = 0;
    int total = (int)(o - g_fmtBuf);
    char *r = g_tmp.allocStr((unsigned)total + 1);
    memcpy(r, g_fmtBuf, (size_t)total + 1);
    return r;
#endif
}
#else
// fixedTie formats v with prec decimals when v lies exactly half way between two such numbers,
// rounding to the even one as Go does, and returns the length; otherwise it returns -1 and the
// C library formats the number. (C libraries differ on exact halves: Open Watcom rounds 6.5 up
// to "7" where Go prints "6".) v is half way exactly when v * 2^(prec+1) is an odd integer.
LOCAL int fixedTie(char *out, real v, int prec) {
    static const real pow5[] = {1.0, 5.0, 25.0, 125.0, 625.0, 3125.0, 15625.0};
    if (prec < 0 || prec > 6 || v != v) return -1;
    u64 bits;
    memcpy(&bits, &v, sizeof bits);
    bool neg = (bits >> 63) != 0;
    real a = neg ? -v : v;
    if (!(a < 1e12)) return -1;
    real s2 = ldexp(a, prec + 1);
    if (s2 != floor(s2) || fmod(s2, 2.0) != 1.0) return -1;
    real twice = s2 * pow5[prec]; // 2 * a * 10^prec, an odd integer
    if (!(twice < 9e15)) return -1;
    real lo = (twice - 1.0) / 2.0;
    real n = fmod(lo, 2.0) == 0.0 ? lo : lo + 1.0;
    char digits[40];
    int nd = sprintf(digits, "%.0f", n);
    char *w = out;
    if (neg) *w++ = '-';
    int intDigits = nd - prec;
    if (intDigits <= 0) {
        *w++ = '0';
        if (prec > 0) {
            *w++ = '.';
            for (int z = 0; z < -intDigits; z++) *w++ = '0';
            memcpy(w, digits, (size_t)nd);
            w += nd;
        }
    } else {
        memcpy(w, digits, (size_t)intDigits);
        w += intDigits;
        if (prec > 0) {
            *w++ = '.';
            memcpy(w, digits + intDigits, (size_t)prec);
            w += prec;
        }
    }
    *w = 0;
    return (int)(w - out);
}

// svfmt is vsnprintf with one difference: %f conversions round exact halves to even (see
// fixedTie). It understands the flags - + space 0, a width and a precision (either may be *),
// the length l, and the conversions d i u x X o c s f e g and %%.
Str svfmt(const char *fmt, va_list ap) {
    char *o = g_fmtBuf;
    char *limit = g_fmtBuf + FMT_ROOM - 1;
    const char *p = fmt;
    while (*p && o < limit) {
        if (*p != '%') {
            *o++ = *p++;
            continue;
        }
        const char *specStart = p++;
        if (*p == '%') {
            *o++ = '%';
            p++;
            continue;
        }
        bool left = false, plus = false, space = false, zero = false;
        for (;; p++) {
            if (*p == '-') left = true;
            else if (*p == '+') plus = true;
            else if (*p == ' ') space = true;
            else if (*p == '0') zero = true;
            else if (*p == '#') continue;
            else break;
        }
        int width = 0, prec = -1;
        if (*p == '*') {
            width = va_arg(ap, int);
            if (width < 0) {
                left = true;
                width = -width;
            }
            p++;
        } else {
            while (*p >= '0' && *p <= '9') width = width * 10 + (*p++ - '0');
        }
        if (*p == '.') {
            p++;
            prec = 0;
            if (*p == '*') {
                prec = va_arg(ap, int);
                p++;
            } else {
                while (*p >= '0' && *p <= '9') prec = prec * 10 + (*p++ - '0');
            }
        }
        bool isLong = false;
        while (*p == 'l' || *p == 'h' || *p == 'L') {
            if (*p == 'l') isLong = true;
            p++;
        }
        char conv = *p;
        if (conv == 0) break;
        p++;
        (void)specStart;

        // Rebuild the specification without any '*', for the conversions the C library does.
        char spec[32];
        char *sp = spec;
        *sp++ = '%';
        if (left) *sp++ = '-';
        if (plus) *sp++ = '+';
        if (space) *sp++ = ' ';
        if (zero) *sp++ = '0';
        if (width > 0) sp += sprintf(sp, "%d", width);
        if (prec >= 0) sp += sprintf(sp, ".%d", prec);

        int room = (int)(limit - o);
        int n = 0;
        if (conv == 's') {
            const char *str = va_arg(ap, const char *);
            if (!str) str = "(null)";
            *sp++ = 's';
            *sp = 0;
            n = snprintf(o, (size_t)room + 1, spec, str);
        } else if (conv == 'd' || conv == 'i') {
            if (isLong) {
                *sp++ = 'l';
                *sp++ = 'd';
                *sp = 0;
                n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, long));
            } else {
                *sp++ = 'd';
                *sp = 0;
                n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, int));
            }
        } else if (conv == 'u' || conv == 'x' || conv == 'X' || conv == 'o') {
            if (isLong) {
                *sp++ = 'l';
                *sp++ = conv;
                *sp = 0;
                n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, unsigned long));
            } else {
                *sp++ = conv;
                *sp = 0;
                n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, unsigned));
            }
        } else if (conv == 'c') {
            *sp++ = 'c';
            *sp = 0;
            n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, int));
        } else if (conv == 'f' || conv == 'F') {
            real v = va_arg(ap, double);
            // The digits are formatted without sign or padding, which are then added directly into o:
            // that way a negative number that rounds to zero keeps its sign, as in Go ("-0.0"),
            // without large stack buffers.
            u64 vbits;
            memcpy(&vbits, &v, sizeof vbits);
            bool neg = (vbits >> 63) != 0 && v == v;
            real mag = neg ? -v : v;
            char num[96];
            int p2 = prec < 0 ? 6 : prec;
            int numLen = fixedTie(num, mag, p2);
            if (numLen < 0) numLen = snprintf(num, sizeof num, "%.*f", p2, mag);
            if (numLen < 0) numLen = 0;
            if (numLen >= (int)sizeof num) numLen = (int)sizeof num - 1;
            char signCh = 0;
            if (neg) signCh = '-';
            else if (plus) signCh = '+';
            else if (space) signCh = ' ';
            int signLen = signCh ? 1 : 0;
            int blen = signLen + numLen;
            int pad = width > blen ? width - blen : 0;
            if (pad > 80) pad = 80;
            int avail = room;
            n = 0;
            if (left) {
                if (signCh && n < avail) o[n++] = signCh;
                int cpy = numLen < avail - n ? numLen : avail - n;
                memcpy(o + n, num, (size_t)cpy);
                n += cpy;
                for (int z = 0; z < pad && n < avail; z++) o[n++] = ' ';
            } else if (zero) {
                if (signCh && n < avail) o[n++] = signCh;
                for (int z = 0; z < pad && n < avail; z++) o[n++] = '0';
                int cpy = numLen < avail - n ? numLen : avail - n;
                memcpy(o + n, num, (size_t)cpy);
                n += cpy;
            } else {
                for (int z = 0; z < pad && n < avail; z++) o[n++] = ' ';
                if (signCh && n < avail) o[n++] = signCh;
                int cpy = numLen < avail - n ? numLen : avail - n;
                memcpy(o + n, num, (size_t)cpy);
                n += cpy;
            }
        } else if (conv == 'e' || conv == 'E' || conv == 'g' || conv == 'G') {
            *sp++ = conv;
            *sp = 0;
            n = snprintf(o, (size_t)room + 1, spec, va_arg(ap, double));
        } else {
            // An unknown conversion is copied out as it stands.
            n = snprintf(o, (size_t)room + 1, "%%%c", conv);
        }
        if (n < 0) n = 0;
        if (n > room) n = room;
        o += n;
    }
    *o = 0;
    int total = (int)(o - g_fmtBuf);
    char *r = g_tmp.allocStr((unsigned)total + 1);
    memcpy(r, g_fmtBuf, (size_t)total + 1);
    return r;
}
#endif

Str sfmt(const char *fmt, ...) {
    va_list ap;
    va_start(ap, fmt);
    Str s = svfmt(fmt, ap);
    va_end(ap);
    return s;
}

LOCAL char *tmpChars(int n) { return g_tmp.allocStr((unsigned)n + 1); }

int scmp(Str a, Str b) {
    int c = strcmp(a, b);
    return c < 0 ? -1 : (c > 0 ? 1 : 0);
}

bool scontains(Str s, Str sub) { return strstr(RESOLVE(s), RESOLVE(sub)) != 0; }

bool shasPrefix(Str s, Str prefix) {
    s = RESOLVE(s);
    prefix = RESOLVE(prefix);
    return strncmp(s, prefix, strlen(prefix)) == 0;
}

bool shasSuffix(Str s, Str suffix) {
    s = RESOLVE(s);
    suffix = RESOLVE(suffix);
    size_t ls = strlen(s), lx = strlen(suffix);
    return lx <= ls && memcmp(s + (ls - lx), suffix, lx) == 0;
}

int sindex(Str s, Str sub) {
    s = RESOLVE(s);
    sub = RESOLVE(sub);
    const char *p = strstr(s, sub);
    return p ? (int)(p - s) : -1;
}

int slastIndex(Str s, Str sub) {
    s = RESOLVE(s);
    sub = RESOLVE(sub);
    int ls = slen(s), lx = slen(sub);
    for (int i = ls - lx; i >= 0; i--)
        if (memcmp(s + i, sub, (size_t)lx) == 0) return i;
    return -1;
}

Str ssub(Str s, int from, int to) {
    s = RESOLVE(s);
    int n = to - from;
    if (n <= 0) return "";
    char *r = tmpChars(n);
    memcpy(r, s + from, (size_t)n);
    r[n] = 0;
    return r;
}

Str sfrom(Str s, int from) { return RESOLVE(s) + from; }

Str scat(Str a, Str b) {
    a = RESOLVE(a);
    b = RESOLVE(b);
    int la = slen(a), lb = slen(b);
    char *r = tmpChars(la + lb);
    memcpy(r, a, (size_t)la);
    memcpy(r + la, b, (size_t)lb + 1);
    return r;
}

Str scat3(Str a, Str b, Str c) {
    a = RESOLVE(a);
    b = RESOLVE(b);
    c = RESOLVE(c);
    int la = slen(a), lb = slen(b), lc = slen(c);
    char *r = tmpChars(la + lb + lc);
    memcpy(r, a, (size_t)la);
    memcpy(r + la, b, (size_t)lb);
    memcpy(r + la + lb, c, (size_t)lc + 1);
    return r;
}

Str srepeat(Str s, int count) {
    int ls = slen(s);
    if (count <= 0 || ls == 0) return "";
    char *r = tmpChars(ls * count);
    for (int i = 0; i < count; i++) memcpy(r + i * ls, s, (size_t)ls);
    r[ls * count] = 0;
    return r;
}

Str supper(Str s) {
    s = RESOLVE(s);
    int n = slen(s);
    char *r = tmpChars(n);
    for (int i = 0; i <= n; i++) r[i] = (char)toupper((unsigned char)s[i]);
    return r;
}

Str slower(Str s) {
    s = RESOLVE(s);
    int n = slen(s);
    char *r = tmpChars(n);
    for (int i = 0; i <= n; i++) r[i] = (char)tolower((unsigned char)s[i]);
    return r;
}

Str scapitalize(Str s) {
    s = RESOLVE(s);
    if (s[0] == 0) return "";
    int n = slen(s);
    char *r = tmpChars(n);
    memcpy(r, s, (size_t)n + 1);
    r[0] = (char)toupper((unsigned char)r[0]);
    return r;
}

LOCAL bool isSpace(char c) { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'; }

Str strimSpace(Str s) {
    s = RESOLVE(s);
    while (isSpace(*s)) s++;
    int n = slen(s);
    while (n > 0 && isSpace(s[n - 1])) n--;
    if (s[n] == 0) return s;
    return ssub(s, 0, n);
}

Str strimPrefix(Str s, Str prefix) {
    s = RESOLVE(s);
    prefix = RESOLVE(prefix);
    return shasPrefix(s, prefix) ? s + strlen(prefix) : s;
}

Str strimSuffix(Str s, Str suffix) {
    s = RESOLVE(s);
    suffix = RESOLVE(suffix);
    return shasSuffix(s, suffix) ? ssub(s, 0, slen(s) - slen(suffix)) : s;
}

Str sreplaceAll(Str s, Str from, Str to) {
    s = RESOLVE(s);
    from = RESOLVE(from);
    to = RESOLVE(to);
    int lf = slen(from), lt = slen(to);
    if (lf == 0) return s;
    int count = 0;
    const char *p;
    for (p = strstr(s, from); p; p = strstr(p + lf, from)) count++;
    if (count == 0) return s;
    char *r = tmpChars(slen(s) + count * (lt - lf));
    char *w = r;
    p = s;
    for (;;) {
        const char *hit = strstr(p, from);
        if (!hit) break;
        memcpy(w, p, (size_t)(hit - p));
        w += hit - p;
        memcpy(w, to, (size_t)lt);
        w += lt;
        p = hit + lf;
    }
    strcpy(w, p);
    return r;
}

Str fmtComma(Int n) {
    char digits[24];
    bool neg = n < 0;
    unsigned long u = neg ? (unsigned long)(-n) : (unsigned long)n;
    int nd = sprintf(digits, "%lu", u);
    char *r = tmpChars(nd + nd / 3 + 1);
    char *w = r;
    if (neg) *w++ = '-';
    for (int i = 0; i < nd; i++) {
        if (i > 0 && (nd - i) % 3 == 0) *w++ = ',';
        *w++ = digits[i];
    }
    *w = 0;
    return r;
}

// fmtV: Go's %v for a float64 is %g with the shortest digits that read back exactly; the
// exponent form is used when the decimal exponent is below -4 or at least 6.
Str fmtV(real v) {
#if defined(KALYRIA_FIXED)
    char buf[40];
    int n = fmtFixed(buf, (int)sizeof(buf) - 1, v, 3, false, false, false, false, 0, true);
    buf[n] = 0;
    return scat(buf, "");
#elif defined(KALYRIA_COMPACT)
    return sfmt("%g", (double)v);
#else
    if (v != v) return "NaN";
    if (v == 0) {
        u64 b;
        memcpy(&b, &v, sizeof b);
        return (b >> 63) != 0 ? "-0" : "0";
    }
    char e[40];
    int prec;
    for (prec = 1; prec <= 17; prec++) {
        sprintf(e, "%.*e", prec - 1, v);
        if (strtod(e, 0) == v) break;
    }
    if (strstr(e, "inf") || strstr(e, "INF")) return v < 0 ? "-Inf" : "+Inf";
    // e is [-]d[.ddd]e[+-]XX: pull out the digits and the exponent.
    char digs[24];
    int nd = 0;
    const char *p = e;
    bool neg = false;
    if (*p == '-') {
        neg = true;
        p++;
    }
    for (; *p && *p != 'e'; p++)
        if (*p >= '0' && *p <= '9') digs[nd++] = *p;
    int x = atoi(p + 1);
    while (nd > 1 && digs[nd - 1] == '0') nd--;
    digs[nd] = 0;

    char out[64];
    char *w = out;
    if (neg) *w++ = '-';
    if (x < -4 || x >= 6) {
        *w++ = digs[0];
        if (nd > 1) {
            *w++ = '.';
            memcpy(w, digs + 1, (size_t)(nd - 1));
            w += nd - 1;
        }
        sprintf(w, "e%c%02d", x < 0 ? '-' : '+', x < 0 ? -x : x);
    } else if (x < 0) {
        *w++ = '0';
        *w++ = '.';
        for (int i = 0; i < -x - 1; i++) *w++ = '0';
        memcpy(w, digs, (size_t)nd);
        w[nd] = 0;
    } else {
        for (int i = 0; i <= x; i++) *w++ = i < nd ? digs[i] : '0';
        if (nd > x + 1) {
            *w++ = '.';
            memcpy(w, digs + x + 1, (size_t)(nd - x - 1));
            w += nd - x - 1;
        }
        *w = 0;
    }
    return scat(out, "");
#endif
}

// ---------------------------------------------------------------------------------------------
// String lists
// ---------------------------------------------------------------------------------------------

int slIndex(const StrList &l, Str s) {
    for (int i = 0; i < l.n; i++)
        if (seq(l.p[i], s)) return i;
    return -1;
}

bool slContains(const StrList &l, Str s) { return slIndex(l, s) >= 0; }

Str sjoin(const StrList &l, Str sep) {
    if (l.n == 0) return "";
    sep = RESOLVE(sep);
    int ls = slen(sep), total = 0, i;
    for (i = 0; i < l.n; i++) {
        Str p = RESOLVE(l.p[i]);
        total += slen(p);
    }
    total += ls * (l.n - 1);
    char *r = tmpChars(total);
    char *w = r;
    for (i = 0; i < l.n; i++) {
        if (i > 0) {
            memcpy(w, sep, (size_t)ls);
            w += ls;
        }
        Str p = RESOLVE(l.p[i]);
        int n = slen(p);
        memcpy(w, p, (size_t)n);
        w += n;
    }
    *w = 0;
    return r;
}

StrList ssplit(Str s, Str sep) {
    StrList r;
    int ls = slen(sep);
    if (ls == 0) {
        r.push(s);
        return r;
    }
    const char *p = s;
    for (;;) {
        const char *hit = strstr(p, sep);
        if (!hit) break;
        r.push(ssub(p, 0, (int)(hit - p)));
        p = hit + ls;
    }
    r.push(p);
    return r;
}

StrList sfields(Str s) {
    StrList r;
    const char *p = s;
    for (;;) {
        while (isSpace(*p)) p++;
        if (!*p) break;
        const char *q = p;
        while (*q && !isSpace(*q)) q++;
        r.push(ssub(p, 0, (int)(q - p)));
        p = q;
    }
    return r;
}

bool containsAny(Str s, ...) {
    va_list ap;
    va_start(ap, s);
    bool found = false;
    for (;;) {
        const char *sub = va_arg(ap, const char *);
        if (!sub) break;
        if (strstr(s, sub)) {
            found = true;
            break;
        }
    }
    va_end(ap);
    return found;
}

StrList strList(Str first, ...) {
    StrList r;
    va_list ap;
    va_start(ap, first);
    for (Str s = first; s; s = va_arg(ap, const char *)) r.push(s);
    va_end(ap);
    return r;
}

void SB::addf(const char *fmt, ...) {
    va_list ap;
    va_start(ap, fmt);
    parts.push(svfmt(fmt, ap));
    va_end(ap);
}

void SB::addByte(char c) {
    char *r = tmpChars(1);
    r[0] = c;
    r[1] = 0;
    parts.push(r);
}

int SB::len() const {
    int total = 0;
    for (int i = 0; i < parts.n; i++) total += slen(parts.p[i]);
    return total;
}

Str SB::str() const { return sjoin(parts, ""); }

LOCAL bool strLess(const Str &a, const Str &b) { return strcmp(a, b) < 0; }

void sortStrs(StrList &l) { sortStable(l.p, l.n, strLess); }
