#include "art.h"

#if defined(KALYRIA_COMPACT)

// Condensed city and battle scene descriptions matching the Turbo Pascal port
// (omits the 700-line procedural classical-art prose generator).
Str CityWords(WorldState *w, Nation *n) {
    (void)w;
    if (n == 0) return "";
    GreerState g = n->Greer;
    g.SyncWorks(n->ID);
    Str scene = "";
    if (g.CollapseStage == 0) {
        scene = "From the citadel terrace, white-limed colonnades and tiled roofs gleam in good repair. "
                "Wagons creak through the gates laden with barley, timber, and amphorae.";
    } else if (g.CollapseStage <= 2) {
        scene = "From the citadel terrace, the city still bustles, yet weeds sprout between cracked pavers "
                "and scaffolding leans against weathered porticoes awaiting repair.";
    } else {
        scene = "From the citadel terrace, whole quarters stand quiet beside fallen arches and dry basins; "
                "workmen strip fallen stone to patch the inner wall and granaries.";
    }
    Str ships = n->IsCoastal ? sfmt(" Harbor: %ld war-galleys.", n->Fleet) : "";
    return sfmt("View over %s (%s): %s Forts %.0f | Roads %.0f, Canals %.0f, Aqueducts %.0f, Harbors %.0f.%s",
                n->Capital, n->LastWeather, scene, n->Fortifications,
                g.Roads, g.Canals, g.Aqueducts, g.Harbors, ships);
}

bool ResultWords(WorldState *w, BattleResult r, Str *words) {
    Nation *atk = w->Nations.get(r.AttackerID);
    Nation *dfn = w->Nations.get(r.DefenderID);
    if (atk == 0 || dfn == 0) return false;
    Str ground = "Bronze spear-tips glint across open level ground as outriders wheel along the flanks.";
    if (seq(r.Terrain, "hills"))
        ground = "Skirmishers crown terraced ridges while heavy companies climb stony tracks below.";
    else if (seq(r.Terrain, "pass"))
        ground = "Sheer limestone walls choke the defile where only the front ranks can cross spears.";
    else if (seq(r.Terrain, "river"))
        ground = "Both hosts line opposing gravel banks, contesting a shallow timber-bridged ford.";
    else if (seq(r.Terrain, "coastal"))
        ground = "Oar-banks churn the surf as triremes ground on the shingle beneath watching cliffs.";
    else if (seq(r.Terrain, "siege"))
        ground = "Mantlets, rams, and earth mounds press toward the ashlar towers and crenelated walls.";
    *words = sfmt("[Field Scene] %s (%s) vs %s (%s) on %s ground: %s",
                  atk->ShortName, FormatComma(r.AttackerInitial),
                  dfn->ShortName, FormatComma(r.DefenderInitial), r.Terrain, ground);
    return true;
}

#else

// art.cpp - translation of the parts of internal/art (style.go, city.go, battle.go, fromgame.go)
// that decide the words describing the picture of a capital and the picture of a battle.
//
// PORT-NOTE: everything that only draws is left out: the SVG methods, the canvas, the figures,
// the kits and liveries, the palettes, borders and surfaces, and the struct fields that only they
// read. What is left is in the order of the Go files, one Go file after another.
//
// PORT-NOTE: the Go art package is its own package, so its lower-case names (side, lean, works,
// small, meeting, ...) are private to it. Here everything shares one namespace with the game, so
// all but CityWords and ResultWords is `static`, and the tables keyed by realm, doctrine, tactic
// or terrain are lookup functions that return "" for a key they do not hold, as the Go maps do.

// ---------------------------------------------------------------------------------------------
// internal/art/style.go
// ---------------------------------------------------------------------------------------------

// style is a manner of making pictures: its colours, its line, its border and its surface.
// PORT-NOTE: only id and manner are kept; pal, line, eye, emblem, border, over and bare only draw.
struct style {
    Str id;
    Str manner; // how the description names it

    style() : id(""), manner("") {}
    style(Str i, Str m) : id(i), manner(m) {}
};

