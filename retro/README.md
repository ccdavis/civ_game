# Kalyria retro port

A port of Kalyria's text game to classic PCs, written in C++ used as a better C: structs with
methods and a few small templates of our own. There is no STL, no exceptions and no RTTI.

Targets:

- **32-bit DOS, 386** (a 386SX with 2–4 MB): Open Watcom with the DOS/32A extender. This is
  the machine the port is for.
- **Linux**: g++, used to check the port against the Go game.

A 16-bit build for an 8086 with 640K (IBM PS/2 Model 30) was taken as far as running correctly
under DOSBox and then set aside; it is kept on the git branch `retro-dos16`. See "The 16-bit
build, set aside" below.

The Go game in `internal/` is the reference. The port keeps its names, its structure and its
arithmetic, so that the same seed gives the same history, and a difference between the two is
a bug in the port.

## Status

| Build | State |
|---|---|
| Linux | Complete. Simulated histories, saved games and scripted games match the Go game exactly (`make check`). |
| 32-bit DOS (386) | Complete. The same checks pass under DOSBox with 4 MB (`make dos-check`) and with 3 MB. With 2 MB the game does not load: the DOS extender reports too little extended memory for the 900K program. |

The DOS build keeps saved games in a binary format of its own, with names DOS can hold (see
"Saved games"). Not yet done: a reference map that fits 80 columns, and a build that runs in
2 MB (the test programs do; the game itself is too large to load there as it is linked).

## Layout

- `src/core.h` — Go-like numbers, strings in an arena, `List`, `FixedVec`, `RawArr`, `SMap`, `KMap`, `SB`.
- `src/nations.h` — `NationMap` and `NationMatrix`: Go maps keyed by realm.
- `src/support.h` — `NationPair`, `NationTable`, `ChronicleLog`.
- `src/gomath.h`, `src/rng.h` — math and dice that reproduce Go's exactly.
- `src/types.h` — every struct of the Go `game` package, with its methods declared.
- `src/api.h` — a prototype for every function of the Go `game` package, by Go file.
- `src/tables.h`, `src/consts.h` — the Go package-level tables (`Doctrines`, `Geography`, ...) and constants.
- `src/<name>.cpp` — the translation of `internal/game/<name>.go`. Three Go files are split in
  two or three (`economy`, `simulation`, `military`): the 16-bit build needed each file's code
  to fit in 64K, and the split is kept.
- `src/chronicle.*`, `src/art.*`, `src/cli*.cpp`, `src/asciimap.cpp` — the Go `chronicle` package,
  the words of the `art` package's pictures, and the text front end (`internal/cli`).
- `src/save.*` — saving and loading a game; `src/dump.cpp`, `src/jsonin.cpp` — the Go game's
  JSON save format; `src/savebin.cpp` — the port's binary save format. `dump.cpp` and
  `savebin.cpp` are written by `tools/mkdump.py`.
- `app/main.cpp` — the program.
- `ref/` — Go programs that print reference values from the Go game.
- `tests/` — programs whose output must match `ref`.
- `tools/` — generators and check scripts (each says at its top what it is for).

## Building and checking

    make check       # Linux build, compared against the Go game: runtime, histories, played games
    make dos         # the DOS game and its test programs (needs Open Watcom v2 in ~/opt, or set WATCOM)
    make dos-check   # run them in DOSBox and compare against the Go game

The checks are of four kinds, each against the Go game built with `GOARCH=386`:

- **runtime** (`tests/basics.cpp`): dice, math and number printing, bit for bit;
- **histories** (`tests/sim.cpp`, `tools/simcheck.sh`): the whole world, saved as JSON after every
  year with all realms left to themselves, compared value by value;
- **played games** (`tools/playcheck.sh`): the same keystrokes (a tour of the screens, and random
  entries at every prompt) fed to both games, comparing every character printed;
- **saved games** (`tests/savetest.cpp`, `tools/savecheck.sh`): a history in which the world is
  saved, thrown away and read back after every year must still be the Go game's history.
  This is run for both save formats.

The DOS check (`tools/doscheck.sh`) runs the same four kinds under DOSBox.

