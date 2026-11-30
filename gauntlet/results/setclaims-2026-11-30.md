# A header's set is a claim, whatever it is a set of: 2026-11-30

[ADR 0197](../../docs/decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md), the book's findings 176–179: false
claims accepted, two of them a read past a table's end compiled. Ahead of the plan (assessment-2026-11-16 §3.4).

## 1. How it was found

A test of ztable's, *an export's table of words is the words', and a sum past them is refused*, had been refused by
finding 174, a defect of its own. mapstrings fixed 174, the program compiled, and printed 2⁶³ out of a function whose
header says `Array(go.Word)`. Asking what decides that header gave four sets nothing did.

## 2. The algebra

{x ∈ P} f {f(x) ∈ R}: who owes P may assume R. A premise unowed and a conclusion assumed is no rule at all.

| program (Go, before) | gave |
|---|---|
| `g(v ∈ -2^63..2^63-1) (r ∈ Int) ensure r <= 2^63 - 1 { v }`, called with 2⁶³ + n | `t[9 - (2^63 - 1 - r)]` proven, t[10 + n] read of a table of 10 |
| `f(b ∈ Array(0..9) linear) (r ∈ Int) ensure r <= 9 { b[0] }`, lent 500s | `h[f(t)]` proven: *index out of range [500] with length 10* |
| `f(m ∈ Map(Int, 0..9)) …`, of a map holding 500 | the same |
| `f(n ∈ 0..1000) (Array(0..9)) { array { n } }` | 500 |
| `f(n ∈ Int) (go.Word) { n }` | 2⁷⁰ |
| `f(b ∈ Array(0..9) linear, v ∈ 0..1000) { b[0] := v }` | 500 left in b |

- **The whole word.** A mark for a range covering it was not made (`coversWord`), and one made elsewhere was proven by
  saying so (`provenIn`): *every `int` value is held in its word*, true of ADR 0026's `int` and of no `Int` since ADR 0147.
- **A target's name of a range** is a manifest set, and the header's claims were made as the file is read, before a target
  is known. They are made where the contracts are installed.
- **A buffer's elements** are owed by ADR 0170's formula, read where the buffer stands; **a map's values** by the same
  formula of vals(m) = m ∘ keys(m), a term of the claim alone, whose IR fact is the map's values' interval.
- **A result's** are decided by the IR's element interval at each yield, then by the logic with the formula its `ensure`.
  A rule in the result is its extension (ADR 0115). The zero of a slot no constructor selected is no value.

## 3. What it met

- **A lending definition of no lowering of its own** (`os.ReadAt`, whose value is a count and a sum): each buffer's claim
  is decided on the body's projection, π_j ∘ body.
- **A dropped value's range** was owed by the logic alone, which has no interval of a loop's result: `ignore(os.WriteFile(…))`
  was refused on windows, whose error is now what its name says, 0..2^32-1. It is decided where the range was.
- **A kept definition's component** was in no set at its call: windows' `readinto (0..2^48 × error)`. Its header's, which
  its definition is held to, is the triple's post for each component.
- **Typing's type was read for the header's** (finding 179): a kept result's hull was met with the range typing unified
  for it, one value's where that is narrower. `readfile (Array(0..255) × error)` was then in 1..2^32-1, its failure's, and
  what follows a file that was read was proven of nothing. Found by 21 lost flags in `pe`'s text, before it was a program's
  wrong answer: unstated results had been guarded since p8-2026-11-15, and windows' os stated none.

## 4. What failed first

- the first refusal of an element claim refused `os.ReadFile` on every target, the unselected slot's zero read as ⊤;
- a host's whole-word parameter marked: windows' `decimal` refused a popcount held above the word, which its fit branches
  on. A host's call is a sink, so its representation owes it;
- `lentSig` gave `(b' ∈ Array(V) linear)` two results;
- three tests in `cmd/gen` had a table of words as a sink; a host's parameter is one now.

## 5. Faults

`core.PlantWholeWordUnowed` and `emit.PlantLentElementsUnowed`, `PlantMapValuesUnowed` (each compiles the read past the
end), `emit.PlantManifestSetOpaque`, `ir.PlantTableResultUnclaimed` (accepted), `core.PlantHoistedRangeByLogic` (refused),
`ir.PlantKeptTypingResult` (another answer); `cmd/build`'s `setclaim_test.go`.

## 6. Not built

- A table of tables' and of tuples' elements; a sum's payload at a parameter; both owed at no call and decided at no
  definition, and assumed by no body.
- A result's claim on a definition over a sum (`fn f(m ∈ Option(0..9)) (0..9)`), refused as one over a function: a sum is
  finitely many cases, and the claim is decided case by case.
- A lent buffer's claim on a definition over a function parameter (lib/bytes' `put`), an instance's.
- `decimal` of a value in U past the signed word on windows, refused.

## Paid and bought

| | |
|---|---|
| bought | no header's range, table's, buffer's or map's set is assumed and not owed, or stated and not decided |
| refusals | more: false claims; a whole word's argument not proven; an export's table of words not proven in it, under `-checked` too. Fewer: none |
| emitted text | 13 windows programs: the empty table of `readfile` a byte's allocation (10), a dead test of `ignore`'s (1), a name (1), `pe` with a kept component's set at its calls, twenty flags more (1) |
| proofs | 14,881 of 14,933 operations and 2,051 of 2,363 loops, the corpus as it was |
| compile time | serial, three runs, before and after: `freq` on windows 13.8–14.0 s and 13.9–14.0, on Go 6.4–6.6 and 6.5–6.8, the JSON tree 1.52 and 1.51–1.52 |
| language | no word; windows' `os` states four results |
