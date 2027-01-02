package bpp

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var referentSlot = regexp.MustCompile(`\$[0-9]+`)

// Coordinates count UTF-8 bytes exactly; Text is always a slice of the
// supplied sentence, never a normalized or re-inflected substitute.
type ReferentSpan struct {
	Slot  int    `json:"slot"`
	Text  string `json:"text"`
	Start int    `json:"start_byte"`
	End   int    `json:"end_byte"`
}

// Coordination records only adjacent slots joined by the literal source
// connector. It does not attribute grammatical number to an opaque referent.
type ReferentCoordination struct {
	Slots      []int    `json:"slots"`
	Connectors []string `json:"connectors"`
	Position   string   `json:"position"`
}

type EnglishBinding struct {
	Clause       HolocronClause         `json:"clause"`
	Spans        []ReferentSpan         `json:"spans"`
	Coordination []ReferentCoordination `json:"coordination,omitempty"`
}

// Binding geometry is compiled from the exact predicate literals. A group at
// the beginning of a clause is distinct from a group after a predicate (e.g.
// source 'is between B and C'). No member is inferred from spelling.
func bindEnglish(c HolocronClause) EnglishBinding {
	b := EnglishBinding{Clause: c}
	segments := referentSlot.Split(c.Form, -1)
	pos := 0
	for i, ref := range c.Referents {
		pos += len(segments[i])
		b.Spans = append(b.Spans, ReferentSpan{i + 1, ref, pos, pos + len(ref)})
		pos += len(ref)
	}
	for i := 1; i < len(c.Referents); {
		if segments[i] != " and " {
			i++
			continue
		}
		start := i
		g := ReferentCoordination{Slots: []int{i}, Position: "after_literal"}
		if i == 1 && segments[0] == "" {
			g.Position = "initial"
		}
		for i < len(c.Referents) && segments[i] == " and " {
			g.Slots = append(g.Slots, i+1)
			g.Connectors = append(g.Connectors, segments[i])
			i++
		}
		if i == start {
			i++
		}
		b.Coordination = append(b.Coordination, g)
	}
	return b
}

type EnglishRead struct {
	Original            string           `json:"original"`
	Candidates          []HolocronClause `json:"candidates"`
	Subordinate         []HolocronClause `json:"subordinate,omitempty"`
	Bindings            []EnglishBinding `json:"bindings,omitempty"`
	SubordinateBindings []EnglishBinding `json:"subordinate_bindings,omitempty"`
}
type EnglishDerivation struct {
	Text                string                    `json:"text"`
	Source              HolocronTransportResult   `json:"source"`
	Alternatives        []HolocronTransportResult `json:"alternatives,omitempty"`
	Binding             EnglishBinding            `json:"binding"`
	AlternativeBindings []EnglishBinding          `json:"alternative_bindings,omitempty"`
}
type EnglishTransport struct {
	Input   []EnglishRead       `json:"input"`
	Derived []EnglishDerivation `json:"derived"`
}

