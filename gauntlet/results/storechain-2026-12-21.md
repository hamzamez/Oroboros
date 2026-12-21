# The prover on a chain of stores and a ∀ over a conjunction, and lib/base32, 2026-12-21

The plan's item 1 ([assessment-2026-12-21d](../../docs/assessment-2026-12-21d.md)): the two faults base32's law met
([b32](b32-2026-12-21.md)), then lib/base32 with its law proven. Two faults of the prover are fixed, and one of the outliner found on the
way. lib/base32 is in, its own claims proven. The law is not: a third fault of the prover, characterized to one line, is the next item.

## What the prover did, measured on reductions

The encoder's loop writes a group's eight letters, `b[8h] := c0` … `b[8h + 7] := c7`, and its invariant says each letter of every group
before h. Traced (`ProveWhy`):

1. **A chain of stores was read one store a round.** McCarthy's axiom, read(set(T, j, v), i) = v where i = j and read(T, i) elsewhere, was
   applied to the top store, and the read below it got its own axiom in the next round. The goal reads b after the round's eight stores,
   and the invariant's schemas b before them: eight rounds apart, where an attempt spreads four, and the hard attempt 6,524 hypotheses.
   Base64's four letters fit; base32's eight did not.
2. **A ∀ over a conjunction was asked whole.** Its negation, ∃x. D ∧ (¬B₁ ∨ … ∨ ¬B₈), split its cases over every instance, and a
   fact of the same form was one schema whose every instance brought all eight letters' reads.

## The fixes, each a law

- **Stores to distinct places are one store of several** (`ir/content.go`, `storeChain`): where the stores below the top one write indices
  that differ pairwise by nonzero constants, at most one is any index i. So the read is one disjunction of n + 1 cases, ⋁ₘ (i = jₘ ∧
  v = vₘ) ∨ (⋀ₘ i ≠ jₘ ∧ v = T₀[i]), and at a constant offset its case is known at once. `PlantStoresOneAtATime`,
  `TestAChainOfStoresIsReadAtOnce`.
- **Miniscoping**: ∀x. D ⇒ B₁ ∧ … ∧ Bₙ is (∀x. D ⇒ B₁) ∧ … ∧ (∀x. D ⇒ Bₙ), the same formula. A fact is taken apart (`miniscope`);
  a goal is asked whole first and apart where the whole is not proven (`proveTo`). At two letters the store chain alone sufficed; at
  eight both are needed. `PlantQuantifierWhole`, `TestAQuantifierOverAConjunctionIsItsParts`.
- **Asked apart at once, the goal cost base64's proof**, which a witness measures (`TestAProofAsksWhereItIsKnown`, hard attempts with
  the exits asked first and last): 46 and 52 before, 52 and 46 with every goal apart, the witness then blind. Measured by each change
  planted away: miniscoping alone 141, the store chain alone 46, both 52. Whole first, apart after: 47 and 49. The cost moved to where
  the parts are needed, base32's eight letters, whose whole question fails first: its test 5.7 s to 10.6 s.

A first attempt at miniscoping in `quantified`, where a ∀ becomes a schema, changed nothing and was taken out: the ∀s of claims do not
pass there.

## What failed first after them, in lib/base32

- **A last group written in four nested ifs**: each join is a round, and three joins deep was past it. Written as a `case` on k, one arm
  per k ∈ {1, 2, 3, 4}, each arm a straight chain, as base64's is: clearer, and proven.
- **An ensure `k ≥ 2 ⇒ …` across arms**: stated per k, `k == 2 ⇒ …`, each conjunct of one arm, the same claim.
- **The outliner made 57 two parameters** (a fault of the compiler, found on windows): `digit`'s two alphabets' instances were one
  outlined function, and the constants they disagree on its parameters. 57 occurs twice, in `l <= 57`'s test and in its arm's π, and
  as two parameters the π was no longer implied by its guard (W6, IR_P not verified). Plotkin's least general generalization (1970)
  maps one disagreement to one variable: two lifted constants equal in every block are now one, every use of the second renamed to the
  first. `PlantConstantsApart`, `TestTwoEqualConstantsAreOneParameter`, on Go and windows. **My first form recorded them in `same`**,
  the map that tells the verifier two parameters are equal, as the free parameters' are. A lifted constant becomes a parameter only after
  the function is renumbered, so its keys then named other values, and the verifier read %10 as another: the differential's
  segment-lent and json-tree did not verify on windows (W6 and W7). The renaming needs no equality recorded, and none is.

## lib/base32

Base32 in the language, RFC 4648 §6 and §7: `encode_by` and `decode_by` over any alphabet, their claims proven (each group's letters and
bytes, each last group's per k); `encode`, `encode_hex`, `decode`, `decode_hex`. `TestBase32IsGosOnEveryTarget` runs thirteen tables of
lengths 0 to 12 on Go, windows and the browser against Go's encoding/base32, both alphabets, and decodes each back.

## The law: the third fault

base32law.oro (kept in the scratch folder with its lemmas) proves `read_back`, the letters read back to the digits, and four of the five
bytes' lemmas. Reduced, what it cannot prove is one line, with tables alone:

```oro
export fn h(t ∈ Array(0..255), u ∈ Array(0..255), w ∈ Array(0..255)) (z ∈ 0..0)
    where len(t) * 2 <= len(u) && len(t) <= len(w) && (∀ i ∈ 0..len(t) - 1 : t[i] == u[2 * i] * 4 + w[i] % 4)
    ensure ∀ i ∈ 0..len(t) - 1 : t[i] % 4 == w[i] % 4 { 0 }
```

The instance at the skolem k is there in the hard attempt. The prover instantiates a ∀ at every index term there is (the array property
fragment, Bradley, Manna and Sipma 2006), and u[2i] makes 2k an index, so k, 2k, 4k, 8k, 16k each instance, and with the remainders'
quotients the search gives up. The fragment is decidable because it forbids u[2i]. A trigger per table, an instance at x where some
read's index matches the body's own index form (E-matching, as in Simplify), would instantiate at k alone. That is the next item.

## Paid and bought

- **Compiler**: `ir/content.go` about 60 lines, `ir/prove.go` about 55, `ir/outline.go` about 25; three planted faults, four tests
  (about 20 s, `TestBase32IsGosOnEveryTarget` 58 s of it on three targets).
- **Proof work**: base64's proof 46 hard attempts to 47; base32's library proven at the cost of a whole question asked first.
- **Proofs**: the corpus unchanged, 6,937 of 6,939 and 1,577 of 1,609; lib/base32's, all.
- **Emitted text**: three windows files, the outliner's: anagram, dialogbytes and trp, whose blocks with equal constants now name one
  parameter, so their names and order change.
- **Compile time**: lib/base32's encoder was refused after 2½ minutes; the library now compiles in 8 s.
- **Not built**: the law (above); the outliner still passes a merged constant as its own argument, unread.
