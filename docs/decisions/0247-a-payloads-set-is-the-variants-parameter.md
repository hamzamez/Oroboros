# 0247 — A payload's set is the variant's parameter, applied

Date: 2026-12-18
Status: Accepted (hamza, 2026-12-18: "yes, accept the shorthand, go ahead with the plan"). **Amends [ADR 0228](0228-a-separation-inside-a-former-is-its-predicate-lifted.md)
item 4**: a separation in a variant's own constructor, refused there, is this form. Built with
[payloadsets](../../gauntlet/results/payloadsets-2026-12-18.md). Since 2026-12-23 of a product, a record, a table, a map, `()` and a variant's instance
too, by the same rule ([payloadparts](../../gauntlet/results/payloadparts-2026-12-23.md)).

## Context

The JSON grammar written in J ([jsongrammar](../../gauntlet/results/jsongrammar-2026-12-17.md)) wanted its machine's instruction set
as a sum, `'byte(0..255) ∪ 'choice(-4096..4096) ∪ 'call(0..5) ∪ …`, and the machine a `case` over it, each arm knowing its payload's
set (`starts[r]` proven by `r ∈ 0..5`). It was refused: *a constructor's payload is a set's name … a constructor has no contract to
decide it*, and the advice was to claim the range where the value is made. The language already had the form that works: ADR 0227
and 0228 give a variant's parameters claims under their tags, so

```oro
set Ins(B, O, R) = 'byte(B) ∪ 'choice(O) ∪ 'call(R) ∪ 'ret
set I = Ins(0..255, -4096..4096, 0..5)
```

compiles, and `I`'s membership is tag(y) = call ⇒ payload(y) ∈ 0..5. The refusal did not say so.

## Decision

1. **A variant is a polynomial functor**, F(B, O, R) = byte × B + choice × O + call × R + ret, and a payload written as a set of its
   own is F applied to that set: F({x ∈ S : φ}) is F(S) restricted by the predicate lifted tag by tag (Hermida and Jacobs 1998;
   ADR 0228). So `set I = 'byte(0..255) ∪ 'call(0..5) ∪ 'ret` is read as the generic variant `I#sets(P1, P2) = 'byte(P1) ∪ 'call(P2)
   ∪ 'ret` and the set definition `I = I#sets(0..255, 0..5)`, by the reader, before anything else sees it: no new meaning.
2. **One parameter for each distinct payload set** that is no set's name, by its text: `'choice(-9..9)` and `'commit(-9..9)` share
   one, as one slot holds both (ADR 0042). A set's name stays the payload it is.
3. **A range and a separation alike** are lifted; a named set that stands for either is the set it names.
4. **The claim is ADR 0228's**: owed where a value is claimed in I, a parameter, a result or a binder's set, and known in a `case`
   arm. A constructor alone owes nothing; `'call(9)` is a value of the generic variant, refused where it is said to be in I.
5. **A message names the program's set**: the reader's instance, a name no program can write, is shown as I.
6. (Lifted by [0271](0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md).) **Refused, saying the form that works**: a `pub` variant (a set definition is not named from another module, typevalues.md §10),
   and a variant with parameters of its own (its payloads' sets become its parameters too: `set R(T, S) = …`).

## Why not

- **A constructor with a contract of its own**, `'call : 0..5 → I`, `'call(9)` refused where it is made: a second place a claim is owed
  for the same set, and a value of the variant whose payload no binder claims would owe a claim nobody asked for; the parameter form
  owes it once, at the binder, as every other set in the language is a claim (ADR 0079). If a program shows a value made in I and never
  claimed there doing harm, this is the next step, a new ADR.
- **Keeping the refusal, with the parameter form in its message**: two spellings of one object, the shorter refused; the algebra makes
  them one (Decision 1), so the reader accepts both.
- **A representation chosen from the payload's range** (a byte slot for 0..255): a set has no representation (ADR 0079); the
  representation comes from the facts, and a constant table's columns already take each its own width (rulegraph-2026-12-18).

## Consequences

- `lib/grammar`'s instructions are a variant, its machine a `case`; with the table of a variant's constants static data
  (payloadsets-2026-12-18), the JSON grammar's machine runs at 39 MB/s against the tuple form's 18.
- The shorthand is a pub variant's only after a set definition can be named from another module.
- The book's chapter on variants teaches it, through the exchange with the book's session.
