package build

import (
	"compress/gzip"
	"fmt"
	"html"
	"io"
	"log"
	"math/rand"
	"net"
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

// A PAGE OF THE WEB (lib/next/http), one program held to one table on Go, on Windows, and in the browser's fetch, which is Node's and Chrome's. Every server is here, on 127.0.0.1.

// webDriver asks for each `ms|most|address`, one after another, and writes a line for each. ARGS is where the host has them.
const webDriver = `use io
use split
use next/http
use result
USES

set Heard = 'page(0..999, http.Page) ∪ 'failed(0..999, http.Fault)

fn number(s ∈ String) (0..2^30) {
    b = utf8_encode(s)
    loop i = 0, n = 0 invariant 0 <= n && n <= 2^30 { i >= len(b) || n > 100000000 -> n; b[i] < 48 || b[i] > 57 -> n; else -> again(i + 1, 10 * n + b[i] - 48) }
}
fn named(p, n) { case http.header(p, n) { 'some(s) -> " " ++ n ++ "=" ++ s; 'none -> "" } }
fn sum(b ∈ Array(0..255)) (Int) { loop i = 0, s = 0 invariant 0 <= s && s < 1000003 { i >= len(b) -> s; else -> again(i + 1, (s * 31 + b[i]) % 1000003) } }

export fn main() () receive Heard {
    av = ARGS
    loop k = FIRST {
        k >= len(av) || k > 999 -> ()
        else -> {
            q = split.cut(av[k], "|")
            said = if len(q) != 3 { "?" } else if !http.good(q[2]) { "no address" } else {
                ms = number(q[0])
                t = time.now()
                http.get(q[2], if ms < 1 { 1 } else { ms }, number(q[1]), self, fn(r) { case r { result.'ok(p) -> 'page(k, p); result.'err(f) -> 'failed(k, f) } })
                receive {
                    'page(j, p) if j == k -> decimal(p.status) ++ " " ++ decimal(len(p.body)) ++ " " ++ (case http.text(p) { 'some(s) -> if len(p.body) < 100 { s } else { decimal(sum(p.body)) }; 'none -> decimal(sum(p.body)) }) ++
                        named(p, "X-Two") ++ named(p, "x-TWO") ++ named(p, "x-raw") ++ named(p, "Set-Cookie") ++ named(p, "Content-Length") ++ named(p, "content-encoding") ++ named(p, "X-None")
                    'failed(j, f) if j == k -> case f {
                        http.'unanswered(_) -> "unanswered"
                        http.'cut(_) -> "cut"
                        http.'late -> { d = time.now() - t; if d < ms { "late, too soon" } else if d > ms + 6000 { "late, too late" } else { "late" } }
                        http.'large -> "large"
                    }
                }
            }
            io.print_line(decimal(k + 1 - FIRST) ++ ": " ++ said)
            again(k + 1)
        }
    }
}
`

func webSource(target string) string {
	uses, args, first := "use os\nuse time", "os.Args()", "1"
	if target == "browser" {
		uses, args, first = "use browser/window\nuse js\nuse time", `split.cut(js.text(window.name()), " ")`, "0"
	}
	return strings.NewReplacer("USES", uses, "ARGS", args, "FIRST", first).Replace(webDriver)
}

// webBuilt is the driver made for the target with the library in lib.
func webBuilt(t *testing.T, target, lib, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path, art := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
	if target == "browser" {
		art = filepath.Join(dir, "p.mjs")
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return art, run("../../targets", path, target, art, lib, false, false, "")
}

// webAsked runs the driver on questions; a browser's in node, whose fetch is the standard's too, with the window it has not.
func webAsked(t *testing.T, target, art string, questions []string) string {
	t.Helper()
	cmd := program(art, questions...)
	if target == "browser" {
		start := filepath.Join(filepath.Dir(art), "start.mjs")
		if err := os.WriteFile(start, []byte("globalThis.window = globalThis;\nglobalThis.name = process.argv.slice(2).join(' ');\nawait import('./p.mjs');\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd = program("node", append([]string{start}, questions...)...)
	}
	b, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("%v\n%s", err, b)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// webServer does each thing that an answer may do, and keeps what it was told of the person, which is nothing.
type webServer struct {
	*httptest.Server
	mu    sync.Mutex
	told  []string
	count int
}

func startWeb(t *testing.T) *webServer {
	t.Helper()
	w := &webServer{}
	mux := http.NewServeMux()
	page := func(path string, f func(w http.ResponseWriter, r *http.Request)) { mux.HandleFunc(path, f) }
	number := func(r *http.Request) int { n, _ := strconv.Atoi(r.PathValue("n")); return n }
	page("/page", func(w http.ResponseWriter, r *http.Request) {
		w.Header()["X-Two"] = []string{"a, b", " c "}
		w.Header().Set("X-Raw", "é")
		w.Header().Set("Set-Cookie", "c=1; Path=/")
		io.WriteString(w, "hello")
	})
	page("/bytes", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte{0, 255, 13, 10, 195, 0}) })
	page("/size/{n}", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, strings.Repeat("0123456789", number(r)/10))
	})
	page("/status/{n}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(number(r)) })
	page("/{$}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, r.RequestURI) })
	page("/hop/{n}", func(w http.ResponseWriter, r *http.Request) {
		if n := number(r); n > 0 {
			w.Header().Set("Location", fmt.Sprintf("/hop/%d", n-1))
			w.WriteHeader([]int{301, 302, 303, 307, 308}[n%5])
			return
		}
		io.WriteString(w, "there")
	})
	page("/round", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/round", http.StatusFound) })
	page("/nowhere", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(302); io.WriteString(w, "nowhere") })
	page("/elsewhere", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "ftp://127.0.0.1/x")
		w.WriteHeader(302)
	})
	page("/cut", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "ten bytes.")
	})
	page("/cut/parts", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ten bytes.")
		w.(http.Flusher).Flush()
		c, _, _ := w.(http.Hijacker).Hijack()
		c.Close()
	})
	page("/never", func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	page("/begun", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "x")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	page("/drop", func(w http.ResponseWriter, r *http.Request) { // a byte now and then, for eight seconds
		for i := 0; i < 80 && r.Context().Err() == nil; i++ {
			io.WriteString(w, "x")
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	})
	page("/hops/slow", func(w http.ResponseWriter, r *http.Request) { // each is in time and all are not
		time.Sleep(200 * time.Millisecond)
		http.Redirect(w, r, "/hops/slow?", http.StatusFound)
	})
	page("/zip", func(w http.ResponseWriter, r *http.Request) {
		text := strings.Repeat("0123456789", 500)
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			io.WriteString(w, text)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		g := gzip.NewWriter(w)
		io.WriteString(g, text)
		g.Close()
	})
	page("/cookie", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "c=1; Path=/")
		http.Redirect(w, r, "/private", http.StatusFound)
	})
	page("/private", func(a http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		w.told = append(w.told, r.Header["Cookie"]...)
		w.told = append(w.told, r.Header["Authorization"]...)
		w.mu.Unlock()
		a.Header().Set("WWW-Authenticate", "Negotiate")
		a.WriteHeader(401)
		io.WriteString(a, "who?")
	})
	page("/count", func(a http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		w.count++
		n := w.count
		w.mu.Unlock()
		a.Header().Set("Cache-Control", "max-age=1000")
		fmt.Fprint(a, n%2)
	})
	for path, answer := range map[string]string{
		"/other":     "SSH-2.0-x\r\n",
		"/nothing":   "",
		"/head/cut":  "HTTP/1.1 200 OK\r\nContent-Le",
		"/to/end":    "HTTP/1.1 200 OK\r\n\r\nto the end",
		"/600":       "HTTP/1.1 600 Six\r\nContent-Length: 2\r\n\r\nhi",
		"/early":     "HTTP/1.1 103 Early Hints\r\nLink: </x>\r\n\r\nHTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nhi",
		"/not/there": "HTTP/1.1 304 Not Modified\r\nContent-Length: 9\r\n\r\n",
	} {
		page(path, func(w http.ResponseWriter, r *http.Request) {
			c, _, _ := w.(http.Hijacker).Hijack()
			io.WriteString(c, answer)
			c.Close()
		})
	}
	w.Server = httptest.NewServer(http.HandlerFunc(func(a http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.RequestURI, "/asked/") { // before mux, which takes two slashes for one
			io.WriteString(a, r.RequestURI)
			return
		}
		mux.ServeHTTP(a, r)
	}))
	t.Cleanup(func() { w.CloseClientConnections(); w.Close() })
	return w
}

