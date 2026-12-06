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

## Owed

- `ir/plan`'s planted faults are in no registry (`cmd/plants` lists core, emit, eval, ir and presburger), so none crosses a
  process by `ORO_PLANTS`; an in-process test sets them, which these do.
- The rest of `emit`'s 33 files: `adr0084`'s and the table-set tests compile whole and judge the verdict, and with the
  evaluator they differ in kind, not only in words (a range carried by a loop accepted, a parameter "moved out" accepted,
  three planted faults no longer reaching their rules); each needs its rule's witness on the evaluator's path before the
  test moves or retires.

## Paid and bought

- Lines: `eval.StageNormal` (≈20), `emit/staged_ir_test.go` (≈80), `ir/plan`'s `bufferOrigins` (≈70); the two test files
  shorter by ≈180.
- Emission: three texts changed, `examples/big/limbs.oro` on Go, JavaScript and Java, each the spare restored (Go: one
  `make` outside the loop, a `clear` and the swap, where a `make` was inside); its loop in the two forms, measured in Go
  (200 steps, 64 limbs, 5 runs each): 12.9 µs a table per iteration, 7.3 µs the spare, 0.57×, the same answer. Accepted.
