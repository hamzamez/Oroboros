package stdlib

import "strings"

// WHAT A PROGRAM IS TO THE SYSTEM IT RUNS ON (golib-system-2026-12-23): the reasons the rows of sync, time, runtime and their kin share. A name the
// survey does not generate is exempt with its reason; everything else of a module is compared with the host's own.
const (
	keptFunc     = "a function the host keeps (ADR 0267): the survey generates no function-typed parameter"
	ofAnAddress  = "an address as a number, a uintptr, which the survey does not generate"
	ofACopy      = "Go's methods are a pointer's and these a value's, asked of a copy, so the survey's signatures are others: Go compiles each template"
	ofAParameter = "a set made of a set, at a type parameter: the survey declares no generic type, and a program at a set of its own is compiled by Go and run (cmd/build)"
)

// weak, whose every name is over a type parameter, and structs, a type and no function, have no row: the survey has a file of neither. Go compiles and runs what cmd/build writes of weak.
func init() {
	n := map[string]string{"go/reflect.TypeOf": "a function over Go's `any`, which the survey does not generate", "go/reflect.DeepEqual": "a function over Go's `any`, which the survey does not generate"}
	exempting(n, "a constant of Kind, a named type, held as its integer", "go/reflect", "Invalid BoolKind IntKind Int8 Int16 Int32 Int64 Uint Uint8 Uint16 Uint32 Uint64 Uintptr Float32 Float64 Complex64 Complex128 ArrayKind Chan Func Interface MapKind Pointer Ptr Slice StringKind Struct UnsafePointer")
	n["go/reflect/Type"] = "an interface whose Kind is held as an integer and whose Size is a uintptr's, which the check of an interface does not read: TestTypesAreGos compares them with Go's"
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "reflect.oro", modules: strings.Fields("go/reflect go/reflect/Kind"), partial: true, exempt: n})
	netTemplates = append(netTemplates, "go/time", "go/reflect", "go/structs")
}
