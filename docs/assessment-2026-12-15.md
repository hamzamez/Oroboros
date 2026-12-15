# Assessment: what is known, carried, and who owns it (2026-12-15)

Taken because ten days or 30 commits is the rule and 25 commits have passed since [assessment-2026-12-13](assessment-2026-12-13.md) (3e195c23), and because hamza asked for it after the book session's work was read. The plan it scores is the one set on 2026-12-13 in
CLAUDE.md, after hamza's "you are not making general algebraic solutions, patching? … take at the system as a whole".

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, what is known is carried ([carried-research](carried-research.md) §5, ADR 0239) | **Done in its steps**: the law as tests; what proofs take as known, run; a fit a claim (`ir/fit.go`); owed where a value is read (`ir/ring.go`); one value under its names; the prover's core, a fact with its place (`ir/known`); the evidence in the IR's text, read by `ir/judge`; the double word a ring |
| 1, then the one set of ownership rules ([ownership-research](ownership-research.md) §4) | **Steps 1 to 3 done**: each operation's modes; a run of the IR with storage, the library's steps included; the one rule of copying. Step 4, Go's passes, open |
| 2, the digits of π on windows, 2.4× Go at 6,000 digits | **Moved, not done**: at 1,000 digits 31.6 → 22.0 ms by freeing the division's rounds, then 23.4 by freeing each digit's render, which leaked. The profile's work on K(ℕ\*) is not begun |
| 3, a map's values of any size | Not begun |
| 4, a refusal that finds its counterexample | Not begun; the quick decision's model is in hand where it finds one (quicksat) |
| 5, Go's packages | None this round |
| found: the night's searches (47,000 false claims, the random residues) | **Done**: a false claim and a wrong answer, both older than the round |
| found: the book's findings 317 and 322 | **Done** |
| asked by hamza: a test's time judged, a leak fails the check, the quick model ends a round, the check's cadence | **Done** |

## 2. What this round established

