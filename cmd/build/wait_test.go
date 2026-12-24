package build

import (
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A WAIT FOR A CHANNEL IS A CALL THAT BLOCKS (ADR 0265; hamza, 2026-12-22): each of go/time's and go/context's is over when its instant has come and not before, a deadline below another ends alone, and a timer says whether it had yet to come.
func TestAWaitIsOverWhenItsInstantHasCome(t *testing.T) {
	t.Parallel()
	const src = `use go
use go/context as context
use go/context/Context as Context
use go/context/CancelFunc as CancelFunc
use go/time as time
use go/time/Timer as Timer
use go/time/Ticker as Ticker
use go/time/Time as Time
use go/fmt as fmt
fn came(c) { case go.receive(time.Time)(c) { 'some(t) -> t; 'none -> abandon("closed") } }
export fn main() {
    t0 = time.Now()
    (a, stop) = context.WithTimeout(context.Background(), 60000000000)
    (b, halt) = context.WithTimeout(a, 30000000)
    ignore(go.receive(go.Empty)(Context.Done(b)))
    d = Time.Sub(time.Now(), t0) >= 30000000
    case context.Cause(b) { 'some(e) -> fmt.Println(d, e); 'none -> fmt.Println("none") }
    case Context.Err(a) { 'some(e) -> fmt.Println(e); 'none -> fmt.Println("the parent stands") }
    CancelFunc.call(halt)
    CancelFunc.call(stop)
    ignore(go.receive(go.Empty)(Context.Done(a)))
    t1 = time.Now()
    t = time.NewTimer(20000000)
    fmt.Println(Time.Sub(came(Timer.C(t)), t1) >= 20000000, Timer.Stop(t), Timer.Reset(t, 60000000000), Timer.Stop(t))
    t2 = time.Now()
    k = time.NewTicker(10000000)
    ignore(came(Ticker.C(k)))
    ignore(came(Ticker.C(k)))
    third = came(Ticker.C(k))
    Ticker.Stop(k)
    fmt.Println(Time.Sub(third, t2) >= 30000000, Time.Sub(came(time.After(10000000)), third) >= 10000000)
}
`
	const want = "true context deadline exceeded the parent stands true false false true true true"
	if out, err := runWith(t, "", src); err != nil || out != want {
		t.Errorf("%s, %v; want %s", out, err, want)
	}
}

// examples/os/pace.oro copies its lines, one a tick and none before the first; examples/os/every.oro runs its command and waits between two runs and not after the last.
func TestPaceAndEveryWait(t *testing.T) {
	dir := t.TempDir()
	built := func(name string) string {
		exe := filepath.Join(dir, name+".exe")
		if err := run("../../targets", "../../examples/os/"+name+".oro", "go", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		return exe
	}
	pace, every := built("pace"), built("every")
	in := strings.Repeat("a line\n", 9) + "the last\n"
	cmd := program(pace, "-r", "50")
	cmd.Stdin = strings.NewReader(in)
	start := time.Now()
	out, err := cmd.Output()
	if err != nil || !bytes.Equal(bytes.ReplaceAll(out, []byte("\r"), nil), []byte(in)) {
		t.Errorf("pace: %q, %v", out, err)
	}
	if d := time.Since(start); d < 200*time.Millisecond {
		t.Errorf("pace wrote ten lines at fifty a second in %v", d)
	}
	var ee *exec.ExitError
	if _, err := program(pace, "-r", "0").Output(); !errors.As(err, &ee) || ee.ExitCode() != 2 {
		t.Errorf("pace -r 0: %v, want status 2", err)
	}
	start = time.Now()
	out, err = program(every, "-n", "3", "100ms", pace, "no such file").Output()
	if !errors.As(err, &ee) || ee.ExitCode() != 1 || strings.TrimSpace(string(out)) != "3 runs, 3 failed" {
		t.Errorf("every: %q, %v", out, err)
	}
	if d := time.Since(start); d < 200*time.Millisecond {
		t.Errorf("every ran three times 100 ms apart in %v", d)
	}
}
