# A list of C strings at a constant is a constant (2026-12-08)

[assessment-2026-12-07](../../docs/assessment-2026-12-07.md) item 5, the last of the book's finding 313 (subjects-2026-12-08
left it open): chapter 21's refusal of an empty filter description said `` lpstrFilter requires `…` != "", which does not
follow ``, where the old compiler had said the part, the literal table and why.

## The algebra

A list of C strings is the prefix code's concatenation (ADR 0163), E(s₁, …, sₙ) = s₁·0 ⋯ sₙ·0, a homomorphism of the free
monoid Σ\* (each part's image s·0, concatenation preserved). A homomorphism applied to a constant is a constant: where the
list is a literal table whose every entry is a literal string, E of it is the literal string, written while compiling, and
each part's claim, nulfree(s) ∧ s ≠ "" (ADR 0163's ker ν ∩ λ⁻¹(true)), is a claim on a known string, decided on its entry:
an empty description is **false**, not undecided, and the refusal names it by its index and shows its entry,

    lpstrFilter requires lpstrFilter[0][0] != "", which is false: lpstrFilter[0] is ("", "*.*")

as ADR 0163 had it ("decided as ν is, a read of a literal table by its entries"), and the old compiler did. Where an entry is
known only at run time, E is its term, the loop over the table, and each part's claim is owed in it; that claim is the
compiler's, about a value the program never named, so it is said as the program would write the part, `pFrom[i] != ""`,
`lpstrFilter[i][0] != ""` (`core.SaidClaim`: the claim's `of` and its text, where the evaluator's `what` could only show the
loop's fresh value as `…`).

## What was built

- **`eval.cstringsAt`** (`eval/structs.go`): a graph of literal strings, or of tuples of them, encoded to the literal
  s₁·0 ⋯ sₙ·0, each part decided; any entry not a literal and the loop's term is staged as before.
- **`core.SaidClaim`**: the loop's claims carry their text, `lpstrFilter` and `lpstrFilter[i][0] != ""`; `eval.where` says a
  claim so carried by its text.
- **`showVal` of a tuple** as J writes it, `("", "*.*")`, where each component is said.

## Witnesses and planted faults

- `cmd/gen/cstringlist_test.go`, **TestAListOfCStringsAtAConstantIsAConstant**: a filter's empty second description refused as
  false, by its index and entry; under **`eval.PlantCStringListUnfolded`** (the constant by the loop again) it is "does not
  follow". A run-time list's empty part said `pFrom[i] != ""`; under **`core.PlantPartUnsaid`** the part is unsaid again.
- `cmd/build/cstrings_test.go`: the existing runs (SHFileOperationA deleting two files, GetOpenFileNameA's filter of two
  pairs, the NUL dropped, a part holding a NUL) now run the constant; a new run on both triples takes the loop, the list's
  second part chosen by a host's answer, and deletes the files it names. The fold keeps `core.PlantCStringNulDropped` and
  `core.PlantCStringPartUnclaimed`, so both faults are still seen.

## Paid and bought

- **Code size**: TinyRetroPad's filter is a constant now, not a loop at each dialog: `trp.exe` 33,280 → **30,208** bytes on
  windows (its `.ll` 597 lines removed, 390 added), `gauntlet/check/evalsize.txt` lowered to it; the corpus's IR 346,911 →
  346,794 operations.
- **Emitted text**: one file, `examples/trp/trp.oro` on windows (accepted); no other program has a list of C strings.
- **Run time**: the encoding's loop and its allocations gone where the list is a literal; not measured (a dialog's open).
- **Compile time**: noted 0.55× the baseline over the sweep, not judged (the machine in use, its memory budget 6–7 GB).
- **Proofs**: no count moved, 5,470 of 5,472 operations and 1,186 of 1,265 loops. **Refusals**: chapter 21's message, now
  "false" with its entry; none gained or lost.
- **Compiler lines**: 102 added and 7 removed in `core` and `eval`; the tests, 66.
- **Language**: none; chapter 21's prose says what is decided while compiling and what at run time.
- **Made less general**: nothing; a list with a run-time entry is staged as before.

## Not built

- A table with some literal entries and some run-time ones is the loop whole; the literal prefix could be folded and the rest
  looped, a measurement's question if a program has one.
- The loop materializes its table at each read when an entry is a run-time value (`array store` inside the loop body): the
  owed "a literal with a run-time element built again at each read" (viagen-2026-12-06), unchanged here.
