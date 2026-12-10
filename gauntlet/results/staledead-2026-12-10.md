# The stale and the dead: plan item 1, 2026-12-10

**What it was.** The plan's first item (oldway-2026-12-10, items H and E): what describes deleted machinery made true, and
what no compile reaches deleted.

## How the dead was found: by the linker, not by reading

A name's uses counted by identifier find candidates and miss a path whose only caller is itself dead. Reachability is what
the linker computes.
- **Built:** every shipping command (`build`, `gen`, `oro`, `intervals`, `portable`, `check`, `plants`) with inlining off
  (`-gcflags=all=-l`, so a used function keeps its symbol).
- **Compared:** the compiler's functions the linker kept (`go tool nm`) against every function its non-test Go declares
  (scratch tools: deadnames, declfns).
- **Result:** 3,182 declared, 114 in no binary. Most are deliberate:
  - test hooks: `LoadTarget`, `ReadTerm`, `SetPlant`, the instance hooks;
  - `core/usage.go`, the evaluator's oracle by decision (hamza, 2026-12-06);
  - marker methods, never called, the trees' sorts enforced by Go's types (`tailSort`, `exprSort`);
  - generic functions, whose symbols carry type arguments (`combineMap`, `copyMap`, `freshGeneration`).
- **Two false positives, caught by the build:** `freshGeneration` is generic, and `termOfText` serves the tests' `ParseTerm`.
  Both were restored.

## Deleted

| what | why it was dead |
|---|---|
| `emit/fact.go`, `emit/lang-facts.oro` (embedded), `emit/fact_test.go` | `lang`'s facts for "the theory the refinement layer decides", a layer deleted at step 5; no compile read them |
| `emit/arrays.go` | the old layer's preparation of the array property fragment (now `ir/prove.go`'s Theorem A), reduced to a type nothing used, and a copy of presburger's `PlantSkolemShared` |
| `core/recerase.go` | the record erasure on the reducer's residual, reduced to a type nothing used, and `PlantHeaderUnshaped`, a fault of deleted code |
| `emit/handed.go` | a type nothing used |
| `ir.Legal`, `ir.StripBlockArgs`, `stagedRealization`, `cacheMu`, `presburger.KInt64`, `core`'s `column`, `emit`'s `elemVar` and `rangeSet` | in no binary and no test |
| the old checker's state in `emit/check.go` (its walk's fields and `productTails`) | only its relation, `agree`, is used, by `Target.Agrees` |

## Made true

- **CLAUDE.md's "The language today."** Effects are evaluated in program order, not "a side condition on β". A record is held
  as its leaves, not "erased by the reducer". Sorts are the evaluator's, and every flow is checked by the verifier, not "the
  type checker on the residual". An obligation is a `require` decided on the IR, by its intervals and the claims' prover, not
  "the refinement layer's Fourier–Motzkin". Facts are derived on the IR. The core terms are said to be D's image, which the
  evaluator reads until plan item 2.
- **core/reduce.go's header**, which opened "Reduction per core-0 §3", now says what the file is: a program as the loader gives
  it, resolved on core terms, the front end's half item 2 moves.
- **emit/check.go's header**, "the type checker… runs on the residual", now says what is left: the sort relation W5 and the hand
  check read.
- **cmd/check/keys.go** named `ORO_REALREDUCER`, an old reducer's switch, as its example of a salting variable; now
  `ORO_NOCACHE`.
- **docs/spec/inventory.md**: `when`, `lemma` and `forall` were known only by the facts path, so 214 → 211 words. `lemma` stays
  J's reserved word (core/jspell.go) and is refused in a target file as an unknown form; the logic's ∀ is unchanged.

## Found, for its place in the plan

- **cmd/gen's `TestATableOfProductsOwesItsElements`** names a planted fault per case in a field its loop never reads: the loop
  that flipped them was removed. `PlantHeaderUnshaped` went with its code. The others in that table (`PlantPayloadElementsUnowed`
  among them) are witnessed nowhere by that test, and each must be witnessed somewhere or flipped there again. Checked at item
  1's close below.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none changed (emission byte-identical, the check's) |
| compiler lines | about 500 deleted, of Go and embedded J |
| planted faults | core 82 → 81, emit 94 → 93: two faults of deleted code |
