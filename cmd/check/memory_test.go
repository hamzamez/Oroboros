package main

import (
	"bytes"
	"context"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// THE CLAIMS RUNNING STAY IN THE BUDGET (memory.go): the budget leaves a quarter
// of the machine to its user, and the claims of a check's steps and groups, made
// at once, are all granted and never sum past the budget, on every machine of a
// grid. Planted: every claim granted at once, and some machine's pass it.
func TestTheCheckStaysInItsMemory(t *testing.T) {
	over := func() int {
		n := 0
		for total := uint64(4); total <= 128; total += 4 {
			for avail := uint64(0); avail <= total; avail += 2 {
				l := memoryBudget(total*gigabyte, avail*gigabyte)
				if l > leastBudget && avail*gigabyte-l < total*gigabyte/4 {
					t.Fatalf("%d of %d GB available: a budget of %d leaves less than a quarter", avail, total, l)
				}
				p := newPool(l)
				var wg sync.WaitGroup
				claim := func(c uint64) {
					wg.Add(1)
					go func() {
						defer wg.Done()
						defer p.take(c)()
						runtime.Gosched()
					}()
				}
				for _, c := range stepClaims {
					claim(c)
				}
				for i := 0; i < 8; i++ {
					claim(perProcess)
				}
				wg.Wait() // every claim is granted, or this does not end
				if p.most > l {
					n++
				}
				if len(p.running) != 0 || len(p.waiting) != 0 {
					t.Fatalf("%d claims still running and %d waiting", len(p.running), len(p.waiting))
				}
			}
		}
		return n
	}
	if n := over(); n != 0 {
		t.Errorf("the claims running pass the budget on %d machines", n)
	}
	PlantNoMemoryBound = true
	defer func() { PlantNoMemoryBound = false }()
	if over() == 0 {
		t.Error("with every claim granted some machine's should pass its budget, so the test can fail")
	}
}

const memoryHelperEnv = "ORO_MEMORY_HELPER"

// askAbsurd asks the system for 2,400 GB in one request, and says whether it was given (memory_windows_test.go).
var askAbsurd func() bool

// TestMemoryHelper is not a test: it is what TestTheCheckEndsPastItsMemory starts in a job, as the check starts itself.
func TestMemoryHelper(t *testing.T) {
	switch os.Getenv(memoryHelperEnv) {
	case "starts": // what it starts takes 1 GB
		cmd := exec.Command(os.Args[0], "-test.run=^TestMemoryHelper$")
		cmd.Env = append(os.Environ(), memoryHelperEnv+"=takes")
		cmd.Stdout = os.Stdout // the child's, so its words come after this process ended
		_ = cmd.Run()
	case "hangs": // refused memory, what it started is gone, and it waits for nothing
		cmd := exec.Command(os.Args[0], "-test.run=^TestMemoryHelper$")
		cmd.Env = append(os.Environ(), memoryHelperEnv+"=takes")
		_ = cmd.Run()
		time.Sleep(time.Minute)
		os.Stdout.WriteString("not ended\n")
	case "takes":
		var held [][]byte
		for i := 0; i < 128; i++ {
			b := make([]byte, 8<<20)
			for j := 0; j < len(b); j += 4096 {
				b[j] = 1
			}
			held = append(held, b)
			time.Sleep(15 * time.Millisecond)
		}
		runtime.KeepAlive(held)
		os.Stdout.WriteString("allocated all\n")
	case "three":
		os.Exit(3)
	case "asks": // for more than the machine has, is refused, and goes on
		if askAbsurd() {
			os.Stdout.WriteString("it was given what it asked\n")
		}
		time.Sleep(200 * time.Millisecond)
		os.Stdout.WriteString("went on\n")
	}
}

// THE CHECK ENDS PAST ITS MEMORY, and what it started with it, and says so: what runs in a job of 256 MB takes 1 GB, itself or by a child, or hangs once refused.
// The guard is outside the job (runCapped), so how the process in it ends, and how late the guard looks, change nothing. Planted: PlantNoGuard.
func TestTheCheckEndsPastItsMemory(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the job is built for Windows")
	}
	try := func(mode string, budget uint64, look time.Duration) (int, string, string, time.Duration) {
		var out bytes.Buffer
		// with no guard what is refused memory hangs, which is the hazard: the test's own limit ends it
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		if PlantNoGuard {
			ctx, cancel = context.WithTimeout(context.Background(), 8*time.Second)
		}
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMemoryHelper$")
		cmd.Env = append(os.Environ(), memoryHelperEnv+"="+mode)
		cmd.Stdout, cmd.Stderr, cmd.WaitDelay = &out, &out, time.Second
		began := time.Now()
		code, over, err := runCapped(cmd, budget, true, look)
		if err != nil {
			t.Fatal(err)
		}
		return code, over, out.String(), time.Since(began)
	}
	const small, room = 256 << 20, 4 << 30
	for _, c := range []struct {
		mode string
		look time.Duration
	}{{"takes", 50 * time.Millisecond}, {"starts", 50 * time.Millisecond}, {"starts", 5 * time.Second}, {"hangs", 5 * time.Second}} {
		code, over, out, took := try(c.mode, small, c.look)
		if code != 1 || !strings.Contains(over, "the most it may use") || strings.Contains(out, "allocated all") || strings.Contains(out, "not ended") {
			t.Errorf("%s, a look each %v: 1 GB under a budget of 256 MB: exit %d after %v, saying %q\n%s", c.mode, c.look, code, took, over, out)
		}
	}
	// within the budget, what it ends with is its own
	if code, over, out, _ := try("starts", room, 50*time.Millisecond); code != 0 || over != "" || !strings.Contains(out, "allocated all") {
		t.Errorf("1 GB under a budget of 4: exit %d, %q\n%s", code, over, out)
	}
	if code, over, _, _ := try("three", room, 50*time.Millisecond); code != 3 || over != "" {
		t.Errorf("a check that ends with 3: %d, %q", code, over)
	}
	// what is refused was never held, and Windows counts it in the peak
	asks := func() string {
		code, over, out, _ := try("asks", room, 50*time.Millisecond)
		if code == 0 && over == "" && strings.Contains(out, "went on") && !strings.Contains(out, "it was given") {
			return ""
		}
		return over + out
	}
	if said := asks(); said != "" {
		t.Errorf("a request of 2,400 GB that was refused: %s", said)
	}
	if !planted.Due(t) {
		return
	}
	PlantRefusedIsHeld = true
	said := asks()
	PlantRefusedIsHeld = false
	if said == "" {
		t.Error("PlantRefusedIsHeld: what was refused is not seen in the peak, so the test cannot fail")
	}
	PlantNoGuard = true
	defer func() { PlantNoGuard = false }()
	if _, over, _, _ := try("starts", small, 50*time.Millisecond); over != "" {
		t.Errorf("PlantNoGuard: still ended, %q, so the test cannot fail", over)
	}
}

