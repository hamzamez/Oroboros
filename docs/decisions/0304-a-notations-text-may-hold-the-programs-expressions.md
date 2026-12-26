# 0304 — A notation's text may hold the program's expressions

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26: "operations are run inside the grammar … `{ unit { l * w } }`", and "yes" to a notation's text using the variables around it). Built 2026-12-26; item 3's spelling is for hamza to read. Extends item 5 of [0251](0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md).

## Context

[0251](0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md) left out blocks with holes for the program's own expressions "when a program asks". One has:

```oro
fn surface(l ∈ units.Metres(0..1000), w ∈ units.Metres(0..1000)) (units.Of(0..10^6, 2, 0, 0)) { formula { l * w } }
```

Written today, with the variables handed over by hand, it is right: `l * w` is 60 of 12 and 5, `l + w` is refused as no area, `(l + t) / t` as a sum of a length and a time, and of numbers known only when the program runs the area is one multiplication in the emitted Go. The text knows its letters, and only the program knows what they are.

## What it is

A text with the program's expressions in it is a term with metavariables, one a segment (second-order abstract syntax: Fiore, Plotkin and Turi 1999; [literals-research](../literals-research.md) §2.4). To give a term's metavariables their values is substitution, which captures nothing by construction. So

    ⟦ k { w } ⟧ρ  =  g(t, i ↦ ⟦ segment i of w ⟧ρ)      where t = f(w)

with f the notation's reader, closed and run while compiling as now, g its meaning, an ordinary function of its module, and ρ the scope the block stands in. f never sees ρ, and g sees only values.

## Decision

1. **A notation may have a meaning besides its reader.** The reader answers a value of the text alone (0251 item 3, unchanged). The meaning is given that value and `of`, and what it answers stands where the block does, staged there as a call of any function is.
2. **`of(a, e)` is the program's expression written at a..e − 1 of the text.** The compiler reads it, with J's reader, in the scope of the block, and never the notation. A name is the least of them. What is no expression, or names nothing in scope, is refused at its line and column in the file.
3. **Spelled** `pub notation formula(w ∈ String) with value { … }`, `value` a function of the module: `fn value(t, of) { … }`.
4. **An expression is worked out where the meaning asks for it**, once for each time it is asked, as an argument of an inlined definition is: effects keep the order the meaning has (ADR 0010, 0071), and one asked never is refused, since a reader of the program would think it was.
5. **A word of the text that is not asked for is nobody's name**: `kg` in a unit need be nothing in the program, and `fn m() { unit { m } }` calls nothing. One that is asked for inside itself is recursion, and refused.

As it is built: `k { w }` is read as `k#with(⟨k's value⟩, fn(a, e) { ⟨the expression at a..e − 1⟩ })`, a call of a function given a function, so all that is decided of calls holds. The names that the text writes are handed over where the block stands, those that are in scope; the segment is read when it is asked for and closed over them (the core's form is `#written`; `core/written.go`, `eval/written.go`). An `if`, a block and a call may stand in it; a `case` over constructors, a `try` or a block of another notation is not read there yet.

## Why not

- **The reader answers a function** (`fn(of) { … }`, no new spelling). A notation may answer a function today, and the program applies it. The two could not be told apart.
- **The reader is given `of` too** (`k(w, of)`). Then it is no closed term, and cannot be run while compiling.
- **The variables bound in the text**, `formula { l w : l * w }` and then `f(l, w)`. It needs nothing new, and says each name three times. A notation may still do so.
- **Only names, no expressions.** `of` would be a lookup with a rule of its own for what a name is, and `sql { … where age > ${n + 1} }` another decision. The segment is the general form and costs the compiler the same: its own reader, called on a part of a text.
- **Code as the notation's answer**, J's trees built by the library. A meaning that is a function of values cannot capture a name nor write what J would refuse, and it is checked as any function is.
- **Operators with more meanings** ([0235](0235-decimal-is-the-integers-own-function-by-its-path.md)). `*` has one outside the block and the notation's inside it, where the word before the block says whose.

## Consequences

- `next/formula` has `formula { 1/2 * g * t^2 }` and `unit { kg m/s^2 }`; `prolog` may have a question with the program's values in it.
- A meaning's loop is run while compiling when it asks for the text's expressions, whatever it carries, as long as its guards are the text's (2026-12-27, `textLoop`; before it the state had to be functions, called at the end). One whose guard is a value of the run is refused.
- **The tools no longer know every use of a name by reading J.** Renaming, colouring and "never used" need the segments, which the compiler has when it has compiled the block. `oro check` may say them.
- A block in a claim is refused, as it is now.
