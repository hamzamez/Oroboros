package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// WHICH PLANTED FAULTS A RUN PLANTS (hamza, 2026-12-19: "plant only the affected bugs at a merge, all nightly"). A planted fault is a test of a test: it
// shows that a witness can still fail, and what it finds is a witness gone blind, never a fault of the compiler's. So
//
//   - a plain run plants those of the test files the change edits (editedTests);
//   - a run from scratch, before a merge into main, those the branch affects: of each test file changed since main, and of each that
//     switches a fault on whose declaration is in a code file changed since main;
//   - `-night`, once a day at night, every one.
//
// What it leaves until the night is a witness gone blind by a change in another file than its fault's, as base64-2026-12-19's two were.

// declaredFault is a line declaring faults: `var PlantX bool`, `var PlantX, PlantY bool`, or one of a block.
var declaredFault = regexp.MustCompile(`(?m)^(?:var |\t)(Plant[A-Z]\w*(?:, Plant[A-Z]\w*)*) bool`)

var faultName = regexp.MustCompile(`\bPlant[A-Z]\w*`)

// affected are the test files, of all those given, whose faults a change plants: the changed ones, and those that name a fault a changed code file
// declares. text gives a file's contents, "" where it is gone.
func affected(changed, tests []string, text func(string) string) []string {
	out, faults := map[string]bool{}, map[string]bool{}
	for _, p := range changed {
		switch {
		case strings.HasSuffix(p, "_test.go"):
			out[p] = true
		case strings.HasSuffix(p, ".go"):
			for _, m := range declaredFault.FindAllStringSubmatch(text(p), -1) {
				for _, n := range strings.Split(m[1], ", ") {
					faults[n] = true
				}
			}
		}
	}
	for _, p := range tests {
		if out[p] || len(faults) == 0 || PlantAffectedByFileAlone {
			continue
		}
		for _, n := range faultName.FindAllString(text(p), -1) {
			if faults[n] {
				out[p] = true
				break
			}
		}
	}
	var ps []string
	for p := range out {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}

// PlantAffectedByFileAlone plants the faults of changed test files alone (TestAMergePlantsWhatItAffects).
var PlantAffectedByFileAlone bool

// sinceMain are the files that differ from where the branch left main, the working tree's and the untracked ones with them; on main itself, the last
// commit's. ok is false where git cannot say, and then every fault is planted.
func (c *checker) sinceMain() (changed []string, ok bool) {
	git := func(args ...string) ([]string, bool) {
		cmd := exec.Command("git", args...)
		cmd.Dir = c.root
		b, err := cmd.Output()
		return strings.Fields(string(b)), err == nil
	}
	base, ok1 := git("merge-base", "main", "HEAD")
	head, ok2 := git("rev-parse", "HEAD")
	if !ok1 || !ok2 || len(base) != 1 || len(head) != 1 {
		return nil, false
	}
	from := base[0]
	if from == head[0] {
		from = "HEAD~1"
	}
	diff, ok1 := git("diff", "--name-only", from)
	fresh, ok2 := git("ls-files", "-o", "--exclude-standard")
	return append(diff, fresh...), ok1 && ok2
}

// faultFiles are the test files whose faults this run plants, by `;`; all is true where it plants every one.
func (c *checker) faultFiles() (files string, all bool) {
	if c.incremental {
		return c.editedTests(), false
	}
	changed, ok := c.sinceMain()
	if c.witnesses {
		return "", true
	}
	if c.night || !ok {
		return "", true
	}
	var tests []string
	cmd := exec.Command("git", "ls-files", "-c", "-o", "--exclude-standard", "--", "*_test.go")
	cmd.Dir = c.root
	b, err := cmd.Output()
	if err != nil {
		return "", true
	}
	tests = strings.Fields(string(b))
	return strings.Join(affected(changed, tests, func(p string) string {
		b, _ := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(p)))
		return string(b)
	}), ";"), false
}

// faultsSaid is the line that says when every fault was last planted, so that the night's run, left out, is not forgotten.
func faultsSaid(last string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, last)
	if err != nil {
		return "every planted fault: never recorded; `go run ./cmd/check -night`, at night"
	}
	age := now.Sub(t).Round(time.Hour)
	if age > 36*time.Hour {
		return fmt.Sprintf("every planted fault: last %s ago, OVERDUE; `go run ./cmd/check -night`, at night", age)
	}
	return fmt.Sprintf("every planted fault: last %s ago", age)
}
