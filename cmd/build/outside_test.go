package build

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A MESSAGE FROM OUTSIDE EVERY PROCESS (ADR 0287): 20,000 of Go's timers each send one, and all come, where 897 did; goroutines of Go's that send at once, beside the program's own messages and
// one for later; and a page whose clicks are messages.
func TestAMessageFromOutside(t *testing.T) {
	const timers = `use go/time
use go/fmt
export fn main() () receive 1..1 {
    me = self
    loop i = 0 { i >= 20000 -> (); else -> { ignore(time.AfterFunc(1000, fn() { send(me, 1) })); again(i + 1) } }
    n = loop n = 0 { n >= 20000 -> n; else -> { receive { k -> again(n + k) } } }
    fmt.Println(n)
}
`
	// what one function sends keeps its order, and a text and a number cross as they are
	const parts = `use go
use go/fmt
use time
set M = 'said(String, 0..9) ∪ 'over ∪ 'late
fn asks(to ∈ Address(M)) () { send(to, 'said("asked", 5)) }
export fn main() () receive M {
    me = self
    time.after(150, me, 'late)
    go.go(fn() { send(me, 'said("go", 1)); send(me, 'said("go", 2)); send(me, 'over) })
    receive { 'over -> () }
    receive { 'said(s, n) -> fmt.Println(s, n) }
    receive { 'said(s, n) -> fmt.Println(s, n) }
    ignore(start(asks(me)))
    receive { 'said(s, n) -> fmt.Println(s, n) }
    receive { 'late -> fmt.Println("late") }
}
`
	out, err := runOn(t, timers, "go")
	if err != nil || out != "20000" {
		t.Errorf("20,000 timers: %q, %v", out, err)
	}
	if out, err := runOn(t, parts, "go"); err != nil || out != "go 1 go 2 asked 5 late" {
		t.Errorf("a goroutine's: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantDoorOpen, ir.PlantNoBell = false, false }()
	for _, p := range []struct {
		name string
		on   *bool
	}{{"the queue written by many at once", &ir.PlantDoorOpen}, {"nobody told", &ir.PlantNoBell}} {
		*p.on = true
		all := true
		for try := 0; all && try < 5; try++ { // a race, which a full machine may not show at once
			out, err := runOnMayFail(t, timers, "go")
			all = err == nil && strings.TrimSpace(out) == "20000"
		}
		if all {
			t.Errorf("planted, %s, and every message came", p.name)
		}
		*p.on = false
	}
}

func TestAPagesClicksAreMessages(t *testing.T) {
	const press = `const b = document.getElementById("press"), says = document.getElementById("says"), seen = [];
new MutationObserver(() => {
  seen.push(says.textContent);
  const n = seen.length, now = says.textContent === "Now";
  if (n === 1 || n === 2 || n === 3 || n === 4 || now) setTimeout(() => b.click(), 20);
  document.title = seen.join("; ");
}).observe(says, { childList: true });
if (says.textContent !== "") { seen.push(says.textContent); b.click(); }`
	page := inChrome(t, "reflex", press, nil)
	if !regexp.MustCompile(`Press to begin; Wait for it; Too soon; Press to begin; Wait for it; Now; It took \d+ thousandths of a second`).MatchString(page) {
		t.Errorf("the page said %s", page)
	}
}
