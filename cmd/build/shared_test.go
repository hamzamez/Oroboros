package build

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const sharedHead = `use go
use go/fmt
use go/log
use go/log/Logger
use go/regexp
use go/regexp/Regexp
use go/bytes
use go/bytes/Buffer
use go/os as gos
use go/net/http
use go/net/http/Client
use go/time
use result
fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }
`

func genOut(t *testing.T, src string, plants string) (string, error) {
	t.Helper()
	return genFor(t, "go", src, plants)
}

func genFor(t *testing.T, target, src, plants string) (string, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := p + ".go"
	args := []string{"gen", "-root=../..", "-target=" + target, "-name=", "-o", out}
	if target == "go" {
		args = append(args, "-package=gauntlet")
	}
	c := exec.Command(oroExe(t), append(args, p)...)
	c.Env = append(os.Environ(), "ORO_PLANTS="+plants, planted.ReadsBy(t))
	if b, err := c.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s", b)
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

var oroBuilt string

// oroExe is the compiler as a program, built once.
func oroExe(t *testing.T) string {
	t.Helper()
	if oroBuilt == "" {
		dir, err := os.MkdirTemp("", "oro")
		if err != nil {
			t.Fatal(err)
		}
		exe := filepath.Join(dir, "oro.exe")
		if b, err := exec.Command("go", "build", "-tags", "tree", "-buildvcs=false", "-o", exe, "../oro").CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		oroBuilt = exe
	}
	return oroBuilt
}

// runShared runs main, which gives its handler to the default mux, and then 16 goroutines that ask the handler 20,000 times each, one in ten of them losing its handler to a panic it
// recovers, as net/http does; it prints the last count, the counts seen twice, and what a last call answers.
func runShared(t *testing.T, code, patience string) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "gauntlet"), 0o755)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n\ngo 1.24\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "gauntlet", "p.go"), []byte(code), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(`package main

import (
	"fmt"
	"m/gauntlet"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type answer struct{ strings.Builder }

func (a *answer) Header() http.Header { return http.Header{} }
func (a *answer) WriteHeader(int)     {}

func ask(path string) (n int, ok bool) {
	defer func() { recover() }()
	r, _ := http.NewRequest("GET", path, nil)
	var a answer
	http.DefaultServeMux.ServeHTTP(&a, r)
	n, err := strconv.Atoi(strings.TrimSpace(a.String()))
	return n, err == nil
}

func main() {
	gauntlet.GenMain()
	wait, _ := time.ParseDuration(os.Args[1])
	time.AfterFunc(wait, func() { fmt.Println("stuck"); os.Exit(1) })
	var wg sync.WaitGroup
	seen := make([][]int, 16)
	for g := range seen {
		wg.Go(func() {
			for i := range 20000 {
				if i%10 == 0 {
					ask("/crash")
				}
				if n, ok := ask("/"); ok {
					seen[g] = append(seen[g], n)
				}
			}
		})
	}
	wg.Wait()
	most, twice, count := 0, 0, map[int]bool{}
	for _, ns := range seen {
		for _, n := range ns {
			if count[n] {
				twice++
			}
			count[n] = true
			most = max(most, n)
		}
	}
	last, _ := ask("/")
	fmt.Println(most, twice, last)
}
`), 0o644)
	c := exec.Command("go", "run", ".", patience)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil && !strings.Contains(string(out), "stuck") {
		t.Fatalf("%v: %s", err, out)
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
}

