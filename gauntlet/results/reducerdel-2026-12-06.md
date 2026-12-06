# The reducer deleted, step by step (assessment-2026-12-06 §5 item 4)

Date: 2026-12-06. Step 5's exit: the old reducer (`core.Normalize`, `Env`) and the layers that only it fed deleted, each step
leaving the compiler that ships unchanged (emission byte-identical, the check whole).

## Who called the reducer, at the start

Outside tests: the theories' instances by the reducer (`emit.NatFunc`, `LimbFunc`, `DoubleFunc`, behind `ir.NatByEvaluator`,
`LimbByEvaluator`, `ORO_THEORYREDUCER`), the realizations by the reducer (`ir.RealizeByEvaluator`, `ORO_REALREDUCER`), the old
pipeline (`ir.Entry`, the printers' `FromResidual`, `emit.Refine`, `emit.CheckSignatures`, `ir.DecideMarks`), `ir/keep.go`'s
kept definitions, and `gauntlet/factoring`'s measurements. In tests: the old checker's internal tests (retiring with it), the
halves of `hazard`, `variadiccall` and `outcell_ir` that load a program without its target, `usage_agree`.

## Step 4a: the theories and the realizations by the evaluator alone

Each instance, K(ℕ\*)'s, the fixed limbs' and the double word's, and each realization's term, is staged by the evaluator only
(`ir.StageEntry`); where none is linked it is refused saying so. Deleted: the three else-branches and the realization's, the
switches and their environment variables, `PlantTheoryByReducer`, `PlantRealizationByReducer`, and in `emit` the reducer's
instances (`LimbFunc`, `NatFunc`, `DoubleFunc` and their helpers, `loadNatLib`, `loadLimbLib`).

What the reducer's instances had witnessed, moved first:
- **The theories checked once, on every target they serve** (ADR 0035, 0099, 0101): `eval`'s
  `TestTheTheoriesAreCheckedOnceOnTheirTargets` stages every K(ℕ\*) operation a plan calls on windows and windows32, and every
  fixed-limb operation at 54, 201, 1301 and 4096 bits on Go, JavaScript, the JVM and windows, through the same staging a
  program's call uses (`ir.NatCallee`, the new `ir.LimbInstance`, `ir.NatCalled`, `emit.LimbFns`); its faults, the two-digit
  lemma on ℤ's operations (windows32's `div` undecided) and a short division with no divisor's `where`
  (`emit.PlantLimbDivisorUnstated`, new: the old test had edited the library's table). Replaces ir's
  `TestTheLibraryIsDecidedOnEveryTargetItServes` and emit's `TestTheNumeralsOfAnyLengthCheckAsATheory`,
  `TestTheLimbLibraryChecksAsATheory`, `TestALimbDivisorNeedsItsPrecondition`.
- **A double word instance at a constant owes its set** (dspec-2026-12-03): `TestADoubleWordInstanceAtAConstantOwesItsSetStaged`,
  through `ir.DoubleInstance`, its fault `PlantDoubleConstUnowed` as before.
- The comparisons of the evaluator's instances with the reducer's (`TestATheoryInstanceIsStagedByTheEvaluator`'s second side,
  `TestTheLimbsInstancesByTheEvaluator`'s counts) lose their other side: what they compared against is gone, and the counts are
  asked whole now (every operation bounded).

## What step 4a found

- **`ir`'s tests staged theories in-process**, where no evaluator is linked (it imports `ir`): twenty failed once the reducer's
  branch was gone. An external test file in `ir`'s directory (`ir/evallink_test.go`, `package ir_test`) imports `eval`, and is
  linked into the one test binary, so `eval`'s init registers its staging for the internal tests too; and the same in each
  printer's package (`ir/golang`, `ir/llvm`, `ir/js`, `ir/java`, `ir/plan`), whose tests stage realizations.
- **`modw` owed r < w**: x mod w from |x|'s remainder r is w − r where x < 0, in its result's set 0..2^63−2 only under r < w,
  which its header did not state. The reducer's instance had not decided its result's set; the evaluator's refused it. The
  header states it now (`emit/doublefunc.go`, `PlantModwUnstated`, `TestModwOwesItsRemainderBelowW`); no program instances
  `modw` yet, so no emission moves.
- **Faults re-pointed to where the shipping compiler keeps the rule**: `TestATermsHostWhereIsDecided` (V's submonoid on the IR,
  `PlantTableRulesOpaque`, where it was the old layer's `PlantCatValid` and the deleted branch's `PlantTermWhereUnchecked`),
  `TestAGoalDisequalityIsItsAtom` (`presburger.PlantDisequalityOpaque`, where it was the old layer's `PlantNeGoalUnmatched`).
- **Retired**: `ir`'s `TestTheEntailmentMemoChangesNoAnswer`, of the old refinement layer's memo, which nothing on the shipping
  path asks any more (0 hits).

## Paid and bought

- Lines: 619 deleted, 340 added, the result document included (the tests moved, the instance's staging lifted into
  `stagedLibrary`, the evaluator linked into six test packages).
- Emission byte-identical on every program and target; proofs (15,533 of 15,535; 2,564 of 2,885) and refusals unchanged.
- Compile time: the theories and realizations were staged by the evaluator by default already, so none moves.

## Step 4c: the old checker's internal tests retired, their programs asked of the compiler that ships

The internal tests of `emit` that drove the old refinement layer (`refineWith`, `refineOn`, `normGo`, the reducer's `tg.Env` and
`core.Normalize`) are deleted, 28 files whole and the old halves of nine more; what each asked of a program is asked of the
compiler that ships (`emit/refine_staged_test.go`, `verdicts`), its host primitives written as the program's definitions with
the same `where`, its parameters given sets. What each asked of a target's data alone stays (`emit/targetrel_test.go`, and the
kept tests of `table`, `multiwhere`, `portable`, `fact`, `golang`, `tally_regress`). Of the programs:
- **the same verdict**: a `where` on a definition of two results and an obligation after one; a scanner's monotone result; both
  halves of ⌊x/2⌋ and a let's equation (the decode's precondition); a loop from a known natural; a clamp used twice and of an
  opaque value; a bound inductive with a doubling step; a clamp into a table branch by branch and under arithmetic; Bloch's
  midpoint strict and loose; a square at least its root; a stored bound of every read, a component's of its residue class, a
  store of unknown residue; `hazard`'s ten obligations; a program loaded without its target refused (the cell call unbound, the
  variadic's argument no table); a concrete type where an interface is wanted, by a declared edge and refused without it.
- **not a program J writes**: two buffers swapped at each step (a place is a name, ADR 0205); `table_test`'s linearity of
  `store` on the core's threaded buffer (J's places are named, and a handed-on buffer is not writable by its old name).
