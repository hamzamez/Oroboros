# A literal a call writes is its own: a wrong answer, fixed, 2026-12-21

Found by the book's session (finding 341), probing for a chapter on memory hamza asked for, on Go, at main's 4ce93894:

```oro
ignore(silent.fill(utf8_encode("...."), "abcd"))   // a host that may write its table: not pure, no claim, `copy(${b}, ${s})`
t = utf8_encode("....")
io.print_int(t[i])                                  // i = 0 at run
```

printed 97 where the language says 46.

## The cause

The program is the language's. A table made where it stands is the call's own (unwritten-2026-11-29), so it may be given to a call
that writes it, and `shared` lets it pass where it refuses a table another name has. But a table of integer constants is static data
(consttables-research): the program's one copy, named by its integers, read where it is read and never made. The call was given that
copy, `copy(v20, "abcd")` on Go's global, and the next literal of the same integers read it written. Sharing a constant is sound
only where nothing writes it.

## The fix

Where a table made where it stands, a literal of constants, is given at a parameter the call may write, it is made for the call: an
`OArray` of its elements at the call, never the static copy (`ownTable`, `eval/kinds.go`). A table only read keeps its static data.
`PlantWrittenLiteralShared`, `TestALiteralACallWritesIsItsOwn` (2 s): the text's bytes, a graph, a mixed pair and a rule each print
46, and with the fault 97.

The other place a constant table becomes static data, a loop run at compile time (`ir/closed.go`), makes a global only of a result
every reader freezes, and a frozen table at a writer is refused (`shared`), so it cannot meet this.

## Paid and bought

- **Compiler**: about 25 lines of `eval/kinds.go`; one planted fault, one test.
- **Emitted text, proofs, refusals**: the corpus byte-identical; no program of it gives a literal to a call that may write it.
- **Run time**: one table made per such call, where a call that writes needs one anyway.
- **Not tried**: the other targets with a host of their own that writes an unclaimed table; Go's is the case found, and the rule is the
  evaluator's, the same for every target.
