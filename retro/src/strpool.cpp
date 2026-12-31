// strpool.cpp - external string pool loader (see strpool.h).
// Uses a small two-block cache (512 B for offsets, 1024 B for text) so repeated reads from
// nearby IDs avoid disk seeks while keeping total resident RAM overhead under 2 KB.
#include "strpool.h"
#include <fcntl.h>
#if defined(__WATCOMC__) || defined(__TURBOC__)
#include <io.h>
#define STR_O_FLAGS (O_RDONLY | O_BINARY)
#else
#include <unistd.h>
#define STR_O_FLAGS O_RDONLY
#endif

static int g_strFd = -1;
static unsigned short g_strCount = 0;
static unsigned long g_strDataBase = 0;

#if defined(__WATCOMC__) && defined(__MEDIUM__)
#define STR_FAR __far
#elif defined(__TURBOC__) && defined(__MEDIUM__)
#define STR_FAR far
#else
#define STR_FAR
#endif

enum {
    OFF_CACHE_SZ = 512,
    TXT_CACHE_SZ = 1024
};
static unsigned char STR_FAR g_offBuf[OFF_CACHE_SZ];
static unsigned long g_offBase = 0xFFFFFFFFUL;
static unsigned g_offLen = 0;

static unsigned char STR_FAR g_txtBuf[TXT_CACHE_SZ];
static unsigned long g_txtBase = 0xFFFFFFFFUL;
static unsigned g_txtLen = 0;

LOCAL void readCached(unsigned char STR_FAR *buf, unsigned cap, unsigned long *base, unsigned *valid,
                      unsigned long filePos, void *dst, unsigned n) {
    unsigned char *out = (unsigned char *)dst;
    while (n > 0) {
        if (*base == 0xFFFFFFFFUL || filePos < *base || filePos >= *base + *valid) {
            unsigned long aligned = filePos & ~(unsigned long)(cap - 1);
            if (lseek(g_strFd, (long)aligned, SEEK_SET) < 0) fatal("KALYRIA.STR seek failed");
            // Read directly via DOS/POSIX read() in 256 B chunks (avoids Borland stdio _IONBF
            // byte-by-byte fread overhead while keeping Medium-model near-pointer compatibility).
            unsigned char chunk[256];
            unsigned gotTotal = 0;
            while (gotTotal < cap) {
                unsigned want = cap - gotTotal;
                if (want > sizeof chunk) want = sizeof chunk;
                int g = read(g_strFd, chunk, want);
                if (g <= 0) break;
                for (int k = 0; k < g; k++) buf[gotTotal + (unsigned)k] = chunk[k];
                gotTotal += (unsigned)g;
                if ((unsigned)g < want) break;
            }
            if (gotTotal == 0) fatal("KALYRIA.STR read failed");
            *base = aligned;
            *valid = gotTotal;
            if (filePos >= *base + *valid) fatal("KALYRIA.STR truncated");
        }
        unsigned off = (unsigned)(filePos - *base);
        unsigned avail = *valid - off;
        unsigned take = n < avail ? n : avail;
        for (unsigned k = 0; k < take; k++) out[k] = buf[off + k];
        out += take;
        filePos += take;
        n -= take;
    }
}

LOCAL unsigned long readU32At(unsigned long filePos) {
    unsigned char b[4];
    readCached(g_offBuf, OFF_CACHE_SZ, &g_offBase, &g_offLen, filePos, b, 4);
    return (unsigned long)b[0] | ((unsigned long)b[1] << 8) |
           ((unsigned long)b[2] << 16) | ((unsigned long)b[3] << 24);
}

