package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// THE CHECK'S MEMORY IS A RESOURCE IT IS GIVEN (targetleak-2026-11-28). The
// schedule divided the processors and never the memory: seven test processes of
// 2 to 4 GB each took a 32 GB machine to 96%, and a machine that pages is blocked
// for its user. So the check takes a budget L and nothing it starts may pass it.
//
//	L = available − reserve, reserve = a quarter of the machine, for its user, or a tenth where its user has left it (-alone).
//
// It is enforced three times. A POOL the steps share: each claims what it was
// measured to hold (stepClaims, a test group perProcess) and waits its turn until
// the claims running fit in the pool, 0.85 L: a step's whole, a test group's as
// what it is expected to hold (claimed). A claim is a measurement and can be wrong. (The first
// form counted the test groups alone, and a run ended at 9.6 of 10.3 GB, the
// differential step's 5.5 beside them.) So A WATCH: the check and everything it
// starts are one Windows job, and where its committed memory passes nine tenths
// of L the check stops the test group that began last, which runs again later with
// a larger claim (yielder, yield-2026-12-20), and where there is none left to stop
// says so, names the programs holding it, and ends, its processes with it. And A CAP, L, which the system enforces if the watch does not: the
// watch comes first because a Go process refused memory by its job hung, where
// one would want it to fail (TestTheCheckEndsPastItsMemory's first form). The job
// runs below normal priority.

const (
	gigabyte = 1 << 30
	// perProcess is a test group's claim: the collector's own limit on its process, GOMEMLIMIT=1200MiB (groups.go). Measured in a run from scratch
	// (slots-2026-12-19): 0.9 GB a cmd/build process, 0.7 an ir one, 1.3 the largest cmd/gen's, the programs they start with them. It was 1.5, and the
	// claims are the slots the step runs on: five by day, where 10,095 s of tests are 34 minutes, and seven by night, 24.
	perProcess = 12 * gigabyte / 10
	// leastBudget is run in even where less is available: one group, capped
	leastBudget = 2 * gigabyte
)

// keptShare is the part of the machine kept for its user, one in so many: a quarter, and a tenth where they say that nobody works at it. With 16.6 GB free a check had 8.6, and its tests waited 36 hours of processes together for memory with the
// processors at 38% (irstep-2026-12-31). It is said and never guessed: a machine that is quiet now may be wanted in an hour.
var keptShare uint64 = keptWithUser

const keptWithUser, keptAlone = 4, 10

// memoryBudget is L, of a machine of total bytes with avail of them available.
func memoryBudget(total, avail uint64) uint64 {
	reserve := total / keptShare
	if avail < reserve+leastBudget {
		return leastBudget
	}
	return avail - reserve
}

// availableOf is what may be taken of a machine of total bytes, with phys of its memory free and commit still to be promised: another's 21 GB left 16 free and nothing to promise, and a check died of it (2026-12-26). The
// quarter the user keeps is memory, and of what may be promised half of that: with 14 GB free and 9.7 to promise, the system's own pools holding 7, a check had 2 GB and ended in its first minute (closedwin-2026-12-27).
func availableOf(total, phys, commit uint64) uint64 {
	if PlantPromiseIsMemory {
		return min(phys, commit)
	}
	return min(phys, commit+total/8)
}

// PlantPromiseIsMemory keeps a quarter of the machine of what may be promised too (TestWhatMayBePromisedIsLeftToo).
var PlantPromiseIsMemory bool

// stepClaims is what each step that starts processes of its own claims, above its
// measured peak alone (targetleak-2026-11-28: differential 5.5 GB, book 1.6,
// tooling 1.1, and 1.6 more in the Chrome its tests ask what throws, which is held to 3). The compiler step claims none: its groups claim, one by one. The ir step held
// the target of every program it had read, 4.8 GB of 1,549; it lets each go, and is 0.6 GB (irstep-2026-12-31).
var stepClaims = map[string]uint64{
	"differential": 6 * gigabyte, "differential-windows32": 6 * gigabyte,
	"book": 2 * gigabyte, "tooling": 5 * gigabyte / 2, "acceptance": 3 * gigabyte / 2,
	"ir": 5 * gigabyte / 4, "assemble": gigabyte, "vet": gigabyte, "gauntlet": gigabyte,
}

