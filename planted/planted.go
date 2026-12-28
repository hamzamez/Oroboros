// Package planted says when a test is held to its planted faults.
//
// A planted fault shows that a test can fail: it is a test of the test, and what it finds is
// that a witness has gone blind. It computes nothing of the compiler's answers, which the
// test's own assertions say, in every run. Its compiles were 38% of cmd/build's time, so the
// check asks for the faults once a day, in the run from scratch, and in an incremental run of
// the tests that the change edits, whose witnesses are new (hamza, 2026-11-30: "B").
package planted

import (
	"hash/fnv"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Due reports whether the calling test is held to its planted faults in this run: always,
// but in an incremental run of the check (ORO_FAULTS=edited), where a file that is not among
// those the change edits (ORO_FAULT_FILES, by `;`) is not.
func Due(t testing.TB) bool {
	t.Helper()
	return DueAt(t, 1)
}

// DueAt is Due for the test file skip frames above DueAt's caller: a helper shared by several files (cmd/gen's
// logicPlanted) asks for the file that called it, so a witness is run where its own file is edited.
func DueAt(t testing.TB, skip int) bool {
	t.Helper()
	if os.Getenv("ORO_FAULTS") != "edited" {
		return true
	}
	_, file, _, ok := runtime.Caller(skip + 1)
	if !ok {
		return true
	}
	if !Edited(filepath.ToSlash(file), os.Getenv("ORO_FAULT_FILES")) {
		t.Log("the planted faults are the daily run's: this file is not edited")
		return false
	}
	return true
}

// Edited says whether a source file's absolute path is one of the listed repository paths.
func Edited(file, list string) bool {
	for _, p := range strings.Split(list, ";") {
		if p != "" && strings.HasSuffix(file, "/"+p) {
			return true
		}
	}
	return false
}

// Nightly leaves a test to the night's run (cmd/check -night) unless one of files, what it is a test of, is among those the branch changes: hamza, 2026-12-19, of
// a slow test of one part of the compiler that a merge seldom touches. Run by hand it runs.
func Nightly(t testing.TB, files ...string) {
	t.Helper()
	changed, merge := os.LookupEnv("ORO_CHANGED")
	if !merge {
		return
	}
	for _, f := range files {
		if strings.Contains(";"+changed+";", ";"+f+";") {
			return
		}
	}
	t.Skipf("the night's: none of %s is changed", strings.Join(files, ", "))
}

// Sample is how many of a random test's full cases this run draws: all of them in a run from scratch or by hand, a quarter (at
// least one) in an incremental run of the check (ORO_PROPERTY=sample), where each run draws fresh seeds, so the cases accumulate
// over runs at a quarter of the cost (ir/property_test.go's propertyCases, checktrim-2026-12-18). A fixed seed a test always
// draws, a fault's witness among them, is no sample: only the fresh draws are counted by it.
func Sample(full int) int {
	if os.Getenv("ORO_PROPERTY") != "sample" || full <= 1 {
		return full
	}
	return max(full/4, 1)
}

// Seed is what a random search draws from: of the code it reads (ORO_DRAW, the check's key of the test's package) and the test's name, so that a verdict is a function of its key as every other test's is, and each change of the compiler
// draws again; by hand, the clock's. A draw from the clock made a merge's verdict luck, once in eighty runs for one test (resume-2026-12-23). PlantSeedOfTheClock.
func Seed(t testing.TB) int64 {
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil { // said by hand, to draw again what failed: half the searches read it and half did not, and a program one drew was lost (pastrung-2026-12-28)
		return v
	}
	key := os.Getenv("ORO_DRAW")
	if key == "" || PlantSeedOfTheClock {
		return time.Now().UnixNano()
	}
	h := fnv.New64a()
	h.Write([]byte(key + "\x00" + t.Name()))
	return int64(h.Sum64() >> 1)
}

// PlantSeedOfTheClock draws from the clock under the check too (TestASearchDrawsFromTheCodeItReads).
var PlantSeedOfTheClock bool

// Beside lets a test run beside others of its process where its faults are not due: one that plants a fault changes the compiler for every test running, so it runs alone (sideby-2026-12-23). A test with no fault says t.Parallel itself.
func Beside(t *testing.T) {
	t.Helper()
	if !DueAt(t, 1) {
		t.Parallel()
	}
}

// ReadsBy is what a test puts in the environment of a compiler it starts, so that what that one loads is said to be the test's (core.SayLoad): the outermost test's name, which the check keys.
func ReadsBy(t testing.TB) string {
	n, _, _ := strings.Cut(t.Name(), "/")
	return "ORO_READS_BY=" + n
}
