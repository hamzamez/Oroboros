# 0234. A test narrows how a value is held, and a word against a constant past the words is decided; amends 0150, completes 0095

Date: 2026-12-13
Status: Accepted (found by asking why `io.print_int` cost a second of compile on windows; numerals-2026-12-12's last line). Applied at the double word too, 2026-12-16 (joinrow-2026-12-16): the rule is ρ's, of every row above the word, and the double word typing an arm's name as its source left a join in no row

## Context

By ADR 0079 a value's representation is ρ of its proven fact, and by the π-parameters of ADR 0032 a test gives its arm another fact. The rung took the two apart: a π was one value with
its source, so `if n <= 1000 { (n * 7 + 3) % 11 }` at an n of any size computed on big integers what it had just shown to be words. And ADR 0150's taint went back through the test: a
table's index is a word, and asked of `y`, tested `0 <= y < 10`, it asked `y = n * n * n` to be one, and the program was refused.

Random nested tests over ℤ with an exact oracle then refused 20 programs of 40, all correct, and found a wrong answer ([guards](../../gauntlet/results/guards-2026-12-13.md)).

## Decision

1. **A name a test gives a value is held by what the test shows.** Where x lies past the word and its name in the arm inside, the name is r(x), the retraction ℤ ⇀ S, written at the
   arm's head, the test its premise. Where the arm wants the integer itself it takes x, and converts nothing back. A name no statement reads is x's.
2. **So a use as a word asks nothing of what the word was tested of** (amends 0150's closure): the taint stops at such a name.
3. **A word against a constant past the words is decided**: the order of ℤ on S × {c}, c past an end of S, is constant, and so is it on any interval c is outside of. The test is its
   answer and the arm it rules out is dropped. A test between two words stays, whatever the facts say of it: it may be what bounds a counter after the rung, where what bounded it
   before, a value held exactly that shrinks, says nothing.
4. **What is computed where no execution arrives is any number**, so 0, where it could leave the words.
5. **An inclusion is from the word its value is held in**: S ↪ ℤ or U ↪ ℤ, by the row the value has when it is widened. A join the double word holds takes each word as it is.
6. **a rem −k is a rem k, and a / −k is −(a / k)**, where a is no signed word: a numeral's division is by a digit and the unsigned word's is of two naturals.
7. **Rendering is ℤ's at the unsigned word too** (completes 0095): a target states its own there, a later `decimal` whose parameter is that word (Go's `strconv.FormatUint`, the LLVM
   layer's `lang.render_u`), and `io.print_int` on windows is `decimal` and one write.

8. **A map is read at a key of any size** (the book's finding 111, not built by ADR 0147 and 0150 until a program asked): every key enters a map as a word, so dom(m) ⊆ S and
   m(k) = m(r(k)) where k ∈ S, else 'none. The read is the key's test and the read of the name the test gives, item 1's. An insert's key is a word's still: there the map would hold it.

## Why not

- **Split the function at the test**, a version of the arm for the word (specialization): the arm is already apart. What was missing is that its name is a value of its own.
- **Keep the taint and ask the program for a claim**, `y ∈ 0..9`: the test is the claim, proven.
- **Decide every test the facts settle.** Tried: `render`'s `i >= 32` is settled by the digits running out, and dropped it left i unbounded after the rung, where that is not known.
- **A rule for each refusal.** Five were written first, one for each reduced program, and item 3 made them needless.
- **`print_int`'s own digits, kept, at two representations**: it was the language's rendering written a second time.

## Consequences

- A test over ℤ costs what it did and what follows it the word's price. On windows the programs whose text changed compile in a median 0.87× the time;
  one that only prints is a block of 512 bytes larger, its line one text.
- A value read by a test and exactly both is converted once an arm, a load and a compare on a numeral, `Int64()` on Go.
- The generator and its oracle are in the check (`cmd/build/randguards_test.go`), nine programs a run.
