package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// A C FUNCTION OF ANY NUMBER OF ARGUMENTS IS DECLARED AS C DECLARES IT, `call _snprintf(buffer, count, format, ..., x)`: what the prototype names, its `...`, and what this declaration gives after it. Without it the double was
// passed as a prototype's own is, and the function read a 0 (wrong-answers.md, 2026-12-29; the raylib session's wall 42). One symbol has several declarations, each of its own arguments.
func TestACFunctionOfAnyNumberOfArguments(t *testing.T) {
	planted.Beside(t)
	const head = "provides TARGET held {\n    use llvm\n"
	of := func(name, params, args, conv string) string {
		return "    pub fn " + name + "(buffer ∈ Array(0..255) inout, count ∈ 0..2^32-1, format ∈ String, " + params + ") (r ∈ -2^31..2^31-1)\n" +
			"        where count <= len(buffer) && nulfree(format) WHERE ensure buffer' ↦ _ && format' ↦ _ {\n        host expr call _snprintf(buffer, count, format, " + args + ")" + conv + " lib \"msvcrt\"\n    }\n"
	}
	text := strings.ReplaceAll(head+of("real", "x ∈ llvm.double", "..., x", "")+of("both", "n ∈ -2^31..2^31-1, x ∈ llvm.double, s ∈ String", "..., n, x, s", "")+"}\n", "WHERE ensure buffer' ↦ _ && format' ↦ _ {\n        host expr call _snprintf(buffer, count, format, ..., n", "&& nulfree(s) ensure buffer' ↦ _ && format' ↦ _ && s' ↦ _ {\n        host expr call _snprintf(buffer, count, format, ..., n")
	text = strings.ReplaceAll(text, " WHERE", "")
	const src = `use held
use win/print
fn shown(b ∈ Array(0..255), n ∈ Int) () where 0 <= n && n <= len(b) { loop i = 0 { i >= n -> (); else -> { print.print_int(b[i]); again(i + 1) } } }
export fn main() {
    var b := array { 0 : _ ∈ 0..31 }
    n = held.real(b, 32, "%.1f", round(F64, 1.5))
    shown(b, if 0 <= n && n <= 32 { n } else { 0 })
    m = held.both(b, 32, "%d %.2f %s", 7, round(F64, 0.25), "z")
    shown(b, if 0 <= m && m <= 32 { m } else { 0 })
}
`
	const want = "49 46 53 55 32 48 46 50 53 32 122" // 1.5, and then 7 0.25 z
	on := func(target, held string) string {
		return strings.Join(strings.Fields(ownedRun(t, target, src, strings.ReplaceAll(held, "TARGET", target))), " ")
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := on(target, text); got != want {
			t.Errorf("%s: %s", target, got)
		}
	}
	refused := []struct{ what, held, why string }{
		{"C's float", head + of("real", "x ∈ llvm.float", "..., x", "") + "}\n", "its parameter x is llvm.float, after the prototype's `...`, where C passes a double"},
		{"a byte", head + of("real", "x ∈ 0..255", "..., x", "") + "}\n", "where C passes an int"},
		{"twice", head + of("real", "x ∈ llvm.double, y ∈ llvm.double", "..., x, ..., y", "") + "}\n", "says `...` once"},
		{"stdcall", head + of("real", "x ∈ llvm.double", "..., x", " stdcall") + "}\n", "is not stdcall"},
	}
	for _, c := range refused {
		if got := on("windows", strings.ReplaceAll(c.held, " WHERE", "")); !strings.Contains(got, c.why) {
			t.Errorf("%s: want refused, %s; got %s", c.what, c.why, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantMoreSaidFixed = true
	if got := on("windows", text); got == want {
		t.Error("PlantMoreSaidFixed: called as one of the arguments it is given, it still reads the double")
	}
	llvm.PlantMoreSaidFixed = false
	emit.PlantUnpromotedTaken = true
	if got := on("windows", strings.ReplaceAll(refused[0].held, " WHERE", "")); strings.Contains(got, refused[0].why) {
		t.Error("PlantUnpromotedTaken: a float after the dots is refused still")
	}
	emit.PlantUnpromotedTaken = false
}
