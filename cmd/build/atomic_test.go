package build

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// GO'S ATOMICS AND LOCKS ANSWER WHAT GO SAYS (targets/go/sync.oro, sync/atomic.oro; golib-net-2026-12-22). A program of one goroutine needs none of
// them, so this is a check of the declarations and no example: which side of the step And, Or, Swap and Add answer, an Add that wraps, a
// Mutex's one bit, a Once's one time, and a Value and a Pool that hold nothing. The reference is the same calls in Go.
func TestAtomicsAnswerTheirSideOfTheStep(t *testing.T) {
	t.Parallel()
	src := `use go
use go/fmt
use go/sync
use go/sync/Map
use go/sync/Mutex
use go/sync/Once
use go/sync/Pool
use go/sync/RWMutex
use go/sync/WaitGroup
use go/sync/atomic
use go/sync/atomic/Bool as ab
use go/sync/atomic/Int32 as a32
use go/sync/atomic/Uint64 as u64
use go/sync/atomic/Value as av

fn number(v) { case go.as(go.Value, Int)(v) { 'some(n) -> n; 'none -> -1 } }

export fn main() {
    x = atomic.newInt32()
    a32.Store(x, 2147483647)
    fmt.Println(a32.Add(x, 1), a32.Load(x))
    fmt.Println(a32.Swap(x, 12), a32.And(x, 10), a32.Or(x, 1), a32.Load(x))
    fmt.Println(a32.CompareAndSwap(x, 8, 5), a32.CompareAndSwap(x, 9, 5), a32.Load(x))
    y = atomic.newUint64()
    fmt.Println(u64.Add(y, 18446744073709551615), u64.Add(y, 2))
    b = atomic.newBool()
    fmt.Println(ab.Swap(b, true), ab.CompareAndSwap(b, false, true), ab.Load(b))
    v = atomic.newValue()
    fmt.Println(number(av.Load(v)))
    av.Store(v, 7)
    fmt.Println(number(av.Swap(v, 8)), number(av.Load(v)), av.CompareAndSwap(v, 7, 9))

    m = sync.newMutex()
    fmt.Println(Mutex.TryLock(m), Mutex.TryLock(m))
    Mutex.Unlock(m)
    fmt.Println(Mutex.TryLock(m))
    r = sync.newRWMutex()
    fmt.Println(RWMutex.TryRLock(r), RWMutex.TryRLock(r), RWMutex.TryLock(r))
    g = sync.newWaitGroup()
    WaitGroup.Add(g, 2)
    WaitGroup.Done(g)
    WaitGroup.Done(g)
    WaitGroup.Wait(g)
    o = sync.newOnce()
    var n := 0
    Once.Do(o, fn() { n := 1; () })
    Once.Do(o, fn() { n := 2; () })
    p = sync.newPool()
    fmt.Println(n, number(Pool.Get(p)))

    k = sync.newMap()
    Map.Store(k, "a", 1)
    case Map.Swap(k, "a", 2) { 'some(w) -> fmt.Println(number(w)); 'none -> fmt.Println("none") }
    case Map.Swap(k, "b", 5) { 'some(w) -> fmt.Println(number(w)); 'none -> fmt.Println("none") }
    var sum := 0
    Map.Range(k, fn(key, w) { if sum < 100 { i = number(w); if i >= 0 && i < 100 { sum := sum + i } }; true })
    fmt.Println(sum, Map.CompareAndDelete(k, "a", 3), Map.CompareAndDelete(k, "a", 2))
    case Map.LoadAndDelete(k, "a") { 'some(w) -> fmt.Println("there"); 'none -> fmt.Println("gone") }
}
`
	dir := t.TempDir()
	path, exe := filepath.Join(dir, "atomics.oro"), filepath.Join(dir, "atomics.exe")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	var want strings.Builder
	say := func(a ...any) { fmt.Fprintln(&want, a...) }
	var x atomic.Int32
	x.Store(math.MaxInt32)
	say(x.Add(1), x.Load())
	say(x.Swap(12), x.And(10), x.Or(1), x.Load())
	say(x.CompareAndSwap(8, 5), x.CompareAndSwap(9, 5), x.Load())
	var y atomic.Uint64
	say(y.Add(math.MaxUint64), y.Add(2))
	var b atomic.Bool
	say(b.Swap(true), b.CompareAndSwap(false, true), b.Load())
	say(-1) // a Value that holds nothing
	say(7, 8, false)
	say(true, false)       // a locked mutex is not locked again
	say(true)              // unlocked, it is
	say(true, true, false) // two readers, and no writer beside them
	say(1, -1)             // the first Do alone; an empty Pool
	say(1)
	say("none")
	say(7, false, true)
	say("gone")
	if got := output(t, exe, ""); got != want.String() {
		t.Errorf("printed\n%swant\n%s", got, want.String())
	}
}
