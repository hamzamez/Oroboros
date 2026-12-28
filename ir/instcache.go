package ir

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/presburger"
)

// A TARGET'S INSTANCE STORED ONCE A MACHINE (instancecache-research.md; hamza, 2026-12-09: "I agree to the recommendations",
// "go ahead with the disk cache. follow the algebra where it leads"). An instance is a function of its key: the compiler's own
// code (the hash of its executable), the target as loaded, the instance's kind, name and static arguments, the planted faults
// on, every ORO_* variable, and the switches an instance's build reads. So it is stored under that key and read back by any
// later compile on the machine, the in-process memo given a longer life. Removing the directory is always safe; ORO_NOCACHE=1
// turns it off.

// NoCache turns the store off: ORO_NOCACHE, or a test that counts or times builds.
var NoCache = os.Getenv("ORO_NOCACHE") != ""

// CacheExtra is the evaluator's switches an instance's staging reads (its static loops' fuel, the factoring): set by eval,
// since ir cannot import it.
var CacheExtra func() string

// CacheStats counts the store's answers in this process.
var CacheStats struct{ Hits, Misses, Stores, Rejected tally.N }

// PlantCacheKeyNoPlants keys an instance without the planted faults on: a build under a fault reads the one built without it
// (TestAStoredInstanceIsKeyedByItsFaults).
var PlantCacheKeyNoPlants bool

var (
	exeOnce sync.Once
	exeSum  string
	trimOne sync.Once
)

// codeIs is the build ID of the command, `cmd/oro`, of the tree this program is built from, written into it by its linker (`-ldflags "-X …/ir.codeIs=ID"`) where whoever builds it has built that: the check, which links each
// package's tests from the tree it built the compiler of. One tree's fifteen programs hold one compiler, and each had kept a store of its own, so a library's function was proven once for each of them (stopped-2026-12-27). It is in the program and not in its
// environment, which a program built from another tree reads as well.
var codeIs string

// exeHash is the compiler's own code: the Go build ID the linker writes near the start of every binary, a hash of what it was
// built from and of what it is, the same for the same code wherever `go test` links it (a fresh temporary directory each run);
// where none is found, the executable's path, size and modification time. "" where it cannot be read. Hashing the 30 MB itself
// was a tenth of a small compile.
func exeHash() string {
	exeOnce.Do(func() {
		if codeIs != "" {
			exeSum = "buildid:" + codeIs // the command's own, whose entries these are
			return
		}
		p, err := os.Executable()
		if err != nil {
			return
		}
		if id := goBuildID(p); id != "" {
			exeSum = "buildid:" + id
			return
		}
		st, err := os.Stat(p)
		if err != nil {
			return
		}
		exeSum = fmt.Sprintf("%s|%d|%d", p, st.Size(), st.ModTime().UnixNano())
	})
	return exeSum
}

// goBuildID is the build ID in the first 64 KB of the file at p, as `go tool buildid` reads it; "" where there is none.
func goBuildID(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	buf := make([]byte, 64<<10)
	n, _ := io.ReadFull(f, buf)
	buf = buf[:n]
	const pre, post = "\xff Go build ID: \"", "\"\n \xff"
	i := bytes.Index(buf, []byte(pre))
	if i < 0 {
		return ""
	}
	j := bytes.Index(buf[i+len(pre):], []byte(post))
	if j < 0 {
		return ""
	}
	return string(buf[i+len(pre) : i+len(pre)+j])
}

// cacheDir is where the instances live, "" where the user's cache directory is unknown.
func cacheDir() string {
	if d := os.Getenv("ORO_CACHE_DIR"); d != "" {
		return d
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "oroboros", "instances")
}

// changesNoInstance are the variables that say where something is written, or how much of a test is run, and so change no instance. Any other is of the key, one added tomorrow among them. A test of this package
// hands the compiler a fresh directory in each of the first three, so with them in the key no compile of its hundreds read what the one before it built: a numeral's theory was derived again in each, ten
// seconds of twelve (slowtests-2026-12-22).
var changesNoInstance = map[string]bool{
	"ORO_IRA_DIR": true, "ORO_IRB_DIR": true, "ORO_IRC_DIR": true, "ORO_IRA": true,
	"ORO_NOCACHE": true, "ORO_CACHE_DIR": true, "ORO_NAT_LOG": true, "ORO_BUILD_LOG": true,
	"ORO_PROPERTY": true, "ORO_SEED": true, "ORO_SEEDS": true, "ORO_FAULTS": true, "ORO_FAULT_FILES": true, "ORO_CHANGED": true,
	"ORO_DRAW": true, "ORO_STATES": true, "ORO_READS": true, "ORO_READS_BY": true,
}

