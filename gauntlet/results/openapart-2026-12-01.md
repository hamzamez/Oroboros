# A rule's binders are named apart: 2026-12-01

A wrong answer, ahead of everything (the book's finding 200), on every target and since records were built (2026-11-17):

    s = {
        p = record { x : (n * 7 + 1) mod 11, y : 1 }
        p = record { x : (p.x * p.x + 3) mod 13, y : p.x * p.x }
        if n > 4 { record { x : p.x * p.x, y : p.y } } else { record { x : p.y, y : p.x * p.x } }
    }

With n = 0 the block is (1, 16), and `s.x * s.x * 1000 + s.y * s.y + s.y` is 1272. The program printed 256272: `p.y`, the first version's
x squared, was the second's.

## 1. What it is

A term is nameless: a bound variable is an index (de Bruijn 1972), a binder's name a hint. A rule that rewrites under a binder opens it with a name
and closes it again, and McBride and McKinna's condition (2004, "I am not a number — I am a free variable") is that **the name is not free in what is
opened**: close(x, open(x, t)) = t iff x ∉ fv(t). `openNamed` opened by the hint, and its comment said Fn "closes it back to itself". Two binders of one
hint, the outer read under the inner, are opened as one name, and the inner's closing takes the outer's reads. The rules that did so are the one
that takes a conditional of records apart at each tail (`tuplifyTails`) and the one that makes a loop over a record a loop over its fields (`curryLoop`).

The same condition is asked of a binder a rule writes: a record's field is `p#x`, and the next version's is too.

## 2. The law, and each place

`apartFrom(hints, t̄)`: each binder is its hint where no t mentions it free, and is spelled apart where one does. Every rule of the reducer that
opens a binder by a name was read:

| place | before | |
|---|---|---|
| `tuplifyTails`, `curryLoop`'s `again`s | the hint | the wrong answer |
| a loop's and a β's record parameter, its fields and the others (`curryLoop`, `curryRecordArgs`) | the hint | a free name of that spelling would be captured |
| a let of a record, and of a product taken apart (`reduceLet`, `takeApart`) | `p#x`, each field's let over the next's value | `record { x : e, y : r.x }` captured, under an outer `r#x` that is free |
| a let of a let (`reduceLet`) | `p#a` | as above |
| a let in operator position | the hint, or `#c` where an argument mentions it | its own body was not asked |
| the n-ary let's, the tuple's | fresh names | right |

The first is reached by programs; the others are asked of hand-built terms, each wrong under its fault: no program was found that leaves the name free there.

## 3. What found it

Random programs written twice, in J and in Python, the compiled one's answers compared with Python's, on loops that carry a record
(loopcarry-2026-12-01, a step not yet committed). A fault there, of the same law, gave a wrong answer; asking where else the law was not kept gave this one.
Until then random programs were compared with the older compiler's answers, which says nothing of a program it refuses, and it refused two in three.

## 4. Faults

`core.PlantOpenedByHint` (`TestARecordsFieldsAreNamedApart`, four targets: 256272 where 1272; and a let in operator position),
`core.PlantFieldCaptured` (`TestARulesBindersAreNamedApart`).

## Paid and bought

| | |
|---|---|
| bought | a wrong answer fixed |
| emitted text | the corpus's unchanged, byte for byte |
| proofs, refusals | unchanged |
| compile time | 1.05× the table, noted beside the sweep's own load |
| compiler | about 70 lines |
| owed | the random programs as a step of the check |
