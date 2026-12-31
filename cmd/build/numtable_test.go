package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF NUMBERS IS A TABLE OF NUMERATORS OVER ONE DENOMINATOR (ADR 0318): what is stored in it, read of it and claimed of its entries is the numbers', and two names of one storage are read at one scale.
func TestATableOfNumbers(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ what, src, want string }{
		{"a literal, given to a definition", `use io
use num
fn total(t ∈ Array(D(2, 0..1000))) (D(2, 0..10^6)) where len(t) <= 100 { round(D(2, 0..10^6), loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }) }
export fn main() () {
    t = array { 1.25, 3, 0.5 }
    io.print_line(num.decimal(total(t), 2))
}
`, "4.75"},
		{"halves stored among eighths", `use io
use num
use time
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    var b := array { 0.125 : _ ∈ 0..n }
    loop i = 1 invariant 1 <= i { i >= len(b) || i > 9 -> (); else -> { b[i] := i * 0.5; again(i + 1) } }
    loop i = 0 invariant 0 <= i { i >= len(b) -> (); else -> { io.print_line(num.decimal(b[i], 3)); again(i + 1) } }
}
`, "0.125 0.500 1.000 1.500"},
		{"a rule, and a store on a finer grid", `use io
use num
use time
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { round(D(2, 0..1000), (i + 1) ÷ 3) : i ∈ 0..n - 1 })
    var b := array { 0.5 : _ ∈ 0..n - 1 }
    loop i = 0 invariant 0 <= i { i >= n || i >= len(t) || i >= len(b) -> (); else -> { b[i] := t[i] + 0.125; again(i + 1) } }
    loop i = 0 invariant 0 <= i { i >= len(b) -> (); else -> { io.print_line(num.decimal(round(D(3, 0..2000), b[i]), 3)); again(i + 1) } }
}
`, "0.455 0.795 1.125 1.455 1.795"},
		{"two tables of two grids at one if, each made on the common one", `use io
use num
use time
set Price = D(2, 0..1000)
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 4 }
    a = alloc(array { round(D(1, 0..100), i ÷ 4) : i ∈ 0..n - 1 })
    b = alloc(array { round(D(3, 0..100), i ÷ 7) : i ∈ 0..n - 1 })
    t = if n > 3 { b } else { a }
    u = if n > 3 { a } else { b }
    loop i = 0 invariant 0 <= i { i >= len(t) || i >= len(u) -> (); else -> { io.print_line(num.decimal(t[i], 3) ++ " " ++ num.decimal(u[i], 3)); again(i + 1) } }
}
`, "0.000 0.000 0.143 0.200 0.286 0.500 0.429 0.800"},
		{"a claim of a table's entries", `use io
use num
use time
set Price = D(2, 0..1000)
fn highest(t ∈ Array(Price)) (r ∈ Price) where len(t) > 0 ensure ∀ i ∈ 0..len(t) - 1 : t[i] <= r {
    loop k = 1, m = t[0] invariant 1 <= k && k <= len(t) && (∀ i ∈ 0..k - 1 : t[i] <= m) { k >= len(t) -> m; else -> again(k + 1, if t[k] > m { t[k] } else { m }) }
}
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 4 }
    a = alloc(array { round(Price, (i * 5 mod 7) ÷ 4) : i ∈ 0..n - 1 })
    io.print_line(num.decimal(highest(a), 2))
}
`, "1.25"},
		{"what was stored a turn before, rounded again", `use io
use num
use time
set Price = D(2, 0..1000)
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    var b := array { 8.5 : _ ∈ 0..n - 1 }
    loop i = 0 invariant 0 <= i { i >= len(b) || i >= 9 -> (); else -> { b[i] := round(D(3, 0..1000), b[i] ÷ (i + 1)); again(i + 1) } }
    s = loop i = 0, s = 0 invariant 0 <= i { i >= len(b) -> s; else -> again(i + 1, round(D(3, 0..10^6), s + b[i])) }
    io.print_line(num.decimal(s, 3))
}
`, "15.583"},
		{"two parts of a row on two grids", `use io
use num
use time
set Price = D(2, 0..1000)
set Item = record { name ∈ String, price ∈ Price, kg ∈ D(3, 0..50) }
fn total(t ∈ Array(Item)) (D(2, 0..10^9)) where len(t) <= 1000 { round(D(2, 0..10^9), loop i = 0, s = 0 invariant 0 <= i && 0 <= s && s <= 50000 * i { i >= len(t) -> s; else -> again(i + 1, s + t[i].price * t[i].kg) }) }
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    t = alloc(array { record { name : "a", price : round(Price, i ÷ 3), kg : round(D(3, 0..50), i ÷ 7) } : i ∈ 0..n - 1 })
    io.print_line(num.decimal(total(t), 2))
}
`, "0.24"},
		{"a table of tables", `use io
use num
use time
set Price = D(2, 0..1000)
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    t = alloc(array { alloc(array { round(Price, (i + j) ÷ 3) : j ∈ 0..2 }) : i ∈ 0..n - 1 })
    io.print_line(num.decimal(if len(t) > 2 && len(t[2]) > 1 { t[2][1] } else { 0 }, 2))
}
`, "1.00"},
		{"lent to a definition", `use io
use num
use time
set Price = D(2, 0..1000)
fn put(t ∈ Array(Price) inout, x ∈ Price) () where len(t) > 0 { t[0] := x }
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    var t := array { 0.5 : _ ∈ 0..n - 1 }
    put(t, 2.25)
    io.print_line(num.decimal(t[0], 2))
}
`, "2.25"},
		{"a false claim of the entries", `use io
use num
use time
set Price = D(2, 0..1000)
fn highest(t ∈ Array(Price)) (r ∈ Price) where len(t) > 0 ensure ∀ i ∈ 0..len(t) - 1 : t[i] <= 2.5 { t[0] }
export fn main() () { n = if time.unix() < 0 { 1 } else { 4 }; io.print_line(num.decimal(highest(alloc(array { round(Price, i * 2) : i ∈ 0..n - 1 })), 2)) }
`, "!does not establish its `ensure`"},
		{"a grid that halves at every turn", `use io
use num
use time
set Price = D(2, 0..1000)
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    var b := array { 8.5 : _ ∈ 0..n - 1 }
    loop i = 0 invariant 0 <= i { i >= len(b) -> (); else -> { b[i] := b[i] * 0.5; again(i + 1) } }
    io.print_line(num.decimal(round(Price, b[0]), 2))
}
`, "!a number whose denominator is data is stored in a table"},
		{"0.125 is in no set of hundredths", `use io
use num
use time
set Price = D(2, 0..1000)
fn first(t ∈ Array(Price)) (Price) where len(t) > 0 { t[0] }
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 3 }
    io.print_line(num.decimal(first(alloc(array { round(D(3, 0..9), (i + 1) ÷ 8) : i ∈ 0..n - 1 })), 3))
}
`, "!is in Array(D(2, 0..1000))"},
	}
	src := map[string]string{}
	for _, c := range cases {
		src[c.what] = c.src
		targets := []string{"go", "windows", "browser", "java"}
		if c.want[0] == '!' {
			targets = targets[:1]
		}
		answersOn(t, c.src, c.want, targets...)
	}
	if !planted.Due(t) {
		return
	}
	without := func(plant *bool, what, want string) {
		if src[what] == "" {
			t.Fatalf("no case %q", what)
		}
		withFault(t, plant, src[what], want, "go")
	}
	without(&ir.PlantTablesApart, "two tables of two grids at one if, each made on the common one", "0.000 0.000 0.143 0.200 0.286 0.500 0.429 0.800")
	without(&ir.PlantStoredAsItIs, "halves stored among eighths", "0.125 0.500 1.000 1.500")
	without(&ir.PlantClaimOfEntries, "a claim of a table's entries", "1.25")
	without(&ir.PlantOnlyProvenSets, "what was stored a turn before, rounded again", "15.583")
}

