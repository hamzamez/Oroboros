package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// TestAPayloadsRefusalIsInTheProgramsWords: a payload outside its set is told of the constructor that carries it, never of a parameter nobody wrote; an answer that leaves 'some out, of the
// answer; a member a dictionary does not have, with those it has; an entry of a table of a variant, with its place and what it carries (the book's findings 365 to 368).
func TestAPayloadsRefusalIsInTheProgramsWords(t *testing.T) {
	planted.Beside(t)
	const shown = "fn shown(d ∈ Option(0..9)) (Int) { case d { 'some(v) -> v; 'none -> -1 } }\n"
	const step = "set Step = 'add(0..9) ∪ 'text(Array(0..9)) ∪ 'stop\nfn run(s ∈ Array(Step)) (Int) { loop i = 0, n = 0 { i >= len(s) -> n; else -> case s[i] { 'add(k) -> again(i + 1, k); 'text(b) -> again(i + 1, len(b)); 'stop -> n } } }\n"
	for _, c := range []struct{ target, src, want string }{
		{"go", shown + "export fn main() { ignore(shown(12)) }", "what `'some` carries in shown's parameter d is declared in 0..9, and a call passes 12"},
		{"go", shown + "export fn main() { ignore(shown('some(\"a\"))) }", "what `'some` carries in shown's parameter d"},
		{"go", "set Shape = 'rect(record { w ∈ 0..9, h ∈ 0..9 }) ∪ 'dot\nfn area(s ∈ Shape) (Int) { case s { 'rect(r) -> r.w * r.h; 'dot -> 0 } }\nexport fn main() { ignore(area('rect(record { w : 1, h : 40 }))) }", "the h of what `'rect` carries in area's parameter s"},
		{"go", "fn large(n ∈ 0..9) (Option(0..9)) { if n > 4 { n } else { 'none } }\nexport fn main() { case large(7) { 'some(v) -> ignore(v); 'none -> () } }", "large's header says it answers Option(0..9), and its body answers Int: an answer says which it is, `'some(…)` or `'none`"},
		{"go", step + "export fn main() { ignore(run(array { 'add(3), 'add(70), 'stop })) }", "is given a value outside it: in the entry at index 1, `'add` carries 70, outside 0..9"},
		{"go", step + "export fn main() { ignore(run(array { 'text(array { 1, 12 }), 'stop })) }", "in the entry at index 0, in what `'text` carries, the entry at index 1 is 12"},
		{"browser", "use browser/Response\nexport fn main() { ignore(Response.new_String(\"x\", record { code : 404 })) }", "which has no such member: it has headers, status, statusText"},
	} {
		_, err := surfaceGen(t, c.target, map[string]string{"p.oro": c.src})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s\n  %v\n  want %q", c.src, err, c.want)
		}
	}
	for _, src := range []string{ // and what is in its set passes
		shown + "export fn main() { ignore(shown(2)) }",
		step + "export fn main() { ignore(run(array { 'text(array { 1, 2 }), 'add(7), 'stop })) }",
	} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
			t.Errorf("%s\n  %v", src, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantMembersOfThePart = true
	_, err := surfaceGen(t, "browser", map[string]string{"p.oro": "use browser/Response\nexport fn main() { ignore(Response.new_String(\"x\", record { statusTxt : 404 })) }"})
	emit.PlantMembersOfThePart = false
	if err == nil || strings.Contains(err.Error(), "headers, status, statusText") {
		t.Errorf("with the members of the part alone: %v", err)
	}
}
