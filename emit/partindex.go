package emit

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// WHICH FILE HAS WHICH MODULE IS KEPT ONCE A MACHINE (declpart-2026-12-24). A program names four modules of Win32, and to know that the other 385 files hold none of them each was opened and read. A file's modules are a function of its text, and its text of its size and its time of writing, as everywhere here
// (fragmentText, loadKey): they are written down beside the stored instances, and the files are only listed.

// partIndex is the modules of each file of some folders, as it was last read.
type partIndex struct {
	file string // "" where nothing is stored
	at   map[fileAt]string
	seen map[fileAt]string // this load's
	new  bool
}

// partIndexes are those read by this process, by their files.
var partIndexes sync.Map

// PlantIndexOldTime reads the modules a file had whatever became of it since (TestTheIndexOfModulesIsOfTheFilesAsTheyAre).
var PlantIndexOldTime bool

func indexOf(dirs []string) *partIndex {
	ix := &partIndex{at: map[fileAt]string{}, seen: map[fileAt]string{}}
	root := storeDir()
	if root == "" {
		return ix
	}
	h := sha256.New()
	for _, d := range dirs {
		if a, err := filepath.Abs(d); err == nil && d != "" {
			fmt.Fprintf(h, "%s\x00", a)
		}
	}
	ix.file = filepath.Join(root, "modules", fmt.Sprintf("%x", h.Sum(nil)[:12]))
	if m, ok := partIndexes.Load(ix.file); ok {
		ix.at = m.(map[fileAt]string)
		return ix
	}
	b, _ := os.ReadFile(ix.file)
	for l := range bytes.Lines(b) {
		f := strings.Split(strings.TrimSuffix(string(l), "\n"), "\t")
		if len(f) != 4 || strings.Count(f[3], ";") != 4 { // as it was written before it said who takes a kind, what an axiom says of another module's set, what a value is got out of, or which module is a product's
			continue
		}
		size, _ := strconv.ParseInt(f[1], 10, 64)
		when, _ := strconv.ParseInt(f[2], 10, 64)
		ix.at[fileAt{f[0], size, when}] = f[3]
	}
	return ix
}

// storeDir is where what a compile finds of its own files is kept, "" where the store is off.
func storeDir() string {
	if os.Getenv("ORO_NOCACHE") != "" {
		return ""
	}
	if d := os.Getenv("ORO_CACHE_DIR"); d != "" {
		return d
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "oroboros", "instances")
}

// modules are the modules of the file p where it is a file of modules alone; else none, and its text where it was read.
func (ix *partIndex) modules(p string, e fs.DirEntry) (ms []string, takers []taker, text string) {
	k := fileAt{path: p}
	if i, err := e.Info(); err == nil && !PlantIndexOldTime {
		k.size, k.when = i.Size(), i.ModTime().UnixNano()
	}
	m, ok := ix.at[k]
	if !ok {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, nil, ""
		}
		text = string(b)
		if ms, only := modulesAlone(text); only {
			m = strings.Join(ms, " ") + ";" + strings.Join(takersIn(text), " ") + ";" + strings.Join(abovesIn(text, ms), " ") + ";" + strings.Join(giversIn(text), " ") + ";" + strings.Join(productsIn(text), " ")
		} else {
			m = ";;;;"
		}
		ix.new = true
	}
	ix.seen[k] = m
	of, by, _ := strings.Cut(m, ";")
	by, ups, _ := strings.Cut(by, ";")
	ups, outs, _ := strings.Cut(ups, ";")
	outs, products, _ := strings.Cut(outs, ";")
	for _, t := range strings.Fields(products) {
		if kind, mod, ok := strings.Cut(t, "|"); ok {
			takers = append(takers, taker{kind: kind, module: mod, product: true})
		}
	}
	for _, t := range strings.Fields(outs) {
		if x := strings.Split(t, "|"); len(x) == 3 {
			takers = append(takers, taker{kind: x[0], module: x[1], name: x[2], out: true})
		}
	}
	for _, t := range strings.Fields(ups) {
		if x := strings.Split(t, "|"); len(x) == 3 {
			takers = append(takers, taker{kind: x[0], module: x[1], of: x[2], above: true})
		}
	}
	for _, t := range strings.Fields(by) {
		if x := strings.Split(t, "|"); len(x) == 3 {
			takers = append(takers, taker{kind: x[0], module: x[1], name: x[2]})
		}
	}
	return strings.Fields(of), takers, text
}

// taker is a call that takes a kind of object, `where p ↦ _`: the kind's word, the call's module and its name.
type taker struct {
	kind, module, name string
	above              bool   // or an axiom in module's file of the set kind of the module of
	of                 string // its module
	out                bool   // or a call that answers whatever value was put in one of the kind
	product            bool   // or no call: module says the kind is a product, which a record is given as (ADR 0285)
}

var reProduct = regexp.MustCompile("(?m)^ +repr (\\S+) record\r?$")

