package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// filesPackages is the packages whose every template TestEveryTemplateIsGos gives to Go's compiler (golib-files-2026-12-22).
var filesPackages = []string{"go/syscall", "go/debug/buildinfo", "go/debug/dwarf", "go/debug/elf", "go/debug/gosym", "go/debug/macho", "go/debug/pe", "go/debug/plan9obj",
	"go/embed", "go/io/ioutil", "go/os/signal", "go/flag", "go/io", "go/io/fs", "go/log/slog", "go/os", "go/os/exec", "go/os/user", "go/path/filepath"}

const (
	filesAField    = "a field read, the struct's projection; the survey generates its literal, not its projections"
	filesAFieldSet = "a field written, which the survey does not generate"
	filesACallback = "a callback during the call (ADR 0143): the survey generates no function-typed parameter"
	filesOverAny   = "a function over Go's `any`, which the survey does not generate"
	filesANew      = "new(T): Go's zero value is a construct, not a name"
)

// filesExempts is one reason for several names of a module.
func filesExempts(into map[string]string, module, why string, names ...string) {
	for _, n := range names {
		into[module+"."+n] = why
	}
}

func init() {
	slogEx := map[string]string{"go/log/slog.NewRecord": "its pc is a uintptr, which the survey does not generate"}
	filesExempts(slogEx, "go/log/slog", "one of Go's conversions between a Level and its integer, which have no name", "LevelOf", "LevelInt")
	filesExempts(slogEx, "go/log/slog", "a record's address or its copy, &r and *r, which the survey does not generate", "RefOf", "RecordOf")
	filesExempts(slogEx, "go/log/slog/HandlerOptions", filesANew, "zero")
	filesExempts(slogEx, "go/log/slog/HandlerOptions", filesAFieldSet, "SetAddSource", "SetLevel")
	filesExempts(slogEx, "go/log/slog/HandlerOptions", filesACallback, "SetReplaceAttr")
	filesExempts(slogEx, "go/log/slog/Attr", filesANew, "none")
	filesExempts(slogEx, "go/log/slog", filesOverAny, "Any", "AnyValue")
	filesExempts(slogEx, "go/log/slog/Value", filesOverAny, "Any")
	filesExempts(slogEx, "go/log/slog/Attr", filesAField, "Key", "Value")
	filesExempts(slogEx, "go/log/slog/Record", filesAField, "Time", "Message", "Level", "PC")
	filesExempts(slogEx, "go/log/slog/Record", filesACallback, "Attrs")
	filesExempts(slogEx, "go/log/slog/Source", filesAField, "File", "Function", "Line")
	filesExempts(slogEx, "go/log/slog/LevelVar", filesANew, "new")
	handDeclared = append(handDeclared, handEntry{"go", "targets/go", "log/slog.oro",
		[]string{"go/log/slog", "go/log/slog/Logger", "go/log/slog/TextHandler", "go/log/slog/JSONHandler", "go/log/slog/MultiHandler", "go/log/slog/HandlerOptions",
			"go/log/slog/Level", "go/log/slog/Kind", "go/log/slog/LevelVar", "go/log/slog/Attr", "go/log/slog/Value", "go/log/slog/Record", "go/log/slog/Source"},
		nil, true, slogEx, []string{"go/log/slog/Handler", "go/log/slog/Leveler", "go/log/slog/LogValuer"}, nil})
}

func init() {
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "os/signal.oro", []string{"go/os/signal"}, nil, true, nil, nil, nil},
		handEntry{"go", "targets/go", "io/ioutil.oro", []string{"go/io/ioutil"}, nil, true, nil, nil, nil},
		handEntry{"go", "targets/go", "embed.oro", []string{"go/embed/FS"}, nil, true, map[string]string{"go/embed/FS.zero": filesANew}, nil, nil})
}

