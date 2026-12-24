package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE PROGRAMS OF docs/concurrency-programs.md, whole, on each target that has processes: a room each of whose members hears what one says, a sum whose workers may die at any line, and a server
// asked more than it can do. The order things happen in is the scheduler's, one function of the program, so each target says the same.
func TestTheProgramsOfProcesses(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"room":  "1 hello\n2 hello\n2 anyone?\n",
		"total": "4340 and 20 lines lost\n",
		"front": "twelve are answered\nread 14\n",
	} {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", "processes", name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range []string{"go", "browser"} {
			if got, err := runOn(t, string(src), target); err != nil || strings.ReplaceAll(got, "\r", "") != want {
				t.Errorf("%s on %s says %q, %v, want %q", name, target, got, err, want)
			}
		}
	}
}
