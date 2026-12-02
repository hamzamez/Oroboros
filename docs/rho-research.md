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