// A TABLE OF ONE-FIELD RECORDS IS ONE COLUMN, claimed at the field's set wherever the table stands: under a tag it was asked to be of the record's, and refused.
func TestATableOfOneFieldRecords(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use result
use time
set One = record { name ∈ String }
fn some(n ∈ 0..9) (Option(Array(One))) { if n > 5 { 'none } else { 'some(array { record { name : decimal(i) } : i ∈ 0..n - 1 }) } }
export fn main() () { n = if time.unix() < 0 { 1 } else { 3 }; case some(n) { 'some(t) -> io.print_int(len(t)); 'none -> () } }
`
	answersOn(t, src, "3", "go", "windows")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantOneFieldIsTheRecord, src, "3", "go")
}

// A SHEET'S ROWS ARE READ BY THEIR RECORD (next/csv): a field by its column's name, wherever the column stands; what is no row of it is said with its row and column, and so is a row that ends before a field that must be there; and what is written is read back.
func TestASheetsRowsAreRecords(t *testing.T) {
	t.Parallel()
	answersOn(t, `use io
use next/csv
use result
set Spent = record { Date ∈ String, Amount ∈ D(2, -10^9..10^9), Rows ∈ 0..100, Paid ∈ Bool, Rate ∈ F64, Note ∈ Option(String), Left ∈ Option(0..9) }
fn said(s ∈ String) (String) {
    b = utf8_encode(s)
    if len(b) > 2^40 { "long" } else {
        case csv.decode(b) {
            result.'err(e) -> csv.said(e)
            result.'ok(t) -> case csv.records(Spent, t) { result.'ok(r) -> csv.text(Spent, r); result.'err(e) -> csv.said(e) ++ "\n" }
        }
    }
}
export fn main() () {
    io.print(said("Paid,Date,Amount,Other,Rows,Rate,Note\ntrue,2026-12-01,-950,x,3,1e-7,\"a, \"\"b\"\"\"\nfalse,,0.5,,100,2.50\n"))
    io.print(said("Paid,Date,Amount,Rows\n"))
    io.print(said("Paid,Date,Amount,Rows,Rate,Left\ntrue,d,1,1,1,\ntrue,d,1,101,1,\n"))
    io.print(said("Paid,Date,Amount,Rows,Rate,Left\ntrue,d,1.255,1,1,\n"))
    io.print(said("Rows,Rate,Amount,Paid,Date,Note\n1,1,1,true,,\n1,1,1,true,d\n1,1,1,true\n"))
}
`, `Amount,Date,Left,Note,Paid,Rate,Rows -950.00,2026-12-01,,"a, ""b""",true,1e-7,3 0.50,,,,false,2.5,100 no column is named Rate row 2: Rows cannot be "101" row 1: Amount cannot be "1.255" row 3 has no Date`, "go", "windows")
}
