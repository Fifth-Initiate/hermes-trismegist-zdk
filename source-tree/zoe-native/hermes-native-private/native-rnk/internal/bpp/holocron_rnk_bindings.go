package bpp

import "fmt"

// A field row is the native RNK output of one input byte. Source referents
// address rows through EnglishBinding.Spans; all rows are calculated in a
// single whole-string native evaluation, not separately encoded fragments.
type EnglishRNKField struct {
	Text string      `json:"text"`
	Rows [][]float64 `json:"rows"`
}
type EnglishRNKTransport struct {
	Transport     EnglishTransport  `json:"transport"`
	InputFields   []EnglishRNKField `json:"input_fields"`
	DerivedFields []EnglishRNKField `json:"derived_fields"`
}

// ReadAndTransportRNK preserves source grammatical structure and transports
// the exact bytes through the existing RNK generator. It neither imposes
// a noun-number rule nor uses RNK values to choose among ambiguous bindings.
func (h *HolocronTransport) ReadAndTransportRNK(p *Program, family string, text []string, lambda [3]float64) (EnglishRNKTransport, error) {
	r := EnglishRNKTransport{}
	if len(text) > 32 {
		return r, fmt.Errorf("source field input count exceeds bound")
	}
	t, e := h.ReadAndTransport(family, text)
	if e != nil {
		return r, e
	}
	r.Transport = t
	total := 0
	field := func(s string) (EnglishRNKField, error) {
		f := EnglishRNKField{Text: s}
		total += len(s)
		if total > 65536 {
			return f, fmt.Errorf("source field total exceeds 65536 bytes")
		}
		if len(s) == 0 {
			return f, nil
		}
		rows, e := RNKBytePrefix(p, []byte(s), lambda, len(s))
		if e != nil {
			return f, e
		}
		f.Rows = rows
		return f, nil
	}
	for _, s := range t.Input {
		f, e := field(s.Original)
		if e != nil {
			return r, e
		}
		r.InputFields = append(r.InputFields, f)
	}
	for _, d := range t.Derived {
		f, e := field(d.Text)
		if e != nil {
			return r, e
		}
		r.DerivedFields = append(r.DerivedFields, f)
	}
	return r, nil
}
