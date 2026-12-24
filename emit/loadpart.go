package emit

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/core"
)

// A COMPILE LOADS THE PART OF ITS TARGET THAT ITS PROGRAM MENTIONS (loadpart-2026-12-22). A target is the glue of its files, T = ⊔ f, and a module of a host is named by its whole path, `go/io`, wherever it is named (ADR 0025). So the files are
// a graph, f → g where f's text has the path of a module g declares, and D, what is reached from the program's text, is closed under it: a declaration of D is over names of D, and finishing T|D gives what finishing T gives, at D's names
// (TestAPartOfATargetIsTheWholeAtItsNames asks it of each module of Go's). Go's library is 1.7 MB in 167 files; the median program of the corpus needs a fifth.
//
// WHAT IS LEFT OUT IS ONLY WHAT IS SEEN TO BE A MODULE NOBODY MENTIONS: a file is left out where every line at its margin is a `module` of a path with a slash, or an axiom of a set of such a module of its own. A fact A ⊆ B of a set nobody names
// is of use only between two others, A ⊆ B ⊆ C, and what needs it is refused, so asked of the whole. Any other file holds what belongs to the whole target (a `repr`, a `realize`, the module `go` itself), and is read.
//
// THE COMPILER IS A CLIENT OF THE TARGET TOO: it asks for llvm/isa's divq and adc by name, does with less where a target has none, and says nothing, so with that file left out three programs of 58 on windows were written another way and none was refused. What it names is mentioned by every
// program (compilerMentions).
//
// A REFUSAL IS THE WHOLE TARGET'S. A message may say what else there is, and a program that is refused on a part is asked again of the whole (cmd/gen, cmd/build), so no program is refused for what was left out and no message changes.

// LoadTargetFor is LoadTargetLayers restricted to what the program src mentions, or the whole, and whether anything was left out.
func LoadTargetFor(whole bool, src, name string, dirs, libDirs []string) (*Target, bool, error) {
	var out []string
	if !whole && !PlantLoadsWhole {
		out = unmentioned(src, name, dirs, libDirs)
	}
	if sizeOf(out) < partWorth {
		out = nil
	}
	tg, err := loadLayers(out, name, dirs, libDirs)
	return tg, len(out) > 0, err
}

// PartKey names the part of a target that src mentions, so that programs of one part share its load.
func PartKey(src, name string, dirs, libDirs []string) string {
	out := unmentioned(src, name, dirs, libDirs)
	if sizeOf(out) < partWorth {
		return ""
	}
	slices.Sort(out)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(out, "\n"))))
}

// partWorth is how much a part leaves out, in bytes, for it to be taken: a quarter of a megabyte, some 60 ms of a load. Go's leaves out 1.2 MB of 1.7. Windows' leaves out 80 KB in 14 files, which no compile was faster for, and has a price: what is stored on disk for a target is stored for each part of
// it, and the first program of integers of any size on each is 9.5 s where the next is 1.8 s.
const partWorth = 256 << 10

// sizeOf is the files' sizes together, and the modules'.
func sizeOf(files []string) (n int64) {
	blocks := map[string]map[string]string{}
	for _, f := range files {
		p, m, block := strings.Cut(f, blockOf)
		if !block {
			if i, err := os.Stat(p); err == nil {
				n += i.Size()
			}
			continue
		}
		if blocks[p] == nil {
			b, _ := os.ReadFile(p)
			blocks[p] = sideBySide(string(b))
		}
		n += int64(len(blocks[p][m]))
	}
	return n
}

// A FILE OF MODULES SIDE BY SIDE IS READ MODULE BY MODULE (browser-2026-12-24). A standard of the web is a file of many interfaces, `module browser/Element { … }` after `module browser/Attr { … }`, each
// said in whole paths and none inside another, so each is a unit of its own as a file of one module is; what they share, the sets and the axioms of `browser`, is in a file always read. What an
// interface takes from one above it (ADR 0268 item 4) it needs: `axiom Element ⊆ Node` in the module browser is an edge browser/Element → browser/Node.

