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
// A license or a notice (LICENSE, NOTICE, in any folder) is prose: no step opens one.
//
// A PROGRAM IS READ BY ITS TOKENS. A step that reads an .oro file only through the
// compiler sees the lexer's image of it (core.Ungapped: each token at its line and
// column) and the comments its harness reads (directive's list: `// expect:`, `// skip:`
// …); every other comment is a gap (ADR 0024), and nothing of it reaches the verdict. So
// such a step is keyed on that image, and a comment's edit reruns none of them
// (checkkeys-2026-12-17). A comment that adds or removes a line moves the lines below it,
// which a refusal names, and reruns them. The book step quotes files verbatim and the
// check's own tests read programs as text (a fault planted in hello.oro's first comment):
// those are keyed on the bytes, the book's chapter by chapter, each on the files it quotes
// (chapterCode). core's and emit's tests read programs through the reader,
// which drops every comment (core/comment_test.go), and take the image. Go is keyed on its
// bytes everywhere: the compiler's own tests count patterns in Go's text, comments included
// (ir's TestTheCompilersCallsAreListed, ir/known's).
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
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/hamzamez/oroboros/core"
)

// pathClass is which part of the tree a path belongs to: "prose", "chapter"
// or "base".
func pathClass(p string) string {
	p = filepath.ToSlash(p)
	switch {
	case builtByGitHub(p) && !PlantSiteInTheBase:
		return "prose"
	case isNotice(p) && !PlantLicenseInTheBase:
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
	if step == "tooling" && !toolingReads(p) {
		return false
	}
	if surveys(p) && !surveySteps[step] && !PlantEvidenceKeyed {
		return false
	}
	if step == "vet" && !PlantCorpusInTheBase { // go vet and gofmt read Go alone: no file of the module embeds another
		return strings.HasSuffix(p, ".go") || p == "go.mod" || p == "go.sum"
	}
	if isCorpus(p) && !PlantCorpusInTheBase && !corpusReads(step, p) {
		return false
	}
	if PlantTestsReadByAll || !strings.HasSuffix(p, "_test.go") {
		return true
	}
	switch step {
	case "emission", "gauntlet", "ir", "assemble", "differential", "book":
		return false
	case "tooling", "acceptance":
		return strings.HasPrefix(p, "gauntlet/stdlib/")
	case "eval": // `go test ./eval -run TestGate`, whose binary is eval's tests alone
		return strings.HasPrefix(p, "eval/") || PlantEvalReadsEveryTest
	}
	return true
}

// THE CORPUS IS READ BY WHAT COMPILES IT (checktrim-2026-12-18). A program of examples/ is read by the sweep that compiles it, by
// the steps that read what the sweep made (ir, assemble, eval), by the compiler's tests (nearly every package's walk the corpus),
// by the gauntlet's harnesses for the folders they regenerate from, by the acceptance programs for the folders they build, and by a
// chapter that names it (chapterCode). The differential, vet and the surveys read none. Keyed on the whole base, a new program
// reran every step: the differential's 3m49s, the book's eight minutes and the acceptance's six, for a file none of them opens.

// isCorpus says a path is the corpus's: a program of examples/, or a file beside one.
func isCorpus(p string) bool { return strings.HasPrefix(p, "examples/") }

// gauntletCorpus and acceptanceCorpus are the corpus's folders those steps read, by their sources' paths (gauntlet/regen.txt's
// sources; the acceptance programs' list in gauntlet/stdlib/tooling_test.go). TestEachStepReadsTheCorpusItNames holds them to
// the sources.
var gauntletCorpus = []string{"examples/json/", "examples/native/"}
var acceptanceCorpus = []string{"examples/os/", "examples/tally/"}

// corpusReads says step reads the corpus's file p.
func corpusReads(step, p string) bool {
	under := func(dirs []string) bool {
		for _, d := range dirs {
			if strings.HasPrefix(p, d) {
				return true
			}
		}
		return false
	}
	switch step {
	case "differential", "book", "tooling", "vet", "endings":
		return false
	case "gauntlet":
		return under(gauntletCorpus)
	case "acceptance":
		return under(acceptanceCorpus)
	}
	return true
}

// PlantCorpusInTheBase keys every step on the whole corpus, as the base did: a new program then reruns the differential, the
// book and the acceptance programs (TestACorpusProgramRerunsOnlyWhatReadsIt).
var PlantCorpusInTheBase bool

// PlantEvalReadsEveryTest keys the eval step on every package's tests, as before: an edit of
// cmd/build's then reruns it (TestAnEditedTestRerunsItsPackage).
var PlantEvalReadsEveryTest bool

// acceptanceTests are the surveys' tests that build programs with cmd/build, the acceptance step's; the tooling step runs the rest.
// TestEveryTestThatBuildsIsAcceptances holds the list to the tests' source.
const acceptanceTests = "^(TestAcceptanceProgramsRun|TestTheHandLayerIsNearerThanTheGenerated)$"

// toolingReads is what the declarations' tests read: their package's Go dependencies (core, emit, planted, tally), their own folder, the
// targets and the library they declare, and the module's files. TestToolingReadsItsDependenciesAlone holds it to `go list`.
func toolingReads(p string) bool {
	if PlantToolingReadsAll {
		return true
	}
	for _, d := range []string{"core/", "emit/", "planted/", "tally/", "gauntlet/stdlib/", "targets/", "lib/"} {
		if strings.HasPrefix(p, d) {
			return true
		}
	}
	return p == "go.mod" || p == "go.sum"
}

// PlantToolingReadsAll keys the declarations' step on the whole base, as when it was one step with the acceptance programs: a
// change to the IR reruns it (TestToolingIsKeyedOnWhatItReads).
var PlantToolingReadsAll bool

// PlantTestsReadByAll keys every step on every test, as before: an edited test then reruns
// the sweep (TestAnEditedTestRerunsItsPackage).
var PlantTestsReadByAll bool

// THE HOSTS' EVIDENCE IS READ BY WHAT DRAFTS AND ASKS THEM (testreads-2026-12-25). gauntlet/stdlib holds the surveys: what a header, a page or a library's source was read to say, in tables, and the Go that reads them. Its own tests read it, webidl's, and the check's, which hash
// the whole tree; no compile does. Keyed on by every test, one line of win32/prose.tsv ran the compiler's 2,185 again, an hour. The acceptance programs beside them are programs, and are read as the corpus is.

// surveys says a path is the surveys', their programs aside.
func surveys(p string) bool {
	return strings.HasPrefix(p, "gauntlet/stdlib/") && !strings.HasPrefix(p, "gauntlet/stdlib/acceptance/")
}

// surveySteps are the steps that read them: their own two, the compiler step, whose packages are keyed one by one (packageReads), and the two that read every file as text.
var surveySteps = map[string]bool{"tooling": true, "acceptance": true, "compiler": true, "vet": true, "endings": true}

// measured says a path is the gauntlet's beside its programs: the surveys' evidence, the references by hand and what was generated for their harnesses, the scripts and logs of the results. No package's tests read one but the check's and the surveys'.
// What a package that walks the repository reads there is Go and programs, whatever the folder, and the lists it names.
func measured(p string) bool {
	return strings.HasPrefix(p, "gauntlet/") && !strings.HasPrefix(p, "gauntlet/check/") && !strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, ".oro") &&
		p != "gauntlet/notbuilt.txt" && p != "gauntlet/regen.txt"
}

