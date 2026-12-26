package winhdr

import (
	"regexp"
	"slices"
	"strings"
)

// SAL, READ: what an annotation says of a parameter, in the terms a declaration has. An annotation this does not know is kept by its name (Other), and a pointer that has no direction but such a one is left out.

// Dir is what a parameter's annotations say together.
type Dir struct {
	In, Out, Opt     bool
	Z, ZZ            bool   // ends in a zero; in two
	Counted          bool   // it is a table
	Count            string // of what many, an expression over the parameters
	Bytes            bool   // of bytes and not of elements
	OutPtr           bool   // answers a pointer
	Reserved         bool
	NotNull, MayNull bool
	Lo, Hi           string // _In_range_
	Success          string // a result's
	Word, Said       bool   // a direction by the word IN or OUT, which says nothing of how many; and by SAL, which does
	StructSize       string // a record's own size is this field
	Other            []string
	Unread           string // an annotation of a direction with a word this does not know
}

var (
	reOld  = regexp.MustCompile(`^__(deref_)?(opt_)?(in|out|inout)((?:_[a-z]+)*)$`)
	reNew  = regexp.MustCompile(`^_(In|Out|Inout|Outptr|Outref|COM_Outptr)((?:_[A-Za-z]+)*)_$`)
	reNLS  = regexp.MustCompile(`_When_\(\((\w+)\) >= 0, _In_reads_\((\w+)\)\)`)
	reStr  = regexp.MustCompile(`"([^"]*)"`)
	silent = map[string]bool{ // said, and no declaration says it: of a check at the call, of an analyser's, of a caller's thread
		"_Must_inspect_result_": true, "_Check_return_": true, "_Printf_format_string_": true, "_Scanf_format_string_": true, "_Const_": true, "_Points_to_data_": true,
		"_Use_decl_annotations_": true, "_Pre_valid_": true, "_Post_valid_": true, "_Valid_": true, "_Literal_": true, "_Pre_notnull_": true, "_Notnull_": true,
		"_Writable_elements_": true, "_Readable_elements_": true, "_Writable_bytes_": true, "_Readable_bytes_": true, "_Null_": true, "_Notliteral_": true, "_Enum_is_bitflag_": true}
)

func (d *Dir) words(kind string, ws []string, args string, old bool) {
	d.Said = true
	switch kind {
	case "In":
		d.In = true
	case "Out":
		d.Out = true
	case "Inout":
		d.In, d.Out = true, true
	default: // what follows is of the pointer it answers, how long and until when, but that none need be asked for
		d.Out, d.OutPtr = true, true
		d.Opt = d.Opt || len(ws) > 0 && ws[0] == "opt"
		return
	}
	n := 0
	for _, w := range ws {
		switch w {
		case "opt":
			d.Opt = true
		case "z", "string":
			d.Z = true
		case "", "nz", "all", "full", "to", "post", "part", "or", "maybenull", "notnull", "result", "valid":
		case "reads", "writes", "updates", "ecount", "bcount", "xcount", "buffer":
			d.Counted = true
			d.Bytes = w == "bcount"
			n = 1
		case "count", "cap", "bytecount", "bytecap", "bytecapcount": // SAL as it was at first, _In_count_(n)
			d.Counted, d.Bytes, n = true, strings.HasPrefix(w, "byte"), 1
		case "bytes":
			d.Bytes = true
		case "range":
			d.Lo, d.Hi, _ = strings.Cut(args, ",")
			d.Lo, d.Hi = strings.TrimSpace(d.Lo), strings.TrimSpace(d.Hi)
		default:
			d.Other, d.Unread = append(d.Other, w), "_"+strings.Join(append([]string{kind}, ws...), "_")+"_"
		}
	}
	if n == 1 {
		d.Count = firstArg(args)
	}
}

// firstArg is the first of a list's arguments.
func firstArg(s string) string {
	depth := 0
	for i, c := range s {
		switch c {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				return strings.TrimSpace(s[:i])
			}
		}
	}
	return strings.TrimSpace(s)
}

// Read is what annotations say, a typedef's own first.
func (d *Dir) Read(as []Ann) {
	for _, a := range as {
		d.one(a)
	}
}

func (d *Dir) one(a Ann) {
	n := a.Name
	if strings.HasPrefix(n, "_SA_annotes") {
		m := reStr.FindStringSubmatch(a.Args)
		if m == nil {
			return
		}
		n = m[1]
		if strings.HasPrefix(n, "__RPC__") {
			d.one(Ann{Name: "__" + strings.TrimPrefix(n, "__RPC__"), Args: a.Args})
		}
		return
	}
	switch n {
	case "_In_NLS_string_": // _GrouP_ below says how many
		return
	case "_GrouP_": // of a text whose count may be −1, for one that ends in a zero: the count is what a program gives
		if m := reNLS.FindStringSubmatch(a.Args); m != nil && m[1] == m[2] {
			d.In, d.Counted, d.Count = true, true, m[1]
			return
		}
	case "IN":
		d.In, d.Word = true, true
		return
	case "OUT":
		d.Out, d.Word = true, true
		return
	case "OPTIONAL":
		d.Opt = true
		return
	case "_Always_", "_Group_": // whatever the call answers, what is in it; and what goes together, LPOLESTR's zero
		r := &Reader{Types: map[string]*Type{}, toks: Lex(nil, a.Args, 0, 0)}
		for r.tok() != "" {
			d.one(r.annotation())
		}
		return
	case "RESERVED", "__reserved", "_Reserved_":
		d.Reserved, d.In, d.Opt = true, true, true
		return
	case "_Null_terminated_", "__nullterminated":
		d.Z = true
		return
	case "_NullNull_terminated_", "__nullnullterminated":
		d.ZZ = true
		return
	case "_Maybenull_", "_Pre_maybenull_", "_Pre_opt_valid_", "_Pre_opt_bytecount_":
		d.Opt = true
		return
	case "_Ret_maybenull_", "_Ret_maybenull_z_", "_Post_maybenull_", "_Ret_opt_valid_":
		d.MayNull = true
		return
	case "_Ret_notnull_", "_Ret_z_", "_Ret_valid_":
		d.NotNull = true
		return
	case "_Success_", "__success":
		d.Success = a.Args
		return
	case "_Struct_size_bytes_":
		d.StructSize = a.Args
		return
	case "_Field_z_":
		d.Z = true
		return
	case "_Frees_ptr_", "__drv_freesMem", "_Post_invalid_", "_Post_ptr_invalid_":
		d.In = true
		return
	case "_Frees_ptr_opt_":
		d.In, d.Opt = true, true
		return
	}
	if silent[n] {
		return
	}
	if m := reNew.FindStringSubmatch(n); m != nil {
		d.words(m[1], strings.Split(strings.Trim(m[2], "_"), "_"), a.Args, false)
		return
	}
	if m := reOld.FindStringSubmatch(n); m != nil {
		k := map[string]string{"in": "In", "out": "Out", "inout": "Inout"}[m[3]]
		ws := strings.Split(strings.Trim(m[4], "_"), "_")
		if m[1] != "" && k != "In" { // `__deref_out_opt`: what is answered may be NULL; that its pointer may is `__deref_opt_out`
			k = "Outptr"
			ws = slices.DeleteFunc(ws, func(w string) bool { return w == "opt" })
		}
		d.words(k, ws, a.Args, true)
		if m[2] != "" {
			d.Opt = true
		}
		return
	}
	d.Other = append(d.Other, n)
}
