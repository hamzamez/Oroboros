package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TEST PAST ITS BUDGET BESIDE THE REST IS TIMED ALONE before it is a review (groups.go, askSlowAgain): within it alone, the step passed; one that fails when it is asked again leaves the step what it was.
func TestASlowTestIsTimedAlone(t *testing.T) {
	root := t.TempDir()
	c := &checker{root: root, work: filepath.Join(root, ".check")}
	for p, text := range map[string]string{
		"go.mod":      "module m\n\ngo 1.24\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestQuick(t *testing.T) {}\n\nfunc TestBroken(t *testing.T) { t.Fatal() }\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	build := exec.Command("go", "test", "-c", "-o", c.testBin("p"), "./p")
	build.Dir = root
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	asked := func(test string, retest bool) result {
		c.results = map[string]result{"compiler": {status: review, detail: "1 test(s) past their budget"}}
		c.slowTests, c.retest, c.slowOnes = true, retest, []testKey{{"p", test}}
		c.askSlowAgain()
		return c.results["compiler"]
	}
	if r := asked("TestQuick", false); r.status != pass || !strings.Contains(r.detail, "within their budget alone") {
		t.Errorf("quick alone: %s, %s", r.status, r.detail)
	}
	if r := asked("TestBroken", false); r.status != review {
		t.Errorf("one that fails when asked again: %s", r.status)
	}
	if r := asked("TestQuick", true); r.status != review {
		t.Errorf("-retest records the times it saw, and asks for none: %s", r.status)
	}
	if !planted.Due(t) {
		return
	}
	PlantSlowOnce = true
	defer func() { PlantSlowOnce = false }()
	if r := asked("TestQuick", false); r.status != review {
		t.Error("PlantSlowOnce: the step passes still, so this test cannot see it")
	}
}
