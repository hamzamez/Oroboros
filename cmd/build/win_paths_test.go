package build

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
)

// PATHS TAKEN APART BY SHLWAPI (examples/win/paths.oro) ARE GO'S: Clean, Dir, Base, Ext and Rel say the same, but that Windows writes a way down with .\ before it.
func TestPathsTakenApartAreGos(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	steps := []string{"a", "b", "x y", ".", "..", "naïve"}
	files := []string{"f.txt", "g.tar.gz", "none", ".git", "ü.é"}
	for _, target := range []string{"windows", "windows32"} {
		paths := guiRun(t, "paths", target)
		base := `C:\a\b\x y`
		args, want := []string{base}, ""
		for k := 0; k < 60; k++ {
			p := `C:`
			if k%10 == 9 {
				p = `D:`
			}
			for n := r.Intn(7); n > 0; n-- {
				p += `\` + steps[r.Intn(len(steps))]
			}
			p += `\` + files[r.Intn(len(files))]
			args = append(args, p)
			clean := filepath.Clean(p)
			way, err := filepath.Rel(base, clean)
			switch {
			case err != nil:
				way = "no way"
			case !strings.HasPrefix(way, `..\`):
				way = `.\` + way
			}
			name, ext := filepath.Base(clean), filepath.Ext(clean)
			want += clean + " | " + filepath.Dir(clean) + " | " + strings.TrimSuffix(name, ext) + " | " + ext + " | " + way + "\n"
		}
		if got := paths(".", args...); got != want {
			g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
			for i := range w {
				if i >= len(g) || g[i] != w[i] {
					t.Fatalf("%s: %s\n%s\nwant\n%s", target, args[i+1], strings.Join(g[i:min(i+1, len(g))], ""), w[i])
				}
			}
			t.Errorf("%s: %d lines, want %d", target, len(g), len(w))
		}
	}
}
