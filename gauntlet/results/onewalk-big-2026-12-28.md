# One walk, and a number past the word

*An experiment, on the branch `onewalk` with its code (`experiments/`); nothing of it is in the compiler.*

2026-12-28. The second trial of experiments/onewalk, after [the first](onewalk-2026-12-28.md). Its design is §9 and §10 of DESIGN.md, written before the code; what building it corrected is marked **Built** there. Nothing of the compiler changed.

The question: how a number is held depends on its proven fact, which is known only when the walk has closed. Can one walk still write the code, or must it go over the program again?

**The answer: one walk is enough.** How a number is held is a hole in the code, filled after the facts are solved. All 15 programs that stopped the first trial are taken, and the three that were proven but not written. The price is in the code: this trial has only the word and `*big.Int`, so where today's uses a double word or a `uint64` its Go is many times slower.

## The conditions

| | |
|---|---|
| each body walked once, the test unchanged | **met**; a second test asks it of the 18 new programs |
| 10 of the 15, and the three | **met: 15 of 15, and the three**, with `ir.Verify`, the judge and today's answers |
| no false claim by the four searches | **none found** |
| the 34's times no worse by more than a tenth | **met for the 34 together (5.26 s before, 5.24 now) and for 33 of them; not for `parts` alone**, 1.09 to 1.18 in six measurements, four of them over a tenth |

## 1. The hole

A number is held in the word or in ℤ. The walk writes ℤ's operation and leaves open which. Three things make one walk enough:

1. **No fact depends on how a number is held.** The walk owes "inside the word" at each operation and never assumes it afterwards. So facts are solved first and representations after, with no cycle.
2. **Each rule has one premise.** An operation whose claim is not shown is held in ℤ; so is what it flows into, unless that value's own range is in the word. The least solution is what the first ones reach in a graph.
3. **Filling the hole is a pass over the written code**, not over the program.

My first design also asked for the program's consent to a number past the word, by ADR 0079. That is out of date: since `ir/exact.go` nothing is refused for its size, so a use is never asked and the rule is simpler.

**Where a representation does cost a walk.** A definition given a number of any size, or in which one is past the word when it is decided alone, is walked at each call, since `square(3)` is a word and `square(2^40)` is not. That is one walk a call and never more, as the first trial already did where a header says too little.

**What else was needed: a bound for products.** 200! is under 2^1300, but no closed form says so. A loop's recorded turn is run on ranges, at most 520 times, only where a claim is still open. It reads constraints and not the program, and is counted apart ("Turns"). It bounds 200!, a carry and a sum of digits.

## 2. The programs

| | |
|---|---|
| the three | `maximum`, `sorted`, `json-tokenize` |
| held in ℤ by today's too | `fact`, `fact-limbs`, `power`, `partitions`, `big-divmod`, `big-sqr`, `mod64`, `table-past-word` |
| **today's holds them otherwise** | `ascription-double` (a double word); `u64-square`, `u64-values`, `fnv64` (`uint64`); `wide-seed` (two `uint64`) |
| no number past the word: only the bound of a carry was missing | `limbs`, `big-limbs` |

None of the 15 is *decided* by the double word or a residue mod 2ⁿ: held in ℤ they give the same answers. Those five are 59 to 120 times *slower* for it (§5).

Of B's 50 programs 47 are taken, against 29; of A's 25, 4 against 2 (`json-tokenize` is in both). Not taken: `tree` (9 of 144 claims open, as before), `table-eq` (equality of two tables), and `shoelace`, which has nothing to judge but `main`. `workspace` prints but its answers were again not compared.

`partitions` was compared on its one input. Its run in ℤ is too long for this experiment's own interpreter, as is that of `u64-values`, so there only the two compilers' programs were compared.

## 3. False claims

