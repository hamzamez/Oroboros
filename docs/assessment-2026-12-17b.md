# Assessment: a program that weighed on the language, the plan finished, and three faults the checks found (2026-12-17, the second)

Taken because the plan set this morning by [assessment-2026-12-17](assessment-2026-12-17.md) has finished: each of its five items
built, measured, or measured and dropped. CLAUDE.md's rule is an assessment when a plan finishes. 14 commits since f54c5b9d.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, a program that weighs on the language: a map's values of any size, then Go's packages | **The map's values done** (8993c371): Catalan's numbers by a memoized map on every target. A map's values are a table's element class; on windows a map of numerals is a map of indices into a table of them, so ownership needed nothing new. Found on the way: a map literal's values read as the word (a false fact, refusing a true claim). **Go's packages: none** |
| 2, roundtrip's compile, 3.2 times its baseline | **Done** (e8c4c960): no bisection needed, the profile named it. Ownership's `chain` was rebuilt at every call; memoized, 5.60 → 2.94 s at one core, equal to the baseline unpinned |
| 3, π's last 5–8% | **Partly**: the ring's multiply-accumulate by a word, s + a·k in one pass (dbc3e92b), π 1.10–1.13 → 1.06–1.07 times Go by hand in one window; the schoolbook row's read made plain (d2239ada), Catalan 1.47 → 1.28. **Measured and dropped**: the product by 2ᵉ as a window (four forms, 5–11% slower in π), the multiply-accumulate of two numerals (correct, no faster), the row's terms reordered (nothing). Karatsuba in place: no measured program reaches it. The instructions' flag waits for hamza |
| 4, the run with storage models a host's calls | **Done** (ae4a4bd9): a C host function nondeterministic within its declared set; the corpus's runs to their end 408 → 593, none leaks |
| 5, a refusal that finds its counterexample | **Done for what is known** (b99e3191): `false at:`, a model of the known facts with the goal negated, in the program's names. Checking it by a run is not built |
| found: faults the checks met | **Three, fixed**: the mask root's re-rooting (made this round, a refusal on Go); the judge's reading of `x <= x` (since 2026-12-14, a checker's false alarm); the storage run's per-call budget (a cost) |

## 2. What this round established

- **A program weighs on the language when the language cannot say it.** Catalan's numbers in a map were refused for a word's
  value; the algebra (a map is a table by its own domain, ADR 0189) made it a class like any other, and on windows a
  factorization m = t ∘ m′ made every rule of a table of numerals the map's. The design note had planned value cells with
  rules of their own.
- **A profile before a bisection.** roundtrip's 3.2 times was one function rebuilt at every call, found in a minute's profile;
  the planned bisection over 692 commits was never run.
- **What a probe measures is the probe.** cycles.py put HeapAlloc and HeapFree at a third of Catalan's run; removing every
  allocation changed nothing, the probe's own cost per call having made the share. A kernel's gap is now read off its machine
  code (two carries through one flags register), not a share.
- **The multiply-accumulate is the ring's own operation.** s + a·k in one pass, its difference of two signs the sum with the
  complement (never below 0), one table so the token stands: π's three sums of a product by a word are one each.
- **A refusal's values are a model of an abstraction.** The quick decision's model satisfies what is known and falsifies the
  goal; it is a counterexample to the argument, and only a run makes it one to the program.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py f54c5b9d HEAD`: **26.2 → 26.5 : 1**. The compiler 153,712 → 155,185 lines (`ir` +1,440,
`presburger` +31), the tests +846. The language's programs **5,862 → 5,862** by the script, and Catalan's 25 lines added to
`examples/map/` at the round's end, when this assessment found the program had stayed in the scratchpad. The largest is still
`trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,035 of 6,037 operations and 1,349 of 1,467 loops through the round; with Catalan's program in the corpus,
  6,059 of 6,061 and 1,371 of 1,490 (its one loop left is the map realization's own, as in every map program on windows).
- **Run time on windows**, against Go by hand: π at 6,000 digits **1.06–1.07** (one window, interleaved; it was 1.10–1.13 the
  same hour before the multiply-accumulate); Catalan's numbers to 1,500 **1.28** (from 1.47 when first built, 2.0 before the read
  of a map was a borrow).
- **Compile time**: roundtrip 5.60 → 2.94 s at one core; a map program's windows compile 2.5 s warm; the check's compiles 1.18–
  1.33 times the baseline under load, noted and not judged.
- **The check**: the corpus run with storage costs more (it reaches further), bounded by one budget a run.

### 3.3 Soundness: the round's findings

**Made in the round and found in it**:
- the mask root re-rooted a mask its own pass had written, over a term the double word then held: a correct program refused on
  Go (random residues, seed 473822900142), bisected to 111929c7;
- the refusal's model said the last question's model, of the goal itself (`i = 0, len(t) = 1` for `i < len(t)`): found by its
  own witness before commit.

**Older, found and fixed**:
- a map literal's values read as the word, before the class was chosen: a false fact (it refused a true `Nat`; no wrong answer
  found from it);