// gateClaim is one target's gate, the eval step's: a process each, 1.4 and 1.8 GB measured of two at once (2026-12-25). It claimed nothing, the pool gave what they held to others, and two checks from scratch ended themselves a tenth under their budget.
const gateClaim = 18 * gigabyte / 10

// claimsApart are the steps with no claim of their own here, and why.
var claimsApart = map[string]string{
	"compiler": "its groups claim, one by one", "eval": "its targets' gates claim, one by one (gateClaim)",
	"emission": "its compiles are as many as fit (sweepJobs)", "endings": "it starts nothing that holds memory",
}

// irLimit is where the collector works harder in the ir step, under its claim.
const irLimit = gigabyte

// ownMemory is what the check itself holds beside its steps, claimed by none of them.
const ownMemory = gigabyte / 2

// claim is what a group of the compiler step claims.
func (g group) claim() uint64 {
	if g.wide > 0 {
		if strings.HasSuffix(g.pkg, "/emit") { // each loads a target whole, windows' 7,644 drafted functions with it: 3.8 GB measured, and a check ended for it (2026-12-26)
			return 4 * gigabyte
		}
		return besideClaim
	}
	return groupClaim(g.pkg)
}

// besideClaim is a group's whose tests run side by side, with the programs they start: 2.0 GB measured of eight at once (sideby-2026-12-23).
const besideClaim = 5 * gigabyte / 2

// groupClaim is a test group's claim: its process, and for cmd/build what its tests start beside it, go, the linker and the program, 1.2 to 1.9 GB together
// where the claim was the process's alone (stdmerge-2026-12-22).
func groupClaim(pkg string) uint64 {
	if strings.HasSuffix(pkg, "/cmd/build") {
		return perProcess + perProcess/3
	}
	return perProcess
}

// PlantNoMemoryBound grants every claim at once, as before
// (TestTheCheckStaysInItsMemory).
var PlantNoMemoryBound bool

// A GROUP IS GRANTED WHAT IT IS EXPECTED TO HOLD, NOT ITS CLAIM (roomclaims-2026-12-31). A claim cᵢ bounds what a group holds at its peak, and the peaks of a dozen groups do not come together: granted whole, they were 11.6 GB
// where 8.9 at the most was held. Of eleven groups looked at each 0.1 s, a group's mean is 0.48 to 0.79 of its peak, 0.48 of its claim, and it stands 0.10 to 0.26 of the peak about it. What is independent adds as its squares do, so what
// they hold together stays under
//
//	Σ max(hᵢ, cᵢ/2)  +  0.35 √(Σ cᵢ²),
//
// hᵢ what the i-th holds now: the means, and nearly three times the deviation of their sum. It is a wager, and may be lost, since a group can be stopped and run again: that costs time and no verdict (yielder). What cannot be stopped, a step or a gate,
// is granted whole beside that, so that whatever they grow to, stopping groups makes the room. A group alone is granted 0.85 of its claim, a claim being 1.35 of the most it was seen to hold.
//
// A WAGER LOST IS NOT MADE AGAIN: each time a work is stopped for the memory, a group is taken for a tenth more of its claim, and after five for all of it. Where the claims are of half what is held, as of a compiler that grew, this is what
// keeps the check from its end: computed, one run in six of 10 GB ended without it, and none with it.
const (
	heldOfClaim  = 0.5
	aboutTheMean = 0.35
	aStopTeaches = 0.1
)

// PlantStopsTeachNothing makes the same wager again after each stop (TestAStopMakesThePoolWary).
var PlantStopsTeachNothing bool

