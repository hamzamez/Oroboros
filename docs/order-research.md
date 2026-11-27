# Research: the order on strings and tables, and freq's comparator as its pullback

2026-11-27. The plan's item 5, its second half (ADR 0181 decision 3, hamza 2026-11-26: "Both"):
"the order on strings, and on tables, is derived with equality, its laws stated once; freq's `wcmp`
its first program, rewritten as a pullback of it". It follows ADR 0186, equality as the diagonal.
**Research; decisions 1–4 for hamza; nothing built.** Probes in the session's scratchpad. Time
limit: one hour, met.

**The short version:**
- **The lexicographic order on V\* is a total order whenever V's is** (§1), and its three-way form κ
  is the order's whole content, Δ = κ⁻¹(0). On Σ\* the generators are scalars, ordered by their
  value.
- **An encoding computes the order only if it is monotone, not merely injective** (§2). UTF-8 is
  monotone: Go's byte order on strings is Σ\*'s, as for equality. UTF-16 is injective and not
  monotone. Measured: JavaScript's `<` and the JVM's `compareTo` put U+1F600 before U+FF61, against
  their code points. Equality was every host's own; the order is not.
- **freq's comparator is a pullback** (§3): wcmp = κ ∘ (w × w), w a word's case-folded bytes, a rule.
  Its laws are κ's at the ground terms w(u), w(v), w(z), instantiated with no induction. So freq's
  sort may owe its law once κ carries a total order's axioms, which is the logic's stage-4
  machinery (ADR 0178) given one more symbol.

## 1. The algebra

Let (V, ≤) be a total order. On V\* define κ : V\* × V\* → {−1, 0, 1} by the free monoid's recursion:

    κ(ε, ε) = 0     κ(ε, b·t) = −1     κ(a·s, ε) = 1
    κ(a·s, b·t) = κ_V(a, b)   if κ_V(a, b) ≠ 0,   else κ(s, t)

**Theorem.** κ is a total order's three-way map. It is antisymmetric in sign, κ(x, y) = −κ(y, x).
It is transitive, κ(x, y) ≤ 0 ∧ κ(y, z) ≤ 0 ⇒ κ(x, z) ≤ 0. And κ(x, y) = 0 ⇔ x = y, so its zero is Δ
and not merely an equivalence. *Proof*: by induction on |x| + |y| + |z|. The step compares the first
generators: where they differ, V's order decides, transitively; where they agree, the tails do, by
the hypothesis; a prefix is below its extensions. ∎

This is the order ADR 0186's equality is the kernel of. The same κ gives tuples their lexicographic
order (a product of total orders), and ℤ's is κ(a, b) = sgn(a − b). So the order is, like equality,
defined by each sort's construction: a sum's by its tag and then its payload, a table's lexicographic.
A map has none canonical without an order on its keys, which ℤ's keys have.

## 2. The hosts, measured

An encoding e : Σ\* → B\* computes Σ\*'s order by the hosts' comparison of B\* exactly when e is
**monotone**, x ≤ y ⇒ e(x) ≤ e(y). Injectivity was equality's condition (ADR 0186), and monotonicity
is the order's.

- **UTF-8 is monotone.** Its lead byte grows with the scalar, and a longer encoding's lead byte
  exceeds every shorter one's. So Go's `<` on strings, `strings.Compare` and `cmp.Compare` are
  Σ\*'s order. `slices.Compare` is a table's lexicographic order over elements Go orders.
- **UTF-16 is not.** A scalar past U+FFFF is a surrogate pair whose first unit is 0xD800–0xDBFF,
  below the BMP's 0xE000–0xFFFF. Measured on ｡ (U+FF61) and 😀 (U+1F600):

  | | host's order | code points |
  |---|---|---|
  | Go `a < b` | true | true |
  | JavaScript `a < b` | **false** | true |
  | JVM `a.compareTo(b) < 0` | **false** | true |

  The correction is known and is a term: compare units, and where both are ≥ 0xD800 rotate them,
  u ↦ u − 0x800 for u ≥ 0xE000 and u + 0x2000 for a surrogate, which restores code point order
  (ICU's `compareCodePointOrder`). Or compare by `codePointAt`. A table's order on the JVM is
  `Arrays.compare` (Java 9). JavaScript has none, so the language's term.
- **On LLVM a string is its UTF-8**, so the bytes' lexicographic order is Σ\*'s, by the same
  monotonicity: one term over `str.utf8`, as `lang.eq_string` is.

## 3. freq's comparator

`examples/io/freq.oro`'s `wcmp(src, sp, u, v)` is a loop over the bytes of words u and v, case-folded:

    wcmp = κ ∘ (w × w),   w(u) = array { fold(src[sbeg(sp, u) + k]) : k ∈ 0..slen(sp, u) − 1 }

**The pullback lemma.** For any f : X → Y and a total preorder on Y, c = κ ∘ (f × f) is a total
preorder on X. Each of c's laws is κ's at f's images, (T) at (f(u), f(v), f(z)) included. So the
license ADR 0180 keys on, φ ⊨ T≲ for c, is three ground instances of κ's axioms. The logic proves it
with no induction, given κ as a function symbol with T≲'s axioms (A) and (T). That is a pure arrow's
treatment (ADR 0178), a symbol with laws, for one more symbol. ADR 0181 waited on exactly this
(freq's law needed induction while `wcmp` was a loop).

w is a rule, so κ(w(u), w(v)) is fused: compared pointwise, as ADR 0186's `ruleDiagonal` compares
a rule. No word is copied, and freq's text after the rewrite is the loop it is today.

## 4. For hamza

1. **The surface.**
   - (a) The order's relations `<`, `<=`, `>`, `>=` at strings, tables and tuples, and a three-way
     `compare(a, b)` ∈ −1..1 at every ordered sort. The relation is what a program tests; the
     three-way is what a comparator returns, and freq needs it. **Recommended**.
   - (b) The relations only, a comparator written from them, which costs two passes per comparison.
   - (c) `compare` only.
2. **κ's laws in the logic.**
   - (a) As the language's own theory: κ a symbol whose axioms (A), (T) and κ = 0 ⇔ Δ the logic
     assumes, proven once in this note's §1, as ℤ's order is the Omega test's. **Recommended**: the
     theorem is the definition's, and nothing in a program can break it.
   - (b) As a recursive `lemma` proven by induction, which waits for stage 5.
3. **The realizations.** Go's `strings.Compare`, `cmp.Compare` and `slices.Compare`; the JVM's
   `Arrays.compare` for tables and the rotation term for strings; the language's term on JavaScript
   and LLVM (LLVM's over the UTF-8 bytes). Each host where monotone, a term where not.
   **Recommended**.
4. **freq first**: `wcmp` rewritten as `compare` of two rules, then its sort's law owed at
   `sort.by` (ADR 0181 decision 1), proven by the pullback, with the run table after (plan item 7).
   **Recommended**.

## 5. Not here

- Collation: a locale's order, which is no κ of scalars and which no host's `<` computes either.
- A map's order, which needs its keys' order and is not canonical.
- Unicode normalization before comparing (canonical equivalence, ADR 0186's chapter 10 paragraph).
