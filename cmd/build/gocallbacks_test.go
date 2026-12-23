package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// GO'S CALLBACKS THAT ANSWER NOTHING, AND THE SURVEY'S A (programnames-2026-12-21): os.Expand, regexp's ReplaceAllStringFunc and
// ReplaceAllFunc, flag.VisitAll, ring's Do writing a cell in its stated order, and subtle.WithDataIndependentTiming writing a cell
// in its one call, each a λ the host applies during the call, as the survey's A said was not built. VisitAll's and Do's answer (), which
// Go's printer wrote as a value, `/*prod()?*/` and `return 0`, and the program did not build.
func TestGosCallbacksThatAnswerNothing(t *testing.T) {
	planted.Beside(t)
	const src = `use go
use go/os as gos
use go/regexp
use go/regexp/Regexp
use go/flag
use go/flag/Flag
use go/strings
use go/fmt
use go/container/ring
use go/container/ring/Ring
use go/crypto/subtle
use io
use result

export fn main() {
    ignore(fmt.Println(gos.Expand("a=$a b=${b} c=$c", fn(k) { strings.Repeat(k, 2) })))
    case regexp.Compile("[0-9]+") {
        result.'err(e) -> ignore(fmt.Println(e))
        result.'ok(re) -> {
            ignore(fmt.Println(Regexp.ReplaceAllStringFunc(re, "x12 y3 z", fn(m) { strings.Repeat(m, 2) })))
            ignore(fmt.Println(len(Regexp.ReplaceAllFunc(re, array { 120, 49, 50, 32, 121, 51 }, fn(m) { array { 35 } }))))
        }
    }
    ignore(flag.Int("n", 3, "a number"))
    ignore(flag.String("s", "x", "a text"))
    flag.Parse()
    ignore(flag.VisitAll(fn(f) { ignore(fmt.Println(Flag.Name(f), Flag.DefValue(f))) }))
    var n := 0
    ignore(Ring.Do(ring.New(5), fn(x) { ignore(x); if n < 100 { n := n + 1 } else { ignore(n) } }))
    io.print_int(n)
    var c := 0
    ignore(subtle.WithDataIndependentTiming(fn() { if c < 100 { c := c + 7 } else { ignore(c) } }))
    io.print_int(c)
}
`
	got, err := runOnMayFail(t, src, "go")
	if want := "a=aa b=bb c=cc x1212 y33 z 5 n 3 s x 5 7"; err != nil || got != want {
		t.Fatalf("%q, %v; want %q", got, err, want)
	}
	if planted.Due(t) {
		golang.PlantUnitCallbackValued = true
		defer func() { golang.PlantUnitCallbackValued = false }()
		if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), "return") && !strings.Contains(err.Error(), "exit status") {
			t.Errorf("with a λ that answers nothing printed as a value, it built: %v", err)
		}
	}
}
