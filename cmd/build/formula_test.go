package build

import (
	"testing"
)

// FORMULAS AND UNITS AS THEY ARE WRITTEN (lib/next/formula, ADR 0304): the numbers are known only when the program runs, the units while it is compiled, and the variables have the names that the notation's own meaning has, a, e, f, k and s.
const formulaUses = "use io\nuse num\nuse time\nuse next/units\nuse next/formula (formula, unit)\n"

func TestAFormulaIsWhatItSays(t *testing.T) {
	t.Parallel()
	src := formulaUses + `MS = unit { m/s }
fn surface(l ∈ units.Metres(0..1000), w ∈ units.Metres(0..1000)) (units.Of(0..10^6, 2, 0, 0)) { formula { l * w } }
fn fallen(t ∈ units.Seconds(0..100)) { g = unit { m/s^2 }; formula { 1/2 * 9.81 * g * t^2 } }
fn way(v ∈ units.Like(0..100, MS), t ∈ units.Seconds(0..60)) (units.Metres(0..6000)) { formula { v * t } }
export fn main() () {
    n = if time.unix() < 0 { 9 } else { 12 }
    a = units.metres(n)
    s = units.metres(5)
    e = units.seconds(n)
    f = record { k : a, s : units.kilograms(3) }
    show = fn(q) { ignore(io.print_line(num.decimal(q, 2))) }
    show(surface(a, s).v)
    show(units.in(formula { 90 * MS }, unit { km/h }))
    show(fallen(e).v)
    show(way(units.of(n, 1, 0, 0 - 1), units.seconds(3)).v)
    show(formula { -(a - 2 * (s + a) * (1 + 1)) * a^2 }.v)
    show(units.in(formula { a / s^-1 }, unit { cm^2 }))
    show(units.in(formula { f.s * (f.k / e)^2 }, unit { kg m^2 s^-2 }))
    show(formula { a - s - s }.v)
    show(formula { a / s / 2 }.v)
    show(units.in(formula { e }, unit { min }))
    show(units.in(unit { N/Pa }, unit { mm^2 }))
}
`
	answersOn(t, src, "60.00 324.00 706.32 36.00 8064.00 600000.00 3.00 2.00 1.20 0.20 1000000.00", "go", "windows", "browser")
}

func TestAFormulaIsRefusedWhereItIsWrong(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"formula { l + t }", "alike(a, b), which is false"},
		{"formula { l * }", "expected "},
		{"formula { l ^ 1.5 }", "expected "},
		{"formula { nobody * l }", "nobody is not bound"},
		{"unit { m/kgs }", "`kgs`: no unit has this name"},
		{"unit { }", "expected a unit"},
	} {
		answersOn(t, formulaUses+"export fn main() () { l = units.metres(3); t = units.seconds(4); q = "+c[0]+"; ignore(io.print_line(num.decimal(q.v + l.v + t.v, 2))) }\n", "!"+c[1], "go")
	}
}
