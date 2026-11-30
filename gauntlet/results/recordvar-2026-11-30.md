# A stored record and its program's variables: 2026-11-30

A wrong answer (the book's finding 191), on every target, since records were built
([records](records-2026-11-17.md), data.md §4.7). Ahead of everything; found because TinyRetroPad's find read the text of the wrong window.

    fn k(a) { x = io.print_int(a + 1); a * 100 + x }
    export fn main() {
        var ps := array { record { p : 1, q : 2 }, record { p : 3, q : 4 } }
        x = io.print_int(7)
        n = k(x)
        ps[1] := record { p : n, q : 5 }
        ignore(io.print_int(ps[1].p))        // 808; it is 708
    }

## 1. The cause

Reduction never opens a λ's body, so a binder's name is a hint and two may share one (core/hygiene.go). A residual's consumers do open it,
by the hints, so a residual is made hygienic first, which is where `Normalize` ended. **The pass that places a stored record is a consumer, and
it ran before.** `k`'s x is bound under the caller's x and reads it through `a`; the pass opened both as `x`, and closed them as one.

It runs only on a residual that still holds a record's form, so on a program that stores a record as data, or reads one through a
λ. Its own tests store records and have no two binders of one name, the outer read under the inner, which needs a definition of the
program's applied to a variable of the same name.

## 2. The fix

The residual is made hygienic before the pass. `hygienic` renames the binders that violate it and no others, and is idempotent.

**The class.** A context keyed by a name is captured by the name alone (CLAUDE.md's lessons), the sixth of it: each was a walk that opened a
body outside the invariant. The invariant is stated on the residual, so whatever opens a term between reduction and that statement is
outside it. Read again: `staged` and `residualTags` open nothing; the recount and `hoistObligations` work on closed bodies.

## 3. Faults

`core.PlantRecordsUnhygienic`: the program above prints 808 on both targets it is run on (`cmd/build/recordvar_test.go`).

## Paid and bought

| | |
|---|---|
| bought | a wrong answer gone |
| emitted text | none of the corpus's |
| compile time | one pass over a residual that holds a record |
| compiler | 8 lines |