The reference is the 32-bit Go build because, on 64-bit Intel, Go computes `Exp` and `Log` (and
so `Pow`) with processor-specific assembly; the 32-bit build uses Go's portable code, which
`gomath.cpp` follows step for step.

## Saved games

The Linux build reads and writes the Go game's JSON saves, so a game can be carried between
the two, and so that the checks can compare them. The DOS build uses a binary format instead
(`KALYRIA_BINSAVE`, see `save.h`): the same fields in the same order, without their names. A
save of a 30-year game is about 14K, against 34K as JSON, and is written and read without
any conversion of numbers to and from text. Files are named for DOS, for example
`orest12.sav` for Orestia in year 12.

A binary save begins with a number worked out from the list of saved fields, and ends with a
checksum. A save from a build whose world is laid out differently, or one damaged on its disk,
is refused with a message rather than misread; 336 damaged copies of a save were all refused.
The DOS build cannot read JSON saves.

Both formats are generated by `tools/mkdump.py` from the JSON tags kept beside each field in
`types.h`: run it again when a saved field is added, removed or renamed.

## The 16-bit build, set aside

The git branch `retro-dos16` holds this port with a 16-bit build for an 8086 and 640K as well:
the game's code is about 1 MB as 8086 code, so all but a core of it was loaded from the
program file as needed, by Open Watcom's overlay manager. Its README there gives the rules
that took, and the measurements. In short:

- It is correct: under DOSBox with 640K its histories, saved games and scripted games match
  the Go game.
- It is not fit for a real Model 30. It needs about 590K at its fullest, which is all that
  DOS leaves free or more; and a year's turn is estimated at minutes (about a minute of
  floating point done in software, and about 290 loads of code from disk).

**Why it did not work for so long.** For most of its history that build ran or failed
according to how it happened to be linked, down to the length of its own file name. The fault
was in this port's own link step, not in the compiler, the overlay manager or the game's code.
A script of ours listed the functions to be given an entry in the overlay table, and it listed
one variable among them (`g_traceHook`, which holds a function pointer, so that its name looks
like a function's). The linker then pointed every use of that variable into the table of
constants, at a place that moved with the layout. Several earlier "fixes" on that branch were
made while this was still wrong, and some may never have been needed. The lesson for any
return to it: when a program behaves differently with its layout, check first what our own
build scripts told the linker.

Some of the source still has the shape that build required, and is left so because it is
tested as it stands and costs nothing: file-local functions are marked `LOCAL` and have
names unique across the program; arrays of structs are kept in `RawArr`; three Go files are
split in parts; a few tables are made on first use. What that build added that also serves a
small 386 is kept on purpose: temporaries are freed step by step within a year (`TmpCarry`
and `TmpScope` in `core.h`), and a finished game's memory is given back at the title screen.

## Translation rules

These rules make the translation mechanical. Follow them exactly; where a rule cannot be
followed, leave a comment beginning `// PORT-NOTE:` saying what was done instead and why.

### Names and shape

- Keep every name: functions, methods, fields, parameters, locals, constants. Keep the order of
  functions in the file, and keep the Go doc comments.
- A Go method `func (n *Nation) Foo()` is the C++ member `Nation::Foo()`, already declared in
  `types.h`. A value receiver (`func (t TechState) Total()`) is a `const` member.
- A Go function is a C++ function with the prototype in `api.h`. Do not make functions
  `static`: other files call them, including the lower-case ones.
- A helper function used only in its own file is declared `LOCAL` (see `core.h`), which means
  `static`, and given a name no other file uses (prefix it with the function or file it
  serves): the 16-bit build needed both, and the habit is kept.
- Go's embedded structs are base classes (`Nation : NationIdentity, NationTraits`,
  `General : Officer`), so `n->ID` and `n->General.Name` read as in Go.
- A Go closure becomes a `LOCAL` helper function named `<enclosing>_<purpose>` that takes what
  it captured as parameters (by pointer when the closure changes it), or is written out in
  place when it is used once.
- `defer f()` becomes a call to `f()` before every `return` that follows it.

### Types

