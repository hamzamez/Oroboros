# An export answers its places

*2027-01-02. [ADR 0335](../../docs/decisions/0335-an-export-answers-its-places.md).*

```oro
export fn Bump(n ∈ 0..9 inout) () { if n < 9 { n := n + 1 } }
```
```go
func IoBump(v0 int) int {
	if v0 < 9 {
		return (v0 + 1)
	}
	return v0
}
```

The value was answered already, and declared as the place, `cell(0..9)`. It is declared now by what is in it, each part of a record one.

Two older faults of the same lines, both refusals of right programs: a record lent by a function that answers something too (`declares 1 result(s) and does not produce them: the body yields 3`), and a table lent after a record, whose set was read off the record's second field.

## Checked

`TestAnExportAnswersItsPlaces`, six headers on Go; `PlantEntryPlaceUndeclared` seen on two.

## Paid and bought

| | |
|---|---|
| bought | an exported function may be lent an integer, a truth value or a text |
| compiler | about 15 lines |
| rules made less general | none |
| compile time | none to measure: an entry point's header is read once more |
