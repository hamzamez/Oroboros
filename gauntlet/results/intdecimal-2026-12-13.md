# An integer's numeral by its path, and five defects it met, 2026-12-13

[ADR 0235](../../docs/decisions/0235-decimal-is-the-integers-own-function-by-its-path.md): `lib/int.oro`, `int.decimal`; `num` and `num/u128` written over it.

## Built

- `int.decimal` is `decimal`, by a path no module can shadow.
- `num.decimal` and `num.sexagesimal` render a number of any size. They stopped at 2⁶³, `num` having its own digit loop since it could not call the language's. `f(100) ÷ 7` at six places and in base 60 is
  Python's.
- `gauntlet/differential/cases/int-decimal.oro`: five laws at 21 integers, on four targets, past the words among them.

## What it met

1. **`decimal(())` compiled and printed 0**, and `decimal("a")`, `decimal(2.5)` were refused in the verifier's words, *W5: %0 is string and flows into*. What `decimal` takes is declared by the
   target's name for ℤ, `big`, and the check of an argument's kind did not know it. So it was of all of `math/big`. `big` is ℤ now, and the fraction's refusal names `num.decimal(x, 2)`
   (`PlantBigNoKind`).
2. **A set of the host's own had no kind either**: `rat.Sign(7)` reached the verifier. Refused at the call: *but `go/math/big`.Rat is required here, whose values only the host's functions make*. The relation asked
   is the verifier's, so nothing it takes is refused; the first form asked another and refused an integer at JavaScript's `Any` (`PlantHostsOwnUnsaid`).
3. **A read of a literal table at a known index was known by the whole table.** `pow10(0)` was in 1..10¹⁸ on windows, where an inlined definition is a block and its argument a value, so n · pow10(0) left the
   words and `num.decimal(n, 0)` became **29,457 lines** of LLVM over big integers. The old `num` had it and hid it, its loop's parameter bounding the product. A read at i ∈ [a, b] is in the hull of
   entries a to b, the exact transfer; 2,124 lines now (`PlantEntryIsTheTables`).

4. **A block in a library file closed into the program, not into the file.** `lib/int.oro` is the first library file with a block, and the reader opened the program's module again at its brace. So **what follows
   a block in a library file was dropped in silence**, and the file's `pub` reached no module, which then hid nothing: a private name was any importer's. It closes into the file now
   (`PlantBlockClosesToRoot`).
5. **A library file with a block, compiled alone**, named its block by its own name, where everyone else names it P/X (ADR 0166), so the file that says `use int/text` was read a second time beside
   itself, and the refusal said it does not define what it defines (`PlantEntryBlocksAbsolute`).

**And one left open**: a text built in a loop, `s = digit ++ s` from `""`, is freed by no one on windows, 160 bytes a number of two digits. It is on main too, and is next.

## A constant's numeral is a constant

`num.decimal(1 ÷ 8, 2)` was the text "0.12" while compiling, by its own digit loop, and over `int.decimal` it became a call for the 0. ℤ's rendering is one text on every target (ADR 0095), so `decimal(42)`
**is** "42", and `examples/num/ybc7289.oro` is byte for byte what it was. Deferred since [ratfold](ratfold-2026-12-08.md) for what it would move: three tests, and ten listings of the book, each shorter
(`fmt.Println("42")`).

A constant past the target's word is left to the code: its printing is what asks for the integers above the word, and the program that returns it too would lose them. `main` returns what it prints
last, and a result no header declares is the word's, so a fold there would refuse chapter 3's `2^70 + decimal(4)`.

## Measured

3,000,000 prices `num.decimal(c ÷ 100, 2)` compared with a text, main against this:

| | main | now |
|---|---|---|
| Go | 1.33 s | **0.41 s** |
| windows | 6.4 s, 2,543 MB | **2.4 s, 486 MB** |

The rest of the memory is the loop's, above.

## Paid and bought

| | |
|---|---|
| language | one library module, 19 lines; `num.oro` 2 lines shorter; `num/text.oro` gone |
| compiler | the two refusals 35 lines, the read of a table 25, the fold 6, the two of a library's block 25 |
| emitted text | the three programs that print numbers, and every constant printed; listings in four chapters, by the compiler's output alone |
| refusals changed | a wrong argument at ℤ or at a host's set, at its call; `decimal(())` refused |
| faults | six |
| executables on windows | the prices' program 512 bytes larger |
| made less general | nothing |

## Not built

- A halving or a division by 60 of an integer of any size, `m = m / 60` while m > 0, is not proven to end: size-change termination does not see it on numerals, as Stein's (CLAUDE.md's list).
