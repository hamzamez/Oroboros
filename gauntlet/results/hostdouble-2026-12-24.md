# The host's double is a set of its own

2026-12-24. ADR 0086 decided it; numbers.md §6.3 is its specification. Asked for by three of the browser's workers.

```oro
use go/math
use num
fn root(x ∈ F64) (F64) { case num.of_double(math.Sqrt(x)) { 'some(r) -> r; 'none -> 0.0 } }
```

## What was wrong

Every host function that answers a double said `F64`, and a host's double may be NaN or an infinity, which are in no F64. A dataflow pass found where such a value met the language's arithmetic or order and refused it there. It missed three places:

- **`==`**: `y == y` was true in the source's reading and false at NaN;
- **an answer**: `fn f(x ∈ F64) (F64) { math.Sqrt(x) }` was taken, its header false;
- **what is stored**: an `F64` in a record or a table could be NaN.

And it gave no way out: a program had no means of asking whether it held a number.

## The sets

| | |
|---|---|
| `go.float64`, `js.number`, `java.double` | IEEE's values: F64's, NaN, ±∞, and two zeros |
| F64 ⊆ it | an axiom in each target's file: a number is given to the host as it is, an integer as `round(F64, n)` |
| `num.of_double : go.float64 → Option(F64)` | none at NaN and ±∞; −0 read as 0 |

The same shape as a host's string: `String ⊆ go.bytestring`, and `go.text` back. So the rule needs no pass. The set is said once, on the declaration, and an operation of the language asks its operands' sets, refusing a host's double with the way back:

> `go/math`.Sqrt(x) is the host's go.float64, which may be NaN or an infinity and is no number until it is read as one: `case num.of_double(…) { 'some(x) -> …; 'none -> … }`, or the host's own operations

The decode is written in the library over two declarations of each target, `finite` and `f64`, the second's `where` the first. A host's double is held as F64 is, so it costs one test.

## Which answers are F64's

A declaration keeps `F64` where its documentation says the answer is finite: Go's constants, `rand.Float64`, a duration's seconds; `Math.PI`, `Math.random`; WebIDL's `double`, which is the finite ones, where `unrestricted double` is `js.number`. A `Float64Array` read back is of `js.number`.

## What it found: a table was of its first entry's set

`if c { s } else { h }` of a `String` and a host's string is a host's string, since the larger set holds both. A table's element was its first entry's:

```oro
fn pick(s ∈ String, h ∈ go.bytestring, n ∈ 0..3) (String) { array { s, h }[n % 2] }     // was taken: any bytes, as text
```

In main since 2026-10-01, on Go. The same through what is stored in a `var`, a product's column, a map's value, a table in a table. A table's element is now a join as a choice's result is (types.md §3.2), and the IR's verifier asks each entry of it. The two rules guard each other: with the first one's fault planted, the second refuses.

The old pass, which followed host's doubles through the IR, had the case of a loop whose first value is a number and whose rounds are the host's. The join gives that value the host's set, and an operation of the language on it is refused in one sentence, naming the operation.

## Checked

- `TestAHostsDoubleIsNoNumber`: 23 programs, each false one beside a true one of its shape; `TestATablesElementHoldsItsEntries`: 12. Each has its planted fault.
- √2, √−1, +∞, −0 read by one program on Go, Java and JavaScript: `1.41…`, none, none, `0`, on all three. A map, a variant and a table of the host's doubles run on the three.
- Every hand declaration against its host; the browser's 8,763 members against WebIDL and TypeScript.
- The corpus on four targets: two programs refused, `table/dot` and `native/filter-go`, whose headers said `F64` of a sum Go computed. Each now says `go.float64`.
- Ten pages of the browser were refused, which my sweep had not in its list and the check found: `Math.floor`, `parseFloat`, a video's time answer `js.number`. `js.safe` and `js.word_of` take one now, `js` has its own `f+`, `f*` and the rest as Go and Java have, and six headers say `js.number`.
  An integer in a table of doubles is a double, as at a parameter.

## Paid and bought

| | |
|---|---|
| declarations changed | 885 lines: 177 on Go, 24 on JavaScript, 33 on Java, 662 of the browser's |
| compiler | 216 lines added and 155 taken away, tests aside; one analysis deleted, the taint |
| surface | `num.of_double`; three sets of the hosts'. No word |
| refused now | a host's double as a number, anywhere; a table of two sets read at the smaller |
| emitted text | none changed but where a header did |
| compile time | not measured |
| not built | windows' double: no declaration there answers one its rounding does not prove. The directed modes and `sqrt` as realizations, as before |
