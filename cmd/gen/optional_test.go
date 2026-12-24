package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CALL LEAVES OUT ITS LAST ARGUMENTS (ADR 0280): one declaration of a host's function, and a call of it with as many as it is given, the host's own call. What is claimed of one that is not given is not asked, and
// says nothing; one that fails is told so at each length.
func TestACallLeavesOutItsLastArguments(t *testing.T) {
	planted.Beside(t)
	const host = `provides browser at {
    use js
    use result
    pub fn slice(s ∈ String, from ∈ 0..100, to ∈ 0..100 optional) (r ∈ String) pure where from <= to { host expr "${s}.slice(${from}, ${to})" }
    pub fn say(a ∈ String, b ∈ String optional, c ∈ String optional) () { host stmt "console.log(${a}, ${b}, ${c})" }
    pub fn read(s ∈ String optional) (result.Result(String, js.Error)) throws { host expr "decodeURIComponent(${s})" }
}
`
	const uses = "use at\nuse result\nuse js\n"
	in := func(body string) map[string]string {
		return map[string]string{"at/browser.oro": host, "p.oro": uses + "export fn main(n ∈ 0..100) () { " + body + " }"}
	}
	text := func(body string, want ...string) {
		t.Helper()
		out, err := surfaceGen(t, "browser", in(body))
		if err != nil {
			t.Errorf("%s: %v", body, err)
			return
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in\n%s", body, w, out)
			}
		}
	}
	text(`at.say("x"); at.say("x", "y"); at.say("x", "y", "z")`, `console.log("x")`, `console.log("x", "y")`, `console.log("x", "y", "z")`)
	text(`at.say(at.slice("abc", 1)); at.say(at.slice("abc", 1, 2))`, `"abc".slice(1)`, `"abc".slice(1, 2)`)
	text(`case at.read() { result.'ok(s) -> at.say(s); result.'err(_) -> () }; case at.read("a") { result.'ok(s) -> at.say(s); result.'err(_) -> () }`, `decodeURIComponent()`, `decodeURIComponent("a")`)
	refused := func(what string, files map[string]string, want string) {
		t.Helper()
		if _, err := surfaceGen(t, "browser", files); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want %q, got %v", what, want, err)
		}
	}
	refused("what is given is asked", in(`at.say(at.slice("abc", n, 5))`), "at.slice requires n <= 5")
	refused("the first are not left out", in(`at.say()`), "at.say takes 3 argument(s), given 0")
	bad := func(decl string) map[string]string {
		return map[string]string{"at/browser.oro": "provides browser at {\n    " + decl + "\n}\n", "p.oro": "use at\nexport fn main() () { at.f(1) }"}
	}
	refused("one after it", bad(`pub fn f(a ∈ Int optional, b ∈ Int) () { host stmt "f(${a}, ${b})" }`), "b stands after `a`, which a call may leave out, so it is `optional` too")
	refused("one inside the text", bad(`pub fn f(a ∈ Int, b ∈ Int optional) () { host stmt "f(${b}, ${a})" }`), "b may be left out, so its place is the last of the host's arguments")
	refused("one lent", bad(`pub fn f(a ∈ Int, b ∈ Array(Int) inout optional) () { host stmt "f(${a}, ${b})" }`), "a call may not leave out what it lends")
	refused("a list", bad("pub fn f(a ∈ Int, b ∈ Array(Int) optional) () variadic { host stmt \"f(${a}, ...${b})\" }"), "its last arguments are a list, which may be empty")
	if !planted.Due(t) {
		return
	}
	eval.PlantArgumentsAllAsked = true
	refused("planted, every argument asked", in(`at.say("x")`), "takes 3 argument(s), given 1")
	eval.PlantArgumentsAllAsked = false
	core.PlantGoneIsClaimed = true
	defer func() { core.PlantGoneIsClaimed = false }()
	if _, err := surfaceGen(t, "browser", in(`at.say(at.slice("abc", 1))`)); err == nil {
		t.Error("planted, what is claimed of an argument that is not given is kept, and no one is told")
	}
}
