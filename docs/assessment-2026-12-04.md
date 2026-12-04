# Assessment: step 5 under way, the evaluator by default tried and its list closing (2026-12-04)

The plan in force was [assessment-2026-12-03b](assessment-2026-12-03b.md)'s §5. hamza decided its first item the same day: "(a) for
step 4, and go ahead with step 5, follow the algebra where it leads". There have been 30 commits since, so this assessment is
due by count (CLAUDE.md: every ten days or 30 commits). The plan has not finished: step 5 is under way.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, step 4's exit | hamza's decision | **Decided (a)**: step 4 done as the algebra has it, the passes commuting, their fusion not built |
| 2(a), the 25 LOST | each program states its sets | **Done** (e8b53adf, 7f80028e): the corpus's and the book's seven entry points state them (ADR 0206); `Any` is a set |
| 2(b), the 10 GAINED in the book | the book's chapters | **Waiting** on the book session (exchange L29); the book session rewrites after the work (hamza) |
| 2(c), the 5 LESS | counted once | **Read, not changed**: a definition inlined at each call is counted per copy; no site is lost; still listed in `eval.txt` |
| 2(d), the evaluator by default | the baseline by ADR 0207's gate | **Tried, its list closing** ([stepfive](../gauntlet/results/stepfive-2026-12-03.md) §(d)): the IR's text, windows32's runtime, the Go library's acceptance programs, memory, the differential, each done; **the switch not yet thrown**: the compiler's tests by default, the gauntlet's 23 files and the book's listings are left |
| 2(e), the old reducer deleted | e1 the program path, e2 the theories | **e2 begun** ([theoryentry](../gauntlet/results/theoryentry-2026-12-04.md)): the double word's instances by the evaluator; K(ℕ\*)'s and the limbs' behind switches, `render` the gap; **e1 not begun** |
| 3, the shared laws | one copy in `ir/plan` | **Done** (840288ee), byte-identical |
| 4, JavaScript's pair as a theory | the third printer | **Done** ([pairtheory](../gauntlet/results/pairtheory-2026-12-04.md)): E at a 32-bit digit, 0.94–0.99× the pass |
| Q, the quiet machine | `-timing`, the tree's clock, the tokenizer | **Measured by the clock** (stepfive §(d) by the clock): the evaluator no slower on any gauntlet but by layout; `-timing` itself still owed |

## 2. What this round established

**2.1 The evaluator by default meets what the gate's corpus does not hold.** Its corpus is the old compiler's outcomes and the
book. The Go library's acceptance programs, the differential's drivers and windows32's runtime are outside it, and each failed
on first contact. Eleven distinct gaps were found, each closed with its witness and planted fault:
- the IR's text (four things it had not said);
- U an integer to the claims' prover;
- Houdini's search sliced to the open claims;
- Presburger's memo bounded (585 → 78 MB on the tree);
- the host's `any` and a text beside a table;
- a lent value copied;
- a host's declared set and its law read in a claim;
- U's zero;
- a table of host values boxed;
- a dead arm asking for no rung;
- an unclaimed result held in U.

None of them is a construct of the language. Each is a rule that the old compiler had applied by accident of its order and
that the evaluator states.

**2.2 One wrong answer, and it was the old compiler's rule, unstated.** A `var` holding a literal table, lent to a host that
writes it, wrote the program's static copy (crypto's ConstantTimeCopy). ADR 0048 already decided the semantics, a fresh copy.
The evaluator had a static table (ADR 0209) that ADR 0048 never met. A rule decided once must hold at each new representation
of its subject: here, a table of constants became static data, and a lend of a cell still had to copy.

