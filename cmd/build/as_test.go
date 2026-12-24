package build

import (
	"strings"
	"testing"
)

// browser.as ASKS WHAT A VALUE IS, of the interfaces the page has by name: one it has not, being served over plain http or, as here, being no page, has no value, and is no ReferenceError; a dictionary and an enumeration are refused.
func TestAValueIsAskedWhatItIs(t *testing.T) {
	t.Parallel()
	const head = "use browser\nuse browser/AbortController\nuse js/console\n"
	got, err := runOn(t, head+`fn said(v ∈ browser.Value) () {
    case `+"`browser.as`"+`(browser.AbortController)(v) { 'some(c) -> console.log("a controller"); 'none -> console.log("no controller") }
    case `+"`browser.as`"+`(browser.EventTarget)(v) { 'some(c) -> console.log("a target"); 'none -> console.log("no target") }
    case `+"`browser.as`"+`(browser.HTMLElement)(v) { 'some(c) -> console.log("an element"); 'none -> console.log("no element") }
}
export fn main() () {
    c = AbortController.new()
    said(c)
    said(AbortController.signal(c))
}
`, "browser")
	if want := "a controller no target no element no controller a target no element"; err != nil || strings.Join(strings.Fields(got), " ") != want {
		t.Errorf("%q, want %q: %v", got, want, err)
	}
	for _, s := range []string{"ScrollToOptions", "ScrollBehavior", "ANGLE_instanced_arrays"} {
		if _, err := runOn(t, head+"fn f(v ∈ browser.Value) () { ignore(`browser.as`(browser."+s+")(v)) }\nexport fn main() () { f(AbortController.new()) }\n", "browser"); err == nil || !strings.Contains(err.Error(), "is not a subset of browser.Interface") {
			t.Errorf("as of %s: want refused, got %v", s, err)
		}
	}
}
