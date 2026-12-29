# Raylib's walls 46 to 50

2026-12-29. Five programs from the raylib session: two that compile too slowly, three refused wrongly. Each is a small program there (`walls/`), and a test here.

## 46: numbers made of numbers

Products of complex numbers, each put into the next. A value is one node of a graph, and the prover read it as the tree the graph stands for: a product has four uses of the one before, so each step cost four times the last.

| products | before | now |
|---|---:|---:|
| 7 | 0.83 s | 0.75 s |
| 8 | 2.2 s | 0.77 s |
| 9 | 9.5 s | 0.83 s |

Two halves. Within one reading, what a value was read as is kept (`lin`, ir/prove.go), keyed by the value and the point it is read at. And a name in which other names are written out grows as the tree does, so past 1,024 bytes a term is named by its digest, the same term by the same name. (Go, empty store, beside a running check: the ratios are what to read. The last column of "before" is this compiler with the first half off.)

## 47: letters drawn by chance

A font is held for the whole program and drawn where five numbers of the game say so. Whether the font is given up on every path was asked by walking the paths, and a path remembered the choices around every *use* of the font. A use changes nothing about who gives it up. So the walk that goes first, and knows less, now remembers only what chose a call that takes it, or where another name of it leaves the arm.

| numbers | before | now |
|---|---:|---:|
| 5 | 6.9 s | 2.7 s |
| 7 | 7.4 to 10 s | 1.2 s |
| 9 | over 90 s, stopped | 1.2 s |

Forgetting adds paths and takes none away, so what the first walk accepts holds of every path; what it refuses is walked again knowing all of it. On 12,000 random functions the verdicts are the same with the rule and without.

## 48: a table by a rule of no entries

`sum(array { 0 : _ ∈ 0..-1 })` was an internal error: with no entry there was nobody to ask whether the entries are numbers. An empty table's entries are of every set.

## 49: a table of records made in a loop's arm

`else -> { var t := array { ZERO : _ ∈ 0..1 }; t[0] := at(i); …; again(i + 1) }` was refused, "a table of elements of one shape is given a record". A buffer learns its elements' shape from its first store wherever it is made; an arm that goes round again was read by another walk of the evaluator, which did not know that.

## 50: a result by a rule that calls what loops

`array { if k < 10 { c[k] } else { 0 } : k ∈ 0..19 }`, c's entries by a function with a loop, was refused: "not decided: a loop in a formula". The rule has no formula, but the table it makes has facts, so where the claim is asked the table is made in a region of the proof's own, which nothing runs. A result one past the set is refused as it should be.

## Not done

- **51**, `round(num.F32, 640 - x * 0.5)` of a host's float: the inside of a rounding computed exactly, step 2 of [numbers.md](../../docs/spec/numbers.md).
- **15**, the invariants sought for a whole game: 40 to 60 s, not looked at again.

## Paid and bought

| | |
|---|---|
| compiler | about 110 lines |
| language | nothing changed |
| emitted text | the corpus's owed to the emission step |
| refused less | 48, 49, 50 |
| tests | `TestATermOfTermsIsReadOnce`, `TestALongTermIsNamedByItsDigest`, `TestWhatChoosesAReadingIsForgotten`, `TestAnEmptyRuleIsATable`, `TestABufferOfALoopsArmLearnsItsShape`, `TestARuleThatLoopsIsInItsSet`, each with its fault |
| a test mended | `TestWhatIsTakenIsAskedOnce` drew, twice in ten, no loop its fault could be seen in; it now draws until it has one |
| compile time of the corpus | owed |
