package main

import (
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"testing"
)

// THE SCHEDULE KEEPS THE TESTS THAT SET APART (groups.go, sideby-2026-12-23): of a package with both kinds, every test is in one group, and a group that runs several at once holds only tests that say so and set nothing.
func TestATestThatSetsRunsInNoWideGroup(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "p"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package p\n\nimport \"testing\"\n\nvar seen int\n\nfunc TestA(t *testing.T) { t.Parallel() }\nfunc TestB(t *testing.T) { t.Parallel() }\nfunc TestC(t *testing.T) { seen++ }\nfunc TestD(t *testing.T) {}\n"
	if err := os.WriteFile(filepath.Join(root, "p", "p_test.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	p := "github.com/hamzamez/oroboros/p"
	listed := map[string][]string{p: {"TestA", "TestB", "TestC", "TestD"}}
	times := map[testKey]float64{{p, "TestA"}: 10, {p, "TestB"}: 10, {p, "TestC"}: 10, {p, "TestD"}: 10}
	wrong := func() (bad []string) {
		in := map[string]int{}
		for _, g := range plan(listed, times, 4, nil, widened(root, listed), nil) {
			for _, n := range g.tests {
				in[n]++
				if (g.wide > 0) != (n == "TestA" || n == "TestB") {
					bad = append(bad, n)
				}
			}
		}
		for _, n := range listed[p] {
			if in[n] != 1 {
				t.Errorf("%s is in %d groups", n, in[n])
			}
		}
		return bad
	}
	if b := wrong(); len(b) > 0 {
		t.Errorf("in the wrong kind of group: %v", b)
	}
	if !planted.Due(t) {
		return
	}
	PlantEveryTestBeside = true
	b := wrong()
	PlantEveryTestBeside = false
	if len(b) == 0 {
		t.Error("with every test beside others, the one that sets should be found in a wide group")
	}
}
