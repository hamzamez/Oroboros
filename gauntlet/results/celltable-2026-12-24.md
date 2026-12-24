# A table in a cell a host writes is the cell's own

2026-12-24. A wrong answer on Go, in main since cells could hold a table, found while asking the neighbours of [closedwritten](closedwritten-2026-12-24.md).

```oro
use go/fmt
use go/strings
use go/encoding/json

export fn main() {
    t = strings.Split("a,b,c", ",")
    var box := t
    ignore(json.Unmarshal(array { 91, 34, 120, 34, 93 }, box))
    fmt.Println(strings.Join(box, ";"), strings.Join(t, ";"))
}
```

It printed `x x;b;c`, and it is `x a;b;c`: nothing wrote `t`.

## Why

A host writes a cell through a reference to a fresh copy of its value ([ADR 0048](../../docs/decisions/0048-a-host-writes-a-cell-through-a-reference.md)). A copy of an integer is the integer. A table's value is its contents and what was copied was the slice, which is where they are; `json.Unmarshal` puts what it reads in the storage it finds. A buffer lent to a host had been given its copy since 2026-12-08; a cell had not.

## Mended

The table is copied before the reference is taken, to its last row, since a host given a table of tables writes the rows it finds (`eval/eval.go`, `wholeCopy`). A table of constants too, which is the program's one copy.

**Beside it**: `var box := array { 1, 2, 3 }` at the same call was a `[]byte` given for an `[]int`, and Go refused the program. A cell's table is held as the host is told, by its element (`ir/final.go`).

**And** an operation of numbers given a host's object, `go.as_int64(7) + 1`, was refused by the IR's verifier, `W5: %1 is go.Int64 and flows into big+'s argument 1`. It is refused where it is written: "in argument 1 of `+`: go.as_int64(7) is the host's go.Int64, and a number is required here: only the host's functions read what the host made".

## Witnesses

`TestACellsTableIsItsOwn`, three programs run, each with its fault (`PlantCellTableShared`, `PlantRowsShared`, `PlantCellTableFree`); `TestAHostsObjectIsNoNumber` (`PlantHostObjectANumber`).

## Paid and bought

- **Bought**: two right answers, a program that builds, two refusals in the program's words.
- **Paid**: a copy of a table each time a cell that holds one is lent. In a loop that decodes into one variable it is a copy a round, where Go written by hand reuses the storage. A copy nobody can tell from the storage, the table read nowhere after, could be left out: owed until a program is slower for it. **Compiler**: 60 lines. **Emitted text**: the merge's check says.
