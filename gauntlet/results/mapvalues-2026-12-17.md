# A map's values of any size (2026-12-17)

The plan's first item (assessment-2026-12-17 §5): a program that weighs on the language. Catalan's numbers by their recurrence,
C(0) = 1 and C(n) = Σ_{i<n} C(i)·C(n−1−i), memoized in a map (`var m := map(256)`). C(200) has 116 digits. Written in J
first (`oroboros-data/bench-2026-12-16/cat/catalan.oro`), it was refused on Go and windows: `a * b` "cannot be proven to stay
inside the word", a and b being reads of the map. The surface stated the program, and what failed was the map's value held as
a word. The design is [mapvalues-research.md](../../docs/mapvalues-research.md).

## What changed

- **A map's values are a table's element class** (`ir/ztable.go`, ADR 0189). `insert m k v` joins v into the class's element,
  a read's payload is the element joined into the read, and a literal's values join it. `insert` threads the class as `set`
  does. A map's `keys` are a table of their own, and a map given to a host fixes its class. The rung (`ir/big.go`) then holds
  the class in ℤ where what is inserted leaves the words: `(map K int)` becomes `(map K big)`, an insert widens its value, a
  read is held exactly, a key stays a word. The class is never the double word or a pair of digits: a map's cell holds one
  word.
- **Go, the browser and the JVM** needed nothing more. Their printers already wrote `map[int]*big.Int`, a `BigInt` and a
  `BigInteger`. math/big's passes already read an insert as taking its value (`ir/modes.go`, `ir/bigreuse.go`), so nothing is
  written into a value once it is in a map. That was checked by a value grown after it was inserted.
- **On windows a map of numerals is a map of indices into a table of numerals** (`ir/mapnum.go`): m = t ∘ m′, where
  m′ : K ⇀ [0, c] is a map of words and t : [0, c] → ℤ has c + 1 places, c being the capacity.
  - **The index.** A key's index is where it was first inserted, |dom m′| at the time. The capacity's claim (ADR 0121) keeps
    it in [0, c], so every index is in t's domain without a proof of its own.
  - **Insert** reads m′, takes j as the key's index or |dom m′|, inserts again at j, and stores `t[j] := v`. An insert of a key
    already present writes the same index, so no choice is needed over the map's version.
  - **Read** is `t[j]`. When the key is absent j = 0, a place that exists.
  - **Literal, freeze and copy.** A literal maps each key to its position. A frozen map's table is frozen with it. A copy into
    a `var` copies both, and each numeral is copied by the rule for a value read out of one table and put into another.
  - **Nothing was written for ownership.** The numerals' ownership, an overwrite's release, a read's borrow and the drop at the
    map's death are the existing rules for a table of numerals (`ir/ownnum.go`). The design note planned a value cell with
    rules of its own; the factorization made that unnecessary.
- **The map is factored before the constants are read** (`LowerLimbs`'s first step). Factored after, `case m[i] { 'some(x) ->
  x; 'none -> 0 }` joined a map read, not yet a table's element, with a 0 made fresh. The ownership rule then copied the read to
  agree, at every turn of Catalan's inner loop: 17% of the run. Factored first, it is a choice among borrows (`bigconst.go`,
  numerals-2026-12-12), and nothing is copied.
- **A map literal's values are the hull of its entries** (`ir/interval.go`), as a table literal's are. They were its type's
  range: the word, before the value class is chosen. A literal holding 10³⁰ + n was read inside [−2⁶³, 2⁶³), a false fact.
  This was older than the step, unreachable until a map's values could leave the word. It refused a true claim (`Nat`). No
  wrong answer was found from it: the comparison with 2⁶³ − 1 tried was not decided by the fact.
- **The run with storage models a map's growth** (`ir/heaprun_test.go`, `map-grow` as lang.oro's `mapw_grow`). Before, a map
  past 16 slots ended its run, as "unsupported".

## Measured

**Answers.** C(200) is the same on Go, the browser, the JVM, windows and windows32 as Python's. So is a program that inserts a
value, grows the variable that held it to 10⁶⁴, and reads every key back (scratchpad `mv/alias.oro`). C(1500) is the same, by
md5, on windows, Go and Go by hand.

**Run time, C(1500)** (map of capacity 2048, pinned to one core, 21 interleaved runs, median):

