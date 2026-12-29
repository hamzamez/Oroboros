# One walk, and whole programs: text, maps and the host

*An experiment, on the branch `onewalk` with its code (`experiments/`); nothing of it is in the compiler.*

2026-12-28. The fourth trial of experiments/onewalk, after [the third](onewalk-held-2026-12-28.md). Its design is §12 of DESIGN.md, committed before the code; what building it corrected is marked **Built** there, and §12.10 is what the design did not say. Nothing of the compiler changed. The target is Go only.

The question: can the one walk take text, maps, host operations and calls by the same solution (a value, code with holes, claims that wait; facts solved once, representation after), and so real programs, with Go as fast as today's?

**The answer: yes for the design, not yet for the programs.** 16 of the 38 programs of `examples/io` and `examples/lines` are taken whole and unchanged, `wc` and `weblog` among them, and nothing built needed an arrow back. **`freq`, one of the three named, is not taken.** What stops it and most of the others is the prover and the host's attributes, not the walk. It is not able to replace the compiler, and §7 says what is missing, in what order.

Two of the 16, `weblog` and `byhour`, use the library's `sort.by`, whose own proof does not finish here. They are taken with its promise given (`-given sort.by`) and not proven. Today's compiler proves it.

## The conditions

| | |
|---|---|
| the target programs `wc`, `freq`, `weblog` | **two of three**: `wc`; `weblog` with `sort.by` given; `freq` **not** (§3) |
| each body walked once, the two tests unchanged | **met**: `onewalk_test.go` is byte for byte the third trial's, and both pass. In `weblog` the count says 2 for two lines of `strings.Compare`'s header; each has two quantifiers, which the count labels by their line alone |
| the same answers as today's on every program taken | **met**: 449 runs of the 16 programs, output, errors, status and files written compared, none differs. `request`'s one run is on a constant, and says almost nothing |
| `ir.Verify` and the judge pass | **met** on the 16 and the earlier corpus: 51 of its programs are taken, from 50, and none of 1,114 runs differs from today's |
| the searches find nothing false, extended to the new things | **met on the final code**: 7,000 random programs of calls, 162,515 runs, none differs. The first long search did find a fault of mine, mended (§4) |
| a fault planted for each new rule, and seen | **partly**: 19 faults planted, each seen; five rules have none (§4) |
| run time within 1.25 of today's | **met**: 0.81 to 1.05 by the medians, 17 runs of 14 programs (§5) |
| the earlier 34 compile no worse by a tenth together | **met**: 11.37 s before, 11.28 now; `parts` alone is 1.36 times slower (§6) |

## 1. The solution

- **A text and a handle are numbers nobody can name.** Every host sort has an injection into ℤ, so a datum is a term of one name that carries its sort. Loops, joins, tables and congruence needed no case for it. All that is lost is what is not equality, and an operation of ℤ on one is refused.
- **A sum is a tuple of its tag and its slots**, and the slot not taken is ⊥, which may be any element of its set.
- **A call is made where the walk meets it**, once if the host is not pure, with new names for what it answers; a pure one is a symbol of congruence. The walk meets calls in the program's order and writes them then, so nothing keeps order but the walk itself.
- **A map is a table whose places are a finite set.** No new kind of value.
- **A mark goes with each value that must be looked at**; where ways meet the marks are intersected.
- **A function given to the host** is walked once, at names for what the host gives, and its code is a region of its own.

**Is the rule of one premise a clause kept? Yes.** The one place that asked for an arrow back is what a kept function writes: what is known of a cell depends on a call not walked yet. It is cut by reading the scope's text before the walk, at the price of what is known of that cell.

**A hole of the second and third trials, found and closed.** What a header says of an answer that is several values was asked of nobody: the third trial's binary accepts `fn f(x ∈ 0..100) (0..5, Bool) { (x, true) }`, which today's compiler refuses. Closing it had `request` refused until a claim "not a, or not b, or c and d" was asked as c and d, given a and b.

## 2. The programs

