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
