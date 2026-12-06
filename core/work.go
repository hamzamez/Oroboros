package core

// WORK — how many times a hole is evaluated (ADR 0071, spec/effects.md §7d).
//
// β's one-occurrence rule, let x = e in E[x] ⟶ E[e] for a pure e, keeps the
// meaning (ADR 0010: purity licenses exchange) and changes the cost: e is
// evaluated as often as E evaluates its hole. Under call-by-need the let runs e
// at most once, so the rule is an improvement exactly when the hole runs at most
// once on every path (Moran and Sands 1999, improvement theory; GHC's
// occurrence analysis, Peyton Jones and Marlow 2002 §2.2: OnceInLam is not
// once), or when e is a value, which costs nothing to evaluate again.
//
// The count is in the semiring M = {0, 1, ω}: a use is 1, sequence adds
// (1 + 1 = ω), and a λ multiplies its body by how many times it is applied,
// its SHOT σ ∈ {1, ω}. A branch adds as well, as boundOccurrences does: two
// arms each holding a copy is code duplicated, which β declines for its own
// reason, though not work.
//
// σ = 1, the λ is applied exactly once:
//   - the operator of a β-redex ((fn x̄ b) ā);
//   - the continuation of `let`, `build` and `build-map`;
//   - the continuation of an elimination (e (fn x̄ b)) whose e is not a name of
//     a definition or a primitive, nor a variable the walk knows holds a λ: a
//     product's or a sum's eliminator (binding.md, data.md §3.2), a host call's
//     continuation (ADR 0027), or a cell's marked elimination, which the
//     reducer decides runs once (ADR 0047).
//
// σ = ω otherwise: `loop`'s body runs once per iteration, `table`'s rule once
// per element read, and a λ handed to a definition, a primitive or a static
// function runs as often as the receiver chooses.
