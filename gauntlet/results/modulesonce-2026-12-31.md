# A module is looked for once, 2026-12-31

A compile of `text/expenses` read **2,208 files, of which 131 are different**, and listed 34 folders 483 times. Found in a profile of compiling again, where opening files stood beside the staging and the analysis.

## Why

A module's path names one file, or a part a target provides (`provides go shape/clock`), and never both (ADR 0166). So `next/csv`, found as a file, was sought among the parts too, which reads every file of its package: each of the modules of `next` a program reaches read the whole of `next`. It is quadratic in the library's size, and the library grows.

## What is built

Within one load the files are fixed, and what is read of them is a function of their paths: `core.Imports` says so and holds it, of imports, of roots, of folders. The search for a module went past it. It goes through it now: a folder is listed once, and a package is walked once for all that its files provide, each module's first file. Nothing is held from one load to the next.

| | before | after |
|---|---|---|
| `text/expenses`, files read | 2,208 | 365 |
| folders listed | 483 | 85 |

**A folder is listed once a load, too.** A load's key is of every file under its roots, and five passes of the load walked the same folders after it: 334 listings of 106 folders to print one line. What the key saw is what the passes read now (`core.Folders`, passed down the load). A walk of it is held to `filepath.WalkDir`'s, in order, errors and where it stops, by `TestAWalkOfWhatWasListedIsTheWalk` (`PlantFoldersListedEach`).

Compiling again, Go, medians of 7 in turn on a quiet machine, main's compiler against the batch's before the folders (with [argstack](argstack-2026-12-31.md)'s two changes in it):

| | main | batch | |
|---|---|---|---|
| `num/unitless` | 2,952 ms | 2,245 | 24% less |
| `text/expenses` | 2,035 | 1,737 | 15% |
| `lines/weblog` | 1,404 | 1,361 | 3% |
| `io/wc` | 163 | 155 | 5% |
| `hello` | 148 | 147 | none |

And what the folders add, medians of 25 in turn:

| | before | after | |
|---|---|---|---|
| `hello` | 147.1 ms | 135.6 | 8% less |
| `table/sieve` | 139.5 | 134.7 | 3% |
| `io/wc` | 149.9 | 144.6 | 4% |
| `num/deal` | 167.6 | 161.9 | 3% |

`TestAPackageIsWalkedOnceALoad` asks for a module by its file, by a part, by the first of two parts, on the farther root, spelled in another case, and one nobody has, and wants the answers of a walk of its own for each. `PlantPackageWalkedEach` walks each time.

## Paid and bought

| | |
|---|---|
| bought | the readings above |
| code size, proofs, refusals, emitted text | unchanged |
| compiler | a method, an index of a package's parts |
| not built | a compile makes two loads, of the target and of the program's own modules, and each has its memo |
