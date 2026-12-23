package build

import (
	"crypto/x509/pkix"
	"reflect"
	"strings"
	"testing"
)

// THE SCHEMA IS THE STRUCTS': examples/codec/asn1of.oro has a definition of every struct under a revocation list, a line of every field, and of each word of a field's tag what RFC 5280 writes.
func TestAsn1ofWritesTheStructsOfARevocationList(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "../../examples/codec/asn1of.oro")("")
	defs := map[string][]string{}
	for d := range strings.SplitSeq(strings.TrimSpace(got), "\n}") {
		name, fields, ok := strings.Cut(strings.TrimSpace(d), " ::= SEQUENCE {\n")
		if ok {
			defs[name] = strings.Split(fields, ",\n")
		}
	}
	types := []reflect.Type{reflect.TypeFor[pkix.CertificateList](), reflect.TypeFor[pkix.TBSCertificateList](), reflect.TypeFor[pkix.AlgorithmIdentifier](), reflect.TypeFor[pkix.AttributeTypeAndValue](),
		reflect.TypeFor[pkix.RevokedCertificate](), reflect.TypeFor[pkix.Extension]()}
	if len(defs) != len(types) {
		t.Fatalf("%d definitions, and the structs are %d:\n%s", len(defs), len(types), got)
	}
	for _, s := range types {
		i := 0
		for f := range s.Fields() {
			if f.Name == "Raw" {
				continue
			}
			if i >= len(defs[s.Name()]) {
				t.Fatalf("%s has no %s:\n%s", s.Name(), f.Name, got)
			}
			line, tag := strings.TrimSpace(defs[s.Name()][i]), f.Tag.Get("asn1")
			if !strings.HasPrefix(line, f.Name+" ") || strings.Contains(tag, "tag:0") != strings.Contains(line, "[0] EXPLICIT") || strings.Contains(tag, "default:0") != strings.Contains(line, "DEFAULT 0") ||
				(strings.Contains(tag, "optional") && !strings.Contains(tag, "default:")) != strings.HasSuffix(line, " OPTIONAL") {
				t.Errorf("%s.%s, whose tag is %q: %q", s.Name(), f.Name, tag, line)
			}
			i++
		}
	}
	for _, w := range []string{"Issuer SEQUENCE OF SET OF AttributeTypeAndValue,", "Extensions [0] EXPLICIT SEQUENCE OF Extension OPTIONAL", "SignatureValue BIT STRING", "SerialNumber INTEGER,", "Algorithm OBJECT IDENTIFIER,", "Critical BOOLEAN OPTIONAL,"} {
		if !strings.Contains(got, "    "+w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
}
