# emit's tests on the evaluator, and Rule R's buffer (2026-12-06)

Item 3 of [assessment-2026-12-06](../../docs/assessment-2026-12-06.md)'s plan, begun: `emit`'s tests that took a definition's
normal form by the old reducer and lowered it.

## The method

`eval.StageNormal` stages one definition as `oro`'s normal forms are staged (ADR 0212): its parameters unknowns whose sorts
its uses infer, nothing decided, nothing represented, so a definition need not be exported nor state its sets, which is
what the old reducer's normal form was to a test that lowered it. `emit/staged_ir_test.go`'s `stagedOn` and `decideSrc`
take J source to that function and to the decision on it, and `compileOn` compiles a program whole by `eval.Compile`.
`emit`'s external tests (package `emit_test`) call the evaluator in the process; its internal tests cannot (the evaluator
imports `emit`) and test the old type checker and refinement layer, which retire with it.

Moved: `matchguard_test` (its `reportGo`, eleven tests) and `decision_ir_test` (twelve). Four of the latter restated their
programs for rules the evaluator holds: a primitive named in a module the program uses (`go.hwide`, as J reads a qualified
name); the limbs' signed and natural programs made true of their claims, their claims having been false on purpose to reach
the fits ADR 0179 removed (the host bignum's half removed with that rule); an operation above the word moved from a windows
entry, which takes no integer C has not (ADR 0147), into a definition `main` calls, its operands given a run-time part, or
the evaluator computes the operation exactly and leaves none (ADR 0156).

## What it found

**Rule R had lost the evaluator's buffers** (a cost since 5(e2), 2026-12-05): `emit`'s tests import the evaluator now, whose
`init` registers `ir.StageEntry`, so the theories' instances in them are the evaluator's, as in the shipping compiler; and
`TestABackEdgeBuildReusesTheLoopsStorage` failed. On Go with fixed limbs a factorial loop allocated its limb table at every
iteration (`make([]int, 13)` inside the loop), where the reducer's instances took one spare, cleared and swapped at the back
edge (Rule R, `ir/plan`'s `decideReuse`, measured 2.5–2.7× when built). Rule R recognised a `build`; the evaluator's table is
a buffer, `new`, its `set`s and a `freeze`, one storage throughout, here threaded through an inner loop. `bufferOrigins`
traces a frozen table to the `new` it was made by (a `set` its operand's, a loop's variable its initial value's, a loop's
result its breaks', a π its source's), and Rule R reads that `new` as its build; the Go printer already wrote a spare for a
`new`. `PlantNewNoSpare`, in the test. Windows was not affected (its regions are reused by tokens, ADR 0125, which the gate
measured); the JVM and JavaScript printers share the plan.

**An integer stored into a table of truth values was printed** (a wrong program emitted, since the evaluator): `var b := array
{ true : _ ∈ 0..2 }; b[0] := 5` then `if t[n]` compiled on Go to `v6[0] = 5` into a `[]bool`, which Go refuses. The
verifier's `set` checked the index, not the value; a store's value now flows into its buffer's element by sort, W5, as into
a declared position (containment would refuse a word into a narrower element range, which the decision proved).
`TestAStoresValueIsItsBuffersElement`, `PlantSetValueUnchecked`, on IR text. Found moving `local_ir_test`'s
`TestAZeroTableKeepsItsSort`, whose program, a table of `false` with 5 stored and only its length read, the evaluator
accepts: the length is answered statically and the store never staged, so nothing checks it. ADR 0204 says a line owes what
it says, read or not; the evaluator does not check a store's kind (it tracks no element kind, and a fill of the sort's zero
is elided before it), which is owed.

`eta_ir_test`'s three tests moved too, by the program's printed text (`compiledCode`); its refusals are the evaluator's
words ("a function of 3 argument(s) is given 2", "a table is applied to a function").

## For hamza (decided: option 2, ADR 0213, rangeset-2026-12-06)

**A range carried at run time** (`adr0084_test`'s `TestARangeHasNoRunTimeValue`): Law S (spec/typevalues.md §1) says a
residual holds no set, and the old reducer refused `loop i = 0, s = 1..2 { …; again(i + 1, s) }; sup(r)`. The evaluator
accepts it, and even `again(i + 1, if i == 2 { 3..4 } else { s })` with `n` unknown: it carries the one projection the
program reads, `sup(s)`, as an integer (the printed Go holds 2, then 4). The answers are right; the question is whether a set
whose value depends on the run is the language's (a step toward "sets as data", open in the rewrite's step 1) or Law S's
refusal. The test stays on the old route until it is decided. Its neighbour, a definition returning its parameter as a
`linear` result (`TestALinearResultIsOwned`), is accepted too, and soundly: a `var` initialised from a table takes a copy, so
the aliasing the old refusal guarded cannot happen (a program built to show it prints 13 on Go and windows, the table
unchanged).

## Moved since

`mapvalue`, `partial`, `map_ir`, `libos`, `discard_ir`, `bigreuse_ir` and `booleans_ir`, each by `decideSrc`, `stagedOn` or the
printed text. Two of their programs were wrong in ways the old route never decided: `mapSrc` inserted up to `n ∈ Int` entries
into a map of capacity 8 (now `n ∈ 0..8`, ADR 0121) and read it at a key of any size, an entry's `Int` being ℤ (now a word;
finding 111 waits on a trigger). `bigreuse_ir` could not fail on the evaluator: its element types were a list without the
unsigned ones the evaluator chooses (ADR 0189), so it matched no allocation and passed; it now fails where it matches none,
and lists them.

