package emit

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS KNOWN OF A FILE IS KNOWN OF ITS TEXT (partindex.go): a file's modules are read once and written down, and read again where the file has changed. THE PLANTED FAULT knows a file by its path alone, and answers the modules it had.
func TestTheIndexOfModulesIsOfTheFilesAsTheyAre(t *testing.T) {
	t.Setenv("ORO_NOCACHE", "")
	ask := func() (first, again, edited string) {
		t.Setenv("ORO_CACHE_DIR", t.TempDir())
		dir := t.TempDir()
		p := filepath.Join(dir, "a.oro")
		for i := 1; i < indexedFrom; i++ { // fewer files are read as fast as an index is
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("b%02d.oro", i)), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		read := func() (string, bool) {
			es, err := os.ReadDir(dir)
			if err != nil || len(es) != indexedFrom {
				t.Fatal(err, es)
			}
			ix := indexOf(dir)
			ms, _, _ := ix.modules(p, es[0])
			for _, e := range es[1:] {
				ix.modules(filepath.Join(dir, e.Name()), e)
			}
			ix.save()
			return strings.Join(ms, " "), ix.new
		}
		write := func(s string) {
			if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("module w/one {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\n")
		first, _ = read()
		partIndexes.Clear() // another process reads what this one wrote down
		var anew bool
		if again, anew = read(); anew {
			t.Error("a file that has not changed is read again")
		}
		write("module w/one {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\nmodule w/two {\n    pub fn g() (Int) pure { host expr \"g()\" }\n}\n")
		partIndexes.Clear()
		edited, _ = read()
		partIndexes.Clear()
		return
	}
	if a, b, c := ask(); a != "w/one" || b != "w/one" || c != "w/one w/two" {
		t.Errorf("a file's modules: %q, %q, and %q where a second was written; want w/one, w/one, and both", a, b, c)
	}
	if !planted.Due(t) {
		return
	}
	PlantIndexOldTime = true
	defer func() { PlantIndexOldTime = false }()
	if _, _, c := ask(); c != "w/one" {
		t.Errorf("PlantIndexOldTime answers %q of the file edited, so the test cannot fail", c)
	}
}

// THE INDEX IS OF THE TARGETS' FOLDER, and not of the list of folders a load names, the first of which is the program's: two programs of two folders read one index, and neither leaves one of its own (testreads-2026-12-25: 150,672 of them).
func TestTheIndexIsOfTheTargetsFolder(t *testing.T) {
	kept := func() (n int) {
		store, targets := t.TempDir(), filepath.Join(t.TempDir(), "targets")
		t.Setenv("ORO_CACHE_DIR", store)
		t.Setenv("ORO_NOCACHE", "")
		write := func(p, s string) {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for i := range indexedFrom {
			write(filepath.Join(targets, "w", fmt.Sprintf("m%d.oro", i)), fmt.Sprintf("module w/m%d {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\n", i))
		}
		for range 2 {
			own := t.TempDir()
			write(filepath.Join(own, "p.oro"), "use w/m1\n\nexport fn f() (Int) { m1.f() }\n")
			write(filepath.Join(own, "w", "own.oro"), "module w/own {\n    pub fn g() (Int) pure { host expr \"g()\" }\n}\n")
			p := partFor(nil, filepath.Join(own, "p.oro"), "w", []string{own, targets}, nil)
			if p == nil || len(p.text) != 1 || !p.cut["w/own"] {
				t.Fatalf("the program's part is the one module it uses: %v", p)
			}
			partIndexes.Clear()
		}
		es, err := os.ReadDir(filepath.Join(store, "parts"))
		if err != nil {
			t.Fatal(err)
		}
		return len(es)
	}
	if n := kept(); n != 1 {
		t.Errorf("%d indexes kept, want the targets' one", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantIndexOfEveryFolder = true
	defer func() { PlantIndexOfEveryFolder = false }()
	if n := kept(); n != 3 {
		t.Errorf("PlantIndexOfEveryFolder keeps %d, so the test cannot fail", n)
	}
}

// AN INDEX NOBODY READS GOES, a week after it was last read; and those kept as they were before, one for each list of folders, go all, so many at a time.
func TestAnIndexNobodyReadsGoes(t *testing.T) {
	left := func(most int) (parts, modules int, gone int) {
		store := t.TempDir()
		for n, age := range map[string]time.Duration{"parts/read": time.Hour, "parts/unread": 8 * 24 * time.Hour, "modules/a": time.Hour, "modules/b": 0, "modules/c": 9 * 24 * time.Hour} {
			p := filepath.Join(store, filepath.FromSlash(n))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(-age)
			if err := os.Chtimes(p, at, at); err != nil {
				t.Fatal(err)
			}
		}
		gone = trimIndexes(store, most)
		ps, _ := os.ReadDir(filepath.Join(store, "parts"))
		ms, _ := os.ReadDir(filepath.Join(store, "modules"))
		return len(ps), len(ms), gone
	}
	if p, m, g := left(1 << 30); p != 1 || m != 0 || g != 4 {
		t.Errorf("left %d of the indexes and %d of those before, %d gone; want 1, 0 and 4", p, m, g)
	}
	if p, m, g := left(2); p != 1 || m != 1 || g != 3 {
		t.Errorf("two at a time: left %d of the indexes and %d of those before, %d gone; want 1, 1 and 3", p, m, g)
	}
	if !planted.Due(t) {
		return
	}
	PlantIndexesKept = true
	defer func() { PlantIndexesKept = false }()
	if p, m, _ := left(1 << 30); p != 2 || m != 3 {
		t.Errorf("PlantIndexesKept leaves %d and %d, so the test cannot fail", p, m)
	}
}

// WHAT MANY PROGRAMS READ HOLDS WHAT EACH DOES (partreads.go): asked of one program, Reads gives the files its load has; asked of several at once, those of each, whatever was asked of it before. A fault that leaves out the paths they say is seen.
func TestWhatManyProgramsReadHoldsWhatEachDoes(t *testing.T) {
	planted.Beside(t)
	dirs, libs := []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")}
	programs := []string{
		"use go/strings\nuse go/slices\n\nexport fn main() { ignore(strings.Fields(\"a\")) }\n",
		"use go/net/http\nuse go/encoding/json\n\nexport fn main() { ignore(http.Get(\"x\")) }\n",
		"use windows/fileapi\nuse windows/winuser as u\n\nexport fn main() { ignore(u.GetDC(0)) }\n",
		"use browser/Canvas2D as c\nuse browser/webgpu\n\nexport fn main() { ignore(webgpu.gpu()) }\n",
		"use io\n\nexport fn main() { io.print_line(\"a\") }\n",
	}
	own := 0
	library := LibraryTexts(libs[0])
	ask := func(target string, wrong func(string, ...any)) {
		rs := ReadsOf(target, dirs, libs)
		if rs == nil {
			t.Fatalf("%s has no part", target)
		}
		var all []Mentions
		each := make([][]string, len(programs))
		for i, src := range programs {
			p := filepath.Join(t.TempDir(), "p.oro")
			if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			each[i] = slices.Clone(partFor(nil, p, target, dirs, libs).read)
			slices.Sort(each[i])
			says := []Mentions{MentionsOf(src)}
			for _, l := range strings.Split(src, "\n") {
				if m, ok := strings.CutPrefix(l, "use "); ok && library[m] != "" {
					says = append(says, MentionsOf(library[m]))
				}
			}
			all = append(all, says...)
			for range 2 { // the second after others were asked
				got := rs.Of(says)
				if !slices.Equal(got, each[i]) {
					wrong("%s, program %d: Reads gives %d files and its load has %d", target, i, len(got), len(each[i]))
				}
				rs.Of(all)
			}
			own += len(each[i]) - len(rs.base.read)
		}
		many := rs.Of(all)
		for i, fs := range each {
			for _, f := range fs {
				if !slices.Contains(many, f) {
					wrong("%s: all the programs at once leave out %s, which program %d reads", target, f, i)
				}
			}
		}
	}
	for _, target := range []string{"go", "browser", "windows"} {
		ask(target, t.Errorf)
	}
	if own < 20 {
		t.Errorf("the programs read %d files of their own, too few to tell", own)
	}
	if !planted.Due(t) {
		return
	}
	PlantReadsUnsaid = true
	defer func() { PlantReadsUnsaid = false }()
	seen := false
	ask("go", func(string, ...any) { seen = true })
	if !seen {
		t.Error("PlantReadsUnsaid is not seen, so the test cannot fail")
	}
}

// AN INSTANCE OF THE TARGET'S OWN THEORIES IS ONE FOR EVERY PROGRAM (DigestFor): two programs load two parts, and what every part has is the same, so an instance that names nothing of either is kept once; one that names what a part alone has is kept with that part. THE PLANTED FAULTS key by the part whatever is named, and
// by what every part has whatever is named, and each is seen by one of the two.
func TestAnInstanceIsStoredForEveryPart(t *testing.T) {
	planted.Beside(t)
	load, _, _ := partLoader(t, "windows")
	a, _, err := load("windows/fileapi", "fileapi.FlushFileBuffers")
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := load("windows/fileapi", "fileapi.GetFileType")
	if err != nil {
		t.Fatal(err)
	}
	if a.LoadedDigest() == b.LoadedDigest() {
		t.Fatal("two programs' parts are one, so nothing is asked")
	}
	shared := func() bool { return a.DigestFor("") == b.DigestFor("") && a.DigestFor("") != "" }
	apart := func() bool { return a.DigestFor("fileapi.FlushFileBuffers(h)") != a.DigestFor("") }
	if !shared() {
		t.Error("what every part has is not one of the two parts")
	}
	if !apart() {
		t.Error("a text that names what the part alone has is keyed as one that names nothing")
	}
	if !planted.Due(t) {
		return
	}
	PlantPartOutsideKey = true
	if shared() {
		t.Error("PlantPartOutsideKey: the two parts still share, so the test cannot fail")
	}
	PlantPartOutsideKey = false
	PlantBaseForEveryText = true
	if apart() {
		t.Error("PlantBaseForEveryText: the two texts are still apart, so the test cannot fail")
	}
	PlantBaseForEveryText = false
}
