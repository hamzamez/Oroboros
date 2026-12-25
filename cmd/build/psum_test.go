package build

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// examples/os/psum.oro READS ITS FILES ON MANY GOROUTINES (targets/go/sync.oro, sync/atomic.oro; golib-system-2026-12-23): each file's SHA-256 in the order the
// files were given, whichever worker read it; a file that is not there is said, and the status is 1. The digests are Go's.
func TestPsumSumsEachFileOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "psum.exe")
	if err := run("../../targets", "../../examples/os/psum.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	rnd := rand.New(rand.NewPCG(uint64(planted.Seed(t)), 1))
	var files []string
	var want strings.Builder
	for i := range 200 {
		b := make([]byte, rnd.IntN(3000))
		for k := range b {
			b[k] = byte(rnd.Uint32())
		}
		p := filepath.Join(dir, fmt.Sprintf("f%d", i))
		if i == 77 {
			files = append(files, p) // never written
			continue
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
		fmt.Fprintf(&want, "%x  %s\n", sha256.Sum256(b), p)
	}
	for _, j := range []string{"-j=1", "-j=16", "-j=1000"} {
		cmd := program(exe, append([]string{j}, files...)...)
		var out, errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errs
		err := cmd.Run()
		var x *exec.ExitError
		if !errors.As(err, &x) || x.ExitCode() != 1 || strings.Count(errs.String(), "\n") != 1 || !strings.Contains(errs.String(), "f77") {
			t.Errorf("%s: %v and %q, where one file is not there", j, err, errs.String())
		}
		if out.String() != want.String() {
			t.Errorf("%s: not Go's digests in the files' order", j)
		}
	}
}

// THE LOCKS, THE LATCHES AND THE ATOMICS ANSWER WHAT GO'S DO, eight goroutines among them: the same calls in Go.
func TestLatchesAndAtomicsAreGos(t *testing.T) {
	t.Parallel()
	src := `use go
use go/fmt
use go/sync
use go/sync/Mutex
use go/sync/RWMutex
use go/sync/WaitGroup
use go/sync/Cond
use go/sync/onceFn
use go/sync/onceValueFn
use go/sync/Pool
use go/sync/atomic
use go/sync/atomic/Bool as ab
use go/sync/atomic/Int64 as a64
use go/sync/atomic/Uintptr as up
use go/sync/atomic/Pointer

fn text(p) { case go.at(go.bytestring)(p) { 'some(s) -> s; 'none -> "nil" } }
fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }

export fn main() {
    p = atomic.newPointer(go.bytestring)()
    fmt.Println(text(Pointer.Load(go.bytestring)(p)))
    a = go.ref(go.bytestring)("a")
    b = go.ref(go.bytestring)("a")
    Pointer.Store(go.bytestring)(p, a)
    fmt.Println(Pointer.CompareAndSwap(go.bytestring)(p, b, b), Pointer.CompareAndSwap(go.bytestring)(p, a, go.ref(go.bytestring)("b")), text(Pointer.Swap(go.bytestring)(p, a)), text(Pointer.Load(go.bytestring)(p)))
    x = atomic.newUint32Addr(4294967295)
    fmt.Println(atomic.AddUint32(x, 2), atomic.SwapUint32(x, 12), atomic.AndUint32(x, 10), atomic.OrUint32(x, 1), atomic.LoadUint32(x), atomic.CompareAndSwapUint32(x, 9, 3))
    u = atomic.newUintptr()
    ignore(up.Store(u, 18446744073709551615))
    fmt.Println(up.Add(u, 2), up.Swap(u, 5), up.Load(u))
    v = atomic.newUintptrAddr(7)
    fmt.Println(atomic.AddUintptr(v, 18446744073709551615), atomic.LoadUintptr(v))

    // the mutex makes a Load and its Store one, over 8 goroutines
    m = sync.newMutex()
    n = atomic.newInt64()
    g = sync.newWaitGroup()
    loop i = 0 { i >= 8 -> (); else -> {
        ignore(WaitGroup.Go(g, fn() { loop j = 0 { j >= 2000 -> (); else -> {
            ignore(Mutex.Lock(m))
            k = a64.Load(n)
            ignore(a64.Store(n, if k < 1000000 { k + 1 } else { 0 }))
            ignore(Mutex.Unlock(m))
            again(j + 1) } } }))
        again(i + 1) } }
    ignore(WaitGroup.Wait(g))
    fmt.Println(a64.Load(n))

    // a Cond: main waits until the other has set the flag
    c = sync.NewCond(m)
    done = atomic.newBool()
    ignore(WaitGroup.Go(g, fn() { ignore(Mutex.Lock(m)); ignore(ab.Store(done, true)); ignore(Mutex.Unlock(m)); ignore(Cond.Broadcast(c)) }))
    ignore(Mutex.Lock(m))
    loop _ = 0 { ab.Load(done) -> (); else -> { ignore(Cond.Wait(c)); again(0) } }
    ignore(Mutex.Unlock(m))
    ignore(WaitGroup.Wait(g))
    fmt.Println("set")

    // the latch of a function held, whoever calls it first; and a value made once
    var made := 0
    f = sync.OnceFunc(fn() { ignore(hit(made)) })
    loop i = 0 { i >= 8 -> (); else -> { ignore(WaitGroup.Go(g, fn() { ignore(onceFn.call(f)) })); again(i + 1) } }
    ignore(WaitGroup.Wait(g))
    fmt.Println(hit(made))
    h = sync.OnceValue(fn() { fmt.Println("made"); 7 })
    fmt.Println(onceValueFn.call(h), onceValueFn.call(h))
    q = sync.newPool()
    var next := 0
    ignore(Pool.setNew(q, fn() { hit(next) }))
    fmt.Println(Pool.Get(q), Pool.Get(q))
}
`
	dir := t.TempDir()
	path, exe := filepath.Join(dir, "latches.oro"), filepath.Join(dir, "latches.exe")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	var want strings.Builder
	say := func(a ...any) { fmt.Fprintln(&want, a...) }
	text := func(p *string) string {
		if p == nil {
			return "nil"
		}
		return *p
	}
	var p atomic.Pointer[string]
	say(text(p.Load()))
	a, b := new("a"), new("a")
	p.Store(a)
	say(p.CompareAndSwap(b, b), p.CompareAndSwap(a, new("b")), text(p.Swap(a)), text(p.Load()))
	x := new(uint32(1<<32 - 1))
	say(atomic.AddUint32(x, 2), atomic.SwapUint32(x, 12), atomic.AndUint32(x, 10), atomic.OrUint32(x, 1), atomic.LoadUint32(x), atomic.CompareAndSwapUint32(x, 9, 3))
	var u atomic.Uintptr
	u.Store(1<<64 - 1)
	say(u.Add(2), u.Swap(5), u.Load())
	v := new(uintptr(7))
	say(atomic.AddUintptr(v, 1<<64-1), atomic.LoadUintptr(v))
	say(8 * 2000)
	say("set")
	say(2) // the latch's one step, and the one that asks
	h := sync.OnceValue(func() any { say("made"); return 7 })
	say(h(), h())
	next := 0
	q := sync.Pool{New: func() any { next++; return next }}
	say(q.Get(), q.Get())
	if got := output(t, exe, ""); got != want.String() {
		t.Errorf("printed\n%swant\n%s", got, want.String())
	}
}

// A FUNCTION GIVEN TO A GOROUTINE HOLDS WHAT IS SHARED (ADR 0267): a buffer, a pool, an atomic.Value and a count read outside a step are refused, and what a program does
// instead is accepted.
func TestAGoroutineHoldsWhatIsShared(t *testing.T) {
	const head = `use go
use go/fmt
use go/bytes
use go/bytes/Buffer
use go/sync
use go/sync/Map
use go/sync/Pool
use go/sync/WaitGroup
use go/sync/onceValueFn
use go/sync/atomic
use go/sync/atomic/Int64
use go/sync/atomic/Value
fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }
export fn main() {
    g = sync.newWaitGroup()
`
	for _, c := range []struct{ body, refused string }{
		{`b = bytes.NewBufferString(""); ignore(WaitGroup.Go(g, fn() { ignore(Buffer.WriteString(b, "x")) }))`, "bytes`.Buffer"},
		{`p = sync.newPool(); ignore(WaitGroup.Go(g, fn() { ignore(Pool.Put(p, 1)) }))`, "sync`.Pool"},
		{`v = atomic.newValue(); ignore(WaitGroup.Go(g, fn() { ignore(Value.Store(v, 1)) }))`, "atomic`.Value"},
		{`f = sync.OnceValue(fn() { 7 }); ignore(WaitGroup.Go(g, fn() { ignore(onceValueFn.call(f)) }))`, "onceValueFn"},
		{`var n := 0; ignore(WaitGroup.Go(g, fn() { ignore(hit(n)) })); ignore(WaitGroup.Wait(g)); fmt.Println(n)`, "n is read here"},
		{`var n := 0; ignore(WaitGroup.Go(g, fn() { ignore(hit(n)) })); ignore(WaitGroup.Wait(g)); fmt.Println(hit(n))`, ""},
		{`ignore(WaitGroup.Go(g, fn() { b = bytes.NewBufferString(""); ignore(Buffer.WriteString(b, "x")) }))`, ""},
		{`n = atomic.newInt64(); ignore(WaitGroup.Go(g, fn() { ignore(WaitGroup.Go(g, fn() { ignore(Int64.Add(n, 1)) })) }))`, ""},
	} {
		_, err := genOut(t, head+"    "+c.body+"\n}\n", "")
		switch {
		case c.refused == "" && err != nil:
			t.Errorf("%s\nrefused: %v", c.body, err)
		case c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)):
			t.Errorf("%s\nwant a refusal naming %q, got %v", c.body, c.refused, err)
		}
	}
}
