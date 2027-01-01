# 0323 — A table of a C type's elements is C's array of them

Date: 2026-12-31
Status: Accepted, by the algebra: it is what [ADR 0322](0322-a-table-of-cs-floats-is-checked-at-the-door.md) needs. Built on the windows family

## Context

A C function was given a table of bytes and no other. A table of points for raylib's `DrawLineStrip`, or of samples, was written into bytes first, at each call, by the program.

A table on Windows is its length, then its elements one after another, each at the width ρ chose. C's `T a[n]` is n of T one after another, each `sizeof(T)` bytes. **The two are the same bytes exactly where an element is held in `sizeof(T)` bytes, in T's own encoding.** So
nothing is converted; what is owed is that the width is that one.

## Decision

1. **`Array(E)` is a C type where E is one**: an integer set that is a C integer's, `llvm.float`, `llvm.double`. What C is given is the address of the first element, and a part `t[lo:hi]` is the address of its first, with no copy.
2. **A C call asks the width.** ρ's least width of a table's elements is raised to the call's, as a store raises it. A table asked at two widths is refused, naming both calls. The host's narrow set is held as the host holds it: `llvm.float` in 4 bytes.
3. **A table of records is C's array of structs where the struct's fields are all of one C type.** k fields of one type have no padding between or after them, so n structs are k·n of that type, in the order the layout (`repr P c(…)`) gives and not the record's own. The language holds such a table by
   columns ([products.md](../spec/products.md)), so it is laid side by side at the call, one pass, and the copy is given back after a call that keeps nothing.
4. **A table C writes is of what C writes** (ADR 0322 item 3): a table of the program's numbers given there is refused, but where the declaration's `ensure` says that each element after is one that was there, as a sort's does.
   **A table of structs that C writes** (added 2027-01-01, [crows](../../gauntlet/results/crows-2027-01-01.md)) is item 3 twice: a `var` lent `inout` is laid side by side, the copy is lent, and each column takes back what the copy holds after. With σ the laying out and π its inverse, the program's
   call is π ∘ f ∘ σ, and since π ∘ σ = id what C leaves as it was is as it was. What is read back is of the field's declared set, as of every table C writes. And **what the program itself stores** in a table held as C's floats must be proven one of them, store by store.
5. **A table of whole numbers given where C wants floats is the table followed by their inclusion**, t ↦ ι ∘ t, as one whole number given there is its double. A table written entry by entry or by a rule is a function still, and ι is applied to its values, a record's fields each; the program's own reads of
   it are of whole numbers. A table the program has made already (`alloc`, a buffer) is storage and not a function, and is refused: another table would have to be made, and the program says so.

## Why not

- **Side by side from the table's birth**, wherever some call gives it to C: no copy. It is a second representation for every operation on a table of records. Measured, the copy of 1,000 points is about a quarter of a microsecond, under what C spends reading them. It waits for a program where the
  copy is seen.
- **A struct of several C types**: its fields stand apart with padding between them, at widths of their own, which no table of one element type holds. A table of bytes and the layout's `pack` say it today. It is refused, saying so.
- **A table of records that C writes**, refused at first because no program needed it: raylib's wall 57 does, and it is built (item 4).
- **Converting a table of integers already made**, at the call: that is an allocation the program did not write. `array { round(num.F32, t[i]) : i ∈ … }` says it.
- **Converting at every call**, whatever the width: hidden allocation, which the constraints forbid, for a table that is right as it stands.

## Consequences

- A declaration over bytes with a length in bytes (`Polyline` of `POINT`s) can say `Array(POINT)`.
- Two calls that ask two widths of one table are refused where a program could be given two tables. The message says how to make the second.
