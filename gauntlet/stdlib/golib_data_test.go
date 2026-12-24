package stdlib

import (
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// The rows of what golib-data-2026-12-23 declares: the encodings, and what was left of the archives and of the packages every program meets.

const (
	dataField    = "a field read or written, the struct's projection or its update; the survey generates its literal alone"
	dataConv     = "a conversion of a named type, of a copy, which the survey does not generate"
	dataOverAny  = "a function over Go's `any`, which the survey does not generate"
	dataVariable = "a package VARIABLE; the survey generates functions, methods and constants"
)

func init() {
	row := func(file, module string, companions, ifaces []string, exempt map[string]string) {
		e := handEntry{host: "go", dir: "targets/go", generated: file, modules: []string{module}, partial: true, exempt: map[string]string{}}
		for _, c := range companions {
			e.modules = append(e.modules, module+"/"+c)
		}
		for _, c := range ifaces {
			e.ifaces = append(e.ifaces, module+"/"+c)
		}
		for n, why := range exempt {
			e.exempt[module+n] = why
		}
		handDeclared = append(handDeclared, e)
	}
	row("encoding/xml.oro", "go/encoding/xml",
		[]string{"Decoder", "Encoder", "StartElement", "EndElement", "CharData", "Comment", "Directive", "ProcInst", "Name", "Attr", "SyntaxError", "UnmarshalError", "UnsupportedTypeError", "TagPathError"},
		[]string{"TokenReader", "Marshaler", "MarshalerAttr", "Unmarshaler", "UnmarshalerAttr"},
		map[string]string{
			".HTMLAutoClose": dataVariable, ".HTMLEntity": dataVariable,
			".Marshal": dataOverAny, ".MarshalIndent": dataOverAny, ".Unmarshal": dataOverAny,
			".charDataOf": dataConv, ".commentOf": dataConv, ".directiveOf": dataConv,
			"/Decoder.Decode": dataOverAny, "/Decoder.DecodeElement": dataOverAny, "/Encoder.Encode": dataOverAny, "/Encoder.EncodeElement": dataOverAny,
			"/Decoder.setCharsetReader": "a callback the host keeps (ADR 0267): the survey generates no function-typed parameter",
			"/Decoder.setStrict":        dataField, "/Decoder.setAutoClose": dataField, "/Decoder.setEntity": dataField, "/Decoder.setDefaultSpace": dataField,
			"/entities":          "Go's map[string]string, which has no name of its own, and a map's three operations",
			"/StartElement.Name": dataField, "/StartElement.Attr": dataField, "/EndElement.Name": dataField,
			"/CharData.text": dataConv, "/CharData.bytes": dataConv, "/Comment.text": dataConv, "/Comment.bytes": dataConv, "/Directive.text": dataConv, "/Directive.bytes": dataConv,
			"/ProcInst.Target": dataField, "/ProcInst.Inst": dataField, "/Name.Space": dataField, "/Name.Local": dataField, "/Attr.Name": dataField, "/Attr.Value": dataField,
			"/SyntaxError.Line": dataField, "/SyntaxError.Msg": dataField,
			"/TagPathError.Field1": dataField, "/TagPathError.Tag1": dataField, "/TagPathError.Field2": dataField, "/TagPathError.Tag2": dataField,
		})

	// all interfaces, so no module of the survey's: each method is asked of Go's manifest
	handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: "encoding.oro", partial: true,
		ifaces: []string{"go/encoding/BinaryMarshaler", "go/encoding/BinaryUnmarshaler", "go/encoding/BinaryAppender", "go/encoding/TextMarshaler", "go/encoding/TextUnmarshaler", "go/encoding/TextAppender"}})
	row("encoding/asn1.oro", "go/encoding/asn1", []string{"BitString", "ObjectIdentifier", "RawValue", "StructuralError", "SyntaxError"}, nil, map[string]string{
		".NullBytes": dataVariable, ".NullRawValue": dataVariable,
		".Marshal": dataOverAny, ".MarshalWithParams": dataOverAny, ".Unmarshal": dataOverAny, ".UnmarshalWithParams": dataOverAny,
		".objectIdentifierOf": dataConv, ".enumeratedOf": dataConv, "/Enumerated": dataConv, "/Flag": dataConv, "/ObjectIdentifier.arcs": dataConv,
		"/BitString.BitLength": dataField, "/BitString.Bytes": dataField,
		"/RawValue.Class": dataField, "/RawValue.Tag": dataField, "/RawValue.IsCompound": dataField, "/RawValue.Bytes": dataField, "/RawValue.FullBytes": dataField,
		"/StructuralError.Msg": dataField, "/SyntaxError.Msg": dataField,
	})

	row("encoding/gob.oro", "go/encoding/gob", []string{"Encoder", "Decoder"}, []string{"GobEncoder", "GobDecoder"}, map[string]string{
		".Register": dataOverAny, ".RegisterName": dataOverAny,
		"/Encoder.Encode": dataOverAny, "/Decoder.Decode": dataOverAny, "/Decoder.skip": "Decode of nil, which discards a value",
	})

	wholePackages = append(wholePackages,
		wholePackage{"encoding/xml", "encoding/xml.oro", "", nil},
		wholePackage{"encoding", "encoding.oro", "", nil},
		wholePackage{"encoding/asn1", "encoding/asn1.oro", "", map[string]string{"RawContent": "the first field of a Go struct, and no program has one"}},
		wholePackage{"encoding/gob", "encoding/gob.oro", "", map[string]string{
			"Encoder.EncodeValue": "over reflect.Value, no set of the language's", "Decoder.DecodeValue": "over reflect.Value, no set of the language's", "CommonType": "not intended for direct use by clients, and its Id of a type the package does not give"}})
}

// AN ALIAS OF AN INSTANCE A PACKAGE KEEPS IS THAT INSTANCE AND NO OTHER: json/v2's Marshalers and Unmarshalers are two instances of one type.
func TestAKeptInstanceIsItsAlias(t *testing.T) {
	names := internalNames()
	if names["json.Marshalers"] != "typedArshalers[jsontext.Encoder]" || names["json.Unmarshalers"] != "typedArshalers[jsontext.Decoder]" {
		t.Fatalf("the manifest's aliases are read as %v", names)
	}
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	same := func(s string) string { return s }
	host := emit.Prim{Form: "json.WithMarshalers(%s)", Args: []string{goToHandIn("json", "*typedArshalers[jsontext.Encoder]")}, Result: "jsonopts.Options"}
	for ty, right := range map[string]bool{"*json.Marshalers": true, "*json.Unmarshalers": false, "json.Marshalers": false, "*json.Options": false} {
		hand := emit.Prim{Form: "json.WithMarshalers(%s)", Args: []string{ty}, Result: "json.Options"}
		if err := agreeOne(handTg.Word, "WithMarshalers", hand, host, same, same, nil); (err == nil) != right {
			t.Errorf("%s: %v", ty, err)
		}
	}
}