// PORT-NOTE: Go's styles is a map[string]*style. This returns the style by value; for an id that
// is not in the map (Go: nil) it returns the zero style, whose id is "".
LOCAL style styles(Str id) {
    // Attic red-figure: the figures left in the colour of the clay on a black ground, with a little
    // added white and purple-red.
    if (seq(id, "redfigure")) return style("redfigure", "an Athenian red-figure vase");
    // Laconian black-figure: black on cream slip, details scratched through, much purple-red.
    if (seq(id, "blackfigure")) return style("blackfigure", "a Laconian black-figure cup");
    if (seq(id, "mosaic")) return style("mosaic", "a Roman floor mosaic");
    if (seq(id, "pompeian")) return style("pompeian", "a Pompeian wall painting");
    // The Aegean painters: white plaster, blue, ochre and red, rocks in coloured waves.
    if (seq(id, "aegean")) return style("aegean", "an Aegean fresco");
    // Glazed brick, after Susa: turquoise ground, yellow, white and brown, in courses.
    if (seq(id, "brick")) return style("brick", "a wall of Persian glazed brick");
    // Phoenician work: gilded relief on the purple that made Tyre rich.
    if (seq(id, "gilded")) return style("gilded", "Phoenician gilded relief on purple");
    // Celtic metalwork: embossed silver and gilt with red and blue enamel.
    if (seq(id, "celtic")) return style("celtic", "a Celtic cauldron of embossed silver and enamel");
    // Egyptian painting: flat clear colours on pale plaster, ruled ground lines.
    if (seq(id, "egyptian")) return style("egyptian", "an Egyptian wall painting");
    return style();
}

// battleStyle and cityStyle say in which tradition each realm makes its pictures.
// NationOrder: 0=thalassos, 1=orestia, 2=kratos, 3=ardasha, 4=qart_melqart, 5=veldria, 6=solyma
LOCAL Str battleStyle(Str nation) {
    static const Str tbl[NATION_COUNT] = {"redfigure", "mosaic", "blackfigure", "brick", "gilded", "celtic", "egyptian"};
    int i = nationIndex(nation);
    return i >= 0 ? tbl[i] : "";
}

LOCAL Str cityStyle(Str nation) {
    static const Str tbl[NATION_COUNT] = {"aegean", "pompeian", "blackfigure", "brick", "gilded", "celtic", "egyptian"};
    int i = nationIndex(nation);
    return i >= 0 ? tbl[i] : "";
}

// PORT-NOTE: m is one of the two lookup functions above, where Go passes one of the two maps.
LOCAL style styleOf(Str (*m)(Str), Str nation) {
    style s = styles(m(nation));
    if (!sempty(s.id)) {
        return s;
    }
    return styles("mosaic");
}

// ---------------------------------------------------------------------------------------------
// internal/art/city.go
// ---------------------------------------------------------------------------------------------

// City is a capital as it stands this year.
// PORT-NOTE: People and Grain are left out: only the drawing reads them.
struct City {
    Str Nation, Name;
    real Works;       // extent of the public works
    real Peak;        // the greatest extent they ever reached: what is gone since lies in ruins
    bool Building;    // new works or paid repairs under way
    real Walls;
    real Temples;     // reach of the temples, 0 to 100
    Int GreatTemples; // sanctuaries founded by the throne
    Int Ships;
    real Soil;
    real Forests;
    bool Fallow;
    real Order;
    bool Festival;
    bool Rites;

    City() : Nation(""), Name(""), Works(0), Peak(0), Building(false), Walls(0), Temples(0), GreatTemples(0), Ships(0), Soil(0), Forests(0), Fallow(false), Order(0), Festival(false), Rites(false) {}

    Int hulls() const;
    Str Words() const;
};

// work is one of the great public works, in the order a realm acquires them.
// PORT-NOTE: x, y, w and draw only place and draw the work, so they are left out; names is a
// lookup function where Go has a map keyed by realm.
struct work {
    real at; // extent of works at which it stands
    Str (*names)(Str n);
};

// The names say what each people builds in that place.
LOCAL Str granaryNames(Str n) {
    switch (nationIndex(n)) {
    case 0: return "a row of domed granaries";
    case 1: return "a brick storehouse for grain";
    case 2: return "a plain stone granary";
    case 3: return "the royal granary";
    case 4: return "a warehouse with tall jars before it";
    case 5: return "a granary raised on posts";
    case 6: return "a row of tall grain silos";
    default: return "";
    }
}

LOCAL Str roadNames(Str n) {
    switch (nationIndex(n)) {
    case 0: return "a paved road down to the harbour";
    case 1: return "a paved road with milestones";
    case 2: return "a hard straight road";
    case 3: return "the royal road";
    case 4: return "a paved street to the quays";
    case 5: return "a road laid with logs";
    case 6: return "a processional way";
    default: return "";
    }
}

LOCAL Str marketNames(Str n) {
    switch (nationIndex(n)) {
    case 0: return "a long painted colonnade by the market";
    case 1: return "a market hall with a red roof";
    case 2: return "a mess hall for the warriors";
    case 3: return "a hall of a hundred columns";
    case 4: return "a covered market with striped awnings";
    case 5: return "a great timber hall";
    case 6: return "the scribes' house on papyrus columns";
    default: return "";
    }
}