// PlantClaimsWhole grants a group its claim whole, as before (TestAGroupIsGrantedWhatItIsExpectedToHold), and PlantGroupsHoldHalf takes a group for half its claim whatever it holds (TestAGroupPastItsHalfIsCountedAsItIs).
var PlantClaimsWhole, PlantGroupsHoldHalf bool

// claimed is a claim of n bytes, and of a work that can be stopped what it holds now, as the look at its job says (testmemory.go).
type claimed struct {
	n       uint64
	yields  bool
	holds   atomic.Uint64
	granted chan struct{}
}

// pool grants claims in the order they were made, each when it fits beside those
// running; a claim larger than the pool is the pool, run alone.
type pool struct {
	mu      sync.Mutex
	size    uint64 // 0: no bound
	running []*claimed
	most    uint64 // of what those running needed
	stops   int    // the works stopped for the memory
	waiting []*claimed
	// waited is the time of all the claims' waits together: what the pool cost the run is said at its end
	waited time.Duration
	// held is what the check and all it started hold now: a claim is granted beside that, where it is more than the claims say. Nil where nothing tells.
	held func() uint64
}

func newPool(l uint64) *pool { return &pool{size: granted(l)} }

// granted is what of l the processes the check starts may claim: below the nine tenths at which it ends them (watch), by what a claim misses of a peak.
func granted(l uint64) uint64 { return l / 100 * 85 }

// take waits for n bytes of the pool and returns what gives them back.
func (p *pool) take(n uint64) func() { return p.ask(&claimed{n: n}, false)() }

// next is a place at the queue's head. The gates ask once the book's programs are compiled, when every test group has asked: in the order asked they began when the last group did, and the longest of them, six
// minutes, ran after all else had ended, half of a check's processors idle (gatefirst-2026-12-31). What asks late and is long begins next: Graham's rule, the longest first, of a queue already standing.
// PlantGatesLast has them wait their turn.
func (p *pool) next(n uint64) func() { return p.ask(&claimed{n: n}, !PlantGatesLast)() }

var PlantGatesLast bool

// ask is a place in the pool's queue for c, taken now, at its head where first, and what waits for c and returns what gives it back.
func (p *pool) ask(c *claimed, first bool) func() func() {
	if p == nil || p.size == 0 || c.n == 0 {
		return func() func() { return func() {} }
	}
	c.granted = make(chan struct{})
	p.mu.Lock()
	c.n = min(c.n, p.size)
	at := len(p.waiting)
	if first {
		at = 0
	}
	p.waiting = slices.Insert(p.waiting, at, c)
	p.grant()
	p.mu.Unlock()
	began := time.Now()
	return func() func() {
		<-c.granted
		p.mu.Lock()
		p.waited += time.Since(began)
		p.mu.Unlock()
		return func() {
			p.mu.Lock()
			p.running = slices.DeleteFunc(p.running, func(d *claimed) bool { return d == c })
			p.grant()
			p.mu.Unlock()
		}
	}
}

// grant starts the first waiting claims that fit, p.mu held.
func (p *pool) grant() {
	for len(p.waiting) > 0 && (p.fits(p.waiting[0]) || PlantNoMemoryBound) {
		c := p.waiting[0]
		p.running, p.waiting = append(p.running, c), p.waiting[1:]
		p.most = max(p.most, p.need(nil))
		close(c.granted)
	}
}

// fits is whether c is granted: beside the claims running, and beside what is held, the larger. An ir test's claim is its process, and by night each starts a generator of 0.9 GB: the claims said 6 GB of
// 7.5 held, and a run of every planted fault ended after 35 minutes (yield-2026-12-20). Where no claim runs the first is granted, whatever is held, or nothing would.
func (p *pool) fits(c *claimed) bool { return len(p.running) == 0 || p.need(c) <= p.size }

