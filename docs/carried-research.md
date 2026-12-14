# What is known is carried

2026-12-13, for hamza. "usually when this happens, it is because you are not making general algebraic solutions, patching? so, maybe take at the system as a whole, its parts, how they fit together. and always remember, this oroboros, rewrites
are not an issue."

*Revised the same day after the book session's review (`carried-review.md` in the exchange), whose probes all reproduce. §7 says what it changed and where I hold to the first version.*

**The short version.** The compiler answers one question in several places, each with its own list of cases. Four such questions stand behind the round's faults: what is known of a value, where a fact holds, how a value is held, who owns a storage.
I thought facts were lost from one decision to the next. **Measured, they are not.** What refuses correct programs is that one place does not ask another: the prover proves `a - c + b <= 1000`, and on the next line the decision refuses `a - c + b`; a step the
compiler's library has proven is copied into a program and decided again without its proof; a value seen after a test is on no list of uses. Recommended: tests that state the law first, then the three small pieces that remove what was measured, then one store of
facts with a small core that alone makes them, then a checker that reads what the passes write.

## 1. What was measured

**Facts between decisions** (every decision of every function of 490 compiles, Go and windows, each operation followed by the source it lowers):

| | |
|---|---|
| functions | 1,770 |
| decisions a function | 1.7 on average, 12 at most; 1,395 are decided once |
| operations met again | 153,671 |
| known less of than before | 378 |
| proven before and not now | 22, all one shift inside the numerals' own library, proven there another way |

I had said twenty decisions each and that they lose what they knew. The first is true of no program and the second of almost none: where one statement is decided twice, ADR 0210's mark (`Held`) does its work. It does nothing for a statement that is new where it is
decided, a library's, copied in. This table does not see those, and the next one does.

**Correct programs refused** (random programs, each with a meaning computed beside it, so each is correct):

| | Go | windows |
|---|---|---|
| loops over integers of any size | 0 of 160 | **65 of 160** |
| tests of words and larger values | 2 of 160 | 2 of 160 |

In 64 of the 65 **every** refused operation is the compiler's own: `cur = r * 2^64 + digit; cur / k`, the step by which its library divides a numeral by a word (`targets/llvm/nat.oro`, `qsmall`). Its quotient fits a digit because r < k. That is proven in the library. Copied
into a program it is decided again under what is known there, and r < k is not found. `b / k` does it, b an integer below 10⁴⁰ in a loop and k in 1..9; `b % k` does not, and neither does `b / k` where b has no bound. It is no new fault: the compilers of the last days refuse
the same program. I first read these operations as a conversion between two representations and wrote so here; they are not.

**The smallest cases.** Each pair is one integer, written two ways:

| compiles | does not, or costs more |
|---|---|
| `(a * b) / 2^62`, two operations in two words | `p = a * b; if p > 2^62 { p / 2^62 } else { 0 }`: refused where the result is a word, and where it is an `Int` held in the integer of any size, 15 operations and two loops on windows. In the arm p has another name, the π of the test, and a π is on no list of uses |
| `a + b - c` into 0..1000, its `where` saying so | `a - c + b`: refused, on Go and windows |
| `assert a - c + b <= 1000 && a - c + b >= 0`, **proven** | the next line, `a - c + b`, **refused**: the claims are proven from one store of facts and an operation's fit is decided from another |
| `a + b - c`, one add and one subtract | the same with its result an `Int`: a `*big.Int` on Go, though the `where` bounds it |

**Asked of every order**: a sum of words whose value is proven in 0..1000 is accepted in 2 of the 6 orders of three terms, and in **6 of the 48 orders** of four (a + b + c − d, and a + b − c − d), the same on Go and windows. The orders accepted add first and subtract after.

The second and third pairs are the review's and one made from it. They are worth more than the 65: they are in no pass's library, they are on both targets, and the fourth shows the cost is silent where nothing is refused.

**The prover.** Five false claims were proven, all found in one day, the oldest twelve days old. Four are one mistake: a fact carried from where it holds to where it does not (a spec past its sets; a rule's element, at every index; an invariant, of
what is made later; a choice's range, in an arm that never runs). The fifth is a claim no one asked. The test that now looks for them has found two of the five.

**Ownership.** Eight passes ask who owns a storage and when it dies, 5,000 lines. Go took 2.1 times as long as by hand for want of what the LLVM layer had, and was given one of its own, the eighth.

## 2. The algebra

### 2.1 A value has a type, and it is not only its set

A value of the program is an element x of a set. A value of the IR is four things, and today one of them is written down:

    Γ ⊢ v : φ @ ρ · ω

- φ, the set it is proven in (the facts, recomputed);
- ρ = (H, d), how it is held: a host's carrier H and d : H ⇀ ℤ with d(v) = x (ADR 0083; implied by the type's name, and by which pass ran);
- ω, who owns its storage (recomputed by each pass that frees or reuses).

