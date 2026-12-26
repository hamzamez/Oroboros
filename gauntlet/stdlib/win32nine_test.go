package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

// THE NINTH STAGE (winnine-2026-12-26): what a handle is where the call failed has been read by a person.

var (
	handleAnswered = regexp.MustCompile(`^    (?:pub )?fn [^{]*[( ]r ∈ (Option\()?((?:[a-z_0-9]+\.)?[A-Za-z_0-9]+)\)?\)[^{]*\{ host expr call ([A-Za-z_0-9]+)[^{}]* lib "[^"]*"( niche (?:NULL|-1))? \}$`)
	nicheRow       = "niche"
)

// unread are the drafted declarations that answer an Option of a handle by a value nobody has a row for: `mod.Function`, once each, and how many answer one.
func unread(text func(mod, was string) string, rows map[string]string) (bad []string, seen int, err error) {
	files, err := filepath.Glob(filepath.Join(root, "targets", "win32", "*.oro"))
	if err != nil {
		return nil, 0, err
	}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, 0, err
		}
		mod := strings.TrimSuffix(filepath.Base(p), ".oro")
		_, drafts, ok := strings.Cut(text(mod, string(b)), "// ---- drafted off the SDK's header")
		if !ok {
			continue
		}
		for _, l := range strings.Split(drafts, "\n") {
			m := handleAnswered.FindStringSubmatch(l)
			if m == nil || m[4] == "" || strings.HasSuffix(m[2], "HostText") || strings.HasSuffix(m[2], "HostWide") { // a text's own evidence is that it is read
				continue
			}
			seen++
			if full := mod + "." + m[3]; rows[full] != strings.TrimPrefix(m[4], " niche ") {
				bad = append(bad, full)
			}
		}
	}
	return bad, seen, nil
}

// lastRound are nine that said `niche NULL` until 2026-12-26 and answer -1: a failure was a handle (docs/wrong-answers.md).
var lastRound = []string{"clfsw32.CreateLogFile", "fileapi.CreateFile2", "fileapi.CreateFile3", "fileapifromapp.CreateFile2FromAppW", "fileapifromapp.CreateFileFromAppW",
	"ktmw32.CreateTransactionManager", "ktmw32.OpenTransactionManager", "mscat.CryptCATOpen", "namedpipeapi.CreateNamedPipeW"}

func TestAHandlesFailureIsReadByAPerson(t *testing.T) {
	t.Parallel()
	claims, err := winhdr.ReadClaims(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]string{}
	for _, c := range claims {
		if c.Says == nicheRow {
			rows[c.Name] = c.Arg
		}
	}
	same := func(_, s string) string { return s }
	bad, seen, err := unread(same, rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(bad) > 0 {
		t.Errorf("%d drafted functions answer a handle, and no row says what it is where they fail: %s", len(bad), strings.Join(bad, ", "))
	}
	if seen < 450 {
		t.Errorf("%d drafted functions answer a handle that may be none, and there were 450 and more", seen)
	}
	// planted: each of the nine told as it was
	for _, full := range lastRound {
		if rows[full] != "-1" {
			t.Errorf("%s: its row says %q", full, rows[full])
			continue
		}
		mod, fn, _ := strings.Cut(full, ".")
		was, _, err := unread(func(m, s string) string {
			if m != mod {
				return ""
			}
			ls := strings.Split(s, "\n")
			for i, l := range ls {
				if strings.Contains(l, "host expr call "+fn) {
					ls[i] = strings.Replace(l, " niche -1 }", " niche NULL }", 1)
				}
			}
			return strings.Join(ls, "\n")
		}, rows)
		if err != nil || len(was) == 0 || was[0] != full {
			t.Errorf("planted, %s with NULL for its failure is not found: %v %v", full, was, err)
		}
	}
	// and with its row taken away it is no declaration
	drafts := drafted(t, func(*winhdr.Row) {}, func(c winhdr.Claim) bool {
		for _, full := range lastRound {
			if c.Name == full && c.Says == nicheRow {
				return false
			}
		}
		return true
	})
	for _, full := range lastRound {
		mod, fn, _ := strings.Cut(full, ".")
		if got := drafts(mod, fn); !strings.Contains(got, "nobody says what it answers where it fails") {
			t.Errorf("with no row, %s is %q", full, got)
		}
	}
}