| | |
|---|---|
| taken, `examples/io` | `wc`, `count`, `enc`, `gz`, `gzkeep`, `hexd` |
| taken, `examples/lines` | `distinct`, `grep`, `head`, `hours`, `lines`, `request`, `shuffle`, `wide`; with `sort.by` given `byhour`, `weblog` |
| not proven | `freq` (§3); `jsonfmt` 28 claims of 181, `lc` 2 of 27 (rightly, §8), `csvcut` 1 of 50, `occur` 1 of 79 |
| a buffer or a cell the host writes | `cmp`, `roundtrip`, `uuids` |
| a record of functions given to the host | `parts`, `merge` |
| a place of the program's used in a function given | `objects`, `teams` |
| a host operation over a type it is given | `samelines`, `sums` |
| a name or a term of the language not taken yet | `about` (`round`), `ages`, `burst`, `longest`, `paras`, `places` (a table of tables), `shape`, `tail` |

`weblog` is 308 lines. Its `main` is proven whole: 656 claims, 379 bodies, each walked once. Nine of its ten loops are shown to end; the tenth reads a `Scanner`, and its end is the host's to say.

`csvcut` and `occur` lack one thing each: a fact that a table by rule promises of *every* entry, and a bound of every entry that is another name and not a number.

## 3. Why `freq` is not taken

Three causes, and none is the walk.

1. **`sort.by` is not proven.** Its proof did not finish in 570 s. The question grows to 1,501 instances of its ∀s and 312,000 formulas. The smallest program with the same weakness is `examples/logic/merge.oro`: 7 claims of 28 are refused. A ∀ is instantiated at every name of its sort that is there when a turn begins, and the instances name more.
2. **An entry of a table is not related to another table's length.** The smallest program:

```oro
fn spans(src, nw) {
    var sp := array { (0, 0) : _ ∈ 0..nw-1 }
    loop i = 0, w = 0 { i >= len(src) -> sp; w >= nw -> sp; else -> { sp[w] := (i, i + 1); again(i + 1, w + 1) } }
}
export fn main(src ∈ Array(0..255), nw ∈ 1..100, w ∈ 0..99) (Int) where w < nw && len(src) <= 65536 {
    sp = spans(src, nw)
    if 0 < sp[w][1] - sp[w][0] { src[sp[w][0]] } else { 0 }
}
```

   Today's proves it (`ir/tablerows.go`). Here what is known of a table is one range of numbers for each part of its entries, so `sp[w][1] <= len(src)` cannot be said.
3. **It takes too long.** With `sort.by` given it is decided in 359 s, a question past 50,000 formulas being given up, and 22 of 276 claims are refused. Twelve are indices or stores by what a table holds, the second cause; six are a quotient in the loop that counts a number's digits; the other four I did not take apart.

The second has an answer of the same kind as what is there: a table's hole takes candidates "entry ≤ name" for the names known where it is made, solved as a loop's are. It has not been built, so it is an expectation.

## 4. The searches

**A host double.** The program's own run asks a host that answers at random within its declaration, `ensure` included. The code that was written is then run against what was recorded: the same calls, in the same order, with the same arguments, and a pure operation only where the program asked it.

| | |
|---|---|
| 11 whole programs, 300 runs each, about 12,000 calls | none differs; 66 runs of `shuffle` were dropped, since drawing found no permutation |
| random programs of calls, maps, failures, cells and tables | 7,000 written, of two seeds; 6,501 proven, 162,515 runs, 660,312 calls: none differs. The 499 others were not given to today's, so how many of them are true is not known |
| the searches of the third trial | the whole suite passes on the final code, at its own sizes. The long runs of the third trial (39 million facts, programs built by Go, changed programs) were **not** made again |

**The long random search found a fault of mine**: one program in 3,707. Only some bits of what the host answered were read, here none, so §11's rule held the answer as bits, as a `uint64`, and it was −2. I did not build that program with Go; nothing read the number, so it may well have run right, but the rule was wrong. What the host answers is a given number now.

**The double did not see how the code is written, only what it asks.** It passed while a part of a table was copied at every call (§5).

| the fault planted | seen by |
|---|---|
| an effect that nothing reads taken out; written twice | a run |
| two calls given one name | a run |
| what the host answers taken for bits | a run |
| a part of a table given from the table's start | a run |
| a slot not taken given what is outside its set | the judge |
| an arm's facts of what was there before it, learned without the arm | a run |
| a map's length not moved by a store; a full map stored into; a store at another key; a given map that holds more | a run |
| a choice taken for its first side; a choice that takes in its part wrongly | a run |
| what a given function takes, not asked | a run |
| a place that a kept function writes, remembered | a false claim proven |
| a failure looked at one way only; a promise of what does not come back; a header's set of several values unasked; the header of what is walked where it is called, unasked | a false claim proven |

