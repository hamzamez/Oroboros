# What a table for C is refused for, said with what to write, 2026-12-31

Four findings of the book's §27.5 (418 to 421), each a table given to C to read or to fill, each with a program in `docs/book/README.md`.

| program | was told | now |
|---|---|---|
| `var m := array { 0.0 : _ ∈ 0..5 }` given to be filled | *the claim ∈ buffer(F64): a value is Array(llvm.float), but Array(F64) is required here* | built |
| `double.decimal(m[1])` after C filled `m` | *`d2d.rotation(…)[1]` is llvm.float, but F64 is required*, then *IR_P does not verify: W5 …* | once: *`m[1]` is the host's llvm.float, which may be NaN …: `num.of_double` of the entry, or `num.numbers` of the whole table* |
| `d2d.invertible(array { 0.1, 0, … })` | *round it, round(F64, 0.1)*, with no line, and that is refused in turn | its line, and *or `round(num.F32, 0.1)` in a table given where the host reads llvm.float* |
| a `var` of whole numbers given for floats | *m is Array(Int), but Array(llvm.float) is required* | the same, and *a table of them as the host's floats is `array { round(num.F32, m[i]) : i ∈ 0..len(m) - 1 }`* |

## What each was

1. **A table's making is no claim of the program's.** D writes `ascribe("buffer f64", x)` around a table made of `0.0`: it says what the zeros are, and types the table. It was then held to it after the host's writes had
   joined the storage to the host's set ([ctables](ctables-2026-12-31.md)). It types the table still, and is not asked again; that what the *program* stores is of numbers is asked apart (`OwesElement`).
   Left out altogether, as first tried, the table had no type and was one of integers where it was compared with `2`.
2. **A table a call wrote is the table it was**, and is named so. The name of a call's answer is the call, and a statement's answer is its written argument's next version.
3. **What the verifier finds past a refusal is no refusal.** The others of a program's refusals are found by a second evaluation, which goes on without what was refused; what that makes is no program, and is not to be verified aloud.
4. An advice is asked of what the function does with the value: a tenth is told of `num.F32` only where a call there reads 4-byte floats, and a table of integers is told how to be made of floats where the host reads it, and
   how to be read where the host writes it.

Each is in a test with its fault, which also takes the program as the advice says to write it (`cmd/build/ctablesaid_test.go`): a refusal's advice that is refused in turn is what finding 420 was.

## Paid and bought

| | |
|---|---|
| bought | one program built that was refused; three refusals that say what to write |
| compile time, run time, proofs, emitted text | none: 488 examples give the text they gave on four targets |
| compiler | about 90 lines, six faults |
| language | nothing |
| rule made less general | the claim of `0.0`'s making is not asked of a table the host writes |
