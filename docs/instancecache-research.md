# A target's instance stored once a machine (2026-12-09)

compiletime-research-2026-12-08's A2, agreed by hamza (2026-12-09: "I agree to the recommendations"; "go ahead with the disk
cache. follow the algebra where it leads"). This note is its research step: what an instance is a function of, what it
carries, how a stored one is shown to be the one built, and what can go wrong.

## 1. What an instance is a function of

An instance is the IR function the compiler makes of a target's definition for every program that uses it: K(ℕ\*)'s
`render`, `mul`, `add` … (`natCallee`), a realization's term (`Instance`, and `InstanceAt` at static arguments since keystride),
the double word's theory (`doubleCallee`), a fixed limb's (`LimbInstance`), a storage term (`buildTermCallee`). ADR 0035 and
0101 state the algebra: the theory is checked once and each use is an instance of it, decided under its parameters' sets. Its
inputs are the compiler's code, the target as loaded (`Target.LoadedDigest`, already the key of the in-process memo
`natInstances`), the definition, its static arguments, the planted faults switched on (`core.ActivePlants`), and the
compiler's global switches (the `ORO_*` variables, `-words`, `-checked`). The program is not among them.

An instance is therefore a function f(k) of a key k, and a memo of f is sound wherever k contains every input. The
process-wide memo (natmemo-2026-11-28) already stores f(k) by k. A memo on disk is the same memo with a longer life. Its one
new requirement is that k name **the compiler's code**, which within a process is fixed and across processes is not: the
hash of the compiler's own executable.

## 2. What it carries

What a process stores in its memo is `f.Clone()`, every field of the function, so every field is what a stored instance must
give back:

- the IR's text holds the operations, types and structure, read back exactly (ADR 0038; `cmd/check`'s `ir` step round-trips
  every emitted program);
- beyond the text, in memory only: on each statement `Held`, `Halts`, `FromTerm`, `Realized`, `Binder`, `Lemma`, `Claim`,
  `Src`, `Of`, `Node`, `RawW`, `Scoped`, `Store`; on the function `taken`, `exactDemand`, `keyStride`, `exactResults`,
  `undecided`, `unstated`, `final`, `same`, `origin`, `predictedE`, `ResultTok`, `Callback`, `Internal`, `ParamNames`, the
  facts, and `marks` and `elemMarks`, maps keyed by `*core.Term`.

So the stored form is the structure itself, not the text: every field, encoded by Go's `encoding/gob` through an exported
mirror of the function, with two exceptions.

- **The facts** are the decision's answer D(f), a function of f. Every reader recomputes them where they are absent
  (`if len(f.facts) != f.NV() { … analyse … }`), so they are not stored.
- **`marks` and `elemMarks`** are keyed by a term's address, which no encoding keeps. An instance holding either is not
  stored; it is built as today.

Two of gob's habits are corrected on reading: an empty map or slice comes back nil, so each map that was non-nil is made
again (a later write into a nil map panics); and a `core.TagSet` shared by several terms comes back as copies, which is
harmless only if nothing compares tag sets by address. That is checked before the build (§4).

## 3. The key, and where it lives

k = SHA-256 of: the compiler's executable (hashed once a process), the target's loaded digest, the kind of instance and its
name, its static arguments, the planted faults on, every `ORO_*` variable set, and the global switches the instance's build
reads (`WordsOnly`, `checked`). The entry is `%LocalAppData%\oroboros\instances\k[:2]\k`, written by a rename from a
temporary file, so a reader never sees half of one. A file that fails to decode is a miss. Every hit touches its file, and
once a day a process removes the entries untouched for five days, as Go's build cache does. `ORO_NOCACHE=1` turns it off.
Removing the directory is always safe.

## 4. The oracle, and the faults

- **An instance read back is the one built**: for every instance the corpus's programs build on windows, encode, decode, and
  compare every field with the built function's, `reflect.DeepEqual`, the facts and the empty-versus-nil distinction
  normalized. The test also counts `Stmt`'s and `Func`'s fields, as `TestTheAnalysisKeyHashesEveryField` does, so a field
  added later must be stored or named. Planted: the encoder drops one field (`Held`), and the comparison must fail.
- **A key that omits an input is wrong**: planted, the key without the planted faults, and a build under a fault then reads
  the instance built without it. The witness builds `render` with `PlantTreeNoAddBack` and checks that the fault's answer is
  the one printed.
- **Emission with the cache warm is the emission**: the check's emission step run twice, the second warm, byte-identical.
- **Tag sets by address**: `grep` the IR and the printers for a `TagSet` compared with `==`, before the build.

## 5. What it buys, to be measured

`render`'s 14 s in every windows compile that prints a numeral, after the first on a machine; a quarter of a small windows
program's compile (twosum, its realizations); and half of `cmd/build`'s slowest tests, which build K(ℕ\*)'s instances in
every test process. Measured after the build: the render program cold and warm, twosum cold and warm, and the check's
compiler step.

## 6. What could go wrong

- An input missing from the key makes a stale instance, and a wrong program would follow: the oracle's second witness, and
  `ORO_NOCACHE` for anyone who doubts. A global the build reads that is not a planted fault nor an `ORO_*` variable is the
  risk. The list is written down where the key is made, and every global the instance builders read is named there.
- A test that counts builds (natmemo's) or times one reads a warm cache: such tests run with the cache off (`ORO_NOCACHE` set
  by the test), as do the oracle's.
- The disk: an instance is kilobytes to a megabyte; entries untouched for five days are removed.

## 7. As built (instcache-2026-12-09)

Five things differ from §1–6, each found by the check or by a measurement:

- **The modules a build reads are its dependencies**, recorded by the realization's resolver and checked on reading by
  resolving each again under the reading compile's search path: the same file with the same contents, or still none. §1
  missed them; the eval gate found a stored failure, "the target defines no eq.of-map", read under a longer path.
- **The executable is named by its Go build ID**, not by hashing its bytes (a tenth of a small compile) and not by its path
  (`go test` links each run into a fresh directory, so every test process was cold).
- **A failure is stored** as its message, and **a storage term's legality** beside its function: building one records it for the
  program's count.
- **Entries live under a directory per executable**, the trim removing all but the 64 most recently used and any untouched for two
  days, at most once an hour; one check makes 29.
- **The format is in the key** (`instances/2`): gob decodes by field name, and an entry of an older format would read with its
  dependencies empty.

And `LoadedDigest` is kept between writes, dropped by `SetPrim` or `DeletePrim` of a name the load held.
