# ρ and ι as data (rewrite step 4)

rewrite-research §3.7 and §6's step 4: "per target, data: representations (H, d) with their domains, and for each operation and
representations a term in the language over H. ρ is the least assignment whose domains hold the facts and whose operations exist,
by cost; ι substitutes." Done when "fourteen passes are two; the standing measure not worse"; stopped when "a row cannot be said as
a term".

## 1. What a representation is

A **row** is (H, d, D): a host carrier H, an abstraction d : H ⇀ ℤ (or ℚ, or F64) injective on its domain, and D = d(H) the
integers it holds (ADR 0083). The rows the compiler has today, each chosen by a pass of its own:

| row | H | D | chosen today by |
|---|---|---|---|
| S | the word | [−2⁶³, 2⁶³) (±(2⁵³−1) on JavaScript) | the default |
| S₃₂ | i32 | [−2³¹, 2³¹) | windows32's printer (ADR 0127) |
| U | the word read unsigned | [0, 2⁶⁴) | SelectWords (ADR 0033) |
| P | two digits on JavaScript | [0, 2⁶⁴) | SelectPairs (ADR 0083, 0151) |
| E | two words | [−2¹²⁷, 2¹²⁷) | SelectDouble (ADR 0103, 0149, 0153) |
| L_n | n limbs | ±2^(64n) | SelectRung, limbs (ADR 0035, 0098) |
| K | K(ℕ\*)'s numerals | ℤ | SelectRung (ADR 0099) |
| Z_h | the host's integer | ℤ | SelectRung (`repr big host`) |
| Q_d | a word scaled by d | (1/d)·S | SelectNumbers (ADR 0086, 0188) |
| F | a double | F64 | doubles.go |
| M | a map as the table of its cells | maps | RealizeMaps (ADR 0120) |

An operation f of Σ_L at rows r₁ … rₙ → r has a **realization** ι(f, r̄, r), a term over the host (ADR 0089), defined where its
`where` holds of the facts; a **conversion** c(r → r′) is one too, defined on D(r) ∩ D(r′) and, for the residue map (ADR 0082),
on more. Fusion (ADR 0082) is a realization: `mod 2ⁿ` of an operation at S is the operation at U.

## 2. What ρ is

The rows of one sort are preordered by inclusion of their domains, and each has a cost (S < U < E < L < K, per target). A value v
with fact φ(v) may be held in any row r with φ(v) ⊆ D(r): the **supply** of v. An operation s = f(x̄) → y may be computed in any
rows r̄ → r for which ι(f, r̄, r) is defined on the facts: its **demand**. An assignment ρ : V → rows is admissible when each
value's row is in its supply and each operation's rows, after the conversions its operands need, are in its demand. ρ is the
least admissible assignment by cost.