LOCAL Str aqueductNames(Str n) {
    switch (nationIndex(n)) {
    case 0: return "a stone channel bringing water from the hills";
    case 1: return "an aqueduct on tall arches";
    case 2: return "a channel cut to the mountain springs";
    case 3: return "a raised canal";
    case 4: return "an arched cistern channel";
    case 5: return "a timber mill-race";
    case 6: return "a canal with lifting poles that raise the water";
    default: return "";
    }
}

LOCAL Str theatreNames(Str n) {
    switch (nationIndex(n)) {
    case 0: return "a theatre cut into the hillside";
    case 1: return "a theatre of white stone";
    case 2: return "a stepped dancing-floor";
    case 3: return "a stepped tower in bands of colour";
    case 4: return "tall houses six floors high";
    case 5: return "a ring of carved posts for the assembly";
    case 6: return "a stepped pyramid";
    default: return "";
    }
}

LOCAL Str monumentNames(Str n) {
    switch (nationIndex(n)) {
    case 0: return "a gilded colossus of the sea god";
    case 1: return "a triumphal arch and a tall column";
    case 2: return "a bronze statue of a spearman";
    case 3: return "a gate guarded by winged bulls";
    case 4: return "a lighthouse with a burning lamp";
    case 5: return "a giant carved from a single oak";
    case 6: return "a pair of obelisks tipped with gold";
    default: return "";
    }
}

enum { works_COUNT = 6 };
static const work works[works_COUNT] = {
    {20.0, granaryNames}, {32.0, roadNames}, {44.0, marketNames}, {56.0, aqueductNames}, {68.0, theatreNames}, {80.0, monumentNames},
};

// hulls is how many ships are drawn: one for each dozen or part of it, up to five.
Int City::hulls() const { return imin(5, (Ships + 11) / 12); }

// ---------- In words ----------

// PORT-NOTE: Go's templeInWords maps a realm to a pair of strings; i (0 or 1) picks one of the pair.
LOCAL Str templeInWords(Str n, int i) {
    switch (nationIndex(n)) {
    case 0: return i == 0 ? "a temple with white columns before a blue wall and gilded figures in its red gable" : "temple with yellow walls";
    case 1: return i == 0 ? "a temple on a high podium with a painted gable" : "temple with a golden gable";
    case 2: return i == 0 ? "a stern temple with pale columns on black steps and a red roof" : "temple";
    case 3: return i == 0 ? "a stepped tower in bands of blue and white with the sacred fire burning on top" : "fire tower";
    case 4: return i == 0 ? "a flat-roofed shrine behind two pillars, one of gold and one of green" : "shrine with twin pillars";
    case 5: return i == 0 ? "a tall timber shrine in an oak grove" : "timber shrine";
    case 6: return i == 0 ? "a temple gateway of two sloping towers painted with kings, with banners flying from its staffs" : "painted gateway";
    default: return "";
    }
}

LOCAL Str listed(StrList items) {
    switch (items.len()) {
    case 0:
        return "";
    case 1:
        return items[0];
    }
    return scat3(sjoin(items.slice(0, items.len() - 1), ", "), " and ", items[items.len() - 1]);
}

enum { small_COUNT = 7 };
static const Str small[small_COUNT] = {"no", "one", "two", "three", "four", "five", "six"};

