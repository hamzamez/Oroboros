# What the night's check of the batch found: 2026-12-22

`check -night` on `rewrite` at bfe1c88a failed its compiler step, in four tests. The emission's 38 changes were the ones expected, and every other step passed. **None is a wrong answer of the compiler's**, and none had been seen, since the batch's steps ran the tests near them and not these.

| test | what it said | what it was |
|---|---|---|
| `TestTheCheckEndsPastItsMemory` | the guard was refused memory itself | a fault of the check's design, [guardout](guardout-2026-12-22.md) |
| `TestACheckedFormTrapsExactlyOutsideTheWord` | the call `llvm/os.std` is not known | the test's own interpreter lists the runtime's calls, and ADR 0264 added one |
| `TestGuardsOverTheIntegers` | a planted fault no longer shows | two rules did one thing: an import the text does not name is dropped (goimport), so the older rule for `math/bits` was covered. The older is deleted, and the test plants the newer |
| `TestEveryFaultAsksWhetherItIsDue` | 428 tests plant a fault in every run, 425 allowed | seven tests of the batch did not ask `planted.Due`; they do |

And one more, found by running a part of a package: `TestALoadWalksTheLibraryOnce` passed only where no test before it had loaded windows. It forgets the loads first.

**Process**: `go test ./planted` takes a second and is now run with each step that plants a fault.

**Paid and bought**: compiler, 6 lines fewer; language, emitted text: none.
