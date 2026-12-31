package emit

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"github.com/hamzamez/oroboros/core"
)

// A TARGET IS LOADED ONCE A PROCESS, AND EACH COMPILE HAS ITS OWN COPY (checktrim-2026-12-18). A target as loaded is a function of
// its files, the planted faults switched on and the compiler's switches in the environment: the static level run as phase 0, its
// value the model (ADR 0220). Reloading it at every compile was about 200 ms on Go (100 on windows, 40 on the browser) against some
// 12 ms for a small program's own compile, so a test compiling many programs spent most of its time reading the same 96 files. So
// the load is memoized under a key of those three, the files by a fingerprint of each one's path, size and time of writing in every
// directory the load may read (about 5 ms for the targets' and the library's trees), and a compile is given a copy.
//
// A COMPILE WRITES ONTO ITS TARGET: declarations under fresh names (SetPrim, DeletePrim), layouts and variants, instances, its
// cache (loaddigest.go). So the load is frozen and each compile writes above it (copied, overlay.go). A failed load is not kept.
// PlantLoadShared hands every compile the base itself.

// PlantLoadShared gives each compile the memoized target itself, not a copy: one compile's declarations are the next one's
// (TestACompileWritesOnlyItsOwnTarget).
var PlantLoadShared bool

// PlantLoadKeyWithoutFiles keys a load on its arguments alone: a file rewritten between two loads is not seen
// (TestALoadIsKeyedOnItsFiles).
var PlantLoadKeyWithoutFiles bool

// loadMemoMost is how many loads a process keeps: a program's folder that says something of its target makes a load of its own (saysNothing); those asked last are the ones asked again.
const loadMemoMost = 8

// loadMemoDecls is how many declarations they have between them: a small program's part of windows has 400 and holds 6 MB, the whole of it 32,804 and 285 MB, and eight of those are more than a process of tests is given. The last load is kept whatever it holds.
const loadMemoDecls = 40000

// kept is how many of the last loads, whose declarations these are, the memo keeps.
func kept(decls []int) int {
	n, sum := 0, 0
	for i := len(decls) - 1; i >= 0 && n < loadMemoMost; i-- {
		if sum += decls[i]; sum > loadMemoDecls && n > 0 && !PlantLoadsKeptByCount {
			break
		}
		n++
	}
	return n
}

// PlantLoadsKeptByCount keeps the last eight loads whatever they hold, as before (TestTheMemoKeepsWhatItHasRoomFor).
var PlantLoadsKeptByCount bool

var loadMemo struct {
	sync.Mutex
	order  []string
	base   map[string]*Target
	atLoad map[*Target]map[string]string
}

// WitnessLoads records each load's fields as memoized, for WrittenLoads: a test's switch, a whole digest being some 40 ms.
var WitnessLoads bool

// WrittenLoads names each field of a memoized load that differs from what it held when memoized (WitnessLoads): a compile that
// wrote the shared load, not its own copy. Empty when none did.
func WrittenLoads() (written []string, held int) {
	loadMemo.Lock()
	defer loadMemo.Unlock()
	var out []string
	for base, was := range loadMemo.atLoad {
		for f, d := range base.FieldDigests() {
			if was[f] != d {
				out = append(out, base.Name+"."+f)
			}
		}
	}
	sort.Strings(out)
	return out, len(loadMemo.atLoad)
}

// ForgetLoads empties the process's memo: a test that witnesses its loads starts from none.
func ForgetLoads() {
	loadMemo.Lock()
	defer loadMemo.Unlock()
	loadMemo.order, loadMemo.base, loadMemo.atLoad = nil, nil, nil
}

// LoadTargetLayers is target name loaded from its layers dirs, nearest first, with the libraries libDirs (loadTargetLayers):
// memoized, each caller given its own copy.
func LoadTargetLayers(name string, dirs []string, libDirs ...[]string) (*Target, error) {
	sayLoad(nil, dirs)
	return loadLayers(core.NewFolders(), nil, name, dirs, libDirs...)
}

