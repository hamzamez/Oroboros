//go:build ignore

// Conformance runner for the Go target. See README.md.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	b, err := os.ReadFile("cases.json")
	if err != nil {
		panic(err)
	}
	var cases []string
	if err := json.Unmarshal(b, &cases); err != nil {
		panic(err)
	}
	for _, s := range cases {
		f := strings.Fields(s) // the specified semantics
		out, _ := json.Marshal(f)
		fmt.Printf("%d %s\n", len(f), out)
	}
	// eq-string, Δ on Σ* (ADR 0186): the lowering in targets/go/builtin.oro
	for _, a := range cases {
		row := make([]byte, len(cases))
		for j, b := range cases {
			row[j] = '0'
			if a == b {
				row[j] = '1'
			}
		}
		fmt.Printf("eq %s\n", row)
	}
}
