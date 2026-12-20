package main

import (
	"bytes"
	"github.com/hamzamez/Oroboros/planted"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// A CLAIM WAITS FOR WHAT IS HELD (yield-2026-12-20): a group is started beside what the check and all it started hold, where that is more than the claims running say, and as soon as it has fallen; and where no claim
// runs the first is granted, or the check would wait for ever.
func TestAClaimWaitsForWhatIsHeld(t *testing.T) {
	granted := func(held uint64, release bool) bool {
		p := &pool{size: 10}
		now := held
		p.held = func() uint64 { return now }
		defer p.take(2)() // one running, its claim 2
		got := make(chan struct{})
		go func() {
			done := p.take(3)
			close(got)
			done()
		}()
		for {
			p.mu.Lock()
			asked := len(p.waiting) > 0 || p.most > 2
			p.mu.Unlock()
			if asked {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if release {
			p.mu.Lock()
			now = 2
			p.mu.Unlock()
			p.again()
		}
		ok := false
		select {
		case <-got:
			ok = true
		case <-time.After(50 * time.Millisecond):
			p.mu.Lock()
			now = 0
			p.mu.Unlock()
			p.again()
			<-got
		}
		return ok
	}
	for _, c := range []struct {
		held    uint64
		release bool
		want    bool
	}{{2, false, true}, {7, false, true}, {8, false, false}, {8, true, true}} {
		if got := granted(c.held, c.release); got != c.want {
			t.Errorf("3 asked of 10 with %d held (fallen to 2: %v): granted %v, want %v", c.held, c.release, got, c.want)
		}
	}
	alone := &pool{size: 10, held: func() uint64 { return 99 }}
	alone.take(5)() // or this does not end
	if !planted.Due(t) {
		return
	}
	PlantHeldUnread = true
	defer func() { PlantHeldUnread = false }()
	if !granted(8, false) {
		t.Error("by the claims alone the group should start, so the test can fail")
	}
}

// WHAT BEGAN LAST IS STOPPED FIRST, AND WHAT IS ALONE IS NOT (yielder): stopping it would only run it alone again.
func TestTheLastBegunYields(t *testing.T) {
	y := &yielder{}
	var stopped []int
	var ws []*yielding
	for i := range 3 {
		ws = append(ws, y.enter(func() { stopped = append(stopped, i) }))
	}
	if !y.yield() || !y.yield() || y.yield() || !slices.Equal(stopped, []int{2, 1}) {
		t.Errorf("three running: stopped %v, want 2 then 1, and the last left", stopped)
	}
	if y.leave(ws[0]) || !y.leave(ws[1]) || !y.leave(ws[2]) {
		t.Error("a work says whether it was stopped, which is whether it runs again")
	}
	if y.yield() {
		t.Error("nothing runs, and something was stopped")
	}
}

// A STOPPED GROUP TAKES WHAT IT STARTED WITH IT (stopTree): `go test` starts the test, which starts generators, and those left would hold the memory it was stopped for.
func TestAStoppedGroupTakesItsChildren(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the memory budget is built for Windows")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestMemoryHelper$")
	cmd.Env = append(os.Environ(), memoryHelperEnv+"=nocap") // it starts a child that says so once it has its 512 MB, some two seconds in
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	stopTree(cmd.Process)
	if err := cmd.Wait(); err == nil || strings.Contains(out.String(), "allocated all") { // it waits for the child, whose output this is
		t.Errorf("stopped, the process ended %v and its child went on: %q", err, out.String())
	}
}
