# 0210 — Legality is decided before a representation is chosen

Date: 2026-12-02
Status: Accepted (rewrite-research §6 step 4; [residue-2026-12-02](../../gauntlet/results/residue-2026-12-02.md),
[iota-2026-12-02](../../gauntlet/results/iota-2026-12-02.md))

## Context

The decision proves each of a program's integer operations inside its target's word, or refuses the program. ρ then chooses each
value's representation: the double word (ADR 0103), the unsigned word (ADR 0033), the double word's theory on Go (iota-research).
Each such pass changes no value: a value moved into a row that holds it keeps its integer, and an operand moved by the residue map
r is moved by a ring homomorphism, so the operation computes the residue of its ℤ result, which is that result where it is proven
in the row. After each pass, though, the decision was taken again, and it read the new IR over ℤ. Three times it refused a
correct program it had proven:

- **The double word's theory on Go.** `lo + (hi - lo) / 2`, proven by relating its quotient to hi − lo, was refused once the
  quotient was the theory's digits.
- **An operand changed by r.** σ(u) = ((u + 2⁶³) mod 2⁶⁴) − 2⁶³ was refused: the decision read r_S(u) − r_S(2⁶³) over ℤ, in
  [0, 2⁶⁴). This was so on Go, the JVM and windows, by the old compiler too.
- **A relation the words pass takes away.** `u − 2^63 + v` was refused, its sum proven by relating u − 2⁶³ to v, a relation
  that does not pass through a difference over residues.

## Decision

1. **Legality is the program's, decided before ρ chooses** (ADR 0089's rule for ι, stated for every representation): an
   operation the decision proved inside the word is **Held**, its verdict kept by every later decision, which counts it proven.
   This happens in `afterRung` before the double word and the words passes, and after the double word's expansion on Go.
2. **What a pass writes of its own is decided after it**, under the facts there: the double word's theory inlined (its
   statements a term's, `FromTerm`, counted only if unproven, and unproven a compiler defect named), an operation ρ puts in the
   unsigned word, and a term a target realizes (RealizeOps).
3. **An operation over residues is the ring's**, `wrap`: where the words pass changes an operand's integer, the operation is
   computed in the row's ring and its result ascribed what was proven of it, counted where it stood. Exact, it told LLVM its
   difference does not overflow (`nsw`), which it does on the residues, by design.
4. **The operations an expansion takes out are counted where they stood** (`Func.taken`), so a program's count is the
   operations it wrote, not its representation's.

## Why not

- **Decide once, after every representation is chosen** (rhotrace-2026-12-02's "one decision for both"). That holds where a
  value keeps its integer *and* its relations. A residue keeps neither as the decision reads them, and a theory's digits keep no
  relation to the program's terms.
- **Teach the decision each representation**: relations through residues, through digits, and coefficients past int64
  (ADR 0179). Each is real work and grows the logic for no new program. The verdict was already decided on the terms the program
  wrote.
- **Refuse the expansion or the conversion where a relation would be lost.** That makes ρ depend on what the logic can still
  see, which is no property of the value.
- **Hold every operation, proven or not.** An unproven one is the program's refusal. A trapped one is held as a trap, its verdict
  ([checkedheld](../../gauntlet/results/checkedheld-2026-12-02.md)), and read as a proof it would print the trap away
  (`PlantHeldTrapProven`).

## Consequences

σ compiles on Go, the JVM and windows, printed or not, and so does `u − 2^63 + v` into ℤ. A closed constant of U beside a
residue or a value of U past S is the unsigned word's literal, not ℤ's supply (ir/big.go). The double word's expansion keeps
Bloch's midpoint proven. The corpus's emission is unchanged, and its count is 14,488 of 14,540, stage B's three theory operations
no longer counted.

The relational layer's reading of the words' conversions (relWord) now serves only operations decided after ρ;
`PlantRelateWordsOpaque` is witnessed with `PlantRepresentationRedecided`, and so is `PlantAscriptionNoThreshold`
(an ascription's widening threshold, read where ρ's passes leave ascriptions).

Planted faults: `PlantExpansionRedecided`, `PlantHeldTrapProven`, `PlantResidueRedecided` (its witness the mode:
`TestAnOperationOverResiduesIsTheRings`), `PlantRepresentationRedecided` and `PlantUConstantSupply`
(`TestTheSignedReadingOfAnUnsignedWordCompiles`).
