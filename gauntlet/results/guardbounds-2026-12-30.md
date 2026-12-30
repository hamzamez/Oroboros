# Which loops need a guess, and a guard's bound computed

2026-12-30. [solve-research](../../docs/solve-research.md) §5, step 1, and the first of what it found. The compiler tried up to 80 bounds of each loop and kept those a turn keeps (Houdini, Flanagan and Leino 2001). The question was how many programs rest on a lucky one.

## 1. The count

All 488 sources of `examples/` on Go, 293 of which compile, with kinds of candidate left out. "What a turn's changes say" is a variable against its start, two variables' ratio, a table's length and Karr's equations.

| what may be tried | programs that compile |
|---|---|
| everything | 293 |
| nothing, the program's own invariants not counted on either | 230 |
| what a turn's changes say, the program's invariants, and what a loop stores in a table | 265 |
| and the loop's guards | 292 |

The 28 that need more than a turn's changes, asked with one kind at a time: 27 need the **guards** alone; the claims' bounds alone do for 1, the claims carried back over joins for 9, the differences of two variables for none. `jget` is the one that wanted a claim's.

Two kinds no example on Go needs hold the library: a variable bounded by an arm of its start (`render` of the numerals) and one given a remainder (a long division's digit). Both read what a turn puts in the variable, and are no guess. A third is held by one loop that every windows program with arguments runs, `os.Args`: its
backslashes pending are at most the bytes written, both set anew at a quote.

## 2. A guard's bound is computed

Each side of each comparison was tried at three constants, both ways round: six bounds for `i < n`. What a guard leaves true at the next turn is its image by the turn (Cousot and Halbwachs 1978), and where a turn moves the bound by a number, that number is the constant:

    l ≥ 0 before the turn, and l(next) = l − d          ⟹   l + d ≥ 0 after it, d the most any turn takes

    i < n, again(i + 1)   ⟹  i ≤ n            i > n, again(i − 2)   ⟹  i ≥ n − 1
    i < n, again(i + 3)   ⟹  i ≤ n + 2        i ≠ n, again(i + 1)   ⟹  i ≤ n, nothing taken

Where the next state is not said by a number, as `again(word_end(src, i))`, the bound and the bound let out by one are both asked. A bound is a candidate still, checked at the first state and at every next, so a wrong one costs time and proves nothing false.

**A difference of two variables** is asked only where a turn sets one of them to more than itself and a number; of two that move by numbers their ratio says it already.

**Steps of three and more are new.** This was refused, and by a sentence that is false:

```oro
r = loop i = 0 { i < n -> again(i + 3); else -> i }
if r > n + 2 { assert 1 == 2; 0 } else { r }          // refused: "an `assert` is false: 1 == 2"
```

## What failed first

- An equality's bound was let out as an inequality's is. Eight programs count to `i == n`: the bound is n − i ≥ 0 itself, since with n − i ≠ 0 it is 1 or more.
- The differences were dropped whole, by the count on Go. The sweep on windows refused 97 programs, all by `os.Args`.
- **The guesses were taken to be dear.** With them out the first count was 43% faster; that was the machine's load, the two having run at different times. Side by side, the 293 programs take 933 s with every kind and 904 s without. The search is about a tenth of a compile, and the guesses a part of that.

## 3. Where a compile's time is

From profiles, other work on the machine, so shares and not times. From an empty store, `hills`, `ls` and `who`: 55%, 29% and 26% is **the proof of the library's theorems**, which one machine pays once. After an edit of `main`, everything else kept:

| | the evaluator's walk | the prover | the intervals and their completing |
|---|---|---|---|
| access/who | 36% | under 3% | 11% |
| lines/weblog | 22% | under 2% | 25% |
| num/unitless | 11% | 35% | 46% |
| json/fleet | 45% | 3% | 6% |

(They hold one another, and are not a sum.) So what a programmer waits for after an edit is, in three of the four, definitions **staged again** whose claims were proven before. That is item 2 of the plan, the verdicts on disk, and is worth more now than another way of solving loops.

## Paid and bought

| | |
|---|---|
| bounds tried | a third to a half fewer: `freq` 856 → 435, `ls` 650 → 404, `unitless` 1,397 → 926 |
| questions asked for them | 10 to 36% fewer: `hills` 2,142 → 1,930, `freq` 2,335 → 1,500 |
| compile time | about 3% less over the examples that compile |
| emitted text, refusals, proof counts | the same for all 488 on four targets; `json/fleet` differs by the JSON library's own change, and is the same by the compiler before |
| accepted now | loops that step by more than one, where only the guard says the bound |
| refused now | nothing found |
| compiler | 65 lines more in `ir/invariant.go`; no word of the language |
| a rule made less general | the neighbours by one of a claim's bound are no longer tried |

## Not built

The intervals' thresholds (`ir/interval.go`), which still widen by a list. The closed forms of §3 B: `2 * r == n * (n - 1)` of a loop that sums is refused, and no program of the corpus asks it. A turn recorded once for both analyses.

## Found beside it

**A right program was refused at its second compile**, in main since the sets with a condition (ADR 0319). `capped(0..n, n, 2)`, whose set has a condition, asks whether `capped(Nat, …)` says as much, and that one is made for the question. It does not, and nothing calls it. The proof that failed had asked its claims; with the answer
"tried" in the store, the next compile asked them of nobody and said so. The one at the plain set goes now with the question it was made for (`eval/conditioned.go`, `TestAProgramIsTheSameTheSecondTime`). A refusal and no wrong answer. It was seen by running a list of tests twice on one day.

**A false claim of four lines was not refused in three minutes**, in main too: a sudoku's three rules with one `∀` made `∃`, found by the search that changes proven claims (`ir/changed_test.go`). Its last question holds 29,395 facts, nearly all of them pairs of one table's reads, `i == j ⇒ t[i] == t[j]`. The search that takes facts as a counter-example breaks them asks up to 360 questions, each with a budget
of its own and none for them together. It did 292 million units of work, a unit a cell written or a fact read, for an "unknown". Over every example and the library's programs, 3,103 such questions, the most that ended in a proof did 20 million. All the searches of a question share 80 million now (`presburger/lazy.go`, `TestAQuestionsSearchesHaveOneBudget`): refused in 20 seconds, and in 3.5 once the answers are stored.
That search names the program it is on where one takes over a minute, which it did not.
