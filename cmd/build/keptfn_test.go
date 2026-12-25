package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION THE HOST KEEPS RUNS IN ANY CALL AFTER (docs/spec/states.md): what it writes is written by a call that is given none of it, and a window read after is of another state. Flushing the queue printed 100 for 97.
func TestWhatAKeptFunctionWritesEndsAWindow(t *testing.T) {
	planted.Beside(t)
	const (
		held = `provides go held {
    pub set T = host "*bytes.Buffer"
    pub fn open(n ∈ 0..9) (t ∈ T) ensure t ↦ _ { host expr "bytes.NewBuffer(make([]byte, ${n}))" import "bytes" }
    pub fn size(t ∈ T) (Int) ensure t' ↦ _ { host expr "${t}.Len()" import "bytes" }
    pub fn close(t ∈ T) () where t ↦ _ { host stmt "${t}.Reset()" import "bytes" }
    pub fn defer(q ∈ Q, f ∈ fn(x ∈ 0..9) () ordered) () ensure q' ↦ _ { host stmt "*${q} = append(*${q}, ${f})" }
    pub set Q = host "*[]func(uint8)"
    pub fn queue() (q ∈ Q) ensure q ↦ _ { host expr "new([]func(uint8))" }
    pub fn flush(q ∈ Q) () ensure q' ↦ _ { host stmt "for _, f := range *${q} { f(1) }" }
}
`
		window = `use io
use int
use held
use go/bytes
use go/bytes/Buffer
export fn main() {
    q = held.queue()
    b = bytes.NewBufferString("abc")
    held.defer(q, fn(x) { Buffer.Reset(b); ignore(Buffer.WriteByte(b, 100)) })
    v = Buffer.Bytes(b)
    held.flush(q)
    ignore(io.print_line(if len(v) > 0 { int.decimal(v[0]) } else { "none" }))
}
`
		number = `use io
use int
use held
use go/bytes
use go/bytes/Buffer
export fn main() {
    q = held.queue()
    b = bytes.NewBufferString("abc")
    held.defer(q, fn(x) { Buffer.Reset(b); ignore(Buffer.WriteByte(b, 100)) })
    n = Buffer.Len(b)
    held.flush(q)
    m = Buffer.Len(b)
    ignore(io.print_line(int.decimal(n) ++ " " ++ int.decimal(m)))
}
`
	)
	hx := func(s string) string { return strings.NewReplacer("held", "hx").Replace(s) }
	err := genWith(t, hx(held), hx(window))
	if err == nil || !strings.Contains(err.Error(), "read after hx.flush") {
		t.Errorf("a window read after the queue is run: want it refused, got %v", err)
	}
	if got := ownedRun(t, "go", number, held); got != "3 1" {
		t.Errorf("a length read before and after prints\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKeptFnRunsNow = true
	if err := genWith(t, hx(held), hx(window)); err != nil {
		t.Errorf("PlantKeptFnRunsNow: still refused: %v", err)
	}
	ir.PlantKeptFnRunsNow = false
}
