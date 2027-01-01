# What our prover uses, and what else there is

*2026-12-30. Asked by hamza: "survey the literature … all the algorithms published or implemented, and check if we are using the best we could, or are leaving some that could be better". The papers were read by their abstracts and by summaries of them, not whole. What is said of our prover was read in its code, and what is timed was timed here.*

## 1. Is the part that decides slow?

**No.** Every question the prover asked while compiling eight programs was written down, and put to Z3 as well (the copy that Verus carries). The 150 dearest of each, in seconds:

| program | ours | Z3 |
|---|---|---|
| merge, right | 0.12 (all 125) | 0.41 |
| merge, an invariant taken out | 0.30 | 0.63 |
| merge sort, right | 1.48 | 1.26 |
| merge sort, its first invariant taken out | 1.35 | 0.95 |
| merge sort, its third taken out | 5.77 | 2.34 |
| sieve, right | 1.12 | 0.88 |
| sieve, its first taken out | 4.32 | 2.77 |
| sieve, its second taken out | 17.61 | 16.57 |
| `who`, 150 lines over the library | 10.07 | 4.59 |

- On about 250 of the cheap ones, drawn at random from each, ours is faster everywhere: 0.00 to 0.28 s against 0.38 to 0.93.
- **No answer of ours was contrary to Z3's**, on some 3,000 questions. Where ours is "not known" (79 of them), Z3 had a model.
- Z3's time holds reading nothing but the question; ours was taken while the merge check ran, so each is rough.

So an SMT solver in its place would gain at most a factor of two and a half on some programs, and lose on others. ADR 0049's choice stands.

## 2. Part by part

| what it does | ours | the best known | worth taking? |
|---|---|---|---|
| whole-number arithmetic, linear | simplex with asserted bounds (Dutertre and de Moura 2006), a few branches, a dive for a model, then the Omega test and Cooper | the same simplex, with cuts, and the unit cube test for a model (Bromberger and Weidenbach 2016) | **the cube test, perhaps**: it looks for a model at once, and 79 questions we gave up on had one |
| "or" between facts | a search that jumps back to the choice at fault, and **forgets** what it learned | clause learning (CDCL), in every SMT solver | **yes, between questions first** (§3) |
| what was answered before | the same question, byte for byte, if it was a long one | the facts a proof needed, and each model, kept and tried first: KLEE (2008), and later work on reusing unsat cores | **yes** (§3) |
| which facts to give | what reaches the goal, in rounds; then what a counterexample breaks | the same ideas; also by distance from the goal (SHAKE 2024) | **to try** (§3) |
| equal arguments, equal answers | each pair of applications written out | congruence closure, e-graphs | no: pairs made only where a model breaks them were built and were slower, 95 s against 72 (checktrim) |
| ∀ | the array property fragment, complete; a law where a whole side of it stands | E-matching; instances that contradict the model in hand (Reynolds and others 2014) | later: ours has the complete fragment first, which they do not |
| what a loop keeps | up to 80 guesses, the false ones dropped (Houdini) | solving the loop's recurrence (CRA 2015); guided by the claim (Sorcar); IC3/PDR and Horn solvers, Quic3 for tables | **solve it** ([solve-research](solve-research.md)); of the guesses left, only those the claim asks for |
| bounds of numbers | intervals with thresholds, differences | octagons and zones split into independent groups (ELINA 2015 to 2018) | no: strategy iteration, in the loop's design, answers what we lack |
| a loop ends | size-change | linear ranking functions, found completely by linear programming (Podelski and Rybalchenko 2004); several in phases | **yes, small**: a range that shrinks from both ends is `hi − lo`, which size-change on single variables does not see, and we have the simplex |
| products of unknowns | a name with facts of it | the same, more facts added as models break them (incremental linearization 2018) | when a program asks |
| rounding | intervals over the reals | Gappa the same; FPTaylor tighter and dearer | when a program asks |

## 3. What we leave, measured

**A proof needs few of its facts.** The 60 dearest questions without a model, of each of five programs, and the facts Z3 says are needed:

| program | facts given, median | needed, median | nine in ten need fewer than |
|---|---|---|---|
| sieve, right | 287 | 4 | 7 |
| merge sort, right | 407 | 4 | 16 |
| sieve, its second invariant taken out | 836 | 2 | 13 |
| merge sort, its third taken out | 327 | 6 | 13 |
| `who` | 601 | 10 | 29 |

The authors of SHAKE found the same of Dafny's and others' questions: 96 to 99 facts in a hundred were not needed.

