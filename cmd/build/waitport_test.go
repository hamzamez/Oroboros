package build

import (
	"bytes"
	"net"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// examples/net/waitport.oro WAITS UNDER ONE DEADLINE (targets/go/context.oro, net.oro; golib-net-2026-12-22): against a listener that is
// there, one that comes later, and none, whose wait ends when the context's time is out and not before. Everything is on 127.0.0.1.
func TestWaitportWaitsUnderOneDeadline(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "waitport.exe")
	if err := run("../../targets", "../../examples/net/waitport.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	wait := func(args ...string) (string, string, int) {
		cmd := program(exe, args...)
		var out, errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errs
		err := cmd.Run()
		if ee, ok := err.(*exec.ExitError); ok {
			return out.String(), errs.String(), ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return out.String(), errs.String(), 0
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if out, _, status := wait(addr, "5000"); status != 0 || out != addr+" answered at try 1\n" {
		t.Errorf("there: status %d and %q", status, out)
	}
	l.Close() // the port is free again, and nothing listens there
	begun := time.Now()
	if out, errs, status := wait(addr, "300"); status != 1 || out != "" || errs != "waitport: context deadline exceeded\n" {
		t.Errorf("none: status %d, %q and %q", status, out, errs)
	}
	if took := time.Since(begun); took < 300*time.Millisecond {
		t.Errorf("none: it gave up after %v of 300 ms", took)
	}
	// The port opens a while after the program is started, and on a machine that is busy the program itself may start later than that: it is then asked again, of a port that opens later.
	for after := 200 * time.Millisecond; ; after *= 4 {
		late := make(chan net.Listener, 1)
		go func() {
			time.Sleep(after)
			l, _ := net.Listen("tcp", addr)
			late <- l
		}()
		out, errs, status := wait(addr, "10000")
		l := <-late
		if l == nil { // another process has taken the port
			break
		}
		l.Close()
		if status == 0 && out == addr+" answered at try 1\n" && after < 3*time.Second {
			continue
		}
		if status != 0 || !regexp.MustCompile(`answered at try ([2-9]|\d\d+)\n$`).MatchString(out) {
			t.Errorf("late: status %d, %q and %q", status, out, errs)
		}
		break
	}
	for _, args := range [][]string{{}, {addr}, {addr, "soon"}, {addr, "-1"}, {addr, "4294967297"}} {
		if _, errs, status := wait(args...); status != 2 || !strings.HasPrefix(errs, "usage:") {
			t.Errorf("%q: status %d and %q", args, status, errs)
		}
	}
}