**Proposition (the passes are ρ's greedy fragments; stated, to be held to the oracle below, not proven).** Today's passes each compute ρ on a sub-lattice: SelectWords the least of {S, U}
whose domain holds the fact, a conversion at each flow into the other (ADR 0033's three rules are the demand of `+ − ·`, of `/ %`
and comparisons, and of a declared position); SelectDouble the least of {S, E} where an intermediate past S is demanded by a
result back in S (ADR 0103); SelectRung the least fixed point of supply and demand on {word, big} (ADR 0034). Each is monotone in
the facts, and they commute where their sorts are disjoint, so their composition is ρ's on the product, and one solver over the
rows computes what the passes compute, wherever the costs order the rows as the passes' order does.

So the method of step 4 has an exact oracle: **the old compiler uses the same passes, and its emission is checked byte for byte**.
Each pass is replaced by the solver over its rows, and the old compiler's 724 emitted files must not change; then the next.

## 3. What ι is

Per target, data: each row's carrier, its conversions, and each operation's realizations at rows, written as terms over the host
in the target's files (`realize OP = A, B checked C`, ADR 0088, grows rows: `realize + at U = …`). ι substitutes after ρ, as
RealizeOps does today for windows; Go, the JVM and JavaScript stated as windows is (ADR 0088's remainder), so nothing is found by
its spelling.

## 4. The order

1. **S and U** (SelectWords) by the solver, on every target that has U; the emission the oracle.
2. **E** (SelectDouble), then **P** (SelectPairs), then the rung above (L, K, Z_h; SelectRung, eraseWide, exactDemand,
   RecombineYields), then Q and F (SelectNumbers, doubles), then S₃₂ out of the printer, then M and `mod`'s expansion.
3. ι: Go, the JVM and JavaScript's realizations stated, `realizeSpelled` deleted.
4. Each pass deleted in the step that replaces it. Stop where a row cannot be said as a term, and say which.

## 5. What it costs and buys

It replaces about 11,000 lines of passes (words 744, pairs 1,230, double 711, big 1,676, limbs 1,221, numbers 1,414, doubles 1,675,
fuse 314, exact 462, realize 601, mod 127) by one solver and data; rewrite-research §6 estimated 6,000 lines and data from 12,000.
The standing measure (windows against Go) must not get worse: each step's emission is unchanged, so it cannot, until a row is
added that today's passes lack.

## 6. What is a row and what is a carrier

The pair (ADR 0083, 0151) is not a row: it holds U, as Go's `uint64` and LLVM's i64 read unsigned do. Which integers a value may
be is ρ's (the domain, a property of the integers); how a target holds them is ι's (the carrier, a property of the host). So the
integer rows are four, **S ⊂ E**, **U ⊂ E**, **E ⊂ ℤ**, and **ℤ**, with each target's carrier for each: S the word; U `uint64`,
i64 read unsigned, or JavaScript's pair or BigInt by cost (ADR 0151's choice, a cost of ι); E two words, Go's `math/bits`, the
JVM's carries, i128; ℤ the host's integer, limbs or K(ℕ\*). SelectPairs is ι of U on JavaScript; SelectRung's limbs and numerals
are ι of ℤ on windows.

ADR 0033's three rules are ρ's demand for any two rows whose domains meet, by what the operation is:

- **a ring operation** (+ − · neg, and `mod 2ⁿ`'s fused forms) is a homomorphism ℤ → ℤ/2ⁿ for every n a carrier has, so it is
  computed in its result's row, each operand taken there by the residue map, exact because the result is proven in it;
- **an order operation** (/ % and the comparisons) is not, so it is computed in a row holding both operands, where the
  conversions are the identity on the values that occur; a comparison the facts decide is its constant;
- **a declared position** (a host's argument, an index, a length, a result) takes the value in the declared row, an obligation
  discharged by the value's fact or refused naming it.

The engine is these three rules over a list of rows and their conversions; words.go is it over {S, U}, double.go its E with the
greatest fixed point of candidates (an E value never reaches a declared position), big.go its ℤ with the least fixed point of
supply and demand. Step 4.1 is the engine over {S, U}, byte for byte words.go's output; 4.2 adds E; 4.3 ℤ.

## 7. ρ as one least fixed point

Order the integer rows by cost, S < U < E < ℤ (per target: on JavaScript U's carrier is a pair or a BigInt, ADR 0151, a cost of
ι), and give each value v its supply sup(v) = {r : φ(v) ⊆ D(r)}, a declared position its one row. Each use u of v admits a set
A(u) of rows for v, given the rows of what u is in: a ring operation any row whose residue map reaches its result's; an order
operation a row holding both operands; a join the row of the join; a declared position its row; and E only where its
realizations exist (double.go's `allowed`: a ring operation, a quotient or remainder by a positive constant or by a word through
the 2-by-1 division, a right shift by a constant, a comparison, a join in E).

**ρ is the least fixed point of raising**: start each value at the cheapest row of its supply; while some use does not admit its
value's row, raise the value to the cheapest row its supply and every one of its uses admit. Raising is monotone (a value's row
only rises, and a use's admitted set depends monotonically on the rows of the values it is with), and the rows are finite, so by
Kleene's theorem the iteration ends at the least admissible assignment.

The three passes are this iteration read on three sublattices: SelectWords stops at its first step (S or U by supply, conversions
for the rest); SelectDouble is it on {E, ℤ} read from E's end, the greatest set of E-candidates being the complement of the least
set raised to ℤ; SelectRung is it on {word, ℤ}, the least fixed point of supply and demand (ADR 0034). pairs.go says the same of
its two carriers: "the greatest fixed point of every use covered on the pair and the least on ℤ, the same lattice read from both
ends". One iteration over {S, U, E, ℤ} is all three.

The engine (ir/words.go, its rows {S, U} since 4.1) grows to it in two moves: E's admitted uses as data of row E, the iteration
raising a value to E or ℤ; then the rung's demand (a declared position past the word, a claim above it) as the same raising on ℤ,
SelectRung's lowering into limbs, numerals or the host's integer kept as ι of ℤ. The oracle stays the old compiler's emission.

## 8. The one constraint system

Read off the three solvers (big.go's `collect` and `solve`, double.go's candidates and `allowed`, words.go's `choose`), each pass
states constraints of five forms over a value's row ρ(v), and one solver takes the least ρ satisfying all of them:

| form | constraint | from |
|---|---|---|
| supply | ρ(v) ≥ r₀(v), the least row whose domain holds φ(v), or the row a declaration fixes | all three |
| an exact operation | ρ(y) ≥ ρ(xᵢ) for + − · / (a remainder: its divisor), unless φ(y) ⊆ D(S) and the operation is one r brings back (a bit operation, `mod`, a remainder by a word) | big.go (S) |
| demand | ρ(x) ≥ r where a position wants r and φ(x) ⊄ D(r′) for every r′ < r it could be converted from | big.go (D), words.go's obligations |
| a join | ρ(v) ≥ ρ(xᵢ) for each input, and each input demanded at ρ(v) | big.go, double.go (ADR 0153) |
| admission | ρ(v) = E only if every use of v has a realization at E; otherwise ρ(v) ≥ ℤ | double.go's `allowed` |

Every form is monotone in ρ, so the least solution is Kleene's iteration from supply. Where today's passes run in an order
(the rung, then the double word, then the words), a value a later pass leaves unproven is one the earlier did not raise: the one
solver raises it, so the program it gives is never refused where the passes' would be accepted, and may be accepted where theirs
is refused (an E candidate with a use E cannot realize goes to ℤ instead of to a refusal). That difference is the measurement to
take before any pass is replaced: each pass's own choice against the solver's, at the pass's input, on every program the emission
sweep compiles.

## 9. What the measurement settled (rhotrace-2026-12-02)

**ρ is one choice at one point.** On the emission sweep's 131,845 integer values, a value's fact at the double word's, the
words' and the pair's inputs is its fact at the rung's output (one exception, a value the words read back by the residue map,
sound); and across the rung, the 80 facts that differ move no value's cheapest row. So every integer row's choice is a function
of one set of facts and the uses, as §7 says; the decision between the double word and the words is redundant and is now taken
once. What the sequence of passes still costs is the rewrites between them, not the choices.

**Where the passes disagreed with the one ρ**, each a place the passes chose by something other than the facts and the uses:
the rung's demand by an ascription above the word (ADR 0079's consent, withdrawn by ADR 0150), now ADR 0208; and D_A's copy of
the double word's selection, which saw an ascription the pipeline's own selection never sees. Two defects were found by the same
measurement: the rung's ascriptions read in the wrong numbering (finding 240), and a statement's value given a row apart from its
argument's (finding 241).

The double word's selection predicted at the rung's input (`doublesAfterTheRung`) is the selection made after the rung, on every
function of the sweep that goes through it (3 of 3 values).

**What remains is ι.** Each target already states each row's operations as host terms (`targets/go/u64.oro`'s `u64+` is
`(a + b)` on `uint64`, `bigint.oro`'s `big+`), so ι is data per target; what is code is each row's signature, the map
(operation, row) ↦ name (`wordOp`, `bigArith`, `bigCmp`, `bigBit`) with its conversions, and the rewrite that applies it, written
once per pass (`words.stmt`, `bigs.stmt`) over §6's three rules. The next step is that rewrite once: §6's rules over the chain
S, U, ℤ with each row's signature a row of one table, the words and the rung its two instances, each move held byte-identical.
And the several-component carriers (the double word, JavaScript's pair, the limbs): their operations as terms in the language,
as K(ℕ\*)'s are, [iota-research.md](iota-research.md).

## 10. The rewrite once: one engine, two instances (2026-12-03)

Read off the two rewrites §9 names (`words.stmt` and `conv` in ir/words.go, `bigs.stmt`, `widen`, `word` and `back` in
ir/big.go), each is §6's three rules over two rows with the conversions between them:

| | the words (S, U) | the rung (word, ℤ) |
|---|---|---|
| a ring operation | computed in its result's row, operands by the residue map (`conv` free), a residue changed made `wrap` and ascribed (ADR 0210) | computed in ℤ when the result is held there, operands by the inclusion (`widen`); a closed term its constant (ADR 0157) |
| an order operation | the row holding both: S, else U (a quotient taken back), else decided by the facts, else refused | ℤ when either operand is held there, else the word |
| a declared position | `conv` with its obligation, refused by name | `word` (the retraction, its fact stated by `back`), refused by name |
| up the chain | S → U, `u64-of` | S → ℤ, `big-of`, a constant past the word its spine or the host's constant, U on a pair `pair-bigint` |
| down the chain | U → S, `int-of-u64` | ℤ → S, `big-word` and the ascription of its fact |

So the engine is: a chain of rows r₀ < r₁ (each with its IR type and signature, `intRows`), `up(v)` and `down(v, obligation)`
between them, and `stmt` as the three rules, each rule a function of the rows of its values and the row's signature. The words
are its instance on (S, U), the rung on (S, ℤ); each keeps its own `up` and `down`, which is where the rows differ (spines,
pairs, the retraction's fact).

**Why two instances and not one pass**: the passes run in an order (the rung, then the double word, then the words), and every
emitted value is numbered by when it is made. One walk over {S, U, ℤ} would make the conversions in another order and renumber
every program the check compares. The order is not a choice of ρ (§9: one set of facts, one choice), only of the rewrite, so the
engine is run twice. Deleting the order is a renumbering, accepted once, and a step after this one.

**The moves**, each byte-identical on the whole sweep, the differential and the book:
1. the engine's type and the order rule (the simplest, the same structure in both), both passes calling it;
2. the ring rule, the words' `residue` and the rung's closed constant as each instance's hooks;
3. the declared position, `conv`'s and `word`'s obligations one function over `down`;
4. the remaining cases of each `stmt` (bits, shifts, calls) moved under the rules or named as an instance's own. Done as the
   latter, by the algebra (rowsonce-2026-12-03): the ring rule's lower row needs a residue map down the chain, which the words
   have (S ↔ U, both mod 2⁶⁴) and the rung has not (no host's big integer has a residue past S), so the rung computes a
   descending bit operation in ℤ and brings it back, the order rule's strategy;
5. the passes' remaining code (`choose`, `collect`, `solve`) reached through §8's constraint system, ρ's one choice, taken from
   §9's measurement.
Each move's witness is the emission itself; each pass's planted faults stay where their rules land.

## 11. The graded system (2026-12-03)

§8's system is now graded (`rhoSystem`): ρ(v) is a level of the chain S < U < E < ℤ (0, 1, 2, 3), each rule stated at a level
k and reading ρ ≥ k, and each pass that decides one row reads its level as the set it decided before. The words' choice is in it
too, as the supply rule alone: ρ(v) ≥ U where v's fact lies in U ∖ S or a declaration fixes U, nothing flowing or demanded (the
rewrite's conversions are the demand). Both moves byte-identical (rowsonce-2026-12-03).

What one system over the whole chain adds is the levels meeting, which the passes' order hides. Run in sequence, the rung types
its values big before the double word looks, and the double word looks only at words. In one system a rule at level k reads
ρ ≥ k, so E's flow ("y ≥ E when an operand is") fires on an operand in ℤ too. The algebra says what that means: an operation of
E has a realization only on words and values of E. So E's admission is stated over the chain:

    ρ(y) = E only if every operand x has ρ(x) ≤ E and every use of y has a realization at E; otherwise ρ(y) ≥ ℤ,

monotone (it only raises), and with it the levels are one least fixed point. Where the passes would refuse (a value of E meeting
one of ℤ), the one system raises it to ℤ instead. That is §8's claim that it accepts where the passes refuse, and never the
reverse.

**The measurement before any pass reads it** (5c): the one system stated at the rung's input, its levels {ρ = ℤ}, {ρ = E} and
{ρ = U} compared, value by value through `Origin`, with the rung's B, the double word's selection and the words' U on every
program of the emission sweep. Each difference is either a program the passes refuse or a finding.

**Measured** (2026-12-03, `TestRhoDoubleWordPredicted` and `TestRhoFactsAcrossThePasses`, `ORO_RHOTRACE=1`, on the tree of the
graded system): 554 cases, 217 functions through the rung; 3 values predicted in E at the rung's input and 3 selected after it,
none predicted and not selected, none the rung held in ℤ, none selected and not predicted. Across 728 cases and 77,896 integer
values the facts agree pass to pass (80 differ, none in its cheapest row). So on the corpus the levels never meet: no value E
would hold has an operand in ℤ. The algebra says why it cannot happen through an exact operation: the rung's flow rule takes a
language operation with an operand in ℤ into ℤ itself, so such a value is the rung's before the double word looks. Three values
is thin coverage; the theorem below makes it whole, and a host's operation adds no case (E realizes no use by a host's call, and
a host's result held in ℤ is the rung's by flow like any other).

**The theorem behind it** (5d, 2026-12-03). The measurement is no accident of the corpus, and the levels do meet; the passes'
order already resolves the meeting as the one system would. Write C for E's candidates at the rung's input (operations and joins
whose fact lies in E and neither word), P = gfp(C) for its selection there (`doublesAfterTheRung`, the double word's greatest
set, §8), Z for the rung's least set, and E′ for the double word's selection after the rung. Then

    E′ = P ∖ Z.

*Proof.* (⊆) After the rung a value of Z is typed `big` and defined by the rung's call, no ring operation, so E′'s candidates are
C ∖ Z, with the same facts (a representation changes no value; measured, rhotrace-2026-12-02). E's rules are the same, so E′ is
the greatest fixed point over fewer candidates, and gfp is monotone in them: E′ ⊆ P, and E′ ∩ Z = ∅.
(⊇) P ∖ Z is closed under E's rules after the rung. Take y ∈ P ∖ Z. Each operand x of y was a word or in P; were x in Z, the rung's
flow (an exact operation's result is exact where an operand is; a join's where an input is) would put y in Z. Each use of y was
realizable at E; were that use's result in Z, the rung's need would demand y, and y, a language operation past both words, is
taken (`demanded`: promotable, and its fact fits no word); were the use a comparison with an operand in Z, the pair demands y the
same way; a join's input likewise. So no edge of E's leaves P ∖ Z into Z, P ∖ Z is a post-fixed point among C ∖ Z, and it lies
in the greatest one, E′. ∎

So the edges of E's graph are edges of the rung's closure, and every connected component of P either meets Z and is wholly the
rung's, or lies in E′ untouched. The prediction is exact where the rung does not reach (the corpus's three values), and where it
does, the component goes to ℤ whole: never a value of E with an operand or a use in ℤ, which no row could hold. The witness is
`TestTheDoubleWordAfterTheRungIsThePredictionLessZ`: x·x and x·x + y lie in E by their facts, y = p / 2⁵⁰ is held in ℤ because
p is, and the rung takes the sum by flow and x·x by need, P = {x·x, x·x + y} ⊆ Z, E′ = ∅. Without need (`PlantRungNeedsNothing`,
the premise) x·x is left with no row and the program is refused. `TestRhoDoubleWordPredicted` checks E′ = P ∖ Z on the corpus,
counting a selected value made since the rung's input as a failure too.

**ADR 0234 broke the proof's (⊇) step, and the double word's own narrowing restores it** (joinrow-2026-12-16). The step "were
that use's result in Z, the rung's need would demand y" assumes need passes through every name of y. ADR 0234 (2026-12-13) stops
it at a name an arm proves a word, which the rung takes down at the arm's head; the double word kept typing such a name as its
source, so a use of it in ℤ was no realization at E. Then y ∈ P ∖ Z was not in E′, and in no row at all: a join of −7 and
2⁶⁴ − 2, compared with 9, its arm's name multiplied by 2⁷⁰, refused by the words (TestRandomGuards, two seeds). The double word
now takes such a name down too, by a read-back π′ + 0 proven in the word, so the use is a read-back, the step holds, and
E′ = P ∖ Z again. The same rule at every row above the word is ρ's own: a π is a value, and its row is its fact's.

What this settles for move 5d: the passes in their order compute the graded system's least solution, ρ = ℤ on Z and ρ = E on
P ∖ Z, so one solution is what they read; the prediction is taken once per function (`predictedDoubles`, read by D_A and by the
rung's ascription demand, where each took its own). Reading E′ off P ∖ Z after the rung instead of deciding it again is not built:
the double word's statements still need the facts after the rung for their types, so it saves the solve alone, which no
measurement names, and its second decision is the theorem's check on every compile.

## 12. The passes deleted: their rewrites fused by the Kleisli law, judged by α-equivalence (2026-12-03)

Assessment-2026-12-03 §5 item 2. §10 kept the two passes because one walk "would make the conversions in another order and
renumber every program", and the baseline's accept asks "correct and no slower", which needs a clock. Both halves have algebraic
answers.

**The order.** Each pass is two phases: a choice (§11's graded system, now one solution taken at the rung's input) and a rewrite.
The rewrite is local: a statement s becomes a list of statements (its operands' conversions, s rewritten, a result's conversion
back), and an exit's argument is taken into its receiver's row. A rewrite of that shape is a Kleisli arrow of the list monad,
f : Stmt → [Stmt], applied to a region as concatMap f. Two passes in sequence are concatMap g ∘ concatMap f, and the monad's
associativity gives

    concatMap g ∘ concatMap f = concatMap (concatMap g ∘ f),

one walk applying, at each statement, the first pass's rewrite and then the second's to each statement it produced. The walk
writes the same statements in the same order. Only the fresh values' numbers interleave differently, since one counter is
shared where there were two. The law needs three premises, each to be checked in the code before it is used:
- (a) **the choices are made before either rewrite**: the theorem of §11 and the facts' invariance (rhotrace) give them at the
  rung's input;
- (b) **each rewrite reads only its own choice and the statement in hand**: not a fact decided after the other pass. Today the
  words read the facts the decision takes again after the rung, which §11's measurement found equal on every value the words
  touch;
- (c) **an exit's conversion composes the same way**: rowWalk's exit is the same Kleisli shape over the region's arguments.

**The judgement.** Two emitted texts equal up to a bijection σ of their value names are one program: σ renames bound variables
injectively and leaves every free name (a function, a package-level constant, a host's operation) alone. That is α-conversion,
and it preserves meaning. It also preserves cost on every host. Go's compiler, LLVM (`-discard-value-names` is its own
statement of it), javac's slot allocation and a JavaScript engine all choose code by a value's definition and uses, never by
its name. So an α-equivalent difference is "correct and no slower" by its form, with no clock.

The canonical form α(T) of a text T is each value name replaced by its index in the order of first occurrence, taken per file.
Per file is sound, because a name bound in two functions is still renamed by one injection. It can only miss an equivalence,
never invent one. If α(A) = α(B), then B is σ(A) for the bijection between their first-occurrence orders. Each printer's value
names form a lexical class of their own: Go's, the JVM's and JavaScript's `v`N, and LLVM's `%v`N with its suffixes. The planted
fault for the check is a real change hidden behind a renaming, two operands swapped: their first occurrences fix their indices,
so the swap shows.

**The order of the build:**
1. α in `cmd/check`: an accept whose every difference is α-equivalent is logged as such, and needs no clock.
2. Premises (a)–(c) read in the code, each with its witness.
3. The words' rewrite and the rung's fused into one walk (rowWalk already serves both), the passes' outer functions deleted,
   the emission α-equivalent to the baseline.
4. The double word's marking and the pairs' expansion: the first is a marking, not a rewrite, and the second runs on
   JavaScript alone. Each is read the same way when its turn comes.

**Measured, and settled** (2026-12-03, a trace at the pipeline's end over the sweep's 728 emitted cases): of 888 functions, 44
hold ℤ alone, 179 U alone, and one holds both, TinyRetroPad's `window.command~at10`. There the ℤ value is a kept call's declared
result that nothing reads (`print-doc`), and the U value is a conversion handed to `SetSel`: no statement relates them. So the
rung's rewrite and the words' act on disjoint supports, and two rewrites with disjoint supports commute (each is the identity on
what the other touches). Their composition in either order is their product, and the fusion of §12 would change no text beyond
the numbering. It also buys almost nothing: each function still needs the one decision after its one rewrite, and only the
walk's driver, about 60 lines, would go. It is not built. α stays in the check for the renumberings still to come (the printers'
laws, step 5). The levels that do meet are E and ℤ, and §11's theorem already says the passes resolve that meeting as the one
system would.
