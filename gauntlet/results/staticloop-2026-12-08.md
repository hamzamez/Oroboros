# A loop whose state stays static is run by staging, its run its proof (2026-12-08)

[ADR 0217](../../docs/decisions/0217-a-loop-whose-state-stays-static-is-run-by-staging.md), hamza (2026-12-08): "4, the run as its
own proof, go ahead and build it", on [staticloop-research](../../docs/staticloop-research.md) §5.

## The algebra

`loop` is the fixed point μF of its round F. Where the initial state s₀ and every location in scope are static, the
evaluator evaluates F at s₀, and where the round makes no statement, takes one edge and reaches a static state, again: the
value is Fᵏ(s₀) at the first exit, β applied k times. The run is its own proof: a finite trace from s₀ to an exit is the
proof that the loop ends from s₀, which is what termination asks here; size-change termination would prove it for every
entry, refuse the loops it does not see, and need a second staging (research §3). The fuel, 4,096 rounds, is the compile's
budget; a loop not ended within it, or a round that makes code, is staged as eval.md §4 stages it, nothing lost.

## What was built

- `eval.staticLoop` (`eval/loop.go`): the rounds in a scratch region each, a claim decided true no statement; the invariant
  decided at each state the run reaches; a refusal in a round left to the loop as code, so a false claim is refused in the
  decision's words; the exit's value and store taken.
- The count: a loop run is counted proven to end at its entry (`ir.Legality.Ran`, `Program.ran`), its operations no
  target's and not counted.
- `docs/spec/eval.md` §4 amended; ADR 0217.
- The differential: 16 cases whose loops now fold at their literal inputs made `// opaque` (`word-wide`'s inputs put in
  increasing order), so each still tests the targets' arithmetic; 5 with no inputs (`array-literal`, `loop-counter`, `match`,
  `narrow-from-wide`, `nulfree`) fold whole and now test the evaluator's run against their `expect:` lines.
- The book: chapter 1's `grow`, `kept` and `fact`, chapter 13's `zune-fixed`, `ones`, `digitsums` and `static`, chapter 14's
  `squares` regenerated; chapter 13 §13.10 retitled "Where staging stops in a loop" and its paragraph rewritten (the compiler
  runs a loop whose values are all known, the run the proof, the fuel); `ones` now counted proven, its prose says by what; the
  tour's three passages and chapter 14's say the loop was run, and what it is with inputs read at run time.

## What failed first

Measuring the prototype on the corpus found two defects of the shipping compiler, each fixed first in its own commit: the
JVM printer dropped a print whose value an alias folded ([foldeffect](foldeffect-2026-12-08.md)), and the browser refused a
loop starting at a constant past U ([pairseed](pairseed-2026-12-08.md)). Then a round's refusal was the run's, in the
evaluator's words (`main: a loop's invariant …` where the book has `claims-main: …`): a refused round is now the loop's to
decide as code. Then the check: eleven tests failed. Three were `-checked`'s: a program that traps at run time where a value
leaves the word was refused, the run having computed the value in ℤ and carried it whole to the word's sink, so under
`-checked` a loop is code (ADR 0217 item 7). Eight witnessed what the decision does with a loop over literals, and the loop no
longer reached the decision, so each planted fault was invisible: each stages every loop.

## Witness and planted fault

`eval/staticloop_test.go`, **TestALoopWhoseStateStaysStaticIsRun**: `sum(array { 1, 2, 3 })` compiles to no loop, counted one
loop proven; a static loop of 100,000 rounds, past the fuel, is code; an invariant false at the third state is refused; under
**`eval.PlantLoopNeverRun`** the sum is a loop again.

## Paid and bought

- **Emitted text**: 57 files accepted, every program whose loops read only what it wrote: `shoelace`, `magic`, `calendar`,
  `horner`, `ybc7289`, Stein's and popcount's at their literals, msort's `main`, the tour's and the chapters' examples; each now
  prints constants where it ran a loop. The gauntlet's 35 files byte-identical, its inputs read at run time.
- **Proofs**: 5,409 of 5,411 operations (the operations of a loop run by staging are no target's, so not counted) and 1,224 of
  1,308 loops (3 more proven: loops SCT does not see, at literal inputs, proven by their run).
- **Run time**: a program over literals prints its answer; not measured, its work gone.
- **Compile time**: noted 0.4–0.5× the baseline over the sweep (the machine in use), not judged; a loop is run up to 4,096 rounds.
- **Tests**: eight witnesses of the decision on a loop over literals stage every loop (fuel 0); `-checked` keeps its traps by
  item 7 (three tests had seen the run refuse a program that should trap).
- **Language**: a meaning: a loop whose values are all known is computed while compiling. The book's chapters 1, 13, 14 say so.
- **Compiler lines**: about 170 in `eval` and `ir`; the tests about 70; 16 differential cases marked.

## Not built

- A buffer as a static value where its contents are, so TinyRetroPad's dialog template (a loop writing a buffer) folds; the
  research's first motivation, next.
- On windows a definition the factoring keeps is called with constants a first staging had run (the tour's `triangle#kept(10)`):
  the second staging is the kept function's, correct and not folded.
- `eval.cstringsAt` stays: its refusal names the entry (`lpstrFilter[0][0]`) where the run's would name the loop's.