A pass is a translation T with d(T(v)) = x: a homomorphism, over the identity on the program's values. So what was proven of x is proven of d(T(v)), and T has nothing to prove but that each operation it writes is used in its domain, which is a question about
φ, asked where the operation is chosen. This is typing, as in a typed intermediate language (Morrisett, Walker, Crary and Glew 1999), with evidence (Necula 1997). It is checked by reading each statement once, with no fixed point, **where each loop's head has its
variables' sets and its invariant written on it**; so they are part of what is written.

**One φ, not two.** Today φ is the intervals' (`ir/interval.go`), which the decision and the choice of rows read, and the claims are proven from the prover's formulas, which they do not. An interval is a formula, `lo <= v && v <= hi`, and an operation's fit in its row is a claim. So there
is one store: the intervals are a fast way to make facts of it, and a fit is asked as any claim is, by the cheapest procedure that answers.

### 2.2 A representation is a row of one table

Per target, data: the rows r (S, U, E, the numerals K, the host's integer Z, limbs, JavaScript's pair), and

- for each operation of the language, the rows it is computed in, f : r₁ × r₂ → r, with the facts it needs and the term that computes it;
- for each two rows, a conversion c : r → r′, **an operation of the table like any other**, its domain D(r) ∩ D(r′), its term the target's;
- for an operation that is the identity, a test's name for a value, a join, an ascription, a cell's read, **one rule for every row**: r → r. No row lists them.

**A carrier, and its readings.** Where the host's word is the ring ℤ/2⁶⁴ (Go, the JVM, LLVM), S and U are not two rows but two **readings** of one carrier, the sections of ℤ → ℤ/2⁶⁴ on [−2⁶³, 2⁶³) and [0, 2⁶⁴). `+`, `−` and `·` are the ring's, the same instruction for both, and
compute the right residue whatever lies between (rho-research §6). **So nothing is owed at a ring operation. It is owed where a value is read through a reading**: at a quotient, a comparison, a right shift, an index, a conversion, a print, a boundary. Then `a - c + b` is two instructions and one
obligation, at the result, as `a + b - c` is, and that both orders of a sum are accepted is a theorem and not a hope: they are one element of the ring. Fusion under `mod 2ⁿ` is the ordinary case of it. This is ADR 0150 carried through: a refusal only at a sink. Two words are needed only
where a reader asks for bits past one, `(a * b) / 2^62`. JavaScript's Number is no ring, its sums round, so there each operation owes its fit as today, but for the 32 bits its operators compute in; that is the target's data.

What an operation is *proven* to do in between is still worth having (LLVM's `nsw`, a loop's count), and is kept where it is known. It is no longer a reason to refuse.

A program's representation is then a typing by the table, the least **by cost**: S and U are incomparable as sets, so the order is not inclusion, and on the naturals below 2⁶³ both read the same and a conversion is free. rho-research §7 has the theorem: each value's row rises from the
cheapest that holds its fact, as its uses ask, and the rows are finite, so it ends at the least.

