package build

import (
	"fmt"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT A DRAWING CALL IS GIVEN IS GIVEN BACK AFTER IT (ADR 0327): twenty thousand polygons of a hundred points, each table made for its call, and what the process holds does not grow. THE PLANTED FAULT is the declaration without `apt' ↦ _`, as it was: 20 MB more.
func TestAPolygonsPointsAreGivenBack(t *testing.T) {
	planted.Beside(t)
	const src = `use windows/wingdi
use windows/psapi
use windows/processthreadsapi
use win/print
use time

fn held() (Int) { (c, ok) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess()); if ok != 0 { c.PrivateUsage / 1024 } else { 0 } }

fn drawn(dc, k ∈ 0..1, n ∈ 0..20000) {
    loop i = 0, good = 0 {
        i < n -> {
            t = array { record { x : (i + j) mod 7, y : j + k } : j ∈ 0..99 }
            again(i + 1, if wingdi.Polygon(dc, t) != 0 { good + 1 } else { good })
        }
        else -> good
    }
}

export fn main() {
    expect 'some(dc) = wingdi.CreateCompatibleDC('none) else "no device context"
    k = time.unix() mod 1
    ignore(drawn(dc, k, 100))
    a = held()
    n = drawn(dc, k, 20000)
    b = held()
    ignore(print.print_int(n))
    ignore(print.print_int(b - a))
    ignore(wingdi.DeleteDC(dc))
}
`
	more := func(out string, err error) int {
		t.Helper()
		var n, kib int
		if _, e := fmt.Sscan(out, &n, &kib); err != nil || e != nil || n != 20000 {
			t.Fatalf("%v %v: %q", err, e, out)
		}
		return kib
	}
	for _, target := range bothWindows {
		if kib := more(runOn(t, src, target)); kib > 1024 {
			t.Errorf("%s: 20,000 polygons, and the process holds %d KiB more", target, kib)
		}
	}
	if !planted.Due(t) {
		return
	}
	const said = "where len(apt) <= 2^31-1 ensure apt' == apt && apt' ↦ _ && hdc' ↦ _ { host expr call Polygon("
	if kib := more(ranWith(t, changedTargets(t, "wingdi", said, "where len(apt) <= 2^31-1 ensure apt' == apt && hdc' ↦ _ { host expr call Polygon("), src), nil); kib < 10240 {
		t.Errorf("with the points taken to be kept the process holds only %d KiB more", kib)
	}
}
