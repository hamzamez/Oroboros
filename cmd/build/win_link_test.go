package build

import (
	"net/url"
	"strings"
	"testing"
)

// WHERE A LINK GOES (examples/win/link.oro) is where Go's net/url resolves it, RFC 3986's §5; but for the empty link, which WinINet takes for the page's directory.
func TestALinkGoesWhereGosDoes(t *testing.T) {
	links := []string{"../x/y.html", "?q=1", "#top", "//other.example/z", "/a/./b/../c", "/a/b/", "http://h.example/", "a b", "../../../../up", "mailto:me@x.example", "./here", "x?y=/../z"}
	for target, do := range winBuild(t, "link") {
		for _, page := range []string{"http://www.example.com:8080/one/two/three.html?p=2#f", "https://example.org/"} {
			base, err := url.Parse(page)
			if err != nil {
				t.Fatal(err)
			}
			for _, l := range links {
				u, err := base.Parse(l)
				if err != nil {
					t.Fatal(err)
				}
				if s, ok := do(".", page, l); !ok || s != u.String()+"\n" {
					t.Errorf("%s: %s from %s is %q, and by Go %s", target, l, page, s, u)
				}
			}
		}
		if s, ok := do(".", "http://h.example/", strings.Repeat("x", 5000)); ok || s != "link: no URL of the two\n" {
			t.Errorf("%s: a link longer than the table: %q", target, s)
		}
	}
}
