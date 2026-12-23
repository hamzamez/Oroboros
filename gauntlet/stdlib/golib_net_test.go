package stdlib

import (
	"fmt"
	"go/build"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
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
	overAny    = "a function over Go's `any`, which the survey does not generate"
	zeroOf     = "a type's zero value, new(T), which the survey does not generate for a struct of no exported field"
	duringCall = "a callback during the call (ADR 0143): the survey generates no function-typed parameter"
	noValue    = "a call of nothing that answers nothing, which the survey does not generate"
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
		modules: []string{"go/context", "go/context/CancelFunc", "go/context/CancelCauseFunc", "go/context/StopFunc"}, partial: true,
		exempt: map[string]string{
			"go/context.WithValue":       "a function over Go's `any`, which the survey does not generate",
			"go/context/CancelFunc":      "a host's function value and its application, f(), which is no name of the package's",
			"go/context.AfterFunc":       keptFunc,
			"go/context/StopFunc":        "a host's function value and its application, stop(), which is no name of the package's",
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
	exempting(n, keptFunc, "go/net/Dialer", "SetControl SetControlContext")
	exempting(n, keptFunc, "go/net/ListenConfig", "SetControl")
	exempting(n, keptFunc, "go/net/Resolver", "SetDial")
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

	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "net/smtp.oro",
		modules: []string{"go/net/smtp", "go/net/smtp/Client"}, partial: true,
		exempt: map[string]string{"go/net/smtp/Client.Text": aFieldRead, "go/net/smtp.NewServerInfo": "a *ServerInfo of its fields, what Auth.Start takes: the survey's literal is the value"},
		ifaces: []string{"go/net/smtp/Auth"}})

	n = map[string]string{
		"go/sync/Once":      "Do alone, a callback during the call (ADR 0143): the survey generates no function-typed parameter",
		"go/sync/Pool":      overAny,
		"go/sync/Locker":    "an interface of two methods with no result, where the interfaces' check plants a result dropped: Go compiles both templates below",
		"go/sync/Map.Range": duringCall,
	}
	exempting(n, keptFunc, "go/sync", "OnceFunc OnceValue OnceValues")
	exempting(n, keptFunc, "go/sync/WaitGroup", "Go")
	exempting(n, zeroOf, "go/sync", "NewMap NewOnce NewPool NewMutex NewRWMutex NewWaitGroup")
	exempting(n, overAny, "go/sync/Map", "Load Store LoadOrStore LoadAndDelete Delete Swap CompareAndSwap CompareAndDelete")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "sync.oro",
		modules: strings.Fields("go/sync go/sync/Map go/sync/Mutex go/sync/RWMutex go/sync/WaitGroup go/sync/Cond go/sync/Once go/sync/Pool go/sync/Locker"),
		partial: true, exempt: n})

	n = map[string]string{"go/sync/atomic/Value": overAny, "go/sync/atomic/Uintptr": ofAnAddress, "go/sync/atomic/Pointer": ofAParameter}
	exempting(n, zeroOf, "go/sync/atomic", "NewBool NewInt32 NewInt64 NewUint32 NewUint64 NewValue NewUintptr NewPointer")
	exempting(n, "a cell with no type of its own, new(int32(v)), which the functions over a pointer are given", "go/sync/atomic", "NewInt32Addr NewInt64Addr NewUint32Addr NewUint64Addr NewUintptrAddr")
	exempting(n, ofAnAddress, "go/sync/atomic", "AddUintptr AndUintptr CompareAndSwapUintptr LoadUintptr OrUintptr StoreUintptr SwapUintptr")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "sync/atomic.oro",
		modules: strings.Fields("go/sync/atomic go/sync/atomic/Bool go/sync/atomic/Int32 go/sync/atomic/Int64 go/sync/atomic/Uint32 go/sync/atomic/Uint64 go/sync/atomic/Uintptr go/sync/atomic/Pointer go/sync/atomic/Value"),
		partial: true, exempt: n})

	n = map[string]string{
		"go/database/sql.Named":            overAny,
		"go/database/sql.IsolationLevelOf": conversion,
		"go/database/sql.NewTxOptions":     "a *TxOptions of its fields, what BeginTx takes: the survey's literal is the value",
	}
	exempting(n, fieldRead, "go/database/sql/DBStats",
		"MaxOpenConnections OpenConnections InUse Idle WaitCount MaxIdleClosed MaxIdleTimeClosed MaxLifetimeClosed WaitDuration")
	for _, t := range strings.Fields("Bool Byte Float64 Int16 Int32 Int64 String Time") {
		n["go/database/sql/Null"+t+".get"] = "its two fields as an Option, the value where Valid says it is one"
		n["go/database/sql/Null"+t+".Of"] = "the struct's literal, its value field first and named v"
		n["go/database/sql/Null"+t+".Scan"] = "a method that writes the value it is called on, as the function it computes: the survey's is on a pointer"
	}
	n["go/database/sql/Null"] = "its two fields as an Option, over a type parameter: the survey generates no generic function"
	exempting(n, "a function over a list of Go's `any`, which the survey does not generate", "go/database/sql/DB", "Exec ExecContext Query QueryContext QueryRow QueryRowContext")
	exempting(n, "a function over a list of Go's `any`, which the survey does not generate", "go/database/sql/Tx", "Exec ExecContext Query QueryContext QueryRow QueryRowContext")
	exempting(n, "a function over a list of Go's `any`, which the survey does not generate", "go/database/sql/Stmt", "Exec ExecContext Query QueryContext QueryRow QueryRowContext")
	exempting(n, "a function over a list of Go's `any`, which the survey does not generate", "go/database/sql/Conn", "ExecContext QueryContext QueryRowContext")
	exempting(n, "a function over a list of Go's `any`, which the survey does not generate", "go/database/sql/Row", "Scan")
	exempting(n, "a function over a list of Go's `any`, which the survey does not generate", "go/database/sql/Rows", "Scan")
	exempting(n, "a callback during the call (ADR 0143): the survey generates no function-typed parameter", "go/database/sql/Conn", "Raw")
	exempting(n, "over reflect.Type or a pointer in Go's `any`, which the survey does not generate", "go/database/sql", "ConvertAssign")
	exempting(n, "a struct's literal of a pointer in an `any`, and its fields: Go compiles the templates", "go/database/sql/Out", "of In Dest")
	n["go/database/sql/RawBytes"] = "a slice of bytes and whether it is nil, a conversion and a comparison, which are no names of the package's"
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "database/sql.oro",
		modules: strings.Fields("go/database/sql go/database/sql/DB go/database/sql/Conn go/database/sql/Tx go/database/sql/Stmt go/database/sql/Row go/database/sql/Rows " +
			"go/database/sql/ColumnType go/database/sql/IsolationLevel go/database/sql/DBStats go/database/sql/NullBool go/database/sql/NullByte go/database/sql/NullFloat64 " +
			"go/database/sql/NullInt16 go/database/sql/NullInt32 go/database/sql/NullInt64 go/database/sql/NullString go/database/sql/NullTime go/database/sql/Null go/database/sql/RawBytes go/database/sql/Out"),
		partial: true, exempt: n, ifaces: []string{"go/database/sql/Result", "go/database/sql/Scanner"}})

	n = map[string]string{
		"go/database/sql/driver":                      "constants and variables of its own types, conversions and functions over Go's `any`: the survey generates none, and Go compiles each template below",
		"go/database/sql/driver/Null.ConvertValue":    overAny,
		"go/database/sql/driver/NotNull.ConvertValue": overAny,
	}
	exempting(n, fieldRead, "go/database/sql/driver/TxOptions", "Isolation ReadOnly")
	exempting(n, fieldRead, "go/database/sql/driver/NamedValue", "Name Ordinal Value")
	exempting(n, "a struct's literal with a field of Go's `any`, which the survey does not generate", "go/database/sql/driver/NamedValue", "Of")
	n["go/database/sql/driver/ScanContext"] = "the zero ScanContext, no query's: the survey generates no literal of a struct with no exported field"
	n["go/database/sql/driver/NamedValuePtr"] = "a pointer to a value, its making and its dereference, which the survey does not generate"
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "database/sql/driver.oro",
		modules: strings.Fields("go/database/sql/driver/Null go/database/sql/driver go/database/sql/driver/NotNull go/database/sql/driver/RowsAffected " +
			"go/database/sql/driver/TxOptions go/database/sql/driver/NamedValue go/database/sql/driver/NamedValuePtr go/database/sql/driver/ScanContext"),
		partial: true, exempt: n, ifaces: strings.Fields("go/database/sql/driver/Driver go/database/sql/driver/Connector go/database/sql/driver/Conn go/database/sql/driver/Stmt " +
			"go/database/sql/driver/Tx go/database/sql/driver/Rows go/database/sql/driver/Result go/database/sql/driver/ValueConverter " +
			"go/database/sql/driver/Pinger go/database/sql/driver/SessionResetter go/database/sql/driver/Validator go/database/sql/driver/ConnBeginTx go/database/sql/driver/ConnPrepareContext go/database/sql/driver/ExecerContext go/database/sql/driver/QueryerContext go/database/sql/driver/StmtExecContext go/database/sql/driver/StmtQueryContext go/database/sql/driver/NamedValueChecker go/database/sql/driver/DriverContext go/database/sql/driver/Valuer go/database/sql/driver/RowsColumnTypeDatabaseTypeName go/database/sql/driver/RowsColumnTypeLength go/database/sql/driver/RowsColumnTypeNullable go/database/sql/driver/RowsColumnTypeScanType go/database/sql/driver/RowsColumnTypePrecisionScale go/database/sql/driver/RowsNextResultSet go/database/sql/driver/RowsColumnScanner")})

	n = map[string]string{
		"go/runtime/debug.NoCrashOutput":   "SetCrashOutput of a nil file, which turns it off",
		"go/runtime/debug.NewCrashOptions": "the struct of no field, its one value",
		"go/runtime/debug.WriteHeapDump":   "a uintptr, which the survey does not generate: declared the integer it is, as os.File.Fd is",
		"go/runtime/debug.NewGCStats":      "a GCStats with room for n quantiles, which the survey's literal of six fields does not say",
	}
	exempting(n, noValue, "go/runtime/debug", "PrintStack FreeOSMemory")
	exempting(n, fieldRead, "go/runtime/debug/BuildInfo", "GoVersion Path Main Deps Settings")
	exempting(n, fieldRead, "go/runtime/debug/Module", "Path Version Sum Replace")
	exempting(n, fieldRead, "go/runtime/debug/BuildSetting", "Key Value")
	exempting(n, fieldRead, "go/runtime/debug/GCStats", "LastGC NumGC PauseTotal Pause PauseEnd PauseQuantiles")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "runtime/debug.oro",
		modules: strings.Fields("go/runtime/debug go/runtime/debug/BuildInfo go/runtime/debug/Module go/runtime/debug/BuildSetting go/runtime/debug/GCStats"),
		partial: true, exempt: n})

	n = map[string]string{
		"go/runtime.NewMemStats": zeroOf,
		"go/runtime.NoPC":        conversion,
		"go/runtime.KeepAlive":   overAny,
		"go/runtime.AddCleanup":  keptFunc, "go/runtime.SetFinalizer": keptFunc,
		"go/runtime/MemProfileRecord": ofACopy, "go/runtime/BlockProfileRecord": ofACopy, "go/runtime/StackRecord": ofACopy,
		"go/runtime.NoFinalizer":          "SetFinalizer of a nil function, which takes the last one away",
		"go/runtime/Pinner.Pin":           overAny,
		"go/runtime.NoMemProfileRecord":   zeroOf,
		"go/runtime.NoBlockProfileRecord": zeroOf,
		"go/runtime.NoStackRecord":        zeroOf,
		"go/runtime.NewPinner":            zeroOf,
		"go/runtime.MemProfileRate":       "a package VARIABLE; the survey generates functions, methods and constants",
		"go/runtime.SetMemProfileRate":    "a package VARIABLE written; the survey generates functions, methods and constants",
	}
	const ofAddresses = "a function of an address, Go's uintptr, which the survey does not generate"
	exempting(n, noValue, "go/runtime", "StopTrace GC SetDefaultGOMAXPROCS Gosched LockOSThread UnlockOSThread Goexit Breakpoint")
	exempting(n, ofAddresses, "go/runtime", "Callers Caller CallersFrames FuncForPC")
	exempting(n, ofAddresses, "go/runtime/Func", "Entry FileLine")
	exempting(n, fieldRead, "go/runtime/Frame", "Function File Line PC Entry Func")
	exempting(n, fieldRead, "go/runtime/MemStats", "Alloc TotalAlloc Sys Lookups Mallocs Frees HeapAlloc HeapSys HeapIdle HeapInuse HeapReleased HeapObjects StackInuse StackSys MSpanInuse MSpanSys MCacheInuse MCacheSys BuckHashSys GCSys OtherSys NextGC LastGC PauseTotalNs "+
		"PauseNs PauseEnd NumGC NumForcedGC GCCPUFraction Size SizeMallocs SizeFrees")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "runtime.oro",
		modules: strings.Fields("go/runtime go/runtime/Frames go/runtime/Frame go/runtime/Func go/runtime/MemStats go/runtime/Cleanup go/runtime/Pinner " +
			"go/runtime/PanicNilError go/runtime/TypeAssertionError"), partial: true, exempt: n,
		ifaces: []string{"go/runtime/Error"}})

	n = map[string]string{"go/runtime/metrics.NewSample": "a sample of a name alone, its value Go's zero: the survey's literal asks for the value"}
	exempting(n, fieldRead, "go/runtime/metrics/Description", "Name Description Kind Cumulative")
	exempting(n, fieldRead, "go/runtime/metrics/Sample", "Name Value")
	exempting(n, fieldRead, "go/runtime/metrics/Float64Histogram", "Counts Buckets")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "runtime/metrics.oro",
		modules: strings.Fields("go/runtime/metrics go/runtime/metrics/Description go/runtime/metrics/Sample go/runtime/metrics/Value go/runtime/metrics/Float64Histogram"),
		partial: true, exempt: n})

	n = map[string]string{
		"go/runtime/pprof.StopCPUProfile": noValue,
		"go/runtime/pprof.Do":             duringCall,
		"go/runtime/pprof.ForLabels":      duringCall,
		"go/runtime/pprof/Profile.Add":    overAny,
		"go/runtime/pprof/Profile.Remove": overAny,
	}
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "runtime/pprof.oro",
		modules: strings.Fields("go/runtime/pprof go/runtime/pprof/Profile"), partial: true, exempt: n})

	n = map[string]string{
		"go/runtime/trace.Stop":                    noValue,
		"go/runtime/trace.WithRegion":              duringCall,
		"go/runtime/trace.Logf":                    overAny,
		"go/runtime/trace.NewFlightRecorderConfig": "the struct of its two fields, a Duration as the integer it is",
	}
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "runtime/trace.oro",
		modules: strings.Fields("go/runtime/trace go/runtime/trace/Region go/runtime/trace/Task go/runtime/trace/FlightRecorder"), partial: true, exempt: n})
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "runtime/coverage.oro", modules: []string{"go/runtime/coverage"}})

	n = map[string]string{"go/net/rpc.Register": overAny, "go/net/rpc.RegisterName": overAny,
		"go/net/rpc/Server.Register": overAny, "go/net/rpc/Server.RegisterName": overAny,
		"go/net/rpc.HandleHTTP": noValue, "go/net/rpc.ErrShutdown": "a package variable", "go/net/rpc.DefaultServer": "a package variable",
		"go/net/rpc/Client.Call": "its reply is a pointer in an `any`, a cell of the program's here",
		"go/net/rpc/Client.Go":   "its reply is a pointer in an `any`, a memory of the Call's here, and its channel the Call's own",
		"go/net/rpc/ClientCodec": "an interface whose body is a pointer in an `any` or nil, a cell of the program's here and its own name where it is discarded",
		"go/net/rpc/ServerCodec": "an interface whose body is a pointer in an `any` or nil, a cell of the program's here and its own name where it is discarded",
	}
	exempting(n, "a field of what the client makes, its channel's receive or what its pointer points at", "go/net/rpc/Call", "Done ServiceMethod Error Reply")
	exempting(n, "the struct behind a pointer, zero or of its fields, and its fields: the survey's literal is the value", "go/net/rpc/Request", "zero ref ServiceMethod Seq")
	exempting(n, "the struct behind a pointer, zero or of its fields, and its fields: the survey's literal is the value", "go/net/rpc/Response", "zero ref ServiceMethod Seq Error")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "net/rpc.oro",
		modules: strings.Fields("go/net/rpc go/net/rpc/Client go/net/rpc/Server go/net/rpc/ServerError go/net/rpc/Call go/net/rpc/Request go/net/rpc/Response go/net/rpc/ClientCodec go/net/rpc/ServerCodec"),
		partial: true, exempt: n})
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "net/rpc/jsonrpc.oro", modules: []string{"go/net/rpc/jsonrpc"}})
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
				if pkg, _, _ := strings.Cut(strings.TrimLeft(u, "*[]"), "."); si != "" && ui != "" && si != ui && strings.HasPrefix(strings.TrimLeft(s, "*[]"), pkg+".") {
					u = strings.Replace(u, pkg+".", "up.", 1) // two packages of one name, encoding/json and its v2
					at.up = "up " + ui
				}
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
				name, path, ok := strings.Cut(p, " ")
				if !ok {
					name, path = "", p
				}
				imports += fmt.Sprintf("import %s %q\n", name, path)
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

