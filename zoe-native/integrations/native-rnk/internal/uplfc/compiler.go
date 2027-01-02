// Package uplfc compiles ordered UPLF JSON objects into B++ machine cells.
// Objects are ordered member occurrences, not dictionaries.
package uplfc

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

//go:embed uplf.bpp
var program string

const (
	object      = 1
	array       = 2
	stringValue = 3
	number      = 4
	boolean     = 5
	null        = 6
)
const Scale = 1000000

type Node struct {
	Kind        int
	Key, Value  string
	Parent, End int
}
type Image struct {
	Nodes                                                []Node
	Roots                                                [2]int
	Early, AUC                                           [22]int
	Steps                                                [22]int64
	Wolf                                                 []int64
	Primes                                               [22]int64
	Names                                                [22]string
	Phase                                                [4]int64
	UntapX, UntapP, UntapExpected                        []int64
	KripkeRows                                           []int64
	StateL, Sigma, DNum, DDen                            int64
	Dimension, Null, Spectrum, AnomalyPlus, AnomalyMinus int64
}

// readNode preserves every key occurrence (including repeated keys) and every
// number's original decimal lexeme. End is the exclusive preorder subtree end.
func (im *Image) readNode(d *json.Decoder, parent int, key string) (int, error) {
	tok, err := d.Token()
	if err != nil {
		return 0, err
	}
	id := len(im.Nodes)
	im.Nodes = append(im.Nodes, Node{Key: key, Parent: parent})
	n := Node{Key: key, Parent: parent}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			n.Kind = object
			for d.More() {
				k, e := d.Token()
				if e != nil {
					return 0, e
				}
				s, ok := k.(string)
				if !ok {
					return 0, fmt.Errorf("object key at %d", d.InputOffset())
				}
				if _, e = im.readNode(d, id, s); e != nil {
					return 0, e
				}
			}
		case '[':
			n.Kind = array
			for d.More() {
				if _, e := im.readNode(d, id, ""); e != nil {
					return 0, e
				}
			}
		default:
			return 0, fmt.Errorf("unexpected delimiter %c", t)
		}
		if _, err = d.Token(); err != nil {
			return 0, err
		}
	case string:
		n.Kind = stringValue
		n.Value = t
	case json.Number:
		n.Kind = number
		n.Value = t.String()
	case bool:
		n.Kind = boolean
		n.Value = strconv.FormatBool(t)
	case nil:
		n.Kind = null
	default:
		return 0, fmt.Errorf("unsupported JSON token %T", tok)
	}
	n.End = len(im.Nodes)
	im.Nodes[id] = n
	return id, nil
}
func (im *Image) read(data []byte) (int, error) {
	d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	d.UseNumber()
	id, e := im.readNode(d, 0, "")
	if e != nil {
		return 0, e
	}
	if _, e = d.Token(); e != io.EOF {
		return 0, fmt.Errorf("extra or malformed JSON after root: %v", e)
	}
	return id, nil
}
func (im *Image) children(id int) []int {
	var out []int
	if id <= 0 || id >= len(im.Nodes) {
		return out
	}
	for i := id + 1; i < im.Nodes[id].End; i = im.Nodes[i].End {
		out = append(out, i)
	}
	return out
}
func (im *Image) child(id int, key string) int {
	for _, i := range im.children(id) {
		if im.Nodes[i].Key == key {
			return i
		}
	}
	return 0
}
func (im *Image) path(id int, keys ...string) int {
	for _, k := range keys {
		id = im.child(id, k)
	}
	return id
}
func (im *Image) val(id int) string {
	if id <= 0 || id >= len(im.Nodes) {
		return ""
	}
	return im.Nodes[id].Value
}
func (im *Image) int(id int) (int64, error) { return strconv.ParseInt(im.val(id), 10, 64) }
func (im *Image) scaled(id int) (int64, error) {
	v, e := strconv.ParseFloat(im.val(id), 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > float64(math.MaxInt64)/Scale {
		return 0, fmt.Errorf("invalid scaled number at node %d", id)
	}
	return int64(math.Round(v * Scale)), nil
}
func prime(n int64) bool {
	if n < 2 {
		return false
	}
	for d := int64(2); d <= n/d; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func Build(early, holocron []byte) (*Image, error) {
	im := &Image{Nodes: []Node{{}}}
	var e error
	im.Roots[0], e = im.read(early)
	if e != nil {
		return nil, fmt.Errorf("Priority_0: %w", e)
	}
	im.Roots[1], e = im.read(holocron)
	if e != nil {
		return nil, fmt.Errorf("Holocron: %w", e)
	}
	r := im.Roots[0]
	first := im.child(r, "AXIOMATIC_USE_CASES")
	if first == 0 {
		return nil, fmt.Errorf("missing original AUC0")
	}
	im.Early[0] = im.child(first, "main")
	pending := -1
	for _, i := range im.children(r) {
		switch im.Nodes[i].Key {
		case "use_case_id":
			n, e := im.int(i)
			if e != nil || n < 1 || n > 21 {
				return nil, fmt.Errorf("historical AUC id at %d", i)
			}
			pending = int(n)
		case "main":
			if pending < 1 || im.Early[pending] != 0 {
				return nil, fmt.Errorf("unpaired historical main %d", i)
			}
			im.Early[pending] = i
			pending = -1
		}
	}
	h := im.path(im.Roots[1], "holocron_archive")
	a := im.child(h, "use_cases")
	cod := im.child(h, "codon_qudit_canonical_realization")
	for i := 0; i < 22; i++ {
		im.AUC[i] = im.child(a, strconv.Itoa(i))
		if im.AUC[i] == 0 || im.Early[i] == 0 {
			return nil, fmt.Errorf("missing AUC %d", i)
		}
		n, e := im.int(im.child(im.AUC[i], "axiomatic_use_case"))
		if e != nil || n != int64(i) {
			return nil, fmt.Errorf("AUC identity mismatch %d", i)
		}
	}
	steps := im.children(im.path(cod, "explicit_data", "transport_steps_full"))
	if len(steps) != 22 {
		return nil, fmt.Errorf("Holocron transport count %d", len(steps))
	}
	original := im.children(im.path(r, "Dynamic_Epistemic_Neurolinguistic_Programmer", "constants", "transport_steps"))
	if len(original) != 22 {
		return nil, fmt.Errorf("original transport count %d", len(original))
	}
	p := int64(1)
	for i, id := range steps {
		label := fmt.Sprintf("s%d", i+1)
		if im.val(im.child(id, "id")) != label || im.val(im.child(original[i], "id")) != label {
			return nil, fmt.Errorf("step id %d", i)
		}
		im.Steps[i], e = im.scaled(im.child(id, "value"))
		if e != nil {
			return nil, e
		}
		im.Names[i] = im.val(im.path(im.AUC[0], "fundamental_prepositions", fmt.Sprintf("P%d", i+1), "name"))
		if im.Names[i] == "" {
			return nil, fmt.Errorf("missing P%d", i+1)
		}
		for p++; !prime(p); p++ {
		}
		im.Primes[i] = p
	}
	for _, id := range im.children(im.path(cod, "layers", "wolf_vanishing_cycles_and_tempering", "wolf_set")) {
		n, e := im.int(id)
		if e != nil {
			return nil, e
		}
		im.Wolf = append(im.Wolf, n)
	}
	if len(im.Wolf) != 6 {
		return nil, fmt.Errorf("wolf count %d", len(im.Wolf))
	}
	im.Dimension, e = im.int(im.path(cod, "basis", "total_dimension"))
	if e != nil {
		return nil, e
	}
	// The explicit diagonal Z is the implementation surface, not the conflicting log_phi formula.
	phases := im.path(cod, "layers", "codon_geometry_and_operators", "phase_operator_Z", "numerical_phases")
	for i, b := range []string{"b=2", "b=3", "b=5", "b=7"} {
		s := im.val(im.child(phases, b))
		switch s {
		case "0":
			im.Phase[i] = 0
		case "-1":
			im.Phase[i] = Scale
		default:
			prefix := "exp(iπ · "
			if !strings.HasPrefix(s, prefix) || !strings.HasSuffix(s, ")") {
				return nil, fmt.Errorf("phase %s: %q", b, s)
			}
			x, e := strconv.ParseFloat(strings.TrimSuffix(strings.TrimPrefix(s, prefix), ")"), 64)
			if e != nil {
				return nil, e
			}
			im.Phase[i] = int64(math.Round(x * Scale))
		}
	}
	// The source states 64 basis states + one distinguished null, and six zero modes.
	im.Null = im.Dimension + 1
	im.Spectrum = im.Dimension + int64(len(im.Wolf))
	im.AnomalyPlus = 3 * 3
	im.AnomalyMinus = -int64(len(im.Wolf)) * 3 / 2
	consts := im.path(r, "Dynamic_Epistemic_Neurolinguistic_Programmer", "constants")
	im.StateL, e = im.scaled(im.child(consts, "L"))
	if e != nil {
		return nil, e
	}
	im.Sigma, e = im.scaled(im.child(consts, "sigma"))
	if e != nil {
		return nil, e
	}
	dim := im.val(im.path(consts, "fractalDimensions", "D_E"))
	if _, e = fmt.Sscanf(dim, "%d/%d", &im.DNum, &im.DDen); e != nil || im.DDen <= 0 {
		return nil, fmt.Errorf("fractal dimension %q", dim)
	}
	directives := im.children(im.path(r, "SYSTEM_INIT", "response_generation_turn", "UNTAP", "directives"))
	if len(directives) == 0 {
		return nil, fmt.Errorf("missing UNTAP")
	}
	for _, n := range im.children(im.path(directives[0], "computations", "tokens")) {
		x, e := im.scaled(im.path(n, "z", "real"))
		if e != nil {
			return nil, e
		}
		y, e := im.scaled(im.path(n, "z", "imag"))
		if e != nil || y != 0 {
			return nil, fmt.Errorf("UNTAP real-axis case required")
		}
		p, e := im.int(im.child(n, "p"))
		if e != nil || p <= 0 {
			return nil, fmt.Errorf("UNTAP period")
		}
		v, e := im.scaled(im.child(n, "R_z_p"))
		if e != nil {
			return nil, e
		}
		im.UntapX = append(im.UntapX, x)
		im.UntapP = append(im.UntapP, p)
		im.UntapExpected = append(im.UntapExpected, v)
	}
	if len(im.UntapX) != 2 {
		return nil, fmt.Errorf("UNTAP token count")
	}
	worlds := map[string]int{"w1": 0, "w2": 1, "w3": 2, "w4": 3, "w5": 4, "w6": 5, "wn": 6}
	for _, agent := range []string{"External_Zoë", "Meningeal_Zoë", "Internal_Zoë"} {
		rows := make([]int64, 7)
		for _, edge := range im.children(im.path(cod, "explicit_data", "kripke_specific_relations", agent)) {
			pair := im.children(edge)
			if len(pair) != 2 {
				return nil, fmt.Errorf("Kripke edge")
			}
			a, ok := worlds[im.val(pair[0])]
			b, ok2 := worlds[im.val(pair[1])]
			if !ok || !ok2 {
				return nil, fmt.Errorf("unknown world")
			}
			rows[a] |= 1 << b
		}
		im.KripkeRows = append(im.KripkeRows, rows...)
	}
	return im, nil
}

func vector(b *strings.Builder, name string, xs []int64) {
	fmt.Fprintf(b, "%s[] ", name)
	for i, x := range xs {
		if i > 0 {
			b.WriteString(",")
		}
		if i%24 == 0 {
			b.WriteString("\n")
		}
		fmt.Fprint(b, x)
	}
	b.WriteString(";\n")
}
func scalar(b *strings.Builder, name string, x int64) { fmt.Fprintf(b, "%s %d;\n", name, x) }

// Compile returns native B++ source. Seven-byte little-endian cells preserve UTF-8
// without interning arbitrary source text into the speech vocabulary. Length and
// type are independent of value: zero and JSON null are never end markers.
func Compile(early, holocron []byte) (string, error) {
	im, e := Build(early, holocron)
	if e != nil {
		return "", e
	}
	var b strings.Builder
	var packed, records []int64
	intern := map[string]int64{"": 0}
	pack := func(s string) int64 {
		if x, ok := intern[s]; ok {
			return x
		}
		off := int64(len(packed))
		raw := []byte(s)
		for i := 0; i < len(raw); i += 7 {
			var w int64
			for k := 0; k < 7 && i+k < len(raw); k++ {
				w |= int64(raw[i+k]) << uint(8*k)
			}
			packed = append(packed, w)
		}
		intern[s] = off
		return off
	}
	for _, n := range im.Nodes {
		records = append(records, int64(n.Kind), int64(n.Parent), pack(n.Key), int64(len(n.Key)), pack(n.Value), int64(len(n.Value)), int64(n.End))
	}
	b.WriteString("/* Generated ordered UPLF machine image: historical Priority_0 + Holocron v1.8. */\n")
	scalar(&b, "uplf_count", int64(len(im.Nodes)))
	scalar(&b, "uplf_payload_count", int64(len(packed)))
	scalar(&b, "uplf_scale", Scale)
	scalar(&b, "uplf_dimension", im.Dimension)
	scalar(&b, "uplf_L", im.StateL)
	scalar(&b, "uplf_sigma", im.Sigma)
	scalar(&b, "uplf_d_num", im.DNum)
	scalar(&b, "uplf_d_den", im.DDen)
	vector(&b, "uplf_untap_x", im.UntapX)
	vector(&b, "uplf_untap_p", im.UntapP)
	// Signed numeric literals are supported by the B++ initializer parser.
	vector(&b, "uplf_untap_expected", im.UntapExpected)
	vector(&b, "uplf_kripke", im.KripkeRows)
	scalar(&b, "uplf_null", im.Null)
	scalar(&b, "uplf_spectrum", im.Spectrum)
	scalar(&b, "uplf_anomaly_plus", im.AnomalyPlus)
	scalar(&b, "uplf_anomaly_minus_magnitude", -im.AnomalyMinus)
	vector(&b, "uplf_nodes", records)
	vector(&b, "uplf_payload", packed)
	vec := func(name string, a []int) {
		x := make([]int64, len(a))
		for i, v := range a {
			x[i] = int64(v)
		}
		vector(&b, name, x)
	}
	vec("uplf_roots", im.Roots[:])
	vec("uplf_early", im.Early[:])
	vec("uplf_auc", im.AUC[:])
	vector(&b, "uplf_steps", im.Steps[:])
	vector(&b, "uplf_primes", im.Primes[:])
	vector(&b, "uplf_wolf", im.Wolf)
	vector(&b, "uplf_z_phase", im.Phase[:])
	b.WriteString("uplf_names[] ")
	for i, n := range im.Names {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "`%s`", n)
	}
	b.WriteString(";\n")
	b.WriteString(program)
	return b.String(), nil
}
