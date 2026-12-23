# What a second operand said, and a literal table's rows

2026-12-23. Three right programs refused, from the lists of the workers on Go's library ([golib-encoding](golib-encoding-2026-12-22.md) refusal 1, [golib-crypto](golib-crypto-2026-12-22.md) fault 3) and one found beside them.
[orconst](orconst-2026-12-23.md) said the first two were already mended: it had asked them of known numbers, where staging answers. Asked of a value known at run time, both stood.

## 1. After `a && b`, what b's call answered was forgotten

```oro
if Rat.Sign(a) != 0 && Rat.Sign(t) != 0 { … Rat.Quo(Rat.Inv(a), t) … }
```

`a && b` is `if a { b } else { false }`. The answer of b's call is t's sign, said where the call is made, in the arm. The prover read the condition whole and knew of the arm's *values* their sets (orconst's rule, c ⇒ φ), and nothing of what its *statements* say. They are known under the same condition, for the same reason: an arm is
come to exactly where its condition held, and then all of it has run ([ir/prove.go](../../ir/prove.go), `stated`).

## 2. `array { k, k }` said nothing of its rows' lengths, unless they were numbers

t(i) is the i-th written, so len(t(i)) is that one's length, known or not. Where all are one term it is that term; where not, one of them by i, and nothing at an index the table has not.

## 3. Two tables of bytes in one table were not a table of tables of bytes

`need(array { k, l })`, with `need(t ∈ Array(Array(0..255)))`, was refused, in main too, where `array { k, k }` was accepted. A claim says row x of a literal as a choice, (x = 0 ? k : l), and a read or a length *of a choice of tables* was read as nothing. The law is
(c ? a : b)(j) = c ? a(j) : b(j), and the same of `len` (`ofChoice`).

**What was thrown away**: a table of the rows' cases for a claim's t(i), written first and wanted by no program once the law was there.

`TestWhatASecondOperandSaidIsKnown` and `TestALiteralsRowsAreTheOnesWritten`: seventeen programs, each true claim beside one too much, with `PlantArmsClaimsForgotten`, `PlantEntrysLengthANumber` and `PlantChoiceOfTablesUnread`.

**Left**: of more than eight rows of different lengths, nothing is said of the length of one whose index is not known.

## Paid and bought

| | |
|---|---|
| compile time | a program of 2,709 lines 20.7 s, and 20.7 before |
| run time, code size, emitted text | the merge's check says; no program asked changes |
| refusals | the three above are accepted |
| compiler lines | 105 |
| rule made less general | none |
