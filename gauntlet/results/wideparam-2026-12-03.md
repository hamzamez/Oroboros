# A Windows export's integers are C's: a parameter past both words refused by its reason (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 1, found while witnessing the levels' theorem
(rowsonce-2026-12-03, 5d). Finding 113 (docs/book/README.md) and ADR 0147 item 4 decide that an entry point of a target with no
integer of any size at its boundary refuses a parameter its callers cannot pass. Before this step, only an unbounded `Int` was
refused saying so.

## The algebra

An entry point of windows or windows32 is called from C. Its integer parameters are C's integers, and here those are the two
words: S = int64_t, and U = uint64_t, which the target reads its word unsigned as. A parameter's set at the boundary is its
declared range met with its `where`'s constant bounds (EntryBounds, the bounds EntrySig already read, with the closure of the
differences between parameters). Such a set has a C type iff it lies inside S or inside U.

So the rule is one inclusion, decided before any pass meets the parameter:
- `Nat` and `0..2^100` lie in neither word;
- `-2^63..2^63` lies one past S;
- `-1..2^64-1` straddles both, inside S ∪ U but in no one of them, so no C type holds it either;
- a table's elements are the same question, position by position (ADR 0189).

`Nat where p <= 100` lies in S and is passed as a word. On Go, the JVM and the browser, the parameter is the host's integer of
any size, and nothing changes.

## What was built

- **`ir.entryIntegersAreC`**: the inclusion, with a refusal that names the parameter, its set, the target and C's two types, and
  says how to fix it ("give it a range inside one of them, or bound it by its `where`").
- **Where it runs**: first in `EntryHeader`, which `Entry` and the evaluator's compile both call, and first in `CheckClaim`,
  because an export's result claim is lowered before its entry is.
- **`emit.EntryBounds`**: the `where`'s bounds, factored out of `EntrySig` so both read one computation.
- **The test**, `TestAWindowsExportsIntegersAreCs`, on windows and windows32:
  - refused, each by its reason: six programs, the three that met it and `-2^63..2^63`, `-1..2^64-1` and `Array(0..2^100)`;
  - compiled: three, in U, in S, and bounded by a `where`;
  - Go takes `0..2^100`.
- **The planted fault**, `PlantEntryIntegersUnchecked`, lets the parameter through. The passes then refuse it as before,
  without the reason, which the test sees.

## What failed first

- The refusal sat in `EntryHeader` alone, and `export fn meet(p ∈ 0..2^100) (Nat) { p }` was still refused by the type checker:
  its result claim is decided in `CheckClaim`, before the entry, where windows already reads the range as its limbs' table ("the
  body yields Array(Int)"). The rule now runs first in both.
- The name was printed twice where `CheckClaim`'s caller prefixes it. The table case read "the elements … lies".

## Paid and bought

- **Refusals changed**: a program refused before is refused now, by its reason. The texts of the refusals change:
  - before: "a lt of [-inf, +inf] against [0, 18446744073709551615] …", "its header declares result Nat, and the body yields
    Array(Int)", and "int -9223372036854775808 9223372036854775808 is not a table";
  - now: "its parameter p ∈ 0..2^100 lies in no integer type of C, …".
  - No program that compiled is refused. Of the sweep's 359 refused runs, one changed its text, accepted:
    `examples/big/render.oro` on windows, `render(x ∈ 0..2^200)`, which was refused by "int 0 1606…376 is not a table".
- **Emitted text changed**: none.
- **Compile time, run time, code size**: none measured. The check costs one walk over an entry's parameters.
- **Proofs**: 14,488 of 14,540 operations → 14,468 of 14,520, and 2,139 of 2,457 loops → 2,128 of 2,446. A refused program counts
  the entry points decided before its refusal, and render is now refused before any is decided. Its 20 operations and 11 loops,
  all proven, leave both sides, so what is left unproven (52 and 318) is the same. CLAUDE.md, README and the assessment follow.
- **Compiler lines**: `ir/pipeline.go` +45, `ir/limbs.go` +4, `emit/wherebounds.go` ±10 (EntryBounds factored out).
- **The book**: chapter 21 shows the unbounded `Int`'s refusal, unchanged. Its "an export cannot take an integer of any size"
  is now also true of a range past both words, which the book session is told (exchange L26).

## Not built

- A boundary format for integers past the word, a C struct of digits and count, or decimal text. Finding 113 leaves it until a
  library hands such integers to C callers.
