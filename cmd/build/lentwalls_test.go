package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// RAYLIB'S WALLS 66 TO 68 (lentwalls-2027-01-02): what a function compiled once is told of a table it is lent, what is opened where that is not enough, and what is put in the place of its call.

// countedIn counts in a table it lends: what t holds goes up by one at each round, and its header says where it ends.
const countedIn = `use io
fn within(v ∈ Int, hi ∈ 0..999) (0..999) { case { v < 0 -> 0; v > hi -> hi; else -> v } }
fn mixed(a ∈ 0..99, b ∈ 0..99) (0..999) { c = within(a * b / 7 + a, 99); d = within(c * b / 5 - a, 99); within(c * d / 9 + b, 99) }
fn step(t ∈ Array(0..99) inout, k ∈ 0..3) (0..99) where len(t) == 3 {
    a = if k > 0 { t[k - 1] } else { t[2] }
    t[1] := (a + 1) mod 100
    a
}
export fn main() {
    var t := array { i : i ∈ 0..2 }
    s = loop i = 0, s = 0 { i >= 60 -> s; else -> { a = step(t, 0); b = step(t, 0); again(i + 1, within(mixed(a, b) + mixed(b, a) + mixed(a, a) + mixed(s, b), 99)) } }
    io.print_line(if s > 50 { "more" } else { "less" })
}
`

// rowCountedIn counts in a field of a table of rows.
const rowCountedIn = `use io
set Row = record { on ∈ Bool, n ∈ 0..99 }
fn mixed(a ∈ 0..99, b ∈ 0..99) (0..99) { c = (a * b / 7 + a) % 100; d = (c * b / 5 + a) % 100; e = (c * d / 9 + b) % 100; (c + d * e) % 100 }
fn step(t ∈ Array(Row) inout, k ∈ 0..2) (0..99) where len(t) == 3 {
    a = if t[k].on { t[k].n } else { t[2].n }
    b = (a * a + 3 * t[0].n + 7) / 9
    t[1] := record { on : b % 2 == 0, n : (a + 1) mod 100 }
    (a + b) % 100
}
fn all(t ∈ Array(Row)) (0..297) where len(t) == 3 { loop i = 0, s = 0 { i >= 3 -> t[0].n + t[1].n + t[2].n; else -> again(i + 1, (s + t[i].n) % 100) } }
export fn main() {
    var t := array { record { on : i == 1, n : i } : i ∈ 0..2 }
    s = loop i = 0, s = 0 { i >= 60 -> s; else -> { a = step(t, i % 3); b = step(t, 1); again(i + 1, (mixed(a, b) + mixed(b, a) + mixed(s, b) + all(t) + all(t)) % 100) } }
    io.print_int(s)
}
`

// lentRows asks how long a table of rows is after a function was lent it.
const lentRows = `use io
use os
set Moth = record { p ∈ -100..100, u ∈ -100..100, alive ∈ Bool, rest ∈ 0..2000 }
fn older(n ∈ 0..2000) (0..2000) { if n < 2000 { n + 1 } else { 0 } }
fn step(dark ∈ Array(Moth) inout, k ∈ 0..2, by ∈ 0..9) (0..2000) where len(dark) == 3 {
    loop i = 0, s = 0 {
        i >= 3 -> s
        else -> {
            m = dark[i]
            dark[i] := record { p : if i == k { -m.p } else { m.u }, u : m.p, alive : !m.alive, rest : (m.rest + 1) % 2000 }
            again(i + 1, if s + by < 2000 { s + by } else { 0 })
        }
    }
}
fn seen(dark ∈ Array(Moth)) (0..3) where len(dark) == 3 {
    loop i = 0, n = 0 { i >= 3 -> n; else -> again(i + 1, if dark[i].alive && dark[i].rest > 3 && n < 3 { n + 1 } else { n }) }
}
export fn main() {
    var dark := array { record { p : i, u : 2 * i, alive : i == 1, rest : 0 } : i ∈ 0..2 }
    s = loop f = 0, s = 0 {
        f >= 7 + len(os.Args()) % 2 -> s
        else -> {
            a = step(dark, f % 3, 3)
            b = if dark[0].alive || dark[1].alive || dark[2].alive { seen(dark) } else { 0 }
            again(f + 1, (s + a + b) % 1000)
        }
    }
    io.print_int(s)
}
`

