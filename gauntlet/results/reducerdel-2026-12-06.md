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
