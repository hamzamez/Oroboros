# A target's instance stored once a machine: the 3ⁿ program 26.9 s → 2.4 s warm

Assessment-2026-12-08b's item 1 as compiletime-research re-derived it, A2, agreed by hamza (2026-12-09: "I agree to the
recommendations"; "go ahead with the disk cache. follow the algebra where it leads"). The research step is
[instancecache-research](../../docs/instancecache-research.md).

## What it is

An instance is a function f(k) of a key: K(ℕ\*)'s instances (`natCallee`), a realization's term at its header (`Instance`) or
at static arguments (`InstanceAt`), and a storage term's function (`termCallee`). The program is not among its inputs. The
in-process memo already stored f(k) by k, and the store on disk is that memo outliving the process. Its one new input is the
compiler's code, which is fixed within a process and varies across processes.

**The key** is a SHA-256 of:
- the format of the entries (`instances/2`);
- the compiler's executable, by the Go build ID its linker writes, which is the same for the same code wherever `go test`
  links it;
- the target as loaded (`LoadedDigest`);
- the instance's kind, name and static arguments;
- the planted faults on;
- every `ORO_*` variable;
- the switches a build reads: `WordsOnly`, presburger's row budget and memo bound, and, through the evaluator's hook, its
  static loops' fuel, the factoring and `OutlineAt`.

**An entry** is the build's whole answer:
- every field of the function but its facts (D(f), recomputed by any reader that finds them absent), through gob and a mirror
  of the unexported fields; a function holding a map keyed by a term's address is not stored;
- or the build's failure, by its message, since a failure is a value of the key as a success is;
- a storage term's legality, which its build records for the program's count;
- **the modules its build looked for**, each resolved again under the reading compile's search path and required to give the
  same file with the same contents, or still none. A realization reads its module from the library (`use eq`), which neither
  the executable nor the target's digest holds. This is a build system's dependency check, and the eval gate found why it
  is needed (below).

**Where**: `%LocalAppData%\oroboros\instances\<executable>\<key>`, written through a temporary file and a rename. A failed read
is a miss. At most once an hour a process removes every executable's directory but the 64 most recently used, and any
untouched for two days. `ORO_NOCACHE=1` turns the store off, and `ORO_CACHE_DIR` moves it; removing the directory is always
safe.

`LoadedDigest`, asked at every key, is now kept between writes: `SetPrim` and `DeletePrim` drop it where the name is the
load's, every write of a declaration going through them (`TestEveryWriteOfADeclarationTakesAVersion`). It had been a fifth of
a small compile.

## What failed first

- **The counts**: 1,212 of 1,296 loops became 1,204 of 1,288. A storage term's build records its legality beside its function
  (`storageLegs`), and an instance read from disk skipped it. The entry now carries it.
- **A realization stored under another library path**: the eval gate's windows run found same-map refused, "the realization
  eq.of-map: the target defines no eq.of-map". A test whose library path lacked `lib/eq.oro` had stored that failure, under
  a key that does not hold the library path. Two holes were found:
  - the module's file was in no key, so an edit to `lib/eq.oro` would have left stale instances;
  - an entry checked against the directories its own build searched still passed where a longer path finds the module.

  So each module is resolved again under the reader's path. The search path itself cannot be in the key: a test program's
  own directory is on it, and no two programs would share.
- **The executable named by its path**: `go test` links each test binary into a fresh temporary directory, so every test
  process was cold. It is now named by its build ID.
- **`TestATargetsClaimIsDecidedOnce`** counts claims decided in its own process, so it runs with the store off.

## The witnesses

- `TestAnInstanceReadBackIsTheOneBuilt` (ir): K(ℕ\*)'s `add`, `sub`, `mul-small`, `bshl` and `mul`, and a realization at its
  header and at a static argument, are encoded, decoded, and compared field by field with the built function by reflection,
  every field exported or not but the facts. `Func`'s fields are counted, so one added later must be stored or named. Plant:
  `PlantStoreDropsHeld`.
- `TestAStoredInstanceIsKeyedByItsFaults` (ir): `sub` under `PlantNatFault` reads its own instance and not the clean one, and
  a failure is read back with its message. Plant: `PlantCacheKeyNoPlants`.
- `TestAStoredInstanceKnowsTheFilesItRead` (ir): an edited module is a miss, and so is a module absent on one path and found
  on a longer one. Plant: `PlantDepsUnchecked`.
- `TestAWrittenDeclarationChangesTheDigest` (emit): a fresh name keeps the kept digest, and an overwritten loaded declaration
  changes it. Plant: `PlantDigestNotDropped`.
- The full check: emission byte-identical, the counts unchanged, with the store warm from the run before.

## What was measured

| | cold | warm |
|---|---|---|
| a windows program printing 3ⁿ (K(ℕ\*)'s `render`), one compile | 26.9 s | 2.4 s (11×), the output byte-identical |
| twosum on windows, one compile | 0.69 s | 0.57 s, byte-identical |
| `cmd/build`'s three slowest tests (rationals, bits past the word, printing), one process | 236 s | 109 s (2.2×) |

- One full check leaves about 46 MB in 29 executables' directories; three generations of executables in a day, 139 MB.
- **The check, cold against warm**:

  | step | cold | warm |
  |---|---|---|
  | emission | 5 min 51 s | 4 min 42 s (0.80×) |
  | differential | 10 min 48 s | 7 min 28 s (0.69×) |
  | eval | 16 min 22 s | 16 min 42 s (unchanged) |
  | compiler, longest group | 10 min 31 s | 12 min 0 s |

  The cold run is the one after the build-ID change; the warm one ran from scratch (`-full`) with the store warm. The
  compiler step's comparison does not hold: `-full` also runs the whole book and every step at once, a different load. The
  per-process measurement above does.

## Paid and bought

- **Compile time**: every windows compile after the first on a machine skips building the target's instances; a numeral
  printer's is 11× faster, a small program's 0.83×. A first compile pays the store's writes (a few milliseconds an instance) and
  the dependency check's hashing of the realization modules.
- **Test time**: the slowest tests 2.2×, the emission and differential steps 0.80× and 0.69×; the compiler step's whole
  time not measured apart from the check's load.
- **Disk**: about 46 MB for a check's executables, 139 MB after a day's three compilers, bounded by the two-day and
  64-executable trim.
- **Run time, code size, proofs, refusals, emitted text**: none changed.
- **Compiler lines**: `ir/instcache.go` about 330, `ir/store.go` 115, `emit/loaddigest.go` +25, `emit/version.go` +2, the
  instance builders' recorder threaded through `ir/realize.go`; the witnesses, about 330.
- **Rules made less general**: none. Risk named: an input to an instance's build that is in no key and no dependency, a switch
  added later; the list is in `instanceCacheKey`, and `ORO_NOCACHE=1` is the way to doubt it.

## Not built

- The double word's and the fixed limbs' instances (`doubleCallee`, `LimbInstance`) are not stored; none was large in the
  profiles.
- Item 1's second lever, Houdini's variable-grained cone (at most 12% of freq), is next.
