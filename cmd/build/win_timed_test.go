package build

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// sysExe builds a program of examples/win for a member of the windows family, for a test that runs it with arguments.
func sysExe(t *testing.T, name, target string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run("../../targets", "../../examples/win/"+name+".oro", target, exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	return exe
}

const sysChild = "OROBOROS_TEST_SYS_CHILD"

// TestSysChild is a process other tests start, this test's own binary, and no test: it does what OROBOROS_TEST_SYS_CHILD says.
func TestSysChild(t *testing.T) {
	switch os.Getenv(sysChild) {
	case "work": // commits 64 MB and works half a second of one processor's time, however long that takes on a busy machine, and ends with 7
		b := make([]byte, 64<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = 1
		}
		n := 0
		for from := time.Now(); worked() < 500*time.Millisecond && time.Since(from) < time.Minute; n++ {
			b[n%len(b)]++
		}
		os.Exit(7)
	case "wait": // until its standard input ends
		io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	case "parent": // starts one that waits, says its number, and waits itself
		c := exec.Command(os.Args[0], "-test.run=^TestSysChild$")
		c.Env = append(os.Environ(), sysChild+"=wait")
		c.Stdin = os.Stdin
		if err := c.Start(); err != nil {
			os.Exit(1)
		}
		fmt.Println(c.Process.Pid)
		c.Wait()
		os.Exit(0)
	}
}

// worked is the processors' time this process has taken. Half a second by the clock was a fifth of one's time beside a full check, and the test failed there (the night check of 2026-12-30).
func worked() time.Duration {
	var a, b, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(syscall.Handle(^uintptr(0)), &a, &b, &kernel, &user); err != nil {
		return time.Hour
	}
	of := func(f syscall.Filetime) time.Duration {
		return time.Duration(uint64(f.HighDateTime)<<32|uint64(f.LowDateTime)) * 100
	}
	return of(kernel) + of(user)
}

// A COMMAND TIMED (examples/win/timed.oro): its status is the command's; the most memory is at least what the command committed and not twice it; the processors' time is Go's own account of a like run, within what two runs differ by; and
// a command that is not there is said, with Windows' error.
func TestACommandIsTimedAndItsMemoryIsWhatItTook(t *testing.T) {
	said := regexp.MustCompile(`^status (\d+), user (\d+) ms, kernel (\d+) ms, processes (\d+), most memory of one (\d+), of all (\d+)\r?\n$`)
	for _, target := range []string{"windows", "windows32"} {
		exe := sysExe(t, "timed", target)
		c := exec.Command(exe, os.Args[0], "-test.run=^TestSysChild$")
		c.Env = append(os.Environ(), sysChild+"=work")
		var e bytes.Buffer
		c.Stderr = &e
		var x *exec.ExitError
		if err := c.Run(); !errors.As(err, &x) || x.ExitCode() != 7 {
			t.Fatalf("%s: %v, and the command's status is 7\n%s", target, err, e.String())
		}
		m := said.FindStringSubmatch(e.String())
		if m == nil {
			t.Fatalf("%s: %q", target, e.String())
		}
		var n [6]int
		for i := range n {
			n[i], _ = strconv.Atoi(m[i+1])
		}
		if work := n[1] + n[2]; n[0] != 7 || n[3] != 1 || work < 200 || work > 5000 {
			t.Errorf("%s: %q, of one process that ended with 7 and worked half a second", target, e.String())
		}
		if n[4] < 64<<20 || n[4] > 256<<20 || n[5] < n[4] {
			t.Errorf("%s: %q, of one process that committed 64 MB", target, e.String())
		}
		c = exec.Command(exe, "no such command")
		e.Reset()
		c.Stderr = &e
		if err := c.Run(); !errors.As(err, &x) || x.ExitCode() != 127 || e.String() != "timed: not started, error 2\n" {
			t.Errorf("%s: a command that is not there: %v, %q", target, err, e.String())
		}
	}
}
