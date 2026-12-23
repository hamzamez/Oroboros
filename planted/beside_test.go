package planted

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A TEST THAT RUNS BESIDE OTHERS SETS NOTHING THEY READ (beside.go). The one that shipped: a test marked beside, whose program had a `}` in column 0 before the fault it switched on, had another's calendar refused, one run in three.
func TestATestBesideOthersSetsNothing(t *testing.T) {
	src := "package p\n\nfunc TestA(t *testing.T) {\n\tt.Parallel()\n\tconst s = `fn f() {\n}\n`\n\tcore.PlantX = true\n}\n" +
		"func TestB(t *testing.T) {\n\tplanted.Beside(t)\n\tif !planted.Due(t) {\n\t\treturn\n\t}\n\tcore.PlantX = true\n}\n" +
		"func TestC(t *testing.T) {\n\tt.Parallel()\n\tfor _, c := range []struct{ p *bool }{{&ir.PlantY}} {\n\t\t*c.p = true\n\t}\n}\n" +
		"func TestD(t *testing.T) {\n\tt.Parallel()\n\thelp()\n}\nfunc help() { seen++ }\n\nvar seen int\n" +
		"func TestE(t *testing.T) {\n\tt.Parallel()\n\tseen := 0\n\tseen++\n}\n"
	src += "func TestF(t *testing.T) {\n\tplanted.Beside(t)\n\tif planted.Due(t) {\n\t\tcore.PlantX = true\n\t}\n}\nfunc TestG(t *testing.T) {\n\tplanted.Beside(t)\n\tif planted.Due(t) {\n\t\tcore.PlantX = true\n\t}\n\tcore.PlantX = false\n}\n"
	src += "func asked(t *testing.T, p *bool) {\n\tt.Helper()\n\tif !planted.DueAt(t, 1) {\n\t\treturn\n\t}\n\t*p = true\n}\nfunc TestH(t *testing.T) {\n\tplanted.Beside(t)\n\tasked(t, &core.PlantX)\n}\n" +
		"func unasked(t *testing.T, p *bool) {\n\t*p = true\n}\nfunc TestI(t *testing.T) {\n\tt.Parallel()\n\tunasked(t, &core.PlantX)\n}\n"
	src += "func between(t *testing.T) { asked(t, &core.PlantX) }\nfunc TestJ(t *testing.T) {\n\tplanted.Beside(t)\n\tbetween(t)\n}\n"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a_test.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Setters(dir)
	if err != nil {
		t.Fatal(err)
	}
	for n, want := range map[string]Setting{"TestA": {Sets: true, Says: "Parallel"}, "TestB": {Gated: true, Says: "Beside"}, "TestC": {Sets: true, Says: "Parallel"},
		"TestD": {Sets: true, Says: "Parallel"}, "TestE": {Says: "Parallel"}, "TestF": {Gated: true, Says: "Beside"}, "TestH": {Gated: true, Says: "Beside"}, "TestJ": {Sets: true, Says: "Beside"}, "TestI": {Sets: true, Says: "Parallel"}, "TestG": {Sets: true, Gated: true, Says: "Beside"}} {
		if g := got[n]; g == nil || g.Sets != want.Sets || g.Gated != want.Gated || g.Says != want.Says {
			t.Errorf("%s: %+v, want %+v", n, g, want)
		}
	}
	for _, dir := range []string{"cmd/build", "cmd/gen", "ir", "eval", "emit", "core", "presburger"} {
		all, err := Setters(filepath.Join("..", filepath.FromSlash(dir)))
		if err != nil {
			t.Fatal(err)
		}
		for n, s := range all {
			if s.Says != "" && s.Sets {
				t.Errorf("%s.%s runs beside others and sets, or reads, what is the process's: %s", dir, n, s.Why)
			}
			if s.Says == "Parallel" && s.Gated {
				t.Errorf("%s.%s plants a fault where it is due: it says planted.Beside(t), and not t.Parallel()", dir, n)
			}
		}
	}
}

// ORO_BESIDE=1 writes which tests may, for a hand that marks them.
func TestWhoMayRunBeside(t *testing.T) {
	if os.Getenv("ORO_BESIDE") == "" {
		t.Skip("ORO_BESIDE=1 lists them")
	}
	for _, dir := range strings.Fields(os.Getenv("ORO_BESIDE")) {
		all, err := Setters(filepath.Join("..", filepath.FromSlash(dir)))
		if err != nil {
			t.Fatal(err)
		}
		for n, s := range all {
			if !s.Sets {
				t.Logf("MAY %s %s %v", dir, n, s.Gated)
			}
		}
	}
}
