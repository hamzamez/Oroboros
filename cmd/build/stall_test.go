package build

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// WHAT THE HOST KEEPS AND CALLS LATER, a watch, a cleanup, a command's own end (golib-system-2026-12-23), and the programs that needed them.

// examples/os/stall.oro COPIES, AND STOPS WHERE NOTHING COMES.
func TestStallCopiesUntilNothingComes(t *testing.T) {
	t.Parallel()
	exe := builtFile(t, "../../examples/os/stall.oro")
	cmd := program(exe, "-t", "60s")
	text := strings.Repeat("line\n", 40000)
	cmd.Stdin = strings.NewReader(text)
	if out, err := cmd.Output(); err != nil || string(out) != text {
		t.Errorf("a whole input: %v, %d bytes of %d", err, len(out), len(text))
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	cmd = program(exe, "-t", "200ms")
	var out, errs bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = r, &out, &errs
	if _, err := w.WriteString("abc"); err != nil {
		t.Fatal(err)
	}
	var x *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &x) || x.ExitCode() != 124 || out.String() != "abc" || errs.String() != "stall: nothing for 200ms\n" {
		t.Errorf("a writer that stops: %v, %q and %q", err, out.String(), errs.String())
	}
}

// examples/os/include.oro PUTS EACH FILE WHERE IT IS NAMED, whatever the collector took of its memo.
func TestIncludePutsEachFileInItsPlace(t *testing.T) {
	t.Parallel()
	exe := builtFile(t, "../../examples/os/include.oro")
	dir := t.TempDir()
	var in, want strings.Builder
	for i := range 60 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprint("p", i)), bytes.Repeat([]byte{byte('a' + i%26)}, 100000), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 600 {
		k := i * 7 % 60
		fmt.Fprintf(&in, "%d\n@include p%d\n", i, k)
		fmt.Fprintf(&want, "%d\n%s", i, strings.Repeat(string(rune('a'+k%26)), 100000))
	}
	in.WriteString("@include nosuch\nend\n")
	want.WriteString("end\n")
	if err := os.WriteFile(filepath.Join(dir, "main"), []byte(in.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := program(exe, "main")
	cmd.Dir = dir
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	var x *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &x) || x.ExitCode() != 1 || !strings.HasPrefix(errs.String(), "include: main:1201: open nosuch") {
		t.Errorf("%v and %q, where one file is not there", err, errs.String())
	}
	if out.String() != want.String() {
		t.Errorf("not the files in their places: %d bytes, of %d", out.Len(), want.Len())
	}
}

// examples/json/jsoneq.oro: TWO TEXTS ARE THE SAME WHERE THEIR VALUES ARE.
func TestJsoneqComparesTheValues(t *testing.T) {
	t.Parallel()
	exe := builtFile(t, "../../examples/json/jsoneq.oro")
	dir := t.TempDir()
	for _, c := range []struct {
		a, b, out string
		status    int
	}{
		{`{"a":[1,2,{"b":null}],"c":"x"}`, ` {"c":"x", "a" : [1.0,2e0,{"b":null}]}`, "", 0},
		{`{"a":1,"a":2}`, `{"a":2}`, "", 0},
		{`[1,2]`, `[2,1]`, "a b differ\n", 1},
		{`{"a":1}`, `[{"a":1}]`, "a is an object, b an array\n", 1},
		{`null`, `"null"`, "a is null, b a string\n", 1},
		{`true`, `1`, "a is a Boolean, b a number\n", 1},
		{`[]`, `[1`, "", 2},
	} {
		for n, s := range map[string]string{"a": c.a, "b": c.b} {
			if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := program(exe, "a", "b")
		cmd.Dir = dir
		out, err := cmd.Output()
		status := 0
		var x *exec.ExitError
		if errors.As(err, &x) {
			status = x.ExitCode()
		}
		if status != c.status || string(out) != c.out {
			t.Errorf("%s and %s: %d and %q, want %d and %q", c.a, c.b, status, out, c.status, c.out)
		}
	}
}

// A TYPE SAYS OF ITSELF WHAT GO'S DOES, and nothing's is none.
func TestTypesAreGos(t *testing.T) {
	t.Parallel()
	var want strings.Builder
	for _, x := range []any{4, []byte{1, 2}, bytes.NewBufferString("a"), map[string]any{}, errors.New("x")} {
		y := reflect.TypeOf(x)
		fmt.Fprintln(&want, y.String(), y.Name(), y.PkgPath(), y.Kind().String(), y.Comparable(), y.Size())
		switch y.Kind() {
		case reflect.Map:
			fmt.Fprintln(&want, y.Key().String(), y.Elem().String())
		case reflect.Slice, reflect.Pointer:
			fmt.Fprintln(&want, y.Elem().String())
		}
		fmt.Fprintln(&want, y.AssignableTo(y), y.ConvertibleTo(y))
	}
	prints(t, typesSource, want.String())
}

// A WEAK POINTER EQUALS ANOTHER OF ITS REFERENCE, and answers it until the last holder is gone.
func TestAWeakPointerForgets(t *testing.T) {
	t.Parallel()
	prints(t, weakSource, "true false true\n44\n44\n0\n")
}

// WHAT IS KEPT RUNS ONCE, LATER, AND NOT WHERE IT WAS STOPPED: a cleanup and a finalizer add 7 and 4; a command's Cancel is called when its time is over, and Wait answers how the process
// ended; a timer and a context's function are stopped once. A handle is lent. A profile's table too small is refused whole.
func TestWhatIsKeptRunsOnce(t *testing.T) {
	t.Parallel()
	prints(t, runtimeSource, "cleaned 11\ntrue false\ntrue true true\ntrue true false true\ntraced true\n")
	prints(t, cancelSource, "killed 1 1 a WaitStatus\ntrue false\ntrue false\ncontrol 1\nhandle 2\n")
}

func builtFile(t *testing.T, path string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "p.exe")
	if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	return exe
}