// need is what the claims running, and more where there is one, are expected to hold together. What is held and no group's is the steps', or the check's own. PlantHeldUnread reads the claims alone.
func (p *pool) need(more *claimed) uint64 {
	share, whole, groups, squares, theirs := heldOfClaim, 0.0, 0.0, 0.0, 0.0
	if !PlantStopsTeachNothing {
		share = min(1, heldOfClaim+aStopTeaches*float64(p.stops))
	}
	for _, c := range p.running {
		if PlantClaimsWhole || !c.yields {
			whole += float64(c.n)
			continue
		}
		h := float64(c.holds.Load())
		theirs += h
		if PlantGroupsHoldHalf {
			h = 0
		}
		n := max(h, float64(c.n))
		groups += max(h, share*n)
		squares += n * n
	}
	if p.held != nil && !PlantHeldUnread {
		whole = max(whole, float64(p.held())-theirs)
	}
	if more != nil && (PlantClaimsWhole || !more.yields) {
		whole += float64(more.n)
	} else if more != nil {
		groups += share * float64(more.n)
		squares += float64(more.n) * float64(more.n)
	}
	return uint64(whole + groups + aboutTheMean*math.Sqrt(squares))
}

// PlantHeldUnread grants by the claims alone, as before (TestAClaimWaitsForWhatIsHeld).
var PlantHeldUnread bool

// stopped says a work was stopped for the memory.
func (p *pool) stopped() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.stops++
	p.mu.Unlock()
}

// again grants what fits now, where what is held has fallen and no claim was given back.
func (p *pool) again() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.grant()
	p.mu.Unlock()
}

// grow has the pool hold n bytes more.
func (p *pool) grow(n uint64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.size += n
	p.grant()
	p.mu.Unlock()
}

// yielder is the work running that can be stopped and done again, the test groups and the compiles, in the order it began.
type yielder struct {
	mu   sync.Mutex
	work []*yielding
}

type yielding struct {
	stop    func()
	stopped bool
	when    time.Time
}

// enter has a work running, stopped by stop; leave says it has ended, and whether it was stopped.
func (y *yielder) enter(stop func()) *yielding {
	w := &yielding{stop: stop}
	y.mu.Lock()
	y.work = append(y.work, w)
	y.mu.Unlock()
	return w
}

func (y *yielder) leave(w *yielding) bool {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.work = slices.DeleteFunc(y.work, func(v *yielding) bool { return v == w })
	return w.stopped
}

// at is when w was stopped.
func (y *yielder) at(w *yielding) time.Time {
	y.mu.Lock()
	defer y.mu.Unlock()
	return w.when
}

// yield stops the work that began last, the least to do again, and is whether there was one beside another: a work alone is not stopped, since alone is how it would run again.
func (y *yielder) yield() bool {
	y.mu.Lock()
	var last *yielding
	n := 0
	for _, w := range y.work {
		if !w.stopped {
			last, n = w, n+1
		}
	}
	if n < 2 {
		y.mu.Unlock()
		return false
	}
	last.stopped, last.when = true, time.Now()
	y.mu.Unlock()
	last.stop()
	return true
}

// yields is the check's, its pool's beside it: what the watch stops, and tells of memory given back.
var yields = &yielder{}

// yieldTime is how long what was stopped has to give its memory back before the next is.
const yieldTime = 3 * time.Second

// THE GUARD IS NOT IN THE JOB IT GUARDS. The check is two processes: this one, small, which starts the other in a job of the budget and watches it, and
// the other, which is the check. At the cap any process of the job is refused memory, for as little as a goroutine's stack, and a Go program refused
// it dies or hangs: while the guard was in the job, what had to end the check could be what waited. Room kept for it, 32 MB, and a cap 256 MB above
// the budget each made that rarer and neither ended it (memguard-2026-12-22).

// budgetEnv tells the check's process what its job may use, and that it is in one.
const budgetEnv = "ORO_CHECK_BUDGET"