// The literal strings come from the original Holocron, not a new English
// paraphrase. All possible splits are retained rather than selecting one by
// a fitted likelihood or changing the input referents.
func (h *HolocronTransport) ReadEnglish(family, text string) (EnglishRead, error) {
	r := EnglishRead{Original: text, Candidates: []HolocronClause{}}
	if len(text) > 16384 {
		return r, fmt.Errorf("statement exceeds input bound")
	}

	// Treat a final full stop as punctuation, never as part of a referent.
	body := text
	if strings.HasSuffix(body, ".") {
		body = body[:len(body)-1]
	}
	keys := []string{}
	for key := range h.forms {
		if family == "" || strings.HasPrefix(key, family+"\x00") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return r, fmt.Errorf("source family absent")
	}
	seen := map[string]bool{}
	work := 0
	for _, key := range keys {
		domain, form, _ := strings.Cut(key, "\x00")
		segments := referentSlot.Split(form, -1)
		n := len(segments) - 1
		if n < 1 || !strings.HasPrefix(body, segments[0]) {
			continue
		}
		var search func(int, int, []string) error
		search = func(i, pos int, values []string) error {
			work++
			if work > 100000 {
				return fmt.Errorf("source ambiguity exceeds input bound")
			}
			if i == n {
				if pos != len(body) {
					return nil
				}
				c := HolocronClause{Family: domain, Form: form, Referents: append([]string(nil), values...)}
				id := clauseKey(c)
				if !seen[id] {
					r.Candidates = append(r.Candidates, c)
					seen[id] = true
				}
				return nil
			}
			literal := segments[i+1]
			if i == n-1 {
				if !strings.HasSuffix(body[pos:], literal) {
					return nil
				}
				end := len(body) - len(literal)
				if end <= pos {
					return nil
				}
				v := body[pos:end]
				if strings.TrimSpace(v) != v || v == "" {
					return nil
				}
				return search(i+1, len(body), append(values, v))
			}
			// Every boundary is considered; a word containing the same spelling
			// does not become a relation unless it matches the literal source form.
			if literal == "" {
				return fmt.Errorf("adjacent referent slots in source form")
			}
			for off := pos; off <= len(body); {
				j := strings.Index(body[off:], literal)
				if j < 0 {
					break
				}
				end := off + j
				if end > pos {
					v := body[pos:end]
					if strings.TrimSpace(v) == v && v != "" {
						if e := search(i+1, end+len(literal), append(values, v)); e != nil {
							return e
						}
					}
				}
				off = end + 1
			}
			return nil
		}
		if e := search(0, len(segments[0]), nil); e != nil {
			return r, e
		}
	}
	// A complete recognized predicate takes precedence over a fragment
	// that consumes part of that very predicate as a referent. Preserve
	// incomparable segmentations and every subordinate reading.
	masks := make([][]bool, len(r.Candidates))
	for i, c := range r.Candidates {
		mask := make([]bool, len(body))
		pos := 0
		segments := referentSlot.Split(c.Form, -1)
		for j, literal := range segments {
			for k := 0; k < len(literal) && pos+k < len(mask); k++ {
				mask[pos+k] = true
			}
			pos += len(literal)
			if j < len(c.Referents) {
				pos += len(c.Referents[j])
			}
		}
		masks[i] = mask
	}
	maximal := []HolocronClause{}
	for i, c := range r.Candidates {
		dominated := false
		for j, b := range masks {
			if i == j {
				continue
			}
			subset, strict := true, false
			for k, a := range masks[i] {
				if a && !b[k] {
					subset = false
					break
				}
				if b[k] && !a {
					strict = true
				}
			}
			if subset && strict {
				dominated = true
				break
			}
		}
		if dominated {
			r.Subordinate = append(r.Subordinate, c)
		} else {
			maximal = append(maximal, c)
		}
	}
	r.Candidates = maximal
	for _, c := range r.Candidates {
		r.Bindings = append(r.Bindings, bindEnglish(c))
	}
	for _, c := range r.Subordinate {
		r.SubordinateBindings = append(r.SubordinateBindings, bindEnglish(c))
	}
	return r, nil
}
func RenderEnglish(c HolocronClause) string {
	i := 0
	return referentSlot.ReplaceAllStringFunc(c.Form, func(_ string) string {
		if i >= len(c.Referents) {
			return ""
		}
		v := c.Referents[i]
		i++
		return v
	})
}

// Every admissible interpretation is carried through the same source rules.
// Only a consequence present in every interpretation is emitted. This is
// formal implication within the Holocron; no independent family selector
// modifies the wording or guesses which relation was intended.
func (h *HolocronTransport) ReadAndTransport(family string, text []string) (EnglishTransport, error) {
	readings := make([]EnglishRead, 0, len(text))
	for _, s := range text {
		x, e := h.ReadEnglish(family, s)
		if e != nil {
			return EnglishTransport{}, e
		}
		readings = append(readings, x)
	}
	return h.transportReadings(readings)
}

