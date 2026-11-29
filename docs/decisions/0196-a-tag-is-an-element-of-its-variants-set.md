# 0196 — A tag is an element of its variant's set

Date: 2026-11-29
Status: Accepted: a wrong answer, and the algebra decides it (hamza, 2026-11-29: "Go ahead always mathematical and
algebraic, follow the algebra where it leads"). Amends
[0042](0042-a-variants-value-is-its-tag-and-its-slots.md). **Built**: [tagset](../../gauntlet/results/tagset-2026-11-29.md).

## Context

A variant S = 'c₀ ∪ 'c₁(T) ∪ … has the finite set T_S = {c₀, c₁, …} of its tags. ADR 0042 represents cᵢ by the integer i,
its place in S, and a constructor's definition wrote that integer. From there nothing said which S it was a place in. So a
value of the program's own `set V = 'y ∪ 'x(Int)` given where `Option(Int)` is declared was the `'some` or the `'none` of
its place: `f('x(5))` printed 7, where no answer is right. Chapter 11 told the reader this could not happen.

A parameter's claim (ADR 0154) excludes a variant's set, on the reason that "its claim is the eliminator's, a case's
exhaustiveness". A `case` is exhaustive over its own variant. That the value is of that variant, nobody decided.

## Decision

1. **A tag's literal keeps T_S beside its integer**, an annotation no rule of the reducer reads and every rule carries.
   So reduction, the residual and every printed text are what they were.
2. **Two tags meet only at `=`.** An eliminator tests its value's tag against its own constructors' at least once, since a
   variant has two constructors or more and only the last arm has no test (ADR 0162). Of two literals it is Δ on one set
   (ADR 0186), and of two sets it is refused, at β.
3. **A tag known only at run time is decided in the residual**, by unification over the sets: each flow of a first-order
   residual is an equation (a binding, a conditional, a loop's variable and its jumps, a table's element, a cell, a map's
   read, which is Option's), the sets its constants. It has a solution or the program is refused, naming both variants.
   Terms are rational trees, a product being possibly its own component, so each joining is made before its components'.
4. **A declared variant's result is a claim on its tag**, decided at its definition (ADR 0072), whoever reads the value.

## Why not

- **The tag a symbol until the end, an integer after.** It is the same decision with a second representation, and every
  rule that folds, compares or orders integers would need to know it.
- **ADR 0154's mark, `(#in "S" a)`, at a variant's parameter.** The mark holds a copy of the argument, reduced apart, and
  an unread parameter is its only gain: a value nobody takes apart gives no answer.
- **A type inference on the program, before reduction.** The static level is unrestricted and higher-order, and the residual
  is first-order: on it the flows are equations, and there are no others.
- **Structural equality**: 'y ∪ 'x(Int) ≅ 'none ∪ 'some(Int), so let one be the other. They are isomorphic by two
  bijections where the payloads agree, and the place chose one of them silently, and not always a bijection.

## Consequences

- A program's own variant with Option's shape is no Option: `case v { 'x(n) -> 'some(n); 'y -> 'none }` makes it one.
- A host's optional argument (ADR 0146) is checked too, its section being a `case` on Option.
- What is not decided: a tag that crosses a kept definition's boundary (ADR 0113) where neither its body nor its caller
  tests it. No program of the corpus has one.
