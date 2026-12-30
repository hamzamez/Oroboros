package gen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A REFUSAL SAYS ITS LINE (set-aside-2026-12-10 §2, hamza 2026-12-11: "I will let the algebra decide"): the line is an
// attribute of the annotated algebra, set on each tree node by the reader, carried by D onto the node's term, copied by
// resolution, read by syn into the evaluator's node, and said by a refusal raised there. `winuser.code`, a spec, computed on
// line 5 is refused at line 5, not at main's line 3. Planted: each link of the chain dropped in turn, and the line is lost.
func TestARefusalSaysItsLine(t *testing.T) {
	const src = "use windows/winuser\nuse win/print\n\nexport fn main() {\n    print.print_int(winuser.code(1, 2, 3))\n}\n"
	refused := func() string {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err == nil {
			t.Fatal("a spec computed: want it refused")
		}
		return err.Error()
	}
	if msg := refused(); !strings.Contains(msg, "main, line 5: ") || !strings.Contains(msg, "is the logic's") {
		t.Fatalf("a refusal of the evaluator: want main, line 5, got %s", msg)
	}
	// and the scope check's, a name the target does not bind, at the name's line (its definition named as before)
	const unbound = "use io\n\nexport fn main() {\n    x = 1\n    io.print_int(nowhere(x))\n}\n"
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": unbound}); err == nil || !strings.Contains(err.Error(), "in main, line 5: nowhere is not bound") {
		t.Errorf("a name not bound: want it refused in main, line 5, got %v", err)
	}
	for name, plant := range map[string]*bool{
		"core.PlantLineUncarried":      &core.PlantLineUncarried,
		"eval.PlantLineUnread":         &eval.PlantLineUnread,
		"eval.PlantRefusalLineDropped": &eval.PlantRefusalLineDropped,
	} {
		*plant = true
		msg := refused()
		*plant = false
		if strings.Contains(msg, "line 5") {
			t.Errorf("%s: the refusal still says line 5, so this test cannot see the link: %s", name, msg)
		}
	}
}