What it says of the two refusals:
- `p / 2^62` in the arm: the π is the identity, so p's name there is in E as p is, and E has a quotient. Accepted, with no rule about π.
- `cur / k`: the numeral's quotient by a word is an operation of the table, K × S → K, with a term. The term is typed once, where it is written, under k ∈ [1, 2⁶³): a theorem, with r < k in it. Putting it in a program is putting a proven term for a name, and
  asks nothing but that k is in its set. **Each statement of the term carries the fact its one proof gave** (`cur / k < 2^64`), not only that it was proven, since the choice of rows needs the bound (a power's products do so already, `Lemma` in `ir/pow.go`); the program's facts meet
  it there. What a program knows may make the copy faster. It cannot make it wrong, so it is never a reason to refuse. (ADR 0035 says this of a library, and ADR 0101 and 0102 that the copy is decided under its site's facts. Both are kept: the
  second for speed and the first for legality.)

### 2.3 A fact has a derivation, and its place is the derivation's

The prover's facts are formulas over names, and each must hold where it is used. Two ways to say where are both wrong:
- **the region is stored beside the formula** (this note, at first): then each rule computes one, and may compute it wrongly;
- **the region is the scope of the formula's names** (the review): then nothing is computed, but it is not true. In

      export fn f(i ∈ 0..9, q ∈ Bool) (Int) where i > 5 || q { if q { 0 } else { assert i > 5; i } }

  the arm knows `i > 5`, and i is the name it was outside, for a test of a truth value renames nothing. By its names that fact holds in the other arm too. An `assert`, a call's `ensure` and a lemma's conclusion are facts of old names as well, and a contradiction has no names at all: `1 == 2`, known in an
  arm that never runs, would hold everywhere. That is the fifth false claim again.

**The region is the scope of what the fact was derived from**, names and hypotheses both. A hypothesis is a name: an arm's condition h : ¬q begins where the arm does, an assertion's h : φ after its statement. A fact is a judgement Γ ⊢ ψ, its place the least context that proves it (a variable for a proof, as for a
number; Howard 1980). The regions of a function are a tree, so of all a derivation uses one thing lies deepest, and the fact holds from there. So:
- a fact is (ψ, the deepest thing it rests on), **one place, made by the rules as the deeper of their premises' and by nothing else**. There are no sets to keep, and no rule takes a region;
- there is no rule of weakening. A fact holds wherever its place is above.

The rules that make one:
1. what a statement defines, at the statement;
2. an arm's condition, at the arm; an assertion, after it;
3. a function's equation, **under its domain**: x̄ ∈ D ⇒ f(x̄) = e, for every f alike, a spec, a quotient, a read;
4. an instance. A fact of every index is **a function from an index to a formula**, so an instance is an application. What a rule's element is at i is the rule's body evaluated at i, in the logic, as the evaluator evaluates a body: no name is replaced, so none is missed;
5. a join, of two arms' facts, each under its condition;
6. a consequence, by `presburger/`.

A loop's invariant is of what is above its head, which is the one thing asked of a candidate.

**Nothing else makes one, by the language's own means**: a Go package of its own with no field exported (Milner's LCF, 1972). The prover is today one struct with 35 maps, and any file of `ir` writes a hypothesis. The search outside may be as clever as it likes. The false claims are, in order, (3) with no domain; (4) by replacing
some of the names; a candidate of what is below; (1) at no place. None can be written.

### 2.4 A claim is numbered from the syntax, and ends

A count of claims made against claims ended sees one that was dropped, and not one that was never made: a variant's payload was owed to no one since the evaluator had no line for it (ADR 0227). So the numbers come from the trees, by a walk that knows nothing of the evaluator: each call's arguments, each index, each division,
each `assert`, each header. It is 𝒪 of [spec/abstract.md](spec/abstract.md), the one of its meanings still not built, and the evaluator's oracle as `core/usage.go` is for relevance.

One claim of the text is many of the program, a call staged thrice, or none, an arm that staging decides. So what ends are its instances, in one of five ways: proven, run, believed with its reason, refused, **or not reached, said by whatever decided the arm**. A number of the text with no instance is the fault.

### 2.5 An owner is part of the type

ω is *static*, *borrowed from v*, or *owned*, and the rules are ADR 0084's: an owned value is moved once or dies once. One analysis finds each owned value's birth, its moves and its death. What a target does at a death and at a birth is its own:

| | at a death | at a birth |
|---|---|---|
| the LLVM layer | the region is free, with its size | a region it fits, or a new one |
| Go | the object is spare | any spare one, or a new one |
| the JVM, JavaScript | nothing | nothing |

What ADR 0100 and ADR 0238 each found, that a loop carries what is spare round by a permutation and the count is conserved, is one theorem of it.

## 3. What it would replace

| part | today | lines |
|---|---|---|
| representations: words, big, double, its expansion, pairs, limbs, exact, rho, rows, fuse, mod, ztable, decided guards | thirteen files | 8,700 |
| the prover's facts: prove, content, invariant, spec, rows, rank, relate, congruent | eight; the search stays, the making of facts goes to the core | 6,600 |
| ownership: release, reuse, numerals, texts, Go's two, segments, sunk copies | eight | 4,800 |

**What is believed.** Beside the passes, and before any is replaced, a checker that reads the IR's text and nothing else: each value's set, its row and its owner, each loop head's invariant, each operation's reason (an interval, a claim's number, a library's theorem at these arguments); each statement read once. W11 and W12 are this already, for
storage. It needs the evidence in the text, where five marks are today "in memory only" (`ir/ir.go`). What is believed is then the checker, the table, the arithmetic of intervals, **and the prover's core with `presburger/`**: a reason that is a claim's number is as good as what proved the claim. (That last part could be left out of it one day, the Omega test giving its
refutation to be checked.) The passes are then search. They may be wrong, and are refused.

