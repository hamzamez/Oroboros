# The Go library's compile time: a load that read one file 328 times

Date: 2026-11-28. Owed by the Go library's night (the golib results), whose plain checks noted the
sweep's median at 1.39×, 2.50×, 3.25× and 3.74× the table, batch by batch, judging nothing; run at
hamza's word ("the machine is quite") at HEAD ab984252.

## The question

T = t(c) · m · κ · (1 + ε). A plain check runs the sweep under the compiler step's load, so its median
says nothing of t(c) alone; `-timing` fixes m and κ first. Did the night move t(c)?

## What failed first

**The timing check could not answer.** Its first run, on a quiet machine:

| | |
|---|---|
| the calibration | inside 1.15× of its 734 ms (quiet) |
| the sweep's median | **3.73×** the table |
| the verdict | "the machine is not quiet, so compile time is not judged" |

The rule reads a median past 1.25× as load. Its premise, unstated, is that a compiler change moves
few compiles, so the median is the machine's. The night broke it: one cost every Go compile shares
moved them all. The median reads the product t(c) · m, the calibration m alone; under a quiet
calibration a high median is t(c) or a load one core cannot see, and one observation cannot separate
two factors. The check said "not quiet" to both.

## Measured

**Serially, warm, the least of five, each binary in its own tree** (`dot.oro`, the gauntlet's
smallest source; gen at 68d54c29, the commit before the night, against HEAD):

| target | before the night | HEAD | with readVariant's memo | with both memos |
|---|---|---|---|---|
| Go | 132 ms | **275 ms** | 187 ms | **135 ms** |
| JavaScript | 91 | 84 | | 75 |
| JVM | 83 | 85 | | 73 |
| windows | 153 | 143 | | **100** |

Only Go moved, and only Go's target grew: 58 files where there were about 20. The profile placed it:

1. **`readVariant`, 43% of the compile**: a declaration whose result is `result.result(T, error)`
   is retracted (retract.go) through the variant it names, and `readVariant` found that variant by
   listing `lib/`'s directory (`ExactFile`), reading `lib/result.oro` and parsing it, **once per
   declaration**. The night's declarations are mostly fallible: **328 reads and parses of one file**
   a load.
2. **The reader's imports, 20%**: each `use result` in each target file (and again in each nested
   module) walked up to `go.mod` by `os.Stat` (`rootAbove`, twice per import), listed the directory,
   then read and lexed the imported file **twice**, once for its variants (`importedVariants`) and
   once for its set-valued functions (`importSetFns`): **180 reads** a load.

Both are functions of fixed files: within one load, a file's text is a function of its path, so
`readVariant` is a function of (LibDirs, path, name) and the reader's reads of (path, dir, root).
Memoizing a function is the identity on its answers. The memos:

- `Target.libForms`: a library module's forms by path, read once a load (`emit/retract.go`);
- `core.Imports`: each directory's root and each import file's tokens and variant names, **one per
  load**, passed down the loader explicitly (`LoadTarget`, `LoadTargetLayers` → `loadFragment`,
  `loadTargetDir`, `loadTargetFile`, `loadProvides`, `glueIn` → `core.ReadTargetSourceIn`). Never
  held by the package: a process may rewrite a file between two loads (a test's temporary module),
  and a package-level memo alive across a concurrent load would answer about the old text. A set
  function's body is still parsed per use, from the shared tokens, so no parser shares a tree.

One load now reads `lib/result.oro` **once** where it read it 328 times, and **4** import files where
it read 180 (`TestALoadReadsEachImportOnce`, which loads the Go target with each memo planted off and
requires the same declarations, definitions and uses, with more than ten times the reads).

**The timing check after the memos**: the calibration quiet, the median **1.40×** and then **1.42×**
the table. Paired serially against the pre-night binary, the worst of the sweep read the same:

| compile | before the night | HEAD with the memos |
|---|---|---|
| json/tree, Go | 1,745 ms | 1,724 |
| json/tree, windows | 2,145 | 2,112 |
| map/twosum, JavaScript | 437 | 423 |
| map/collatz, windows | 2,050 | 2,010 |
| callbacks/horner, Go | 288 | 317 |

so the 1.40× is the sweep's machine (every core at once; a package power limit is the candidate,
which a calibration pinned to one P-core cannot see), and horner's 29 ms is the night's forty files
read once each, under the rule's 250 ms.

## The check, mended

**A quiet calibration's high median is paired** (`cmd/check/quiet.go`, `compiletime.go`): the five
compiles whose ratio lies nearest the median are timed serially, pinned, against the baseline's
binary, where m is common to both sides and cancels. At 1.25× or more (`quietMedian`, the factor the
unpaired median was held to), the compiler moved the median, and the check says so for review,
listing the five with their pairs; below it, the sweep's load, and nothing is judged, as before, the
pair's figure in the sentence. Its witness, `TestAQuietCalibrationsHighMedianIsPaired`, with
`plantMedianUnpaired` (the old rule) failing it. Run on the tree with the memos:

> the median compile is 1.42x the table; paired serially against the baseline's binary (2e4ca10) on
> logical processor 7, the compiles at the median read 0.93x: the sweep's load, which one core cannot
> see, not the compiler

Before the memos it would have read Go's compiles at about 2×, the compiler named.

## What was not done

- **No `-accept` of the table.** The machine was not quiet by the rule's sweep, and the pair at the
  median, 0.93×, is no evidence an entry should move.
- The calibration does not see an all-core load. A second calibration, the same workload on every
  core at once, would measure what the sweep meets; not built, the pair answering the question it
  would raise.
- The fragment walk (`loadProvides`' `filepath.Walk` over every library root, fragments-2026-11-27's
  owed item) still reads every `.oro` file under `lib/` once a load; 10% of the remaining profile.

## Paid and bought

| | |
|---|---|
| compile time | a Go compile 275 → 135 ms (dot.oro, serial), 132 before the night; windows 143 → 100, JavaScript 84 → 75, the JVM 85 → 73; at the sweep's median 0.93× the baseline's binary, paired |
| run time, code size, emitted text, proofs, refusals | none: emission byte-identical (924 runs, 639 emitted, 285 refused; 14,575 of 14,627 operations, 1,936 of 2,239 loops) |
| compiler lines | `core` +105 net (Imports), `emit` +55 (libForms, the loader's parameter), a test of 80; `cmd/check` +110 and its test of 47 (the median's pair) |
| language lines | none |
| a rule made less general | none: the median gate judges more, a case it read as noise now paired |
