# crypto/hkdf: HMAC composed, and a conjunct on a length reaching its arm, 2026-12-10

**What it was.** A package new to the coverage list, chosen by its algebra. Writing it found a lost fact in the evaluator, built
here.

**The algebra** (hkdf.oro's header).
- **HKDF is HMAC composed.** Extract(salt, ikm) = HMAC_salt(ikm), a pseudorandom key PRK.
- **Expand is a prefix of a stream.** Expand(PRK, info, L) is the first L bytes of T(1) ‖ T(2) ‖ …, where T(0) is empty and
  T(i) = HMAC_PRK(T(i−1) ‖ info ‖ i). The stream does not depend on L, so Expand(L) is a prefix of Expand(L′) for L ≤ L′. At most
  255 blocks.
- **Key composes them:** Key = Expand ∘ Extract.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/hkdf.oro`, and `hkdfReference` in golib_test.go, whose own HKDF goes through crypto/hmac.

| law | printed |
|---|---|
| RFC 5869 A.1: PRK | 077709362c2e32df0ddc3f0dc47bba6390b6c73bb50f9c3122ec844ad7c2b3e5 |
| OKM of 42, and Key the composition | 3cb25f25…5865 true |
| HKDF written here from HMAC-SHA256 alone (HMAC from Sum256): Extract, and Expand's stream | true true |
| Expand(20) a prefix of Expand(42); 255 blocks the most (8160 bytes); 256 refused | true 8160 refused |

**The declarations are not in the hand check.** The survey declares no generic function: these three, like errors.AsType and
slices, have static parameters, and `func[H hash.Hash](func() H, …)` is generated nowhere. So they are checked by Go's compiler
on the acceptance program and by Go as the oracle. H is inferred as hash.Hash from a `go/hash`.Factory, so one declaration
stands for every H.

## What failed first: a conjunct on a length did not reach its arm

The program guards HMAC's precondition and its table's size,
`if len(salt) <= 64 && len(ikm) <= 1000 { … hmac256(salt, ikm) … }`, and was refused: "a size is [64, 2⁶³ + 63], … held in the
UNSIGNED word". Bisected to a program of a few lines:
- `len(s) <= 64 && len(t) <= 1000` guarding a table of 64 + len(t) handed to a host was refused.
- The swapped order, `len(t) <= 1000 && len(s) <= 64`, compiled, and so did one guard, or two nested `if`s.

**The cause** (eval/join.go's sayJoin):
- `a && b` is `if a { b } else { false }`, and what its join says where true is a's guards plus b's.
- b's guards were kept only where their values were made before the choice's arms, and `len(t)` is read inside the arm. So b
  said nothing after the join, and the arm it guards had no π on t.
- In IR_A, the then-region had `(pi … ((len %9) le 64))` and nothing on t.
- Where the length was the one that mattered, the size went unbounded, and ρ chose the unsigned word for it.

**The algebra.** A value is immutable in SSA (a buffer's next version is a new name), so len is a function of its table:
len(t) read in an arm is len(t) read anywhere t is. This is congruence, the "guard on one read reaching another" of the plan's
item 2, here at a length.

**The rule.** A guard whose side is a length read in an arm, of a table made before the arms, still says something after the
join where its other side is a constant. Its π is the table's (`pi` takes a length's π on its table, `lenOf`), and the constant
is lifted before the arm as any constant is, so the π names nothing the arm makes.

**What failed first: the general form.** The first build also kept a guard whose other side was a value of the arm, reading the
length again from the table. The full check failed widely, 17 tests and 10 of the book's chapters. IR_P did not verify:
- W2, the re-read length used in a π outside its scope. A π sits at its region's head, before anything the region makes.
- W6, the π not implied by its arm's guard (Theorem E). The verifier sees the guard's comparison of the arm's length, not of the
  fresh one.

Both say the same thing: congruence across two reads is the verifier's to know as well. A guard between two values of the arm is
left as it was, so the narrowed rule changes nothing the verifier reads.

The witness, `TestAConjunctOnALengthReachesTheArm`: the few-line program compiles, and under `PlantArmLengthUnread` (the guard
dropped, as before) it is refused with the old message.

**One more reader checked.** The negation of a test built from `said` (join.go, `!c` of a comparison) reads only a list of one
guard, so a list grown by the rule declines there as before. `!(len(s) > 0 || len(t) > 5)` printed the same before and after.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | 9 emitted texts changed, all renamings: 5 found α-equivalent by the check, 4 (words on Go and windows, wordcount-win and trp on windows) equal as multisets of lines once names and outlined functions' hashes are normalized. The new π takes value numbers and prints nothing. gen_wordcount.ll regenerated, the same. Accepted |
| compiler, language lines | eval/join.go +20, its test +45 |
| proofs | one refusal fewer, of a correct program |
| declarations | crypto/hkdf: Extract, Expand, Key |
| coverage | 1,843 of 2,493 → 1,846 of 2,496 (crypto/hkdf joins, 3 of 3) |
| the book | exchange L70: a refusal gone; no chapter known to show a guard's order mattering |

## Not built

- A claim on a variant's payload: Expand's `'ok(b)` has len(b) = L exactly, which the declaration cannot state (claimfacts'
  owed item), so the program guards `len(okm) >= 20`.
- Congruence for other pure operations read in an arm (a host's pure call, an element read), and a guard between two values
  of the arm. These need the verifier's W6 to read congruence too, so that a π stating len(t) of one read follows from a guard
  on another. Only a length against a constant is built, the case a program met.
