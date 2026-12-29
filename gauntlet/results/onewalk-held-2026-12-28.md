# One walk, and a number in one word or two

*An experiment, on the branch `onewalk` with its code (`experiments/`); nothing of it is in the compiler.*

2026-12-28. The third trial of experiments/onewalk, after [the second](onewalk-big-2026-12-28.md). Its design is §11 of DESIGN.md, committed before the code; what building it corrected is marked **Built** there. Nothing of the compiler changed.

The question: can a number be held in a `uint64` or in two words by the same solution that chose "word" or "ℤ", filled after the facts are solved, with no second walk, and with Go as fast as today's?

**The answer: yes.** The six programs that ran 59 to 120 times slower than today's now run at 0.85 to 1.02 times. The code is walked no more often than before, and compiling the first 34 takes the same time.

## The conditions

| | |
|---|---|
| each body walked once, the two tests unchanged | **met**: both tests are byte for byte those of the second trial |
| the six programs within 1.25 times today's run time | **met**: 0.85 to 1.02 |
| the four searches find nothing false, numbers drawn around 2⁶³, 2⁶⁴ and −2⁶³, a fault planted for each rule | **met**: none found; every rule's fault seen (§3). One rule turned out to be about how much is held and not about soundness |
| the 34's compile time no worse by a tenth together | **met**: 5.48 s before, 5.48 now; no program of them a tenth slower |

## 1. The solution

**A machine word does not hold a number. It holds its low bits.** Reading them back needs a window the number is known to be in. So a way to hold a number is a width and a window: S = [−2⁶³, 2⁶³) and U = [0, 2⁶⁴) in one word, DS = [−2¹²⁷, 2¹²⁷) and DU = [0, 2¹²⁸) in two, and ℤ. With their intersections they are closed under ∩, so every set has a least window that holds it. S and U are not comparable: what may be −1 or 2⁶⁴ − 1 needs two words. That is the lattice; it is not a chain.

Two questions are asked of the written code, and each is a reachability:

1. **Which windows may a number be outside of?** Forward, from where it is made to where it is handed on, stopped where what receives it is proven inside the window.
2. **How many of its bits does anybody ask for?** Backward. Sums, products and the bits' operations ask of their operands what is asked of them, because x ↦ x mod 2ⁿ is a homomorphism of them. A mask of k bits asks for k. A quotient, an order, an index and an answer ask for all.

A number is held in the lesser of the two, and read back only where its window says how. This is what a product under `mod 2^64` needs: it is past two words, and one word of it is all anybody asks.

**No second walk.** The facts are solved first and speak of ℤ. The first question reads facts, the second reads operations, the writing reads both. No arrow goes back. The rule of one premise a clause still holds, so each is what its seeds reach.

### The two traps

- **A `uint64` proves nothing of what is in it.** Bits that are not read back are written with the type `u64`, which claims no range, and only sums, products and bits take them. An order or a quotient asks for all, so it can never be given one; the writing refuses loudly if it is.
- **A choice is held by what is known of the choice.** The clause of an arm is cut by the set proven of what receives it. I expected this to be a rule of soundness and planted the other: it gives no wrong answer here, since a wider window holds the number too. It only holds more numbers wide. Its test asks how the choice is held.

## 2. The programs

The corpus is the second trial's: 47 of B's 50 and 3 of A's 24, the same ones as before. `ir.Verify` and the judge take each, no answer differs from today's in 1,101 runs, and all 53 functions have today's signature.

`fact` was not asked for: 30! is below 2¹²⁷, so the same solution holds it in two words and makes one `*big.Int`, at the answer.

## 3. The searches

All on the last binary but for two switches that plant faults, added after; the code it writes was compared over the corpus, all but `u64-values`, and is the same.

| | |
|---|---|
| facts asked of runs | 39,250,251, and 39,519,702 with the inputs drawn beside the ends of the windows; none false. `partitions` needed a run of its own, 2,631,264 facts |
| random programs, by a reading of the IR | 150 at the ends, 1,800 runs; the second trial's 150, 1,200 runs; 80 of pieces; none differs. A longer run of 300 and 3,600 was made during the work |
| random programs, built by Go | 400 at the ends, 40 runs each: none differs. Today's compiler takes 385 of them and refuses 15 |
| changed programs | 364: 257 taken by both compilers, none differs; 8 taken by mine only, none differs from the reading of the text, one of them never run; 81 refused by both; 11 refused by mine only; 7 never end, since the change stops the loop's counter |
| false claims | the suite's, among them claims past the word: all refused |