// webTable is what is asked and what is answered on every host.
func webTable(t *testing.T, w *webServer) (questions []string, want string) {
	t.Helper()
	secret := httptest.NewUnstartedServer(http.NotFoundHandler()) // whose name nobody vouches for
	secret.Config.ErrorLog = log.New(io.Discard, "", 0)
	secret.StartTLS()
	t.Cleanup(secret.Close)
	l, err := net.Listen("tcp", "127.0.0.1:0") // a port where nobody is, once it is closed
	if err != nil {
		t.Fatal(err)
	}
	nobody := l.Addr().String()
	l.Close()
	s := 0
	for _, c := range []byte(strings.Repeat("0123456789", 500)) {
		s = (s*31 + int(c)) % 1000003
	}
	bin := 0
	for _, c := range []byte{0, 255, 13, 10, 195, 0} {
		bin = (bin*31 + int(c)) % 1000003
	}
	two := " X-Two=a, b, c x-TWO=a, b, c x-raw=é"
	var b strings.Builder
	for i, q := range [][2]string{
		{"9000|100|/page", "200 5 hello" + two},
		{"9000|100|/bytes", fmt.Sprintf("200 6 %d", bin)},
		{"9000|5000|/size/5000", fmt.Sprintf("200 5000 %d", s)},
		{"9000|4999|/size/5000", "large"},
		{"9000|0|/status/200", "200 0 "},
		{"9000|0|/page", "large"},
		{"9000|100000000|/size/3000000", ""},
		{"9000|100|/status/404", "404 0 "},
		{"9000|100|/status/204", "204 0 "},
		{"9000|100|/status/500", "500 0 "},
		{"9000|100|/status/599", "599 0 "},
		{"9000|100|/600", "unanswered"},
		{"9000|100|/early", "200 2 hi"},
		{"9000|100|/hop/1", "200 5 there"},
		{"9000|100|/hop/20", "200 5 there"},
		{"9000|100|/hop/21", "unanswered"},
		{"9000|100|/round", "unanswered"},
		{"9000|100|/nowhere", "unanswered"},
		{"9000|100|/elsewhere", "unanswered"},
		{"9000|100|/cut", "cut"},
		{"9000|100|/cut/parts", "cut"},
		{"700|100|/never", "late"},
		{"700|100|/begun", "late"},
		{"700|100|/drop", "late"},
		{"700|100|/hops/slow", "late"},
		{"9000|5000|/zip", fmt.Sprintf("200 5000 %d", s)},
		{"9000|100|/cookie", "401 4 who?"},
		{"9000|100|/private", "401 4 who?"},
		{"9000|100|/count", "200 1 1"},
		{"9000|100|/count", "200 1 0"},
		{"9000|100|/other", "unanswered"},
		{"9000|100|/nothing", "unanswered"},
		{"9000|100|/head/cut", "unanswered"},
		{"9000|100|/to/end", "200 10 to the end"},
		{"9000|100|/not/there", "304 0 "},
		{"9000|100|http://" + nobody + "/", "unanswered"},
		{"9000|100|" + secret.URL + "/", "unanswered"},
		{"9000|100|/a/../page", "no address"},
		{"9000|100|" + w.URL, "200 1 /"},
		{"9000|100|" + w.URL + "?a=b", "200 5 /?a=b"},
	} {
		ms, rest, _ := strings.Cut(q[0], "|")
		most, u, _ := strings.Cut(rest, "|")
		if u[0] == '/' {
			u = w.URL + u
		}
		if strings.HasPrefix(q[0], "9000|100000000|") {
			s := 0
			for i := range 3000000 {
				s = (s*31 + 48 + i%10) % 1000003
			}
			q[1] = fmt.Sprintf("200 3000000 %d", s)
		}
		questions = append(questions, ms+"|"+most+"|"+u)
		fmt.Fprintf(&b, "%d: %s\n", i+1, q[1])
	}
	return questions, b.String()
}

