# An out cell of a set a constructor makes, 2026-12-23

`out S` is a cell the host writes, a value of S its answer ([local.md §5](../../docs/spec/local.md)). S is a set, and `sql.Null(go.bytestring)` is one, a constructor applied to a
set (ADR 0220 item 4). It was refused, golib-net's wall 5:

> \`go/database/sql\`.Null is not bound — it is not a parameter, not a definition, and not a primitive on this target

**The cause** is a check of names that read what stands in `out` as a term, where a constructor is a function no program calls. It is asked as a set now
(`core/reduce.go`, `scopeSet`): a constructor of the target's may head it, and the sets it is of are asked in turn, so `out sql.Null(Name)` and `out sql.Nul(…)` are still refused.

**Behind it was an older gap**, in main too: what a host wrote in a cell was of no set to the evaluator, where what a call answers is of the set declared. A `time.Time` out of
`json.Unmarshal` given to a function of a `strings.Reader` was refused by the IR's verifier alone, `IR_P does not verify: W5: %3 is go/time.Time and flows into …`. It is known by the cell's set:

> v is the host's \`go/time\`.Time, but \`go/strings\`.Reader is required here, whose values only the host's functions make

**`sql.Null` is declared**, a column of T that may be NULL, and `Null.get(T)` reads it as an `Option(T)`:

```oro
export fn last(db ∈ sql.DB) (go.bytestring) {
    (n, e) = Row.Scan(DB.QueryRow(db, "SELECT MAX(name) FROM migrations"), out sql.Null(go.bytestring))
    ignore(e)
    case Null.get(go.bytestring)(n) { 'some(s) -> s; 'none -> "nothing yet" }
}
```

`TestAnOutCellOfAFormersSet` builds it into a Go program with a driver of its own and reads a column with a value and one with none. Planted: `core.PlantOutTakesNoFormer`,
`eval.PlantOutsSetUnknown`.

## The tests that quoted older words

A run of the compiler's light tests over the batch found four, none of them a fault of the compiler:

- `TestHostHeaderIsTheCallersView` and `TestTheLoadersChecksOfMeaningAreMet` wanted `linear` in a refusal that says `inout` since the word went;
- `TestATablesEntriesAreOfItsElementsKind` wanted the verifier's W5 where the store is refused before it, in the program's words; its fault now shows the verifier is still behind;
- `TestLastFactsCompareEveryField` counts a statement's fields, so that none is added without asking whether the analysis reads it. The new one is `Line`, read by refusals alone.

## Paid and bought

- **Bought**: one wall of golib-net's; three names of Go's (7,381 of 9,134); a wrong kind out of a cell said in the program's words.
- **Paid**: 40 lines of the compiler. Compile time not measured apart: a set read once per `out`, a map entry per cell.
- **Emitted text, proofs**: none expected to change; the batch's check asks it.
- **Not built**: a range as a constructor's argument, `sql.Null(-2^31..2^31-1)`, refused in words (a static parameter takes a set the target names); `NullInt32` is there for it. A set
  whose host spelling is a pointer still has no name for what it points at (`atomic.Pointer[T]`).
