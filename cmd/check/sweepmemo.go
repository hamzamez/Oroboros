package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// A RUN OF THE SWEEP IS A FUNCTION OF WHAT IT READS (checktrim-2026-12-18). outcome(p, t) = gen(the compiler, the target files, the
// library, the files p reads, its flags): the sweep's own Build Systems à la Carte memo, one level below a step's (keys.go). p reads
// its own folder (a sibling module, a target fragment beside it, both a compile's library), the targets and the library; the
// compiler is the generator binary the run built, by its bytes. So a run whose key is unchanged since a run that recorded it is that
// run's outcome, its emitted text, IR and claims restored, and a commit that adds one program compiles that program and its folder's,
// not the corpus. A run from scratch reads no memo (its oracle, daily), and `-timing` none (it measures the compiles).

// sweepMemo is the memo of one sweep: where it lives, the parts of the key shared by every run, and the entries this run used.
type sweepMemo struct {
	dir    string
	shared string // the generator's bytes, the targets and the library, the environment
	keys   treeKeys
	mu     sync.Mutex
	used   map[string]bool
	hits   int
}

// memoEntry is what a run made: its outcome, and the three files beside it.
type memoEntry struct {
	Outcome outcome
	When    time.Time // when it was compiled
}

// newSweepMemo is the memo of a sweep whose generator is gen, or nil where no memo is read (a run from scratch, -timing).
func (c *checker) newSweepMemo(gen string) *sweepMemo {
	m := &sweepMemo{dir: filepath.Join(c.work, "sweep-memo"), keys: c.keys, used: map[string]bool{}}
	b, err := os.ReadFile(gen)
	if err != nil || len(c.keys.files) == 0 {
		return nil
	}
	h := sha256.New()
	h.Write(b)
	fmt.Fprintf(h, "\x00%s\x00%s", c.keys.over(func(p string) bool {
		return strings.HasPrefix(p, "targets/") || strings.HasPrefix(p, "lib/")
	}, func(string) bool { return false }), strings.Join(sweepEnv(c.timing), "\x01"))
	m.shared = hex.EncodeToString(h.Sum(nil))
	return m
}

// key is a run's: the shared part, the job, and the program's folder by its images.
func (m *sweepMemo) key(source, target string, checked bool) string {
	dir := path.Dir(source) + "/"
	if PlantSweepMemoNoFolder {
		dir = source // the program alone, its siblings unread
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00%v\x00%s", m.shared, source, target, checked, m.keys.over(func(p string) bool {
		return p == source || strings.HasPrefix(p, dir)
	}, func(string) bool { return false }))
	return hex.EncodeToString(h.Sum(nil))
}

// PlantSweepMemoNoFolder keys a run on its program alone: a sibling module changed, its runs are reused (TestTheSweepReusesARunOfThe
// SameInputs).
var PlantSweepMemoNoFolder bool

// files are a run's three files, where the sweep keeps them.
func (c *checker) runFiles(dir, source, target string) [3]string {
	return [3]string{filepath.Join(dir, emittedName(source, target)), filepath.Join(irDir(c.work), irName(source, target)),
		filepath.Join(claimsDir(c.work), emittedName(source, target)+".claims")}
}

// memoSince is the time from which a run compiled is this one's, and whether any is: a plain run reads every entry, a run from scratch and -timing none, and a run that continues one from scratch what was compiled within the day a verdict
// from scratch is trusted for. Until 2026-12-28 a continued run compiled all 2,824 again and said it had read them (stopped-2026-12-28). PlantContinuedReadsAny.
func (c *checker) memoSince(now time.Time) (time.Time, bool) {
	switch {
	case c.timing || !c.incremental:
		return time.Time{}, false
	case c.resuming && !PlantContinuedReadsAny:
		return now.Add(-scratchAge), true
	}
	return time.Time{}, true
}

// PlantContinuedReadsAny has it read an entry of any age (TestTheSweepReusesARunOfTheSameInputs).
var PlantContinuedReadsAny bool

