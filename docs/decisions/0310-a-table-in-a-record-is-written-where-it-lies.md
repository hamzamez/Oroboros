# 0310 — A table in a record is written where it lies

Date: 2026-12-29
Status: Accepted (hamza agreed to it as part of the library's design, [ADR 0297](0297-the-librarys-design.md), "a part of a record lent and written")
Amends: [ADR 0199](0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md)'s "Why not", "an index of elements written in place: no program has asked"

## Context

A list is a table and how much of it is used. Kept apart they are two arguments of every function on lists, `push(t, n, x)`, and a caller may give the count of another. Kept in one record, `l.t[i] := v` was refused, `l := l with { t : … }` copied the table at each write, and
`put(l.t, i, v)`, which was taken, copied it at each round of a loop.

A record is a function on its labels and a table one on its positions, so a record that holds a table is a function on pairs (l, i), and to write one of them is McCarthy's store at a compound selector (McCarthy and Painter 1967). As lenses: the one onto `l.t` composed with the one onto position i
is a lens again (Foster et al. 2007), so the write means what the two mean:

    p.t[i] := v     is     p := p with { t : p.t with position i now v }

## Decision

1. **`p.t[i] := v` is a write**, through as many records as there are, in a block's own cell and in one that is lent, beside other places in one assignment, and it is made where the table lies. `p.t` is lent as a whole `var` is.
2. **What its scope writes by element, a `var` holds in a buffer from its first value**, a table or any part of a record. The scope's text says which parts, a function's through the places it is lent. So nothing is copied at a write, on whatever way it lies.
3. **A `var` of a `var` is its own.** `var b := a` copies the buffers that `a` still has where `a` is named again, and takes them where it is not. It was refused at the first store into either, against [local.md](../spec/local.md) §1.

## Why not

- **`b[i].t[j] := v`**, a table within a table's element. A table's elements are values and may be shared by many: `array { r : _ ∈ 0..9 }` holds one r ten times. A place in one of them would be a place in all. The element is written whole.
- **The copy made at the first write**, as it was: where the write is on one way of an `if`, the ways join as a value and the next write copies again, in a loop at every round: n stores cost n².
- **Copy at the join instead, on the ways that did not write.** It is the same copy, later, made once for each choice.
- **`c = a` a copy too**, for a name. A name is no second thing that changes. A read of it after a store stays refused, and says `alloc`: a copy nobody asked for is not made silently (chapter 15).

## Consequences

- A record of the library's that holds a table can be lent, so `push(l, x)` may stand where `push(t, n, x)` does. Whether the library's functions change is the library's to say.
- A window's state is static storage, and there `s.path[i] := v` is taken, and writes the table whole.
- Built: [recordtable](../../gauntlet/results/recordtable-2026-12-29.md).
