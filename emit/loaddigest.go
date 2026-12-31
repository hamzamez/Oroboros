package emit

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/hamzamez/oroboros/core"
)

// A TARGET AS LOADED, BY ITS VALUE (natmemo-2026-11-28). A computation that is a
// function of the target, ir's K(ℕ*) instance (ADR 0101), may be memoized
// across the loads of one process when it is keyed on the target's value, not
// its pointer: every compile loads its target afresh, so a pointer key builds
// the same instance once per program.
//
// The value is the target restricted to what it held when loaded, T|dom(T₀):
// a program's compile extends T₀ with declarations under fresh names (C-string
// and lending variants, layouts, a library definition's instances), which a
// library's fixed term cannot name, so the restriction is stable across
// programs; a test that overwrites a loaded declaration or sets a field changes
// it. LoadedDigest is a hash of its canonical print: every exported field, a
// map at the keys it had at load, a slice at the length it had, a term by its
// printed form. Unexported fields are caches (libForms) and are not read.

var loads atomic.Int64

// Loads is how many targets this process has handed to compiles, each a load or a copy of a memoized one (loadmemo.go): a memo
// keyed on a target's value pays only in a process that loads twice (a test compiling many programs, not a gen compiling one).
func Loads() int64 { return loads.Load() }

// loadDom is T₀'s domain: each map field's keys and each slice field's length.
type loadDom struct {
	keys map[string]map[string]bool
	lens map[string]int
}

// sealLoad records the target's domain as loaded, and counts the load.
func (tg *Target) sealLoad() {
	d := &loadDom{keys: map[string]map[string]bool{}, lens: map[string]int{}}
	v := reflect.ValueOf(tg).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if f.Name == "Prims" { // an overlay (overlay.go), read by its names
			ks := map[string]bool{}
			for n := range tg.Prims.All() {
				ks[n] = true
			}
			d.keys[f.Name] = ks
			continue
		}
		switch fv := v.Field(i); fv.Kind() {
		case reflect.Map:
			ks := map[string]bool{}
			for _, k := range fv.MapKeys() {
				ks[fmt.Sprint(k.Interface())] = true
			}
			d.keys[f.Name] = ks
		case reflect.Slice:
			d.lens[f.Name] = fv.Len()
		}
	}
	tg.dom = d
	tg.newVersion()
}

// digestExcluded are the fields the value leaves out, each with why no
// computation the digest keys reads it. A search path is the one so far: what
// it resolved at the load (a retraction's variant, a fragment) is already in the
// declarations printed, and after the load it is read only for a program's own
// modules and the triple's runtime file, never by a K(ℕ*) instance, whose term
// is in the binary. Each test program sits in its own directory, a library
// directory of its load, so with the path in the value no two programs' targets
// were equal (natmemo-2026-11-28); TestAnInstanceIsAFunctionOfItsTargetsValue
// answers an instance across two library paths and compares it with a fresh
// build.
// So with Dirs, the folders of targets, which begin at the program's too.
var digestExcluded = map[string]bool{"LibDirs": true, "OwnLibs": true, "Dirs": true}

// PlantDigestWholeTarget digests every key and element, a program's additions
// included: two programs' targets then differ, and the memo never hits
// (TestAnInstanceIsAFunctionOfItsTargetsValue).
var PlantDigestWholeTarget bool

// Sealed reports a target sealed at a load. A build still changes its
// declarations: it adds some under fresh names, and Keep (ir/keep.go) states a
// kept definition's postcondition after registering it, and deletes and replaces
// kept definitions at a retry. A memo over a target therefore keys on its
// Version (version.go).
func (tg *Target) Sealed() bool { return tg.dom != nil }

// LoadedDigest is the hash of T|dom(T₀), "" for a target not sealed at a load.
func (tg *Target) LoadedDigest() string {
	if tg.dom == nil {
		return ""
	}
	// KEPT UNTIL A WRITE CHANGES IT: the value is T restricted to its load's domain, and every write of a declaration goes
	// through SetPrim or DeletePrim (TestEveryWriteOfADeclarationTakesAVersion), which drop it where the name is the load's;
	// a fresh name is outside the restriction. Asked at every instance's stored key, it was a fifth of a small compile.
	if tg.digest != "" && !PlantDigestWholeTarget {
		return tg.digest
	}
	d := tg.loadedDigest()
	if !PlantDigestWholeTarget {
		tg.digest = d
	}
	return d
}

// PlantDigestNotDropped keeps the digest's first answer whatever is written: a test that overwrites a loaded declaration then
// reads the instance built before it (TestAWrittenDeclarationChangesTheDigest).
var PlantDigestNotDropped bool