// blockOf stands between a file and a module of it left out, no character of a path.
const blockOf = "|"

// sideBySide are the texts of the modules a file declares, where it is modules side by side, each a child of one that no slash is in; nil where it is not.
func sideBySide(text string) map[string]string {
	var out map[string]string
	at, start := "", 0
	end := func(i int) {
		if at != "" {
			out[at] += text[start:i]
		}
	}
	i := 0
	for l := range strings.Lines(text) {
		if m, ok := marginModule(l); ok {
			if strings.Count(m, "/") != 1 {
				return nil
			}
			if out == nil {
				out = map[string]string{}
			}
			end(i)
			at, start = m, i
		} else if strings.HasPrefix(l, "axiom ") {
			return nil
		}
		i += len(l)
	}
	end(i)
	if len(out) < 2 {
		return nil
	}
	return out
}

// marginModule is the module a line at the margin opens.
func marginModule(l string) (string, bool) {
	l = strings.TrimPrefix(l, "pub ")
	if !strings.HasPrefix(l, "module ") {
		return "", false
	}
	f := strings.Fields(l)
	return strings.Trim(f[1], "`{"), true
}

// withoutBlocks is a file's text with the modules cut left empty, each line in its place.
func withoutBlocks(text string, cut map[string]bool) string {
	var b strings.Builder
	in := false
	for l := range strings.Lines(text) {
		if m, ok := marginModule(l); ok {
			in = cut[m]
		}
		if in {
			b.WriteString("\n")
		} else {
			b.WriteString(l)
		}
	}
	return b.String()
}

// aboves are the edges browser/Element → browser/Node of the axioms a file's modules at its margin say of their own sets.
func aboves(text string, up map[string][]string) {
	at := ""
	for l := range strings.Lines(text) {
		if m, ok := marginModule(l); ok {
			at = m
			continue
		}
		t := strings.TrimPrefix(strings.TrimSpace(l), "pub ")
		if at == "" || !strings.HasPrefix(t, "axiom ") {
			continue
		}
		sub, ups, ok := strings.Cut(strings.TrimPrefix(t, "axiom "), "⊆")
		if !ok {
			continue
		}
		path := func(n string) string {
			return at + "/" + strings.TrimPrefix(strings.TrimSpace(n), at+".")
		}
		for _, u := range strings.Split(ups, "∩") {
			up[path(sub)] = append(up[path(sub)], path(u))
		}
	}
}

// PlantAboveUnread leaves out the modules an axiom takes from (TestAFileOfModulesIsReadModuleByModule).
var PlantAboveUnread bool

// PlantPartNotClosed leaves out what only a file of the target mentions (TestAPartThatIsNotClosedIsSeen).
var PlantPartNotClosed bool

// PartRefused says, where ORO_PART is set, a refusal on a part and what the whole made of it: a program accepted by the whole alone is one whose mentions were not closed, which costs it a second compile.
func PartRefused(src string, part, whole error) {
	if os.Getenv("ORO_PART") == "" {
		return
	}
	if whole == nil {
		fmt.Fprintf(os.Stderr, "part: %s: accepted by the whole target alone: %v\n", src, part)
	} else if part.Error() != whole.Error() {
		fmt.Fprintf(os.Stderr, "part: %s: refused otherwise: %v\n", src, part)
	}
}

// PlantLoadsWhole loads the whole target for every program, as before.
var PlantLoadsWhole bool

// PlantPartRefusalStands takes a refusal on a part for the program's (TestAProgramIsRefusedByTheWholeTarget).
var PlantPartRefusalStands bool

// fragmentText is a library file's text where it is a fragment, and whether it is. A load asks it of every file of a folder three times over (saysNothing, programMentions, libraryFragments), and a program at the top of a large folder read all of it each time;
// a file is read once a process while its size and its time of writing stand, as a load is kept (loadKey).
func fragmentText(p string, e fs.DirEntry) (text string, frag bool, err error) {
	info, err := e.Info()
	if err != nil {
		return "", false, err
	}
	key := fileAt{p, info.Size(), info.ModTime().UnixNano()}
	if r, ok := fragmentTexts.Load(key); ok {
		s := r.(string)
		return s, s != "", nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", false, err
	}
	if core.IsFragment(string(b)) {
		text = string(b)
	}
	fragmentTexts.Store(key, text)
	return text, text != "", nil
}