func (w *webServer) nothingTold(t *testing.T, host string) {
	t.Helper()
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.told) > 0 {
		t.Errorf("%s: the server was told %q", host, w.told)
	}
	w.told = nil
}

func webTargets() []string {
	targets := []string{"go", "windows"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "browser")
	}
	return targets
}

func TestAPageOfTheWebIsOneOnEveryHost(t *testing.T) {
	planted.Beside(t)
	w := startWeb(t)
	questions, want := webTable(t, w)
	for _, target := range webTargets() {
		art, err := webBuilt(t, target, "../../lib", webSource(target))
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		if got := webAsked(t, target, art, questions); got != want {
			t.Errorf("%s: %s", target, firstDifference(got, want))
		}
		w.nothingTold(t, target)
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct{ target, file, asks, is, was string }{ // each asked of the page it is wrong of
		{"windows", "http/windows.oro", "/cut", "if n < promised(request) { 5 } else { 0 }", "0"},                                                                        // Windows' silence of a body cut short
		{"windows", "http/windows.oro", "/hop/20", "four(20)", "four(10)"},                                                                                               // its own number of redirects
		{"windows", "http/windows.oro", "/drop", "n = over - time.now();", "n = ms;"},                                                                                    // the time asked of each read alone
		{"windows", "http/windows.oro", "/cookie", "winhttp.WINHTTP_DISABLE_COOKIES + winhttp.WINHTTP_DISABLE_AUTHENTICATION", "winhttp.WINHTTP_DISABLE_AUTHENTICATION"}, // its cookies
		{"go", "http/go.oro", "/hop/20", "len(via) > 20", "len(via) >= 10"},                                                                                              // Go's own number of redirects
		{"go", "http/go.oro", "4999|/size/5000", "most + 1", "most"},                                                                                                     // a page cut to what was asked for
		{"go", "http/go.oro", "/never", "{ 3 } else { k }", "{ k } else { k }"},                                                                                          // the time told as a failure
		{"go", "http.oro", "/nowhere", "if redirects(status)", "if false"},                                                                                               // a redirect given as the page
		{"go", "http.oro", "/page", "chars.lower(b[a + i]) != chars.lower(w[i])", "b[a + i] != w[i]"},                                                                    // a header's name by its letters' case
		{"go", "http.oro", "/page", "s ++ \", \" ++ v", "v"},                                                                                                             // the last of a header's values for all of them
		{"browser", "http/browser.oro", "/never", "if AbortSignal.aborted(over) { 3 } else { k }", "k"},                                                                  // the time told as a failure
		{"browser", "http/browser.oro", "/page", "(b[i + 1] + 64) % 256", "b[i + 1]"},                                                                                    // a header's bytes past ASCII
		{"browser", "http.oro", "/page", "if hidden(w)", "if false"},                                                                                                     // what the wire was
	} {
		if f.target == "browser" && len(webTargets()) < 3 {
			continue
		}
		k := slices.IndexFunc(questions, func(q string) bool { return strings.HasSuffix(strings.ReplaceAll(q, w.URL, ""), f.asks) })
		art, err := webBuilt(t, f.target, webFaulty(t, f.file, f.is, f.was), webSource(f.target))
		if k < 0 || err != nil {
			t.Errorf("the fault %q in %s is asked nothing: %d, %v", f.was, f.file, k, err)
			continue
		}
		_, line, _ := strings.Cut(strings.Split(want, "\n")[k], ": ")
		got := webAsked(t, f.target, art, questions[k:k+1])
		w.mu.Lock()
		told := len(w.told) > 0
		w.told = nil
		w.mu.Unlock()
		if got == "1: "+line+"\n" && !told {
			t.Errorf("with the fault %q in %s nothing was seen", f.was, f.file)
		}
	}
}

// webFaulty is the library with one place of a file of its next/ changed.
func webFaulty(t *testing.T, file, is, was string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
		t.Fatal(err)
	}
	path := inLibrary(t, dir, file)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), is); n != 1 {
		t.Fatalf("%s has %q %d times, and the fault changes it once", file, is, n)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), is, was, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// THE SAME TABLE IN CHROME, whose fetch it is written for: Node's keeps no cookies and nothing from before, and Chrome keeps both.