## `entryGo`'s ten files

`entryGo` prints a program's Go by the compiler that ships, and its ten files with it (`bufio`, `buildexit`, `emptyiface`,
`hazard`, `hexbound`, `hostrange`, `lengtheq`, `local_ir`, `outcell_ir`, `variadiccall`). What they found:

- **Two wrong programs emitted** (since the evaluator): `fmt.Println((n, n))` printed the pair's two components as two
  arguments, a tuple entering a host's empty interface, which no host value holds; and `io.MultiWriter(7)` printed
  `[]io.Writer{7}`, which Go refuses. An entry of a host's table was checked only for being a table, map, record or function;
  it is one value of the host's element type now (`eval/claim.go`, ADR 0046, 0190 item 4): a tuple never, a scalar into the
  empty interface or a host type that holds it. `eval`'s `TestAnEntryIsOneValueOfItsHostsType`, `PlantEntryAnyValue`.
- **A correct program refused**: `fmt.Println(true, strs.Fields(s))`, a literal beside a table in a variadic's list, was
  refused as "one arm of a choice gives a table and another a boolean literal": the join that finds a literal's element shape
  let a run-time value beside a table through (it may be a table) and not a literal. Where only the shape is asked, entries
  of one atom each are a list of one value each (`eval/join.go`); `PlantMixedEntriesRefused`.
- **Refusals in the evaluator's words**, each the same refusal: a host's File (three atoms) beside a Writer (one), a read past
  a table's end said false where it had been unproven, a host's `where` and a definition's parameter at a call.