| | ms |
|---|---|
| Go by hand (`map[int]*big.Int`, `p.Mul`, `s.Add` in place) | 172–176 |
| Go, generated | 171–173 |
| windows, the map factored late (17% `nat.copy`) | 342–350 |
| windows | 256 |

Windows is **1.47 times** Go by hand. The profile (cycles.py) puts 80% in `nat.mul`, its allocation included, `nat.add~tok`
at 11%, and HeapAlloc and HeapFree at 11% and 10%, which overlap the first two. The numbers reach 47 words. Go multiplies them
by its assembly's `addMulVVW`, and above 40 words by Karatsuba. Classification: **the compiler and not built**. The kernel of
a product's row, and Karatsuba in place, are the plan's item 3 (π's last 5–8%, kernels-research §7). No memory-model cause was
found: no copy, and one allocation per product and per sum, as Go's `new(big.Int)` would have without its `p` reused.

**Compile time, catalan.oro** (gen, serial, warm): Go 0.30 s, the browser 0.09 s, windows 2.5 s (36.6 s cold, the instance
store filling). Before the factorization the windows compile ran 114 s and was refused: the numerals went into the word's
cells.

**The check** (ck255, before the late fixes): every step passed but one, emission byte-identical to the baseline (1,164 runs),
6,035 of 6,037 operations and 1,349 of 1,467 loops proven, unchanged. The one failure was expected:
`gauntlet/notbuilt.txt`'s `big-value-in-a-map` compiled, so it is struck.

## Witnesses, each with its planted fault

- `TestAMapsValuesAreAnyIntegers`: Catalan's numbers to n ≤ 40, then a key written over (its old numeral freed) or a new key
  inserted, run with storage on windows. The answers come out right and every cell is given back once. Planted faults:
  `PlantMapValuesAWord` (refused on Go and windows), `PlantMapNumeralsInCells` (refused on windows), and the existing
  `PlantOverwrittenKept` (a numeral lost, which the storage run finds).
- `TestAMapsReadIsABorrow`: Catalan's reads joined with 0 copy no numeral. `PlantMapSplitLate` copies them. The test also runs
  with storage one numeral under two keys, a read put under another key with its key then written over, and a capacity given
  at run time.
- `TestAMapLiteralsValuesAreItsEntries`: a literal, a frozen map copied into a `var` and written, and its source read after,
  run with storage. `PlantMapLiteralDeclared` refuses the true claim.

## A witness the change made vacuous (found by the check from scratch)

`TestACountKeptInAMapIsBounded` planted two faults that leave a count kept in a map unproven in the word, and asked for the
refusal. With a map's values a class the rung holds in ℤ, the unproven count is held exactly on Go instead, and the program
compiles. The faults are the daily run's, so the plain checks of this step did not run them; the check from scratch did. The
witness now asks what the fault does to this representation: without it the count is proven in the word (no `*big.Int` in the
Go code), and with either fault it is not (`*big.Int`, five times). Windows' fault still meets its refusal.

## Paid and bought

- **Run time:** Catalan's numbers run on every target. Before, they were refused. Windows is at 1.47 times Go by hand.
- **Compile time:** unchanged for every program of the corpus (emission byte-identical, the plain check's times noted under
  load). Catalan's windows compile is 2.5 s warm.
- **Code size:** on windows, one more probe per insert and one more load per read than a map of words. Each map holds a table
  of c + 1 numeral addresses, filled with the static zero when it is made.
- **Proofs and refusals:** the corpus's counts are unchanged. A map whose values leave the word is accepted where it was
  refused. A literal's value fact is narrower.
- **Compiler lines:** +229 `ir/mapnum.go`, +54 `ir/ztable.go`, +13 `ir/big.go`, +14 `ir/interval.go`, +20 `ir/limbs.go`.
  Tests: +274, plus `map-grow` in the storage run (+39).
- **Emitted text changed:** none in the corpus.
- **Rules made less general:** none. One was made more general: a map's values join the table rule's classes.
- **Not built** (not-built.md, ADR 0189): on windows, a map of integers past the word as a function's parameter or result
  where it is not inlined. It is refused by name, and no program is known to reach it. The book's chapter 16 still lists "an
  integer past the word … as a value" as not built. That chapter is the book session's, told in the exchange (L122).
