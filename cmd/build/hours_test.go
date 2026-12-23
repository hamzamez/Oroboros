package build

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// examples/lines/hours.oro HAS A SET OF FLAGS FOR EACH COMMAND (targets/go/flag.oro; golib-files-2026-12-22): a FlagSet whose Parse answers its
// failure. The messages wanted are written here by Go's flag, given the same flags and the same arguments, and the sums by Go's time.
func TestHoursReadsACommandsFlags(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe, sheet := filepath.Join(dir, "hours.exe"), filepath.Join(dir, "sheet.txt")
	if err := run("../../targets", "../../examples/lines/hours.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	// what Go's flag says of a sum's arguments, and the status the program gives for it
	said := func(args ...string) (string, int) {
		var b bytes.Buffer
		fs := flag.NewFlagSet("hours sum", flag.ContinueOnError)
		fs.SetOutput(&b)
		fs.String("since", "", "the first day counted")
		fs.String("project", "", "one project alone")
		fs.Bool("l", false, "each line counted too")
		err := fs.Parse(args)
		if err == nil {
			t.Fatalf("%q parses", args)
		}
		if errors.Is(err, flag.ErrHelp) {
			return b.String(), 0
		}
		return b.String(), 2
	}
	check := func(out string, status int, stderr string, args ...string) {
		t.Helper()
		cmd := program(exe, append([]string{"-file", sheet}, args...)...)
		var o, e bytes.Buffer
		cmd.Stdout, cmd.Stderr = &o, &e
		err := cmd.Run()
		got := 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if got != status || o.String() != out || (stderr != "*" && e.String() != stderr) {
			t.Errorf("%q: status %d, %q and %q; want %d, %q and %q", args, got, o.String(), e.String(), status, out, stderr)
		}
	}
	want := ""
	for _, l := range []struct{ on, d, p string }{{"2026-12-01", "1h30m", "oro"}, {"2026-12-03", "45m", "book club"}, {"2026-12-05", "2h10m30s", "oro"}} {
		check("", 0, "", "add", "-for", l.d, "-on="+l.on, l.p)
		d, err := time.ParseDuration(l.d)
		if err != nil {
			t.Fatal(err)
		}
		want += l.on + " " + d.String() + " " + l.p + "\n"
	}
	if got, err := os.ReadFile(sheet); err != nil || string(got) != want {
		t.Errorf("the sheet is %q, %v; want %q", got, err, want)
	}
	check("4h25m\n", 0, "", "sum")
	check("3h40m\n", 0, "", "sum", "-project", "oro")
	check("2026-12-05 2h10m oro\n2h10m\n", 0, "", "sum", "-l", "-since", "2026-12-04")
	for _, args := range [][]string{{"-h"}, {"-x"}, {"-since"}, {"-l=maybe"}, {"---"}} {
		msg, status := said(args...)
		check("", status, msg, append([]string{"sum"}, args...)...)
	}
	check("", 2, "*", "add", "-for", "1h")
	check("", 2, "*", "add", "-on", "2026-13-01", "-for", "1h", "oro")
	check("", 2, "*", "forget")
	check("", 2, "*")
	// past the int64 of nanoseconds a Go program would sum in: 2^63 ns is 2562047h47m16.85s
	f, err := os.OpenFile(sheet, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(f, "2026-12-06 2562047h0m0s long\n2026-12-06 2562047h0m0s long\n")
	f.Close()
	check("5124094h0m\n", 0, "", "sum", "-project", "long")
	os.WriteFile(sheet, []byte("2026-12-01 1h a\n2026-12-01 soon a\n"), 0o600)
	check("", 1, "hours: the sheet is not one at line 2\n", "sum")
}
