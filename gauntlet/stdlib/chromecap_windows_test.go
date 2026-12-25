package stdlib

import (
	"os/exec"
	"syscall"
	"unsafe"
)

// startCapped starts cmd in a job of its own: it and all it starts hold at most limit bytes, and end when the function answered is called. What asks for more is refused it, as on a machine that has no more: one call of
// createImageData(1, 2^31-1) took 12 GB for two seconds, and the check that ran it ended itself (2026-12-25).
func startCapped(cmd *exec.Cmd, limit uint64) (func(), error) {
	k := syscall.NewLazyDLL("kernel32.dll")
	job, _, e := k.NewProc("CreateJobObjectW").Call(0, 0)
	if job == 0 {
		return nil, e
	}
	var l struct { // JOBOBJECT_EXTENDED_LIMIT_INFORMATION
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
	l.flags, l.jobMemory = 0x200|0x2000, uintptr(limit) // JOB_MEMORY, KILL_ON_JOB_CLOSE
	done := func() { syscall.CloseHandle(syscall.Handle(job)) }
	if r, _, e := k.NewProc("SetInformationJobObject").Call(job, 9, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l)); r == 0 {
		done()
		return nil, e
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x4} // suspended until it is in the job, so that nothing it starts is outside
	if err := cmd.Start(); err != nil {
		done()
		return nil, err
	}
	h, err := syscall.OpenProcess(0x1FFFFF, false, uint32(cmd.Process.Pid))
	if err == nil {
		defer syscall.CloseHandle(h)
		if r, _, e := k.NewProc("AssignProcessToJobObject").Call(job, uintptr(h)); r == 0 {
			err = e
		} else {
			syscall.NewLazyDLL("ntdll.dll").NewProc("NtResumeProcess").Call(uintptr(h))
		}
	}
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		done()
		return nil, err
	}
	return done, nil
}
