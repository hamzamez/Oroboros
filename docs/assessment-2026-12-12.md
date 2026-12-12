# Assessment: the targets restated, the specification in J, and the logic's plan finished (2026-12-12)

Two plans ended this round: items 5 to 7 of the plan of 2026-12-10, and the six items set on 2026-12-12 (hamza: "let the algebra decide what to build next,
if a program is needed you come up with the program"; "I agree, that is the plan"). Taken because the second finished, 24 commits after
[assessment-2026-12-11b](assessment-2026-12-11b.md) (275987a1).

## 1. What the plans asked for, scored

| item | where it is |
|---|---|
| 12-10's 5, every target states its realizations | **Done but the plain JVM's**, which waits to be archived: Go (ADR 0224), the browser (ADR 0225) |
| 12-10's 6, ρ and ι as each target's data | **Done** (ADR 0226): a residue, a shift and an equality stated, no longer read off a name |
| 12-10's 7, the specification in J | **Done**: 19 files marked records, the rest in J and compiled by a test. Writing it found two wrong answers (ADR 0227) |
| Go's packages | archive/tar, uuid, mime/multipart, image/color/palette, crypto/mlkem, crypto/ecdsa and crypto/elliptic |
| 12-12's 1, a separation inside a former | **Done** (ADR 0228), `sudoku.oro`; with it a table inside a table (1b) |
| 2, a set by its elements' formula | **Done** (ADR 0229), `cash.oro` |
| 3, `spec` and recursive `lemma` | **Done** (ADR 0230), `sum.oro`, `horner.oro` |
| 4, the sort promises its order | **Done** (ADR 0231), `lookup.oro`; freq's order proven |
| 5, `-checked` runs a claim it cannot prove | **Done** (ADR 0232), `certified.oro` |
| 6, a pointer the host keeps | **Was already done**, on 2026-11-30 (ADR 0191): §3.4 |

## 2. What this round established

- **A claim is closed under the constructions that build sets.** A predicate lifts through a product, a sum and a table; an image is a separation of the least
  set that holds it. Neither needed a new idea in the prover, only the formula each construction gives.
- **Induction is the rule of a call.** A lemma is a definition never run, its hypothesis its own `ensure` at a smaller argument. Nothing was added to the
  surface that a definition did not have.
- **A fact known of a result is known of a result that exists.** An `ensure` is proven of every end a function has (partial correctness). A program past a
  call has seen one; a claim, whose call is never run, has not. Until this assessment a claim could call a function with no end and believe anything of it
  ([preorderlaw](../gauntlet/results/preorderlaw-2026-12-12.md)). The same question is to be asked of everything else that is assumed and erased: §5, 1.
- **A list of what is not built is a claim too, and nobody checked it.** §3.4.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 275987a1 HEAD`: **25.6 → 25.4 : 1**, the programs having grown faster than the compiler for once.
- The compiler 135,991 → 142,135 lines: `eval` +2,215, `ir` +1,775, `core` +1,370, `emit` +425, `presburger` +359.
- Its tests 30,506 → 31,020.
- The targets 14,997 → 15,466.
- The language's own programs 5,317 → 5,589, and the acceptance programs 3,205 → 3,740.

Six programs entered the corpus, 301 lines. They are small, and each was written to need its item, as asked; none is larger than the largest, `trp/window.oro`.

### 3.2 Precision and performance

- **Proofs**: 5,548 of 5,550 operations and 1,255 of 1,347 loops, where 4,955 of 4,957 and 1,166 of 1,246 were; the two operations are a host map's count, as
  before. The loops left grew by 12: four of them are `lookup`'s binary search and eight its sort's.
- **Compile time**: judged on a quiet machine before the logic's plan, none slower ([timing](../gauntlet/results/timing-2026-12-12.md)). Since, by serial pairs:
  the median 0.99×, `pe` on windows 0.54×, and what sorts is slower, freq 2.4 → 3.4 s on Go and 7.3 → 9.6 s on windows. **A judged run is owed.**
- **Run time**: the emitted text of existing programs is unchanged by the plan's items, but for `sort.by` on windows, one function where it was three. Not timed.

### 3.3 Soundness: the round's findings

**Wrong answers, all fixed**: an operation in a conditional's arm printed by its default form on JavaScript; a variant's payload whose set no call owed; a tag
taken by a variable of its name; a row of a table of tables read eight bytes a cell on windows. **False claims accepted, all fixed**: φ ∧ ψ proven by ψ alone;
a claim whose call writes; a call with no end (above); on windows under `-checked`, four kinds of false claim that did not stop the program. The first two and the last
were this round's own, found before they were committed; **the third was committed with item 4** and found after, and was not pushed.

**Correct programs refused**: three causes the random terms found, and four the Go packages did, each fixed in its step's result.

### 3.4 Process failures

1. **The plan asked for what was built.** Item 6 had been done for twelve days. It came from `not-built.md` and two lines of CLAUDE.md that no one had struck, and I
   gave it to hamza twice as work to come. Asked by programs today, more of what is written down as missing compiles and answers rightly: a table of integers
   of any size but on windows (ADR 0189), a definition lent two written segments of one buffer, a statement that lends two buffers, a buffer read in the bounds it is
   lent by. One of those entries was half true, a host function that writes two tables being refused still, so an entry is struck by its program and not by its
   subject. §5, 2.
2. **The rule's premise was asked after its commit.** ADR 0231 takes a function's `ensure` for a fact inside a claim. What an `ensure` rests on, that the call
   ended, was asked only for this assessment. A rule that assumes something names what makes it so before it is built.
3. **Four planted faults were seen by nothing**, two from before this round: their programs had come to be proven another way. A fault's witness is a claim about
   the compiler that each stronger proof can falsify, so a change to the prover runs the check from scratch.
4. **Of eight full checks of the logic's plan, three failed and one was stopped** for memory, 8.6 GB. The three failures were all the evaluator's, two in its
   package's tests and one in its step of the check. Both run alone in minutes, and are now run first.

## 4. What is left

- **A permutation.** `sort.by` promises an order and not that the elements are the table's own. By ADR 0230 a count is a `spec` in ℤ, so the statement can be
  written: ∀ x : count(r, n, x) == count(t, n, x). Its `spec` takes a quantifier's variable, which is not built.
- **On windows a table of integers past the words is refused**, where Go, the JVM and the browser compute it: ADR 0189 item 6, until a table inside a table.
- **The book's findings 315 and 316**: a refusal's `known:` names a result the compiler's way, and spends its eight places on weaker copies of one bound.
- **`lib/num/u128.oro`** beside the language's own integers.
- A `spec` of truth values; a quantifier with two binders; mutual recursion. Each is refused with its reason, and no program of the corpus asks.

## 5. The next plan

By hamza's rule, a wrong answer first, then what depends on nothing, then what needs it:

1. **What is assumed of what is not run.** Everything the compiler erases after believing it: a claim's calls, a lemma's, a table only the logic reads, an unread
   loop. For each, what makes the belief so, and a program that tries to break it.
2. **`not-built.md` asked by programs.** Each entry that a program can show has one, with the refusal it meets, run by the check: the day it is built, the check says
   the entry is stale.
3. **A table inside a table on windows**, by its program: the numbers of partitions, p(n) by Euler's recurrence over the table of those before it. A numeral is a
   table, as a string is, and a table of strings already releases what it holds (strtab-2026-12-07), so the construction is that one at another element.
4. **A `spec` at a quantifier's variable, and a sort that promises a permutation**, by its program: two words are anagrams when their sorted letters are equal.
5. **A refusal's facts**: findings 315 and 316, a fact another listed fact implies left out.
6. **Go's packages**, resumed.

Q, on a quiet machine: `-timing`.

### Deliberately not next

The plain JVM, until Android's first program runs; a union of two sorts; a `spec` of truth values, two binders and mutual recursion until a program reads better for
one; concurrency, `float`, Android's toolkit; and the last assessment's list.

## 6. For hamza

1. **The plan of §5.** Nothing in it changes the surface.
2. **Q** needs a quiet machine for about an hour.
3. **Push**, when you like: main passes the full check at its last commit.
