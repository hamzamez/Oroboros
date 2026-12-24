package build

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// examples/lines/merge.oro MERGES SORTED FILES by Go's container/heap over an object of the program's (ADR 0284): every line of every file, in order, an empty file and a last line with no end among them.
func TestMergeOfSortedFiles(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "lines/merge.oro")
	var names, want []string
	for k := range 7 {
		var lines []string
		for i := range k * k * 3 {
			lines = append(lines, fmt.Sprintf("%03d line é %d", (i*7919+k*31)%500, i%3))
		}
		slices.Sort(lines)
		names = append(names, fileOf(t, fmt.Sprintf("m%d.txt", k), strings.Join(lines, "\n")))
		want = append(want, lines...)
	}
	slices.Sort(want)
	got, err := exec.Command(exe, names...).Output()
	if err != nil || string(got) != strings.Join(want, "\n")+"\n" {
		t.Errorf("merged %d lines of %d files: %v\n%.400s", len(want), len(names), err, got)
	}
	long := fileOf(t, "long.txt", "a\n"+strings.Repeat("b", 70000)+"\nc\n") // past what Go's Scanner holds of a line
	if out, err := exec.Command(exe, names[1], long).CombinedOutput(); err == nil || !strings.Contains(string(out), "a file is not read to its end") {
		t.Errorf("a line that is not read ends its file in silence: %v\n%.300s", err, out)
	}
}
