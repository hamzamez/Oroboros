package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CALL OF WHAT NEVER ENDS NEVER COMES BACK (ADR 0269), and so it stays though nothing reads what it gives: the program printed 1 and ended. Under a host that promises no
// order it is refused, since whether the function is applied at all would be the host's to say. One proven to end is dropped, as before.
func TestACallOfWhatNeverEndsStays(t *testing.T) {
	planted.Beside(t)
	src := func(host, step string) string {
		return "use io\nuse go/slices\nuse go/strings\n\nfn spin(n ∈ 0..200) (Bool) { loop i = n { i == 200 -> true; else -> again(" + step + ") } }\n\n" +
			"export fn main() {\n    ignore(" + host + ")\n    io.print_int(1)\n}\n"
	}
	const ordered = "slices.EqualFunc(array { 3, 1 }, array { 3, 1 }, fn(x, y) { spin(3) })"
	const any = "strings.IndexFunc(\"abc\", fn(r) { spin(3) })"
	const round, on = "i % 7", "i + 1"
	calls := func(src, name string) bool {
		out, err := genGo(t, src)
		if err != nil {
			t.Errorf("%v\n%s", err, src)
		}
		return strings.Contains(out, name)
	}
	if !calls(src(ordered, round), "slices.EqualFunc") {
		t.Error("a call of what never ends is dropped where nothing reads it")
	}
	if calls(src(ordered, on), "slices.EqualFunc") || calls(src(any, on), "strings.IndexFunc") {
		t.Error("a call of what ends, that nothing reads, is kept")
	}
	if _, err := genGo(t, src(any, round)); err == nil || !strings.Contains(err.Error(), "has a loop that is not proven to end") {
		t.Errorf("under a host that promises no order, what never ends: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEndlessUnread = true
	kept := calls(src(ordered, round), "slices.EqualFunc")
	ir.PlantEndlessUnread = false
	if kept {
		t.Error("with every loop taken to end the call is to be dropped, the fault seen")
	}
	ir.PlantEndlessCallback = true
	_, err := genGo(t, src(any, round))
	ir.PlantEndlessCallback = false
	if err != nil {
		t.Errorf("with the refusal gone it is to compile: %v", err)
	}
	// the function goes with the call: kept, it is applied by none, and the verifier refused the program
	ir.PlantUnappliedLambdaKept = true
	_, err = genGo(t, src(ordered, on))
	ir.PlantUnappliedLambdaKept = false
	if err == nil || !strings.Contains(err.Error(), "is used 0 times") {
		t.Errorf("with the function kept past its call: %v", err)
	}
}

// ONE WHOSE SUM IS CHECKED AS IT RUNS IS TAKEN, under -checked: a trap says a claim was false, and the program asked for it in place of a proof (ADR 0019). Refused for a day, by analogy with `abandon`, and
// `sort.Search(100, fn(i) { i * i >= 50 })` with it (effect-2026-12-23).
func TestACallOfWhatIsCheckedAsItRuns(t *testing.T) {
	t.Parallel()
	for _, checked := range []bool{false, true} { // unchecked, the sum is held in two words
		dir, err := os.MkdirTemp(".", "stoptest")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "p.oro")
		const src = "use go/strings\n\nexport fn f(n ∈ -2^63..2^63-1) (Int) { strings.IndexFunc(\"abc\", fn(r) { n + n == r }) }\n"
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", path, "go", filepath.Join(dir, "p.go"), "", "../../lib", checked, ""); err != nil {
			t.Errorf("checked %v: %v", checked, err)
		}
	}
}

// A PURE CALL WRITTEN AS A STATEMENT, NOT READ, IS LEFT OUT as any pure call is: how its host spells it is the printer's to know (Effect.Written), and is no effect. Two readers had asked two questions, and one
// answer given to both printed what the declaration says nobody can see (night check of 2026-12-23, the book's §23.5).
func TestAPureStatementNotReadIsLeftOut(t *testing.T) {
	planted.Beside(t)
	src := map[string]string{
		"liar/go.oro": "provides go liar {\n    pub fn say(s ∈ String) (String) pure { host stmt \"fmt.Println(${s})\" import \"fmt\" }\n}\n",
		"p.oro":       "use liar\n\nexport fn quiet() (Int) {\n    liar.say(\"never printed\")\n    7\n}\n",
	}
	out, err := genTree(t, src)
	if err != nil || strings.Contains(out, "never printed") {
		t.Errorf("a pure statement nobody reads is to be left out: %v\n%s", err, out)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantStatementIsAnEffect = true
	defer func() { ir.PlantStatementIsAnEffect = false }()
	if out, err := genTree(t, src); err == nil && !strings.Contains(out, "never printed") {
		t.Errorf("taken for an effect it is to be printed:\n%s", out)
	}
}