- **A fact has a place, or it is not one.** The prover's core (`ir/known`) states each fact where it holds; most of the round's false claims were a fact believed where it was never shown, and the last of them this morning was a product of a bound variable, one symbol for every value of it.
- **The IR's text can be read by something that believes no pass.** `ir/judge` asks each range the text says of the Omega test, with how values are to each other read off the text's own tests and loops.
- **Contraction is one rule.** Where a value is given and is not the giver's, or is still wanted, the taker is given a copy; owed to a table and to the caller, and to a join only where owning it frees something the function made. Three passes wrote it with three notions of who owns; one writes it now, and the corpus emits the same.
- **A callee says what it makes.** The frame rule makes a call's result its caller's; a text was the exception, a callee being free to answer a literal. A callee whose every answer is made says so, and its callers free what it gives.
- **A run with storage finds what no proof of ownership does**: the division's read after its give, a zero one entry long, render's loop begun at its operand, each a leak in the library, and each fixed in its source.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 3e195c23 HEAD`: **25.3 → 26.2 : 1**. The compiler 144,721 → 153,400 lines, `ir` +7,959 and `presburger` +468 of them; the tests +3,106. The language's programs 5,720 → 5,862; the acceptance programs unchanged; the largest still `trp/window.oro`, 224 lines, since November. **The round built analysis and wrote almost no program**: the
one written for it was `examples/hash/random.oro`, two generators. That is the next plan's first correction.

### 3.2 Precision and performance

- **Proofs**: 6,014 of 6,016 operations, 1,349 of 1,467 loops. The loops left, 118, the same number as on 2026-12-13.
- **Compile time**: not judged this round, no run on a quiet machine. The wrong cube's refusal 25 minutes → 1.5 s (polybox); 18 compiles slower since 98d6cc06 were found and fitcost brought the windows ones back; Go's +60% solver calls stay owed.
- **Run time**: the digits of π on windows, 1,000 digits, 31.6 → 23.4 ms (medians; Go by hand was 20 ms best of seven); the 2.4× was measured at 6,000 digits, and is to be measured again there. The rest of the changed programs within the noise. Lehmer's and PCG's generators at hand-written Go's speed on both.

### 3.3 Soundness: the round's findings

**On main before this round, fixed in it**, each in [wrong-answers.md](wrong-answers.md): what a loop in the arm not taken ended with, believed; an assumption known outside its arm (a wrong answer with no false claim); a comparator's laws proven from themselves; an invariant proven on entry by what it is assumed for; on windows `(v + q) mod 2^64` of an integer of any size 2^63
short since 2026-11-15; a product of a bound variable one symbol; a definition kept from a reading that failed (a residue printed 0 on Go and windows); an export's own claim owed by no call under `-checked`.

**Made in it and found in it**: a product's low word taken for the product; a value given twice by one jump freed twice; a slowdown of my own, the wrong cube's 25 minutes, which a check passed.

**What found them**: the false claims drawn at random (two), the random residues (three), the book (one), random programs with storage (the leaks), and a check that timed out (one). None was found by a test written for the change that made it.

### 3.4 Process failures

1. **The checks took the day.** 18 runs on 2026-12-15, nine from scratch at 45 to 60 minutes; several reran for an unformatted file, a test that counted the wrong thing, or a library tweak made after the run. hamza decided the cadence: a step is committed to its branch after a precheck and a plain check, and the check from scratch runs once, before the merge.
2. **The build cache was cleared mid-day**, and every check after it built from nothing. At the day's end only.
3. **Tests that could not fail, again**: the planted faults of the run with storage were first written over integers of two words, which have no storage; a shortened witness of a refusal compiled without the fix.
4. **An exchange note said more than was tested.** L116 called a shift by a proven count a machine shift; the rule's test had a computed count, and a parameter, the plainest case, was never asked. The book found it. A rule's test holds its plainest case.
5. **A leak a sample showed was let pass once**, as noise of a random test, and found again three hours later by a seed that showed it plainly.
6. **Two background jobs got away**: a compile left running after its task was stopped, and a check started with a shell `&`, whose end nothing told me. The same two as before.
7. **An hour on a printer's numbering**: the IR's text numbers values in order, and a value's number in it is not its number in the function.

### 3.5 Direction

The plan was right to ask that what is known be carried: most of what the searches found this round was one fault, a fact without its place, and the core removed it as a class. But the round wrote no program that weighs on the language, and the standing measure, windows faster than Go, is behind on the one program measured. The next plan
goes back to programs, and to the K(ℕ\*) kernels the digits of π need.

## 4. The decisions

ADR 0237 to 0240. hamza's this round: a test's time is a review past its budget; a leak fails the check; a model the quick decision finds ends the round; the check's cadence. None reversed.

## 5. The next plan

By dependence, a wrong answer first, each with its program:

1. **The book's compiler faults**: 318 and 319, internal messages reaching a program (a store into a table of tables under `-checked`; `==` of tables of tables), then 320, 321, 323 and 324, refusals that give the wrong reason.
2. **Ownership's step 4 and the reuse inside K(ℕ\*)'s instances**: Go's two passes read the modes; a round's freed storage taken by the next allocation of its size. The digits of π on windows measured again at 6,000 digits, and profiled.
3. **The run with storage models a host's calls**, so a program that prints runs to its end under it.
4. **A refusal that finds its counterexample**: the model is there where the quick decision finds one; the sort refused after 36 s is the program.
5. **A map's values of any size**, by Catalan's numbers.
6. **Go's packages**, between.

And small, when by: `relate`'s memo keyed by its question; a claim's ∀ given its constant's interval (the book's 325 and 327 beside it); the envelopes measured on a quiet machine, to be kept or narrowed; 326's `…`.

### Deliberately not next

The plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235).

## 6. For hamza

1. **The plan of §5.** Nothing in it changes the surface.
2. **Push**, when you like: main passes the check from scratch at its last commit.