// Words describes the picture.
Str City::Words() const {
    Str n = Nation;
    SB out;
    out.addf("%s, in the manner of %s.", Name, styleOf(cityStyle, n).manner);
    StrList standing, fallen;
    for (int i = 0; i < works_COUNT; i++) {
        const work &w = works[i];
        if (Works >= w.at) {
            standing.push(w.names(n));
        } else if (Peak >= w.at) {
            fallen.push(w.names(n));
        }
    }
    if (standing.len() > 0) {
        out.addf(" Among its houses you can see %s.", listed(standing));
    } else {
        out.add(" It is little more than houses.");
    }
    if (fallen.len() > 0) {
        out.addf(" Rubble and weeds mark where %s once stood.", listed(fallen));
    }
    if (Building) {
        out.add(" Cranes and scaffolding are up.");
    }
    Str t[2];
    t[0] = templeInWords(n, 0);
    t[1] = templeInWords(n, 1);
    Str where = " On the hill beside the town stands ";
    if (Temples < 25.0) {
        where = " On the hill beside the town stands, small and poorly kept, ";
    } else if (Temples >= 70.0) {
        where = " Over the town towers ";
    }
    out.add(scat(where, t[0]));
    Int g = imin(3, GreatTemples);
    if (g == 1) {
        out.addf(", and near it a new %s that you founded", t[1]);
    } else if (g > 1) {
        out.addf(", with %s more sanctuaries that you founded around it", small[g]);
    }
    out.add(".");
    if (Rites) {
        out.add(" Smoke rises from the altar.");
    }
    if (Walls < 12.0) {
        out.add(" It has no walls to speak of.");
    } else if (Walls < 40.0) {
        out.add(" Its walls are low.");
    } else if (Walls < 70.0) {
        out.add(" Strong walls with towers run before it.");
    } else {
        out.add(" High walls with many towers run before it.");
    }
    switch (hulls()) {
    case 0:
        out.add(" The water is empty of warships.");
        break;
    case 1:
        out.add(" A few warships lie at the quay.");
        break;
    case 2:
    case 3:
        out.add(" A squadron of warships rides at anchor.");
        break;
    default:
        out.add(" A great fleet of warships rides at anchor.");
    }
    if (Fallow) {
        out.add(" Sheep graze on the resting fields.");
    } else if (Soil < 50.0) {
        out.add(" The fields are thin and grey.");
    } else {
        out.add(" Wheat stands in the fields.");
    }
    if (Forests < 30.0) {
        out.add(" The hills are nearly bare of trees.");
    }
    if (Festival) {
        out.add(" Across the streets hang garlands, where townsfolk dance in festival.");
    } else if (Order < 30.0) {
        out.add(" Dark smoke curls above the roofs while an angry crowd surges through the street.");
    }
    return out.str();
}

// ---------------------------------------------------------------------------------------------
// internal/art/battle.go
// ---------------------------------------------------------------------------------------------

// Side is one army in a battle picture.
// PORT-NOTE: Walls is left out: only the drawing reads it.
struct Side {
    Str Nation, Name, Doctrine;
    Str Tactic; // "" before the first round: the army drawn up and waiting
    Int Troops, Fallen;
    bool Militia; // mostly citizens called from the fields
    bool Ruler;

    Side() : Nation(""), Name(""), Doctrine(""), Tactic(""), Troops(0), Fallen(0), Militia(false), Ruler(false) {}

    Str force() const;
    Str doing(bool us) const;
};

// Battle is a moment of a battle. The side whose picture it is stands on the left.
// PORT-NOTE: Home and Landing are left out: only the drawing reads them.
struct Battle {
    Str Artist; // the realm that made the picture
    Str Terrain;
    Side Ours, Theirs;
    real Edge; // above 0 we are pressing them back, below 0 they are pressing us

    Battle() : Artist(""), Terrain(""), Edge(0) {}

    Str Words() const;
};

// ---------- In words ----------

LOCAL Str armyInWords(Str doctrine) {
    if (seq(doctrine, "athenian")) return "spearmen in crested helmets and white linen corslets";
    if (seq(doctrine, "spartan")) return "bronze-clad spearmen with long red crests";
    if (seq(doctrine, "roman")) return "legionaries in mail with tall feathered helmets and long oval shields";
    if (seq(doctrine, "carthaginian")) return "spearmen in white with conical helmets and round shields";
    if (seq(doctrine, "persian")) return "guardsmen in long patterned robes and fluted caps";
    if (seq(doctrine, "macedonian")) return "a hedge of long pikes behind small gilded shields";
    if (seq(doctrine, "frontier")) return "long-haired warriors in checked trousers with tall painted shields";
    return "";
}

LOCAL Str horseInWords(Str doctrine) {
    if (seq(doctrine, "carthaginian")) return "a war elephant and horsemen";
    if (seq(doctrine, "persian")) return "horse archers";
    if (seq(doctrine, "macedonian")) return "lancers";
    if (seq(doctrine, "frontier")) return "riders with boar-crested helmets";
    return "";
}

LOCAL Str lightInWords(Str doctrine) {
    if (seq(doctrine, "persian")) return "archers in long robes";
    if (seq(doctrine, "carthaginian")) return "slingers";
    if (seq(doctrine, "frontier")) return "bowmen";
    if (seq(doctrine, "macedonian")) return "archers";
    if (seq(doctrine, "roman")) return "javelin men";
    if (seq(doctrine, "spartan")) return "javelin men";
    if (seq(doctrine, "athenian")) return "javelin men and archers";
    return "";
}

LOCAL Str placeInWords(Str terrain) {
    if (seq(terrain, "plain")) return "On an open plain among ripe wheat";
    if (seq(terrain, "hills")) return "Among wooded hills";
    if (seq(terrain, "pass")) return "Between the cliffs of a mountain pass";
    if (seq(terrain, "river")) return "At a river crossing, with the water running between the armies";
    if (seq(terrain, "coastal")) return "On a beach, with the sea and leaping dolphins behind";
    if (seq(terrain, "siege")) return "Before the city walls";
    return "";
}

