# The double word E into the layer of theories, its parameter the targets' (plan item 4, step 3), 2026-12-11

## What was measured

[theorylibs-research](../../docs/theorylibs-research.md) §4 step 3, the last of the compiler's theories. E, ℤ/B² over two
digits of ℤ/B (ADR 0103, 0149, 0151), was embedded (`//go:embed double.oro`), and each instance was made by replacing
`width = 64` and `kernel = true` in its text where the target's word was JavaScript's pair (`DigitWidth`).

- **`targets/theory/double.oro`** (`git mv` of `emit/double.oro`), `module dbl/e`, in the layer of theories.
- **Its parameter is the target's**: `width` and `kernel` in each target's own `module dbl/e`, glued onto the layer's:
  Go, the JVM and LLVM 64 and true (the host multiplies two digits into two), JavaScript 32 and false (the schoolbook
  product in base 2^16). Width and kernel were already functions of the target alone (`DigitWidth` reads the target's word),
  never of the call.
- **The entry** is `use dbl/e`.
- **The faults are edits of the files where they are read**, each finding its text once: `PlantDoubleNoCarry` and
  `PlantRecipOneCorrection` of the theory (the reciprocal's pattern re-indented to the module's body),
  `PlantPairKernelHost` of JavaScript's own `kernel`. Each witness runs and fails with its fault
  (`TestTheDoubleWordsTheoryIsTheIntegers`, `TestTheDivisionByAnInvariantIsItsReciprocal`, `TestThePairIsItsTheory`).

**0 of 1,080 compiles differ.** No `//go:embed` of the language is left in the compiler: plan item 4 is done.

## Paid and bought

| | |
|---|---|
| run time, code size, emitted text, proofs, refusals | none: 0 of 1,080 differ |
| compiler lines | emit: the embed and the instance's text edits deleted; `doubleFaults` the faults, checked |
| target lines | targets/theory/double.oro (the theory), four targets' two definitions |
| a rule made less general | none |