- the judge read a value against itself by ranges, `if a <= a` either way (since 2026-12-14): a checker's false alarm.

No wrong answer was found. Two of the four were found by random programs in checks that had nothing to do with them.

### 3.4 Process failures

1. **A pass changed without its random tests run wider.** The mask root changed `Fuse`, which every program meets; the random
   residues and guards were not run beyond the check's sample before commit, and a seed found the regression hours later.
2. **A prover call added without its cost measured on the heaviest tests.** The refusal's model, unbounded, took the sieve's test
   from 40 s to 213 s; the check's review found it.
3. **A harness extended without its budget read.** The host model made runs longer, and the interpreter's budget was each
   call's; one sample ran 429 s.
4. **A design built before its premise was measured.** The multiply-accumulate of two numerals (about 100 library lines) was
   built on cycles.py's allocation share; removing the cost first would have shown it was the probe's.
5. **A form tried four times without its ceiling.** The window by 2ᵉ: π's products by 4 and 2 are a third of `mul_small`'s calls,
   on short numbers, so even a perfect window could buy little; three hours went to four forms.
6. **A witness made vacuous by its step.** The map's values held in ℤ turned two planted faults' refusal into an exact count; the
   faults are the daily run's, so the step's plain checks did not run them, and the check from scratch found it at the merge.
   A step that changes a representation runs the planted faults of the tests that name it.
7. **The round's program left out of the corpus.** Catalan's numbers were the plan's first item and stayed in the scratchpad
   until this assessment counted the programs.

### 3.5 Direction

The standing measure is near: π 1.06–1.07, Catalan 1.28. What is left is the row's code generation, LLVM's two carries through
one flags register, which no form of our IR has moved; kernels-research §7's second item (the leaf as LLVM's own wide product) is
the one way out the algebra names without assembly. The language grew by a program and a construct it needed (a map's values of
any size); the refusals say more. Go's packages, the standing goal, had no step for the third round running.

## 4. The decisions

No ADR this round. hamza's: "build the map's values of any size, go ahead with the plan, follow the algebra where it leads,
simpler is better, rewrites are not a problem"; a quiet machine for the day. The instructions' flag still waits for its default.

## 5. The next plan

By dependence, a wrong answer first, and a program first among the rest:

1. **Go's packages, a program needing each**: the standing goal, three rounds without a step. The first: a program the corpus does
   not have, written in J first, what fails named before anything is built.
2. **The refusal's values run by staging**: the evaluator stages a loop whose state is static by running it (ADR 0217), so a
   function staged with its parameters bound to `false at:`'s values is a run of it; where the claim fails there, the refusal
   says so ("false at: n = 10, and the run agrees"), where it holds, the values are the abstraction's alone.
3. **The row's code generation**: the leaf as LLVM's own wide product over a zero-padded slot (kernels-research §7 item 2),
   measured against the row on Catalan's sizes; π and Catalan stand on it.
4. **The run with storage, further**: a host's own storage (a table a host hands back), and the interpreter's table bound.

And small, when by: the 431 tests that switch a fault on without asking `Due`; the law test's seed 175042622890; the judge's gap
under `if a && b`.

### Deliberately not next

The plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the
product by 2ᵉ as a window (measured twice); the multiply-accumulate of two numerals (measured); Karatsuba in place until a program
reaches it.

## 6. For hamza

1. **The plan of §5.** Nothing in it changes the surface.
2. **The instructions' flag**: its ADR is to be written; the default (an x86-64-v3 member by default, or v1 with a run-time
   test) is yours.
3. **Push**, when you like: main is at 91fbd13b, which passed the check from scratch (its last commit a test's, checked plainly).
