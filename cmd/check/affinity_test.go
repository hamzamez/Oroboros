package main

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

// THE PAIR'S CORE: a P-core on a hybrid machine, whatever order the system lists
// them in, in the one group an affinity mask can name.
func TestAPairRunsOnTheFastestClass(t *testing.T) {
	hybrid := []cpuSet{{0, 0, 1}, {0, 1, 1}, {0, 6, 1}, {0, 7, 1}, {0, 8, 0}, {0, 15, 0}}
	if c, ok := chooseCPU(hybrid); !ok || c != 7 {
		t.Errorf("on a hybrid machine: %d, %v", c, ok)
	}
	if c, ok := chooseCPU([]cpuSet{{0, 3, 0}, {0, 1, 0}, {1, 9, 5}}); !ok || c != 3 {
		t.Errorf("one class, and a faster one in another group: %d, %v", c, ok)
	}
	if _, ok := chooseCPU(nil); ok {
		t.Error("no processors listed is no choice")
	}
}

// PINNING REACHES THE CHILD, and only the child: read back from the system, so a
// call that did nothing fails here.
func TestPinningHoldsAChildToOneProcessor(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("pinning is built for Windows")
	}
	cpu, ok := chooseCPU(systemCPUSets())
	if !ok {
		t.Fatal("the system listed no processors")
	}
	cmd := exec.Command("ping", "-n", "3", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()
	if err := pinProcess(cmd.Process.Pid, cpu); err != nil {
		t.Fatal(err)
	}
	got, err := processAffinity(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if got != 1<<uint(cpu) {
		t.Errorf("the child's mask is %#x, want %#x", got, uint64(1)<<uint(cpu))
	}
	self, err := processAffinity(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if self == 1<<uint(cpu) {
		t.Errorf("this process was pinned too: every step it starts would inherit the mask")
	}
}

// A PINNED PAIR STOPS WHEN TWO ROUNDS AGREE, since κ is gone and what is left is
// small; a round that disagrees, a neighbour on the sibling thread, earns the third.
func TestAPinnedPairStopsWhenTwoRoundsAgree(t *testing.T) {
	count := func(slow func(int) float64, agree func() float64, now time.Duration) (int, map[timeKey]pairedSide) {
		m := &fakeMachine{cost: map[string]time.Duration{"old": 10 * time.Second, "new": now}, slowness: slow}
		p, err := pairedTimes(m.run, "old", "b", "new", "n", []timeKey{freqGo}, pairRounds, agree)
		if err != nil {
			t.Fatal(err)
		}
		return m.calls, p
	}
	pinned := func() float64 { return pinnedAgreement }
	flat := func(int) float64 { return 1 }
	if n, _ := count(flat, pinned, 10*time.Second); n != 4 {
		t.Errorf("two rounds that agree took %d compiles, want 4", n)
	}
	if n, _ := count(flat, nil, 10*time.Second); n != 2*pairRounds {
		t.Errorf("unpinned, every round is owed: %d compiles", n)
	}
	spike := func(i int) float64 { return map[bool]float64{true: 1.5, false: 1}[i == 1] }
	if n, p := count(spike, pinned, 10*time.Second); n != 6 || p[freqGo].now != 10*time.Second {
		t.Errorf("a disturbed round should earn the third: %d compiles, %v", n, p[freqGo])
	}
	// and stopping early never clears a real slowdown
	_, p := count(flat, pinned, 16*time.Second)
	if kept, _ := pairedVerdict(suspect(10*time.Second, 16*time.Second), p); len(kept) != 1 {
		t.Error("a real 1.6× was cleared by the early stop")
	}
}
