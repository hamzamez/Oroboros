//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"
)

var (
	virtualAlloc              = kernel32.NewProc("VirtualAlloc")
	virtualFree               = kernel32.NewProc("VirtualFree")
	globalMemoryStatusEx      = kernel32.NewProc("GlobalMemoryStatusEx")
	createJobObject           = kernel32.NewProc("CreateJobObjectW")
	setInformationJobObject   = kernel32.NewProc("SetInformationJobObject")
	queryInformationJobObject = kernel32.NewProc("QueryInformationJobObject")
	assignProcessToJobObject  = kernel32.NewProc("AssignProcessToJobObject")
	getProcessMemoryInfo      = kernel32.NewProc("K32GetProcessMemoryInfo")
	queryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")
)

// memoryStatus is MEMORYSTATUSEX.
type memoryStatus struct {
	length, load                                  uint32
	totalPhys, availPhys                          uint64
	totalPage, availPage, totalVirt, availVirt, x uint64
}

func systemMemory() (total, avail uint64, ok bool) {
	var m memoryStatus
	m.length = uint32(unsafe.Sizeof(m))
	if r, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0, 0, false
	}
	return m.totalPhys, m.availPhys, true
}

// jobLimits is JOBOBJECT_EXTENDED_LIMIT_INFORMATION.
type jobLimits struct {
	perProcessTime, perJobTime int64
	flags                      uint32
	minWS, maxWS               uintptr
	activeProcesses            uint32
	affinity                   uintptr
	priorityClass, scheduling  uint32
	io                         [6]uint64
	processMemory, jobMemory   uintptr
	peakProcess, peakJob       uintptr
}

const (
	jobExtendedLimits = 9
	limitPriority     = 0x20
	limitJobMemory    = 0x200
	limitKillOnClose  = 0x2000
	belowNormal       = 0x4000
)

// theJob is the check's job, open until the process ends, which ends the job.
var theJob uintptr

// limitSelf puts this process in a new job whose processes end with it and whose committed memory is at most budget and a margin.
//
// THE CAP IS ABOVE THE BUDGET, so that the watch sees the budget passed before a process is refused memory, this one among them. At one number a refusal could come and not be seen: a runtime asks for some megabytes at a time, and is refused them with the peak short of the cap by as many.
func limitSelf(budget uint64, lowPriority bool) error {
	h, _, e := createJobObject.Call(0, 0)
	if h == 0 {
		return fmt.Errorf("CreateJobObject: %v", e)
	}
	l := jobLimits{flags: limitJobMemory | limitKillOnClose, jobMemory: uintptr(budget + capMargin)}
	if lowPriority {
		l.flags |= limitPriority
		l.priorityClass = belowNormal
	}
	if r, _, e := setInformationJobObject.Call(h, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l)); r == 0 {
		return fmt.Errorf("SetInformationJobObject: %v", e)
	}
	self, err := syscall.GetCurrentProcess()
	if err != nil {
		return err
	}
	if r, _, e := assignProcessToJobObject.Call(h, uintptr(self)); r == 0 {
		return fmt.Errorf("AssignProcessToJobObject: %v", e)
	}
	theJob = h
	reserve, _, _ = virtualAlloc.Call(0, reserveSize, memCommit|memReserve, pageReadWrite)
	return nil
}

// THE CHECK KEEPS ROOM TO END IN. Its job's cap is its own too, and at the cap Go's runtime is refused 8 KB for a goroutine's stack, says "out of memory" and may hang there, the verdict unsaid (bigcompile-2026-12-22): the watch that would end it could not begin.
// The room is committed outside Go's heap, whose garbage the runtime gives back to the system in its own time, and the watch frees it before anything else where the cap was reached.
var reserve uintptr

const (
	reserveSize   = 32 << 20
	capMargin     = 256 << 20
	memCommit     = 0x1000
	memReserve    = 0x2000
	memRelease    = 0x8000
	pageReadWrite = 4
)

// freeReserve gives the room back, once.
func freeReserve() {
	if reserve != 0 {
		virtualFree.Call(reserve, 0, memRelease)
		reserve = 0
	}
}

// jobMemory is what the job's processes have committed now
// (JOBOBJECT_MEMORY_USAGE_INFORMATION).
func jobMemory() uint64 {
	var u struct{ now, peak uint64 }
	const jobMemoryUsage = 28
	if r, _, _ := queryInformationJobObject.Call(theJob, jobMemoryUsage, uintptr(unsafe.Pointer(&u)), unsafe.Sizeof(u), 0); r == 0 {
		return 0
	}
	return u.now
}

// jobProcesses is what each program running in the job has committed, by its
// name: how many processes, and their bytes.
func jobProcesses() map[string]holder {
	const processIDList = 3
	var l struct {
		assigned, listed uint32
		ids              [2048]uintptr
	}
	if r, _, _ := queryInformationJobObject.Call(theJob, processIDList, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l), 0); r == 0 {
		return nil
	}
	out := map[string]holder{}
	for _, id := range l.ids[:min(int(l.listed), len(l.ids))] {
		h, err := syscall.OpenProcess(processQueryInformation, false, uint32(id))
		if err != nil {
			continue
		}
		// PROCESS_MEMORY_COUNTERS_EX
		var m struct {
			cb, faults uint32
			counters   [8]uintptr
			private    uintptr
		}
		m.cb = uint32(unsafe.Sizeof(m))
		var name [512]uint16
		n := uint32(len(name))
		getProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&m)), unsafe.Sizeof(m))
		queryFullProcessImageName.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&n)))
		syscall.CloseHandle(h)
		base := filepath.Base(syscall.UTF16ToString(name[:]))
		x := out[base]
		out[base] = holder{x.n + 1, x.bytes + uint64(m.private)}
	}
	return out
}

// peakMemory is the most the job's processes have committed at one time.
func peakMemory() uint64 {
	if theJob == 0 {
		return 0
	}
	var l jobLimits
	if r, _, _ := queryInformationJobObject.Call(theJob, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l), 0); r == 0 {
		return 0
	}
	return uint64(l.peakJob)
}

// stopTree ends a process and all it started.
func stopTree(p *os.Process) {
	if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run(); err != nil {
		_ = p.Kill()
	}
}