void strPoolOpen(const char *argv0) {
    if (g_strFd >= 0) return;
    // Try alongside executable first, then current directory.
    if (argv0 && argv0[0]) {
        const char *slash = 0;
        for (const char *p = argv0; *p; p++) {
            if (*p == '/' || *p == '\\' || *p == ':') slash = p;
        }
        if (slash) {
            size_t dlen = (size_t)(slash - argv0 + 1);
            char path[260];
            if (dlen + 12 < sizeof path) {
                memcpy(path, argv0, dlen);
                memcpy(path + dlen, "KALYRIA.STR", 12);
                g_strFd = open(path, STR_O_FLAGS);
            }
        }
    }
    if (g_strFd < 0) g_strFd = open("KALYRIA.STR", STR_O_FLAGS);
    if (g_strFd < 0) g_strFd = open("kalyria.str", STR_O_FLAGS);
    if (g_strFd < 0) fatal("cannot open KALYRIA.STR");

    unsigned char hdr[10];
    if (read(g_strFd, hdr, 10) != 10 || memcmp(hdr, "KSTR", 4) != 0) {
        fatal("invalid KALYRIA.STR header");
    }
    g_strCount = (unsigned short)((unsigned)hdr[4] | ((unsigned)hdr[5] << 8));
    g_strDataBase = 10UL + (unsigned long)(g_strCount + 1u) * 4UL;
    g_offBase = 0xFFFFFFFFUL;
    g_txtBase = 0xFFFFFFFFUL;
}

void strPoolClose() {
    if (g_strFd >= 0) {
        close(g_strFd);
        g_strFd = -1;
    }
    g_offBase = 0xFFFFFFFFUL;
    g_txtBase = 0xFFFFFFFFUL;
}

LOCAL char *loadIntoTmp(unsigned short id) {
    if (g_strFd < 0) strPoolOpen(0);
    if (id >= g_strCount) fatal("KALYRIA.STR id out of range");
    unsigned long offPos = 10UL + (unsigned long)id * 4UL;
    unsigned long start = readU32At(offPos);
    unsigned long end = readU32At(offPos + 4UL);
    unsigned len = (unsigned)(end - start);
    char *dst = g_tmp.allocStr(len + 1);
    if (len > 0) {
        readCached(g_txtBuf, TXT_CACHE_SZ, &g_txtBase, &g_txtLen, g_strDataBase + start, dst, len);
    }
    dst[len] = 0;
    return dst;
}

#if defined(KALYRIA_COMPACT)
enum { RING_SZ = 768 };
#else
enum { RING_SZ = 1024 };
#endif
static char g_strRing[RING_SZ];
static unsigned g_ringPos = 0;

Str extStr(unsigned short id) {
    return loadIntoTmp(id);
}

Str extTmp(unsigned short id) {
    if (g_strFd < 0) strPoolOpen(0);
    if (id >= g_strCount) fatal("KALYRIA.STR id out of range");
    unsigned long offPos = 10UL + (unsigned long)id * 4UL;
    unsigned long start = readU32At(offPos);
    unsigned long end = readU32At(offPos + 4UL);
    unsigned len = (unsigned)(end - start);
    if (len + 1u > RING_SZ / 2u) {
        // Very long string: fall back to g_tmp.
        char *dst = g_tmp.allocStr(len + 1);
        readCached(g_txtBuf, TXT_CACHE_SZ, &g_txtBase, &g_txtLen, g_strDataBase + start, dst, len);
        dst[len] = 0;
        return dst;
    }
    if (g_ringPos + len + 1u > RING_SZ) g_ringPos = 0;
    char *dst = g_strRing + g_ringPos;
    g_ringPos += len + 1u;
    if (len > 0) {
        readCached(g_txtBuf, TXT_CACHE_SZ, &g_txtBase, &g_txtLen, g_strDataBase + start, dst, len);
    }
    dst[len] = 0;
    return dst;
}

Str extKeep(unsigned short id) {
    TmpScope scope;
    return keep(loadIntoTmp(id));
}

Str strResolve(Str s) {
    if (s && (unsigned char)s[0] == 1) {
        unsigned short id = (unsigned short)(((unsigned)(unsigned char)s[1] - 0x20u) |
                                             (((unsigned)(unsigned char)s[2] - 0x20u) << 6));
        return loadIntoTmp(id);
    }
    return s;
}