func (h *HolocronTransport) transportReadings(readings []EnglishRead) (EnglishTransport, error) {
	r := EnglishTransport{Input: readings, Derived: []EnglishDerivation{}}
	total := 1
	for _, x := range readings {
		if len(x.Candidates) == 0 {
			total = 0
		} else if total > 0 {
			if total > 4096/len(x.Candidates) {
				return r, fmt.Errorf("source ambiguity exceeds transport bound")
			}
			total *= len(x.Candidates)
		}
	}
	if total == 0 || len(readings) == 0 {
		return r, nil
	}
	common := map[string][]HolocronTransportResult{}
	n := 0
	var visit func(int, []HolocronClause) error
	visit = func(i int, facts []HolocronClause) error {
		if i < len(r.Input) {
			for _, c := range r.Input[i].Candidates {
				if e := visit(i+1, append(facts, c)); e != nil {
					return e
				}
			}
			return nil
		}
		derivations, e := h.Closure(facts, 10000)
		if e != nil {
			return e
		}
		current := map[string][]HolocronTransportResult{}
		for _, d := range derivations {
			w := RenderEnglish(d.Clause) + "."
			current[w] = append(current[w], d)
		}
		if n == 0 {
			for w, ds := range current {
				common[w] = ds
			}
		} else {
			for w, ds := range common {
				if d, ok := current[w]; ok {
					common[w] = append(ds, d...)
				} else {
					delete(common, w)
				}
			}
		}
		n++
		return nil
	}
	if e := visit(0, nil); e != nil {
		return r, e
	}
	words := []string{}
	for w := range common {
		words = append(words, w)
	}
	sort.Strings(words)
	for _, w := range words {
		all := common[w]
		proofs := []HolocronTransportResult{}
		seen := map[string]bool{}
		for _, p := range all {
			key, _ := json.Marshal(p)
			if !seen[string(key)] {
				proofs = append(proofs, p)
				seen[string(key)] = true
			}
		}
		d := EnglishDerivation{Text: w, Source: proofs[0], Binding: bindEnglish(proofs[0].Clause)}
		if len(proofs) > 1 {
			d.Alternatives = proofs[1:]
			for _, q := range d.Alternatives {
				d.AlternativeBindings = append(d.AlternativeBindings, bindEnglish(q.Clause))
			}
		}
		r.Derived = append(r.Derived, d)
	}
	return r, nil
}

// SourceEnglishState retains the original utterances as events. The valuation
// contains only source-readable frames. The product update ranges over
// every retained interpretation, rather than selecting an interpretation
// by its frequency, a score, or a paraphrase.
type SourceEnglishState struct {
	Frames      []SourceEnglishFrame
	Valuation   []EnglishRead
	Released    map[string]bool
	Derivations map[string]EnglishDerivation
}

type SourceEnglishFrame struct {
	Input    []EnglishRead
	Complete bool
}

func (s *SourceEnglishState) Update(h *HolocronTransport, text []string) ([]EnglishDerivation, error) {
	if len(text) == 0 {
		return nil, nil
	}
	frame := SourceEnglishFrame{Complete: true}
	for _, t := range text {
		r, e := h.ReadEnglish("", t)
		if e != nil {
			frame.Input = append(frame.Input, EnglishRead{Original: t})
			frame.Complete = false
			// Retain every input even when this individual parse fails.
			continue
		}
		frame.Input = append(frame.Input, r)
		if len(r.Candidates) == 0 {
			frame.Complete = false
		}
	}
	s.Frames = append(s.Frames, frame)
	if !frame.Complete {
		return nil, nil
	}
	prior := append([]EnglishRead(nil), s.Valuation...)
	seen := map[string]bool{}
	for _, r := range prior {
		seen[r.Original] = true
	}
	for _, r := range frame.Input {
		if !seen[r.Original] {
			prior = append(prior, r)
			seen[r.Original] = true
		}
	}
	result, e := h.transportReadings(prior)
	if e != nil {
		return nil, e
	}
	s.Valuation = prior
	if s.Released == nil {
		s.Released = map[string]bool{}
	}
	out := []EnglishDerivation{}
	if s.Derivations == nil {
		s.Derivations = map[string]EnglishDerivation{}
	}
	for _, d := range result.Derived {
		// A repeated text can acquire additional native proofs. Retain those
		// in the live state without making speech repeat the sentence.
		s.Derivations[d.Text] = d
		if !s.Released[d.Text] {
			out = append(out, d)
			s.Released[d.Text] = true
		}
	}
	return out, nil
}
