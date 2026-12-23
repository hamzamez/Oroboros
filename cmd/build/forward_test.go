package build

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// examples/net/forward.oro CARRIES BOTH WAYS AND EACH END (golib-system-2026-12-23): 16 clients at once send to an echo that answers only when it has been told that all is
// sent, so an end not carried across would hang it; what comes back is what went. One client is still connected when the time is over: its connection is closed, and the counts are said.
func TestForwardCarriesBothWays(t *testing.T) {
	t.Parallel()
	exe := builtFile(t, "../../examples/net/forward.oro")
	echo, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				if b, err := io.ReadAll(c); err == nil {
					c.Write(b)
				}
			}()
		}
	}()
	cmd := program(exe, "-for", "1500ms", "127.0.0.1:0", echo.Addr().String())
	errs, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	said := bufio.NewReader(errs)
	addr, err := said.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	addr = strings.TrimSpace(addr)
	idle, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer idle.Close()
	var g sync.WaitGroup
	sent := 0
	for i := range 16 {
		text := bytes.Repeat([]byte{byte(i)}, 1000*i*i)
		sent += len(text)
		g.Go(func() {
			c, err := net.Dial("tcp", addr)
			if err != nil {
				t.Error(err)
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(20 * time.Second))
			c.Write(text)
			c.(*net.TCPConn).CloseWrite()
			if got, err := io.ReadAll(c); err != nil || !bytes.Equal(got, text) {
				t.Errorf("client %d: %v, %d bytes of %d", i, err, len(got), len(text))
			}
		})
	}
	g.Wait()
	idle.SetDeadline(time.Now().Add(20 * time.Second))
	if n, err := idle.Read(make([]byte, 1)); err == nil {
		t.Errorf("the idle client read %d bytes", n)
	} else if x, ok := err.(net.Error); ok && x.Timeout() {
		t.Error("the idle client's connection was not closed")
	}
	rest, _ := io.ReadAll(said)
	if err := cmd.Wait(); err != nil {
		t.Errorf("%v", err)
	}
	if want := fmt.Sprintf("17 connections, %d bytes\n", 2*sent); string(rest) != want {
		t.Errorf("said %q, want %q", rest, want)
	}
}