type fileAt struct {
	path       string
	size, when int64
}

var fragmentTexts sync.Map

// compilerMentions are the modules of a target that the compiler itself asks for by name, whatever the program says: each string of its source that has one's path (TestWhatTheCompilerNamesIsInEveryPart).
var compilerMentions = []string{"big/limb", "big/limb/host", "big/nat", "dbl/e", "llvm/isa", "llvm/os", "llvm/str"}

// PlantCompilerUnread leaves out what only the compiler names (TestWhatTheCompilerNamesIsInEveryPart).
var PlantCompilerUnread bool

// partFile is a file of the target that is modules alone, and the paths its text has.
type partFile struct {
	modules  []string // a whole file's, each left out with it
	path     string   // and blockOf, and the module, where it is one of a file's
	mentions []string
}

// unmentioned are the files of the target's folders that declare nothing src needs, sorted.
func unmentioned(src, name string, dirs, libDirs []string) []string {
	owner := map[string][]*partFile{} // a module's path to its files, of every layer
	var apart []*partFile
	var said []string // of the files always read
	up := map[string][]string{}
	file := func(p string) {
		b, err := os.ReadFile(p)
		if err != nil {
			return // the load's to say
		}
		text := string(b)
		ms, only := modulesAlone(text)
		if !only {
			said = append(said, mentions(text)...)
			aboves(text, up)
			return
		}
		if blocks := sideBySide(text); blocks != nil {
			for m, t := range blocks {
				f := &partFile{path: p + blockOf + m, mentions: mentions(t)}
				apart, owner[m] = append(apart, f), append(owner[m], f)
			}
			return
		}
		f := &partFile{modules: ms, path: p, mentions: mentions(text)}
		apart = append(apart, f)
		for _, m := range ms {
			owner[m] = append(owner[m], f)
		}
	}
	// the target's files and those of each it glues, windows' of win32 and of llvm, on every layer: what one mentions another declares
	names := []string{name}
	for i := 0; i < len(names); i++ {
		for _, d := range dirs {
			if d == "" {
				continue
			}
			at := filepath.Join(d, names[i])
			if _, err := os.Stat(at); err != nil {
				at += ".oro"
			}
			filepath.WalkDir(at, func(p string, e fs.DirEntry, err error) error {
				if err != nil || e.IsDir() || !strings.HasSuffix(p, ".oro") {
					return nil
				}
				file(p)
				return nil
			})
			for _, g := range glued(at) {
				if !slices.Contains(names, g) && !PlantPartOfItsOwnName {
					names = append(names, g)
				}
			}
		}
	}
	if len(apart) == 0 {
		return nil
	}
	said = append(said, programMentions(src, libDirs)...)
	if !PlantCompilerUnread {
		said = append(said, compilerMentions...)
	}
	kept := map[*partFile]bool{}
	asked := map[string]bool{}
	for len(said) > 0 {
		p := said[len(said)-1]
		said = said[:len(said)-1]
		if asked[p] {
			continue
		}
		asked[p] = true
		if !PlantAboveUnread {
			said = append(said, up[p]...)
		}
		for { // its module's, or the module it is a child of: `go/bufio/Reader` is go/bufio's
			for _, f := range owner[p] {
				if !kept[f] {
					kept[f] = true
					if !PlantPartNotClosed {
						said = append(said, f.mentions...)
					}
				}
			}
			// and those it is inside of, whose sets it says by a bare name (`Swap` of go/math/rand in go/math/rand/v2)
			i := strings.LastIndexByte(p, '/')
			if i < 0 || len(owner[p]) > 0 && PlantOutsideUnread {
				break
			}
			p = p[:i]
		}
	}
	var out []string
	for _, f := range apart {
		if !kept[f] {
			out = append(out, f.path)
			for _, m := range f.modules {
				out = append(out, f.path+blockOf+m)
			}
		}
	}
	sort.Strings(out)
	return out
}