**So an answer says more than its question.** If four facts have no model, no question holding those four has one. If a model of an earlier question satisfies this one's facts, this one has a model. Neither needs a search. The questions in the order they were asked, and the part of the time of all of them that each way would have settled:

| program | asked before | holds a kept proof's facts | a kept model does | together |
|---|---|---|---|---|
| sieve, right | 0% | 3% | 0% | 3% |
| merge sort, right | 1% | 35% | 2% | 38% |
| `who` (its first 9,127 of 11,114) | 2% | 43% | 14% | 59% |
| sieve, its first taken out | 32% | 5% | 12% | 49% |
| sieve, its second taken out | 30% | 4% | 22% | 56% |
| merge sort, its first taken out | 46% | 8% | 7% | 61% |
| merge sort, its third taken out | 25% | 12% | 13% | 50% |

**This is a bound from above, and it is of the questions alone.** The facts needed were Z3's smallest, and ours would keep more of them; looking is not free; and the questions are 22 to 43% of a compile of these programs. So of a whole compile **about 12 to 17% at the very most**, and nothing for the sieve that is right.

**What takes the rest** is not a solver. Merge without its invariant is 3 s, of which 0.12 is questions and 2.5 is running the program to find a value that shows the claim false. In the sieve without its second, 9.5 of 31 s is that. The collector of memory was between a tenth and a half of the processor's time.

## 4. What I would do, in order

1. **Solve the loops** (solve-research), which takes the questions away instead of answering them faster.
2. **Keep the facts a proof needed, and the models.** Small, inside `ir/answer.go` and the simplex, which already knows which choices a contradiction rests on, though not which facts. A wrong kept set would prove what is false, so: a planted fault, and each kept set asked again alone when it is made.
3. **Bound what the runs cost**: a claim's runs stop when they stop being informative. Refused programs wait on this most.
4. **A ranking by linear programming** for the loops not proven to end. Looked at, 2027-01-01: of 21 read none shrinks a range from both ends, and what others needed is asked of the prover ([ADR 0329](decisions/0329-a-loops-end-is-a-claim.md)).
5. The cube test, if the questions given up on are still there after 1.

## Why not

- **Z3 or cvc5 in the compiler**: §1; and a question's time in them moves with facts that have nothing to do with it, which SHAKE's authors measured.
- **IC3 or a Horn solver in place of the guesses**: it finds more, by asking many more questions, and its answer is not known beforehand to come. The loops we have are mostly of the two kinds that are solved.
- **E-graphs with rewriting**: our measured cost is not equality.
- **A language model proposing invariants**: a compile must give the same answer twice.

## What was read

[KLEE](https://courses.cs.washington.edu/courses/cse451/15au/readings/klee-osdi08.pdf) · [reuse of cores](https://arxiv.org/pdf/2504.07642) · [SHAKE](https://www.andrew.cmu.edu/user/bparno/papers/shake.pdf) · [the cube test](https://link.springer.com/10.1007/978-3-319-40229-1_9) · [cuts from proofs](https://www.cs.utexas.edu/~isil/cav2009.pdf) · [integer arithmetic revisited](https://arxiv.org/pdf/1503.02948) · [lazy SMT](https://iris.unitn.it/retrieve/b5e7422f-e1d2-4413-a916-cb21c9cbbdc0/dtr-07-022.pdf) · [conflicting instances](https://homepage.cs.uiowa.edu/~tinelli/papers/ReyTD-FMCAD-14.pdf) · [Lean's grind](https://link.springer.com/chapter/10.1007/978-3-032-32589-1_7) · [CRA](https://www.cs.princeton.edu/~zkincaid/pub/fmcad15.pdf) · [Sorcar](https://unpaywall.org/10.1007%2F978-3-030-32304-2_16) · [Quic3](https://arxiv.org/pdf/2106.00664) · [Flux](https://nilehmann.github.io/papers/pldi23-flux.pdf) · [linear ranking functions](https://www.cs.unipr.it/~bagnara/Papers/PDF/Q498.pdf) · [phases](https://arxiv.org/pdf/1703.07547) · [octagons decomposed](https://ggndpsngh.github.io/files/PLDI15-OptOctagon.pdf) · [zones split](https://people.eng.unimelb.edu.au/schachte/papers/sas16.pdf) · [incremental linearization](https://es-static.fbk.eu/people/griggio/papers/sat18.pdf) · [rounding errors](https://arxiv.org/pdf/1707.02115)
