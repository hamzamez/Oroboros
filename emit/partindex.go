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
	"time"

	"github.com/hamzamez/oroboros/core"
)

// WHICH FILE HAS WHICH MODULE IS KEPT ONCE A MACHINE (declpart-2026-12-24). A program names four modules of Win32, and to know that the other 385 files hold none of them each was opened and read. A file's modules are a function of its text, and its text of its size and its time of writing, as everywhere here
// (fragmentText, loadKey): they are written down beside the stored instances, and the files are only listed.

//
// ONE FILE A FOLDER OF TARGETS (testreads-2026-12-25). An index was kept for each list of folders a load names, and a program's own folder is the first of them: a test writes its program in a folder of its own, so each compile of a test read the 178 files of Go again and wrote down one more index that nobody
// would read, 150,672 of them, some 4 GB. What a file holds is a function of the file, whatever stands beside it: the index is of the folder its files lie in, and a program's folder, which has few, has none.

// partIndex is the modules of each file of a folder of targets, as it was last read.
type partIndex struct {
	dir  string // the folder, as the load names it
	file string // "" where nothing is stored
	at   map[fileAt]string
	seen map[fileAt]string // this load's
	new  bool
}

// partIndexes are those read by this process, by their files.
var partIndexes sync.Map

// PlantIndexOldTime reads the modules a file had whatever became of it since (TestTheIndexOfModulesIsOfTheFilesAsTheyAre).
var PlantIndexOldTime bool

// PlantIndexOfEveryFolder keeps an index of a program's folder too (TestTheIndexIsOfTheTargetsFolder).
var PlantIndexOfEveryFolder bool

// indexedFrom is how many files a folder has for its index to be kept: fewer are read as fast as it is.
const indexedFrom = 16

// indexKept is how long an index that no load read stays: a worktree's, which is gone. PlantIndexesKept keeps each (TestAnIndexNobodyReadsGoes).
const indexKept = 7 * 24 * time.Hour

var PlantIndexesKept bool

func indexOf(dir string) *partIndex { return indexOn(dir, "") }

// fragmentsIn visits the fragments of a library's root d, each with its text, or with why it could not be read. WHICH FILES ARE ONES IS KEPT AS THE MODULES ARE: of the library's two hundred files a
// few dozen are, and each compile opened every one to be told so (loadwalk-2026-12-28).
func fragmentsIn(on *core.Folders, d string, visit func(p, text string, err error) error) error {
	ix := indexOn(d, "fragments")
	defer ix.save()
	return on.Walk(d, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(p, ".oro") {
			return nil
		}
		k := ix.key(p, e)
		if ix.at[k] == noFragment && !PlantFragmentsAsked {
			ix.seen[k] = noFragment
			return nil
		}
		text, frag, err := fragmentText(p, e)
		if err != nil {
			return visit(p, "", err)
		}
		is := noFragment
		if frag {
			is = aFragment
		}
		ix.new = ix.new || ix.at[k] != is
		ix.seen[k] = is
		if !frag {
			return nil
		}
		return visit(p, text, nil)
	})
}

// what an index of fragments says of a file, in the form its modules are said in
const noFragment, aFragment = "0;;;;;", "1;;;;;"

// PlantFragmentsAsked opens each file of a library to know whether it is a fragment, as before (TestAFileThatIsNoFragmentIsNotOpened).
var PlantFragmentsAsked bool

// key names the file p by what tells it changed.
func (ix *partIndex) key(p string, e fs.DirEntry) fileAt {
	k := fileAt{path: p}
	if rel, err := filepath.Rel(ix.dir, p); err == nil {
		k.path = filepath.ToSlash(rel)
	}
	if i, err := e.Info(); err == nil && !PlantIndexOldTime {
		k.size, k.when = i.Size(), i.ModTime().UnixNano()
	}
	return k
}

