package main

import (
	"regexp"
	"strconv"
	"strings"
)

// α-EQUIVALENCE OF AN EMITTED TEXT (rho-research §12, assessment-2026-12-03 §5 item 2). Two texts equal up to a bijection of
// their bound names are one program: α-conversion preserves meaning, and every host chooses its code by a value's definition and
// uses, never by its name (Go's compiler, LLVM, javac's slots, a JavaScript engine). So an emitted text that changed only by a
// renaming is correct and no slower by its form, and needs no clock to be accepted.
//
// alpha is the canonical form: each name of a class of bound names replaced by its class and its index in the order of first
// occurrence in the file. If alpha(A) == alpha(B), then B is σ(A) for the bijection between their first-occurrence orders, class
// by class, and everything else in the two texts is the same character for character. Taking the order per file rather than per
// function is sound: a name bound in two functions is still renamed by one injection; it can only miss an equivalence.
//
// The classes are each printer's names for its values, which no host or program name shares:
//   - Go, the JVM and JavaScript: `v`N with its digits' suffixes (`v12h`, `v12l`, `v19c`), and a package-level constant
//     `oro`[unit]`Big`N, numbered in the order the printer meets it, its unit the program's name in a package of several;
//   - LLVM: a local `%`name, a value's, a join's, a block's (`%v3`, `%.join7`, `%.then12`), with a block's definition `.then12:`
//     its own name without the `%`; and a metadata node `!`N.
//
// A name of a function, a host's operation, a type or a field is in no class, so it must be the same in both texts.
var alphaClasses = map[string][]alphaClass{
	".ll": {
		{"%", regexp.MustCompile(`%[A-Za-z0-9_.$-]+|(?m)^[A-Za-z0-9_.$-]+:`)},
		{"!", regexp.MustCompile(`![0-9]+\b`)},
	},
	"": {
		{"v", regexp.MustCompile(`\bv[0-9]+[a-z]*\b`)},
		{"oroBig", regexp.MustCompile(`\boro[A-Za-z0-9]*Big[0-9]+\b`)},
	},
}

type alphaClass struct {
	name string
	re   *regexp.Regexp
}

// PlantAlphaForgetsWhich writes every name of a class as the class alone, so a renaming that is no bijection (two operands
// swapped) reads as one: TestAlphaSeesASwapBehindARenaming must see it.
var PlantAlphaForgetsWhich bool

// alpha is text's canonical form under renaming, for a file named name (its extension chooses the printer's classes). A string
// or character literal is copied as it is: its contents are data, and a name-shaped run in it (`"v1"`, LLVM's `c"%d"`) is no
// name, so renaming it would make two different programs one.
func alpha(name, text string) string {
	classes := alphaClasses[""]
	if strings.HasSuffix(name, ".ll") {
		classes = alphaClasses[".ll"]
	}
	index := make([]map[string]int, len(classes))
	for i := range index {
		index[i] = map[string]int{}
	}
	code := func(seg string) string {
		for k, c := range classes {
			seg = c.re.ReplaceAllStringFunc(seg, func(tok string) string {
				key, colon := tok, ""
				// a block's definition is its name: `.then12:` is `%.then12`
				if c.name == "%" && !strings.HasPrefix(tok, "%") {
					key, colon = "%"+strings.TrimSuffix(tok, ":"), ":"
				}
				if PlantAlphaForgetsWhich {
					return "⟨" + c.name + "⟩" + colon
				}
				i, ok := index[k][key]
				if !ok {
					i = len(index[k])
					index[k][key] = i
				}
				return "⟨" + c.name + strconv.Itoa(i) + "⟩" + colon
			})
		}
		return seg
	}
	var out strings.Builder
	start := 0
	for i := 0; i < len(text); i++ {
		q := text[i]
		if q != '"' && q != '`' && q != '\'' {
			continue
		}
		// a quote opens a literal; it closes at the same quote not escaped by a backslash (a raw or template literal has none)
		j := i + 1
		for j < len(text) && text[j] != q {
			if text[j] == '\\' && q != '`' {
				j++
			}
			j++
		}
		out.WriteString(code(text[start:i]))
		end := min(j+1, len(text))
		out.WriteString(text[i:end])
		start, i = end, end-1
	}
	out.WriteString(code(text[start:]))
	return out.String()
}

// alphaEqual says the two texts of a file are one program up to a renaming of their bound names.
func alphaEqual(name, a, b string) bool { return a != b && alpha(name, a) == alpha(name, b) }
