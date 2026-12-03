# Assessment: the plan of the separate tasks done, the JVM by the theory, and step 5 next (2026-12-03b)

The plan in force was [assessment-2026-12-03](assessment-2026-12-03.md)'s §5. hamza ruled the same day: "put separate tasks in
the plan and do them in the appropriate order". There have been 14 commits since it, and every item is done, settled or measured
but step 5 and the quiet machine's list. This assessment is written because that plan has finished.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 0, correct programs the old reducer refused (found by the check's own seed) | the cause | **Settled** ([stepbound](../gauntlet/results/stepbound-2026-12-03.md)): the programs end, their reduction is superlinear (to 18,000 steps a line), the evaluator answers all; the random test holds the evaluator to every program |
| 1, a Windows export's wide parameter refused by its reason | the reason, before any pass | **Done** ([wideparam](../gauntlet/results/wideparam-2026-12-03.md)): C's integers are S and U; `render(x ∈ 0..2^200)`'s refusal accepted |
| 2, the representation passes deleted, judged by α | α; the fusion | **α built** ([alpha](../gauntlet/results/alpha-2026-12-03.md)); **the fusion settled, not built**: the rung and the words act on disjoint supports (one function of 888 holds both rows, unrelated), so they commute, rho-research §12 |
| 2′, the Go printer's laws (B11) | a shift by zero, a folded value in an arm | **Done** ([printerlaws](../gauntlet/results/printerlaws-2026-12-03.md)), judged by Go's machine code; the third observation became item 5′ |
| 3, the windows `tree` without a clock | the cause | **Done** ([treeshape](../gauntlet/results/treeshape-2026-12-03.md)): a case of a case kept in a loop's body, a loop's exit releases joined; the scan the old compiler's loop instruction for instruction; the clock in Q |
| 4, the JVM's divisions by the theory | read, then the JVM by the theory | **Done, and further**: the reciprocal where the division is emulated ([reciprocal](../gauntlet/results/reciprocal-2026-12-03.md)); the theory's orders S's ([orderlaws](../gauntlet/results/orderlaws-2026-12-03.md)); the JVM by the theory with its printer's laws ([jvmlaws](../gauntlet/results/jvmlaws-2026-12-03.md)); the JVM printer's double word deleted down to its kernel ([jvmkernel](../gauntlet/results/jvmkernel-2026-12-03.md)) |
| 5, step 1's open items | each with its program | **Measured** ([random10k](../gauntlet/results/random10k-2026-12-03.md)): 10,000 random programs through the evaluator, none refused, none wrong; a callback writing two buffers refused by its reason, waiting for a program |
| 5′, the words' row of a residue by a cut | built if the algebra says so | **Settled, not built**: no host's conversion between S and U is an instruction |
| 6, step 3's 16 KB, then step 5 | the size | **Measured** ([trpsize](../gauntlet/results/trpsize-2026-12-03.md)): the text is TinyRetroPad's own code, sharing is done; **step 5 not begun** |

## 2. What this round established

**2.1 A law is applied where its algebra and its cost meet.** Three laws found their limits by measurement:
- **The reciprocal division.** It wins on the JVM, where the 2-by-1 division is emulated (0.44–0.57×), and loses on Go, where
  `DIVQ` is 10 cycles (4.1 ns against 2.4). That difference is now the target's data: `repr divide emulated`.
- **The case of a case.** It wins in a loop's body, where its time is paid once an iteration, and loses elsewhere, where
  outlining's space is (TinyRetroPad's bound).
- **A residue's row by a cut** has no objective at run time on any host, so it is not built.

**2.2 The theory took a second printer, and the deletion is the measure.** The JVM goes by the double word's theory. Its seven
exports are 0.85–1.04× the printer's own code, faster on divisions, and its printer's E code is down to the kernel, `ir` −183
lines. On the way the theory's own output met two laws every printer needs: a translated order is the signed one, and U's 0 is
its least element.

**2.3 Clockless judgement has three instruments now, each with its proof.**
- **α-equivalence**: a renaming is the same program.
- **Identical machine code**, or the same multiset of instructions: Go's `-S`.
- **A pipeline model**, `llvm-mca`, together with the machine code's shape.

Each says "no slower" by its form. The machine stayed busy all round, and every accept rested on one of them or on a one-window
comparison against the hand-written references' drift.

