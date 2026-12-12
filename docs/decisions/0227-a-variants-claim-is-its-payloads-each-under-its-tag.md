# 0227. A variant's claim is its payloads', each under its tag; amends 0197

Date: 2026-12-12
Status: Accepted (by the algebra; a wrong program found writing the specification, plan item 7)

## Context

ADR 0197 decided that a header's set is a claim whatever it is of. A variant's was owed in one case, an `Option` at a definition's
parameter, by a rule of its own. Asking the compiler the edge cases of `docs/spec/errors.md` and `typevalues.md`:

```oro
use result
fn g(r ∈ result.Result(0..3, Int)) (0..3) { case r { result.'ok(x) -> x; result.'err(e) -> 0 } }
export fn f(n ∈ 0..99) (Int) { t = array { 1, 2, 3, 4 }; t[g(result.'ok(n))] }
```

compiled, and read past t's end: g was proven under its parameter's set, which no call owed. `((Int, Option(0..3)))` and
`(Option(Option(0..3)))` were claimed of nothing. And `(Option(1..9))` answering `'none` was refused, since each slot was claimed
whatever the tag, and an unselected slot holds 0.

## Decision

1. **v ∈ Σ_c A_c ⇔ ∧_j (tag(v) ∈ C_j ⇒ slot_j(v) ∈ A_j)**, C_j the constructors whose payload slot j holds (ADR 0042's
   representation). One formula, by recursion on the set, for a parameter's claim at a call, a result's at its definition, a binder's,
   and a component of any of these at any depth. An unselected slot says nothing: no program reads it (Theorem R).
2. A header keeps its results as declared beside their flattening (`core.Sig.Whole`), since the tag and slots alone do not say which tag
   selects which slot.
3. **A set is read through its names wherever it is claimed**: `windef.POINT` is its record at a parameter, a result, a binder and a table's
   element (`denotes`), where a name of a range alone was.
4. **A binder's set is owed whatever it is**: `x ∈ S = e` for a separation, a union, an intersection or a difference of ranges, a set
   through an import; and a name that is no set is refused there as in a header (ADR 0073). Each had been read by nobody.
5. A finite union of ranges is a set a program writes, in its normal form, a range or a separation of its hull: the Boolean algebra of
   ℤ's intervals, which membership had already (ADR 0061).
6. An entry point gives a payload of several parts as several results, the tag and the slots of the inner variant in place of the one.

## Why not

- **Claim the slots as they stand, and let a constructor fill each unselected one with an element of its set**: not every set has one a
  constructor can make (a host's handle), and the claim would then be of a value nobody wrote.
- **Believe a parameter's payload only where a call was seen to owe it**: the claim is the definition's, decided once (ADR 0028).
- **Keep the option's rule and add one per variant**: two rules for one sum, which is how the others were missed.
