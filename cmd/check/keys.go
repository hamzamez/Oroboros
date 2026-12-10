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
//   - PROSE, what no step reads: a Markdown file outside docs/book/ and
//     docs/spec/ (the results, the decisions, the research notes, CLAUDE.md,
//     README.md), and what only GitHub builds, the book's site
//     (docs/book/site/) and the workflows (.github/). No verdict reads one: no
//     Go code opens one (TestNoVerdictReadsProse), and the endings step, which
//     reads every tracked file, runs always.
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
	case builtByGitHub(p) && !PlantSiteInTheBase:
		return "prose"
	case strings.HasPrefix(p, "docs/book/") && strings.HasSuffix(p, ".md"):
		return "chapter"
	case strings.HasSuffix(p, ".md") && !strings.HasPrefix(p, "docs/spec/"):
		return "prose"
	}
	return "base"
}

// A TEST IS READ BY ITS PACKAGE'S TESTS (checktime-2026-11-30). A step that runs the
// compiler and not the compiler's tests reads no _test.go file: the emission sweep, the
// gauntlet, the IR's reprinting, the assembly, the differential and the book. The surveys'
// tests are the tooling step's own. vet and the compiler step read every one.
func stepReads(step, p string) bool {
	if PlantTestsReadByAll || !strings.HasSuffix(p, "_test.go") {
		return true
	}
	switch step {
	case "emission", "gauntlet", "ir", "assemble", "differential", "book":
		return false
	case "tooling":
		return strings.HasPrefix(p, "gauntlet/stdlib/")
	}
	return true
}

// PlantTestsReadByAll keys every step on every test, as before: an edited test then reruns
// the sweep (TestAnEditedTestRerunsItsPackage).
var PlantTestsReadByAll bool

// packageReads says whether a compiler package's tests may read path p. emit, core and
// cmd/check read the repository's Go as text (the inventory, the plants' registry, the
// check's own steps), and so every file; the others run the compiler, over the programs,
// the targets, the library and the book's code, and read no other package's test, nor the
// check, the surveys' tests, the baseline or the differential's runner.
func packageReads(pkg, p string) bool {
	dir := strings.TrimPrefix(pkg, "oroboros/")
	switch {
	case PlantPackageReadsItself:
		return strings.HasPrefix(p, dir+"/")
	case dir != "ir" && !strings.HasPrefix(dir, "ir/") && dir != "presburger" && dir != "cmd/build" && dir != "cmd/gen" &&
		dir != "cmd/oro" && dir != "cmd/intervals" && dir != "cmd/portable":
		return true
	case strings.HasSuffix(p, "_test.go"):
		return filepath.ToSlash(filepath.Dir(p)) == dir
	case strings.HasPrefix(p, "cmd/check/"), strings.HasPrefix(p, "gauntlet/check/"),
		strings.HasPrefix(p, "gauntlet/differential/") && strings.HasSuffix(p, ".go"),
		strings.HasPrefix(p, "gauntlet/stdlib/") && strings.HasSuffix(p, ".go"):
		return false
	}
	return true
}

// PlantPackageReadsItself keys a package's tests on its own folder alone: a change to the
// compiler then reuses cmd/build's verdicts (TestAnEditedTestRerunsItsPackage).
var PlantPackageReadsItself bool

// builtByGitHub is what only GitHub's workflows read: the book's site, built from the chapters by docs/book/site/build.mjs,
// and the workflows themselves. A merge touching only the site had changed the base and rerun every step, half an hour
// for four files no step opens (assessment-2026-12-07's B19).
func builtByGitHub(p string) bool {
	for _, d := range []string{"docs/book/site", ".github"} {
		if p == d || strings.HasPrefix(p, d+"/") {
			return true
		}
	}
	return false
}

// PlantSiteInTheBase puts the book's site and the workflows back in the base: a change to the site alone then reruns every
// step (TestAProseChangeLeavesEveryKey).
var PlantSiteInTheBase bool

// PlantProseInTheBase hashes prose into the base, as the single tree hash did:
// a prose change then reruns every step (TestAProseChangeLeavesEveryKey).
var PlantProseInTheBase bool

