package emit

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"oroboros/core"
)

// A TARGET IS LOADED ONCE A PROCESS, AND EACH COMPILE HAS ITS OWN COPY (checktrim-2026-12-18). A target as loaded is a function of
// its files, the planted faults switched on and the compiler's switches in the environment: the static level run as phase 0, its
// value the model (ADR 0220). Reloading it at every compile was about 200 ms on Go (100 on windows, 40 on the browser) against some
// 12 ms for a small program's own compile, so a test compiling many programs spent most of its time reading the same 96 files. So
// the load is memoized under a key of those three, the files by a fingerprint of each one's path, size and time of writing in every
// directory the load may read (about 5 ms for the targets' and the library's trees), and a compile is given a copy.
//
// A COMPILE WRITES ONTO ITS TARGET: declarations under fresh names (SetPrim, DeletePrim), layouts and variants, instances, its
// cache (loaddigest.go). So the copy is the base's value with every map, slice and struct copied all the way down, pointers and
// functions shared (what a load points at is not written after it, TestAVersionIsOneValueOfItsTargetWhichIsFreed), and the cache
// empty. A failed load is not kept. PlantLoadShared hands every compile the base itself.

// PlantLoadShared gives each compile the memoized target itself, not a copy: one compile's declarations are the next one's
// (TestACompileWritesOnlyItsOwnTarget).
var PlantLoadShared bool

// PlantLoadKeyWithoutFiles keys a load on its arguments alone: a file rewritten between two loads is not seen
// (TestALoadIsKeyedOnItsFiles).
var PlantLoadKeyWithoutFiles bool

// loadMemoMost is how many loads a process keeps: a test's programs each sit in a directory of their own, so the key changes with
// each; the last few are the ones asked again.
const loadMemoMost = 8

var loadMemo struct {
	sync.Mutex
	order []string
	base  map[string]*Target
}

// LoadTargetLayers is target name loaded from its layers dirs, nearest first, with the libraries libDirs (loadTargetLayers):
// memoized, each caller given its own copy.
func LoadTargetLayers(name string, dirs []string, libDirs ...[]string) (*Target, error) {
	roots := append([]string(nil), dirs...)
	for _, lds := range libDirs {
		roots = append(roots, lds...)
	}
	return memoLoad(fmt.Sprintf("layers\x00%s\x00%q\x00%q", name, dirs, libDirs), roots,
		func() (*Target, error) { return loadTargetLayers(name, dirs, libDirs...) })
}

// LoadTarget is the target in a file or a directory (loadTarget), memoized as LoadTargetLayers is: what it reads is the directory
// that holds it, whose members it glues, and the library beside the targets (siblingLib).
func LoadTarget(path string) (*Target, error) {
	roots := append([]string{filepath.Dir(strings.TrimSuffix(path, string(filepath.Separator)))}, siblingLib(path)...)
	return memoLoad("target\x00"+path, roots, func() (*Target, error) { return loadTarget(path) })
}

// memoLoad is load's target under what, reading the files under roots: loaded once while the key holds, each caller given a copy.
func memoLoad(what string, roots []string, load func() (*Target, error)) (*Target, error) {
	loads.Add(1)
	key := loadKey(what, roots)
	loadMemo.Lock()
	base := loadMemo.base[key]
	loadMemo.Unlock()
	if base == nil {
		tg, err := load()
		if err != nil {
			return nil, err
		}
		base = tg
		loadMemo.Lock()
		if loadMemo.base == nil {
			loadMemo.base = map[string]*Target{}
		}
		if _, had := loadMemo.base[key]; !had {
			loadMemo.order = append(loadMemo.order, key)
			if len(loadMemo.order) > loadMemoMost {
				delete(loadMemo.base, loadMemo.order[0])
				loadMemo.order = loadMemo.order[1:]
			}
		}
		loadMemo.base[key] = base
		loadMemo.Unlock()
	}
	if PlantLoadShared {
		return base, nil
	}
	return base.copied(), nil
}

// loadKey is the load's arguments, the planted faults on, the environment's ORO_ switches, and each file under roots by its path,
// size and time of writing.
func loadKey(what string, roots []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\x00%s\x00", what, core.ActivePlants())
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
		filepath.WalkDir(r, func(p string, e fs.DirEntry, err error) error {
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

// copied is the target's value, every map, slice and struct copied all the way down, pointers and functions shared, the cache
// empty: a compile's writes are its own.
func (tg *Target) copied() *Target {
	c := new(Target)
	copyValue(reflect.ValueOf(c).Elem(), reflect.ValueOf(tg).Elem())
	if PlantCopyLosesAliases {
		c.Aliases = nil
	}
	return c
}

// PlantCopyLosesAliases copies a load without its aliases, a field the copy forgot: programs naming a set by an alias then emit
// otherwise (cmd/gen's TestTheLoadMemoChangesNoEmission).
var PlantCopyLosesAliases bool

var syncMapType = reflect.TypeOf(sync.Map{})

// copyValue sets dst to a copy of src, settable through unexported fields.
func copyValue(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Struct:
		if src.Type() == syncMapType {
			return // a cache: the copy's own, empty
		}
		if !src.CanAddr() { // a map's value: addressable in a copy, so its unexported fields can be read
			tmp := reflect.New(src.Type()).Elem()
			tmp.Set(src)
			src = tmp
		}
		for i := 0; i < src.NumField(); i++ {
			copyValue(settable(dst.Field(i)), settable(src.Field(i)))
		}
	case reflect.Map:
		if src.IsNil() {
			return
		}
		m := reflect.MakeMapWithSize(src.Type(), src.Len())
		it := src.MapRange()
		for it.Next() {
			v := reflect.New(src.Type().Elem()).Elem()
			copyValue(v, it.Value())
			m.SetMapIndex(it.Key(), v)
		}
		dst.Set(m)
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		s := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			copyValue(s.Index(i), src.Index(i))
		}
		dst.Set(s)
	case reflect.Array:
		for i := 0; i < src.Len(); i++ {
			copyValue(dst.Index(i), src.Index(i))
		}
	default:
		dst.Set(src)
	}
}

// settable is v made settable when it is an unexported field.
func settable(v reflect.Value) reflect.Value {
	if v.CanSet() || !v.CanAddr() {
		return v
	}
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}
