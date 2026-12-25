# The check's time was its memory (2026-12-25)

A run from scratch took 26 minutes on 2026-12-19 and over two hours on 2026-12-25, for 2,565 tests where there had been about 1,900. hamza asked that it be brought down. No test is deleted and none is left to the night.

## Where the time went

Compiling a program takes 1.05 times what it took at the baseline, so it was not the compiler. The tests' own seconds had gone from 7,498 to 17,503, and `ir`'s tests were 7,461 of them. In a process of `ir`'s tests **85% of the processor's time was Go's garbage collector**.

The live heap was 1.85 GB, and a test process is given 1.2. Go's collector then runs again as soon as it has finished, on every processor, and never gets under. The other processes of the check wait for the same processors.

What filled it was loaded targets, kept so that the next test need not load them:

| | declarations | size | time to load |
|---|---|---|---|
| windows, whole | 32,804 | 285 MB | 5.6 s |
| the browser, whole | 96,417 | 299 MB | 3.7 s |
| Go, whole | 13,039 | 43 MB | 0.8 s |
| the part of windows a small program mentions | about 400 | 6 MB | under 0.7 s |

1. **The tests loaded whole targets**, where the compiler that ships loads the part a program mentions, and has since the hosts were declared whole. The tests' helpers were older than that.
2. **Each planted fault loaded its target again.** A load is kept by what it was made of, and that named every fault that was on, those of the prover too, which no load can read. It names the faults of the code a load runs.
3. **Eight loads were kept whatever their size.** What is kept now has a bound in declarations.
4. **A target's digest was made again for each compile**, field by field; it is made once a load, and again only for the fields a compile wrote.

## The rest of the change

- **A test's program is linked once.** `go test` linked it for each of the package's groups, about 26 links in a run.
- **The rules a merge breaks most are asked first**: that every fault is registered and switched on, that a test says whether it may run beside others, that a word is in the inventory. They take seconds, and they failed after an hour.
- **A group stopped for want of memory goes on where it was.** It began again from its first test, eight times in one run.
- **The tests are listed four packages at a time.** `go test -list` links a package's test program to list it, and every package was asked at once: sixteen linkers of 200 MB, beside the other steps. Two continued runs reached their budget there and ended, no test having failed.
- **The temporary folder is the one the real-time scan leaves out**, from a worktree inside it too.

## Measured

Beside a full check on the same machine, so each is a bound and not a time:

| | before | after |
|---|---|---|
| `ir`, 244 tests, the sum of their seconds, the first three changes without the bound | 7,308 | 4,027 |
| a quarter of `ir`, 53 tests, with the bound too, on 6 processors | 1,089 | 477 |
| the share of that process the collector takes | 76% | 6% |
| `TestAMapEndsItsTexts` | 217 s | 18 s |
| the live heap at its end | 1.85 GB | 9 MB |

A run from scratch on this branch is owed, and is the next merge's.

## Paid and bought

| | |
|---|---|
| emitted text, proofs, refusals | none changed |
| compile time | not measured by itself |
| lines | the check about 250 more, the compiler about 120 |
| faults planted | 9, each seen by its test |
| made less general | a test that means the whole target must say so, `LoadTargetLayers` |