// takeMemory is the budget the process is in a job of. Where it is in none it starts the check again in one, and ends as that does; it returns 0
// where the system has none to give.
func takeMemory(lowPriority bool) uint64 {
	if s := os.Getenv(budgetEnv); s != "" {
		os.Unsetenv(budgetEnv) // this process's: a check that a test starts has a job of its own
		l, _ := strconv.ParseUint(s, 10, 64)
		return l
	}
	total, avail, ok := systemMemory()
	if !ok {
		return 0
	}
	l := memoryBudget(total, avail)
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "check: no memory cap:", err)
		return l
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%d", budgetEnv, l))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	code, over, err := runCapped(cmd, l, lowPriority, 50*time.Millisecond)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check: no memory cap:", err)
		return l
	}
	fmt.Print(over)
	os.Exit(code)
	return 0
}

// THE BUDGET GROWS WITH WHAT IS FREE (arms-2026-12-26). It is what was available when the check began, and a check begun beside another's work had 4.9 GB for its two hours, 16 GB free from its first: it stopped nineteen
// groups for want of memory and then itself. So the guard asks again, and gives it what it would be given now, what it holds counted as available. It never falls: what runs was granted it.

// grown is the budget now of a job that has l and holds held, of a machine of total bytes with avail available.
func grown(l, total, avail, held uint64) uint64 {
	if now := memoryBudget(total, avail+held); now > l+l/10 && !PlantBudgetFixed {
		return now
	}
	return l
}

// PlantBudgetFixed keeps the budget what it was at the start, as before (TestTheBudgetGrowsWithWhatIsFree).
var PlantBudgetFixed bool

// runCapped runs cmd in a job of the budget l, looking at the job once in each look, and gives its exit code. Where the job reached l it is ended, and
// over says so: a process may have been refused memory, and one that was may die or hang, so no verdict from there on is worth its wait. A check from
// scratch waited 40 minutes for two (stdmerge-2026-12-22). The job remembers its peak, so a look that comes late, or after the end, finds it.
func runCapped(cmd *exec.Cmd, l uint64, lowPriority bool, look time.Duration) (code int, over string, err error) {
	job, err := capJob(l, lowPriority)
	if err != nil {
		return 0, "", err
	}
	defer closeJob(job)
	if err := startIn(job, cmd); err != nil {
		return 0, "", err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	reached := func() bool { return !PlantNoGuard && mostHeld(job) > l-l/200 }
	says := func() string {
		return fmt.Sprintf("check: it and what it started reached %.1f GB, the most it may use, and what is refused memory may hang: ended (cmd/check/memory.go)\n   %s\n",
			float64(mostHeld(job))/gigabyte, holders(jobProcesses(job)))
	}
	for n := 1; ; n++ {
		if n%200 == 0 { // ten seconds
			if total, avail, ok := systemMemory(); ok {
				if now := grown(l, total, avail, jobMemory(job)); now > l && raiseCap(job, now) {
					l = now
				}
			}
		}
		select {
		case err := <-ended:
			if reached() {
				return 1, says(), nil
			}
			if err != nil && cmd.ProcessState == nil {
				return 1, "", err
			}
			return cmd.ProcessState.ExitCode(), "", nil
		case <-time.After(look):
			if reached() {
				s := says()
				endJob(job)
				<-ended
				return 1, s, nil
			}
		}
	}
}

// mostHeld is the most the job has held. WINDOWS COUNTS IN THE PEAK A REQUEST IT REFUSED: a program asked for 2,400 GB, was told no and went on, and a
// check of 14 GB was ended for it (selfofnobody-2026-12-31). A peak past what the machine can commit at all was never held, and it hides those
// before it, so what the job holds now is asked instead.
func mostHeld(job uintptr) uint64 {
	peak := peakMemory(job)
	if limit := commitLimit(); limit > 0 && peak > limit && !PlantRefusedIsHeld {
		return jobMemory(job)
	}
	return peak
}

// PlantRefusedIsHeld takes every peak to have been held (TestTheCheckEndsPastItsMemory).
var PlantRefusedIsHeld bool

// PlantNoGuard lets a job that reached its budget go on (TestTheCheckEndsPastItsMemory).
var PlantNoGuard bool

// holder is a program's processes and what they have committed.
type holder struct {
	n     int
	bytes uint64
}

// holders is the largest of them, in words.
func holders(hs map[string]holder) string {
	var names []string
	for n := range hs {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := hs[names[i]], hs[names[j]]
		return a.bytes > b.bytes || a.bytes == b.bytes && names[i] < names[j]
	})
	var out []string
	for _, n := range names[:min(len(names), 8)] {
		out = append(out, fmt.Sprintf("%s ×%d %.1f GB", n, hs[n].n, float64(hs[n].bytes)/gigabyte))
	}
	return strings.Join(out, ", ")
}

