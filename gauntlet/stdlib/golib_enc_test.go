package stdlib

// EVERY NAME OF THESE PACKAGES IS DECLARED, OR SAID HERE NOT TO BE AND WHY (TestEveryNameIsDeclaredOrSaidNotToBe, golib3-enc-2026-12-23).
// net, crypto/tls and text/template/parse have names this list does not read, a method had by an inclusion or a module written on one line: coverage.go counts them.
func init() {
	// A TYPE A LATER GO MADE AN ALIAS, `type RawMessage = jsontext.Value` (go1.27.txt), stands in go1.txt as it was, and manifestSlices reads the manifests in no order and keeps the last line.
	if manifestSlices(); manifestType != nil {
		manifestType["go/encoding/json.RawMessage"] = "= jsontext.Value"
		manifestType["go/html/template.FuncMap"] = "= template.FuncMap"
	}
	const (
		panics     = "panics where the other answers its error: a program writes `expect`"
		channel    = "a channel, which Go says a context replaces"
		deprecated = "deprecated by Go, which names what replaces it"
	)
	wholePackages = append(wholePackages,
		wholePackage{"net/netip", "net/netip.oro", "", map[string]string{"MustParseAddr": panics, "MustParseAddrPort": panics, "MustParsePrefix": panics}},
		wholePackage{"net/rpc", "net/rpc.oro", "", nil},
		wholePackage{"net/http", "net/http.oro", "", map[string]string{"HandlerFunc.ServeHTTP": "a HandlerFunc is the program's function: HandlerOf(f) is the Handler whose ServeHTTP is f",
			"CloseNotifier": channel, "Transport.RoundTrip": "RoundTripper's, by the inclusion"}},
		wholePackage{"database/sql", "database/sql.oro", "", nil},
		wholePackage{"database/sql/driver", "database/sql/driver.oro", "", map[string]string{
			"Bool": "declared as BoolConverter", "Int32": "declared as Int32Converter", "String": "declared as StringConverter",
			"Execer": deprecated, "Queryer": deprecated, "ColumnConverter": deprecated}},
		wholePackage{"crypto/dsa", "crypto/dsa.oro", "", nil},
		wholePackage{"crypto/x509", "crypto/x509.oro", "", map[string]string{}},
		wholePackage{"crypto/x509/pkix", "crypto/x509/pkix.oro", "", map[string]string{"Name.FillFromRDNSequence": "declared as Name.filled, the function it computes on a fresh Name"}},
		wholePackage{"html/template", "html/template.oro", "", map[string]string{"Must": panics}},
		wholePackage{"text/template", "text/template.oro", "", map[string]string{"Must": panics}},
		wholePackage{"text/scanner", "text/scanner.oro", "", map[string]string{"Position.IsValid": "a pointer's method, of a place that is a value here: Line(p) > 0"}},
		wholePackage{"hash/maphash", "hash/maphash.oro", "", nil},
		wholePackage{"uuid", "uuid.oro", "", map[string]string{"MustParse": panics}},
	)
}
