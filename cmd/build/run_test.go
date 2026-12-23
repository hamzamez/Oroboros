package build

import (
	"io"
	"sync"
)

// run is Run with its options in order, for a test; what a few tests set is the process's.
func run(targetDir, src, target, out, path string, keep, checked bool, bigRepr string) error {
	return compile(Options{Targets: targetDir, Src: src, Target: target, Out: out, Path: path, Keep: keep, Checked: checked, BigRepr: bigRepr, Notes: notes}, func(code string) {
		lastCodeMu.Lock()
		defer lastCodeMu.Unlock()
		lastCode = code
	})
}

// notes is where a remark is written, standard error where nil.
var notes io.Writer

// lastCode is the code the last run emitted: what a test reads, one that runs beside no other, to see a plant's effect where running cannot (a callback's convention, which user32 tolerates either way on i686).
var (
	lastCodeMu sync.Mutex
	lastCode   string
)
