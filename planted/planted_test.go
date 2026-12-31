package planted

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// A test's faults are due in a plain run, in an incremental one where its file is edited,
// and not otherwise.
func TestAFaultIsDueWhereItsTestIsEdited(t *testing.T) {
	t.Setenv("ORO_FAULTS", "")
	if !Due(t) {
		t.Error("a run from scratch asks for every fault")
	}
	t.Setenv("ORO_FAULTS", "edited")
	t.Setenv("ORO_FAULT_FILES", "cmd/build/absent_test.go;ir/ir_test.go")
	if Due(t) {
		t.Error("an incremental run, this file not edited: its faults are not due")
	}
	t.Setenv("ORO_FAULT_FILES", "ir/ir_test.go;planted/planted_test.go")
	if !Due(t) {
		t.Error("an incremental run, this file edited: its faults are due")
	}
	for _, c := range []struct {
		file, list string
		want       bool
	}{
		{"/d/oroboros/cmd/build/a_test.go", "cmd/build/a_test.go", true},
		{"/d/oroboros/cmd/build/aa_test.go", "cmd/build/a_test.go", false},
		{"/d/oroboros/xcmd/build/a_test.go", "cmd/build/a_test.go", false},
		{"/d/oroboros/cmd/build/a_test.go", "", false},
	} {
		if Edited(c.file, c.list) != c.want {
			t.Errorf("%s of %q: want %v", c.file, c.list, c.want)
		}
	}
}

// A helper shared by several files asks for the file that called it.
func TestAHelpersFaultIsDueWhereItsCallerIsEdited(t *testing.T) {
	helper := func() bool { return DueAt(t, 1) }
	t.Setenv("ORO_FAULTS", "edited")
	t.Setenv("ORO_FAULT_FILES", "planted/planted_test.go")
	if !helper() {
		t.Error("the caller's file edited: due")
	}
	t.Setenv("ORO_FAULT_FILES", "planted/planted.go")
	if helper() {
		t.Error("only the package's own file edited: not due")
	}
}

// ungated names the functions of a test file's source that switch a fault on and never ask whether it is due.
var (
	funcRe   = regexp.MustCompile(`(?ms)^func (\w+)\(.*?\{\n(.*?)^\}`)
	switchRe = regexp.MustCompile(`(\bPlant\w+|\*p) = true|(\bPlant\w+|\*p), [^=\n]*= true`)
)

func ungated(src string) []string {
	var out []string
	for _, m := range funcRe.FindAllStringSubmatch(src, -1) {
		if switchRe.MatchString(m[2]) && !strings.Contains(m[2], "planted.Due") && !strings.Contains(m[2], "DueAt(t") {
			out = append(out, m[1])
		}
	}
	return out
}

// THE FAULTS STAY THE DAILY RUN'S (hamza, 2026-11-30, "B"; checkcost-2026-12-16). A test that switches a fault on without
// asking Due runs that fault's compiles in every incremental check: 513 tests did, 3,604 of the compiler step's 7,931
// recorded seconds, the slowest fault 90 s of a weakened prover's search. The count may only fall; a new test asks Due.
const ungatedMost = 367

func TestEveryFaultAsksWhetherItIsDue(t *testing.T) {
	if got := ungated("func TestA(t *testing.T) {\n\tir.PlantX = true\n}\nfunc TestB(t *testing.T) {\n\tif planted.Due(t) {\n\t\tir.PlantY = true\n\t}\n}\n"); len(got) != 1 || got[0] != "TestA" {
		t.Fatalf("the count sees an ungated fault and only that: %v", got)
	}
	n := 0
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // another package's test made it and removed it, mid-walk (cmd/gen's surfacetest folders)
		}
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "gauntlet" || d.Name() == "experiments" || strings.HasPrefix(d.Name(), ".")) && p != ".." {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		n += len(ungated(string(b)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	switch {
	case n > ungatedMost:
		t.Errorf("%d functions switch a fault on without asking planted.Due, more than %d: a new one asks it", n, ungatedMost)
	case n < ungatedMost:
		t.Errorf("%d functions switch a fault on without asking planted.Due, fewer than %d: lower ungatedMost to %d", n, ungatedMost, n)
	}
}

// A PLAIN RUN DRAWS A QUARTER (Sample): the whole count by hand or from scratch, a quarter and at least one in the check's
// incremental run.
func TestASampleIsAQuarterInAPlainRun(t *testing.T) {
	t.Setenv("ORO_PROPERTY", "")
	if Sample(40) != 40 || Sample(1) != 1 {
		t.Errorf("by hand a test draws its whole count: %d of 40", Sample(40))
	}
	t.Setenv("ORO_PROPERTY", "sample")
	if Sample(40) != 10 || Sample(3) != 1 || Sample(1) != 1 {
		t.Errorf("sampled, a quarter and at least one: %d of 40, %d of 3", Sample(40), Sample(3))
	}
}

// A SEARCH DRAWS FROM THE CODE IT READS (planted.Seed): under the check the same code gives a test the same cases, so its verdict is of the code and not of the hour; other code, or another test, draws others. Planted: the clock's.
func TestASearchDrawsFromTheCodeItReads(t *testing.T) {
	t.Setenv("ORO_DRAW", "one")
	a := Seed(t)
	time.Sleep(time.Millisecond)
	if b := Seed(t); a != b {
		t.Errorf("the same code draws %d and then %d", a, b)
	}
	t.Run("another", func(u *testing.T) {
		if Seed(u) == a {
			t.Error("another test draws the same")
		}
	})
	t.Setenv("ORO_DRAW", "two")
	if Seed(t) == a {
		t.Error("other code draws the same")
	}
	t.Setenv("ORO_SEED", "17")
	if Seed(t) != 17 {
		t.Error("a seed said by hand is not the one drawn from")
	}
	t.Setenv("ORO_SEED", "")
	if !DueAt(t, 0) {
		return
	}
	PlantSeedOfTheClock = true
	defer func() { PlantSeedOfTheClock = false }()
	a = Seed(t)
	time.Sleep(20 * time.Millisecond)
	if Seed(t) == a {
		t.Error("PlantSeedOfTheClock: the draw stands still, so this test cannot see it")
	}
}
