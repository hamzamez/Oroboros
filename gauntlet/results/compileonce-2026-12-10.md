# Each program compiled once by the check, its proven functions read from their text, 2026-12-10

hamza (2026-12-10): "isn't the check taking longer than it should? 25min, it feels like we are back to before the rewrite."
Measured: a run from scratch took 21½ minutes (emission 56 s, then the compiler step's 20 min 18 s bounding the rest),
against 22½ on 11-28, before the rewrite. The rewrite deleted 46,804 lines of the compiler and bought the check nothing.

## Where the time went

The check's work is the sum of its processes', since its steps finish together: about 45 process-minutes in the compiler
step's eight groups, and 20 in the `eval` step's four.

- **The `eval` step compiled every program a second time.** It was ADR 0207's gate, "the gate while the compiler is
  rewritten": for each of four targets, one process compiled every program of the outcomes and every file of the book one at
  a time, compared each with the baseline, and ran each function whose claims were proven. Windows took 701 s, Go 375 s, the
  JVM and the browser 54 s and 57 s (no book entries). The rewrite ended on 12-06 and the gate's list of differences,
  `eval.txt`, was empty, so its comparison of the corpus was the emission step's, made a minute before over the same 1,103
  compiles, in 56 s.
- **The compiler step is scheduled by weights recorded on 11-27**, before the rewrite: each `cmd/build` group was planned at
  380 s and took 6 to 9 minutes beside the gate's four processes.

## The algebra: one compile, every observer reads it

The check is a memoized function of the tree (check-research.md), and a compile is a value: each program should be
compiled once, and each observer read that compile. The gate had three observers, and they sort by what else reads the same
thing:

| observer | read already by | now |
|---|---|---|
| a corpus program's outcome and proof counts | the emission step, exactly (byte-identical, the counts pinned) | retired |
| a book file's outcome on go and windows (`book-outcomes.txt`, 1,376) | nothing: the book step checks each listing by its own command on one target | kept, compiled by `gen` in a pool of four |
| each proven claim run over ℤ, a host's call an oracle | nothing | kept, read from the compiles' own text |

`gen -claims FILE` writes each function the prover proves as it hands it over (`ir.ProveHook`, IR_A with its claims in it),
whether the compile is refused or not. The emission step passes it on every compile, the eval step on the book's, and an
index names each file's source and target; `eval`'s `TestGate` reads the index for its target, loads each program's search
path, and runs each function as the gate did (60 runs, seed 7, stopping early when nothing is seen). `needsEmission` gains
`eval`, so a reused emission verdict never leaves the oracle without its files. The round trip was measured first: msort's
functions run live and read back from their text saw 240 claims, 120 runs stopped early and 0 false, both ways.

**The oracle is shown able to fail** (`TestTheOracleFindsAFalseProof`): under `ir.PlantArmLengthUnchecked` a conditional's
table takes its first arm's length, `assert len(t) == 3` is proven of `if c == 1 { a } else { …one… }`, and the function,
printed and read back, runs to the claim false at c = 0. The first fault tried, appendlen's (a length kept across a host's
append), is invisible to it by design: the false fact is an assumption, and a run whose assumption is false is outside what
the proof says and set aside. The oracle checks that a claim follows from its hypotheses, not the hypotheses.

## Found on the way: the IR's text did not read back for a string that is not NFC