**2.4 The evaluator meets step 1's exit at its scale.** 10,000 random programs, none refused and none wrong, within the
generator's family (stated in random10k). The old reducer refuses some by its step limit, and the evaluator compiles them in half
a second.

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py 9181c30a HEAD`: overall **30.1 : 1** (30.0). The compiler grew 786 lines (`ir` +751, `emit` +35), the
tests 85, and the language's programs not at all.

The JVM's deletion (−183) sits inside that figure, against the new laws: `ir/thlaws.go` (+200), `ir/java/laws.go` (+210), the
reciprocal and the release join. The laws are the Go printer's, now the JVM's too, so their two copies are a candidate for the
shared plan (`ir/plan`). The balance still grows. Step 5 is where it turns, `core/reduce.go`, `cell.go` and `refine.go`
gone.

### 3.2 Precision and performance

- **Proofs**: 14,468 of 14,520 operations, 2,128 of 2,446 loops. Only `render` on windows moved them (wideparam): refused
  before any entry is decided, its proven operations leave both sides.
- **Run time**: the JVM's divisions faster by the theory, every other export within the noise; the JVM's generated tree 0.991×.
  The windows tree's scan is the old loop's by its machine code, unclocked.
- **Compile time**: noted, never judged (the machine busy); readonce's and rowsonce's `-timing` are owed.

### 3.3 Soundness: the round's findings

- **No wrong answer found**, among them in 10,000 random programs through the evaluator.
- **Correct programs refused**: by the old reducer's step limit (five random programs), now named, the evaluator answering them.
- **Refusals with no reason**: a Windows export's wide parameter (fixed), and the old compiler's two-buffer callback ("stored
  into after it has already been handed on"), which goes with the old compiler.
- **A wrong text caught before any test**: the JVM rename's first form dropped the `v` of a name (`final long v41 = 25;`).
- **Three planted faults went blind** as the JVM moved to the theory. They were re-homed to windows, where LLVM keeps E's joins,
  and to the kernel.

### 3.4 Process failures

- **A full check spent on bookkeeping again** (5d): plants unregistered and a `Func` field unaccounted. The precheck memory now
  names both tests.
- **Heredocs ate `\n` six times** in Go string literals inside Python scripts, and once a `\b` became a backspace in a regex.
  The rule exists (the Write tool for anything with escapes) and was not kept. Every script with an escape now goes through
  Write.
- **A measuring tool reported what it had not read**: the machine-code comparison's first filter dropped the instructions and
  compared headers. It was caught by printing how many lines it read. A comparison tool now reports its own count.
- **Two separate tasks were spawned as chips**. hamza: they go in the plan. They did, and were done in order.

## 4. What is left

- **Step 5**: the old compiler deleted. Before it, the evaluator's 40 listed differences: 25 LOST (ADR 0206), 10 GAINED, 5
  LESS. Then the book's chapters on reduction re-run, a new baseline, an assessment.
- **Step 4's exit as written**, "fourteen passes are two", against the measured commuting passes (rho-research §12): for hamza.
- **Owed to a quiet machine**: `-timing` for readonce and rowsonce, the windows tree's clock, the JVM tokenizer's slowdown.
- JavaScript's pair as a theory; the two-buffer callback at its program; the shared laws in `ir/plan`.

## 5. The next plan

In the order hamza set (a wrong answer first, then what a program needs), and the rewrite's (step 5 after 4):

1. **Step 4's exit, for hamza** (§6 below). Step 5 begins with whichever he decides.
2. **Step 5, the evaluator the compiler**, in sub-steps each with its check:
   - *(a) done for the corpus, (c) read* ([stepfive](../gauntlet/results/stepfive-2026-12-03.md)): three natives were misread
     (`Any` is a set), four cases state their sets (+38 operations proven), the book's seven sent to the book session (L29); the
     LESS a count per instance, no site lost.
   - (a) **the 25 LOST**: each program states its entry point's sets (ADR 0206), in the corpus and the book. A program's change,
     not the compiler's.
   - (b) **the 10 GAINED**: the book's chapters say what the evaluator proves and accepts (the book session, through the
     exchange).
   - (c) **the 5 LESS**: a definition inlined at each call counted once (step 3's counting).
   - (d) **`cmd/build` and `cmd/gen` by the evaluator by default**: the baseline regenerated, judged by the gate of ADR 0207 and
     α where the text is a renaming.
   - (e) **the old reducer, `cell.go` and `refine.go` deleted**, and every test that reads them restated or removed with its
     reason.
3. **The shared laws**: the Go and JVM printers' laws (fold, identity, rename) moved to `ir/plan`, one copy.
4. **JavaScript's pair as a theory**, the third printer's deletion.

Q. **For a quiet machine**, in this order: `-timing` for readonce and rowsonce; the windows tree's clock; the JVM tokenizer's
mid-run slowdown.

### Deliberately not next

- The fusion of the representation passes (commuting, rho-research §12).
- A residue's row by a cut (no objective at run time).
- The two-buffer callback, until a program asks.
- `-Oz` for TinyRetroPad: an objective, not a law; the program's to state.
- Any language feature.

## 6. For hamza

**Decided** (hamza, 2026-12-03: "(a) for step 4, and go ahead with step 5, follow the algebra where it leads"): step 4 is done
as the algebra has it, the rules written once and ρ one system, the passes' order immaterial, and their fusion not built; step 5
begins. Item 3, the printers' laws in one copy, was built while the question waited (`ir/plan/laws.go`, byte-identical).

1. **Step 4's exit.** rewrite-research §6 says step 4 is done when "fourteen passes are two". This round measured that the two
   passes still separate, the rung (ℤ) and the words (U), act on disjoint values in every program of the corpus, so they
   commute. Fusing them would change only the numbering, which α now accepts, and would delete one walk's driver, about 60
   lines. Two readings:
   - **(a)** Step 4 is done as the algebra has it: the rules are written once (`ir/rows.go`), ρ is one system with the levels'
     theorem, and the passes' order is immaterial. The fusion is not built.
   - **(b)** Fuse them anyway, for the letter of the exit, at about a day's work, judged by α.

   I recommend (a): the exit's intent was one decision and no order between the passes, and both hold now.
2. **Step 5's start.** It deletes the old compiler's reducer, the largest deletion of the rewrite, and changes what ships. The
   rewrite was agreed with its steps. If you want a word between steps, this is the place for it.
