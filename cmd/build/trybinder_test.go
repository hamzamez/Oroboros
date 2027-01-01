package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A `try` AND AN `expect` BIND WHAT THEIR PATTERN NAMES, as an arm of a `case` does (arm_test.go): `try result.'ok(m) = m { … }` was refused as a pattern
// that is no constructor's, the enclosing m having closed over it.
func TestATrysBinderIsItsOwn(t *testing.T) {
	planted.Beside(t)
	const src = `use result
use io
fn half(n ∈ 0..100) (result.Result(0..50, 0..1)) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(1) } }
fn quarter(m ∈ 0..100) (result.Result(0..50, 0..1)) {
  try result.'ok(m) = half(m) { try result.'ok(m) = half(m) { result.'ok(m) } }
}
fn sure(m ∈ 0..100) (0..50) {
  expect result.'ok(m) = half(m) else "odd"
  m
}
export fn main() () {
  m = quarter(40)
  case m { result.'ok(m) -> io.print_int(m); result.'err(m) -> io.print_int(-m) }
  case quarter(6) { result.'ok(m) -> io.print_int(m); result.'err(m) -> io.print_int(-m) }
  io.print_int(sure(8))
}
`
	answersOn(t, src, "10 -1 4", "go", "browser", "windows")
	if !planted.Due(t) {
		return
	}
	core.PlantTryBinderShared = true
	got, err := runOnMayFail(t, src, "go")
	core.PlantTryBinderShared = false
	if err == nil || !strings.Contains(err.Error(), "the pattern is the success constructor") {
		t.Errorf("PlantTryBinderShared: %s, %v, so the test cannot see the rule", got, err)
	}
}