// filesDebugExempt is what the survey lacks of a package of debug's: a field's read, known by its template, `${self}.NAME` and no call, a fixed table's
// as its slice, or a table of structs as their addresses, and the zero of a record. Each template is given to Go's compiler by TestEveryTemplateIsGos.
func filesDebugExempt(pkg string) map[string]string {
	out := map[string]string{}
	b, err := os.ReadFile(filepath.Join(root, "targets", "go", "debug", pkg+".oro"))
	if err != nil {
		panic(err)
	}
	mod, read := "", regexp.MustCompile(`^        pub fn \W?(\w+)\W?\(self .*(?:\"|\()\$\{self\}\.(\w+)(?:\[:\])?\)?\"`)
	for _, l := range strings.Split(string(b), "\n") {
		if m := regexp.MustCompile(`^    module \W?(\w+)\W? \{`).FindStringSubmatch(l); m != nil {
			mod = "go/debug/" + pkg + "/" + m[1]
		} else if m := read.FindStringSubmatch(l); m != nil && m[1] == m[2] {
			out[mod+"."+m[1]] = filesAField
		} else if strings.HasPrefix(l, "        pub fn zero()") {
			out[mod+".zero"] = filesANew
		} else if strings.HasPrefix(l, "        pub fn ByteOrder(self ∈ `go/debug/elf`.FileHeader)") {
			out[mod+".ByteOrder"] = "a field read, its nil the 'none: zero's is"
		} else if strings.HasPrefix(l, "        pub fn Val(self ∈ `go/debug/dwarf`.Entry,") {
			out[mod+".Val"] = filesOverAny
			out[mod+".IntVal"] = "Val at the one type of its box that is an integer"
		} else if strings.HasPrefix(l, "        pub fn FilesOf(self ∈ `go/debug/dwarf`.LineReader)") {
			out["go/debug/dwarf/LineFiles"], out[mod+".FilesOf"] = "the package's own table, as a set", "Files, the table as a set of its own, since an entry of it may be nil"
		}
	}
	return out
}