- **lang's facts** (`fact_test`'s, the old layer's axioms, each deleted by its test) have no site on the compiler that ships:
  each is a law of its operation in the prover, and its fault is the prover's; their admission test (`readFacts`) stays until
  the layer is deleted (step 4b). Their faults (`PlantNoLocalInstances`, `PlantSquareOpaque`) join emitstaged's census.

## What step 4c found

- **A compile that did not end** (the power's cap): `powIV`'s end past 2^(2²⁰) bits compared bits·k in int64, which wraps for
  an exponent past 2⁶³ / bits; at `x ^ y` with both in 0..2^62, 63·2⁶² wrapped under the cap and `big.Int.Exp(2⁶², 2⁶²)` ran
  until the machine's memory was gone (15 GB asked). The product is exact now (`ir.powBits`), and so in `trip.go`'s geometric
  bound, which had the same product; `TestAPowersEndPastTheCapIsInfinite`. Found writing `fact_test`'s xor as `^`, J's power.
- **A bit operation is a term of its operands**: the prover read each `x | y` and `x ⊕ y` as a value of its own, so a guard
  `(x | y) < 16` said nothing of the index `a[x | y]`, a second value of one term (the IR shares none, by design); the old layer
  had proven it. Now each is a term of the logic keyed by its operands, commutative, with its laws on ℕ, a + b = (a | b) + (a & b)
  and a ⊕ b = (a | b) − (a & b) with 0 ≤ a & b ≤ min(a, b), so a | b ∈ [max(a, b), a + b] and a ⊕ b ∈ [0, a + b]
  (`TestABitOperationIsATermOfItsOperands`, `PlantBitTermsApart`: four correct programs refused, two wrong ones refused).
- **A loop's count read through its join**: `nw = loop n = 0, i = 0 { i >= len(a) -> n; … again(n + 1, i + 1) }` then
  `if nw >= 1 { a[0] }` was refused; nw = len(a) by the invariant n = i and the exit's i ≥ len(a), but the condition nw ≥ 1
  touches nothing the goal 0 < len(a) is of, so the query never took it, nor the join that relates nw to len(a), and the
  invariant search's slice (what the claim's operands are made of) never searched the loop. A condition on a claim's way is
  now taken by the query's pass that takes joins, and is in the slice, whatever it touches
  (`TestALoopsCountIsReadThroughItsJoin`, `PlantConditionByTouch`). The old layer's own test of it refused a count of two a step
  at `a[0]`, which is safe (nw = 2·len(a) ≥ 1 gives len(a) ≥ 1); its summary nw ≤ len(a) was weaker than the program, and the
  program that steps past the table is `a[nw − 1]`, refused.

## Paid and bought (step 4c)

