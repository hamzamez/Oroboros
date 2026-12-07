# storagecall: a storage term that iterates is a function, decided once (assessment-2026-12-07 item 1)

Date: 2026-12-07. The assessment's `-timing` found four map programs on windows compiling 2× slower than its baseline, and
timing each of the round's commits serially put the whole of it on d4e6966c, a map's table growing with its contents
(ADR 0215): wordcount-win 1,033 → 2,267 ms, twosum 525 → 992. Its ledger had said only "the check's sweep notes it".

## The profile

`gen -cpuprofile` on wordcount-win, with growth and without (`ORO_PLANTS=ir.PlantMapGrowNone`: 2,000 → 612 ms, so growth
is all of it). Inside `afterRung`, line by line:

| | with growth | without |
|---|---|---|
| `RealizeOps`, the term inlined | 0.45 s | 0.09 s |
| `Decide` after it | 0.37 s | 0.05 s |
| `Decide` after the words on ι's image | 0.36 s | 0.04 s |
| `CheckCallSets` | 0.20 s | 0.02 s |

and `factor`'s kept definitions decide it again (ADR 0214). The growth's term is `lang.maps_grow`: a loop over the old
slots holding, at each, the key's hash (a loop) and the free slot's probe (a loop), and a fresh table, which takes the
storage-and-ι loop around once more. Every decision after ι analyses that nest to its fixpoint again.

What failed first: three experiments read nothing. `ORO_PLANTS=PlantMapGrowNone` switched no fault: the registry names a
fault by its package, `ir.PlantMapGrowNone`, and skips a name it does not know without a word. The bisection by file
(base 1,058 ms; the targets' change alone 650, a map starting at 16 slots; ir's maps and outline 2,241) found it, and the
fault, named right, confirmed it.

## The algebra

Growth and the drop glues are storage operations: the release pass places them after the program was decided, and under
the abstraction d each is the identity (ADR 0215: the rehash is d's identity; a drop ends a lifetime). So inlined they give
the decision no fact, and cost it their loops' fixpoints in every decision after, every round and every kept definition.
A procedure's summary is its Hoare triple (ADR 0113, a kept definition is one): the term decided once under its parameters'
sets (`stagedRealization`, the theory checked once, ADR 0035) is all a site needs, and a call is that summary. The double
word's instances are built so already (`ir/doubletheory.go`).

The rule: **a storage operation whose term iterates is a function of the program, built and decided once a target, and
called**: `map-grow`, `maps-grow`, `release-keys`, `release-strings`. The loop-free ones (alloc, release, reuse) are
inlined, which costs the decision nothing. On LLVM the call is the host's to inline: clang decides that at run time's cost.

## What was built

- `ir/realize.go`: `inlinePlan` calls `termCallee` for an iterating storage operation, which stages the term as its
  module's entry point, decides its claims under its parameters' sets, takes it through `afterRung` and registers it as a
  program function, `term.lang.maps_grow` and the like, defined once in the module (`llvm.Callees`).
- Its count: each such function's legality counted once a program, at the first entry that calls it, as a kept
  definition's is (`eval/compile.go`'s `finish`). wordcount-win and twosum count 25 of 28 and 19 of 20 loops, as before.
- `ir/verify.go`, W7: a growth called as its function consumes its table, as its inlined term's stores did. Without that,
  `PlantUpsertAcross` compiled and printed a wrong answer where W7 had refused it: the rule had been the term's, not the
  operation's. `PlantGrowNotConsumed` is the fault; `TestAReadAndItsInsertAreOneProbe` requires the wrong answer under both
  faults and W7's refusal under the first alone.
- `PlantStorageInlined` inlines the terms as before; cmd/gen's `TestAStorageTermIsDecidedOnce` requires the module to define
  the growth's and the drop's functions once and call them, and none under the fault.
- `ir/typing.go`: the verifier's buffers read a growth's function as the growth (`storageOp`).

What the first full check found: `storageOp` read a map the compiling process filled when it built each function, so the
check's `ir` step, which verifies each program read back from its text in another process (ADR 0038, the text the printers'
whole input), saw `term.lang.maps-grow` as an unknown call and refused three programs by W7 (a store into the grown table,
"not a live buffer"). The operation is now read off the name and the target alone: `term.D` with D the target's realization
of an iterating storage operation. Two tests read the old shape: `TestAMapsKeysAreReleasedWithIt` counted frees in the entry,
where the drop glue's are now its function's, so the drop's call counts as its frees; and the grow test's outlining fault
met no growth block, a growth being a call, so it is witnessed with the terms inlined (`PlantStorageInlined`), where the
rule still guards.

## Measured

Compile, serially, best of three, each `gen` in its own tree:

| program on windows | before | after |
|---|---|---|
| twosum | 967 ms | 597 ms (0.62×) |
| words | 7,676 | 3,054 (0.40×) |
| wordcount-win | 2,087 | 1,203 (0.58×) |
| generic-win | 2,324 | 1,848 (0.80×) |
| collatz | 1,298 | 561 (0.43×) |

wordcount-win was 835 ms at G4's first commit and 612 ms with growth off: what is left is staging and deciding the two
functions once per compile, a process's cost.

Run time, three interleaved runs each of the two harnesses on a quiet machine: G4's generated 1.53–1.69 ms before and
1.59–1.65 after, G3's tally 2.44–2.66 and 2.51–2.61, unchanged within the runs' spread.

## Paid and bought

- **Compile time**: the five map programs on windows 0.40–0.80× (above); every other program unchanged (no storage term
  that iterates).
- **Run time**: unchanged within noise on G3 and G4.
- **Code size**: the growth's and the drop's bodies once a module, where each site inlined them: gen_wordcount.ll and
  gen_generic_native.ll regenerated; six emissions changed on windows, the five map programs' and G3/G4's, accepted.
- **Proofs**: per program, each such function counted once where it was counted at each site: operations 15,633 of 15,635
  unchanged, loops 2,461 of 2,787 → **2,458 of 2,784**, three proven loops fewer, a second site's in a program.
- **Refusals changed**: none.
- **Compiler lines**: `ir/realize.go` +95, `ir/verify.go` +10, `eval/compile.go` +11, `ir/typing.go` 1; tests 50.
- **Rule made less general**: none; W7's consumption by growth, which the inlined term gave implicitly, is now a rule of its
  own with its fault.

## Not built

- Every term realization that iterates kept (`ascii_of`, `cat`, `render`, …): a site gains facts from those (a result's
  length), so each would need its `ensure` first; and a term's function specialized to its constant arguments (s here).
- The fault registry's silence at an unknown name: `ORO_PLANTS` with a misspelt fault ran as if none were planted. A name
  none registered should stop the compile (to the plan).