func init() {
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "debug/buildinfo.oro", []string{"go/debug/buildinfo"}, nil, true, nil, nil, nil},
		handEntry{"go", "targets/go", "debug/elf.oro", []string{
			"go/debug/elf", "go/debug/elf/Chdr32", "go/debug/elf/Chdr64", "go/debug/elf/Class", "go/debug/elf/CompressionType", "go/debug/elf/Data",
			"go/debug/elf/Dyn32", "go/debug/elf/Dyn64", "go/debug/elf/DynFlag", "go/debug/elf/DynFlag1", "go/debug/elf/DynTag", "go/debug/elf/DynamicVersion",
			"go/debug/elf/DynamicVersionDep", "go/debug/elf/DynamicVersionNeed", "go/debug/elf/File", "go/debug/elf/FileHeader", "go/debug/elf/FormatError",
			"go/debug/elf/Header32", "go/debug/elf/Header64", "go/debug/elf/ImportedSymbol", "go/debug/elf/Machine", "go/debug/elf/NType", "go/debug/elf/OSABI",
			"go/debug/elf/Prog", "go/debug/elf/Prog32", "go/debug/elf/Prog64", "go/debug/elf/ProgFlag", "go/debug/elf/ProgHeader", "go/debug/elf/ProgType",
			"go/debug/elf/R_386", "go/debug/elf/R_390", "go/debug/elf/R_AARCH64", "go/debug/elf/R_ALPHA", "go/debug/elf/R_ARM", "go/debug/elf/R_LARCH",
			"go/debug/elf/R_MIPS", "go/debug/elf/R_PPC", "go/debug/elf/R_PPC64", "go/debug/elf/R_RISCV", "go/debug/elf/R_SPARC", "go/debug/elf/R_X86_64",
			"go/debug/elf/Rel32", "go/debug/elf/Rel64", "go/debug/elf/Rela32", "go/debug/elf/Rela64", "go/debug/elf/Section", "go/debug/elf/Section32",
			"go/debug/elf/Section64", "go/debug/elf/SectionFlag", "go/debug/elf/SectionHeader", "go/debug/elf/SectionIndex", "go/debug/elf/SectionType",
			"go/debug/elf/Sym32", "go/debug/elf/Sym64", "go/debug/elf/SymBind", "go/debug/elf/SymType", "go/debug/elf/SymVis", "go/debug/elf/Symbol",
			"go/debug/elf/Type", "go/debug/elf/Version", "go/debug/elf/VersionIndex",
		}, nil, true, filesDebugExempt("elf"), nil, nil},
		handEntry{"go", "targets/go", "debug/pe.oro", []string{
			"go/debug/pe", "go/debug/pe/COFFSymbol", "go/debug/pe/COFFSymbolAuxFormat5", "go/debug/pe/DataDirectory", "go/debug/pe/File",
			"go/debug/pe/FileHeader", "go/debug/pe/FormatError", "go/debug/pe/ImportDirectory", "go/debug/pe/OptionalHeader32", "go/debug/pe/OptionalHeader64",
			"go/debug/pe/Reloc", "go/debug/pe/Section", "go/debug/pe/SectionHeader", "go/debug/pe/SectionHeader32", "go/debug/pe/StringTable",
			"go/debug/pe/Symbol",
		}, nil, true, filesDebugExempt("pe"), nil, nil},
		handEntry{"go", "targets/go", "debug/macho.oro", []string{
			"go/debug/macho", "go/debug/macho/Cpu", "go/debug/macho/Dylib", "go/debug/macho/DylibCmd", "go/debug/macho/Dysymtab", "go/debug/macho/DysymtabCmd",
			"go/debug/macho/FatArch", "go/debug/macho/FatArchHeader", "go/debug/macho/FatFile", "go/debug/macho/File", "go/debug/macho/FileHeader",
			"go/debug/macho/FormatError", "go/debug/macho/LoadBytes", "go/debug/macho/LoadCmd", "go/debug/macho/Nlist32", "go/debug/macho/Nlist64",
			"go/debug/macho/Regs386", "go/debug/macho/RegsAMD64", "go/debug/macho/Reloc", "go/debug/macho/RelocTypeARM", "go/debug/macho/RelocTypeARM64",
			"go/debug/macho/RelocTypeGeneric", "go/debug/macho/RelocTypeX86_64", "go/debug/macho/Rpath", "go/debug/macho/RpathCmd", "go/debug/macho/Section",
			"go/debug/macho/Section32", "go/debug/macho/Section64", "go/debug/macho/SectionHeader", "go/debug/macho/Segment", "go/debug/macho/Segment32",
			"go/debug/macho/Segment64", "go/debug/macho/SegmentHeader", "go/debug/macho/Symbol", "go/debug/macho/Symtab", "go/debug/macho/SymtabCmd",
			"go/debug/macho/Thread", "go/debug/macho/Type",
		}, nil, true, filesDebugExempt("macho"), []string{"go/debug/macho/Load"}, nil},
		handEntry{"go", "targets/go", "debug/plan9obj.oro", []string{
			"go/debug/plan9obj", "go/debug/plan9obj/File", "go/debug/plan9obj/FileHeader", "go/debug/plan9obj/Section", "go/debug/plan9obj/SectionHeader",
			"go/debug/plan9obj/Sym",
		}, nil, true, filesDebugExempt("plan9obj"), nil, nil},
		handEntry{"go", "targets/go", "debug/gosym.oro", []string{
			"go/debug/gosym", "go/debug/gosym/DecodingError", "go/debug/gosym/Func", "go/debug/gosym/LineTable", "go/debug/gosym/Obj", "go/debug/gosym/Sym",
			"go/debug/gosym/Table", "go/debug/gosym/UnknownFileError", "go/debug/gosym/UnknownLineError",
		}, nil, true, filesDebugExempt("gosym"), nil, nil},
		handEntry{"go", "targets/go", "debug/dwarf.oro", []string{
			"go/debug/dwarf", "go/debug/dwarf/AddrType", "go/debug/dwarf/ArrayType", "go/debug/dwarf/Attr", "go/debug/dwarf/BasicType",
			"go/debug/dwarf/BoolType", "go/debug/dwarf/CharType", "go/debug/dwarf/Class", "go/debug/dwarf/CommonType", "go/debug/dwarf/ComplexType",
			"go/debug/dwarf/Data", "go/debug/dwarf/DecodeError", "go/debug/dwarf/DotDotDotType", "go/debug/dwarf/Entry", "go/debug/dwarf/EnumType",
			"go/debug/dwarf/EnumValue", "go/debug/dwarf/Field", "go/debug/dwarf/FloatType", "go/debug/dwarf/FuncType", "go/debug/dwarf/IntType",
			"go/debug/dwarf/LineEntry", "go/debug/dwarf/LineFile", "go/debug/dwarf/LineFiles", "go/debug/dwarf/LineReader", "go/debug/dwarf/PtrType", "go/debug/dwarf/QualType",
			"go/debug/dwarf/Reader", "go/debug/dwarf/StructField", "go/debug/dwarf/StructType", "go/debug/dwarf/Tag", "go/debug/dwarf/TypedefType",
			"go/debug/dwarf/UcharType", "go/debug/dwarf/UintType", "go/debug/dwarf/UnspecifiedType", "go/debug/dwarf/UnsupportedType",
			"go/debug/dwarf/VoidType",
		}, nil, true, filesDebugExempt("dwarf"), []string{"go/debug/dwarf/Type"}, nil})
}

