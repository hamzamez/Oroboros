# 0165 — A sum at a definition's parameter is reduced away; at an entry point it stays refused

Date: 2026-11-24
Status: Accepted (hamza, 2026-11-24: "go ahead. always mathematical and algebraic, and where the algebra
points to something better, don't ignore it", on TinyRetroPad's dialogs in J, whose owner window is
an `Option`). Amends [sums.md §6](../spec/sums.md) and the loader's check that cited it. Built
([trpdialogs](../../gauntlet/results/trpdialogs-2026-11-24.md)).

## Context

`fn open_with(owner ∈ Option(windef.HWND), …)` was refused, *a variant type crosses a boundary as a
RESULT today; as a parameter it is not built*, and so was `fn f(x ∈ Option(Int))` on Go, a
definition no caller outside the program sees. The check read every definition's header as a
boundary.

## The derivation

1. **Inside a program a sum is reduced away** (sums.md §6's first sentence): β applies a definition
   to its arguments and a `case` to a constructor, so a sum value never needs a representation
   between two of the program's own definitions. A parameter's set is then a claim each call's
   argument meets (ADR 0154), decided as any is; a sum's membership is the type checker's.
2. **Only an entry point is a boundary**: there a caller of another language passes the argument,
   and the tag must be its own parameter. A sum at a result is its tag and its slots (ADR 0042), a
   product; a product parameter is flattened by currying, A × B → C ≅ A → B → C, so the parameter's
   representation is the same tag and slots as several parameters. That is an ABI each host would
   state, and nothing asks for it yet.
3. A definition the windows target keeps as a function (ADR 0113) is a factoring, never a
   boundary (ADR 0102, 0155): its sum parameter is reduced away at each call it is inlined into,
   and P4 inlines whatever keeping cannot hold.

## Decision

1. A definition that is no entry point may take a sum, `x ∈ Option(Int)`, `owner ∈ Option(K)`.
2. An entry point's sum parameter stays refused, saying it is an entry point and that inside the
   program a definition may take one.
3. `Option(X)` is a set wherever X is (`emit/setname.go`), as the language's own sum.

## Why not

- **Keeping the refusal, the owner a bare handle**: TinyRetroPad always has its window, but a
  dialog with no owner is a dialog Windows accepts, and the program would have to invent a handle
  for it; the restriction protected no representation, since no representation was asked for.
- **Building the entry point's parameter now**, tag and slots curried: the derivation fixes its
  shape, and no caller of another language asks for it.

## Consequences

- sums.md §6 says where a sum crosses; the book's §11.10 shows the refusal at an export and the
  working definition inside.
- An entry point taking a variant is listed in not-built.md, its trigger a C or host caller that
  passes one.
