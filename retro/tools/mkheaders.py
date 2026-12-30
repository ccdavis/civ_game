"""mkheaders.py - turn the drafts printed by tools/gen into the port's first types.h and api.h.

Run once, at the start of the port:

    go run ./retro/tools/gen types > retro/build/gen/types_draft.h
    go run ./retro/tools/gen funcs > retro/build/gen/api_draft.h
    uv run --no-project python retro/tools/mkheaders.py

The drafts map Go types by rule; this script adds the decisions a rule cannot make (what a Go
map or callback becomes, how long a list in the world may grow), gives every struct a
constructor that sets Go's zero values, puts structs in an order C++ accepts, and moves each
method into its struct. The headers it writes are then maintained by hand.
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
GEN = ROOT / "build" / "gen"

# Structs the port does not take from the draft (it has its own, or does not need them).
DROP_STRUCTS = {"RNG", "NationMapColor", "MapPoint", "CLI", "Config", "Style", "optionChoice"}

# (struct, field) -> replacement declaration lines (without the trailing comment).
FIELD_OVERRIDES = {
    ("NationTradeFlow", "Pairs"): ["NationMap<PairTradeFlow> Pairs;"],
    ("MilitaryDoctrine", "TerrainBonuses"): ["SMap<real, 6> TerrainBonuses;"],
    ("Nation", "General"): ["::General General;"],
    ("Nation", "Deputy"): ["::Deputy Deputy;"],
    ("Nation", "TroopCohorts"): ["FixedVec<TroopCohort, 40> TroopCohorts;"],
    ("Nation", "Captives"): ["FixedVec<CaptiveCohort, 64> Captives;"],
    ("Nation", "FailedAttacks"): ["NationMap<Int> FailedAttacks;"],
    ("Nation", "PeaceRefusedUntil"): ["NationMap<Int> PeaceRefusedUntil;"],
    ("Nation", "EnvoyMemory"): ["KMap<Int, 24> EnvoyMemory;"],
    ("Nation", "Design"): ["WarDesign *Design;      // 0 when none; points at DesignStore when set", "WarDesign DesignStore;"],
    ("Nation", "ReformTargetID"): ['Str ReformTargetID;     // "" when none (a nil *string in Go)'],
    ("Campaign", "TransitPath"): ["FixedVec<Str, 8> TransitPath;"],
    ("CampaignBattlePair", "Campaign"): ["Campaign *Camp;         // Go: Campaign (renamed: C++ forbids a member named for its type)"],
    ("TempleState", "FaithShares"): ["KMap<real, 12> FaithShares;"],
    ("TempleState", "PendingRequest"): ["ReligiousRequest *PendingRequest; // 0 when none; points at PendingStore when set", "ReligiousRequest PendingStore;"],
    ("WorldState", "Nations"): ["NationTable Nations;"],
    ("WorldState", "Relations"): ["NationMatrix<Int> Relations;"],
    ("WorldState", "Wars"): ["FixedVec<NationPair, 21> Wars;"],
    ("WorldState", "TradePacts"): ["FixedVec<NationPair, 21> TradePacts;"],
    ("WorldState", "Alliances"): ["FixedVec<NationPair, 21> Alliances;"],
    ("WorldState", "Tributes"): ["NationMap<Tribute> Tributes;"],
    ("WorldState", "Truces"): ["KMap<Int, 24> Truces;"],
    ("WorldState", "UnderminedAlliances"): ["KMap<Int, 24> UnderminedAlliances;"],
    ("WorldState", "MilitaryPrisoners"): ["NationMatrix<Int> MilitaryPrisoners;"],
    ("WorldState", "CivilianCaptives"): ["NationMatrix<real> CivilianCaptives;"],
    ("WorldState", "CapturedPriests"): ["NationMatrix<Int> CapturedPriests;"],
    ("WorldState", "ProvinceOwners"): ["KMap<Str, 32> ProvinceOwners;"],
    ("WorldState", "TurnActionsUsed"): ["FixedVec<Str, 64> TurnActionsUsed;"],
    ("WorldState", "Campaigns"): [
        "FixedVec<Campaign *, 32> Campaigns;",
        "RawArr<Campaign, 48> campaignPool; // storage for campaigns; see allocCampaign",
        "bool campaignPoolUsed[48];",
    ],
    ("WorldState", "Chronicle"): ["ChronicleLog Chronicle;"],
    ("WorldState", "DeputyLetter"): ["FixedVec<Str, 40> DeputyLetter;"],
    ("WorldState", "ReturningArmies"): ["FixedVec<ReturningArmy, 32> ReturningArmies;"],
    ("WorldState", "seasonGarrison"): ["NationMap<Int> seasonGarrison;"],
    ("WorldState", "seasonFleet"): ["NationMap<Int> seasonFleet;"],
    ("WorldState", "seasonCavalry"): ["NationMap<Int> seasonCavalry;"],
    ("WorldState", "seasonChariots"): ["NationMap<Int> seasonChariots;"],
    ("WorldState", "tributePaid"): ["NationMap<real> tributePaid;"],
    ("WorldState", "unfitAtHome"): ["NationMap<real> unfitAtHome;"],
    ("WorldState", "annualTrade"): ["NationMap<NationTradeFlow> annualTrade;"],
    ("SimulateOptions", "VisitPrompt"): ["bool (*VisitPrompt)(BattleEvent ev, Campaign *camp);"],
    ("SimulateOptions", "PostVisitStay"): ["bool (*PostVisitStay)(Campaign *camp);"],
    ("SimulateOptions", "BattleAnnounce"): ["void (*BattleAnnounce)(BattleEvent ev, Campaign *camp);"],
    ("SimulateOptions", "BattleStart"): ["void (*BattleStart)(BattleEvent ev);"],
    ("SimulateOptions", "BattleEnd"): ["void (*BattleEnd)(BattleResult result);"],
    ("WorksReport", "Stances"): ["SMap<Str, 8> Stances;"],
    ("YearStart", "Owners"): ["SMap<Str, 32> Owners;"],
    ("ProvinceSpec", "Neighbors"): ["FixedVec<Str, 10> Neighbors;"],
    ("ProvinceSpec", "Polygon"): [],  # map drawing is not part of the text game
}

TYPEDEFS = """\
// Callbacks the front end gives the simulation. They are plain function pointers with the
// Go signatures; a front end that needs its own state keeps it in a global.
typedef bool (*TransitPromptFn)(Str attackerID, Str targetID, Int troops, bool canGoAround);
typedef bool (*EnvoyPromptFn)(EnvoyProposal p);
typedef Str (*TacticChooserFn)(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports);
typedef void (*PreBattleBriefFn)(Str modifiersSummary, Str navalReport);
typedef Int (*MilitiaPromptFn)(BattleEvent ev, Campaign *camp, MilitiaCapability cap);
"""

# name -> replacement prototype (None drops it).
FUNC_OVERRIDES = {
    "ComputeWorldTradeFlows": "NationMap<NationTradeFlow> ComputeWorldTradeFlows(WorldState *world, const NationMap<real> &weatherOverrides);",
    "bestKeyByScore": "Str bestKeyByScore(StrList order, const SMap<real, 16> &scores);",
    "scoreGeneralTactics": "SMap<real, 16> scoreGeneralTactics(BattleSideState me, BattleSideState enemy, Str terrain, List<BattleRoundReport> prevReports);",
    "Clamp": None,
    "GetNationMapColor": None,  # map drawing
    "polygonPointsAttr": None,
    "edgeKey": None,
    "NewRNG": None,
    "NewFixedRNG": None,
    "RoundTo": None,
    "FormatComma": "inline Str FormatComma(Int n) { return fmtComma(n); }",
    "CreateInitialNations": "void CreateInitialNations(NationTable *nations);",
    "initialNations": "void initialNations(NationTable *nations);",
    "CreateInitialRelations": "void CreateInitialRelations(NationMatrix<Int> *rel);",
    "provinceOwnersByName": "SMap<Str, 32> provinceOwnersByName(WorldState *w);",
    "BuildWarships": "OkMsg BuildWarships(Nation *nation, Int count, WorldState *world = 0);",
    "EncodeWorld": None,
    "SaveWorld": None,
    "LoadWorld": None,
    "DecodeWorld": None,
    "CreateNewWorld": "WorldState *CreateNewWorld(Str playerID, Str chosenDoctrineID, i64 seed, Int maxYears, Str *err);",
}

# (receiver, method) -> replacement declaration (None drops it).
METHOD_OVERRIDES = {
    ("WorldState", "PrepareAnnualTrade"): "void PrepareAnnualTrade(const NationMap<real> &weatherMap);",
    ("WorldState", "AllNations"): "Campaign *allocCampaign(); // a zero-valued campaign from the pool (Go: &Campaign{...})\n    void sweepCampaigns();     // frees pool slots no longer listed in Campaigns; call only between years",
    ("WorldState", "AliveNations"): "StrList AliveNationIDs(); // Go: AliveNations(); range over the ids and look each realm up",
    ("WorldState", "ProvinceCountsByKind"): "SMap<Int, 8> ProvinceCountsByKind(Str nationID);",
    ("ProvinceSpec", "ProvincePolygon"): None,  # map drawing
}
DROP_METHOD_RECEIVERS = {"RNG", "CLI", "Style"}

GAME_DIR = "internal/game/"


def parse_types(text):
    """Return a list of (file, name, bases, fields); fields are (decl, name, comment)."""
    structs = []
    cur_file = ""
    lines = text.splitlines()
    i = 0
    while i < len(lines):
        line = lines[i]
        m = re.match(r"// ===== (\S+) =====", line)
        if m:
            cur_file = m.group(1)
        m = re.match(r"struct (\w+)(?: : ([\w, ]+))? \{", line)
        if m:
            name, bases = m.group(1), [b.strip() for b in (m.group(2) or "").split(",") if b.strip()]
            fields = []
            i += 1
            while not lines[i].startswith("};"):
                fl = lines[i].strip()
                if fl:
                    decl, _, comment = fl.partition(" // ")
                    fm = re.search(r"(\w+);$", decl)
                    fields.append((decl, fm.group(1) if fm else "", comment))
                i += 1
            structs.append((cur_file, name, bases, fields))
        i += 1
    return structs


def zero_init(decl):
    """Return the constructor initialiser for a field declaration, or None to leave it to its own constructor."""
    m = re.match(r"(.+?)\s*\**(\w+);$", decl)
    if not m:
        return None
    name = m.group(2)
    typ = decl[: decl.rfind(name)].strip()
    if typ.startswith("::"):
        return None
    if "(*" in decl:  # function pointer
        fm = re.search(r"\(\*(\w+)\)", decl)
        return f"{fm.group(1)}(0)" if fm else None
    if typ.endswith("*") or typ.endswith("Fn"):
        return f"{name}(0)"
    if typ == "Str":
        return f'{name}("")'
    if typ in ("Int", "real", "i64", "u64", "int"):
        return f"{name}(0)"
    if typ == "bool":
        return f"{name}(false)"
    return None


def deps_of(decls, bases, names):
    found = set(bases)
    for d in decls:
        if "*" in d.split(";")[0].split("//")[0] and "<" not in d:
            continue  # a plain pointer needs only the forward declaration
        for tok in re.findall(r"\w+", d.split("//")[0]):
            if tok in names:
                found.add(tok)
    return found


def main():
    types_text = (GEN / "types_draft.h").read_text()
    api_text = (GEN / "api_draft.h").read_text()

    structs = [s for s in parse_types(types_text) if s[1] not in DROP_STRUCTS]
    game = [s for s in structs if s[0].startswith(GAME_DIR)]
    chron = [s for s in structs if s[0].startswith("internal/chronicle/")]

    # Methods by receiver.
    methods = {}
    cur = None
    for line in api_text.splitlines():
        m = re.match(r"// ===== methods of (\w+) =====", line)
        if m:
            cur = m.group(1)
            continue
        if line.startswith("// ====="):
            cur = None
        if cur and line.strip():
            decl = line.strip()
            nm = re.search(r"(\w+)\(", decl)
            name = nm.group(1) if nm else ""
            src = decl.rpartition(" // ")[2] if " // " in decl else ""
            if cur in DROP_METHOD_RECEIVERS:
                continue
            if (cur, name) in METHOD_OVERRIDES:
                over = METHOD_OVERRIDES[(cur, name)]
                if over is None:
                    continue
                decl = over if " // " in over else f"{over} // {src}"
            methods.setdefault(cur, []).append(decl)

    def emit_structs(group, out):
        names = {s[1] for s in group}
        built = {}
        for f, name, bases, fields in group:
            decls = []
            for decl, fname, comment in fields:
                key = (name, fname)
                if key in FIELD_OVERRIDES:
                    for j, rep in enumerate(FIELD_OVERRIDES[key]):
                        decls.append((rep, comment if j == 0 else ""))
                else:
                    decls.append((decl, comment))
            built[name] = (f, bases, decls)
        order, seen = [], set()

        def visit(n, stack=()):
            if n in seen or n not in built:
                return
            if n in stack:
                sys.exit(f"struct cycle at {n}")
            _, bases, decls = built[n]
            for d in sorted(deps_of([x[0] for x in decls], bases, names) - {n}):
                visit(d, stack + (n,))
            seen.add(n)
            order.append(n)

        for _, name, _, _ in group:
            visit(name)
        for name in order:
            f, bases, decls = built[name]
            head = f"struct {name}"
            if bases:
                head += " : " + ", ".join(bases)
            out.append(f"// {f}")
            out.append(head + " {")
            inits = []
            for decl, comment in decls:
                out.append(f"    {decl}" + (f" // {comment}" if comment else ""))
                z = zero_init(decl.split("//")[0].strip())
                if z:
                    inits.append(z)
            out.append("")
            if inits:
                out.append(f"    {name}() : " + ", ".join(inits) + " {}")
            else:
                out.append(f"    {name}() {{}}")
            if name in methods:
                out.append("")
                for m in methods[name]:
                    out.append(f"    {m}")
            out.append("};")
            out.append("")
        return order

    out = []
    out.append("// types.h - every struct of the game, as the Go game defines them (same names, same fields).")
    out.append("// First written by tools/mkheaders.py from the Go source; maintained by hand since.")
    out.append("//")
    out.append("// Each struct's constructor sets Go's zero values. Structs kept in the world (WorldState,")
    out.append("// Nation, Campaign and what they hold) use FixedVec, NationMap and kept strings; the rest are")
    out.append("// temporaries whose lists and strings live in the tmp arena.")
    out.append("#ifndef KALYRIA_TYPES_H")
    out.append("#define KALYRIA_TYPES_H")
    out.append("")
    out.append('#include "core.h"')
    out.append('#include "gomath.h"')
    out.append('#include "nations.h"')
    out.append('#include "rng.h"')
    out.append('#include "support.h"')
    out.append("")
    for _, name, _, _ in game:
        out.append(f"struct {name};")
    out.append("")
    out.append(TYPEDEFS)
    emit_structs(game, out)
    out.append("#endif")
    (ROOT / "src" / "types.h").write_text("\n".join(out) + "\n")

    out = []
    out.append("// chronicle_types.h - the structs of the Go game's chronicle package (the year's story).")
    out.append("#ifndef KALYRIA_CHRONICLE_TYPES_H")
    out.append("#define KALYRIA_CHRONICLE_TYPES_H")
    out.append("")
    out.append('#include "types.h"')
    out.append("")
    emit_structs(chron, out)
    out.append("#endif")
    (ROOT / "src" / "chronicle_types.h").write_text("\n".join(out) + "\n")

    # Free functions, by source file.
    out = []
    out.append("// api.h - a prototype for every function of the Go game package, under the Go file it comes from.")
    out.append("// First written by tools/mkheaders.py from the Go source; maintained by hand since.")
    out.append("// Methods are declared in their structs in types.h.")
    out.append("#ifndef KALYRIA_API_H")
    out.append("#define KALYRIA_API_H")
    out.append("")
    out.append('#include "types.h"')
    out.append('#include "consts.h"')
    out.append('#include "tables.h"')
    cur_file = ""
    for line in api_text.splitlines():
        m = re.match(r"// ===== (\S+) =====", line)
        if m:
            cur_file = m.group(1)
            if cur_file.startswith(GAME_DIR):
                out.append("")
                out.append(f"// ----- {cur_file[len(GAME_DIR):]} -----")
            continue
        if not cur_file.startswith(GAME_DIR) or not line.strip() or line.startswith(" "):
            continue
        nm = re.search(r"(\w+)\(", line)
        name = nm.group(1) if nm else ""
        if name in FUNC_OVERRIDES:
            if FUNC_OVERRIDES[name] is None:
                continue
            line = FUNC_OVERRIDES[name]
        if "TODO" in line:
            line = "// " + line
        out.append(line)
    out.append("")
    out.append("#endif")
    (ROOT / "src" / "api.h").write_text("\n".join(out) + "\n")
    print("wrote src/types.h, src/chronicle_types.h, src/api.h")


if __name__ == "__main__":
    main()
