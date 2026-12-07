package ir

import "testing"

// A NODE IS PROVEN IFF EVERY INSTANCE OF IT IS (5(c)): the program's count is the quotient of the staged instances by their
// syntax node, each node once; an instance with no node is counted as it stands. Two instances of node 1 (one proven), three
// of node 2 (all proven), one loop node met twice (once proven to end), and an operation of no node: 1 of 3 operations, 0 of
// 1 loop, where per instance it is 5 of 6 and 1 of 2. THE PLANTED FAULT counts per instance again.
func TestANodeIsProvenIffEveryInstanceIs(t *testing.T) {
	l := Legality{Ops: 5, Proven: 4, Loops: 2, Halts: 1}
	l.node(1, true)
	l.node(1, false)
	l.node(2, true)
	l.node(2, true)
	l.node(2, true)
	l.loopNode(7, true)
	l.loopNode(7, false)
	l.Ops, l.Proven = l.Ops+1, l.Proven+1 // an instance of no node, proven
	proven, ops, halts, loops := l.Counted()
	if proven != 2 || ops != 3 || halts != 0 || loops != 1 {
		t.Errorf("counted %d of %d, %d of %d loops; want 2 of 3, 0 of 1", proven, ops, halts, loops)
	}
	// Add keeps a node proven only where both sides say so
	m := Legality{}
	m.node(2, false)
	m.Ops = 1
	l.Add(m)
	if p, o, _, _ := l.Counted(); p != 1 || o != 3 {
		t.Errorf("after adding an unproven instance of node 2: %d of %d, want 1 of 3", p, o)
	}
	PlantCountedPerInstance = true
	defer func() { PlantCountedPerInstance = false }()
	if p, o, h, lo := l.Counted(); p != l.Proven || o != l.Ops || h != l.Halts || lo != l.Loops {
		t.Errorf("per instance: %d of %d, %d of %d; want the instance counts", p, o, h, lo)
	}
}
