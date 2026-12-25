# 0256 — A pure call of an object is of the object as it is

Date: 2026-12-20
Status: Accepted, **two lines of its "Why not" reversed by [0294](0294-a-thing-that-changes-has-a-name-for-each-state.md)** (2026-12-25), **item 3 reversed by [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md)** (2026-12-21) (hamza, 2026-12-19: "go ahead with the plan, follow the algebra", a wrong answer found being ahead of it). Builds on [0010](0010-effects-as-structural-rules.md)'s purity bit and
[0200](0200-what-a-callback-is-lent-is-a-fact-only-its-host-gives.md)'s `spec`. Built with [printermoves-2026-12-20](../../gauntlet/results/printermoves-2026-12-20.md).

## Context

A host's operation is declared `pure` where it is a function of its arguments and does nothing else. JavaScript's `Set.has(s, n)` does nothing, and is declared so, as are Go's `fmt.Sprint(x)` and `Index.Lookup`. Its argument is an object, and what a program holds of an object is its identity,
which stays the same while a call that is not pure changes what the object holds. So the compiler, which knew an argument by its name, took `has(s, n)` before `add(s, n)` and `has(s, n)` after it for one value: a printer wrote the first where it was used, after the `add`,
and the logic proved the two equal.

## Decision

1. **`pure` says a call does nothing. What it is a function of is its arguments as they are where it stands**: a number, a text and a table are values; a host's object is its state there.
2. **No pass moves a pure call of an object past a call that is not pure.** A printer that writes a value at its use asks it, as it asks it of a buffer's read.
3. **The logic names an object with its epoch**, the last statement before the point that may have changed an object (`ir/epoch.go`). Every call that is not pure begins one, for every object.
4. **What never changes of an object is said by a `spec`** (ADR 0200), which is given the name alone: gif's `frames(g)`, a cipher mode's `modes(m)`.

## Why not

- **Declare such operations not pure**: 382 of Go's are methods of a host's type, most of objects nothing changes (`time.Time`, `netip.Addr`, `Rectangle`). They would each be kept though nothing reads them, refused in a claim and a pure callback, and end every window (ADR 0191). And `Sprint` is pure of a number.
- **A mark on a type that its objects change, or that they do not**: the declarer's word again where a wrong one is a wrong answer. Forgotten, what is built refuses a proof or binds a variable.
- **Ask which calls change which objects**: an object reaches another through the host (a wrapper, a closure), as the windows' owners do; W18 follows them for one table, and gave up at the first that is handed on. Nothing measured asks for more: no program of the corpus, the book or the
  acceptance set lost a proof.
- **The epoch on the IR, an object a value for each state**, as a buffer is: it is the right shape, and what [carried-research](../carried-research.md) asks, and it is every pass's change. This is the logic's and the printers'.

## Consequences

- A claim of an object's reading is lost at the next call that is not pure, `fmt.Println` included. A `spec` in the declaration keeps it where the host's source says it is so.
- An object handed to a pure call in a program's own table, `array { s }`, is an object still.
- Equality of two objects' identities (`go.==`, `js.===`) is a pure operation of them like any other, and is asked again after a change though it cannot have changed.
