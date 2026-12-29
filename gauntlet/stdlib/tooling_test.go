// Tests for the survey tooling — assessment-2026-09-11 item 2.
//
// Four programs in this directory publish numbers that CLAUDE.md quotes as
// findings, and until this file none of them had a test. Twelve corrections to
// those numbers were found by reading and by the next question; the assessment
// counted four of them that a test would have caught before they were published.
//
// Three properties, each one a thing a published number has already been wrong
// about:
//
//	A SURVEY IS A FUNCTION OF ITS INPUT. Run twice, the report and every emitted
//	file are byte-identical. Two emits of the Go generator once differed in five
//	files (structlit-2026-09-10), and on its first run this test found the
//	REPORTS still differing: every ranked list sorted ties by map order.
//
//	EVERY NAME COUNTED DECLARABLE IS EMITTED, and the report's count of emitted
//	primitives is the count in the files. "A name counted declarable and never
//	emitted is a claim" (win32-2026-09-08) was found by hand three times — the
//	Go generator's 1,007 against 4,331, Win32's voids, Win32's stale arity cap.
//	This is that sentence as arithmetic, and it needs no pinned number.
//
//	THE PUBLISHED COUNTS ARE THE COUNTS. Each figure a result document or
//	CLAUDE.md quotes is pinned against the host version it was measured on, so a
//	change is a failing test rather than the next question. On its first run
//	this found two JVM figures that no version of the committed tool produces.
//
// And a fourth, which is the reason the first three matter: THE ACCEPTANCE
// PROGRAMS RUN. A percentage that does not build is a claim, and a witness that
// cannot fail proves nothing — so these are the twelve programs in acceptance/,
// built from THIS run's generated declarations and checked against the host.
//
// Slow — every survey runs twice, and twelve programs go through four toolchains —
// so `-short` skips all of it. A host whose toolchain is absent is skipped BY
// NAME; nothing is skipped for any other reason.
package stdlib

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/jdecl"
	"testing"
	"unicode/utf8"
)

var root = func() string {
	abs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		panic(err)
	}
	return abs
}()

// scratch is shared by every test, because a survey is run once per host and
// read by all four properties.
var scratch string

func TestMain(m *testing.M) {
	var err error
	if scratch, err = os.MkdirTemp("", "oro-tooling-"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(scratch)
	os.Exit(code)
}

// A host is a tool, optionally a dumper that writes its manifest, and the
// executable either needs.
type host struct {
	tool  string   // gauntlet/stdlib/<tool>.go
	dump  []string // the command that writes the manifest, or nil
	needs string   // an executable the host's toolchain must provide
}

var hosts = map[string]host{
	"go":    {tool: "survey"},
	"win32": {tool: "win32"},
	"jvm":   {tool: "jvm", dump: []string{"java", "gauntlet/stdlib/jdk/Dump.java"}, needs: "java"},
	"js":    {tool: "js", dump: []string{"node", "gauntlet/stdlib/jsdump.mjs"}, needs: "node"},
}

type run struct {
	manifest []byte // nil for a host whose manifest is on disk already
	report   string // with the emit directory replaced by DIR
	emit     string
}

type survey struct {
	runs [2]run
	skip string
	err  error
}

var (
	surveyMu sync.Mutex
	surveys  = map[string]*survey{}
	once     = map[string]*sync.Once{}
)

// surveyOf runs a host's survey TWICE, from the manifest up, and remembers it.
func surveyOf(t *testing.T, name string) *survey {
	t.Helper()
	if testing.Short() {
		t.Skip("the surveys are slow; -short skips them")
	}
	surveyMu.Lock()
	o, ok := once[name]
	if !ok {
		o = &sync.Once{}
		once[name] = o
		surveys[name] = &survey{}
	}
	s := surveys[name]
	surveyMu.Unlock()
	o.Do(func() { s.runs, s.skip, s.err = runSurvey(name) })
	if s.skip != "" {
		t.Skip(s.skip)
	}
	if s.err != nil {
		t.Fatal(s.err)
	}
	return s
}

func runSurvey(name string) (runs [2]run, skip string, err error) {
	h := hosts[name]
	if h.needs != "" {
		if _, err := exec.LookPath(h.needs); err != nil {
			return runs, h.needs + " is not on PATH", nil
		}
	}
	for i := range runs {
		dir := filepath.Join(scratch, fmt.Sprintf("%s-%d", name, i))
		args := []string{"run", "gauntlet/stdlib/" + h.tool + ".go"}
		if h.dump != nil {
			man, err := command(root, h.dump...)
			if err != nil {
				return runs, "", err
			}
			runs[i].manifest = man
			path := filepath.Join(scratch, fmt.Sprintf("%s-%d.api", name, i))
			if err := os.WriteFile(path, man, 0o644); err != nil {
				return runs, "", err
			}
			args = append(args, "-api", path)
		}
		out, err := command(root, append(append([]string{"go"}, args...), "-emit", dir)...)
		if err != nil {
			if name == "win32" && strings.Contains(err.Error(), "no Windows SDK found") {
				return runs, "no Windows SDK is installed", nil
			}
			return runs, "", err
		}
		runs[i].report = strings.ReplaceAll(string(out), dir, "DIR")
		runs[i].emit = dir
	}
	return runs, "", nil
}

// command runs argv in dir and returns its standard output. Standard error is
// kept apart because node writes deprecation warnings there, which are the
// host's business and not the manifest's.
func command(dir string, argv ...string) ([]byte, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %v\n%s%s", strings.Join(argv, " "), err, out, stderr.String())
	}
	return out, nil
}

func hostNames() []string {
	var ns []string
	for n := range hosts {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// ---------------------------------------------------------------------------
// 1. A survey is a function of its input.

func TestSurveysAreFunctionsOfTheirInput(t *testing.T) {
	for _, name := range hostNames() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := surveyOf(t, name)
			a, b := s.runs[0], s.runs[1]
			if a.manifest != nil && !bytes.Equal(a.manifest, b.manifest) {
				t.Errorf("the dumper wrote two different manifests from one host")
			}
			if a.report != b.report {
				t.Errorf("two runs printed different reports:\n%s", firstDiff(a.report, b.report))
			}
			fa, fb := tree(t, a.emit), tree(t, b.emit)
			for p := range union(fa, fb) {
				if fa[p] != fb[p] {
					t.Errorf("two runs emitted different %s", p)
				}
			}
		})
	}
}

