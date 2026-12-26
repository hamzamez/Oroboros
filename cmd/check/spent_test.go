package main

import (
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A RUN SAYS WHAT HELD IT: how much of the processors' time it used, and what its processes waited for memory. A second claim that does not fit waits for the first.
func TestARunSaysWhatHeldIt(t *testing.T) {
	p := newPool(100)
	give := p.take(60)
	done := make(chan struct{})
	go func() { p.take(60)(); close(done) }()
	for {
		p.mu.Lock()
		n := len(p.waiting)
		p.mu.Unlock()
		if n == 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	give()
	<-done
	if p.waited < 20*time.Millisecond {
		t.Errorf("a claim that waited for another: %v said", p.waited)
	}
	got := spent(80*time.Minute, 10*time.Minute, 3*time.Minute, 16)
	for _, w := range []string{"50% of 16 processors", "1h20m0s of work in 10m0s", "waited 3m0s"} {
		if !strings.Contains(got, w) {
			t.Errorf("%q does not say %q", got, w)
		}
	}
}

// A TEST NEVER SEEN WEIGHS AS ITS PACKAGE'S DO, so that new ones are not all put in one group: the longest process of a run was 18 minutes against the plan's 3 (check-time, 2026-12-25).
func TestANewTestWeighsAsItsPackages(t *testing.T) {
	times := map[testKey]float64{{"slow", "A"}: 10, {"slow", "B"}: 10}
	for _, n := range strings.Fields("a b c d e f g h i j k l") {
		times[testKey{"quick", n}] = 0.1
	}
	listed := map[string][]string{"slow": {"A", "B", "N1", "N2", "N3", "N4", "N5", "N6"}, "quick": strings.Fields("a b c d e f g h i j k l")}
	most := func() int {
		n := 0
		for _, g := range plan(listed, times, 4, nil, nil, nil) {
			if g.pkg == "slow" {
				n = max(n, len(g.tests))
			}
		}
		return n
	}
	if n := most(); n != 2 {
		t.Errorf("eight tests of ten seconds on four machines: %d in one group", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantNewTestLight = true
	defer func() { PlantNewTestLight = false }()
	if n := most(); n <= 2 {
		t.Errorf("with a new test light, %d in a group: this cannot see it", n)
	}
}
