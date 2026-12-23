package build

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// LOG'S FATAL AND PANIC ARE FUNCTIONS INTO ∅ (logfatal-2026-12-21, ADR 0090): `half`'s odd arm is log.Fatalf, so its claim 0..500
// is the even arm's, and a function that must answer a value ends in a call that never returns. Fatalf exits 1, Panicln crashes the
// process, which Go's runtime ends with status 2, and the line each logs is on standard error. The argument is dynamic, the
// program's own name tested, so the paths are the run's.
func TestLogsFatalAndPanicNeverReturn(t *testing.T) {
	t.Parallel()
	prog := func(k, guard string) string {
		return `use go/log
use go/log/Logger
use go/os as gos

fn half(n ∈ 0..1000) (0..500) {
    if n % 2 == 0 { n / 2 } else { log.Fatalf("odd: %d", n) }
}

export fn main() () {
    n = if len(gos.Args()) > 0 { ` + k + ` } else { 0 }
    m = if ` + guard + ` { log.Panicln("out of range", n) } else { n }
    ignore(Logger.Println(log.New(gos.Stdout(), "x: ", 0), half(m)))
}
`
	}
	for _, c := range []struct {
		k, guard, out string
		status        int
		says          string
	}{
		{"8", "n > 1000", "x: 4", 0, ""},
		{"7", "n > 1000", "", 1, "odd: 7"},
		{"2000", "n > 1000", "", 2, "out of range 2000"},
	} {
		got, err := runOnMayFail(t, prog(c.k, c.guard), "go")
		status, stderr := 0, ""
		var x *exec.ExitError
		if errors.As(err, &x) {
			status, stderr = x.ExitCode(), string(x.Stderr)
		} else if err != nil {
			t.Fatalf("n = %s: %v", c.k, err)
		}
		if got != c.out || status != c.status || !strings.Contains(stderr, c.says) {
			t.Errorf("n = %s: out %q, status %d, stderr %.120q; want %q, %d, %q", c.k, got, status, stderr, c.out, c.status, c.says)
		}
	}
}
