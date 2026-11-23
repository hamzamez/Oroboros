//go:build !windows

package main

import "errors"

// A pair is unpinned where the check has no way to pin it, and then takes all of
// its rounds.
func systemCPUSets() []cpuSet { return nil }

func pinProcess(pid, cpu int) error { return errors.New("pinning is built for Windows") }

func processAffinity(pid int) (uint64, error) { return 0, errors.New("pinning is built for Windows") }
