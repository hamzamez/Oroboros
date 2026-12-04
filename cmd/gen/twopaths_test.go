package main

import "strings"

// WHILE TWO COMPILERS EXIST (step 5 of the rewrite, rewrite-research §6), a test of a refusal states each one's words, `A|B`,
// and a fault of the old compiler's own passes (core's reducer, the state translation, the refinement layer) is seen on the
// old path, which runs them. Both go at step 5(e1), with the old path.

// says reports err to name one of why's reasons, `A|B`.
func says(err error, why string) bool {
	if err == nil {
		return false
	}
	for _, r := range strings.Split(why, "|") {
		if strings.Contains(err.Error(), r) {
			return true
		}
	}
	return false
}

// oldPath runs what follows by the old compiler, until the returned function restores the default: `defer oldPath()()`.
func oldPath() func() {
	was := useEval
	useEval = false
	return func() { useEval = was }
}

// newPath runs what follows by the evaluator, so a fault of its own is seen whatever the default: `defer newPath()()`.
func newPath() func() {
	was := useEval
	useEval = true
	return func() { useEval = was }
}
