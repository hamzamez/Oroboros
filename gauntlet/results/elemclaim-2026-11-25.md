# A table's set is owed at a call (ADR 0170, the book's finding 135)

Date: 2026-11-25. A false claim accepted, found writing the book's §15.3 in
[tableset](tableset-2026-11-25.md), taken ahead of callbacks-buffer-research's step 2 (CLAUDE.md:
a wrong answer, wherever found, goes ahead of the plan).

## The law

f with a parameter t ∈ Array(lo..hi), applied to a, owes ⟦a⟧ ∈ Array(lo..hi), which is
∀ k ∈ 0..len(a) − 1 : lo <= a(k) <= hi: the formula tableset assumes in a body, now an obligation at
the call. Every table value's element interval in the IR's analysis contains every element (array
smashing), so el(a) ⊆ [lo, hi] implies the formula, whatever a is: a literal, a rule, a build, a
host's buffer, a segment.

## What was found

At HEAD f769a42a, `fn g(t ∈ Array(0..9)) (Int) { len(t) }`:

| argument | before | now |
|---|---|---|
| `array { 3, 10 }` | **accepted** | refused: *g takes a table in Array(0..9), and an element of `array`(3, 10) is not proven in 0..9 at a call* |
| `alloc(array { 3, 10 })` | **accepted** | refused |
| `array { k + 10 : k ∈ 0..3 }` | **accepted** | refused |
| `alloc(array { k + 10 : k ∈ 0..n - 1 })`, n ∈ 1..5 | **accepted** | refused |
| a parameter `u ∈ Array(0..20)` | refused by the type checker's containment | the same |
| `array { 3, 9, 0 }`; a build storing `(s + i) % 10` | accepted | accepted, proven on the IR |

ADR 0154's sort claim went to the type checker, which compares sorts and reads a literal's or a
rule's elements as an unranged `int`. No program in the corpus had a false one: every claim it
carries is now proven.

## What was built

1. **`emit/elemclaim.go`**: `ElementsClaim`, the formula a table claim owes; `ElementsOf`, which
   reads it back exactly, the table compared under the binder (a residual is locally nameless, the
   same table #0.0 outside the λ and #1.0 inside), since a program's own `where` of that shape may
   read another table under a's range.
2. **`emit/bigrep.go`**: `TypingWheresAsMarks` puts the formula's where-mark beside the typing mark;
   the checker keeps the sort. `emit/requires.go`: `hasRangeMarks` counts an element claim, so the
   IR's route runs for it; the refusal says what was claimed.
3. **The IR's route** (`ir/require.go`, `ir/lower.go`): `Options.Elements`, set only by the
   decision's own lowering, lowers each claim's table where its mark stands, in value position and in
   a tail (`elementClaim`), speculatively, rolled back as an assumption is, a rule as its
   allocation; `provenElements` decides on the values' element intervals; `Canonicalize` renumbers
   the element marks with the range marks; a residual that lowers only after `FlattenProducts`
   decides its claims there (`elementsFlattened`), paired back by walk order with each pair's label
   and ends checked.
4. **Tests**: `TestATablesSetIsOwedAtACall` (emit): the four false programs refused, two true ones
   accepted, a build beside a table of pairs accepted; **THE PLANTED FAULTS**
   `PlantElementClaimUnowed` (the four accepted again), `PlantElementsByIROff` (the build refused by
   the logic alone) and `PlantElementsUnflattened` (the table-of-pairs program refused).
5. **The book**: §15.3's refusal at the call; finding 135 fixed. **ADR 0170**; refinements.md §5.

## What failed first

- **The IR's route never ran**: `DischargeRequires` calls it only where `hasRangeMarks`, and the
  claim is a where-mark.
- **The formula did not match itself**: compared by `Equal` after `Body()`, which opens the λ's own
  binder and leaves the outer table at #1.0 where the set wrote #0.0.
- **Every claim looked unproven**: the element marks were recorded before `Canonicalize` renumbered
  the values, and only the range marks were remapped.
- **A claim on a call in tail position** was never lowered: `tail` reads a where-mark's body without
  `value`, so the claim's lowering is one helper both call.
- **The emission step refused 4 programs (9 runs)**: pe and codecs pass a segment, a rule the IR
  lowers only as an allocation; freq on windows stores pairs, so its residual lowers only after
  flattening, and one unlowerable copy had failed the whole route, every range mark's decision with
  it. Each is answered above; the emission step then byte-identical.
- **The full check failed two tests and one chapter**, all windows programs meant to be refused
  for their types (`x.null()` where an Option is wanted, 0.5 + 0.5 where an Int is): an ill-typed
  residual does not lower, so `win/print.write`'s claim on `u = str.utf8(s)` fell to the logic,
  which knew nothing of a host's table result, and its refusal came first. A host's table result is
  its declared set (ADR 0022), as an integer result's is: assumed at the `let`, its witness a store
  indexed by `go.bytes_of_string`'s bytes, refused under `PlantTableSetUnassumed`.

## Paid and bought

| | |
|---|---|
| compile time | gen serial and alternating, five runs each against f769a42a: crc32 on Go 135–140 ms (138–160), pe on Go 1,484–1,505 (1,483–1,551), codecs on Go 179–203 (183–194 after the first), wc-nested on Go 3,459–3,499 (3,446–3,626), freq on windows 29.5–40.1 s (27.9–32.8 s; its claims decided on a second, flattened lowering, about 6% at the minima, both spreads wide); outputs identical |
| run time, code size | none: emission byte-identical on all 864 runs |
| proofs | 12,660 of 12,714 operations and 1,600 of 1,902 loops, unchanged |
| refusals changed | a table argument whose elements are not proven in its parameter's set is refused at the call, four false programs; none in the corpus |
| compiler lines | `emit/elemclaim.go` 110, `ir/require.go` +100, `ir/lower.go` +55, `emit/bigrep.go`, `emit/requires.go`, `ir/print.go`, `core/term.go` a few each; tests +45 |
| documents | ADR 0170; the book's §15.3 and finding 135; refinements.md §5, a host's table result |
| a rule made less general | none |
