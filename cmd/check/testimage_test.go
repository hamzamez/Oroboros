package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TEST IS KEYED ON ITS OWN CODE (testimage.go): each edit moves the images of the tests that run what was edited, and no other's.
func TestATestIsKeyedOnItsOwnCode(t *testing.T) {
	const a = "package p\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { deep(t) }\nfunc TestB(t *testing.T) { t.Log(1) }\nfunc TestText(t *testing.T) { t.Log(\"a_test.go\") }\n"
	const b = "package p\n\nimport \"testing\"\n\nfunc deep(t *testing.T) { help(t) }\nfunc help(t *testing.T) { t.Log(2) }\n"
	images := func(files map[string]string) map[string]string {
		dir := t.TempDir()
		for n, s := range files {
			if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return testImages(dir)
	}
	base := images(map[string]string{"a_test.go": a, "b_test.go": b})
	if base["TestA"] == "" || base["TestB"] == "" || base["TestText"] != "" {
		t.Fatalf("A and B have an image, and what names a test file has none: %v", base)
	}
	moved := func(files map[string]string) []string {
		var out []string
		now := images(files)
		for _, n := range []string{"TestA", "TestB"} {
			if now[n] != base[n] {
				out = append(out, n)
			}
		}
		return out
	}
	edit := func(s, old, new string) string {
		i := len(s) - len(old)
		for ; s[i:i+len(old)] != old; i-- {
		}
		return s[:i] + new + s[i+len(old):]
	}
	helper := map[string]string{"a_test.go": a, "b_test.go": edit(b, "Log(2)", "Log(3)")}
	for _, c := range []struct {
		what  string
		files map[string]string
		want  []string
	}{
		{"a helper two calls down", helper, []string{"TestA"}},
		{"one test's body", map[string]string{"a_test.go": edit(a, "Log(1)", "Log(9)"), "b_test.go": b}, []string{"TestB"}},
		{"a comment", map[string]string{"a_test.go": a + "// said\n", "b_test.go": b}, nil},
		{"another test", map[string]string{"a_test.go": a + "func TestC(t *testing.T) {}\n", "b_test.go": b}, nil},
		{"what acts unnamed", map[string]string{"a_test.go": a + "func init() { print(1) }\n", "b_test.go": b}, []string{"TestA", "TestB"}},
		{"a variable", map[string]string{"a_test.go": a + "var x = 1\n", "b_test.go": b}, []string{"TestA", "TestB"}},
	} {
		if got := moved(c.files); !slices.Equal(got, c.want) {
			t.Errorf("%s: moves %v, want %v", c.what, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantImageOfTheTestAlone = true
	defer func() { PlantImageOfTheTestAlone = false }()
	base = images(map[string]string{"a_test.go": a, "b_test.go": b})
	if got := moved(helper); len(got) != 0 {
		t.Errorf("PlantImageOfTheTestAlone: a helper edited still moves %v, so this test cannot see it", got)
	}
}

// A TEST IS KEYED ON THE BASELINE IT READS, and on the witnesses it runs, neither of which its package's key holds.
func TestATestIsKeyedOnTheBaselineItReads(t *testing.T) {
	images := func(bound, witness string) map[string]string {
		root := t.TempDir()
		for p, s := range map[string]string{
			"gauntlet/check/evalsize.txt": bound,
			"p/a_test.go": "package p\n\nimport \"testing\"\n\nvar witnesses = []struct{ dir, plant, test string }{{\"q\", \"ir.PlantX\", \"TestW\"}}\n" +
				"func TestA(t *testing.T) { open(\"evalsize.txt\") }\nfunc TestB(t *testing.T) { t.Log(1) }\nfunc TestC(t *testing.T) { t.Log(witnesses) }\n",
			"q/w_test.go": "package q\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) { t.Log(" + witness + ") }\n",
		} {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return testImages(filepath.Join(root, "p"))
	}
	moved := func() string {
		base, out := images("10", "1"), ""
		bound, witness := images("9", "1"), images("10", "2")
		for _, n := range []string{"TestA", "TestB", "TestC"} {
			if base[n] == "" {
				t.Fatalf("%s has no image", n)
			}
			if bound[n] != base[n] {
				out += n + " by the bound;"
			}
			if witness[n] != base[n] {
				out += n + " by the witness;"
			}
		}
		return out
	}
	if got := moved(); got != "TestA by the bound;TestC by the witness;" {
		t.Errorf("moved: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantImageOfNoBaseline = true
	defer func() { PlantImageOfNoBaseline = false }()
	if got := moved(); got != "" {
		t.Errorf("planted, moved: %q", got)
	}
}
