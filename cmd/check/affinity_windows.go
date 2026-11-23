//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	getSystemCpuSetInfo    = kernel32.NewProc("GetSystemCpuSetInformation")
	setProcessAffinityMask = kernel32.NewProc("SetProcessAffinityMask")
	getProcessAffinityMask = kernel32.NewProc("GetProcessAffinityMask")
)

// systemCPUSets reads SYSTEM_CPU_SET_INFORMATION: Size and Type, then Id, then
// Group (a WORD at 12), LogicalProcessorIndex at 14 and EfficiencyClass at 18.
func systemCPUSets() []cpuSet {
	if getSystemCpuSetInfo.Find() != nil {
		return nil
	}
	self, err := syscall.GetCurrentProcess()
	if err != nil {
		return nil
	}
	var n uint32
	getSystemCpuSetInfo.Call(0, 0, uintptr(unsafe.Pointer(&n)), uintptr(self), 0)
	if n == 0 {
		return nil
	}
	buf := make([]byte, n)
	if r, _, _ := getSystemCpuSetInfo.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(n),
		uintptr(unsafe.Pointer(&n)), uintptr(self), 0); r == 0 {
		return nil
	}
	var out []cpuSet
	for o := uint32(0); o+19 <= n; {
		size := uint32(buf[o])
		if size == 0 {
			break
		}
		out = append(out, cpuSet{
			group:   int(buf[o+12]) | int(buf[o+13])<<8,
			logical: int(buf[o+14]),
			class:   int(buf[o+18]),
		})
		o += size
	}
	return out
}

const (
	processSetInformation   = 0x0200
	processQueryInformation = 0x0400
)

// pinProcess restricts a running process, and the threads it starts, to one
// logical processor. Only the child is touched: nothing this process or another
// step starts inherits the mask.
func pinProcess(pid, cpu int) error {
	h, err := syscall.OpenProcess(processSetInformation|processQueryInformation, false, uint32(pid))
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	if r, _, e := setProcessAffinityMask.Call(uintptr(h), uintptr(1)<<uint(cpu)); r == 0 {
		return fmt.Errorf("SetProcessAffinityMask: %v", e)
	}
	return nil
}

// processAffinity is a process's affinity mask.
func processAffinity(pid int) (uint64, error) {
	h, err := syscall.OpenProcess(processQueryInformation, false, uint32(pid))
	if err != nil {
		return 0, err
	}
	defer syscall.CloseHandle(h)
	var mask, system uintptr
	if r, _, e := getProcessAffinityMask.Call(uintptr(h), uintptr(unsafe.Pointer(&mask)), uintptr(unsafe.Pointer(&system))); r == 0 {
		return 0, fmt.Errorf("GetProcessAffinityMask: %v", e)
	}
	return uint64(mask), nil
}
