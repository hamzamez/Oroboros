package main

// A PAIR RUNS ON ONE CORE (pinned-2026-11-23). An observation of a compile is
// T = t(c) · m · κ · (1 + ε), κ the kind of core it got. On this machine κ is not
// a small term: `big-bits` on windows takes 38.0 s of CPU on a P-core and 73–75 s
// left to the scheduler, which moves a long compile to the E-cores. A pair took the
// minimum of three rounds a side and hoped each side had met the low mode once, so
// one compiler read 1.03× in one run and 1.47× in the next. Pinning both binaries
// to one logical processor makes κ the same factor on both sides, so it cancels
// in r = t(now)/t(base) by construction: the four rounds measured pinned lie
// within 0.2% of each other.

// cpuSet is one logical processor as the system describes it.
type cpuSet struct {
	group, logical int
	class          int // the efficiency class: higher is the faster core
}

// chooseCPU is the logical processor a pair runs on: of the highest efficiency
// class in processor group 0, the last, away from CPU 0, where interrupts land.
func chooseCPU(sets []cpuSet) (int, bool) {
	best, class := -1, -1
	for _, s := range sets {
		if s.group != 0 || s.logical >= 64 {
			continue // an affinity mask is one group's, 64 processors
		}
		if s.class > class || s.class == class && s.logical > best {
			best, class = s.logical, s.class
		}
	}
	return best, best >= 0
}
