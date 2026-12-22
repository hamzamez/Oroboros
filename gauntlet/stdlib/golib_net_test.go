package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// THE NETWORK'S HALF OF GO'S LIBRARY AND WHAT IT STANDS ON (golib-net-2026-12-22): the rows of the declarations made there. A name the
// survey does not generate is exempt with its reason; everything else of a module is compared with the host's own.

const (
	fieldRead  = "a field read, the struct's projection; the survey generates its literal, not its projections"
	fieldWrite = "a field written, which the survey does not generate"
	conversion = "one of Go's conversions of a named type, which the survey does not generate"
	entryOf    = "the struct itself, an element of a table the host answers, whose fields are read and which has no method"
)

// exempting is one reason for each of some names, "module.name" each.
func exempting(m map[string]string, why, module, names string) {
	for _, n := range strings.Fields(names) {
		m[module+"."+n] = why
	}
}

func init() {
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "context.oro",
		modules: []string{"go/context", "go/context/CancelFunc", "go/context/CancelCauseFunc"}, partial: true,
		exempt: map[string]string{
			"go/context.WithValue":       "a function over Go's `any`, which the survey does not generate",
			"go/context/CancelFunc":      "a host's function value and its application, f(), which is no name of the package's",
			"go/context/CancelCauseFunc": "a host's function value and its application, f(cause), which is no name of the package's",
		},
		ifaces: []string{"go/context/Context"}})

	n := map[string]string{
		"go/net/InterfaceEntry": entryOf,
		"go/net/IPAddrEntry":    entryOf,
		"go/net/Dialer.zero":    "the zero Dialer, new(net.Dialer): the survey generates the literal with every field",
		"go/net/Buffers.of":     conversion,
		"go/net/Flags.bits":     conversion,
	}
	exempting(n, conversion, "go/net", "IPOf IPMaskOf HardwareAddrOf")
	exempting(n, conversion, "go/net/IP", "bytes")
	exempting(n, conversion, "go/net/IPMask", "bytes")
	exempting(n, conversion, "go/net/HardwareAddr", "bytes")
	exempting(n, fieldWrite, "go/net/Dialer", "SetTimeout SetDeadline SetLocalAddr SetFallbackDelay SetKeepAlive SetKeepAliveConfig SetResolver")
	for module, names := range map[string]string{
		"TCPAddr": "IP Port Zone", "UDPAddr": "IP Port Zone", "IPAddr": "IP Zone", "UnixAddr": "Name Net", "IPNet": "IP Mask",
		"Interface": "Index MTU Name HardwareAddr Flags", "MX": "Host Pref", "NS": "Host", "SRV": "Target Port Priority Weight",
		"OpError": "Op Net Source Addr", "DNSError": "Err Name Server IsNotFound IsTimeout IsTemporary", "AddrError": "Err Addr",
		"ParseError": "Type Text",
	} {
		exempting(n, fieldRead, "go/net/"+module, names)
	}
	modules := []string{"go/net"}
	for _, m := range strings.Fields("Dialer ListenConfig KeepAliveConfig TCPConn UDPConn IPConn UnixConn TCPListener UnixListener TCPAddr UDPAddr IPAddr " +
		"IPAddrEntry UnixAddr IP IPMask IPNet HardwareAddr Interface InterfaceEntry Flags Buffers Resolver MX NS SRV OpError DNSError DNSConfigError " +
		"AddrError ParseError UnknownNetworkError InvalidAddrError") {
		modules = append(modules, "go/net/"+m)
	}
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "net.oro", modules: modules, partial: true, exempt: n,
		ifaces: []string{"go/net/Addr", "go/net/Conn", "go/net/PacketConn", "go/net/Listener", "go/net/Error"}})
}

// axiomsProgram is a Go package that assigns a value of each set to each set an axiom says it lies in, `var _ io.Reader = *new(*net.TCPConn)`:
// Go's compiler takes it iff every one holds. A file for each pair of modules, since two packages may have one name (crypto/rand and
// math/rand). It answers how many axioms there are.
func axiomsProgram(tg *emit.Target) (map[string]string, int) {
	type module struct{ sub, up string }
	files, n := map[module][]string{}, 0
	spelled := func(set string) (host, imports string, ok bool) {
		mod := set[:max(strings.LastIndex(set, "."), 0)]
		host, ok = tg.Types[set]
		if strings.Contains(host, ".") {
			imports = strings.TrimPrefix(mod, "go/")
		}
		return host, imports, ok && strings.HasPrefix(mod, "go/") && !strings.Contains(host, "${")
	}
	for sub, ups := range tg.Implements {
		for _, up := range ups {
			s, si, ok := spelled(sub)
			u, ui, also := spelled(up)
			if up == "error" {
				u, ui, also = "error", "", true
			}
			if ok && also {
				at := module{si, ui}
				files[at] = append(files[at], fmt.Sprintf("var _ %s = *new(%s)\n", u, s))
				n++
			}
		}
	}
	out := map[string]string{"main.go": "package main\n\nfunc main() {}\n"}
	for at, body := range files {
		imports := ""
		for _, p := range slices.Compact([]string{at.sub, at.up}) {
			if p != "" {
				imports += fmt.Sprintf("import %q\n", p)
			}
		}
		sort.Strings(body)
		out[fmt.Sprintf("a%d.go", len(out))] = "package main\n\n" + imports + strings.Join(body, "")
	}
	return out, n
}

// EVERY AXIOM OF A HAND FILE IS GO'S (golib-net-2026-12-22): `axiom S ⊆ T` lets a value go where a T is wanted with no conversion
// written, so a false one is a program Go refuses. The survey confirms its own and nothing read the hand files'. THE FAULT: an axiom
// that is false, of two types that are.
func TestEveryAxiomOfTheHandLayerIsGos(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	compiles := func(files map[string]string) (string, bool) {
		dir, args := t.TempDir(), []string{"vet"}
		for name, src := range files {
			f := filepath.Join(dir, name)
			if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			args = append(args, f)
		}
		out, err := exec.Command("go", args...).CombinedOutput()
		return string(out), err == nil
	}
	files, n := axiomsProgram(tg)
	if n < 200 {
		t.Fatalf("%d axioms read: the check reads almost nothing", n)
	}
	if out, ok := compiles(files); !ok {
		t.Errorf("an axiom of the hand layer that is not Go's:\n%s", out)
	}
	files["planted.go"] = "package main\n\nimport \"net\"\n\nvar _ net.Conn = *new(*net.TCPAddr)\n"
	if _, ok := compiles(files); ok {
		t.Error("planted: an address said to be a connection was accepted")
	}
}
