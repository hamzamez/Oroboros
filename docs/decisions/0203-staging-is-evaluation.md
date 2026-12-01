# 0203 — Staging is evaluation

Date: 2026-12-01
Status: Accepted (hamza: "I agree to everything, go ahead with the rewrite, follow the algebra where it leads")

## Context

The language is call by value with effects, λ_c (Moggi 1989), whose `(λx. M) N = M[N/x]` holds for N a value. The compiler stages it by rewriting an
untyped term by a call-by-name β, and asks at each redex whether the argument may be dropped, copied or moved (ADR 0010, 0071), where its claims go (0037,
0154, 0170), and what a function not yet known will do (finding 235). State, records, products and variants are encoded in the term by 33 passes around the
reducer. Of 42 wrong answers and false proofs since 2026-11-15, 32 were in that encoding ([rewrite-research.md](../rewrite-research.md) §1.2).

## Decision

1. **Staging is the evaluator ⟦·⟧ of [spec/eval.md](../spec/eval.md)**, a homomorphism out of the trees: what is known is a value of the compiler, what is
   not is a value of the IR, made by the statement that computes it, in the order the program runs (normalization by evaluation into a residualizing monad:
   Danvy 1996; Filinski 1999, 2001).
2. **One operation, the join of values**, gives conditionals, `case`, join points, loops (its least fixed point), variants, records and tables of them.
3. **Claims are statements** of the IR, removed by their proof and by nothing else. The decision is on the IR.
4. **Functions are specializations by shape**, memoized; which are functions is a choice of code and changes no verdict, by construction (ADR 0102's law).
5. **ρ and ι are one choice and one substitution**, their rows data (ADR 0083 item 1).
6. The atom stays: a normal form whose primitives are a parameter is what reflection and reification compute.

Built beside the old compiler, which ships until the last step ([rewrite-research.md](../rewrite-research.md) §6).

## Why not

- **The term typed, rewriting kept** (GHC's Core and join points): it removes the untyped values and part of the order, and keeps occurrence analysis, the
  state translation and the order of passes.
- **Only the reducer replaced**, the refinement layer kept: it reads a residual, so one would be reified for it, for ever.
- **Two-level type theory** (Kovács 2022, 2024): the same staging with the stages in types; it needs every definition's type written, and a definition here
  is a template.
- **Equality saturation**: effects and binders are what it is worst at.
- **A function chosen at run time as a finite sum** (Reynolds 1972): the join could have it. No program asks.
- **As we are**: each fault is mended by a condition more, and the conditions are what the next is found in.

## Consequences

The emitted text changes everywhere, once (ADR 0207). ADR 0010, 0011's reducer, 0027, 0036, 0041, 0071, 0076, 0134, 0139, 0144 and 0198 keep their statements
about programs and lose their mechanisms. What can fail is the decision without a term, so it is the second step and may stop the rest.
