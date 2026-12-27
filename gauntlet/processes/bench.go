//go:build ignore

// bench times the programs of processes against the same programs by hand (README.md), whole processes, from the root of the tree:
//
//	go run gauntlet/processes/bench.go            builds, checks every answer, times 15 rounds, writes the tables in the result document
//	go run gauntlet/processes/bench.go -smoke     the same at a hundredth of the size, one round, the document untouched
//	go run gauntlet/processes/bench.go -plant     one form by hand is built to answer wrongly, and must be refused
//
// Every run's answer is asked, the timed ones too, against the one computed here by a plain loop. A form that answers another thing, fails or takes a
// minute ends the whole with status 1 and nothing written.
package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	dir     = "gauntlet/processes"
	result  = "gauntlet/results/processes-byhand-2026-12-27.md"
	begins  = "<!-- numbers: written by gauntlet/processes/bench.go -->"
	ends    = "<!-- end of numbers -->"
	longest = time.Minute
	enough  = 9 // rounds, for a result
)

// A form of a program: ours is Oroboros's for that host. It is run at n, a size of its own where a step costs far more than another's; what is compared is
// the time of one step. pinned is on one P-core, free on what the system gives.
type form struct {
	host, name   string
	n            int
	pinned, free bool
}

type program struct {
	name, step string // step is what the time is of
	want       func(n int) int
	forms      []form
}

const ours = "Oroboros"

const mod = 1<<31 - 1

func work(k int) int {
	x := k + 1
	for range 50 {
		x = x * 48271 % mod
	}
	return x
}

var programs = []program{
	{"ping", "a question and its answer, 2 messages", func(n int) int {
		x := 1
		for i := range n {
			x = (x*48271 + i%1000) % mod
		}
		return x
	}, []form{
		{"Go", ours, 10_000_000, true, true}, {"Go", "channels", 1_000_000, true, true}, {"Go", "lock", 10_000_000, true, false},
		{"browser", ours, 2_000_000, true, true}, {"browser", "mailbox", 2_000_000, true, true}, {"browser", "calls", 20_000_000, true, false},
		{"Windows", ours, 10_000_000, true, false}, {"Windows", "queue", 20_000_000, true, false}, {"Windows", "calls", 50_000_000, true, false}, {"Windows", "threads", 100_000, false, true},
	}},
	{"begin", "a process begun, its one message, its end", func(n int) int {
		s := 0
		for k := range n {
			s = (s + (k*48271+11)%mod) % 1000003
		}
		return s
	}, []form{
		{"Go", ours, 10_000_000, true, true}, {"Go", "channels", 1_000_000, true, true}, {"Go", "slots", 1_000_000, true, true},
		{"browser", ours, 2_000_000, true, true}, {"browser", "mailbox", 2_000_000, true, true}, {"browser", "all", 2_000_000, true, false},
		{"Windows", ours, 10_000_000, true, false}, {"Windows", "queue", 20_000_000, true, false}, {"Windows", "calls", 50_000_000, true, false}, {"Windows", "threads", 5_000, false, true},
	}},
	{"pool", "a piece of work, of 50 steps of a generator, and 2 messages", func(n int) int {
		s := 0
		for k := range n {
			s = (s + work(k)) % 1000003
		}
		return s
	}, []form{
		{"Go", ours, 2_000_000, true, true}, {"Go", "channels", 1_000_000, true, true}, {"Go", "counter", 2_000_000, true, true},
		{"browser", ours, 1_000_000, true, true}, {"browser", "mailbox", 1_000_000, true, true}, {"browser", "calls", 1_000_000, true, false},
		{"Windows", ours, 2_000_000, true, false}, {"Windows", "queue", 2_000_000, true, false}, {"Windows", "calls", 2_000_000, true, false}, {"Windows", "threads", 5_000_000, false, true},
	}},
	{"table", "a table of 1,000 numbers made, sent and added up, and the answer", func(n int) int {
		x := 1
		for range n {
			x = (1000*x + 999*1000/2) % 1000003
		}
		return x
	}, []form{
		{"Go", ours, 200_000, true, true}, {"Go", "channels", 200_000, true, true}, {"Go", "lock", 200_000, true, false},
		{"browser", ours, 100_000, true, true}, {"browser", "mailbox", 100_000, true, true}, {"browser", "calls", 100_000, true, false},
		{"Windows", ours, 1_000_000, true, false}, {"Windows", "queue", 1_000_000, true, false}, {"Windows", "calls", 1_000_000, true, false},
	}},
	// store is not linear in its size, since the map fills, so every form of a host has one size. Ours in the browser is run at a small one, for our `len` of a map a
	// process keeps lists its keys (the result document, finding 1), and has no ratio. Mended, it is to be 2,000,000 like the others.
	{"store", "a question of a map of 50,000 keys and its answer, from one of 100 clients", func(n int) int {
		counts := map[int]int{}
		s := 0
		for c := range 100 {
			r := c + 1
			for range n / 100 {
				r = r * 48271 % mod
				counts[r%50000]++
				s = (s + counts[r%50000]%1000003) % 1000003
			}
		}
		return s
	}, []form{
		{"Go", ours, 2_000_000, true, true}, {"Go", "channels", 2_000_000, true, true}, {"Go", "lock", 2_000_000, true, true},
		{"browser", ours, 3_000, true, false}, {"browser", "mailbox", 2_000_000, true, true}, {"browser", "calls", 2_000_000, true, false},
		{"Windows", ours, 10_000_000, true, false}, {"Windows", "queue", 10_000_000, true, false}, {"Windows", "calls", 10_000_000, true, false},
	}},
}

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "bench: "+f+"\n", a...)
	os.Exit(1)
}

