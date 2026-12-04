# A theory's instance is its module's entry point: the double word staged by the evaluator (2026-12-04)

Step 5(e2) of the rewrite ([stepfive](stepfive-2026-12-03.md) §(e)): the targets' own terms through the evaluator, so that the old
reducer, `core.Normalize`, can go. This step does the double word, the theory every 64-bit host and JavaScript's pair use.

## The algebra

An instance of a theory is the theory module's operation fn at its digits' sets, specialized to its constants:
λx̄. fn pre x̄, with each constant digit in its place. That is an **entry point of the module**: its parameters' sets the
header's, its results' sets claims, and its constants static arguments. The evaluator stages entry points (ADR 0203), so the
partial evaluation at a constant digit, which the reducer did by β, is the evaluator's own: a constant is a static value, and
what it decides folds.

`ir` cannot import the evaluator, which imports `ir`. So `ir.StageEntry` is a hook, which `eval` sets when it is loaded
(`eval/theory.go`). `emit.DoubleEntry` gives the module resolved, the term and the header. `ir.buildDoubleCallee` stages
them, then decides the instance's line claims (`decideClaims`, which does CheckAgainstSig's work on the old path), then takes
the same passes as before: fusion, the decision, the stages after the rung. Every program a binary that imports `eval`
compiles, `cmd/gen` and `cmd/build` on either path, now takes its double word's instances from the evaluator. An `ir` test,
which cannot import `eval`, still takes the reducer's.

## What failed first, and the two laws it found

The instances agreed with the reducer's in meaning at once (the test below), but `double-word`'s `d < 0` printed
`(v25 + −2⁶³) − (−2⁶³) < 0` where it had printed `v25 < 0`. The reducer had staged σ(h) < 0, ((h + 2⁶³) mod B) − 2⁶³ < 0, by a
law the evaluator did not have: **ℤ's order is invariant under translation**, so x − y R 0 ⇔ x R y. The orders' laws
(thlaws) then read (h + 2⁶³) mod B < 2⁶³ as h's sign.

