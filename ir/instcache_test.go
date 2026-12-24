package ir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A STORED INSTANCE IS KEYED BY ITS FAULTS (instancecache-research.md §4): `sub` built with PlantNatFault on is another function,
// so it is stored under another key, and a build under the fault reads its own; a build that fails is stored as its failure and
// read back with its message. THE PLANTED FAULT keys without the faults: the build under the fault reads the clean instance.
func TestAStoredInstanceIsKeyedByItsFaults(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	was := NoCache
	NoCache = false
	defer func() { NoCache = was }()
	tg, err := emit.LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	build := func(*depRec) (*Func, *Legality, error) {
		f, err := buildNatCallee(tg, "sub", "nat.sub")
		return f, nil, err
	}
	read := func() *Func {
		k, ok := instanceCacheKey(tg, "nat", "sub", "", "")
		if !ok {
			t.Fatal("the store cannot key an instance here")
		}
		f, _, err := cachedBuild(k, true, nil, build)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	clean := read()
	if again := read(); sameValue(reflect.ValueOf(clean), reflect.ValueOf(again), "sub") != "" {
		t.Errorf("sub read back is not the one stored: %s", sameValue(reflect.ValueOf(clean), reflect.ValueOf(again), "sub"))
	}
	underFault := func() bool {
		PlantNatFault = true
		defer func() { PlantNatFault = false }()
		return sameValue(reflect.ValueOf(clean), reflect.ValueOf(read()), "sub") != ""
	}
	if !underFault() {
		t.Fatal("sub under PlantNatFault reads as the clean sub: the key does not hold the faults, or the fault changes nothing")
	}
	// a failure stored, and read back with its message
	k, _ := instanceCacheKey(tg, "nat", "no-such-instance", "", "")
	fail := func(*depRec) (*Func, *Legality, error) { return nil, nil, errors.New("the instance is not decided") }
	if _, _, err := cachedBuild(k, true, nil, fail); err == nil {
		t.Fatal("a failing build answered no failure")
	}
	if _, _, err := cachedBuild(k, true, nil, func(*depRec) (*Func, *Legality, error) {
		t.Fatal("a stored failure was built again")
		return nil, nil, nil
	}); err == nil ||
		err.Error() != "the instance is not decided" {
		t.Errorf("a stored failure read back as %v", err)
	}
	PlantCacheKeyNoPlants = true
	defer func() { PlantCacheKeyNoPlants = false }()
	clean = read() // stored under the key without faults
	if underFault() {
		t.Error("with the faults out of the key, sub under its fault should read the clean instance, so the test can fail")
	}
}

// A STORED INSTANCE KNOWS THE FILES IT READ (instcache.go's cacheEntry): a build that reads a module through the library path
// records it with its hash, so after the module is edited the entry is a miss and the build runs again; a module that was absent
// and appears is a miss too. THE PLANTED FAULT reads an entry whatever became of its files.
func TestAStoredInstanceKnowsTheFilesItRead(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	was := NoCache
	NoCache = false
	defer func() { NoCache = was }()
	lib := t.TempDir()
	mod := filepath.Join(lib, "m.oro")
	write := func(text string) {
		if err := os.WriteFile(mod, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pub fn one() { 1 }\n")
	builds := 0
	build := func(rec *depRec) (*Func, *Legality, error) {
		builds++
		forms, _, err := rec.searchPath([]string{lib})("m")
		if err != nil {
			return nil, nil, err
		}
		return &Func{Name: fmt.Sprint(len(forms), builds), Body: &Region{}}, nil, nil
	}
	key := "deps" + strings.Repeat("0", 60)
	first, _, _ := cachedBuild(key, true, []string{lib}, build)
	if again, _, _ := cachedBuild(key, true, []string{lib}, build); builds != 1 || again.Name != first.Name {
		t.Fatalf("an unchanged module should be read from the store: %d builds", builds)
	}
	write("pub fn one() { 1 }\npub fn two() { 2 }\n")
	if _, _, _ = cachedBuild(key, true, []string{lib}, build); builds != 2 {
		t.Errorf("an edited module should make the entry a miss: %d builds", builds)
	}
	// a module absent on one search path and found on a longer one: the eval gate's hole, "the target defines no eq.of-map"
	empty := t.TempDir()
	key2 := "path" + strings.Repeat("0", 60)
	absent := func(rec *depRec) (*Func, *Legality, error) {
		builds++
		if _, found, _ := rec.searchPath([]string{empty})("m"); !found {
			return nil, nil, fmt.Errorf("the target defines no m")
		}
		return &Func{Name: "m", Body: &Region{}}, nil, nil
	}
	before := builds
	if _, _, err := cachedBuild(key2, true, []string{empty}, absent); err == nil {
		t.Fatal("a module on no path was found")
	}
	if _, _, err := cachedBuild(key2, true, []string{empty, lib}, build); err != nil || builds != before+2 {
		t.Errorf("a stored failure to find a module read where a longer path finds it: %v, %d builds", err, builds-before)
	}
	PlantDepsUnchecked = true
	defer func() { PlantDepsUnchecked = false }()
	write("pub fn one() { 1 }\n")
	n := builds
	if _, _, _ = cachedBuild(key, true, []string{lib}, build); builds != n {
		t.Errorf("with the files unchecked the stale entry should be read, so the test can fail: %d builds", builds-n)
	}
}

// A VARIABLE THAT SAYS WHERE A FILE IS WRITTEN IS NOT OF THE KEY, and any other is, one nothing has declared among them: with a test's fresh directory in the key no compile read what the one before it
// built (slowtests-2026-12-22).
func TestTheKeyHoldsWhatChangesAnInstance(t *testing.T) {
	was := NoCache
	NoCache = false
	defer func() { NoCache = was }()
	tg, err := emit.LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	key := func() string {
		k, ok := instanceCacheKey(tg, "nat", "sub", "", "")
		if !ok {
			t.Fatal("the store cannot key an instance here")
		}
		return k
	}
	for _, c := range []struct {
		name string
		same bool
	}{{"ORO_IRA_DIR", true}, {"ORO_IRB_DIR", true}, {"ORO_IRC_DIR", true}, {"ORO_STATIC_FUEL", false}, {"ORO_STAGE_ONLY", false}, {"ORO_ADDED_TOMORROW", false}} {
		t.Setenv(c.name, "one")
		one := key()
		t.Setenv(c.name, "two")
		if same := one == key(); same != c.same {
			t.Errorf("two values of %s give one key: %v, want %v", c.name, same, c.same)
		}
	}
}
