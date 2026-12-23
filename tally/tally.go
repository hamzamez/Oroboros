// Package tally counts what the compiler did, for the tests that ask: how often a proof was searched, a copy taken, a file read. The compiler never reads one. A count is the process's, and two compiles may be running (sideby-2026-12-23),
// so it is atomic; a test that reads one runs alone (planted/beside.go).
package tally

import "sync/atomic"

// N is a count.
type N struct{ n atomic.Int64 }

func (c *N) Inc()      { c.n.Add(1) }
func (c *N) Add(k int) { c.n.Add(int64(k)) }
func (c *N) Get() int  { return int(c.n.Load()) }
func (c *N) Zero()     { c.n.Store(0) }
