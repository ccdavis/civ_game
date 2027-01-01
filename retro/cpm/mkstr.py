#!/usr/bin/env python3
"""Generate KALYRIA.STR (fixed-record 77-byte Str76 random-access prose file for CP/M-80 TP 3.01A)
and KSTRIDS.INC (record index constants) so rich prose uses ZERO bytes of Z80 TPA RAM!
"""
import os

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
RETRO_DIR = os.path.dirname(SCRIPT_DIR)
OUT_DIR = os.path.join(RETRO_DIR, "build", "cpm")

MAX_LEN = 76  # TP 3.01A Str76 = 1 length byte + 76 chars = 77 bytes/record

# Ordered prose entries: (const_name, text)
# Keep every string <= 76 ASCII characters.
PROSE = [
    # 0..6: Realm setup descriptions (2 lines each -> 0..13)
    ("STR_NAT_DESC_0", "Island sea-league of skilled mariners, philosophers, and wealthy shipyards."),
    ("STR_NAT_DESC_1", "Disciplined civic republic of citizen-legions, paved roads, and aqueducts."),
    ("STR_NAT_DESC_2", "Austere highland warrior kingdom forged by iron discipline and high passes."),
    ("STR_NAT_DESC_3", "Vast eastern empire of golden satrapies, horse archers, and great works."),
    ("STR_NAT_DESC_4", "Maritime trade metropolis rich in purple dye, mercenaries, and war fleets."),
    ("STR_NAT_DESC_5", "Northern timber frontier of sturdy yeomen, foresters, and hill skirmishers."),
    ("STR_NAT_DESC_6", "River-delta granary kingdom uniting ancient learning with pike phalanxes."),

    # 7..13: Realm endowment flavor
    ("STR_NAT_ENDOW_0", "Endowments: Deep Harbors, Silver Trade  |  Needs: Timber, Grain Imports"),
    ("STR_NAT_ENDOW_1", "Endowments: Iron Ore, Fertile Valleys   |  Needs: Timber, Maritime Trade"),
    ("STR_NAT_ENDOW_2", "Endowments: Iron Mines, Mountain Passes |  Needs: Grain, Timber, Ships"),
    ("STR_NAT_ENDOW_3", "Endowments: Gold, Grain, Royal Roads    |  Needs: Timber, Frontier Watch"),
    ("STR_NAT_ENDOW_4", "Endowments: Purple Dye, Trade Fleets    |  Needs: Grain, Iron Ore"),
    ("STR_NAT_ENDOW_5", "Endowments: Vast Timber, Copper Hills   |  Needs: Gold Coin, Scholars"),
    ("STR_NAT_ENDOW_6", "Endowments: Halyx Delta Granary, Lore   |  Needs: Timber, Iron Ore"),

    # 14..27: Doctrine pros/cons (2 lines per doctrine, idx = STR_DOC_BASE + doc*2)
    ("STR_DOC_BASE",   "+ Strong fleets & coastal raids; nimble light skirmishers"),
    ("",               "- Modest heavy infantry in pitched inland battles"),
    ("",               "+ High morale, disciplined shield wall & steady logistics"),
    ("",               "- Expensive upkeep; slow to recover after major defeats"),
    ("",               "+ Unmatched heavy infantry shock & mountain pass defense"),
    ("",               "- Small manpower pool; vulnerable to prolonged attrition"),
    ("",               "+ Huge levy pool, superior fast cavalry & combined arms"),
    ("",               "- Lower morale under shock; heavy imperial complexity"),
    ("",               "+ Powerful war fleets & flexible mercenary forces"),
    ("",               "- Relies on full treasury; lower native troop cohesion"),
    ("",               "+ Cheap upkeep, strong ambush & rough-terrain skirmishing"),
    ("",               "- Lower training ceiling in open-field set-piece fights"),
    ("",               "+ Devastating pike-and-cavalry hammer & anvil shock"),
    ("",               "- Costly reforms and vulnerable if flanked in rough hills"),

    # 28..39: City View prose by Collapse Stage (0..4, 2 lines each -> 10 lines)
    ("STR_CITY_BASE",  "White-limed colonnades and tiled roofs gleam along well-swept avenues."),
    ("",               "Ox-carts creak through busy gates laden with barley, timber, and bronze."),
    ("",               "The forums still bustle, though masons patch cracked flagstones by dawn."),
    ("",               "Watchmen grumble over late coin while outer cisterns await repair."),
    ("",               "Weeds sprout between weathered pavers and scaffolding leans on temples."),
    ("",               "Merchants haggle sharply as magistrates stretch silver across repairs."),
    ("",               "Whole quarters stand quiet beside fallen arches and dry aqueduct basins."),
    ("",               "Workmen strip older porticoes to mend inner walls and central granaries."),
    ("",               "Grass waves in the outer amphitheater; grass-grown lanes narrow to paths."),
    ("",               "Only the citadel, inner granary, and sacred hearth still hold the light."),

    # 38..43: Weather flavor lines (0..5)
    ("STR_WEA_BASE",   "Abundant spring rains filled every terraced cistern and river basin."),
    ("",               "Seasonal skies held steady across plains, hills, and coastal harbors."),
    ("",               "Dry summer winds parched upland pastures and thinned the barley crop."),
    ("",               "A scorching Mediterranean drought cracked the soil and shrank rivers!"),
    ("",               "Fierce autumn gales battered sea lanes and flattened standing grain."),
    ("",               "Heavy river floods drowned valley roads and burst older earthen dikes!"),

    # 44..59: Historical Random Events (8 events x 2 lines: headline + flavor)
    ("STR_EVT_BASE",   "SILVER VEIN DISCOVERED IN THE HILLS"),
    ("",               "Miners struck a rich seam of silver ore, swelling the treasury."),
    ("",               "MERCHANT CARAVAN BOOM"),
    ("",               "Foreign galleys throng the docks, bringing customs silver and wares."),
    ("",               "PESTILENCE IN THE PORT QUARTERS"),
    ("",               "Fever swept crowded tenements before temple physicians stemmed the tide."),
    ("",               "EARTHQUAKE SHAKES THE CITADEL"),
    ("",               "A sudden tremor cracked aqueduct arches and tumbled outer stonework."),
    ("",               "PHILOSOPHICAL REVIVAL"),
    ("",               "Traveling sages drew eager students to the academies, aiding research."),
    ("",               "BUMPER BARLEY & OLIVE HARVEST"),
    ("",               "Warm autumn sun blessed orchards and granaries beyond every forecast."),
    ("",               "FRONTIER BANDITRY & PIRACY"),
    ("",               "Raiders preyed on lonely trade roads until patrols restored order."),
    ("",               "SLAVE & DEBTOR UNREST"),
    ("",               "Discontent flared in rural estates; magistrates tightened the watch."),

    # 60..69: Dynamic Historical Epitaphs (5 tiers x 2 lines)
    ("STR_EPI_BASE",   "EPITAPH: THE HEGEMON OF ALL KALYRIA"),
    ("",               "Bards sing of an unbroken age of order, tribute, and grand colonnades."),
    ("",               "EPITAPH: THE ENDURING STEWARD"),
    ("",               "Your house kept granaries full and walls standing through turning tides."),
    ("",               "EPITAPH: WARDEN OF THE TWILIGHT"),
    ("",               "Though outer works weathered, your prudence preserved the realm's heart."),
    ("",               "EPITAPH: RULER OF THE LONG DESCENT"),
    ("",               "Complexity outgrew the soil, leaving proud ruins for later chroniclers."),
    ("",               "EPITAPH: THE LAST CROWN OF A FALLEN HOUSE"),
    ("",               "Foreign standards fly over the citadel; only the scrolls remember you."),

    # 70..76: Regional Battle Narrative Snippets (7 terrains)
    ("STR_BTER_BASE",  "Dust plumes rose across the open plain as banners closed in earnest."),
    ("",               "Shields locked along rocky ridges where every foothold cost blood."),
    ("",               "Spears bristled in the narrow mountain defile, choking wide maneuvers."),
    ("",               "Soldiers waded through churning shallows under a hail of slingshot."),
    ("",               "Oars splintered in the surf as raiders leaped onto the shingle beach."),
    ("",               "Rams thundered against timbered gates while archers swept the parapets."),
    ("",               "Vanguards collided unexpectedly on the high road in swirling dust!"),
]

