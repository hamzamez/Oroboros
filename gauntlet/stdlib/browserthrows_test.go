package stdlib

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A decl is a declaration of a page's function as the browser is asked of it: its sets as they are written, and the text of its call.
type decl struct {
	Name   string      `json:"name"` // "Node.appendChild", "window.fetch"
	Params [][2]string `json:"params"`
	Least  int         `json:"least"` // how many arguments may not be left out
	Form   string      `json:"form"`
	Stmt   bool        `json:"stmt"`
	Where  string      `json:"where"`
	Res    string      `json:"res"`
	Skip   bool        `json:"skip"`
	Throws bool        `json:"throws"`
	Mod    string      `json:"mod"`
}

// split cuts a list at its commas, those inside a parenthesis left.
func split(s string) (out []string) {
	depth, from := 0, 0
	for i, c := range s {
		switch c {
		case '(', '{', '[':
			depth++
		case ')', '}', ']':
			depth--
		case ',':
			if depth == 0 {
				out, from = append(out, strings.TrimSpace(s[from:i])), i+1
			}
		}
	}
	if s = strings.TrimSpace(s[from:]); s != "" {
		out = append(out, s)
	}
	return out
}

// paren is what stands in the parenthesis s begins with, and what follows it.
func paren(s string) (in, rest string, ok bool) {
	depth := 0
	for i, c := range s {
		if c == '(' {
			depth++
		} else if c == ')' {
			if depth--; depth == 0 {
				return s[1:i], s[i+1:], true
			}
		}
	}
	return "", s, false
}

var (
	declHead  = regexp.MustCompile("^ *pub fn (`[^`]+`|[^`( ]+)")
	declHost  = regexp.MustCompile(`host (expr|stmt) ("(?:[^"\\]|\\.)*")`)
	declWhere = regexp.MustCompile(`where (.*?)(?: ensure .*)?$`)
	declLit   = regexp.MustCompile(`^(?:"[^"]*"|-?[0-9][0-9a-zA-Z]*)$`)
	setBelow  = regexp.MustCompile(`^ *axiom (\S+) ⊆ (\S+)$`)
	setAlias  = regexp.MustCompile(`^ *pub set (\w+) = ((?:fn\(|Array\(|Option\().*)$`)
	setRecord = regexp.MustCompile(`^ *repr browser\.(\w+) record$`)
	setsKey   = regexp.MustCompile(`^\$\{self\}(?:\.(\w+)|\['([^']+)'\]) = `)
	whereFn   = regexp.MustCompile("`browser/\\w+`\\.(\\w+)\\((\\w+)\\)")
	whereLen  = regexp.MustCompile("len\\(`?(\\w+)`?\\)")
)

type record struct {
	Must [][3]string `json:"must"` // a member, its set, and what its maker or its setter asks of the value
	May  [][3]string `json:"may"`
}

// page is what the browser is told: the declarations in the order of their modules, and the sets.
type page struct {
	Decls   []*decl             `json:"decls"`
	Modules [][2]int            `json:"modules"`
	Below   map[string][]string `json:"below"` // the sets below each, and itself
	Enums   map[string][]string `json:"enums"`
	Alias   map[string]string   `json:"alias"`
	Records map[string]*record  `json:"records"`
	Makes   map[string][]int    `json:"makes"` // the declarations that answer one of a set
	Seed    int                 `json:"seed"`
	Random  int                 `json:"random"` // calls of each declaration beside those of each edge
	Limit   int                 `json:"limit"`  // milliseconds a declaration
	Only    []int               `json:"only"`
	From    int                 `json:"from"`
}