I do not say what they would come to. rho-research said 11,000 would be 6,000, and then that nothing need be merged.

## 4. The case against, and what would show this wrong

- **rho-research §12 concluded that merging the passes buys nothing**, because no function of the corpus holds two rows that meet. That was read off our own programs. The random ones are refused in 4 of 10 on windows. The note's theorem stands; its
  judgement of need does not. *So the test is the random programs, and not the corpus alone.*
- **A typing may not print what the passes print.** Where the emitted text differs it is judged as any change is: the same up to names, or no slower by the clock.
- **The table may not say everything.** I had feared for fusion, which computes in a row that does not hold its result. It is the other way: the residues are the carrier (§2.2). What it may not say is a row whose operations are whole functions, K's and the limbs'.
- **What is owed at the reader loses what was proven in between**, where LLVM used it. If the loops of the gauntlet are slower by more than the noise, the flags are to be proven apart, as a fact and not a condition.
- **The core may be slow.** If freq or the sorts take longer than 1.2 times as long, it is wrong as made.
- **It may be two things.** The prover's core and the table of rows share the idea and no code. Nothing is lost by building one and not the other.

## 5. The order, each step with what ends it

0. **The law, as tests.** *Acceptance and how a value is held do not change under a change that keeps the meaning.* Not for every such change: whether two programs mean one thing is undecided, and what a compiler accepts is decided (Rice 1953). So it is stated for a list of equations, and each is either a theorem of the design or a
   failure with its name:

   | equation | holds by |
   |---|---|
   | `f(e)` is `x = e; f(x)` | one rule for what is the identity |
   | `e` is `if c { e } else { e }`, and e read in an arm | the same |
   | the order of a sum, and `a * (b + c)` | the ring, §2.2 |
   | a definition kept or inlined | ADR 0102 |
   | a set made narrower is still accepted | **nothing yet**: the intervals widen, and widening is not monotone (Cousot and Cousot 1992). To be measured |

   And **facts are run, not only claims**: each fact the prover uses, at a run that comes to its place, on random inputs. A false one is found the day it is made, whether or not a claim has leaned on it. Ends when both run in the check on four targets and their failures are a list.
1. **A library's facts are carried into its copy** (§2.2). Ends when windows refuses none of the 160 for a step that is the library's.
2. **One rule for the identities**, asked by every choice of row through one function. Ends when the pairs of §1 with a test or a name are one program again.
3. **Claims numbered from the syntax** (§2.4). Ends when a claim dropped on purpose, before the evaluator or after, stops the compile.
4. **The prover's core**, its own package (§2.3). Ends when the five false facts are attempted through it and refused; every fact of the corpus is true at every run; 50,000 false claims, half of them the corpus's proven ones with a constant or a relation changed, are refused; no proof is lost; the time holds.
5. **One store, and the first carrier**: a fit is a claim of that store, and S and U are the readings of one ring, owed at the reader. Ends when `a - c + b` compiles as `a + b - c` does, for every order of a sum of up to five terms, and the gauntlet is no slower.
6. **The evidence in the text, and the checker beside the passes** (§3). Ends when it agrees with them on the corpus and the random programs.
7. **Then the rest of the table, and the one ownership, by numbers fixed now**: the table's other rows (E, K, limbs, the pair) if any equation of step 0 still fails by a pass's own list, or a new operation must be added in more than one place; the one ownership if a target lacks what another has at a cost above 1.2 times, as Go did
   (2.1 times), or a fault of ownership is found in a pass.

The digits of π on windows after step 2, since their speed asks first for programs that compile.

## 6. For hamza

1. **Steps 0 to 3 first** (days, and no new design), then the core. I had the core first, since a false claim is worse than a refusal. I now think step 0 is how we would know the core is right, and it finds false facts from its first day. Recommended.
2. **What is owed at the reader and not at each operation** (§2.2, step 5). It changes what the language accepts: programs refused today for an intermediate compile, none that compiles is refused, and no answer changes. Under `-checked` a program stops where a wrong value would be read, not where it was made. Recommended.
3. Anything here you see otherwise.

**Decided, 2026-12-14**: both ("yes, I agree to both, go ahead, don't stop, follow the algebra where it leads"), [ADR 0239](decisions/0239-what-is-known-is-carried-and-a-fit-is-owed-where-a-value-is-read.md).

