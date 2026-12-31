// support.cpp - see support.h and nations.h.
#include "types.h"
#if defined(KALYRIA_EXTSTR)
#include "strpool.h"
#endif
#if defined(__WATCOMC__) && defined(__MEDIUM__)
#include <malloc.h>
#define FAR_ALLOC(n) _fmalloc(n)
#define FAR_FREE(p)  _ffree(p)
#elif defined(__TURBOC__) && defined(__MEDIUM__)
#include <alloc.h>
#define FAR_ALLOC(n) farmalloc(n)
#define FAR_FREE(p)  farfree(p)
#endif

const Str NationOrder[NATION_COUNT] = {
    "thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma",
};

int nationIndex(Str id) {
    int i;
    // Ids in the world are the literals above, so the pointer usually settles it.
    for (i = 0; i < NATION_COUNT; i++)
        if (id == NationOrder[i]) return i;
    for (i = 0; i < NATION_COUNT; i++)
        if (strcmp(id, NationOrder[i]) == 0) return i;
    return -1;
}

Str nationKey(Str id) {
    int i = nationIndex(id);
    return i < 0 ? "" : NationOrder[i];
}

int nationPopcount(unsigned char present) {
    int c = 0;
    for (int i = 0; i < NATION_COUNT; i++)
        if ((present >> i) & 1) c++;
    return c;
}

int nationMapSlot(unsigned char *present, bool *made, Str id, bool *isNew) {
    int i = nationIndex(id);
    if (i < 0) fatal("NationMap: unknown realm");
    if (!((*present >> i) & 1)) {
        *present = (unsigned char)(*present | (1u << i));
        *made = true;
        *isNew = true;
    } else {
        *isNew = false;
    }
    return i;
}

NationPair MakePair(Str a, Str b) {
    // Pairs are stored in the world, so each id is replaced by the realm's canonical literal
    // (an id that names no realm is kept instead).
    Str ka = nationKey(a);
    a = ka[0] ? ka : keep(a);
    Str kb = nationKey(b);
    b = kb[0] ? kb : keep(b);
    if (strcmp(a, b) <= 0) return NationPair(a, b);
    return NationPair(b, a);
}

NationTable::NationTable() {
    for (int i = 0; i < NATION_COUNT; i++) slots[i] = 0;
}

NationTable::~NationTable() {
    for (int i = 0; i < NATION_COUNT; i++) delete slots[i];
}

int NationTable::len() const {
    int c = 0;
    for (int i = 0; i < NATION_COUNT; i++)
        if (slots[i]) c++;
    return c;
}

Nation *NationTable::add(Str id) {
    int i = nationIndex(id);
    if (i < 0) fatal("NationTable: unknown realm");
    delete slots[i];
    slots[i] = new Nation;
    if (!slots[i]) fatal("out of memory");
    return slots[i];
}

void NationTable::del(Str id) {
    int i = nationIndex(id);
    if (i < 0) return;
    delete slots[i];
    slots[i] = 0;
}

#if (defined(__WATCOMC__) || defined(__TURBOC__)) && defined(__MEDIUM__)
Str ChronicleLog::operator[](int i) const {
    char CHRON_FAR *src = lines[i];
    unsigned len = 0;
    while (src[len]) len++;
    char *dst = g_tmp.allocStr(len + 1);
    for (unsigned k = 0; k <= len; k++) dst[k] = src[k];
    return dst;
}

void ChronicleLog::push(Str line) {
#if defined(KALYRIA_EXTSTR)
    TmpScope scope;
    line = strResolve(line);
#endif
    if (n == cap) {
        int c = cap ? cap * 2 : 32;
        char CHRON_FAR **np = (char CHRON_FAR **)realloc(lines, (size_t)c * sizeof(char CHRON_FAR *));
        if (!np) fatal("out of memory");
        lines = np;
        cap = c;
    }
    size_t len = strlen(line);
    char CHRON_FAR *copy = (char CHRON_FAR *)FAR_ALLOC(len + 1);
    if (!copy) fatal("out of memory");
    for (size_t k = 0; k <= len; k++) copy[k] = line[k];
    lines[n++] = copy;
}

void ChronicleLog::deleteFront(int count) {
    if (count <= 0) return;
    if (count > n) count = n;
    int i;
    for (i = 0; i < count; i++) FAR_FREE(lines[i]);
    for (i = count; i < n; i++) lines[i - count] = lines[i];
    n -= count;
}

void ChronicleLog::clear() {
    for (int i = 0; i < n; i++) FAR_FREE(lines[i]);
    n = 0;
}
#else
void ChronicleLog::push(Str line) {
#if defined(KALYRIA_EXTSTR)
    TmpScope scope;
    line = strResolve(line);
#endif
    if (n == cap) {
        int c = cap ? cap * 2 : 64;
        char **np = (char **)realloc(lines, (size_t)c * sizeof(char *));
        if (!np) fatal("out of memory");
        lines = np;
        cap = c;
    }
    size_t len = strlen(line);
    char *copy = (char *)malloc(len + 1);
    if (!copy) fatal("out of memory");
    memcpy(copy, line, len + 1);
    lines[n++] = copy;
}

void ChronicleLog::deleteFront(int count) {
    if (count <= 0) return;
    if (count > n) count = n;
    int i;
    for (i = 0; i < count; i++) free(lines[i]);
    for (i = count; i < n; i++) lines[i - count] = lines[i];
    n -= count;
}

void ChronicleLog::clear() {
    for (int i = 0; i < n; i++) free(lines[i]);
    n = 0;
}
#endif

// Campaigns are heap-allocated on demand and tracked in ownedCampaigns. Removed campaigns stay
// alive until sweepCampaigns() is called between years (or ~WorldState() frees everything).
WorldState::~WorldState() {
    for (int i = 0; i < ownedCampaigns.len(); i++) delete ownedCampaigns[i];
    delete annualTrade;
    annualTrade = 0;
}

Campaign *WorldState::allocCampaign() {
    Campaign *c = new Campaign;
    if (!c) fatal("out of memory");
    ownedCampaigns.push(c);
    return c;
}

void WorldState::sweepCampaigns() {
    for (int i = ownedCampaigns.len() - 1; i >= 0; i--) {
        Campaign *c = ownedCampaigns[i];
        if (!Campaigns.contains(c)) {
            delete c;
            ownedCampaigns.removeAt(i);
        }
    }
}
