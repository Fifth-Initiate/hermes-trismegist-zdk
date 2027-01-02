package bpp

// JSONDSL front end for the grammar in Priority_0 / Dynamic_Epistemic_Neurolinguistic_Programmer / parser.
// Parsing is iterative, ordered and lossless at the scalar-lexeme level. Operators
// execute in the existing B++ VM, not in a JavaScript interpreter or a second math engine.
import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const dslMaxNodes = 200000

type dslToken struct {
	kind     byte
	text     string
	pos, end int
}
type dslNode struct {
	kind                    byte
	text                    string
	pos, end, parent, depth int
	kids                    []int
	keys                    []string
}
type dslValue struct {
	kind byte
	raw  []byte
}

type DSLCoordinate struct {
	Offset   int   `json:"offset"`
	Parent   int   `json:"parent"`
	Depth    int   `json:"depth"`
	Position int   `json:"position"`
	Siblings int   `json:"siblings"`
	Hue      int64 `json:"hue_microdegrees"`
	Value    int64 `json:"value_millionths"`
	Chroma   int64 `json:"chroma_millionths"`
}

// DSLMeaning retains provenance that the evaluated JSON alone cannot express.
// All node indices are zero-based source preorder; -1 means no reference/operator.
type DSLMeaning struct {
	Start      int    `json:"start"`
	End        int    `json:"end"`
	Parent     int    `json:"parent"`
	SourceKind string `json:"source_kind"`
	ResultKind string `json:"result_kind"`
	Domain     string `json:"domain"`
	Reference  int    `json:"reference"`
	Origin     int    `json:"origin"`
	Operator   string `json:"operator,omitempty"`
}
type DSLResult struct {
	Source   string
	Meaning  []DSLMeaning
	Value    json.RawMessage
	Geometry []DSLCoordinate
}

// UTF-8 decoding and JSON literal validation are representation primitives.
// The NLP itself owns scanning, classification, token spans and EOS.
func (v *VM) lexDSL(s string) ([]dslToken, error) {
	if !utf8.ValidString(s) {
		return nil, fmt.Errorf("invalid UTF-8 source")
	}
	chars := make([]int64, 0, utf8.RuneCountInString(s))
	classes := make([]int64, 0, cap(chars))
	offsets := make([]int, 0, cap(chars)+1)
	for pos, r := range s {
		offsets = append(offsets, pos)
		chars = append(chars, int64(r))
		var class int64
		if unicode.IsLetter(r) || r == '_' {
			class = 1
		} else if unicode.IsDigit(r) {
			class = 2
		}
		classes = append(classes, class)
	}
	offsets = append(offsets, len(s))
	capacity := len(chars) + 1
	if capacity > dslMaxNodes {
		capacity = dslMaxNodes
	}
	v.Vecs["lex_chars"] = chars
	v.Vecs["lex_classes"] = classes
	for _, name := range []string{"lex_kinds", "lex_starts", "lex_ends"} {
		v.Vecs[name] = make([]int64, capacity)
	}
	count, e := v.call("tokenize", []int64{int64(len(chars)), int64(capacity)})
	if e != nil {
		return nil, e
	}
	if count < 0 {
		msgs := []string{"invalid token", "unterminated string", "unexpected character", "NLP token limit exceeded"}
		return nil, fmt.Errorf("%s at byte %d", msgs[v.Vars["lex_error"]], offsets[v.Vars["lex_cursor"]])
	}
	out := make([]dslToken, count)
	for i := range out {
		k := byte(v.Vecs["lex_kinds"][i])
		a := offsets[v.Vecs["lex_starts"][i]]
		b := offsets[v.Vecs["lex_ends"][i]]
		raw := s[a:b]
		if k == 's' {
			var x string
			if err := decodeDSLString([]byte(raw), &x); err != nil {
				return nil, fmt.Errorf("string at byte %d: %w", a, err)
			}
		}
		if k == 'n' && !json.Valid([]byte(raw)) {
			return nil, fmt.Errorf("invalid number at byte %d", a)
		}
		out[i] = dslToken{k, raw, a, b}
	}
	return out, nil
}

// parseDSL exposes the same native NLP syntax operation for source comparisons.
func parseDSL(s string) ([]dslNode, []int, error) {
	p, e := ParseUPLF("")
	if e != nil {
		return nil, nil, e
	}
	return NewVM(p).parseDSL(s)
}