Str Side::force() const {
    if (Militia) {
        return "farmers with scythes, clubs and slings";
    }
    return armyInWords(Doctrine);
}

Str Side::doing(bool us) const {
    Str who = scat("the soldiers of ", Name), are = "are", their = "their";
    if (us) {
        who = "our army";
        their = "its";
        are = "is";
    }
    Str horse = horseInWords(Doctrine);
    if (sempty(horse)) {
        horse = "horsemen";
    }
    if (seq(Tactic, "")) {
        return sfmt("%s %s drawn up and waiting: %s", who, are, force());
    } else if (seq(Tactic, "phalanx_push")) {
        return sfmt("%s %s advancing in step, spears levelled: %s", who, are, force());
    } else if (seq(Tactic, "shield_wall")) {
        return sfmt("%s %s kneeling and standing behind locked shields and sharpened stakes: %s", who, are, force());
    } else if (seq(Tactic, "skirmish_harass")) {
        Str light = lightInWords(Doctrine);
        if (Militia) {
            light = "farmers with slings and javelins";
        }
        return sfmt("%s %s shooting from open order: %s", who, are, light);
    } else if (seq(Tactic, "flank_cavalry")) {
        return sfmt("%s %s charging with %s while one wing sweeps round over the high ground", who, are, horse);
    } else if (seq(Tactic, "chariot_shock")) {
        Str cars = "two-wheeled war-chariots";
        if (seq(Nation, "ardasha") || seq(Doctrine, "persian")) {
            cars = "scythed war-chariots";
        }
        return sfmt("%s %s thundering forward in %s with levelled weapons and spinning wheels", who, are, cars);
    } else if (seq(Tactic, "feigned_retreat")) {
        return sfmt("%s %s running, glancing back, while the rest of %s men crouch behind bushes and rocks", who, are, their);
    } else if (seq(Tactic, "irregular_ambush")) {
        return sfmt("%s %s springing out from trees and rocks: farmers with scythes, clubs and slings", who, are);
    } else if (seq(Tactic, "orderly_withdraw")) {
        return sfmt("%s %s marching off with shields on %s backs, one man facing about to guard the rear", who, are, their);
    }
    return who;
}

