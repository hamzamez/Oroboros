# 0160 — The language's signature is the names the language interprets, and a kept call is a fresh symbol

Date: 2026-11-23
Status: Accepted (hamza, 2026-11-23: "yes, go ahead", on the audit of Σ_L proposed for the book's
§3.10, whose Church booleans could not be named `not`, `and`, `or`). Amends defects-2026-10-26's
rule (no module defines a name of Σ_L) by the set it ranges over. Built the same day
([sigma](../../gauntlet/results/sigma-2026-11-23.md)).

## Context

defects-2026-10-26 defined Σ_L as "the names J's reader and Load's expansions emit bare", and refused
a definition of any of them. A definition is a definitional extension (Shoenfield 1967 §4.6): it
introduces a fresh symbol, and a symbol of Σ_L is no fresh one.

The book's §3.10 spelled Church's connectives `inv`, `conj`, `disj` and `excl`, because `not`, `and`,
`or` were in Σ_L. Asked whether J's `!`, `&&` and `||` are written with those names, the answer was
no. D makes them `if` directly: `a && b` is `if(a, b, false)`. The audit of every name in Σ_L found:

- **`and`, `or`, `not`, `cond`**: written bare in a program, each is *not bound*. No reader emits
  them (the raw core-term reader's `(and …)` forms went with the s-expression notation), no
  expansion does, and nothing gives them a meaning. They were in Σ_L as the s-expression reader's
  syntax.
- **every other name**: bound. Either the language gives it a meaning (`if`, `let`, `loop`, `len`,
  `inf`, `sup`, the operators) or each target declares it (`table`, `build`, `keys`, `ascii`, …).

Freeing the names needed one premise checked first: that the analysis does not read a program's
definition as an operation by its spelling. It did. The refinement layer recognizes the target's and
the language's operations by name (`emit`'s `isOp`, which strips a module's qualification). A
definition windows keeps as a function (ADR 0113) stays in the residual under its own name.
Measured on HEAD (d59f9d30):

```oro
fn lt(a ∈ 0..100, b ∈ 0..100) (Bool) { a > b }
… if lt(i, 5) { io.print_int(t[i]) } …        // t has five elements, i in 0..9
```

Inlined, on Go and on windows, the read is refused (*i < len(t) does not follow*). Kept, on windows,
it compiled, `lt(i, 5)` read as `i < 5`, and the program read `t[6]` … `t[9]`, past the table's end.
That is a wrong answer and a memory-safety violation, older than this decision. Any name `isOp`
reads (`lt`, `le`, `eq`, `ne`, `div`, `rem`, `add`, …) was open to it.

## Decision

1. **Σ_L is the names the language interprets.** A name is in it when J's reader, D or an expansion
   emits it bare, or when the language gives a program's bare use of it a meaning. `and`, `or`, `not`
   and `cond` are removed. The target side's `coreNames` loses them too, and keeps `if`. A program
   may define them, and `&&`, `||` and `!` keep their meaning beside such a definition, since no
   reader passes through the names.
2. **A kept call is an application of a fresh symbol.** The refinement layer interprets the target's
   operations and the language's, and a program's definition is neither, whatever its spelling. Each
   kept call reaches the refinement layer with its head renamed apart (`ir.opaqueKeptCalls`):
   `#call:lt`, and `m.lt` is `#call:m·lt`, since `isOp` reads a name after its last `.`. `#` starts
   no program's name and no operation's, and the layer reads no table under it. The renamed symbol
   is registered in the target's table with the kept function's own entry, its proven contract, so
   the definition's Hoare triple (ADR 0113) is still assumed at the call, and nothing is read into
   its spelling. The emitted term is unchanged. `PlantKeptCallByName` is the planted fault, under
   which the read past the table compiles again.

## Why not

- **Keep the four names in Σ_L, and spell the encodings otherwise** (`neg`, `conj`, `disj`, `xor`):
  that keeps a set defined by "the names the language owns" holding four names it does not
  interpret, refused as definitions while meaning nothing. A refusal must state a reason true of the
  program, and *a definition would capture them in its module* captures nothing.
- **Refuse a program definition named like an operation the analysis reads** (`lt`, `eq`, …): a list
  of spellings, not a law. The names are the analysis's vocabulary, not the language's, and the next
  `isOp` added would widen the list without anyone noticing.
- **Make `isOp` consult the target, a name an operation only if `tgt.Prims` declares it**: right in
  principle, but `isOp` has about eighty callers, many without the target at hand (`linear.go`'s
  obligations). The fresh symbol is decided once, where the residual is handed over, and every caller
  is then right by construction.
- **Rename kept functions in the emitted code** (`@#call:lt`): it would change every kept function's
  printed name for a property only the analysis needs.
- **The renamed call opaque, its contract dropped** (the first build): measured, not sound in the
  other direction. Two windows programs, `crc32` and `roundtrip`, lost the facts their kept
  functions' contracts proved and fell back to inlining every definition; `roundtrip` then met the
  step limit. A fresh symbol keeps its own contract, and loses only what its spelling suggested.

## Consequences

- The book's §3.10 names Church's connectives `not`, `and`, `or` and `xor`, and chapter 5's
  example writes them out under their own names, `and(p, or(q, not(p)))`, the same term as
  `p && (q || !p)`.
- `booleans.md` §4.2's reader forms are marked as the s-expression notation's; the inventory's row says
  `and` is the IR's bitwise operation, J's `&`, and `or`, `not` no names.
- A program's `big_of` beside Go's primitive `big-of` is still refused, by §3.7's rule that the
  target's own beats a definition. Its message, *target go returns Int, but its header declares
  Int*, shows two different sets under one name, and is owed. **Closed by ADR 0161**: the message
  hid a wrong answer, and §3.7's rule does not apply to a representation operator.
