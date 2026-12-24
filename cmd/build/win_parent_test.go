package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE PROCESS THAT STARTED IT (examples/win/parent.oro) is this one: a picture of the processes, a record filled at each call, its size written by the layout, and a text in an array of 260 bytes inside it.
func TestAProcessFindsTheOneThatStartedIt(t *testing.T) {
	me, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%d running %s", os.Getpid(), filepath.Base(me))
	for _, target := range []string{"windows", "windows32"} {
		if got := strings.TrimSpace(winRun(t, "parent", target, ".")); got != want {
			t.Errorf("%s: %q, want %q", target, got, want)
		}
	}
}