The oracle failed at once on the book's `text/looks.oro` on windows: its proven functions did not read back, the text not
NFC. A string is a sequence of scalars, and `"e\u{301}"` (e and a combining acute) is one; the IR printer wrote it as itself,
and the reader takes NFC text alone (core-0 §1.1). The printer must be a section of the reader, read ∘ print = id, so it lands
in NFC: a string that is NFC is written as itself, its quotes composing with nothing, and one that is not has every scalar
past ASCII escaped. A second path then failed the same file: a claim's `what`, its sentence quoting the program's string,
was written by Go's `strconv.Quote`, whose escapes (`‍`, `\x01`) the reader does not take either. So the IR's text had two
encodings of a string and one was a section of its reader; every string it writes (a claim's texts, a name, a callee, a
struct's type, a variable of a formula) goes through `quote` now. Planted: `PlantStringUnescaped` writes a string as itself,
and `TestAStringReadsBackWhateverItsForm` sees it not read. ADR 0038's premise, the text read back exactly, held only on
the corpus, which has no such string; `gen -ir` of any program with one wrote a file nothing could read.

## Paid and bought

| | |
|---|---|
| check time | the eval step 11m48s → 2m47s alone (`-only emission,eval`; the oracle 15 s on go and 23 s on windows where the gate took 375 s and 701 s), 4m39s beside the rest; **a run from scratch not shorter**: emission 39 s and the compiler step 20m43s, 21½ minutes as before (§ below) |
| compile time, run time, code size | none changed: emission byte-identical |
| compiler lines | cmd/gen +17 (`-claims`), ir +20 (`quote` for every string, NFC), cmd/check +110 −30 (the eval step) |
| test lines | eval's gate 150 → 140, rewritten; the oracle's fault and the string's round trip, +90 |
| refusals changed | none; a program with a string that is not NFC now has IR text that reads back |
| faults | 2 new, `PlantStringUnescaped` and `PlantAcceptReusesEmission`; the oracle shown able to fail through an existing one |

## Found on the way: an accept of a tree that had passed could not run

`-accept -retest`, to re-record the weights after the full run passed, was refused: "the emission step did not run". Since
11-30 an accept reuses verdicts as a plain run does, and the memo reused every step whose key was unchanged, emission
included, though an accept keeps that run's emission as the baseline. timing-2026-12-03 had found this for `-timing` and
exempted it alone. The rule is one: a step the run itself requires is never a verdict reused, `requiredStep` (keys.go), for
`-timing` and `-accept`, on both emission steps; planted, `PlantAcceptReusesEmission` (TestAnAcceptRunsTheEmissionStep).

## What did not move: the compiler step bounds the run

The estimate was 15 minutes, the gate being 30% of the check's work. The run from scratch took the same 21½: the compiler step
took 20m43s, its eight groups longer than before (ir's second 4m0s → 10m32s), the freed processors taken by the steps beside
it. So the wall is the compiler step's tests, 1,171 of them, 4,515 s of test time in this run, and 25 tests take 46% of it:
- property tests over random programs with an oracle: TheLoopRulesAreSound 198 s, TheLimbRungKeepsEveryAnswer 150 s,
  TheBigSelectionKeepsEveryAnswer 122 s, the word and shift selections 79 s and 60 s;
- a memo's equivalence, the corpus compiled with it and without: TheAnalysisMemoChangesNoFact 100 s, TheBodyMemoChangesNoFact
  80 s;
- the integer libraries: ARationalOfAnySize 193 s, KNStarIsInTheTriplesDigit 155 s, the theories checked on their targets;
- this round's own census and witnesses: 195 s together, a cost of this round's. The census's two were O(faults × text), a
  pattern per fault over every test or source file; each fault's pattern is now asked of the lines that name it, indexed in
  one pass: 92 s and 60 s → 0.19 s and 0.15 s, the same classification (each still names a fault planted unread).
Each is read next by what it observes and whether another step reads the same compile, as the gate was.

With the census's two made linear and the weights re-recorded, a run (not from scratch: some packages may be answered by Go's
test cache) took emission 51 s and the compiler step 16m38s, about 17½ minutes; the next run from scratch is the comparison
with 21½. **It was run on the quiet machine (2026-12-10, 23:12 → 23:30): 18 min 11 s from scratch**, the compiler step
17m27s, against 21½ before the gate's retirement and 22½ before the rewrite. What remains is the heavy tests one by one: most observe something nothing else does (a planted fault's witness, a
program on four targets), and their cost is compiles repeated under faults where a refusal alone is asked (ARationalOfAnySize
compiles its program five times more under faults, three on windows). Owed, test by test.

## Owed

- **The oracle has no model of a global**: a table of constants is static data (ADR 0209), and a run stops at its read
  ("an operation, global"), so a proven function reading one is run only up to it. The old gate had the same gap. How many of
  the 4,334 functions it cuts short is to be counted, then the model given the global's value (the text would carry the
  program's globals).
- The compiler step's weights re-recorded from this run (`-accept -retest`).
