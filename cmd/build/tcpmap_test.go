package build

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// examples/net/tcpmap.oro ANSWERS tcp_table(5) (targets/go/net.oro; golib-net-2026-12-22): the test is the clients, in Go, and T a Go map read
// from the same lines. A connection is one after another; one that says nothing is closed when its time is out; and a peer outside the
// network is refused before a request of its is read. Everything is on 127.0.0.1, at a port the system chose.
func TestTcpmapAnswersItsTable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe, table := filepath.Join(dir, "tcpmap.exe"), filepath.Join(dir, "table")
	if err := run("../../targets", "../../examples/net/tcpmap.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	lines := "alice alice@example.org\nbob two words, 50% of them\nbare\nalice later wins\n\xff\xfe bytes\n"
	if err := os.WriteFile(table, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	T := map[string]string{}
	for line := range strings.Lines(lines) {
		k, v, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		T[k] = v
	}
	start := func(cidr string, n int) (addr string, rest *bufio.Reader, done func() error) {
		cmd := program(exe, table, "127.0.0.1:0", cidr, fmt.Sprint(n))
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		rest = bufio.NewReader(out)
		first, err := rest.ReadString('\n')
		if err != nil {
			t.Fatalf("no address: %v", err)
		}
		return strings.TrimSpace(first), rest, cmd.Wait
	}
	addr, rest, done := start("127.0.0.0/8", 3)
	dial := func(addr string) (net.Conn, *bufio.Reader) {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(10 * time.Second))
		return c, bufio.NewReader(c)
	}
	c, in := dial(addr)
	ask := func(q string) string {
		fmt.Fprintf(c, "%s\n", q)
		a, err := in.ReadString('\n')
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		return strings.TrimSuffix(a, "\n")
	}
	asked := 0
	for _, k := range []string{"alice", "bob", "bare", "\xff\xfe", "carol", "", "a b"} {
		want := "500 not%20found"
		if v, ok := T[k]; ok {
			want = "200 " + url.PathEscape(v)
		}
		if got := ask("get " + url.PathEscape(k)); got != want {
			t.Errorf("get %q: %q, want %q", k, got, want)
		}
		asked++
	}
	for _, q := range []string{"get", "put alice x", "get %zz", ""} {
		if got := ask(q); !strings.HasPrefix(got, "400 ") {
			t.Errorf("%q: %q, want a 400", q, got)
		}
		asked++
	}
	c.Close()
	if c, in = dial(addr); ask("get alice") != "200 later%20wins" {
		t.Error("a second connection is not answered")
	}
	c.Close()
	c, in = dial(addr) // it says nothing
	if b, err := io.ReadAll(in); len(b) != 0 || err != nil {
		t.Errorf("a client that says nothing was sent %q, %v", b, err)
	}
	c.Close()
	b, _ := io.ReadAll(rest)
	if want := fmt.Sprintf("%d asked\n1 asked\n0 asked\n", asked); string(b) != want {
		t.Errorf("printed %q, want %q", b, want)
	}
	if err := done(); err != nil {
		t.Error(err)
	}

	addr, rest, done = start("10.0.0.0/8", 1)
	c, in = dial(addr)
	if b, _ := io.ReadAll(in); len(b) != 0 {
		t.Errorf("a peer outside the network was sent %q", b)
	}
	c.Close()
	if b, _ = io.ReadAll(rest); string(b) != "refused\n" {
		t.Errorf("printed %q, want refused", b)
	}
	if err := done(); err != nil {
		t.Error(err)
	}
}
