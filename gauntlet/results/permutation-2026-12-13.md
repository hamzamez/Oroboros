# A sort that loses nothing: 2026-12-13

**What it was.** The fourth item of [assessment-2026-12-12](../../docs/assessment-2026-12-12.md) §5 ([ADR 0233](../../docs/decisions/0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md)): `sort.by` promises that each x is in
its result as often as in its table. **The program**: `examples/logic/anagram.oro`, two words anagrams where their sorted letters are equal, its claim that each letter is as often in one as
in the other.

## The algebra

A sort is a list in another order, and two lists are one list in another order where their bags are equal, the bags where their multiplicities are. Multiplicity is a spec in ℤ,
count(t, n, x), x among the first n. A merge moves one element at each step, so

    count(b, i + (j − mid), x) = count(a, i, x) + count(a, j, x) − count(a, mid, x)

is kept, each side one more at the x that went over. At the end i = mid and j = hi, and it says count(b, hi, x) = count(a, hi, x).

## What failed first

1. **A count of b was unknown after a store to b**, each store making a table of which nothing was known. A spec that reads below n is unchanged by a store at n or past it,
   and that is read off its equation: a theorem by the spec's own induction, not an axiom (`ir/spec.go`, `Footprint`).
2. **A ∀ over x was asked of nothing.** A spec of a table is a function for each table and its arguments the rest, and the matcher counted the table among them: the two never met.
   `∀ x : count(a, 3, x) == count(b, 3, x)` did not give its own instance at y.
3. **What an arm showed was lost with a truth value.** `if len(a) != len(b) { false } else { …; assert ∀ …; k == n }` gave the claim nothing of what was asserted inside. A number's or a
   table's choice brought its arms' facts; a truth value's brought its value.
4. **A test that passed for the wrong reason**: a merge that writes one element twice was accepted, called with a middle at 0, where that arm is never reached. The invariant
   is each call's, so the proof was right and the test said nothing. Called with a middle of t it is refused.

## What was asked of it

Seven false sorts, each refused: an element written twice, the tail's last element repeated, a count doubled, a count one too many, the copy at the start not shown alike, the lemma's
premise one short, and a count that reads at n itself, which has no frame. And each rule's fault in `cmd/gen/permutation_test.go`, the false frame's a table whose zeros are believed
two where one was written over.

**And `freq` took 19.6 s to compile, where it took 3.3.** Facts of a choice's arms were brought into every question of the invariants' search, thousands of bounds of one value that no
fact of every element bears on. They come for a claim, and for a claim of one element at the last attempt alone.

**And the promise was printed.** A claim that counts a table's elements is of a table, so a rule given to `sort.by` was made one, for the claims, and the body was then given it: `freq`
made `array { k : k ∈ 0..n-1 }` and copied it, where it had written it once. The check's emission step showed it. A body proven already has no claim left to read that table, so it reads
the rule, and the claims' table is erased with them (`ownRules`, `TestAClaimsTableIsNotTheProgramsOwn`).

## Paid and bought

| | |
|---|---|
| bought | a sort's result is its table in another order, on every target, for every comparator; a loop that fills a table can say what it has filled adds up to |
| compile time | `freq` 3.3 → 4.2 s warm, the one program of the corpus that sorts by a comparator; 7.2 s against 8.0 the first time on a machine, the sort proven then and stored; `lookup`, `msort` and the rest unmoved |
| run time, emitted text | none to a sort: byte-identical. `horner` gains: its body reads the literal it is given, so its loop is run while compiling and the program prints 121; `sum` names its table in its loop, no slower |
| language lines | `lib/sort.oro` 137 → 161, `examples/logic/anagram.oro` 49 |
| compiler | about 190 lines |
| faults | six |
| refusals changed | fewer |

## Not built

- **The other way**: that equal bags sort to one list, true of a total order. The program says no where it found a difference, and claims nothing of it.
- **Stability**, still.
- **A refusal that takes four minutes**: a sort whose copy is not shown alike is refused after 247 s, each call proving the whole body again at its own comparator once the definition's
  own proof fails. It is the library author's to meet and not a caller's. Owed.
