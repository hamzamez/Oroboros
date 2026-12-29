package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// single is a target with floats and no doubles, as GLSL is, that Node runs: each operation is of two numbers of F32 and rounded onto it. Its own name of the format is in its declarations, and its conversion takes any integer.
const single = `backend js
set Int = host "number"
set Bool = host "boolean"
set F64 = host "number"
repr -2^53+1..2^53-1 word
module single {
    pub set F32 = float(2, 24, -126, 127)
    fn iadd(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} + ${b}" }
    fn ilt(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} < ${b}" }
    fn plus(a ∈ F32, b ∈ F32) (r ∈ F32) pure ensure r == round(F32, a + b) { host expr "Math.fround(${a} + ${b})" }
    fn times(a ∈ F32, b ∈ F32) (r ∈ F32) pure ensure r == round(float(2, 24, -126, 127), a * b) { host expr "Math.fround(${a} * ${b})" }
    fn of_int(n ∈ Int) (r ∈ F32) pure ensure r == round(F32, n) { host expr "Math.fround(${n})" }
    pub fn half(x ∈ F32) (F32) pure { host expr "${x} * 0.5" }
}
realize ` + "`+`" + ` = single.iadd
realize ` + "`<`" + ` = single.ilt
`

const setF32 = "set F32 = float(2, 24, -126, 127)\n"

// onSingle is what the program says on that target, or why it was refused.
func onSingle(t *testing.T, src, call string) string {
	t.Helper()
	code, err := surfaceGen(t, "single", map[string]string{"p.oro": src, "single/single.oro": single})
	if err != nil {
		return "refused: " + err.Error()
	}
	return calledOnNode(t, code, call)
}

// calledOnNode is what call says of the one function of code, F.
func calledOnNode(t *testing.T, code, call string) string {
	t.Helper()
	name := regexp.MustCompile(`export function (\w+)`).FindStringSubmatch(code)
	if name == nil {
		t.Fatalf("no function is exported:\n%s", code)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p.mjs"), []byte(code+"\nconst F = "+name[1]+"\nconsole.log("+call+")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(tool(t, dir, "node", "p.mjs"))
}

// A ROUNDING IS ONTO A SET, HOWEVER THE PROGRAM NAMES IT: by a target's module, by the name a file gives that module, in a scope, and in the target's own declarations, whose `ensure` says F32 above.
func TestARoundingOntoATargetsSet(t *testing.T) {
	planted.Beside(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const named = "use single\nexport fn f(x ∈ set { x ∈ single.F32 : 0 <= x && x <= 800 }) (single.F32) { round(single.F32, x + 1) }\n"
	renamed := strings.NewReplacer("use single", "use single as s", "single.F32", "s.F32").Replace(named)
	scoped := strings.Replace(named, "round(single.F32, x + 1)", "round(single.F32) { x + 1 }", 1)
	for what, src := range map[string]string{"by its module": named, "by the file's name of it": renamed, "in a scope": scoped} {
		if got := onSingle(t, src, "F(0.1)"); got != "1.100000023841858" {
			t.Errorf("%s: it says %q, and 1.1's float is 1.100000023841858", what, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantRoundedNameUnread = true
	if got := onSingle(t, named, ""); !strings.Contains(got, "is a number of N made from doubles and not rounded") {
		t.Errorf("PlantRoundedNameUnread: the rounding was of a set nobody knew, and here %q", got)
	}
	emit.PlantRoundedNameUnread = false
	core.PlantRoundedAliasRaw = true
	if got := onSingle(t, renamed, ""); !strings.Contains(got, "is a number of N made from doubles and not rounded") {
		t.Errorf("PlantRoundedAliasRaw: s.F32 is no set outside its file, and here %q", got)
	}
	core.PlantRoundedAliasRaw = false
}