| Go | C++ |
|---|---|
| `int` | `Int` (a `long`: 32 bits under DOS). Small loop counters may be `int`. |
| `int64`, `uint64` | `i64`, `u64` |
| `float64` | `real` |
| `string` | `Str` (`const char *`, never null; empty is `""`) |
| `error` | `Str`: the message, `""` for nil |
| `*T` | `T *` (nil is `0`) |
| `[]string` | `StrList` |
| `[]T` | `List<T>` (temporary), or the `FixedVec<T, N>` a world struct declares |
| `map[...]...` | `NationMap`, `NationMatrix`, `SMap`, `KMap` as `types.h` declares |
| `(bool, string)` result | `OkMsg` (`.ok`, `.msg`) |
| other multiple results | `void`, with one trailing `T *name` parameter per result |
| `(T, error)` result | returns `T`, with a trailing `Str *err` parameter |
| `func` value | a function pointer (see the typedefs in `types.h`); nil is `0` |

A struct is created zero-valued by its constructor, as in Go: write `Foo f;` and then assign
the fields the Go literal sets. `Foo{}` in an expression is `Foo()`.

Struct values are copied where Go copies them and shared where Go shares them:
`c := xs[i]` is a copy (`Foo c = xs[i];`); `c := &xs[i]` is a pointer (`Foo *c = &xs[i];`);
`for _, c := range xs` gives a copy (use `const Foo &c = xs[i];` only when the loop neither
changes `c` nor changes `xs`).

### Numbers

- Keep every floating-point expression exactly as written: same operations, same order, same
  grouping. Do not reassociate, do not turn a division into a multiplication, do not combine
  constants. The last bit of a result decides what `RoundTo` and a dice comparison do next.
- **Go folds constant expressions exactly.** Where a Go expression is made only of constants
  (for example `0.1 + 0.2`, or a product of named constants), write its exact decimal value as
  one literal instead of the expression, and say so in a `PORT-NOTE`.
- **Sequence side effects.** Go evaluates operands and arguments left to right; C++ does not
  promise any order. Never put two calls that roll dice (or change state) in one expression or
  one argument list. Take each into a local first, in Go's left-to-right order:

      // Go:  x := lo + rng.Float64()*span + rng.Float64()
      real r1 = rng->Float64();
      real r2 = rng->Float64();
      real x = lo + r1 * span + r2;

- `float64(i)` is `(real)i`; `int(f)` is `(Int)(f)` (both truncate toward zero).
- `math.Max`/`math.Min` → `fmax2`/`fmin2`; Go's built-in `max`/`min` → `imax`/`imin` for
  integers and `fmax2`/`fmin2` for reals (nest them for three arguments).
- `math.Round` → `goRound`, `math.Floor` → `goFloor`, `math.Ceil` → `goCeil`,
  `math.Abs` → `goAbs`, `math.Pow` → `goPow`, `math.Log` → `goLog`, `math.Sqrt` → `goSqrt`,
  `math.IsNaN` → `goIsNaN`, `math.IsInf` → `goIsInf`. `RoundTo` is the same name.
- `Clamp(v, lo, hi)` is the template in `core.h`; give all three arguments the same type
  (`Clamp(x, 0.0, 100.0)` for a `real` x, `Clamp<Int>(n, 0, 10)` for an `Int`).
- Integer constants that may exceed 32767 need an `L` suffix when they are part of constant
  arithmetic (`1000L * 60`): an `int` was 16 bits in the 16-bit build, and the code is kept
  valid for one.

### Dice

- `rng := NewRNG(seed)` → `RNG rngStore(seed); RNG *rng = &rngStore;`. Do the seed arithmetic
  in `i64`: `world->RNGSeed + (i64)world->Year * 7919`.
- A function that returns a new generator (`ActionRNG`) returns it by value:
  `RNG rngStore = ActionRNG(world, kind); RNG *rng = &rngStore;`.
- `rng.Float64()`, `rng.Uniform(a, b)`, `rng.Range(a, b)` → `rng->Float64()` and so on.
- `rng.Pick(items)` → `rngPick(rng, items)` for a `List`, `rngPickN(rng, array, count)` for an
  array. `rng.WeightedPick(items, weights)` → `rngWeightedPick(rng, items, weights)`.

