package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// bareTarget realizes two of the language's operations and no other.
const bareTarget = `printer "../bare.oro"
artifact "code.txt"
set Int = host "number"
set Bool = host "truth"
repr -2^31..2^31-1 word
fn plus(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} + ${b}" }
fn atleast(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} >= ${b}" }
realize ` + "`+`" + ` = plus
realize ` + "`>=`" + ` = atleast
`

// A CLAIM NEEDS NO REALIZATION (sixgaps-2026-12-29, 1): what a claim says is the logic's and is never printed (ADR 0049), so no operation it uses is asked of the target. What is computed is, and is refused at its place.
func TestAClaimNeedsNoRealization(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	for name, src := range map[string]string{"bare/bare.oro": bareTarget, "bare.oro": "use result\npub fn print(ir ∈ String) (result.Result(String, String)) { result.'ok(ir) }\n"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	written := func(src string) (string, error) {
		p, out := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.out")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		err := gen.Run(gen.Options{Printed: Printed, Targets: dir + string(os.PathListSeparator) + "../../targets", Path: "../../lib", Src: p, Target: "bare", Out: out, Name: "p", Package: "p"})
		if err != nil {
			return "", err
		}
		b, err := os.ReadFile(out)
		return string(b), err
	}
	const claims = `fn le(a ∈ Int, b ∈ Int) (Bool) { a <= b }
fn low(a ∈ 0..100) (r ∈ 0..101) ensure r >= a && (a == 3 ⇔ r == 4) { a + 1 }
export fn f(x ∈ 0..100, b ∈ 0..1) (r ∈ 0..300) where x < 90 && b * b == b ensure r - x == 200 && (x == 7 ⇒ r % 2 == 1) {
    assert le(x, 90) && low(3) != 3 && 2 ^ 3 == 8 && x mod 2 < 2 && x / 1 == x && b & 0 == 0 && x ⊕ 0 == x
    loop i = 0, s = x invariant le(i, 200) && s == x + i && !(i < 0) { i >= 200 -> s; else -> again(i + 1, s + 1) }
}
`
	code, err := written(claims)
	if err != nil {
		t.Fatal(err)
	}
	for _, no := range []string{"(sub ", "(mul ", "(rem ", "(div ", "(le ", "(lt ", "(eq "} {
		if strings.Contains(code, no) {
			t.Errorf("%s of a claim is in the text:\n%s", no, code)
		}
	}
	// a false claim is still one
	if _, err := written(strings.Replace(claims, "r - x == 200", "r - x == 201", 1)); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("a false claim: %v", err)
	}
	// and what is computed is asked of the target
	for op, e := range map[string]string{"`<=`": "if x <= 3 { 1 } else { 2 }", "`-`": "x - 1", "`*`": "x * 2", "`/`": "x / 2", "`&`": "x & 1", "`<<`": "x << 1", "`=`": "if x == 3 { 1 } else { 2 }",
		"`++`": `len("a" ++ string_of(x))`, "round": "round(x)"} {
		if _, err := written("export fn f(x ∈ 0..100) (Int) { " + e + " }\n"); err == nil || !strings.Contains(err.Error(), op+" is not bound") {
			t.Errorf("%s: %v, and it should say that %s is not bound", e, err, op)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantClaimAsksTheHost = true
	defer func() { core.PlantClaimAsksTheHost = false }()
	if _, err := written(claims); err == nil || !strings.Contains(err.Error(), "is not bound") {
		t.Errorf("a claim that asks the host: %v, so this test cannot see it", err)
	}
}
