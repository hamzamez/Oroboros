# A map's values of any size (2026-12-17)

**Status: built** ([mapvalues-2026-12-17](../gauntlet/results/mapvalues-2026-12-17.md), spec/maps.md §2.2 and §8.4). §2's windows row
was built otherwise than written: not a value cell holding a numeral's address, with a drop glue, an overwrite's release and a
borrow of its own, but the factorization m = t ∘ m′, a map of indices into a table of numerals, so that every rule of the windows
row is a table of numerals' already (`ir/mapnum.go`). Nothing new was written for ownership.

The plan's first item (assessment-2026-12-17 §5): a program that weighs on the language. Catalan's numbers by their
recurrence, C(0) = 1 and C(n) = Σ_{i<n} C(i)·C(n−1−i), memoized in a map, `var m := map(256)`, with C(200) about 116 digits. Written
in J (scratchpad `cat/catalan.oro`), it is refused on Go and windows: `a * b` and `s + a * b` "cannot be proven to stay inside the
word", a and b being reads of the map. The surface states the program. What fails is the map's value held as a word.

## 1. The algebra

A map of integers is a partial function m : K ⇀ ℤ (maps.md §1). Its values over a run are one set, the hull of every value
inserted. That is a table's element exactly (ADR 0189, `ir/ztable.go`):

| a table's | a map's |
|---|---|
| a store t[i] := v joins v into the class's element ε | `insert m k v` joins v into the map's value class ε |
| a read t[i] joins ε into the read | `read m k`'s `'some` payload is ε joined into the read |
| a literal's entries, a rule's values | a map literal's values |
| a class fixed by a boundary, a host's parameter, a struct's field | the same, and a map crossing to a host (none today) |

ρ of the class is chosen by the same least fixed point as every integer's (big.go's rung): where what is inserted leaves both
words, the class is ℤ's, `(map int int)` is `(map int big)`, and what is read is held exactly, coming back into the word where
its own fact lies there. Nothing is a sink by being inserted, as nothing is by being stored.

## 2. Each target's map of integers of any size

| target | the value | insert | read | ownership |
|---|---|---|---|---|
| Go | `*big.Int` | `m[k] = v` | `x, ok := m[k]` | a value is never written in place once stored: an insert *takes* its value (modes.go), so math/big's passes (bigreuse, bigpool) do not reuse its storage after |
| JavaScript | `BigInt` | `m.set(k, v)` | `m.get(k)` | immutable: none |
| the JVM | `BigInteger` | `put` | `get` | immutable: none |
| windows | a pointer to the numeral's table, one cell of a slot | the slot's value cell | the cell's pointer, lent | the map owns its values, as a table of numerals does (ownnum.go): an insert moves the value in (a copy where it is still wanted, contraction); an insert over a key releases the old value; the map's death releases each value (a drop glue, as `release-keys` is a map of texts'); a read lends until the map's next write |

The windows rows are the containment rules of a table of numerals, stated for a map. A read's lending ending at the map's next
write is the law `ownnum.go` keeps for a table: a read used past a store to its table is a borrow ended by its lender.

## 3. The order of the build

1. **The classes**: `insert` and `read` as a class's put and read in `ztable.go`, so the rung holds a map's value class in ℤ.
   The map's type then says it, and the verifier asks each insert's and read's value against it (W4, W5).
2. **Go** and the browser: their maps hold the host's integer; the printers, and math/big's passes reading an insert's mode.
3. **windows**: the value cell holds a numeral's pointer; the drop glue releases the values; an overwrite releases the old;
   ownership's rules for a map's value, with the run with storage asked of each.
4. **The book** where it teaches maps: a map's values of any size, Catalan's numbers the example.

Each step ends with the program on the targets it covers, its answer against Python's, and the planted faults its rules owe.