// loadLayers is LoadTargetLayers of a part (loadpart.go).
func loadLayers(on *core.Folders, of *part, name string, dirs []string, libDirs ...[]string) (*Target, error) {
	if !LoadAlone && !PlantProgramsFolderKeyed && len(dirs) > 1 && len(libDirs) == 1 && len(libDirs[0]) > 1 && dirs[0] == libDirs[0][0] && saysNothing(on, dirs[0], dirs[1:]) {
		lib := libDirs[0][1:]
		if tg, err := loadLayers(on, of, name, dirs[1:], lib); err == nil && tg.asksNothingOf(dirs[0]) {
			tg.LibDirs, tg.OwnLibs = slices.Clone(libDirs[0]), nil
			tg.ownLibs(dirs)
			tg.Dirs = slices.Clone(dirs)
			return tg, nil
		} // refused, or it asked: loaded with the folder, whose own message it is
	}
	roots := append([]string(nil), dirs...)
	for _, lds := range libDirs {
		roots = append(roots, lds...)
	}
	key := ""
	if of != nil {
		key = of.key
	}
	return memoLoad(on, fmt.Sprintf("layers\x00%s\x00%q\x00%q\x00%s", name, dirs, libDirs, key), roots,
		func() (*Target, error) {
			tg, err := loadPart(on, of, name, dirs, libDirs...)
			if err == nil && of != nil && !PlantMembersOfThePart {
				tg.recordNames = of.members
			}
			return tg, err
		})
}

// A PROGRAM'S FOLDER THAT SAYS NOTHING OF ITS TARGET IS NO PART OF THE LOAD. It is on both search paths, before the rest, and a load reads it in three ways: as a layer, for a folder or a file of a target's name; for the
// fragments in it; and for a module a declaration names (OwnLibs). Where it answers none of the three the load runs as it would without it, step by step, so the two are one, and programs of a folder each share it. Keyed on every
// folder, a test that wrote each program to a folder of its own loaded Go's library for each: 30 s of the 35 of 53 random claims (loadfolder-2026-12-22).
//
// saysNothing decides the first two of the folder's files; asksNothingOf the third, of what the load made without it asked for.

// saysNothing is whether folder d holds no fragment, and nothing at its top that has the name of a target of the layers.
func saysNothing(on *core.Folders, d string, layers []string) bool {
	targets := map[string]bool{}
	for _, l := range layers {
		es, err := on.List(l)
		if err != nil {
			return false
		}
		for _, e := range es {
			targets[strings.ToLower(strings.TrimSuffix(e.Name(), ".oro"))] = true
		}
	}
	top, err := on.List(d)
	if err != nil {
		return false
	}
	for _, e := range top {
		if targets[strings.ToLower(strings.TrimSuffix(e.Name(), ".oro"))] && !PlantFolderIsNoLayer {
			return false
		}
	}
	silent := true
	fragmentsIn(on, d, func(_, _ string, err error) error {
		if err != nil || !PlantFolderHasNoFragment {
			silent = false
			return fs.SkipAll
		}
		return nil
	})
	return silent
}

// asksNothingOf is whether d has no module that tg's load asked for, found elsewhere or not.
func (tg *Target) asksNothingOf(d string) bool {
	for path := range tg.libForms {
		if core.ExactFile(d, path+".oro") && !PlantFolderIsNotAsked {
			return false
		}
	}
	return true
}

// PlantProgramsFolderKeyed keys every load on the program's folder, as before; PlantFolderIsNoLayer, PlantFolderHasNoFragment and PlantFolderIsNotAsked leave out one of the three ways a load reads it (TestAProgramsFolderIsReadWhereItSpeaks).
var PlantProgramsFolderKeyed, PlantFolderIsNoLayer, PlantFolderHasNoFragment, PlantFolderIsNotAsked bool

// LoadTarget is the target in a file or a directory (loadTarget), memoized as LoadTargetLayers is: what it reads is the directory
// that holds it, whose members it glues, and the library beside the targets (siblingLib).
func LoadTarget(path string) (*Target, error) {
	sayLoad(nil, []string{path})
	roots := append([]string{filepath.Dir(strings.TrimSuffix(path, string(filepath.Separator)))}, siblingLib(path)...)
	return memoLoad(nil, "target\x00"+path, roots, func() (*Target, error) { return loadTarget(path) })
}

// loading holds, of each key being loaded, what is closed when it is.
var loading sync.Map

