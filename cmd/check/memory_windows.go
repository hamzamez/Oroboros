//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var (
	terminateJobObject        = kernel32.NewProc("TerminateJobObject")
	ntResumeProcess           = syscall.NewLazyDLL("ntdll.dll").NewProc("NtResumeProcess")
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
	return m.totalPhys, availableOf(m.totalPhys, m.availPhys, m.availPage), true
}

// commitLimit is the most the machine's processes can have committed together, the memory and the page file.
func commitLimit() uint64 {
	var m memoryStatus
	m.length = uint32(unsafe.Sizeof(m))
	if r, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0
	}
	return m.totalPage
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

// capJob is a new job whose processes end with it and whose committed memory is at most budget and a margin.
//
// THE CAP IS ABOVE THE BUDGET, so that the budget is seen passed before a process is refused memory: a runtime asks for megabytes at a time, and is
// refused with the peak short of the cap by as many.
func capJob(budget uint64, lowPriority bool) (uintptr, error) {
	h, _, e := createJobObject.Call(0, 0)
	if h == 0 {
		return 0, fmt.Errorf("CreateJobObject: %v", e)
	}
	l := jobLimits{flags: limitJobMemory | limitKillOnClose, jobMemory: uintptr(budget + capMargin)}
	if lowPriority {
		l.flags |= limitPriority
		l.priorityClass = belowNormal
	}
	if r, _, e := setInformationJobObject.Call(h, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l)); r == 0 {
		return 0, fmt.Errorf("SetInformationJobObject: %v", e)
	}
	return h, nil
}

const capMargin = 256 << 20

// newJob is a job within this process's own, of no limit but that its processes end with it.
func newJob() (uintptr, error) {
	h, _, e := createJobObject.Call(0, 0)
	if h == 0 {
		return 0, fmt.Errorf("CreateJobObject: %v", e)
	}
	l := jobLimits{flags: limitKillOnClose}
	if r, _, e := setInformationJobObject.Call(h, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l)); r == 0 {
		closeJob(h)
		return 0, fmt.Errorf("SetInformationJobObject: %v", e)
	}
	return h, nil
}

// raiseCap lets the job's processes commit budget and the margin, and says whether it may.
func raiseCap(job uintptr, budget uint64) bool {
	var l jobLimits
	if r, _, _ := queryInformationJobObject.Call(job, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l), 0); r == 0 {
		return false
	}
	l.jobMemory = uintptr(budget + capMargin)
	r, _, _ := setInformationJobObject.Call(job, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l))
	return r != 0
}

// capOf is the budget the job's processes have now, 0 where nothing tells.
func capOf(job uintptr) uint64 {
	var l jobLimits
	if r, _, _ := queryInformationJobObject.Call(job, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l), 0); r == 0 || uint64(l.jobMemory) < capMargin {
		return 0
	}
	return uint64(l.jobMemory) - capMargin
}

// startIn starts cmd in the job: suspended, so that nothing of it runs or is started outside.
func startIn(job uintptr, cmd *exec.Cmd) error {
	const createSuspended, allAccess = 0x4, 0x1FFFFF
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createSuspended}
	if err := cmd.Start(); err != nil {
		return err
	}
	fail := func(what string, e error) error {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("%s: %v", what, e)
	}
	h, err := syscall.OpenProcess(allAccess, false, uint32(cmd.Process.Pid))
	if err != nil {
		return fail("OpenProcess", err)
	}
	defer syscall.CloseHandle(h)
	if r, _, e := assignProcessToJobObject.Call(job, uintptr(h)); r == 0 {
		return fail("AssignProcessToJobObject", e)
	}
	if r, _, _ := ntResumeProcess.Call(uintptr(h)); r != 0 {
		return fail("NtResumeProcess", fmt.Errorf("status %#x", r))
	}
	return nil
}

// endJob ends every process of the job.
func endJob(job uintptr) { terminateJobObject.Call(job, 1) }

// closeJob gives the job's handle back, and ends what is left in it.
func closeJob(job uintptr) { syscall.CloseHandle(syscall.Handle(job)) }

// EACH QUESTION IS OF A JOB, 0 the one this process is in.

// jobMemory is what the job's processes have committed now
// (JOBOBJECT_MEMORY_USAGE_INFORMATION).
func jobMemory(job uintptr) uint64 {
	var u struct{ now, peak uint64 }
	const jobMemoryUsage = 28
	if r, _, _ := queryInformationJobObject.Call(job, jobMemoryUsage, uintptr(unsafe.Pointer(&u)), unsafe.Sizeof(u), 0); r == 0 {
		return 0
	}
	return u.now
}

// jobTime is the processors' time of all the job's processes, those that have ended too (JOBOBJECT_BASIC_ACCOUNTING_INFORMATION).
func jobTime(job uintptr) time.Duration {
	const basicAccounting = 1
	var a struct {
		user, kernel, periodUser, periodKernel int64
		faults, processes, active, terminated  uint32
	}
	if r, _, _ := queryInformationJobObject.Call(job, basicAccounting, uintptr(unsafe.Pointer(&a)), unsafe.Sizeof(a), 0); r == 0 {
		return 0
	}
	return time.Duration(a.user+a.kernel) * 100
}

// jobProcesses is what each program running in the job has committed, by its
// name: how many processes, and their bytes.
func jobProcesses(job uintptr) map[string]holder {
	const processIDList = 3
	var l struct {
		assigned, listed uint32
		ids              [2048]uintptr
	}
	if r, _, _ := queryInformationJobObject.Call(job, processIDList, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l), 0); r == 0 {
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
func peakMemory(job uintptr) uint64 {
	var l jobLimits
	if r, _, _ := queryInformationJobObject.Call(job, jobExtendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l), 0); r == 0 {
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
