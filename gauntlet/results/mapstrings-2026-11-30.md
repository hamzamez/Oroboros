# A map keyed by strings, and a read bound where it is written: 2026-11-30

[ADR 0189](../../docs/decisions/0189-a-table-is-represented-position-by-position.md) item 7 for K = ℤ and Σ\*, the plan's
item 9 (assessment-2026-11-29 §5), and the book's findings 173 and 174.

## 1. The algebra

A map is a finite partial function K ⇀ V, and its domain condition k ∈ dom m is decided by Δ_K. So K may be any set with
a diagonal, and each operation asks one thing of it: read, insert and `len` a dictionary whose equality is Δ_K; `keys` the
order of K; `==` the two. A hash serves a dictionary when x = y ⇒ h(x) = h(y): h factors through the quotient by Δ.

| | Go | JVM | JavaScript | LLVM layer |
|---|---|---|---|---|
| the dictionary | `map[string]V` | `HashMap` | `Map` | the table of cells |
| its equality is Δ | yes | yes | yes | `eq_string`, beside FNV-1a's fold of the bytes |
| the order (`keys`) | Go's `<`, UTF-8's | a comparator by code point | a comparator by code point | the bytes', a heap |
| `==` | `maps.Equal` | `equals` | `lib/eq`'s term | `lib/eq`'s term |

**A key is held by its address** on the LLVM layer (ADR 0084: an address is an integer), which its cell of the table of
words can hold, and a string there is never released, so the address is one's for as long as the map is. **A value that is
no integer** is held by an injection into the words and read by its retraction: a Boolean's 0 and 1, a string's address,
for a key of either kind. A map of strings had not compiled there at all.

**|dom m| is a cell.** A map's `len` counted the flags of every slot, and ADR 0121's capacity asks `len(m) < c` at each
insert, so counting the words of a file was quadratic in the map's capacity: 2,000 bytes took 2.6 s. An insert of a new
key adds one to the table's last cell. JavaScript's object counts its keys by listing them, the same cost: a `Map`, 1.4×
slower at a lookup (17 ms against 12 for 474,333 words), has `size`.

**`keys` gathers and sorts in place** by a heap where it counted each key's rank, n·slots comparisons.

**A count kept in a map is bounded.** `trip.go`'s theorem on a table's cells took each stored value as fresh, w ≤ F, or as
an increment of a cell, w ≤ e + δ. `(some(n) -> n; none -> 0) + 1` is both, w ≤ max(F, e + δ), the max-plus form of which
those are the two ends, and the induction is the one it was: M_{k+1} ≤ max(M_k + δ⁺, F). A map's read is a read of its
cells, 0 where the key is absent. On the LLVM layer, whose map is a table after the decision, the read's payload is
ascribed the fact the decision gave it.

## 2. A read bound where it is written (findings 173, 174)

- **β reads through the λ a loop applies.** A read inside a λ runs where the λ is applied, so `readsBoundTable` stops
  there; a loop, an allocated rule and a definition over the table apply theirs where they stand. `s = sum(t); t[0] := 1;
  s` was refused by linearity, a correct program. `runsRead` follows what is run, and nothing a definition hands back: a
  static pair over a table still fuses.
- **`keys(m)` and an allocated rule that is the buffer are reads** of it and not moves.
- **A table is named before it is read**: (E i), E no variable, is (let E (fn (t) (t i))), so `squares(12)[7]` is an index
  that owes its domain as any does, where it reached lowering unchecked and was refused there.

## 3. What failed first

- the first `runsRead` took a definition over a table for one that reads it, and `smooth`, a gauntlet program, was bound
  where it fuses: what a definition answers as a function runs nothing;
- it took a mark's name (`#rec`, `again`) for a variable's, and the window procedure's record was let-bound whole;
- the condition inlined at β grew `normalizeStep`'s frame past Ω's stack: a call now, its frame its own;
- the first `size` claimed ≤ 2⁴⁶, past windows32's largest table: ≤ len(t), which every triple bounds;
- a map read where it is made, `counts(3)[3]`, was named under its eliminator and read as a table: the map is named around
  the two.
- a test of the last step had passed for a wrong reason: *a sum past an export's table of words is refused* was refused by
  finding 174 (`sums(…)[2]`, at lowering), and its fault "seen" by the same. The table named, the program compiled, and the
  full check found it. The refusal and `PlantBoundaryClassFree` are now an export's, the reason read
  (`cmd/gen`'s `TestAResultTablesFaults`). Why it compiled is a defect of its own, a claim nothing decides, and the next
  step's.

## 4. Faults

`js.PlantStringKeysInherit` (`toString` found), `emit.PlantKeysMove`, `ir.PlantMapKeyUnchecked`,
`ir.PlantMapElemUnread`, `ir.PlantElemFreshOrStep`, `ir.PlantMapReadFactLost` (the count unproven),
`core.PlantLoopReadMoved`, `emit.PlantRuleMove`, `emit.PlantAppliedTableLeft` (refused). The differential case
`map-strings`; the programs `examples/map/words.oro` and `examples/table/pascal.oro`.

## 5. Measured

`words` over this repository's documents, 3,066,677 bytes, 474,333 words and 13,167 distinct, one output on four hosts:

| Go | windows | JVM | Node |
|---|---|---|---|
| 148–155 ms | 157–182 ms | 405–425 ms | 631–660 ms |

The whole process, under another check's load; windows 1.06× Go, its table sized for 2²⁰ keys.

## 6. Not built

- A Boolean's and a product's key, refused by name. K₁ × K₂'s dictionary is K₁'s and K₂'s, curried or hashed together.
- A map's values past the word (item 1's ladder for V), and an F64's on the LLVM layer.
- The gauntlet's word count (G4) and G3's tally on windows, which this unblocks: each needs its C reference.
- JavaScript's `len` of a map keyed by integers, still a listing of its keys.
- A segment of a buffer bound and then stored over, `x = t[0:2]; t[0] := 1; x[0]`, refused: the author writes `alloc`.
- A map's read bound to a name before a store, `r = m[5]; m[5] := 2; case r { … }`, refused as an index (finding 175).

## Paid and bought

| | |
|---|---|
| bought | a map keyed by strings on every target, with string and Boolean values on the LLVM layer; `len` in one load there; a count in a map proven; findings 173 and 174 |
| emitted text | 10 windows programs: 2 whose map has a count cell, 8 whose big integers read a table where it is written, the same lines in another order, the same time (popcount 45–49 ms against 46–49) |
| proofs | none lost; with the new programs 14,881 of 14,933 operations and 2,051 of 2,363 loops, the 12 new loops left all `words`' (its scans, and on windows its map's) |
| compile time | `readCrosses` at each redex whose argument is no λ; not measured apart |
| language | no word; a key's set is larger by one |