// Go owns the byte boundary and storage allocation. The UPLF NLP operation
// decides syntax, parentage, depth, member association and completion order.
func (v *VM) parseDSL(s string) ([]dslNode, []int, error) {
	if len(s) > 8*1024*1024 {
		return nil, nil, fmt.Errorf("JSONDSL input exceeds 8 MiB")
	}
	ts, e := v.lexDSL(s)
	if e != nil {
		return nil, nil, e
	}
	if len(ts) > dslMaxNodes {
		return nil, nil, fmt.Errorf("NLP token limit exceeded")
	}
	n := len(ts) + 1
	for _, k := range []string{"input", "kind", "parent", "token", "end", "key", "depth", "frame", "state", "frame_key", "order"} {
		v.Vecs["nlp_"+k] = make([]int64, n)
	}
	for i, t := range ts {
		v.Vecs["nlp_input"][i] = int64(t.kind)
	}
	count, e := v.call("parse_iterative", []int64{int64(len(ts))})
	if e != nil {
		return nil, nil, e
	}
	if count == 0 {
		msgs := []string{"invalid syntax", "extra input", "expected object member name", "expected colon", "expected comma or object end", "expected comma or end", "identifier requires operator arguments", "expected value", "missing root"}
		return nil, nil, fmt.Errorf("JSONDSL byte %d: %s", ts[v.Vars["nlp_cursor"]].pos, msgs[v.Vars["nlp_error"]])
	}
	nodes := make([]dslNode, count)
	nodes[0] = dslNode{kind: 'r', parent: -1, depth: -1}
	for id := 1; id < len(nodes); id++ {
		t := ts[v.Vecs["nlp_token"][id]]
		parent := int(v.Vecs["nlp_parent"][id])
		nodes[id] = dslNode{kind: byte(v.Vecs["nlp_kind"][id]), text: t.text, pos: t.pos, end: ts[v.Vecs["nlp_end"][id]].end, parent: parent, depth: int(v.Vecs["nlp_depth"][id])}
		p := &nodes[parent]
		p.kids = append(p.kids, id)
		if k := v.Vecs["nlp_key"][id]; k >= 0 {
			var key string
			if e = json.Unmarshal([]byte(ts[k].text), &key); e != nil {
				return nil, nil, e
			}
			p.keys = append(p.keys, key)
		}
	}
	order := make([]int, v.Vars["nlp_order_count"])
	for i := range order {
		order[i] = int(v.Vecs["nlp_order"][i])
	}
	return nodes, order, nil
}

func dslNumber(v dslValue, real bool) (int64, error) {
	if v.kind != 'n' {
		return 0, fmt.Errorf("numeric argument required")
	}
	// Restrict exponent magnitude before allocating a big rational.
	raw := string(v.raw)
	if len(raw) > 128 {
		return 0, fmt.Errorf("numeric literal too long")
	}
	if i := strings.IndexAny(raw, "eE"); i >= 0 {
		n, e := strconv.Atoi(raw[i+1:])
		if e != nil || n > 100 || n < -100 {
			return 0, fmt.Errorf("numeric exponent out of word range")
		}
	}
	q, ok := new(big.Rat).SetString(raw)
	if !ok {
		return 0, fmt.Errorf("invalid number")
	}
	if real {
		q.Mul(q, big.NewRat(1000000, 1))
	}
	if !q.IsInt() || !q.Num().IsInt64() {
		return 0, fmt.Errorf("number not exactly representable in native word units")
	}
	return q.Num().Int64(), nil
}

// JSON allows escaped UTF-16 code units. Go's standard decoder silently
// replaces isolated surrogates by U+FFFD, which aliases distinct names.
// Reject non-scalar escapes at the representation boundary before interning.
func decodeDSLString(raw []byte, out *string) error {
	if e := json.Unmarshal(raw, out); e != nil {
		return e
	}
	for i := 1; i < len(raw)-1; i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		u, _ := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		i += 4
		if u >= 0xdc00 && u <= 0xdfff {
			return fmt.Errorf("isolated low surrogate")
		}
		if u >= 0xd800 && u <= 0xdbff {
			if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return fmt.Errorf("isolated high surrogate")
			}
			low, _ := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if low < 0xdc00 || low > 0xdfff {
				return fmt.Errorf("isolated high surrogate")
			}
			i += 6
		}
	}
	return nil
}
func dslString(v dslValue) (string, error) {
	if v.kind != 's' {
		return "", fmt.Errorf("string argument required")
	}
	var x string
	e := json.Unmarshal(v.raw, &x)
	return x, e
}
func dslInt(v int64) dslValue { return dslValue{'n', []byte(strconv.FormatInt(v, 10))} }
func dslReal(v int64) dslValue {
	q := big.NewRat(v, 1000000)
	return dslValue{'n', []byte(q.FloatString(6))}
}
func dslNull() dslValue       { return dslValue{'z', []byte("null")} }
func dslBool(v bool) dslValue { return dslValue{'b', []byte(strconv.FormatBool(v))} }
func dslArray(vals ...dslValue) dslValue {
	var b bytes.Buffer
	b.WriteByte('[')
	for i, v := range vals {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(v.raw)
	}
	b.WriteByte(']')
	return dslValue{'[', b.Bytes()}
}

