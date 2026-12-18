package emit

import (
	"sync"
	"sync/atomic"
)

// A TARGET'S VERSION (analysismemofix-2026-11-28). A memo of a function of the
// target needs a key under which equal keys mean an equal target. The target is
// a mutable store, so the key is the store's state: each write of a declaration
// takes the next number of one process-wide counter, as the load's seal does. A
// number is given once, so two equal versions are one target with no write
// between, whatever the collector does with addresses, and a write that keeps
// the number of declarations is seen as any other.
//
// The premise is that every write goes through SetPrim or DeletePrim, checked on
// the source (TestEveryWriteOfADeclarationTakesAVersion), and that nothing else
// the target holds changes at one version, checked by value on a corpus (cmd/build's
// TestAVersionIsOneValueOfItsTargetWhichIsFreed).

var versions atomic.Int64

func (tg *Target) newVersion() { tg.version = versions.Add(1) }

// Version is the number the target's last write left.
func (tg *Target) Version() int64 { return tg.version }

// PlantPrimNoVersion writes a declaration without taking a version
// (cmd/build's TestAVersionIsOneValueOfItsTargetWhichIsFreed).
var PlantPrimNoVersion bool

// SetPrim declares n as p.
func (tg *Target) SetPrim(n string, p Prim) {
	tg.Prims.set(n, p)
	tg.dropDigest(n)
	if !PlantPrimNoVersion {
		tg.newVersion()
	}
}

// DeletePrim undeclares n.
func (tg *Target) DeletePrim(n string) {
	tg.Prims.del(n)
	tg.dropDigest(n)
	if !PlantPrimNoVersion {
		tg.newVersion()
	}
}

// Cache is the table of what the compiler has computed of this load: each user
// keys it by a type of its own. It lives on the target, so it dies with the
// target and belongs to no other. A global map keyed by the target kept every
// load of a process reachable, and one keyed by the target's printed address
// could answer for a later target at that address (targetleak-2026-11-28).
func (tg *Target) Cache() *sync.Map { return &tg.cache }

// freezePrims folds the declarations into one shared map, the same value (overlay.go): a memoized load, from now on each compile's.
func (tg *Target) freezePrims() { tg.Prims = tg.Prims.frozen() }

// forkPrims gives tg a fresh layer over from's frozen declarations, the same value: a compile's own (loadmemo.go's copied).
func (tg *Target) forkPrims(from *Target) { tg.Prims = from.Prims.fork() }
