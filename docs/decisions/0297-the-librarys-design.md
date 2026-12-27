# 0297 — The standard library: algebras first, containers as cells under a header, the world in our own words

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26)

## Context

hamza, 2026-12-25, asked for a design of the standard library, algebraic and composable, from the lessons of Erlang, .NET, the STL, Python, Go and flexible programming. Two sessions researched it apart and compared; both designs and the programs they ran are in the exchange folder (`std-compiler.md`, `std-book.md`, `std-compare.md` §4). The library so far was grown by programs one module at a time, and nothing said what a module is.

## Decision

**A module is an algebra before it is a list of functions**: it says its set, its operations, their laws and what it is closed under; the laws are run by its tests, and proven where the logic can.

**Three tiers.**

1. *The algebras*, one answer on every target: order; monoid and fold; the path algebra; codec; relation; numbers.
2. *The machines*, the same with a state: containers, grammars, Datalog, servers, Prolog.
3. *The world*: files, folders, the console, clocks, the network. **Our signature with our laws, each host a model of it**, never the intersection of what hosts offer. An operation is in one of three cases, and its declaration says which: its law holds on every host; it holds on a domain, which is its `where`; or there is no law we can keep, and the answer is the host's and said to be. A host that cannot do the thing has no model, and a program needing it is refused there by name. Each host's own library stays beside it, whole.

**What follows for a module.**

- A step of a fold is a function, and a fold runs its stages in one loop: `mapping`, `keeping`, two folds in one pass. There is no iterator and nothing lazy.
- The program names its monoid. None is found from a type (ADR 0235: no overloading).
- An algorithm on a table speaks of positions, under `sort.places`' convention of an order, so a table is read where it lies.
- A container is a set of functions with headers that are lent its cells `inout`; a record of functions over a scope's own cells stands above them for a program with one container.
- A codec is a pair with its law, and where a half fails the module says which.
- A failure is a value of a sum, and nothing is printed or read behind the caller.
- A module enters `lib/next/` with the program that needed it, its laws under test with a planted fault, and its time against the same algorithm by hand; it leaves `next` when a second program used it unchanged.

**The order**: folds, orders and statistics; algorithms on positions; codecs and formatting; grammars; relations, Datalog and the path algebra; containers; servers; then Prolog, matrices and units as programs ask.

## Why not

- **The STL's iterators.** They join n containers to m algorithms, and an invalid one is undefined behaviour. A rule and a fold join them with nothing that can dangle. The STL's method is kept: an algorithm says the least its argument must do.
- **LINQ's or Python's lazy sequences.** A closure and an object a step, for what staging does at no cost.
- **A tier 3 that is what the hosts share.** It was both researches' first answer. hamza: "nothing prevents us from designing our interface to fit our language, and lowers to the best implementation the host can provide". What hosts share is small and moves when a target is added.
- **Emulating what a host lacks**, a file system in a page. The program would run and mean something else.
- **Functions named for their algorithm** (`quicksort`). A name says what is computed; the algorithm is chosen, by proof where there are several.

## Consequences

**`files.read` and `files.write` are what is taught, and `os.ReadFile` and `os.WriteFile` stay as they are, "for now"** (hamza, 2026-12-26). **"For now" ends when the plain JVM is archived**, which has no `files` (hamza, 2026-12-26, the audit's row 1): `os.ReadFile`, `os.WriteFile`, `os.Getenv` and `os.OsError` go, `files` and `console.variable` replace them and `os` keeps `Args`.

**`io.print_line` answers `()`** (hamza, 2026-12-26, the audit's row 18), and `io.print` and `io.print_int` with it (hamza, 2026-12-27), and what a module asks of a way to combine two things is `algebra`'s (row 12). **`text` is one module**, the notation of a text as written and the functions on texts, when the library leaves `next`: tried on Go and Windows, a file with `use text (text)` has both.

The library asks the language, by dependence, for: a definition decided once; a record of functions with laws, as a set; a part of a record lent and written; a set as a parameter of a header; several bodies chosen by proof, only where the `ensure` has one solution or the bodies are proven equal, a claim never changing an answer (ADR 0049); regular sets of strings. Until then a law is a test's.
