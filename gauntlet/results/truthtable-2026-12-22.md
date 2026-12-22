# A table of truth values is read as one of numbers is: 2026-12-22

**What it is.** A table of truth values is its set's characteristic function, 0 and 1. The prover named a truth value read, `t[i]`, by its text: a proposition and no read. So no ∀ was asked at its index, two indices that are equal gave two values, and what a store or a rule put there was not found by a read. It is t(i) ≥ 1 now, of one read as every other (`bitAt`), with 0 ≤ t(i) ≤ 1; and a store, a list and a rule say of it what they say of a number, `t(i) ≥ 1 ⇔ φ` where φ is the value stored.

**Bought**

- **The sieve of Eratosthenes over `Array(Bool)` is proven.** It was written over `0..1`, and refused over truth values at its loop's entry. It asks one lemma more, `bit(p, p - 1)`, since "not prime" is `clean ≠ 1` there. Its answers are the other's on Go, the browser and windows, 78,498 primes under a million; at ten million, 85 ms against 87 on Go and 72 against 70 on windows, which is noise.
- A buffer made by `k < 3`, `!a[k]` or `a[k] && k < 3` is known equal to its rule, what [fillrule](fillrule-2026-12-22.md) left; a loop that clears a table proves it is clear; `i == j` gives `a[i] == a[j]`.

**What failed first**

- **The search could not find a fault put in for it.** A new kind of random program (`randclaim.Marks`: tables of truth values made by rules, by a choice, by stores and loops, each claim false at an input that was run) proved nothing false, and proved nothing false either with `PlantTruthOfAnyIndex`, a rule's value taken for that of any index, in 499 programs. A rule read where it is written is computed away and is no read: the fault shows only for a table made in an arm and read under the arm's condition, which was almost never drawn. Drawn on purpose, it finds the fault at seeds 8, 10 and 30, and none of 295 without it.

**Checked**: `TestATableOfTruthValuesIsRead` (seven true claims, seven false), `TestTheSieveOfTruthValuesIsProven` (two mistakes refused), the three seeds, and a fresh round of 479 false claims, 59 of the new kind, none proven. Faults: `PlantTruthReadOpaque`, `PlantTruthOfAnyIndex`.

**Paid**

- **Emitted text**: none of the 21 programs that hold truth values in tables changed. **Compile time**: six of them timed, the least of three, alike to 0.07 s; the sieve 1.4 s over truth values and 1.2 over numbers.
- **Compiler**: 42 lines more. The check's search draws a sixth kind, half as many as the first; the sieve's test took 42 s beside a running check, and is not measured alone.

**Not done**: `examples/logic/eratosthenes.oro` keeps its 0 and 1, since chapter 20 quotes it line for line; the book session is told, and may change both.