func init() {
	ex := map[string]string{
		"go/syscall/RawConn":     "three functions of a function over a descriptor, a uintptr, which the survey does not read: TestSyscallIsGos calls Control",
		"go/syscall/Timespec":    ofACopy,
		"go/syscall/Timeval":     ofACopy,
		"go/syscall/SysProcAttr": "one system's struct, whose fields are written: the survey, of what is Go's on every system, has none of it",
		"go/syscall.EscapeArg":   "a function of Windows alone, which the survey, of what is Go's on every system, has none of",
	}
	filesExempts(ex, "go/syscall", "a platform's constant, which the survey does not generate",
		strings.Fields("EAFNOSUPPORT EALREADY ECHILD EDEADLK EDESTADDRREQ EDOM EDQUOT EFAULT EHOSTDOWN EIDRM EILSEQ EINPROGRESS EISCONN ELOOP EMLINK EMSGSIZE ENETDOWN ENETRESET ENFILE ENOBUFS ENODEV ENOEXEC ENOLCK ENOMSG ENOPROTOOPT ENOTBLK ENOTCONN ENOTSOCK ENOTTY ENXIO EOPNOTSUPP EOVERFLOW EPFNOSUPPORT EPROTONOSUPPORT EPROTOTYPE EREMOTE ESHUTDOWN ESOCKTNOSUPPORT ESPIPE ESRCH ESTALE ETOOMANYREFS ETXTBSY EUSERS EBADMSG EPROTO AF_INET6 IFF_LOOPBACK IFF_MULTICAST IPV6_JOIN_GROUP IPV6_LEAVE_GROUP IPV6_MULTICAST_HOPS IPV6_MULTICAST_IF IPV6_MULTICAST_LOOP IPV6_UNICAST_HOPS IPV6_V6ONLY IP_ADD_MEMBERSHIP IP_DROP_MEMBERSHIP IP_MULTICAST_IF IP_MULTICAST_LOOP IP_MULTICAST_TTL IP_TOS IP_TTL O_APPEND O_ASYNC O_CLOEXEC O_CREAT O_EXCL O_NOCTTY O_NONBLOCK O_SYNC O_TRUNC SOL_SOCKET SOMAXCONN SO_BROADCAST SO_DONTROUTE SO_KEEPALIVE SO_LINGER SO_RCVBUF SO_REUSEADDR SO_SNDBUF S_IFMT")...)
	filesExempts(ex, "go/syscall", "a package VARIABLE; the survey generates functions, methods and constants", "SocketDisableIPv6", "SetSocketDisableIPv6")
	filesExempts(ex, "go/syscall", "over the descriptor Go names with a type of each system's", "SetsockoptInt", "GetsockoptInt")
	filesExempts(ex, "go/syscall", "a statement of no argument and no result, which the survey does not generate", "Clearenv")
	filesExempts(ex, "go/syscall", "a conversion between an Errno or a Signal and its integer, which has no name", "ErrnoOf", "ErrnoInt", "SignalOf", "SignalInt")
	filesExempts(ex, "go/syscall", "a platform's constant, which the survey does not generate",
		strings.Fields("E2BIG EACCES EADDRINUSE EADDRNOTAVAIL EAGAIN EBADF EBUSY ECANCELED ECONNABORTED ECONNREFUSED ECONNRESET EEXIST EFBIG EHOSTUNREACH EINTR EINVAL EIO EISDIR EMFILE ENAMETOOLONG ENETUNREACH ENOMEM ENOSPC ENOSYS ENOTDIR ENOTEMPTY ENOTSUP EPERM EPIPE ERANGE EROFS ETIMEDOUT EWOULDBLOCK EXDEV SIGBUS")...)
	filesExempts(ex, "go/syscall", "over the handle or the descriptor Go names with a type of each system's", "SetsockoptLinger", "SetsockoptIPMreq", "SetsockoptIPv6Mreq", "Getsockname",
		"Getpeername", "Bind", "CloseHandle")
	filesExempts(ex, "go/syscall", "a package VARIABLE, by its address", "ForkLockVar")
	filesExempts(ex, "go/syscall", "a pointer to a byte, as go.Ref", "BytePtrFromStringOf")
	filesExempts(ex, "go/syscall", "a function whose answer has a handle, which the survey does not generate: TestSyscallsRecordsAreGos calls it", "StartProcess")
	ex["go/syscall/Rusage"] = "one system's times, which the survey, of what is Go's on every system, has none of: TestSyscallsRecordsAreGos calls them"
	records := []string{"go/syscall/Rusage"}
	for r, names := range map[string]string{"ProcAttr": "zero SetDir SetEnv SetFiles SetSys", "SockaddrInet4": "Of Port Addr",
		"SockaddrInet6": "Of Port ZoneId Addr", "SockaddrUnix": "Of Name", "Linger": "Of Onoff Linger", "IPMreq": "Of", "IPv6Mreq": "Of"} {
		records = append(records, "go/syscall/"+r)
		filesExempts(ex, "go/syscall/"+r, "a record's literal or its field, which the survey does not generate: TestSyscallsRecordsAreGos calls them", strings.Fields(names)...)
	}
	slices.Sort(records)
	handDeclared = append(handDeclared, handEntry{"go", "targets/go", "syscall.oro",
		append([]string{"go/syscall", "go/syscall/Errno", "go/syscall/Signal", "go/syscall/WaitStatus", "go/syscall/SysProcAttr"}, records...), nil, true, ex, []string{"go/syscall/Conn"}, nil})
}