| | |
|---|---|
| facts asked of runs | 13,368,117 facts and claims, on 40 inputs a program: none false. `workspace` was asked nothing and `partitions` nothing at its size; with a table of 31 instead of 1,001 it was asked 16,346, none false |
| changed programs, the new ones | 209 changes to 19 programs: 142 taken by both with the same answers, 53 refused by both, 2 only this one takes, 1 only today's; 7 taken by both and never end, 4 changed a function nobody calls |
| changed programs, the old ones | 150 changes to 30 programs (`ping` left out, as before): 116 the same answers, 28 refused by both, 1 only this one, 1 only today's; 3 never end, 1 (`workspace`) not compared |
| random programs | 700 with numbers of any size (5,600 runs; 551 of them had one past the word) and 700 with pieces of tables (4,200 runs): no answer wrong |
| claims written to be false | 10, each refused, and its true neighbour proven |
| planted faults | 7 in how a number is held and 3 in pieces of tables, each seen |

What only this one takes, read by hand:

- `fact-limbs` begun at 2 instead of 1: 2·200! < 2^1300, true.
- `workspace` answering a table of 0..65536: true, since a product of two bytes is at most 65,025. Today's refuses, because one table would be held in two ways. Mine then asks the caller for `[]uint32` where the header's set would be `[]uint16`. **The proof is right and the choice doubtful.** Its answers were not compared.
- `ascription-double` answering 0..3^40: true, and **a fault of today's compiler**, below.

The two only today's takes: a tuple written into a table of another shape (`product`), and a loop in `big-limbs` that no longer ends, where the ranges are true and the judge still refuses a way round that is never taken.

These are searches and not a proof. The argument is DESIGN.md §9.4 and §10, by hand.

**The harness had a fault of its own.** It wrote "not taken" where only the sampling had run out of its 40 s, in 14 of the 209. I read all 14: 3 never end, 4 changed a function nobody calls, and the other 7, with every place the change could have been made, are 20 programs whose answers I compared on every input: the same.

The changes were made with the binary before the last mending. The last one was then given all 625 programs those changes can mean: it takes the same ones, and writes the same text but in three programs, whose changes were run again.

### A fault of today's compiler

```oro
export fn run(n ∈ 0..2^40) (0..3^40) { n * n / 2^40 }
```

On Go, at main's `53b392e46`, `gen` stops with "IR_P does not verify: W5: %15 is int … and flows into the function's result, which is int 0 12157665459056928801". The browser and windows take it (tried at `c06d62d59`). The result's set is past the word and the value, a double word brought back, is held in one. Not a wrong answer. Not mended here.

## 4. The time

Whole commands, loading included, medians of 5, in turn, begun on a quiet machine. Taken with the binary before the last mending, which changed the text of `u64-digits` alone among these.

| | before | now | today's, store off | today's, store on |
|---|---|---|---|---|
| the 34 together | 5.26 s | **5.24** | 11.31 | 4.17 |
| `merge-sort` | 0.22 | 0.21 | 0.27 | 0.13 |
| `parts` | 0.22 | 0.24 | 0.26 | 0.15 |
| the 19 newly taken together | | **10.63** | 5.17 | 3.13 |
| the same without `u64-values` | | 4.83 | 4.93 | 2.99 |

`parts` was measured six times over the day's binaries, since the machine was not always quiet: 1.09, 1.09, 1.11, 1.18, 1.13, and with the last one 1.11 (1.08 by the least of 40 runs). Deciding and writing each grew by about 0.01 s in the runs I looked at; I did not find what in them.

**`u64-values` takes 5.8 s, against 0.24.** This is the worst of the trial. Its questions have coefficients of more than 64 bits, and the integer simplex works on them with big arithmetic. `partitions` is 4 times slower than today's and `wide-seed` 2.4. The other 16 are between 0.3 and 1.4 times today's with its store off. With its store on, today's is faster on all but two of the 19 (`json-tokenize`, `big-sqr`).

## 5. How fast the code runs

`speed.py`, beside today's on the first 8 inputs, the least of 7 turns, on a loaded machine: a difference under a third says nothing.

