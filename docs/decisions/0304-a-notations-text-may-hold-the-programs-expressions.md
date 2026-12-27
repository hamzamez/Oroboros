# 0304 — A notation's text may hold the program's expressions

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26: "operations are run inside the grammar … `{ unit { l * w } }`", and "yes" to a notation's text using the variables around it). The form of the header is his too, 2026-12-27 ("what does the algebra say? is the word value needed or not?"): it is not, and a notation is one function of its text and of the program's expressions. Built. Extends item 5 of [0251](0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md).

## Context

[0251](0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md) left out blocks with holes for the program's own expressions "when a program asks". One has:

```oro
fn surface(l ∈ units.Metres(0..1000), w ∈ units.Metres(0..1000)) (units.Of(0..10^6, 2, 0, 0)) { formula { l * w } }
```

Written today, with the variables handed over by hand, it is right: `l * w` is 60 of 12 and 5, `l + w` is refused as no area, `(l + t) / t` as a sum of a length and a time, and of numbers known only when the program runs the area is one multiplication in the emitted Go. The text knows its letters, and only the program knows what they are.

## What it is

A text with the program's expressions in it is a term with metavariables, one a segment (second-order abstract syntax: Fiore, Plotkin and Turi 1999; [literals-research](../literals-research.md) §2.4). To give a term's metavariables their values is substitution, which captures nothing by construction. So

    ⟦ k { w } ⟧ρ  =  h(w, i ↦ ⟦ segment i of w ⟧ρ)

with h the notation, an ordinary function of its module, and ρ the scope the block stands in, which h never sees.

**One function, and no word between two halves.** It was built first as two, a reader f of the text and a meaning g, `pub notation formula(w ∈ String) with value { … }`: h(w, of) = g(f(w), of). Every such pair is an h, and every h is such a pair, f handing the text on. So the pair says nothing more, and the line it asks a writer to draw is one the compiler finds: a function of two things is a function of the first that answers one of the second,

    Text × Of → V   ≅   Text → (Of → V)

and the text is known while compiling, so all of the body that depends on it alone is worked out there (binding times: Jones, Gomard and Sestoft 1993). What the pair gave for nothing is asked instead: whether a text is refused may not depend on the run, since a text is refused while it is compiled.

## Decision

1. **A notation may take, after its text, the program's expressions**: `pub notation formula(w ∈ String, of) { … }`, on the line of its name, `of` a parameter as any other, with a name of the writer's choosing and no set. `formula { l * w }` is that function applied, staged where the block stands.
2. **`of(a, e)` is the program's expression written at a..e − 1 of the text.** The compiler reads it, with J's reader, in the scope of the block, and never the notation. A name is the least of them. What is no expression, or names nothing in scope, is refused at its line and column in the file.
3. **What depends on the text alone is worked out while compiling**, wherever it stands in the body, as a block with no expressions of the program's is (0251 item 3). Its answer is a sum's success or a refusal, as any notation's, and which of the two is the text's to say: where the program has a part in it, the notation is refused. A value of the program's that is itself known while compiling, `formula { 3 * w }`'s 3 or a name bound to one, counts as the text does, so a loop whose guard is about it is run and accepted (the book's finding 394); with a value of the run in its place the same block is refused.
4. **An expression is worked out where the notation asks for it**, once for each time it is asked, as an argument of an inlined definition is: effects keep the order the notation has (ADR 0010, 0071), and one asked never is refused, since a reader of the program would think it was.
5. **A word of the text that is not asked for is nobody's name**: `kg` in a unit need be nothing in the program, and `fn m() { unit { m } }` calls nothing. One that is asked for inside itself is recursion, and refused.

As it is built: `k { w }` is read as `k("w", fn(a, e) { ⟨the expression at a..e − 1⟩ })`, a call of a function given a function, so all that is decided of calls holds. The names that the text writes are handed over where the block stands, those that are in scope; the segment is read when it is asked for and closed over them (the core's form is `#written`; `core/written.go`, `eval/written.go`). While the notation's body is staged, each part of it that names only what is known, and asks for no expression, is run whole by the IR's interpreter and its value put there; one that no run can give (it prints, it answers a function) is staged as any code. An `if`, a block and a call may stand in a segment; a `case` over constructors, a `try` or a block of another notation is not read there yet.

A block with no expressions gains by it. One that no run gives whole is staged with the parts of it run that can be: a unit's exact quotient, which staging knows and the interpreter does not make, was refused and is the block's value.

## Why not

- **The reader answers a function** (`fn(of) { … }`, no new spelling). A notation may answer a function today, and the program applies it. The two could not be told apart.
- **A word for the second half**, `with value { … }`, as first built, or `meaning value`. See above: it says nothing that one function does not. The reason given then against one function, that it "is no closed term, and cannot be run while compiling", was wrong: its parts that are closed are.
- **The variables bound in the text**, `formula { l w : l * w }` and then `f(l, w)`. It needs nothing new, and says each name three times. A notation may still do so.
- **Only names, no expressions.** `of` would be a lookup with a rule of its own for what a name is, and `sql { … where age > ${n + 1} }` another decision. The segment is the general form and costs the compiler the same: its own reader, called on a part of a text.
- **Code as the notation's answer**, J's trees built by the library. A meaning that is a function of values cannot capture a name nor write what J would refuse, and it is checked as any function is.
- **Operators with more meanings** ([0235](0235-decimal-is-the-integers-own-function-by-its-path.md)). `*` has one outside the block and the notation's inside it, where the word before the block says whose.

## Consequences

- `next/formula` has `formula { 1/2 * g * t^2 }` and `unit { kg m/s^2 }`; `prolog` may have a question with the program's values in it.
- A notation's loop is run while compiling when it asks for the text's expressions, whatever it carries, as long as its guards are the text's (2026-12-27, `textLoop`; before it the state had to be functions, called at the end). One whose guard is a value of the run is refused.
- **The tools no longer know every use of a name by reading J.** Renaming, colouring and "never used" need the segments, which the compiler has when it has compiled the block. `oro check` may say them.
- A block in a claim is refused, as it is now.
