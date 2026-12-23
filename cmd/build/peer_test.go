package build

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// SYSCALL'S RECORDS, and the calls that take them, answer what they do in Go: the two ends of a connection on 127.0.0.1, how long its close waits, a group that is none, an address
// asked of a socket that has one, and a process begun with no owner, the program itself. The processes' numbers and the ports are not compared.
func TestSyscallsRecordsAreGos(t *testing.T) {
	t.Parallel()
	exe := builtFile(t, "testdata/golib-tools/peer.oro")
	out, err := program(exe, exe).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	var want strings.Builder
	say := func(a ...any) { fmt.Fprintln(&want, a...) }
	ok := func(what string, err error) {
		if err != nil {
			say(what, err)
		} else {
			say(what, "ok")
		}
	}
	addr := func(what string, a syscall.Sockaddr, err error) {
		if err != nil {
			say(what, err)
		} else if x, is := a.(*syscall.SockaddrInet4); is {
			say(what, x.Port)
			say(x.Addr[:])
		} else {
			t.Errorf("%s: %T", what, a)
		}
	}
	asked := func(c syscall.Conn) {
		raw, err := c.SyscallConn()
		if err != nil {
			t.Fatal(err)
		}
		raw.Control(func(fd uintptr) {
			h := syscall.Handle(fd)
			a, err := syscall.Getsockname(h)
			addr("own", a, err)
			a, err = syscall.Getpeername(h)
			addr("other", a, err)
			ok("linger", syscall.SetsockoptLinger(h, syscall.SOL_SOCKET, syscall.SO_LINGER, &syscall.Linger{Onoff: 1, Linger: 5}))
			n, err := syscall.GetsockoptInt(h, syscall.SOL_SOCKET, syscall.SO_LINGER)
			if err != nil {
				t.Error(err)
			}
			say(n)
			ok("group", syscall.SetsockoptIPMreq(h, syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, &syscall.IPMreq{Multiaddr: [4]byte{1, 2, 3, 4}, Interface: [4]byte{127, 0, 0, 1}}))
			ones := syscall.IPv6Mreq{Interface: 1}
			for i := range ones.Multiaddr {
				ones.Multiaddr[i] = 1
			}
			ok("group", syscall.SetsockoptIPv6Mreq(h, syscall.IPPROTO_IPV6, syscall.IPV6_JOIN_GROUP, &ones))
			ok("bind", syscall.Bind(h, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}))
		})
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	asked(l.(syscall.Conn))
	c, err := net.Dial("tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	asked(c.(syscall.Conn))
	say("made 80 3\n[0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15]\nmade a.sock\n1 7\n97")
	say(syscall.EINVAL)
	say("child a b c hello\nended 3\ntrue true\nclosed ok")
	_, _, err = syscall.StartProcess(exe, []string{"child"}, &syscall.ProcAttr{})
	ok("no files", err)
	port := regexp.MustCompile(`(own|other) \d+`)
	sameLines(t, port.ReplaceAllString(string(out), "$1 PORT"), port.ReplaceAllString(want.String(), "$1 PORT"))
	if ends := port.FindAllString(string(out), -1); len(ends) != 3 || strings.Fields(ends[0])[1] != strings.Fields(ends[2])[1] {
		t.Errorf("the connection's other end is the listener's own: %q", ends)
	}
}