// ref(name[,occurrence]) is the explicit syntax for the source's named-entity
// resolution. Scope is the nearest enclosing object with an earlier matching
// member. Repeated names remain distinct and require an occurrence index.
func (v *VM) resolveDSL(vals []dslValue, id int, args []dslValue, intern func(string) int64) (dslValue, error) {
	if len(args) < 1 || len(args) > 2 {
		return dslValue{}, fmt.Errorf("ref requires name and optional occurrence")
	}
	name, e := dslString(args[0])
	if e != nil {
		return dslValue{}, e
	}
	occurrence := int64(-1)
	if len(args) == 2 {
		occurrence, e = dslNumber(args[1], false)
		if e != nil || occurrence < 0 {
			return dslValue{}, fmt.Errorf("invalid occurrence")
		}
	}
	target, e := v.call("nlp_resolve", []int64{int64(id), intern(name), occurrence})
	if e != nil {
		return dslValue{}, e
	}
	switch target {
	case -1:
		return dslValue{}, fmt.Errorf("unresolved earlier member %q", name)
	case -2:
		return dslValue{}, fmt.Errorf("ambiguous reference %q", name)
	case -3:
		return dslValue{}, fmt.Errorf("reference occurrence out of range")
	}
	if target <= 0 || target >= int64(len(vals)) || vals[target].kind == 0 {
		return dslValue{}, fmt.Errorf("invalid native reference target")
	}
	if _, e = v.call("nlp_bind", []int64{int64(id), target}); e != nil {
		return dslValue{}, e
	}
	return vals[target], nil
}

// The NLP validates the operator and each argument in B++. This adapter converts
// literal representation into words and serializes the native result descriptor.
func (v *VM) callDSL(name string, args []dslValue, id int, vals []dslValue, intern func(string) int64) (dslValue, error) {
	op, e := v.call("nlp_operator", []int64{int64(TokenWord(name)), int64(len(args))})
	if e != nil {
		return dslValue{}, e
	}
	if op == -1 {
		return dslValue{}, fmt.Errorf("undefined JSONDSL operator %s", name)
	}
	if op == -2 {
		return dslValue{}, fmt.Errorf("%s: wrong argument count", name)
	}
	words := make([]int64, len(args))
	for i, a := range args {
		kind, e := v.call("nlp_argument", []int64{op, int64(i), int64(a.kind)})
		if e != nil {
			return dslValue{}, e
		}
		if kind == 0 {
			return dslValue{}, fmt.Errorf("%s argument %d: incompatible value type", name, i+1)
		}
		if kind == 's' {
			var w string
			w, e = dslString(a)
			if e == nil {
				words[i] = int64(TokenWord(w))
			}
		} else {
			words[i], e = dslNumber(a, kind == 'r')
		}
		if e != nil {
			return dslValue{}, fmt.Errorf("%s argument %d: %w", name, i+1, e)
		}
	}
	v.Vecs["nlp_result_operator"][id] = op + 1
	resultKind := v.Vecs["nlp_op_result"][op]
	if resultKind == 'v' {
		return v.resolveDSL(vals, id, args, intern)
	}
	x, e := v.call(name, words)
	if e != nil {
		return dslValue{}, e
	}
	switch resultKind {
	case 'r':
		return dslReal(x), nil
	case 'n':
		return dslInt(x), nil
	case 'b':
		return dslBool(x != 0), nil
	case 'a':
		if v.Vecs["nlp_op_nullable"][op] != 0 && x == 0 {
			return dslNull(), nil
		}
		fields := make([]dslValue, v.Vecs["nlp_op_field_count"][op])
		for i := range fields {
			off := op*8 + int64(i)
			key := tokenText[uint64(v.Vecs["nlp_op_fields"][off])]
			if key == "@arg0" {
				fields[i] = args[0]
				continue
			}
			if v.Vecs["nlp_op_field_types"][off] == 'n' {
				fields[i] = dslInt(v.Vars[key])
			} else {
				fields[i] = dslReal(v.Vars[key])
			}
		}
		return dslArray(fields...), nil
	}
	return dslValue{}, fmt.Errorf("unhandled result for %s", name)
}