// productsIn are the sets a file's modules say are a product, `kind|module`.
func productsIn(text string) (out []string) {
	if !reProduct.MatchString(text) {
		return nil
	}
	f := &partFile{}
	f.parse(text)
	for _, m := range f.of {
		for _, x := range reProduct.FindAllStringSubmatch(text[m.from:m.to], -1) {
			out = append(out, lastWord(x[1])+"|"+m.path)
		}
	}
	sort.Strings(out)
	return out
}

var (
	reTaken = regexp.MustCompile("([\\w`-]+) ↦ _")
	reGiven = regexp.MustCompile("ensure [^{]*[\\w`] ↦ _")
)

var reElsewhere = regexp.MustCompile("(?m)^axiom `([^`]+)`\\.(\\S+) ⊆ (.*)$")

// abovesIn are the axioms at a file's margin of a set of no module of its own, `set|module here|its module`: what opens the module here where the set is kept.
func abovesIn(text string, ms []string) (out []string) {
	for _, x := range reElsewhere.FindAllStringSubmatch(text, -1) {
		if slices.Contains(ms, x[1]) {
			continue
		}
		for _, m := range ms { // the one whose set it is put in, as parse gives the axiom to it
			if strings.Contains(x[3], "`"+m+"`.") {
				out = append(out, lastWord(x[2])+"|"+m+"|"+x[1])
			}
		}
	}
	return out
}

// takersIn are a file of modules' takers, `kind|module|name`: whoever is given an object and never gives it up is refused by there being one (ADR 0261), so a part of a target that gives one has who takes it,
// though the program that forgets to call it does not mention it (TestADeviceContextIsGivenBack).
func takersIn(text string) (out []string) {
	if !strings.Contains(text, "↦ _") {
		return nil
	}
	f := &partFile{}
	f.parse(text)
	for _, m := range f.of {
		for _, d := range m.decls {
			says := text[d.from:d.to]
			_, where, _ := strings.Cut(says, " where ")
			where, _, _ = strings.Cut(where, " ensure ")
			for _, x := range reTaken.FindAllStringSubmatch(where, -1) {
				_, set, ok := strings.Cut(says, x[1]+" ∈ ")
				if !ok || d.name == "" {
					continue
				}
				set = strings.TrimPrefix(set, "Option(")
				if i := strings.IndexAny(set, ",) "); i > 0 {
					out = append(out, set[strings.LastIndexByte(set[:i], '.')+1:i]+"|"+m.path+"|"+d.name)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

var (
	reAnyOut = regexp.MustCompile(`\) \([^{]*\bValue\b`) // what a target calls its host's empty interface, and whatever else is so called
	reAnyIn  = regexp.MustCompile(`∈ (?:\w+\.)?Value[,)]`)
	reParam  = regexp.MustCompile("∈ (?:[\\w`/]+\\.)?(\\w+)[,)]")
)

// giversIn are a file of modules' calls that get a value out of an object, `kind|module|name`: whether a value may be put in a sync.Map is whether some call of the target gets it out again (HandsOut), so a part of a target where one is put
// has who gets it out, though the program does not mention it (TestWhatASharedObjectHoldsIsShared).
func giversIn(text string) (out []string) {
	if !strings.Contains(text, "Value") {
		return nil
	}
	f := &partFile{}
	f.parse(text)
	for _, m := range f.of {
		for _, d := range m.decls {
			says, _, _ := strings.Cut(text[d.from:d.to], "{")
			if d.name == "" || !reAnyOut.MatchString(says) {
				continue
			}
			for _, x := range reParam.FindAllStringSubmatch(says[:strings.LastIndex(says, ") (")+1], -1) {
				if x[1] != "Value" {
					out = append(out, x[1]+"|"+m.path+"|"+d.name)
				}
			}
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// PlantPartWithoutGivers leaves out who gets a value out of what a part puts one in, as before (TestWhatASharedObjectHoldsIsShared).
var PlantPartWithoutGivers bool

// PlantPartWithoutTakers leaves out who takes what a part gives, as before (TestADeviceContextIsGivenBack).
var PlantPartWithoutTakers bool

// save writes down what this load found, where it found something new.
func (ix *partIndex) save() {
	if !ix.new {
		return
	}
	for k, m := range ix.at { // another target's of the same folders
		if _, ok := ix.seen[k]; !ok {
			if i, err := os.Stat(k.path); err == nil && i.Size() == k.size && i.ModTime().UnixNano() == k.when {
				ix.seen[k] = m
			}
		}
	}
	if ix.file == "" {
		return
	}
	partIndexes.Store(ix.file, ix.seen)
	var b strings.Builder
	for k, m := range ix.seen {
		fmt.Fprintf(&b, "%s\t%d\t%d\t%s\n", k.path, k.size, k.when, m)
	}
	if os.MkdirAll(filepath.Dir(ix.file), 0o755) != nil {
		return
	}
	t, err := os.CreateTemp(filepath.Dir(ix.file), "new")
	if err != nil {
		return
	}
	t.WriteString(b.String())
	if t.Close() != nil || os.Rename(t.Name(), ix.file) != nil {
		os.Remove(t.Name())
	}
}
