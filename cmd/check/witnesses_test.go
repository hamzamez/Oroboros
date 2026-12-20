package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE WITNESSES ARE THE TESTS THAT PLANT: by `planted.Due`, by a fault switched on, or by a helper that does, and no other.
func TestTheWitnessesAreTheTestsThatPlant(t *testing.T) {
	dir := t.TempDir()
	// written with a mark in place of "Plant", so that the count of faults switched on without asking (planted's) reads none here
	src := strings.ReplaceAll(`package p

func TestDue(t *testing.T) {
	if !planted.Due(t) {
		return
	}
}

func TestOn(t *testing.T) {
	ir.@X, eval.Factor = true, false
}

func TestByHelper(t *testing.T) {
	logicPlanted(t, "x")
}

func TestAProgramInIt(t *testing.T) {
	src := `+"`"+`fn f() {
}
`+"`"+`
	_ = src
	if !planted.Due(t) {
		return
	}
}

func TestNone(t *testing.T) {
	x := @Y // read, not planted
	_ = x
}

func logicPlanted(t *testing.T, s string) {
	@Z = true
}
`, "@", "Pl"+"ant")
	if err := os.WriteFile(filepath.Join(dir, "p_test.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := witnessTests(dir, "github.com/hamzamez/Oroboros/.")
	for name, want := range map[string]bool{"TestDue": true, "TestOn": true, "TestByHelper": true, "TestAProgramInIt": true, "TestNone": false} {
		if got[name] != want {
			t.Errorf("%s: %v, want %v", name, got[name], want)
		}
	}
	PlantWitnessesUnread = true
	got = witnessTests(dir, "github.com/hamzamez/Oroboros/.")
	PlantWitnessesUnread = false
	if got["TestDue"] {
		t.Error("with the test's own body unread, TestDue is to be missed: the test cannot fail")
	}
	// and the repository has them where they are
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(witnessTests(root, "github.com/hamzamez/Oroboros/cmd/build")); n < 100 {
		t.Errorf("%d witnesses of cmd/build", n)
	}
	if !witnessTests(root, "github.com/hamzamez/Oroboros/cmd/gen")["TestTheRealizationsByTheEvaluator"] {
		t.Error("TestTheRealizationsByTheEvaluator, whose program has a `}` at a line's start, is a witness")
	}
}
