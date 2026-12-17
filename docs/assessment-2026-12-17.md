# Assessment: the digits of π near Go's, the prover lighter, and faults the random runs found (2026-12-17)

Taken because 29 commits have passed since [assessment-2026-12-15](assessment-2026-12-15.md) (8ad04f38), and the rule is ten days
or 30 commits. It scores the plan set on 2026-12-15 in CLAUDE.md.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, the book's compiler faults 318 to 324 | **Done** (c4ae1f3f): rows are classes of tables, a row's length its table's, a rotation by a variable on the browser |
| 2, ownership's step 4 and the reuse inside K(ℕ\*)'s instances; π at 6,000 digits measured and profiled | **Done, and π taken much further**: Go's passes read the modes (201101d7). π on windows went from 2.4 times Go by hand to **1.05–1.08**. The steps were one allocator for every region (ADR 0244), the frame and the record built and then removed for it (ADR 0245), Algorithm D in place for every division, and a round's storage handed to the next before its last branch |
| 3, the run with storage models a host's calls | Not begun |
| 4, a refusal that finds its counterexample | Not begun |
| 5, a map's values of any size | Not begun |
| 6, Go's packages | None this round |
| asked by hamza: why the check takes 40 minutes, and a better way | **Done**: the planted faults are the daily run's again, with a guard (`TestEveryFaultAsksWhetherItIsDue`, 431 left to convert); the prover allocates 38% less (125 → 77.7 GB on its heaviest tests); and the check measured from scratch is bound by the processors, not memory (checkgc) |
| found: faults the random runs met in the round's checks | **Done, five**: a join in no row, a value nothing defines, a lost copy, a square's envelope, a lost token |

## 2. What this round established

- **One allocator is the frame and the record.** The process heap's per-class free list is LIFO, so it serves a call's
  temporaries as a stack would. The frame and the record were built, measured at nothing their code did not cost, and removed
  (ADR 0244, 0245). A cost that looked like the allocator's was code placement: the gauntlet's harness now aligns functions and
  branch targets, and timings are taken over several layouts.
- **A division's state is one buffer.** Algorithm D's step writes its window in place, and the library has one Algorithm D, not
  two. Read and write at one place, LLVM folded them into one `sbb` on memory, and a chain through memory made the step slower;
  the next word read a step ahead is the fix. The rest of the division's gap is Go's recursive division (Burnikel–Ziegler), an
  algorithm not built.
- **A linear form is a vector.** The prover's terms were maps and big integers; as the free ℤ-module's canonical form, a sorted
  vector of word-sized coefficients, every sum is a merge. With the search copying no work list, the trail saving what changed
  and the pivot writing its row in place, the prover's heaviest tests allocate 38% less, and compiles run at 0.70 times their
  baseline on the quiet machine.
- **A theorem's premise can be broken by a later decision.** rho-research §11's E′ = P ∖ Z rested on need passing through every
  name; ADR 0234, two weeks later, stopped it at a name an arm proves a word, and a join fell into no row. The repair applied
  ADR 0234's own rule at the double word: a π is a value, and its row is its fact's.