// meeting tells what happens where two tactics meet. A stands for the first, B for the second.
// PORT-NOTE: Go's meeting is a map keyed by a pair of tactics; *ok says whether the pair is in it.
LOCAL Str meeting(Str mine, Str theirs, bool *ok) {
    *ok = true;
    if (seq(mine, "phalanx_push")) {
        if (seq(theirs, "phalanx_push")) return "The two lines crash together, shield on shield.";
        if (seq(theirs, "shield_wall")) return "A's spears drive hard against B's stakes and locked shields, splintering the timber.";
        if (seq(theirs, "skirmish_harass")) return "Darts and arrows hail upon A's advancing wall while B's foremost skirmisher turns to flee.";
        if (seq(theirs, "flank_cavalry")) return "A's line pushes forward as B's riders sweep round toward its open side.";
        if (seq(theirs, "feigned_retreat")) return "A's line has broken step in the chase and strings out toward the men hidden by B.";
        if (seq(theirs, "irregular_ambush")) return "A's column is struck from the trees before it can close its ranks.";
        if (seq(theirs, "orderly_withdraw")) return "A presses after B, finding only the rearguard's locked shields.";
    } else if (seq(mine, "shield_wall")) {
        if (seq(theirs, "shield_wall")) return "Neither side stirs. They watch each other over the rims of their shields.";
        if (seq(theirs, "skirmish_harass")) return "Arrows stand thick in A's locked shields, yet no foe comes within spear-reach.";
        if (seq(theirs, "flank_cavalry")) return "The leading horse of B rears before A's stakes, refusing the hedge of points.";
        if (seq(theirs, "feigned_retreat")) return "B's runners look back in vain; A's shield-wall has not stirred from its ground.";
        if (seq(theirs, "irregular_ambush")) return "The ambush set by B breaks on A's shields.";
        if (seq(theirs, "orderly_withdraw")) return "A holds its ground and watches B go.";
    } else if (seq(mine, "skirmish_harass")) {
        if (seq(theirs, "skirmish_harass")) return "Arrows and javelins cross in the air between two scattered lines.";
        if (seq(theirs, "flank_cavalry")) return "B's horsemen ride down A's open skirmish line as the nearest footman casts away his arms in flight.";
        if (seq(theirs, "feigned_retreat")) return "A's shots follow B's runners, though no one breaks rank to give chase.";
        if (seq(theirs, "irregular_ambush")) return "Stones and arrows fly between the trees from both sides.";
        if (seq(theirs, "orderly_withdraw")) return "A's last arrows fall among B's slung shields.";
    } else if (seq(mine, "flank_cavalry")) {
        if (seq(theirs, "flank_cavalry")) return "Horse meets horse in the middle of the field.";
        if (seq(theirs, "feigned_retreat")) return "A's riders gallop after the runners, straight toward the bushes where B's men lie in wait.";
        if (seq(theirs, "irregular_ambush")) return "A's horses shy as men leap up from the rocks on B's side.";
        if (seq(theirs, "orderly_withdraw")) return "A's horsemen ride along B's column, testing the rearguard for a gap.";
    } else if (seq(mine, "feigned_retreat")) {
        if (seq(theirs, "feigned_retreat")) return "Both hosts feign flight at once, each glancing back in astonishment for a pursuer that never comes.";
        if (seq(theirs, "irregular_ambush")) return "Two ambuscades face one another across empty ground, each waiting for the other to step forward.";
        if (seq(theirs, "orderly_withdraw")) return "While A's bait flees one way, B's column marches calmly off the other, leaving an empty field between them.";
    } else if (seq(mine, "irregular_ambush")) {
        if (seq(theirs, "irregular_ambush")) return "Farmers fight farmers from tree to tree.";
        if (seq(theirs, "orderly_withdraw")) return "A's farmers come out of hiding to find B already on the road.";
    } else if (seq(mine, "orderly_withdraw")) {
        if (seq(theirs, "orderly_withdraw")) return "Both hosts break off the engagement in good order, turning their standards from the field.";
    } else if (seq(mine, "chariot_shock")) {
        if (seq(theirs, "chariot_shock")) return "War-chariots thunder headlong against war-chariots amidst clouds of dust and splintered spokes.";
        if (seq(theirs, "phalanx_push")) return "A's war-chariots crash into the front of B's close-packed line, tearing wide gaps through the shields.";
        if (seq(theirs, "shield_wall")) return "A's chariot teams swerve hard before B's locked shields and bristling stakes.";
        if (seq(theirs, "skirmish_harass")) return "B's bowmen and javelineers pour darts into A's charging chariot teams, bringing horses and wheels down in the dust.";
        if (seq(theirs, "flank_cavalry")) return "A's war-chariots cleave through the center as B's horsemen wheel round to strike the flanks.";
        if (seq(theirs, "feigned_retreat")) return "A's chariots race after B's fleeing bait, plunging straight toward the men waiting in ambush.";
        if (seq(theirs, "irregular_ambush")) return "A's chariot wheels snag and splinter as B's countrymen leap from the rough cover.";
        if (seq(theirs, "orderly_withdraw")) return "A's war-chariots sweep across the ground B has already yielded in good order.";
    }
    *ok = false;
    return "";
}

LOCAL Str putNames(Str text, Str a, Str b);

// Words describes the picture.
Str Battle::Words() const {
    style st = styleOf(battleStyle, Artist);
    SB out;
    Str oursDoing = Ours.doing(true);
    Str theirsDoing = Theirs.doing(false);
    out.addf("In the manner of %s. %s, on the left %s; on the right %s.", st.manner, placeInWords(Terrain), oursDoing, theirsDoing);
    if (!seq(Ours.Tactic, "") && !seq(Theirs.Tactic, "")) {
        bool ok;
        Str text = meeting(Ours.Tactic, Theirs.Tactic, &ok);
        Str a = "our army", z = Theirs.Name;
        if (!ok) {
            bool okTurned;
            text = meeting(Theirs.Tactic, Ours.Tactic, &okTurned);
            Str was = a;
            a = z;
            z = was;
        }
        out.add(scat(" ", putNames(text, a, z)));
    }
    if (Ours.Fallen > 0 && Theirs.Fallen > 0) {
        out.add(" The dead of both sides lie between them.");
    } else if (Ours.Fallen > 0) {
        out.add(" Our dead lie between them.");
    } else if (Theirs.Fallen > 0) {
        out.add(" Their dead lie between them.");
    }
    if (seq(Ours.Tactic, "") || seq(Theirs.Tactic, "")) {
    } else if (Ours.Troops <= 0) {
        out.add(" Of our army, no one is left standing.");
    } else if (Theirs.Troops <= 0) {
        out.add(" Of theirs, no one is left standing.");
    } else if (Edge > 0.3) {
        out.add(" Our line is pressing the enemy back.");
    } else if (Edge < -0.3) {
        out.add(" Our ranks are giving ground.");
    }
    if (Ours.Ruler && Ours.Troops > 0) {
        out.add(" Behind the ranks you sit your horse, cloaked in royal purple.");
    }
    return out.str();
}