// oneNarrowPlace has a claim of one place of a menu, which one of three functions writes.
const oneNarrowPlace = `use io
use os
fn stepped(s ∈ Array(0..99) inout, by ∈ 0..9) (0..99) where len(s) == 4 {
    loop i = 0, all = 0 { i >= 4 -> all % 100; else -> { s[i] := (s[i] * 3 + by + i) % 100; again(i + 1, (all + s[i]) % 1000) } }
}
fn told(menu ∈ Array(-1000..1000) inout, k ∈ 0..1, n ∈ 0..99) (0..1) where len(menu) == 4 {
    menu[0] := if k == 0 { 9 - n / 11 } else { n / 10 }
    menu[2] := (menu[3] + 1) mod 60
    menu[3] := menu[2]
    if menu[3] > n / 3 { 1 } else { 0 }
}
fn within100(d ∈ -100..100) (0..10000) { d * d }
fn sum(a ∈ 0..99, b ∈ 0..99) (0..99) { c = (a * b + 7) % 100; d = (a + 3 * b + c) % 100; (c * d + a) % 100 }
export fn main() {
    var menu := array { 0 : _ ∈ 0..3 }
    var s := array { i : i ∈ 0..3 }
    n = len(os.Args()) % 2
    r = loop f = 0, r = 0 {
        f >= 9 -> r
        else -> {
            a = stepped(s, 3)
            b = stepped(s, f)
            k = told(menu, f % 2, sum(a, b))
            j = told(menu, 1, sum(b, a))
            x = (f * 11 + n) % 50
            d = within100(x - menu[1])
            menu[1] := x
            menu[0] := 0
            again(f + 1, (r + d + k + j + menu[0] + 1000) % 100)
        }
    }
    io.print_int(r)
}
`

// putBack has a function that is put back at its calls, each of which gives it 0.
const putBack = `use io
use os
fn step(t ∈ Array(0..99) inout, k ∈ 0..3, n ∈ 0..9) (0..99) where len(t) == 3 {
    a = if k > 0 { t[k - 1] } else { t[2] }
    b = if n > 4 && k > 1 { t[k - 2] } else { 1 }
    t[2] := (a + b + n) % 100
    loop i = 0, s = 0 { i >= 3 -> s % 100; else -> again(i + 1, (s + t[i] * 7) % 1000) }
}
fn half(d ∈ 0..1) (0..99) { 99 * d }
export fn main() {
    var t := array { 7, 1, 9 }
    n = len(os.Args()) % 5
    s = loop i = 0, s = 0 { i >= 9 -> s; else -> { a = step(t, 0, n); b = step(t, 0, i); again(i + 1, (s + a + b + half(t[1])) % 1000) } }
    io.print_int(s)
}
`

// blockStores stores into a table that a function was lent and has handed back, in a definition called once.
const blockStores = `use io
use os
fn strike(bodies ∈ Array(-1000..1000) inout, j ∈ 0..255, by ∈ 0..9) () where len(bodies) == 1024 {
    loop i = 0 { i >= 4 -> (); else -> { bodies[4 * j + i] := if by > 0 && bodies[4 * j + i] > by - 1000 { bodies[4 * j + i] - by } else { bodies[4 * j + i] }; again(i + 1) } }
}
fn boom(bodies ∈ Array(-1000..1000) inout, blasts ∈ Array(-1000..1000), frame ∈ 0..2^23, told ∈ Array(-1000..1000) inout) () where len(bodies) == 1024 && len(blasts) == 64 && len(told) == 12 {
    loop c = 0, any = false {
        c >= 16384 -> { told[3] := if any { 1 } else { 0 } }
        else -> {
            now = blasts[c / 256] > 5 && blasts[c / 256] + 4 == frame
            j = c mod 256
            hit = now && bodies[4 * j] > 3
            strike(bodies, j, if hit { 3 } else { 0 })
            again(c + 1, any || now)
        }
    }
}
fn mark(told ∈ Array(-1000..1000) inout, by ∈ 0..9) () where len(told) == 12 {
    loop i = 0 { i >= 12 -> (); else -> { told[i] := if told[i] > 900 { 0 } else { told[i] + by }; again(i + 1) } }
}
export fn main() {
    var bodies := array { i % 1000 : i ∈ 0..1023 }
    var told := array { 0 : i ∈ 0..11 }
    blasts = array { i : i ∈ 0..63 }
    loop f = 0 { f >= 20 + len(os.Args()) % 2 -> (); else -> { mark(told, f % 3); mark(told, 1); boom(bodies, blasts, f, told); again(f + 1) } }
    s = loop i = 0, s = 0 { i >= 1024 -> s; else -> again(i + 1, (s + bodies[i] + 1000) % 10007) }
    io.print_int(s)
    io.print_int(told[3])
}
`

