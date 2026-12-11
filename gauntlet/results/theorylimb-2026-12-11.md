# Fixed limbs into the layer of theories (plan item 4, step 1), 2026-12-11

## What was measured

[theorylibs-research](../../docs/theorylibs-research.md) §4 step 1. The fixed limbs (ADR 0035, 0098), a theory with no
parameter, were embedded in the compiler (`//go:embed bignum.oro`, and `bignum-host.oro` appended to its text where the
target had a bignum). They are now the targets' own library:

- **`targets/theory/limb.oro`**, moved by `git mv` from `emit/bignum.oro`: `module big/limb { … }`, its 34 definitions as
  they were, `at` public; and `module big/limb/host`, the conversion to the host's bignum, `use big/limb` and `limb.at`.
- **A layer of theories**, `targets/theory/`, glued by `go`, `java`, `js` and `llvm` (`glue theory`), since a target with a
  bignum may hold limbs too (`-big-repr limbs`, `emit`'s tests).
- **The compiler reaches it as a program reaches a module**: `LimbEntry`'s forms are `use big/limb` (and
  `use big/limb/host` for `to-host`), loaded over the target's library; a target with no `big/limb` is refused naming the
  layer. Both embeds deleted.

**Before the move, the forms compared**: the library read as the embedded module and as a target's `module big/limb`, form
by form: all 34 definitions the same (kind, name, term); the embedded read's two more, its module header and an empty
`pub`. And `use big/limb` from a program over the target's library gives all 34 as `big/limb.X`, the names `libEntry`
reads.

**0 of 1,080 compiles differ**, each compiler in its own tree; `emit`'s limb tests and `eval`'s
`TestTheTheoriesAreCheckedOnceOnTheirTargets` pass.

## Paid and bought

| | |
|---|---|
| compile time | not measured; a two-line entry read and resolved where the text was parsed |
| run time, code size, emitted text, proofs, refusals | none: 0 of 1,080 differ |
| compiler lines | emit: the two embeds and the append deleted, `limbForms` an entry by `use` |
| target lines | targets/theory/limb.oro (the library, now a module of the targets), four `glue theory` |
| a rule made less general | none |

## Not built

Steps 2 and 3: K(ℕ\*) into the LLVM layer, its base block the windows members' definitions; E into the layer of theories,
its `width` and `kernel` each target's.