// heldMost is who held the memory where the most was seen, for the last line of
// a run: a budget that is passed or nearly so names its cause.
var heldMost struct {
	sync.Mutex
	bytes uint64
	by    string
}

// spent says what a run made of the machine: the share of its processors' time it used, and what its work waited for memory. A run that leaves processors free and waits for memory is longer for its claims, and one that
// does neither for its longest process.
func spent(used, wall, waited time.Duration, processors int) string {
	if used == 0 || wall == 0 {
		return ""
	}
	return fmt.Sprintf("── the machine: %d%% of %d processors' time used, %s of work in %s; its processes waited %s for memory, all together\n",
		int(100*used/(wall*time.Duration(processors))), processors, used.Round(time.Minute), wall.Round(time.Second), waited.Round(time.Second))
}

// watchMemory stops a work that can be done again where the process and its job hold more than nine tenths of l, and ends the check where there is none to stop, whose job ends with it.
func watchMemory(l uint64, p *pool, y *yielder) {
	var most uint64
	var since time.Time // the last work stopped
	for n := 0; ; n++ {
		if n%10 == 0 {
			p.again()
		}
		if now := capOf(0); n%100 == 0 && now > l {
			fmt.Printf("── memory: at most %.1f GB now, %.1f before\n", float64(now)/gigabyte, float64(l)/gigabyte)
			p.grow(granted(now) - granted(l))
			l = now
		}
		m := jobMemory(0)
		if m > most+most/20 {
			most = m
			by := holders(jobProcesses(0))
			heldMost.Lock()
			heldMost.bytes, heldMost.by = m, by
			heldMost.Unlock()
		}
		// near the cap the next is stopped without the wait: what runs grows while what was stopped still holds its memory
		wait := yieldTime
		if m > l/20*19 {
			wait = yieldTime / 6
		}
		if m > l/10*9 && y != nil && (time.Since(since) < wait || y.yield()) {
			if time.Since(since) >= wait {
				since = time.Now()
				p.stopped()
				fmt.Printf("── memory: %.1f GB of %.1f held; the test group or compile that began last is stopped, to run again later\n   %s\n",
					float64(m)/gigabyte, float64(l)/gigabyte, holders(jobProcesses(0)))
			}
		} else if m > l/10*9 {
			fmt.Printf("check: it and what it started hold %.1f GB of the %.1f it may use: ended (cmd/check/memory.go)\n   %s\n",
				float64(m)/gigabyte, float64(l)/gigabyte, holders(jobProcesses(0)))
			os.Exit(1)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// sweepJobs is how many of n small processes (a compile, a link) run at once: as many claims as what is granted holds. Of all of l, fifteen compiles from scratch at 0.7 GB each passed the nine tenths at which the
// check ends, and a check from scratch beside the night's searches ended twice in emission (polybox-2026-12-15).
func sweepJobs(n int, l uint64) int {
	if l == 0 {
		return n
	}
	return max(1, min(n, int(granted(l)/(perProcess/2))))
}
