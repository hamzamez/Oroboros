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

## Owed

- `ir/plan`'s planted faults are in no registry (`cmd/plants` lists core, emit, eval, ir and presburger), so none crosses a
  process by `ORO_PLANTS`; an in-process test sets them, which these do.
- The rest of `emit`'s 33 files: `adr0084`'s and the table-set tests compile whole and judge the verdict, and with the
  evaluator they differ in kind, not only in words (a range carried by a loop accepted, a parameter "moved out" accepted,
  three planted faults no longer reaching their rules); each needs its rule's witness on the evaluator's path before the
  test moves or retires.

## Paid and bought

- Lines: `eval.StageNormal` (≈20), `emit/staged_ir_test.go` (≈110), `ir/plan`'s `bufferOrigins` (≈70), the store's W5 (≈10)
  and its test, the entry's rule and the mixed list's (≈45) and their test; the moved test files shorter by ≈180.
- Emission: three texts changed, `examples/big/limbs.oro` on Go, JavaScript and Java, each the spare restored (Go: one
  `make` outside the loop, a `clear` and the swap, where a `make` was inside); its loop in the two forms, measured in Go
  (200 steps, 64 limbs, 5 runs each): 12.9 µs a table per iteration, 7.3 µs the spare, 0.57×, the same answer. Accepted.