// PORT-NOTE: stands in for strings.TrimRight, which core.h does not have: s without any of the
// bytes of cutset at its end.
LOCAL Str artTrimRight(Str s, Str cutset) {
    int n = slen(s);
    while (n > 0 && strchr(cutset, s[n - 1]) != 0) {
        n--;
    }
    return ssub(s, 0, n);
}

// putNames writes two names into a sentence in place of the letters A and B, minding the capital at
// the start of a sentence.
LOCAL Str putNames(Str text, Str a, Str b) {
    StrList words = ssplit(text, " ");
    bool start = true;
    for (int i = 0; i < words.len(); i++) {
        Str w = words[i];
        // PORT-NOTE: Go ranges here over a map of two entries, {"A": a, "B": b}, in no fixed order.
        // The order cannot matter: both entries are tested against w, the word as it was before
        // either was put in, and a word stripped of its full stops and commas cannot be both
        // "A" or "A's" and "B" or "B's", so at most one entry changes words[i]. A is tried first.
        for (int k = 0; k < 2; k++) {
            Str letter = k == 0 ? "A" : "B";
            Str name = k == 0 ? a : b;
            Str bare = artTrimRight(w, ".,");
            if (seq(bare, letter) || seq(bare, scat(letter, "'s"))) {
                // PORT-NOTE: Go's name[:1] stops the program for an empty name; here an empty name
                // is left as it is. The first byte is upper-cased as ASCII: every name put in (a
                // realm's short name, or "our army") begins with an ASCII letter.
                if (start && !sempty(name)) {
                    name = scat(supper(ssub(name, 0, 1)), sfrom(name, 1));
                }
                words[i] = scat(name, strimPrefix(w, letter));
            }
        }
        start = shasSuffix(w, ".");
    }
    return sjoin(words, " ");
}

// ---------------------------------------------------------------------------------------------
// internal/art/fromgame.go
// ---------------------------------------------------------------------------------------------

// OfCity_did is the closure did of OfCity: whether the player's own realm did this action this year.
LOCAL bool OfCity_did(WorldState *w, bool mine, Str what) {
    if (!mine) {
        return false;
    }
    for (int i = 0; i < w->TurnActionsUsed.len(); i++) {
        if (seq(w->TurnActionsUsed[i], what)) {
            return true;
        }
    }
    return false;
}

// OfCity shows a realm's capital as it stands now.
LOCAL City OfCity(WorldState *w, Nation *n) {
    bool mine = seq(n->ID, w->PlayerID);
    City v;
    v.Nation = n->ID;
    v.Name = n->Capital;
    v.Works = n->Greer.Capital;
    v.Peak = fmax2(n->Greer.Peak, n->Greer.Capital);
    v.Building = n->RepairFund > 0.0 || (seq(n->Policy.CapitalStance, "expand") && n->Greer.LastSurplus > 3.0) || OfCity_did(w, mine, "temple_project") || OfCity_did(w, mine, "commission_work");
    v.Walls = n->Fortifications;
    v.Temples = n->Religion.TempleNetwork;
    v.GreatTemples = n->Religion.GreatTemples;
    v.Ships = w->FleetAtHome(n->ID);
    // PORT-NOTE: People (n.TotalPopulation()) is left out with the field: only the drawing reads it.
    v.Soil = n->Greer.SoilFertility;
    v.Forests = n->Greer.Forests;
    v.Fallow = seq(n->Policy.LandPolicy, "fallow_restoration");
    v.Order = n->Stability;
    v.Festival = OfCity_did(w, mine, "festival");
    v.Rites = n->Religion.RitesHeldThisYear;
    // PORT-NOTE: Grain (n.GrainStores / math.Max(1, n.GranaryCapacity())) is left out with the
    // field: only the drawing reads it, and working it out changes nothing in the world.
    return v;
}

LOCAL Side side(WorldState *w, BattleSideState s);
LOCAL real lean(Int ours, Int ourTroops, Int theirs, Int theirTroops);

