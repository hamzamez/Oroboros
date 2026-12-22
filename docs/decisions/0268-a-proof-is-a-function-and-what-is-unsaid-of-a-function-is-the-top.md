# 0268 — A proof is a function, a table's mode is `inout`, and what is unsaid of a function is the top

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: "yes I agree to all five"), on [words-audit](../words-audit.md) §7. **Not built.** Reverses the two words of [0230](0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md), its meaning kept; [0191](0191-what-a-call-is-lent-is-a-formula.md)'s correction that kept `inout` and `linear` two words; and `kept` ([0193](0193-the-browser-is-a-layer-over-js-declared-by-its-own-names.md) item 4).

## Context

Each word was written both ways and compiled. A claim over a `fn` is decided as one over a `spec`, and may be of a Bool, which a `spec` may not. A `fn` with `()` as its result proves what a lemma proves and prints nothing. Six programs with `linear` and with `inout` answer alike, by the same Go.

## Decision

1. **`spec` and `lemma` go, and `fn` says both.** A definition no running code calls is the logic's: it may call itself, by 0230 item 4's order; it is proven, used or not; it prints nothing. A definition that runs may not call itself (0014). What decides is who calls it, and a refusal says which call made it run. A host's `spec` is a header with no body.
2. **`linear` goes, and `inout` is the mode of a cell and of a table.** What a definition does with it, a store into the table or another table in its place, its body says. A host that wants the table's address says so in its host text, where representation goes.
3. **`kept` goes.** Of a function given to a host, as of everything else, what is unsaid is the top: it may be kept, and its calls may overlap (0267). `ensure f' ↦ _` says it is given back when the call ends, and `ordered` that its calls come one after another.
4. **`include` goes**: `axiom T ⊆ I` gives T's companion I's names. **`fact` goes**: an `axiom` is any formula, `axiom ∀ a ∈ Array(A) : len(a) <= N`. **`structural`, `loop2` and `store` go** with the retired layer.

## Why not

- **Keep `lemma` as a name for the reader's sake**, as Dafny does over its ghost methods: the closest call. A reader loses the sign that a definition only proves. The result `()` with an `ensure`, and no effect, is that sign.
- **Keep `linear` for hosts**: two words for one claim, to say a representation.
- **Keep `kept`, and a test that it is not forgotten**: the test reads Go's documents alone, and a forgotten word is a wrong program on every other host.

## Consequences

- About 100 declarations owe `ensure f' ↦ _`, and one forgotten is refused where a program lends a place.
- The book's chapters 20 and 22 and every `linear` in it are respelled by the book's session.
- A respelling changes no emitted text: that is its witness.
- Nothing of the old spelling is read silently: each is refused, naming the new one.