**Rules with no fault planted**: that a live buffer given to an impure operation cannot be read after it; that a pure operation's `ensure` holds only where its `where` does; that a law is asked of names of which nothing is known; that a mark is handed over at a meeting; that a map's read is in its range only where its key is known in. And programs that give functions to the host, `weblog` among them, are outside the double, and `gzkeep`, `hours`, `wide` and `byhour` were not put through it: of these five only the outputs were compared.

## 5. How fast the code runs

Whole processes, start included, by turns, on inputs of 2 to 32 MB. The machine was shared: 2 to 26% busy at the points it was read, no check running. A difference under a tenth or so says nothing.

| | mine / today's, least of 11 | median |
|---|---|---|
| `count` | 0.93 | 1.03 |
| `wc` | 0.96 | 0.97 |
| `enc hex`, `enc base64` | 0.93, 0.97 | 0.94, 0.99 |
| `gz`, `gz -d` | 1.01, 1.06 | 1.01, 1.05 |
| `hexd` | 0.97 | 0.94 |
| `distinct` | 1.09 | 1.01 |
| `grep` | 0.90 | 0.99 |
| `head` | 0.93 | 0.95 |
| `lines` | 1.01 | 0.81 |
| `shuffle` | 1.07 | 1.05 |
| `wide` | 1.04 | 1.01 |
| `hours` | 1.05 | 0.99 |
| `byhour` | 0.98 | 0.95 |
| `weblog`, `weblog -csv -in` | 0.99, 1.01 | 1.00, 0.95 |

Two of these were bad when first measured, and the runs that compare outputs did not say so, because their inputs are small:

- **`grep` was quadratic.** `b[lo:hi]` given to the host was copied on every line: more than 60 s on 2.3 MB, where today's takes 0.1. The target has each operation restricted to a part, and it is used now.
- **`hexd` was 1.19 to 1.26 times slower**, a text that grows in a loop being copied at each `++`. It is held as one builder now, by today's own pass (`ir.ToP`) called on the finished code. That is not the one solution, but it stands where the design puts representation, and asks nothing of the facts.

## 6. The time it takes

Whole commands, loading included, medians by turns.

| | third trial | now |
|---|---|---|
| the earlier 34 together, 9 each | 11.37 s | **11.28** |
| `parts` | 0.46 | 0.63 |
| `sieve` | 0.92 | 0.59 |
| 15 more, most with numbers past the word, 5 each | 8.58 s | 9.19 |

`parts` is the one of the 34 that is a tenth slower: a claim there now takes a loop solved twice. Of the 15, `json-tokenize` gives most of the difference and its range is wide (1.4 to 2.7 s). The third trial's own document says 5.48 s for the 34; the same binary takes twice that here, so only the two columns compare.

The 16 programs, 5 each, beside today's with its store of instances off and on:

| | now | today, off | today, on |
|---|---|---|---|
| the 14 but `weblog` and `byhour` | 6.09 s | 16.41 | 6.07 |
| `byhour` | 1.11 | 7.63 | 0.56 |
| `weblog` | **13.2** | 25.5 | **6.2** |

`weblog`'s times ranged widely in this run, 10.8 to 22.6 s here and 3.3 to 8.9 for today's with its store. In an earlier window it was 11.5 against 3.2.

Neither `byhour` nor `weblog` proves `sort.by` here and today's does, or finds it proven, so these two compare unlike work, in my favour. `weblog` is 2 to 3.6 times slower than today's as it is used. By one profile of 13.3 s of deciding, 8.5 are in the questions (5.0 of them in the Omega test and the simplex), 5.6 in making Γ, what is known at a place, which partly overlaps them, and 2.6 in the walk itself. Collecting garbage is a third of all the processor's time.

## 7. Can it replace the compiler?

**No, and not soon.** The shape held: text, sums, maps, calls, failures and given functions went into the one solution. What it lacks, in the order I would take it:

