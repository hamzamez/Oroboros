package build

import (
	"bytes"
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// a request as weblog's report counts it: what it is seen by, its bytes, and whether it failed
type weblogRow struct {
	path, address, hour, answer string
	size                        int
	bad                         bool
}

// weblogLog makes a log of n requests and what each is, so the report is known without reading the log again.
func weblogLog(r *rand.Rand, n int) (lines []string, rows []weblogRow) {
	paths := []string{"/", "/shop?item=3", "/shop", "/a%20b", "/a%20b?q=1", "/%C3%A9lan", "/app", "/apple", "/zz/top", "/%F0%9F%98%80", "/%EF%BD%A1"}
	from := []string{"10.1.2.3", "10.1.2.4", "::ffff:10.1.2.3", "2001:db8::1", "192.168.0.9"}
	words := map[int]string{200: "200 OK", 304: "304 Not Modified", 404: "404 Not Found", 500: "500 Internal Server Error"}
	status := []int{200, 200, 200, 304, 404, 500}
	for range n {
		p, a, s := paths[r.Intn(len(paths))], from[r.Intn(len(from))], status[r.Intn(len(status))]
		day, h, zone := 10+r.Intn(3), r.Intn(24), r.Intn(2) // +0000 or +0100
		size, said := r.Intn(100000), ""
		if said = fmt.Sprint(size); r.Intn(4) == 0 {
			size, said = 0, "-"
		}
		lines = append(lines, fmt.Sprintf(`%s - - [%d/Dec/2026:%02d:15:36 +0%d00] "GET %s HTTP/1.1" %d %s "-" "curl/8 \"x\""`, a, day, h, zone, p, s, said))
		at := day*24 + h - zone
		q, _, _ := strings.Cut(p, "?")
		q, _ = url.PathUnescape(q)
		rows = append(rows, weblogRow{q, strings.TrimPrefix(a, "::ffff:"), fmt.Sprintf("2026-12-%02d %02dh", at/24, at%24), words[s], size, s >= 400})
	}
	return
}

// weblogReport is the report as rows, folded here: by requests, most first, and equals by name.
func weblogReport(rows []weblogRow) [][]string {
	out := [][]string{{"by", "what", "requests", "bytes", "failed"}}
	for _, by := range []struct {
		name string
		of   func(weblogRow) string
	}{{"path", func(r weblogRow) string { return r.path }}, {"address", func(r weblogRow) string { return r.address }},
		{"hour", func(r weblogRow) string { return r.hour }}, {"answer", func(r weblogRow) string { return r.answer }}} {
		m := map[string]*[3]int{}
		for _, r := range rows {
			t := m[by.of(r)]
			if t == nil {
				t = new([3]int)
				m[by.of(r)] = t
			}
			t[0]++
			t[1] += r.size
			if r.bad {
				t[2]++
			}
		}
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool {
			if a, b := m[ks[i]][0], m[ks[j]][0]; a != b {
				return a > b
			}
			return ks[i] < ks[j]
		})
		for _, k := range ks {
			out = append(out, []string{by.name, k, fmt.Sprint(m[k][0]), fmt.Sprint(m[k][1]), fmt.Sprint(m[k][2])})
		}
	}
	return out
}

// examples/lines/weblog.oro IS ITS FOLD: of a log made here, one half of it expanded as it is read, each row of its report is the one folded here from what was put in the log. The order of its rows rests on a sort
// by strings, proven an order (TestStringsAreInOrder), and ｡ is before 😀 in it.
func TestWeblogIsItsFold(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "weblog.exe")
	if err := run("../../targets", "../../examples/lines/weblog.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	ask := func(args ...string) (string, string, int) {
		cmd := exec.Command(exe, args...)
		var out, bad bytes.Buffer
		cmd.Stdout, cmd.Stderr, cmd.Dir = &out, &bad, dir
		if err := cmd.Run(); err != nil && cmd.ProcessState == nil {
			t.Fatal(err)
		}
		return out.String(), bad.String(), cmd.ProcessState.ExitCode()
	}
	r := rand.New(rand.NewSource(1))
	for range planted.Sample(8) {
		lines, rows := weblogLog(r, 1500)
		half := len(lines) / 2
		if err := os.WriteFile(filepath.Join(dir, "a.log"), []byte(strings.Join(lines[:half], "\n")+"\nnonsense\n\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var z bytes.Buffer
		w := gzip.NewWriter(&z)
		w.Write([]byte(strings.Join(lines[half:], "\r\n")))
		w.Close()
		if err := os.WriteFile(filepath.Join(dir, "b.gz"), z.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		of := func(keep func(weblogRow) bool) (kept []weblogRow) {
			for _, r := range rows {
				if keep(r) {
					kept = append(kept, r)
				}
			}
			return
		}
		for _, c := range []struct {
			args []string
			keep func(weblogRow) bool
		}{
			{nil, func(weblogRow) bool { return true }},
			{[]string{"-path", "^/a"}, func(r weblogRow) bool { return strings.HasPrefix(r.path, "/a") }},
			{[]string{"-in", "10.0.0.0/8"}, func(r weblogRow) bool { return strings.HasPrefix(r.address, "10.") }},
			{[]string{"-since", "2026-12-11", "-until", "2026-12-12"}, func(r weblogRow) bool { return strings.HasPrefix(r.hour, "2026-12-11") }},
		} {
			out, bad, code := ask(append(append([]string{"-csv"}, c.args...), "a.log", "b.gz")...)
			got, err := csv.NewReader(strings.NewReader(out)).ReadAll()
			if want := weblogReport(of(c.keep)); err != nil || code != 0 || bad != "" || fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("%v: exit %d, %q, %v\n%v\nwant\n%v", c.args, code, bad, err, got, want)
			}
		}
	}
	for _, c := range []struct {
		args []string
		said string
		code int
	}{{[]string{"a.log", "missing.log"}, "missing.log", 1}, {[]string{"-path", "(", "a.log"}, "-path", 2}, {[]string{"-in", "10", "a.log"}, "-in", 2}, {nil, "usage", 2}} {
		if _, bad, code := ask(c.args...); code != c.code || !strings.Contains(bad, c.said) {
			t.Errorf("%v: exit %d, %q; want %d and %q", c.args, code, bad, c.code, c.said)
		}
	}
	if out, _, _ := ask("-top", "2", "a.log"); !strings.Contains(out, "2 lines are none") || !strings.Contains(out, " more\n") {
		t.Errorf("the report for a person:\n%s", out)
	}
}
