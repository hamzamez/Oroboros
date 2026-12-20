package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// covered says pkg is one of the compiler step's `go test` patterns, `./x/` the package x and `./x/...` x and below it.
func covered(pkg string) bool {
	dir := strings.TrimPrefix(pkg, "github.com/hamzamez/Oroboros/")
	for _, pat := range compilerPackages {
		p := strings.TrimSuffix(strings.TrimPrefix(pat, "./"), "/")
		if sub, ok := strings.CutSuffix(p, "/..."); ok {
			if dir == sub || strings.HasPrefix(dir, sub+"/") {
				return true
			}
		} else if dir == p {
			return true
		}
	}
	return false
}

// EVERY TESTED PACKAGE IS CHECKED (storagecall-2026-12-07's follow-up): each package of the module with a test file is the
// compiler step's or another step's by name. eval, the compiler since 2026-12-05, and presburger had been neither, their tests
// run by nothing, and four failed unseen. The planted fault: a package the step does not name is found.
func TestEveryTestedPackageIsChecked(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	// -e: a test elsewhere writing a generated file into a temporary directory of the tree (cmd/gen's genGo) makes a package
	// that does not load at that moment, which failed the listing whole; it has no tests, and is skipped
	// A LISTING IS A SNAPSHOT OF A TREE OTHER TESTS CHANGE: those processes make and remove their temporary directories inside it,
	// and a walk that meets one half made sees a part of the module (twice under the check's load, 2026-12-08). One that sees
	// fewer than ten tested packages met that race and is taken again.
	var tested [][]string
	var why string
	for try := 0; try < 5; try++ {
		cmd := exec.Command("go", "list", "-e", "-f", "{{.ImportPath}} {{len .TestGoFiles}} {{len .XTestGoFiles}}", "./...")
		cmd.Dir = root
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		tested, why = nil, strings.TrimSpace(stderr.String())
		if err != nil {
			why = err.Error() + ": " + why
			time.Sleep(time.Second)
			continue
		}
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if f := strings.Fields(l); len(f) == 3 && (f[1] != "0" || f[2] != "0") {
				tested = append(tested, f)
			}
		}
		if len(tested) >= 10 {
			break
		}
		time.Sleep(time.Second)
	}
	if len(tested) < 10 {
		t.Fatalf("%d tested packages: the listing cannot see the module (%s)", len(tested), why)
	}
	for _, f := range tested {
		if !covered(f[0]) && stepPackages[f[0]] == "" {
			t.Errorf("%s has tests no step runs: add it to compilerPackages or stepPackages (cmd/check/groups.go)", f[0])
		}
	}
	if covered("github.com/hamzamez/Oroboros/nowhere") || !covered("github.com/hamzamez/Oroboros/ir/llvm") || !covered("github.com/hamzamez/Oroboros/eval") {
		t.Error("covered does not read the patterns as go test does")
	}
}