// instanceCacheKey is the key of an instance of kind and name at its static arguments on tg, false where the store cannot
// answer (says is the text it is of, where that is a program's: emit.DigestFor): off, the executable unread, or a target not sealed at a load.
func instanceCacheKey(tg *emit.Target, kind, name, fixed, says string) (string, bool) {
	if NoCache {
		return "", false
	}
	exe, d := exeHash(), tg.DigestFor(says)
	if exe == "" || d == "" {
		return "", false
	}
	var env []string
	for _, kv := range os.Environ() {
		if n, _, _ := strings.Cut(kv, "="); strings.HasPrefix(n, "ORO_") && !changesNoInstance[n] {
			env = append(env, kv)
		}
	}
	sort.Strings(env)
	plants := core.ActivePlants()
	if PlantCacheKeyNoPlants {
		plants = ""
	}
	extra := ""
	if CacheExtra != nil {
		extra = CacheExtra()
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00%s\x00%s\x00%s\x00words=%v rows=%d memo=%d closed=%v\x00%s",
		exe, d, kind, name, fixed, plants, strings.Join(env, "\x01"), WordsOnly, presburger.RowBudget, presburger.MemoBound, ClosedLoopsRun, extra)
	return hex.EncodeToString(h.Sum(nil)), true
}

// cachePath is an entry's file, under a directory of the executable that keyed it: a rebuilt compiler keys everything anew,
// so the old executable's entries are dead at once, and the trim removes them a directory at a time.
func cachePath(key string) string { return filepath.Join(cacheDir(), exeDir(), key[:2], key) }

// exeDir names the running executable's directory of entries.
func exeDir() string {
	h := sha256.Sum256([]byte(exeHash()))
	return hex.EncodeToString(h[:8])
}

// AN ENTRY IS A BUILD'S WHOLE ANSWER: the function or its failure, a storage term's legality (which its build records for the
// program's count, storageLegs), and the files the build read through the target's library path, each with its hash, and each
// place it looked for a module and found none. A build of a realization reads its module from the library (`use eq`), which
// neither the executable nor the target's digest holds; so an entry is read only where every file it read is as it was and
// every module it did not find is still absent, a build system's dependency check (the eval gate found the hole: an entry a
// test stored under another library path answered "the target defines no eq.of-map").
type cacheEntry struct {
	Deps []depRecord
	Fail string
	Func []byte
	Leg  *Legality
}

// depRecord is a module a build looked for, by its path: the file the search path resolved it to and its contents' hash, both
// "" where none was found. It is checked by resolving the path again under the search path of the compile that reads the entry,
// which may differ (a test program's directory is on its own): the same file with the same contents, or still none.
type depRecord struct {
	Mod, File, Sum string
}

// depRec records what a build read; nil records nothing.
type depRec struct{ deps []depRecord }

// PlantDepsUnchecked reads an entry whatever became of the files its build read (TestAStoredInstanceKnowsTheFilesItRead).
var PlantDepsUnchecked bool

func fileSum(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// searchPath is core.SearchPath over dirs, recording each place a module is looked for.
func (r *depRec) searchPath(dirs []string) core.Resolver {
	inner := core.SearchPath(dirs)
	if r == nil {
		return inner
	}
	return func(path string) ([]core.Form, bool, error) {
		file := resolveFile(dirs, path)
		sum := ""
		if file != "" {
			sum = fileSum(file)
		}
		r.deps = append(r.deps, depRecord{path, file, sum})
		return inner(path)
	}
}

// resolveFile is the file a module path resolves to on dirs, as core.SearchPath finds it; "" where none.
func resolveFile(dirs []string, path string) string {
	for _, d := range dirs {
		if core.ExactFile(d, path+".oro") {
			return filepath.Join(d, filepath.FromSlash(path)+".oro")
		}
	}
	return ""
}

// depsHold says every module an entry's build looked for resolves on dirs, the reading compile's search path, as it did then:
// the same file with the same contents, or none.
func depsHold(deps []depRecord, dirs []string) bool {
	if PlantDepsUnchecked {
		return true
	}
	for _, d := range deps {
		file := resolveFile(dirs, d.Mod)
		if file != d.File {
			return false
		}
		if file != "" && fileSum(file) != d.Sum {
			return false
		}
	}
	return true
}

// loadCached reads the entry under key, touching its file; false where there is none, it does not decode, or what its build
// read has changed: each a miss.
func loadCached(key string, dirs []string) (*Func, *Legality, error, bool) {
	trimOne.Do(trimCache)
	p := cachePath(key)
	b, err := os.ReadFile(p)
	if err != nil {
		CacheStats.Misses.Inc()
		return nil, nil, nil, false
	}
	var e cacheEntry
	if gob.NewDecoder(bytes.NewReader(b)).Decode(&e) != nil || !depsHold(e.Deps, dirs) {
		CacheStats.Misses.Inc()
		return nil, nil, nil, false
	}
	var f *Func
	if e.Fail == "" {
		if f, err = DecodeFunc(e.Func); err != nil {
			CacheStats.Misses.Inc()
			return nil, nil, nil, false
		}
	}
	now := time.Now()
	_ = os.Chtimes(p, now, now)
	_ = os.Chtimes(filepath.Join(cacheDir(), exeDir()), now, now)
	CacheStats.Hits.Inc()
	if e.Fail != "" {
		return nil, nil, errors.New(e.Fail), true
	}
	return f, e.Leg, nil, true
}

// cachedBuild is build's answer under key: read where stored and still true of the files it read, else built and stored,
// its failure too.
func cachedBuild(key string, stored bool, dirs []string, build func(*depRec) (*Func, *Legality, error)) (*Func, *Legality, error) {
	if stored {
		if f, leg, err, ok := loadCached(key, dirs); ok {
			return f, leg, err
		}
	}
	rec := &depRec{}
	f, leg, err := build(rec)
	if !stored {
		return f, leg, err
	}
	if f != nil {
		f.Within = nil // whose definition a line is in is in memory only: one read back has none, and one built says no more
	}
	e := cacheEntry{Deps: rec.deps, Leg: leg}
	if err != nil {
		e.Fail = err.Error()
	} else if e.Func, _ = EncodeFunc(f); e.Func == nil {
		return f, leg, err
	}
	var buf bytes.Buffer
	if gob.NewEncoder(&buf).Encode(&e) == nil {
		writeCached(key, buf.Bytes())
	}
	return f, leg, err
}

// writeCached writes b under key through a temporary file and a rename, so no reader sees a part of it.
func writeCached(key string, b []byte) { writeEntry(cachePath(key), b) }

func writeEntry(p string, b []byte) {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "tmp-*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		return
	}
	if err := os.Rename(tmp.Name(), p); err != nil {
		os.Remove(tmp.Name())
		return
	}
	CacheStats.Stores.Inc()
}

