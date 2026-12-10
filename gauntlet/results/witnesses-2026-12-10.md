# The planted faults nothing switches on, and a loop into ∅, 2026-12-10

**What it was.** Plan item 1's second half (staledead-2026-12-10). "Every soundness rule gets a planted fault that fails
before its witness is trusted" (CLAUDE.md). A census of the 678 registered faults found 39 that no test switches on. Each
guards code a compile runs, so nothing showed those checks could fail. Most lost their switch when step 5(e1) deleted the old
program path their tests flipped them on (its result listed 277 faults left unwitnessed then).

## The census

A fault counts as switched on where a test assigns it, takes its address, or names it through `core.SetPlant("pkg.Plant…")`.
39 met none of these. A sweep then ran each fault's named witness test with the fault on (a scratch test in each package,
calling the named test in a subtest under `core.SetPlant`):

| | faults |
|---|---|
| the named test fails under the fault: still a witness, its switch lost | 9 |
| the named test passes under it: the witness lost | 15 |
| the named test deleted | 3 |
| no witness named | 12 |

## The relation as data: a fault is witnessed when its witness fails under it

A test cannot see another fail in its own process without failing itself. So:
- **each of the three packages (cmd/build, cmd/gen, ir) has a `TestMain`** applying `ORO_PLANTS`, as cmd/gen's main does;
- **cmd/build has the table `witnesses`** (package, fault, test);
- **`TestEachFaultFailsItsWitness`** runs each witness again in a process of its own with its fault on, and requires it to fail
  by its own test. It follows the check's schedule for faults (`planted.Due`).

The runs are in cmd/build because ir and cmd/gen are answered by Go's test cache, which is sound only where a test starts no
process (TestATracedPackageStartsNoReader refused the first build, which ran them in each package). A witness's run drops the
check's schedule: its faults (`ORO_FAULTS`, `ORO_FAULT_FILES`) and its sampling (`ORO_PROPERTY=sample`). Inherited, the first
made the witness's own `planted.Due` skip its faults (two witnesses passed under theirs in the first full check for that alone),
and the second made `TestTheAnalysisMemoChangesNoFact` skip itself whole in the second.

The nine still-witnessed faults are in the table. The check refuses a false entry: `PlantNeverIsTop` paired with
`TestTheWrittenPrefixTheorem` was reported "passes with ir.PlantNeverIsTop on: the fault is witnessed by nothing".

## A defect found writing a witness: a loop no exit leaves

`PlantNeverIsTop`'s witness test lost its fault because ADR 0217 runs its static loops at compile time. Written again with the
loop's bound read at run time, the program would not compile:

```oro
n = loop i = 0, s = 0 {
    i < len(os.Args()) + 5 -> again(i + 1, s + i)
    else -> abandon("past the bound")
}
io.print_int(n * n * n)
```

IR_P did not verify on any target: "W3: unreachable, but the region does not end in a call into ∅". The evaluator ends the
region after the loop with `unreachable`, correctly, since the loop never completes. But W3 read only a call into ∅ as never
completing.

**The algebra** (ADR 0090): a statement whose value set is ∅ never completes, so nothing after it runs. There are three forms:
- a call into ∅;
- a loop with no `break` in its body's terminator tree (exits are single-level), only continues and crashes;
- a choice none of whose arms yields.

W3 now reads all three (`neverCompletes`). The witness, `TestALoopNoExitLeavesIsIntoTheEmptySet`: the program crashes before
printing on Go, windows and the JVM, and under `PlantLoopIntoEmptyFalls` W3 refuses it again.

## Paid and bought (so far)

| | |
|---|---|
| compile time, run time, code size | none changed in the corpus (the defect's programs were refused before) |
| compiler lines | ir/verify.go +40; the witness tables and their check, three files of tests |
| refusals changed | a loop no exit leaves, followed by code: refused by W3 before, compiled now |
| faults | 9 witnessed again through the tables; 1 new (`PlantLoopIntoEmptyFalls`) |

## Still open (this item)

The other 30: the 15 with a lost witness and the 15 with none or a deleted one. Four are measurement switches, not faults
(`PlantBodyKeyNoZone`, `PlantDoubleUnspecialized`, `PlantKernelWordsExpanded`, `PlantInlineAll`): each changes cost, never an
answer or a verdict, so no failing test can witness one. The compile-path faults are swept against the corpus next: a fault
that changes a corpus program's emitted text or outcome has that program as its witness.
