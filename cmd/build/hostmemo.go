package build

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hamzamez/oroboros/emit"
)

// A HOST BUILD IS A FUNCTION OF WHAT IT READS (checktrim-2026-12-18). The host's toolchain turns the work directory the compiler
// wrote (the emitted program, the runtime, the import definitions, the script) into an artifact: a function of those files, the
// command, the toolchain's own executables and the environment they read. The compiler is not among them: emission is
// byte-identical by default (cmd/check), so from one commit to the next most programs the book runs, the differential builds and
// the tests build are the same text, and `go build`'s link, or clang's and lld's, was most of a block's or a case's second. So the
// artifact is stored under a hash of exactly those inputs, and a build whose inputs were built before is answered from the store.
// A build that fails is not stored; an artifact that is a directory (javac's classes) is not either. ORO_NOCACHE=1 turns it off,
// as the instance store; removing the directory is always safe.

// hostStats counts the store's answers in this process.
var hostStats struct{ Hits, Misses atomic.Int64 }

// PlantHostKeyMainOnly keys a host build on the emitted program alone, not the runtime and definitions beside it: a build whose
// runtime changed answers with the artifact linked against the old one (TestAHostBuildIsKeyedOnWhatItReads).
var PlantHostKeyMainOnly bool

// hostEnv are the variables a host toolchain reads that change its artifact.
// The PATH is not one: the tools it finds are keyed by what they are (hostTools).
var hostEnv = []string{"GOOS", "GOARCH", "GOAMD64", "GOFLAGS", "GOEXPERIMENT", "GOROOT", "GOTOOLCHAIN", "CGO_ENABLED", "CC"}

// hostTools are the executables a build runs: the command's own, and the LLVM tools a windows script finds as the script does
// (emit's buildBat: the release under %LOCALAPPDATA%, else the PATH).
func hostTools(argv0, work string) []string {
	tools := []string{argv0}
	if _, err := os.Stat(filepath.Join(work, "build.bat")); err == nil {
		for _, t := range []string{"clang", "lld-link", "llvm-dlltool"} {
			p := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", t+".exe")
			if _, err := os.Stat(p); err != nil {
				p = t
			}
			tools = append(tools, p)
		}
	}
	return tools
}

// hostKey is the hash of a build's inputs: the command as the target writes it, every file under work by its path and bytes, each
// tool by its path, size and time of writing, and the environment hostEnv names. False where the store is off.
func hostKey(build, work string, tools []string) (string, bool) {
	if os.Getenv("ORO_NOCACHE") != "" {
		return "", false
	}
	h := sha256.New()
	fmt.Fprintf(h, "oro-host-1\x00%s\x00", build)
	var files []string
	err := filepath.WalkDir(work, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return "", false
	}
	sort.Strings(files)
	for _, p := range files {
		rel, _ := filepath.Rel(work, p)
		rel = filepath.ToSlash(rel)
		if PlantHostKeyMainOnly && !strings.HasPrefix(rel, "main.") {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return "", false
		}
		fmt.Fprintf(h, "file %q %d\x00", rel, len(b))
		h.Write(b)
	}
	for _, t := range tools {
		p, err := emit.ToolPath(t)
		if err != nil {
			fmt.Fprintf(h, "tool %q absent\x00", t)
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			return "", false
		}
		fmt.Fprintf(h, "tool %q %d %d\x00", p, st.Size(), st.ModTime().UnixNano())
	}
	for _, v := range hostEnv {
		fmt.Fprintf(h, "env %s=%q\x00", v, os.Getenv(v))
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

// hostDir is the store's directory, "" where the user's cache directory is unknown.
func hostDir() string {
	if d := os.Getenv("ORO_CACHE_DIR"); d != "" {
		return filepath.Join(d, "builds")
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "oroboros", "builds")
}

func hostPath(key string) string { return filepath.Join(hostDir(), key[:2], key) }

// hostRecall writes the artifact stored under key to out, and says whether there was one.
func hostRecall(key, out string) bool {
	if hostDir() == "" {
		return false
	}
	p := hostPath(key)
	b, err := os.ReadFile(p)
	if err != nil {
		hostStats.Misses.Add(1)
		return false
	}
	if err := os.WriteFile(out, b, 0o755); err != nil {
		hostStats.Misses.Add(1)
		return false
	}
	now := time.Now()
	_ = os.Chtimes(p, now, now) // the trim keeps what is read
	hostStats.Hits.Add(1)
	return true
}

// hostStore keeps the artifact at out under key, when it is a file: written beside and renamed, so a reader never sees half.
func hostStore(key, out string) {
	if hostDir() == "" {
		return
	}
	st, err := os.Stat(out)
	if err != nil || !st.Mode().IsRegular() {
		return
	}
	src, err := os.Open(out)
	if err != nil {
		return
	}
	defer src.Close()
	p := hostPath(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "part-")
	if err != nil {
		return
	}
	_, err = io.Copy(tmp, src)
	tmp.Close()
	if err != nil || os.Rename(tmp.Name(), p) != nil {
		os.Remove(tmp.Name())
		return
	}
	if rand.Intn(64) == 0 {
		hostTrim(hostTrimBytes)
	}
}

// hostTrimBytes is how much the store may hold before its least recently read artifacts are removed, down to three quarters: a
// gigabyte, a day's builds filling three on a disk that had six free.
const hostTrimBytes = 1 << 30

// hostTrim removes the least recently read artifacts while the store holds more than most bytes.
func hostTrim(most int64) {
	type entry struct {
		p    string
		size int64
		at   time.Time
	}
	var es []entry
	var total int64
	filepath.WalkDir(hostDir(), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			es = append(es, entry{p, info.Size(), info.ModTime()})
			total += info.Size()
		}
		return nil
	})
	if total <= most {
		return
	}
	sort.Slice(es, func(i, j int) bool { return es[i].at.Before(es[j].at) })
	for _, e := range es {
		if total <= most*3/4 {
			break
		}
		if os.Remove(e.p) == nil {
			total -= e.size
		}
	}
}
