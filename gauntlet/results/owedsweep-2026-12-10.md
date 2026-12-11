# The owed faults, swept and read by what each observes, 2026-12-10

The plan's item 1, after [readers](readers-2026-12-10.md) and [compileonce](compileonce-2026-12-10.md): the census's 56 faults
owed a witness. The owed list is 32 now, and what took it there is three findings about the census itself as much as about
the faults.

## The sweep: each fault over the compiles that reach its code

`cmd/gen` built with coverage over every compiler package, run on each of the 1,103 source × target pairs of
`gauntlet/check/outcomes.txt` (the instance store off, `-checked` as the baseline compiles), each compile's coverage kept
apart. Then each owed fault, switched on alone, was compiled again over the compiles whose coverage reaches one of its sites
(a site written as a `case` condition read by its clause's body, Go counting no block for the condition), and compared with the
baseline: outcome and emitted text. 16 changed a compile and have a corpus witness (TestEachFaultChangesItsCorpusWitness, 18
entries, `-checked` where the baseline has it; committed with compileonce). 39 changed none, SrcUnguarded was reached by none.

## The census's own error: a fault named without its package was switched on by nothing

A reached fault that changes no compile has two readings: its rule never fires on the corpus, or it fires and something
downstream implies its conclusion. Reading the first such, SumComponentWhole, its comment's program was refused under the
fault, and yet the census had its named test passing with it on. The census's run had named it `PlantSumComponentWhole`;
the registry's name is `eval.PlantSumComponentWhole`, and `PlantsFromEnv` skipped a name it did not have. So "passes with
it on" was measured with no fault on. Every owed fault with a test still standing, 25, was run again by its qualified name:
**five fail** (PathSpelled, SpecInInvariant, SumComponentWhole, TablesUnwritten, UConstantSupply), each passing without its
fault, so each was witnessed all along; they join the witnesses table. Twenty pass, their reasons now verified as stated.

**The names are a subset of the registry.** `PlantsFromEnv` now refuses a name this process does not register and a value
of the other kind, by panic, not skipping (TestAnUnknownPlantIsRefused; planted, `PlantUnknownPlantSkipped`). A run told to
switch on a fault it cannot switch is no run under it. The lesson is the harness's: a switch that ignores what it does not
know made a measurement of nothing read as a measurement.

## One law stated twice: an insert adds at most one key

InsertUnbounded's fault removed the upper end of `insert`'s declared postcondition, len(m) ≤ len(m′) ≤ len(m) + 1, and
changed nothing: one insert's `assert len(m) <= 1` and a loop's invariant `len(m) <= i` both proved without it. The prover
states the law itself, for the IR's `OInsert` (ir/prove.go), as Presburger formulas with no fault; the declaration's copy was
read by the evaluator and decided nothing the prover's did not. One law, one statement, where it is decided: the
declaration's copy is deleted, and the fault moved to the prover's rule, where both programs are refused under it
(TestAnInsertAddsAtMostOneKey).

## Two witnessed directly

- **CallbackCdecl**: a callback is called at its claim's convention, WNDPROC's `stdcall`, which on i686 the callee pops. x86_64
  has one convention, so no compile of the default sweep can see it; the witness reads the window procedure's definition on
  windows32, `x86_stdcallcc` unplanted and not under the fault (TestACallbackIsAtItsClaimsConventionOnI686).
- **SrcUnguarded**: a refusal names a statement it was given no term for by its operation (the book's finding 40, a crash in
  the compiler's own message). No compile reaches such a statement; the witness is `srcOf` itself
  (TestASrcOfAnAbsentTermIsItsOperation).

## Then, fault by fault from their comments' programs

- **TryCommaReversed**: `try p = e, q = f { b }` is nested in order, so f reads what p binds; nested last-first, `half(a)`
  meets a unbound (TestTryWithSeveralBindsIsNested, the deleted test written again).
- **NeverIsTop**: what follows a statement that never completes is unreachable. Its first three programs could not show it:
  staging never stages what follows a call into ∅, and W3 removes what follows a loop with no exit, so the facts `never`
  gives were read by nothing there. A loop whose one exit its own facts make infeasible, `else -> i` with i >= 0 throughout,
  is known never to yield by the intervals alone, and under the fault k · 10¹² leaves the word, held in ℤ on Go
  (TestALoopWhoseExitsAreInfeasibleNeverYields).
- **ResultEndsDropped**: a second statement of one claim. The reader conjoined a result's range into `Ensures`
  (`ResultRange`), and the evaluator decides the result against its declared set itself: `fn h(n ∈ 0..2^41) (0..2^80)
  { n * n }` was refused in the same words with the reader's conjunct cut to its lower end. **Removed**, the conjunct and
  `ResultRange` (`Stated` is `Ensures`): the corpus byte-identical with its counts, a false claim past the word and one inside
  it refused, a true one a caller indexes by proven. The fault now switches `rangeClaim`'s other use, an arrow's codomain,
  and is witnessed there: `g ∈ fn(x ∈ 0..9) (0..2^80) pure` given a λ answering 5·2⁷⁸ is refused, and accepted under it
  (TestAnArrowsCodomainPastTheWordIsOwed).
- **MapLengthNoUse**: a map's length is a use (W7), an insert of a new key changing it. The evaluator never writes a read of
  the version an insert consumed, P3 refusing it first, so the verifier's rule, an independent check of what the evaluator
  writes, is witnessed on IR text: a map's length after one insert, mutated to read the consumed version
  (TestAMapsLengthAfterItsInsertIsAUse).

## The faults that only weaken, all switched on at once

A fault that only weakens makes a correct program refused, never a wrong one accepted, so its rule is analysis that some
program needs or none does; CLAUDE.md's rule is that the analysis grows only for a refusal a program names. Fourteen such
faults were switched on together in the code (`= true`, which reaches the test binaries `ORO_PLANTS` does not), and a full
check run: emission byte-identical, and the failures named their witnesses, each then confirmed alone, passing without its
fault and failing with it:
- **CallbackTableUnfixed**: SplitSeq's and `bytes.Lines`' yield, the `seq` acceptance program
  (TestACallbacksTableIsABoundary);
- **NoLenBound**: chapter 13's `promised` (TestATablesElementIsAWord);
- **BoundaryClassFree**: an export's `Array(Int)` a table of big integers inside, chapters 14 and 18, the tour's prefix sums
  (TestAResultTablesFaults).

Eleven changed nothing anywhere: not the corpus, a test, the book, an acceptance program or the eval step. They sort by
whether another statement of the law, or the reason its path is unreachable, is known:
- **deleted, a second statement**: ClaimsFieldName and ClaimAliasUnresolved, the front end resolving a claim's `p.t` and an
  import's set, which the evaluator resolves itself; InPlaceNoLength, a write-borrow's handed-back length, which the prover
  equates for a call writing in place;
- **deleted, unreachable**: KeptCallSink, a kept parameter as a sink, KeptNumeralAsTable and MapResultKept, a kept
  definition's numeral or map result: a definition is kept only for calls whose values are the word's (ADR 0214), so none is.
  With them `resolveAscriptions` and `mapsRealized`, which nothing else called.
- **kept, owed a program, being the only statement of their law**: UnitIsArgument (a host statement declared `()` is the
  unit), StmtValueApart (finding 241), CStmtUnconverted (a value of U converted at a signed C parameter), FnRegionUnworded (a
  λ's region the words pass's), TableInvariant.

RelevanceOff moved to the switches: Γ ∧ ¬φ decided whole or factor by factor answers alike by the factor theorem, and differs
only past the prover's budget.

## The unsound ones, all switched on at once

The same experiment for the thirteen whose fault makes a wrong program accepted. Emission stayed byte-identical; the failures,
each attributed by running the failing test under one fault at a time:
- **OneVersion**, a buffer a host wrote read as before: a buffer with no promised NUL taken as a C string, a NUL claimed in a
  segment's text (TestABufferHoldingACStringIsOne, TestAHostsQuantifiedPromiseIsBelieved), the book's `no-cbuf` emitted;
- **CallCheckUnread**, a checked form's restriction not printed: the Go printer wrote a bare `0` where the fit's term
  stood, and six differential cases on `go/limbs` did not build (TestTheLimbRenderIsTheHostsNumeral,
  TestTheOneSetIsCheckedWhereItClaims);
- **HandedOnUsed**, a buffer handed on still read: two tests of `eval` and `emit` (TestAGuardOwesARemainderAndAPureCallGivesBack,
  TestALiveBufferIsRefusedWhereNoObserverStands). Their packages now read `ORO_PLANTS` too, as `ir`, `cmd/gen` and
  `cmd/build` do, so a witness there runs in the table.

The other ten failed nothing anywhere: ClaimResultUndemanded, LatentUnread, LentPure, NumeralOnFixedLimbs, ScopeNoJoin,
SegmentsOverlap, SpecComputed, TermClosedCounted, WidthAtKeptCall, WidthConflictUnseen. A rule whose loss would accept a
wrong program is not deleted for want of a program that shows it; each stays, owed a program written for it. With the five
kept as the only statement of their law, that is the owed list: fifteen rules no program of the project exercises, which
is what the census now says of each.

## windows32 run again: its baseline the evaluator's, and a count that read more proven than counted

`gauntlet/check/windows32/`, the second tier's baseline (ADR 0122), was last written on 11-20, before the rewrite, though
`-tier2` is to run "at each assessment and before accepting a change to the LLVM layer, lib/rt or windows32's targets": five
assessments and step 5's switch passed without it. Run now:
- **its differential**, every case built and run on windows32: four failed, none a wrong answer. Three are windows' own
  documented gaps the skips named for `windows` alone (a table of integers past the word on the LLVM layer, ADR 0189 item 6:
  table-past-word's trap, table-eq's refusal; pow-big's fixed-limb result at a kept export), now named for windows32 too; the
  fourth a gain, map-keys proven where its `checked:` said a trap;
- **its emission**: 213 changes against the old compiler's baseline, none newly refused, `pe` newly emitted; and a count
  that read **"2681 of 2680"**, the runtime `lib/rt/i686.oro`'s entries "10 of 5" and "3 of −3".

**The count is a quotient, so no more is proven than counted** (5(c)), and two rules broke it:
1. What the representations add was taken as b.Ops − a.Ops, b the function after them. A representation also absorbs an
   operation of the program's (i686's double word takes a 64-bit one into its expansion), which its node already counts, so the
   difference undercounted the terms and went negative. What they add is their terms' operations, b.TermCounted −
   a.TermCounted, which only grows (`Legality.Added`; planted, `ir.PlantAddedByDifference`).
2. A kept definition whose unproven instances are counted proven, to be decided with their word (ADR 0033, 0103), kept its
   nodes unproven, and the entry it is first counted at read the instances proven and the nodes not. A node is proven iff every
   instance is, so where every instance is counted proven every node is (eval/compile.go; planted, `eval.PlantNodesUnraised`).
TestNoMoreIsProvenThanCounted holds 0 <= P <= N at every entry of the runtime, and sees each fault break it. On the first
tier the fix moved two counts, both on windows and both by operations the difference had hidden, every one proven: `fnv` 87
→ 89, `pe` +3; the program's total 5,285 of 5,287 → 5,290 of 5,292. windows32 reads 2,692 of 2,692.

Accepted on that evidence, the first tier's two counts and windows32's baseline: the answers (its differential 113 of 113),
the outcomes (none lost), the proofs (consistent). Its run time on windows32 is not measured, owed.

## The ten, read one at a time (2026-12-11)

- **SegmentsOverlap** switched off a field, `Apart`, of emit's derived host variant for a segment, which nothing has read since
  step 5: the census's reader test passed it, read by shipping code, and its rule decided nothing. The evaluator's `apart`
  is the law's one statement (b[0:3] and b[2:5] lent to one RtlMoveMemory refused there); the field and its formula deleted,
  the fault moved there and witnessed in TestTwoSegmentsOfOneBuffer. **A reader is necessary, not sufficient**: only the
  witness relation says a rule decides something.
- **SpecComputed**: `winuser.code(1, 2, 3)` printed is refused as the logic's; with the fault the lowering refuses it for a
  template it has none of, the reason lost (TestASpecInAComputationIsRefusedAsTheLogics).
- **LatentUnread**: its one reader since step 5 is `CheckDefs`, a constant bound to a computation refused. `x =
  call(io.print_int)`, f applied to 7 in `call`, is refused; with the fault accepted and its print dropped, no `Println`
  in the Go (TestACallOfAnUnknownFunctionIsMade).
- **LentPure**: a kept function lending a buffer called impure, for the caller's facts of its contents. Read on windows by 150
  such functions in 48 compiles (a log of `funcPure` over the 194 windows sources), none of whose text or verdicts the fault
  changes; nor do a kept writer called twice at one argument, or in a loop at a buffer's zero fill. The IR threads the
  buffer, `%v5` → `%v20` → `%v25` (B × X → B × R, ADR 0113's Proposition C): the write is in the data flow, which orders the
  calls; two calls of one version are one by linearity (eval's versions, PlantVersionStands); and since ADR 0214 the decision
  is the program's inlined, the kept staging deciding nothing, its ranges the inlined decision's. The rule restated
  linearity, for the in-place binding the old pipeline made, and is deleted with its fault (the fault is the rule's absence,
  so the sweep's every test passing with it on is the deletion's check).

- **ClaimResultUndemanded**: a λ at WalkDir answering only `'none` is printed `return nil` in Go, Option(error)'s absent
  point; with the fault `return 0` in a func returning error, a program Go refuses
  (TestACallbacksNoneIsItsClaimsAbsentPoint).
- **ScopeNoJoin**: its rule reads a `build` or `build-map` statement, which no compile writes: the evaluator's buffers are
  `new` and `set`. The two operations were deleted from the IR with every rule over them
  ([deadscope](deadscope-2026-12-11.md)), this fault with them.

- **TermClosedCounted**: the decision's rule that a term's operation closed on the word, under `-checked`, is no obligation of
  the program. Its fault changed no compile of the 744 under `-checked` (text, verdicts and counts; the java class name, the
  output's, aside), since a term is substituted after the decision (ADR 0089) and none reaches it unproven. And its direction
  was misread: its loss counts and traps more, a weakening, never a wrong program accepted. A weakening rule nothing needs
  is deleted, with its fault.

The owed list 15 → 8. The three left of the unsound guard one law, a value's class agreeing across a kept call
(ADR 0214): NumeralOnFixedLimbs (a caller on fixed limbs reading a kept numeral), WidthAtKeptCall (a narrower table at a
kept function's parameter) and WidthConflictUnseen (one value fixed at two widths). A probe on windows of the first, a kept
`big(n) (Nat)` called from a loop whose other values are bounded, kept `big` and left the caller on K(ℕ*): the caller's
rung is decided by its own values, the kept call's numeral among them, so the rule's premise did not arise, and the text was
the same with the fault on. ADR 0214's keeping requires its calls of one class, which may already imply all three; that is
owed as a proof, or a program for each.

## The five sole statements, read (2026-12-11)

- **UnitIsArgument**, a statement declared `()` its argument where the rule is off: its call has no result, and the value of
  none is the empty product, the unit, which is what `reflect` gives. The `()` half of `UnitValue` restated that the unit is the
  empty product; deleted with its fault, the variadic half (a variadic statement's value is the unit, not its list) kept. A
  join of `sort.Ints(b)` and `()` on Go compiled the same either way.
- **StmtValueApart**, witnessed: a definition whose result is `out_println(sq(n))`, a value of ℤ, answers it to a caller that
  divides it; with the fault the statement's value has a row of its own, the word, and the division is refused
  (TestAStatementsValueInZIsItsArgumentsRow). The test the fault named prints in a `main` that answers ().
- **CStmtUnconverted**, a value of U at a C function's narrow signed parameter converted at the call: with it off, the IR was
  the same, the remainder `h % 100` of a value past the signed word already `int-of-u64` where it is made. A value is held as
  its proven fact's representation where it is made (ADR 0079), and the parameter's range is owed, so nothing at the call is
  left to convert. Deleted, its fault with it; the unsigned case (`CStmtUUnconverted`, S into a SIZE_T, converted up) is a
  law of its own and stays.
- **FnRegionUnworded**, witnessed: a table made and released in EnumWindows's λ, its size known at run time; with the fault
  the size reaches VirtualAlloc's SIZE_T as the signed word, W5 (TestALambdasRegionIsWorded). The named test's table is the
  caller's.
- **TableInvariant**: its premise is WidthAtKeptCall's, a flow meeting two realizations of one table, so it joins the three.

The owed list 8 → 4: TableInvariant, NumeralOnFixedLimbs, WidthAtKeptCall, WidthConflictUnseen, one law, a value's class
agreeing across a kept call (ADR 0214), owed a proof or a program.

## Not reached in the experiment's time

- **WidthAtKeptCall**: a kept function reads a table at its parameter's width, so a narrower argument is inlined (P4). It
  guards only the `#kept` path of ADR 0214's factoring; four programs (constant tables, run-time tables, a mix) reached no
  kept call carrying a narrower table: constants fold, run-time tables outline per instance.
- **TableInvariant**: Array(A) ⊆ Array(B) iff A ⊆ B in W5's relation, never reached because `compatible` accepts two integer
  tables of one realization first; no flow meets two realizations. Its premise is WidthAtKeptCall's.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none changed: emission byte-identical |
| compiler lines | emit −20 (insert's copy of the law); ir +8 (the fault at the prover's rule); core +18 (the names a subset), −35 (the result's range stated once) |
| test lines | four witness tests (+130), the witnesses table +6 |
| refusals changed | none; windows32: `pe` newly emitted |
| faults | the owed list 40 → 8 (15 on 12-10, then three witnessed, one moved, three deleted with their rules, 12-11): five witnessed by their own tests, six directly, six by switching every weakening and every unsound fault on, one moved to where its law is decided, six deleted with their rules, one a switch; 1 new, `PlantUnknownPlantSkipped` |

## Owed

The 8 (15 on 12-10; SegmentsOverlap, SpecComputed, LatentUnread and ClaimResultUndemanded witnessed, LentPure, ScopeNoJoin and TermClosedCounted deleted, 12-11): five kept as the only statement of their law, three unsound to lose (NumeralOnFixedLimbs, WidthAtKeptCall, WidthConflictUnseen), none exercised by any program of the project, each owed a program with the fault truly on, each to be read for its program; the rest whose test was deleted
or never named. The windows32 baseline, run and accepted after its differences are read.
- ~~`alloc`, `build` and `set`'s declared length postconditions, perhaps stated twice~~ done (2026-12-11): all three removed at
  once, a full check passed but for the pins of those three claims, emission byte-identical and every test, the book and
  the differential holding. The prover's lengths for the IR's operations are the laws' one statement; the declarations,
  `lenEquals` and the pins deleted.
