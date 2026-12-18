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

// recall is the run's outcome under key, its files restored, and whether there was one.
func (m *sweepMemo) recall(key string, files [3]string) (outcome, bool) {
	if m == nil {
		return outcome{}, false
	}
	at := filepath.Join(m.dir, key)
	b, err := os.ReadFile(filepath.Join(at, "outcome.json"))
	if err != nil {
		return outcome{}, false
	}
	var e memoEntry
	if json.Unmarshal(b, &e) != nil {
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

// store keeps a run's outcome and files under key.
func (m *sweepMemo) store(key string, o outcome, files [3]string) {
	if m == nil {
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
	b, _ := json.Marshal(memoEntry{o})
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