// PlantLoadedByEach has each who asks at one moment read them, as before (TestATargetIsLoadedByOne).
var PlantLoadedByEach bool

// loaded is the target kept under key, now the last to go, or nil.
func loaded(key string) *Target {
	loadMemo.Lock()
	defer loadMemo.Unlock()
	base := loadMemo.base[key]
	if base != nil {
		loadMemo.order = append(slices.DeleteFunc(loadMemo.order, func(k string) bool { return k == key }), key)
	}
	return base
}

// memoLoad is load's target under what, reading the files under roots: loaded once while the key holds, each caller given a copy.
func memoLoad(on *core.Folders, what string, roots []string, load func() (*Target, error)) (*Target, error) {
	if LoadAlone {
		return load()
	}
	loads.Add(1)
	key := loadKey(on, what, roots)
	base := loaded(key)
	if base == nil && !PlantLoadedByEach {
		// WHOEVER ASKS WHILE IT IS BEING LOADED WAITS FOR IT: six tests side by side each loaded the whole of windows, 285 MB kept (roomclaims-2026-12-31)
		mine := make(chan struct{})
		for {
			was, busy := loading.LoadOrStore(key, mine)
			if !busy {
				break
			}
			<-was.(chan struct{})
		}
		defer func() { loading.Delete(key); close(mine) }()
		base = loaded(key)
	}
	if base == nil {
		tg, err := load()
		if err != nil {
			return nil, err
		}
		base = tg
		loadMemo.Lock()
		if loadMemo.base == nil {
			loadMemo.base, loadMemo.atLoad = map[string]*Target{}, map[*Target]map[string]string{}
		}
		if _, had := loadMemo.base[key]; !had {
			loadMemo.order = append(loadMemo.order, key)
			decls := make([]int, len(loadMemo.order))
			for i, k := range loadMemo.order {
				if b := loadMemo.base[k]; b != nil {
					decls[i] = b.Prims.Len()
				} else {
					decls[i] = base.Prims.Len()
				}
			}
			for _, k := range loadMemo.order[:len(decls)-kept(decls)] {
				delete(loadMemo.atLoad, loadMemo.base[k])
				delete(loadMemo.base, k)
			}
			loadMemo.order = loadMemo.order[len(decls)-kept(decls):]
		}
		base.freezePrims() // shared from now on: each compile writes a layer above it
		if WitnessLoads {
			loadMemo.atLoad[base] = base.FieldDigests()
		}
		loadMemo.base[key] = base
		loadMemo.Unlock()
	}
	if PlantLoadShared {
		return base, nil
	}
	return base.copied(), nil
}

// A LOAD READS THE FAULTS OF ITS OWN CODE (checkmemory-2026-12-25). It runs core and emit and nothing above them, since Go's imports have no cycle; a fault of the prover or of the evaluator changes no load. Keyed on every fault on, each that a
// test planted loaded its target again, and a process of ir's tests held eight of them, 1.85 GB, where its collector is told 1.2 and then does nothing but collect: 85% of the processors' time.
// TestALoadReadsTheFaultsOfItsOwnCode holds loadReads to emit's imports. PlantLoadKeyedOnEveryFault keys on all, PlantLoadKeyedOnNoFault on none.
var loadReads = []string{"core", "emit"}

var PlantLoadKeyedOnEveryFault, PlantLoadKeyedOnNoFault bool

// loadFaults is the part of a load's key that says which faults it was made under.
func loadFaults() string {
	switch {
	case PlantLoadKeyedOnEveryFault:
		return core.ActivePlants()
	case PlantLoadKeyedOnNoFault:
		return ""
	}
	return core.ActivePlantsOf(loadReads...)
}

// loadKey is the load's arguments, the planted faults on that its code reads, the environment's ORO_ switches, and each file under roots by its path,
// size and time of writing.
func loadKey(on *core.Folders, what string, roots []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\x00%s\x00", what, loadFaults())
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "ORO_") {
			env = append(env, kv)
		}
	}
	sort.Strings(env)
	fmt.Fprintf(&b, "%q\x00", env)
	seen := map[string]bool{}
	for _, r := range roots {
		if PlantLoadKeyWithoutFiles {
			break
		}
		if r == "" || seen[r] {
			continue
		}
		seen[r] = true
		on.Walk(r, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			if info, err := e.Info(); err == nil {
				fmt.Fprintf(&b, "%s %d %d\n", p, info.Size(), info.ModTime().UnixNano())
			}
			return nil
		})
	}
	return b.String()
}

