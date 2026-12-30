// support.cpp - see support.h and nations.h.
#include "types.h"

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

void ChronicleLog::push(Str line) {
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

// Campaigns live in the world's pool. The Go game keeps a removed campaign alive for as long as
// anything still points at it; here a slot is freed only by sweepCampaigns, which the year's
// turn calls at a moment when nothing can be holding a pointer to a removed campaign.
Campaign *WorldState::allocCampaign() {
    for (int i = 0; i < 48; i++) {
        if (!campaignPoolUsed[i]) {
            campaignPoolUsed[i] = true;
            campaignPool[i] = Campaign();
            return &campaignPool[i];
        }
    }
    fatal("too many campaigns");
    return 0;
}

void WorldState::sweepCampaigns() {
    for (int i = 0; i < 48; i++) {
        if (campaignPoolUsed[i] && !Campaigns.contains(&campaignPool[i])) campaignPoolUsed[i] = false;
    }
}
