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
