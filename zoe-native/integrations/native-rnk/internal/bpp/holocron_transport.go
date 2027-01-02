package bpp

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The clause preserves the exact source construction, its domain and its
// referents. The source's modalities and qualifications remain part of Form.
type HolocronClause struct {
	Family    string   `json:"family"`
	Form      string   `json:"form"`
	Referents []string `json:"referents"`
}
type HolocronPattern struct {
	Family    string   `json:"family"`
	Form      string   `json:"form"`
	Variables []string `json:"variables"`
}
type HolocronTransportRule struct {
	Family     string            `json:"family"`
	Name       string            `json:"name"`
	Source     string            `json:"source"`
	Premises   []HolocronPattern `json:"premises"`
	Conclusion HolocronPattern   `json:"conclusion"`
}
type HolocronProof struct {
	Rule     string           `json:"rule"`
	Source   string           `json:"source"`
	Premises []HolocronClause `json:"premises"`
}
type HolocronTransportResult struct {
	Clause           HolocronClause   `json:"clause"`
	Rule             string           `json:"rule"`
	Source           string           `json:"source"`
	Premises         []HolocronClause `json:"premises"`
	AdditionalProofs []HolocronProof  `json:"additional_proofs,omitempty"`
}
type HolocronTransport struct {
	Rules []HolocronTransportRule
	forms map[string]int
}

var sourceVariable = regexp.MustCompile(`\b[A-E]\b`)

