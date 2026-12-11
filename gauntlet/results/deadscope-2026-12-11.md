# The IR's `build` and `build-map`, written by no compile, deleted, 2026-12-11

Found reading `PlantScopeNoJoin`, one of the owed faults ([owedsweep](owedsweep-2026-12-10.md)): its rule, a scope's value
read as a join of the rung, guards `isScope`, true of a `build` or `build-map` statement. Its witness program, a product past the
word computed beside a buffer (TestAScopesValueIsAJoinOfTheRung), compiles to IR with no scope in it: the buffer is `new` and
`set` in straight-line code, the evaluator's (spec/eval.md §7, ADR 0205).

## What was measured

- **The evaluator writes neither operation.** Of the IR's operations, every one but these two is named by `eval/`; `OBuild`
  and `OBuildMap` were created only by `ir/read.go` (the IR's text) and by `ir/maps.go`, which turned a `build-map` into a
  `build`.
- **No compile's IR holds one.** `gen -ir` over the 744 emitted programs of `gauntlet/check/outcomes.txt`, every target: 742
  IR texts written, none with `(build` or `(build-map`. The census of the operations they hold:
  yield 388, const 388, call 335, add 316, … restrict 3, ne 3; absent: `build`, `build-map`, and `map`, `the`, `require`,
  `round`, `quo`, `pow`, `neg`, `copy-map`, which the evaluator writes and the passes consume before IR_P.
- **Three tests wrote one by hand**: W7's planted linearity faults, linearity across iterations, and a host's write in a
  branch's arm (p8-2026-11-15). The operations were the old lowering's, from the core term `build` (ADR 0031), which the
  evaluator's places replaced.

## What was done

The two operations deleted from the IR (`ir/ir.go`), and with them every branch that read them: the four printers' scope
(`build`, `body`, `buildBody`), the interval analysis's two, the double analysis's, the typing's, the representations'
(`big`, `exact`, `pairs`, `ztable`, `words`, `final`), the storage pass's, the written-prefix theorem's `build` case, the
map realization's two rewrites of `build-map`, and the verifier's arity and region rules. Then what only a scope reached:
- **the release of a dead build** (gauntlet-2026-11-16): `ownOf`, `deadBuild`, `allocOf`, `checkDeadBuildRelease` (W11's
  re-derivation), and W12's tokens of a dead build's region (`deadRegion` and its two cases). A buffer is `new`'s, its death
  the table's (ADR 0096);
- **`hostWrites`**, the elements hosts write in a scope's region, now called only by itself; `hostWritesTo`, `new`'s, is the
  rule, and `PlantWritesNoBranch` moved into it (a walk without a branch's arms), its test rewritten with `new` and `freeze`;
- **`PlantScopeNoJoin`** with `isScope`, a rule over a statement no compile writes.

The three tests rewritten in the evaluator's form, `new`, `set`, `freeze`: each planted fault still found by its rule (W7, W7,
W2, W7, W3, W10; the elements [0, 255] and, under the fault, [0, 0]). The build-specific W2 case, the scope's result used
inside it, became the frozen table used inside the loop that makes it. `ir.md` §2's table gains `new`, `new-map`, `freeze`
and `copy-map`, which it never listed, and loses the two; the grammar, the region rules and W11 with them. The backend
experiment's prototype printer (backend-2026-10-26) loses its two cases, so it compiles against the IR it reads.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none changed: no compile wrote the operations, emission byte-identical (the full check) |
| compiler lines | ir −762 +121 across 38 files (tests −76 +57 of them) |
| proofs, refusals | none changed |
| faults | `PlantScopeNoJoin` deleted with its rule (owed list 11 → 10, with ClaimResultUndemanded witnessed, 9); `PlantWritesNoBranch` moved where its law is decided |
| spec | ir.md: the operation table true again (four rows added, two removed) |

## Not done

- **`tabulate`**: written by the evaluator (80 of the corpus's IR), kept.
- **The core term `build`** (`core/desugar.go`, `eval/syn.go`'s `Build`): the language's buffer scope, which the evaluator reads
  into places; it is a construct of the language, not of the IR, and stays.

## The lesson

A fault's census reads code; an operation's census reads the evaluator's image. A rule over an operation no compile writes
is read by shipping code, decides nothing, and no witness can exist for it: the reader test passed `isScope` as it passed
`Apart` (owedsweep's SegmentsOverlap). The IR's operations are the evaluator's codomain, and what lies outside it is dead.