func tool(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		die("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// command is what runs a form, without the size.
func command(out, prog string, f form) []string {
	at := func(name string) string { return filepath.Join(out, name) }
	switch {
	case f.name == ours && f.host == "Go":
		return []string{at(prog + "-go.exe")}
	case f.name == ours && f.host == "Windows":
		return []string{at(prog + "-windows.exe")}
	case f.name == ours:
		return []string{"node", at(prog + "-browser.mjs")}
	case f.host == "Go":
		return []string{at(prog + "-hand-go.exe"), f.name}
	case f.host == "Windows":
		return []string{at(prog + "-hand-c.exe"), f.name}
	}
	return []string{"node", filepath.Join(dir, "hand", prog+".mjs"), f.name}
}

func build(out string, plant bool) {
	clang := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe")
	oro := filepath.Join(out, "oro.exe")
	tool("go", "build", "-p", "2", "-tags", "tree", "-o", oro, "./cmd/oro")
	for _, p := range programs {
		fmt.Fprintf(os.Stderr, "building %s\n", p.name)
		for target, ext := range map[string]string{"go": "exe", "windows": "exe", "browser": "mjs"} {
			tool(oro, "build", "-root=.", "-lib="+dir+"/lib", "-target="+target, "-o="+filepath.Join(out, p.name+"-"+target+"."+ext), dir+"/"+p.name+".oro")
		}
		tool("go", "build", "-o", filepath.Join(out, p.name+"-hand-go.exe"), dir+"/hand/"+p.name+".go")
		c := []string{"-O2", "-Wall", "-o", filepath.Join(out, p.name+"-hand-c.exe"), dir + "/hand/" + p.name + ".c"}
		if plant && p.name == "ping" {
			c = append(c, "-DPLANT")
		}
		tool(clang, c...)
	}
}

// job is a form in one placement, or, at n = 0, its process with nothing to do.
type job struct {
	prog   *program
	f      form
	pinned bool
	n      int
	want   string
	wall   []time.Duration
	cpu    []time.Duration
}

func (j *job) String() string {
	where := "free"
	if j.pinned {
		where = "pinned"
	}
	return fmt.Sprintf("%s %s %s %s at %d", j.prog.name, j.f.host, j.f.name, where, j.n)
}

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	setMask  = kernel32.NewProc("SetProcessAffinityMask")
	getMask  = kernel32.NewProc("GetProcessAffinityMask")
	cpuSets  = kernel32.NewProc("GetSystemCpuSetInformation")
	sysTimes = kernel32.NewProc("GetSystemTimes")
	power    = kernel32.NewProc("GetSystemPowerStatus")
	memory   = kernel32.NewProc("GlobalMemoryStatusEx")
)

// fastCPU is the logical processor the pinned forms run on, chosen as cmd/check/affinity.go does: the last of the highest efficiency class in group 0.
func fastCPU() int {
	self, _ := syscall.GetCurrentProcess()
	var n uint32
	cpuSets.Call(0, 0, uintptr(unsafe.Pointer(&n)), uintptr(self), 0)
	if n == 0 {
		die("the system lists no processor to pin to")
	}
	buf := make([]byte, n)
	if r, _, e := cpuSets.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&n)), uintptr(self), 0); r == 0 {
		die("GetSystemCpuSetInformation: %v", e)
	}
	best, class := -1, -1
	for o := 0; o+19 <= len(buf) && buf[o] != 0; o += int(buf[o]) { // Group at 12, LogicalProcessorIndex at 14, EfficiencyClass at 18
		logical, c := int(buf[o+14]), int(buf[o+18])
		if buf[o+12] == 0 && buf[o+13] == 0 && logical < 64 && (c > class || c == class && logical > best) {
			best, class = logical, c
		}
	}
	return best
}

