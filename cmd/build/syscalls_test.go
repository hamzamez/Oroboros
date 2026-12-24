package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// THE SYSTEM'S CALLS ANSWER WHAT GO'S DO (targets/go/syscall.oro; golib-system-2026-12-23), in a folder of the test's own: a folder made, made again, renamed, dated and taken away, a time in its
// two forms, and a listener's options asked and set through the descriptor it lends.
func TestSyscallIsGos(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(syscallSource), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := program(builtFile(t, path))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	there, gone := syscall.Mkdir(dir, 0o700), syscall.Rmdir(filepath.Join(dir, "nosuch"))
	var want strings.Builder
	say := func(a ...any) { fmt.Fprintln(&want, a...) }
	say(dir)
	say(true, true, syscall.Getpagesize(), syscall.Getuid(), syscall.ImplementsGetwd, syscall.SocketDisableIPv6)
	say("ok")
	say(there)
	say("ok\nok\ndated\nok")
	say(gone)
	say(-1)
	say(gone)
	v, s := syscall.NsecToTimeval(-1234567890), syscall.NsecToTimespec(1234567890123)
	vs, vn := v.Unix()
	ts, tn := s.Unix()
	say(v.Nano(), vs, vn, syscall.TimespecToNsec(s), ts, tn)
	say("ok\ntrue")
	say(3)
	say(syscall.EINVAL)
	say(uint32(syscall.EISCONN), syscall.SO_RCVBUF, syscall.SOCK_STREAM, syscall.O_CREAT, syscall.S_IFDIR, syscall.ENOTEMPTY.Error())
	say(0)
	say(12345)
	if string(out) != want.String() {
		t.Errorf("printed\n%swant\n%s", out, want.String())
	}
}

const syscallSource = `use go
use go/fmt
use go/net
use go/syscall/Conn
use go/os as gos
use go/syscall
use go/syscall/Errno
use go/syscall/RawConn
use go/syscall/Timespec
use go/syscall/Timeval
use result
fn say(r) { case r { result.'ok(_) -> fmt.Println("ok"); result.'err(e) -> fmt.Println(e) } }
// the option, and what came of asking for it
fn option(c, level, opt) {
    var v := 0 - 1
    r = RawConn.Control(c, fn(fd) { case syscall.GetsockoptInt(fd, level, opt) { result.'ok(n) -> { v := n }; result.'err(_) -> () } })
    ignore(r)
    v
}
export fn main() {
    case syscall.Getwd() { result.'ok(d) -> fmt.Println(d); result.'err(e) -> fmt.Println(e) }
    fmt.Println(syscall.Getpid() == gos.Getpid(), syscall.Getppid() == gos.Getppid(), syscall.Getpagesize(), syscall.Getuid(), syscall.ImplementsGetwd(), syscall.SocketDisableIPv6())
    say(syscall.Mkdir("d", 448))
    say(syscall.Mkdir("d", 448))
    say(syscall.Rename("d", "e"))
    say(syscall.UtimesNano("e", array { syscall.NsecToTimespec(1000000000000000100), syscall.NsecToTimespec(1000000000000000100) }))
    case gos.Stat("e") { result.'ok(i) -> fmt.Println("dated"); result.'err(e) -> fmt.Println(e) }
    say(syscall.Rmdir("e"))
    say(syscall.Unlink("e"))
    var b := array { 0 : _ ∈ 0..99 }
    (n, r) = syscall.Readlink("nosuch", b)
    fmt.Println(n)
    say(r)
    t = syscall.NsecToTimeval(-1234567890)
    (vs, vn) = Timeval.Unix(t)
    (ts, tn) = Timespec.Unix(syscall.NsecToTimespec(1234567890123))
    fmt.Println(Timeval.Nano(t), vs, vn, syscall.TimespecToNsec(syscall.NsecToTimespec(1234567890123)), ts, tn)
    (now, got) = syscall.Gettimeofday(out syscall.Timeval)
    say(got)
    fmt.Println(Timeval.Nano(now) > 0)
    case syscall.ByteSliceFromString("ab") { result.'ok(s) -> fmt.Println(len(s)); result.'err(e) -> fmt.Println(e) }
    case syscall.ByteSliceFromString("a\u{0}b") { result.'ok(s) -> fmt.Println(len(s)); result.'err(e) -> fmt.Println(e) }
    fmt.Println(syscall.EISCONN(), syscall.` + "`SO_RCVBUF`" + `(), syscall.` + "`SOCK_STREAM`" + `(), syscall.` + "`O_CREAT`" + `(), syscall.` + "`S_IFDIR`" + `, Errno.Error(syscall.ErrnoOf(syscall.ENOTEMPTY())))
    case net.Listen("tcp", "127.0.0.1:0") { result.'err(e) -> ignore(fmt.Println(e)); result.'ok(l) -> case go.as(go.Value, syscall.Conn)(l) { 'none -> (); 'some(tl) -> case Conn.SyscallConn(tl) {
        result.'err(e) -> ignore(fmt.Println(e))
        result.'ok(c) -> {
            fmt.Println(option(c, syscall.` + "`SOL_SOCKET`" + `(), syscall.` + "`SO_KEEPALIVE`" + `()))
            ignore(RawConn.Control(c, fn(fd) { ignore(syscall.SetsockoptInt(fd, syscall.` + "`SOL_SOCKET`" + `(), syscall.` + "`SO_RCVBUF`" + `(), 12345)) }))
            fmt.Println(option(c, syscall.` + "`SOL_SOCKET`" + `(), syscall.` + "`SO_RCVBUF`" + `()))
        } } } }
}
`
