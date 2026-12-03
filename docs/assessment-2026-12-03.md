# Assessment: the double word's kernel, the rows' rules once, and the levels' theorem (2026-12-03)

The plan in force is [assessment-2026-12-02c](assessment-2026-12-02c.md)'s §5, with hamza's decisions since:
- readonce's option (a), "tell the book session first";
- the windows tree, "try LLVM first";
- "the machine is not going to be quiet for a while", so no clock;
- "go ahead with the rewrite, follow the algebra", and "go ahead with move 5".

There have been 29 commits since it, and the rule's limit is 30. hamza's word of the same day, "put separate tasks in the plan
and do them in the appropriate order", is why §5 now carries what the round set aside, in its place in the order.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, the Go printer's E code deleted but the kernel | three shapes first, then the deletion | **Done.** A function `-checked` traps ([checkedheld](../gauntlet/results/checkedheld-2026-12-02.md)), an `if` in E a join on every target ([ifjoin](../gauntlet/results/ifjoin-2026-12-02.md)), a division by a run-time word ([divw](../gauntlet/results/divw-2026-12-03.md)), the shifts and or ([eshift](../gauntlet/results/eshift-2026-12-03.md)), an inlined callee's verdicts ([heldcopy](../gauntlet/results/heldcopy-2026-12-03.md)); then the deletion, −325 lines ([gokernel](../gauntlet/results/gokernel-2026-12-03.md)), the theory at constant digits ([dspec](../gauntlet/results/dspec-2026-12-03.md)), the kernel's product in its rows ([krow](../gauntlet/results/krow-2026-12-03.md)). |
| 2, the JVM's U operations, then the JVM by the theory | measured, then taken | **The first half done**: `int` and `long` per value by a minimum cut ([jvmint](../gauntlet/results/jvmint-2026-12-03.md)), no cost on the JVM's gauntlet. **The theory not taken**: still 1.11–1.20× on its divisions ([jvmtheory](../gauntlet/results/jvmtheory-2026-12-03.md), krow). |
| 3, step 4's rewrite once over S, U, ℤ | the rules once, the passes deleted | **The rules once, done** ([rowsonce](../gauntlet/results/rowsonce-2026-12-03.md), moves 1–5): the order, ring and declared-position rules written once (`ir/rows.go`), the words and the rung their instances, ρ one graded system, and the theorem E′ = P ∖ Z. All byte-identical. **No pass deleted**: one walk renumbers every program (rho-research §10). |
| 4, a value read once at its read on Go | judged by the emission check | **Done** ([readonce](../gauntlet/results/readonce-2026-12-03.md)): Go's inliner cost of `double-word`'s exports 95–331 → 27–164, `fits` and `overflows` inlinable again, run time within 1.1% on the gauntlet; the book's 19 chapters regenerated (exchange L24–L25). |
| 5, the windows `tree` 1.10×, 16 KB, step 5 | | **Localized, not closed** ([tree](../gauntlet/results/tree-2026-12-03.md)): the same blocks, and the limit tests are falsified as the cost (`llexp4` is no faster with them hoisted). 16 KB and step 5 not begun. |

## 2. What this round established

**2.1 The Go printer holds the double word's kernel alone.** Every shape of E the corpus and the tests write is the theory's on
Go:
- traps, joins, quotients by a run-time word, shifts and or;
- the kernel is a sum, difference or product of two words read back as two digits, and the 2-by-1 division;
- an instance at constant digits is its partial evaluation, each constant owed in its digit's set (`PlantDoubleConstUnowed`).

The printer lost 325 lines and gained nothing back. `m7` runs at 0.83× of the old code, and no export measured is slower.

**2.2 Representation by optimization, where the cost is a cut.** The JVM's `int` against `long` per value is a minimum s-t cut:
the cost of a conversion is submodular (Potts), so the optimum is exact and polynomial (Dinic). It is the first choice of ρ made
by an optimization rather than a rule, and it cost nothing measurable.

**2.3 The rows' three rules are one engine, and ρ one system.**
- The words (S, U) and the rung (S, ℤ) are instances of the order rule, the ring rule and the declared position, over a chain of
  two rows. What differs is named in the instance:
  - which values a row admits;
  - how a value moves up and down the chain;
  - how each writes its call.
- The bit operations stay each instance's own, by the algebra: the rung's chain has no residue map down from ℤ.
- The graded system holds every level, and the theorem (rho-research §11) says what the passes' order computes. The double
  word's selection after the rung is its prediction less the rung's, E′ = P ∖ Z, because every edge of E's rules is an edge of
  the rung's closure. A component of P that the rung reaches goes to ℤ whole.
- The levels do meet: the witness holds x·x in ℤ beside y = p / 2⁵⁰. The corpus only never showed it. The passes in their order
  already read the one least solution.

**2.4 Go's inliner reads source, so the printer writes expressions.** A value read once is written at its read, by five laws:
- β for a let;
- a closed value folded;
- an identity;
- a copy as a rename;
- a chain of conversions as its last.

