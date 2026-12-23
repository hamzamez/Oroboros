package stdlib

// What the check of the hand declarations reads for the packages of golib3-enc-2026-12-23.
func init() {
	// A TYPE A LATER GO MADE AN ALIAS, `type RawMessage = jsontext.Value` (go1.27.txt), stands in go1.txt as it was, and manifestSlices reads the manifests in no order and keeps the last line.
	if manifestSlices(); manifestType != nil {
		manifestType["go/encoding/json.RawMessage"] = "= jsontext.Value"
	}
}