// A LINE NAMES ITS MODULE where that is not the refusal's own: staging inlines `m.second` into main, so the line refused is m's,
// and the number alone read as main's. Planted: the lines left unmarked, and the message is the ambiguous one.
func TestAnInlinedRefusalNamesItsModule(t *testing.T) {
	planted.Beside(t)
	src := map[string]string{
		"p.oro": "use io\nuse m\n\nexport fn main() {\n    io.print_int(m.second(array { 7 }))\n}\n",
		"m.oro": "\n\n\n\n\n\n\npub fn second(t) { t[1] }\n",
	}
	refused := func() string {
		_, err := surfaceGen(t, "go", src)
		if err == nil {
			t.Fatal("an index past the end: want it refused")
		}
		return err.Error()
	}
	if msg := refused(); !strings.Contains(msg, "main, line 8 of module m: ") {
		t.Fatalf("a refusal inlined from m: want line 8 of module m, got %s", msg)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantLineModuleUnmarked = true
	defer func() { core.PlantLineModuleUnmarked = false }()
	if msg := refused(); strings.Contains(msg, "module m") {
		t.Errorf("core.PlantLineModuleUnmarked: the refusal still names m, so this test cannot see the mark: %s", msg)
	}
}

// A REFUSED CLAIM SAYS ITS LINE, AND SO DOES AN OPERATION (ownkit-2026-12-23: 2,709 lines, and a refusal that named none of them).
// They are decided on the IR after staging is done, so a statement keeps the line it was staged at; and a promise of a result is
// asked once the body is over, at the line of what the body answers. Each program is wrong on one line, and a true one beside it is
// taken. Planted: the statement's line unsaid, and the result's asked at the call's line or at none.
func TestARefusedClaimSaysItsLine(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ name, src, want string }{
		{"an index", "export fn f(t ∈ Array(0..9), k ∈ 0..100) (Int) {\n    x = k + 1\n    t[x]\n}\n", "f, line 3: t[k + 1] is an indexing"},
		{"a call's where", "fn sq(n ∈ Int) (Int) where n > 3 { n + n }\n\nexport fn f(k ∈ 0..100) (Int) {\n    b = k + 1\n    sq(b)\n}\n", "f, line 5: sq requires k + 1 > 3"},
		{"an operation", "use go\n\nexport fn fib(n ∈ Int) (Int) where 0 <= n && n < 1000 {\n    loop a = 0, b = 1, i = 0 {\n        go.`>=`(i, n) -> a\n        else -> again(b, go.`+`(a, b), go.`+`(i, 1))\n    }\n}\n", "`+`(a, b), line 6"},
		{"a result's set", "export fn f(k ∈ 0..100) (0..50) {\n    b = k + 1\n    b\n}\n", "f, line 3: the body does not establish 0 <= result"},
		{"a result's ensure", "export fn f(k ∈ 0..100) (r ∈ Int) ensure r > k {\n    x = k + 1\n    y = x * 2\n    y - 5\n}\n", "f, line 4: the body does not establish its `ensure`"},
		{"a definition's", "fn low(k ∈ 0..100) (0..50) {\n    k\n}\n\nexport fn f(n ∈ 0..100) (Int) { low(n) }\n", "low, line 2: the body does not establish"},
		{"a choice's", "export fn f(k ∈ 0..100) (0..9) {\n    var x := 0\n    if k > 5 { x := k } else { () }\n    x\n}\n", "f, line 4: the body does not establish"},
		{"a header", "use go\n\nexport fn square(n) { n * n }\n", "square, line 3: its parameter n states no set"},
		{"a constant's claim", "cap = 100\n\nhalf ∈ 0..cap = cap * 2\n\nexport fn f(n ∈ 0..cap) (Bool) { n <= half }\n", "line 3: the claim half"},
	}
	says := func(src string) string {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err == nil {
			return ""
		}
		return err.Error()
	}
	for _, c := range cases {
		if msg := says(c.src); !strings.Contains(msg, c.want) {
			t.Errorf("%s: want %q, got %s", c.name, c.want, msg)
		} else if strings.Contains(msg, "claim-") {
			t.Errorf("%s: the refusal says the proof's own name: %s", c.name, msg)
		}
	}
	if msg := says("export fn f(k ∈ 0..100) (0..101) {\n    b = k + 1\n    b\n}\n"); msg != "" {
		t.Errorf("a result in its set: want it taken, got %s", msg)
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]struct {
		on   *bool
		seen int
	}{"ir.PlantStatementLineUnsaid": {&ir.PlantStatementLineUnsaid, 0}, "eval.PlantAnswerLineIsTheCalls": {&eval.PlantAnswerLineIsTheCalls, 4},
		"eval.PlantHeaderLineUnsaid": {&eval.PlantHeaderLineUnsaid, 7}} {
		*p.on = true
		msg := says(cases[p.seen].src)
		*p.on = false
		if msg == "" || strings.Contains(msg, cases[p.seen].want) {
			t.Errorf("%s: %s still says its line, so this test cannot see it: %s", name, cases[p.seen].name, msg)
		}
	}
}

// A FUNCTION OF THE LOGIC REFUSED IS REFUSED FOR THE SAME REASON EACH TIME (the book's finding 347): its equation is remembered while
// its right side is read, and one refused half way was left behind, with no parameters, so the second claim to name `even` was told
// *even is a function of 0, given 1*. Planted: the half read equation kept.
func TestARefusedFunctionOfTheLogicSaysWhyAgain(t *testing.T) {
	planted.Beside(t)
	const src = "fn name(n ∈ Nat) (Array(Int)) { if n == 0 { array { 1 } } else { name(n - 1) } }\nfn two(n ∈ Nat) () ensure name(2 * n)[0] == 1 { if n > 0 { two(n - 1) } }\nexport fn main() { two(3) }\n"
	says := func() string {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err == nil {
			t.Fatal("a table of the logic: want it refused")
		}
		return err.Error()
	}
	if msg := says(); !strings.Contains(msg, "name calls itself and is in Array(Int)") {
		t.Errorf("want the reason, got %s", msg)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRefusedSpecKept = true
	defer func() { eval.PlantRefusedSpecKept = false }()
	msg := func() (said string) {
		defer func() {
			if x := recover(); x != nil { // the half read equation has no right side, and whoever writes it down meets that
				said = fmt.Sprint(x)
			}
		}()
		return says()
	}()
	if strings.Contains(msg, "calls itself") {
		t.Errorf("eval.PlantRefusedSpecKept: still the reason, so this test cannot see it: %s", msg)
	}
}
