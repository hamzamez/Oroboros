package main

import (
	"os"
	"regexp"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A CALLBACK IS CALLED AT ITS CLAIM'S CONVENTION (ADR 0133): WNDPROC is `stdcall`, so on i686, where stdcall and cdecl differ
// (the callee pops its arguments), the window procedure is defined `x86_stdcallcc`; at cdecl Windows' caller finds its stack
// unbalanced after the first message. x86_64 has one convention, so no program of the default sweep sees it, and windows32's
// emission baseline has not been run since 11-20 (readers-2026-12-10): the witness reads the definition itself. Planted:
// ir.PlantCallbackCdecl prints every callback at the C convention.
func TestACallbackIsAtItsClaimsConventionOnI686(t *testing.T) {
	src, err := os.ReadFile("../../examples/native/wndproc-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	stdcall := regexp.MustCompile(`(?m)^define internal x86_stdcallcc i32 @"[^"]*~cb~`)
	code, err := surfaceGen(t, "windows32", map[string]string{"p.oro": string(src)})
	if err != nil {
		t.Fatal(err)
	}
	if !stdcall.MatchString(code) {
		t.Fatalf("the window procedure is not defined x86_stdcallcc on windows32:\n%s", code)
	}
	ir.PlantCallbackCdecl = true
	code, err = surfaceGen(t, "windows32", map[string]string{"p.oro": string(src)})
	ir.PlantCallbackCdecl = false
	if err == nil && stdcall.MatchString(code) {
		t.Error("ir.PlantCallbackCdecl: the window procedure is still stdcall, so this test cannot see the convention")
	}
}