var fast, all uintptr // the masks

func masks() {
	self, _ := syscall.GetCurrentProcess()
	var mine uintptr
	if r, _, e := getMask.Call(uintptr(self), uintptr(unsafe.Pointer(&mine)), uintptr(unsafe.Pointer(&all))); r == 0 {
		die("GetProcessAffinityMask: %v", e)
	}
	fast = 1 << fastCPU()
}

func confine(mask uintptr) {
	self, _ := syscall.GetCurrentProcess()
	if r, _, e := setMask.Call(uintptr(self), mask); r == 0 {
		die("SetProcessAffinityMask: %v", e)
	}
}

// start begins cmd on one P-core or on all. A child has its parent's mask from its first instruction, so this process takes the mask, starts it and gives it
// back: Go's runtime reads the mask once, as it begins, to say how many run at a time.
func start(cmd *exec.Cmd, pinned bool) error {
	if pinned {
		confine(fast)
		defer confine(all)
	}
	return cmd.Start()
}

func (j *job) run(out string) (wall, cpu time.Duration) {
	ctx, stop := context.WithTimeout(context.Background(), longest)
	defer stop()
	args := append(command(out, j.prog.name, j.f), strconv.Itoa(j.n))
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	var said, wrong bytes.Buffer
	cmd.Stdout, cmd.Stderr = &said, &wrong
	t := time.Now()
	err := start(cmd, j.pinned)
	if err == nil {
		err = cmd.Wait()
	}
	wall = time.Since(t)
	if err != nil {
		die("%s: %v after %v\n%s", j, err, wall, wrong.String())
	}
	if got := strings.TrimSpace(said.String()); got != j.want {
		die("WRONG ANSWER: %s says %s, and it is %s", j, got, j.want)
	}
	return wall, cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
}

// ---- the machine

// calibration is cmd/check/quiet.go's: a loop of integers on the pinned core, the CPU time of the least of three, against what the check recorded of a quiet machine.
func calibration() (now, ref time.Duration) {
	self, _ := os.Executable()
	for range 3 {
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), "BENCH_CALIBRATE=1")
		if err := start(cmd, true); err != nil {
			die("the calibration: %v", err)
		}
		if err := cmd.Wait(); err != nil {
			die("the calibration: %v", err)
		}
		if t := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime(); now == 0 || t < now {
			now = t
		}
	}
	b, err := os.ReadFile("gauntlet/check/calibration.txt")
	if err != nil {
		die("%v", err)
	}
	for line := range strings.Lines(string(b)) {
		if ms, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
			ref = time.Duration(ms) * time.Millisecond
		}
	}
	return now, ref
}

// busy is the part of all the processors' time that was used in the next three seconds, with nothing of ours running.
func busy() float64 {
	read := func() (idle, all uint64) {
		var i, k, u uint64
		sysTimes.Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
		return i, k + u // the kernel's time counts the idle
	}
	i0, a0 := read()
	time.Sleep(3 * time.Second)
	i1, a1 := read()
	return 1 - float64(i1-i0)/float64(a1-a0)
}

// machine says how the machine is, and whether it is quiet.
func machine() (string, bool) {
	b := busy()
	now, ref := calibration()
	quiet := b <= 0.05 && float64(now) <= 1.15*float64(ref)
	var ps [12]byte
	power.Call(uintptr(unsafe.Pointer(&ps[0])))
	mains := map[byte]string{0: "on its battery", 1: "on mains"}[ps[0]]
	mem := struct {
		length, load uint32
		rest         [7]uint64 // total, free, …
	}{length: 64}
	memory.Call(uintptr(unsafe.Pointer(&mem)))
	return fmt.Sprintf("%.0f%% of the processors busy before ours, the calibration %d ms against the %d of a quiet machine, %.1f of %.1f GB free, %s",
		100*b, now.Milliseconds(), ref.Milliseconds(), float64(mem.rest[1])/(1<<30), float64(mem.rest[0])/(1<<30), mains), quiet
}

