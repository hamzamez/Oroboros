package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// feed (examples/xml/feed.oro) WRITES EACH ITEM'S TITLE AND LINK: random feeds of a fresh seed, RSS and Atom, against what
// their making says. A title with entities, a CDATA section, markup inside other fields, spaces about a field, an Atom
// entry of several links of which the first with no rel or rel="alternate" is its own, an item with neither field, and
// elements of the same names outside the items (a channel's title and link, which are no item's). A document that is no
// XML is said after the items before its fault, and the status is 1.
func TestFeedWritesEachItemsTitleAndLink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "feed.exe")
	if err := run("../../targets", "../../examples/xml/feed.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	pick := func(xs ...string) string { return xs[r.Intn(len(xs))] }
	// a text as written, and as read
	text := func() (string, string) {
		switch r.Intn(5) {
		case 0:
			return "", ""
		case 1:
			return "a &amp; b &lt;c&gt;", "a & b <c>"
		case 2:
			return "<![CDATA[x <y>]]> z", "x <y> z"
		case 3:
			return "  spaced\n ", "spaced"
		}
		w := pick("one", "é", "two words", "tab\there")
		return w, w
	}
	for round := 0; round < 8; round++ {
		atom := r.Intn(2) == 0
		var doc, want strings.Builder
		if atom {
			doc.WriteString(`<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><title>F</title><link href="http://f/"/>`)
		} else {
			doc.WriteString(`<rss version="2.0"><channel><title>C</title><link>http://c/</link>`)
		}
		for i := 0; i < r.Intn(12); i++ {
			title, titleRead := text()
			type field struct{ xml, link string } // a field, and the link it gives where it is the item's own
			var fields []field
			if r.Intn(4) > 0 {
				fields = append(fields, field{"<title>" + title + "</title>", ""})
			} else {
				titleRead = ""
			}
			if atom {
				for j := 0; j < r.Intn(4); j++ {
					u := fmt.Sprintf("http://f/%d/%d", i, j)
					switch rel := pick("", "alternate", "self", "enclosure"); rel {
					case "":
						fields = append(fields, field{`<link href="` + u + `"/>`, u})
					case "alternate":
						fields = append(fields, field{`<link rel="alternate" href="` + u + `"/>`, u})
					default:
						fields = append(fields, field{`<link rel="` + rel + `" href="` + u + `"/>`, ""})
					}
				}
			} else if r.Intn(4) > 0 {
				u := fmt.Sprintf("http://c/%d", i)
				fields = append(fields, field{"<link>" + pick("", " ", "\n  ") + u + pick("", "\n") + "</link>", u})
			}
			if r.Intn(2) == 0 {
				fields = append(fields, field{"<description>d <b>bold</b> &amp;</description>", ""})
			}
			r.Shuffle(len(fields), func(a, b int) { fields[a], fields[b] = fields[b], fields[a] })
			link, xs := "", []string{}
			for _, f := range fields {
				if link == "" {
					link = f.link
				}
				xs = append(xs, f.xml)
			}
			if atom {
				doc.WriteString("<entry>" + strings.Join(xs, "\n") + "</entry>\n")
			} else {
				doc.WriteString("<item>" + strings.Join(xs, "\n") + "</item>\n")
			}
			// a title read is its fields' first: here there is one at most
			want.WriteString(titleRead + "\t" + link + "\n")
		}
		status := 0
		if r.Intn(4) == 0 {
			doc.WriteString("<item><title>cut</itm>")
			status = 1
		} else if atom {
			doc.WriteString("</feed>")
		} else {
			doc.WriteString("</channel></rss>")
		}
		file := filepath.Join(dir, fmt.Sprintf("f%d.xml", round))
		if err := os.WriteFile(file, []byte(doc.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		c := program(exe, file)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		got := strings.ReplaceAll(out.String(), "\r\n", "\n")
		if got != want.String() || c.ProcessState.ExitCode() != status || (status == 1) != strings.HasPrefix(said.String(), "feed: XML syntax error") {
			t.Fatalf("seed %d, round %d: status %d (want %d), said %q\n--- got\n%s--- want\n%s--- the feed\n%s", seed, round, c.ProcessState.ExitCode(), status, said.String(), got, want.String(), doc.String())
		}
	}
}
