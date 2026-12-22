package stdlib

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// EVERY EXPORTED NAME IS DECLARED OR SAID NOT TO BE (golib-encoding-2026-12-22). The survey generates nothing of a generic function, so the check against it
// (TestHandDeclarationsAgreeWithTheHost) does not read slices, maps, cmp and iter; Go's own manifest, api/go1*.txt, lists every name. For each package here each name of the
// manifest is a declaration of its file or a name of `not`, with what stops it, and never both; and where `run` is given, each name declared is called by that program,
// whose answers cmd/build compares with Go's.
type wholePackage struct {
	pkg, file, run string
	not            map[string]string
}

const (
	takesASeq  = "takes an iter.Seq, a function the host is given that calls a function the host gives it"
	readsLent  = "its less(i, j) reads the slice the host is permuting"
	writesAMap = "writes the map it is given, and a map is lent to no host call"
)

var wholePackages = []wholePackage{
	{"slices", "slices.oro", "slices.oro", map[string]string{
		"Collect": takesASeq, "AppendSeq": takesASeq, "Sorted": takesASeq, "SortedFunc": takesASeq, "SortedStableFunc": takesASeq,
		"Grow": "the room past a slice's end, which a table has not", "Clip": "the room past a slice's end, which a table has not",
	}},
	{"maps", "maps.oro", "slices.oro", map[string]string{
		"Collect": takesASeq, "Insert": takesASeq, "Copy": writesAMap, "DeleteFunc": writesAMap,
	}},
	{"cmp", "cmp.oro", "slices.oro", nil},
	{"sort", "sort.oro", "", map[string]string{
		"Slice": readsLent, "SliceStable": readsLent, "SliceIsSorted": readsLent,
	}},
	{"iter", "", "", map[string]string{
		"Seq": "never a value of a program (golibseq-2026-11-29)", "Seq2": "never a value of a program (golibseq-2026-11-29)", "Pull": takesASeq, "Pull2": takesASeq,
	}},
}

// manifestNames is every exported name of pkg by Go's manifest: a function, a type, a constant, a variable as itself, and a method as Type.Method.
func manifestNames(t *testing.T, pkg string) map[string]bool {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "api", "go1*.txt"))
	if len(files) == 0 {
		t.Fatal("no manifest")
	}
	name := regexp.MustCompile(`^pkg ` + regexp.QuoteMeta(pkg) + `(?: \([^)]*\))?, (?:(?:func|type|const|var) (\w+)|method \(\*?(\w+)(?:\[[^\]]*\])?\) (\w+))`)
	found := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if m := name.FindStringSubmatch(line); m != nil {
				if m[1] != "" {
					found[m[1]] = true
				} else {
					found[m[2]+"."+m[3]] = true
				}
			}
		}
	}
	return found
}

var (
	pubDecl  = regexp.MustCompile("^( +)pub (?:fn|set) `?([^` ({⊆]+)`?")
	pubConst = regexp.MustCompile("^( +)pub `?(\\w+)`? ∈")
)

// declaredNames is every public name of a target file, one of a companion as Type.Name.
func declaredNames(src string) map[string]bool {
	found, in := map[string]bool{}, ""
	for _, line := range strings.Split(src, "\n") {
		if m := moduleInIt.FindStringSubmatch(line); m != nil {
			in = m[1] + "."
			found[m[1]] = true
			continue
		}
		if line == "    }" {
			in = ""
		}
		for _, r := range []*regexp.Regexp{pubDecl, pubConst} {
			if m := r.FindStringSubmatch(line); m != nil {
				if len(m[1]) == 4 {
					found[m[2]] = true
				} else {
					found[in+m[2]] = true
				}
			}
		}
	}
	return found
}

// disagree is what is wrong between a package's names, its declarations, what is said not to be declared and the program.
func (w wholePackage) disagree(names, declared map[string]bool, program string) (out []string) {
	for n := range names {
		_, not := w.not[n]
		switch {
		case !declared[n] && !not:
			out = append(out, w.pkg+"."+n+" is neither declared nor said why not")
		case declared[n] && not:
			out = append(out, w.pkg+"."+n+" is declared, and said not to be")
		case declared[n] && w.run != "" && !regexp.MustCompile(`\b`+w.pkg+`\.`+n+`\(`).MatchString(program) && n != "Ordered":
			out = append(out, w.pkg+"."+n+" is declared, and "+w.run+" does not call it")
		}
	}
	for n := range w.not {
		if !names[n] {
			out = append(out, w.pkg+"."+n+" is said not to be declared, and Go has no such name")
		}
	}
	sort.Strings(out)
	return out
}

func TestEveryNameIsDeclaredOrSaidNotToBe(t *testing.T) {
	for _, w := range wholePackages {
		names, declared, program := manifestNames(t, w.pkg), map[string]bool{}, ""
		if len(names) == 0 {
			t.Errorf("%s: the manifest has no name of it", w.pkg)
		}
		if w.file != "" {
			b, err := os.ReadFile(filepath.Join(root, "targets", "go", filepath.FromSlash(w.file)))
			if err != nil {
				t.Fatal(err)
			}
			declared = declaredNames(string(b))
		}
		if w.run != "" {
			b, err := os.ReadFile(filepath.Join(root, "cmd", "build", "testdata", "golib-encoding", w.run))
			if err != nil {
				t.Fatal(err)
			}
			program = string(b)
		}
		for _, s := range w.disagree(names, declared, program) {
			t.Error(s)
		}
		// planted: a name of Go's this file does not know, and one said not to be declared that is
		names["PlantedName"] = true
		if len(w.disagree(names, declared, program)) == 0 {
			t.Errorf("planted: a name of %s nobody declares was accepted", w.pkg)
		}
	}
}
