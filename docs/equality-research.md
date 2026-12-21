# One relation of equality: the congruence the analyses share

*Research, 2026-12-21. The plan's item set by [assessment-2026-12-20b](assessment-2026-12-20b.md) §5.4: "the prover's congruence, the
intervals' numbering and the judge's, each written apart … what one such relation would be, kept or asked, and whether it is the
propagators' second client."*

## 1. What the relation is

Let ρ be a point of a function's IR, and Γ(ρ) the equalities the guards over ρ say: the arms of each `if` and `case` it is in, each
π's comparison, each claim assumed there. Over the terms of the IR (an operation applied to values), **≡_ρ is the least congruence
containing Γ(ρ)**: reflexive, symmetric, transitive, and f(a₁…aₙ) ≡ f(b₁…bₙ) wherever aᵢ ≡ bᵢ for a pure f. It is a congruence on the
term algebra, so it is the kernel of the quotient map to the initial algebra of the theory of equality with uninterpreted functions
(EUF) presented by Γ(ρ).

Its theorem: for ground equalities, the least congruence is computed by **congruence closure** in O(n log n)
(Downey, Sethi and Tarjan, "Variations on the common subexpression problem", JACM 1980; Nelson and Oppen, "Fast decision procedures based on
congruence closure", JACM 1980), incrementally and with backtracking (Nieuwenhuis and Oliveras, "Fast congruence closure and extensions",
2007). Γ(ρ) grows down the region tree and shrinks back up, so the closure is a scoped union-find whose merges are undone at a region's
end: the dominator-tree walk of global value numbering (Alpern, Wegman and Zadeck 1988; Rüthing, Knoop and Steffen, "Detecting equalities
of variables", 1999; Gulwani and Necula, "A polynomial-time algorithm for global value numbering", SAS 2004).

Over ℤ the arithmetic is interpreted and the rest is not, so the full question is **QF_UFLIA**: decidable, NP-complete, and decided by
combining the two theories (Nelson and Oppen 1979). EUF is convex and LIA is not, so the combination exchanges equalities between shared
terms and, for LIA, case-splits on their arrangements; the Ackermann reduction (1954) is the eager form of the same, one disjunction
a = b ∨ ∃k. aₖ ≠ bₖ for each pair of uses of a symbol.

## 2. What the compiler has: four procedures for one relation

| where | what it computes | Γ used | of ≡_ρ |
|---|---|---|---|
| the intervals, `ir/onevalue.go` | value numbers: a π its source's, a pure operation its name and its arguments' numbers | none | the hypothesis-free part, syntactic |
| the judge, `ir/judge/relate.go` `alike`/`first` | the same numbering on the text, names merged where a test or a claim says one is the other | the tests' and claims' equalities of names | more than the intervals' |
| the prover's names, `prove.go` `valueName`, `rep`, `congruent` | a value named by its term's text | its own `rep` | syntactic |
| the prover's symbols, `content.go` `symbols` | Ackermann's disjunctions, capped at 24 or 96 uses of a symbol | all of LIA's | complete below the cap |

Each is sound: each relates only values ≡_ρ relates. They differ in how much of it each sees, so a fact one analysis has another can miss
(finding 332 was the intervals', which the prover had).

## 3. Measured

A closure written the plain way (a scoped table of each pure operation's key over its operands' classes, every π its source, and a
guard's `eq` π merging its two sides, every class rehashed after), run over the IR text of the corpus's 871 emitted programs, 2,546
functions, against the intervals' numbering:

| | values one with an earlier in scope |
|---|---|
| both | 7,638 |
| the numbering alone | 0 |
| the closure alone, among the operations the numbering numbers | 2,568: 2,525 subtractions, 19 quotients, 13 sums, 11 products |
| the closure alone, among those it does not number | comparisons 7,747, lengths 5,974, constants (numbered by literal, never named) |
| the guards' 8,961 equalities | **none**: the same counts with them off |

**Read ten members** of the 2,568: all ten are `len(t) - 1` computed twice of one table, in the limb library's functions (`nat.mul`,
`nat.render`, `nat.band`), where the length read twice was two values to the numbering and so the difference two. The guards'
equalities make nothing one: after `a == b` no program of the corpus computes both f(a) and f(b).

**The prover** names a table's length by the table's variable, `n%d` of its class, so `len(t) - 1` read twice is one linear term;
its symbols' pairs are therefore all between terms whose equality is arithmetic, and no closure in front of it spares one. **The
judge** relates every read of a table's length to that table's length variable (`long`), so it too has the lengths' part: a judge
taking two reads of a length for one, built and planted, passed its witness with the plant on, and moved the corpus's owed ranges
from 1,476 to 1,481 by its bounded search's order alone; reverted.

## 4. The design the algebra points to

**One relation, defined once, and each procedure its stated part**: ≡ is defined in [spec/ir.md](spec/ir.md) §6, beside the π
that give Γ. No procedure is shared, because none would gain: the prover's terms contain the closure, the judge must stay
independent, and the guards' part is measured empty.

1. **The numbering is exactly ≡ with Γ empty on the integer operations**: a table's length is numbered, the one operation it
   missed. Built; it changes no proof of the corpus (6,926 of 6,928 and 1,573 of 1,605 as before), 13 windows files in the
   names of kept functions alone, which hash their IR's text, and so their order (the same lines, names aside); and seven ranges the
   text now says narrower and the judge does not reproduce (owed, 1,476 to 1,483, under the limit of 1,512).
2. **The closure is the numbering's specification**, a test (`ir/congruence_test.go`): every value the numbering takes for an
   earlier the closure does (sound), and every integer operation the closure takes for an earlier the numbering does (complete), on
   programs of limbs and of buffers stored between reads. Its planted faults: a store taken for no version (unsound), a length
   unnumbered (incomplete).
3. **The guards' equalities are not added** to the numbering: measured to make nothing one. A program that computes f(a) and
   f(b) under a == b is the trigger.
4. **Not the propagators' second client**: the relation is computed in one walk by each analysis, and nothing one learns of it
   another needs (§3); [flexibility-research](flexibility-research.md) §10 waits on.

## 5. Why not

- **Lazy congruence** (Bruttomesso et al. 2006), the pairs made only where a model breaks them: built and measured, 95.4 s against 72.5 on
  the radix sort's proof ([checktrim](../gauntlet/results/checktrim-2026-12-18.md)).
- **The judge sharing the compiler's procedure**: the judge reads the text alone, a second and independent way to every range
  ([flexibility-research](flexibility-research.md) §7, degeneracy); one definition, two procedures, compared.
- **Equality saturation** (e-graphs with rewriting, egg): a congruence closure is its first half; the rules are not asked for.
