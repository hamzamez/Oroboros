package build

import (
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
)

// THIS MACHINE'S IPV4 (examples/win/network.oro): each address of an interface that is up, as Go's net has it, with its mask and its interface, once, and no other of such an interface; and a
// listener this test opens at 127.0.0.1, by this process.
func TestTheNetworksAddressesAreGos(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	is, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	want, up := map[string]bool{}, map[string]bool{}
	for _, i := range is {
		if i.Flags&net.FlagUp == 0 {
			continue
		}
		up[fmt.Sprint(i.Index)] = true
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				ones, _ := n.Mask.Size()
				want[fmt.Sprintf("address %s/%d on %d", n.IP, ones, i.Index)] = true
			}
		}
	}
	if len(want) == 0 {
		t.Fatal("Go finds no address")
	}
	waits := fmt.Sprintf("waits %s by %d", l.Addr(), os.Getpid())
	for _, target := range []string{"windows", "windows32"} {
		said := map[string]int{}
		for _, s := range strings.Split(strings.TrimSpace(winRun(t, "network", target, ".")), "\n") {
			said[s]++
			if _, on, ok := strings.Cut(s, " on "); ok && up[on] && !want[s] {
				t.Errorf("%s: an address of an interface that is up, and not by Go: %s", target, s)
			}
		}
		for w := range want {
			if said[w] != 1 {
				t.Errorf("%s: %q is said %d times", target, w, said[w])
			}
		}
		if said[waits] != 1 {
			t.Errorf("%s: %q is said %d times", target, waits, said[waits])
		}
	}
}