// keptExes is how many executables' entries the trim keeps, the most recently used: one check runs 29 (gen, oro-build, the
// compiler step's and the tooling's test binaries), and an executable rebuilt is a new one.
const keptExes = 64

// trimCache removes, at most once an hour, every executable's entries but the keptExes most recently used, and any untouched
// for two days: the store is bounded by what a day's few compilers built (instancecache-research.md §6).
//
// NO COMPILE WAITS FOR IT (trimbeside-2026-12-28): it was done before the first entry was read, and once an hour a program of 0.3 s took 29. It is done beside the compile, and ends with
// the process. The stamp says who does it: for trimAgain it is of the process that began, which stamps it again after each executable's entries, so where that one ended first the next
// carries on, and for an hour it is of nobody once it is done.
func trimCache() {
	dir := cacheDir()
	if dir == "" {
		return
	}
	stamp := filepath.Join(dir, "trimmed")
	if st, err := os.Stat(stamp); err == nil && time.Since(st.ModTime()) < trimEvery {
		return
	}
	mine, nothing := exeDir(), PlantTrimRemovesNothing
	if PlantTrimWaitedFor {
		trimStore(dir, stamp, mine, nothing)
		return
	}
	go trimStore(dir, stamp, mine, nothing)
}

const (
	trimEvery = time.Hour
	trimAgain = time.Minute
)

// trimStore is the trim itself.
func trimStore(dir, stamp, mine string, nothing bool) {
	doing := func() {
		at := time.Now().Add(trimAgain - trimEvery)
		_ = os.Chtimes(stamp, at, at)
	}
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(stamp, nil, 0o644)
	doing()
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type exe struct {
		name string
		at   time.Time
	}
	var exes []exe
	for _, e := range ents {
		if !e.IsDir() || e.Name() == "parts" || e.Name() == "modules" { // emit's indexes, which emit trims
			continue
		}
		if info, err := e.Info(); err == nil {
			exes = append(exes, exe{e.Name(), info.ModTime()})
		}
	}
	sort.Slice(exes, func(a, b int) bool { return exes[a].at.After(exes[b].at) })
	for k, x := range exes {
		if x.name != mine && (k >= keptExes || time.Since(x.at) > 48*time.Hour) && !nothing {
			trimmedTree(filepath.Join(dir, x.name))
			doing()
		}
	}
	now := time.Now()
	_ = os.Chtimes(stamp, now, now)
}

// trimmedTree removes one executable's entries; a test's own waits.
var trimmedTree = func(p string) { removeTree(p, os.RemoveAll) }

// PlantTrimWaitedFor has a compile wait for the trim, as before (TestNoCompileWaitsForTheTrim).
var PlantTrimWaitedFor bool

// PlantTrimRemovesNothing leaves every entry, as the trim did inside the desktop app (TestTheStoresTrimRemovesWhatIsOld).
var PlantTrimRemovesNothing bool

// removeTree removes the directory p and everything in it: by all, and where all fails, file by file and then each directory from
// the deepest. Inside the desktop app, whose %LOCALAPPDATA% is redirected, os.RemoveAll fails on every entry ("openfdat …: too
// many levels of symbolic links") where os.Remove does not, and the trim removed nothing from 2026-12-09 on: 3,044 executables'
// entries, 16 GB (checktrim-2026-12-18).
func removeTree(p string, all func(string) error) {
	if all(p) == nil {
		return
	}
	var dirs []string
	filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			dirs = append(dirs, q)
			return nil
		}
		os.Remove(q)
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		os.Remove(dirs[i])
	}
}