// ---- the tables

func least(t []time.Duration) time.Duration { return slices.Min(t) }
func median(t []time.Duration) time.Duration {
	s := slices.Sorted(slices.Values(t))
	return (s[(len(s)-1)/2] + s[len(s)/2]) / 2
}

type row struct{ least, median float64 } // ns a step

// step is a job's time less that of its process with nothing to do, by step.
func step(j, floor *job) row {
	per := func(a, b time.Duration) float64 { return max(0, float64(a-b)) / float64(j.n) }
	return row{per(least(j.wall), least(floor.wall)), per(median(j.wall), median(floor.wall))}
}

func ns(x float64) string {
	if x >= 1000 {
		s := strconv.Itoa(int(x + 0.5))
		for i := len(s) - 3; i > 0; i -= 3 {
			s = s[:i] + "," + s[i:]
		}
		return s
	}
	return strconv.FormatFloat(x, 'g', 3, 64)
}

func tables(jobs, floors []*job) string {
	var b strings.Builder
	place := map[bool]string{true: "one P-core", false: "all"}
	var last *program
	for i, j := range jobs {
		if j.prog != last {
			last = j.prog
			fmt.Fprintf(&b, "\n### %s: %s\n\n| host | form | on | steps | run, ms | ns a step, least | median | ours to it, least | median | processors |\n|---|---|---|---:|---:|---:|---:|---:|---:|---:|\n", last.name, last.step)
		}
		r := step(j, floors[i])
		ratio, ratioM := "", ""
		if j.f.name != ours {
			// ours on the same host, of the same size where there is one, then in the same placement
			var o *row
			score := -1
			for k, x := range jobs {
				if x.prog == j.prog && x.f.host == j.f.host && x.f.name == ours {
					s := 0
					if x.pinned == j.pinned {
						s = 1
					}
					if s > score {
						v := step(x, floors[k])
						o, score = &v, s
					}
					if last.name == "store" && x.n != j.n {
						o = nil
					}
				}
			}
			if o != nil {
				ratio, ratioM = fmt.Sprintf("%.2f", o.least/r.least), fmt.Sprintf("%.2f", o.median/r.median)
			}
		}
		note := ""
		if net := least(j.wall) - least(floors[i].wall); net < 20*time.Millisecond { // of less than that nothing is said
			note, ratio, ratioM = " (short)", "", ""
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %.0f%s | %s | %s | %s | %s | %.1f |\n", j.f.host, j.f.name, place[j.pinned], ns(float64(j.n)), float64(least(j.wall).Microseconds())/1000, note,
			ns(r.least), ns(r.median), ratio, ratioM, float64(median(j.cpu))/float64(median(j.wall)))
	}
	return b.String()
}

