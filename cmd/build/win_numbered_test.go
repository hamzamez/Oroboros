package build

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// WHAT A COMMAND SAYS, NUMBERED (examples/win/numbered.oro): every line of it in its order, the last with no end of its own, a line longer than the pipe's one read among them, and the command's status.
func TestWhatACommandSaysIsNumbered(t *testing.T) {
	dir := t.TempDir()
	var text, want strings.Builder
	for i := 1; i <= 3000; i++ {
		l := strings.Repeat("é", i%7*i%5000) + fmt.Sprint(i*i)
		fmt.Fprintf(&text, "%s\r\n", l)
		fmt.Fprintf(&want, "%d %s\r\n", i, l)
	}
	text.WriteString("last")
	want.WriteString("3001 last")
	file := filepath.Join(dir, "in.txt")
	if err := os.WriteFile(file, []byte(text.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "say.cmd")
	if err := os.WriteFile(script, []byte("@type in.txt\r\n@exit 5\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"windows", "windows32"} {
		c := exec.Command(sysExe(t, "numbered", target), "cmd", "/c", `.\say.cmd`)
		c.Dir = dir
		got, err := c.Output()
		var x *exec.ExitError
		if !errors.As(err, &x) || x.ExitCode() != 5 {
			t.Errorf("%s: %v, and the command's status is 5", target, err)
		}
		if string(got) != want.String() {
			t.Errorf("%s: %d bytes said, and %d are right: %.200q", target, len(got), want.Len(), got)
		}
	}
}
