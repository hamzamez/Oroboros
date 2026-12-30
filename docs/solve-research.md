# A loop is solved, computed or said, and not guessed

*2026-12-30. A design, asked by hamza ("why do we have to guess, what do we need to eliminate the guessing"). Step 1 is done, and it changed the order of the rest ([guardbounds](../gauntlet/results/guardbounds-2026-12-30.md)). The literature was read by its abstracts and summaries, and each paper is to be read whole before the step that stands on it.*

## 1. What a loop is

A loop is a state machine: a set of states S, the state it begins in s₀, a relation T(s, s') that is one turn, and the states it leaves from. S is a product of what its variables may hold, tables too, so **every loop is one**. The language has no recursion (ADR 0014), so there is no other way to repeat. What a host answers in a turn is an input, not a state.

What we want of it is **R, the states it can be in**: the least set that holds s₀ and, of each state in it, the next. A claim in the loop is proven when it holds on R.

**R cannot be computed for every loop**, for a loop can be any machine (Turing 1936; Rice 1953). But nobody needs R. **Any set that holds R will do**: a claim that holds on the larger set holds on R. All that follows is which larger set, and how it is found.

## 2. Where the compiler guesses today

| where | what is tried | how it is checked |
|---|---|---|
| the intervals (`ir/interval.go`) | a bound that grows is moved to the next threshold, from a list of the program's constants and guards (widening) | the analysis goes round until nothing moves |
| the prover (`ir/invariant.go`) | up to 80 candidates a loop: what the variables' changes suggest, the guards, the claims, each with its neighbours by one | assumed all, each dropped that a first or a next state does not prove, and all asked again (Houdini, Flanagan and Leino 2001) |

A guess is never believed, so none makes a wrong answer. It costs time, since a dropped one asks the rest again, and it is brittle: a fact is found where something in the text suggests it, and lost by an edit that has nothing to do with it.

## 3. The four ways, by what a turn is

**A. Each variable changes by a constant.** After k turns s = s₀ + k·c, and a guard that is linear held at each turn before the last. So R is a formula of Presburger arithmetic, exact, with nothing tried (Comon and Jurski 1998, for differences; Finkel and Leroux 2002). `i ≤ n` comes out of it, which the one walk still tries. Eliminating k is the Omega test's, which we have.

**B. A variable changes by what is solved already.** s' = s + i, with i = k: s = k(k−1)/2. The closed forms of such triangular systems are polynomials in k, with a residue where a sum is of even numbers. The best equations between variables are known to be computable where a turn is linear and its guards are not read: Karr 1976 for linear ones, Hrushovski, Ouaknine, Pouly and Worrell (2018, 2023) for polynomial ones; for turns that multiply variables they are not computable in general. **A closed form with a square in it must then be used by a prover that is linear**: the products become names with what is known of them, as `x·x` is today. This is the step whose worth is least known.

**C. A turn chooses, or gives a bound and no value.** `lo` or `hi` moves, by what a table holds. No formula in k. Fix a family of facts closed under ∩, as `a ≤ x ≤ b` or `x − y ≤ c`: then **the strongest true fact of the family that a turn keeps exists and is one**, a least fixed point. It is computed without widening by strategy iteration (Costan and others 2005; Gawlitza and Seidl 2007), each strategy chosen at most once. What we choose is the family. A family of a program's own directions, read off its guards and claims, is what the candidates are now; the difference is that the constant in each is computed.

**D. A fact about every element.** "What stands before i is in order". No family above holds it. It is said: by an `invariant`, or by the library function that owns the loop, once, proven once, and every caller is given it. This is already how `sort.by` gives its order.

What is left after A to D is refused, and the refusal names the loop, the claim, and the variable of which nothing is known.

## 4. What is given up

- Some program proven today by a lucky candidate will need an `invariant`. **How many is not known, and is the first thing to measure.**
- A family is a limit that can be said to a programmer; a list of candidates is not. That is the better limit even where it proves less.

## 5. The steps

**Counted (2026-12-30).** Of 293 programs that compile, 230 need nothing tried, 265 only what a turn's changes say, and 292 that and the loop's guards. So the guard's bound is computed now, and what is left as a candidate is derived: from a turn's changes, from its guards, from what it puts in a variable, or from the claim. No program needs an `invariant` written for it. The
search costs about a tenth of a compile, so the steps below are for loops not proven today and for claims lost by an edit, and not for time.

1. **Count.** For each loop of the corpus: which facts its proofs used, and for each, whether A, B or C gives it. Nothing changes. The rest is the list hamza is brought.
2. **A turn recorded once**, T as the walk wrote it, for both analyses. Today each reads the body again at every round.
3. **A**, in the intervals and the prover; count again, and compile time.
4. **C**, over differences first; count again.
5. **B**, where the count says a program wants it.
6. What is left gets its `invariant` or its library function, and the candidates are deleted, if the list is short enough to be right.

Each step keeps the emitted text, or is accepted with its reason; a planted fault for each rule (a turn's change off by one, a guard not read at the last turn, a strategy stopped early). The searches of false claims run at each step, for a rule that is wrong here proves something false.

## 5a. What had to be found is kept

Checking a fact is cheap and finding one is not. Four proven programs, compiled as they are and with one written invariant taken out (from an empty store, a check beside it, so rough):

| program | as written | one taken out |
|---|---|---|
| merge | 0.39 s | refused after 4.0 |
| the sieve | 0.86 | refused after 7.8, or 32.4, by which one |
| merge sort | 2.31 | refused after about 11, for three of them; accepted in 1.52 for the fourth |
| binary search | 0.45 | refused after 0.78 |

So a claim that is needed makes a compile faster, and one that is not needed makes it slower: it is one more thing to prove. What follows is that **what the compiler had to find, it keeps**: a loop's facts are stored beside its proof, under the text of the loop and of what it reads, and the next compile only checks them. A stored fact is not believed, so a wrong store costs time and no wrong answer.

## Not proposed

- **Deciding everything by the machine's finite word.** A state of two 64-bit words is finite, so R is computable in principle, in 2¹²⁸ steps. And an integer here is no word.
- **An SMT solver** (ADR 0049), which would try as we do, elsewhere.
- **Leaving a claim unproven to be checked while running**, unless the program is compiled with `-checked`. See §6.

## 6. A larger set, and what the program pays for it

hamza asked whether the standard can be loosened: prove in a larger set, and leave it to the programmer to narrow it when it matters. For two of the three things proven it is so already.

| what is not proven | what happens | what it costs |
|---|---|---|
| a number fits the word | it is held in two words, or in any number of them, and `gen` says so | time: summing 100,000 small numbers takes 1.54 times as long in two words as in one (24.7 µs and 38.1, medians of five, a check beside it) |
| a loop ends | accepted, and counted as not proven | nothing in the program; it may run for ever |
| **an index is in its table, or a claim holds** | **refused** | the program is not built |

The first two can be loosened because an answer that comes stays right: a wider word gives the same number. The last cannot, for no larger set makes `t[i]` right when i is outside. All that could be done is to stop the program while it runs, and that is what the language exists not to do. The program can say it itself, where a reader sees it: `if 0 <= i && i < len(t) { t[i] } else { … }`.