// netTemplates is the modules golib-net-2026-12-22 declared, by the package each is under.
var netTemplates = []string{"go/context", "go/net", "go/net/url", "go/net/netip", "go/net/smtp", "go/sync", "go/sync/atomic", "go/database/sql", "go/database/sql/driver", "go/runtime/debug", "go/runtime", "go/runtime/metrics", "go/runtime/pprof", "go/runtime/trace", "go/runtime/coverage", "go/net/rpc",
	"go/net/rpc/jsonrpc"}

// templateCheck is a Go function that is one declaration: its parameters the declaration's sets as Go spells them, its body the template,
// each result assigned at the set the declaration gives it, or converted to int where that is a range. "" where a set has no spelling
// here (a set parameter, a claim's λ), with its reason.
func templateCheck(res func(string) string, name string, p emit.Prim) (src, why string) {
	if len(p.Static) > 0 {
		return "", "a type parameter" // compiled by the programs that call it
	}
	spell := func(ty string) (string, bool) {
		ty = strings.TrimSpace(ty)
		slices := 0
		for {
			rest, ok := strings.CutPrefix(ty, "array ")
			if !ok {
				if rest, ok = strings.CutPrefix(ty, "buffer "); !ok {
					break
				}
			}
			ty, slices = strings.Trim(strings.TrimSpace(rest), "()"), slices+1
		}
		if cell, ok := strings.CutPrefix(ty, "cell "); ok {
			s, ok := map[string]string{"any": "any", "go.Value": "any"}[strings.Trim(cell, "()")]
			if !ok { // a host object's, whose address the call takes
				s = res(strings.Trim(cell, "()"))
				ok = s != "" && !strings.ContainsAny(s, " /")
			}
			return strings.Repeat("[]", slices) + s, ok
		}
		switch {
		case ty == "error":
		case strings.HasPrefix(ty, "int "):
			if slices == 0 {
				if strings.HasSuffix(ty, " 18446744073709551615") {
					return "uint64", true
				}
				return "int", true
			}
			e, ok := map[string]string{"int 0 255": "byte", "int 0 65535": "uint16", "int 0 4294967295": "uint32", "int -9223372036854775808 9223372036854775807": "int"}[ty]
			if !ok {
				return "", false
			}
			ty = e
		default:
			s := res(ty)
			if s == ty && strings.Contains(ty, "/") || strings.ContainsAny(s, " $#") && !strings.HasPrefix(s, "func") && !strings.HasPrefix(s, "interface") {
				return "", false
			}
			ty = s
		}
		return strings.Repeat("[]", slices) + ty, true
	}
	var params, holes []string
	for i, a := range p.Args {
		s, ok := spell(a)
		if !ok {
			return "", "its parameter " + a
		}
		params, holes = append(params, fmt.Sprintf("a%d %s", i, s)), append(holes, fmt.Sprintf("a%d", i))
	}
	form := p.Form
	for i, h := range holes { // a parameter the template names twice
		form = strings.ReplaceAll(form, fmt.Sprintf("%%[%d]s", i+1), h)
	}
	body, at := "", 0
	for i, part := range strings.Split(form, "%s") {
		if i > 0 {
			if at >= len(holes) {
				return "", "a hole of no parameter"
			}
			body, at = body+holes[at], at+1
		}
		body += part
	}
	results := p.Results
	if len(results) == 0 && p.Result != "" && p.Result != "prod()" {
		results = []string{p.Result}
	}
	if p.Kind == "stmt" {
		results = nil
	}
	// a buffer written where it is comes back as itself, which is no result of the host's (ADR 0070)
	results = slices.Clone(results)
	for i := len(p.InPlace) - 1; i >= 0; i-- {
		results = slices.Delete(results, p.InPlace[i].Result, p.InPlace[i].Result+1)
	}
	if len(results) > 0 {
		var vs []string
		tail := ""
		for i, r := range results {
			s, ok := spell(r)
			if !ok {
				return "", "its result " + r
			}
			vs = append(vs, fmt.Sprintf("r%d", i))
			if strings.HasPrefix(s, "[]") {
				tail += fmt.Sprintf("; var _ %s = r%d[:]", s, i) // a table, or one of Go's arrays, which the printer slices
			} else if s == "int" || s == "uint64" {
				tail += fmt.Sprintf("; _ = %s(r%d)", s, i)
			} else {
				tail += fmt.Sprintf("; var _ %s = r%d", s, i)
			}
		}
		body = strings.Join(vs, ", ") + " := " + body + tail
	}
	return fmt.Sprintf("// %s\nfunc _(%s) { %s }\n", name, strings.Join(params, ", "), body), ""
}