| | mine / today's | why |
|---|---|---|
| `parts` | **1.03**, was 4.13 | §6 |
| `record-order` | **0.93**, was 2.54 | §6 |
| `fnv32` | **0.97**, was 1.36 | §6 |
| `big-limbs`, `mod64` | 0.73, 0.77 | not looked into |
| `table-past-word` | 1.33 | |
| `power`, `json-tokenize`, `limbs`, `maximum` | 0.85 to 1.15 | |
| `big-sqr`, `big-divmod`, `fact`, `fact-limbs` | **3.0 to 3.9** | today's multiplies in place where nobody else holds the number, mine allocates: read in the text of `fact`, not profiled |
| `u64-values`, `fnv64`, `ascription-double`, `u64-square`, `u64-digits`, `wide-seed` | **59 to 120** | today's holds the number in a `uint64` or a double word, mine in a `*big.Int` |

`fact`, `fact-limbs`, `ascription-double`, `power`, `json-tokenize`, `limbs` and `maximum` were timed with the binary before the last mending. `partitions` was not timed, and most of the first trial's programs were not timed again.

## 6. A table read by one loop

This was asked for if time was left. **It is a hole too**, solved the same way after the walk.

`parts` was profiled first: 13 tables made a call, 43% of the time making them, and most of the rest copying. Two rules, both over the written code:

- **A piece `t[a:b]` is held as its table, a start and a length**, unless it is answered or written, when it has to be a table of its own.
- **A table that is only read is not made**, and each read does its rule: where the rule is a few operations, or where the table is read once an entry by one loop.

`parts` made 15 tables and had 22 loops; it has 2 and 9, against today's 3 and 10. The three programs that were slow in the first trial are as fast as today's.

When a rule is cheap enough to be done again at each read is a guess, not a law. A wrong one costs time and no answer.

## What failed first

- **I broke a bound while mending a time.** `packet` took 1.28 times longer to compile, from 520 turns that could not end. My rule for giving up took a range that slides down to 0 for one that does not shrink, and `u64-digits` lost its bound of 180. Nothing was false, but its sum of digits was held in ℤ. I saw it only because its Go was so slow. The corpus, the facts and the random programs were run again after mending it.
- **A table of the first trial was always empty**: which operation is which comparison, filled in the wrong order. A test on a type never cut an arm there. Found because comparisons past the word were refused by the verifier.
- `big % small` was written where the divisor was past the word. The random search found it on its first run.
- A question with a number of more than 4,096 bits stopped the solver. It is now unanswered, and the claim open.
- The run accused six true programs, over constants past the word that owe nothing. The judge was wrong.

## Paid and bought

| | |
|---|---|
| the compiler, its text, proofs, refusals, language | unchanged |
| bought | 18 programs of B, all that numbers past the word stopped; the tables of `parts` |
| code | 8,821 lines without blanks, comments and tests, from 7,520: `pieces.go` 571, `rho.go` 405, `turns.go` 227; tests 1,041, from 678 |
| compile time | §4 |
| run time of what it writes | §5 |
| memory | under the 3 GB cap, not measured otherwise |
| rules made less general | none |

## Not built

The double word, `uint64` and residues mod 2ⁿ as ways to hold a number; a big number multiplied in place when nobody else holds it; windows' limbs; other targets than Go. And from the first trial: text, maps, doubles, hosts, a call kept as a call, a table's columns.

## What it says

1. **What could still end the idea did not.** How a number is held needs no second walk, because no proof here leans on "it fits".
2. **That is also the condition to keep.** A compiler that assumes "it fits" after an operation to prove the next would have a cycle between facts and representations.
3. **What is missing now is ways of holding a number, not walks.** The double word and `uint64` would be more values of the same hole. I expect the same solution to serve, with an order of more than two; that was not tried.
4. **The solver, not the walk, is the cost on numbers past 64 bits.** `u64-values` shows it.