// prints builds src and runs it in a folder of its own, for what it prints
func prints(t *testing.T, src, want string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := program(builtFile(t, path))
	cmd.Dir = t.TempDir()
	cmd.WaitDelay = 20 * time.Second
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != want {
		t.Errorf("%v, printed\n%swant\n%s", err, out, want)
	}
}

const typesSource = `use go
use go/bytes
use go/errors
use go/fmt
use go/reflect
use go/reflect/Kind
use go/reflect/Type
fn say(x) { case reflect.TypeOf(x) { 'none -> fmt.Println("nil"); 'some(t) -> {
    fmt.Println(Type.String(t), Type.Name(t), Type.PkgPath(t), Kind.String(Type.Kind(t)), Type.Comparable(t), Type.Size(t))
    k = Type.Kind(t) // asked after the print: a fact of a host's object ends at a call that may write it
    if k == reflect.MapKind { ignore(fmt.Println(Type.String(Type.Key(t)), Type.String(Type.Elem(t)))) } else if k == reflect.Slice || k == reflect.Pointer { ignore(fmt.Println(Type.String(Type.Elem(t)))) } else { () }
    ignore(fmt.Println(Type.AssignableTo(t, t), Type.ConvertibleTo(t, t))) } } }
export fn main() {
    say(4)
    say(go.bytes(array { 1, 2 }))
    say(bytes.NewBufferString("a"))
    say(go.make_fields())
    say(errors.New("x"))
}
`

const weakSource = `use go
use go/fmt
use go/sync
use go/sync/Map
use go/runtime
use go/weak
use go/structs
export fn main() {
    r = go.ref(go.bytestring)("abc" ++ decimal(len(fmt.Sprint("x"))) ++ "0123456789012345678901234567890123456789")
    q = go.ref(go.bytestring)("abc")
    w = weak.Make(go.bytestring)(r)
    fmt.Println(go.` + "`" + `==` + "`" + `(w, weak.Make(go.bytestring)(r)), go.` + "`" + `==` + "`" + `(w, weak.Make(go.bytestring)(q)), go.` + "`" + `==` + "`" + `(weak.Value(go.bytestring)(w), r))
    runtime.GC()
    fmt.Println(case go.at(go.bytestring)(weak.Value(go.bytestring)(w)) { 'some(s) -> len(s); 'none -> 0 })
    fmt.Println(case go.at(go.bytestring)(r) { 'some(s) -> len(s); 'none -> 0 })
    runtime.GC()
    runtime.GC()
    fmt.Println(case go.at(go.bytestring)(weak.Value(go.bytestring)(w)) { 'some(s) -> len(s); 'none -> 0 })
    ignore(structs.NewHostLayout())
}
`