// readPage reads targets/browser as it is written.
func readPage(t *testing.T) *page {
	files, _ := filepath.Glob(filepath.Join(root, "targets", "browser", "*.oro"))
	p := &page{Below: map[string][]string{}, Enums: map[string][]string{}, Alias: map[string]string{}, Records: map[string]*record{}, Makes: map[string][]int{}, Seed: 1, Random: 40, Limit: 400}
	up := map[string][]string{}
	bare := func(s string) string { return strings.TrimPrefix(s, "browser.") }
	var names []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		mod := ""
		for _, line := range strings.Split(string(b), "\n") {
			if m, ok := strings.CutPrefix(line, "module "); ok {
				mod = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(m, "browser"), "/"), " {")
				continue
			}
			if m := setBelow.FindStringSubmatch(line); m != nil {
				up[bare(m[1])] = append(up[bare(m[1])], bare(m[2]))
			} else if m := setAlias.FindStringSubmatch(line); m != nil {
				p.Alias[m[1]] = m[2]
			} else if m := setRecord.FindStringSubmatch(line); m != nil {
				p.Records[m[1]] = &record{Must: [][3]string{}, May: [][3]string{}}
			}
			if m := regexp.MustCompile(`^ *pub set (\w+) = host`).FindStringSubmatch(line); m != nil {
				names = append(names, m[1])
			}
			m := declHead.FindStringSubmatch(line)
			if m == nil || mod == "" {
				continue
			}
			ps, rest, ok := paren(line[len(m[0]):])
			if !ok || !strings.HasPrefix(rest, " (") {
				t.Fatalf("%s: %s: no header", f, line)
			}
			res, rest, _ := paren(rest[1:])
			h := declHost.FindStringSubmatchIndex(rest)
			if h == nil {
				t.Fatalf("%s: %s: no host", f, line)
			}
			form, err := strconv.Unquote(rest[h[4]:h[5]])
			if err != nil {
				t.Fatal(err)
			}
			flags := strings.TrimSuffix(strings.TrimSpace(rest[:h[0]]), " {")
			d := &decl{Name: mod + "." + strings.Trim(m[1], "`"), Params: [][2]string{}, Form: form, Stmt: rest[h[2]:h[3]] == "stmt", Mod: mod, Throws: slices.Contains(strings.Fields(flags), "throws")}
			if w := declWhere.FindStringSubmatch(flags); w != nil {
				d.Where = whereFn.ReplaceAllString(w[1], "$2.$1")
				d.Where = strings.NewReplacer(" mod ", " % ", "`", "").Replace(whereLen.ReplaceAllString(d.Where, "$1.length"))
			}
			if n, s, named := strings.Cut(res, " ∈ "); named && !strings.ContainsAny(n, "( ,") {
				res = s
			}
			if in, ok := strings.CutPrefix(res, "result.Result("); ok {
				res = strings.TrimSuffix(in, ", js.Error)")
			}
			d.Res = res
			for _, x := range split(ps) {
				n, s, _ := strings.Cut(x, " ∈ ")
				s, opt := strings.CutSuffix(s, " optional")
				if d.Params = append(d.Params, [2]string{strings.Trim(n, "`"), s}); !opt {
					d.Least = len(d.Params)
				}
			}
			d.Skip = declLit.MatchString(form)
			if strings.HasPrefix(form, `"`) && d.Skip {
				p.Enums[mod] = append(p.Enums[mod], strings.Trim(form, `"`))
			}
			p.Decls = append(p.Decls, d)
		}
	}
	slices.SortStableFunc(p.Decls, func(a, b *decl) int { return strings.Compare(a.Mod, b.Mod) })
	// a dictionary is an object with its members, and those of the ones it is below
	own := map[string]*record{}
	for n := range p.Records {
		own[n] = &record{}
	}
	for i, d := range p.Decls {
		if r := own[d.Mod]; r != nil {
			d.Skip = true
			if d.Name == d.Mod+".new" {
				for _, m := range regexp.MustCompile(`(\w+): \$\{(\w+)\}`).FindAllStringSubmatch(d.Form, -1) {
					for _, x := range d.Params {
						if x[0] == m[2] {
							r.Must = append(r.Must, [3]string{m[1], x[1], regexp.MustCompile(`\b`+x[0]+`\b`).ReplaceAllString(d.Where, "value")})
						}
					}
				}
			} else if m := setsKey.FindStringSubmatch(d.Form); m != nil && len(d.Params) == 2 {
				r.May = append(r.May, [3]string{m[1] + m[2], d.Params[1][1], d.Where})
			}
			continue
		}
		for s := d.Res; s != ""; {
			if in, ok := strings.CutPrefix(s, "browser.Promise("); ok {
				s = strings.TrimSuffix(in, ")")
			} else if in, ok := strings.CutPrefix(s, "Option("); ok {
				s = strings.TrimSuffix(in, ")")
			} else if in, ok := strings.CutPrefix(s, "Array("); ok {
				s = strings.TrimSuffix(in, ")")
			} else {
				if strings.HasPrefix(s, "browser.") {
					p.Makes[bare(s)] = append(p.Makes[bare(s)], i)
				}
				s = ""
			}
		}
		if n := len(p.Modules); n == 0 || p.Decls[p.Modules[n-1][0]].Mod != d.Mod || p.Modules[n-1][1] != i {
			p.Modules = append(p.Modules, [2]int{i, i + 1})
		} else {
			p.Modules[n-1][1] = i + 1
		}
	}
	var above func(s string, f func(string))
	above = func(s string, f func(string)) {
		f(s)
		for _, u := range up[s] {
			above(u, f)
		}
	}
	for _, n := range names {
		above(n, func(u string) {
			if !slices.Contains(p.Below[u], n) {
				p.Below[u] = append(p.Below[u], n)
			}
			if r := own[u]; r != nil && p.Records[n] != nil {
				if u == n {
					p.Records[n].Must = append(p.Records[n].Must, r.Must...)
				}
				p.Records[n].May = append(p.Records[n].May, r.May...)
			}
		})
	}
	return p
}