// indexOn is the index of dir that says what, the modules of each file where it is "".
func indexOn(dir, what string) *partIndex {
	ix := &partIndex{dir: dir, at: map[fileAt]string{}, seen: map[fileAt]string{}}
	root := storeDir()
	abs, err := filepath.Abs(dir)
	if root == "" || err != nil {
		return ix
	}
	ix.file = filepath.Join(root, "parts", fmt.Sprintf("%x", sha256.Sum256([]byte(abs+what)))[:24])
	if m, ok := partIndexes.Load(ix.file); ok {
		ix.at = m.(map[fileAt]string)
		return ix
	}
	b, err := os.ReadFile(ix.file)
	if err != nil {
		return ix
	}
	if st, err := os.Stat(ix.file); err == nil && time.Since(st.ModTime()) > 24*time.Hour { // read still: its age is since it was last, to the day
		now := time.Now()
		_ = os.Chtimes(ix.file, now, now)
	}
	for l := range bytes.Lines(b) {
		f := strings.Split(strings.TrimSuffix(string(l), "\n"), "\t")
		if len(f) != 4 || strings.Count(f[3], ";") != 5 { // as it was written before it said who takes a kind, what an axiom says of another module's set, what a value is got out of, which module is a product's, or what set is in what
			continue
		}
		size, _ := strconv.ParseInt(f[1], 10, 64)
		when, _ := strconv.ParseInt(f[2], 10, 64)
		ix.at[fileAt{f[0], size, when}] = f[3]
	}
	partIndexes.Store(ix.file, ix.at)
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
	k := ix.key(p, e)
	m, ok := ix.at[k]
	if !ok {
		b, err := core.ReadListed(p)
		if err != nil {
			return nil, nil, ""
		}
		text = string(b)
		if ms, only := modulesAlone(text); only {
			m = strings.Join(ms, " ") + ";" + strings.Join(takersIn(text), " ") + ";" + strings.Join(abovesIn(text, ms), " ") + ";" + strings.Join(giversIn(text), " ") + ";" + strings.Join(productsIn(text), " ") + ";" + strings.Join(withinIn(text), " ")
		} else {
			m = ";;;;;"
		}
		ix.new = true
	}
	ix.seen[k] = m
	of, by, _ := strings.Cut(m, ";")
	by, ups, _ := strings.Cut(by, ";")
	ups, outs, _ := strings.Cut(ups, ";")
	outs, products, _ := strings.Cut(outs, ";")
	products, within, _ := strings.Cut(products, ";")
	for _, t := range strings.Fields(within) {
		if kind, in, ok := strings.Cut(t, "|"); ok {
			takers = append(takers, taker{kind: kind, within: in})
		}
	}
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
	within             string // or no call: the set an axiom puts the kind in
}

var reWithin = regexp.MustCompile("(?m)^ *axiom (\\S+) ⊆ (.*?)\r?$")

// withinIn are a file's axioms, `set|set it is in`, by their words: what ends a set ends each kind in it, so a part that gives a session has who closes any of four (drawdelete-2027-01-01).
func withinIn(text string) (out []string) {
	for _, x := range reWithin.FindAllStringSubmatch(text, -1) {
		for _, in := range strings.Split(x[2], "∩") {
			if a, b := lastWord(x[1]), lastWord(strings.TrimSpace(in)); a != "" && b != "" && !strings.ContainsAny(a+b, "|; ") {
				out = append(out, a+"|"+b)
			}
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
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
	reTwice = regexp.MustCompile(`^[^(]*\([^()]* ∈ (\S+)\) \([^()]*\) implicit ensure `)
	reGiven = regexp.MustCompile("ensure [^{]*[\\w`] ↦ [\\w`]")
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
			if x := reTwice.FindStringSubmatch(says); x != nil && d.name != "" { // and who has one twice (ADR 0292)
				out = append(out, x[1][strings.LastIndexByte(x[1], '.')+1:]+"|"+m.path+"|"+d.name)
				continue
			}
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
			if i, err := os.Stat(filepath.Join(ix.dir, filepath.FromSlash(k.path))); err == nil && i.Size() == k.size && i.ModTime().UnixNano() == k.when {
				ix.seen[k] = m
			}
		}
	}
	if ix.file == "" || len(ix.seen) < indexedFrom && !PlantIndexOfEveryFolder {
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
	trimIndexes(filepath.Dir(filepath.Dir(ix.file)), 200)
	t, err := os.CreateTemp(filepath.Dir(ix.file), "new")
	if err != nil {
		return
	}
	t.WriteString(b.String())
	if t.Close() != nil || os.Rename(t.Name(), ix.file) != nil {
		os.Remove(t.Name())
	}
}

// trimIndexes takes out of the store the indexes nobody read for indexKept, and at most so many of those kept as they were before, one for each list of folders, which nothing reads: a compile takes a few at a time, and the check, which has the time, all (TrimIndexes).
func trimIndexes(store string, most int) (gone int) {
	if PlantIndexesKept {
		return 0
	}
	if es, err := os.ReadDir(filepath.Join(store, "parts")); err == nil {
		for _, e := range es {
			if i, err := e.Info(); err == nil && time.Since(i.ModTime()) > indexKept && os.Remove(filepath.Join(store, "parts", e.Name())) == nil {
				gone++
			}
		}
	}
	old := filepath.Join(store, "modules")
	d, err := os.Open(old)
	if err != nil {
		return gone
	}
	for left := most; left > 0; {
		names, err := d.Readdirnames(min(left, 1000))
		for _, n := range names {
			if os.Remove(filepath.Join(old, n)) == nil {
				gone++
			}
		}
		left -= len(names)
		if err != nil { // no more
			d.Close()
			_ = os.Remove(old) // if it is empty
			return gone
		}
	}
	d.Close()
	return gone
}

// TrimIndexes is the whole of it, for one who can wait, a minute the first time: how many files went.
func TrimIndexes() int {
	if s := storeDir(); s != "" {
		return trimIndexes(s, 1<<30)
	}
	return 0
}
