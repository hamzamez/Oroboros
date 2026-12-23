package build

import (
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// GO WRITES A NETIP VALUE INTO A CELL (targets/go/net/netip.oro; golib-net-2026-12-22): each unmarshaler on what its marshaler wrote, and on what is
// none, where a text leaves the zero value and bytes leave what was there. The reference is the same calls in Go.
func TestNetipIsUnmarshaledIntoACell(t *testing.T) {
	t.Parallel()
	src := `use go
use go/fmt
use go/net/netip
use go/net/netip/Addr
use go/net/netip/Prefix
use go/net/netip/AddrPort
use result

fn ok?(r) { case r { result.'ok(u) -> true; result.'err(e) -> false } }

export fn main() {
    var a := netip.IPv4Unspecified()
    var p := netip.PrefixFrom(a, 0)
    var q := netip.AddrPortFrom(a, 1)
    e = Addr.UnmarshalText(a, go.bytes_of_string("fe80::1%z"))
    fmt.Println(ok?(e), Addr.String(a))
    f = Addr.UnmarshalBinary(a, array { 1, 2, 3 })
    fmt.Println(ok?(f), Addr.String(a))
    g = Addr.UnmarshalBinary(a, array { 1, 2, 3, 4 })
    fmt.Println(ok?(g), Addr.String(a))
    h = Addr.UnmarshalText(a, go.bytes_of_string("nowhere"))
    fmt.Println(ok?(h), Addr.String(a), Addr.IsValid(a))
    i = Prefix.UnmarshalText(p, go.bytes_of_string("10.0.0.0/8"))
    fmt.Println(ok?(i), Prefix.String(p))
    j = Prefix.UnmarshalBinary(p, array { 10, 1, 0, 0, 16 })
    fmt.Println(ok?(j), Prefix.String(p))
    k = Prefix.UnmarshalBinary(p, array { 10, 1, 0, 0, 77 })
    fmt.Println(ok?(k), Prefix.String(p), Prefix.IsValid(p))
    l = AddrPort.UnmarshalText(q, go.bytes_of_string("[::1]:80"))
    fmt.Println(ok?(l), AddrPort.String(q))
    m = AddrPort.UnmarshalBinary(q, array { 7 })
    fmt.Println(ok?(m), AddrPort.String(q))
    n = AddrPort.UnmarshalBinary(q, array { 127, 0, 0, 1, 1, 2 })
    fmt.Println(ok?(n), AddrPort.String(q))
}
`
	dir := t.TempDir()
	path, exe := filepath.Join(dir, "unmarshal.oro"), filepath.Join(dir, "unmarshal.exe")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	var want strings.Builder
	say := func(a ...any) { fmt.Fprintln(&want, a...) }
	var a netip.Addr
	var p netip.Prefix
	var q netip.AddrPort
	say(a.UnmarshalText([]byte("fe80::1%z")) == nil, a)
	say(a.UnmarshalBinary([]byte{1, 2, 3}) == nil, a)
	say(a.UnmarshalBinary([]byte{1, 2, 3, 4}) == nil, a)
	say(a.UnmarshalText([]byte("nowhere")) == nil, a, a.IsValid())
	say(p.UnmarshalText([]byte("10.0.0.0/8")) == nil, p)
	say(p.UnmarshalBinary([]byte{10, 1, 0, 0, 16}) == nil, p)
	say(p.UnmarshalBinary([]byte{10, 1, 0, 0, 77}) == nil, p, p.IsValid())
	say(q.UnmarshalText([]byte("[::1]:80")) == nil, q)
	say(q.UnmarshalBinary([]byte{7}) == nil, q)
	say(q.UnmarshalBinary([]byte{127, 0, 0, 1, 1, 2}) == nil, q)
	if got := output(t, exe, ""); got != want.String() {
		t.Errorf("printed\n%swant\n%s", got, want.String())
	}
}