// PlantEvidenceKeyed keys every step and every package on the surveys' evidence and the gauntlet's files, as before; PlantProgramsAreEvidence takes the gauntlet's programs for evidence too, which tests read (TestTheEvidenceIsTheSurveysAlone).
var PlantEvidenceKeyed, PlantProgramsAreEvidence bool

// packageReads says whether a compiler package's tests may read path p. emit, core and
// cmd/check read the repository's Go as text (the inventory, the plants' registry, the
// check's own steps), and so every file; the others run the compiler, over the programs,
// the targets, the library and the book's code, and read no other package's test, nor the
// check, the surveys' tests, the baseline or the differential's runner.
func packageReads(pkg, p string) bool {
	dir := strings.TrimPrefix(pkg, "github.com/hamzamez/oroboros/")
	switch {
	case PlantPackageReadsItself:
		return strings.HasPrefix(p, dir+"/")
	case PlantProgramsAreEvidence && strings.HasPrefix(p, "gauntlet/"):
		return false
	case measured(p) && dir != "cmd/check" && !strings.HasPrefix(dir, "gauntlet/") && !PlantEvidenceKeyed:
		return false
	case dir != "ir" && !strings.HasPrefix(dir, "ir/") && dir != "presburger" && dir != "cmd/build" && dir != "cmd/gen" &&
		dir != "cmd/oro" && dir != "library":
		return true
	case strings.HasSuffix(p, "_test.go"):
		return filepath.ToSlash(filepath.Dir(p)) == dir
	case strings.HasPrefix(p, "cmd/check/"), strings.HasPrefix(p, "gauntlet/check/"),
		strings.HasPrefix(p, "gauntlet/differential/") && strings.HasSuffix(p, ".go"),
		strings.HasPrefix(p, "gauntlet/stdlib/") && strings.HasSuffix(p, ".go"):
		return false
	case strings.HasPrefix(p, "gauntlet/") && !PlantEvidenceKeyed: // these name what they read there, and it is these
		return strings.HasPrefix(p, "gauntlet/differential/cases/") || p == "gauntlet/notbuilt.txt" || strings.HasPrefix(p, "gauntlet/stdlib/acceptance/") || strings.HasPrefix(p, "gauntlet/library/oro/")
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

// isNotice is a license or a notice, which states the terms the files are under and is
// read by no step: the repository's LICENSE and LICENSE-OUTPUT.md, and a LICENSE or a NOTICE in any folder, as a translation's.
func isNotice(p string) bool {
	b := strings.ToUpper(path.Base(p))
	return strings.HasPrefix(b, "LICENSE") || strings.HasPrefix(b, "NOTICE")
}

// PlantLicenseInTheBase puts a license and a notice back in the base: an edit of one then
// reruns every step, as the license's commit did (TestAProseChangeLeavesEveryKey).
var PlantLicenseInTheBase bool

// directive is a comment a harness reads in a program, each word one the code the steps run
// matches (the differential's `// expect:`, `// skip:` and `// checked:`; the
// builds' `// inputs:`, `// prints:`, `// abandons:`, `// big-repr:`). A list and not a
// shape: `// save: TinyRetroPad's…` is prose. TestEveryCommentReadIsADirective scans that
// code for any other.
// The line where Win32's drafted declarations begin is one too: the tooling cuts a file at it (winhdr.Mark).
var directive = regexp.MustCompile(`//[ \t]*(?:(?:abandons|big-repr|checked|expect|inputs|prints|skip):|---- drafted off )[^\n]*`)

// oroImage is what a step reading a program through the compiler sees of it: the lexer's
// image and the directives, each at its line. A source the lexer refuses is its bytes.
func oroImage(src string) string {
	img, err := core.Ungapped(src)
	if err != nil || PlantCommentsKeyed {
		return "bytes\x00" + src
	}
	var d strings.Builder
	if !PlantDirectivesDropped {
		for _, m := range directive.FindAllStringIndex(src, -1) {
			fmt.Fprintf(&d, "%d %q\n", strings.Count(src[:m[0]], "\n")+1, src[m[0]:m[1]])
		}
	}
	return "tokens\x00" + img + "\x00" + d.String()
}

// PlantCommentsKeyed keys a program on its bytes for every step, as before: a comment's edit
// then reruns them all (TestACommentRerunsOnlyWhatReadsIt).
var PlantCommentsKeyed bool

// PlantDirectivesDropped keys a program on its tokens alone: an edit of `// expect:` then
// leaves the differential's key, whose verdict it changes (TestACommentRerunsOnlyWhatReadsIt).
var PlantDirectivesDropped bool

// PlantBookReadsTokens keys a chapter on the image of a program it quotes: a comment the
// chapter shows then leaves its key (TestACommentRerunsOnlyWhatReadsIt).
var PlantBookReadsTokens bool

// readsProgramsAsText are the packages whose tests read an .oro file's text, comments
// included: the check's (harness_test.go plants its fault in hello.oro's first comment).
func readsProgramsAsText(pkg string) bool {
	return strings.TrimPrefix(pkg, "github.com/hamzamez/oroboros/") == "cmd/check" || PlantEmitReadsBytes && strings.TrimPrefix(pkg, "github.com/hamzamez/oroboros/") == "emit"
}

// PlantEmitReadsBytes keys emit's tests on a program's bytes, as the first form of this rule
// did: a comment's edit then reruns them (TestACommentRerunsOnlyWhatReadsIt).
var PlantEmitReadsBytes bool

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

// fileSum is a file of the base: the hash of its bytes, and of its image, what a step reading
// it through the compiler sees (oroImage; a file not a program's, its bytes).
type fileSum struct{ path, sum, image string }

// of is the key of what step name reads, the base restricted to it, a program by its image.
// The book is keyed chapter by chapter (chapterCode).
func (k treeKeys) of(name string) string {
	step := strings.TrimSuffix(name, "-windows32")
	return k.over(func(p string) bool { return stepReads(step, p) }, func(string) bool { return false })
}

// quotes are the files a chapter shows verbatim, `<!-- file PATH -->` and `<!-- part PATH -->`
// (docs/book/check.go), each named from the repository's root.
var quotes = regexp.MustCompile(`<!-- (?:file|part) (\S+)`)

// chapterCode is the key of what a chapter's blocks read of the base: the files it quotes by
// their bytes, and every other by its image, which is all a compile's output can show of it.
func (k treeKeys) chapterCode(chapter string) string {
	quoted := map[string]bool{}
	for _, m := range quotes.FindAllStringSubmatch(chapter, -1) {
		quoted[path.Clean(m[1])] = !PlantBookReadsTokens
	}
	// A CHAPTER READS THE CORPUS BY NAME: a file a directive quotes or compiles, and every file of its folder, which a compile
	// reads as the program's library (a sibling module, a target fragment beside it)
	named := map[string]bool{}
	for _, m := range directives.FindAllStringSubmatch(chapter, -1) {
		for _, f := range strings.Fields(m[1]) {
			if isCorpus(f) {
				named[path.Dir(path.Clean(f))+"/"] = true
			}
		}
	}
	reads := func(p string) bool {
		if stepReads("book", p) {
			return true
		}
		for d := range named {
			if strings.HasPrefix(p, d) {
				return true
			}
		}
		return false
	}
	return k.over(reads, func(p string) bool { return quoted[p] })
}

// directives are a chapter's `<!-- KIND ARGS -->` lines (docs/book/check.go's), their arguments the files a block reads.
var directives = regexp.MustCompile(`<!--\s+(?:file|part|gen|oro|core|ir|intervals|build|run|portable)\s+(.*?)\s*-->`)

// pkg is the key of what a package's tests read.
func (k treeKeys) pkg(p string) string {
	return k.over(func(f string) bool { return packageReads(p, f) }, func(string) bool { return readsProgramsAsText(p) })
}

// over hashes the files reads names, each by its bytes where bytes says so and by its image
// otherwise.
func (k treeKeys) over(reads, bytes func(string) bool) string {
	h := sha256.New()
	for _, f := range k.files {
		if reads(f.path) {
			sum := f.image
			if bytes(f.path) {
				sum = f.sum
			}
			fmt.Fprintf(h, "%s\x00%s\n", f.path, sum)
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
			f := fileSum{p, hex.EncodeToString(s[:]), hex.EncodeToString(s[:])}
			if strings.HasSuffix(p, ".oro") {
				i := sha256.Sum256([]byte(oroImage(string(b))))
				f.image = hex.EncodeToString(i[:])
			}
			files = append(files, f)
		case c == "chapter":
			chapterBytes[p] = b
		}
	}
	fmt.Fprint(tree, salt)
	fmt.Fprint(base, salt)
	k := treeKeys{tree: hex.EncodeToString(tree.Sum(nil)), base: hex.EncodeToString(base.Sum(nil)), chapters: map[string]string{},
		files: files, salt: salt}
	for p, b := range chapterBytes {
		h := sha256.New()
		h.Write([]byte(k.chapterCode(string(b))))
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
	case within(v.Attempt, now):
		return "" // it ran everything, and what it did not pass is not in the record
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
