package build

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A PAGE OVER A SOCKET (examples/win/web.oro): what it gets from Go's server, at 127.0.0.1 and at ::1, is the page, of one byte and of a million; a page that is not there is refused and writes
// nothing; and what it serves, Go's client reads. No address but this machine's own.
func TestTheWebProgramSpeaksToGos(t *testing.T) {
	long := bytes.Repeat([]byte("0123456789abcdef\r\n\r\n"), 50000)
	pages := map[string][]byte{"/one": {'x'}, "/long": long, "/none": {}}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := pages[r.URL.Path]; ok {
			w.Write(p)
			return
		}
		http.NotFound(w, r)
	})
	var hosts [][2]string
	for _, at := range []string{"127.0.0.1", "::1"} {
		l, err := net.Listen("tcp", net.JoinHostPort(at, "0"))
		if err != nil {
			t.Logf("no server at %s: %v", at, err)
			continue
		}
		s := httptest.NewUnstartedServer(h)
		s.Listener.Close()
		s.Listener = l
		s.Start()
		defer s.Close()
		_, port, _ := net.SplitHostPort(l.Addr().String())
		hosts = append(hosts, [2]string{at, port})
	}
	if len(hosts) == 0 {
		t.Fatal("no server at all")
	}
	for _, target := range []string{"windows", "windows32"} {
		dir := t.TempDir()
		exe := filepath.Join(dir, "web.exe")
		if err := run("../../targets", "../../examples/win/web.oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		get := func(host [2]string, path string) ([]byte, string, error) {
			out := filepath.Join(dir, "out")
			os.Remove(out)
			said, err := exec.Command(exe, "get", host[0], host[1], path, out).CombinedOutput()
			b, _ := os.ReadFile(out)
			return b, string(said), err
		}
		for _, host := range hosts {
			for path, want := range pages {
				if b, said, err := get(host, path); err != nil || !bytes.Equal(b, want) {
					t.Errorf("%s: %s%s is %d bytes, and not the %d served: %v, %s", target, host, path, len(b), len(want), err, said)
				}
			}
			if b, said, err := get(host, "/absent"); err == nil || b != nil || said != "web: the server says 404\n" {
				t.Errorf("%s: a page that is not there: %q, %v", target, said, err)
			}
		}
		for _, bad := range [][2]string{{"127.0.0", hosts[0][1]}, {"127.0.0.1", "65536"}, {"127.0.0.1", ""}, {"127.0.0.1", "8o"}} {
			if _, said, err := get(bad, "/one"); err == nil || !strings.HasPrefix(said, "web: no ") {
				t.Errorf("%s: %q: %q, %v", target, bad, said, err)
			}
		}

		page := filepath.Join(dir, "page")
		if err := os.WriteFile(page, long, 0o666); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(exe, "serve", page)
		o, err := c.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		late := time.AfterFunc(20*time.Second, func() { c.Process.Kill() })
		line, _ := bufio.NewReader(o).ReadString('\n')
		port, ok := strings.CutPrefix(strings.TrimSpace(line), "port ")
		if !ok {
			t.Fatalf("%s: it serves at %q", target, line)
		}
		client := http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{Proxy: nil}}
		if r, err := client.Get("http://127.0.0.1:" + port + "/"); err != nil {
			t.Errorf("%s: %v", target, err)
		} else {
			b, err := io.ReadAll(r.Body)
			r.Body.Close()
			if err != nil || !bytes.Equal(b, long) {
				t.Errorf("%s: Go read %d bytes of the %d served: %v", target, len(b), len(long), err)
			}
		}
		if err := c.Wait(); err != nil {
			t.Errorf("%s: serving ended with %v", target, err)
		}
		late.Stop()
	}
}
