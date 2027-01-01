# An array inside a C struct may hold any C type

*2027-01-01. Left by the Direct2D declarations ([d2d](d2d-2027-01-01.md)) and by DXGI's ([dxgi](dxgi-2027-01-01.md)).*

```oro
set Grid = record { k ∈ -128..127, m ∈ Array(num.F32), s ∈ Array(-2^15..2^15-1), at ∈ Array(V2) }
repr Grid c(k, m[6], s[3], at[2])
```

ADR 0136 item 3 was built for bytes: `m[260]` was 260 of them, aligned 1. **An inline array is the table a pointer field gives, lying in the struct itself**, so it differs from that one in where it lies and in nothing else: N elements of the C type side by side, aligned as one is, a record's numbers in C's order ([fieldtable](fieldtable-2027-01-01.md)). The layout says how many bytes that is (`LeafLayout.Bytes`), and the writing and the reading back both take it from there.

## What failed first

Giving C such a struct worked at once. Reading one back did not, and each fault was a place where a struct's table was asked for by its record and not by what holds it:

1. a whole number written for a `float` in the table was taken for the host's integer: the sets of a struct's fields were not looked at where the struct is given by `&p`;
2. a table of records read back was typed a table of records in the IR, where every table of records is one column of numbers. Four passes asked that question, each of the struct's declaration. They ask one function now (`Target.StoredLeaves`), which answers as it does for a table given by itself;
3. its entries had lost that they are C's floats, so none could be given to a function that takes one.

The last mattered to no test but the one that reads back: a table of two whole numbers a record, `Pair at[2]`, is in the test for the width, which a pass chooses by the values where no type says it.

## The Windows declarations

The reader of the SDK's headers leaves a struct out where it cannot say it. It said two more:
- **a `FLOAT x[n]`** is that table (`D3D11_SAMPLER_DESC.BorderColor`, the 1,025 points of `DXGI_GAMMA_CONTROL_CAPABILITIES`);
- **a union that says the same numbers several ways** is its first way. `D2D_MATRIX_3X2_F` names its six floats `m11 … dy`, then `_11 … _32`, then `m[3][2]`; a union of whole numbers was read so already, and floats were left out of that rule.

So Direct2D turns, moves and scales what it draws (`SetTransform`), and makes and inverts its matrices, and Direct3D 11 makes a sampler. Two records held a matrix as 24 bytes and hold it by its names now (`D2D1_BRUSH_PROPERTIES`, `D2D1_LAYER_PARAMETERS`).

## Paid and bought

| | |
|---|---|
| bought | arrays of any C type and of records inside a struct, both ways, on both Windows triples; eleven Windows functions more, 8,399 in all |
| wrong answers | none: what is new was refused before |
| refusals changed | the sentence of a struct left out names the element that is not held |
| emitted text | none of the corpus by the array; see the batch's accept |
| compiler | about 90 lines, one question asked in one place for four |
| tests | `TestAnInlineArrayIsOfAnyCType` (two faults: the bytes of the array, and its type as held), `TestDirect2DsMatricesAreTheirNumbers`, Windows' own functions asked |
| not built | an array of arrays, `m[3][2]` (a struct with one and no other way to say it is left out: `MAGCOLOREFFECT`); an array of addresses or handles; an array of a width that differs between the two Windows |