// openedOf runs src with each definition's body apart, and is how many of them were opened.
func openedOf(t *testing.T, src, target, want string) int {
	t.Helper()
	was := eval.Bodies.Opened.Get()
	if got, err := runOn(t, src, target); err != nil || got != want {
		t.Errorf("on %s it prints %q, want %q: %v", target, got, want, err)
	}
	return eval.Bodies.Opened.Get() - was
}

func TestALentTableStaysInItsHeadersSet(t *testing.T) {
	closing(t)
	for _, c := range []struct{ what, src, want string }{
		{"a table that is counted in", countedIn, "less"},
		{"a field of a table of rows that is counted in", rowCountedIn, "76"},
		{"how long a table of rows is", lentRows, "79"},
	} {
		if n := openedOf(t, c.src, "go", c.want); n != 0 {
			t.Errorf("%s: %d bodies are opened, and its header says what its caller asks", c.what, n)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what, src, want string
		fault           *bool
	}{
		{"a table that is counted in", countedIn, "less", &eval.PlantRowUnbounded},
		{"a field of a table of rows that is counted in", rowCountedIn, "76", &eval.PlantRowsSetUnsaid},
		{"how long a table of rows is", lentRows, "79", &ir.PlantLentLengthUntold},
	} {
		*c.fault = true
		ir.PlantHandedBackByItsWord = c.fault == &ir.PlantLentLengthUntold // the call's own row says how long what is handed back is, too
		n := openedOf(t, c.src, "go", c.want)
		*c.fault, ir.PlantHandedBackByItsWord = false, false
		if n == 0 {
			t.Errorf("%s: no body is opened with the fault on", c.what)
		}
	}
}

func TestTheNearestIsOpenedFirst(t *testing.T) {
	closing(t)
	if n := openedOf(t, oneNarrowPlace, "go", "74"); n != 1 {
		t.Errorf("%d bodies are opened for a claim about what one of them wrote", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAllBehindAtOnce = true
	n := openedOf(t, oneNarrowPlace, "go", "74")
	eval.PlantAllBehindAtOnce = false
	if n < 2 {
		t.Errorf("%d bodies are opened with the fault on", n)
	}
}

func TestABodyPutBackIsStagedOfItsConstants(t *testing.T) {
	closing(t)
	if n := openedOf(t, putBack, "go", "788"); n != 1 {
		t.Errorf("%d bodies are opened, and this asks of one that is", n)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPutUnfolded = true
	_, err := runOnMayFail(t, putBack, "go")
	ir.PlantPutUnfolded = false
	if err == nil { // "index (-1) must not be negative"
		t.Error("Go takes t[-1] in an arm no run enters")
	}
}

func TestABlockStoresIntoATableHandedBack(t *testing.T) {
	closing(t)
	fell := func() int {
		was := eval.Bodies.Fell.Get()
		if got, err := runOn(t, blockStores, "windows"); err != nil || got != "201 1" {
			t.Errorf("it prints %q: %v", got, err)
		}
		return eval.Bodies.Fell.Get() - was
	}
	if n := fell(); n != 0 {
		t.Errorf("compiled apart it did not stand, %d times", n)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHandedBackFrozen = true
	n := fell()
	ir.PlantHandedBackFrozen = false
	if n == 0 {
		t.Error("it stands with the table handed back typed as a frozen one")
	}
}