The inliner's counts halve, and the run time is the same within the machine's drift.

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py a36c604e HEAD`: overall **30.0 : 1** (29.7). The compiler grew by 1,409 lines (ir +1,322, emit +87),
the tests by 131, and the language's programs not at all (5,193).

The Go printer's deletion (−325) is the round's first: it is what the theory was for. The rest of the growth is the theory's
expansion and the rows' engine.

The rewrite's measure is still deletion. No representation pass is gone yet, because the one walk that would replace the four
renumbers every program, and the baseline's accept rule asks for "no slower", which needs a clock (§5 item 2 answers that
without one).

### 3.2 Precision and performance

- **Proofs**: 14,468 of 14,520 operations and 2,128 of 2,446 loops (14,488 of 14,540 and 2,139 of 2,457 before
  wideparam-2026-12-03: `examples/big/render.oro` on windows is refused by its reason before any entry is decided, so its 20
  operations and 11 loops, all proven, leave both sides of the counts).
- **Run time**: on Go, every changed export is even or faster (`m7` 0.83×). On the JVM there is no cost (the cut, 1.005–1.006×
  on the JSON cases); the theory there is 1.11–1.20× on divisions, so it is not taken. The windows tree is still 1.10×.
- **Compile time**: judged on the quiet machine once this round (timing-2026-12-03), with none slower and 24 faster, after dspec
  and krow. Since then it has been noted and not judged: readonce and rowsonce are owed a `-timing` run.

### 3.3 Soundness: the round's findings

- **No wrong answer found.**
- **A correct program refused** on Go, a signed quotient at −2⁶³ (heldcopy, `sgnr`), fixed. An unsigned parameter was likewise.
- **A refusal with no reason**: a Windows export's parameter past the word is refused, as finding 113 decides, but by the
  compiler's internals ("a lt of [-inf, +inf] against [0, 2⁶⁴ − 1]", "the body yields Array(Int)"). It is on the plan (§5 item 1).
- **A fault no test had caught**: 5c's first form emptied the words' set after `solve`. Every large compile then looped on
  refusals (`popcount` 1,247 s, 1.7 GB), and the check's memory budget stopped it.
- **An inlined copy keeping its callee's Held** had been unexercised (heldcopy): the copy's verdicts are now decided at the site,
  `PlantInlinedHeld` its witness.

### 3.4 Process failures

- **The memory budget caught what the tests did not** (5c). A change to how a pass reads its own sets is now prechecked on one
  large windows compile, timed and its memory read, before the check.
- **The book regeneration tool truncated listings twice**, once by an end anchor and once by a tie. Each time it was restored
  from `HEAD` and redone. A tool that rewrites prose now prints the listings it changed, and the diff is read, before it is
  trusted.
- **A full check spent on bookkeeping** (5d): two new plants not registered (`go run ./cmd/plants`) and a new `Func` field not
  accounted in the analysis key's test. The precheck of a step that adds a plant or a field now runs `TestEveryPlantIsRegistered`
  and `TestTheAnalysisKeyHashesEveryField` with its own tests.
- **A heredoc ate backslashes again** on the round's first scripts. Python scripts are now written to the scratchpad and run
  with `-I`.
- **Two separate tasks were spawned as chips for other sessions**, the Windows refusal and the JVM tokenizer's slowdown. hamza:
  they go in the plan. They are in §5 now, and the rule is in memory.

## 4. What is left

- Step 4:
  - the passes deleted;
  - the JVM by the theory (its divisions);
  - JavaScript's pair as a theory.
- Step 3's 16 KB, the windows `tree` 1.10×, step 5.
- Step 1's open items (rewrite12): sets as data, resolution with lines, a callback writing two buffers.
- Owed to a quiet machine: `-timing` for readonce and rowsonce, the tree's clock, the JVM tokenizer's slowdown mid-run.
- The plan of assessment-2026-12-01 waits for all of it, as agreed.

## 5. The next plan

In the order hamza set (2026-11-28: a wrong answer first, then what a program needs; and the algebra's), each item's emission held
or its change accepted with its reason:

0. *Settled* ([stepbound](../gauntlet/results/stepbound-2026-12-03.md)): the old reducer's work is superlinear on them, the
   evaluator answers all 28, and the random test now holds the evaluator to every program. As found: **Correct programs the
   reducer refuses by its step limit** (found 2026-12-03 by the check's fresh seed, on the plan by hamza's
   rule): `TestRandomProgramsAnswer` with `ORO_SEED=729277212142` meets five random programs whose reduction does not end within
   the step limit, a `build` inside a loop's body (seeds 729277212145, …149, …154, …155, and the fixed seed 105, refused on every
   run). Present at 879f4290, before the JVM step. A program's reduction is a measure that should decrease (noend-2026-11-17:
   every loop of the compile has one), so either a measure is missing or the step limit is below what these programs need: the
   reduction's work measured on them first, then the cause.
1. **A Windows export's parameter past the word refused by its reason** (finding 113, ADR 0147). The refusal comes first,
   before any pass meets the parameter, naming the parameter and its set. A test checks the three programs that met it, and a
   planted fault removes the early refusal. A refusal must state its reason, so this comes before any new work.
2. **The passes deleted, judged by α-equivalence.** The one walk over S, U, ℤ renumbers every program, and a renumbering cannot
   change run time: two texts equal up to a bijection of their value names are the same program.
   - So `cmd/check` first learns to compare an emitted file modulo renaming: a canonical numbering of each printer's names in
     order of first appearance.
   - An accept whose every difference is α-equivalent is then "correct and no slower" by its form, with no clock. Its planted
     fault is a real change hidden behind a renaming.
   - Then the walk, and the words, double, rung and pairs passes deleted as its instances take them over.
   - *Built*: α ([alpha](../gauntlet/results/alpha-2026-12-03.md)). *Settled, not built* (rho-research §12): the rung and the words
     act on disjoint supports (one function of 888 holds both rows, with no statement relating them), so the two passes
     commute. Their fusion changes only the numbering, buys one walk's driver, and is not built.
   - **With it, the Go printer's laws completed** (the book session's B11 observations, 2026-12-03): a shift by zero is the
     identity (`(v17 >> 0)` in chapter 13's wide sum, `(v9 >> 0)` in chapter 14's), a closed sum folded on both sides of a
     conjunction (chapter 7's `(v0 <= (50 + 5))`). Each is a law the printer applies, so it changes emitted text only. The
     third, the high word's `uint64 → int → + → uint64` each trip, is no printer law: the words compute that residue in S
     because their choice is by supply alone, and a residue's row is free. It is item 5′. Since Go's compiler already applies
     each, each is judged without a clock, by Go's machine code being the same (`go build -gcflags=-S`).
3. *Done* ([treeshape](../gauntlet/results/treeshape-2026-12-03.md)): the scan's loop made the old compiler's by two laws,
   checked by its machine code and `llvm-mca`; the clock is in Q. As planned: **the windows `tree`, without a clock**: the dynamic instruction count block by block, the optimized code's instructions
   times the instrumented profile's counts (`prof-old`, `prof-new`), old against `llexp4`. Counts are deterministic.
4. *Read and built* ([reciprocal](../gauntlet/results/reciprocal-2026-12-03.md)): a quotient by a constant is the reciprocal's
   product where the division is emulated; the theory's orders S's ([orderlaws](../gauntlet/results/orderlaws-2026-12-03.md)); the
   JVM by the theory with its printer's laws ([jvmlaws](../gauntlet/results/jvmlaws-2026-12-03.md)); and the JVM printer's double
   word deleted down to its kernel ([jvmkernel](../gauntlet/results/jvmkernel-2026-12-03.md)), `ir` −183 lines. As planned: **the JVM's divisions by the theory**: why `q7`, `m7` and `three_quarters` stay 1.11–1.20×, read by the algebra first (the
   2-by-1 division's form against `Math.multiplyHigh` and `divideUnsigned`), then measured in one window.
5. *Measured* ([random10k](../gauntlet/results/random10k-2026-12-03.md)): 10,000 random programs through the evaluator, none
   refused, none wrong; the two-buffer callback refused by its reason and waiting for a program; sets as data and resolution
   with lines asked for by nothing yet. As planned: **Step 1's open items**, each with its program: sets as data, resolution with lines, a callback writing two buffers.
5′. *Settled by the algebra, moved to "deliberately not next"*: on every host the words pass runs on (Go, the JVM, LLVM) S and U
   are the same 64 bits and a conversion between them is no instruction, so the cut's objective is the text alone; JavaScript,
   where U is a pair and a conversion costs, does not run the words pass. As planned: **The words' row of a residue by a minimum
   cut** (B11's third observation). A value computed modulo 2⁶⁴ (`wrap`) has the
   same integer in S and in U, so its row is a choice. The choice that converts least is a minimum s-t cut, Potts' cost, as the
   JVM's `int` and `long` already are (jvmint-2026-12-03). It is judged by Go's machine code, then a clock for windows.
6. Step 3's 16 KB: *measured* ([trpsize](../gauntlet/results/trpsize-2026-12-03.md)): the 28 KB of text is TinyRetroPad's own
   code; identical folding finds one pair, LLVM already merges the field copies, `-Oz` is an objective and no law; step 3 at its
   end by hamza's criterion. Then step 5.

Q. **For a quiet machine**, in this order:
- `-timing` for readonce and rowsonce;
- the tree's clock on whatever item 3 finds;
- **the JVM's generated JSON tokenizer slowing mid-run** (jsontok-2026-11-19: the process's age). Whether the gauntlet's JVM
  ratios were measured in one window is still owed.

### Deliberately not next

- JavaScript's pair as a theory (the JVM's is taken now, jvmkernel-2026-12-03): the next printer's deletion, when its turn comes.
- The words' row of a residue by a minimum cut (item 5′): no host's conversion between S and U is an instruction.
- E′ read off P ∖ Z by origins instead of decided again. It saves the solve alone, and the second decision checks the theorem on
  every compile.
- Any language feature.
- The plan of assessment-2026-12-01.

## 6. The one sentence

The Go printer holds the double word's kernel alone, and the rows' rules are written once with ρ one system whose meeting levels
the passes already resolve. What is left of step 4 is deletion, and a renaming judged by α-equivalence needs no clock to accept.