### Strings

- Compare with `seq(a, b)`, never `==`. A `switch` on a string becomes `if`/`else if` with
  `seq`. `a < b` on strings is `scmp(a, b) < 0`.
- `fmt.Sprintf` → `sfmt` with a C format: `%d` with an `Int` is `%ld` (cast other integer
  types to `long`); `%s` and `%.1f` are unchanged; `%v` of a string is `%s`, of an integer
  `%ld`, of a real `%s` with `fmtV(x)`; `%q` is `\"%s\"`. Compile with `-Wall`: g++ checks the
  arguments against the format, and every warning must be fixed.
- `a + b` → `scat(a, b)` (or `scat3`, or `sfmt("%s%s%s", ...)`). `len(s)` → `slen(s)`.
  `s[i:j]` → `ssub(s, i, j)`. `strconv.Itoa(n)` → `sfmt("%ld", n)`.
- `strings.Contains`, `HasPrefix`, `HasSuffix`, `Index`, `LastIndex`, `ToUpper`, `ToLower`,
  `TrimSpace`, `TrimPrefix`, `TrimSuffix`, `ReplaceAll`, `Repeat`, `Join`, `Split`, `Fields` →
  `scontains`, `shasPrefix`, `shasSuffix`, `sindex`, `slastIndex`, `supper`, `slower`,
  `strimSpace`, `strimPrefix`, `strimSuffix`, `sreplaceAll`, `srepeat`, `sjoin`, `ssplit`,
  `sfields`. `strings.Builder` → `SB` (`add`, `addf`, `str`).
- `containsAny(s, "A", "B")` → `containsAny(s, "A", "B", (Str)0)`: end the list with `(Str)0`.
- `FormatComma` is unchanged.
- The source is UTF-8; leave characters such as the em dash as they are.
- **Strings stored in the world must last.** Everything `sfmt`, `scat` and the helpers above
  return is a temporary that is thrown away between screens. When assigning a string to a
  field of `WorldState`, `Nation`, `Campaign` or anything they hold, the value must be a
  literal, a string taken from the world or from a table, or wrapped in `keep(...)`:

      camp->ID = keep(sfmt("C%ld", world->NextCampaignNum));
      n->General.Name = keep(name);          // name was built at run time
      n->Policy.TaxLevel = "heavy";          // a literal needs no keep

  `world->Chronicle.push(...)` copies its argument, so it needs no `keep`. A `KMap` keeps its
  own keys.

### Lists

- `append(xs, v)` → `xs.push(v)`; `append(xs, ys...)` → `xs.append(ys)`; `len(xs)` →
  `xs.len()`; `xs[i]` is the same; `xs[a:b]` → `xs.slice(a, b)`; `slices.Clone(xs)` →
  `xs.clone()`; `make([]T, n)` → `List<T> xs; xs.resize(n);`.
- A slice literal: `strList("a", "b", (Str)0)` for strings; `listOfN(array, count)` otherwise.
- `for i, v := range xs` → `for (int i = 0; i < xs.len(); i++) { ... xs[i] ... }`.
- `slices.Contains(xs, v)` → `xs.contains(v)`, but for a `StrList` use `slContains(xs, s)`
  (and `slIndex`), which compare text. `FixedVec<Str, N>` has no text search: loop with `seq`.
- `slices.DeleteFunc(xs, pred)` → a loop that keeps the items the predicate rejects, in order.
- Sorting: `sortStable(xs.p, xs.len(), less)` where `less(a, b)` is true when Go's comparison
  is negative; `sortStableCtx` passes a context pointer for comparisons that need outside
  values; `sortStrs(list)` sorts strings. These are insertion sorts, which is what Go's sort
  does for 12 items or fewer; if a list sorted with `slices.Sort`/`SortFunc` (not the
  `Stable` kind) can be longer than 12 and can hold ties, say so in a `PORT-NOTE`.
- A world list is a `FixedVec`: the same `push`, `len`, `[]`, `removeAt`, `clear`, `contains`,
  plus `toList()` and `assign(list)`. `xs = xs[:0]` and `xs = nil` are `xs.clear()`.
