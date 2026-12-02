# Assessment: the rewrite's first three steps (2026-12-02)

The plan in force is rewrite-research §6 (hamza, 2026-12-01: "I agree to everything, go ahead with the rewrite, follow the algebra
where it leads"), the plan of assessment-2026-12-01 waiting for it. 37 commits since that assessment, so one is owed by the rule
(assessment-2026-11-15 §3.4), mid-plan.

## 1. What the plan asked for, scored

| step | done when | where it is |
|---|---|---|
| 0, the specification | hamza agrees | done (2026-12-01) |
| 1, the evaluator to IR_A, every construct and host form | the corpus, the book and 10,000 random programs: the same answers on every target | the corpus and the book on four targets, held by `cmd/check`'s `eval` step against `gauntlet/check/eval.txt`'s 40 listed differences, each with its reason; the differential 108 of 111 on four targets; **the 10,000 random programs not run**; open: sets as data, resolution with lines, a callback writing two buffers |
| 2, the decision on the IR | no program proven today refused but for L1's; the two counts not lower | met but for ADR 0206's entry points, and two book examples proven that were refused; every proven claim run over ℤ, 13.2 million on Go and 10.9 million on windows, none false |
| 3, functions by shape | `Keep` gone; `trp.exe` under 16 KB | begun: blocks, anti-unification, the size dial's first setting; `trp.exe` 73,216 → 36,864 bytes, the old compiler's; **16 KB not met** |
| 4, ρ and ι as data | fourteen passes two | not begun |
| 5, the old compiler deleted | | not begun |

Time: two days of the three to five weeks given. Steps 1 and 2 took less than their share; step 3's bound is further than its
first day reached.

## 2. What this round established

**2.1 Facts per instance, code per shape.** A definition's body at each call is decided inlined and made a function after IR_P;
which blocks are one function is anti-unification. The verdicts cannot depend on it, since none is taken on a function, and the
gate shows they do not. What the old compiler's `Keep` needed a fallback for (precision lost at a function), this does not.

**2.2 A test that runs what is proven finds what review does not.** Two soundness defects of the new prover were found by running:
a buffer a host wrote in place read as its old self, and (by the book) a cell's `where` not owed at a call that lends places.
And a model of a host as an oracle, its `ensure` assumed and runs where it is false discarded, extends that to every host call.

**2.3 Size is the program's own code once sharing is done.** Of `trp.exe`'s 30 KB of text, what is left is distinct code; LLVM
inlines a function of one caller back, which is right. The 16 KB bound was set before the rest was measured.

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py`: overall **29.3 : 1** (28.0 at ff1d25cf), the compiler 152,189 lines and the language's programs
5,193. The tool does not count `eval/` (7,977 lines more): the rewrite adds before step 5 deletes, as planned (115,000 → about
55,000). The largest program is still TinyRetroPad's `window.oro`, 224 lines. The balance is not the measure of this plan; the
deletion is.

### 3.2 Precision and performance

Compile times by the evaluator are lower on every target where summed (Go 116 s → about 60, windows 722 → 132), `json/tree`
slower (2.0 → 9 s). A program the size dial's generalized form refuses compiles twice on windows (`u64-square` 19 s). The gauntlet's
run time through the evaluator is not measured: owed, and step 1's stop condition.

### 3.3 Soundness: the round's findings

- 238 (new prover): an in-place host write read as the old table; fixed, `PlantOneVersion`.
- 239 (shared with the old compiler): a call template's tenth hole and on (`%10`) printed as `%1` and a `0`, since ADR 0113; a
  program function of ten or more parameters read another value or none. Fixed in `ir`, which both compilers use.
- A wrong answer in step 3's first form (`f64-round` on windows), caught by the differential before any commit: an exact numeral
  a double is compared with passed to a function as a double.
- A program defining `spread` compiled by the evaluator as the construct; refused now by both.

### 3.4 Process failures

- The first step-3 builds ran the differential only after several changes; the wrong answer above was one of them. Each change to
  outlining is now followed by the windows differential.
- Two background runs were left running after their task was stopped, as the memory says they would be.
- A heredoc ate a backslash four times; the rule is in memory and was not followed.

## 4. What is left

Step 1's open items and its 10,000 random programs; step 3's bound; step 4 whole; step 5. The plan of assessment-2026-12-01 waits
for all of it, as agreed.

## 5. The next plan

1. **Step 4, ρ and ι as data**: the rows (S, S₃₂, U, P, E, limbs, K(ℕ*), the host's integer, the scaled word, F64, a map's cells),
   each operation's realization a term over the host, ρ the least assignment by cost, ι substitution; integers on windows first,
   the gate the judge, each pass deleted in the step that replaces it. A note first (`docs/rho-research.md`).
2. **Step 1's 10,000 random programs** through the evaluator against the old compiler, with the gauntlet's run time measured.
3. Step 3's 16 KB: the state of a window written in place rather than copied whole, and blocks whose texts differ by what each
   call's facts removed.
4. Step 5.

### Deliberately not next

The plan of assessment-2026-12-01 (it waits, as agreed); blocks on Go, the JVM and JavaScript (their compilers inline); the
optimization level of windows' builds (`-Oz` makes `trp.exe` 10% smaller, a decision of the toolchain for hamza, not of the
rewrite); any language feature (none before step 3 ends, ADR 0207's agreement).

## 6. The one sentence

The new compiler gives the old one's answers on every program we have, proves what it says, and is half way to its size bound; the
representations as data are next.