// EVERY TEMPLATE IS GO'S. The check against the host compares a declaration's sets with Go's signature, and a program compiles the templates
// it calls. A template no program calls, its conversion wrong or its import missing, was compiled by nothing. Here each is the body of a Go
// function of its parameters, a file each so that an import is its own, and Go's compiler reads them all. A callback's argument is nil.
func TestEveryTemplateIsGos(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module templates\n\ngo 1.27\n")
	write("used.go", "package templates\n\nfunc used(...any) {}\n")
	n, unwritten, names := 0, 0, map[string]string{}
	var keys []string
	prims := map[string]emit.Prim{}
	for k, p := range tg.Prims.All() {
		prims[k], keys = p, append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p, name := prims[k], k
		if p.LendOf != "" || strings.Contains(k, "#lend") {
			continue
		}
		if d, ok := emit.DeclaredName(k); ok {
			name = d
		} else if strings.Contains(k, "#") {
			continue // a variant the compiler derives
		}
		mine := strings.HasPrefix(name, "go/")
		if !mine || p.Spec || p.Form == "" {
			continue
		}
		if filesUnwritten(p) {
			unwritten++
			continue
		}
		file := fmt.Sprintf("t%d.go", n)
		names[file] = name
		write(file, filesTemplateFile(n, p, tg))
		n++
	}
	// the templates over a type parameter are left out, and compiled by the programs that call them: 66 with iter's and slices' sequences
	if n < 7000 || unwritten > 100 {
		t.Fatalf("%d templates, and %d left out: the check reads too little", n, unwritten)
	}
	build := func() string {
		cmd := exec.Command("go", "build", "-gcflags=-e", "./...")
		cmd.Dir = dir
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	if out := build(); out != "" {
		t.Errorf("a template is not Go's:\n%s", regexp.MustCompile(`t\d+\.go`).ReplaceAllStringFunc(out, func(f string) string { return names[f] }))
	}
	// THE FAULT: a conversion left out, an int given where Go asks an int64
	p := prims["go/flag.Int64"]
	p.Form = strings.Replace(p.Form, "int64(%s)", "%s", 1)
	write("planted.go", filesTemplateFile(n, p, tg))
	write("planted2.go", strings.Replace(filesTemplateFile(n+1, prims["go/math.Float32frombits"], tg), "float64(math", "(math", 1))
	if out := build(); !strings.Contains(out, "planted.go") || !strings.Contains(out, "planted2.go") {
		t.Errorf("planted: a template with its conversion left out was accepted: %q", out)
	}
}

// filesUnwritten: a parameter over a type parameter, a set at its arguments or a map, whose Go type this file does not write.
func filesUnwritten(p emit.Prim) bool {
	for _, a := range p.Args {
		if !strings.HasPrefix(a, "callback ") && (strings.Contains(a, "(") || strings.HasPrefix(a, "map ") || strings.HasPrefix(a, "Map")) {
			return true
		}
	}
	return len(p.Static) > 0
}

// filesPackageName is the name a package is used by: its path's last part, and a version's is the part before it.
func filesPackageName(path string) string {
	if base := pathBase(path); base != "v2" {
		return base
	}
	return pathBase(strings.TrimSuffix(path, "/v2"))
}

// filesPath is a package of Go's in a set's name.
var filesPath = regexp.MustCompile(`\bgo/([\w/]+)\.`)

// filesTemplateFile is a Go file whose one function's body is p's template, over parameters of the types p's sets are held as.
func filesTemplateFile(n int, p emit.Prim, tg *emit.Target) string {
	var params []string
	var holes []any
	paths := map[string]string{}
	for ty := range tg.Types { // a host type may be spelled with another package's name, `*time.Duration`
		if j := strings.LastIndex(ty, "."); j > 0 && strings.HasPrefix(ty, "go/") {
			paths[filesPackageName(ty[:j])] = strings.TrimPrefix(ty[:j], "go/")
		}
	}
	for i, a := range p.Args {
		if strings.HasPrefix(a, "callback ") {
			holes = append(holes, "nil")
			continue
		}
		for _, m := range filesPath.FindAllStringSubmatch(a, -1) { // a set at its arguments names one in each
			paths[filesPackageName(m[1])] = m[1]
		}
		x := fmt.Sprintf("x%d", i)
		params, holes = append(params, x+" "+filesGoTypeOf(a, tg)), append(holes, x)
	}
	for _, i := range append([]string{p.Import}, p.Externs...) {
		if i != "" {
			paths[filesPackageName(i)] = i
		}
	}
	body := fmt.Sprintf(p.Form, holes...)
	if p.Kind != "stmt" {
		if p.Result == "f64" || p.Result == "go.float64" { // a float32 is used as one and refused beside a float64: its template widens it
			body = "var r float64 = " + body + "\n\tused(r)"
		} else {
			body = "used(" + body + ")" // of any number of results
		}
	}
	text := fmt.Sprintf("func f%d(%s) {\n\t%s\n}\n", n, strings.Join(params, ", "), body)
	head := "package templates\n\n"
	for q, path := range paths {
		if regexp.MustCompile(`\b` + q + `\.`).MatchString(text) {
			head += fmt.Sprintf("import %q\n", path)
		}
	}
	return head + text
}

// filesGoTypeOf is the Go type a value of a declared set is held as: a scalar in int or, past it, uint64; an element in the narrowest width.
func filesGoTypeOf(ty string, tg *emit.Target) string {
	for _, c := range []string{"array ", "buffer "} {
		if rest, ok := strings.CutPrefix(ty, c); ok {
			if lo, hi, ok := filesRangeOf(rest); ok {
				for _, w := range []struct{ lo, hi, ty string }{{"0", "255", "byte"}, {"0", "65535", "uint16"}, {"-2147483648", "2147483647", "int32"}} {
					if lo == w.lo && hi == w.hi {
						return "[]" + w.ty
					}
				}
			}
			return "[]" + filesGoTypeOf(rest, tg)
		}
	}
	if rest, ok := strings.CutPrefix(ty, "cell "); ok {
		return "*" + filesGoTypeOf(rest, tg)
	}
	if _, hi, ok := filesRangeOf(ty); ok {
		if len(hi) == 20 { // 2^63 - 1 has 19 digits
			return "uint64"
		}
		return "int"
	}
	return realization(tg)(ty)
}

func filesRangeOf(ty string) (lo, hi string, ok bool) {
	f := strings.Fields(ty)
	if len(f) != 3 || f[0] != "int" {
		return "", "", false
	}
	return f[1], f[2], true
}
