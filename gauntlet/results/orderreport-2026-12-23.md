# The places an effect touches, and where the order of calls can matter

2026-12-23. [ADR 0269](../../docs/decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md)'s second half, and with it [ADR 0267](../../docs/decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)'s item 6. `oro check examples/net/hits.oro`:

```
hits.oro                   1/1   ops (100.0%)  loops 0/0 terminate
the calls of a function given to `go/net/http`.HandleFunc may overlap and come in any order, and what the program answers may depend on it:
  line 30: hit(n) reads and writes n
  not followed, what a host does outside the program: `go/fmt`.Fprintf
```

## What it is

- **A footprint is two sets of places** (`ir/places.go`), read and written. A place is a cell, a leaf of a static slot, a host's object, or the world, ω. A host's call declared pure reads what it is given; any other reads and writes that and ω, but for what it says it leaves. A table is no place: the IR threads one as versions.
- **Bernstein's condition** (1966) is the law they are for: two actions neither of which writes what the other touches may be done in either order.
- **The report** (`ir/overlap.go`): each call of a function whose calls may overlap is a word of actions, a step being one and each host's call another. Two runs differ by exchanging neighbours of different calls (Mazurkiewicz 1977), so where every two actions of two calls are apart, all runs give one result, and the report says that the calls
  *share nothing that one of them writes*. Where two are not, it names the place, the two and their lines. `main` is one of the calls once the function has been given, and not before.
- **It speaks of what the program shares**, its places and the host's objects two calls hold. What a host's call does outside the program no declaration says, so those calls are listed as not followed, and neither answer is claimed of them.
- **It says *may***: two steps that each add one, their answers unread, leave the same count in either order, which is a proof about the step and not about its places.

## What the places found

A step that only writes, `fn reset(n …inout) () { n := 0 }`, was said to read n. Its place was loaded before it ran, as every step's is, and the load stayed though nothing read it: a slot's load was a call declared impure, so that it keeps its place in the program. By the footprint it writes nothing and always comes back, so unread it goes. Three programs of windows are
shorter for it, `find-win` by 22 lines and `listview-win` and `wndproc-win` by 2, loads alone; LLVM took them out before.

And a check of ADR 0267 read the body of each loop twice, loops in loops 2^d times for a depth of d; it reads it again only where the first reading changed what it knows.

## Tests and faults

`TestTheOrderOfOverlappingCallsIsSaid`: twelve programs, each for what is said and what is not (a place only read, one written before the function is given and one after, two functions with a place each, a logger they share, a pattern). Faults: `ir.PlantStoreIsALoad`, by which a count is shared by nobody, and `ir.PlantLoadIsSeen`. `TestPlacesAreASet` asks the union and
Bernstein's condition of 20,000 random sets against a map's.

## Not built

- The report on a program asked of several targets, `-target=all`, which prints a line a target.
- An object read out of a shared one by a pure call, and written: its writer is listed as not followed, and the object is not named.
- The printers' question whether a pure call of an object may be moved past another call: they still move none, and the places could say which call reaches which object.

## Paid and bought

| | |
|---|---|
| the compiler | 458 lines in, two files; the effect's two bits of cells became the two sets |
| compile time | none: `wc` 245 to 252 ms before and 243 to 247 after, `weblog` with no store 4,423 to 4,491 and 4,436 to 4,498. The report is made by `oro check` alone |
| emitted text | of 388 programs on three targets, three on windows, shorter |
| refusals, proofs | none changed |
| the language | nothing |
