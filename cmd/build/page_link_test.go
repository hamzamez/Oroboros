package build

import (
	"encoding/json"
	"html"
	"net/url"
	"strings"
	"testing"
)

// A WEB ADDRESS READ, IN A PAGE (examples/page/link.oro): the host, the path and each parameter are what Go's net/url reads, in their order, and the address left is without the followers. A program (javascript:) is no link, and a text that
// is no address says so.
func TestLinkInABrowser(t *testing.T) {
	t.Parallel()
	addresses := []string{"https://shop.example/a/b?q=red+shoes&utm_source=mail&size=%E2%82%AC4%262&utm_medium=x&q=again&fbclid=IwAR0", "http://example.com/?gclid=1", "https://example.com/path"}
	var want []string
	for _, a := range addresses {
		u, err := url.Parse(a)
		if err != nil {
			t.Fatal(err)
		}
		var says, kept []string
		for _, p := range strings.Split(u.RawQuery, "&") {
			if p == "" {
				continue
			}
			name, value, _ := strings.Cut(p, "=")
			value, err := url.QueryUnescape(value)
			if err != nil {
				t.Fatal(err)
			}
			says = append(says, name+"="+value)
			if !strings.HasPrefix(name, "utm_") && name != "fbclid" && name != "gclid" {
				kept = append(kept, name+"="+url.QueryEscape(value))
			}
		}
		u.RawQuery = strings.Join(kept, "&")
		want = append(want, u.Hostname()+u.Path+"|"+strings.Join(says, ",")+"|"+u.String()+"|"+u.String())
	}
	want = append(want, "no address|||", "alert(1)||javascript:alert(1)|")
	asked, _ := json.Marshal(append(addresses, "http://", "javascript:alert(1)"))
	page := inChrome(t, "link", `const id = n => document.getElementById(n), out = [], box = id("address");
for (const a of `+string(asked)+`) {
	id("clean").removeAttribute("href"); box.value = a; box.dispatchEvent(new Event("input"));
	out.push([id("where").textContent, [...document.querySelectorAll("#says tr")].map(r => [...r.children].map(c => c.textContent).join("=")).join(), id("clean").textContent, id("clean").getAttribute("href") ?? ""].join("|"));
}
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`, nil)
	has(t, page, strings.NewReplacer("&#34;", `"`, "&#39;", "'").Replace("["+html.EscapeString(strings.Join(want, ";"))+"]"))
}
