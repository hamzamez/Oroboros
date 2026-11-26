# 0182 — `mod` is the language's definition over `%`, applied per instance on the IR

Date: 2026-11-26
Status: Accepted (hamza, 2026-11-26, on assessment-2026-11-26 §5.7's question: "agree"; the plan's
item 3, "plan approved, go ahead"). Amends [ADR 0082](0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md)
(`mod`'s realization) and [ADR 0088](0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md)
(a realization found by spelling). **Built**: [mod-2026-11-26](../../gauntlet/results/mod-2026-11-26.md).

## Context

The book's §7.2 showed `hour mod 24` printed on Go as an immediately applied closure, and asked
hamza's question: is that `mod` defined in Go rather than in the language? It was: Go, JavaScript and
the JVM each declared a host template (a closure, a closure, `Math.floorMod`), and windows a term,
`lang.emod`, the one target whose realization was the algebra's.

## The derivation

1. **`mod` is a derived operation of Σ_L.** For m > 0, a % m ∈ (−m, m) takes a's sign, so
   a mod m = r + m·[r < 0] with r = a % m: r + m ∈ (0, m) and ≡ a (mod m). A definitional
   extension, eliminable (Padoa), the same term on every target.
2. **But it is an operation of the analyses.** The decision's exact rule ([0, m − 1]) and fusion's
   residue map under `mod 2ⁿ` (ADR 0082) read `mod` as one operation; desugared in D, both are lost.
   So the definition is applied on the IR **after** them, as ι is (ADR 0089): the language's own
   interpretation of its derived name, before a target's.
3. **Per instance, by the facts.** a ≥ 0 ∧ m > 0 ⇒ r ≥ 0 ⇒ a mod m = a % m: where the dividend is
   proven non-negative the remainder is the whole of it. Elsewhere the term.

## Decision

1. Every word `mod` (not trapped, wrapped, paired or of a double word, which is the printer's as
   for ι) on a target that states no realization of it is
   replaced on the IR by its definition, after the decision, fusion and the representations, then
   decided again (`ir/mod.go`'s `ExpandMod`): `%` alone where the dividend is proven ≥ 0, else
   `%`, a comparison and a conditional add; its statements a term's, the site's fact ascribed.
2. A target that states its realizations states this one with `%`'s own alternatives on ℕ:
   `realize mod = lang.emod, llvm.srem_natk, llvm.urem_nat` (ADR 0138), the same fold by ADR 0088's
   choice per instance.
3. The hosts' `emod` declarations stay as the name's binding, their templates reached by no program;
   `Math.floorMod`, measured no faster than the term on the JVM, is not used.

## Why not

- **`mod` desugared by D**: the decision's [0, m − 1] and fusion's anchor lost; the definition is
  applied after the analyses that read it.
- **Each host restated whole** (ADR 0088's restatement): every language name's lookup changed for one
  operation; the derived name needs no host's interpretation, only the language's.
- **`Math.floorMod` kept**: 478–505 ms against the term's 453–480 ms over 2·10⁸ instances, no faster.
- **A mask for m = 2ᵏ** here: fusion already makes `mod 2ⁿ` its `& (2ⁿ − 1)` (ADR 0082).

## Consequences

- Go, JavaScript and the JVM print `mod` as ordinary code: no closure, no host call.
- The book's §7.2 shows the definition and its fold (`weekday`).
- The plan's item 3 continues with the other closure templates, each a primitive or a term.
