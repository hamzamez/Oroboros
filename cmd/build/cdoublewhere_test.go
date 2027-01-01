//go:build windows

package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// TWO WHOLE ENDS OF C's `double` OR `float` ARE ENDS OF A DOUBLE and no range of integers, as F64's are (emit's TestADoublesWhere; the raylib session's wall 65).
func TestACsDoubleBetweenTwoWholeEnds(t *testing.T) {
	planted.Beside(t)
	const c = `
#define OUT __declspec(dllexport)
int _fltused = 0;
OUT int ten(double a) { return (int)(a * 10); }
OUT int tenf(float a) { return (int)(a * 10); }
`
	const held = `provides TARGET held {
    use llvm
    pub fn ten(a ∈ llvm.double) (r ∈ -2^31..2^31-1) pure where 0 <= a && a <= 2^20 { host expr call ten(a) lib "cfloat" }
    pub fn tenf(a ∈ llvm.float) (r ∈ -2^31..2^31-1) pure where 0 <= a && a <= 2^10 { host expr call tenf(a) lib "cfloat" }
}
`
	src := func(x, y string) string {
		return "use held\nuse io\nexport fn main() () { io.print_int(held.ten(" + x + ")); io.print_int(held.tenf(" + y + ")) }\n"
	}
	for _, target := range []string{"windows", "windows32"} {
		for _, k := range []struct{ x, y, want string }{{"7.5", "10", "75 100"}, {"7", "9.5", "70 95"}, {"1048577", "10", "held.ten requires a <= 1048576"}, {"-0.5", "10", "held.ten requires 0 <= a"}, {"7.5", "1024.5", "held.tenf requires a <= 1024"}} {
			if got := strings.Join(strings.Fields(besideC(t, target, c, held, src(k.x, k.y))), " "); got != k.want && !(strings.HasPrefix(k.want, "held") && strings.Contains(got, k.want)) {
				t.Errorf("%s, ten(%s) and tenf(%s): %s; want %s", target, k.x, k.y, got, k.want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantDoubleBoundIsARange = true
	got := besideC(t, "windows", c, held, src("7.5", "10"))
	emit.PlantDoubleBoundIsARange = false
	if !strings.Contains(got, "0..2^20 is required here") {
		t.Errorf("PlantDoubleBoundIsARange: %s, so the test cannot see the rule", got)
	}
}
