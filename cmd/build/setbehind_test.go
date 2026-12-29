package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// TestASetIsOfWhatStandsBehindIt: every parameter of a header is in scope in every set, one that is a record of functions too, wherever it stands (onerecord-2026-12-29 §4).
func TestASetIsOfWhatStandsBehindIt(t *testing.T) {
	const defs = `use io
use time
set Way = record { unit ∈ Int, op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure }
fn fold(t ∈ Array(Int), n ∈ Nat, m ∈ Way) (Int) { if n <= 0 { m.unit } else { m.op(fold(t, n - 1, m), t[n - 1]) } }
set One(m) = set { q ∈ record { items ∈ Array(Int), sum ∈ Int } : q.sum == fold(q.items, 3, m) && len(q.items) == 3 }
fn f(q ∈ One(m), m ∈ Way) (r ∈ Int) ensure r == fold(q.items, 3, m) { q.sum }
export fn main() () {
    b = if time.unix() < 0 { 1 } else { 2 }
    way = record { unit : 0, op : fn(a, b) { a + b } }
`
	const right = defs + "    q = record { items : array { b, 3, 0 }, sum : b + 3 }\n    assert fold(q.items, 1, way) == b && fold(q.items, 2, way) == b + 3\n    io.print_int(f(q, way))\n}\n"
	const wrong = defs + "    q = record { items : array { b, 3, 0 }, sum : b }\n    assert fold(q.items, 1, way) == b && fold(q.items, 2, way) == b + 3\n    io.print_int(f(q, way))\n}\n"
	answersOn(t, right, "5", "go", "browser", "windows")
	answersOn(t, wrong, "!f's `where`", "go")
	if !planted.Due(t) {
		return
	}
	core.PlantLaterWayUnread = true
	defer func() { core.PlantLaterWayUnread = false }()
	notWithout(t, right, "5", "go")
}