**2.3 A list of exceptions was a derivation waiting.** The rung's supply of closed constants had grown four exceptions, each
from a refused program. One rule, a closed constant in U is U's literal (ADR 0211), replaced them, net −82 lines. The
dead-arm rule absorbed the fourth. The same shape appears wherever a rule's premise predates a representation: the rung's rule
predated U chosen on the same IR.

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py 6ea0ed8e HEAD`: overall **30.4 : 1** (30.1). The old compiler's code grew 1,344 lines (`ir` +1,081,
`emit` +241, `core` +22), its tests 274, and the language's programs not at all (acceptance +6). **The script does not count
`eval/`**, the compiler that replaces the old one: it grew 7,205 → 7,634 lines and its tests 1,615 → 2,372. With it the
compiler grew 1,773 lines this round. The balance turns only at 5(e), when `core/reduce.go`, `cell.go` and `refine.go` go. Until
then each gap the evaluator closes is paid on both sides. `balance.py` should count `eval/`: owed, item 6 below.

### 3.2 Precision and performance

- **Proofs**: 14,335 of 14,349 operations and 2,128 of 2,446 loops on the old path. Every change of the round was byte-identical
  there, but for 5(a)'s stated sets.
- **Run time**: the evaluator's output no slower on any gauntlet by the clock, the pair's theory 0.94–0.99×. One copy is new on
  the evaluator, where a host is lent a value to write, and it is made once per place and loop, as the old state translation
  did.
- **Compile time**: the plain check read 1.06× in the morning and 1.31–1.44× after, on a machine whose sweep ran faster (1m18s
  against 1m39s). Serial pairs against HEAD read no difference (freq 6.28–6.47 s against 6.42 s). It is noted and not judged;
  `-timing` is owed.
- **Memory**: the evaluator's compiles 78–458 MB where they were 256–1,500.

### 3.3 Soundness: the round's findings

- **One wrong answer**, the lent static table (§2.2), on the evaluator only, never shipped: the old compiler copied.
- **Correct programs refused, by the evaluator**: nine, all fixed (§2.1).
- **Correct programs refused, by both**: `io.print_int` of a computed value of U on Go, since U ↪ ℤ is not built. It was hidden
  for constants only because they were ℤ (ADR 0211). Item 2 below.
- **A refusal reason that differs between compilers**: the hand layer's test and table-eq's skip now state each compiler's
  reason until 5(e).
- **Planted faults made blind by a better rule**: `PlantDecimalDemandsU` and `PlantResidueSpineExact` lost their sight when the
  dead-arm rule and ADR 0211 subsumed their exceptions. They were removed with their rules, and the witnesses were re-pointed to
  the rules that hold the programs now.

### 3.4 Process failures

- **A "done" recorded on a measurement that did not measure it**: item 3 of (d)'s list (5f530f8c). `cmd/build`'s variable was
  turned to the evaluator but its flag's default was not, so the harness built everything by the old compiler. The correction
  found the wrong answer of §2.2. Rule: a switch is thrown at its one source, and its effect is read off the output (the
  `note:` lines differ between the paths) before a result is believed.
- **Comparisons not made as the harness makes them**: acceptance programs compared without `-checked`, and one exe compared
  after its build had failed (a stale file). Each comparison now removes the old artifact first and uses the harness's flags.
- **Escapes eaten by heredocs, twice more**, and Python's text mode writing CRLF on Windows. Git's normalization caught the CRLF
  before a commit. Scripts with escapes go through Write, and Python writes with `newline=''`.
- **A count written from memory into a record** ("114 → 72 lines"), corrected from `git diff --numstat` before the commit. A
  ledger's numbers come from the tool that measures them.

## 4. What is left

- **5(d)**: the compiler's tests with the evaluator by default (a list owed; `cmd/build`'s groups failed in the first trial),
  then the switch: the gauntlet's 23 files regenerated, the book's 25 chapters' listings regenerated (the book session told),
  and a new baseline accepted by ADR 0207's gate.
- **5(e)**: e1, the old program path deleted; e2's remainder: `render`'s invariant (after e1), the realizations, the two switches
  on after a looping program measures the limbs.
- **5(b), 5(c)**: the book's GAINED, the LESS's count.
- **U ↪ ℤ**: the inclusion, on every target. On Go it is `SetUint64`, on the JVM an unsigned `BigInteger`, and on K(ℕ\*) a
  one-digit numeral in base 2⁶⁴.

## 5. The next plan

In hamza's order, a wrong answer first and then what a program needs, and in the rewrite's (5(d) before 5(e)):

1. **5(d)'s switch**:
   - (i) the compiler's tests with the evaluator as the default, each failure a gap closed or a test restated with its
     reason;
   - (ii) the switch thrown in `cmd/gen` and `cmd/build`;
   - (iii) the gauntlet's files and the book's listings regenerated, the exchange told;
   - (iv) the baseline accepted by ADR 0207's gate, answers, proofs, time and size, α where a text is a renaming.
2. **U ↪ ℤ, the inclusion**, on every target that holds U, so `io.print_int` of a computed hash compiles (a correct program
   refused by both compilers).
3. **5(e1)**: the old program path deleted, and every test that reads it restated or removed with its reason.
4. **5(e2)'s remainder**: `render`'s invariant, the realizations, the switches on.
5. **5(c)**: the LESS's count, once per definition.
6. **`balance.py` counts `eval/`**, so the balance measures the compiler that ships.

Q. **For a quiet machine**: `-timing` on this round's tree (the plain check read 1.31–1.44×).

### Deliberately not next

- Any language feature.
- The fusion of the representation passes.
- Compile-time optimization of the evaluator's proofs (`keeps`, `follows`): the memory is within budget.
- A callback writing two buffers, until a program asks.

## 6. For hamza

Nothing waits on a decision. The switch in item 1 changes what ships. It is the step 5 you agreed, so it goes ahead unless you
say otherwise.
