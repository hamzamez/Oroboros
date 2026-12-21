# Assessment: base32's law, the survey's walls that were down, and two programs of cryptography (2026-12-21, evening)

Taken as the plan set by [assessment-2026-12-21d](assessment-2026-12-21d.md) ends: four commits since 9b757220, its three items done.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, the prover's two faults, then lib/base32 with its law | **Done** ([storechain](../gauntlet/results/storechain-2026-12-21.md), [base32law](../gauntlet/results/base32law-2026-12-21.md)): three faults of the claims' prover fixed and one of the outliner; lib/base32 in, its law D ∘ E = id proven of every alphabet |
| 2, the survey's walls that are down | **Done** ([surveyc](../gauntlet/results/surveyc-2026-12-21.md)): C's bufio windows, J's CopyBuffer, F's Fd declared and run; N counted; Q shown to be flag.Int's isomorph |
| 3, two programs | **Done** ([totp](../gauntlet/results/totp-2026-12-21.md)): totp (RFC 6238's vectors) and sig (Ed25519, RFC 8032's vector and its law) |

## 2. What this round established

- **The prover's limits were orders of search, not of logic.** Each fault was a law applied too late or too widely: McCarthy's axiom one
  store a round, where stores to distinct places are one store of several; a ∀ over a conjunction asked whole, where it is its parts;
  a ∀ instantiated at every index there is, where an instance is what a read asks for (E-matching's trigger, outside the array property
  fragment). Each fix is a law, and each made a proof that had failed take a second.
- **A cost moves to where it is needed, or it is wrong.** Asked apart at once, the ∀ cost base64's proof six attempts it had not needed;
  asked whole first and apart where the whole fails, base64's proof is as before and base32's pays for its own parts.
- **A proof is written as a person writes it**: a lemma per byte with only its own premises, and an identity about integers stated by
  itself before it is used among tables. The same claims in one lemma were not proven.
- **A witness is of its rule, not of a program**: two witnesses of the places rule went blind when their programs no longer needed it;
  the rule's witness is now a claim that needs thirty instances under any order of search.
- **The memory model's three shapes were already decided** (pointers-research §2.4, ADR 0084's P4, ADR 0191): the survey's C was the
  lent shape, built; Q is the retained one, which `flag` needs nothing of.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 9b757220 HEAD`: **21.7 → 20.3 : 1**. The compiler 164,453 to 164,849 lines; the language's programs 7,576 to
8,128, base32's library and law most of it. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 8,051 of 8,053 operations, 1,612 of 1,644 loops; every operation of the new programs proven, base32law's 1,002 among them.
  Owed ranges 1,447 → 1,726, every one of them the new programs' (base32law 263 on the browser, as base64law's 52), the ceiling raised
  with its reasons.
- **Host APIs**: 2,179 of Go's 3,121 names declared by hand (2,166); the survey's C, J and N 0; declarable today 3,071.
- **Proof work**: base64's proof 46 hard attempts to 47; lib/base32 compiles in 8 s where it was refused after 2½ minutes.

### 3.3 Soundness

No wrong answer found or shipped. One fault of the compiler that a reader could meet, windows' IR_P refused for base32's digit (W6, the
outliner's generalization too general), and one of the IR's text (an applied set not read back), each found by a program and fixed.

### 3.4 Process failures

1. **A conclusion read off the wrong refusal**: "the invariant passes now" was the ensure's refusal printed first; the eight-letter
   invariant had not passed. Found by reducing to the loop alone; a refusal says which claim it is about, and a reading of it must too.
2. **A rule caught something it was not for**: `appliedSet` took the unit's spelling `prod()`; its own witness caught it. A rule's
   domain is stated before its code (an application has arguments).
3. **A witness's arithmetic was mine**: TestTwoEqualConstantsAreOneParameter expected 15,090,271 where the programs said 15,092,701 on
   both targets. The programs were right; the test's sum was written by hand.

### 3.5 Direction

The round was the prover, two thirds, met by a program, and the standing goal a third: thirteen names and two programs. The survey's
walls now: A 8, B 10, D 5, E 2, F 3, M 2, O 3, Q 17; every one a decision made or a language wall (a function the host keeps, an interface
the program implements, reflection, complex numbers), none a stale label.

## 4. The decisions

None new.

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **The book's findings since this round's start**, read from the exchange, and each of the compiler's taken in order.
2. **A claim of a hash's size**: a Sum of SHA-1's is 20 bytes, so totp's check is a proof; the hash's Size as its declaration's claim.
3. **Go's packages, two programs**: of packages no program of the corpus runs, chosen by their algebra (index/suffixarray's search, a
   suffix array's interval; mime/quotedprintable with its law). hamza may name others.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar;
MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a
structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency;
Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two
numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests; what a call leaves as it was of a host's
object, and the two allocations of π's round; the guards' equalities in the numbering and a shared procedure of equality (each
measured); a memo of a library definition's proof across programs; the propagator network; a function the host keeps beyond the call;
the double word's refusal naming the program's operation; N's arithmetic in a claim as the logic's ℚ; the retained shape (ADR 0084's P4)
until a program needs FindTextA; a ∀'s instances by a pattern of several variables or of a quotient.

## 6. For hamza

1. **Push**: main after this batch's merge; the book has L162 to L165 to read.
2. **The compile-time accept**: `check -timing -accept`, tonight.
