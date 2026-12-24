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
	exempting(n, "a constant of Kind, a named type, held as its integer", "go/reflect", "Invalid boolKind intKind Int8 Int16 Int32 Int64 Uint Uint8 Uint16 Uint32 Uint64 Uintptr Float32 Float64 Complex64 Complex128 arrayKind Chan Func Interface mapKind Pointer Ptr Slice stringKind Struct UnsafePointer")
	n["go/reflect/Type"] = "an interface whose Kind is held as an integer and whose Size is a uintptr's, which the check of an interface does not read: TestTypesAreGos compares them with Go's"
	exempting(n, "a function over a type parameter, which the survey does not generate: TestReflectsTypesAreGos and TestReflectsValuesAreGos compare it with Go's (cmd/build)", "go/reflect", "TypeFor TypeAssert")
	exempting(n, overAny+", its slice copied: TestReflectsValuesAreGos", "go/reflect", "ValueOf")
	exempting(n, keptFunc, "go/reflect", "MakeFunc")
	exempting(n, fieldRead, "go/reflect/StructField", "Anonymous Index Name Offset PkgPath Tag Type")
	exempting(n, fieldRead, "go/reflect/Method", "Func Index Name PkgPath Type")
	exempting(n, fieldRead, "go/reflect/SelectCase", "Chan Dir Send")
	exempting(n, fieldRead, "go/reflect/ValueError", "Kind Method")
	exempting(n, "a value of a Go struct by its fields, which the survey does not generate", "go/reflect/StructField", "of")
	exempting(n, "a value of a Go struct by its fields, one name for each of the three directions, so that no other is said", "go/reflect/SelectCase", "sending receiving otherwise")
	exempting(n, "a value of a Go struct by its fields, which the survey does not generate", "go/reflect/ValueError", "of")
	exempting(n, conversion, "go/reflect/StructTag", "of string")
	exempting(n, "Go's SetMapIndex of the zero Value, which is none here", "go/reflect/Value", "deleteMapIndex")
	exempting(n, "an element of a slice written in a copy, which the place is given: Go's is Index and Set, and writes whoever's memory it is", "go/reflect/Value", "setIndex")
	exempting(n, "Go's Index of an array, whose element is a place: Index here answers no place (reflect.oro, WHAT IS WRITTEN)", "go/reflect/Value", "place")
	exempting(n, "Go's Len of a channel, which another goroutine changes, so it is no function of the Value", "go/reflect/Value", "buffered")
	exempting(n, "over a complex number, which the survey does not generate", "go/reflect/Value", "Complex OverflowComplex SetComplex")
	exempting(n, "over Go's `any`, which the survey does not generate", "go/reflect/Value", "Interface")
	exempting(n, ofAnAddress, "go/reflect/Value", "Pointer UnsafeAddr")
	exempting(n, duringCall, "go/reflect/Value", "FieldByNameFunc")
	exempting(n, "a sequence of two, and the survey writes no declaration of one: TestReflectsValuesAreGos walks it", "go/reflect/Value", "Fields Methods Seq2")
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "reflect.oro", modules: strings.Fields("go/reflect go/reflect/Kind go/reflect/Value go/reflect/StructField go/reflect/StructTag go/reflect/Method go/reflect/MapIter go/reflect/SelectCase go/reflect/ChanDir go/reflect/ValueError"), partial: true, exempt: n})
	netTemplates = append(netTemplates, "go/time", "go/reflect", "go/structs")
}
