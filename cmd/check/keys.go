package main

// EACH STEP'S VERDICT IS A FUNCTION OF WHAT IT READS (docs/check-research.md,
// hamza 2026-11-28: "I agree to all, build them all").
//
// The check is a conjunction C(t) = ⋀ᵢ vᵢ(t), and vᵢ(t) = vᵢ(t|Rᵢ): a step reads
// a part Rᵢ of the tree. So a step whose part is unchanged since a run in which
// it passed has that run's verdict, the memo of a build system whose targets
// are verdicts (Mokhov, Mitchell and Peyton Jones, "Build Systems à la Carte",
// ICFP 2018: verifying traces). The parts are three classes of path:
//
//   - PROSE: a Markdown file outside docs/book/ and docs/spec/ (the results,
//     the decisions, the research notes, CLAUDE.md, README.md). No verdict
//     reads one: no Go code opens one (TestNoVerdictReadsProse), and the
//     endings step, which reads every tracked file, runs always.
//   - A CHAPTER: docs/book/*.md, read by the book step alone, chapter by
//     chapter (docs/book/check.go reads its one argument).
//   - THE BASE: every other file, which every step may read (the compiler's
//     Go, targets/, lib/, the programs, the book's code, the baselines).
//
// A step's KEY hashes its part with `go version` and the tier: the base for
// every step but endings and book, and the base with the chapter for each of
// the book's chapters. The memo is sound only if the classes are right, so it
// has an oracle: a run from scratch at least once a day (scratchAge), whose
// verdicts the incremental runs must agree with.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// pathClass is which part of the tree a path belongs to: "prose", "chapter"
// or "base".
func pathClass(p string) string {
	p = filepath.ToSlash(p)
	switch {
	case strings.HasPrefix(p, "docs/book/") && strings.HasSuffix(p, ".md"):
		return "chapter"
	case strings.HasSuffix(p, ".md") && !strings.HasPrefix(p, "docs/spec/"):
		return "prose"
	}
	return "base"
}

// PlantProseInTheBase hashes prose into the base, as the single tree hash did:
// a prose change then reruns every step (TestAProseChangeLeavesEveryKey).
var PlantProseInTheBase bool

// treeKeys are a tree's keys: the whole tree's hash (a run that read one tree
// throughout records), the base's, and each chapter's.
type treeKeys struct {
	tree     string
	base     string
	chapters map[string]string
}

// keysOf hashes the files git would track (tracked, and untracked but not
// ignored), each as its path, a NUL, its length and its bytes, in path order.
func keysOf(paths []string, read func(string) ([]byte, bool), salt string) treeKeys {
	sort.Strings(paths)
	tree, base := sha256.New(), sha256.New()
	chapterBytes := map[string][]byte{}
	var n [8]byte
	add := func(h interface{ Write([]byte) (int, error) }, p string, b []byte) {
		h.Write([]byte(p))
		h.Write([]byte{0})
		binary.LittleEndian.PutUint64(n[:], uint64(len(b)))
		h.Write(n[:])
		h.Write(b)
	}
	seen := map[string]bool{}
	for _, p := range paths {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		b, ok := read(p)
		if !ok {
			continue // deleted in the working tree, not yet in the index
		}
		add(tree, p, b)
		switch c := pathClass(p); {
		case c == "base" || (c == "prose" && PlantProseInTheBase):
			add(base, p, b)
		case c == "chapter":
			chapterBytes[p] = b
		}
	}
	fmt.Fprint(tree, salt)
	fmt.Fprint(base, salt)
	k := treeKeys{tree: hex.EncodeToString(tree.Sum(nil)), base: hex.EncodeToString(base.Sum(nil)), chapters: map[string]string{}}
	for p, b := range chapterBytes {
		h := sha256.New()
		h.Write([]byte(k.base))
		add(h, p, b)
		k.chapters[p] = hex.EncodeToString(h.Sum(nil))
	}
	return k
}

// treeKeys reads the repository's keys.
func (c *checker) treeKeys(tier2 bool) (treeKeys, error) {
	cmd := exec.Command("git", "ls-files", "-z", "-c", "-o", "--exclude-standard")
	cmd.Dir = c.root
	out, err := cmd.Output()
	if err != nil {
		return treeKeys{}, fmt.Errorf("git ls-files: %v", err)
	}
	gv, err := exec.Command("go", "version").Output()
	if err != nil {
		return treeKeys{}, fmt.Errorf("go version: %v", err)
	}
	read := func(p string) ([]byte, bool) {
		b, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(p)))
		return b, err == nil
	}
	salt := fmt.Sprintf("\x00go %s\x00tier2 %v", strings.TrimSpace(string(gv)), tier2)
	return keysOf(strings.Split(string(out), "\x00"), read, salt), nil
}

// baseSteps are the steps keyed on the base. endings reads every file and runs
// always; book is keyed chapter by chapter.
func isBaseStep(name string) bool { return name != "endings" && name != "book" }

// needsEmission are the steps that read the sweep's outcomes in memory, so the
// emission step runs whenever one of them does.
var needsEmission = map[string]bool{"ir": true, "assemble": true}

// scratchAge is how old the last run from scratch may be before a run is one
// again: the memo's oracle, daily.
const scratchAge = 24 * time.Hour

// PlantKeyIgnored reuses a step's recorded verdict whatever its key
// (TestAStepIsReusedOnlyUnderItsKey).
var PlantKeyIgnored bool

// reusedStep says whether record v decides step name under key k: the step
// passed in a run whose part of the tree was this one.
func reusedStep(v runRecord, name, k string) bool {
	return v.Steps[name] == pass && (v.Keys[name] == k || PlantKeyIgnored)
}

// fromScratch says why this run reuses nothing, "" when it may.
func fromScratch(v runRecord, haveRecord, full bool, now time.Time) string {
	switch {
	case full:
		return "-full"
	case !haveRecord:
		return "no run is recorded"
	case v.Scratch == "":
		return "no run from scratch is recorded"
	}
	t, err := time.Parse(time.RFC3339, v.Scratch)
	if err != nil {
		return "the last run from scratch has no readable time"
	}
	if age := now.Sub(t); age > scratchAge {
		return fmt.Sprintf("the last run from scratch ended %s ago, past the day the memo is trusted", age.Round(time.Minute))
	}
	return ""
}

// dirExists reports a directory at p.
func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
