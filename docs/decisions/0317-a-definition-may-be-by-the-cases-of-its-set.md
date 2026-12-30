# 0317 — A definition may be by the cases of its set

Date: 2026-12-29
Status: Accepted (hamza, 2026-12-29, to surface A of [parts-research](../parts-research.md) §4, after seeing it in programs)
Follows: [ADR 0311](0311-a-definition-over-sets-is-a-family.md), [0314](0314-a-condition-may-ask-what-its-set-is-a-part-of.md), [0014](0014-recursion-is-not-in-the-language.md)

## Context

Showing a value, writing it as JSON and reading it back are one thing said for each way a set is made. A definition over a set S could ask `S ⊆ Int`, and had no way to name the parts of a record, a pair, a table or a variant without knowing which it was given. So each program wrote its own text for each of its records.

## Decision

1. **`case S { … }`, S a set the definition is given, has an arm for each way a set is made**: a set itself, `Int`, `0..255`, read as `S ⊆ 0..255`; `A × B`; `Array(T)`; `record { l ∈ T }`; `'c(T)`; `Option(T)`; and `else`, last. The first arm that S fits is the body.
2. **An arm's names are S's parts**: A, B and T are sets. In a record's arm l is each field's name, a text, T its set and `x.l` the field: `array { e : l }` is a table with an entry for each field, `record { l : e }` a record with each. In a variant's, `case x { 'c -> d; 'c(y) -> e }` is an arm for each constructor, c its name. The fields are gone over in the order of their names, for a record has no other.
   A value is made by its constructor's name, a text (hamza, 2026-12-30): `case w { 'c -> 'c; 'c(U) -> 'c(e); else -> f }` has an arm for each constructor, chosen where w is its name, U the set it holds, and `else` for a text that
   names none. `'c` in what an arm gives is the constructor. So the variant's arm has both sides of a sum, as the record's has both of a product: `x.l`, and `record { l : e }`.
3. **It is a fold over the tree a set is**, and is chosen while compiling, where the member at a set is made (ADR 0311). Nothing is asked when the program runs.
4. **A definition may call itself at a part's set**, and at no other. A part is smaller than the whole and a set is a finite tree, so this ends; each member is a definition of its own, and no function of the program calls itself. ADR 0014 stands.
5. **A set no arm is of is refused**, naming the part that has none: `words: its case on a set has no arm for Int`.
6. A claim is owed by each member, of its own arm.

## Why not

- **One function of the library given a function for each way of making**, `parts.fold(x, record { number : …, text : … })` (parts-research §4 B). Of the same power. But what makes a value, as reading JSON does, and what takes two, as comparing, must then answer functions, and it is a second shape for what `case`, a set and a call already say.
- **`show` and JSON made by the compiler**, as `deriving` is. Two functions, and nobody could write a third.
- **The type looked at while the program runs**, as Go's `fmt` does: time and storage at each print, and a value would carry its type (ADR 0008's boxes).
- **A module's own text for a set of its own, found by the set.** A set is what is in it, so a record of two integers is in `Ratio` and in `Point`. Such a text is given to the function (parts-research §7), and is not built.

- **A form that makes a variant, `variant { 'c(e) : c == w }`**, as `record { l : e }` makes a record: a word that nothing else would use, and what is given where no constructor is meant has no place in it.
- **JSON's variant with a field that says which**, `{"type":"circle","value":4}`: two names that no program wrote, and a record held may have a field of the name. `next/json` writes `"dot"` and `{"circle":4}`, as Rust's serde does.

## Consequences

- `next/show` and `next/json` are libraries, with nothing of theirs in the compiler. `show` writes what the language writes, so its text put in a program is the value.
- A function by the cases of its set has a body in the program for each set it is given, and for each part's.
- Built: [setcase](../../gauntlet/results/setcase-2026-12-29.md). A number with a point is an arm since [pointarm](../../gauntlet/results/pointarm-2026-12-29.md), `D(k, T)`. Left: [not-built.md](not-built.md) has what is left.