Stated first where the evaluator compares, it refused a correct program, `freq` on Go: a table's size was a difference read
after its guard. An arm's π of d is a fact of d itself, and x R y gives no interval of d. A π of d stated beside the terms'
comparison is refused by W6 (Theorem E: a π follows from its own arm's guard). So the law holds where the algebra makes it
free, **where every reader of the difference is a comparison with 0**. The difference then need not exist, and its names go
with it: its ascriptions, and its πs against 0 in the arms, whose readers must be such comparisons too. That condition is
about all of d's readers, so the law is an IR rewrite after staging (`ir/difference.go`), not a step at the comparison.
`double-word`'s `cmp` by the evaluator is now `v0 < v1`, with no double word at all.

The JVM printed a join variable inside its enclosing one for each `||` and `&&` of the theory, an `if` staged as a value and
then yielded. **A choice in a tail is a tail** (ADR 0202), so a region that yields exactly its last `if`'s results ends in
that `if` as its branch (`ir/tailbranch.go`). That is applied where a region's yield is the function's answer: its body and,
recursively, its branch's arms, the tails the lowerer wrote. Applied first to every `if`'s arms as well, it lost four programs
on Go (two merges' loop invariants, two maps' capacity) and grew TinyRetroPad by 512 bytes. Inside an expression a branch is
not what was written, and the decision joins a value's facts differently there; why is not localized.

Two witnesses were found blind on the way, both older than this step. Their planted-fault checks run only in the daily run
from scratch (`planted.Due`).
- `TestANaturalsHighDigitIsZero` was blind since 35ab6ad1 (krow): a word's high digit is read in the Go printer's kernel now,
  so `PlantSignedReadNatural` acts in `halves` too.
- `TestADoubleWordTable` was blind since 762eb265 (the JVM by the theory): W14's table rules hold where a printer keeps a
  table of E itself, LLVM's i128 on windows, so that is where its fault is now looked for.

## What was measured

- **Meaning** (`TestATheoryInstanceIsStagedByTheEvaluator`):
  - 16 operations at both of the theory's widths (Go's 64-bit digit, the browser's 32), the shifts and remainders at five
    counts each;
  - each staged by the evaluator, run over ℤ at IR_A by the claims' runner on 19 values (each pair for a binary operation),
    and compared with ℤ/B² and with the reducer's instance: all equal;
  - `PlantDoubleNoCarry` is seen.
- **Answers**: the differential, every case on four targets, passes.
- **Proofs**: unchanged, 14,335 of 14,349 operations and 2,128 of 2,446 loops. The eval gate passes on four targets: `freq`
  is not lost, and nothing else moved.
- **Emitted text**: four files changed, `ybc7289` and `double-word` on Go and the JVM. Each is the same statements, modulo
  names, in another order: the evaluator stages `abs`'s high digit's xor before the low digit's borrow, and the reducer
  after.
- **Book**: chapter 7's `mid-signed` listing, three lines reordered (`v55` is `v62`, the shift reads `v50`); no prose names
  them (exchange L32).

## Paid and bought

- **Compiler lines**:
  - `emit/doublefunc.go` +74: the instance's preparation is shared, and `DoubleEntry` is new;
  - `ir/doubletheory.go` +44: the hook and the evaluator's branch;
  - `ir/difference.go` 142 and `ir/tailbranch.go` 56, new;
  - `eval/theory.go` 29, new.

  Nothing is deleted yet: the reducer's branch stays for `ir`'s own tests and for `PlantTheoryByReducer`, until the old
  program path goes (e1).
- **Tests**: `eval/theory_test.go`, three tests (the instances' meaning, the signed order at its site, the tail) with their
  faults: `PlantDoubleNoCarry`, `PlantDifferenceKept` (the reducer's own, now the IR's law's too), `PlantTailIfKept`.
- **Run time**: not measured. The changed files hold the same operations in another order, which the hosts' compilers
  schedule; nothing a benchmark covers changed text but `double-word` and `ybc7289`, which no gauntlet times.
- **Compile time** (the quiet machine, 2026-12-04 ~05:00; `gen` built at 63bb9197 and at ce8eca48, each compile its own
  process pinned to one P-core, five rounds alternated, the median):

  | program | before | after | ratio |
  |---|---|---|---|
  | double-word, Go | 279 ms | 234 ms | 0.84 |
  | ybc7289, Go | 707 | 673 | 0.95 |
  | ybc7289, the JVM | 480 | 458 | 0.95 |
  | fnv64, the browser | 69 | 64 | 0.93 |
  | the JSON tree, Go (no E) | 2,008 | 2,015 | 1.00 |
  | freq, Go | 8,002 | 7,804 | 0.98 |

  The evaluator stages an instance faster than the reducer normalizes it. The plain check's 1.41–1.66× notes the night's runs
  were their own load, as -timing's pairs said of the sweep before.
- **Refusals**: none changed.
- **Rules made less general**: none.

## Not built

- **The other theories**: fixed limbs (`emit/limbfunc.go`) and K(ℕ\*) (`emit/natnum.oro`, its token variants, ADR 0125). K(ℕ\*)
  was tried the same night, with `emit.NatEntry` (kept) and the hook in `buildNatCallee` (taken back out):
  - **What stood.** Every one of its 17 operations stages as its module's entry point on windows, in IR within 15% of the
    reducer's lowering (`band` 631 KB against 601, `mul` 115 against 124). The evaluator stages all of them in 0.4 s,
    where the reducer takes 3.9.
  - **What it found.** `render1` was refused by P3 (ADR 0205): its loop begins `q = a` with its numeral, and reads `a` after
    the loop. The evaluator marked every atom a loop's back edge changes as written over, values too; P3 is of places, so a
    loop now writes over only a buffer's version, a live table or map, or a fresh one it may reuse in place
    (`eval/loop.go`). This is a correct program refused, fixed with its witness, which P3 had none of: `stale.oro` refused
    by its reason, `kept.oro` compiled, and `PlantLoopWritesValues` seen (`TestAPlacesVersionIsNotReadOnceWrittenOver`).
  - **What failed**, in the full check:
    - the proof counts went to 20,077 of 20,091 and 2,425 of 2,828: the instances' operations were counted as the programs',
      where the reducer's were the theory's, counted once per target;
    - eight programs' instances hold a table with no storage (ADR 0092), so the IR's text did not reprint them;
    - the check's memory reached its budget, 9.7 GB, and ended it;
    - the median compile was 1.52× (not judged).

  Then, the same night, **the empty join** (ADR 0090) on the evaluator's values (`eval/join.go`): where every other edge
  crashes, what follows is the open arm's, so a value it knows under a π leaves it through a φ of that one edge. The
  evaluator had returned the leaf itself, and `room`'s c ≤ ml was lost after its abandon. Its witness is
  `TestACrashLeavesTheOpenArmsFacts`, `PlantCrashJoinForgets` seen. With it, **the evaluator builds every K(ℕ\*) instance the
  reducer builds but five** (`TestKNStarsInstancesByTheEvaluator`, behind `ir.NatByEvaluator`). Of the 52 names, an operation and
  its token variant each, 25 build on both paths, 5 on the reducer's alone, and 22 on neither (`of`, the small divisions, `fit`
  and `mul~tok` among them, none a callee the plan makes). The five are:
  - `render`: an index claim the claims' prover does not prove (with the claims only erased it builds), which the reducer's
    refinement layer did. It is `kdlevel`'s add-back, `o[sb + jq + k]` in `render2`'s tree of divisions. Its proof is the
    loop invariant the library's own comment states, jq ≤ k − 1 with sb + w2 ≤ n, so sb + jq + k ≤ sb + w2 − 2 < len(o).
    The reducer's refinement layer inferred it, as a Houdini invariant; the prover on the evaluator's IR does not. Stated in the
    library, `invariant jq <= k - 1 && sb >= 0` on that loop, `render` builds by the evaluator, the logic proving it, with
    the test taking 23.6 s against 14. But the reducer then refuses it: its logic cannot split the case of `kst`'s `if`
    inside the entry's formula. It still refuses with `kst`'s own `ensure r <= k - 1` stated, since it inlines `kst` and
    never reads the `ensure`. Two programs on windows were lost. So the two paths cannot both be served by the library's
    text. The invariant waits for e1, when the reducer's path goes, unless the prover learns to infer it first. With `render` failing as a callee it is inlined into the program that prints, so
    with `ORO_NATEVAL=1` (the emission step alone, from scratch) popcount's and stein's counts grow by about 1,100 and
    1,700 operations; the check's memory, 3.2 GB, is within its budget now;
  - `add~tok`, `sub~tok`, `mul-small~tok`, `bnot~tok`: ADR 0125's token analysis did not read the evaluator's returns. A
    returned table's origin is now traced (`resultAlloc`): a new buffer, which a store, a freeze or a π passes through, an
    `if`'s value from its arms' yields, a loop's from its breaks, its variables from their initial values and continues
    (`PlantTokenBuildsOnly`). The token is found and taken, and W12 then counted it named three times. The cause was the token
    held apart from the parameters (`Func.ResultTok`): a pass renumbers a function's values, its parameters first, and the
    reducer's tokens, numbered first already, kept their numbers, where an instance the evaluator stages has its token's
    parameters appended after its body's values. So the token is its two last parameters as numbered now (`Func.Tok`,
    `PlantTokHeldApart`), and **the four token variants build** by the evaluator: every K(ℕ\*) instance the reducer builds
    but `render`.

  On the way, **a new buffer's storage was missing from the IR's text** (ADR 0038, 0092). The printer wrote ` store %p` for a
  build, a tabulation and an array literal, but not for a `new`, which the reader reads. No program on the reducer's path
  makes a `new` with storage, and the evaluator's tables are new buffers. This was the full check's "a table has no storage"
  for K(ℕ\*)'s instances. Now printed (`TestATablesStorageIsInTheText`, `PlantNewStoreUnprinted`).

  The divisor's `where` (`rem-small`, `div-small`) is assumed at the entry now, as a header's is (`libEntry` sets it as
  written); an earlier reading of this list as ten gaps took the five that fail on both paths for the evaluator's.
  Each is the next step's, with the counts (the instances' statements the theory's), `ir.Storage` on an instance's tables,
  and the memory, measured on one compile first.
- **The fixed limbs** (`emit/limbfunc.go`), the same night, behind `ir.LimbByEvaluator` (`ORO_LIMBEVAL`): `emit.LimbEntry`, and
  the hook in `LowerLimbs`' callee. That callee is a second place K(ℕ\*)'s instances were built by `NatFunc` and `Lower`,
  outside `buildNatCallee`, and it now takes `NatByEvaluator` too.
  - **What failed first**: every windows limb program was refused, `trap_if` not bound. The carry check is a name the target
    realizes (R_T), and a program's scope hides those (ADR 0161). A compiler library is no program: it is the target's own
    theory, read where the old load left such names to the environment. So its load sees the target as `core.PlainTheory` of
    its library, which hides nothing.
  - **What was measured**: with the switch on (the emission step alone, from scratch), every program compiles and the proof
    counts are the baseline's, 14,335 of 14,349 and 2,128 of 2,446. Eight windows texts change by 14 to 512 lines, out of
    800 to 13,600. `TestTheLimbsInstancesByTheEvaluator` holds the counts on fact-limbs and big-divmod against the
    reducer's.
  - **Answers**: the differential with `ORO_LIMBEVAL=1` passes, every case on four targets. With `ORO_NATEVAL=1` as well,
    11 cases are refused at their build, each by `render`'s known gap, now reached through `LowerLimbs`' callee; no answer
    is wrong.
  - **Run time**: the differential's six limb cases on windows, built with the switch off and on (`run.go -keep`), each
    binary its own process pinned to one P-core, ten rounds alternated. Medians 0.97–1.06×, each inside its own spread
    (big-divmod 11.9 against 12.6 ms, spread 11.6–28.9 against 11.7–22.2). The processes are 12–18 ms, mostly start-up, so
    this says the cases do too little work to show the limbs, not that the limbs cost the same.
  - **Owed before the limbs' switch is on**: a program that loops the limbs' operations, measured old against new (pow-big's
    1.7% more lines first; it skips windows today, by its own reason).
- **The realizations** (`ir/realize.go`): a term over the host's operations, substituted after the decision.
- **Why a branch inside an expression decides less**: (val x (if c A B)) (yield x) and (branch c A B) are one choice, so where
  the decision proves less of the second (`examples/logic/merge.oro`'s invariant, `examples/map/words.oro`'s capacity, by the
  rewrite applied to every `if`'s arms) it is weaker than its algebra. Localized, it is either a defect of the decision's join
  or a premise of the IR's; owed.
- **The reducer's branch deleted**: it waits for `ir`'s tests to take the evaluator, which they can only from outside the
  package (`ir_test` importing `eval`), with e1.