func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		m[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func union(a, b map[string]string) map[string]bool {
	u := map[string]bool{}
	for k := range a {
		u[k] = true
	}
	for k := range b {
		u[k] = true
	}
	return u
}

func firstDiff(a, b string) string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(la) || i < len(lb); i++ {
		var x, y string
		if i < len(la) {
			x = la[i]
		}
		if i < len(lb) {
			y = lb[i]
		}
		if x != y {
			return fmt.Sprintf("line %d:\n  first:  %q\n  second: %q", i+1, x, y)
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// 2. Every name counted declarable is emitted.

var primLine = regexp.MustCompile(jdecl.PrimLine)

// emittedInFiles counts the primitives actually written, which is the number
// the report has to agree with — the files are what a program loads.
func emittedInFiles(t *testing.T, dir string) int {
	n := 0
	for p, body := range tree(t, dir) {
		if strings.HasSuffix(p, ".oro") {
			n += len(primLine.FindAllStringIndex(body, -1))
		}
	}
	return n
}

// num reads the first integer a pattern captures, and fails loudly when the
// report no longer says it: a reworded report must reword this test too.
func num(t *testing.T, report, pattern string) int {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(report)
	if m == nil {
		t.Fatalf("the report no longer matches %q", pattern)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEveryDeclarableNameIsEmitted(t *testing.T) {
	const declared = `declarable as a \(prim …\):\s+(\d+)`
	for _, name := range hostNames() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := surveyOf(t, name)
			r := s.runs[0].report
			emitted := num(t, r, `emitted (\d+) primitives`)
			if inFiles := emittedInFiles(t, s.runs[0].emit); inFiles != emitted {
				t.Errorf("the report says %d primitives were emitted and the files hold %d", emitted, inFiles)
			}
			// What each host's arithmetic is, stated rather than inferred: a
			// declarable name with no template must be COUNTED as having none,
			// and the Go generator adds its own constructors, which are ours
			// and not the host's surface.
			var want int
			var why string
			switch name {
			case "go":
				decl := num(t, r, declared)
				voids := num(t, r, `\((\d+) void with no argument`)
				merged := num(t, r, `(\d+) an alias's receiver merged`)
				ctors := num(t, r, `(\d+) get a generated constructor`)
				consts := num(t, r, `CONSTANTS: \d+ exported, (\d+) declarable`)
				want, why = decl-voids-merged+ctors+consts, fmt.Sprintf("%d declarable - %d voids - %d merged + %d constructors + %d constants",
					decl, voids, merged, ctors, consts)
			case "win32":
				want, why = num(t, r, declared), "declarable"
			case "jvm":
				decl := num(t, r, declared)
				voids := num(t, r, `(\d+) declarable names have no template`)
				want, why = decl-voids, fmt.Sprintf("%d declarable - %d voids", decl, voids)
			case "js":
				want, why = num(t, r, `DECLARABLE: (\d+) of`), "declarable"
			}
			if emitted != want {
				t.Errorf("emitted %d, and %s is %d: a name counted declarable and never emitted is a claim",
					emitted, why, want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 3. The published counts are the counts.

// The version each host was measured on. A manifest is the host's own account
// of itself, so a new toolchain is a new manifest and every number below has to
// be re-measured — and re-published, which is the part that has been skipped
// before. A mismatch FAILS rather than skipping, because a test that quietly
// stops running after an upgrade is a witness that cannot fail.
var measuredOn = map[string][2]string{
	"go":    {"go env GOVERSION", "go1.27.5"},
	"win32": {"", "WINDOWS SDK 10.0.26100.0"}, // the report's own first line
	"jvm":   {"java -version", `"17.0.12"`},
	"js":    {"node --version", "v26.12.1"},
}

// Each line is one a result document or CLAUDE.md quotes, with the document
// named. Runs of spaces are collapsed on both sides, so a column moving is not a
// finding and a number moving is.
var published = map[string][]string{
	"go": { // gomethods, interfaces.md §5, coercion, structlit, surveys-2026-09-10
		"CALLABLE SURFACE (func + method): 4932",
		"declarable as a (prim …): 4351 88.2%", // a Go array a table of a fixed length (fixedtable-2026-12-09),
		"usable by a program: 3007 61.0%",      // aliases resolved, manifests in release order (ls-2026-10-20)
		"method 3098 total 2867 declarable (92.5%) 1683 usable (54.3%)",
		"HOST TYPES A PROGRAM CAN OBTAIN: 566",
		"1646 candidate edges, 1461 accepted by the host",
		"701 struct types; 461 get a generated constructor",
		"237 have no exported field and get NOTHING",
		"52 types have BOTH",
		"USABLE GOES 2745 -> 3007 (+262)",
		// gostd-utf8-2026-09-13. A constant is a zero-argument pure prim whose
		// result is its own exact range, and these are what refuses the rest.
		"CONSTANTS: 2989 exported, 509 declarable", // +5 in the word or U: ADR 0026
		"constant of a named type 2430",
		"integer constant whose value is per-platform 50",
		"emitted 5300 primitives", // an alias's two receivers one module (golib-json-2026-11-28)
	},
	"win32": { // win32-2026-09-08, win32enum-2026-09-11, structval-2026-09-12; the universe
		// grew by 802 when the parser read STDAPI's shell and utility siblings and
		// CALLBACK (tinyretropad-2026-11-17); 14 typedefs more resolved when a
		// struct's pointer names were read (survey-2026-11-19)
		"FLAT C API: 12444",
		"declarable as a (prim …): 11344 91.2%",
		"callable by a program: 4498 36.1%",
		"and the call says it all: 4135 33.2%",
		"(widest is 17 arguments)",
		"ENUMS: 10137 enum type names; 6048 of them",
		"struct by value 144 1.2%",
		"floating point 31 0.2%",
		"emitted 11344 primitives",
		// structval-2026-09-12. The bucket that was the largest refusal at
		// 945, and what the ABI does with what is left of it.
		"STRUCT BY VALUE: 24 aggregate types across 144 refusals",
		"1/2/4/8 bytes — one register 12 80 7",
		"other — by reference / RCX 12 56 1",
		// And the ceiling nobody had measured: a callable name in a library
		// the link line does not name is a claim. linkline-2026-09-13 computes
		// the line from the declarations, and these are what that buys and
		// what it deliberately refuses.
		"by a library the target always links: 666 14.8%",
		"bound to ONE DLL by every library: 3312 73.6%",
		"refused: bound to two or more DLLs: 157 3.5%",
		"refused: only through an API set: 62 1.4%",
		"refused: listed and bound to no DLL: 17 0.4%",
		"in no import library at all: 284 6.3%",
		"CALLABLE AND IT LINKS, the model of 2026-09-08: 3978 32.0% of the flat API",
		// TODAY'S MODEL (survey-2026-11-19, canPass2): the arguments built since,
		// ADR 0129-0132, wide strings out, a struct counted where the target
		// declares it; TestTheSurveysModelCallsWhatTheTargetDeclares holds it to
		// the declarations
		"the model of 2026-09-08, wide strings out: 3279 26.4%",
		// a handle a kind of its own (ADR 0146, handle-2026-11-20): an _Out_
		// pointer to a handle is no word's cell, which no C call passes
		// MENUITEMINFOA declared (tablefield-2026-11-24), SHFILEOPSTRUCTA
		// (cstrings-2026-11-24), SHELLEXECUTEINFOA (optfield-2026-11-24): one
		// more by each; FILETIME, WIN32_FIND_DATAA, PAINTSTRUCT and LOGFONTA
		// (inlinearray-2026-11-29): 22 more together; the structs ADR 0200 declared, 39 more; and
		// 166 fewer, a pointer no longer a program's value, as an argument or a result
		// (finding 213, noaddress-2026-12-01); the SDK of hostpin-2026-12-01, and `far`, which meant nothing
		// the structs of the headers drafted off the SDK's metadata, 921 more; a buffer of MAX_PATH and a struct beside its size, read of the annotations (2026-12-24); the structs of the third round, 63 more (winthree-2026-12-24); of the fourth's and C's floats in layouts, 70 more (winfour, float-2026-12-24); gdi32's UTF-16 records, two more (wineight-2026-12-26); three written by hand, three more (winnine-2026-12-26); COM's objects, their texts and variants, 55 more (interfaces-2026-12-26); a certificate's context and its chain, by hand, 25 more (wintwelve-2026-12-27); the sixteenth round, two more (winsixteen-2026-12-29)
		"callable, structs the target declares: 5609 45.1%",
		"callable, every struct the SDK defines: 6030 48.5%",
		"CALLABLE AND IT LINKS, today's model: 4866 39.1% of the flat API",
	},
	"jvm": { // surveys-2026-09-10, corrected by tooling-2026-09-11; a variadic its array since jvmthrows-2026-12-11
		"4508 public types",
		"286 functional interfaces",
		"CALLABLE SURFACE (func + method + ctor): 38042",
		"declarable as a (prim …): 31047 81.6%",
		"usable by a program: 23213 61.0%",
		"java.lang.Object 1892 5.0%",
		"type not exported 965 2.5%",
		"3026 names mention one (8.0% of the surface)",
		"1872 are a member of a GENERIC CLASS",
		"1154 are a variable in the member's OWN signature",
		"emitted 31028 primitives",
		"4973 of them are OVERLOADS",
		"19 declarable names have no template",
		"10095 subsumption edges over 3225 subtypes",
	},
	"js": { // surveys-2026-09-10 as corrected 2026-09-11, re-measured on v26.12.1 (hostpin-2026-12-01)
		"DECLARABLE: 2365 of 2379 callable",
		"10 have a key the HOST accepts and OUR READER does not",
		"619 of 2365 callable members report arity ZERO (26.2%)",
		"emitted 2365 primitives",
	},
}

var spaces = regexp.MustCompile(`[ \t]+`)

func TestPublishedCountsAreTheCounts(t *testing.T) {
	for _, name := range hostNames() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := surveyOf(t, name)
			report := spaces.ReplaceAllString(s.runs[0].report, " ")
			v := measuredOn[name]
			got := report
			if v[0] != "" {
				argv := strings.Fields(v[0])
				cmd := exec.Command(argv[0], argv[1:]...)
				out, _ := cmd.CombinedOutput()
				got = string(out)
			}
			if !strings.Contains(got, v[1]) {
				t.Fatalf("the published %s counts were measured on %s and this host is not it — re-measure, "+
					"re-pin, and correct every document that quotes them:\n%s", name, v[1], got)
			}
			for _, line := range published[name] {
				if !strings.Contains(report, line) {
					t.Errorf("published %q, and the %s survey no longer says it", line, name)
				}
			}
			// A PIN SAYS A NUMBER HAS NOT MOVED, NOT THAT IT WAS RIGHT, and
			// the ABI-class rows read from a committed size table. A new SDK
			// can add a blocking aggregate the table does not cover, and the
			// report would then say "size not measured" — honest, and useless
			// as a finding. So the absence of that row is pinned too.
			if name == "win32" && strings.Contains(report, "size not measured") {
				t.Errorf("an aggregate blocks an entry point and has no measured size; " +
					"regenerate with `go run gauntlet/stdlib/win32.go -sizes " +
					"gauntlet/stdlib/win32-sizes.txt`")
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 4. The acceptance programs run.

// A program, the generated files it needs, and what the host must print.
type accept struct {
	host   string            // the survey that generates its declarations
	target string            // the cmd/build target
	layer  string            // where in the project the generated files go
	files  map[string]string // project-relative path -> generated file
	flags  []string
	want   []string
	// An APPLICATION rather than a one-file witness: its sources (repo-relative,
	// the entry first), its command line ("{proj}" is the project directory),
	// and any input files it reads. Empty for the twelve acceptance programs.
	srcs   []string
	args   []string
	inputs map[string]string
	// stamp, when set, is every input's modification time, files and the
	// directories that hold them, set deepest first so that making a file does
	// not move its directory's (ls). wantFn, when set, computes the expected
	// lines from the project once its inputs are written, by hand-written Go:
	// what the platform says of a directory, its size, is the platform's.
	stamp  time.Time
	wantFn func(proj string) []string
	// refuse, when set, is a program that must NOT build: the refusal must
	// name it, and a build is the failure (a refusal test states its reason).
	refuse string
}

// duTree is du's input: files at several depths, one empty, and an empty
// directory's worth of nesting (a/b/c holds only z).
var duTree = map[string]string{
	"tree/x.txt":     "hello",
	"tree/a/y.bin":   "0123456789",
	"tree/a/b/c/z":   "abc",
	"tree/d/empty":   "",
	"tree/d/e/f.txt": "seventeen bytes!\n",
}

// lsTree is ls's input: entries at several depths, in name order across
// directories (a's subtree, b and b2, before d), and an empty file.
var lsTree = map[string]string{
	"tree/x.txt":     "hello",
	"tree/a/y.bin":   "0123456789",
	"tree/a/b/c/z":   "abc",
	"tree/a/b2/q":    "q",
	"tree/d/empty":   "",
	"tree/d/e/f.txt": "seventeen bytes!\n",
}

// lsStamp is every ls input's modification time: an instant whose rendering in
// UTC is known, 2026-03-04 05:06.
var lsStamp = time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)

// lsReference is what `ls PATH` must print, from ls's definition in
// hand-written Go: the tree's pre-order over directories, each listing whole and
// in name order, a line the FileInfo's mode, size and UTC time to the minute.
func lsReference(path string) []string {
	var out []string
	line := func(info os.FileInfo, name string) {
		out = append(out, fmt.Sprintf("%s %10d %s %s", info.Mode().String(), info.Size(),
			info.ModTime().UTC().Format("2006-01-02 15:04"), name))
	}
	var list func(dir string, first bool)
	list = func(dir string, first bool) {
		if !first {
			out = append(out, "")
		}
		out = append(out, dir+":")
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			info, err := e.Info()
			if err != nil {
				out = append(out, "? "+e.Name())
				continue
			}
			line(info, e.Name())
		}
		for _, e := range ents {
			if e.IsDir() {
				list(filepath.Join(dir, e.Name()), false)
			}
		}
	}
	info, err := os.Lstat(path)
	switch {
	case err != nil:
		out = append(out, fmt.Sprint("ls: ", err))
	case info.IsDir():
		list(path, true)
	default:
		line(info, path)
	}
	return out
}

// duReference is what `du tree` must print, from du's definition rather than
// anything this repository compiles: the bytes are the sum of the files'
// lengths, the files are counted, and the directories are the root and every
// distinct directory on a file's path below it.
func duReference(tree map[string]string) []string {
	bytes, files := 0, 0
	dirs := map[string]bool{"tree": true}
	for name, body := range tree {
		bytes += len(body)
		files++
		for d := filepath.Dir(name); d != "tree" && d != "."; d = filepath.Dir(d) {
			dirs[d] = true
		}
	}
	return []string{fmt.Sprintf("%d bytes in %d files and %d directories", bytes, files, len(dirs))}
}

// tallyReference is what `tally PATTERN FILE` must print, computed by
// HAND-WRITTEN Go rather than by anything this repository compiles: capture group
// 1 (or the whole match) of every matching line, counted, most frequent first,
// ties in ascending byte order. A group that takes no part is "" — Go's answer,
// and the one the JVM binding had to be taught (tally-2026-09-11).
func tallyReference(text, pattern string) []string {
	re := regexp.MustCompile(pattern)
	count := map[string]int{}
	for _, line := range strings.Split(text, "\n") {
		m := re.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		v := m[0]
		if len(m) > 1 {
			v = m[1]
		}
		count[v]++
	}
	var vs []string
	for v := range count {
		vs = append(vs, v)
	}
	sort.Slice(vs, func(i, j int) bool { return byCountThenValue(count, vs[i], vs[j]) })
	var out []string
	for _, v := range vs {
		out = append(out, fmt.Sprintf("%d\t%s", count[v], v))
	}
	return out
}

func byCountThenValue(count map[string]int, a, b string) bool {
	if count[a] != count[b] {
		return count[a] > count[b]
	}
	return a < b
}

func acceptance() map[string]accept {
	gomod, err := os.Stat(filepath.Join(root, "go.mod"))
	size := "?"
	if err == nil {
		size = strconv.FormatInt(gomod.Size(), 10)
	}
	checked := []string{"-checked"}
	// THE APPLICATION: examples/tally, one core over six host operations, bound on
	// each host by generated declarations — assessment-2026-09-11 item 3. Two
	// inputs: a sample access log, and the one place the hosts DIVERGED, an
	// optional group that takes no part (Go "", the JVM null).
	logText := ""
	if b, err := os.ReadFile(filepath.Join(root, "examples", "tally", "access.log")); err == nil {
		logText = string(b)
	}
	const logPat = `"[A-Z]+ ([^ ?]*)`
	const optText, optPat = "ab\nb\n", `(a)?b`
	tallyOn := func(host, target, binding string, files map[string]string) []accept {
		// ONE PROGRAM, TWO HOSTS. `tally.oro` is the entry on both; the host's six
		// operations are a `(provides TARGET tallyhost …)` fragment in tallyhost/ beside it,
		// which is `D_T` (target-system.md §6.2, dt-2026-09-16).
		srcs := []string{"examples/tally/tally.oro", "examples/tally/" + binding}
		return []accept{
			{host: host, target: target, layer: "tg", files: files, srcs: srcs,
				args: []string{logPat, "examples/tally/access.log"}, want: tallyReference(logText, logPat)},
			{host: host, target: target, layer: "tg", files: files, srcs: srcs,
				inputs: map[string]string{"opt.txt": optText},
				args:   []string{optPat, "{proj}/opt.txt"}, want: tallyReference(optText, optPat)},
		}
	}
	goTally := tallyOn("go", "go", "tallyhost/go.oro", map[string]string{
		"tg/go/regexp-gen.oro": "regexp.oro", "tg/go/strings-gen.oro": "strings.oro",
		"tg/go/strconv-gen.oro": "strconv.oro"})
	jvmTally := tallyOn("jvm", "java", "tallyhost/java.oro", map[string]string{
		"tg/java/regex-gen.oro": "java/util/regex.oro", "tg/java/lang-gen.oro": "java/lang.oro"})
	return map[string]accept{
		"tally-go":            goTally[0],
		"tally-go-optional":   goTally[1],
		"tally-java":          jvmTally[0],
		"tally-java-optional": jvmTally[1],
		// Win32: a seven-argument call with a NULL, a void statement, a SIGNED
		// result — the one that could fail and did (win32enum-2026-09-11) — and
		// an enum whose two values must give two different errors. None needs
		// `-checked`: each result is declared with its C type's range, which the
		// decision reads (mastretire-2026-11-03); on MASM every one did.
		"wide-call": {host: "win32", target: "windows", layer: "tg", want: []string{"6", "87"},
			files: map[string]string{"tg/windows/restartmanager.oro": "restartmanager.oro", "tg/windows/http.oro": "http.oro"}},
		"void-stmt": {host: "win32", target: "windows", layer: "tg", want: []string{"1"},
			files: map[string]string{"tg/windows/fileapi.oro": "fileapi.oro", "tg/windows/errhandlingapi.oro": "errhandlingapi.oro"}},
		"signed-result": {host: "win32", target: "windows", layer: "tg", want: []string{"1", "79"},
			files: map[string]string{"tg/windows/winbase.oro": "winbase.oro"}},
		"enum-param": {host: "win32", target: "windows", layer: "tg", want: []string{"0", "122", "87"},
			files: map[string]string{"tg/windows/heapapi.oro": "heapapi.oro"}},
		// And a parameter written `TYPE *name`, which the survey read as a
		// value by value: `IsBadReadPtr(NULL, 1)` is TRUE and
		// `IsBadReadPtr(NULL, 0)` is FALSE, so one declaration gives two
		// answers and the program cannot be right by accident
		// (structval-2026-09-12).
		"pointer-param": {host: "win32", target: "windows", layer: "tg", want: []string{"1", "0"},
			files: map[string]string{"tg/windows/winbase.oro": "winbase.oro"}},
		// And a language string as Win32's C string: lstrlenA of a literal, a
		// `string_of` and a `++` is each one's length in bytes (λ is two), which
		// holds exactly when the target writes the NUL after a string's bytes
		// (docs/spec/llvm.md §4, mastretire-2026-11-03).
		"c-string": {host: "win32", target: "windows", layer: "tg", want: []string{"5", "2", "5"},
			files: map[string]string{"tg/windows/winbase.oro": "winbase.oro"}},
		// And a string holding a NUL, refused at the C-string parameter: ν's
		// kernel is the domain (ADR 0091).
		"c-string-refused": {host: "win32", target: "windows", layer: "tg", refuse: "nulfree",
			files: map[string]string{"tg/windows/winbase.oro": "winbase.oro"}},
		// And the process's code page, which the `A` functions read a string's
		// bytes in: UTF-8, 65001, by the manifest the target embeds.
		"code-page": {host: "win32", target: "windows", layer: "tg", want: []string{"65001"},
			files: map[string]string{"tg/windows/winnls.oro": "winnls.oro"}},
		// And two libraries the target does not link by default, reached only
		// because a generated declaration says `(lib "…")` and the link line is
		// computed from what the program calls (linkline-2026-09-13). Against
		// the old constant line this does not build at all.
		// TINYRETROPAD'S CALLS BY HEADER (ADR 0126), from the hand declarations
		// alone, on both members of the family: what the same calls print from
		// C on each triple, run before the program was written.
		"trp-surface": {host: "win32", target: "windows", layer: "tg", want: trpSurface},
		"trp-surface-i686": {host: "win32", target: "windows32", layer: "tg", want: trpSurface,
			srcs: []string{"gauntlet/stdlib/acceptance/trp-surface.oro"}},
		"link-line": {host: "win32", target: "windows", layer: "tg", want: []string{"1", "0", "12", "28"},
			files: map[string]string{"tg/windows/winuser.oro": "winuser.oro", "tg/windows/securitybaseapi.oro": "securitybaseapi.oro"}},
		// A WHOLE PACKAGE, unicode/utf8: every function and every constant,
		// each called with a value the program computed rather than a literal
		// (gostd-utf8-2026-09-13). The expected lines are computed by the real
		// package, not copied from a run. Its declarations are written BY HAND
		// in targets/go/unicode/utf8.oro, so no generated file is supplied; the
		// survey still runs, because TestHandDeclarationsAgreeWithTheHost
		// checks those declarations against what it spells.
		"unicode-utf8": {host: "go", target: "go", layer: "tg", flags: checked, want: utf8Reference()},
		// A SECOND WHOLE PACKAGE by hand, encoding/hex: each section of the
		// program is a law of the package's algebra (hex-2026-09-14 §1), its
		// streams writing files through the hand os and io.
		"encoding-hex": {host: "go", target: "go", layer: "tg", flags: checked, want: hexReference()},
		// A THIRD, strconv, and the first whose integers are the host's own
		// (ADR 0026): ParseUint's result is a uint64, and the program divides it
		// and sums its digits in a machine word (strconv-2026-09-22).
		"strconv": {host: "go", target: "go", layer: "tg", flags: checked, want: strconvReference()},
		// THE GO STANDARD LIBRARY, package by package (golib_test.go): each a
		// program whose sections are its package's laws, the host the oracle.
		"path":            {host: "go", target: "go", layer: "tg", flags: checked, want: pathReference()},
		"path-filepath":   {host: "go", target: "go", layer: "tg", flags: checked, want: filepathReference()},
		"hash":            {host: "go", target: "go", layer: "tg", flags: checked, want: hashReference()},
		"encoding":        {host: "go", target: "go", layer: "tg", flags: checked, want: encodingReference()},
		"byte-order":      {host: "go", target: "go", layer: "tg", flags: checked, want: byteOrderReference()},
		"unicode":         {host: "go", target: "go", layer: "tg", flags: checked, want: unicodeReference()},
		"bytes":           {host: "go", target: "go", layer: "tg", flags: checked, want: bytesReference()},
		"io-at":           {host: "go", target: "go", layer: "tg", flags: checked, want: ioAtReference()},
		"seq":             {host: "go", target: "go", layer: "tg", flags: checked, want: seqReference()},
		"split-func":      {host: "go", target: "go", layer: "tg", flags: checked, want: splitFuncReference()},
		"bufio-rest":      {host: "go", target: "go", layer: "tg", flags: checked, want: bufioRestReference()},
		"os-rest":         {host: "go", target: "go", layer: "tg", flags: checked, want: osRestReference()},
		"time":            {host: "go", target: "go", layer: "tg", flags: checked, want: timeReference()},
		"regexp":          {host: "go", target: "go", layer: "tg", flags: checked, want: regexpReference()},
		"crypto":          {host: "go", target: "go", layer: "tg", flags: checked, want: cryptoReference()},
		"sort-rand":       {host: "go", target: "go", layer: "tg", flags: checked, want: sortRandReference()},
		"records":         {host: "go", target: "go", layer: "tg", flags: checked, want: recordsReference()},
		"url":             {host: "go", target: "go", layer: "tg", flags: checked, want: urlReference()},
		"io-fs":           {host: "go", target: "go", layer: "tg", flags: checked, want: fsReference()},
		"json-mime":       {host: "go", target: "go", layer: "tg", flags: checked, want: jsonMimeReference()},
		"math":            {host: "go", target: "go", layer: "tg", flags: checked, want: mathReference()},
		"compress":        {host: "go", target: "go", layer: "tg", flags: checked, want: compressReference()},
		"log":             {host: "go", target: "go", layer: "tg", flags: checked, want: logReference()},
		"exec-user":       {host: "go", target: "go", layer: "tg", flags: checked, want: execUserReference()},
		"image":           {host: "go", target: "go", layer: "tg", flags: checked, want: imageReference()},
		"cipher":          {host: "go", target: "go", layer: "tg", flags: checked, want: cipherReference()},
		"suffixarray":     {host: "go", target: "go", layer: "tg", flags: checked, want: suffixarrayReference()},
		"pem":             {host: "go", target: "go", layer: "tg", flags: checked, want: pemReference()},
		"ring":            {host: "go", target: "go", layer: "tg", flags: checked, want: ringReference()},
		"list":            {host: "go", target: "go", layer: "tg", flags: checked, want: listReference()},
		"netip":           {host: "go", target: "go", layer: "tg", flags: checked, want: netipReference()},
		"netip6":          {host: "go", target: "go", layer: "tg", flags: checked, want: netip6Reference()},
		"zip":             {host: "go", target: "go", layer: "tg", flags: checked, want: zipReference()},
		"tar":             {host: "go", target: "go", layer: "tg", flags: checked, want: tarReference()},
		"ecdsa":           {host: "go", target: "go", layer: "tg", flags: checked, want: ecdsaReference()},
		"rsa":             {host: "go", target: "go", layer: "tg", flags: checked, want: rsaReference()},
		"mlkem":           {host: "go", target: "go", layer: "tg", flags: checked, want: mlkemReference()},
		"palette":         {host: "go", target: "go", layer: "tg", flags: checked, want: paletteReference()},
		"multipart":       {host: "go", target: "go", layer: "tg", flags: checked, want: multipartReference()},
		"uuid":            {host: "go", target: "go", layer: "tg", flags: checked, want: uuidReference()},
		"ed25519":         {host: "go", target: "go", layer: "tg", flags: checked, want: ed25519Reference()},
		"ecdh":            {host: "go", target: "go", layer: "tg", flags: checked, want: ecdhReference()},
		"hkdf":            {host: "go", target: "go", layer: "tg", flags: checked, want: hkdfReference()},
		"mathbig":         {host: "go", target: "go", layer: "tg", flags: checked, want: mathbigReference()},
		"mathbigrat":      {host: "go", target: "go", layer: "tg", flags: checked, want: mathbigratReference()},
		"des":             {host: "go", target: "go", layer: "tg", flags: checked, want: desReference()},
		"quotedprintable": {host: "go", target: "go", layer: "tg", flags: checked, want: quotedprintableReference()},
		"rc4":             {host: "go", target: "go", layer: "tg", flags: checked, want: rc4Reference()},
		"gif":             {host: "go", target: "go", layer: "tg", flags: checked, want: gifReference()},
		"textlaws":        {host: "go", target: "go", layer: "tg", flags: checked, want: textlawsReference()},
		"jpeg":            {host: "go", target: "go", layer: "tg", flags: checked, want: jpegReference()},
		"pbkdf2":          {host: "go", target: "go", layer: "tg", flags: checked, want: pbkdf2Reference()},
		"mail":            {host: "go", target: "go", layer: "tg", flags: checked, want: mailReference()},
		// encoding/binary's varint half: a prefix-free code over U and the
		// zig-zag bijection, with a reader from the generated strings file.
		"encoding-binary": {host: "go", target: "go", layer: "tg", flags: checked, want: binaryReference(),
			files: map[string]string{"tg/go/strings-gen.oro": "strings.oro"}},
		// math/bits, the words ADR 0026 built: measures, permutations, and the
		// double word, with long division proven through Rem64's ensures.
		"math-bits": {host: "go", target: "go", layer: "tg", flags: checked, want: bitsReference()},
		// Go: a method, a coercion to an interface, and a nested struct literal.
		// The generated files go under tg/ and under a name that is not the
		// module's, because the source's directory is also the LIBRARY path —
		// and os-methods' own recipe put its file at go/os.oro, where `(use
		// go/os)` finds it as a module and reads it with the wrong grammar. The
		// README said so for io-reader, and the recipe beside it had not been run
		// since; this test is the first thing that ran it.
		// The hand os nearer than a stale generated one it is given: lib/os's
		// WriteFile calls the hand go/os.WriteFile at an integer mode
		// (TestTheHandLayerIsNearerThanTheGenerated plants the other order).
		"hand-nearer": {host: "go", target: "go", layer: "tg", want: []string{"6"},
			files: map[string]string{"tg/go/os-gen.oro": "os.oro"}},
		"os-methods": {host: "go", target: "go", layer: "tg", want: []string{"64"}},
		"io-reader":  {host: "go", target: "go", layer: "tg", want: []string{size}},
		// THE ERROR MODEL against the HAND os, with no generated layer: Open a
		// sum, Read a partial success, Close succeeding with nothing
		// (spec/errors.md §4, sumrep-2026-10-06).
		"errors-os": {host: "go", target: "go", layer: "tg", want: []string{"64"}},
		// A VARIADIC OVER ONE TYPE as one function of a table, spread into Go's
		// call: strings.NewReplacer, io.MultiReader, io.MultiWriter, each at a
		// non-empty and the empty length. The lines are what the same calls
		// print from hand-written Go (variadic-2026-10-08).
		// A DIRECTORY WALK, program first for os.ReadDir, io/fs and path/filepath
		// (examples/os/du.oro): a tree of known files, and the totals its
		// definition gives (duReference).
		"du": {host: "go", target: "go", layer: "tg", srcs: []string{"examples/os/du.oro"},
			args: []string{"{proj}/tree"}, inputs: duTree, want: duReference(duTree)},
		// A LISTING, program first for os.Lstat, FileInfo.ModTime, FileMode.String
		// and time (examples/os/ls.oro): a tree stamped with one instant, and what
		// ls's definition prints of it in hand-written Go (lsReference).
		"ls": {host: "go", target: "go", layer: "tg", srcs: []string{"examples/os/ls.oro"},
			args: []string{"{proj}/tree"}, inputs: lsTree, stamp: lsStamp,
			wantFn: func(proj string) []string { return lsReference(proj + "/tree") }}, // the argument as given
		"variadic": {host: "go", target: "go", layer: "tg", want: []string{
			"a&lt;b &amp; c&gt;d", "111", "21", "unchanged", "x&lt;y", "7 true",
			"concat true", "0 true", "twice", "twice", "6 true",
			"1+2=3", "7-x-true", "1 2 3 4 5", "line", "12z"}},
		// GO STORES THROUGH A CELL'S ADDRESS: Sscan, Sscanln and Sscanf into
		// (out τ) cells and into cells in scope, a short scan leaving a cell
		// as it was. The lines are what the same calls print from hand-written
		// Go (outcells-2026-10-09).
		"fmt-scan": {host: "go", target: "go", layer: "tg", want: []string{
			"42 ana 7 3 true", "42 ana 0 2 false", "3 -4 2 true", "9 keep 1 false"}},
		"struct-literal": {host: "go", target: "go", layer: "tg", want: []string{"8", "4"},
			files: map[string]string{"tg/go/image-gen.oro": "image.oro"}},
		// A DECLARATION OVER SETS, applied to one: errors.AsType at
		// *strconv.NumError, its instance made at compile time, Go's comma-ok
		// read as the option, and a static λ passing a set on
		// (spec/typevalues.md, ADR 0063).
		"errors-astype": {host: "go", target: "go", layer: "tg", want: errorsAsTypeReference()},
		// The JVM: 30 is what `new java.util.Random(42).nextInt(100)` prints —
		// the host's answer, not ours.
		"jvm-object": {host: "jvm", target: "java", layer: "tg", want: []string{"a, b, c", "30"},
			files: map[string]string{"tg/java/java-util-gen.oro": "java/util.oro", "tg/java/java-lang-gen.oro": "java/lang.oro"}},
		// JavaScript: the single dot is `path.join()`, all the generated
		// declaration can call because the host reported arity 0.
		"js-shape": {host: "js", target: "js", layer: "tg", want: []string{"7", "ABC", "."},
			files: map[string]string{"tg/js/global-gen.oro": "global.oro", "tg/js/path-gen.oro": "path.oro"}},
	}
}

// What each target's artifact is called and how it runs — the differential
// suite's table, for the same reasons: Windows will not exec a file without
// `.exe`, node will not load one without `.mjs`, and javac writes a directory.
var artifact = map[string]struct {
	name string
	run  func(o string) []string
}{
	"go":        {"out.exe", func(o string) []string { return []string{o} }},
	"windows":   {"out.exe", func(o string) []string { return []string{o} }},
	"windows32": {"out.exe", func(o string) []string { return []string{o} }},
	"js":        {"out.mjs", func(o string) []string { return []string{"node", o} }},
	"java":      {"classes", func(o string) []string { return []string{"java", "-cp", o, "Main"} }},
}

var (
	buildOnce sync.Once
	buildBin  string
	buildErr  error
)

func oroBuild(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		buildBin = filepath.Join(scratch, "oro-build.exe")
		_, buildErr = command(root, "go", "build", "-tags", "tree", "-o", buildBin, "./cmd/oro")
	})
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	return buildBin
}

// plantGeneratedNearer layers the generated declarations over the hand ones,
// the order before golibos-2026-11-28: encoding-hex is then refused, the
// generated os's WriteFile taking an fs_FileMode where lib/os's Go cell passes
// the hand declaration's integer.
var plantGeneratedNearer bool

func TestAcceptanceProgramsRun(t *testing.T) {
	progs := acceptance()
	var names []string
	for n := range progs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		a := progs[name]
		t.Run(name, func(t *testing.T) { runAccept(t, name, a) })
	}
}

// THE HAND LAYER IS NEARER THAN THE GENERATED ONE (golibos-2026-11-28): under the
// old order the generated os replaces the hand one that lib/os's Go cells are
// written against (WriteFile's mode an fs_FileMode where the cell passes an
// integer, File.ReadAt's results another shape, WriteFile no promise to leave its
// data as it was), and hand-nearer is refused in an os/host cell; in the
// hand-first order it builds and runs.
func TestTheHandLayerIsNearerThanTheGenerated(t *testing.T) {
	a, ok := acceptance()["hand-nearer"]
	if !ok {
		t.Fatal("no hand-nearer case")
	}
	plantGeneratedNearer = true
	defer func() { plantGeneratedNearer = false }()
	// the old compiler meets os/host.ReadAt's results of another shape first; the evaluator, which decides a claim at its
	// calls, the generated WriteFile, which does not say it leaves its data as it was (ADR 0191) where the hand one does
	a.refuse, a.want = "os/host.|`go/os`.WriteFile is a table the call may write", nil
	runAccept(t, "hand-nearer", a)
}

func runAccept(t *testing.T, name string, a accept) {
	{
		{
			if a.target == "windows" && runtime.GOOS != "windows" {
				t.Skip("the windows target builds and runs only on Windows")
			}
			s := surveyOf(t, a.host)
			bin := oroBuild(t)
			proj := t.TempDir()
			for dst, src := range a.files {
				b, err := os.ReadFile(filepath.Join(s.runs[0].emit, src))
				if err != nil {
					t.Fatalf("the %s survey did not generate %s: %v", a.host, src, err)
				}
				p := filepath.Join(proj, filepath.FromSlash(dst))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			srcs := a.srcs
			if len(srcs) == 0 {
				srcs = []string{"gauntlet/stdlib/acceptance/" + name + ".oro"}
			}
			// each source at its place relative to the entry's directory: a
			// fragment is read only in its module's package (ADR 0184), so tally's
			// tallyhost/go.oro stays under tallyhost/
			for _, s := range srcs {
				b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(s)))
				if err != nil {
					t.Fatal(err)
				}
				rel, err := filepath.Rel(filepath.Dir(filepath.FromSlash(srcs[0])), filepath.FromSlash(s))
				if err != nil {
					t.Fatal(err)
				}
				dst := filepath.Join(proj, rel)
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(dst, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for n, body := range a.inputs {
				// An input may sit in a directory of its own (du's tree).
				if err := os.MkdirAll(filepath.Dir(filepath.Join(proj, n)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(proj, n), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if !a.stamp.IsZero() {
				// Every input and every directory above it, deepest first.
				paths := map[string]bool{}
				for n := range a.inputs {
					for p := n; p != "." && p != ""; p = filepath.Dir(p) {
						paths[p] = true
					}
				}
				var ps []string
				for p := range paths {
					ps = append(ps, p)
				}
				sort.Slice(ps, func(i, j int) bool {
					di, dj := strings.Count(ps[i], "/"), strings.Count(ps[j], "/")
					if di != dj {
						return di > dj
					}
					return ps[i] < ps[j]
				})
				for _, p := range ps {
					if err := os.Chtimes(filepath.Join(proj, p), a.stamp, a.stamp); err != nil {
						t.Fatal(err)
					}
				}
			}
			src := filepath.Join(proj, filepath.Base(srcs[0]))
			// The layer is NAMED on the command line, so it must exist (emit.SearchPath)
			// even for a program that supplies no generated file into it.
			if err := os.MkdirAll(filepath.Join(proj, a.layer), 0o755); err != nil {
				t.Fatal(err)
			}
			// THE HAND DECLARATIONS ARE THE AUTHORITY: targets/ is the nearer layer,
			// so where both declare a name the hand one wins, and a generated file
			// only adds names no hand file declares (hamza, 2026-11-28: "generated
			// shouldn't stop a handwritten from working"). In the other order a
			// stale generated os.oro replaced the hand os under every case that
			// supplied it, and a library cell calling go/os.WriteFile met the
			// generated mode type (golibos-2026-11-28).
			layers := filepath.Join(root, "targets") + string(os.PathListSeparator) + filepath.Join(proj, a.layer)
			if plantGeneratedNearer {
				layers = filepath.Join(proj, a.layer) + string(os.PathListSeparator) + filepath.Join(root, "targets")
			}
			out := filepath.Join(proj, artifact[a.target].name)
			argv := append([]string{bin, "build", "-root=" + root}, a.flags...)
			argv = append(argv, "-target="+a.target, "-layers", layers, "-o", out, src)
			_, err := command(root, argv...)
			if a.refuse != "" {
				named := false
				for _, r := range strings.Split(a.refuse, "|") { // one reason per compiler until step 5(e) deletes the old one
					named = named || err != nil && strings.Contains(err.Error(), r)
				}
				if !named {
					t.Fatalf("want the build refused naming %q, got %v", a.refuse, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			// Run from the repository root: os-methods and io-reader read go.mod.
			cmdline := artifact[a.target].run(out)
			for _, arg := range a.args {
				cmdline = append(cmdline, strings.ReplaceAll(arg, "{proj}", proj))
			}
			got, err := command(root, cmdline...)
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			lines := strings.Split(strings.TrimRight(strings.ReplaceAll(string(got), "\r\n", "\n"), "\n"), "\n")
			want := a.want
			if a.wantFn != nil {
				want = a.wantFn(proj)
			}
			if strings.Join(lines, "\n") != strings.Join(want, "\n") {
				t.Errorf("printed %q, and the host's answer is %q", lines, want)
			}
		}
	}
}

// utf8Reference is unicode-utf8.oro's expected output, computed by calling the
// real unicode/utf8 in the order the program does. It is hand-written Go and
// never a copy of a run, so a wrong declaration or a wrong conversion shows up
// as a difference from the HOST rather than as agreement with ourselves.
func utf8Reference() []string {
	var out []string
	p := func(v any) { out = append(out, fmt.Sprint(v)) }
	acc := []byte{104}
	for _, r := range []rune{104, 233, 26085, 128578, -1, 55296, 1114112} {
		p(utf8.RuneLen(r))
		p(utf8.ValidRune(r))
		b := make([]byte, 4)
		p(utf8.EncodeRune(b, r))
		p(b)
		acc = utf8.AppendRune(acc, r)
	}
	pair := func(r rune, n int) { p(r); p(n); p(int(r) + n) }
	p(acc)
	p(utf8.RuneCount(acc))
	p(utf8.Valid(acc))
	p(utf8.FullRune(acc))
	pair(utf8.DecodeRune(acc))
	pair(utf8.DecodeLastRune(acc))
	starts := 0
	for _, x := range acc {
		if utf8.RuneStart(x) {
			starts++
		}
	}
	p(starts)
	s := string(acc)
	p(utf8.RuneCountInString(s))
	p(utf8.ValidString(s))
	p(utf8.FullRuneInString(s))
	pair(utf8.DecodeRuneInString(s))
	pair(utf8.DecodeLastRuneInString(s))
	bad := []byte{240, 159, 153}
	p(utf8.FullRune(bad))
	p(utf8.Valid(bad))
	p(utf8.RuneCount(bad))
	pair(utf8.DecodeRune(bad))
	p(utf8.ValidString(string(bad)))
	p(utf8.FullRuneInString(string(bad)))
	p(utf8.RuneCountInString(string(bad)))
	p(utf8.MaxRune)
	p(utf8.RuneError)
	p(utf8.RuneSelf)
	p(utf8.UTFMax)
	p(utf8.ValidRune(utf8.MaxRune + 1))
	p(utf8.RuneLen(utf8.RuneError))
	return out
}

// hexReference is encoding-hex.oro's expected output, computed by the real
// encoding/hex in the order the program prints. Output is collected as the
// program's is — Println and Print into one text, split into lines — because
// a dump is several lines in one string. The streams write to an in-memory
// buffer where the program writes to a file; the host calls are the same.
func hexReference() []string {
	var b strings.Builder
	p := func(v any) { fmt.Fprintln(&b, v) }
	src := make([]byte, 21)
	for i := range src {
		src[i] = byte(94 + (37*i)%95)
	}
	// The encoded buffer is bound first, so its count prints first.
	enc := make([]byte, 2*len(src))
	p(hex.Encode(enc, src))
	p(len(src))
	p(hex.EncodedLen(len(src)))
	p(hex.DecodedLen(hex.EncodedLen(len(src))))
	p(string(enc))
	p(hex.EncodeToString(src))
	// G∘H = id, into fresh storage and into a buffer.
	back, err := hex.DecodeString(hex.EncodeToString(src))
	p(back)
	p(err == nil)
	dec := make([]byte, len(enc)/2)
	n, err := hex.Decode(dec, enc)
	p(n)
	p(err == nil)
	p(dec)
	// H∘G is a projection.
	x, _ := hex.DecodeString("DEADbeef00FF")
	p(x)
	p(hex.EncodeToString(x))
	// Off its domain, the prefix of whole pairs.
	d3 := make([]byte, 3)
	n, err = hex.Decode(d3, []byte("0102zz"))
	p(n)
	p(err)
	p(d3)
	x, err = hex.DecodeString("abcg12")
	p(x)
	p(err)
	x, err = hex.DecodeString("abc")
	p(x)
	p(err)
	// One buffer threaded through both append forms.
	acc, err := hex.AppendDecode(hex.AppendEncode([]byte{62}, src), enc)
	p(err == nil)
	p(acc)
	fmt.Fprint(&b, hex.Dump(src))
	// The streams. The dumper is never closed, as in the program.
	var w bytes.Buffer
	n, _ = io.WriteString(hex.NewEncoder(&w), string(src))
	p(n)
	p(w.String())
	r, err := io.ReadAll(hex.NewDecoder(strings.NewReader(w.String())))
	p(r)
	p(err == nil)
	var dw bytes.Buffer
	d := hex.Dumper(&dw)
	n, _ = io.WriteString(d, string(src))
	p(n)
	p(d.Close() == nil)
	p(dw.String())
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

// errorsAsTypeReference is errors-astype.oro's expected output, computed by the
// real errors and strconv packages in the order the program prints.
func errorsAsTypeReference() []string {
	var b strings.Builder
	p := func(v any) { fmt.Fprintln(&b, v) }
	look := func(e error) {
		if n, ok := errors.AsType[*strconv.NumError](e); ok {
			p(n.Func)
			p(n.Num)
			switch {
			case errors.Is(n.Err, strconv.ErrSyntax):
				p("syntax")
			case errors.Is(n.Err, strconv.ErrRange):
				p("range")
			default:
				p("another cause")
			}
		} else {
			p("not a NumError")
		}
		if c := errors.Unwrap(e); c != nil {
			p(c)
		} else {
			p("a leaf")
		}
		_, ok := errors.AsType[*strconv.NumError](e)
		p(ok)
	}
	for _, s := range []string{"12x", "99999999999999999999", "42"} {
		if v, e := strconv.ParseInt(s, 10, 64); e == nil {
			p(v)
		} else {
			look(e)
		}
	}
	look(errors.New("not a number at all"))
	return strings.Split(strings.TrimSpace(b.String()), "\n")
}

// strconvReference is strconv.oro's expected output, computed by the real
// strconv in the order the program prints.
func strconvReference() []string {
	var b strings.Builder
	p := func(v any) { fmt.Fprintln(&b, v) }
	top := func(i int64) int64 { return 9223372036854775807 - i }
	bottom := func(i int64) int64 { return -9223372036854775808 + i }
	roundtrip := func(x int64, base int) {
		y, e := strconv.ParseInt(strconv.FormatInt(x, base), base, 64)
		p(strconv.FormatInt(x, base))
		p(x == y)
		p(e == nil)
	}
	roundtrip(top(0), 10)
	roundtrip(top(0), 2)
	roundtrip(bottom(0), 16)
	roundtrip(bottom(5), 36)
	roundtrip(0, 10)
	digitsum := func(x uint64) int {
		s := 0
		for ; x != 0; x /= 10 {
			s += int(x % 10)
		}
		return s
	}
	for _, i := range []uint64{0, 7} {
		y, e := strconv.ParseUint(strconv.FormatUint(18446744073709551615-i, 10), 10, 64)
		p(strconv.FormatUint(18446744073709551615-i, 16))
		p(strconv.FormatUint(y, 10))
		p(e == nil)
		p(y / 1000000000000)
		p(digitsum(y))
	}
	v, e := strconv.ParseInt("9223372036854775808", 10, 64)
	p(v)
	p(e)
	v, e = strconv.ParseInt("-9223372036854775809", 10, 64)
	p(v)
	p(e)
	u, e := strconv.ParseUint("18446744073709551616", 10, 64)
	p(strconv.FormatUint(u, 10))
	p(e)
	n, e := strconv.Atoi(strconv.Itoa(int(top(12345))))
	p(int64(n) == top(12345))
	p(e == nil)
	n, e = strconv.Atoi("12a")
	p(n)
	p(e)
	p(strconv.Quote("tab\there, \"quoted\", é"))
	p(strconv.QuoteToASCII("é"))
	p(strconv.QuoteRune(900 + 45))
	q, e := strconv.Unquote(strconv.Quote("a\nb"))
	p(q)
	p(e == nil)
	r, m, tail, e := strconv.UnquoteChar("\\u00e9rest", 34)
	p(r)
	p(m)
	p(tail)
	p(e == nil)
	p(strconv.CanBackquote("no `backquote`"))
	p(strconv.IsPrint(7))
	p(strconv.FormatBool(true))
	t, e := strconv.ParseBool("T")
	p(t)
	p(e == nil)
	f, e := strconv.ParseFloat("0.30000000000000004", 64)
	p(strconv.FormatFloat(f, 'g', -1, 64))
	p(strconv.FormatFloat(f, 'e', 3, 64))
	p(e == nil)
	buf := strconv.AppendUint(strconv.AppendInt(strconv.AppendQuote(strconv.AppendBool([]byte{91}, false), "x"),
		bottom(0), 10), 18446744073709551615-1, 2)
	p(buf)
	_, e = strconv.ParseInt("99999999999999999999", 10, 64)
	p((&strconv.NumError{Err: e, Func: "ParseInt", Num: "99999999999999999999"}).Error())
	p((&strconv.NumError{Err: e, Func: "F", Num: "N"}).Unwrap())
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

// binaryReference is encoding-binary.oro's expected output, computed by the
// real encoding/binary in the order the program prints.
func binaryReference() []string {
	var b strings.Builder
	p := func(v any) { fmt.Fprintln(&b, v) }
	for _, x := range []uint64{0, 127, 128, 16383, 16384, 1<<63 - 1, 1 << 63, 1<<64 - 1} {
		enc := make([]byte, 10)
		n := binary.PutUvarint(enc, x)
		p(n)
		y, m := binary.Uvarint(enc)
		p(x == y)
		p(m)
		p(enc)
	}
	for _, x := range []int64{0, -1, 1, -64, 64, 1<<63 - 1, -1 << 63} {
		enc := make([]byte, 10)
		n := binary.PutVarint(enc, x)
		p(n)
		y, m := binary.Varint(enc)
		p(x == y)
		p(m)
		p(enc)
	}
	two := binary.AppendVarint(binary.AppendUvarint(nil, 300), -3)
	x, n := binary.Uvarint(two)
	p(two)
	p(x)
	p(n)
	for _, buf := range [][]byte{
		{128, 128},
		{128, 128, 128, 128, 128, 128, 128, 128, 128, 2},
		{128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 1},
		{255, 255, 255, 255, 255, 255, 255, 255, 255, 1},
	} {
		x, n := binary.Uvarint(buf)
		p(x)
		p(n)
	}
	u, err := binary.ReadUvarint(strings.NewReader("\u00ac\u0002"))
	p(u)
	p(err == nil)
	v, err := binary.ReadVarint(strings.NewReader("\u0003"))
	p(v)
	p(err == nil)
	enc := make([]byte, 10)
	binary.PutUvarint(enc, 1<<64-1)
	y, m := binary.Uvarint(enc)
	p(y / 2)
	p(y % 1000)
	p(y/4 + uint64(m))
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

// bitsReference is math-bits.oro's expected output, computed by the real
// math/bits in the order the program prints, one value per line.
func bitsReference() []string {
	var b strings.Builder
	p := func(v any) { fmt.Fprintln(&b, v) }
	top := func(i uint64) uint64 { return 1<<64 - 1 - i }
	for k := 0; k < 64; k++ {
		x := bits.RotateLeft64(1, k)
		p(bits.Len64(x))
		p(bits.TrailingZeros64(x))
		p(bits.OnesCount64(x))
		p(bits.LeadingZeros64(x))
	}
	p(bits.LeadingZeros64(top(12345)) + bits.Len64(top(12345)))
	p(bits.OnesCount64(top(12345)))
	p(bits.Len64(0))
	p(bits.TrailingZeros64(0))
	p(bits.Reverse64(top(7)))
	p(bits.Reverse64(bits.Reverse64(top(7))) == top(7))
	p(bits.ReverseBytes64(top(1000000)))
	p(bits.ReverseBytes64(bits.ReverseBytes64(top(1000000))) == top(1000000))
	p(bits.RotateLeft64(top(3), 13))
	p(bits.RotateLeft64(bits.RotateLeft64(top(3), 13), 29) == bits.RotateLeft64(top(3), 42))
	p(bits.RotateLeft64(top(3), 64) == top(3))
	p(bits.RotateLeft64(bits.RotateLeft64(top(3), 13), -13) == top(3))
	s0, c0 := bits.Add64(top(0), 5, 0)
	s1, c1 := bits.Add64(top(0), 0, c0)
	d0, b0 := bits.Sub64(s0, 5, 0)
	p(s0)
	p(c0)
	p(s1)
	p(c1)
	p(d0)
	p(b0)
	p(d0 == top(0))
	p(b0 == c0)
	hi, lo := bits.Mul64(top(99), top(12345678))
	p(hi)
	p(lo)
	q, r := bits.Div64(hi, lo, top(12345678))
	p(q)
	p(r)
	p(q == top(99))
	a1, a0, y := top(5), top(0), uint64(1000000007)
	q1, _ := bits.Div64(0, a1, y)
	q0, r0 := bits.Div64(bits.Rem64(0, a1, y), a0, y)
	p(q1)
	p(q0)
	p(r0)
	p(bits.Len32(4294967295))
	p(bits.Len16(256))
	p(bits.Len8(1))
	p(bits.OnesCount8(170))
	p(bits.Reverse32(1))
	p(bits.Reverse16(1))
	p(bits.Reverse8(1))
	p(bits.ReverseBytes32(16909060))
	p(bits.ReverseBytes16(258))
	p(bits.RotateLeft32(1, 31))
	p(bits.RotateLeft16(1, -1))
	p(bits.RotateLeft8(128, 1))
	s32, c32 := bits.Add32(4294967295, 1, 0)
	p(s32)
	p(c32)
	d32, w32 := bits.Sub32(0, 1, 0)
	p(d32)
	p(w32)
	h32, l32 := bits.Mul32(4294967295, 4294967295)
	p(h32)
	p(l32)
	qq, rr := bits.Div32(7, 3, 10)
	p(qq)
	p(rr)
	p(bits.Rem32(7, 3, 10))
	p(bits.Len(uint(top(0))))
	p(bits.OnesCount(uint(top(0))))
	p(bits.LeadingZeros(1))
	p(bits.TrailingZeros(8))
	p(bits.Reverse(1))
	p(bits.ReverseBytes(1))
	p(bits.RotateLeft(1, 63))
	su, cu := bits.Add(uint(top(0)), 1, 0)
	p(su)
	p(cu)
	du, wu := bits.Sub(0, 1, 0)
	p(du)
	p(wu)
	hu, lu := bits.Mul(uint(top(0)), uint(top(0)))
	p(hu)
	p(lu)
	qu, ru := bits.Div(1, 0, 3)
	p(qu)
	p(ru)
	p(bits.Rem(1, 0, 3))
	p(bits.Rem64(top(0), top(0), 1000000007))
	p(bits.LeadingZeros32(1))
	p(bits.LeadingZeros16(1))
	p(bits.LeadingZeros8(1))
	p(bits.TrailingZeros32(1024))
	p(bits.TrailingZeros16(0))
	p(bits.TrailingZeros8(64))
	p(bits.OnesCount32(4294967295))
	p(bits.OnesCount16(65535))
	p(bits.Len32(0))
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

// ---------------------------------------------------------------------------
// 5. A declaration written by hand agrees with the host.
//
// Host declarations are written by hand, because every claim a declaration makes
// beyond its types — what the host does to a buffer, what it requires, what it
// can return — needs someone who read the host to justify it, and a generator
// does not make a claim it cannot justify (host-buffers.md). The generator is
// kept as the CHECKER of the mechanical half: a hand declaration must spell the
// host's own types, allowing only the refinements a person can justify, and must
// cover every name the host exports.

// handDeclared names the host modules written by hand in targets/, the
// generated file each is checked against, and — because A CHECKER THAT CANNOT
// FAIL PROVES NOTHING — the mistakes a person could make writing it, each of
// which must be caught. The mistakes are planted in the first module.
//
// A PARTIAL FILE (gotarget-2026-09-30) declares part of a package. Its check is
// dom H ⊆ dom G ∪ E and H(n) agrees with G(n) on dom H ∩ dom G, where E is the
// exemptions: a name the generator cannot produce, each with its reason. An
// exemption for a name the host DOES declare is refused, so none goes stale;
// and a partial file's anti-vacuity runs both ways — its planted mistakes are
// caught, and a name removed is not an error.
type handEntry struct {
	host, dir, generated string
	modules              []string
	mistakes             map[string]func(m map[string]emit.Prim)
	partial              bool
	exempt               map[string]string // "module.name" or a whole "module": why the generator lacks it
	// ifaces are INTERFACE companions: the generator declares no interface
	// methods, and the manifest lists every one (`pkg io, type Writer interface,
	// Write([]uint8) (int, error)`), so these are checked against it instead.
	ifaces []string
	// variadics are modules whose names are RESTRICTIONS of the manifest's
	// variadic functions: B or Bk is B's family member at arity k (k = 1 when
	// there is no suffix), f|Aᵏ. A statement may discard the host's results.
	variadics []string
}

var handDeclared = []handEntry{
	{"go", "targets/go", "unicode/utf8.oro", []string{"go/unicode/utf8"}, utf8Mistakes, false, nil, nil, nil},
	{"go", "targets/go", "encoding/hex.oro",
		[]string{"go/encoding/hex", "go/encoding/hex/InvalidByteError"}, hexMistakes, false, map[string]string{
			"go/encoding/hex.ErrLength": "a package VARIABLE; the survey generates functions, methods and constants",
		}, nil, nil},
	{"go", "targets/go", "strconv.oro", []string{"go/strconv", "go/strconv/NumError"}, strconvMistakes, false, map[string]string{
		"go/strconv.IntSize":       "an ideal constant of the platform's, which the survey does not generate",
		"go/strconv.ErrSyntax":     "a package VARIABLE; the survey generates functions, methods and constants",
		"go/strconv.ErrRange":      "a package VARIABLE; the survey generates functions, methods and constants",
		"go/strconv.FormatComplex": "Go's complex128, opaque here (builtin.oro), which the survey does not declare; TestIqSumsComplexNumbers runs it",
		"go/strconv.ParseComplex":  "Go's complex128, opaque here (builtin.oro), which the survey does not declare; TestIqSumsComplexNumbers runs it",
		"go/strconv/NumError.Err":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/strconv/NumError.Func": "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/strconv/NumError.Num":  "a field read, the struct's projection; the survey generates its literal, not its projections",
	}, nil, nil},
	// A DECLARATION OVER SETS (spec/typevalues.md, ADR 0063): AsType is generic,
	// and the survey declares no static parameters.
	{"go", "targets/go", "errors.oro", []string{"go/errors"}, nil, true, map[string]string{
		"go/errors.As":     "over Go's `any`, which the survey does not generate",
		"go/errors.AsType": "generic, AsType[E error]: the survey declares no static parameters (spec/typevalues.md §4)",
	}, nil, nil},
	{"go", "targets/go", "encoding/binary.oro", []string{"go/encoding/binary"}, binaryMistakes, false, map[string]string{
		"go/encoding/binary.Read":         "a function over Go's `any`, which the survey does not generate",
		"go/encoding/binary.Write":        "a function over Go's `any`, which the survey does not generate",
		"go/encoding/binary.Size":         "a function over Go's `any`, which the survey does not generate",
		"go/encoding/binary.Append":       "a function over Go's `any`, which the survey does not generate",
		"go/encoding/binary.Encode":       "a function over Go's `any`, which the survey does not generate",
		"go/encoding/binary.Decode":       "a function over Go's `any`, which the survey does not generate",
		"go/encoding/binary.BigEndian":    "a package VARIABLE; the survey generates functions, methods and constants",
		"go/encoding/binary.LittleEndian": "a package VARIABLE; the survey generates functions, methods and constants",
		"go/encoding/binary.NativeEndian": "a package VARIABLE; the survey generates functions, methods and constants",
	}, []string{"go/encoding/binary/ByteOrder", "go/encoding/binary/AppendByteOrder"}, nil},
	// THE GO STANDARD LIBRARY, package by package (golib_test.go)
	{"go", "targets/go", "os/exec.oro", []string{"go/os/exec/Cmd", "go/os/exec", "go/os/exec/ExitError", "go/os/exec/Error"}, nil, true, map[string]string{
		"go/os/exec/Cmd.Path":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Cmd.Args":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Cmd.Dir":            "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Cmd.Err":            "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Cmd.Process":        "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Cmd.ProcessState":   "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Cmd.setPath":        "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setArgs":        "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setEnv":         "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setDir":         "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setStdin":       "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setStdout":      "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setStderr":      "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setExtraFiles":  "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setSysProcAttr": "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setWaitDelay":   "a field written, which the survey does not generate",
		"go/os/exec/Cmd.setCancel":      keptFunc,
		"go/os/exec/ExitError.of":       "of the state its promoted methods read, which the survey's literal leaves nil",
		"go/os/exec/ExitError.Sys":      "a function over Go's `any`, which the survey does not generate",
		"go/os/exec/ExitError.SysUsage": "a function over Go's `any`, which the survey does not generate",
		"go/os/exec/ExitError.Stderr":   "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/exec/Error.Name":         "a field read, the struct's projection; the survey generates its literal, not its projections",
	}, nil, nil},
	{"go", "targets/go", "os/user.oro", []string{"go/os/user", "go/os/user/User", "go/os/user/Group",
		"go/os/user/UnknownUserError", "go/os/user/UnknownUserIdError", "go/os/user/UnknownGroupError", "go/os/user/UnknownGroupIdError"}, nil, true, map[string]string{
		"go/os/user/User.Uid":      "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/user/User.Gid":      "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/user/User.Username": "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/user/User.Name":     "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/user/User.HomeDir":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/user/Group.Gid":     "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/os/user/Group.Name":    "a field read, the struct's projection; the survey generates its literal, not its projections",
	}, nil, nil},
	{"go", "targets/go", "log.oro", []string{"go/log", "go/log/Logger"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "compress/flate.oro", []string{"go/compress/flate", "go/compress/flate/Writer", "go/compress/flate/CorruptInputError", "go/compress/flate/InternalError", "go/compress/flate/ReadError", "go/compress/flate/WriteError"}, nil, true, nil, []string{"go/compress/flate/Resetter", "go/compress/flate/Reader"}, nil},
	{"go", "targets/go", "compress/gzip.oro", []string{"go/compress/gzip", "go/compress/gzip/Writer", "go/compress/gzip/Reader"}, nil, true, writesOf(fieldsOf(nil, "go/compress/gzip/Reader.Name Comment ModTime OS Extra", "go/compress/gzip/Writer.Name Comment ModTime OS Extra"), "go/compress/gzip/Writer.Name Comment ModTime OS"), nil, nil},
	{"go", "targets/go", "compress/zlib.oro", []string{"go/compress/zlib", "go/compress/zlib/Writer"}, nil, true, nil, []string{"go/compress/zlib/Resetter"}, nil},
	{"go", "targets/go", "compress/lzw.oro", []string{"go/compress/lzw", "go/compress/lzw/Writer", "go/compress/lzw/Reader"}, nil, true, map[string]string{
		"go/compress/lzw.LSB": "an Order constant the survey does not generate (a named type), held as its integer",
		"go/compress/lzw.MSB": "an Order constant the survey does not generate (a named type), held as its integer",
	}, nil, nil},
	{"go", "targets/go", "compress/bzip2.oro", []string{"go/compress/bzip2", "go/compress/bzip2/StructuralError"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "math.oro", []string{"go/math"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "encoding/json.oro", []string{"go/encoding/json", "go/encoding/json/Decoder", "go/encoding/json/Encoder", "go/encoding/json/Number", "go/encoding/json/SyntaxError", "go/encoding/json/Delim",
		"go/encoding/json/UnmarshalTypeError", "go/encoding/json/UnsupportedValueError", "go/encoding/json/UnsupportedTypeError", "go/encoding/json/InvalidUnmarshalError", "go/encoding/json/MarshalerError",
		"go/encoding/json/UnmarshalFieldError", "go/encoding/json/InvalidUTF8Error"}, nil, true, map[string]string{
		"go/encoding/json/SyntaxError.Offset":         "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnmarshalTypeError.Type":    "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnsupportedTypeError.Type":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/InvalidUnmarshalError.Type": "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/MarshalerError.Type":        "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnmarshalTypeError.Value":   "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnmarshalTypeError.Offset":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnmarshalTypeError.Struct":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnmarshalTypeError.Field":   "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnsupportedValueError.Str":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/UnmarshalFieldError.Key":    "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json/InvalidUTF8Error.S":         "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/json.Marshal":                    "a function over Go's `any`, which the survey does not generate",
		"go/encoding/json.MarshalIndent":              "a function over Go's `any`, which the survey does not generate",
		"go/encoding/json.Unmarshal":                  "a function over Go's `any`, which the survey does not generate",
		"go/encoding/json/Encoder.Encode":             "a function over Go's `any`, which the survey does not generate",
		"go/encoding/json/Decoder.Decode":             "a function over Go's `any`, which the survey does not generate",
		"go/encoding/json.numberOf":                   "the conversion json.Number(s), a named string type's, which the survey does not generate",
	}, []string{"go/encoding/json/Marshaler", "go/encoding/json/Unmarshaler"}, nil},
	{"go", "targets/go", "mime.oro", []string{"go/mime", "go/mime/params", "go/mime/WordEncoder", "go/mime/WordDecoder"}, nil, true, map[string]string{
		"go/mime.FormatMediaType": "its parameters Go's map[string]string, which the survey does not declare; Go compiles it at the header's types (TestTheTextPackagesTemplatesAreGo)",
		"go/mime.ParseMediaType":  "its parameters Go's map[string]string, which the survey does not declare; Go compiles it at the header's types (TestTheTextPackagesTemplatesAreGo)",
		"go/mime/params":          "Go's map[string]string, a type the package has no name for",
		"go/mime.qEncoder":        "the WordEncoder value QEncoding, read as an encoder, where BEncoding and QEncoding are declared as the bytes they are",
		"go/mime.bEncoder":        "the WordEncoder value BEncoding, read as an encoder, where BEncoding and QEncoding are declared as the bytes they are",
		"go/mime/WordDecoder.new": "the zero decoder, new(mime.WordDecoder): the survey writes a literal with its function field",
	}, nil, nil},
	{"go", "targets/go", "net/url.oro", []string{"go/net/url/URL", "go/net/url", "go/net/url/Values", "go/net/url/Userinfo", "go/net/url/Error", "go/net/url/EscapeError", "go/net/url/InvalidHostError"}, nil, true, map[string]string{
		"go/net/url/URL.Scheme":         "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.Opaque":         "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.Host":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.Path":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.RawQuery":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.Fragment":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url.newValues":          "the empty Values, make(url.Values): a map type has no literal the survey writes",
		"go/net/url/URL.RawPath":        "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.RawFragment":    "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.ForceQuery":     "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.OmitHost":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.User":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/Error.Op":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/Error.URL":          "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/net/url/URL.setScheme":      "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setOpaque":      "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setUser":        "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setHost":        "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setPath":        "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setRawPath":     "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setRawQuery":    "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setForceQuery":  "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setFragment":    "a field's write, an assignment, which the survey does not generate",
		"go/net/url/URL.setRawFragment": "a field's write, an assignment, which the survey does not generate",
		"go/net/url.newURL":             "the zero URL, new(url.URL), its fields written after",
		"go/net/url/Values.at":          "the map at a key, an index and no call",
		"go/net/url/Values.keys":        "the map's keys, two calls of maps and slices",
	}, nil, nil},
	{"go", "targets/go", "encoding/csv.oro", []string{"go/encoding/csv/Reader", "go/encoding/csv", "go/encoding/csv/Writer", "go/encoding/csv/ParseError"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "text/tabwriter.oro", []string{"go/text/tabwriter", "go/text/tabwriter/Writer"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "sort.oro", []string{"go/sort", "go/sort/IntSlice", "go/sort/StringSlice", "go/sort/Float64Slice"}, nil, true, map[string]string{
		"go/sort.intSliceOf":          "the conversion sort.IntSlice(x) of a copy, a named slice type's, which the survey does not generate",
		"go/sort.stringSliceOf":       "the conversion sort.StringSlice(x) of a copy, a named slice type's, which the survey does not generate",
		"go/sort.float64SliceOf":      "the conversion sort.Float64Slice(x) of a copy, a named slice type's, which the survey does not generate",
		"go/sort/IntSlice.values":     "the conversion back, []int(s), of a copy, which the survey does not generate",
		"go/sort/StringSlice.values":  "the conversion back, []string(s), of a copy, which the survey does not generate",
		"go/sort/Float64Slice.values": "the conversion back, []float64(s), of a copy, which the survey does not generate",
		"go/sort.Search":              "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/sort.Find":                "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/sort.Slice":               "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/sort.SliceStable":         "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/sort.SliceIsSorted":       "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
	}, []string{"go/sort/Interface"}, nil},
	{"go", "targets/go", "math/rand/v2.oro", []string{"go/math/rand/v2", "go/math/rand/v2/Rand", "go/math/rand/v2/PCG", "go/math/rand/v2/ChaCha8", "go/math/rand/v2/Zipf"}, nil, true, map[string]string{
		"go/math/rand/v2.N":            mathGeneric,
		"go/math/rand/v2/Rand.N":       mathGeneric,
		"go/math/rand/v2.Shuffle":      "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/math/rand/v2/Rand.Shuffle": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
	}, []string{"go/math/rand/v2/Source"}, nil},
	{"go", "targets/go", "crypto/md5.oro", []string{"go/crypto/md5"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "crypto/sha1.oro", []string{"go/crypto/sha1"}, nil, false, map[string]string{
		"go/crypto/sha1.newFunc": "New itself as a value, a constant of go/hash.factory (2A): Go's sha1.New unapplied, which the survey does not generate",
	}, nil, nil},
	{"go", "targets/go", "crypto/sha256.oro", []string{"go/crypto/sha256"}, nil, false, map[string]string{
		"go/crypto/sha256.newFunc": "New itself as a value, a constant of go/hash.factory (2A): Go's sha256.New unapplied, which the survey does not generate",
	}, nil, nil},
	{"go", "targets/go", "crypto/sha512.oro", []string{"go/crypto/sha512"}, nil, false, map[string]string{
		"go/crypto/sha512.newFunc":    "New itself as a value, a constant of go/hash.factory (2A): Go's sha512.New unapplied, which the survey does not generate",
		"go/crypto/sha512.new384Func": "New384 itself as a value, a constant of go/hash.factory (2A): Go's sha512.New384 unapplied, which the survey does not generate",
	}, nil, nil},
	{"go", "targets/go", "crypto/sha3.oro", []string{"go/crypto/sha3", "go/crypto/sha3/SHA3", "go/crypto/sha3/SHAKE"}, nil, true, map[string]string{
		"go/crypto/sha3.new256Func": "New256 itself as a value, a constant of go/hash.constructor(SHA3) (2A, ADR 0220 item 4): Go's sha3.New256 unapplied, which the survey does not generate",
	}, nil, nil},
	// checked since surveywalls-2026-12-21, which found NArg and NFlag claiming Nat, past the int Go answers
	{"go", "targets/go", "flag.oro", []string{"go/flag", "go/flag/Flag", "go/flag/FlagSet"}, nil, true, map[string]string{
		"go/flag.newBool":          "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newInt":           "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newInt64":         "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newUint":          "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newUint64":        "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newFloat64":       "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newString":        "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.newDuration":      "new(T), a cell of Go's: its zero value is a construct, not a name",
		"go/flag.boolValue":        "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.intValue":         "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.stringValue":      "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.durationValue":    "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.int64Value":       "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.uintValue":        "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.uint64Value":      "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.float64Value":     "a pointer's dereference, *p, which the survey does not generate",
		"go/flag.Parse":            "a statement of no argument and no result, which the survey does not generate",
		"go/flag.PrintDefaults":    "a statement of no argument and no result, which the survey does not generate",
		"go/flag.Visit":            "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/flag.VisitAll":         "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/flag.Func":             "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter",
		"go/flag.BoolFunc":         "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter",
		"go/flag/FlagSet.Func":     "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter",
		"go/flag/FlagSet.BoolFunc": "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter",
		"go/flag/Flag.Name":        "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/flag/Flag.Usage":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/flag/Flag.DefValue":    "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/flag/Flag.Value":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/flag/FlagSet.Visit":    "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/flag/FlagSet.VisitAll": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/flag.showUsage":        "a call of a variable that holds a function, which the survey does not generate",
		"go/flag.setUsage":         "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter",
		"go/flag/FlagSet.setUsage": "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter",
	}, []string{"go/flag/Value", "go/flag/Getter"}, nil},
	{"go", "targets/go", "crypto/subtle.oro", []string{"go/crypto/subtle"}, nil, false, map[string]string{
		"go/crypto/subtle.WithDataIndependentTiming": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
	}, nil, nil},
	{"go", "targets/go", "crypto/hmac.oro", []string{"go/crypto/hmac"}, nil, true, map[string]string{
		"go/crypto/hmac.New": "its first parameter is a function, func() hash.Hash, a constant of go/hash.factory (2A), which the survey does not generate",
	}, nil, nil},
	{"go", "targets/go", "crypto/aes.oro", []string{"go/crypto/aes", "go/crypto/aes/KeySizeError"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "crypto/rand.oro", []string{"go/crypto/rand"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "image.oro", []string{"go/image", "go/image/Point", "go/image/Rectangle", "go/image/YCbCrSubsampleRatio", "go/image/Config", "go/image/RGBA",
		"go/image/RGBA64", "go/image/NRGBA", "go/image/NRGBA64", "go/image/Alpha", "go/image/Alpha16", "go/image/Gray",
		"go/image/Gray16", "go/image/CMYK", "go/image/Paletted", "go/image/YCbCr", "go/image/NYCbCrA", "go/image/Uniform"}, nil, true, fieldsOf(map[string]string{
		"go/image.RegisterFormat":         "two functions the host keeps (ADR 0193); the survey generates no function-typed parameter",
		"go/image/Config.of":              "the struct literal image.Config{…}; the survey generates no constructor of a struct",
		"go/image.YCbCrSubsampleRatio440": "a constant of a named type whose value the manifest does not give, held as its integer",
		"go/image.YCbCrSubsampleRatio411": "a constant of a named type whose value the manifest does not give, held as its integer",
		"go/image.YCbCrSubsampleRatio410": "a constant of a named type whose value the manifest does not give, held as its integer",
	}, "go/image/Point.X Y", "go/image/Rectangle.Min Max minX minY maxX maxY", "go/image/Config.ColorModel Width Height",
		"go/image/RGBA.Pix Stride", "go/image/RGBA64.Pix Stride", "go/image/NRGBA.Pix Stride", "go/image/NRGBA64.Pix Stride", "go/image/Alpha.Pix Stride",
		"go/image/Alpha16.Pix Stride", "go/image/Gray.Pix Stride", "go/image/Gray16.Pix Stride", "go/image/CMYK.Pix Stride", "go/image/Paletted.Pix Stride",
		"go/image/YCbCr.Y Cb Cr YStride CStride SubsampleRatio", "go/image/NYCbCrA.Y Cb Cr A YStride CStride AStride SubsampleRatio"), []string{"go/image/Image", "go/image/RGBA64Image", "go/image/PalettedImage"}, nil},
	{"go", "targets/go", "image/draw.oro", []string{"go/image/draw", "go/image/draw/Op"}, nil, true, map[string]string{
		"go/image/draw.Over":      "an Op constant the survey does not generate (a named type), held as its integer",
		"go/image/draw.Src":       "an Op constant the survey does not generate (a named type), held as its integer",
		"go/image/draw/Op.drawer": "Go's conversion of an Op to the interface it implements; the survey generates no conversion",
	}, []string{"go/image/draw/Image", "go/image/draw/RGBA64Image", "go/image/draw/Drawer", "go/image/draw/Quantizer"}, nil},
	{"go", "targets/go", "image/color.oro", []string{"go/image/color", "go/image/color/Palette", "go/image/color/RGBA", "go/image/color/RGBA64", "go/image/color/NRGBA", "go/image/color/NRGBA64",
		"go/image/color/Alpha", "go/image/color/Alpha16", "go/image/color/Gray", "go/image/color/Gray16", "go/image/color/YCbCr", "go/image/color/NYCbCrA",
		"go/image/color/CMYK"}, nil, true, fieldsOf(map[string]string{
		"go/image/color.nyCbCrAOf": "the struct literal color.NYCbCrA{YCbCr{Y, Cb, Cr}, A}; the survey generates it at the field A alone",
		"go/image/color.ModelFunc": "over a function the host keeps, which the survey does not generate: cmd/build's TestAProgramsModelRecordsAndMatcher calls it",
		"go/image/color.paletteOf": "Go's conversion color.Palette([]Color), a slice type's name; the survey generates no conversion",
	}, "go/image/color/RGBA.R G B A", "go/image/color/RGBA64.R G B A", "go/image/color/NRGBA.R G B A", "go/image/color/NRGBA64.R G B A",
		"go/image/color/Alpha.A", "go/image/color/Alpha16.A", "go/image/color/Gray.Y", "go/image/color/Gray16.Y",
		"go/image/color/YCbCr.Y Cb Cr", "go/image/color/NYCbCrA.Y Cb Cr A", "go/image/color/CMYK.C M Y K"), []string{"go/image/color/Color", "go/image/color/Model"}, nil},
	{"go", "targets/go", "image/png.oro", []string{"go/image/png", "go/image/png/Encoder", "go/image/png/FormatError", "go/image/png/UnsupportedError"}, nil, true, map[string]string{
		"go/image/png/Encoder.setBufferPool": "a field written; the survey generates the struct's literal, not its projections",
		"go/image/png.DefaultCompression":    "a CompressionLevel the survey does not generate (a named type), held as its integer",
		"go/image/png.NoCompression":         "a CompressionLevel the survey does not generate (a named type), held as its integer",
		"go/image/png.BestSpeed":             "a CompressionLevel the survey does not generate (a named type), held as its integer",
		"go/image/png.BestCompression":       "a CompressionLevel the survey does not generate (a named type), held as its integer",
		"go/image/png.encoderOf":             "the struct literal &png.Encoder{CompressionLevel: l}; the survey generates no constructor of a struct",
	}, []string{"go/image/png/EncoderBufferPool"}, nil},
	{"go", "targets/go", "net/mail.oro", []string{"go/net/mail", "go/net/mail/Address", "go/net/mail/AddressParser", "go/net/mail/Message", "go/net/mail/Header"}, nil, true, map[string]string{
		"go/net/mail/Header.mimeHeader": aConv,
		"go/net/mail.addressOf":         "the struct literal &mail.Address{Name: n, Address: a}; the survey generates no constructor of a struct",
		"go/net/mail/Address.Name":      "a field read, the struct's projection",
		"go/net/mail/Address.Address":   "a field read, the struct's projection",
		"go/net/mail/Message.Header":    "a field read, the struct's projection",
		"go/net/mail/Message.Body":      "a field read, the struct's projection",
	}, nil, nil},
	{"go", "targets/go", "image/gif.oro", []string{"go/image/gif", "go/image/gif/GIF"}, nil, true, fieldsOf(map[string]string{
		"go/image/gif.optionsOf":    "the struct literal &gif.Options{NumColors: n}; the survey generates no constructor of a struct",
		"go/image/gif.optionsDrawn": "the struct literal &gif.Options{NumColors: n, Drawer: d}; the survey generates no constructor of a struct",
		"go/image/gif.gifOf":        "the struct literal &gif.GIF{Image, Delay, Disposal, LoopCount}; the survey generates no constructor of a struct",
		"go/image/gif/GIF.frames":   "a field read, len(g.Image), the struct's projection",
		"go/image/gif/GIF.frame":    "a field read, g.Image[i], the struct's projection",
	}, "go/image/gif/GIF.LoopCount Delay Disposal Config"), nil, nil},
	{"go", "targets/go", "go/version.oro", []string{"go/go/version"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "text/template.oro", []string{"go/text/template", "go/text/template/Template", "go/text/template/ExecError", "go/text/template/FuncMap"}, nil, true, map[string]string{
		"go/text/template/FuncMap":                  "a Go map of functions by name, its making and its assignment, which are no names of the package's",
		"go/text/template.IsTrue":                   "the manifest's (truth, ok bool) of an `any`, which the survey does not declare",
		"go/text/template.funcMapOf":                "a conversion, FuncMap(m)",
		"go/text/template/Template.Tree":            "a field read, the struct's projection",
		"go/text/template/Template.Execute":         "its data an `any`, which the survey does not declare",
		"go/text/template/Template.ExecuteTemplate": "its data an `any`, which the survey does not declare",
		"go/text/template/ExecError.Name":           "a field read, the struct's projection",
	}, nil, nil},
	{"go", "targets/go", "net/textproto.oro", append([]string{"go/net/textproto"}, prefixed("go/net/textproto/", "", "Reader", "Writer", "Conn", "Pipeline", "MIMEHeader", "Error", "ProtocolError")...),
		nil, true, textprotoExempt(), nil, nil},
	{"go", "targets/go", "image/jpeg.oro", []string{"go/image/jpeg", "go/image/jpeg/FormatError", "go/image/jpeg/UnsupportedError"}, nil, true, map[string]string{
		"go/image/jpeg.optionsOf": "the struct literal &jpeg.Options{Quality: q}; the survey generates no constructor of a struct",
	}, nil, nil},
	{"go", "targets/go", "crypto/rc4.oro", []string{"go/crypto/rc4", "go/crypto/rc4/Cipher", "go/crypto/rc4/KeySizeError"}, nil, true, lacks(aConverted, "go/crypto/rc4/Cipher", "stream"), nil, nil},
	{"go", "targets/go", "mime/quotedprintable.oro", []string{"go/mime/quotedprintable", "go/mime/quotedprintable/Reader", "go/mime/quotedprintable/Writer"}, nil, true, map[string]string{
		"go/mime/quotedprintable/Writer.setBinary": "a field's write, w.Binary = b; the survey generates no assignment",
	}, nil, nil},
	{"go", "targets/go", "crypto/des.oro", []string{"go/crypto/des", "go/crypto/des/KeySizeError"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "math/big.oro", []string{"go/math/big", "go/math/big/Int", "go/math/big/Rat", "go/math/big/Float", "go/math/big/RoundingMode", "go/math/big/Accuracy", "go/math/big/ErrNaN"}, nil, true, bigExempt(), nil, nil},
	{"go", "targets/go", "crypto/ecdh.oro", []string{"go/crypto/ecdh", "go/crypto/ecdh/PrivateKey", "go/crypto/ecdh/PublicKey"}, nil, true, nil, []string{"go/crypto/ecdh/Curve", "go/crypto/ecdh/KeyExchanger"}, nil},
	{"go", "targets/go", "crypto/ed25519.oro", []string{"go/crypto/ed25519", "go/crypto/ed25519/PrivateKey", "go/crypto/ed25519/PublicKey", "go/crypto/ed25519/Options"}, nil, true,
		whole(lacks(aConverted, "go/crypto/ed25519", "publicOf secretOf", aFieldRead, "go/crypto/ed25519/Options", "Hash Context"),
			"the key as a value of an interface, its methods the named type's, which the survey generates over the table", "go/crypto/ed25519/public", "go/crypto/ed25519/secret"), nil, nil},
	{"go", "targets/go", "archive/zip.oro", []string{"go/archive/zip", "go/archive/zip/Writer", "go/archive/zip/Reader", "go/archive/zip/ReadCloser", "go/archive/zip/File", "go/archive/zip/FileHeader"}, nil, true,
		writesOf(fieldsOf(map[string]string{
			"go/archive/zip.decompressorOf": "Go's conversion of a function to a named type, which the survey does not generate",
			"go/archive/zip.fileHeaderOf":   "a header of two of its fields, &zip.FileHeader{Name, Method}: the struct's literal; the survey generates it at all of them",
		}, "go/archive/zip/Reader.Comment File", "go/archive/zip/ReadCloser.Comment File", "go/archive/zip/File.Name Comment Method Modified CRC32 CompressedSize64 UncompressedSize64 FileHeader",
			"go/archive/zip/FileHeader.Name Comment NonUTF8 Method Flags CreatorVersion ReaderVersion Modified CRC32 CompressedSize64 UncompressedSize64 ExternalAttrs Extra"),
			"go/archive/zip/FileHeader.Name Comment NonUTF8 Method Flags CreatorVersion ReaderVersion Modified CRC32 CompressedSize64 UncompressedSize64 ExternalAttrs"), nil, nil},
	{"go", "targets/go", "uuid.oro", []string{"go/uuid", "go/uuid/UUID"}, nil, true, map[string]string{
		"go/uuid.uuidOf":     "Go's conversion uuid.UUID(b) of sixteen bytes, total where len(b) == 16; the survey generates no conversion",
		"go/uuid/UUID.bytes": "Go's conversion [16]byte(u), the type's underlying array; the survey generates no conversion",
	}, nil, nil},
	{"go", "targets/go", "mime/multipart.oro", append([]string{"go/mime/multipart"}, prefixed("go/mime/multipart/", "", "Writer", "Reader", "Part", "Form", "FileHeader")...), nil, true,
		exemptOf("go/mime/multipart/", aField, "Part.Header Form.Value Form.File Form.valueNames Form.fileNames FileHeader.Filename FileHeader.Header FileHeader.Size", nil), []string{"go/mime/multipart/File"}, nil},
	{"go", "targets/go", "image/color/palette.oro", []string{"go/image/color/palette"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "crypto/mlkem.oro", []string{"go/crypto/mlkem", "go/crypto/mlkem/DecapsulationKey768", "go/crypto/mlkem/EncapsulationKey768", "go/crypto/mlkem/DecapsulationKey1024", "go/crypto/mlkem/EncapsulationKey1024"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "crypto/elliptic.oro", []string{"go/crypto/elliptic", "go/crypto/elliptic/Curve", "go/crypto/elliptic/CurveParams"}, nil, true, map[string]string{
		"go/crypto/elliptic.compressed":          anUnshown,
		"go/crypto/elliptic.uncompressed":        anUnshown,
		"go/crypto/elliptic.absent":              anUnshown,
		"go/crypto/elliptic/Curve":               "an interface's methods; the survey generates none, and CurveParams', of the same six, are checked",
		"go/crypto/elliptic/CurveParams.P":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/elliptic/CurveParams.N":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/elliptic/CurveParams.B":       "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/elliptic/CurveParams.Gx":      "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/elliptic/CurveParams.Gy":      "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/elliptic/CurveParams.BitSize": "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/elliptic/CurveParams.Name":    "a field read, the struct's projection; the survey generates its literal, not its projections",
	}, nil, nil},
	{"go", "targets/go", "crypto.oro", []string{"go/crypto", "go/crypto/Hash"}, nil, true, map[string]string{
		"go/crypto.RegisterHash": "a parameter of a function type, taken as a digest's constructor (go/hash.factory, 2A); the survey generates none",
		"go/crypto.hashOf":       "the number of a digest's name as the host's type, crypto.Hash(n), a conversion",
	}, []string{"go/crypto/Signer", "go/crypto/MessageSigner", "go/crypto/SignerOpts", "go/crypto/Decrypter", "go/crypto/Encapsulator", "go/crypto/Decapsulator"}, nil},
	{"go", "targets/go", "crypto/rsa.oro", []string{"go/crypto/rsa", "go/crypto/rsa/PublicKey", "go/crypto/rsa/PrivateKey", "go/crypto/rsa/PSSOptions", "go/crypto/rsa/OAEPOptions", "go/crypto/rsa/PKCS1v15DecryptOptions", "go/crypto/rsa/PrecomputedValues", "go/crypto/rsa/CRTValue"}, nil, true, map[string]string{
		"go/crypto/rsa.pssOptionsOf":                "the struct's literal at one of its fields, &rsa.PSSOptions{SaltLength: n}; the survey generates it at all of them",
		"go/crypto/rsa/PublicKey.N":                 "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/rsa/PublicKey.E":                 "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/rsa/PrivateKey.D":                "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/rsa/PrivateKey.Primes":           "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/crypto/rsa/PrivateKey.PublicKey":        "a field read, &priv.PublicKey, the embedded public key's address; the survey generates no projection of an embedded struct",
		"go/crypto/rsa.ErrDecryption":               aVariable,
		"go/crypto/rsa.ErrMessageTooLong":           aVariable,
		"go/crypto/rsa.ErrVerification":             aVariable,
		"go/crypto/rsa/PublicKey.ref":               aLiteral,
		"go/crypto/rsa/PrivateKey.ref":              aLiteral,
		"go/crypto/rsa/PrivateKey.Precomputed":      aFieldRead,
		"go/crypto/rsa/PSSOptions.SaltLength":       aFieldRead,
		"go/crypto/rsa/OAEPOptions.ref":             aLiteral,
		"go/crypto/rsa/PKCS1v15DecryptOptions.ref":  aLiteral,
		"go/crypto/rsa/PrecomputedValues.Dp":        aFieldRead,
		"go/crypto/rsa/PrecomputedValues.Dq":        aFieldRead,
		"go/crypto/rsa/PrecomputedValues.Qinv":      aFieldRead,
		"go/crypto/rsa/PrecomputedValues.CRTValues": aFieldRead,
		"go/crypto/rsa/CRTValue.Exp":                aFieldRead,
		"go/crypto/rsa/CRTValue.Coeff":              aFieldRead,
		"go/crypto/rsa/CRTValue.R":                  aFieldRead,
	}, nil, nil},
	{"go", "targets/go", "crypto/ecdsa.oro", []string{"go/crypto/ecdsa", "go/crypto/ecdsa/PublicKey", "go/crypto/ecdsa/PrivateKey"}, nil, true, map[string]string{
		"go/crypto/ecdsa/PrivateKey.PublicKey": "a field read, &priv.PublicKey, the embedded public key's address; the survey generates no projection of an embedded struct",
		"go/crypto/ecdsa/PrivateKey.D":         aFieldRead,
		"go/crypto/ecdsa/PrivateKey.Curve":     aFieldRead,
		"go/crypto/ecdsa/PublicKey.X":          aFieldRead,
		"go/crypto/ecdsa/PublicKey.Y":          aFieldRead,
		"go/crypto/ecdsa/PublicKey.Curve":      aFieldRead,
	}, nil, nil},
	{"go", "targets/go", "archive/tar.oro", []string{"go/archive/tar", "go/archive/tar/Header", "go/archive/tar/Format", "go/archive/tar/Writer", "go/archive/tar/Reader", "go/archive/tar/records"}, nil, true,
		writesOf(fieldsOf(map[string]string{
			"go/archive/tar/records":  "Go's map[string]string, which has no name and no method: cmd/build's TestAProgramsModelRecordsAndMatcher calls each",
			"go/archive/tar.headerOf": "a regular file's header, &tar.Header{Name, Mode, Size}: the struct's literal at three of its fields, by the language's names; the survey generates it at all of them",
		}, "go/archive/tar/Header.Name Mode Size Typeflag Linkname Uid Gid Uname Gname ModTime AccessTime ChangeTime Devmajor Devminor Format PAXRecords"), "go/archive/tar/Header.Name Mode Size Typeflag Linkname Uid Gid Uname Gname ModTime AccessTime ChangeTime Devmajor Devminor Format PAXRecords"), []string{"go/archive/tar/FileInfoNames"}, nil},
	{"go", "targets/go", "net/netip.oro", []string{"go/net/netip", "go/net/netip/Addr", "go/net/netip/Prefix", "go/net/netip/AddrPort"}, nil, true, nil, nil, nil},
	{"go", "targets/go", "container/list.oro", []string{"go/container/list", "go/container/list/List", "go/container/list/Element"}, nil, true, map[string]string{
		"go/container/list/Element.Value":     "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/container/list/List.PushBack":     "a parameter or result of Go's any, which the survey does not generate; declared over go.Value, the host's empty interface (ADR 0045)",
		"go/container/list/List.PushFront":    "a parameter or result of Go's any, which the survey does not generate; declared over go.Value, the host's empty interface (ADR 0045)",
		"go/container/list/List.InsertBefore": "a parameter or result of Go's any, which the survey does not generate; declared over go.Value, the host's empty interface (ADR 0045)",
		"go/container/list/List.InsertAfter":  "a parameter or result of Go's any, which the survey does not generate; declared over go.Value, the host's empty interface (ADR 0045)",
		"go/container/list/List.Remove":       "a parameter or result of Go's any, which the survey does not generate; declared over go.Value, the host's empty interface (ADR 0045)",
	}, nil, nil},
	{"go", "targets/go", "container/ring.oro", []string{"go/container/ring", "go/container/ring/Ring"}, nil, true, map[string]string{
		"go/container/ring/Ring.Value":    "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/container/ring/Ring.setValue": "a field's write, r.Value = v; the survey generates no assignment",
		"go/container/ring/Ring.Do":       "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
	}, nil, nil},
	{"go", "targets/go", "encoding/pem.oro", []string{"go/encoding/pem", "go/encoding/pem/Block"}, nil, true, map[string]string{
		"go/encoding/pem/Block.ref":   "the struct literal's address, &pem.Block{…}, which every function of the package takes; the survey's new answers the value",
		"go/encoding/pem/Block.Type":  "a field read, the struct's projection; the survey generates its literal, not its projections",
		"go/encoding/pem/Block.Bytes": "a field read, the struct's projection; the survey generates its literal, not its projections",
	}, nil, nil},
	{"go", "targets/go", "index/suffixarray.oro", []string{"go/index/suffixarray", "go/index/suffixarray/Index"}, nil, true, map[string]string{
		"go/index/suffixarray/Index.size": "len(x.Bytes()), the length of the text an Index is of, which New and Lookup promise by; no method gives it",
		"go/index/suffixarray/Index.new":  "the struct literal new(Index), the zero Index Read fills; the survey generates no constructor for a struct with no exported field",
	}, nil, nil},
	{"go", "targets/go", "crypto/cipher.oro", []string{"go/crypto/cipher", "go/crypto/cipher/StreamReader", "go/crypto/cipher/StreamWriter"}, nil, true, lacks(aLiteral, "go/crypto/cipher/StreamWriter", "of"), []string{"go/crypto/cipher/Block", "go/crypto/cipher/AEAD", "go/crypto/cipher/Stream", "go/crypto/cipher/BlockMode"}, nil},
	{"go", "targets/go", "hash/maphash.oro", []string{"go/hash/maphash", "go/hash/maphash/Hash", "go/hash/maphash/ComparableHasher"}, nil, true, map[string]string{
		"go/hash/maphash.Comparable":       mathOfASet,
		"go/hash/maphash.WriteComparable":  mathOfASet,
		"go/hash/maphash/ComparableHasher": mathOfASet,
		"go/hash/maphash/Hash.new":         "the zero Hash, new(maphash.Hash): the survey writes a literal only for a struct with exported fields",
	}, nil, nil},
	{"go", "targets/go", "regexp.oro", []string{"go/regexp/Regexp", "go/regexp"}, regexpMistakes, true, map[string]string{
		"go/regexp/Regexp.ReplaceAllFunc":       "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/regexp/Regexp.ReplaceAllStringFunc": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
	}, nil, nil},
	{"go", "targets/go", "html.oro", []string{"go/html"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "encoding/base32.oro", []string{"go/encoding/base32/Encoding", "go/encoding/base32", "go/encoding/base32/CorruptInputError"}, nil, true, map[string]string{
		"go/encoding/base32.StdEncoding": "a package VARIABLE; the survey generates functions, methods and constants",
		"go/encoding/base32.HexEncoding": "a package VARIABLE; the survey generates functions, methods and constants",
	}, nil, nil},
	{"go", "targets/go", "encoding/ascii85.oro", []string{"go/encoding/ascii85", "go/encoding/ascii85/CorruptInputError"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "unicode/utf16.oro", []string{"go/unicode/utf16"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "encoding/base64.oro", []string{"go/encoding/base64/Encoding", "go/encoding/base64", "go/encoding/base64/CorruptInputError"}, base64Mistakes, true, map[string]string{
		"go/encoding/base64.StdEncoding":    "a package VARIABLE; the survey generates functions, methods and constants",
		"go/encoding/base64.URLEncoding":    "a package VARIABLE; the survey generates functions, methods and constants",
		"go/encoding/base64.RawStdEncoding": "a package VARIABLE; the survey generates functions, methods and constants",
		"go/encoding/base64.RawURLEncoding": "a package VARIABLE; the survey generates functions, methods and constants",
	}, nil, nil},
	{"go", "targets/go", "hash.oro", nil, nil, true, nil, []string{"go/hash/Hash", "go/hash/Cloner", "go/hash/XOF", "go/hash/Hash32", "go/hash/Hash64"}, nil},
	{"go", "targets/go", "hash/crc32.oro", []string{"go/hash/crc32"}, crc32Mistakes, false, map[string]string{
		"go/hash/crc32.IEEETable": "a package VARIABLE; the survey generates functions, methods and constants",
	}, nil, nil},
	{"go", "targets/go", "hash/crc64.oro", []string{"go/hash/crc64"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "hash/adler32.oro", []string{"go/hash/adler32"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "hash/fnv.oro", []string{"go/hash/fnv"}, nil, false, nil, nil, nil},
	{"go", "targets/go", "path.oro", []string{"go/path"}, pathMistakes, false, map[string]string{
		"go/path.ErrBadPattern": "a package VARIABLE; the survey generates functions, methods and constants",
	}, nil, nil},
	{"go", "targets/go", "math/bits.oro", []string{"go/math/bits"}, bitsMistakes, false, map[string]string{
		"go/math/bits.UintSize": "an ideal constant of the platform's, which the survey does not generate",
	}, nil, nil},
	{"go", "targets/go", "os.oro", []string{"go/os", "go/os/File", "go/os/Process", "go/os/ProcessState", "go/os/PathError",
		"go/os/LinkError", "go/os/SyscallError", "go/os/FileMode", "go/os/Root", "go/os/ProcAttr"}, osMistakes, true, map[string]string{
		"go/os.NewFile":               "a uintptr, which the survey does not generate: declared the integer it is, as File.Fd is",
		"go/os/Process.WithHandle":    "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/os/ProcessState.Sys":      "a function over Go's `any`, which the survey does not generate",
		"go/os/ProcessState.SysUsage": "a function over Go's `any`, which the survey does not generate",
		"go/os/ProcAttr.zero":         "new(T): Go's zero value is a construct, not a name",
		"go/os/ProcAttr.setDir":       "a field written, which the survey does not generate",
		"go/os/ProcAttr.setEnv":       "a field written, which the survey does not generate",
		"go/os/ProcAttr.setSys":       "a field written, which the survey does not generate",
		"go/os/ProcAttr.setFiles":     "a field written, which the survey does not generate",
		"go/os.Args":                  "a package VARIABLE; the survey generates functions, methods and constants",
		"go/os.Clearenv":              "a statement of no argument and no result, which the survey does not generate",
		"go/os/File.Fd":               "a uintptr, which the survey does not generate: declared the integer it is, Tier 2 (surveyc-2026-12-21)",
		"go/os.Expand":                "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/os.O_APPEND":              "a platform's constant (syscall's value), which the survey does not generate",
		"go/os.O_CREATE":              "a platform's constant (syscall's value), which the survey does not generate",
		"go/os.O_EXCL":                "a platform's constant (syscall's value), which the survey does not generate",
		"go/os.O_SYNC":                "a platform's constant (syscall's value), which the survey does not generate",
		"go/os.O_TRUNC":               "a platform's constant (syscall's value), which the survey does not generate",
		"go/os.ModeDir":               "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeAppend":            "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeExclusive":         "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeTemporary":         "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeSymlink":           "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeDevice":            "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeNamedPipe":         "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeSocket":            "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeSetuid":            "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeSetgid":            "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeCharDevice":        "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeSticky":            "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeIrregular":         "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModeType":              "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.ModePerm":              "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/os.PathSeparator":         "a platform's constant (a rune), which the survey does not generate",
		"go/os.PathListSeparator":     "a platform's constant (a rune), which the survey does not generate",
		"go/os.Stdin":                 "a package VARIABLE; the survey generates functions, methods and constants",
		"go/os.Stdout":                "a package VARIABLE; the survey generates functions, methods and constants",
		"go/os.Stderr":                "a package VARIABLE; the survey generates functions, methods and constants",
	}, []string{"go/os/Signal"}, nil},
	{"go", "targets/go", "strings.oro", []string{"go/strings", "go/strings/Builder", "go/strings/Reader", "go/strings/Replacer"},
		stringsMistakes, true, map[string]string{
			"go/strings.newBuilder": "new(strings.Builder): Go's zero value is a construct, not a name",
			// CALLBACKS DURING THE CALL (ADR 0143): a func(rune) parameter is a
			// claim, which the survey does not generate
			"go/strings.IndexFunc":     "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.LastIndexFunc": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.ContainsFunc":  "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.Map":           "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.TrimFunc":      "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.TrimLeftFunc":  "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.TrimRightFunc": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
			"go/strings.FieldsFunc":    "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		}, nil, nil},
	{"go", "targets/go", "fmt.oro", []string{"go/fmt"}, nil, true, map[string]string{
		"go/fmt/ScanState.Token": "its parameter is a function, which the reader of an interface's methods does not read; Go compiles the call (TestEveryTemplateIsGos)",
	}, []string{"go/fmt/Stringer", "go/fmt/GoStringer", "go/fmt/Formatter", "go/fmt/Scanner", "go/fmt/State", "go/fmt/ScanState"}, nil},
	{"go", "targets/go", "io.oro", []string{"go/io", "go/io/PipeReader", "go/io/PipeWriter", "go/io/SectionReader", "go/io/OffsetWriter", "go/io/LimitedReader"},
		nil, true, map[string]string{
			"go/io.EOF":              "a package VARIABLE; the survey generates functions, methods and constants",
			"go/io.ErrUnexpectedEOF": "a package VARIABLE; the survey generates functions, methods and constants",
			"go/io.ErrShortBuffer":   "a package VARIABLE; the survey generates functions, methods and constants",
			"go/io.ErrShortWrite":    "a package VARIABLE; the survey generates functions, methods and constants",
			"go/io.ErrClosedPipe":    "a package VARIABLE; the survey generates functions, methods and constants",
			"go/io.ErrNoProgress":    "a package VARIABLE; the survey generates functions, methods and constants",
			"go/io.Discard":          "a package VARIABLE; the survey generates functions, methods and constants",
		}, []string{"go/io/Reader", "go/io/Writer", "go/io/Closer", "go/io/ReadCloser", "go/io/WriteCloser",
			"go/io/ReadWriter", "go/io/ByteReader", "go/io/ByteWriter", "go/io/StringWriter", "go/io/Seeker", "go/io/ReaderAt",
			"go/io/WriterAt", "go/io/ReaderFrom", "go/io/WriterTo", "go/io/RuneReader", "go/io/RuneScanner", "go/io/ByteScanner",
			"go/io/ReadSeeker", "go/io/ReadSeekCloser", "go/io/ReadWriteCloser", "go/io/ReadWriteSeeker", "go/io/WriteSeeker"}, nil},
	// PROGRAM FIRST (examples/os/du.oro): a directory walk's io/fs and path/filepath.
	// DirEntry and FileInfo are interfaces, checked against the manifest; FileMode's
	// methods against the survey; Join is a spread, checked as one.
	{"go", "targets/go", "io/fs.oro", []string{"go/io/fs/FileMode", "go/io/fs", "go/io/fs/PathError"}, fsMistakes, true, map[string]string{
		"go/io/fs.ModeDir":        "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeAppend":     "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeExclusive":  "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeTemporary":  "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeSymlink":    "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeDevice":     "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeNamedPipe":  "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeSocket":     "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeSetuid":     "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeSetgid":     "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeCharDevice": "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeSticky":     "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeIrregular":  "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModeType":       "a FileMode constant the survey does not generate (an fs type), held as its integer",
		"go/io/fs.ModePerm":       "a FileMode constant the survey does not generate (an fs type), held as its integer",
	},
		[]string{"go/io/fs/DirEntry", "go/io/fs/FileInfo", "go/io/fs/FS", "go/io/fs/File", "go/io/fs/GlobFS", "go/io/fs/ReadDirFS",
			"go/io/fs/ReadFileFS", "go/io/fs/StatFS", "go/io/fs/SubFS", "go/io/fs/ReadLinkFS", "go/io/fs/ReadDirFile"}, nil},
	{"go", "targets/go", "path/filepath.oro", []string{"go/path/filepath"}, filepathMistakes, true, map[string]string{
		"go/path/filepath.ErrBadPattern": "a package VARIABLE; the survey generates functions, methods and constants",
		"go/path/filepath.SkipDir":       "a package VARIABLE; the survey generates functions, methods and constants",
		"go/path/filepath.SkipAll":       "a package VARIABLE; the survey generates functions, methods and constants",
		"go/path/filepath.Separator":     "a platform's constant (a rune, '/' or '\\'), which the survey does not generate",
		"go/path/filepath.ListSeparator": "a platform's constant (a rune, ':' or ';'), which the survey does not generate",
	}, nil, nil},
	// PROGRAM FIRST (examples/os/ls.oro): a listing's time, the first package of
	// K with a file. Time's methods against the survey.
	{"go", "targets/go", "time.oro", []string{"go/time/Time", "go/time", "go/time/Duration", "go/time/Month", "go/time/Weekday",
		"go/time/Location", "go/time/ParseError", "go/time/Timer", "go/time/Ticker"}, timeMistakes, true, map[string]string{
		"go/time.Nanosecond":  "a Duration constant the survey does not generate (a named type), held as its integer",
		"go/time.Microsecond": "a Duration constant the survey does not generate (a named type), held as its integer",
		"go/time.Millisecond": "a Duration constant the survey does not generate (a named type), held as its integer",
		"go/time.Second":      "a Duration constant the survey does not generate (a named type), held as its integer",
		"go/time.Minute":      "a Duration constant the survey does not generate (a named type), held as its integer",
		"go/time.Hour":        "a Duration constant the survey does not generate (a named type), held as its integer",
		"go/time.AfterFunc":   keptFunc,
		"go/time.After":       "a wait for the channel the host answers (ADR 0265), which the survey does not read",
		"go/time/Timer.C":     "the struct's channel (ADR 0265), a field the survey does not read",
		"go/time/Ticker.C":    "the struct's channel (ADR 0265), a field the survey does not read",
	}, nil, nil},
	// PROGRAM FIRST (examples/os/wc.oro): a word count's predicate, χ of
	// Unicode's White_Space, the second package of K with a file.
	{"go", "targets/go", "unicode.oro", append([]string{"go/unicode"}, prefixed("go/unicode/", "", "SpecialCase", "Range16", "Range32", "CaseRange", "RangeTable", "tables", "aliases")...), unicodeMistakes, true, unicodeExempt(), nil, nil},
	// PROGRAM FIRST (observer-2026-10-21): what examples/lines/shape.oro's
	// segments are built on. The segments themselves are checked against these by
	// TestASegmentIsItsFunctionRestricted.
	{"go", "targets/go", "bytes.oro", []string{"go/bytes", "go/bytes/Buffer", "go/bytes/Reader"}, bytesMistakes, true, map[string]string{
		"go/bytes.IndexFunc":     "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.LastIndexFunc": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.ContainsFunc":  "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.Map":           "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.FieldsFunc":    "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.TrimFunc":      "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.TrimLeftFunc":  "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/bytes.TrimRightFunc": "a callback during the call (ADR 0143): the survey generates no function-typed parameter",
	}, nil, nil},
	// PROGRAM FIRST (bufio-2026-10-01): what examples/lines/lines.oro calls,
	// and Writer.Write, which the io.Writer edge demands.
	{"go", "targets/go", "bufio.oro", []string{"go/bufio", "go/bufio/Scanner", "go/bufio/Writer", "go/bufio/Reader", "go/bufio/ReadWriter"},
		bufioMistakes, true, map[string]string{
			"go/bufio.splitFuncOf": "a SplitFunc of the program's, its token the bounds in what it was given: paras.oro",
		}, nil, nil},
	// PROGRAM FIRST (shape-2026-10-21): what examples/lines/shape.oro calls.
	{"go", "targets/go", "bufio.oro", []string{"go/bufio/Reader"}, bufioReaderMistakes, true, nil, nil, nil},
}

// bufioMistakes: a token as OUR string (a line of a file is bytes until it is
// decoded, ADR 0030, and the checker cannot see that, so this one is the
// mechanical neighbour: a byte table), Scan with a result it does not have,
// and the mechanical ones.
// fsMistakes: the import rule's two sides. A method template may import nothing
// only when it names no package; one that names fs must import io/fs, and an
// import of another package is wrong either way.
var fsMistakes = map[string]func(m map[string]emit.Prim){
	"a template naming fs with no import": func(m map[string]emit.Prim) {
		p := m["IsRegular"]
		p.Form = "fs.FileMode(%s).IsRegular()"
		m["IsRegular"] = p
	},
	"an import of the wrong package": func(m map[string]emit.Prim) {
		p := m["IsRegular"]
		p.Import = "os"
		m["IsRegular"] = p
	},
	"IsRegular returning an integer": func(m map[string]emit.Prim) {
		p := m["IsRegular"]
		p.Result = "int"
		m["IsRegular"] = p
	},
}

// timeMistakes: a rendering returning a number, a projection returning a
// rendering, and a method template that names the package it does not import.
// bytesMistakes: a count returning a table, a search over a string, and the
// template of another function.
var bytesMistakes = map[string]func(m map[string]emit.Prim){
	"Count returning a table": func(m map[string]emit.Prim) {
		p := m["Count"]
		p.Result = "array int 0 255"
		m["Count"] = p
	},
	"IndexByte over a string": func(m map[string]emit.Prim) {
		p := m["IndexByte"]
		p.Args = append([]string{"go.bytestring"}, p.Args[1:]...)
		m["IndexByte"] = p
	},
	"a template calling the wrong function": func(m map[string]emit.Prim) {
		p := m["IndexByte"]
		p.Form = strings.ReplaceAll(p.Form, "bytes.IndexByte(", "bytes.LastIndexByte(")
		m["IndexByte"] = p
	},
}

// mapTerm rebuilds t bottom-up where f answers, and keeps it elsewhere.
func mapTerm(t *core.Term, f func(*core.Term) *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if r := f(t); r != nil {
		return r
	}
	if t.Kind != core.KApp {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = mapTerm(k, f)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// unicodeMistakes: a predicate returning an integer, a predicate over a byte,
// and the template of another predicate.
var unicodeMistakes = map[string]func(m map[string]emit.Prim){
	"IsSpace returning an integer": func(m map[string]emit.Prim) {
		p := m["IsSpace"]
		p.Result = "int"
		m["IsSpace"] = p
	},
	"IsSpace over a byte, not a rune": func(m map[string]emit.Prim) {
		p := m["IsSpace"]
		p.Args = []string{"int 0 255"}
		p.Form = "unicode.IsSpace(rune(%s))"
		m["IsSpace"] = p
	},
	"a template calling another predicate": func(m map[string]emit.Prim) {
		p := m["IsSpace"]
		p.Form = strings.ReplaceAll(p.Form, "unicode.IsSpace(", "unicode.IsPunct(")
		m["IsSpace"] = p
	},
}

var timeMistakes = map[string]func(m map[string]emit.Prim){
	"Format returning an integer": func(m map[string]emit.Prim) {
		p := m["Format"]
		p.Result = "int"
		m["Format"] = p
	},
	"UTC returning a string": func(m map[string]emit.Prim) {
		p := m["UTC"]
		p.Result = "go.bytestring"
		m["UTC"] = p
	},
	"a template naming time with no import": func(m map[string]emit.Prim) {
		p := m["UTC"]
		p.Form = "time.Time(%s).UTC()"
		m["UTC"] = p
	},
}

var bufioMistakes = map[string]func(m map[string]emit.Prim){
	"ScanWords naming another function": func(m map[string]emit.Prim) {
		p := m["ScanWords"]
		p.Form = "bufio.ScanLines"
		m["ScanWords"] = p
	},
	"ScanWords of another type": func(m map[string]emit.Prim) {
		p := m["ScanWords"]
		p.Result = "go/bufio.Scanner"
		m["ScanWords"] = p
	},
	"NewScanner as a value of SplitFunc": func(m map[string]emit.Prim) {
		p := m["NewScanner"]
		p.Args, p.Names, p.Form, p.Result = nil, nil, "bufio.NewScanner", "go/bufio.SplitFunc"
		m["NewScanner"] = p
	},
	"NewScanner over a File, not an io.Reader": func(m map[string]emit.Prim) {
		p := m["NewScanner"]
		p.Args = []string{"go/os.File"}
		m["NewScanner"] = p
	},
	"NewWriter returning a Scanner": func(m map[string]emit.Prim) {
		p := m["NewWriter"]
		p.Result = "go/bufio.Scanner"
		m["NewWriter"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["NewScanner"]
		p.Form = strings.ReplaceAll(p.Form, "bufio.NewScanner(", "bufio.NewReader(")
		m["NewScanner"] = p
	},
	"a name the host lacks": func(m map[string]emit.Prim) { m["Bogus"] = m["NewWriter"] },
	"NewReader returning a Writer": func(m map[string]emit.Prim) {
		p := m["NewReader"]
		p.Result = "go/bufio.Writer"
		m["NewReader"] = p
	},
}

// bufioReaderMistakes: the Reader's methods, checked as their own module so the
// mistakes reach them (a mistake mutates an entry's first module).
var bufioReaderMistakes = map[string]func(m map[string]emit.Prim){
	"ReadString's delimiter a string": func(m map[string]emit.Prim) {
		p := m["ReadString"]
		p.Args = append([]string(nil), p.Args...)
		p.Args[len(p.Args)-1] = "go.bytestring"
		m["ReadString"] = p
	},
	"ReadString returning an integer": func(m map[string]emit.Prim) {
		p := m["ReadString"]
		p.Results = append([]string(nil), p.Results...)
		p.Results[0] = "int"
		m["ReadString"] = p
	},
}

// stringsMistakes: the four disagreements this file had (a host alias for the
// host's own table), and the mechanical ones.
var stringsMistakes = map[string]func(m map[string]emit.Prim){
	"Lines applied to the next function": func(m map[string]emit.Prim) {
		p := m["Lines"]
		p.Form = strings.ReplaceAll(p.Form, "strings.Lines(", "strings.FieldsSeq(")
		m["Lines"] = p
	},
	"SplitSeq without its separator": func(m map[string]emit.Prim) {
		p := m["SplitSeq"]
		p.Args = []string{p.Args[0], p.Args[2]}
		p.Form = "strings.SplitSeq(%1)(%2)"
		m["SplitSeq"] = p
	},
	"a yield that takes a rune": func(m map[string]emit.Prim) {
		p := m["FieldsSeq"]
		p.Args = []string{p.Args[0], "callback go/strings.runePred"}
		m["FieldsSeq"] = p
	},
	"a sequence of a function that answers a table": func(m map[string]emit.Prim) {
		p := m["SplitSeq"]
		p.Form = "strings.Genuine(%1, %2)(%3)"
		m["Genuine"] = p
	},
	"Fields as the old host alias slice-string": func(m map[string]emit.Prim) {
		p := m["Fields"]
		p.Result = "slice-string"
		m["Fields"] = p
	},
	"an index wider than the host's int": func(m map[string]emit.Prim) {
		p := m["Index"]
		p.Result = "int -1 18446744073709551615"
		m["Index"] = p
	},
	"NewReplacer spreading a table of the wrong element": func(m map[string]emit.Prim) {
		p := m["NewReplacer"]
		p.Args = []string{"array int"}
		m["NewReplacer"] = p
	},
	"NewReplacer's template not spreading its table": func(m map[string]emit.Prim) {
		p := m["NewReplacer"]
		p.Form = strings.ReplaceAll(p.Form, "...)", ")")
		m["NewReplacer"] = p
	},
	"IndexByte's argument declared as a rune": func(m map[string]emit.Prim) {
		p := m["IndexByte"]
		p.Args = []string{p.Args[0], "int -2147483648 2147483647"}
		m["IndexByte"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["Contains"]
		p.Form = strings.ReplaceAll(p.Form, "strings.Contains(", "strings.ContainsAny(")
		m["Contains"] = p
	},
	"a name the host lacks": func(m map[string]emit.Prim) { m["Bogus"] = m["Contains"] },
}

// osMistakes: the one this file had, a perm wider than FileMode's set, and the
// mechanical ones.
var osMistakes = map[string]func(m map[string]emit.Prim){
	"WriteFile's perm wider than FileMode's uint32": func(m map[string]emit.Prim) {
		p := m["WriteFile"]
		p.Args = []string{p.Args[0], p.Args[1], "int -1 4294967295"}
		m["WriteFile"] = p
	},
	"WriteFile's perm without the conversion to FileMode": func(m map[string]emit.Prim) {
		p := m["WriteFile"]
		p.Form = strings.ReplaceAll(p.Form, "os.FileMode(%s)", "%s")
		m["WriteFile"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["ReadFile"]
		p.Form = strings.ReplaceAll(p.Form, "os.ReadFile", "os.Remove")
		m["ReadFile"] = p
	},
	"a name the host lacks": func(m map[string]emit.Prim) { m["Bogus"] = m["Getenv"] },
}

// bitsMistakes are the mechanical errors the checker exists for. What it does NOT
// catch, by design, is a narrowing too tight: Mul64's high word is at most
// 2^64 − 2, and a declaration claiming 2^64 − 3 is inside the host's type, which
// is the direction a hand declaration may go. That claim is the reader's to
// justify from the source (ADR 0022), and it is what the header comment of
// targets/go/math/bits.oro does.
var bitsMistakes = map[string]func(m map[string]emit.Prim){
	"Add64's carry-out widened past the host's type": func(m map[string]emit.Prim) {
		p := m["Add64"]
		p.Results = []string{p.Results[0], "int 0 18446744073709551616"}
		m["Add64"] = p
	},
	"Len64 given a 32-bit argument": func(m map[string]emit.Prim) {
		p := m["Len64"]
		p.Args = []string{"int 0 4294967295"}
		m["Len64"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["Mul64"]
		p.Form = strings.ReplaceAll(p.Form, "bits.Mul64", "bits.Add64")
		m["Mul64"] = p
	},
	"a missing name": func(m map[string]emit.Prim) { delete(m, "RotateLeft8") },
}

var binaryMistakes = map[string]func(m map[string]emit.Prim){
	"Uvarint's value narrowed to the signed word": func(m map[string]emit.Prim) {
		p := m["Uvarint"]
		p.Results = []string{"int -9223372036854775808 9223372036854775807", p.Results[1]}
		m["Uvarint"] = p
	},
	"PutVarint's argument declared unsigned": func(m map[string]emit.Prim) {
		p := m["PutVarint"]
		p.Args = []string{p.Args[0], "int 0 18446744073709551615"}
		m["PutVarint"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["Uvarint"]
		p.Form = strings.ReplaceAll(p.Form, "binary.Uvarint", "binary.Varint")
		m["Uvarint"] = p
	},
	"a missing name": func(m map[string]emit.Prim) { delete(m, "ReadVarint") },
}

// strconvMistakes include the one ADR 0026 exists to prevent: a 64-bit result
// declared narrower than the host returns — the survey's old `uint64 → int`.
var strconvMistakes = map[string]func(m map[string]emit.Prim){
	// ADR 0070: the host's own results, the in-place components left out, must be
	// the manifest's exactly.
	"AppendInt declared in place, its grown slice lost": func(m map[string]emit.Prim) {
		p := m["AppendInt"]
		p.InPlace = []emit.InPlace{{Result: 0, Arg: 0}}
		m["AppendInt"] = p
	},
	"ParseUint's result narrowed to the signed word": func(m map[string]emit.Prim) {
		p := m["ParseUint"]
		p.Results = []string{"int -9223372036854775808 9223372036854775807", p.Results[1]}
		m["ParseUint"] = p
	},
	"FormatInt's argument narrowed to 32 bits": func(m map[string]emit.Prim) {
		p := m["FormatInt"]
		p.Args = []string{"int -2147483648 2147483647", p.Args[1]}
		m["FormatInt"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["Atoi"]
		p.Form = strings.ReplaceAll(p.Form, "strconv.Atoi", "strconv.Itoa")
		m["Atoi"] = p
	},
	"a missing name": func(m map[string]emit.Prim) { delete(m, "QuotedPrefix") },
}

var utf8Mistakes = map[string]func(m map[string]emit.Prim){
	// ADR 0070: the host's own results, the in-place components left out, must be
	// the manifest's exactly.
	"AppendRune declared in place": func(m map[string]emit.Prim) {
		p := m["AppendRune"]
		p.InPlace = []emit.InPlace{{Result: 0, Arg: 0}}
		m["AppendRune"] = p
	},
	"a mistyped argument": func(m map[string]emit.Prim) {
		p := m["RuneLen"]
		p.Args = []string{"int 0 255"}
		m["RuneLen"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["EncodeRune"]
		p.Form = strings.ReplaceAll(p.Form, "utf8.EncodeRune", "utf8.AppendRune")
		m["EncodeRune"] = p
	},
	"a result range wider than the host's type": func(m map[string]emit.Prim) {
		p := m["DecodeRune"]
		p.Results = []string{"int -2147483649 2147483647", p.Results[1]}
		m["DecodeRune"] = p
	},
	"a buffer where the host takes a string": func(m map[string]emit.Prim) {
		p := m["ValidString"]
		p.Args = []string{"buffer int 0 255"}
		m["ValidString"] = p
	},
	"a missing name":        func(m map[string]emit.Prim) { delete(m, "Valid") },
	"a name the host lacks": func(m map[string]emit.Prim) { m["Bogus"] = m["Valid"] },
}

var hexMistakes = map[string]func(m map[string]emit.Prim){
	// ADR 0070: the host's own results, the in-place components left out, must be
	// the manifest's exactly.
	"Encode declared handing back storage it writes in place": func(m map[string]emit.Prim) {
		p := m["Encode"]
		p.InPlace = nil
		m["Encode"] = p
	},
	"a mistyped argument": func(m map[string]emit.Prim) {
		p := m["DecodedLen"]
		p.Args = []string{"int 0 255"}
		m["DecodedLen"] = p
	},
	"a template calling the wrong host function": func(m map[string]emit.Prim) {
		p := m["Encode"]
		p.Form = strings.ReplaceAll(p.Form, "hex.Encode(", "hex.AppendEncode(")
		m["Encode"] = p
	},
	"a result range wider than the host's type": func(m map[string]emit.Prim) {
		p := m["Decode"]
		p.Results = []string{p.Results[0], "int 0 9223372036854775808", p.Results[2]} // one past Go's word
		m["Decode"] = p
	},
	"a buffer where the host takes a string": func(m map[string]emit.Prim) {
		p := m["DecodeString"]
		p.Args = []string{"buffer int 0 255"}
		m["DecodeString"] = p
	},
	"a missing name":        func(m map[string]emit.Prim) { delete(m, "Dump") },
	"a name the host lacks": func(m map[string]emit.Prim) { m["Bogus"] = m["Dump"] },
}

func TestHandDeclarationsAgreeWithTheHost(t *testing.T) {
	for _, h := range handDeclared {
		name := strings.TrimSuffix(h.generated, ".oro")
		if len(h.modules) > 0 {
			name = h.modules[0]
		}
		t.Run(name, func(t *testing.T) {
			s := surveyOf(t, h.host)
			// A PACKAGE OF VARIABLES ALONE, image/color/palette, has no file of the survey's, which generates no variable: each
			// name is checked against Go's manifest (agreeVariable), and the survey's io stands for what else the host is.
			generated, variables := h.generated, len(h.modules) == 1 && packageOfVariables(h.modules[0])
			if variables {
				generated = "io.oro"
			}
			hostTg, err := emit.LoadTarget(filepath.Join(s.runs[0].emit, generated))
			if err != nil {
				t.Fatalf("the %s survey's %s: %v", h.host, h.generated, err)
			}
			// THE WHOLE TARGET DIRECTORY, not the one file. A declaration's meaning
			// is relative to the target it lives in — a target is the glue of its
			// fragments — and since a type is owned by its module, hex's signatures
			// name `go/io.Writer`, whose declaration is in targets/go/io.oro.
			// `dir` is the target, not the file's parent: since ADR 0025 a package
			// lives at its own path, so hex.oro's parent is `targets/go/encoding`,
			// which is a fragment of the target rather than the target itself.
			handTg, err := emit.LoadTarget(filepath.Join(root, filepath.FromSlash(h.dir)))
			if err != nil {
				t.Fatal(err)
			}
			for _, module := range h.modules {
				host, hand := modulePrims(hostTg, module), modulePrims(handTg, module)
				if why, whole := h.exempt[module]; whole {
					if len(host) != 0 {
						t.Errorf("%s is exempt (%s), and the survey declares %d names in it: the exemption is stale",
							module, why, len(host))
					}
					continue
				}
				if len(host) == 0 && !variables {
					t.Fatalf("the survey declares nothing in %s, so nothing is checked", module)
				}
				for n := range h.exempt {
					if strings.HasPrefix(n, module+".") {
						short := strings.TrimPrefix(n, module+".")
						if _, has := host[short]; has {
							t.Errorf("%s is exempt (%s), and the host declares it: the exemption is stale", n, h.exempt[n])
						}
						if _, has := hand[short]; !has {
							t.Errorf("%s is exempt (%s), and the hand file no longer declares it: the exemption is dead", n, h.exempt[n])
						}
					}
				}
				for _, e := range h.judgeSpreads(hostTg.Word, module, hand, host, realization(handTg),
					agreeAll(hostTg.Word, hand, host, realization(handTg), realizationOver(hostTg, handTg), hostTg)) {
					t.Errorf("%s: %v", module, e)
				}
				for _, e := range aliasesAgree(hostTg.Word, handTg, module) {
					t.Errorf("%s: %v", module, e)
				}
			}

			for _, module := range h.ifaces {
				if len(modulePrims(hostTg, module)) != 0 {
					t.Errorf("%s: the survey now declares an interface's methods; check it as a module", module)
				}
				hand := modulePrims(handTg, module)
				if len(hand) == 0 {
					t.Errorf("%s declares no methods, so nothing is checked", module)
				}
				for _, e := range agreeInterface(hostTg.Word, module, hand, realization(handTg)) {
					if name, _, _ := strings.Cut(e.Error(), ":"); h.exempt[module+"."+name] != "" {
						continue
					}
					t.Errorf("%s: %v", module, e)
				}
			}
			for _, module := range h.variadics {
				hand := modulePrims(handTg, module)
				if len(hand) == 0 {
					t.Errorf("%s declares nothing, so nothing is checked", module)
				}
				for _, e := range agreeRestriction(hostTg.Word, module, hand, realization(handTg)) {
					t.Errorf("%s: %v", module, e)
				}
				// …and the restriction check can fail: an arity that is not the
				// suffix's, and a name that restricts nothing.
				for what, mutate := range map[string]func(m map[string]emit.Prim){
					"an arity not the suffix's": func(m map[string]emit.Prim) {
						for k, v := range m {
							v.Args = append(append([]string(nil), v.Args...), "any")
							m[k] = v
							return
						}
					},
					"a name that restricts nothing": func(m map[string]emit.Prim) {
						for _, v := range m {
							m["Bogus"] = v
							return
						}
					},
					"a spread of the wrong element": func(m map[string]emit.Prim) {
						if v, ok := m["Println"]; ok {
							v.Args = []string{"array int"}
							m["Println"] = v
						}
					},
					"a spread not declared variadic": func(m map[string]emit.Prim) {
						if v, ok := m["Println"]; ok {
							v.Variadic = false
							m["Println"] = v
						}
					},
					"a spread calling another function": func(m map[string]emit.Prim) {
						if v, ok := m["Println"]; ok {
							v.Form = strings.ReplaceAll(v.Form, "fmt.Println(", "fmt.Print(")
							m["Println"] = v
						}
					},
				} {
					m := map[string]emit.Prim{}
					for k, v := range hand {
						m[k] = v
					}
					mutate(m)
					if len(agreeRestriction(hostTg.Word, module, m, realization(handTg))) == 0 {
						t.Errorf("%s: %s was not caught", module, what)
					}
				}
			}
			if len(h.modules) == 0 {
				return
			}
			// …and the interface check can fail: a method the interface lacks, and
			// one whose result count differs.
			if len(h.ifaces) > 0 {
				module := h.ifaces[0]
				hand := modulePrims(handTg, module)
				bogus := map[string]emit.Prim{}
				for k, v := range hand {
					bogus[k] = v
					bogus["Bogus"] = v
				}
				if len(agreeInterface(hostTg.Word, module, bogus, realization(handTg))) == 0 {
					t.Errorf("%s: a method the interface lacks was not caught", module)
				}
				short := map[string]emit.Prim{}
				for k, v := range hand {
					// One result fewer: the last of several, or the only one.
					if len(v.Results) > 0 {
						v.Results = v.Results[:len(v.Results)-1]
					} else {
						v.Result = ""
					}
					short[k] = v
				}
				if len(agreeInterface(hostTg.Word, module, short, realization(handTg))) == 0 {
					t.Errorf("%s: a result dropped was not caught", module)
				}
			}

			hand, host := modulePrims(handTg, h.modules[0]), modulePrims(hostTg, h.modules[0])
			check := func(m map[string]emit.Prim) []error {
				return h.judgeSpreads(hostTg.Word, h.modules[0], m, host, realization(handTg),
					agreeAll(hostTg.Word, m, host, realization(handTg), realizationOver(hostTg, handTg), hostTg))
			}
			for what, mutate := range h.mistakes {
				m := map[string]emit.Prim{}
				for k, v := range hand {
					m[k] = v
				}
				mutate(m)
				if errs := check(m); len(errs) == 0 {
					t.Errorf("%s was not caught", what)
				}
			}
			// A PARTIAL FILE MAY OMIT: removing a declared name is not an error.
			if h.partial && len(hand) > 0 {
				m := map[string]emit.Prim{}
				var drop string
				for k, v := range hand {
					m[k] = v
					if _, gen := host[k]; gen && (drop == "" || k < drop) {
						drop = k
					}
				}
				delete(m, drop)
				if errs := check(m); len(errs) != 0 {
					t.Errorf("a partial file without %s was refused: %v", drop, errs)
				}
			}
		})
	}
}

// judge applies a partial file's rule to agreeAll's findings: a host name not
// declared by hand is allowed, and a hand name the host lacks is allowed only
// when it is exempt, with its reason.
func (h handEntry) judge(module string, errs []error) []error {
	var out []error
	for _, e := range errs {
		msg := e.Error()
		// A complete file declares every host name; a partial one need not. An
		// exemption, a name the generator cannot produce, is either's.
		if h.partial && strings.Contains(msg, "is exported by the host and not declared by hand") {
			continue
		}
		if i := strings.Index(msg, " is declared by hand and the host has no such name"); i > 0 {
			if _, ok := h.exempt[module+"."+msg[:i]]; ok {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

// A SPREAD is one declaration of a host variadic over one type, f : A* → B
// (strings.oro's header, variadic-2026-10-08). Go's ...T is the free monoid on
// T, whose value inside the function is a []T, and a call f(s...) passes the
// slice unchanged (the Go spec, "Passing arguments to ... parameters"), so the
// declaration takes a table as its last parameter and its template spreads it.
// The survey declares no variadic, so a spread is a hand name it lacks; it is
// checked against the manifest's own line instead, as fixed parameters
// followed by `array T`.
func isSpread(p emit.Prim) bool {
	return len(p.Args) > 0 && strings.HasPrefix(p.Args[len(p.Args)-1], "array ") &&
		strings.HasSuffix(strings.TrimSpace(p.Form), "...)")
}

func agreeSpread(word core.Word, module, n string, h emit.Prim, hres func(string) string) error {
	f, ok := manifestFuncs()[module+"."+n]
	if !ok || f.variadic == "" {
		return fmt.Errorf("%s spreads a table, and the host exports no variadic %s", n, n)
	}
	g := emit.Prim{Name: n, Import: h.Import, Form: f.pkg + "." + n + "("}
	if f.method {
		g.Form = "%s." + n + "(" // the receiver, as the hand template holds it
	}
	g.Args = append(append([]string(nil), f.fixed...), "array "+f.variadic)
	g.Results = f.results
	if h.Kind == "stmt" {
		g.Results, g.Result = h.Results, h.Result // the results, discarded
	}
	return agreeOne(word, n, h, g, hres, func(t string) string { return t }, nil)
}

// judgeSpreads is judge, with every spread checked against the manifest: a
// spread the survey lacks is not "declared by hand and the host has no such
// name", it is compared with the host's variadic line.
func (h handEntry) judgeSpreads(word core.Word, module string, hand, host map[string]emit.Prim,
	hres func(string) string, errs []error) []error {
	spread := map[string]bool{}
	var extra []error
	var names []string
	for n := range hand {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if _, gen := host[n]; gen || !isSpread(hand[n]) {
			continue
		}
		spread[n] = true
		if err := agreeSpread(word, module, n, hand[n], hres); err != nil {
			extra = append(extra, err)
		}
	}
	// A PACKAGE VARIABLE is checked against Go's manifest, which lists its type
	// (`pkg unicode, var Latin *RangeTable`): the survey generates no variable,
	// so the manifest is the host's account of it, as of an interface's methods.
	variable := map[string]bool{}
	value := map[string]bool{}
	for _, n := range names {
		// A SEQUENCE AND A FUNCTION AS A VALUE (seqs_test.go): the first the survey
		// generates nothing for, the second it generates as the function
		if g, gen := host[n]; gen && len(hand[n].Args) == 0 && len(g.Args) > 0 && strings.HasPrefix(module, "go/") && !strings.Contains(hand[n].Form, "(") {
			value[n] = true
			if err := agreeFuncValue(module, strings.ReplaceAll(n, "-", "_"), hand[n], hres); err != nil {
				extra = append(extra, err)
			}
			continue
		}
		if _, gen := host[n]; gen || spread[n] {
			continue
		}
		if hand[n].LendOf != "" {
			spread[n] = true // a lending variant, derived from its operation (emit/lend.go)
			continue
		}
		if isSeq(hand[n]) {
			spread[n] = true
			if err := agreeSeq(module, strings.ReplaceAll(n, "-", "_"), hand[n], hres); err != nil {
				extra = append(extra, err)
			}
			continue
		}
		// J's `_` is the core's `-` (σ_J), and the manifest spells Go's name
		goName := strings.ReplaceAll(n, "-", "_")
		if ty, ok := manifestVars()[module+"."+goName]; ok {
			variable[n] = true
			if err := agreeVariable(module, goName, hand[n], ty, hres); err != nil {
				extra = append(extra, err)
			}
		} else if v, ok := manifestConsts()[module+"."+goName]; ok {
			// A CONSTANT the survey did not generate (a typed one, time.April):
			// its manifest line gives its value, `const April = 4`
			variable[n] = true
			if err := agreeConstant(module, goName, hand[n], v); err != nil {
				extra = append(extra, err)
			}
		}
	}
	var out []error
	for _, e := range h.judge(module, errs) {
		if i := strings.Index(e.Error(), " takes "); i > 0 && value[e.Error()[:i]] {
			continue // compared as a call, and it is the function itself
		}
		if i := strings.Index(e.Error(), " is declared by hand and the host has no such name"); i > 0 && (spread[e.Error()[:i]] || variable[e.Error()[:i]]) {
			continue
		}
		out = append(out, e)
	}
	return append(out, extra...)
}

// packageOfVariables is whether all Go's manifest lists of a package is variables, one at least.
func packageOfVariables(module string) bool {
	n := 0
	for v := range manifestVars() {
		if strings.HasPrefix(v, module+".") {
			n++
		}
	}
	for c := range manifestConsts() {
		if strings.HasPrefix(c, module+".") {
			return false
		}
	}
	return n > 0 && !manifestDeclares(module)
}

// manifestDeclares is whether the manifest lists a function or a type of a package.
func manifestDeclares(module string) bool {
	manifestDeclOnce.Do(func() {
		manifestDecl = map[string]bool{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "api", "go*.txt"))
		re := regexp.MustCompile(`(?m)^pkg ([a-z0-9/]+), (?:func|type|method) `)
		for _, f := range files {
			b, _ := os.ReadFile(f)
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				manifestDecl["go/"+m[1]] = true
			}
		}
	})
	return manifestDecl[module]
}

var (
	manifestDeclOnce sync.Once
	manifestDecl     map[string]bool
)

// TestAPackageOfVariablesIsChecked: image/color/palette alone, its declarations as written passing, and one of another type caught.
func TestAPackageOfVariablesIsChecked(t *testing.T) {
	for m, want := range map[string]bool{"go/image/color/palette": true, "go/io": false, "go/unicode": false, "go/nowhere": false} {
		if packageOfVariables(m) != want {
			t.Errorf("packageOfVariables(%s) is %v", m, !want)
		}
	}
	const m = "go/image/color/palette"
	ty := manifestVars()[m+".WebSafe"]
	good := emit.Prim{Form: "palette.WebSafe", Result: goToHandIn("palette", ty)}
	same := func(s string) string { return s }
	if err := agreeVariable(m, "WebSafe", good, ty, same); err != nil {
		t.Errorf("WebSafe as declared: %v", err)
	}
	for _, bad := range []emit.Prim{{Form: "palette.Plan9", Result: good.Result}, {Form: good.Form, Result: "string"}} {
		if err := agreeVariable(m, "WebSafe", bad, ty, same); err == nil {
			t.Errorf("WebSafe declared as %q of %q: want it caught", bad.Form, bad.Result)
		}
	}
}

// agreeVariable checks a hand declaration of a package variable: no arguments,
// the template the variable itself, and its result the manifest's type read
// into the hand files' vocabulary. Pure is the declaration's claim (the
// language assigns no host variable), not required: a read declared impure is
// the weaker claim, and sound. A variable of an UNEXPORTED type (binary's
// bigEndian) is declared at an interface it implements, which Go's compiler
// checks at the program's assignment and this check cannot.
func agreeVariable(module, name string, h emit.Prim, goType string, hres func(string) string) error {
	pkg := strings.TrimPrefix(module, "go/")
	base := goName(pkg) // a major version's is the element before it (hostforms_test.go)
	if err := ofAnotherVersion(module, name, h); err != nil {
		return err
	}
	switch {
	case len(h.Args) != 0:
		return fmt.Errorf("%s is a package variable and is declared with %d argument(s)", name, len(h.Args))
	case h.Form != base+"."+name && !PlantVariableAnyForm:
		return fmt.Errorf("%s is a package variable, and its template is %q, not %s.%s", name, h.Form, base, name)
	}
	if t := strings.TrimPrefix(goType, "*"); t != "" && t[0] >= 'a' && t[0] <= 'z' && !strings.ContainsAny(t, ".[]") &&
		strings.HasPrefix(goToHand(t), "unreadable ") {
		return nil // unexported: Go's compiler checks the interface
	}
	if want := goToHandIn(base, goType); hres(resultsOf(h)[0]) != want && !samePointer(hres(resultsOf(h)[0]), want) && !(strings.HasPrefix(want, "int ") && rangeIs(core.Word{}, hres(resultsOf(h)[0]), want)) && !PlantVariableAnyForm {
		return fmt.Errorf("%s is a package variable of type %s, and is declared %s", name, want, hres(resultsOf(h)[0]))
	}
	return nil
}

// agreeConstant checks a hand constant against the manifest's value: no
// arguments, its template naming the constant (a conversion around it allowed,
// `int(time.April)`), and its set the one point the manifest gives.
func agreeConstant(module, name string, h emit.Prim, value string) error {
	pkg := strings.TrimPrefix(module, "go/")
	base := pkg
	if i := strings.LastIndex(pkg, "/"); i >= 0 {
		base = pkg[i+1:]
	}
	if len(h.Args) != 0 || !strings.Contains(h.Form, base+"."+name) {
		return fmt.Errorf("%s is a constant, and its declaration is not a read of %s.%s", name, base, name)
	}
	if PlantVariableAnyForm {
		return nil
	}
	lo, hi, ok := core.IntRangeBig(h.Result)
	if !ok || lo.Cmp(hi) != 0 || lo.String() != value {
		return fmt.Errorf("%s is the constant %s, and is declared %s", name, value, h.Result)
	}
	return nil
}

var (
	manifestConstOnce sync.Once
	manifestConst     map[string]string
)

// manifestConsts reads `pkg P, const NAME = VALUE` lines whose value is an
// integer, keyed "go/P.NAME".
func manifestConsts() map[string]string {
	manifestConstOnce.Do(func() {
		manifestConst = map[string]string{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files := goManifests(strings.TrimSpace(string(out)))
		re := regexp.MustCompile(`^pkg ([^, ]+), const (\w+) = (-?\d+)( #\d+)?$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				if m := re.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
					manifestConst["go/"+m[1]+"."+m[2]] = m[3]
				}
			}
		}
	})
	return manifestConst
}

// PlantVariableAnyForm accepts any template, purity and type for a variable.
var PlantVariableAnyForm bool

var (
	manifestVarOnce sync.Once
	manifestVar     map[string]string
)

// manifestVars reads `pkg P, var NAME TYPE` from the toolchain's api manifest,
// keyed "go/P.NAME".
func manifestVars() map[string]string {
	manifestVarOnce.Do(func() {
		manifestVar = map[string]string{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files := goManifests(strings.TrimSpace(string(out)))
		re := regexp.MustCompile(`^pkg ([^, ]+), var (\w+) (.*?)( #\d+)?$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				if m := re.FindStringSubmatch(strings.TrimSpace(line)); m != nil && m[3] != "//deprecated" { // a deprecation says the name again, and no type
					manifestVar["go/"+m[1]+"."+m[2]] = m[3]
				}
			}
		}
	})
	return manifestVar
}

// agreeInterface checks an interface companion's hand methods against the
// manifest's interface lines, with each Go type read into the hand file's
// vocabulary, and then by agreeOne: a buffer where the host takes a slice, a
// write-borrow's buffer handed back first, a result range inside the host's.
func agreeInterface(word core.Word, module string, hand map[string]emit.Prim, hres func(string) string) []error {
	methods := manifestInterfaces()
	var errs []error
	var names []string
	for n := range hand {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		g, ok := methods[module+"."+n]
		if !ok {
			errs = append(errs, fmt.Errorf("%s is declared by hand and the interface has no such method", n))
			continue
		}
		h := hand[n]
		if err := ofAnotherVersion(module, n, h); err != nil {
			errs = append(errs, err)
			continue
		}
		g.Import = h.Import
		// A METHOD WITH NO RESULT is a statement, whose value in the language is
		// its receiver handed on (strings.Builder's Reset), as a restriction's
		// discarded results are: none of the host's to compare.
		if h.Kind == "stmt" && len(g.Results) == 0 && g.Result == "" {
			// the hand's own results less a buffer written in place (ADR
			// 0070), each realized as the host spells it
			g.Result, g.Results = "", nil
			for _, r := range emit.HostResults(h) {
				g.Results = append(g.Results, hres(r))
			}
		}
		if err := agreeOne(word, n, h, g, hres, func(t string) string { return t }, nil); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// agreeRestriction checks a module's names as restrictions of the manifest's
// variadic functions (the header of targets/go/fmt.oro).
func agreeRestriction(word core.Word, module string, hand map[string]emit.Prim, hres func(string) string) []error {
	funcs := manifestFuncs()
	var errs []error
	var names []string
	for n := range hand {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		// A VARIADIC DECLARATION IS THE FUNCTION ITSELF, under Go's name, its
		// ...any a table of boxes spread into the call (spec/variadic.md):
		// compared with the manifest's line as a spread, not as a restriction.
		if isSpread(hand[n]) {
			if !hand[n].Variadic {
				errs = append(errs, fmt.Errorf("%s spreads a table and is not declared variadic", n))
			}
			if err := agreeSpread(word, module, n, hand[n], hres); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		base, k := n, 1
		if i := strings.LastIndexFunc(n, func(r rune) bool { return r < '0' || r > '9' }); i < len(n)-1 {
			base = n[:i+1]
			fmt.Sscan(n[i+1:], &k)
		}
		f, ok := funcs[module+"."+base]
		if !ok || f.variadic == "" {
			errs = append(errs, fmt.Errorf("%s is not a restriction of a variadic function the host exports", n))
			continue
		}
		h := hand[n]
		g := emit.Prim{Name: n, Import: h.Import, Form: f.pkg + "." + base + "("}
		g.Args = append(g.Args, f.fixed...)
		for i := 0; i < k; i++ {
			g.Args = append(g.Args, f.variadic)
		}
		g.Results = f.results
		if h.Kind == "stmt" {
			g.Results, g.Result = h.Results, h.Result // the results, discarded
		}
		if err := agreeOne(word, n, h, g, hres, func(t string) string { return t }, nil); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

type goFunc struct {
	pkg            string
	fixed, results []string
	variadic       string
	method         bool // its receiver its first fixed parameter, its form %s.M(
}

var (
	funcsOnce sync.Once
	funcsAll  map[string]goFunc
)

// manifestFuncs reads `pkg P, func F(args) results` into the hand files'
// vocabulary, keyed "go/P.F", with a final `...T` kept apart as the variadic
// element.
func manifestFuncs() map[string]goFunc {
	funcsOnce.Do(func() {
		funcsAll = map[string]goFunc{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files := goManifests(strings.TrimSpace(string(out)))
		// In release order, so the last spelling kept is the newest (survey.go, apiVersion).
		sort.Slice(files, func(i, j int) bool { return apiVersion(files[i]) < apiVersion(files[j]) })
		re := regexp.MustCompile(`^pkg ([^, ]+), func (\w+)\((.*?)\) ?(.*?)( #\d+)?$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				m := re.FindStringSubmatch(strings.TrimSpace(line))
				if m == nil {
					continue
				}
				pkg := m[1]
				base := pkg
				if i := strings.LastIndex(pkg, "/"); i >= 0 {
					base = pkg[i+1:]
				}
				g := goFunc{pkg: base}
				for _, a := range splitGoList(m[3]) {
					if v, ok := strings.CutPrefix(a, "..."); ok {
						g.variadic = goToHandIn(base, v)
						continue
					}
					g.fixed = append(g.fixed, goToHandIn(base, a))
				}
				for _, r := range splitGoList(strings.Trim(m[4], "()")) {
					g.results = append(g.results, goToHandIn(base, r))
				}
				funcsAll["go/"+pkg+"."+m[2]] = g
			}
			// A METHOD, `method (*Logger) Print(...interface{})`, keyed as the hand files key it, go/log/Logger.Print, its
			// receiver its first parameter: read, a variadic method had no line to be compared with (log's Logger.Printf).
			for _, line := range strings.Split(string(b), "\n") {
				m := reMethodLine.FindStringSubmatch(strings.TrimSpace(line))
				if m == nil {
					continue
				}
				pkg, ptr, typ, meth := m[1], m[2], m[3], m[4]
				base := pkg
				if i := strings.LastIndex(pkg, "/"); i >= 0 {
					base = pkg[i+1:]
				}
				g := goFunc{pkg: base, method: true}
				g.fixed = append(g.fixed, goToHandIn(base, ptr+typ))
				for _, a := range splitGoList(m[5]) {
					if v, ok := strings.CutPrefix(a, "..."); ok {
						g.variadic = goToHandIn(base, v)
						continue
					}
					g.fixed = append(g.fixed, goToHandIn(base, a))
				}
				for _, r := range splitGoList(strings.Trim(m[6], "()")) {
					g.results = append(g.results, goToHandIn(base, r))
				}
				funcsAll["go/"+pkg+"/"+typ+"."+meth] = g
			}
		}
	})
	return funcsAll
}

var reMethodLine = regexp.MustCompile(`^pkg ([^, ]+), method \((\*?)(\w+)\) (\w+)\((.*?)\) ?(.*?)( #\d+)?$`)

// apiVersion is a Go API manifest's minor version: go1.txt is 0, go1.N.txt is N.
func apiVersion(path string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSuffix(filepath.Base(path), ".txt"), "go1."))
	if err != nil {
		return 0
	}
	return n
}

var (
	manifestOnce sync.Once
	manifestIf   map[string]emit.Prim
)

// manifestInterfaces reads `pkg P, type T interface, M(args) results` from the
// toolchain's api manifest into declarations keyed "go/P/T.M", in the hand
// files' vocabulary. A Go type this cannot read makes the method unreadable,
// and a hand declaration of it then fails the comparison, which is the safe side.
func manifestInterfaces() map[string]emit.Prim {
	manifestOnce.Do(func() {
		manifestIf = map[string]emit.Prim{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files := goManifests(strings.TrimSpace(string(out)))
		re := regexp.MustCompile(`^pkg ([^, ]+), type (\w+) interface, (\w+)\((.*?)\)( [^#]*?)?( #\d+)?$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				m := re.FindStringSubmatch(strings.TrimSpace(line))
				if m == nil {
					continue
				}
				pkg, typ, meth := m[1], m[2], m[3]
				base := goName(pkg)
				p := emit.Prim{Name: meth, Form: "%s." + meth + "("}
				p.Args = []string{base + "." + typ}
				// A type of the interface's own package is written unqualified
				// there, `FileInfo` inside io/fs, and read as the realization
				// spells it (goToHandIn), as the other readers do.
				for _, a := range splitGoList(m[4]) {
					if e, ok := strings.CutPrefix(a, "..."); ok { // a variadic's last, which a hand declaration spreads a table into (agreeSpread)
						a = "[]" + e
					}
					p.Args = append(p.Args, goToHandIn(base, a))
				}
				for _, r := range splitGoList(strings.Trim(strings.TrimSpace(m[5]), "()")) {
					p.Results = append(p.Results, goToHandIn(base, r))
				}
				manifestIf["go/"+pkg+"/"+typ+"."+meth] = p
			}
		}
	})
	return manifestIf
}

func splitGoList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// goToHand reads a manifest's Go type into the hand files' vocabulary, as the
// realization spells it.
// goToHandIn reads a Go type written inside package base: the manifest spells
// the package's own types unqualified, `*Replacer` and `Reader`, and the hand
// files' realizations spell them `*strings.Replacer` and `io.Reader`.
func goToHandIn(base, t string) string {
	if e, ok := strings.CutPrefix(t, "[]"); ok {
		if r := goToHandIn(base, e); !strings.HasPrefix(r, "unreadable ") {
			return "array " + r // a slice of the package's own type
		}
	}
	if k, v, ok := goMap(t); ok {
		return goMapSpelled(base, k, v, t)
	}
	star, name := "", t
	if n, ok := strings.CutPrefix(t, "*"); ok {
		star, name = "*", n
	}
	if name != "" && name[0] >= 'A' && name[0] <= 'Z' && !strings.ContainsAny(name, ".[]*(") {
		return star + base + "." + name
	}
	if keptInstance.MatchString(name) {
		return t // read of the hand file's name of it by internalAs
	}
	return goToHand(t)
}

// goMap is the key and the element of a Go map type, `map[K]V`; a key is no map, so it ends at the first `]` past its own brackets.
func goMap(t string) (key, elem string, ok bool) {
	t, ok = strings.CutPrefix(t, "map[")
	if !ok {
		return "", "", false
	}
	for i, depth := 0, 1; i < len(t); i++ {
		switch t[i] {
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				return t[:i], t[i+1:], true
			}
		}
	}
	return "", "", false
}

// goMapSpelled is the map type t = map[key]elem inside package base (or "" where its names are qualified) as Go spells it outside, which is what a hand set over it
// is spelled as (`set Trees = host "map[string]*parse.Tree"`). Its key and its element are read by the readers of any other type, and where either is
// unreadable the whole is.
func goMapSpelled(base, key, elem, t string) string {
	read := func(e string) (string, bool) {
		if base == "" {
			e = goToHand(e)
		} else {
			e = goToHandIn(base, e)
		}
		return e, !strings.HasPrefix(e, "unreadable ")
	}
	k, okK := read(key)
	v, okV := read(elem)
	if !okK || !okV {
		return "unreadable " + t
	}
	return "map[" + goSpelled(k) + "]" + goSpelled(v)
}

// goSpelled is a readable type of the hand files' vocabulary as Go spells it.
func goSpelled(t string) string {
	if e, ok := strings.CutPrefix(t, "array "); ok {
		return "[]" + goSpelled(e)
	}
	for _, g := range []string{"uint8", "uint16", "uint32", "uint64", "int32", "int64"} {
		if t == goToHand(g) {
			return g
		}
	}
	return t
}

func goToHand(t string) string {
	// os's names of io/fs's types, aliases since Go 1.16 (`type FileInfo = fs.FileInfo`), which older lines of the manifest still use
	for _, alias := range []string{"FileInfo", "FileMode", "DirEntry"} {
		if e, ok := strings.CutSuffix(t, "os."+alias); ok && (e == "" || e == "[]") {
			t = e + "fs." + alias
		}
	}
	if k, v, ok := goMap(t); ok {
		return goMapSpelled("", k, v, t)
	}
	switch t {
	case "[]uint8":
		return "array int 0 255"
	case "uint8":
		return "int 0 255"
	case "int32":
		return "int -2147483648 2147483647"
	case "uint16":
		return "int 0 65535"
	case "uint32":
		return "int 0 4294967295"
	case "uint64", "uint": // the survey spells uint so too, 0..2^64-1
		return "int 0 18446744073709551615"
	case "int64":
		return "int -9223372036854775808 9223372036854775807"
	case "int", "error", "string", "bool":
		return t
	case "interface{}", "any":
		return "any"
	case "<-chan struct", "<-chan struct{}": // the survey stops at a type literal's brace; a Context's Done (ADR 0278)
		return "<-chan struct{}"
	}
	if strings.Contains(t, ".") && !strings.ContainsAny(t, "[]*(") {
		return t // a named host type, as the realization spells it
	}
	if p, ok := foreignPointer(t); ok { // hostforms_test.go
		return p
	}
	if e, ok := strings.CutPrefix(t, "[]"); ok {
		if r := goToHand(e); !strings.HasPrefix(r, "unreadable ") {
			return "array " + r // a slice of a readable element
		}
	}
	return "unreadable " + t
}

// modulePrims is a target's declarations in one module, by unqualified name.
func modulePrims(tg *emit.Target, module string) map[string]emit.Prim {
	out := map[string]emit.Prim{}
	for k, p := range tg.Prims.All() {
		// A FALLIBLE DECLARATION'S RAW CALL is the host's own declaration, so it is
		// compared under the name it was declared with (emit/retract.go). Keyed by
		// its raw name it fell out of the module, and a partial file's coverage
		// let it go unchecked from step 4 until this was noticed (oskinds-2026-10-06).
		if d, ok := emit.DeclaredName(k); ok {
			k = d
		}
		// A SPEC IS A SYMBOL OF THE LOGIC, computed by nothing (ADR 0200): a fact the host gives about its values
		// (cipher's `blocks`), no name of the host's to compare
		if p.Spec {
			continue
		}
		if strings.HasPrefix(k, module+".") && !strings.Contains(k, "#") { // a derived variant is no declaration
			out[strings.TrimPrefix(k, module+".")] = p
		}
	}
	return out
}

// agreeAll checks coverage in both directions and then every shared name.
// realization resolves a declared type name to the HOST SPELLING it stands for.
//
// Hand and generated declarations are compared by what they NAME, not by the key
// that names it: a type is a member of its module now, so a hand file says
// `go/io.Writer` where the generator still says `io-Writer`, and both realize
// "io.Writer" — which is the claim either one makes (theories.md §3.2).
func realization(tg *emit.Target) func(string) string { return realizationOver(tg, nil) }

// realizationOver realizes a type in a FRAGMENT of a target: a generated file
// declares its own package's types and none of the language's, so `f64` in it
// is realized by the target it will be glued into — `float64` — and comparing
// the unrealized name against the hand file's `float64` was a disagreement
// about where a declaration lives, not about what it says. strconv, the first
// hand-declared package with a float, is what met it.
func realizationOver(tg, base *emit.Target) func(string) string {
	return func(ty string) string {
		if t, ok := namedClaim(tg, ty); ok {
			return t
		}
		if f, _, ok := core.Applied(ty); ok && len(tg.Formers[f]) > 0 { // a set made of sets, `go.RecvChan(go.Empty)`
			return tg.HostType(ty)
		}
		parts := strings.Fields(ty)
		for i, tok := range parts {
			if s, ok := tg.Types[tok]; ok {
				parts[i] = s
			} else if base != nil {
				if s, ok := base.Types[tok]; ok {
					parts[i] = s
				}
			}
		}
		return strings.Join(parts, " ")
	}
}

// pointerReceiver reports whether a method declared by hand on *T is the host's
// method on T: both templates call it on the receiver, the hand's receiver is
// the pointer to the host's.
func pointerReceiver(h, g emit.Prim, hres, gres func(string) string, hostTg *emit.Target) bool {
	// THE CALL ON THE RECEIVER, its result converted or not: `int64(${self}.SystemTime())` calls SystemTime on the pointer as
	// `${self}.SystemTime()` does, a Duration read as the integer it is (surveyk-2026-12-21)
	if m := reConvertedCall.FindStringSubmatch(h.Form); m != nil {
		h.Form = m[1]
	}
	if PlantPointerReceiverAnyType || !strings.HasPrefix(h.Form, "%s.") || !strings.HasPrefix(g.Form, "%s.") {
		return PlantPointerReceiverAnyType
	}
	host := gres(g.Args[0])
	if hostTg != nil {
		if r, ok := hostTg.Types[g.Args[0]]; ok && r != "" {
			host = r
		}
	}
	return !strings.HasPrefix(host, "*") && hres(h.Args[0]) == "*"+host
}

// writtenCell is a justified difference: the host takes a *T and writes the T behind it, Go's `func (t *Time) UnmarshalText`, and the hand file takes a cell of T, `inout`, a variable of the
// program's whose address the call is given. So the host spells the pointer to exactly the cell's type, and T is a value: of a T that is itself a pointer, `*T`'s own handle, the call changes
// what it points at and not the variable, and is no cell's. A T by value is refused where the host takes *T, by the types' difference: the program's copy would be written and lost.
// PlantCellAnyType accepts any cell (TestACellIsThePointerToItsValue).
func writtenCell(hand, host string, hres func(string) string) bool {
	if !core.IsCell(hand) {
		return false
	}
	t := hres(core.CellElem(hand))
	return PlantCellAnyType || !strings.HasPrefix(t, "*") && host == "*"+t
}

var PlantCellAnyType bool

// PlantAliasAnyName takes a hand set naming any set of the aliased type's package for the alias (TestGosAliasIsOneSet).
var PlantAliasAnyName bool

// PlantNamedIntegerAnyRange takes any range for a named integer's (TestANamedIntegerIsItsKindsRange).
var PlantNamedIntegerAnyRange bool

// goIntegerKinds are Go's integer kinds as sets, a word of 64 bits as the target has it.
var goIntegerKinds = map[string]string{
	"int8": "int -128 127", "int16": "int -32768 32767", "int32": "int -2147483648 2147483647", "int64": "int -9223372036854775808 9223372036854775807",
	"int":   "int -9223372036854775808 9223372036854775807",
	"uint8": "int 0 255", "uint16": "int 0 65535", "uint32": "int 0 4294967295", "uint64": "int 0 18446744073709551615",
	"uint": "int 0 18446744073709551615", "uintptr": "int 0 18446744073709551615",
}

// reConvertedCall is a template that converts a call's result to a Go type, `int64(%s.M())`, its call inside.
var reConvertedCall = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*\((%s\..*)\)$`)

// PlantPointerReceiverAnyType accepts any receiver, which the base64 entry's
// planted mistake must then fail to catch.
var PlantPointerReceiverAnyType bool

func agreeAll(word core.Word, hand, host map[string]emit.Prim, hres, gres func(string) string, hostTg *emit.Target) []error {
	var errs []error
	var names []string
	for n := range host {
		names = append(names, n)
	}
	for n := range hand {
		if _, ok := host[n]; !ok {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		h, inHand := hand[n]
		g, inHost := host[n]
		switch {
		case !inHand:
			errs = append(errs, fmt.Errorf("%s is exported by the host and not declared by hand", n))
		case !inHost:
			errs = append(errs, fmt.Errorf("%s is declared by hand and the host has no such name", n))
		default:
			if err := agreeOne(word, n, h, g, hres, gres, hostTg); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errs
}

// agreeOne is the mechanical half of a hand declaration. It may differ from the
// host's spelling in exactly three justified ways, each a claim the generator
// cannot make and a person can:
//
//   - a parameter or result the host spells as a slice may be a BUFFER, because
//     the host writes it;
//   - a write-borrow's buffer is no result at all: the host writes it in place,
//     and the declaration says so by naming no p' (emit.HostResults, ADR 0070);
//   - an integer result may be a narrower RANGE inside the host's type;
//   - a string result may be OURS, `string`, where the host's type is
//     `go.bytestring`: Σ* inside B*, which a person justifies by reading the
//     body (ADR 0030). Both realize Go's `string`, so they agree here, and the
//     claim is the declaration's own comment — exactly the claim ADR 0022 leaves
//     to the person and ADR 0023 denies the generator;
//   - a method's RECEIVER may be *T where Go declares the method on T: the
//     method set of *T contains T's (the Go specification, "Method sets"), and
//     `${self}.M(…)` dereferences, so the declaration is the call a Go program
//     writes on the pointer it holds (base64.StdEncoding.WithPadding);
//   - an argument the host writes through, *T, is a CELL of T, `inout`
//     (writtenCell).
func agreeOne(word core.Word, name string, h, g emit.Prim, hres, gres func(string) string, hostTg *emit.Target) error {
	// A MAJOR VERSION'S PACKAGE, math/rand/v2, is named in Go by the element
	// before the version, `rand` (its package clause), where the survey spells
	// it `v2.` in its templates and its types. The survey keeps that spelling,
	// unique where `rand` is not (math/rand is also `rand`), and the check reads
	// it as Go names the package.
	if base := pathBase(g.Import); len(base) > 1 && base[0] == 'v' && strings.Trim(base[1:], "0123456789") == "" {
		parent := pathBase(strings.TrimSuffix(g.Import, "/"+base))
		g.Form = strings.ReplaceAll(g.Form, base+".", parent+".")
		inner := gres
		gres = func(t string) string { return strings.ReplaceAll(inner(t), base+".", parent+".") }
	}
	// AN INTERNAL PACKAGE'S TYPE is read by the exported alias of it that a program can write (internalalias_test.go)
	hres, gres = internalAs(hres), internalAs(gres)
	if err, applies := freshReceiver(word, name, h, g, hres, gres); applies {
		return err
	}
	if len(h.Args) != len(g.Args) {
		return fmt.Errorf("%s takes %d argument(s) by hand and %d on the host", name, len(h.Args), len(g.Args))
	}
	for i := range h.Args {
		if !sameOrBuffer(hres(h.Args[i]), gres(g.Args[i])) && !samePointer(hres(h.Args[i]), g.Args[i]) && !underlyingWithin(word, hostTg, h, i, g.Args[i], hres) &&
			!rangeIs(word, hres(h.Args[i]), gres(g.Args[i])) && !(i == 0 && pointerReceiver(h, g, hres, gres, hostTg)) &&
			!namedTable(word, hres(h.Args[i]), g.Args[i]) && !writtenCell(h.Args[i], gres(g.Args[i]), hres) {
			return fmt.Errorf("%s: argument %d is %q by hand and %q on the host", name, i+1, h.Args[i], g.Args[i])
		}
	}
	// THE HOST'S OWN RESULTS (ADR 0070): a buffer written in place is the
	// argument itself, not a result, so the declaration's threaded results less
	// its in-place components must be the host's exactly. AppendInt declared in
	// place, or Encode as handing back storage, fails here on the count.
	hr, gr := emit.HostResults(h), resultsOf(g)
	// A STATEMENT INTO () OR INTO ∅: the host answers nothing, which is the unit, where the survey threads the first argument; and that it never
	// returns (ADR 0090) is the person's claim, read off its source, as Win32's check has it (`noreturn`)
	if h.Kind == "stmt" && g.Kind == "stmt" && len(hr) == 1 && (hr[0] == "empty" || hr[0] == "prod()") {
		hr, gr = nil, nil
	}
	if len(hr) != len(gr) {
		return fmt.Errorf("%s returns %d value(s) by hand and %d on the host", name, len(hr), len(gr))
	}
	for i := range hr {
		if !sameOrBuffer(hres(hr[i]), gres(gr[i])) && !samePointer(hres(hr[i]), gr[i]) && !rangeWithin(word, hres(hr[i]), gres(gr[i])) &&
			!rangeIs(word, hres(hr[i]), gres(gr[i])) && !underlyingResult(word, hostTg, h, hres(hr[i]), gr[i]) &&
			!namedTable(word, hres(hr[i]), gr[i]) {
			return fmt.Errorf("%s: result %d is %q by hand, which is not the host's %q or a range inside it",
				name, i+1, hr[i], gr[i])
		}
	}
	callee := g.Form
	if i := strings.Index(callee, "("); i >= 0 {
		callee = callee[:i+1]
	}
	// A RECEIVER OF A NAMED INTEGER TYPE taken as its integer is converted
	// into the type before the call, `time.Duration(%s).Hours()`: the same
	// representation at the receiver as at an argument (underlyingWithin). A
	// receiver of a NAMED SLICE taken as its table likewise,
	// `ed25519.PrivateKey(%s).Seed()` (namedTable): Go assigns a []T to the
	// name at an argument, but a method is found only on the named type.
	if strings.HasPrefix(callee, "%s.") && len(g.Args) > 0 && len(h.Args) > 0 &&
		(underlyingWithin(word, hostTg, h, 0, g.Args[0], hres) || namedTable(word, hres(h.Args[0]), g.Args[0])) {
		if spelled := hostTg.Types[g.Args[0]]; spelled != "" {
			callee = spelled + "(%s)." + strings.TrimPrefix(callee, "%s.")
		}
	}
	// a receiver a template names twice is written by its place
	if callee == "" || !strings.Contains(h.Form, callee) && !(strings.HasPrefix(callee, "%s.") && strings.Contains(h.Form, "%[1]"+callee[1:])) {
		return fmt.Errorf("%s: the template %q does not call the host's %s", name, h.Form, callee)
	}
	// AN IMPORT IS NEEDED ONLY BY A TEMPLATE THAT NAMES THE PACKAGE: a method
	// called on its receiver, `%s.IsRegular()`, names none, and Go refuses an
	// import nothing uses, which a program calling only such methods would
	// have (examples/os/du.oro and io/fs's FileMode). So a hand file may import
	// nothing where the survey imports a package its template does not name.
	unnamed := h.Import == "" && g.Import != "" && !strings.Contains(h.Form, pathBase(g.Import)+".")
	if h.Import != g.Import && !unnamed {
		return fmt.Errorf("%s imports %q by hand and %q on the host", name, h.Import, g.Import)
	}
	return nil
}

// underlyingResult is underlyingWithin at a result: the host returns a NAMED
// integer type T (time.Duration, time.Month), and the hand file takes the value
// as an integer of a range inside T's set, converting it in the template,
// `int64(…)` or `int(…)`. A host integer type is a representation of its set,
// at a boundary and inside alike (hosttype-2026-11-27), so the conversion is
// the identity on the value; the template must convert, which it shows by
// writing one of Go's integer types applied.
func underlyingResult(word core.Word, hostTg *emit.Target, h emit.Prim, hand, host string) bool {
	if hostTg == nil || PlantUnderlyingResultAny {
		return PlantUnderlyingResultAny
	}
	u, ok := hostTg.Underlying[host]
	if !ok || !rangeWithin(word, hand, u) {
		return false
	}
	// THE CONVERSION IS THE PRINTER'S (hosttype-2026-11-27): a result declared as an integer range is received in the host's
	// type and converted to the program's integer, a single result wrapped and each of several converted after the call, so
	// a template need not write `int(…)` itself (fixedtable-2026-12-09: time's Date and ParseDuration lost their closures). What
	// the rule decides is the set: the declared range inside the named type's.
	return true
}

var (
	manifestSliceOnce sync.Once
	manifestSlice     map[string]string
	// manifestType is every `pkg P, type NAME DEF`, keyed "go/P.NAME" as a hand file's module path names it, to DEF
	// (`[]uint8`, `struct`, `uint32`, …); filled with manifestSlice.
	manifestType map[string]string
)

// goManifests are the files of Go's API, the oldest first: a later one changes what an earlier says of a name, `type RawMessage = jsontext.Value`. In the order of their names go1.txt came last, and its word stood.
func goManifests(root string) []string {
	files, _ := filepath.Glob(filepath.Join(root, "api", "go1*.txt"))
	minor := func(f string) int {
		n, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "go1"), ".txt"), "."))
		return n
	}
	slices.SortFunc(files, func(a, b string) int { return minor(a) - minor(b) })
	return files
}

// manifestSlices reads `pkg P, type NAME []ELEM` from the toolchain's api manifest: a named slice type, keyed as the survey
// names a host type, "base(P)-NAME", to its element's Go type.
func manifestSlices() map[string]string {
	manifestSliceOnce.Do(func() {
		manifestSlice = map[string]string{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files := goManifests(strings.TrimSpace(string(out)))
		manifestType = map[string]string{}
		re := regexp.MustCompile(`^pkg ([^, ]+), type (\w+) \[\](\w+)( #\d+)?$`)
		ty := regexp.MustCompile(`^pkg ([^, ]+), type (\w+) ([^,#]+?)( #\d+)?$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				if m := re.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
					manifestSlice[pathBase(m[1])+"-"+m[2]] = m[3]
				}
				if m := ty.FindStringSubmatch(strings.TrimSpace(line)); m != nil && m[3] != "//deprecated" {
					manifestType["go/"+m[1]+"."+m[2]] = m[3]
				}
			}
		}
	})
	return manifestSlice
}

// namedTable is a justified difference: the host's type is a NAMED SLICE, Go's `type PrivateKey []uint8`, and the hand file
// takes or answers a table of the element's values. A named []T is Array(T) as values, Go assigning between it and []T in
// either direction (the specification's assignability: identical underlying types, one of them unnamed), so the declaration
// may take the table, as `underlying` lets a named integer type be taken as its range (golibed25519-2026-12-10).
// PlantNamedTableUnread reads the named type as no table.
func namedTable(word core.Word, hand, host string) bool {
	if PlantNamedTableUnread {
		return false
	}
	el, ok := manifestSlices()[host]
	if !ok {
		return false
	}
	he := core.ArrayElem(hand)
	if he == "" {
		return false
	}
	r, ok := map[string][2]int64{"uint8": {0, 255}, "byte": {0, 255}, "uint16": {0, 65535}, "int32": {-1 << 31, 1<<31 - 1}}[el]
	if !ok {
		return false
	}
	return rangeWithin(word, he, fmt.Sprintf("int %d %d", r[0], r[1]))
}

// aliasesAgree checks a hand file's SETS that name a host type: `set PublicKey = Array(0..255)` in go/crypto/ed25519 says
// what Go's `type PublicKey []uint8` is, a claim as much as a function's header. A named slice is a table of a range inside
// its element's (namedTable); a set naming a host type as anything else is no representation this check justifies, and is
// reported. A set the host does not name (a program's own abbreviation) is the file's own.
func aliasesAgree(word core.Word, handTg *emit.Target, module string) []error {
	manifestSlices()
	var errs []error
	for k, v := range handTg.Aliases {
		short := strings.TrimPrefix(k, module+".")
		if short == k || strings.Contains(short, ".") {
			continue
		}
		def, named := manifestType[k]
		if !named {
			continue
		}
		if strings.HasPrefix(def, "[]") {
			if !namedTable(word, v, pathBase(strings.TrimPrefix(module, "go/"))+"-"+short) {
				errs = append(errs, fmt.Errorf("set %s is %q by hand, which is not a table of Go's %s", short, v, def))
			}
			continue
		}
		// GO'S ALIAS IS ONE TYPE BY TWO NAMES, `type DirEntry = fs.DirEntry` (the Go specification, "Alias declarations"): the hand
		// file says so by naming the other package's set, `set DirEntry = \`go/io/fs\`.DirEntry`, which agrees where that package's
		// path ends in the qualifier and the name is the same (surveyk-2026-12-21). PlantAliasAnyName.
		if q, n, ok := strings.Cut(strings.TrimPrefix(def, "= "), "."); strings.HasPrefix(def, "= ") && ok {
			if i := strings.LastIndex(v, "."); i > 0 && pathBase(v[:i]) == q && (v[i+1:] == n || PlantAliasAnyName) {
				continue
			}
		}
		// A NAMED INTEGER IS ITS KIND'S SET, `type NType int`: a value of it is any the kind holds, a constant of the package or not, so
		// the set is the whole range and no part of it. PlantNamedIntegerAnyRange.
		if kind, ok := goIntegerKinds[def]; ok {
			if !rangeIs(word, v, kind) && !(PlantNamedIntegerAnyRange && strings.HasPrefix(v, "int ")) {
				errs = append(errs, fmt.Errorf("set %s is %q by hand, and Go's %s is any %s, %q", short, v, short, def, kind))
			}
			continue
		}
		errs = append(errs, fmt.Errorf("set %s is %q by hand, and Go's %s is %s, for which this check justifies no alias", short, v, short, def))
	}
	return errs
}

// freshReceiver is the justified difference of ADR 0219: a method that writes its receiver, where the receiver is a value of
// the language (`*big.Int`, the rung above the word on Go), is declared as the function it computes. The hand declaration
// lacks the receiver and its out parameters, and its template calls the method on a fresh receiver, `new(big.Int).Sqrt(${x})`.
// Each further `new(big.Int)` in it stands for an out parameter, which the hand file answers as a result (GCD's x and y), or
// passes back as the host's own result (QuoRem's r). So:
//   - the template calls the host's method on `new(T)`, T the receiver's type without its pointer;
//   - the host's arity is the hand's, plus the receiver, plus the k further fresh values;
//   - each hand argument agrees with the host's, aligned before or after the k out parameters (QuoRem's come last, GCD's first);
//   - each hand result is the host's, or one of the k out parameters (of the receiver's type), or a comma-ok's flag.
//
// It applies only where the host's form is a method call and its receiver a pointer type the hand template constructs fresh:
// that is the decision's whole premise, so nothing else is read by it. PlantFreshReceiverAny accepts any template and arity
// where it applies (TestAFreshReceiverIsTheFunctionItComputes).
func freshReceiver(word core.Word, name string, h, g emit.Prim, hres, gres func(string) string) (error, bool) {
	if !strings.HasPrefix(g.Form, "%s.") || len(g.Args) == 0 || len(g.Args) <= len(h.Args) {
		return nil, false
	}
	recv := gres(g.Args[0])
	if !strings.HasPrefix(recv, "*") {
		return nil, false
	}
	fresh := "new(" + recv[1:] + ")"
	if !strings.Contains(h.Form, fresh+".") {
		return nil, false
	}
	if PlantFreshReceiverAny {
		return nil, true
	}
	method := strings.TrimPrefix(g.Form, "%s.")
	if i := strings.Index(method, "("); i >= 0 {
		method = method[:i+1]
	}
	if !strings.Contains(h.Form, fresh+"."+method) {
		return fmt.Errorf("%s: the template %q does not call the host's %s on a fresh %s", name, h.Form, method, fresh), true
	}
	k := strings.Count(h.Form, fresh) - 1
	if len(g.Args) != len(h.Args)+1+k {
		return fmt.Errorf("%s takes %d argument(s) by hand, %d fresh out parameter(s) and the receiver, and %d on the host",
			name, len(h.Args), k, len(g.Args)), true
	}
	agrees := func(hand, host string) bool {
		return sameOrBuffer(hres(hand), gres(host)) || rangeIs(word, hres(hand), gres(host))
	}
	rest := g.Args[1:]
	aligned := func(off int) bool {
		for i := range h.Args {
			if !agrees(h.Args[i], rest[off+i]) {
				return false
			}
		}
		return true
	}
	if !aligned(0) && !aligned(k) {
		return fmt.Errorf("%s: its arguments %v by hand are not the host's %v around %d out parameter(s)", name, h.Args, rest, k), true
	}
	hr, gr := emit.HostResults(h), resultsOf(g)
	if len(hr) < len(gr) || len(hr) > len(gr)+k+1 {
		return fmt.Errorf("%s returns %d value(s) by hand, and the host %d with %d out parameter(s)", name, len(hr), len(gr), k), true
	}
	for i, r := range hr {
		switch {
		case i < len(gr) && agrees(r, gr[i]):
		case gres(r) == recv || hres(r) == recv:
		case i == len(hr)-1 && h.CommaOk && hres(r) == "bool":
		default:
			return fmt.Errorf("%s: result %d is %q by hand, not the host's, an out parameter's %s, or a comma-ok's flag", name, i+1, r, recv), true
		}
	}
	if h.Import != g.Import {
		return fmt.Errorf("%s imports %q by hand and %q on the host", name, h.Import, g.Import), true
	}
	return nil, true
}

// PlantFreshReceiverAny accepts any template and arity where a hand declaration constructs the host method's receiver fresh,
// so math/big's Sqrt calling Abs passes (TestAFreshReceiverIsTheFunctionItComputes).
var PlantFreshReceiverAny bool

// PlantNamedTableUnread reads a named slice type as no table, so ed25519's Sign taking a table is refused
// (TestHandDeclarationsAgreeWithTheHost's crypto/ed25519).
var PlantNamedTableUnread bool

// PlantUnderlyingResultAny accepts any result where the host returns a named
// integer type, so time's planted mistake (Month returning a string) passes.
var PlantUnderlyingResultAny bool

// underlyingWithin is the fourth justified difference: the host's parameter is
// a NAMED integer type T — Go's `type FileMode uint32` — and the hand file takes
// its value as an integer of a range R ⊆ T's set and converts it in the
// template, T(…). The generator states T's set as `(underlying T (int LO HI))`
// (gotarget-2026-09-30); the conversion is checked in the template, since
// without it the host would be handed an int where it wants a T.
func underlyingWithin(word core.Word, hostTg *emit.Target, h emit.Prim, i int, host string, hres func(string) string) bool {
	if hostTg == nil {
		return false
	}
	u, ok := hostTg.Underlying[host]
	if !ok || !rangeWithin(word, hres(h.Args[i]), u) {
		return false
	}
	spelled := hostTg.Types[host]
	if j := strings.LastIndex(spelled, "."); j >= 0 {
		spelled = spelled[j+1:]
	}
	return spelled != "" && strings.Contains(h.Form, spelled+"(")
}

func resultsOf(p emit.Prim) []string {
	if len(p.Results) > 0 {
		return p.Results
	}
	if p.Result != "" {
		return []string{p.Result}
	}
	return nil
}

// samePointer is whether a hand set over a pointer to another package's type, `*http.ProtocolError`, is the manifest's own spelling of it, which goToHand reads
// as no type of the hand files' vocabulary.
func samePointer(hand, host string) bool {
	return strings.HasPrefix(hand, "*") && host == "unreadable "+hand
}

func sameOrBuffer(hand, host string) bool {
	return hand == host || (core.IsBuffer(hand) && host == "array "+strings.TrimPrefix(hand, "buffer "))
}

// rangeWithin: `int` on the host is the target's word (ADR 0026) — the host's
// own integer, which is what a hand declaration may narrow. Both ranges are read
// at full precision, because a narrowing a person justified from the source may
// lie in U: math/bits' Mul64 high word is at most 2^64 − 2, and a carry is in
// {0, 1}, against the host's uint64.
func rangeWithin(word core.Word, hand, host string) bool {
	hl, hh, ok := core.IntRangeBig(hand)
	if !ok {
		return false
	}
	gl, gh := big.NewInt(word.Lo), big.NewInt(word.Hi)
	if host != "int" {
		if gl, gh, ok = core.IntRangeBig(host); !ok {
			return false
		}
	}
	return gl.Cmp(hl) <= 0 && hh.Cmp(gh) <= 0
}

// rangeIs: a hand parameter whose range is the host type's whole value set is
// that type. `Int` is ℤ (ADR 0147), so a declaration states its host's word as
// the host module's `Word`, `-2^63..2^63-1` on Go, which is Go's `int` exactly;
// a narrower range at a parameter would be a precondition the host does not
// state, and stays refused.
//
// A TABLE IS ITS ELEMENTS': Go's []int is a table of words, `Array(Word)`.
func rangeIs(word core.Word, hand, host string) bool {
	if h, ok := strings.CutPrefix(host, "array "); ok {
		e := strings.TrimPrefix(strings.TrimPrefix(hand, "array "), "buffer ")
		return e != hand && (e == h || rangeIs(word, e, h))
	}
	return rangeWithin(word, hand, host) && rangeWithin(word, host, hand) ||
		host == "int" && hand == fmt.Sprintf("int %d %d", word.Lo, word.Hi)
}

// pathBase is an import path's last element, the package's name in a template.
func pathBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// A HOST'S WORD SPELLED BY ITS RANGE IS THE HOST'S TYPE, and only the whole
// set is: `go.Word` is Go's `int`, and a narrower range at a parameter is a
// precondition the host does not state, refused as before ADR 0147.
func TestAWordSpelledByItsRangeIsTheHostsType(t *testing.T) {
	w := core.Word{Lo: -9223372036854775808, Hi: 9223372036854775807}
	if !rangeIs(w, "int -9223372036854775808 9223372036854775807", "int") {
		t.Error("the word's whole range should be Go's int")
	}
	for _, narrower := range []string{"int 0 9223372036854775807", "int -9223372036854775807 9223372036854775807", "int"} {
		if narrower != "int" && rangeIs(w, narrower, "int") {
			t.Errorf("%s is a precondition, not Go's int", narrower)
		}
	}
	if rangeIs(w, "int -9223372036854775808 9223372036854775807", "int 0 255") {
		t.Error("the word is not uint8")
	}
	if !rangeIs(w, "array array int -9223372036854775808 9223372036854775807", "array array int") ||
		!rangeIs(w, "buffer int -9223372036854775808 9223372036854775807", "array int") {
		t.Error("a table of the word's range should be Go's []int")
	}
	if rangeIs(w, "array int 0 9", "array int") || rangeIs(w, "int 0 9", "array int") {
		t.Error("a table of digits is a precondition, and a digit no table")
	}
}

// A VARIADIC METHOD IS CHECKED AGAINST ITS LINE (surveywalls-2026-12-21, the H wall): log's Logger.Printf by hand, against Go's
// `method (*Logger) Printf(string, ...interface{})`; the manifest's methods had not been read, so no variadic method had a line. The
// fault: the same declaration with a parameter more, which must be refused.
func TestAVariadicMethodIsCheckedAgainstItsLine(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	p, ok := tg.Prims.Get("go/log/Logger.Printf")
	if !ok {
		t.Fatal("go/log/Logger.Printf is not declared")
	}
	if err := agreeSpread(tg.Word, "go/log/Logger", "Printf", p, realization(tg)); err != nil {
		t.Errorf("Logger.Printf as declared: %v", err)
	}
	bad := p
	bad.Args = append([]string{bad.Args[0], "go.bytestring"}, bad.Args[1:]...)
	bad.Form = "%s.Printf(%s, %s, %s...)"
	if err := agreeSpread(tg.Word, "go/log/Logger", "Printf", bad, realization(tg)); err == nil {
		t.Errorf("Logger.Printf with a parameter more was taken for Go's: the check cannot fail")
	}
}

// GO'S ALIAS IS ONE SET (surveyk-2026-12-21): os's `set DirEntry = \`go/io/fs\`.DirEntry` states Go's `type DirEntry = fs.DirEntry`,
// and the same set stated as another of fs's, FileInfo, is refused. PlantAliasAnyName takes any name of the package.
func TestGosAliasIsOneSet(t *testing.T) {
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	if handTg.Aliases["go/os.DirEntry"] != "go/io/fs.DirEntry" {
		t.Fatalf("os's DirEntry is %q: the test reads another file than it says", handTg.Aliases["go/os.DirEntry"])
	}
	if errs := aliasesAgree(handTg.Word, handTg, "go/os"); len(errs) != 0 {
		t.Errorf("os's own sets: %v", errs)
	}
	handTg.Aliases["go/os.DirEntry"] = "go/io/fs.FileInfo"
	refused := func() bool {
		for _, e := range aliasesAgree(handTg.Word, handTg, "go/os") {
			if strings.Contains(e.Error(), "DirEntry") {
				return true
			}
		}
		return false
	}
	if !refused() {
		t.Error("os's DirEntry stated as fs.FileInfo is taken for Go's alias")
	}
	PlantAliasAnyName = true
	defer func() { PlantAliasAnyName = false }()
	if refused() {
		t.Error("with any name of the package taken, the wrong alias is still refused: the test cannot see the fault")
	}
}

// A named integer of Go's, `type SectionType uint32`, may be stated as its kind's whole range, signed or not, and as nothing else: the constants
// alone, a range one off at either end and another kind's are each refused.
func TestANamedIntegerIsItsKindsRange(t *testing.T) {
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	refused := func(module, name, set string) bool {
		k := module + "." + name
		was, had := handTg.Aliases[k]
		handTg.Aliases[k] = set
		defer func() {
			if had {
				handTg.Aliases[k] = was
			} else {
				delete(handTg.Aliases, k)
			}
		}()
		for _, e := range aliasesAgree(handTg.Word, handTg, module) {
			if strings.Contains(e.Error(), "set "+name+" ") {
				return true
			}
		}
		return false
	}
	manifestSlices()
	for _, c := range []struct{ module, name, def, right, wrong string }{
		{"go/debug/elf", "SectionType", "uint32", "int 0 4294967295", "int 0 4294967294"},
		{"go/debug/elf", "NType", "int", "int -9223372036854775808 9223372036854775807", "int 0 3"},
		{"go/math/big", "RoundingMode", "uint8", "int 0 255", "int -128 127"},
		{"go/math/big", "Accuracy", "int8", "int -128 127", "int -1 1"},
	} {
		if got := manifestType[c.module+"."+c.name]; got != c.def {
			t.Fatalf("Go's %s.%s is %q, and the test says %s", c.module, c.name, got, c.def)
		}
		if refused(c.module, c.name, c.right) {
			t.Errorf("%s as %s is refused, and is what %s holds", c.name, c.right, c.def)
		}
		if !refused(c.module, c.name, c.wrong) {
			t.Errorf("%s as %s is accepted, and is not what %s holds", c.name, c.wrong, c.def)
		}
	}
	PlantNamedIntegerAnyRange = true
	defer func() { PlantNamedIntegerAnyRange = false }()
	if refused("go/debug/elf", "SectionType", "int 0 4294967294") {
		t.Error("with any range taken, the wrong one is still refused: the test cannot see the fault")
	}
}