// EvalJSONDSL executes one complete document transactionally on a live B++ VM.
// Syntax is checked before execution. Every source member is preserved, including
// repeated keys. Native functions share a state; a failed later operation rolls
// back earlier mutations. Geometry is stored in accessible B++ vectors.
func (v *VM) EvalJSONDSL(source string) (result DSLResult, err error) {
	if !v.P.StrictCalls || v.P.Funcs["hvc"] == nil {
		return result, fmt.Errorf("JSONDSL requires a native UPLF VM")
	}
	vars := make(map[string]int64, len(v.Vars))
	for k, x := range v.Vars {
		vars[k] = x
	}
	vecs := make(map[string][]int64, len(v.Vecs))
	for k, x := range v.Vecs {
		vecs[k] = append([]int64(nil), x...)
	}
	oldR, oldRet := v.R, v.Ret
	defer func() {
		if err != nil {
			v.Vars = vars
			v.Vecs = vecs
			v.R, v.Ret = oldR, oldRet
		}
	}()
	nodes, order, e := v.parseDSL(source)
	if e != nil {
		return result, e
	}
	// Allocate storage; the native NLP computes HVC and sibling denominators.
	geometry := make([]DSLCoordinate, len(nodes)-1)
	for _, name := range []string{"nlp_children", "nlp_position", "nlp_siblings", "nlp_first_child", "nlp_last_child", "nlp_next_sibling", "nlp_symbol", "nlp_complete", "nlp_ref_target", "nlp_origin", "nlp_domain", "nlp_result_kind", "nlp_result_operator"} {
		v.Vecs[name] = make([]int64, len(nodes))
	}
	for _, name := range []string{"json_hues", "json_values", "json_chromas"} {
		v.Vecs[name] = make([]int64, len(geometry))
	}
	if _, e = v.call("nlp_geometry", []int64{int64(len(nodes))}); e != nil {
		return result, e
	}
	symbols := map[string]int64{}
	intern := func(s string) int64 {
		if id, ok := symbols[s]; ok {
			return id
		}
		id := int64(len(symbols) + 1)
		symbols[s] = id
		return id
	}
	// The host interns exact decoded strings. Native syntax and geometry own
	// parent, sibling, position and scope relations.
	for _, n := range nodes {
		if n.kind == '{' {
			for j, k := range n.kids {
				v.Vecs["nlp_symbol"][k] = intern(n.keys[j])
			}
		}
	}
	for i := range geometry {
		id := i + 1
		n := nodes[id]
		geometry[i] = DSLCoordinate{n.pos, n.parent - 1, n.depth, int(v.Vecs["nlp_position"][id]), int(v.Vecs["nlp_siblings"][id]), v.Vecs["json_hues"][i], v.Vecs["json_values"][i], v.Vecs["json_chromas"][i]}
	}
	vals := make([]dslValue, len(nodes))
	total := 0
	for _, id := range order {
		n := nodes[id]
		action, e := v.call("nlp_action", []int64{int64(id)})
		if e != nil {
			return result, e
		}
		switch action {
		case 1:
			vals[id] = dslValue{n.kind, []byte(n.text)}
		case 2, 3:
			args := make([]dslValue, len(n.kids))
			for i, k := range n.kids {
				args[i] = vals[k]
			}
			switch n.kind {
			case '[':
				vals[id] = dslArray(args...)
			case '{':
				var b bytes.Buffer
				b.WriteByte('{')
				for i, a := range args {
					if i > 0 {
						b.WriteByte(',')
					}
					key, _ := json.Marshal(n.keys[i])
					b.Write(key)
					b.WriteByte(':')
					b.Write(a.raw)
				}
				b.WriteByte('}')
				vals[id] = dslValue{'{', b.Bytes()}
			case 'c':
				vals[id], e = v.callDSL(n.text, args, id, vals, intern)
				if e != nil {
					return result, fmt.Errorf("JSONDSL byte %d: %w", n.pos, e)
				}
			}
		}
		if _, e = v.call("nlp_finish", []int64{int64(id), int64(vals[id].kind), v.Vecs["nlp_result_operator"][id]}); e != nil {
			return result, e
		}
		total += len(vals[id].raw)
		if total > 64*1024*1024 {
			return result, fmt.Errorf("JSONDSL expanded result exceeds memory limit")
		}
	}
	meaning := make([]DSLMeaning, len(geometry))
	domains := []string{"unresolved", "literal-null", "defined", "undefined-operation"}
	for i := range meaning {
		id := i + 1
		n := nodes[id]
		m := DSLMeaning{Start: n.pos, End: n.end, Parent: n.parent - 1, SourceKind: string(n.kind), ResultKind: string(rune(v.Vecs["nlp_result_kind"][id])), Domain: domains[v.Vecs["nlp_domain"][id]], Reference: int(v.Vecs["nlp_ref_target"][id]) - 1, Origin: int(v.Vecs["nlp_origin"][id]) - 1}
		if op := v.Vecs["nlp_result_operator"][id]; op > 0 {
			m.Operator = TokenLiteral(v.Vecs["nlp_op_names"][op-1])
		}
		meaning[i] = m
	}
	return DSLResult{Source: source, Meaning: meaning, Value: json.RawMessage(vals[nodes[0].kids[0]].raw), Geometry: geometry}, nil
}