func main() {
	if os.Getenv("BENCH_CALIBRATE") != "" {
		x := uint64(88172645463325252)
		for i := 0; i < 1<<29; i++ {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
		}
		fmt.Println(x)
		return
	}
	rounds := flag.Int("rounds", 15, "how many rounds; under 9 the document is untouched")
	smoke := flag.Bool("smoke", false, "a hundredth of the size, one round, and the document untouched")
	plant := flag.Bool("plant", false, "build a form that answers wrongly, which must be refused")
	into := flag.String("doc", "", "write the tables in this document, whatever was run; without it, a result is written in "+result)
	built := flag.Bool("built", false, "use what the last run built")
	flag.Parse()
	if _, err := os.Stat(dir + "/bench.go"); err != nil {
		die("run it from the root of the tree")
	}
	out, err := filepath.Abs(dir + "/out")
	if err != nil {
		die("%v", err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		die("%v", err)
	}
	began := time.Now()
	if !*built {
		build(out, *plant)
	}
	masks()

	var jobs, floors []*job
	for i := range programs {
		p := &programs[i]
		for _, f := range p.forms {
			if *smoke || *plant {
				f.n = max(1000, f.n/100)
			}
			for _, pinned := range []bool{true, false} {
				if pinned && f.pinned || !pinned && f.free {
					jobs = append(jobs, &job{prog: p, f: f, pinned: pinned, n: f.n, want: strconv.Itoa(p.want(f.n))})
					floors = append(floors, &job{prog: p, f: f, pinned: pinned, n: 0, want: strconv.Itoa(p.want(0))})
				}
			}
		}
	}

	// the answers first, all at one size that no wave of a thousand divides
	for _, j := range jobs {
		one := *j
		one.n, one.want = 12_345, strconv.Itoa(j.prog.want(12_345))
		one.run(out)
	}
	fmt.Fprintf(os.Stderr, "%d forms answer alike, %v\n", len(jobs), time.Since(began).Round(time.Second))
	if *plant {
		die("THE PLANTED WRONG ANSWER WAS NOT SEEN")
	}

	if !*smoke {
		time.Sleep(10 * time.Second) // what the builds left the machine to do
	}
	before, quietBefore := machine()
	fmt.Fprintln(os.Stderr, before)
	if !quietBefore {
		fmt.Fprintln(os.Stderr, "THE MACHINE IS NOT QUIET: the tables will say so")
	}
	every := append(slices.Clone(jobs), floors...)
	if *smoke {
		*rounds = 1
	}
	w := csvFile(filepath.Join(out, "runs.csv"))
	for r := range *rounds {
		t := time.Now()
		for i := range every {
			j := every[(i + r*len(every) / *rounds)%len(every)] // each round begins at another place
			wall, cpu := j.run(out)
			j.wall, j.cpu = append(j.wall, wall), append(j.cpu, cpu)
			w(strconv.Itoa(r+1), j.prog.name, j.f.host, j.f.name, strconv.FormatBool(j.pinned), strconv.Itoa(j.n), strconv.FormatInt(wall.Microseconds(), 10), strconv.FormatInt(cpu.Microseconds(), 10))
		}
		if r == 0 {
			fmt.Fprintf(os.Stderr, "a round takes %v, and there are %d\n", time.Since(t).Round(time.Second), *rounds)
		}
	}
	after, quietAfter := machine()

	title := "The machine was quiet before and after."
	if !quietBefore || !quietAfter {
		title = "**THE MACHINE WAS NOT QUIET: these are no result.**"
	}
	if *rounds < enough {
		title = fmt.Sprintf("**Fewer than %d rounds: these are no result.**", enough)
	}
	if *smoke {
		title = "**A SMOKE TEST, one round at a hundredth of the size: these are no result.**"
	}
	text := fmt.Sprintf("%s %d rounds, %s, commit %s; %s, node %s, %s.\n\n- before: %s;\n- after: %s.\n%s", title, *rounds, began.Format("2006-01-02 15:04"), tool("git", "rev-parse", "--short", "HEAD"),
		strings.TrimPrefix(tool("go", "version"), "go version "), tool("node", "--version"), strings.Split(tool(filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe"), "--version"), " (")[0], before, after, tables(jobs, floors))
	if err := os.WriteFile(filepath.Join(out, "tables.md"), []byte(text), 0o644); err != nil {
		die("%v", err)
	}
	fmt.Println(text)
	if doc := *into; doc != "" || !*smoke && *rounds >= enough {
		if doc == "" {
			doc = result
		}
		b, err := os.ReadFile(doc)
		if err != nil {
			die("%v; the tables are in %s", err, out)
		}
		head, rest, ok := strings.Cut(string(b), begins)
		_, tail, ok2 := strings.Cut(rest, ends)
		if !ok || !ok2 {
			die("%s has no place for the numbers; the tables are in %s", doc, out)
		}
		if err := os.WriteFile(doc, []byte(head+begins+"\n\n"+text+"\n"+ends+tail), 0o644); err != nil {
			die("%v", err)
		}
	}
	fmt.Fprintf(os.Stderr, "done in %v\n", time.Since(began).Round(time.Second))
}

func csvFile(name string) func(...string) {
	f, err := os.Create(name)
	if err != nil {
		die("%v", err)
	}
	w := csv.NewWriter(f)
	write := func(row ...string) {
		if w.Write(row); w.Error() != nil {
			die("%v", w.Error())
		}
		w.Flush()
	}
	write("round", "program", "host", "form", "pinned", "steps", "wall us", "cpu us")
	return write
}
