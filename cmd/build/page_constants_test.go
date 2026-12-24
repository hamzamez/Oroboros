package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A CONSTANT IS ITS VALUE. A number an interface has by name, WebGL's 856 and the rest, is declared pure in the set of one number, so a program may be decided by it: Chrome says each is that number. An interface or a constant this Chrome has not is said by
// name, and a number changed is found.
func TestTheBrowsersConstantsAreTheirValues(t *testing.T) {
	t.Parallel()
	one := regexp.MustCompile(`pub fn [^ ]+\(\) \((-?\w+)\.\.(-?\w+)\) pure \{ host expr "(\w+\.\w+)" \}`)
	files, _ := filepath.Glob("../../targets/browser/*.oro")
	var ask strings.Builder
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range one.FindAllStringSubmatch(string(b), -1) {
			if m[1] != m[2] {
				t.Errorf("%s is of %s..%s, and a constant is one number", m[3], m[1], m[2])
			}
			fmt.Fprintf(&ask, "[%q, %s], ", m[3], m[1])
			n++
		}
	}
	if n < 1000 {
		t.Fatalf("%d constants found: the way they are written has changed", n)
	}
	look := `const wrong = [], none = new Set;
for (const [name, value] of [` + ask.String() + `["Node.TEXT_NODE", 4]]) {
	const [of, member] = name.split("."), has = globalThis[of];
	if (!has) none.add(of); else if (has[member] !== value) wrong.push(name + " is " + has[member]);
}
document.body.append("wrong: " + wrong.join() + "; not here: " + [...none].join());`
	page := inChrome(t, "disc", look, nil)
	t.Log(n, page[strings.LastIndex(page, "wrong: "):])
	has(t, page, "wrong: SVGMarkerElement.SVG_MARKER_ORIENT_AUTO_START_REVERSE is undefined,Node.TEXT_NODE is 3; not here: </body>") // the standard has the first and Chrome has not
}
