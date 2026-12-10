# crypto/pbkdf2: HMAC iterated and folded by ⊕, 2026-12-10

**What it was.** A package new to the coverage list, chosen by its algebra; its one function generic in the hash, as crypto/hkdf's
are (golibhkdf-2026-12-10).

**The algebra** (pbkdf2.oro's header).
- **The key is a stream of blocks:** T_1 ‖ T_2 ‖ …, cut to the key's length.
- **Each block is an HMAC folded:** T_i = U_1 ⊕ ⋯ ⊕ U_c, with U_1 = HMAC_P(S ‖ INT(i)) and U_j = HMAC_P(U_{j−1}). The fold is a
  sum in the group ((ℤ/2)ⁿ, ⊕).
- **So Key(L) is a prefix of Key(L′)** for L ≤ L′, since the blocks don't depend on the length asked.
- **One iteration is one HMAC:** c = 1 makes T_1 = U_1.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/pbkdf2.oro`, and `pbkdf2Reference` in golib_test.go, whose own PBKDF2 goes through crypto/hmac. The
vector was first run in Go alone and matched RFC 7914 as printed.

| law | printed |
|---|---|
| RFC 7914 §11: PBKDF2-HMAC-SHA256("passwd", "salt", 1, 64) | 55ac046e…3a19783 |
| PBKDF2 written here from HMAC-SHA256 alone, at c = 1, 2 and 7, and block 2 against bytes 32..63 of the vector | true true true true |
| Key(20) is Key(64)'s first 20 bytes | true |

It compiled at the first try. The fold's store `t[j] := t[j] ⊕ next[j]` into a byte buffer is proven by the IR's interval of ⊕;
the box of two variables, which the logic lacks, is not needed for a store.

**Not in the hand check:** the survey declares no generic function (crypto/hkdf's reason). Go's compiler checks the declaration
on the acceptance program, and Go is the oracle.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | crypto/pbkdf2: Key |
| coverage | 1,912 of 2,694 → 1,913 of 2,695 (crypto/pbkdf2 joins, 1 of 1) |
