package build

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// zones (examples/os/zones.oro) WALKS A PLACE'S OFFSETS: files of Go's own time zone database, against Go's Zone asked at every half hour, the instants where its answer changes found
// without ZoneBounds. A summer over a new year is one piece, where Go ends one. A place of one offset has one line; a file that is no zone and a year that is none each say so.
func TestZonesWalksAPlacesOffsets(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "zones.exe")
	if err := run("../../targets", "../../examples/os/zones.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(filepath.Join(runtime.GOROOT(), "lib", "time", "zoneinfo.zip"))
	if err != nil {
		t.Skip("no zoneinfo.zip beside this Go: ", err)
	}
	defer z.Close()
	ask := func(args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	for _, place := range []string{"Europe/Paris", "Asia/Tokyo", "Australia/Lord_Howe"} {
		f, err := z.Open(place)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "zone"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		loc, err := time.LoadLocationFromTZData(place, b)
		if err != nil {
			t.Fatal(err)
		}
		from, to := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
		say := func(t time.Time) string {
			s := t.In(loc).Format("MST -07:00:00")
			if t.In(loc).IsDST() {
				s += " dst"
			}
			return s
		}
		want, last := []string{say(from)}, say(from)
		for h := from; h.Before(to); h = h.Add(30 * time.Minute) {
			if s := say(h); s != last {
				want, last = append(want, h.Format("2006-01-02 15:04:05")+" "+s), s
			}
		}
		out, said, code := ask("zone", "2020", "2022")
		got := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if len(got) > 0 && len(got[0]) > 20 {
			got[0] = got[0][20:] // the first piece begins before FROM: when, the half hours here do not say
		}
		if fmt.Sprint(got) != fmt.Sprint(want) || said != "" || code != 0 {
			t.Errorf("%s: %d %q\n%s\nwant\n%s", place, code, said, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "text"), []byte("no zone"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		says string
		args []string
	}{
		{"text: malformed time zone information", []string{"text", "2000", "2001"}}, {"not a year: soon", []string{"zone", "soon", "2001"}},
		{"not a year: 0", []string{"zone", "2000", "0"}}, {"the file: open none", []string{"none", "2000", "2001"}}, {"usage:", []string{"zone"}},
	} {
		if out, said, code := ask(c.args...); out != "" || code != 2 || !strings.Contains(said, c.says) {
			t.Errorf("%v: %d %q %q, want %q", c.args, code, out, said, c.says)
		}
	}
}
