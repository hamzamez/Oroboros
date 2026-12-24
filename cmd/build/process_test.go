package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE PROGRAMS OF docs/concurrency-programs.md, whole, on each target that has processes: a room each of whose members hears what one says, a sum whose workers may die at any line, and a server
// asked more than it can do. The order things happen in is the scheduler's, one function of the program, so each target says the same.
// Planted, on windows: what is sent lent and not kept, so given back before it is read; and a process's crash the program's.
func TestTheProgramsOfProcesses(t *testing.T) {
	planted.Beside(t)
	want := map[string]string{
		"room":   "1 hello 2 hello 2 anyone?",
		"total":  "4340 and 20 lines lost",
		"front":  "twelve are answered read 14",
		"group":  "the sum is 10 begun 4 times",
		"primes": "62 primes, the last 293",
		"late":   "a: read in 20 c: read in 100 b: not in 300",
	}
	says := func(name, target string) (string, error) {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", "processes", name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		return runOnMayFail(t, string(src), target)
	}
	for name := range want {
		for _, target := range []string{"go", "browser", "windows", "windows32"} {
			if got, err := says(name, target); err != nil || got != want[name] {
				t.Errorf("%s on %s says %q, %v, want %q", name, target, got, err, want[name])
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&ir.PlantMessageLent, &ir.PlantCrashRealized} {
		*p = true
		got, err := says("total", "windows")
		*p = false
		if err == nil && got == want["total"] {
			t.Error("planted, and the sum is right still")
		}
	}
}
