package stdlib

import (
	"go/importer"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A TYPE OF AN INTERNAL PACKAGE IS NAMED BY ITS EXPORTED ALIAS (golib-encoding-2026-12-22). `type Options = jsonopts.Options` in encoding/json/jsontext is one type by two names (the Go
// specification, "Alias declarations"), and a program may write the first alone, the second's package being internal. The survey names the type as Go's type checker does, by its own
// package, so the hand file's name of it is read here as that one. NOTHING IS LISTED: the manifest's lines `type X = q.Y` say which exported names may be such aliases, and Go's own type
// checker, reading the package's source, says what each is; one whose type is of no internal package is passed over.
//
// PlantInternalAnyName reads every name of a package that has such an alias as it: jsontext.Value would be Options. PlantInternalAnyType reads an alias of any internal type as every other's:
// an alias of another internal type would be Options.
var PlantInternalAnyName, PlantInternalAnyType bool

var (
	internalOnce    sync.Once
	internalAliases map[string]string // an exported alias as a program writes it, "jsontext.Options", to the type it is, "jsonopts.Options"
)

// goName is how a program writes a package's names, by its package clause: a major version's is the element before it.
func goName(path string) string {
	base := pathBase(path)
	if len(base) > 1 && base[0] == 'v' && strings.Trim(base[1:], "0123456789") == "" {
		return pathBase(strings.TrimSuffix(path, "/"+base))
	}
	return base
}

// internalAlias is the type of an internal package that Go's type checker says the exported name of pkg is, as the survey spells it.
func internalAlias(imp types.Importer, pkg, name string) (string, bool) {
	p, err := imp.Import(pkg)
	if err != nil {
		return "", false
	}
	tn, ok := p.Scope().Lookup(name).(*types.TypeName)
	if !ok || !tn.IsAlias() {
		return "", false
	}
	named, ok := types.Unalias(tn.Type()).(*types.Named)
	if !ok || named.TypeArgs().Len() > 0 || named.Obj().Pkg() == nil {
		return "", false
	}
	path := "/" + named.Obj().Pkg().Path() + "/"
	if !strings.Contains(path, "/internal/") {
		return "", false
	}
	return named.Obj().Pkg().Name() + "." + named.Obj().Name(), true
}

func internalNames() map[string]string {
	internalOnce.Do(func() {
		internalAliases = map[string]string{}
		manifestSlices()
		imp := importer.ForCompiler(token.NewFileSet(), "source", nil)
		for k, def := range manifestType {
			i := strings.LastIndex(k, ".")
			pkg, name := strings.TrimPrefix(k[:i], "go/"), k[i+1:]
			// AN INSTANCE OF A TYPE THE PACKAGE KEEPS, `type Marshalers = typedArshalers[jsontext.Encoder]` in json/v2, is named by its alias as well, and the manifest's line says what it is
			// (golib-data-2026-12-23)
			if is, ok := strings.CutPrefix(def, "= "); ok && keptInstance.MatchString(is) {
				internalAliases[goName(pkg)+"."+name] = is
				continue
			}
			if !regexp.MustCompile(`^= \w+\.\w+$`).MatchString(def) {
				continue
			}
			if is, ok := internalAlias(imp, pkg, name); ok {
				internalAliases[goName(pkg)+"."+name] = is
			}
		}
	})
	return internalAliases
}

// keptInstance is an instance of an unexported type, as the manifest writes it inside its package.
var keptInstance = regexp.MustCompile(`^[a-z]\w*\[[\w.]+\]$`)

var goTypeName = regexp.MustCompile(`\b[a-z]\w*\.[A-Z]\w*`)

// internalAs reads each exported alias of an internal type in a type's spelling as that type, whose spelling is host.
func internalAs(res func(string) string) func(string) string {
	return func(ty string) string {
		return goTypeName.ReplaceAllStringFunc(res(ty), func(n string) string {
			names := internalNames()
			if is, ok := names[n]; ok {
				if PlantInternalAnyType {
					return "jsonopts.Options"
				}
				return is
			}
			if PlantInternalAnyName {
				for a, is := range names {
					if strings.Split(a, ".")[0] == strings.Split(n, ".")[0] {
						return is
					}
				}
			}
			return n
		})
	}
}

func TestAnInternalTypeIsItsExportedAlias(t *testing.T) {
	names := internalNames()
	if names["jsontext.Options"] != "jsonopts.Options" || names["json.Options"] != "jsonopts.Options" {
		t.Fatalf("the aliases Go's type checker gives are %v", names)
	}
	if is, ok := names["os.DirEntry"]; ok {
		t.Errorf("os.DirEntry, fs's, is of no internal package, and is read as %s", is)
	}
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	host := emit.Prim{Form: "jsontext.Multiline(%s)", Args: []string{"bool"}, Result: "jsonopts.Options"}
	taken := func(result string) bool {
		same := func(s string) string { return s }
		hand := emit.Prim{Form: "jsontext.Multiline(%s)", Args: []string{"bool"}, Result: result}
		return agreeOne(handTg.Word, "Multiline", hand, host, same, same, nil) == nil
	}
	if !taken("jsontext.Options") {
		t.Error("jsontext.Options is refused for jsonopts.Options, the type it is")
	}
	// another name of the package, and an exported alias of another internal type
	names["planted.Other"] = "planted.Internal"
	defer delete(names, "planted.Other")
	if taken("jsontext.Value") || taken("planted.Other") {
		t.Error("a name that is not the type's is taken for it")
	}
	PlantInternalAnyName = true
	if !taken("jsontext.Value") {
		t.Error("with any name of the package taken, jsontext.Value is still refused: the test cannot see the fault")
	}
	PlantInternalAnyName, PlantInternalAnyType = false, true
	if !taken("planted.Other") {
		t.Error("with an alias of any internal type taken, another's is still refused: the test cannot see the fault")
	}
	PlantInternalAnyType = false
}
