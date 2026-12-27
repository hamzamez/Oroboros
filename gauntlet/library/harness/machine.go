//go:build windows

package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// ONE P-CORE, as cmd/check pins what it times (cmd/check/affinity.go; another module, so it is said again here): on this hybrid laptop the
// same code takes 1.6 to 2 times as long on an E-core. The harness pins itself and what it starts inherits that, so a form is on its core
// from its first instruction and a Go form sees one processor, its collector's work on the same core and counted.

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	cpuSetInfo       = kernel32.NewProc("GetSystemCpuSetInformation")
	setAffinity      = kernel32.NewProc("SetProcessAffinityMask")
	processCycles    = kernel32.NewProc("QueryProcessCycleTime")
	queryInformation = uint32(0x1000) // PROCESS_QUERY_LIMITED_INFORMATION
)

// pin puts this process on the last logical processor of the fastest class, away from the first, where interrupts land.
func pin() (int, error) {
	self, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, err
	}
	var n uint32
	cpuSetInfo.Call(0, 0, uintptr(unsafe.Pointer(&n)), uintptr(self), 0)
	if n == 0 {
		return 0, fmt.Errorf("the system lists no processor")
	}
	buf := make([]byte, n)
	if r, _, e := cpuSetInfo.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&n)), uintptr(self), 0); r == 0 {
		return 0, fmt.Errorf("GetSystemCpuSetInformation: %v", e)
	}
	// SYSTEM_CPU_SET_INFORMATION: Size, Type, Id, then Group at 12, LogicalProcessorIndex at 14, EfficiencyClass at 18
	best, class := -1, -1
	for o := 0; o+19 <= int(n) && buf[o] != 0; o += int(buf[o]) {
		group, logical, c := int(buf[o+12])|int(buf[o+13])<<8, int(buf[o+14]), int(buf[o+18])
		if group == 0 && logical < 64 && (c > class || c == class && logical > best) {
			best, class = logical, c
		}
	}
	if best < 0 {
		return 0, fmt.Errorf("the system lists no processor")
	}
	if r, _, e := setAffinity.Call(uintptr(self), uintptr(1)<<uint(best)); r == 0 {
		return 0, fmt.Errorf("SetProcessAffinityMask: %v", e)
	}
	return best, nil
}

// THE CLOCK is the cycles the system charges to a process, counted at each switch, so what another program takes of the core is not in it. A
// process's CPU time is no better than a sixty-fourth of a second.

type handle syscall.Handle

func opened(pid int) (handle, error) {
	h, err := syscall.OpenProcess(queryInformation, false, uint32(pid))
	return handle(h), err
}
func (h handle) close() { syscall.CloseHandle(syscall.Handle(h)) }
func (h handle) cycles() (uint64, error) {
	var c uint64
	if r, _, e := processCycles.Call(uintptr(h), uintptr(unsafe.Pointer(&c))); r == 0 {
		return 0, fmt.Errorf("QueryProcessCycleTime: %v", e)
	}
	return c, nil
}

// cyclesPerMs is how many of those cycles a millisecond has: this process's own while it does nothing but look at the time, the most of ten.
func cyclesPerMs() float64 {
	self, _ := syscall.GetCurrentProcess()
	most := 0.0
	for range 10 {
		a, _ := handle(self).cycles()
		at := time.Now()
		for time.Since(at) < 50*time.Millisecond {
		}
		took := time.Since(at)
		b, _ := handle(self).cycles()
		most = max(most, float64(b-a)/(float64(took)/float64(time.Millisecond)))
	}
	return most
}

// THE MACHINE IS QUIET where cmd/check's calibration takes what it is recorded to take (cmd/check/quiet.go, gauntlet/check/calibration.txt).
const calibrating = "ORO_LIBRARY_CALIBRATE"

// calibration is that workload: xorshift64, 2^29 times, printed so that it is not left out.
func calibration() {
	x := uint64(88172645463325252)
	for i := 0; i < 1<<29; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	fmt.Println(x)
}

func calibrate(perMs float64) (float64, error) {
	self, err := os.Executable()
	if err != nil {
		return 0, err
	}
	best := math.Inf(1)
	for range 3 {
		c := exec.Command(self)
		c.Env = append(os.Environ(), calibrating+"=1")
		if err := c.Start(); err != nil {
			return 0, err
		}
		h, err := opened(c.Process.Pid)
		if err != nil {
			return 0, err
		}
		err = c.Wait()
		cycles, e := h.cycles()
		h.close()
		if err != nil || e != nil {
			return 0, fmt.Errorf("the calibration: %v, %v", err, e)
		}
		best = min(best, float64(cycles)/perMs)
	}
	return best, nil
}

func readReference(root string) (float64, error) {
	file := filepath.Join(root, "gauntlet", "check", "calibration.txt")
	b, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if ms, err := strconv.ParseFloat(strings.TrimSpace(line), 64); err == nil && ms > 0 {
			return ms, nil
		}
	}
	return 0, fmt.Errorf("%s has no number", file)
}

func geometric(t []float64) float64 {
	s := 0.0
	for _, x := range t {
		s += math.Log(x)
	}
	return math.Exp(s / float64(len(t)))
}
