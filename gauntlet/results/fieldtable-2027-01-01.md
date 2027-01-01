# A table in a record given to C is C's array

*2027-01-01. Found by the Direct3D 11 declarations ([d3d11](d3d11-2027-01-01.md)), at `D3D11_SUBRESOURCE_DATA.pSysMem`: a wrong answer.*

```c
typedef struct { const float *p; int n; } Floats;
```

Given `record { p : array { 1.5, 2.5, 3.5 }, n : 3 }`, C read the table's length where its first number belongs. [ADR 0323](../../docs/decisions/0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md) made every table of a C type's elements C's array at an argument. A field asked the older question, whether the elements are bytes, and where they were not it held the address of the table and not of its first element. Nothing refused it.

**The law is one**: what C is given for a table is the address of its first element, in C's order, wherever the address is put. Reading the two places side by side, a field differed in three things, and has all three now:

| | at an argument | at a field, before |
|---|---|---|
| where the elements begin | past the length | past it for bytes alone |
| a table of records | each record in the order of C's struct | in the order of the record's labels |
| whole numbers given for floats | each its float | as they were |

The second was hidden by the first, and a test of the first alone would have let it through: `repr V2 c(y, x)` answered 2015 for 1520.

A table of records in a struct that C may **write** is refused, and says that the table can be given by itself. Reading it back is not built; no declaration asks for it.

Checked: `TestATableInARecordIsCsArray`, a C library that reads floats, doubles, whole numbers of two widths, a struct within a struct and a table of records, and writes one table, on both triples. Planted: the address at the length; the records as held.

## Paid and bought

| | |
|---|---|
| bought | a wrong answer less; a struct of C's may hold a table of any C type |
| compiler | +45 −4 lines |
| emitted text | of the corpus, none (`check -only emission,ir` says it at the merge) |
| compile time, run time | none measured; a table of records is copied side by side once, as at an argument |
| refusals | one more: a table of records without a layout, or in a struct C writes |
