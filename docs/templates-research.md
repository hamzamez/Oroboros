# Research: the hosts' closure templates, each a primitive or a term

2026-11-26. The plan of [assessment-2026-11-26](assessment-2026-11-26.md) §5, item 3's second part,
after `mod` ([ADR 0182](decisions/0182-mod-is-the-languages-definition-over-rem.md)). **Research;
each class decided by the algebra (§2), as the plan's item states it; the order of building §4.**
Inventory at 0b11a1b6. Time limit: one hour.

**The short version:**
- **38 templates are immediately applied closures** (24 Go, 10 JavaScript, 4 JVM): a term written
  in the host's syntax, so the compiler sees an opaque call where the term's operations are the
  host's own, and decides, folds and measures nothing inside it.
- **Five classes** (§1): checked operations (10), traps and fits (6), derived operations (5),
  coercions of a host result's type (14), and a decode or a recognizer around a host algorithm or
  exception (3).
- **The algebra decides each** (§2): the first three are **terms** over host operations, ι : Σ_L →
  T(Σ_H) (ADR 0089), the same mechanism windows' `lang.add_checked` is; the coercions are **host
  operations declared as they are** (ADR 0088), the representation change ρ's own (ADR 0083); the
  last three are a measurement between the language's definition and the host's (ADR 0008).
- **One mechanism is missing** (§3): a target that finds its realizations by spelling cannot use a
  term, only a template. A term found by spelling inlined as a stated one is (`RealizeOps`) closes
  it.

## 1. The inventory

| class | templates | n |
|---|---|---|
| **checked** f, f where f(x) ∈ W, a trap elsewhere | Go `add/sub/mul/div/shl_exact`; JS `add/sub/mul/not/shl_exact` | 10 |
| **a trap on a condition**: `trap_if`, a fit above the word | Go and JVM `trap_if`, `big_fit`, `big_fit_signed` | 6 |
| **a derived operation** | Go, JS `emod` (unreached since ADR 0182); JS `and/or/xor_s53` | 5 |
| **a host result's type coerced** | Go `math/bits` `Add64 Add Add32 Sub64 Sub Sub32 Mul Mul32 Div Div32`; `strconv.ParseInt`, `UnquoteChar`; `binary.Varint`, `ReadVarint` | 14 |
| **a decode or recognizer** | Go `text` (maximal-subpart decode); JS and JVM `utf8_valid` (a fatal decoder in try) | 3 |

## 2. What each class is

- **Checked**: f_c(x) = f(x) where f(x) ∈ W, ⊥ elsewhere: the trap is ∅'s operation (ADR 0090),
  and the test is a predicate over the host's own wrapping operations. Go's `+` wraps (the Go
  spec), so a + b overflows iff ((s ⊕ a) & (s ⊕ b)) < 0, s = a +_w b (Hacker's Delight 2-13);
  JavaScript's sum of two safe integers is correctly rounded, and |a + b| > 2⁵³ − 1 iff the rounded
  sum is not a safe integer (rounding is monotone and 2⁵³ is a double). Each is a **term** over
  host operations, as windows' `add_checked` is over `sadd_with_overflow`.
- **A trap on a condition**: trap_if(c) = if c = 0 { 0 } else { ⊥ }, a term over the crash;
  fit(x, k) = trap_if(x < 0 ∨ bitlen(x) > k), a term over the bignum's sign and bit length.
- **Derived**: `emod` is the language's definition (ADR 0182); `and_s53` is ℤ's `&` on the split
  x = h·2³² + l, where & acts digitwise (the Boolean homomorphism of ADR 0082 on each digit): a term
  over JavaScript's 32-bit `&`, `>>> 0` and its exact arithmetic on doubles.
- **Coerced**: `bits.Add64` returns (uint64, uint64), and the closure converts the carry to `int`, the
  carrier of 0..1 on Go. The value is the same integer; only the representation differs, which is ρ's
  choice by place (ADR 0083) and a conversion the IR already makes (`int_of_u64`). So the host
  operation is declared **as it is**, its result components at their host types with their sets
  claimed, and no closure is needed; likewise `int64` from `ParseInt` and `Varint`, the same width
  as Go's `int`.
- **A decode or recognizer**: `utf8_valid` is χ_V, V the valid UTF-8, and its definition in the
  language exists (windows' `lang.v_accepts`, the monoid recognizer of ADR 0112); JavaScript's and the
  JVM's realize it by a decoder whose failure is an exception. `text` is the maximal-subpart decode d
  (the Unicode Standard §3.9), a sequential function written as a Go loop. The algebra gives both
  realizations; which one a host uses is measured (ADR 0008).

## 3. The missing mechanism

A target that states its realizations (windows) inlines a term: `realize + = llvm.add checked
lang.add_checked`, the term's instance inlined where the decision traps. The three hosts find their
realizations by spelling (`add_exact`), and a spelled declaration must be a template. The fix is the
same interpretation: **a realization found by spelling may be a term**, inlined as `RealizeOps`
inlines a stated one, its statements FromTerm and the site's fact ascribed. Nothing else changes for
a template.

## 4. The order of building

1. The mechanism (§3), its first program the traps: `trap_if` on Go and the JVM as a term over the
   crash, the fault the term left a call.
2. The checked operations as terms over the hosts' wrapping operations (Go, JavaScript), the fits.
3. JavaScript's `_s53` operations as terms; `emod`'s declarations made the definition itself.
4. The coerced host operations declared as they are (`math/bits`, `strconv`, `binary`). Done: two
   in [coercions](../gauntlet/results/coercions-2026-11-27.md), the twelve in
   [hosttype](../gauntlet/results/hosttype-2026-11-27.md), a host integer type a representation at
   the call and inside alike.
5. `text` and `utf8_valid`: the language's definition measured against the host's, and the faster
   kept where the outputs agree.

## 5. Not here

- The other 693 templates of the 731: host expressions with no closure, each already a host
  operation as it is.