- **What the evaluator rightly does otherwise**: a table of integers spread into `fmt.Println(ws...)` enters the empty
  interface entry by entry (ADR 0190's "a table of integers is no box" is of a table entering it as one value), accepted; a
  function declared `(Int)` ending in a print, whose value is the unit, refused (it had been accepted), and one declared `()`
  accepted; `hexbound`'s program restated in J's buffer form (`build(n, fn(b) …)` lent a table where `hex.Encode` lends a
  buffer). `emit.PlantBoundsUnproven`, the old layer's, joins the census.

## `adr0084` and the four files on its `compileGo`

`compileGo` compiles by the compiler that ships (`compileOn`), and with it `adr0084`, `negatedeq`, `rangemark`, `tableset`
and `unknownarm`. A reader's refusal is now the program's, returned and not a test's fatal error. What they found:

- **Two verdicts that differ in kind, each right by the algebra.** A range carried unchanged by a loop is accepted: staging
  knows it, and ADR 0213 erases it wherever it is; the test now refuses the two forms Law S refuses (a run-time end, a
  run-time choice of ranges). A definition handing back the table it was lent as a `linear` result is accepted: the `var` that
  takes it begins with a copy wherever a name still holds the table (`eval`'s `adopt`), so the caller's table is unchanged,
  1·10 + 3 = 13 on Go and windows (`cmd/build`'s `TestALinearResultHandedItsParameterIsACopy`; `PlantAdoptShares` takes
  the held table as the buffer and the answer changes).
- **The disequality, one rule.** `a ≠ b` was spelled three times: the prover's `compare` as a < b ∨ a > b, the Omega test's
  negation normal form and its quick reader each as T > 0 ∨ T < 0 of ¬(T = 0). `compare` now gives ¬(a − b = 0), and the rule
  is Presburger's, in its two readers (`presburger.PlantDisequalityOpaque`). The witness needs the logic: `where a != b &&
  a >= b` proving `a - b ∈ 1..9`, which neither the intervals nor the differences give; `b ∈ 1..9` against `b != 0`, the old
  test's, is decided by the intervals alone and could not see the rule.
- **Faults moved to where the shipping compiler keeps the rule**: a conditional's table has one arm's length only where every
  arm's exit is a version of that table (`ir/prove.go`'s `lengths`, `PlantArmLengthUnchecked`); a declared table's element
  set read from its parameter's type (`ir/interval.go`'s `declared`, `PlantTableSetUnassumed`, `PlantTableSetNarrowed`);
  a table's elements owed at a call (`eval/claim.go`'s `tableIn`, `eval.PlantElementClaimUnowed`).
- **Faults with no site on the shipping path**, to the census: `emit.PlantRangeMarkFault` (an in-word mark misread by the
  refinement layer; a parameter's set is one claim at any width, here decided by the guard's π three ways at once),
  `ir.PlantElementsByIROff` and `ir.PlantElementsUnflattened` (the old compiler's two routes for an element claim, one
  statement of IR_A now), and the old layer's `PlantNegatedEqFault`, `PlantUnknownArmEmpty`, `PlantTableSet*`,
  `PlantElementClaimUnowed` in `emit`.
- **Refusals in the evaluator's words**: a rule's index (`a table[j] is an indexing, and j < 5 does not follow`), a segment's
  read and its crossed ends, a table parameter's elements at a call (`g's parameter t is in Array(0..9), and is given a value
  outside it`), and the histogram's read `h[t[i]]` refused before its store.

## A loop's variable of two sorts (a wrong program emitted)

Moving `tailctx`'s witness found it: `loop i = 0 { i >= n -> i; else -> again("x") }` compiled, and printed `v3 = "x"` into a Go
`int`, since the evaluator. A choice's join refuses two sorts (join.go, "a value is of one sort"); a loop's back edge did not,
its widening turning any two scalar leaves into a variable. It is asked now at each back edge (`eval/loop.go`'s `loopSort`), a
literal, a `let`'s value, a host call's continuation and a host's run-time string alike; `PlantLoopSortsUnchecked`. The old
layer's own witness asked its type checker (`tailctx_test.go`), which the compiler that ships does not run; the evaluator's is
`TestALoopsVariableIsOfOneSort`. That test's other rule, the back edge read under a host's continuation
(`TestAHostContinuationsBackEdgeIsRead`), holds, and its rising control is bounded now: the old one never ended (the carry of
5 + 6 is 0), and its `v + 1` left the word, which the old layer had accepted. Behind it, the IR's own guard: unification had typed the
string constant `int`, `(val (%9 int) (const "x"))`, and no verifier rule asked a constant's literal against its type; W5 does
now (`ir/verify.go`, `PlantConstKindUnchecked`, eval's `TestAConstantIsOfItsLiteralsKind`), so a printer is never the first to
see it.

## The printers' files

`golang_ir`, `jsonfmt_ir`, `literalelem_ir`, `multiprim_ir`, `receive_ir`, `scalarrange_ir` and `tailctx_ir` printed a
residual written by hand through `golang.FromResidual` (and `java.FromResidual`), over a target with a hand-added primitive
where they needed one. Each is now a J program printed by the compiler that ships (`compiledCode`), its host call a declared
one (`utf8.DecodeRuneInString`, `bits.Reverse8`, `os.ReadFile`, the language's `utf8_valid`), and where the property is Go's
acceptance, judged by Go's own compiler (`goBuilds`). What they found:

- **A table of constants lost its width.** Since ADR 0209 a table of integer constants read inside a function is static data,
  and the class pass (`ir/final.go`) gave its global no source, so it kept the word its declaration says: `array { 104, 105, 33 }`
  read at `t[i]` was `[]int` on Go and `long[]` on the JVM, where the literal it replaced was `[]byte` and `byte[]`, against
  ADR 0209 item 3 ("its elements at their width"). The global's source is now its integers' hull, as the `array`'s was:
  `[]byte`, `[]uint16`, `[]int8` again, and `byte[]`, `short[]`. `ir.PlantGlobalClassWord` withholds it. The emission it
  changes is in this step's accept.
- **What the compiler that ships rightly does otherwise**: an entry point with no set is refused by ADR 0206 (the old test
  asked for a parameter "untypeable without a signature"); an escaping closure is refused as "a function is a value of
  staging"; a literal outside a declared element is refused at the call as any argument outside its set (ADR 0170), not by
  the printer; every host integer result is received as `int(…)`, the identity where the host's type is `int` already, which
  Go compiles to nothing (the old control asked for it bare); `acc + len(src)` with `acc` unbounded by the intervals is held
  in ℤ and reported (ADR 0150), so the narrowing test reads `len(src) - acc`.

`product_ir` asked the old FlattenProducts pass to carry a table of products' arity through `build`, `let` and a renamed loop
variable. On the compiler that ships a table of products inside a function is its columns, one table per component (ADR 0189),
and only at an entry point's boundary the host's one strided table; the test asks each now, a column nothing reads made by
nothing.

## The shared helpers, and the rest of the external files

`printsGo`, `refusedGo`, `compiles`, `legalGo`, `claimCheck`, `dischargeGo`, `entryLegal`, `genOn`, `emitGo` and `decidedIR`, each
the old route (`tg.Env`, `core.Normalize`, `ir.Entry` or `FromResidual`), are the compiler that ships now (`compiledCode`,
`compileOn`, `compileUnitsOn` on a target a test has set, `stagedOn` and `decideSrc`), and every test on them with them: the claims
(`claim_ir`, `claimset_ir`, `ensures_ir`, `requires`), `biglimb_ir`, `typevalues`, `maxlen`, `jsonfmt`, `outcell_ir`, `nonempty_ir`,
`nulfree_ir`, `utf8_ir`, `hostrange`, `du_ir`, `observer_ir`. What they found:

- **Two kinds of correct program refused**, since the evaluator:
  - `if s != "" { g(s) } else { 0 }` with `g`'s `where s != ""`: the string `==` is staged as the target's Δ at strings
    (`go.eq-string`), which the prover read as a proposition of its own, so the guard gave the claim nothing. It reads it as the
    equation it realizes now, ¬nonempty(s) where a side is "" (`ir/prove.go`'s truth, `PlantDiagonalCallOpaque`).
  - `g(array { 104, 105 })` at `where utf8_valid(b)`: the logic met the literal as "a table of the compiler's, as a value" and the
    condition was "not decided". A call's condition over a literal table now makes it first, the table of constants whose facts
    are its literal's, as a set's claim already did (`eval/claim.go`'s holds, `PlantWhereTablesUnmade`).
- **Verdicts that changed by an ADR since, each restated by it**: a definition whose parameter has no set (or is a function) is
  decided at each call (ADR 0101, the evaluator's `PlantUnstatedAtUnknowns`), so one never called owes nothing, and the tests now
  call it with an argument that breaks the claim; a relational `ensure r >= n` of `n * n` is proven by the logic (ADR 0148), where
  the old IR could only refuse it as undecided; a result claim above the word is exact (ADR 0179), so `h`'s 2^150 against its
  0..2^100 is refused at h where ADR 0029's one set per program had let it into g; `x ∈ 0..5 = len(av) + 10` is refuted, "is
  false", where it had been "not proven".
- **Faults moved to where the rule is kept**: a concatenation, a literal table's read and a literal's scalars in `strPred`
  (`ir.PlantConcatUnread`, `PlantTableEntriesUnread`, `PlantLiteralScalarsUnread`, `PlantLiteralUTF8Valid`); `alloc` of a literal
  is its table of constants, its facts the literal's (`ir.PlantGlobalFactsDeclared`).
- **To the census**: the old layer's `PlantNotEmptyUnread`, `PlantChoicesUnread`, `PlantNulFault`, `PlantUTF8Fault`,
  `PlantAllocOpaque`; and `ir.PlantParamSortFromUse`, the old pipeline's: the compiler that ships types an entry's parameter by
  its declaration twice over (its IR type and its sort), so a fault planted in one is masked by the other, tried and removed.
- **Retired with the reducer, nothing to move**: `requires`' `TestTheMarksLeaveTheResidualUnchanged` (the reducer's marks; a claim
  is a statement of IR_A); `usage_agree` (the trees' usage against the reducer's inference); `variadiccall`'s and `outcell_ir`'s
  programs loaded without their target (the evaluator always loads with it).

## The old checker's internal tests, their programs asked of the compiler that ships

`emit/refine_staged_test.go` asks each internal test's programs of the compiler that ships, verdict by verdict (`frame`, `peel`,
`conjunct`, `noprop`, `localtab`, `sumrep`, `hexlen`, `variadic`, `word`, `recfact`, `length`, `product`, `table`, `uniqueness`,
`postcond` so far); the internal files retire with the
old layer, their faults to the census unless a site is found. What it found:

- **A wrong program, from a contradiction among a loop's candidates.** A table of pairs stored `(w + 1, w)` and read
  `src[sp[0][1] - sp[0][0]]`, `src[−1]`, compiled. A loop's table candidate (`ir/content.go`'s tableCands) may speak only of what
  the loop's head sees (`ir/invariant.go`'s headed), which asked whether a name's region is on the way to the loop and not
  whether the name is made before it: a later loop's results passed, and the first loop kept both `col0[i] ≤ col1′[0]` and
  `col0[i] ≥ col1′[0] + 1`, col1′ the second loop's result. Kept together they are ⊥, and from ⊥ every later candidate was kept
  and every claim followed, the false one proven and the true `(w, w + 1)` refuted. A name is at a loop's head now only if it is
  made before the loop on the way to it (`PlantHeadedLoopResult`). Any proof that had leaned on such a ⊥ is a proof no more,
  which the corpus's counts show (below).
- **Owed from it**: the `(w, w + 1)` program is correct and is refused "does not follow". The old layer proved it by its record
  facts, a relation between a table of pairs' two components at one index; the shipping prover makes candidates over one table
  at a time and the columns are two tables (ADR 0189). Its earlier "proof" was the ⊥.
- **An export that writes its lent buffer**, found moving `uniqueness`' rule 1: `w ∈ Array(0..255) linear` written under a header
  `()` was refused (Theorem D′: the buffer the entry hands back took the word's type by inference, beside its parameter's
  bytes); over `Array(Int)` the primed result `(w' ∈ Array(Int) linear)` was read as the word's where the parameter was ℤ's,
  D′ again; and over `Array(Int)` with nothing else above the word no rung ran, and Go was handed `v0[0] = 1` into a
  `[]*big.Int` with no import of math/big, a wrong program. What an entry hands back of a lent buffer is declared as its
  parameter is, and a boundary's table held in ℤ asks for the rung (the primed case's D′ was the rung not running too; reading
  every result's `Array(Int)` as ℤ's instead was tried and undone, a result's table being ρ of its elements, ADR 0189)
  (`eval/entry.go`, `ir/builder.go`'s holdsWide; `PlantEntryBackUndeclared`, `PlantBoundaryTableUnasked`;
  `TestAnEntrysLentBufferIsHandedBackInItsSet`, each form judged by Go's compiler).
- **Two more wrong programs**, found moving `check`: `array { 1.0, "a" }` claimed `Array(F64)` printed `[]float64{1.0, "a"}`,
  and `b[0] := "x"` into a buffer of F64 printed `v0[0] = "x"`, which Go and javac refuse. A double was of no kind to the
  verifier's W5 and a table literal's entries were not asked; both are now, an integer literal held as a double allowed
  (`array { 1, 2.5 }`), `PlantDoubleKindless`, `PlantArrayEntryUnchecked`, `TestATablesEntriesAreOfItsElementsKind`. The
  refusal is the verifier's, a safety net's words; the evaluator's own sort check at a literal's entries and a store's value
  of a double is owed.
- **ADR 0073 had no site on the shipping path**, found moving `setname`: a header naming no set compiled, `export fn g(x ∈
  Nonesuch)`, `Array(Strng)`, Java's `double_array` on Go, a map's value, a product's factor. The old checker's `headerSets`
  is asked of every header the program defines now, called or not, before the claims (`eval/define.go`,
  `PlantSetNamesUnchecked`, `TestASetsNameDenotesASetStaged`).
- `prodresult`: a second name for a map buffer is the map's value then (ADR 0205's P3), `m2 = m; m[k] := n` leaving
  `m2[k]` none, where the old layer refused it (R1); a store into a frozen table and a closure out of a scope refused in P3's and
  P1's words. Owed: `b[i] := i` making `b[3] = 3`, which the old layer's per-index content facts proved and the elements' hull
  (0..7) does not.
- `bigrep`'s refusal of a target that holds ℤ in nothing has no site: every target holds ℤ, windows with no limb rung by K(ℕ\*)
  (ADR 0099); to the census.
- `length`, `product`, `table`, `uniqueness`, `postcond`, `refine`, `check`, `prodresult`, `setname`, `hoststring` and
  `bigrep` moved likewise; their tests of the old layer's own functions
  (lengthContract, prodTable, tg.ty, findAlloc, pureAtoms) retire with it.
- Every other verdict of these files holds on the compiler that ships; their faults (the frame's upper template, the peel's
  first iteration and candidates, the length's binder, the record store and component and read key, the translation's
  candidate) are the old layer's, their rules decided on the shipping path by the IR's own procedures, whose faults for them
  are owed (the census).

## What is left in `emit`'s tests, and why it stays

The internal files not ported test the old layer's own machinery and retire with it at item 4 (the reducer deleted): `memo`
(the refiner's memos), `entaillog` (its entailment against Presburger), `translation` (its candidates), `tailctx`'s internal half
(its walkers; the evaluator's witness is `tailctx_staged_test.go`), the `negate`, `scaleTo`, `lengthContract`, `prodTable`,
`closedComparison`, `pureAtoms` unit tests, and the old route's halves of `hazard` and `variadiccall`/`outcell_ir` (a program
loaded without its target). `portable_test` (the unprefixed modules' one interface across targets, the templates' holes, a
concrete type where an interface is wanted) and `golang_test` (mangling) are of the target loader and the printers, which stay.

## The census: faults the old layer alone reached

Each was a planted fault of a rule kept by the old layer; the rule is decided on the shipping path by another procedure, its
programs' verdicts pinned above, its own fault owed where the shipping procedure has none yet:
- `emit`: `PlantBoundsUnproven` (a host `where`'s bounds), `PlantRangeMarkFault` (an in-word mark), `PlantNegatedEqFault`,
  `PlantUnknownArmEmpty`, `PlantTableSetUnassumed` and `PlantTableSetNarrowed` (the old ones), `PlantElementClaimUnowed` (the
  old one), `PlantNotEmptyUnread`, `PlantChoicesUnread`, `PlantNulFault`, `PlantUTF8Fault`, `PlantAllocOpaque`,
  `PlantNoUpperFrame`, `plantPeelFault`, `PlantPeeledNameOfTheBody`, `PlantPeeledLetKept`, `plantLenEscapeFault`,
  `plantRecStoreFault`, `plantRecComponentFault`, `plantReadKeyFault`, `plantSiblingFault`, `plantTranslationFault`,
  `PlantNoLoopVersion`, `PlantMarkOpaqueToLinearity`;
- `ir`, the old pipeline's: `PlantElementsByIROff`, `PlantElementsUnflattened`, `PlantRangesUnflattened`, `PlantParamSortFromUse`;
- and the refusal of a target holding ℤ in nothing (`bigrep`), which no target of the four has.
Their faults on the shipping path are owed rule by rule; the ones found this round moved (`PlantDisequalityOpaque`,
`PlantArmLengthUnchecked`, `PlantTableSet*` on the IR, `PlantElementClaimUnowed` in eval, `PlantConcatUnread`,
`PlantTableEntriesUnread`, `PlantLiteralScalarsUnread`, `PlantLiteralUTF8Valid`, `PlantDiagonalCallOpaque`,
`PlantWhereTablesUnmade`, `PlantGlobalFactsDeclared` for `alloc`).

## Owed

- Seen moving `product_ir`, not decided: `var b := array { (0, 0) : _ ∈ 0..n }` is a `make` and then a loop storing 0 into
  what `make` zeroed (ADR 0097's born-full region asks it not be); and a sum over a strided entry table of `len(sp) < 1000`
  pairs of `0..65535` is held in ℤ, its accumulator unbounded by the intervals, where the old compiler had it in the word.
- `ir/plan`'s planted faults are in no registry (`cmd/plants` lists core, emit, eval, ir and presburger), so none crosses a
  process by `ORO_PLANTS`; an in-process test sets them, which these do.
- The rest of `emit`'s old-route files: `biglimb_ir`, `ensures_ir`, `hazard`'s residual half, `helpers_ir`'s reducers,
  `maxlen`, `outcell_ir`, `portable_ir`, `prodresult`, `product_ir`, `requires`, `tailctx`, `typevalues`, `values_ir`; the
  internal tests of the old checker retire with its layer.

## Paid and bought

- Lines: `eval.StageNormal` (≈20), `emit/staged_ir_test.go` (≈110), `ir/plan`'s `bufferOrigins` (≈70), the store's W5 (≈10)
  and its test, the entry's rule and the mixed list's (≈45) and their test; the moved test files shorter by ≈180; the
  disequality one rule (≈5 lines fewer in `ir/prove.go`), five faults moved (≈30) and the copy's test (≈30).
- Emission, the constant tables at their width: 52 texts changed, twelve programs on four targets (`callbacks/csort`,
  `horner`, `json/tokenize`, `tree`, `logic/bsearch`, `maximum`, `merge`, `map/twosum`, `num/closest`, `ybc7289`,
  `table/magic`, `shoelace`) and four on one (`trp` on windows, `logic/sorted`, `callbacks/quantifiers`, `prefix`), each a
  global `[]int`/`long[]`/`i64` table become its hull's `[]byte`, `[]uint16`, `byte[]`, `short[]`, `i8`, and its reads
  widened where they are read; outcomes, proofs (15,533 of 15,535; 2,564 of 2,885) and refusals unchanged. The gauntlet's
  eight JSON files regenerated: on Go, JavaScript and the JVM only `GenRun`, the self-test over literal inputs, changed, which
  no harness times; on windows the timed `tokenize_tokens` and every function it reaches are byte-identical, and its
  harness read 1.17× (6,330 against 5,420 ns, five pairs alternated), all of it placement: built with functions and loops
  aligned to 64 bytes, old and new are 1.00× (5,300 ns each, four pairs). The tree, 0.99×. The book's three listings that
  printed a global table regenerated (14 §14.1's `days_in`, which said "Go was given a `[]byte`" beside a listing of `___int`
  since ADR 0209, true again; 14's planets; 18's sources).
- Emission: three texts changed, `examples/big/limbs.oro` on Go, JavaScript and Java, each the spare restored (Go: one
  `make` outside the loop, a `clear` and the swap, where a `make` was inside); its loop in the two forms, measured in Go
  (200 steps, 64 limbs, 5 runs each): 12.9 µs a table per iteration, 7.3 µs the spare, 0.57×, the same answer. Accepted.
