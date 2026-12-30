# A variant is read from JSON

2026-12-30. hamza's choice of the spelling, the same day: as Rust's serde. [ADR 0317](../../docs/decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md), item 2.

## What is so now

```oro
set Shape = 'dot ∪ 'circle(0..100) ∪ 'named(String)

json.text(Shape, 'dot)                    // "dot"
json.text(Shape, 'circle(4))              // {"circle":4}
json.read(Shape, "{\"circle\":4}")        // 'some('circle(4))
json.read(Shape, "{\"circle\":400}")      // 'none: 400 is not in 0..100
```

A constructor that holds nothing is a string, and one that holds something an object of one member. `Option` stays as it was, `null` for `'none`.

## What the language lacked

`case S { 'c(T) -> case x { 'c -> d; 'c(y) -> e } }` takes a variant apart, for any variant. Nothing made one: which constructor is meant is a text the program reads. So a `case` of a text, in that arm, has an arm for each constructor's name:

```oro
'c(T) -> case word { 'c -> 'c; 'c(U) -> 'c(value(U, …)); else -> … }
```

It is the other side of the sum: a value of it is taken apart by a function for each constructor, and made by a constructor for each name. A record had both, `x.l` and `record { l : e }`.

## Not wrong, and refused

One arm of the two; an arm after `else`; `'c(Int)`, whose name in the brackets is a set already; `'c` where no constructor is meant; a value outside the set the constructor holds. Each with its sentence, in `TestAConstructorIsMadeByItsName`.

## Paid and bought

- **The language**: one form more for `case`, only inside a variant's arm; no word.
- **The compiler**: about 110 lines in `core/setcase.go` and `eval/setcase.go`. **The library**: 9 lines.
- **Emitted text**: `examples/json/fleet` calls `word` where it called the text's own reading; no other.
- **Compile time**: a program that reads a variant of four constructors, in a table and alone, is 78 s from an empty store and 24 s after, with the machine at work; one that reads a record of two numbers 49 s and 8 s. That is the library's, and dear: **owed**, with the evaluator's walk ([guardbounds](guardbounds-2026-12-30.md) §3).
- **Run time**: not measured, and owed: a name is compared with each constructor's in turn.
