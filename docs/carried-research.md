# What is known is carried

2026-12-13, for hamza. "usually when this happens, it is because you are not making general algebraic solutions, patching? so, maybe take at the system as a whole, its parts, how they fit together. and always remember, this oroboros, rewrites
are not an issue."

**The short version.** The compiler works something out, writes the program down again in another form, and then works it out again, or keeps a list of the cases where it need not. It does so for four things: how a value is held, where a fact
holds, who owns a storage, and whether a claim was asked. I thought facts were lost from one decision to the next, twenty times over. **Measured, they are not.** What refuses correct programs is nearer: a step the compiler's own library has proven is copied into a program and
decided again there, without what proved it (64 of 160 random programs on windows); and each representation has a list of its own of the uses it takes. Recommended: what is proven stays proven with the value, one table of representations, and first a small core for
the prover, since that is what lets a false claim through.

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

**The smallest case**: `(a * b) / 2^62`, a and b to 2⁶², compiles. `p = a * b; if p > 2^62 { p / 2^62 } else { 0 }` is refused. No fact is lost: in the arm p has another name, the π of the test, and a π is not on the double word's list of uses.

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
φ, asked where the operation is chosen. This is typing, as in a typed intermediate language (Morrisett, Walker, Crary and Glew 1999), with evidence (Necula 1997). It is checked by reading each statement once, with no fixed point.

### 2.2 A representation is a row of one table

Per target, data: the rows r (S, U, E, the numerals K, the host's integer Z, limbs, JavaScript's pair), and

- for each operation of the language, the rows it is computed in, f : r₁ × r₂ → r, with the facts it needs and the term that computes it;
- for each two rows, a conversion c : r → r′, **an operation of the table like any other**, its domain D(r) ∩ D(r′), its term the target's;
- for an operation that is the identity, a test's name for a value, a join, an ascription, a cell's read, **one rule for every row**: r → r. No row lists them.

A program's representation is then a typing by the table, the least by cost. rho-research §7 has the theorem: each value's row rises from the cheapest that holds its fact, as its uses ask, and the rows are finite, so it ends at the least.

What it says of the two refusals:
- `p / 2^62` in the arm: the π is the identity, so p's name there is in E as p is, and E has a quotient. Accepted, with no rule about π.
- `cur / k`: the numeral's quotient by a word is an operation of the table, K × S → K, with a term. The term is typed once, where it is written, under k ∈ [1, 2⁶³): a theorem, with r < k in it. Putting it in a program is putting a proven term for a name, and
  asks nothing but that k is in its set. What a program knows may make the copy faster. It cannot make it wrong, so it is never a reason to refuse. (ADR 0035 says this of a library, and ADR 0101 and 0102 that the copy is decided under its site's facts. Both are kept: the
  second for speed and the first for legality.)

### 2.3 A fact has a place, and what it is of

The prover's facts are formulas over names. Let a fact be a triple (ψ, S, R): the formula; its **support**, all that it speaks of, through what each name is computed from (Gabbay and Pitts 2002); and the **region** from where it holds. The core is the
few ways to make one:

1. what a statement defines, of its operands' supports, from that statement;
2. a test's answer, in its arm;
3. a function's equation, **under its domain**: x̄ ∈ D ⇒ f(x̄) = e, for every f alike, a spec, a quotient, a read;
4. an instance, (ψ, S, R)[σ], where σ is applied to all of S, or is undefined;
5. a weakening, to a region inside R;
6. a join of two arms, each under its condition.

Nothing else builds a fact: outside the core the type has no constructor (Milner's LCF, 1972). The search may then be as clever as it likes. The four false claims are, in order, (3) with no domain; (4) with σ applied to part of S; (5) to a region outside R; (5)
again. None can be written.

### 2.4 A claim is linear

Each is made once with a number, and ends in one of four ways: proven, run, believed with its reason, refused. At a program's end the numbers made are the numbers ended, or the compile stops. It is a count, and it sees every claim dropped by a
rule that did not think of it.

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

I do not say what they would come to. rho-research said 11,000 would be 6,000, and then that nothing need be merged.

## 4. The case against, and what would show this wrong

- **rho-research §12 concluded that merging the passes buys nothing**, because no function of the corpus holds two rows that meet. That was read off our own programs. The random ones are refused in 4 of 10 on windows. The note's theorem stands; its
  judgement of need does not. *So the test is the random programs, and not the corpus alone.*
- **A typing may not print what the passes print.** Where the emitted text differs it is judged as any change is: the same up to names, or no slower by the clock.
- **The table may not say everything.** Fusion under `mod 2ⁿ` computes an operation in a row that does not hold its result, read only modulo 2ⁿ. It is a row of residues, ℤ/2ⁿ, with d a quotient map and not a function to ℤ. If it cannot be a row, that part stays a
  pass and the table is the less for it.
- **The core may be slow.** A support through every definition is a set for each name. If freq or the sorts take longer than 1.2 times as long, it is wrong as made.
- **It may be two things.** The prover's core and the table of rows share the idea and no code. Nothing is lost by building one and not the other.

## 5. The order, each step with what ends it

1. **The prover's core.** First, since a false claim is worse than a refusal. Ends when the eight files build no fact but through it; the five false claims' faults cannot be planted, the code that had them being gone; 50,000 false claims are asked and
   none is proven; no proof of the corpus is lost; and the time holds.
2. **The claims counted.** Small, and it needs nothing else. Ends when a claim dropped on purpose stops the compile.
3. **The rows S, U, E and the integers past them as one table.** Ends when windows refuses none of the 160, or each it does with a reason that is the program's; the three cases in `gauntlet/notbuilt.txt` compile; the corpus's emission is the same up to names or faster.
   Stopped if, at the second target, a row needs a rule of its own outside the table.
4. **One ownership.** Ends when Go's spare objects and windows' regions come from one analysis, the eight files gone.

Then the digits of π on windows, whose speed is a question of rows and owners too.

## 6. For hamza

1. **The order**: the prover's core first (recommended), or the representations first, which is where correct programs are refused today.
2. **Windows until step 3.** It refuses 4 of 10 such programs, `b / k` among them. Holding a library's proven step as proven where it is copied is step 3's first rule, and can be built before the table: it takes the place of a decision and adds no case. Recommended: first, as the
   smallest whole piece of this design, with the random programs run on windows in the check from that day. It would also show early whether the design does what is said of it.
3. Anything here you see otherwise. Nothing is built.
