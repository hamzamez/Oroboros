package main

import (
	"context"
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
				if p.running != 0 || len(p.waiting) != 0 {
					t.Fatalf("%d bytes still claimed and %d claims waiting", p.running, len(p.waiting))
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

// TestMemoryHelper is not a test: the process TestTheCheckEndsPastItsMemory
// starts in a job under a watch ("cap"), under one that begins when the cap was reached ("late"), or in none ("nocap"), and the child
// that process starts, which takes 1 GB in steps.
func TestMemoryHelper(t *testing.T) {
	switch os.Getenv(memoryHelperEnv) {
	case "cap", "nocap":
		if os.Getenv(memoryHelperEnv) == "cap" {
			if err := limitSelf(256<<20, true); err != nil {
				t.Fatal(err)
			}
			go watchMemory(256<<20, nil, nil)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestMemoryHelper$")
		cmd.Env = append(os.Environ(), memoryHelperEnv+"=child")
		cmd.Stdout = os.Stdout // the child's, so its words come after this process ended
		_ = cmd.Run()
	case "late": // the child is refused its memory while nothing looks, and gone or hung when the watch begins
		if err := limitSelf(256<<20, true); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestMemoryHelper$")
		cmd.Env = append(os.Environ(), memoryHelperEnv+"=child")
		time.AfterFunc(20*time.Second, func() { os.Stdout.WriteString("not ended\n"); os.Exit(0) })
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for peakMemory() < 256<<20 { // the look comes some time after the budget was passed
			time.Sleep(50 * time.Millisecond)
		}
		time.Sleep(300 * time.Millisecond)
		watchMemory(256<<20, nil, nil) // on this goroutine: another's stack is memory, which the watch has yet to free
	case "child":
		var held [][]byte
		for i := 0; i < 128; i++ {
			b := make([]byte, 8<<20)
			for j := 0; j < len(b); j += 4096 {
				b[j] = 1
			}
			held = append(held, b)
			time.Sleep(30 * time.Millisecond)
		}
		runtime.KeepAlive(held)
		os.Stdout.WriteString("allocated all\n")
	}
}

// THE CHECK ENDS PAST ITS MEMORY, and what it started with it: a watched process
// with a budget of 256 MB starts a child that takes 1 GB; it ends saying so,
// and the child does not finish. Planted: no job and no watch, and it does.
func TestTheCheckEndsPastItsMemory(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the job is built for Windows")
	}
	try := func(mode string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMemoryHelper$")
		cmd.Env = append(os.Environ(), memoryHelperEnv+"="+mode)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := try("cap"); err == nil || strings.Contains(out, "allocated all") || !strings.Contains(out, "it may use: ended") {
		t.Errorf("a child took 1 GB under a budget of 256, or the process ended otherwise (%v):\n%.300s", err, out)
	}
	if out, err := try("late"); err == nil || strings.Contains(out, "not ended") || !strings.Contains(out, "may hang: ended") {
		t.Errorf("the cap was reached with nothing looking, and the process went on (%v):\n%.300s", err, out)
	}
	if out, err := try("nocap"); err != nil || !strings.Contains(out, "allocated all") {
		t.Errorf("with no job the child should take its memory, so the test can fail (%v):\n%.300s", err, out)
	}
}