def main():
    os.makedirs(OUT_DIR, exist_ok=True)
    str_path = os.path.join(OUT_DIR, "KALYRIA.STR")
    inc_path = os.path.join(SCRIPT_DIR, "KSTRIDS.INC")

    with open(str_path, "wb") as bf, open(inc_path, "w", encoding="ascii") as inc:
        inc.write("{ KSTRIDS.INC -- Auto-generated 128-byte CP/M sector indices for KALYRIA.STR }\n")
        inc.write("const\n")
        inc.write(f"  STR_REC_COUNT = {len(PROSE)};\n")
        for idx, (cname, text) in enumerate(PROSE):
            if len(text) > MAX_LEN:
                raise ValueError(f"Prose #{idx} ({cname}) len={len(text)} > {MAX_LEN}: {text}")
            raw = text.encode("ascii")
            # 128-byte raw CP/M sector: Pascal length byte + text + zero pad
            rec = bytes([len(raw)]) + raw + bytes(127 - len(raw))
            assert len(rec) == 128
            bf.write(rec)
            if cname:
                inc.write(f"  {cname:16s} = {idx};\n")

    print(f"Generated {str_path} ({len(PROSE)} sectors, {len(PROSE)*128} bytes) & {inc_path}")

if __name__ == "__main__":
    main()
