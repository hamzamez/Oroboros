package emit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A FILE THAT IS NO FRAGMENT IS NOT OPENED AGAIN while its size and its time stand, and one that becomes a fragment is seen.
func TestAFileThatIsNoFragmentIsNotOpened(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	t.Setenv("ORO_NOCACHE", "")
	const fragment = "provides go m {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\n"
	ask := func() string {
		dir := t.TempDir()
		at := func(i int) string { return filepath.Join(dir, fmt.Sprintf("a%02d.oro", i)) }
		when := time.Now().Add(-time.Hour)
		write := func(i int, s string, when time.Time) {
			if err := os.WriteFile(at(i), []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(at(i), when, when); err != nil {
				t.Fatal(err)
			}
		}
		seen := func() string {
			partIndexes.Clear() // another process
			fragmentTexts.Clear()
			var out []string
			if err := fragmentsIn(nil, dir, func(p, text string, err error) error {
				if err != nil || text != fragment {
					t.Errorf("%s: %q, %v", p, text, err)
				}
				out = append(out, strings.TrimSuffix(filepath.Base(p), ".oro"))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			return strings.Join(out, " ")
		}
		for i := range indexedFrom {
			write(i, strings.Repeat(" ", len(fragment)), when)
		}
		write(3, fragment, when)
		said := seen() + "; " + seen()
		write(5, fragment, when) // nothing tells this
		said += "; " + seen()
		write(7, fragment, when.Add(time.Minute))
		return said + "; " + seen()
	}
	if got := ask(); got != "a03; a03; a03; a03 a07" {
		t.Errorf("the fragments of a folder, again, with one written that nothing tells, and with one that its time tells: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantFragmentsAsked = true
	defer func() { PlantFragmentsAsked = false }()
	if got := ask(); got != "a03; a03; a03 a05; a03 a05 a07" {
		t.Errorf("PlantFragmentsAsked: %q, so the test cannot fail", got)
	}
}
