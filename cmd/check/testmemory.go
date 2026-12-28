package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// A GROUP CLAIMS WHAT ITS TESTS WERE MEASURED TO HOLD (testmemory-2026-12-28). A claim is a measurement (memory.go), and it was one of a package: every group of cmd/build claimed the 1.6 GB of its
// heaviest process, where most of its tests hold a third of that, so seven ran where sixteen processors were. Each group's processes are a job of their own within the check's, looked at while they
// run, and what they hold is said of the tests running then. The next run's claim is the most of its tests, and a margin; a test nobody measured claims its package's. What is wrong of a measurement the
// yielder mends: the group begun last is stopped, and runs again on twice the claim. A claim may be more than its package's: one that said less than it held was let in where there was no room (testroom-2026-12-28).

// memoryMargin is what a claim adds to the measurement: a sample misses the peak between two looks, and what a process keeps depends on the tests before.
const memoryMargin = 1.35

const leastClaim = gigabyte / 4

// PlantClaimsByPackage claims a package's most for each of its groups, as before (TestAGroupClaimsWhatItsTestsHeld).
var PlantClaimsByPackage bool

// claimOf is what g claims, by what its tests were measured to hold.
func (g group) claimOf(held map[testKey]float64) uint64 {
	whole := g.claim()
	if g.pkg == "" || PlantClaimsByPackage {
		return whole
	}
	most := 0.0
	for _, t := range g.tests {
		mb, ok := held[testKey{g.pkg, t}]
		if !ok {
			return whole
		}
		most = max(most, mb)
	}
	return max(leastClaim, uint64(most*memoryMargin*(1<<20)))
}

// running reads a group's events as they are written, and knows which of its tests run.
type running struct {
	said bytes.Buffer // whole; a field, for an embedded buffer's ReadFrom is what a command's output would be copied by
	mu   sync.Mutex
	rest []byte // of a line not ended
	now  map[string]bool
	most map[string]float64
}

func (r *running) Write(b []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rest = append(r.rest, b...)
	for {
		l, rest, ok := bytes.Cut(r.rest, []byte("\n"))
		if !ok {
			break
		}
		r.rest = rest
		if !bytes.Contains(l, []byte(`"Test":`)) || bytes.Contains(l, []byte(`"Action":"output"`)) {
			continue
		}
		var e struct{ Action, Test string }
		if json.Unmarshal(l, &e) != nil || strings.Contains(e.Test, "/") {
			continue
		}
		switch e.Action {
		case "run", "cont":
			r.now[e.Test] = true
		case "pause", "pass", "fail", "skip":
			delete(r.now, e.Test)
		}
	}
	return r.said.Write(b)
}

// holds says the group holds so many bytes now.
func (r *running) holds(n uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for t := range r.now {
		r.most[t] = max(r.most[t], float64(n)/(1<<20))
	}
}

// lookEvery is how often a group's memory is looked at: a question of the system's, a few microseconds.
const lookEvery = 100 * time.Millisecond

// watched starts cmd in a job of its own, its output r's, and has what it holds said until done is called. Where there is no such job it is started as ever.
func watched(cmd *exec.Cmd, r *running) (done func(), err error) {
	r.now, r.most = map[string]bool{}, map[string]float64{}
	cmd.Stdout, cmd.Stderr = r, r
	job, err := newJob()
	if err != nil {
		return func() {}, cmd.Start()
	}
	if err := startIn(job, cmd); err != nil {
		closeJob(job)
		return nil, err
	}
	stop, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		t := time.NewTicker(lookEvery)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				r.holds(jobMemory(job))
			}
		}
	}()
	return func() {
		close(stop)
		<-ended
		closeJob(job)
	}, nil
}

// memoryPath is where the table is kept, of this machine as the times are, and of this kind of run: one from scratch proves what another reads.
func (c *checker) memoryPath() string { return filepath.Join(c.work, "memory-"+c.observedTimes()) }