// OfRound shows a battle as one round left it. me and foe are the two hosts as they now stand; with no
// round yet fought they are drawn up and waiting. weAttack says which column of the report is ours.
// PORT-NOTE: the last parameter, meeting, only chooses Home, the realm whose land is drawn, and
// terrain "coastal" only sets Landing, whose ships are drawn; both fields are left out, so
// neither is worked out here and the parameter is unnamed.
LOCAL Battle OfRound(WorldState *w, BattleSideState me, BattleSideState foe, Str terrain, BattleRoundReport *last, bool weAttack, bool /*meeting*/) {
    Battle b;
    b.Artist = w->PlayerID;
    b.Terrain = terrain;
    b.Ours = side(w, me);
    b.Theirs = side(w, foe);
    if (last == 0) {
        return b;
    }
    Int ours = last->AttackerCasualties, theirs = last->DefenderCasualties;
    b.Ours.Tactic = last->AttackerTactic;
    b.Theirs.Tactic = last->DefenderTactic;
    if (!weAttack) {
        Int wasOurs = ours;
        ours = theirs;
        theirs = wasOurs;
        Str wasTactic = b.Ours.Tactic;
        b.Ours.Tactic = b.Theirs.Tactic;
        b.Theirs.Tactic = wasTactic;
    }
    b.Ours.Fallen = ours;
    b.Theirs.Fallen = theirs;
    b.Edge = lean(ours, me.Troops, theirs, foe.Troops);
    return b;
}

// PORT-NOTE: Walls (s.Fortifications) is left out with the field.
LOCAL Side side(WorldState *w, BattleSideState s) {
    Side r;
    r.Nation = s.NationID;
    r.Name = s.Name;
    r.Doctrine = s.DoctrineID;
    r.Troops = s.Troops;
    r.Militia = s.IsMilitiaForce();
    r.Ruler = s.RulerCommanding && seq(s.NationID, w->PlayerID);
    return r;
}

// lean turns the losses of a round into how far one side has pushed the other.
LOCAL real lean(Int ours, Int ourTroops, Int theirs, Int theirTroops) {
    real a = (real)ours / fmax2(1.0, (real)(ours + ourTroops));
    real b = (real)theirs / fmax2(1.0, (real)(theirs + theirTroops));
    return fmax2(-1.0, fmin2(1.0, (b - a) * 6.0));
}

// OfResult_state is the closure state of OfResult: one side of the battle as the result left it.
// PORT-NOTE: Go's closure also takes the strength of the walls the side fights from and puts it
// in Fortifications, which only the drawing reads (through Side.Walls); that is left out, and
// with it OfResult's working out of the walls of a siege.
LOCAL BattleSideState OfResult_state(Nation *n, Int militia, Int start) {
    BattleSideState s;
    s.NationID = n->ID;
    s.Name = n->ShortName;
    s.DoctrineID = n->DoctrineID;
    s.Troops = start;
    s.RegularTroops = imax(0, start - militia);
    s.MilitiaTroops = militia;
    return s;
}

// OfResult shows how a finished battle of the player's ended: its last round.
LOCAL void OfResult(WorldState *w, BattleResult r, Battle *out1, bool *out2) {
    if (r.RoundReports.len() == 0) {
        *out1 = Battle();
        *out2 = false;
        return;
    }
    bool weAttack = seq(r.AttackerID, w->PlayerID);
    Nation *atk = w->Nations.get(r.AttackerID), *dfn = w->Nations.get(r.DefenderID);
    if (atk == 0 || dfn == 0) {
        *out1 = Battle();
        *out2 = false;
        return;
    }
    BattleSideState a = OfResult_state(atk, 0, imax(0, r.AttackerInitial - r.AttackerLosses));
    BattleSideState d = OfResult_state(dfn, r.DefenderMilitiaInitial - r.DefenderMilitiaLosses, imax(0, r.DefenderInitial - r.DefenderLosses));
    BattleRoundReport last = r.RoundReports[r.RoundReports.len() - 1];
    if (weAttack) {
        *out1 = OfRound(w, a, d, r.Terrain, &last, true, r.IsMeetingEngagement);
        *out2 = true;
        return;
    }
    *out1 = OfRound(w, d, a, r.Terrain, &last, false, r.IsMeetingEngagement);
    *out2 = true;
}

// ---------------------------------------------------------------------------------------------
// The two pictures the text game describes.
// ---------------------------------------------------------------------------------------------

// CityWords is art.OfCity(w, n).Words(): the capital of realm n, described.
Str CityWords(WorldState *w, Nation *n) { return OfCity(w, n).Words(); }

// ResultWords is art.OfResult(w, r) followed by Words(): the battle described. It returns
// false, leaving *words alone, when OfResult reports there is no picture (its second result).
bool ResultWords(WorldState *w, BattleResult r, Str *words) {
    Battle pic;
    bool ok;
    OfResult(w, r, &pic, &ok);
    if (!ok) {
        return false;
    }
    *words = pic.Words();
    return true;
}

#endif
