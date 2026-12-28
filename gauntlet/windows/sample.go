//go:build ignore

// A sampling profiler for a windows program of ours, unelevated: it starts the program, and some thousand times a second suspends its
// main thread, reads its instruction pointer and lets it go on. The share of each function is printed, and of the hottest 64 bytes.
//
//	go run ./cmd/build -target=windows -keep -o p.exe p.oro     # says where the source is kept, DIR
//	go run gauntlet/windows/sample.go DIR/main.ll               # compiles it with a map at a fixed address, runs it, prints the shares
//
// What follows `--` is given to the program: `… DIR/main.ll -- 1000 7860`.
//
// The module is compiled as cmd/build compiles it and linked at a fixed address, so the code is the program's but for where it stands
// (rowasm-2026-12-19: two builds of one machine code ran 9% apart by that). Its output is discarded.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var (
	k32      = syscall.NewLazyDLL("kernel32.dll")
	snapshot = k32.NewProc("CreateToolhelp32Snapshot")
	first    = k32.NewProc("Thread32First")
	next     = k32.NewProc("Thread32Next")
	open     = k32.NewProc("OpenThread")
	suspend  = k32.NewProc("SuspendThread")
	resume   = k32.NewProc("ResumeThread")
	context  = k32.NewProc("GetThreadContext")
)

type entry struct{ size, usage, thread, process, base, delta, flags uint32 }

func must(err error, what string, out []byte) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n%s", what, err, out)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run gauntlet/windows/sample.go DIR/main.ll [library.lib ...] [-- the program's arguments]")
		os.Exit(2)
	}
	runtime.LockOSThread()
	var given []string // the program's own arguments
	if i := slices.Index(os.Args, "--"); i > 0 {
		os.Args, given = os.Args[:i], os.Args[i+1:]
	}
	ll := os.Args[1]
	dir := filepath.Dir(ll)
	bin := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin")
	obj, exe, mp := filepath.Join(dir, "sample.obj"), filepath.Join(dir, "sample.exe"), filepath.Join(dir, "sample.map")
	b, err := exec.Command(filepath.Join(bin, "clang"), "--target=x86_64-pc-windows-msvc", "-O2", "-Wno-override-module", "-c", "-o", obj, ll).CombinedOutput()
	must(err, "clang", b)
	libs, _ := filepath.Glob(filepath.Join(dir, "*.lib"))
	args := append([]string{"-nologo", "-subsystem:console", "-entry:main", "-dynamicbase:no", "-fixed", "-map:" + mp, "-out:" + exe, obj}, libs...)
	b, err = exec.Command(filepath.Join(bin, "lld-link"), append(args, os.Args[2:]...)...).CombinedOutput()
	must(err, "lld-link", b)

	type symbol struct {
		at   uint64
		name string
	}
	var syms []symbol
	text, err := os.ReadFile(mp)
	must(err, "the map", nil)
	for _, m := range regexp.MustCompile(`(?m)^ [0-9a-f]{4}:[0-9a-f]{8}\s+(.+?)\s+([0-9a-f]{16})\b`).FindAllStringSubmatch(string(text), -1) {
		at, _ := strconv.ParseUint(m[2], 16, 64)
		syms = append(syms, symbol{at, m[1]})
	}
	sort.Slice(syms, func(i, j int) bool { return syms[i].at < syms[j].at })

	cmd := exec.Command(exe, given...)
	cmd.Stdout = io.Discard
	must(cmd.Start(), "the program", nil)
	var thread uintptr
	snap, _, _ := snapshot.Call(4, 0)
	e := entry{size: uint32(unsafe.Sizeof(entry{}))}
	for ok, _, _ := first.Call(snap, uintptr(unsafe.Pointer(&e))); ok != 0; ok, _, _ = next.Call(snap, uintptr(unsafe.Pointer(&e))) {
		if int(e.process) == cmd.Process.Pid {
			thread, _, _ = open.Call(0x4a, 0, uintptr(e.thread)) // suspend, resume, read its context and what it is
			break
		}
	}
	if thread == 0 {
		fmt.Fprintln(os.Stderr, "the program ended before its thread was found")
		os.Exit(1)
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	raw := make([]byte, 1232+16)
	ctx := unsafe.Pointer((uintptr(unsafe.Pointer(&raw[0])) + 15) &^ 15)
	fn, line, n := map[string]int{}, map[uint64]int{}, 0
	for running := true; running; {
		select {
		case <-done:
			running = false
			continue
		default:
		}
		if r, _, _ := suspend.Call(thread); int32(r) < 0 {
			break
		}
		*(*uint32)(unsafe.Add(ctx, 0x30)) = 0x100001 // CONTEXT_AMD64 | CONTEXT_CONTROL
		ok, _, _ := context.Call(thread, uintptr(ctx))
		rip := *(*uint64)(unsafe.Add(ctx, 0xf8))
		resume.Call(thread)
		if ok != 0 {
			n++
			name := "outside the program (the system)"
			if i := sort.Search(len(syms), func(i int) bool { return syms[i].at > rip }) - 1; i >= 0 && rip < syms[len(syms)-1].at+1<<20 {
				name = syms[i].name
				line[rip&^63]++
			}
			fn[name]++
		}
		for t := time.Now(); time.Since(t) < 300*time.Microsecond; { // the clock's tick is coarser than a sample's wait
		}
	}
	runtime.KeepAlive(raw)
	if n == 0 {
		fmt.Fprintln(os.Stderr, "no sample was taken")
		os.Exit(1)
	}
	fmt.Printf("%d samples\n", n)
	names := make([]string, 0, len(fn))
	for k := range fn {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool { return fn[names[i]] > fn[names[j]] })
	for _, k := range names[:min(len(names), 20)] {
		fmt.Printf("  %5.1f%%  %s\n", 100*float64(fn[k])/float64(n), k)
	}
	at := make([]uint64, 0, len(line))
	for k := range line {
		at = append(at, k)
	}
	sort.Slice(at, func(i, j int) bool { return line[at[i]] > line[at[j]] })
	fmt.Println("the hottest 64 bytes")
	for _, k := range at[:min(len(at), 16)] {
		i := sort.Search(len(syms), func(i int) bool { return syms[i].at > k+63 }) - 1
		fmt.Printf("  %5.1f%%  %x  %s + %d\n", 100*float64(line[k])/float64(n), k, syms[i].name, int64(k)-int64(syms[i].at))
	}
}