- Lines: 4,444 deleted, 426 added in Go, the tests moved and the three rules with their tests and faults included; in the compiler
  `ir/prove.go` +32 −3, `ir/invariant.go` +13, `ir/endpoint.go` +7, `ir/pow.go` and `ir/trip.go` one line each.
- Emission byte-identical on every program and target; proofs (15,533 of 15,535 operations; 2,564 of 2,885 loops) and
  refusals unchanged: no program of the corpus met the three. What they buy is the programs above, accepted where they were
  refused (six), and a compile that ends where it ran out of memory (one).
- Compile time: `gen` at 28eaa1ed against the change, serially and warm, five runs each after one discarded: freq on Go 2.555 →
  2.548 s, tokenize 0.292 → 0.291, wc on windows 1.190 → 1.194, jsonfmt on the JVM 0.286 → 0.284, the merge 0.176 → 0.176, words
  0.328 → 0.330: 0.99–1.01×. The check's note of 1.43× the baseline was its own load (the steps run at once), not judged.
- A fault's witness made relative: `PlantSchemaTableUnseen`'s one witness, the dialog's path at CreateFileA, is proven by the
  condition's rule too now, so it is planted under `PlantConditionByTouch` (`TestABufferHoldingACStringIsOne`): either rule
  proves the path alone.