// Every step says what it claims, or why it claims nothing: the eval step did neither, and two checks from scratch ended themselves (2026-12-25).
func TestEveryStepSaysItsMemory(t *testing.T) {
	t.Parallel()
	for _, s := range stepNames {
		if (stepClaims[s] == 0) == (claimsApart[s] == "") {
			t.Errorf("the %s step claims %d bytes, and is said to claim apart: %q", s, stepClaims[s], claimsApart[s])
		}
	}
}

// WHAT MAY STILL BE PROMISED IS NOT WHAT IS FREE: of 32 GB, with 14 free and 10 to promise, the check has 6 and leaves its user 4 to promise and 8 of memory; with none to promise it has the least.
func TestWhatMayBePromisedIsLeftToo(t *testing.T) {
	budget := func(phys, commit uint64) uint64 {
		return memoryBudget(32*gigabyte, availableOf(32*gigabyte, phys*gigabyte, commit*gigabyte)) / gigabyte
	}
	for _, c := range [][3]uint64{{14, 10, 6}, {14, 30, 6}, {24, 10, 6}, {24, 40, 16}, {16, 0, 2}, {8, 40, 2}} {
		if got := budget(c[0], c[1]); got != c[2] {
			t.Errorf("%d GB free and %d to promise: %d, want %d", c[0], c[1], got, c[2])
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantPromiseIsMemory = true
	defer func() { PlantPromiseIsMemory = false }()
	if got := budget(14, 10); got != 2 {
		t.Errorf("planted: %d, want the least", got)
	}
}
