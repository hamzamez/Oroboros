package ir

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// sameValue is the first place a and b differ, "" where none does: every field, exported or not, a nil and an empty slice or map
// alike (gob reads an empty one back as nil, and no reader tells them apart but a write into a map, which DecodeFunc makes again),
// the function's facts and its maps keyed by a term's address skipped (instancecache-research.md §2).
func sameValue(a, b reflect.Value, path string) string {
	if a.Kind() != b.Kind() {
		return path + ": kinds differ"
	}
	switch a.Kind() {
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				return path + ": one is nil"
			}
			return ""
		}
		return sameValue(a.Elem(), b.Elem(), path)
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			name := a.Type().Field(i).Name
			if a.Type() == reflect.TypeOf(Func{}) && (name == "facts" || name == "marks" || name == "elemMarks") {
				continue
			}
			if d := sameValue(a.Field(i), b.Field(i), path+"."+name); d != "" {
				return d
			}
		}
		return ""
	case reflect.Slice:
		if a.Len() != b.Len() {
			return fmt.Sprintf("%s: length %d against %d", path, a.Len(), b.Len())
		}
		for i := 0; i < a.Len(); i++ {
			if d := sameValue(a.Index(i), b.Index(i), fmt.Sprintf("%s[%d]", path, i)); d != "" {
				return d
			}
		}
		return ""
	case reflect.Map:
		if a.Len() != b.Len() {
			return fmt.Sprintf("%s: %d entries against %d", path, a.Len(), b.Len())
		}
		for _, k := range a.MapKeys() {
			bv := b.MapIndex(k)
			if !bv.IsValid() {
				return fmt.Sprintf("%s: key %v missing", path, k)
			}
			if d := sameValue(a.MapIndex(k), bv, fmt.Sprintf("%s[%v]", path, k)); d != "" {
				return d
			}
		}
		return ""
	case reflect.Bool:
		if a.Bool() != b.Bool() {
			return path + ": differs"
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if a.Int() != b.Int() {
			return path + ": differs"
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if a.Uint() != b.Uint() {
			return path + ": differs"
		}
	case reflect.String:
		if a.String() != b.String() {
			return path + ": differs"
		}
	case reflect.Interface:
		if a.IsNil() != b.IsNil() {
			return path + ": one is nil"
		}
		if !a.IsNil() {
			return sameValue(a.Elem(), b.Elem(), path)
		}
	case reflect.Func:
		if !a.IsNil() || !b.IsNil() { // no instance holds one (Every)
			return path + ": a function"
		}
	default:
		return path + ": a kind the comparison does not read, " + a.Kind().String()
	}
	return ""
}

// AN INSTANCE READ BACK IS THE ONE BUILT (instancecache-research.md §4): K(ℕ*)'s instances and a realization's, on windows,
// encoded and decoded, are their built function in every field but the facts. Func's fields are counted, so one added later is
// stored or named here. THE PLANTED FAULT stores no statement as Held, and the comparison must see it.
func TestAnInstanceReadBackIsTheOneBuilt(t *testing.T) {
	// Unrun is not stored: it marks a lemma's proof, which is no instance, so it is false of every one, read back too
	// claims neither, an instance's being decided before it is stored; nor assumes, a copied step's, which is made in each process
	// numTables neither: no instance of the numerals' theory or of a realization holds a table of numerals
	// fusedMasks neither: Fuse's memory of the masks it wrote, read by a later Fuse of the same function, and an instance is stored
	// finished, inlined after a program's own fusions
	// ranNodes neither: the loops a closed run ran, counted at the end of the same function's represent, and an instance's loops
	// come from a term and are never counted (ADR 0250)
	// never neither: between the final types and the verifier of one function, and an instance is stored before them (typeNever)
	// last and remembers neither: a function's last analysis, kept while a compile chooses its representations (lastfacts.go)
	// tag and carries neither: whose loops' invariants they are, and whether a decision asks them, while the same compile goes on (heads.go)
	// saidNew neither: what a header says is new, `r ↦ _`, read by the represent an instance is stored after; nor spared, a refusal's question (ended.go)
	// Every neither: what is given each refusal of a refused program, a function of the compile and no part of one of the IR
	// Unjoined neither: the words of a refusal, and a function that has them is refused before anything is stored (hostjoin.go)
	// copies neither: the definitions' bodies staged in a program's function, which the decision reads while the compile goes on, and an instance is made of terms (copies.go)
	// bodies neither: what its last analysis found of its loops, for the next one of the same compile (carried.go)
	// Within neither: the definition a line is in, asked where a refusal is said, and one stored has been decided (instcache.go drops it)
	// Process neither: whose crash is the scheduler's jump, asked while a program's own function is made, and no process is an instance (schedule.go)
	// Unsaid neither: whether a refusal is told, and one stored is refused no more
	// rows neither: the columns' sets of a definition's parameters, which the decision reads, and an instance's parameters are numerals (columns.go)
	// nameless neither: that a call's writes have lost their names, read by the fits asked while the same compile goes on (prove.go)
	// born neither: what the states of a program's function say, read while the same compile goes on (statename.go)
	// unasked neither: how its kinds are sought, asked as it is made; nor onRung, asked of a definition's body by the same compile (bodies.go)
	// makes neither: what each table was made of, read as the function is typed, and an instance is stored typed (zeroKinds)
	if n := reflect.TypeOf(Func{}).NumField(); n != 54 {
		// EndsAsked neither: the loops asked where they are defined, read while the same compile goes on (ends.go)
		t.Errorf("Func has %d fields where the store was written for 54: store the new one (store.go) or say why not", n)
	}
	tg, err := emit.LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	var fs []*Func
	for _, fn := range []string{"add", "sub", "mul-small", "bshl", "mul"} {
		f, err := buildNatCallee(tg, fn, "nat."+fn)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		fs = append(fs, f)
	}
	if f, err := Instance(tg, "lang.mapw-slot"); err == nil {
		fs = append(fs, f)
	} else {
		t.Fatal(err)
	}
	if f, err := InstanceAt(tg, "lang.maps-upsert", map[int]int64{2: 1}); err == nil {
		fs = append(fs, f)
	} else {
		t.Fatal(err)
	}
	held := false
	for _, f := range fs {
		f.Within = nil
		b, err := EncodeFunc(f)
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
		g, err := DecodeFunc(b)
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
		if d := sameValue(reflect.ValueOf(f), reflect.ValueOf(g), f.Name); d != "" {
			t.Errorf("read back, %s differs: %s", f.Name, d)
		}
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				held = held || r.Stmts[i].Held
			}
		})
	}
	if !held {
		t.Fatal("no statement of the instances is Held, so the planted fault cannot be seen")
	}
	PlantStoreDropsHeld = true
	defer func() { PlantStoreDropsHeld = false }()
	seen := false
	for _, f := range fs {
		b, _ := EncodeFunc(f)
		g, _ := DecodeFunc(b)
		seen = seen || sameValue(reflect.ValueOf(f), reflect.ValueOf(g), f.Name) != ""
	}
	if !seen {
		t.Error("with Held dropped, every instance still reads back the same: the comparison cannot see a lost field")
	}
}
