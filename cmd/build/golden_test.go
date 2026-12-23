package build

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// examples/os/golden.oro RUNS A COMMAND ON EACH CASE (targets/go/os/exec.oro, log/slog.oro; golib-files-2026-12-22): a Cmd's fields written before it
// runs, a context's instant that kills it, an ExitError's status, and a record of each case as slog's JSON. The command is one this test builds,
// which puts its input in capitals, or ends with a status, or never ends. Each line of the log is compared with the one Go's slog writes of the
// same record, its time and how long it took read back from the line.
func TestGoldenComparesACommandsAnswers(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	exe, tool, cases, log := filepath.Join(dir, "golden.exe"), filepath.Join(dir, "tool.exe"), filepath.Join(dir, "cases"), filepath.Join(dir, "log.json")
	write("tool.go", `package main

import (
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)
	switch s := string(in); {
	case s == "three":
		os.Exit(3)
	case s == "ever":
		time.Sleep(time.Minute)
	default:
		os.Stdout.WriteString(strings.Join(os.Args[1:], " ") + strings.ToUpper(s))
	}
}
`)
	if out, err := exec.Command("go", "build", "-o", tool, filepath.Join(dir, "tool.go")).CombinedOutput(); err != nil {
		t.Fatalf("the command: %v\n%s", err, out)
	}
	if err := run("../../targets", "../../examples/os/golden.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, d := range []string{"cases", "good", "slow", "none"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write("cases/a.in", "one\n")
	write("cases/a.out", "-x ONE\n")
	write("cases/b.in", "two")
	write("cases/b.out", "-x two")
	write("cases/c.in", "kept nowhere")
	write("cases/d.in", "three")
	write("cases/d.out", "")
	write("good/a.in", "one\n")
	write("good/a.out", "ONE\n")
	write("slow/e.in", "ever")
	write("slow/e.out", "")
	check := func(want string, status int, args ...string) {
		t.Helper()
		out, err := program(exe, args...).Output()
		got := 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if string(out) != want || got != status {
			t.Errorf("%q: status %d and %q; want %d and %q", args, got, out, status, want)
		}
	}
	check("ok   a\nFAIL b: its output differs\nFAIL c: no answer is kept\nFAIL d: status 3\n", 1, "-log", log, cases, tool, "-x ")
	check("ok   a\n", 0, "-log", log, filepath.Join(dir, "good"), tool)
	check("FAIL e: it did not end in time\n", 1, "-limit", "300ms", filepath.Join(dir, "slow"), tool)
	check("", 2, filepath.Join(dir, "none"), tool)
	check("", 2, cases)

	text, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(strings.TrimSuffix(string(text), "\n"), "\n")
	names, whys, wrote := []string{"a", "b", "c", "d", "a"}, []string{"", "its output differs", "no answer is kept", "status 3", ""}, []string{"-x ONE\n", "-x TWO", "-x KEPT NOWHERE", "", "ONE\n"}
	if len(lines) != len(names) {
		t.Fatalf("%d records:\n%s", len(lines), text)
	}
	for i, line := range lines {
		var r struct {
			Time time.Time
			Took time.Duration
		}
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		level := slog.LevelInfo
		if whys[i] != "" {
			level = slog.LevelError
		}
		var b bytes.Buffer
		h := slog.NewJSONHandler(&b, nil).WithAttrs([]slog.Attr{slog.String("command", tool)})
		rec := slog.NewRecord(r.Time, level, "case", 0)
		rec.Add("name", names[i], "ok", whys[i] == "", "why", whys[i], "bytes", len(wrote[i]), slog.Duration("took", r.Took))
		if err := h.Handle(context.Background(), rec); err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSuffix(line, "\n") + "\n"; got != b.String() || r.Took <= 0 {
			t.Errorf("a record is\n%swant\n%s", got, b.String())
		}
	}
}