// A thrown is what a call threw: Shown is its text made out of nothing, empty where it came of more than was tried again.
type thrown struct {
	I, N                    int // the declaration, and how many arguments it was given
	Name, Message, X, Shown string
}

type pageAnswers struct {
	thrown []thrown
	asked  map[int]int
	left   map[int]string
}

// inChrome opens an address in a Chrome of its own, with no window, a drawing engine in software and a camera that is none, until over says so.
func inChrome(t *testing.T, address string, over func() bool) {
	cmd := exec.Command(chromePath(), "--headless=new", "--disable-component-update", "--disable-background-networking", "--no-first-run", "--mute-audio", "--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--enable-unsafe-webgpu", "--use-webgpu-adapter=swiftshader", "--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream",
		"--autoplay-policy=no-user-gesture-required", "--user-data-dir="+filepath.Join(t.TempDir(), "profile"), address)
	end, err := startCapped(cmd, 3<<30)
	if err != nil {
		t.Fatal(err)
	}
	for !over() {
		time.Sleep(200 * time.Millisecond)
	}
	end() // it and the children it started
	cmd.Wait()
	time.Sleep(500 * time.Millisecond) // its children let the profile go
}

// perChrome is how many declarations one Chrome is asked: it keeps what each call made; and one device of WebGPU is used a frame (throws.js), since it keeps those too, and held 12 GB. So it holds 1.6 GB at most (2026-12-25).
const perChrome = 1000

// ask runs the page's harness, browser/throws.js, in Chrome, started again after a call it does not come back from, and after perChrome of them.
func ask(t *testing.T, p *page, limit time.Duration) *pageAnswers {
	js, err := os.ReadFile(filepath.Join(root, "gauntlet", "stdlib", "browser", "throws.js"))
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	at, since, ended, here := p.From-1, time.Now(), false, 0
	out := &pageAnswers{asked: map[int]int{}, left: map[int]string{}}
	post := func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		since = time.Now()
		switch r.URL.Path {
		case "/at":
			json.Unmarshal(b, &at)
		case "/found":
			var x thrown
			json.Unmarshal(b, &x)
			out.thrown = append(out.thrown, x)
		case "/asked":
			var x struct{ I, N int }
			json.Unmarshal(b, &x)
			out.asked[x.I] = x.N
			here++
		case "/left":
			var x struct {
				I   int
				How string
			}
			json.Unmarshal(b, &x)
			out.left[x.I] = x.How
		case "/end":
			ended = true
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path != "/x" {
			post(w, r)
			return
		}
		kind, body := "text/html", `<!doctype html><meta charset=utf-8><title>throws</title><body><p id=p>a <b>b</b></p><form id=f><input name=i></form><script src="/throws.js"></script>`
		switch r.URL.Path {
		case "/throws.js":
			kind, body = "text/javascript", string(js)
		case "/sw.js":
			kind, body = "text/javascript", ""
		case "/data":
			mu.Lock()
			b, _ := json.Marshal(p)
			mu.Unlock()
			kind, body = "application/json", string(b)
		case "/", "/frame":
		default:
			kind, body = "text/plain", "{}"
		}
		w.Header().Set("Content-Type", kind)
		io.WriteString(w, body)
	}))
	defer srv.Close()
	stop := time.Now().Add(limit)
	for !ended && time.Now().Before(stop) {
		mu.Lock()
		since, here = time.Now(), 0
		mu.Unlock()
		inChrome(t, srv.URL+"/", func() bool {
			mu.Lock()
			defer mu.Unlock()
			return ended || here >= perChrome || time.Since(since) > 45*time.Second || time.Now().After(stop)
		})
		mu.Lock()
		if at >= 0 && at < len(p.Decls) {
			t.Logf("%s: Chrome ended at %d, %s; %d asked of it, %d in all", time.Now().Format("15:04:05"), at, p.Decls[at].Name, here, len(out.asked))
		}
		switch {
		case ended:
		case here >= perChrome:
			p.From = at // which it was being asked, and is asked again
		default:
			out.left[at] = "hangs"
			p.From = at + 1
		}
		mu.Unlock()
	}
	return out
}

