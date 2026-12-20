# 0257 — A number is held by what its readers ask

Date: 2026-12-20
Status: Accepted (hamza, 2026-12-20: "yes, build steps 1 to 3, keep going"), of [demand-research.md](../demand-research.md), its steps 1 to 3; step 4, the unsigned word as a reading, is decided after them. Corrects item 3 of
[ADR 0239](0239-what-is-known-is-carried-and-a-fit-is-owed-where-a-value-is-read.md), a right shift.

## Context

`s = s * 1103515245 + 12345` in a loop, read `mod 2^32` at its end, was computed in integers of any size, some forty times slower than the same cut every round by hand. Four passes ask whether the readers of a value can tell its residue from it, and each knew some of the readers.

## Decision

1. **d(x) is how many low bits of x its readers need**, the least solution of one rule for each operation: k bits of a result need k of each operand of `+ − ·`, negation and the bit operations, k − c under `<< c`, k + c under `>> c`, min(k, m) under `mod 2ᵐ`; a name, an arm's value and a loop's variable need what they flow into needs; every other reader needs the whole.
   The whole of a value proven in a word is 64 bits, in two 128.
2. **A value in no word of which a word is asked is held as its residue.** It is computed in the ring, whatever it is made by and however many read it.
3. **A value is whole, and every fact of it true, or it is a residue and no fact is said of it.** Nothing is between.
4. The theorem, that no reader can tell, is run in the check: every value moved by a multiple of 2^d, and no answer changes.

## Why not

- **A table of representations by operation.** It would hold the same choice in one file and find none of this ([demand-research](../demand-research.md) §5).
- **Close the item, the choice being one already** (proposed the same day). It is one for the rows and the uses the passes know.
- **`mod 2^64` written into the program at each such value**, as a programmer would. The same function, and the first design; a residue read signed needs no conversion to the unsigned word and back, and an `and` written for a reader that asks for nothing is an `and` made.
- **Fewer bits than a word of a value proven in one** (its low 8, say). Its facts would be false of what it holds (item 3), for a shift saved.

## Consequences

- No program is refused that was accepted, and no answer changes.
- JavaScript's Number is no ring: there the rule is for its operators' 32 bits, written `mod 2^32` (built the same day), and its pair has not the operations to carry it.
