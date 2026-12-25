package emit

import "testing"

// A WRITTEN DECLARATION CHANGES THE DIGEST, A FRESH ONE DOES NOT (loaddigest.go): the digest is kept between writes and dropped
// by a write to a name the load held, since it is the target restricted to its load's domain. It keys the instances stored on
// disk (ir/instcache.go), so a kept digest a write should have dropped would read an instance built against the old
// declaration. THE PLANTED FAULT keeps the first answer whatever is written.
func TestAWrittenDeclarationChangesTheDigest(t *testing.T) {
	tg, err := LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	d0 := tg.LoadedDigest()
	var name string
	for n := range tg.Prims.All() {
		name = n
		break
	}
	tg.SetPrim("fresh#digest", Prim{})
	if d := tg.LoadedDigest(); d != d0 {
		t.Errorf("a fresh name changed the digest")
	}
	p := tg.Prims.At(name)
	p.Pure = !p.Pure
	tg.SetPrim(name, p)
	d1 := tg.LoadedDigest()
	if d1 == d0 {
		t.Errorf("overwriting the loaded declaration %s left the digest as it was", name)
	}
	if d1 != tg.loadedDigest() {
		t.Errorf("the kept digest is not the digest computed afresh")
	}
	// each field's digest is the load's where the copy left it, and its own where it wrote it: the same as the target printed whole
	afresh := func(tg *Target) string {
		of := tg.load
		tg.load = nil
		defer func() { tg.load = of }()
		return tg.loadedDigest()
	}
	written := func(write func(tg *Target)) *Target {
		tg, err := LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		write(tg)
		return tg
	}
	writes := map[string]func(tg *Target){
		"nothing":          func(tg *Target) {},
		"a set":            func(tg *Target) { tg.Types["new#set"] = tg.Types["int"] },
		"a deleted name":   func(tg *Target) { tg.DeletePrim(name) },
		"a member":         func(tg *Target) { clear(tg.Members) },
		"a name of a list": func(tg *Target) { tg.Names = append([]string{"other"}, tg.Names[1:]...) },
		"a name added":     func(tg *Target) { tg.Names = append(tg.Names, "other") },
	}
	same := map[string]bool{"nothing": true, "a set": true, "a name added": true}
	for what, w := range writes {
		tg := written(w)
		if d := tg.LoadedDigest(); d != afresh(tg) || (d == d0) != same[what] {
			t.Errorf("%s written: the digest is the load's %v, want %v, or is not that of the whole printed", what, d == d0, same[what])
		}
	}
	PlantDigestOfTheLoad = true
	if tg := written(writes["a member"]); tg.LoadedDigest() == afresh(tg) {
		t.Errorf("with each field's digest the load's, a field written should be missed, so the test can fail")
	}
	PlantDigestOfTheLoad = false
	PlantDigestNotDropped = true
	defer func() { PlantDigestNotDropped = false }()
	tg2, err := LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	e0 := tg2.LoadedDigest()
	q := tg2.Prims.At(name)
	q.Pure = !q.Pure
	tg2.SetPrim(name, q)
	if tg2.LoadedDigest() != e0 {
		t.Errorf("with the planted fault the digest should not be dropped, so the test can fail")
	}
}
