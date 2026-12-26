package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// AN EXAMPLE ANSWERS ALIKE ON EVERY TARGET THAT TAKES IT. The check compares each example's emitted text, and ran none of them: the
// differential runs its own cases, so examples/hash/random.oro printed wrong numbers on windows through a check whose every step
// that runs a program passed (constrow-2026-12-19). Here each example whose one capability is printing (its `use` lines are io and
// the portable modules below, its io operations print) is built for Go, the browser's engine and windows, run with no input in an
// empty directory, and its output required equal. A target may refuse an example, and at least two must take each.
var (
	useLine    = regexp.MustCompile(`(?m)^\s*use\s+(\S+)`)
	ioName     = regexp.MustCompile(`\bio\.([a-z_]+)`)
	entryPoint = regexp.MustCompile(`(?m)^export fn main\(\)`)
	portable   = map[string]bool{"io": true, "num": true, "int": true, "sort": true, "order": true, "result": true, "grammar": true, "text": true,
		"next/heap": true, "next/ring": true, "next/fenwick": true, "next/union": true, "next/algebra": true, "next/fold": true, "next/matrix": true, "next/ways": true, "next/ratio": true}
)

func printsOnly(src string) bool {
	uses := useLine.FindAllStringSubmatch(src, -1)
	if len(uses) == 0 || !entryPoint.MatchString(src) {
		return false
	}
	for _, u := range uses {
		if !portable[u[1]] {
			return false
		}
	}
	for _, n := range ioName.FindAllStringSubmatch(src, -1) {
		if !strings.HasPrefix(n[1], "print") {
			return false
		}
	}
	return true
}

func TestTheExamplesAnswerAlike(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds every printing example on three targets")
	}
	var names []string
	filepath.WalkDir("../../examples", func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".oro") {
			if b, err := os.ReadFile(p); err == nil && printsOnly(string(b)) {
				names = append(names, p)
			}
		}
		return nil
	})
	if len(names) < 25 {
		t.Fatalf("%d examples print and do nothing else: the rule that finds them lost some (33 on 2026-12-19): %v", len(names), names)
	}
	// THE BUILDS SHARE A PROCESS'S STATE, so they are in order, and the runs beside them
	var mu sync.Mutex
	var runs sync.WaitGroup
	out := map[string]map[string]string{}
	for _, p := range names {
		out[p] = map[string]string{}
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		checked := strings.Contains(string(src), "oro-build -checked") // as its own first lines build it
		for _, target := range []string{"go", "js", "windows"} {
			art, mk := artifact(t.TempDir(), target)
			cmd, err := built(mk, func() error { return run("../../targets", p, target, art, "../../lib", false, checked, "") })
			if err != nil {
				continue // refused there: a target may decline a program
			}
			cmd.Dir = t.TempDir()
			runs.Add(1)
			go func() {
				defer runs.Done()
				b, err := cmd.Output()
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					t.Errorf("%s on %s: %v", p, target, err)
				}
				out[p][target] = strings.Join(strings.Fields(string(b)), " ")
			}()
		}
	}
	runs.Wait()
	for _, p := range names {
		if len(out[p]) < 2 {
			t.Errorf("%s: %d target(s) take it, so nothing is compared", p, len(out[p]))
		}
		first, at := "", ""
		for _, target := range []string{"go", "js", "windows"} {
			got, ok := out[p][target]
			switch {
			case !ok:
			case at == "":
				first, at = got, target
			case got != first:
				t.Errorf("%s prints on %s\n  %.300s\nand on %s\n  %.300s", p, at, first, target, got)
			}
		}
		if first == "" {
			t.Errorf("%s prints nothing", p)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the fault that passed every other step
	src, err := os.ReadFile("../../examples/hash/random.oro")
	if err != nil {
		t.Fatal(err)
	}
	llvm.PlantWideLiteralSigned = true
	got, err := runOnMayFail(t, string(src), "windows")
	llvm.PlantWideLiteralSigned = false
	if want := out[filepath.Join("../../examples", "hash", "random.oro")]["go"]; err != nil || want == "" || got == want {
		t.Errorf("with a wide literal spelled signed, random should print other numbers on windows, so the witness can fail: %v", err)
	}
}