// treeKeys are a tree's keys: the whole tree's hash (a run that read one tree
// throughout records), the base's, and each chapter's.
type treeKeys struct {
	tree     string
	base     string
	chapters map[string]string
	files    []fileSum // the base's, in path order
	salt     string
}

type fileSum struct{ path, sum string }

// of is the key of what step name reads, the base restricted to it.
func (k treeKeys) of(name string) string {
	return k.over(func(p string) bool { return stepReads(strings.TrimSuffix(name, "-windows32"), p) })
}

// pkg is the key of what a package's tests read.
func (k treeKeys) pkg(p string) string {
	return k.over(func(f string) bool { return packageReads(p, f) })
}

func (k treeKeys) over(reads func(string) bool) string {
	h := sha256.New()
	for _, f := range k.files {
		if reads(f.path) {
			fmt.Fprintf(h, "%s\x00%s\n", f.path, f.sum)
		}
	}
	fmt.Fprint(h, k.salt)
	return hex.EncodeToString(h.Sum(nil))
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
	var files []fileSum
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
			s := sha256.Sum256(b)
			files = append(files, fileSum{p, hex.EncodeToString(s[:])})
		case c == "chapter":
			chapterBytes[p] = b
		}
	}
	fmt.Fprint(tree, salt)
	fmt.Fprint(base, salt)
	k := treeKeys{tree: hex.EncodeToString(tree.Sum(nil)), base: hex.EncodeToString(base.Sum(nil)), chapters: map[string]string{},
		files: files, salt: salt}
	code := k.of("book")
	for p, b := range chapterBytes {
		h := sha256.New()
		h.Write([]byte(code))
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
	salt := fmt.Sprintf("\x00go %s\x00tier2 %v", strings.TrimSpace(string(gv)), tier2) + envSalt(os.Environ())
	return keysOf(strings.Split(string(out), "\x00"), read, salt), nil
}

// envSalt is the compiler's switches in the environment, every ORO_ variable sorted: an input of every step as the tree is
// (ORO_NOCACHE turns the instance store off, ORO_PLANTS sets faults). A run with one set had reused the
// verdicts of a run without it, the differential's among them (realgap-2026-12-06). PlantEnvUnkeyed reads none.
func envSalt(env []string) string {
	if PlantEnvUnkeyed {
		return ""
	}
	var oro []string
	for _, kv := range env {
		if strings.HasPrefix(kv, "ORO_") {
			oro = append(oro, kv)
		}
	}
	sort.Strings(oro)
	return "\x00env " + strings.Join(oro, "\x00")
}

// PlantEnvUnkeyed keys no environment variable (TestTheEnvironmentIsInTheKey).
var PlantEnvUnkeyed bool

// baseSteps are the steps keyed on the base. endings reads every file and runs
// always; book is keyed chapter by chapter.
func isBaseStep(name string) bool { return name != "endings" && name != "book" }

// needsEmission are the steps that read the sweep's outcomes in memory or what it writes
// (eval, each compile's proven functions), so the emission step runs whenever one of
// them does.
var needsEmission = map[string]bool{"ir": true, "assemble": true, "eval": true}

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

// requiredStep says whether the run itself needs step name to run, so that its verdict is never one reused: -timing judges
// the emission step's sweep, and -accept keeps that sweep's emission as the baseline. Reused, a timing accept of a tree that
// had passed was refused, "the emission step did not run" (timing-2026-12-03), and so was every accept of such a tree, the
// rule having been stated for -timing alone, since accepts were made incremental on 11-30 (compileonce-2026-12-10: an
// accept to re-record the weights). PlantAcceptReusesEmission states it for -timing alone again.
func requiredStep(name string, timing, accept bool) bool {
	if name != "emission" && name != "emission-windows32" {
		return false
	}
	return timing || accept && !PlantAcceptReusesEmission
}

// PlantAcceptReusesEmission lets an accept reuse the emission step's verdict (requiredStep).
var PlantAcceptReusesEmission bool
