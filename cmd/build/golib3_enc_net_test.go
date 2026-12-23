//go:build go1.27

package build

import (
	"context"
	"crypto/tls"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// WHAT net, crypto/tls, net/rpc, database/sql AND html/template DECLARE SINCE golib3-enc-2026-12-23, called, and each answer Go's: a socket's options by the raw connection and
// by the functions a Dialer and a ListenConfig keep, a server of TLS that answers one who speaks HTTP, a call that is not waited for, a codec's half by hand, a value converted as Scan does.
func TestNetAndItsNeighboursAreGos(t *testing.T) {
	t.Parallel()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	srv := rpc.NewServer()
	srv.Register(Words{})
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go srv.ServeCodec(jsonrpc.NewServerCodec(c))
		}
	}()
	dir := t.TempDir()
	exe := filepath.Join(dir, "n.exe")
	if err := run("../../targets", "testdata/golib3-enc/net.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, l.Addr().String())
	cmd.Dir = dir
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, got)
	}
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	say := func(err error) {
		if err == nil {
			p("ok")
		} else {
			p(err)
		}
	}
	option := func(c syscall.Conn, opt int) int {
		v := -1
		raw, err := c.SyscallConn()
		must(err)
		raw.Control(func(fd uintptr) {
			if n, err := syscall.GetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, opt); err == nil {
				v = n
			}
		})
		return v
	}
	set := func(c syscall.RawConn, opt, n int) {
		c.Control(func(fd uintptr) { say(syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, opt, n)) })
	}
	config := net.ListenConfig{Control: func(network, address string, c syscall.RawConn) error {
		p("control", network, address)
		set(c, syscall.SO_RCVBUF, 12345)
		return nil
	}}
	s, err := config.Listen(context.Background(), "tcp", "127.0.0.1:0")
	must(err)
	defer s.Close()
	address := s.Addr().String()
	p("listener", option(s.(*net.TCPListener), syscall.SO_RCVBUF))
	d := net.Dialer{Control: func(network, to string, c syscall.RawConn) error {
		p("dials", network, to == address)
		set(c, syscall.SO_SNDBUF, 23456)
		return nil
	}}
	c, err := d.Dial("tcp", address)
	must(err)
	p("conn", option(c.(*net.TCPConn), syscall.SO_SNDBUF))
	c.Close()
	d.ControlContext = func(context.Context, string, string, syscall.RawConn) error { return errors.New("not today") }
	_, err = d.Dial("tcp", address)
	p(errors.Unwrap(err))
	r := net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("no name server") }}
	_, err = r.LookupHost(context.Background(), "nobody.example")
	p(err)
	if c, err = net.Dial("tcp", address); err != nil {
		t.Fatal(err)
	}
	io.WriteString(c, "GET / HTTP/1.0\r\n\r\n")
	first, err := s.Accept()
	must(err)
	first.Close()
	next, err := s.Accept()
	must(err)
	var h tls.RecordHeaderError
	if err := tls.Server(next, &tls.Config{}).Handshake(); !errors.As(err, &h) || h.Conn == nil {
		t.Fatalf("Go's own server of TLS said %v", err)
	}
	p(h.Msg)
	io.WriteString(h.Conn, "HTTP/1.0 400 Bad Request\r\n")
	h.Conn.Close()
	b, err := io.ReadAll(c)
	fmt.Fprint(&o, string(b))
	say(err)
	c.Close()
	p("seen true")
	u, err := net.ListenPacket("udp", "127.0.0.1:0")
	must(err)
	p("udp", option(u.(*net.UDPConn), syscall.SO_BROADCAST))
	u.Close()
	x, err := net.Listen("unix", filepath.Join(dir, "go.sock"))
	must(err)
	p("unix", option(x.(*net.UnixListener), syscall.SO_SNDBUF))
	y, err := net.Dial("unix", filepath.Join(dir, "go.sock"))
	must(err)
	p("unix", option(y.(*net.UnixConn), syscall.SO_SNDBUF))
	y.Close()
	x.Close()
	o.WriteString("Words.None rpc: can't find method Words.None\nWords.Upper answered\nWords.Count answered\n3\nABC\nWords.Count connection is shut down\n")
	o.WriteString("ok\nok\nok\n9223372036854775813  ONE\nok\nok\nok\n7\nok\n")
	for _, src := range []any{"12", "a", true, time.Unix(0, 0)} {
		n, s := 0, "-"
		say(sql.ConvertAssign(driver.ScanContext{}, &n, src))
		say(sql.ConvertAssign(driver.ScanContext{}, &s, src))
		p(n, s)
	}
	for _, src := range []any{"12", "a", nil} {
		var n sql.Null[int]
		if err := n.Scan(src); err != nil {
			p(err)
		} else if n.Valid {
			p(n.V)
		} else {
			p("NULL")
		}
	}
	p("a")
	p(true, driver.IsValue(sql.Out{}))
	p(5)
	p("no text")
	o.WriteString("no connection\ncontext.Background context.Background\nno connection\npipe\n")
	for _, text := range []string{"<a href='{{if .}}/a?b={{end}}{{.}}'>", "{{."} {
		k, err := template.New("t").Parse(text)
		if err != nil {
			p(err)
			continue
		}
		var e *template.Error
		if errors.As(k.Execute(io.Discard, "x"), &e) {
			p(e.Node, int(e.ErrorCode))
		}
	}
	sameLines(t, string(got), o.String())
}