1. **Fewer instances in the prover**: those that a claim needs, and not one for every name. How is not known. It blocks `sort.by`, so `freq` and every program that sorts by an order, and `merge.oro`. If this cannot be made to work, the rest does not matter.
2. **What is known of a table's every entry beyond a range**: "entry ≤ name", a row's parts related, and a rule's `ensure` at each entry. `freq`, `csvcut` and `occur` wait for it.
3. **A buffer or a cell that the host writes.** Designed in 12.4 and not built; it is what most programs that read a file by hand need.
4. **The host's other attributes**: records of functions, operations over a type they are given, a table of tables. Not looked into further than what refuses them.
5. **`float`, and what else §2's last row names.** Each was refused by name and not looked into further than that.
6. **Definitions decided once and stored.** Everything here is walked again at each compile, `sort.by` included. Today's time for `weblog` rests on this.
7. **The other three targets.** Nothing here has been asked of one. Windows has no texts, maps or ℤ of its own, so there each of these is code to be written and not a call.

For going on: what stops the next programs is in the prover and in host attributes, not in the walk, and today's compiler has a prover that does these. Whether that one could serve here was not tried. Against: each trial has found a hole in the one before it, this one two (§1, and what `cards`' run did not ask), and the code grew by a third for 16 programs of 38.

## 8. A wrong answer in today's compiler

Found because the walk refuses `examples/io/lc.oro` and today's takes it. Not mended here.

```oro
use go
use go/os as gos
use go/fmt
use go/strconv

export fn main() {
    av = gos.Args()
    loop k = 1, total = 0 {
        k >= len(av) || k >= 1048576 -> ignore(fmt.Println(total))
        else -> { (v, e) = strconv.ParseInt(av[k], 10, 64)
                  ignore(e)
                  n = if v >= 0 { v + 1 } else { 0 }
                  again(k + 1, total + n) }
    }
}
```

`oro check` says 3 of 3 operations bounded, with some in the unsigned word. Given `9223372036854775000 9223372036854775000 5` it prints **-1608**. With `total + v` in place of `total + n` it is refused, rightly.

## What failed first

1. Ends of different shape: `weblog` and `request` answered a sum in one arm and nothing known in the other, and the writing panicked. The ends are brought to one shape first.
2. The mark's rule was too strict: a failure handed to a meeting was taken for one not looked at (`gzkeep`).
3. Bytes of a text in a claim were computed, and in the program are the host's call: one had been written for the other, and `hexd` was refused.
4. A deeper question asked early mended `bsearch`, which had become five times slower to compile, and made `weblog` six times slower to decide. It is asked early only where it is small: 400 formulas, chosen by measuring five bounds.
5. A loop was solved twice with everything, once in each round (`parts`).
6. How a number is held was asked in both rounds, where the answer is mostly no (`wide-seed`, twice slower). It is asked once cheaply and once with everything.
7. The whole suite had not been run since before maps. When it was, two tests failed on `cards`: a run did not bind the functions a definition is given, so it could not value a fact that now names one. The checker was at fault and the fact was true. Such facts were not asked before, and are now.
8. I took a program that does not end in 60 s for a loop without end. It was `grep`'s copies.

## Paid and bought

| | |
|---|---|
| the compiler, its text, proofs, refusals, language | unchanged |
| bought | 16 whole programs, two of them on `sort.by`'s promise; a host double; the hole of §1 closed; the fault of §8 |
| code | 13,412 lines without blanks and comments, from 10,110; tests 1,720, from 1,321 |
| text changed of the third trial's programs | five, each only by a result that nobody reads taken out |
| compile time | §6 |
| run time of what it writes | §5 |
| size of what it writes | `weblog` 2,908 lines of Go, today's 2,941 |
| memory | under the 3 GB cap, not measured otherwise |
| rules made less general | a question past 50,000 formulas is not asked, so its claim is not shown |

## Not built, not measured

- What §7 lists. No target but Go.
- `sort.by`'s proof, so `weblog` and `byhour` rest on its promise.
- The five rules of §4 without a fault; the double for programs that give functions to the host.
- The run time of `count`, `wc` and `request` says little: the first two are mostly the process's start, the third does nothing. `gzkeep` was not timed.
- No time was taken on a quiet machine.
