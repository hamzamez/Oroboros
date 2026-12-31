//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"time"
)

// The memory budget is built for Windows; elsewhere the check runs as before.
func systemMemory() (total, avail uint64, ok bool) { return 0, 0, false }

func capJob(budget uint64, lowPriority bool) (uintptr, error) {
	return 0, errors.New("a memory cap is built for Windows")
}

func newJob() (uintptr, error) { return 0, errors.New("a job is Windows'") }

func startIn(job uintptr, cmd *exec.Cmd) error { return cmd.Start() }

func endJob(job uintptr) {}

func closeJob(job uintptr) {}

func jobMemory(job uintptr) uint64 { return 0 }

func jobProcesses(job uintptr) map[string]holder { return nil }

func jobTime(job uintptr) time.Duration { return 0 }

func peakMemory(job uintptr) uint64 { return 0 }

func commitLimit() uint64 { return 0 }

func stopTree(p *os.Process) { _ = p.Kill() }

func raiseCap(job uintptr, budget uint64) bool { return false }

func capOf(job uintptr) uint64 { return 0 }
