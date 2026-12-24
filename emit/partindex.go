package emit

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// WHICH FILE HAS WHICH MODULE IS KEPT ONCE A MACHINE (declpart-2026-12-24). A program names four modules of Win32, and to know that the other 385 files hold none of them each was opened and read. A file's modules are a function of its text, and its text of its size and its time of writing, as everywhere here
// (fragmentText, loadKey): they are written down beside the stored instances, and the files are only listed.

// partIndex is the modules of each file of some folders, as it was last read.
type partIndex struct {
	file string // "" where nothing is stored
	at   map[fileAt]string
	seen map[fileAt]string // this load's
	new  bool
}

// partIndexes are those read by this process, by their files.
var partIndexes sync.Map

// PlantIndexOldTime reads the modules a file had whatever became of it since (TestTheIndexOfModulesIsOfTheFilesAsTheyAre).
var PlantIndexOldTime bool

func indexOf(dirs []string) *partIndex {
	ix := &partIndex{at: map[fileAt]string{}, seen: map[fileAt]string{}}
	root := storeDir()
	if root == "" {
		return ix
	}
	h := sha256.New()
	for _, d := range dirs {
		if a, err := filepath.Abs(d); err == nil && d != "" {
			fmt.Fprintf(h, "%s\x00", a)
		}
	}
	ix.file = filepath.Join(root, "modules", fmt.Sprintf("%x", h.Sum(nil)[:12]))
	if m, ok := partIndexes.Load(ix.file); ok {
		ix.at = m.(map[fileAt]string)
		return ix
	}
	b, _ := os.ReadFile(ix.file)
	for l := range bytes.Lines(b) {
		f := strings.Split(strings.TrimSuffix(string(l), "\n"), "\t")
		if len(f) != 4 {
			continue
		}
		size, _ := strconv.ParseInt(f[1], 10, 64)
		when, _ := strconv.ParseInt(f[2], 10, 64)
		ix.at[fileAt{f[0], size, when}] = f[3]
	}
	return ix
}

// storeDir is where what a compile finds of its own files is kept, "" where the store is off.
func storeDir() string {
	if os.Getenv("ORO_NOCACHE") != "" {
		return ""
	}
	if d := os.Getenv("ORO_CACHE_DIR"); d != "" {
		return d
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "oroboros", "instances")
}

// modules are the modules of the file p where it is a file of modules alone; else none, and its text where it was read.
func (ix *partIndex) modules(p string, e fs.DirEntry) (ms []string, text string) {
	k := fileAt{path: p}
	if i, err := e.Info(); err == nil && !PlantIndexOldTime {
		k.size, k.when = i.Size(), i.ModTime().UnixNano()
	}
	m, ok := ix.at[k]
	if !ok {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, ""
		}
		text = string(b)
		if ms, only := modulesAlone(text); only {
			m = strings.Join(ms, " ")
		}
		ix.new = true
	}
	ix.seen[k] = m
	return strings.Fields(m), text
}

// save writes down what this load found, where it found something new.
func (ix *partIndex) save() {
	if !ix.new {
		return
	}
	for k, m := range ix.at { // another target's of the same folders
		if _, ok := ix.seen[k]; !ok {
			if i, err := os.Stat(k.path); err == nil && i.Size() == k.size && i.ModTime().UnixNano() == k.when {
				ix.seen[k] = m
			}
		}
	}
	if ix.file == "" {
		return
	}
	partIndexes.Store(ix.file, ix.seen)
	var b strings.Builder
	for k, m := range ix.seen {
		fmt.Fprintf(&b, "%s\t%d\t%d\t%s\n", k.path, k.size, k.when, m)
	}
	if os.MkdirAll(filepath.Dir(ix.file), 0o755) != nil {
		return
	}
	t, err := os.CreateTemp(filepath.Dir(ix.file), "new")
	if err != nil {
		return
	}
	t.WriteString(b.String())
	if t.Close() != nil || os.Rename(t.Name(), ix.file) != nil {
		os.Remove(t.Name())
	}
}