func clausePattern(family, s string) HolocronPattern {
	p := HolocronPattern{Family: family}
	s = strings.TrimSpace(s)
	p.Form = sourceVariable.ReplaceAllStringFunc(s, func(v string) string {
		p.Variables = append(p.Variables, v)
		return fmt.Sprintf("$%d", len(p.Variables))
	})
	return p
}
func formKey(family, form string) string { return family + "\x00" + form }
func clauseKey(c HolocronClause) string  { b, _ := json.Marshal(c); return string(b) }
func conditionParts(s string) []string {
	// In the exact source, 'between B and C' remains within one relation.
	if strings.Contains(s, ", and ") {
		return strings.Split(s, ", and ")
	}
	if i := strings.Index(s, " and B "); i >= 0 && strings.HasPrefix(s, "A ") {
		return []string{s[:i], s[i+5:]}
	}
	return []string{s}
}
func parseTransportRule(family, name, source string) (HolocronTransportRule, error) {
	r := HolocronTransportRule{Family: family, Name: name, Source: source}
	s := source
	if i := strings.Index(s, ": If "); i >= 0 {
		s = s[i+2:]
	}
	var conditions []string
	var result string
	if strings.HasPrefix(s, "If ") {
		body := strings.TrimPrefix(s, "If ")
		if i := strings.Index(body, ", then "); i >= 0 {
			conditions = conditionParts(body[:i])
			result = body[i+7:]
		} else if family == "emotional" {
			// ER4 is the source's sole initial-If form without 'then'.
			i := strings.LastIndex(body, ", ")
			if i < 0 {
				return r, fmt.Errorf("missing consequent: %s", source)
			}
			conditions = conditionParts(body[:i])
			result = body[i+2:]
		} else {
			return r, fmt.Errorf("missing consequent: %s", source)
		}
	} else if family == "emotional" {
		i := strings.LastIndex(s, " if ")
		if i < 0 {
			return r, fmt.Errorf("missing antecedent: %s", source)
		}
		// Preserve the full modal conclusion. This yields a symbolic
		// relationship, never a declaration of an observed emotion.
		conditions = []string{s[i+4:]}
		result = s[:i]
	} else {
		return r, fmt.Errorf("unexpected rule form: %s", source)
	}
	bound := map[string]bool{}
	for _, s := range conditions {
		p := clausePattern(family, s)
		if len(p.Variables) == 0 {
			return r, fmt.Errorf("missing rule variables: %s", s)
		}
		for _, v := range p.Variables {
			bound[v] = true
		}
		r.Premises = append(r.Premises, p)
	}
	r.Conclusion = clausePattern(family, result)
	// In some emotional source rules A or B appear only in a modal expression,
	// so no concrete conclusion may be generated until that referent is explicitly
	// supplied by the caller. Keep the source rule instead of inventing a binding.
	if len(r.Conclusion.Variables) == 0 {
		return r, fmt.Errorf("missing conclusion variables: %s", source)
	}
	return r, nil
}
func CompileHolocronTransport(raw []byte) (*HolocronTransport, error) {
	var d struct {
		Archive struct {
			Cases map[string]map[string]json.RawMessage `json:"use_cases"`
		} `json:"holocron_archive"`
	}
	if e := json.Unmarshal(raw, &d); e != nil {
		return nil, e
	}
	if len(d.Archive.Cases) != 22 {
		return nil, fmt.Errorf("incomplete Holocron")
	}
	h := &HolocronTransport{forms: map[string]int{}}
	z := d.Archive.Cases["0"]
	for _, family := range []string{"prepositional", "semantic", "harmonic", "tensor", "emotional"} {
		key := family + "_inference_rules"
		if family == "prepositional" {
			key = "rules_of_inference"
		}
		var rules map[string]string
		if e := json.Unmarshal(z[key], &rules); e != nil || len(rules) != 22 {
			return nil, fmt.Errorf("incomplete source family %s", family)
		}
		keys := make([]string, 0, len(rules))
		for k := range rules {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			r, e := parseTransportRule(family, k, rules[k])
			if e != nil {
				return nil, e
			}
			h.Rules = append(h.Rules, r)
			for _, p := range append(append([]HolocronPattern(nil), r.Premises...), r.Conclusion) {
				h.forms[formKey(p.Family, p.Form)] = len(p.Variables)
			}
		}
	}
	return h, nil
}
func patternBind(p HolocronPattern, c HolocronClause, b map[string]string) (map[string]string, bool) {
	if p.Family != c.Family || p.Form != c.Form || len(p.Variables) != len(c.Referents) {
		return nil, false
	}
	last := map[string]string{}
	for k, v := range b {
		last[k] = v
	}
	for i, v := range p.Variables {
		if x, ok := last[v]; ok && x != c.Referents[i] {
			return nil, false
		}
		last[v] = c.Referents[i]
	}
	return last, true
}
func (h *HolocronTransport) Closure(inputs []HolocronClause, limit int) ([]HolocronTransportResult, error) {
	if limit < 1 || limit > 10000 || len(inputs) > 10000 {
		return nil, fmt.Errorf("invalid input bound")
	}
	facts := []HolocronClause{}
	seen := map[string]bool{}
	for _, c := range inputs {
		n, ok := h.forms[formKey(c.Family, c.Form)]
		if !ok || n != len(c.Referents) {
			return nil, fmt.Errorf("source form absent: %s", c.Form)
		}
		for _, v := range c.Referents {
			if strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("empty referent")
			}
		}
		k := clauseKey(c)
		if !seen[k] {
			facts = append(facts, c)
			seen[k] = true
		}
	}
	results := []HolocronTransportResult{}
	resultIndex := map[string]int{}
	proofKeys := map[string]bool{}
	for {
		added := false
		for _, r := range h.Rules {
			// Rule families remain distinct even when their expression coincides.
			snapshot := append([]HolocronClause(nil), facts...)
			var visit func(int, map[string]string, []HolocronClause) error
			visit = func(i int, b map[string]string, used []HolocronClause) error {
				if i == len(r.Premises) {
					c := HolocronClause{Family: r.Family, Form: r.Conclusion.Form}
					for _, v := range r.Conclusion.Variables {
						if x, ok := b[v]; ok {
							c.Referents = append(c.Referents, x)
						} else {
							return nil
						}
					}
					k := clauseKey(c)
					proof := HolocronProof{r.Name, r.Source, append([]HolocronClause(nil), used...)}
					proofKeyRaw, _ := json.Marshal(proof)
					proofKey := k + "\x00" + string(proofKeyRaw)
					if seen[k] {
						if idx, derived := resultIndex[k]; derived && !proofKeys[proofKey] {
							if len(proofKeys) >= limit*16 {
								return fmt.Errorf("closure proof bound exceeded")
							}
							results[idx].AdditionalProofs = append(results[idx].AdditionalProofs, proof)
							proofKeys[proofKey] = true
						}
						return nil
					}
					if len(results) >= limit {
						return fmt.Errorf("closure exceeds bound")
					}
					seen[k] = true
					facts = append(facts, c)
					resultIndex[k] = len(results)
					results = append(results, HolocronTransportResult{Clause: c, Rule: r.Name, Source: r.Source, Premises: proof.Premises})
					proofKeys[proofKey] = true
					added = true
					return nil
				}
				for _, c := range snapshot {
					if next, ok := patternBind(r.Premises[i], c, b); ok {
						if e := visit(i+1, next, append(used, c)); e != nil {
							return e
						}
					}
				}
				return nil
			}
			if e := visit(0, map[string]string{}, nil); e != nil {
				return nil, e
			}
		}
		if !added {
			return results, nil
		}
	}
}