- Owed: a correct program refused, found looking for a second witness: `p = case dialogs.pick_open('none) { 'some(q) -> q;
  'none -> array { 65, 0 } }` then `CreateFileA(p, …)` owes ∃ i : p(i) == 0, which holds on each arm (the host's `ensure`, the
  literal's 0) and is not decided of their join.

## Step 4b: the old pipeline deleted, and what nothing that ships reaches

The old pipeline's entry points are deleted: `ir.Entry` and its `entry`, `ir.DecideMarks`, each printer's `FromResidual`,
`ir.Keep` and the kept-definition builder, `emit.Refine`, `emit.CheckSignatures` and the old type checker (`Check`,
`CheckAgainstSig`), the old linearity check (`CheckLinear`), `ir.Lower` of a residual, and `gauntlet/factoring` (a
build-ignored measurement of the reducer's normal forms, its findings in factoring-2026-11-11). The printers' tests moved
first: Go's, the JVM's and JavaScript's `print` compile by the evaluator (an external test file each, since `eval` imports
the printers), the LLVM tests that compile a program in an external file too (`ir/llvm/llvm_compile_test.go`), the entry with
the functions it calls, kept as functions as `gen` writes the module.

Then what nothing reaches, by two instruments: a declaration no non-test file names (a sweep, round by round, to a fixed
point, the plants' registry regenerated each round and read as no reference), and a function or method no shipping binary
holds (every `cmd` and every build-ignored script the check runs, 14 binaries built with inlining off, their symbols by
`go tool nm`: 505 functions and methods held by none). What only tests read was judged one by one: kept where it is test
API (`LoadTarget`, `NatCallee`, `DoubleInstance`, `LimbInstance`, `FieldLayout`, `Func.Origin`, …), deleted with its test where
it tested the old route alone.

## What step 4b found

- **A spread anywhere was read as its table**: `go.text(s...)`, a spread at a call that takes no list, compiled as
  `go.text(s)`. The rule (spec/variadic.md §3, ADR 0046: `xs...` stands only as a variadic call's list) was the old loader's
  (`core.variadicCalls`), which the evaluator never ran; its test read the loader's verdict (`tg.LoadProgram`), not the
  compiler's. The evaluator refuses it now where a call leaves a spread untaken, and a spread beside other list arguments
  (`TestASpreadStandsOnlyAsAVariadicsList`, `eval.PlantSpreadAnywhere`). Of the old loader's other checks the evaluator holds
  each in its own words: a spec computed and in an invariant (ADR 0200), a segment a host writes (ADR 0132), a pure arrow's
  argument (ADR 0178), addresses (ADR 0084).
- **Tests that could not fail**: `ir.LastKept()` was empty since `ir.Keep` had no caller, so five `cmd/build` assertions
  `!LastKept()[f]` held of anything; `ir.KeepThreshold`, set by five tests to keep every definition, was read by nothing (the
  evaluator keeps by outlining after IR_P, `ir/outline.go`). The threshold is now the evaluator's own dial, `eval.OutlineAt`
  (default 8, unchanged), which those five tests set to 1; the `LastKept` assertions are deleted, and the one test made of
  nothing else (`TestAKeptFunctionReadsItsTablesAtItsWidths`). `setclaim`'s planted block searched the error for its whole
  alternation, `|` included, which no message holds.
- **Faults whose rule was gone**: 16 planted faults read by tests alone once their rules were cut (the old route's), and two
  before it, `ir.PlantDeadArmAsks` (its rule removed at a6dc5b9c, the switch left) and `ir.PlantConstantClaimUndecided`
  (declared, read by nothing). Each test that planted one beside the evaluator's own fault keeps the evaluator's; a fault
  alone is deleted with its check, said where. The faults: emit 244 → 88, ir 349 → 314, eval 95 → 96 (the spread's).
- **Messages the old loader said better**, said now: `fmt.Println(bs..., n)` was "a choice gives eval.word" (the evaluator's
  own type's name), and is the spread's rule; `(n, e) = fmt.Sscan(s, out Int)`, three values bound to two names, was "a
  function of 2 argument(s) is given 3", and is a pattern's, "a pattern of 2 name(s) takes apart a value of 3 components": a
  product is λk. k x₁ … xₙ, so a pattern at another arity is its eliminator at the wrong one (`eval.PlantPatternArityUnsaid`).

## Paid and bought (step 4b)

- Lines: the compiler 24,110 deleted and 140 added (emit 35,902 → 16,363 lines, ir 54,556 → 50,494), the tests 1,377 deleted
  and 450 added; 26 files deleted. The refinement layer's procedures (`farkas`, the content facts, `monotone`), the old type
  checker and its linearity, the residual's marks and their discharge, and `ir/lower.go`'s residual lowering are gone; what of
  `emit` stays is the target loader, its declarations' checks, the theories' sources and the layouts.
- Emission: unchanged (the check's emission step), proofs and refusals unchanged but the spread's (no corpus program spreads
  outside a variadic). `gen` 14,340,608 → 14,302,208 bytes: the linker had dropped the dead code already, so compile time does
  not move; what is bought is a compiler that is what runs.

## Step 4d: core's reducer deleted

With nothing outside `core` calling it, the β/δ reducer (`core.Normalize`, its `normalize`, `Load` and `LoadWith` of a
program for it, the residual's helpers) and every pass that only it fed (the old loader's `lower`: the state translation into
the threaded core, the records erased by the lens laws, the cells and slots of kept λs, the variadic rewrite, the specs' and
segments' checks the evaluator holds in its own words) are deleted. By the same reachability pass, run on `core`: 541
functions and methods in no shipping binary, of which the trees' 59 methods in `abs.go` are interface markers the linker drops
and were kept; the other 482 cut at once, and none was needed back by the compiler. Restored for the tests, as test API: the
readers (`ReadTerm`, `ParseTerm`, `ReadAll`, `ReadTarget`), the faults' switches (`PlantNames`, `SetPlant`), `Dec.Double`.
Kept whole: `core/usage.go`, 𝒰 on core terms (spec/abstract.md's usage homomorphism, ADR 0043's relevance), reached by no
shipping path since the evaluator decides relevance by its own walk, and tested on its own; whether the evaluator's relevance
is 𝒰's is owed. The reducer's own tests went with it: 198 test functions, 14 files whole.

- **The inventory read its words from the reducer's switches** (`emit/inventory_test.go`): with the reducer gone it lost
  `abandon`, `inf` and `sup`, which the evaluator interprets as before. Its tables now read Σ_L itself
  (`core.LanguageSignature`, ADR 0160), the names the language interprets, and that showed three words the document had never
  listed: `^` (ADR 0185), `÷` (ADR 0188) and `round` (ADR 0086), now rows of docs/spec/inventory.md (211 → 214 words).

## Paid and bought (step 4d)

- Lines: `core` 35,140 → 19,184 (16,278 deleted, 474 added, the restored functions moved), its tests 4,424 deleted; the faults
  228 → 76.
- With 4b: 46,707 lines deleted and 1,287 added over 185 files; the compiler that ships is what the repository holds.
- Emission, proofs and refusals: the full check (2026-12-06, after the machine's owner gave it back) passes every step,
  emission byte-identical on every program and target, 15,533 of 15,535 operations and 2,564 of 2,885 loops; refusals unchanged
  but the spread's (4b). Compile time 0.99–1.01× serially on eight programs (rows-2026-12-06's table, the same build).

## After: 𝒰 the evaluator's oracle (hamza, 2026-12-06: "sure I agree to the recommendation")

`core/usage.go`, kept whole at 4d, is now what the evaluator's relevance check is held to: eval's
`TestTheEvaluatorsRelevanceIsUsages` compares, on 1,149 parameters of 190 programs, 𝒰 on the trees with the evaluator's walk
(`everyPath`, without the dead arms staging adds). The law: where 𝒰 says a parameter is used on every path, so does the walk
(none differ); where the parameter is not handed bare to a definition, the walk says no more than 𝒰 (none differ); the 19 that
differ are all handed on, where 𝒰 reads the callee's use and the evaluator checks the callee's own binder when the value
arrives. `eval.PlantEveryPathOneArm` (one arm's use counted as every path's) is seen by it.