Two searches are new. `TestRandomNumbersAtTheEnds` writes programs over numbers beside the ends of the windows, with residues, masks, choices whose set is less than an arm's, loops of two words and tables of either. The same programs are then built by Go from both compilers and compared (`edges`), because a test that reads the IR says nothing of what Go accepts.

**The second trial's random search was weaker than I reported.** Its arguments were cut to 64 bits when drawn, so a parameter `m ∈ 0..2^70` was always 0. No number past the word was ever *given* by that search; the ones it had were made by the program's own operations and constants. It is drawn exactly now, and the old programs were run again: nothing false.

| the fault planted | programs it is seen in, of 41 |
|---|---|
| a window's clause left out at a meeting; at a table | 4; 2, of the ten of the second trial |
| every number taken for a natural | 16 |
| a quotient's operands asked for their low bits only | 1, refused by the writing |
| more bits dropped than a mask allows | 8, the first refused by the writing |
| a word extended by zeros and not by its sign | 6 |
| a carry lost; a borrow lost | 2; 1 |
| the high words alone compared | 2 |
| the bits of numbers below 0 taken for a natural's | 3 |
| one operand's range taken for both | 9 |
| a constant read back without its sign; a digit of a mask that is 0 taken for all ones | 1; 1 |

The clause that keeps a number read out of ℤ in ℤ, and the one that takes an answer's type from its header, are about how much is held and not about soundness: each is seen in the text or the signatures.

## 4. How fast the code runs

`speed.py`: beside today's on the first 8 inputs, the least of 7 turns, in one process. The machine was shared (54% busy at the start), so a difference under a tenth or so says nothing.

| | second trial | now |
|---|---|---|
| `wide-seed` | 119.88 | **0.85** |
| `u64-digits` | 88.97 | **0.99** |
| `u64-square` | 79.96 | **1.01** |
| `ascription-double` | 76.39 | **1.00** |
| `fnv64` | 68.88 | **0.99** |
| `u64-values` | 59.44 | **1.02** |
| `fact` | 3.02 | 0.54 |
| `big-divmod` | 3.82 | 0.04 |
| `mod64` | 0.77 | 0.01 |
| `table-past-word` | 1.33 | 1.03 |
| `big-limbs` | 0.73 | 0.83 |
| `big-sqr` | 3.59 | 3.17 |
| `fact-limbs` | 3.92 | 3.84 |

Two more passes of the six, beside another timing run of mine and on a busier machine, gave 0.85 to 1.05. The text of the six is nearly today's, operation for operation.

`big-divmod` and `mod64` are not the Go compiler taking the work away; I read both. Today's holds a number in `*big.Int` when two words cross a loop or a quotient, and here they may. That is a gap of today's compiler this trial shows.

**Why `fact` was 3 to 4 times slower: confirmed.** Its loop written by hand three ways, for 30!: a new number each turn, 1.4 to 1.6 µs and 60 allocations; the product made in place, as today's text does, 0.30 to 0.34 µs and 3; two words, 0.13 to 0.15 µs. `big-sqr` and `fact-limbs` are past two words, so they are still 3 to 4 times slower. The mend is the question of the last section, who owns a number: not built.

## 5. The time

Whole commands, loading included, medians, the second trial's binary and this one's in turns.

| | second trial | now |
|---|---|---|
| the 34 together, 9 each | 5.48 s | **5.48** |
| the 19 that need numbers past the word, 5 each | 11.38 s | 8.73 |
| `u64-values` | 6.08 s | 3.53 |
| `wide-seed` | 1.09 s | 1.08 |
| `partitions` | 0.93 s | 0.97 |

Today's compiler was not timed again in this window; `partitions`, `wide-seed` and `u64-values` stay well behind it. `ascription-double` reads 1.21 by the medians and 1.09 by the least of 5: not looked into.

**`u64-values`: half of it was mine, and is mended.** Nearly half its time was the question whether its loops end. For each thing known at a turn the solver asks whether a turn makes it smaller, and it began with the facts met last and not with the guard `k < 4000`. For a random generator's state all of these fail, each a question of 260 to 280 formulas with factors near 2⁶⁴, which the simplex does in `big.Rat`. What a turn changes by a constant is now tried first: it is read off, not asked. The order changes nothing that can be found. What is left is mostly "is this inside the word", where the answer is no.

