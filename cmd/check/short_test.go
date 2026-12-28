package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A SHORT CHECK RUNS WHAT A CHANGE AFFECTS (short.go): a test of each merge, one nothing is said of, one whose files changed or that was written in the change, and one about a library file for which the
// compiler now gives other code; and a full run says which failure of its own a short one would not have seen.
func TestAShortCheckRunsWhatAChangeAffects(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "ir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for f, s := range map[string]string{
		"when.txt":     "# PACKAGE TEST WHEN FILES\n\nir TestMerge merge\nir TestHeap own lib/next/heap.oro\nir TestDir own targets/win32/\nir TestSearch night ir/big.go\nir TestEdited night ir/big.go\n",
		"ir/x_test.go": "func TestEdited(t *testing.T) {}\nfunc TestEditedToo(t *testing.T) {}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(f)), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	whens, err := readWhen(filepath.Join(root, "when.txt"))
	if err != nil || len(whens) != 5 {
		t.Fatalf("%d tests read, %v", len(whens), err)
	}
	all := []string{"TestMerge", "TestUnnamed", "TestHeap", "TestDir", "TestSearch", "TestEdited"}
	ran := func(changed, emitted string) string {
		c, e := strings.Fields(changed), strings.Fields(emitted)
		var out []string
		for _, n := range all {
			if k := (testKey{module + "ir", n}); shortRuns(k, whens, c, e, editedIn(root, c)) {
				out = append(out, strings.TrimPrefix(n, "Test"))
			}
		}
		return strings.Join(out, " ")
	}
	for _, c := range []struct{ changed, emitted, want string }{
		{"", "", "Merge Unnamed"},
		{"ir/prove.go", "", "Merge Unnamed"},
		{"lib/next/heap.oro", "", "Merge Unnamed Heap"},
		{"targets/win32/variant.oro", "", "Merge Unnamed Dir"},
		{"targets/win32x/a.oro", "", "Merge Unnamed"},
		{"ir/big.go", "", "Merge Unnamed Search Edited"},
		{"ir/x_test.go", "", "Merge Unnamed Edited"},
		{"ir/prove.go", "lib/next/heap.oro", "Merge Unnamed Heap"},
	} {
		if got := ran(c.changed, c.emitted); got != c.want {
			t.Errorf("changed %q, emitted %q: it runs %q, want %q", c.changed, c.emitted, got, c.want)
		}
	}
	seen := map[testKey]seenTest{{module + "ir", "TestMerge"}: {60, true}, {module + "ir", "TestHeap"}: {120, true}, {module + "ir", "TestSearch"}: {60, false}}
	runs := func(k testKey) bool { return k.test == "TestMerge" }
	if got, want := shortSays(seen, runs), "a short check would have run 1 of these 3 tests, 1 of 4 minutes of their own time, AND MISSED ir.TestHeap"; got != want {
		t.Errorf("it says %q, want %q", got, want)
	}
	if got := shortSays(seen, func(k testKey) bool { return k.test != "TestSearch" }); !strings.HasSuffix(got, "missed no failure") {
		t.Errorf("with every failure seen it says %q", got)
	}
	for _, bad := range []string{"ir TestA", "ir TestA sometimes", "ir TestA own"} {
		_ = os.WriteFile(filepath.Join(root, "bad.txt"), []byte(bad+"\n"), 0o644)
		if _, err := readWhen(filepath.Join(root, "bad.txt")); err == nil {
			t.Errorf("%q is read as a row", bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantShortReadsNoEmission = true
	defer func() { PlantShortReadsNoEmission = false }()
	if got := ran("ir/prove.go", "lib/next/heap.oro"); got != "Merge Unnamed" {
		t.Errorf("asking of files alone it runs %q: this test sees nothing", got)
	}
}
