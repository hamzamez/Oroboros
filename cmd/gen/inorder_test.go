package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const inOrderHead = "use io\nuse go/bufio\nuse go/bufio/Writer as buffered\nuse go/compress/gzip\nuse go/encoding/csv\nuse go/encoding/csv/Writer as rows\nuse go/io as gio\nuse go/os/exec\nuse go/os/exec/Cmd\nuse result\n" +
	"export fn main() {\nvar n := 0\nc = exec.Command(\"go\", \"version\")\n"

// WHAT HOLDS A FUNCTION THAT IS CALLED IN ORDER IS CALLED IN ORDER TOO (ADR 0284 item 8): a bufio.Writer over the program's own object, given to a child process, had the object's cell written from the
// goroutine that copies the process's output, with no lock.
func TestWhatHoldsAnOrderedFunction(t *testing.T) {
	planted.Beside(t)
	own := "record { Write : fn(p) { n := (n + len(p)) mod 1000; (len(p), result.'ok(())) } }"
	const over = "may call what it is given from another thread, and is given what holds a function of the program's"
	cases := []struct{ what, body, want string }{
		{"a writer over one, given to a process", "w = bufio.NewWriter(" + own + ")\nignore(Cmd.SetStdout(c, w))\nignore(Cmd.Run(c))\nignore(io.print_int(n))", over},
		{"a writer over a writer over one", "w = csv.NewWriter(bufio.NewWriter(" + own + "))\nignore(rows.Flush(w))\nz = gzip.NewWriter(bufio.NewWriter(" + own + "))\nignore(Cmd.SetStdout(c, z))\nignore(Cmd.Run(c))\nignore(io.print_int(n))", over},
		{"chosen by an if", "w = bufio.NewWriter(" + own + ")\nv = bufio.NewWriter(gio.Discard())\nx = if n == 0 { w } else { v }\nignore(Cmd.SetStdout(c, x))\nignore(Cmd.Run(c))", over},
		{"used here", "w = bufio.NewWriter(" + own + ")\nignore(buffered.WriteString(w, \"abc\"))\nignore(buffered.Flush(w))\nignore(io.print_int(n))\nignore(Cmd.Run(c))", ""},
		{"over a writer of the host's, given to a process", "w = bufio.NewWriter(gio.Discard())\nignore(Cmd.SetStdout(c, w))\nignore(Cmd.Run(c))\nignore(io.print_int(n))", ""},
		{"beside one that holds it", "w = csv.NewWriter(" + own + ")\nignore(rows.Write(w, array { \"a\", \"b\" }))\nignore(Cmd.SetStdout(c, bufio.NewWriter(gio.Discard())))\nignore(Cmd.Run(c))", ""},
	}
	for _, c := range cases {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": inOrderHead + c.body + "\n}\n"})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s\n  want %q\n  got  %v", c.what, c.want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCarrierUnfollowed = true
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": inOrderHead + cases[0].body + "\n}\n"})
	ir.PlantCarrierUnfollowed = false
	if err != nil {
		t.Errorf("planted, the writer not followed: refused all the same, %v", err)
	}
}