// A PLACE CALLS SHARE IS TOUCHED BY ITS STEPS (ADR 0267): 320,000 requests of 16 goroutines count to 320,000, each its own number, where the count is lent to a definition; a step that ends
// its process gives the lock back and stores nothing. Without the lock counts are lost, and with it kept at a crash every later request waits for ever.
func TestASharedPlaceIsTouchedByItsSteps(t *testing.T) {
	const src = sharedHead + `fn fall(n ∈ 0..2^62 inout) (0..2^62) { n := 0; if n == 0 { abandon("no") } else { n } }
export fn main() {
    var n := 0
    http.HandleFunc("/", fn(w, r) { ignore(fmt.Fprintf(w, "%d\n", hit(n))) })
    http.HandleFunc("/crash", fn(w, r) { ignore(fmt.Fprintf(w, "%d\n", fall(n))) })
}
`
	code, err := genOut(t, src, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := runShared(t, code, "60s"); got != "320000 0 320001" {
		t.Errorf("320,000 requests at once: %s, want 320000 0 320001", got)
	}
	if !planted.Due(t) {
		return
	}
	for _, fault := range []string{"eval.PlantStepTakesNoLock", "eval.PlantCrashKeepsTheLock"} {
		code, err := genOut(t, src, fault)
		if err != nil {
			t.Fatalf("%s: %v", fault, err)
		}
		if got := runShared(t, code, "4s"); got == "320000 0 320001" {
			t.Errorf("%s: every count is right, so the test cannot fail", fault)
		}
	}
}

// WHAT A FUNCTION WHOSE CALLS MAY OVERLAP MAY HOLD, AND WHAT A STEP MAY DO: each refused program beside one that is taken, and compiled with its fault.
func TestACallThatMayOverlapHoldsWhatIsShared(t *testing.T) {
	const handle = `http.HandleFunc("/", fn(w, r) { `
	for _, c := range []struct{ name, src, want, fault string }{
		{"no state", `export fn main() { ` + handle + `ignore(fmt.Fprintf(w, "hello\n")) }) }`, "", ""},
		{"a logger", `export fn main() { l = log.New(gos.Stderr(), "", 0); ` + handle + `Logger.Println(l, "x") }) }`, "", ""},
		{"a number, a text, a table", `export fn main() { t = array { "a", "b" }; k = len(gos.Args()); ` + handle + `ignore(fmt.Fprintf(w, t[k % 2])) }) }`, "", ""},
		{"two places taken together", `fn swap(a ∈ 0..9 inout, b ∈ 0..9 inout) () { x = a; a := b; b := x }
export fn main() { var n := 1; var m := 2; ` + handle + `swap(m, n); swap(n, m) }) }`, "", ""},
		{"a step in main", `export fn main() { var n := 0; ` + handle + `ignore(hit(n)) }); fmt.Println(hit(n)) }`, "", ""},
		{"alone before it is given", `export fn main() { case regexp.Compile("a+") { result.'err(_) -> (); result.'ok(e) -> { re = Regexp.Longest(e); ` + handle + `if Regexp.MatchString(re, "a") { () } else { () } }) } } }`, "", ""},
		{"a buffer", `export fn main() { b = bytes.NewBufferString("x"); ` + handle + `ignore(Buffer.WriteString(b, "x")) }) }`, "only what every call may hold at once", "ir.PlantCaptureUnasked"},
		{"a read apart", `export fn main() { var n := 0; ` + handle + `ignore(fmt.Fprintf(w, "%d\n", n)) }) }`, "n is read here", "eval.PlantSharedTouchedApart"},
		{"a write apart", `export fn main() { var n := 0; ` + handle + `n := 5 }) }`, "n is written here", "eval.PlantSharedTouchedApart"},
		{"a read in main", `export fn main() { var n := 0; ` + handle + `ignore(hit(n)) }); fmt.Println(n) }`, "n is read here", "eval.PlantSharedTouchedApart"},
		{"a step that waits", `fn step(n ∈ 0..9 inout) () { time.Sleep(5); n := 3 }
export fn main() { var n := 0; ` + handle + `step(n) }) }`, "`go/time`.Sleep, which may wait", "ir.PlantStepMayWait"},
		{"a step that may not end", `fn step(n ∈ 0..9 inout) () { loop i = 7 { i == 0 -> (); else -> again(if i % 2 == 0 { i / 2 } else { (3 * i + 1) % 1000 }) }; n := 3 }
export fn main() { var n := 0; ` + handle + `step(n) }) }`, "a loop that is not proven to end", "ir.PlantStepMayWait"},
		{"a step in a step", `fn on(n ∈ 0..9 inout, f ∈ fn() ()) () { f(); n := 3 }
export fn main() { var n := 0; var m := 0; ` + handle + `on(n, fn() { ignore(hit(m)) }) }) }`, "a step waits for nothing", "eval.PlantStepInAStep"},
		{"given to the host inside its step", `fn wrap(n ∈ 0..9 inout) () { ` + handle + `n := 3 }) }
export fn main() { var n := 0; wrap(n) }`, "it is given inside a step that has n", "eval.PlantKeptInsideItsStep"},
		{"alone after it is given", `export fn main() { case regexp.Compile("a+") { result.'err(_) -> (); result.'ok(re) -> { ` + handle + `if Regexp.MatchString(re, "a") { ignore(fmt.Fprintf(w, "x")) } else { () } }); ignore(Regexp.Longest(re)) } } }`, "to itself while it runs", "ir.PlantAloneUnasked"},
		{"another's, asked for in the function", `export fn main() { ` + handle + `ignore(Client.setTimeout(http.DefaultClient(), 5)) }) }`, "http`.DefaultClient answers one that others may have too", "ir.PlantAnswerTakenForNew"},
		{"another's, of two arms", `export fn main() { c = if len(gos.Args()) > 1 { http.newClient() } else { http.DefaultClient() }; ignore(Client.setTimeout(c, 5)) }`, "http`.DefaultClient answers one that others may have too", "ir.PlantAnswerTakenForNew"},
		{"its own", `export fn main() { c = if len(gos.Args()) > 1 { http.newClient() } else { http.newClient() }; ignore(Client.setTimeout(Client.setTimeout(c, 5), 6)) }`, "", ""},
		{"alone in the function", `export fn main() { case regexp.Compile("a+") { result.'err(_) -> (); result.'ok(re) -> { ` + handle + `ignore(Regexp.Longest(re)) }) } } }`, "to itself while it runs", "ir.PlantAloneUnasked"},
	} {
		_, err := genOut(t, sharedHead+c.src+"\n", "")
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want a refusal with %q", c.name, err, c.want)
		}
		if !planted.Due(t) {
			continue
		}
		if _, err := genOut(t, sharedHead+c.src+"\n", c.fault); err != nil && strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: refused with %s planted, so the test cannot fail", c.name, c.fault)
		}
	}
}

