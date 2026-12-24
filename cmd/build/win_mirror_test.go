package build

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A DIRECTORY MIRRORED (examples/win/mirror.oro) is the first by Go's library: the same names, bytes, attributes and times of making and of writing, a directory's too. A name of no ASCII, an empty file, an empty directory, a file that is hidden and one that may only be read are among them.
func TestADirectoryIsMirroredWithItsTimes(t *testing.T) {
	from := filepath.Join(t.TempDir(), "from")
	files := map[string]int{"one.txt": 1, "a/none": 0, "a/b/c/last.bin": 200_000, "été 夏/冬.txt": 12, "hidden": 5, "kept": 9}
	for name, size := range files {
		p := filepath.Join(from, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, size)
		for i := range b {
			b[i] = byte(i * i >> 3)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(from, "vide"), 0o755); err != nil {
		t.Fatal(err)
	}
	dirs := []string{}
	k := 0
	stamp := func(p string) {
		k++
		w, err := syscall.UTF16PtrFromString(p)
		if err != nil {
			t.Fatal(err)
		}
		h, err := syscall.CreateFile(w, syscall.FILE_WRITE_ATTRIBUTES, 7, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.CloseHandle(h)
		made := syscall.NsecToFiletime(time.Date(1997, 1, 1+k, 2, 3, 4, 500, time.UTC).UnixNano())
		wrote := syscall.NsecToFiletime(time.Date(2009, 2, 1+k, 5, 6, 7, 800, time.UTC).UnixNano())
		if err := syscall.SetFileTime(h, &made, &wrote, &wrote); err != nil {
			t.Fatal(err)
		}
	}
	err := filepath.WalkDir(from, func(p string, e fs.DirEntry, err error) error {
		if err == nil && e.IsDir() {
			dirs = append(dirs, p)
		} else if err == nil {
			stamp(p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		stamp(dirs[i])
	}
	for name, a := range map[string]uint32{"hidden": syscall.FILE_ATTRIBUTE_HIDDEN, "kept": syscall.FILE_ATTRIBUTE_READONLY} {
		w, _ := syscall.UTF16PtrFromString(filepath.Join(from, name))
		if err := syscall.SetFileAttributes(w, a); err != nil {
			t.Fatal(err)
		}
		defer syscall.SetFileAttributes(w, syscall.FILE_ATTRIBUTE_NORMAL)
	}
	type entry struct {
		attributes  uint32
		made, wrote int64
		bytes       string
	}
	read := func(root string) map[string]entry {
		m := map[string]entry{}
		err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			i, err := e.Info()
			if err != nil {
				return err
			}
			at, _ := filepath.Rel(root, p)
			d := i.Sys().(*syscall.Win32FileAttributeData)
			x := entry{d.FileAttributes, d.CreationTime.Nanoseconds(), d.LastWriteTime.Nanoseconds(), ""}
			if !e.IsDir() {
				b, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				x.bytes = string(b)
			}
			m[at] = x
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	want := read(from)
	if len(want) != 12 {
		t.Fatal(len(want), "files and directories, and 12 were made")
	}
	for _, target := range []string{"windows", "windows32"} {
		to := filepath.Join(t.TempDir(), "to")
		b, err := exec.Command(sysExe(t, "mirror", target), from, to).CombinedOutput()
		if err != nil || string(b) != "6 files, 200027 bytes, 0 not the same\n" {
			t.Fatalf("%s: %v %q", target, err, b)
		}
		got := read(to)
		w, _ := syscall.UTF16PtrFromString(filepath.Join(to, "kept"))
		syscall.SetFileAttributes(w, syscall.FILE_ATTRIBUTE_NORMAL) // or the test's folder is not removed
		for p, x := range want {
			if y, ok := got[p]; !ok || x != y {
				x.bytes, y.bytes = "", ""
				t.Errorf("%s: %s: %v %v, and it is %v", target, p, ok, y, x)
			}
		}
		if len(got) != len(want) {
			t.Errorf("%s: %d are there, and %d were", target, len(got), len(want))
		}
	}
}
