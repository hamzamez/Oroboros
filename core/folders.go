package core

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Folders is what each folder held when ONE LOAD first listed it (modulesonce-2026-12-31). A load's key is of every file under its roots, by path, size and time of writing, and five passes of the load then walked the
// same folders again, for the fragments, the parts, the target's files and the modules: 334 listings of 106 folders to print one line, a fifth of that compile. Within a load the files are fixed (Imports), and
// more: what the key was made of is what the passes should see. It is passed down a load, never held by the package, and a nil one lists each time.
type Folders struct {
	at map[string]listing
}

type listing struct {
	holds []fs.DirEntry
	err   error
}

// NewFolders is one load's, nothing listed yet.
func NewFolders() *Folders { return &Folders{at: map[string]listing{}} }

// PlantFoldersListedEach lists a folder each time it is asked of, as before (TestAWalkOfWhatWasListedIsTheWalk).
var PlantFoldersListedEach bool

// List is ListDir.
func (f *Folders) List(dir string) ([]fs.DirEntry, error) {
	if f == nil || PlantFoldersListedEach {
		FoldersListed.Inc()
		return ListDir(dir)
	}
	k := filepath.Clean(dir)
	l, ok := f.at[k]
	if !ok {
		FoldersListed.Inc()
		l.holds, l.err = ListDir(dir)
		f.at[k] = l
	}
	return l.holds, l.err
}

// Walk is WalkDir, in its order and with its answers to SkipDir and SkipAll (TestAWalkOfWhatWasListedIsTheWalk).
func (f *Folders) Walk(root string, fn fs.WalkDirFunc) error {
	if f == nil || PlantFoldersListedEach {
		return WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.IsDir() {
				FoldersListed.Inc()
			}
			return fn(p, e, err)
		})
	}
	info, err := os.Lstat(root)
	if err != nil {
		err = fn(root, nil, err)
	} else {
		err = f.walk(root, fs.FileInfoToDirEntry(info), fn)
	}
	if err == fs.SkipDir || err == fs.SkipAll {
		return nil
	}
	return err
}

func (f *Folders) walk(p string, e fs.DirEntry, fn fs.WalkDirFunc) error {
	if err := fn(p, e, nil); err != nil || !e.IsDir() {
		if err == fs.SkipDir && e.IsDir() {
			err = nil // this folder's alone
		}
		return err
	}
	in, err := f.List(p)
	if err != nil {
		if err = fn(p, e, err); err != nil {
			if err == fs.SkipDir {
				err = nil
			}
			return err
		}
	}
	for _, x := range in {
		if err := f.walk(filepath.Join(p, x.Name()), x, fn); err != nil {
			if err == fs.SkipDir {
				break
			}
			return err
		}
	}
	return nil
}
