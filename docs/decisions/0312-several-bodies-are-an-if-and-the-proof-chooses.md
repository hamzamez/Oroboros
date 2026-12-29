# 0312 — Several bodies are an `if`, and the proof chooses

Date: 2026-12-29
Status: Accepted (agreed as part of the library's design, [ADR 0297](0297-the-librarys-design.md), "several bodies chosen by proof")
Follows: [ADR 0088](0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md), [0225](0225-a-realization-holds-where-its-result-is-in-its-codomain.md), [flexibility-research](../flexibility-research.md) §4

## Context

One meaning may have several ways to be computed: a short table is sorted best by insertion and a long one by merging. A target says so of a host's operations, `realize OP = A, B checked C`. A library had no way to, and the design asked for one that never lets a claim change an answer (ADR 0049).

## Decision

1. **Several bodies are an `if`**: `if len(t) <= 16 { insertion(t) } else { merge(t) }`. It has one meaning whatever is proven, as any `if`, and it says what is run where nothing is known.
2. **Where what is proven gives the test's answer, the other body is no part of the program**: not emitted, and nothing sought of it after. `⊢ φ` gives `(if φ { a } else { b }) = a`, the law of the conditional.
3. **Both bodies are proven all the same**, each under its side of the test, before either is taken out. A program is not accepted for the body it happens to use.
4. **It is decided of lengths, parameters and constants**, by any names. A loop's counter is left the host's to test: it may be bounded by a value held past the word, of which less is known later.

## Why not

- **A list of bodies each with its `where`**, chosen as a target's are. It says no more than the `if`, needs a word, and leaves open what is run where nothing is proven.
- **`if proven(φ)`**, a test that is true where the compiler finds a proof. A better compiler would then answer differently, unless both bodies are proven equal first. Where the test costs little there is no need of it, and where it costs much, "every element is below 256", what is wanted is a question about the set given, which has one answer whatever is proven ([bodies-research](../bodies-research.md)).

## Consequences

- A library may write the quick way beside the general one at no cost to who is known to need only one.
- `if len(av) == 2 { … if len(av) > 2 { … } }` loses its inner test: one program of 44 sampled changes.
- Built: [chosen](../../gauntlet/results/chosen-2026-12-29.md).