- **What reads the text cannot see what was meant.** W12 proves tokens linear on the IR as written; a rewrite through a stale
  pointer left the text consistent and a cell lost. The run with storage found it, and only a trace of the one cell named it.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 8ad04f38 HEAD`: **26.2 : 1, unchanged**. The compiler 153,400 → 153,712 lines (`ir` +728, `presburger`
+131, `emit` −335, `core` −285), the tests −204. The language's programs **5,862 → 5,862**; the acceptance programs unchanged; the
largest still `trp/window.oro`, 224 lines. **For the second round running, no program was written.** The last assessment named it
as the next plan's first correction, and the plan put programs third.

### 3.2 Precision and performance

- **Proofs**: 6,035 of 6,037 operations, 1,349 of 1,467 loops, as at the round's start.
- **Compile time**, judged on the quiet machine (timing-2026-12-17): **0.70 times the baseline**, 81 compiles faster. One is
  confirmed slower: `examples/io/roundtrip.oro` on windows, 3.2 times its baseline of 2026-11-23. Of it the round added 0.9 s (a
  fixed point computed twice, fixed); the rest predates the December rewrite and is owed.
- **Run time**: π on windows at 6,000 digits, **2.4 → 1.05–1.08 times Go by hand** (479–494 ms against 440–456), code placed
  alike. The kernels against Go's assembly: a product by a word on a par; a sum within 1.23; a quotient by a 496-digit numeral
  1.91, by Go's recursive division.
- **The check**: 40 minutes for a base change at the round's start, 23–30 now. A re-run after one failed package takes 4–7
  minutes, against the whole run before.

### 3.3 Soundness: the round's findings

**Older than the round, found and fixed in it**, each by a random program in a check:
- a join of two words' values left in no row (TestRandomGuards, two seeds), refused as "held in the UNSIGNED word";
- a value nothing defines after the double word's ring (TestRandomResiduesAnswer), an internal message;
- a square plus 3 as a divisor refused, its envelope past the procedures' integers (TestALoopsIntegersGoRound).

**Made in the round and found in it**:
- a loop variable taken by a choice beside the next round, owned by no one (a copy weighed by its join alone);
- a token lost by a stale pointer. It is latent under the arms' rule too; the round's node rule made it frequent.

None of them is a wrong answer: a refusal of a correct program, an internal message, or storage lost. None was found by a test
written for the change that made it. All five were found by the random runs, each failing a check that had nothing to do with
it.

### 3.4 Process failures

1. **The tree edited while a check ran on it.** Temporary probes in ir/ and a fix in ringdouble.go; the run built a half-edited
   tree and was lost. Now a memory: debugging goes in a worktree while a check runs.
2. **A leak called older without bisecting.** Checked only at the commit before the copy step, it was the morning's token step's.
   That cost a reversal and its re-measurement before the night's trace found the true cause.
3. **A number given before reading the code.** "45 minutes" for an accept, where the check's package memo made it 16.
4. **A benchmark measuring something else.** The sum "faster than Go" was dominated by a remainder taken every round; a running
   sum showed the kernel at 1.23 times Go's.
5. **Two algebraic guesses before the refusal's own words.** Congruent places and even monomials as squares, both sound and both
   beside the point: the refusal's `known:` line named a bound of 10⁶³⁰.
6. **A form chosen by the algebra without its realization.** The product by 2ᵏ as a shift is cheaper as two word shifts. On this
   layer it was a double word's variable shift, slower than the product it replaced. One form, refused, ran a compile to 794 s of
   CPU through the inlining fallback.
7. **The frame and the record built, then removed**: a day of building that measurement first would have saved. ADR 0245 says so.

### 3.5 Direction

The standing measure moved most: π from 2.4 to 1.05–1.08 times Go by hand. What is left of it is algorithms not built (Karatsuba
in place, recursive division) and one fusion (`<<` under `mod 2ⁿ`), not the memory model. The check is faster, and is now bound by
the processors and its longest groups. But the language's programs have not grown in two rounds, and the analysis grows without
programs to demand it. The next plan puts a program first.

## 4. The decisions

ADR 0241 to 0245. 0241 and 0242 are reversed by 0245; 0243 (reuse on Go and the browser where storage is mutable) and 0244 (one
allocator) stand. hamza's this round: the frames' four questions agreed, the numerals' reuse not for now (0243); "follow that path"
(0245); the planted faults the daily run's, enforced rather than remembered; the check's speed by the better design, the prover's
representation rewritten. The instructions' flag waits for its ADR and hamza's default.

## 5. The next plan

By dependence, a wrong answer first, and **a program first among the rest**:

1. **A program that weighs on the language**: a map's values of any size, by Catalan's numbers (the counting of binary trees,
   memoized by size), written in J first, with what fails named before anything is built. Then Go's packages, a program
   needing each.
2. **roundtrip's compile, 3.2 times its baseline**: bisected over the 692 commits since, and fixed where it is the compiler's.
3. **The digits of π, the last 5–8%**: the fusion of `<<` under `mod 2ⁿ`, then the products by 2ᵏ as shifts; the subtractive
   Karatsuba in place, which the product (4 times Go's at 10,000 words) and a recursive division both stand on.
4. **The run with storage models a host's calls**, so a program that prints runs to its end under it.
5. **A refusal that finds its counterexample**: the quick decision's model is in hand.

And small, when by: the 431 tests that switch a fault on without asking `Due`, heaviest first; the law test's seed 175042622890;
the judge's believed range under a restated test.

### Deliberately not next

The plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the
check's memory claims and `GOGC` (measured, not the bound: checkgc); the prover's remaining allocation (5–8% a site, no
measurement asks).

## 6. For hamza

1. **The plan of §5**, a program first. Nothing in it changes the surface.
2. **The instructions' flag**: a machine's fact declared, absent, or tested by the run. Its ADR is to be written; the default (an
   x86-64-v3 member by default, or v1 with a run-time test) is yours.
3. **Push**, when you like: main is at 854ffb0a, which passed the check from scratch. The branch is ahead by the token fix, the
   compile-time step and the shift's measurement, each checked; the next merge waits for its run from scratch.