**Built**: step 0 ([law](../gauntlet/results/law-2026-12-14.md)). It corrects one thing above: the library's step that windows refuses, `r * 2^64 + d` of the division by a word, was not proven and then lost. On windows it is proven nowhere, not under its own parameters' sets either, so step 1 begins by proving it.

Steps 1, 2, 3 and 5 ([fits](../gauntlet/results/fits-2026-12-14.md), [names](../gauntlet/results/names-2026-12-14.md)). Step 5 came before the core, since a fit had to be a claim for step 1 to end. Three things are not as written above:
- The orders of a sum needed only to be asked, not the ring. The ring is for what is in no word in between.
- Claims are not numbered from the text (step 3). What makes one is total, a function counts those it is made with, and a partial operation run outside its domain is a failure: the three ways one could be missing.
- §2.3 was met in the code the same day, three times, in both stores of facts: what a loop in the arm not taken had kept true, what its table held, and what its invariant said of a value from outside ([reached](../gauntlet/results/reached-2026-12-14.md), [holds](../gauntlet/results/holds-2026-12-14.md)), the last a wrong answer. The intervals have the same
  law to keep as the prover, so step 4's core is to be the one maker of both.

Step 4, its first part ([known](../gauntlet/results/known-2026-12-14.md)): `ir/known`, a fact that cannot be made without its place. Listing the places that make one found a fourth false claim, a law its own proof ([laws](../gauntlet/results/laws-2026-12-14.md)). The false claims, half of them proven ones changed, found a fifth, an invariant proven on entry by what it is assumed for ([claims](../gauntlet/results/claims-2026-12-14.md)). The rest ([core](../gauntlet/results/core-2026-12-14.md)) is not as written above in two ways: an instance still replaces names, and one not shown to be from outside the rule has none; and the intervals keep their store, its law asked after every region. Step 4 is built, but for the 50,000 claims in one night.

Step 6 begun ([evidence](../gauntlet/results/evidence-2026-12-14.md)): `ir/judge` reads each text once and believes none of the passes. Of 408,519 ranges 96 in 100 follow from their own statement with nothing written for it, none is denied, and 16,954 are owed a reason, most of them a table's length or a cell's range its type does not say. With a length said where ways meet ([lengths](../gauntlet/results/lengths-2026-12-14.md)), and arguments and calls' results asked too, 10,413 of 425,574: relations of two values, most of them. Nearly all of those the text already said, in its tests and its equations, and no line had to be added for them: asked of the Omega test ([related](../gauntlet/results/related-2026-12-14.md)), and of what each way round a loop adds, 1,580 of 464,145 are left, of many small kinds, with each exact operation asked to fit its word. Step 6 is built: the judge agrees with the passes on the corpus where it can tell.

Step 7, its condition met twice: a law failed one width up, and two faults of ownership were found in a pass ([ADR 0240](decisions/0240-a-value-given-and-kept-is-copied.md)). The double word is a ring too ([ringdouble](../gauntlet/results/ringdouble-2026-12-14.md)), computed by its digits with no operation added, and no law is owed. The one ownership is next.

## 7. What the review changed, and where I hold to the first version

**Taken, and the note is better for it**: the law as a test, which shows faults a count of refusals cannot; one store of facts, where the first version's core covered one and its table read the other; the carrier and its readings, where I had the matter backwards; a library's *facts* carried and not its verdict; claims numbered from the
syntax; facts run and not only claims; a package of its own; the evidence in the text and a checker beside the passes, where I had written "no fixed point" and not said where the invariants are; "least by cost"; the order.

**Argued, and settled by a program**: a fact's region derived and not stored, *yes*; from the formula's names, *no* (§2.3's program). From what the fact was derived from, names and hypotheses. It gives all the review wanted of it, no sets, no weakening, no region to get wrong, and is sound.

**Argued, by the algebra**:
- The law cannot hold under every change that keeps the meaning. It is a list of equations, and narrowing a set is not among the ones the design proves.
- The base that is believed holds the prover's core. The review's list left it out, and a claim's number as a reason rests on it.
- A claim ends in a fifth way, not reached, or every program with a static arm is a false alarm.
- "Measured again, then decided" is how rho-research §12 was wrong. The numbers that decide step 7 are fixed here, before they are known. And the first two rows are not deferred: §2.8 of the review is the table's first carrier, and what its step 5 is to end with, every order of a sum, is a theorem of that carrier: proven fit by fit, 42 of 48 orders are refused today.

**A difference that was none**: the review found `product-tested` accepted, and the note had it refused. Its result was `Int` there and a word here. Both are so, and it is the sink that decides (ADR 0150).