// dropDigest forgets the digest where n is a declaration the load held.
func (tg *Target) dropDigest(n string) {
	if tg.dom != nil && tg.dom.keys["Prims"][n] && !PlantDigestNotDropped {
		tg.digest, tg.base = "", ""
	}
}

// DigestFor names what an answer reads of the target, where all it names of it is in text: what every program loads, the same for each (partFor's base), or, where a word of text is a declaration this program's part alone has,
// the whole of the load. What every program loads is closed, so a text that says no other name reads nothing else. An instance of the target's own theories says none: its text is "".
func (tg *Target) DigestFor(text string) string {
	if tg.base == "" || tg.dom == nil || PlantPartOutsideKey {
		return tg.LoadedDigest()
	}
	own := false
	if !PlantBaseForEveryText {
		wordsOf(text, func(w string) { own = own || tg.own[w] })
	}
	if own {
		return tg.LoadedDigest()
	}
	return tg.base
}

// PlantBaseForEveryText keys every stored answer on what all programs load, whatever its text names (TestAnInstanceIsStoredForEveryPart).
var PlantBaseForEveryText bool

func (tg *Target) loadedDigest() string {
	h := sha256.New()
	v := reflect.ValueOf(tg).Elem()
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if !f.IsExported() || digestExcluded[f.Name] {
			continue
		}
		var d string
		if tg.load != nil && !PlantDigestWholeTarget && (tg.asLoaded(i) || PlantDigestOfTheLoad) {
			got, _ := tg.load.fieldDigests.LoadOrStore(f.Name, sync.OnceValue(func() string { return tg.load.fieldDigest(i, false) }))
			d = got.(func() string)()
		} else {
			d = tg.fieldDigest(i, PlantDigestWholeTarget)
		}
		fmt.Fprintf(h, "\x00%s:%s", f.Name, d)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// EACH FIELD'S DIGEST IS MADE ONCE A LOAD (checkmemory-2026-12-25). A copy of a memoized load holds the load's own terms, so whether a field is as it was loaded is a comparison of pointers, a few milliseconds; its canonical print is a second on
// windows, whose declarations are 32,804, and each compile of a process that asked made it again. A field written since is printed.
// PlantDigestOfTheLoad takes the load's whatever was written (TestAWrittenDeclarationChangesTheDigest).
var PlantDigestOfTheLoad bool

// asLoaded is whether field i, on the domain it was loaded with, is the load's.
func (tg *Target) asLoaded(i int) bool {
	of := reflect.TypeOf(tg).Elem().Field(i)
	if of.Name == "Prims" {
		return tg.Prims.untouched(&tg.load.Prims)
	}
	now, was := reflect.ValueOf(tg).Elem().Field(i), reflect.ValueOf(tg.load).Elem().Field(i)
	switch was.Kind() {
	case reflect.Map:
		it := was.MapRange()
		for it.Next() {
			if e := now.MapIndex(it.Key()); !e.IsValid() || !reflect.DeepEqual(e.Interface(), it.Value().Interface()) {
				return false
			}
		}
		return true
	case reflect.Slice:
		return now.Len() >= was.Len() && (was.Len() == 0 || reflect.DeepEqual(now.Slice(0, was.Len()).Interface(), was.Interface()))
	}
	return reflect.DeepEqual(now.Interface(), was.Interface())
}

// fieldDigest is the hash of field i's canonical form.
func (tg *Target) fieldDigest(i int, whole bool) string {
	h := sha256.New()
	w := bufio.NewWriterSize(h, 1<<16)
	tg.digestField(i, w, whole)
	w.Flush()
	return hex.EncodeToString(h.Sum(nil))
}

// FieldDigests is each exported field's hash, every key and element of it, a compile's additions included: what a test compares
// to see that a compile wrote no field of a load it shares (cmd/gen's TestTheLoadMemoChangesNoEmission).
func (tg *Target) FieldDigests() map[string]string {
	out := map[string]string{}
	t := reflect.TypeOf(tg).Elem()
	for i := range t.NumField() {
		if f := t.Field(i); f.IsExported() && !digestExcluded[f.Name] {
			out[f.Name] = tg.fieldDigest(i, true)
		}
	}
	return out
}

// digestField writes field i's canonical form; whole writes a compile's additions too.
func (tg *Target) digestField(i int, h io.Writer, whole bool) {
	f, fv := reflect.TypeOf(tg).Elem().Field(i), reflect.ValueOf(tg).Elem().Field(i)
	if f.Name == "Prims" { // an overlay (overlay.go): its names in order, each declaration canonical
		var names []string
		for n := range tg.Prims.All() {
			if whole || tg.dom == nil || tg.dom.keys["Prims"][n] {
				names = append(names, n)
			}
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintf(h, "%q=", n)
			canon(h, reflect.ValueOf(tg.Prims.At(n)), 0)
			h.Write([]byte{1})
		}
		return
	}
	switch fv.Kind() {
	case reflect.Map:
		keys := fv.MapKeys()
		sort.Slice(keys, func(a, b int) bool { return fmt.Sprint(keys[a].Interface()) < fmt.Sprint(keys[b].Interface()) })
		for _, k := range keys {
			ks := fmt.Sprint(k.Interface())
			if !whole && !tg.dom.keys[f.Name][ks] {
				continue // a key a compile added: a fresh name, which T₀'s terms cannot reach
			}
			fmt.Fprintf(h, "%q=", ks)
			canon(h, fv.MapIndex(k), 0)
			h.Write([]byte{1})
		}
	case reflect.Slice:
		n := fv.Len()
		if l, ok := tg.dom.lens[f.Name]; ok && l < n && !whole {
			n = l
		}
		for j := 0; j < n; j++ {
			canon(h, fv.Index(j), 0)
			h.Write([]byte{1})
		}
	default:
		canon(h, fv, 0)
	}
}

var termType = reflect.TypeOf((*core.Term)(nil))

// field is an exported field of a struct, its name as canon writes it.
type field struct {
	at   int
	name string
}

var fieldsOf sync.Map // reflect.Type → []field

func exportedFields(t reflect.Type) []field {
	if fs, ok := fieldsOf.Load(t); ok {
		return fs.([]field)
	}
	var fs []field
	for i := range t.NumField() {
		if f := t.Field(i); f.IsExported() {
			fs = append(fs, field{i, f.Name + ":"})
		}
	}
	fieldsOf.Store(t, fs)
	return fs
}

// canon writes v's canonical form: a term printed, a map in key order, a
// struct's exported fields in order, the rest as fmt prints it.
func canon(w io.Writer, v reflect.Value, depth int) {
	if depth > 48 {
		io.WriteString(w, "…")
		return
	}
	switch v.Kind() {
	case reflect.Invalid:
		io.WriteString(w, "invalid")
	case reflect.Ptr:
		if v.IsNil() {
			io.WriteString(w, "nil")
			return
		}
		if v.Type() == termType {
			io.WriteString(w, v.Interface().(*core.Term).String())
			return
		}
		canon(w, v.Elem(), depth+1)
	case reflect.Interface:
		if v.IsNil() {
			io.WriteString(w, "nil")
			return
		}
		fmt.Fprintf(w, "%T(", v.Elem().Interface())
		canon(w, v.Elem(), depth+1)
		io.WriteString(w, ")")
	case reflect.Struct:
		io.WriteString(w, "{")
		for _, x := range exportedFields(v.Type()) {
			// a field at its zero is left out, which says it: a declaration has sixty fields and states a few, and printing the rest was most of a digest (a struct's is printed always: what it does not export is not
			// read here, and makes it no zero)
			f := v.Field(x.at)
			if f.Kind() != reflect.Struct && f.IsZero() {
				continue
			}
			io.WriteString(w, x.name)
			canon(w, f, depth+1)
			io.WriteString(w, ";")
		}
		io.WriteString(w, "}")
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(a, b int) bool { return fmt.Sprint(keys[a].Interface()) < fmt.Sprint(keys[b].Interface()) })
		io.WriteString(w, "map[")
		for _, k := range keys {
			fmt.Fprintf(w, "%v:", k.Interface())
			canon(w, v.MapIndex(k), depth+1)
			io.WriteString(w, ",")
		}
		io.WriteString(w, "]")
	case reflect.Slice, reflect.Array:
		fmt.Fprintf(w, "[%d:", v.Len())
		for i := 0; i < v.Len(); i++ {
			canon(w, v.Index(i), depth+1)
			io.WriteString(w, ",")
		}
		io.WriteString(w, "]")
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		fmt.Fprintf(w, "%s:%v", v.Kind(), !v.IsNil())
	case reflect.String:
		io.WriteString(w, strconv.Quote(v.String()))
	case reflect.Bool:
		io.WriteString(w, strconv.FormatBool(v.Bool()))
	case reflect.Int, reflect.Int64:
		io.WriteString(w, strconv.FormatInt(v.Int(), 10))
	default:
		fmt.Fprintf(w, "%#v", v.Interface())
	}
}
