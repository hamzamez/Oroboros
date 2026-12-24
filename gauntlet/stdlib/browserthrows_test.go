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
	Must [][2]string `json:"must"`
	May  [][2]string `json:"may"`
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

// readPage reads targets/browser as it is written, or, where plant is a declaration's name, as it would be had it not said that it throws.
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
				p.Records[m[1]] = &record{Must: [][2]string{}, May: [][2]string{}}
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
							r.Must = append(r.Must, [2]string{m[1], x[1]})
						}
					}
				}
			} else if m := setsKey.FindStringSubmatch(d.Form); m != nil && len(d.Params) == 2 {
				r.May = append(r.May, [2]string{m[1] + m[2], d.Params[1][1]})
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
	cmd := exec.Command(chromePath(), "--headless=new", "--no-first-run", "--mute-audio", "--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--enable-unsafe-webgpu", "--use-webgpu-adapter=swiftshader", "--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream",
		"--autoplay-policy=no-user-gesture-required", "--user-data-dir="+filepath.Join(t.TempDir(), "profile"), address)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for !over() {
		time.Sleep(200 * time.Millisecond)
	}
	exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(cmd.Process.Pid)).Run() // it and the children it started
	cmd.Wait()
	time.Sleep(500 * time.Millisecond) // its children let the profile go
}

// ask runs the page's harness, browser/throws.js, in Chrome, started again after a call it does not come back from.
func ask(t *testing.T, p *page, limit time.Duration) *pageAnswers {
	js, err := os.ReadFile(filepath.Join(root, "gauntlet", "stdlib", "browser", "throws.js"))
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	at, since, ended := p.From-1, time.Now(), false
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
		since = time.Now()
		mu.Unlock()
		inChrome(t, srv.URL+"/", func() bool {
			mu.Lock()
			defer mu.Unlock()
			return ended || time.Since(since) > 45*time.Second || time.Now().After(stop)
		})
		mu.Lock()
		if !ended {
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