// PlantOutsideUnread leaves out a module's enclosing ones, as before: a program of go/math/rand/v2 alone was refused, naming Swap (TestAPartThatIsNotClosedIsSeen).
var PlantOutsideUnread bool

// PlantPartOfItsOwnName reads what the target's own files mention and nothing of what it glues (TestAPartThatIsNotClosedIsSeen).
var PlantPartOfItsOwnName bool

// glued are the targets a target's files, at a folder or a file, say they glue.
func glued(at string) (out []string) {
	filepath.WalkDir(at, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(p, ".oro") {
			return nil
		}
		b, _ := os.ReadFile(p)
		for l := range strings.Lines(string(b)) {
			if f := strings.Fields(l); len(f) >= 2 && l[0] == 'g' && f[0] == "glue" {
				for _, g := range f[1:] {
					if strings.HasPrefix(g, "//") {
						break
					}
					out = append(out, strings.Trim(g, ",;"))
				}
			}
		}
		return nil
	})
	return out
}

// modulesAlone are the modules a target's file declares at its margin, and whether they, and axioms of their sets, are all it declares there, each of a path with a slash.
func modulesAlone(text string) (ms []string, only bool) {
	var axioms []string
	for l := range strings.Lines(text) {
		l = strings.TrimRight(l, "\r\n")
		if l == "" || l[0] == ' ' || l[0] == '\t' || l[0] == '}' || strings.HasPrefix(l, "//") {
			continue
		}
		if strings.HasPrefix(l, "axiom ") {
			axioms = append(axioms, l)
			continue
		}
		f := strings.Fields(strings.TrimPrefix(l, "pub "))
		if len(f) < 2 || f[0] != "module" || !strings.Contains(f[1], "/") {
			return nil, false
		}
		ms = append(ms, strings.Trim(f[1], "`{"))
	}
	for _, l := range axioms {
		if !slices.ContainsFunc(ms, func(m string) bool { return strings.Contains(l, "`"+m+"`.") }) {
			return nil, false
		}
	}
	return ms, len(ms) > 0
}

// mentions are the words of a text that have a slash in them, but for its lines of comment: every path it names is one, and what else is one names nothing.
func mentions(text string) []string {
	seen := map[string]bool{}
	var out []string
	for l := range strings.Lines(text) {
		if !strings.Contains(l, "/") || strings.HasPrefix(strings.TrimLeft(l, " \t"), "//") {
			continue
		}
		for _, w := range strings.FieldsFunc(l, func(r rune) bool {
			return r != '/' && r != '_' && r != '-' && (r < '0' || r > '9' && r < 'A' || r > 'Z' && r < 'a' || r > 'z' && r < 128)
		}) {
			if strings.Contains(w, "/") && !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

// programMentions are the paths of the program's text, of each module along libDirs it uses and they use, and of every fragment there, which a load reads whatever the program says.
func programMentions(src string, libDirs []string) []string {
	var out []string
	read := map[string]bool{}
	var text func(s string)
	file := func(p string) {
		if read[p] {
			return
		}
		read[p] = true
		if b, err := os.ReadFile(p); err == nil {
			text(string(b))
		}
	}
	text = func(s string) {
		out = append(out, mentions(s)...)
		for l := range strings.Lines(s) {
			f := strings.Fields(l)
			if len(f) < 2 || f[0] != "use" {
				continue
			}
			m := strings.Trim(f[1], "`;")
			for _, d := range libDirs {
				if d != "" && core.ExactFile(d, m+".oro") {
					file(filepath.Join(d, filepath.FromSlash(m)+".oro"))
				}
			}
		}
	}
	file(src)
	for _, d := range libDirs {
		if d == "" {
			continue
		}
		filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.HasSuffix(p, ".oro") {
				if _, frag, err := fragmentText(p, e); err == nil && frag {
					file(p)
				}
			}
			return nil
		})
	}
	return out
}
