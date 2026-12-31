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

// A GROUP IS PLANNED AT THE WIDTH IT REACHED: twelve tests of a minute, six at once, that ran two at once are cut into four groups and not two.
func TestAGroupIsPlannedAtTheWidthItReached(t *testing.T) {
	const p = "wide"
	listed, beside := map[string][]string{p: strings.Fields("a b c d e f g h i j k l")}, map[testKey]bool{}
	times := widths(map[string]time.Duration{p: 6 * time.Minute}, map[string]float64{p: 720})
	for _, n := range listed[p] {
		times[testKey{p, n}], beside[testKey{p, n}] = 60, true
	}
	if m := medianTime(times); m != 60 {
		t.Errorf("the median counts a width: %v", m)
	}
	groups := func() int { return len(plan(listed, times, 8, nil, beside, nil)) }
	if n := groups(); n != 4 {
		t.Errorf("%d groups, want 4: 720 s of tests, two at once, on eight machines", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantWidthAsGiven = true
	defer func() { PlantWidthAsGiven = false }()
	if n := groups(); n >= 4 {
		t.Errorf("planned at the width given, %d groups: this cannot see it", n)
	}
}

// SHORT TESTS ARE ASKED FIRST: every test is in one group, those of three seconds or less in groups of their own, and those come first.
func TestShortTestsAreAskedFirst(t *testing.T) {
	const p = "mixed"
	listed := map[string][]string{p: strings.Fields("a b c d e f g h i j")}
	times := map[testKey]float64{}
	for i, n := range listed[p] {
		times[testKey{p, n}] = []float64{120, 0.1}[i%2]
	}
	// the place of the last group that holds a short test, and the first of a long one
	order := func() (last, first, tests int) {
		gs := plan(listed, times, 4, nil, nil, nil)
		inOrder(gs)
		first = -1
		for i, g := range gs {
			tests += len(g.tests)
			for _, n := range g.tests {
				if times[testKey{p, n}] <= shortTest {
					last = i
				} else if first < 0 {
					first = i
				}
			}
		}
		return
	}
	if last, first, n := order(); last >= first || n != 10 {
		t.Errorf("a short test is in group %d and a long one in %d, of %d tests planned", last, first, n)
	}
	if !planted.Due(t) {
		return
	}
	PlantLongestFirst = true
	defer func() { PlantLongestFirst = false }()
	if last, first, n := order(); last < first || n != 10 {
		t.Errorf("the longest first, and the short ones still are: this cannot see it (%d, %d, %d)", last, first, n)
	}
}

// THE POOL'S QUEUE IS IN THE ORDER ASKED, whoever waits first.
func TestAPlaceInThePoolsQueueIsTakenWhenAsked(t *testing.T) {
	p := newPool(100)
	give := p.take(80)
	first, second := p.ask(&claimed{n: 60}, false), p.ask(&claimed{n: 60}, false)
	got := make(chan int, 2)
	go func() { back := second(); got <- 2; back() }()
	go func() { time.Sleep(10 * time.Millisecond); back := first(); got <- 1; back() }()
	time.Sleep(20 * time.Millisecond)
	give()
	if a, b := <-got, <-got; a != 1 || b != 2 {
		t.Errorf("granted %d then %d", a, b)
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

// WHAT ASKS LATE AND IS LONG BEGINS NEXT (pool.next): before the groups that asked before it, and not before what runs. Planted: in its turn, it is last.
func TestAGateBeginsBeforeTheGroupsThatWait(t *testing.T) {
	order := func() string {
		p := newPool(100)
		give := p.take(80)
		first, second := p.ask(&claimed{n: 60}, false), p.ask(&claimed{n: 60}, false)
		said, gate := make(chan string, 3), make(chan struct{})
		run := func(name string, back func()) { said <- name; back() }
		go func() { close(gate); back := p.next(60); run("gate", back) }()
		<-gate
		for asked := 0; asked < 3; time.Sleep(time.Millisecond) {
			p.mu.Lock()
			asked = len(p.waiting)
			p.mu.Unlock()
		}
		go func() { run("first", first()) }()
		go func() { run("second", second()) }()
		give()
		return <-said + " " + <-said + " " + <-said
	}
	if got := order(); got != "gate first second" {
		t.Errorf("they began %s", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantGatesLast = true
	defer func() { PlantGatesLast = false }()
	if got := order(); got != "first second gate" {
		t.Errorf("the gate in its turn, they began %s: this cannot see it", got)
	}
}
