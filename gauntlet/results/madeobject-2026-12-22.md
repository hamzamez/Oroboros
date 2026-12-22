# An object named by what made it was read as it had been: 2026-12-22

Found by the worker declaring `flag`, as the rest of Go's library was declared in parallel. **A wrong answer, in main too.**

    c = flag.CommandLine()
    if FlagSet.NArg(c) == 0 { ignore(FlagSet.Parse(c, gos.Args())); zero(FlagSet.NArg(c)) }

`zero` claims its argument is 0. The program compiled and printed 4.

## The cause

A pure call of an object is of the object as it is ([ADR 0256](../../docs/decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)), so the logic names an object with its state: its value, and the last statement that may have changed it. It did so where
the object's name was its value's number. A value the logic can name by what made it, so that two made alike are equal, was named that way first, and the state was left off: a pure call (`flag.CommandLine()`, `look(s, 3)`), a table's element (`t[0]`), a cell's read.
Two reads of it, before and after what filled it, were then one.

**The rule is on the name** (`ir/prove.go`'s `valueName`): however a value is named, if it is an object its state follows. What never changes is still said by a `spec`, which is given the name alone.

## The test

`TestAnObjectNamedByWhatMadeItHasItsState`: the call of nothing, the same call written again, a call of the object that is filled, and a table's element, each refused; and two right programs, accepted. `PlantMadeObjectTimeless` accepts the four again.

## Paid and bought

- **Refusals changed**: the false proofs above. No program of the corpus rested on one: 8,098 of 8,100 operations and 1,644 of 1,678 loops, as before.
- **Emitted text**: none changed. **Language**: none. **Compiler**: about ten lines. **Compile time**: not measured.
- `-witnesses` is owed: it runs with the library's merge.
