package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"math"
	"os/exec"
	"path/filepath"
	"slices"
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

// planByMemory is plan, no group holding tests of two classes of memory (gatefirst-2026-12-31). A group claims for its whole run what the heaviest of its tests held, and one test in ten of cmd/build holds twice
// what most do: spread by time alone, nearly every group had one, claimed 3 GB, and held one. The classes are √2 apart, so a claim is at most that much more than any test of the group needs; finer ones begin more
// processes for no more room. A test nobody measured claims its package's, so those of a package are a class.
func planByMemory(listed map[string][]string, times, held map[testKey]float64, m int, byList map[string]bool, beside, apart map[testKey]bool) []group {
	if PlantClaimsByPackage || PlantMemoryMixed {
		return plan(listed, times, m, byList, beside, apart)
	}
	of := map[int]map[string][]string{} // by class, a package's tests of it
	split := maps.Clone(byList)
	if split == nil {
		split = map[string]bool{}
	}
	total, weight := 0.0, func(p, t string) float64 { return max(times[testKey{p, t}], 0.1) }
	for p, ts := range listed {
		classes := map[int]bool{}
		for _, t := range ts {
			k := -1
			if mb, ok := held[testKey{p, t}]; ok {
				k = int(2 * math.Log2(max(mb, 200)))
			}
			if of[k] == nil {
				of[k] = map[string][]string{}
			}
			of[k][p], classes[k] = append(of[k][p], t), true
			total += weight(p, t)
		}
		if len(classes) > 1 {
			split[p] = true // run by its list, or each class's group would run it whole
		}
	}
	var out []group
	for _, k := range slices.Sorted(maps.Keys(of)) {
		own := 0.0
		for p, ts := range of[k] {
			for _, t := range ts {
				own += weight(p, t)
			}
		}
		out = append(out, plan(of[k], times, max(1, int(math.Ceil(own/total*float64(m)))), split, beside, apart)...)
	}
	return out
}

// PlantMemoryMixed plans by time alone, as before (TestAGroupsTestsHoldAlike).
var PlantMemoryMixed bool

// running reads a group's events as they are written, and knows which of its tests run.
type running struct {
	said bytes.Buffer // whole; a field, for an embedded buffer's ReadFrom is what a command's output would be copied by
	mu   sync.Mutex
	rest []byte // of a line not ended
	now  map[string]bool
	most map[string]float64
	// claim is told what the group holds, where it has one
	claim *claimed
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
	if r.claim != nil {
		r.claim.holds.Store(n)
	}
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