**A slow case, not mended.** 7 of the 400 random programs took 12 to 46 s to decide, on a busy machine. I looked at one: a claim about the residue mod 2⁶⁴ of a product by 2¹²⁸ + 2, which is false, reaches the last effort, and the questions there take 6 s each. The second trial's binary takes as long. No program of the corpus shows it.

## What failed first

1. My generator's arguments, cut to 64 bits (§3).
2. **An operation of constants.** Go computes it exactly and refuses what is past 64 bits (`9223372036854775807 << 1`). One program in a hundred; no test of the IR could see it. Such an operation is computed as it is written.
3. **`x & 0` on 64 bits.** The Go printer (`ir/golang`) writes it as a plain `0`, which `:=` makes an `int`, and Go refuses the program. The fault is the printer's, but I have not seen today's compiler give it that IR: it took the same program. A digit that is 0 or all ones needs no operation, so mine writes none.
4. **A wide answer.** Where the header says only `Int`, mine answered `uint64` and today's `*big.Int`. The harness fits itself to each side and hid it; comparing the signatures showed it. An answer's type is the header's, so a `uint64` needs a header that says so.
5. **The least window is not the cheapest where the host has ℤ.** An entry of a ℤ table was taken apart into two words and put together again. One more clause: what is read out of a place of ℤ, and is not known to fit 64 bits, stays there.
6. `mod64` answered `*big.Int` for a sum of two remainders: the prover did not show the sum inside the word, though the operands' ranges do. They are asked first now.

## Paid and bought

| | |
|---|---|
| the compiler, its text, proofs, refusals, language | unchanged |
| bought | §4's speed, and `fact` in two words |
| code | 10,110 lines without blanks and comments, from 9,300 by the same count: `rho.go` 463, from 405, and `fill.go` 675 new; tests 1,321, from 1,041 |
| compile time | §5 |
| run time of what it writes | §4 |
| memory | under the 3 GB cap, not measured otherwise |
| rules made less general | none; one premise a clause still |

## Not built, not measured

- A table of double words: its entries are ℤ's. An answer or a parameter of two words: ℤ too.
- The quotient of two words by two, or by a word that is not a constant; a shift of two words by an unknown amount; these go through ℤ and back.
- Any target but Go. Windows has no ℤ of its own, so there the top of the order is limbs and not `*big.Int`; the browser's word is 53 bits, so its windows differ.
- `workspace` takes no random input by this harness, as before, so it is not compared.
- Run time was measured for the programs of §4 only, and not for the rest of the corpus. Memory was not measured. No time was taken on a quiet machine.

## Could the same solution choose how a table is held, and who owns it?

**How it is held: yes, and half of it is here.** A table is already one unknown, whatever names it has, with a flow in (a write) and out (a read). Its entries' width is the same first question with more windows: a byte, 16 and 32 bits, signed and not. They are closed under ∩, so a least one exists, and every clause has one premise. A caller's table is fixed by the header, as now. I see no obstacle. What the theory does not say is which is *faster*: a byte is smaller and has to be widened at each read, and that was always a measurement here.

**Who owns it: the question before the choice, yes; the choice itself, only with a rule added.**

- "Is this table still asked for after this point?" is backward reachability, exactly like the bits asked for. It depends on no representation and on facts only through the arms that cannot be taken. So it can be solved after the facts, once, and the copies written at the walk (`copied`) can become holes: the same storage where nobody asks for the old one again, and a copy otherwise.
- But a copy is not the least solution of a set of clauses. When two names of one table are both used after a write, one of them must be copied, and either will do. Two incomparable answers have no least. A rule has to choose (the later writer copies, say); then it is determined, in program order. The cheapest choice over a whole program is a coalescing problem, which is NP-hard in general.
- And it has to come **before** the width: a copy makes two tables of one, and each may then be held its own way. So the order would be facts, who is asked for after what, copies, windows, bits, writing. Still no arrow back, **provided** no fact is ever read off a copy. That is the same premise as "a `uint64` proves nothing", and it is the one I would plant a fault against first.

I have built none of this. The part I would expect to fail is a loop that swaps two tables: there what is asked for after a turn depends on how the turn hands them on, so the reachability has to go round the loop, and "the same storage" has to be decided for the pair.