// Apply binds only referents supplied by an explicit statement or by the
// caller. This includes the emotional source's modal relations with a
// referent that its written antecedent does not itself bind.
func (h *HolocronTransport) Apply(family, name string, inputs []HolocronClause, bindings map[string]string) ([]HolocronTransportResult, error) {
	var selected *HolocronTransportRule
	for i := range h.Rules {
		r := &h.Rules[i]
		if r.Family == family && r.Name == name {
			selected = r
			break
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("source rule absent")
	}
	for k, v := range bindings {
		if !sourceVariable.MatchString(k) || len(k) != 1 || strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("invalid explicit binding: %s", k)
		}
	}
	for _, c := range inputs {
		n, ok := h.forms[formKey(c.Family, c.Form)]
		if !ok || n != len(c.Referents) {
			return nil, fmt.Errorf("source form absent: %s", c.Form)
		}
	}
	out := []HolocronTransportResult{}
	seen := map[string]int{}
	proofKeys := map[string]bool{}
	var visit func(int, map[string]string, []HolocronClause) error
	visit = func(i int, b map[string]string, used []HolocronClause) error {
		if i == len(selected.Premises) {
			c := HolocronClause{Family: family, Form: selected.Conclusion.Form}
			for _, v := range selected.Conclusion.Variables {
				x, ok := b[v]
				if !ok {
					return fmt.Errorf("source consequent requires explicit referent %s", v)
				}
				c.Referents = append(c.Referents, x)
			}
			key := clauseKey(c)
			proof := HolocronProof{name, selected.Source, append([]HolocronClause(nil), used...)}
			raw, _ := json.Marshal(proof)
			proofKey := key + "\x00" + string(raw)
			if proofKeys[proofKey] {
				return nil
			}
			if len(proofKeys) >= 160000 {
				return fmt.Errorf("application proof bound exceeded")
			}
			proofKeys[proofKey] = true
			if idx, ok := seen[key]; ok {
				out[idx].AdditionalProofs = append(out[idx].AdditionalProofs, proof)
			} else {
				seen[key] = len(out)
				out = append(out, HolocronTransportResult{Clause: c, Rule: name, Source: selected.Source, Premises: proof.Premises})
			}
			return nil
		}
		for _, c := range inputs {
			if next, ok := patternBind(selected.Premises[i], c, b); ok {
				if e := visit(i+1, next, append(used, c)); e != nil {
					return e
				}
			}
		}
		return nil
	}
	if e := visit(0, bindings, nil); e != nil {
		return nil, e
	}
	return out, nil
}
