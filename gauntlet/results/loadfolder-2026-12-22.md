# A program's folder that says nothing of its target is no part of its load: 2026-12-22

The night's check of b6b40dd3 passed every step but one mark of time: `TestNoFalseClaimIsProven` took 322 s, 9 recorded. No claim of it was slow. Each compile loaded Go's library again, 0.57 s since Go's packages were joined, where a process is meant to load a target once ([checktrim](checktrim-2026-12-18.md)).

## The cause

A load was kept under its arguments and its files, and the first folder of both search paths is the program's own. A test writes each program to a new folder, so no two compiles of it had one key. The memo served a batch of the corpus and no test of small programs, and its comment said so.

## The rule

A load reads the program's folder in three ways: as a **layer**, for a folder or a file of a target's name; for the **fragments** in it (`provides`); and for a **module** that a declaration names. Where the folder answers none of the three, the load with it runs as the load without it, step by step, so they are one value, and only the two lists of folders
kept on the target differ. The first two are read off the folder before the load is asked for; the third off what the load asked, which it already records (`libForms`). A folder that does answer has a load of its own, as before, and so has a load that is refused, whose message names the folder.

## Measured

| | before | after |
|---|---:|---:|
| 53 false claims of an export's result, in one process | 34.7 s | 2.0 s |
| `TestNoFalseClaimIsProven`, whole | 322 s, in the night's check | 37 s, beside another check |

The rest of the compiler step is measured by the next check from scratch. **A person's compile is not faster**: a process that compiles one program loads once, and what Go's library costs it is the plan's item 3.

## Witnesses

`TestAProgramsFolderIsReadWhereItSpeaks`: a folder of each of the three kinds, and two of none, give the target that a load made alone gives, field by field; the two of none share one. `PlantFolderIsNoLayer`, `PlantFolderHasNoFragment` and `PlantFolderIsNotAsked` each lose what one folder says, and `PlantProgramsFolderKeyed` loads twice.
`TestTheLoadMemoChangesNoEmission` passes, its compiles the same as those of loads made alone. The first folder written for the third kind changed only the order of a variant's constructors, which nothing records, so its fault could not be seen; it has other constructors now.

## Paid and bought

- **Bought**: the time above, for every test that compiles a program of its own; fewer loads held at once in a test's process, each of Go's some tens of MB, not measured. **Compiler**: about 75 lines. **Language, refusals, emitted text**: none.
- **Paid**: the program's folder is read once more a load, its `.oro` files for the word `provides`.