- `world->Campaigns` holds `Campaign *`. Make a campaign with `world->allocCampaign()` (Go's
  `&Campaign{...}`), then set its fields. Never free one.

### Maps

- `m[k]` → `m.get(k)`; `v, ok := m[k]` → `m.has(k)` and `m.get(k)`; `m[k] = v` →
  `m.set(k, v)`; `m[k] += d` → `m.at(k) += d`; `delete(m, k)` → `m.del(k)`; `len(m)` →
  `m.len()`; `m == nil` → `m.isNil()`; `m = make(...)` → `m.make()`; `m = nil` → `m.setNil()`.
- Maps keyed by realm are `NationMap<V>`. To range over one, visit realms in `NationOrder`:

      for (int i = 0; i < NATION_COUNT; i++) {
          if (!m.hasAt(i)) continue;
          Str id = NationOrder[i];
          ... m.vals[i] ...
      }

- `map[string]map[string]V` keyed by two realms is `NationMatrix<V>`: `m[a][b]` →
  `m.get(a, b)`; `m[a][b] = v` → `m.set(a, b, v)`; `m[a][b] += d` → `m.at(a, b) += d`;
  `inner, ok := m[a]` → `m.hasRow(a)`, then `m.get(a, b)` or `m.row(a)`.
- `world.Nations[id]` → `world->Nations.get(id)` (0 when absent); `len(world.Nations)` →
  `world->Nations.len()`. `for _, n := range world.AllNations()` →

      StrList ids = world->OrderedNationIDs();
      for (int i = 0; i < ids.len(); i++) { Nation *n = world->Nations.get(ids[i]); ... }

  and `world.AliveNations()` → `world->AliveNationIDs()` the same way. A Go loop directly over
  `world.Nations` (a map, so in no fixed order) becomes a loop over `NationOrder`.
- Other string-keyed maps are `SMap<V, N>` (keys must be literals or kept) or `KMap<V, N>`
  (keeps its keys). Range over one by index: `m.keys[i]`, `m.vals[i]` for `i < m.len()`. When
  the Go loop deletes entries as it goes, loop from the last index down and use `m.delAt(i)`.
- A local Go map used as a scratch table is an `SMap` (or `NationMap`) local of suitable size.

### Tables

A Go package-level map `X` is the function `X(key)` in `tables.h`, returning the entry (a
zero-valued one when absent), with `HasX(key)` for the presence test. A package-level slice of
strings is the array `X` with `X_COUNT`. Define the tables of your Go file in your `.cpp`:
structs here have constructors, so a table of structs is filled by a function on first use
rather than by a brace initialiser.

### Compiler limits

The code must compile with Open Watcom C++ as well as g++, so write plain C++98:

- no `auto`, lambdas, range-`for`, `nullptr`, `override`, brace initialisation of structs that
  have constructors, or `long long` (use `i64`);
- write nested templates with a space: `List<List<Str> >`;
- a type used as a template argument (the `T` of a `List<T>` or `SMap<T, N>`) must be declared
  at file scope, not inside a function, so a Go local or anonymous struct type moves to file
  scope in the `.cpp`;
- do not multiply two 64-bit constants in one expression: Open Watcom folds the product to 0.
  Put one of them in a variable first;
- do not declare an array of a struct that has a constructor (`Foo table[8];`, a member
  `Foo items[4];`, `new Foo[n]`). Use `RawArr<Foo, 8>` (see `core.h`) and assign each element
  before use. (The 16-bit build could not have such arrays; the rule is kept so the code stays
  of one kind.)

### Left out

`mapview.go` (SVG maps) and test hooks such as `envoyTrace` are not translated; a call to a
test hook is dropped. Saving and loading (`EncodeWorld`, `SaveWorld`, `LoadWorld`,
`DecodeWorld`) are written by hand in `save.cpp` and by `tools/mkdump.py`, not translated.

### Checking a translated file

    g++ -std=c++98 -fsyntax-only -Wall -Wextra src/<name>.cpp

must print nothing.