func TestAPageOfTheWebInChrome(t *testing.T) {
	t.Parallel()
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("Chrome is not installed")
	}
	w := startWeb(t)
	questions, want := webTable(t, w)
	art, err := webBuilt(t, "browser", "../../lib", webSource("browser"))
	if err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile(art)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", w.Config.Handler)
	mux.HandleFunc("/p.mjs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write(mod)
	})
	// Chrome gives the page when all of it is loaded, and /wait is loaded when the last line is written. Its virtual time does not go on while a server is silent, so nothing would be late in it.
	over := make(chan bool)
	var once sync.Once
	mux.HandleFunc("/over", func(w http.ResponseWriter, r *http.Request) { once.Do(func() { close(over) }) })
	mux.HandleFunc("/wait", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-over:
		case <-time.After(100 * time.Second):
		}
	})
	mux.HandleFunc("/start", func(a http.ResponseWriter, r *http.Request) {
		http.SetCookie(a, &http.Cookie{Name: "person", Value: "me", Path: "/"})
		fmt.Fprintf(a, `<!doctype html><meta charset="utf-8"><pre id="out"></pre><script>window.name = %q; console.log = (s) => { document.getElementById("out").append(s + "\n"); if (s.startsWith("%d: ")) fetch("/over"); }</script><img src="/wait"><script type="module" src="p.mjs"></script>`, strings.Join(questions, " "), len(questions))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	for i := range questions {
		questions[i] = strings.Replace(questions[i], w.URL, srv.URL, 1)
	}
	chromes <- struct{}{}
	defer func() { <-chromes }()
	page := chromeOf(t, chrome, t.TempDir(), srv.URL+"/start")
	m := regexp.MustCompile(`(?s)<pre id="out">(.*?)</pre>`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("the page is %s", page)
	}
	want = strings.Replace(want, "33: unanswered", "33: 200 0 ", 1) // /head/cut: Chrome takes headers that break off for all there are, over http, which http.oro says
	if got := strings.ReplaceAll(html.UnescapeString(m[1]), "\r\n", "\n"); got != want {
		t.Errorf("%s", firstDifference(got, want))
	}
	w.nothingTold(t, "Chrome")
}

// webGood is the rule of an address written again: what next/http says of one.
func webGood(s string) bool {
	m := regexp.MustCompile(`^https?://([A-Za-z0-9._-]+)(?::([1-9][0-9]*))?((?:[/?](?:[A-Za-z0-9!$&()*+,./:;=?@_~-]|%[0-9A-Fa-f]{2})*)?)$`).FindStringSubmatch(s)
	if m == nil || len(m[1]) > 253 || regexp.MustCompile(`(?i)%2e`).MatchString(m[3]) {
		return false
	}
	if n, err := strconv.Atoi(m[2]); m[2] != "" && (err != nil || n > 65535) {
		return false
	}
	names := strings.Split(m[1], ".")
	for _, n := range names {
		if n == "" || len(n) > 63 {
			return false
		}
	}
	last := names[len(names)-1]
	if strings.Trim(last, "0123456789") == "" {
		if ip := net.ParseIP(m[1]); ip == nil || ip.To4() == nil {
			return false
		}
	} else if strings.HasPrefix(strings.ToLower(last), "0x") {
		return false
	}
	path, _, _ := strings.Cut(m[3], "?")
	for _, n := range strings.Split(path, "/") {
		if n == "." || n == ".." {
			return false
		}
	}
	return true
}

// WHAT IS AN ADDRESS, and that the server is asked for what stands in it, letter for letter, on every host.
func TestTheServerIsAskedForWhatTheAddressSays(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	w := startWeb(t)
	pick := func(from []string, n int) string {
		var b strings.Builder
		for range r.Intn(n + 1) {
			b.WriteString(from[r.Intn(len(from))])
		}
		return b.String()
	}
	hosts := []string{"a", "Z", "0", "1", "9", "255", "256", ".", ".", "-", "_", "0x", "x", "1.2.3.4", " ", "%", "@", "[", "é"}
	paths := []string{"a", "Z", "0", "/", "/", ".", "..", "/./", "/../", "?", "%20", "%2F", "%2e", "%2E", "%2", "%zz", "%", "!", "$", "&", "(", ")", "*", "+", ",", "-", ":", ";", "=", "@", "_", "~", "'", "\"", "#", "<", "\\", "^", "`", "{", "é", "%C3%A9"}
	inside := []string{"a", "Z", "0", "/", "/" + "/", ".", "..", "...", "?", "??", "%20", "%2F", "%2f", "%00", "%25", "!", "$", "&", "(", ")", "*", "+", ",", "-", ":", ";", "=", "@", "_", "~", "%C3%A9", "%FF", "%5C", "%22"}
	var said strings.Builder // what is owed
	var questions []string
	right := 0
	// what each of the faults below takes for an address, asked in every draw: a run whose draw had none saw nothing with the fault on
	certain := []string{"http://a/x/../y", "http://a/./y", "http://1.2.3/", "http://a/x..y/"}
	for k := range 12 { // and as many addresses as the count below asks for: a night's draw had nine
		certain = append(certain, fmt.Sprintf("https://a.b%d:%d/%%20?q=%d", k, 80+k, k))
	}
	for i := 0; i < 260; i++ {
		var u string
		if i%2 == 0 { // near an address, and judged alone: it is asked with no time, so nothing is looked for outside
			host, path := pick(hosts, 5), pick(paths, 4)
			if r.Intn(3) > 0 {
				host = []string{"a", "a.b1", "x-y_z.C", "127.0.0.1", "255.1.2.3", "a.0", "1.2.3", "0x1.a", strings.Repeat("a", 63), strings.Repeat("a", 64)}[r.Intn(10)]
			}
			if r.Intn(3) > 0 && path != "" {
				path = "/" + pick(inside, 5)
			}
			u = []string{"http://", "https://", "http:/", "HTTP://", "ftp://", ""}[max(0, r.Intn(12)-6)] + host + []string{"", "", "", ":", ":80", ":0", ":080", ":65535", ":65536", ":8x"}[r.Intn(10)] + path
			if u == "" || strings.ContainsAny(u, " |") {
				u = strings.NewReplacer(" ", "^", "|", "^").Replace(u) + "^"
			}
			if i/2 < len(certain) {
				u = certain[i/2]
			}
			if webGood(u) {
				right++
			}
			questions = append(questions, "judge|0|"+u)
			fmt.Fprintf(&said, "%d: %v\n", i+1, webGood(u))
		} else { // an address of the server's, which says what it was asked for
			p := "/asked/" + pick(inside, 8)
			if !webGood(w.URL + p) {
				p = "/asked/%7E?a=b/../c&d=./e"
			}
			questions = append(questions, "9000|1000|"+w.URL+p)
			fmt.Fprintf(&said, "%d: %s\n", i+1, p)
		}
	}
	if right < 10 || right > 110 {
		t.Errorf("%d of 130 were addresses", right)
	}
	source := func(target string) string {
		s := webSource(target)
		s = strings.Replace(s, `if len(q) != 3 { "?" } else`, `if len(q) != 3 { "?" } else if q[0] == "judge" { if http.good(q[2]) { "true" } else { "false" } } else`, 1)
		return strings.Replace(s, `decimal(p.status) ++ " " ++ decimal(len(p.body)) ++ " " ++ (case http.text(p) { 'some(s) -> if len(p.body) < 100 { s } else { decimal(sum(p.body)) }; 'none -> decimal(sum(p.body)) })`, `(case http.text(p) { 'some(s) -> s; 'none -> "?" })`, 1)
	}
	for _, target := range webTargets() {
		art, err := webBuilt(t, target, "../../lib", source(target))
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		if got := webAsked(t, target, art, questions); got != said.String() {
			t.Errorf("%s: %s", target, firstDifference(got, said.String()))
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct{ target, is, was string }{
		{"browser", "if dots == 1 || dots == 2 { false }", "if false { false }"}, // "/a/../b" is asked for as "/b"
		{"go", "before == 3 && small && one", "true"},                            // 1.2.3 is a host of its own in a page
	} {
		if f.target == "browser" && len(webTargets()) < 3 {
			continue
		}
		art, err := webBuilt(t, f.target, webFaulty(t, "http.oro", f.is, f.was), source(f.target))
		if err != nil {
			t.Errorf("the fault %q is refused: %v", f.was, err)
			continue
		}
		if webAsked(t, f.target, art, questions) == said.String() {
			t.Errorf("with the fault %q nothing was seen", f.was)
		}
	}
}

// examples/net/pages.oro: which of the pages are there, in the order they were asked for, whatever order they come in. On Go they are asked at once: three that each wait until all three are asked are answered.
func TestPagesSaysWhichAreThere(t *testing.T) {
	t.Parallel()
	w := startWeb(t)
	var mu sync.Mutex
	here := 0
	all := make(chan bool)
	meet := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if here++; here == 3 {
			close(all)
		}
		mu.Unlock()
		select {
		case <-all:
			io.WriteString(w, "met")
		case <-time.After(8 * time.Second):
			w.WriteHeader(504)
		}
	}))
	defer meet.Close()
	for _, target := range []string{"go", "windows"} {
		exe := filepath.Join(t.TempDir(), "pages.exe")
		if err := run("../../targets", "../../examples/net/pages.oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, errs, status := ranFor(t, exe, "", w.URL+"/hops/one", w.URL+"/size/50", "http://a b/", w.URL+"/cut", w.URL+"/hop/2")
		lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
		for i, p := range []string{`^404 +19  text/plain; charset=utf-8  .*/hops/one$`, `^ok +50  text/plain; charset=utf-8  .*/size/50$`, `^no +this is no address  http://a b/$`, `^no +the answer is cut short: .*  .*/cut$`, `^ok +5  text/plain; charset=utf-8  .*/hop/2$`, `^$`} {
			if i >= len(lines) || !regexp.MustCompile(p).MatchString(lines[i]) {
				t.Errorf("%s: line %d of\n%s is not %s", target, i+1, out, p)
			}
		}
		if status != 1 || errs != "" {
			t.Errorf("%s: status %d, %q", target, status, errs)
		}
		if out, _, status := ranFor(t, exe, "", w.URL+"/page"); status != 0 {
			t.Errorf("%s: of a page that is there status %d, %s", target, status, out)
		}
		if _, errs, status := ranFor(t, exe, ""); status != 2 || !strings.HasPrefix(errs, "usage") {
			t.Errorf("%s: asked for none, status %d, %q", target, status, errs)
		}
		if target == "go" {
			if out, _, status := ranFor(t, exe, "", meet.URL+"/a", meet.URL+"/b", meet.URL+"/c"); status != 0 {
				t.Errorf("three that wait for each other: status %d, %s", status, out)
			}
		}
	}
}

// examples/page/links.oro, in Chrome: a dead link has why behind it, one that is there and one that is no page's have nothing.
func TestAPageFindsItsDeadLinks(t *testing.T) {
	t.Parallel()
	page := inChrome(t, "links", "", map[string]http.HandlerFunc{"/no-such-page": http.NotFound})
	has(t, page, `<a href="/">this page</a></li>`, `<a href="/#dead">a place in it</a></li>`, `<a href="/no-such-page">one that is not there</a> (404)</li>`, `<a href="mailto:nobody@example.invalid">a letter</a></li>`, "3 asked, 1 dead")
}

// A PROGRAM THAT DID NOT ASK whether its text is an address is refused, and so is one on a host that has no client.
func TestAnAddressIsAskedOfFirst(t *testing.T) {
	t.Parallel()
	const program = `use next/http
use os
use result
set Heard = 'page(http.Page) ∪ 'failed(http.Fault)
export fn main() () receive Heard {
    av = os.Args()
    if len(av) > 1 {
        u = av[1]
        http.get(u, 1000, 1000, self, fn(r) { case r { result.'ok(p) -> 'page(p); result.'err(f) -> 'failed(f) } })
        receive { 'page(_) -> (); 'failed(_) -> () }
    } else { () }
}
`
	asking := strings.Replace(strings.Replace(program, "        http.get(", "        if http.good(u) { http.get(", 1), "'failed(f) } })\n", "'failed(f) } }) } else { () }\n", 1)
	for _, c := range []struct{ target, src, why string }{
		{"go", program, "requires `next/http`.good(av[1])"},
		{"windows", program, "requires `next/http`.good(av[1])"},
		{"go", asking, ""},
		{"java", strings.NewReplacer("use os\n", "", "os.Args()", `array { "", "http://a/" }`).Replace(asking), "next/http/host"},
	} {
		_, err := webBuilt(t, c.target, "../../lib", c.src)
		if (err == nil) != (c.why == "") || err != nil && !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v, and it is to say %q", c.target, err, c.why)
		}
	}
}
