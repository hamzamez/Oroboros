# The compiler's four theories into the targets: a theory with a parameter, its models the targets (plan item 4), 2026-12-11

**Status**: built, steps 1–3 ([theorylimb](../gauntlet/results/theorylimb-2026-12-11.md),
[theorynat](../gauntlet/results/theorynat-2026-12-11.md), [theorydouble](../gauntlet/results/theorydouble-2026-12-11.md)); no
`//go:embed` of the language is left in the compiler. Step 4 (the host conversion as a module) was built with step 1.

The plan in force's item 4 (oldway-2026-12-10 row D; target-system.md §6.4, 2026-09-16: "Not done: moving the three
`//go:embed` libraries"). Four files of the language live inside the compiler behind `//go:embed`, 2,300 lines:

| file | the theory | used where | its parameter, today a text substitution |
|---|---|---|---|
| `emit/double.oro` (287) | E, the double word, ℤ/B² on two digits of U (ADR 0103, 0149) | every target holding E: Go, the JVM, LLVM at digit 64; JavaScript's pair at 32 (ADR 0151) | `width = 64` replaced by the digit's width; `kernel = true` by false where the host has no two-digit product |
| `emit/natnum.oro` (1,477) | K(ℕ\*), numerals of any length (ADR 0099) | a target with no bignum: the windows family | its base block (`natBase64`, `natBeta64`, `kdd = 20`) swapped for the 32-bit one on i686 (ADR 0124) |
| `emit/bignum.oro` (509) | fixed limbs, Z(V_n) (ADR 0035, 0098) | a target with `repr big limbs` | none |
| `emit/bignum-host.oro` (27) | the conversion of limbs to the host's bignum | a target with limbs and a bignum | appended to `bignum.oro` when the target has one |

## 1. What each is

Each is **a theory with a parameter** (ADR 0035: a compiler library is a theory checked once, a use an inlined instance),
and each target that uses it is a **model**: the parameter's value is the target's (its digit width, its kernel, its
bignum), and the instance is the theory read in that model. ADR 0093 built exactly this for the LLVM layer, `T_LLVM[Σ_OS]`,
a theory with a parameter instantiated by **gluing** (a member defines what the layer declares). Today's text substitution
is that instantiation done by editing a copy of the theory's source: correct while every substitution is found exactly
once (natSource checks it), but no part of the language: a parameter the language cannot see is a parameter nothing
checks the type of.

## 2. Where each goes, by the colimit

A target is the glue of its layers (target-system.md §7.2), and a module of a layer is shared by every target that glues
it. So a theory used by several targets is a **module of a layer they glue**, and its parameter a **declaration the layer
leaves to its members**, defined by each (ADR 0093's `requirementsMet`: a theory with a parameter is not a model until
every header is defined).

- **K(ℕ\*)** is the LLVM layer's: only the windows family uses it, and the family's base is `win32` over `llvm`. Its base
  block becomes three definitions the triple's member gives (`windows` 64, `windows32` 32), where the member already
  states its digit (`DigitBits`, ADR 0124). `targets/llvm/nat.oro`, module `big/nat`, its parameters declared there and
  defined by `targets/windows*`.
- **Fixed limbs** have no parameter, and every target may hold them: only `llvm` declares `repr big limbs`, but `cmd/build`
  and `cmd/gen` take `-big-repr limbs` on any target, to measure the alternative against a host's bignum (ADR 0009 at the
  representation boundary), and `emit`'s tests do so on Go. So they are a module of the layer every target glues (below),
  `big/limb`.
- **The host conversion** is then exactly what it says: used where a target holds limbs and a bignum, which is every
  target with a bignum run with `-big-repr limbs`; a module `big/limb/host` in the same layer, read by a target with a
  bignum, where today it is appended to the limbs' text.
- **E** is used by four targets that share no layer. Its parameter (`width`, `kernel`) is each target's fact. So E and the
  limbs have one home, **a layer of theories** `targets/theory/`, glued by `go`, `java`, `js` and `llvm`: each a module,
  E's parameters declared there and defined by each target.

The compiler's references (`natPrefix`, `"big/limb"`, `"dbl/e"`) stay module paths, read from the target's library
(`Target.Defs`) instead of from the embedded string.

## 3. What does not move with it

- **The planted faults** that edit the theories' text (Karatsuba's −P₂, polarization's 2, Algorithm D's add-back, E's
  carry, the reciprocal's correction) stay as edits of the module's source where it is read, by the hook fragments already
  have (`PlantFragment`): a fault is a different theory, and the witness asks the compiler to read it.
- **Checked once** (ADR 0035): each theory's instances are decided on every target that serves them
  (`TestTheLibraryIsDecidedOnEveryTargetItServes`), unchanged; and the instance store's key includes the target's digest,
  which now includes the theory's text, so a change to a theory invalidates its stored instances by itself.

## 4. The order, and the gate

1. **The layer of theories** and **fixed limbs** in it first (no parameter): `targets/theory/limb.oro`, glued by the four,
   the host conversion its child module, the embeds deleted, byte-identical (and `-big-repr limbs` on Go, the tests').
2. **K(ℕ\*)** with its parameter as the member's definitions, `natSource`'s substitution deleted, byte-identical on both
   triples.
3. **E**: the layer of theories, glued by four targets, `width` and `kernel` their definitions, byte-identical.
4. The host conversion as a module when a target first holds both.

Gate: each step byte-identical on all 1,080 compiles (each compiler in its own tree), every theory's instance decided as
before, the planted faults witnessed as before.

## Time limit

Steps 1–3 by 2026-12-13; if a step needs a language feature to state its parameter (a constant a module's `use` reads from
the target), stop and record which.
