// Package library is where the compiler's own library lies: `lib/` and `targets/`, carried in the program and written out once, by what they hold, in the user's cache (ADR 0259). They are read as files, since a refusal names a file and a line of it, and the host's compiler is given one by its path.
package library

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	oroboros "github.com/hamzamez/Oroboros"
)

// kept is how long a library no compiler has read stays in the cache: an older compiler's, written again if it is run.
const kept = 30 * 24 * time.Hour

// Root is the folder that holds the compiler's `lib/` and `targets/`.
func Root() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("the library has no folder to be written to: %w", err)
	}
	return At(filepath.Join(cache, "oroboros", "library"), oroboros.Library)
}

// At is the folder under dir that holds files, made where it is not there.
func At(dir string, files fs.FS) (string, error) {
	name, err := digest(files)
	if err != nil {
		return "", err
	}
	root := filepath.Join(dir, name)
	if st, err := os.Stat(root); err == nil && st.IsDir() {
		if time.Since(st.ModTime()) > 24*time.Hour { // read still: its age is since it was last, to the day
			now := time.Now()
			_ = os.Chtimes(root, now, now)
		}
		return root, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	prune(dir)
	// WHOLE OR NOT AT ALL: written beside and then named, so that no compiler reads a part of it, another having begun or one having been stopped
	part, err := os.MkdirTemp(dir, "part-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(part)
	made := filepath.Join(part, "library")
	if err := write(made, files); err != nil {
		return "", err
	}
	if err := os.Rename(made, root); err != nil {
		if st, serr := os.Stat(root); serr == nil && st.IsDir() { // another compiler wrote it meanwhile, the same by its name
			return root, nil
		}
		return "", err
	}
	return root, nil
}

// digest is the name of what files hold: every path and every byte.
func digest(files fs.FS) (string, error) {
	h := sha256.New()
	n := 0
	err := fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(files, p)
		if err != nil {
			return err
		}
		n++
		fmt.Fprintf(h, "%s\x00%d\x00", p, len(b))
		h.Write(b)
		return nil
	})
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", errors.New("this compiler was built to read a tree's library (-tags tree) and carries none: say where it lies, -root=DIR")
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// write is files under dir, each read-only: an edit of one would be an edit of the compiler that nothing says.
func write(dir string, files fs.FS) error {
	return fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		to := filepath.Join(dir, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		b, err := fs.ReadFile(files, p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, b, 0o444)
	})
}

// prune takes out what no compiler has read for a month. It only ever looks at folders this package named.
func prune(dir string) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		if info, err := e.Info(); err == nil && e.IsDir() && named(e.Name()) && time.Since(info.ModTime()) > kept {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

// named says a folder's name is one At gives, or a part it left when it was stopped.
func named(s string) bool {
	if len(s) > 5 && s[:5] == "part-" {
		return true
	}
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 8
}
