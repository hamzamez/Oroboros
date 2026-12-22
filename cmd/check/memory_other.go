//go:build !windows

package main

import (
	"errors"
	"os"
)

// The memory budget is built for Windows; elsewhere the check runs as before.
func systemMemory() (total, avail uint64, ok bool) { return 0, 0, false }

func limitSelf(cap uint64, lowPriority bool) error {
	return errors.New("a memory cap is built for Windows")
}

func jobMemory() uint64 { return 0 }

func jobProcesses() map[string]holder { return nil }

func peakMemory() uint64 { return 0 }

func stopTree(p *os.Process) { _ = p.Kill() }

// freeReserve frees nothing: there is no cap to keep room under.
func freeReserve() {}