// examples/net/hits.oro COUNTS ITS VISITS over the network: 2,000 of 20 clients at once are given 1 to 2,000, each once, and /health counts nothing.
func TestHitsCountsItsVisits(t *testing.T) {
	t.Parallel()
	countsItsVisits(t, "../../examples/net/hits.oro")
}

// A STEP IS LENT A TABLE (kepttable-2027-01-01): the same server, its counts a table's entries, one a page. The lock is around the step whole, so two steps that write two entries lose neither.
func TestAStepIsLentATable(t *testing.T) {
	planted.Beside(t)
	b, err := os.ReadFile("../../examples/net/hits.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, c := range [][2]string{
		{"fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }", "fn hit(n ∈ Array(0..2^62) inout, k ∈ 0..3) (0..2^62) where len(n) == 4 { if n[k] < 2^62 { n[k] := n[k] + 1 }; n[k] }"},
		{"var n := 0", "var n := array { 0 : _ ∈ 0..3 }"}, {"hit(n)", "hit(n, 1)"}, {`{ ignore(fmt.Fprintf(w, "ok\n"))`, `{ ignore(hit(n, 2)); ignore(fmt.Fprintf(w, "ok\n"))`},
	} {
		if strings.Count(src, c[0]) != 1 {
			t.Fatalf("the program no longer holds %s once", c[0])
		}
		src = strings.Replace(src, c[0], c[1], 1)
	}
	p := filepath.Join(t.TempDir(), "pages.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	countsItsVisits(t, p)
	if !planted.Due(t) {
		return
	}
	eval.PlantTableNoStep = true
	_, err = runOnMayFail(t, src, "go")
	eval.PlantTableNoStep = false
	if !says(err, "another call may change it (ADR 0267)") {
		t.Errorf("with no table a step's: want it refused, got %v", err)
	}
}

// countsItsVisits runs the server src and asks it of 20 clients at once.
func countsItsVisits(t *testing.T, src string) {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "hits.exe")
	if err := run("../../targets", src, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, "-a", "127.0.0.1:0")
	said, err := c.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { c.Process.Kill(); c.Wait() }()
	at, err := bufio.NewReader(said).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		r, err := http.Get("http://" + strings.TrimSpace(at) + path)
		if err != nil {
			return err.Error()
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return strings.TrimSpace(string(b))
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	seen := map[int]int{}
	for range 20 {
		wg.Go(func() {
			for i := range 100 {
				n, err := strconv.Atoi(get("/"))
				if h := ""; i == 50 {
					if h = get("/health"); h != "ok" {
						t.Errorf("/health: %s", h)
					}
				}
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				seen[n]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	for n := 1; n <= 2000; n++ {
		if seen[n] != 1 {
			t.Fatalf("visit %d is counted %d times", n, seen[n])
		}
	}
}

// WHAT A SHARED OBJECT HOLDS IS SHARED, where a call gets it out again (sharedcontents-2026-12-23): two goroutines each loaded one Buffer of a sync.Map and wrote it, and its length
// was another at each run. A number and what is itself shared go in; a Logger, which gives nothing back, is made of a writer. THE PLANTED FAULT: ir.PlantPutInUnasked.
func TestWhatASharedObjectHoldsIsShared(t *testing.T) {
	const head = "use go\nuse go/sync\nuse go/sync/Map\nuse go/sync/atomic\nuse go/bytes\nuse go/context\nuse go/log\nuse go/log/Logger\nexport fn main() {\n    "
	for _, c := range []struct{ name, src, want string }{
		{"a buffer in a map", `m = sync.newMap(); ignore(Map.Store(m, 1, bytes.NewBufferString("")))`, "puts a value, `go/bytes`.Buffer, into"},
		{"a buffer in a context", `c = context.WithValue(context.Background(), "k", bytes.NewBufferString("")); ignore(c)`, "into a `go/context`.Context"},
		{"a number, a text", `m = sync.newMap(); m1 = Map.Store(m, 1, "x"); ignore(Map.Store(m1, "y", 2))`, ""},
		{"a map in a map", `m = sync.newMap(); ignore(Map.Store(m, 1, sync.newMap()))`, ""},
		{"what was got out", `m = sync.newMap(); case Map.Load(m, 1) { 'none -> (); 'some(v) -> ignore(Map.Store(m, 2, v)) }`, ""},
		{"a logger's writer", `l = log.New(bytes.NewBufferString(""), "", 0); Logger.Println(l, "x")`, ""},
	} {
		src := strings.Replace(head, "use go/sync/atomic\n", "", 1) + c.src + "\n}\n"
		_, err := genOut(t, src, "")
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want a refusal with %q", c.name, err, c.want)
		}
		if !planted.Due(t) {
			continue
		}
		if _, err := genOut(t, src, "ir.PlantPutInUnasked"); err != nil {
			t.Errorf("%s: refused with the fault planted, so the test cannot fail: %v", c.name, err)
		}
		if c.name == "a buffer in a map" { // who gets it out is not named in the program
			if _, err := genOut(t, src, "emit.PlantPartWithoutGivers"); err != nil {
				t.Errorf("%s: refused with who gets it out not read, so the test cannot fail: %v", c.name, err)
			}
		}
	}
}