// EVERY TEMPLATE OF THESE FILES IS GO (golib-net-2026-12-22): a field's read, a conversion and a field's write are exempt from the
// comparison with the survey, which generates none, so nothing had asked whether `${self}.Pref` is a field or of what type. Each
// declaration is a Go function here, and Go's compiler takes the package. THE FAULT: a field that is not one.
func TestEveryTemplateOfTheNetworksFilesCompiles(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	res := realization(tg)
	dir, args, n, left := t.TempDir(), []string{"vet", "-unusedresult=false", "-copylocks=false", "-lostcancel=false"}, 0, []string{}
	reImported := regexp.MustCompile(`\b([a-z]{2,})\.[A-Z]`)
	paths := map[string]string{"netip": "net/netip", "url": "net/url", "driver": "database/sql/driver", "sql": "database/sql", "fs": "io/fs", "debug": "runtime/debug",
		"metrics": "runtime/metrics", "pprof": "runtime/pprof", "trace": "runtime/trace", "coverage": "runtime/coverage", "http": "net/http", "atomic": "sync/atomic", "tls": "crypto/tls",
		"smtp": "net/smtp", "textproto": "net/textproto", "mail": "net/mail", "rpc": "net/rpc", "jsonrpc": "net/rpc/jsonrpc"}
	planted := ""
	write := func(at int, src string) string {
		imports := map[string]bool{}
		for _, m := range reImported.FindAllStringSubmatch(src, -1) {
			p := m[1]
			if path, ok := paths[p]; ok {
				p = path
			}
			if _, err := os.Stat(filepath.Join(build.Default.GOROOT, "src", p)); err != nil {
				continue // a name the template binds, `dst.Valid`
			}
			imports[p] = true
		}
		s := "package main\n\n"
		for _, p := range slices.Sorted(maps.Keys(imports)) {
			s += fmt.Sprintf("import %q\n", p)
		}
		f := filepath.Join(dir, fmt.Sprintf("t%d.go", at))
		if err := os.WriteFile(f, []byte(s+src), 0o644); err != nil {
			t.Fatal(err)
		}
		return f
	}
	names := []string{}
	for k := range tg.Prims.All() {
		names = append(names, k)
	}
	sort.Strings(names)
	files := map[string]string{}
	for _, k := range names {
		p := tg.Prims.At(k)
		if d, ok := emit.DeclaredName(k); ok {
			k = d
		}
		module := k[:max(strings.LastIndex(k, "."), 0)]
		at := strings.LastIndex(module, "/") // a type's module, `go/net/TCPAddr`, is its package's; `go/net/mail` is another package
		mine := slices.Contains(netTemplates, module) || at > 0 && slices.Contains(netTemplates, module[:at]) && strings.ToUpper(module[at+1:at+2]) == module[at+1:at+2]
		if p.Spec || p.Form == "" || strings.Contains(k, "#") || !mine {
			continue
		}
		src, why := templateCheck(res, k, p)
		if why != "" {
			left = append(left, k+": "+why)
			continue
		}
		files[module] += src
		n++
		if k == "go/net/MX.Pref" {
			planted = strings.Replace(src, "a0.Pref", "a0.Preference", 1)
		}
	}
	for at, m := range slices.Sorted(maps.Keys(files)) {
		args = append(args, write(at, files[m]))
	}
	main := filepath.Join(dir, "main.go")
	if err := os.WriteFile(main, []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	args = append(args, main)
	if out, err := exec.Command("go", args...).CombinedOutput(); err != nil {
		t.Errorf("a template that is not Go's:\n%s", out)
		if m := regexp.MustCompile(`(t\d+\.go):(\d+)`).FindStringSubmatch(string(out)); m != nil {
			b, _ := os.ReadFile(filepath.Join(dir, m[1]))
			line, _ := strconv.Atoi(m[2])
			t.Errorf("it is %s", strings.Split(string(b), "\n")[line-1])
		}
	}
	if n < 300 || len(left) > n/10 {
		t.Errorf("%d templates asked and %d not: the check reads too little: %s", n, len(left), strings.Join(left, "; "))
	}
	t.Logf("%d templates asked; not asked: %s", n, strings.Join(left, "; "))
	if out, err := exec.Command("go", append(args, write(len(args), planted))...).CombinedOutput(); err == nil {
		t.Errorf("planted: a field Go does not have was accepted: %s", out)
	}
}