// copied is a compile's own target over the load (overlay.go): the declarations a fresh layer over the frozen load; every other
// map cloned, its slices clipped and its maps cloned, so a write or an append is the copy's; every slice clipped, so an append
// reallocates; pointers, terms and strings shared, which nothing writes after a load, but a declaration's signature, which a
// compile does write (core's reduce gives a variant crossing a boundary its tag and slots, `ReadFile`'s result.Result, and
// qualifies a parameter's set, windows' `winnt.HANDLE`), so each form of Defs is the copy's, and its Sig and the Sig's slices
// copies (TestAVersionIsOneValueOfItsTargetWhichIsFreed;
// cmd/gen's TestTheLoadMemoChangesNoEmission compares every field of the load before and after a corpus of compiles); the cache the
// copy's own, empty. The deep copy it replaces took 14 ms of Go's 20, most of it the 2,780 declarations.
func (tg *Target) copied() *Target {
	c := new(Target)
	dst, src := reflect.ValueOf(c).Elem(), reflect.ValueOf(tg).Elem()
	for i := 0; i < src.NumField(); i++ {
		f := src.Field(i)
		switch {
		case f.Type() == syncMapType: // a cache: the copy's own, empty
		case f.Type() == primsType:
		default:
			settable(dst.Field(i)).Set(twoLevels(settable(f)))
		}
	}
	c.forkPrims(tg)
	c.printed, c.load = nil, tg
	if !PlantCopySharesSigs {
		for m, fs := range c.Defs {
			own := make([]core.Form, len(fs))
			copy(own, fs)
			for i := range own {
				if own[i].Sig != nil { // its slices too: a compile qualifies a parameter's set in place (core's resolveSetAliases)
					s := *own[i].Sig
					s.Params, s.Results, s.Whole, s.Tags = slices.Clone(s.Params), slices.Clone(s.Results), slices.Clone(s.Whole),
						slices.Clone(s.Tags)
					own[i].Sig = &s
				}
			}
			c.Defs[m] = own
		}
	}
	if PlantCopyLosesAliases {
		c.Aliases = nil
	}
	return c
}

var primsType = reflect.TypeOf(Overlay[Prim]{})

// PlantCopyLosesAliases copies a load without its aliases, a field the copy forgot: programs naming a set by an alias then emit
// otherwise (cmd/gen's TestTheLoadMemoChangesNoEmission).
var PlantCopyLosesAliases bool

var syncMapType = reflect.TypeOf(sync.Map{})

// LoadAlone makes each load for its caller alone, as before the memo: no memo and no copy. cmd/gen's
// TestTheLoadMemoChangesNoEmission compiles each program so, the emission every memoized compile must equal.
var LoadAlone bool

// PlantCopySharesSigs shares each declaration's signature with the load, as before: the first compile in a process to give a
// variant at a boundary its tag and slots writes the shared load (cmd/gen's TestTheLoadMemoChangesNoEmission).
var PlantCopySharesSigs bool

// twoLevels is v with a map cloned, its values' maps cloned and slices clipped, and a slice clipped: a write into the copy's map,
// or into a map it holds, and an append anywhere, are the copy's.
func twoLevels(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		m := reflect.MakeMapWithSize(v.Type(), v.Len())
		it := v.MapRange()
		for it.Next() {
			e := it.Value()
			switch e.Kind() {
			case reflect.Map:
				if !e.IsNil() {
					inner := reflect.MakeMapWithSize(e.Type(), e.Len())
					in := e.MapRange()
					for in.Next() {
						inner.SetMapIndex(in.Key(), in.Value())
					}
					e = inner
				}
			case reflect.Slice:
				e = e.Slice3(0, e.Len(), e.Len())
			}
			m.SetMapIndex(it.Key(), e)
		}
		return m
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		return v.Slice3(0, v.Len(), v.Len())
	}
	return v
}

// settable is v made settable when it is an unexported field.
func settable(v reflect.Value) reflect.Value {
	if v.CanSet() || !v.CanAddr() {
		return v
	}
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}
