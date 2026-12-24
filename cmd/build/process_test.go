package build

import (
	"os"
	"path/filepath"
	"testing"
)

// THE PROGRAMS OF docs/concurrency-programs.md, whole, on the host: a room each of whose members hears what one says, a sum whose workers may die at any line, and a server asked more than it can do.
func TestTheProgramsOfProcesses(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"room":  "1 hello\n2 hello\n2 anyone?\n",
		"total": "4340 20\n",
		"front": "true\nread 14\n",
	} {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", "processes", name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := buildAndRun(t, string(src), "go", ""); got != want {
			t.Errorf("%s says %q, want %q", name, got, want)
		}
	}
}
