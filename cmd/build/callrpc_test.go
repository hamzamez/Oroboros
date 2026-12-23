package build

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"path/filepath"
	"strings"
	"testing"
)

// Books is what the server of this test serves: a method of a struct, one of a text, and one that fails.
type Books struct{}

type Order struct {
	Title  string
	Copies int
	Tags   []string
}

func (Books) Double(o Order, r *Order) error {
	*r = Order{Title: strings.ToUpper(o.Title), Copies: 2 * o.Copies, Tags: append(o.Tags, "seen")}
	return nil
}
func (Books) Len(s string, n *int) error  { *n = len(s); return nil }
func (Books) Lost(s string, n *int) error { return errors.New("no book of the name " + s) }

// examples/net/callrpc.oro ASKS A GO SERVER ON THIS MACHINE, and prints what Go's own client of the same call answers, as JSON
// (targets/go/net/rpc.oro, jsonrpc.oro; golib-net-2026-12-22). The server is Go's, since a service is a value with methods, which no program here has.
func TestCallrpc(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "callrpc.exe")
	if err := run("../../targets", "../../examples/net/callrpc.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	srv := rpc.NewServer()
	if err := srv.Register(Books{}); err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go srv.ServeCodec(jsonrpc.NewServerCodec(c))
		}
	}()
	for _, c := range []struct{ method, arg string }{
		{"Books.Double", `{"Title":"go","Copies":21,"Tags":["a","b"]}`},
		{"Books.Double", `{}`},
		{"Books.Len", `"héllo"`},
	} {
		var x, y any
		if err := json.Unmarshal([]byte(c.arg), &x); err != nil {
			t.Fatal(err)
		}
		client, err := jsonrpc.Dial("tcp", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		if err := client.Call(c.method, x, &y); err != nil {
			t.Fatal(err)
		}
		client.Close()
		want, _ := json.Marshal(y)
		if got := output(t, exe, "", l.Addr().String(), c.method, c.arg); got != string(want)+"\n" {
			t.Errorf("%s %s printed %q, want %q", c.method, c.arg, got, want)
		}
	}
	for _, c := range []struct {
		args   []string
		status int
		says   string
	}{
		{[]string{l.Addr().String(), "Books.Lost", `"x"`}, 1, "callrpc: the server answered: no book of the name x\n"},
		{[]string{l.Addr().String(), "Books.None"}, 1, "callrpc: the server answered: rpc: can't find method Books.None\n"},
		{[]string{l.Addr().String(), "Books.Len", `{`}, 1, "callrpc: the argument: unexpected end of JSON input\n"},
		{[]string{l.Addr().String()}, 2, "use: callrpc ADDRESS SERVICE.METHOD [JSON]\n"},
	} {
		cmd := program(exe, c.args...)
		var errs bytes.Buffer
		cmd.Stderr = &errs
		cmd.Run()
		if got := cmd.ProcessState.ExitCode(); got != c.status || errs.String() != c.says {
			t.Errorf("%v: status %d, said %q; want %d, %q", c.args[1:], got, errs.String(), c.status, c.says)
		}
	}
}