const runtimeSource = `use go
use go/bytes
use go/bytes/Buffer
use go/fmt
use go/runtime
use go/runtime/Cleanup
use go/runtime/MemProfileRecord
use go/runtime/StackRecord
use go/runtime/Pinner
use go/runtime/debug
use go/os as gos
use go/os/File
use go/sync
use go/sync/WaitGroup
use go/sync/atomic
use go/sync/atomic/Int64
use go/time
use result
fn spin(x, want) { loop i = 0 { i >= 200 || Int64.Load(x) >= want -> (); else -> { runtime.GC(); ignore(time.Sleep(5 * time.Millisecond)); again(i + 1) } } }
export fn main() {
    ignore(runtime.SetMemProfileRate(1))
    x = atomic.NewInt64()
    b = bytes.NewBufferString("abc")
    ignore(runtime.AddCleanup(bytes.Buffer)(b, fn(n) { if n == 7 { ignore(Int64.Add(x, 7)) } else { () } }, 7))
    c = bytes.NewBufferString("abcd")
    runtime.SetFinalizer(c, fn() { ignore(Int64.Add(x, 4)) })
    ignore(runtime.KeepAlive(b))
    ignore(runtime.KeepAlive(c))
    spin(x, 11)
    fmt.Println("cleaned", Int64.Load(x))
    d = bytes.NewBufferString("abcd")
    ignore(Cleanup.Stop(runtime.AddCleanup(bytes.Buffer)(d, fn(v) { ignore(Int64.Add(x, 100)) }, 1)))
    ignore(runtime.KeepAlive(d))
    runtime.GC()
    var none := array { }
    (n, ok) = runtime.GoroutineProfile(none)
    fmt.Println(n > 0, ok)
    var some := array { runtime.NoStackRecord() : _ ∈ 0..99 }
    (m, fits) = runtime.GoroutineProfile(some)
    fmt.Println(m > 0, fits, len(StackRecord.Stack(some[0])) > 0)
    runtime.GC()
    runtime.GC()
    var mem := array { runtime.NoMemProfileRecord() : _ ∈ 0..999 }
    (k, all) = runtime.MemProfile(mem, true)
    fmt.Println(k > 0, all, MemProfileRecord.AllocBytes(mem[0]) > 0, MemProfileRecord.InUseBytes(mem[0]) >= 0)
    p = runtime.NewPinner()
    ignore(Pinner.Pin(p, d))
    ignore(Pinner.Unpin(p))
    g = sync.NewWaitGroup()
    size = atomic.NewInt64()
    case runtime.StartTrace() { result.'err(e) -> ignore(fmt.Println(e)); result.'ok(_) -> {
        ignore(WaitGroup.Go(g, fn() { loop i = 0 { else -> { t = runtime.ReadTrace(); if len(t) == 0 { () } else { ignore(Int64.Add(size, len(t))); again(0) } } } }))
        runtime.StopTrace()
        ignore(WaitGroup.Wait(g)) } }
    fmt.Println("traced", Int64.Load(size) > 100)
    case gos.Create("heap") { result.'err(e) -> ignore(fmt.Println(e)); result.'ok(f) -> { ignore(debug.WriteHeapDump(File.Fd(f))); ignore(File.Close(f)) } }
}
`

const cancelSource = `use go
use go/fmt
use go/context
use go/context/CancelFunc
use go/context/StopFunc
use go/os as gos
use go/os/File
use go/os/Process
use go/os/exec
use go/os/exec/Cmd
use go/os/exec/ExitError
use go/errors
use go/syscall
use go/syscall/RawConn
use go/sync/atomic
use go/sync/atomic/Int64
use go/time
use go/time/Timer
use result
export fn main() {
    av = gos.Args()
    if len(av) != 1 { ignore(time.Sleep(20 * time.Second)); gos.Exit(7); () } else {
    (ctx, cancel) = context.WithTimeout(context.Background(), 200 * time.Millisecond)
    n = atomic.NewInt64()
    c = exec.CommandContext(ctx, av[0], array { "child" }...)
    ignore(Cmd.SetCancel(c, fn() { ignore(Int64.Add(n, 1)); 'none }))
    ignore(Cmd.SetWaitDelay(c, 200 * time.Millisecond))
    case Cmd.Run(c) { result.'ok(_) -> fmt.Println("ended"); result.'err(e) -> case errors.AsType(exec.ExitError)(e) {
        'some(x) -> fmt.Println("killed", ExitError.ExitCode(x), Int64.Load(n), case go.as(go.Value, syscall.WaitStatus)(ExitError.Sys(x)) { 'some(_) -> "a WaitStatus"; 'none -> "?" })
        'none -> fmt.Println("other", e) } }
    CancelFunc.call(cancel)
    t = time.AfterFunc(20 * time.Second, fn() { ignore(Int64.Add(n, 100)) })
    fmt.Println(Timer.Stop(t), Timer.Stop(t))
    s = context.AfterFunc(context.Background(), fn() { ignore(Int64.Add(n, 100)) })
    fmt.Println(StopFunc.call(s), StopFunc.call(s))
    var seen := 0
    case File.SyscallConn(gos.Stdout()) {
        result.'ok(r) -> case RawConn.Control(r, fn(fd) { if go.of_uintptr(fd) > 0 { seen := 1 } else { () } }) { result.'ok(_) -> fmt.Println("control", seen); result.'err(e) -> fmt.Println(e) }
        result.'err(e) -> fmt.Println(e) }
    case gos.FindProcess(gos.Getpid()) {
        result.'ok(p) -> case Process.WithHandle(p, fn(h) { if go.of_uintptr(h) > 0 { seen := 2 } else { () } }) { result.'ok(_) -> fmt.Println("handle", seen); result.'err(e) -> fmt.Println(e) }
        result.'err(e) -> fmt.Println(e) }
    ()
}
}
`
