package build

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Words is Go's own service of the same two methods, which servrpc is compared with.
type Words struct{}

func (Words) Count(s string, n *int) error    { *n = len(strings.Fields(s)); return nil }
func (Words) Upper(s string, u *string) error { *u = strings.ToUpper(s); return nil }

// examples/net/servrpc.oro, A SERVER OF JSON-RPC WITHOUT A METHOD OF THE PROGRAM'S, asked by Go's client and by hand: of a question it knows, its bytes are the ones Go's own server
// writes for the same question (golib3-enc-2026-12-23).
func TestServrpc(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "servrpc.exe")
	if err := run("../../targets", "../../examples/net/servrpc.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	cmd := program(exe, "127.0.0.1:0", "2")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	addr = strings.TrimSpace(addr)

	c, err := jsonrpc.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	var u string
	if err := c.Call("Words.Count", "one two  three", &n); err != nil || n != 3 {
		t.Errorf("Words.Count: %d, %v", n, err)
	}
	if err := c.Call("Words.None", "x", &n); fmt.Sprint(err) != `no method "Words.None"` {
		t.Errorf("Words.None: %v", err)
	}
	if err := c.Call("Words.Upper", 7, &u); fmt.Sprint(err) != "the argument is no text" {
		t.Errorf("Words.Upper of a number: %v", err)
	}
	// several under way at once, and the connection the same after two errors
	var calls []*rpc.Call
	for i := range 20 {
		calls = append(calls, c.Go("Words.Upper", fmt.Sprint("é", i), new(string), nil))
	}
	for i, k := range calls {
		if <-k.Done; k.Error != nil || *k.Reply.(*string) != fmt.Sprint("É", i) {
			t.Errorf("question %d: %v, %v", i, *k.Reply.(*string), k.Error)
		}
	}
	c.Close()

	srv := rpc.NewServer()
	srv.Register(Words{})
	ours, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	mine, theirs := net.Pipe()
	go srv.ServeCodec(jsonrpc.NewServerCodec(theirs))
	defer mine.Close()
	line := func(c net.Conn, r *bufio.Reader, q string) string {
		c.SetDeadline(time.Now().Add(20 * time.Second))
		if _, err := io.WriteString(c, q); err != nil {
			t.Fatal(err)
		}
		s, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a, b := bufio.NewReader(ours), bufio.NewReader(mine)
	for _, q := range []string{`{"method":"Words.Count","params":["a b"],"id":1}`, `{"method":"Words.Upper","params":["a <b>"],"id":{"x":[1.50,null]}}`, `{"id":"seven","params":[" "],"method":"Words.Count"}`,
		`{"method":"Words.Count","id":9}`} {
		if got, want := line(ours, a, q), line(mine, b, q); got != want {
			t.Errorf("%s: answered %q, and Go %q", q, got, want)
		}
	}
	var last struct{ Error any }
	if json.Unmarshal([]byte(line(ours, a, `{"method":"Words.Nine","params":["a"],"id":2}`)), &last); last.Error != `no method "Words.Nine"` {
		t.Errorf("the last question: %v", last.Error)
	}
	ours.Close()
	if err := cmd.Wait(); err != nil {
		t.Errorf("after two connections: %v", err)
	}
}
