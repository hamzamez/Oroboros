# 0283 — Two values are compared over the set both lie in

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "allow it, KeyboardEvent.key(e) == \"Enter\""), built ([plainvalue](../../gauntlet/results/plainvalue-2026-12-24.md)). It amends [ADR 0186](0186-equality-is-the-diagonal.md), and item 4 of [ADR 0281](0281-javascripts-string-is-javascripts.md).

## Context

`KeyboardEvent.key(e) == "Enter"` was refused: one side is JavaScript's string and the other a `String`, two sets, and Δ is of one. It was `js.text(KeyboardEvent.key(e)) == "Enter"`; on Go, `go.text(args[0]) == "-v"`. And each of the page's 233 sets of named values had an equality of its own, `eq_DocumentReadyState`.

## Decision

1. **Where A ⊆ T and B ⊆ T, `x == y` for x ∈ A, y ∈ B is Δ_T(x, y).** An inclusion changes no value, so Δ_T ∩ (A × B) is the pairs of one value, whatever T is chosen. A `String` and a host's text are compared as the host's text.
2. **T is one whose diagonal the target states** (`eq_T`, ADR 0186), or the language's `String`. So a set below one that states its equality needs none: the 233 are gone, and `document.readyState() == "loading"` is written as in JavaScript.
3. **One of the two is within the other, or is a `String`.** Two of the host's sets with nothing known in common, a `DocumentReadyState` and a `ShadowRootMode`, are refused: no value is known to be of both, so the comparison is a mistake and not a question.
4. A set whose target states no diagonal above it has no `==` still: a `strings.Reader`'s in Go is a pointer's identity.

## Why not

- **Convert the host's text first**, `js.text(k) == "Enter"`: the answer is the same but where half a character stands alone, which `text` makes U+FFFD: there the conversion can say yes of two texts that differ, and the comparison cannot.
- **`++` likewise**, a host's text joined to ours: what comes out is the host's, and a program that meant a `String` would hold one that is none. One says `js.text`.
- **Extend `==` to any two sets**, false where they differ: `n == "3"` is a mistake a reader makes, and JavaScript's own lesson.

## Consequences

- hamza's rule of 2026-11-27, "`==` is for the language", was against changing it in passing for a host's sake; this is a decision, and nothing of the host enters the language: the target states what is within what.
- A text compared with itself is true while compiling (Δ is reflexive), where the IR did not verify.