// recall is the run's outcome under key where one was compiled since then, its files restored, and whether there was one.
func (m *sweepMemo) recall(key string, files [3]string, since time.Time) (outcome, bool) {
	if m == nil {
		return outcome{}, false
	}
	at := filepath.Join(m.dir, key)
	b, err := os.ReadFile(filepath.Join(at, "outcome.json"))
	if err != nil {
		return outcome{}, false
	}
	var e memoEntry
	if json.Unmarshal(b, &e) != nil || e.When.Before(since) {
		return outcome{}, false
	}
	for i, f := range files {
		src := filepath.Join(at, fmt.Sprint(i))
		if _, err := os.Stat(src); err != nil {
			os.Remove(f) // the run made none (a refused program writes no text)
			continue
		}
		if copyFile(src, f) != nil {
			return outcome{}, false
		}
	}
	m.mu.Lock()
	m.used[key], m.hits = true, m.hits+1
	m.mu.Unlock()
	return e.Outcome, true
}

// store keeps a run's outcome and files under key; a run that died has none to keep.
func (m *sweepMemo) store(key string, o outcome, files [3]string) {
	if m == nil || o.Died {
		return
	}
	at := filepath.Join(m.dir, key)
	os.RemoveAll(at)
	if os.MkdirAll(at, 0o755) != nil {
		return
	}
	for i, f := range files {
		if _, err := os.Stat(f); err == nil {
			copyFile(f, filepath.Join(at, fmt.Sprint(i)))
		}
	}
	b, _ := json.Marshal(memoEntry{o, time.Now()})
	os.WriteFile(filepath.Join(at, "outcome.json"), b, 0o644)
	m.mu.Lock()
	m.used[key] = true
	m.mu.Unlock()
}

// trim removes every entry this sweep did not use: the memo holds the last run of each job.
func (m *sweepMemo) trim() {
	if m == nil {
		return
	}
	ents, _ := os.ReadDir(m.dir)
	for _, e := range ents {
		if !m.used[e.Name()] {
			os.RemoveAll(filepath.Join(m.dir, e.Name()))
		}
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// A STEP THAT IS A PRODUCT OVER PROGRAMS IS MEMOIZED BY ITS FACTORS (checktrim-2026-12-18). ir, assemble and the eval gate each
// judge every program the sweep made, v(S) = ∧ₚ v(p), and v(p) is a function of p's own files and the step's: its code and the
// targets, the step's key without the corpus. So each factor that held is kept under a key of those, and a program added is the
// one factor computed. A failure is not kept; a run from scratch and -timing read none.

// itemMemo is one step's memo of its factors.
type itemMemo struct {
	dir   string
	base  string // the step's key without the corpus
	reads bool
	mu    sync.Mutex
	used  map[string]bool
	hits  int
}

// newItemMemo is step's, read where reads says.
func (c *checker) newItemMemo(step string, reads bool) *itemMemo {
	m := &itemMemo{dir: filepath.Join(c.work, step+"-memo"), reads: reads && !PlantItemMemoUnread, used: map[string]bool{}}
	m.base = c.keys.over(func(p string) bool { return stepReads(step, p) && !isCorpus(p) }, func(string) bool { return false })
	return m
}

// PlantItemMemoUnread reads no factor back, every program judged again, as before (TestAStepsFactorsAreKeptByTheirInputs).
var PlantItemMemoUnread bool

// key is a factor's: the step's base and the factor's own parts.
func (m *itemMemo) key(parts ...string) string {
	h := sha256.New()
	h.Write([]byte(m.base))
	for _, p := range parts {
		fmt.Fprintf(h, "\x00%d\x00%s", len(p), p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// recall reads the factor under key into v, and says whether it was kept.
func (m *itemMemo) recall(key string, v any) bool {
	if !m.reads {
		return false
	}
	b, err := os.ReadFile(filepath.Join(m.dir, key+".json"))
	if err != nil || json.Unmarshal(b, v) != nil {
		return false
	}
	m.mu.Lock()
	m.used[key], m.hits = true, m.hits+1
	m.mu.Unlock()
	return true
}

// store keeps a factor that held.
func (m *itemMemo) store(key string, v any) {
	b, err := json.Marshal(v)
	if err != nil || os.MkdirAll(m.dir, 0o755) != nil {
		return
	}
	os.WriteFile(filepath.Join(m.dir, key+".json"), b, 0o644)
	m.mu.Lock()
	m.used[key] = true
	m.mu.Unlock()
}

// trim removes every factor this run did not use.
func (m *itemMemo) trim() {
	ents, _ := os.ReadDir(m.dir)
	for _, e := range ents {
		if k, _, _ := strings.Cut(e.Name(), "."); !m.used[k] { // a factor's record and the files beside it
			os.Remove(filepath.Join(m.dir, e.Name()))
		}
	}
}