// TestAskWhatThrows asks Chrome of every declaration and writes what it finds, for a person who writes the rows: ORO_THROWS is the file, ORO_THROWS_ONLY a pattern of the names.
func TestAskWhatThrows(t *testing.T) {
	to := os.Getenv("ORO_THROWS")
	if to == "" {
		t.Skip("ORO_THROWS is not set")
	}
	p := readPage(t)
	if s := os.Getenv("ORO_THROWS_SEED"); s != "" {
		p.Seed, _ = strconv.Atoi(s)
	}
	if s := os.Getenv("ORO_THROWS_ONLY"); s != "" {
		re := regexp.MustCompile(s)
		for i, d := range p.Decls {
			if re.MatchString(d.Name) {
				p.Only = append(p.Only, i)
			}
		}
	}
	from := time.Now()
	a := ask(t, p, 50*time.Minute)
	var b strings.Builder
	for _, x := range a.thrown {
		d := p.Decls[x.I]
		fmt.Fprintf(&b, "%s\t%v\t%s\t%s\t%s\t%s\t%d\n", d.Name, d.Throws, x.Name, strings.ReplaceAll(x.Message, "\n", " "), x.X, x.Shown, x.N)
	}
	none := 0
	for i, d := range p.Decls {
		if d.Skip || p.Only != nil && !slices.Contains(p.Only, i) {
			continue
		}
		if how := a.left[i]; how != "" {
			fmt.Fprintf(&b, "%s\t%v\tLEFT\t%s\t\t\n", d.Name, d.Throws, how)
		} else if a.asked[i] == 0 {
			none++
			fmt.Fprintf(&b, "%s\t%v\tNOTASKED\t\t\t\n", d.Name, d.Throws)
		}
	}
	if err := os.WriteFile(to, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d declarations, %d asked, %d never called, %d left, %d throws, in %v", len(p.Decls), len(a.asked), none, len(a.left), len(a.thrown), time.Since(from))
}

// unsaid is browser/unsaid.txt: what throws and does not say so, left for a person to decide, each with its reason, a call that shows it and what it throws.
func unsaid(t *testing.T) map[string][3]string {
	b, err := os.ReadFile(filepath.Join(root, "gauntlet", "stdlib", "browser", "unsaid.txt"))
	if err != nil {
		t.Fatal(err)
	}
	out, why := map[string][3]string{}, map[string]bool{}
	for i, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if m := regexp.MustCompile(`^# (\w+): `).FindStringSubmatch(line); m != nil {
			why[m[1]] = true
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 || !why[f[1]] || out[f[0]][0] != "" {
			t.Fatalf("unsaid.txt:%d: a declaration, once, a reason the head gives, a call and an error: %q", i+1, line)
		}
		out[f[0]] = [3]string{f[1], f[2], f[3]}
	}
	return out
}

// checkSaid holds what was thrown to the declarations: one of a call that throws says so, or unsaid.txt says why it does not; and what is there says no more than is so.
func checkSaid(p *page, thrown []thrown, listed map[string][3]string) (errs []error) {
	at := map[string]*decl{}
	for _, d := range p.Decls {
		at[d.Name] = d
	}
	for n := range listed {
		if d := at[n]; d == nil {
			errs = append(errs, fmt.Errorf("unsaid.txt: %s is no declaration", n))
		} else if d.Throws {
			errs = append(errs, fmt.Errorf("unsaid.txt: %s says that it throws", n))
		}
	}
	told := map[string]bool{}
	for _, x := range thrown {
		d := p.Decls[x.I]
		if _, left := listed[d.Name]; d.Throws || left || told[d.Name] {
			continue
		}
		told[d.Name] = true
		show := x.Shown
		if show == "" {
			show = x.X
		}
		errs = append(errs, fmt.Errorf("%s throws %s and does not say so: %s (%s)", d.Name, x.Name, show, x.Message))
	}
	return errs
}

// shownUnsaid asks Chrome for the calls of unsaid.txt.
func shownUnsaid(t *testing.T, listed map[string][3]string) (errs []error) {
	var names, exprs []string
	for n, r := range listed {
		if r[1] != "-" {
			names, exprs = append(names, n), append(exprs, r[1])
		}
	}
	for i, g := range gives(t, exprs) {
		if g != listed[names[i]][2] {
			errs = append(errs, fmt.Errorf("unsaid.txt: %s: %s gives %s in Chrome, and not %s", names[i], exprs[i], g, listed[names[i]][2]))
		}
	}
	return errs
}

// known are declarations known to throw, and their calls are in the sample whatever it draws.
var known = []string{"document.querySelector", "Element.setAttribute", "URL.new", "Range.setStart", "CSSStyleSheet.insertRule"}

// TestWhatThrowsSaysSo calls one declaration in sixty in Chrome, at the edges of its sets and at random, and those known to throw: what throws says so, or is left by unsaid.txt.
func TestWhatThrowsSaysSo(t *testing.T) {
	if _, err := os.Stat(chromePath()); err != nil {
		t.Skip("Chrome is not installed")
	}
	p, listed := readPage(t), unsaid(t)
	for i, d := range p.Decls {
		if !d.Skip && (i%60 == 7 || slices.Contains(known, d.Name)) {
			p.Only = append(p.Only, i)
		}
	}
	a := ask(t, p, 5*time.Minute)
	t.Logf("%d of %d declarations asked, %d throws", len(a.asked), len(p.Only), len(a.thrown))
	if len(p.Only) < 150 || len(a.asked)*10 < len(p.Only)*8 {
		t.Errorf("%d of %d declarations asked: the search is not one", len(a.asked), len(p.Only))
	}
	for _, e := range append(checkSaid(p, a.thrown, listed), shownUnsaid(t, listed)...) {
		t.Error(e)
	}
	if !planted.Due(t) {
		return
	}
	for _, d := range p.Decls { // one that throws and does not say so is found
		if !slices.Contains(known, d.Name) {
			continue
		}
		if !d.Throws {
			t.Errorf("%s says no longer that it throws", d.Name)
			continue
		}
		d.Throws = false
		found := false
		for _, e := range checkSaid(p, a.thrown, listed) {
			found = found || strings.HasPrefix(e.Error(), d.Name+" throws ")
		}
		if !found {
			t.Errorf("%s, read as saying nothing: accepted, the search cannot find it", d.Name)
		}
		d.Throws = true
	}
	for what, l := range map[string]map[string][3]string{"one that says so": {"URL.new": {"name", "-", ""}}, "what is no declaration": {"URL.old": {"name", "-", ""}}} {
		if len(checkSaid(p, nil, l)) == 0 {
			t.Errorf("unsaid.txt has %s: accepted", what)
		}
	}
	if len(shownUnsaid(t, map[string][3]string{"Node.appendChild": {"tree", `document.createElement("p").appendChild(new Text("a"))`, "HierarchyRequestError"}})) == 0 {
		t.Error("a call that throws nothing: accepted")
	}
}

// TestWhatThrowsSaysSoOfAll is the same of every declaration, drawn anew, ten minutes: the night's, or that of a change of the harness.
func TestWhatThrowsSaysSoOfAll(t *testing.T) {
	planted.Nightly(t, "gauntlet/stdlib/browser/throws.js")
	if _, err := os.Stat(chromePath()); err != nil {
		t.Skip("Chrome is not installed")
	}
	p := readPage(t)
	p.Seed = int(planted.Seed(t) % (1 << 31))
	a := ask(t, p, 30*time.Minute)
	t.Logf("seed %d: %d declarations asked, %d never come back from, %d throws", p.Seed, len(a.asked), len(a.left), len(a.thrown))
	if len(a.asked) < 8000 {
		t.Errorf("%d declarations asked: the search is not one", len(a.asked))
	}
	for _, e := range checkSaid(p, a.thrown, unsaid(t)) {
		t.Error(e)
	}
}
