package bpp

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// The Holocron is the source of relation names and inference expressions.
// Relations are explicit typed statements, not guessed from substring matches.
type HolocronStatement struct {
	Subject  string   `json:"subject"`
	Relation string   `json:"relation"`
	Objects  []string `json:"objects"`
}
type HolocronRule struct {
	Name       string              `json:"name"`
	Source     string              `json:"source"`
	Premises   []HolocronStatement `json:"premises"`
	Conclusion HolocronStatement   `json:"conclusion"`
}
type HolocronDerivation struct {
	Statement HolocronStatement   `json:"statement"`
	Rule      string              `json:"rule"`
	Inputs    []HolocronStatement `json:"inputs"`
}
type HolocronLogic struct {
	Relations map[string]int
	Rules     []HolocronRule
}

var simpleRelation = regexp.MustCompile(`^([A-Z]) is ([a-z]+) ([A-Z])$`)
var betweenRelation = regexp.MustCompile(`^([A-Z]) is between ([A-Z]) and ([A-Z])$`)

func parseRuleStatement(s string, relations map[string]int) (HolocronStatement, error) {
	s = strings.TrimSpace(s)
	if m := betweenRelation.FindStringSubmatch(s); m != nil {
		return HolocronStatement{m[1], "between", []string{m[2], m[3]}}, nil
	}
	if m := simpleRelation.FindStringSubmatch(s); m != nil {
		if relations[m[2]] != 1 {
			return HolocronStatement{}, fmt.Errorf("unknown/unary mismatch: %s", s)
		}
		return HolocronStatement{m[1], m[2], []string{m[3]}}, nil
	}
	return HolocronStatement{}, fmt.Errorf("unsupported exact source expression: %s", s)
}
func CompileHolocronLogic(raw []byte) (*HolocronLogic, error) {
	var doc struct {
		Archive struct {
			Cases map[string]struct {
				Preps map[string]struct {
					Name string `json:"name"`
				} `json:"fundamental_prepositions"`
				Rules map[string]string `json:"rules_of_inference"`
			} `json:"use_cases"`
		} `json:"holocron_archive"`
	}
	if e := json.Unmarshal(raw, &doc); e != nil {
		return nil, e
	}
	zero, ok := doc.Archive.Cases["0"]
	if !ok || len(doc.Archive.Cases) != 22 || len(zero.Preps) != 22 || len(zero.Rules) != 22 {
		return nil, fmt.Errorf("incomplete original Holocron")
	}
	h := &HolocronLogic{Relations: map[string]int{}}
	for _, p := range zero.Preps {
		n := strings.ToLower(p.Name)
		arity := 1
		if n == "between" {
			arity = 2
		}
		h.Relations[n] = arity
	}
	keys := make([]string, 0, len(zero.Rules))
	for k := range zero.Rules {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, name := range keys {
		source := zero.Rules[name]
		if !strings.HasPrefix(source, "If ") {
			return nil, fmt.Errorf("rule %s missing conditional", name)
		}
		s := strings.Split(strings.TrimPrefix(source, "If "), ", then ")
		if len(s) != 2 {
			return nil, fmt.Errorf("invalid rule %s", name)
		}
		condition := strings.ReplaceAll(s[0], ", and ", " and ")
		parts := strings.Split(condition, " and ")
		// Between consumes a conjunction inside the first or second relation.
		premises := []HolocronStatement{}
		for i := 0; i < len(parts); i++ {
			q := parts[i]
			if strings.Contains(q, " is between ") {
				i++
				if i >= len(parts) {
					return nil, fmt.Errorf("malformed between")
				}
				q += " and " + parts[i]
			}
			f, e := parseRuleStatement(q, h.Relations)
			if e != nil {
				return nil, e
			}
			premises = append(premises, f)
		}
		conclusion, e := parseRuleStatement(s[1], h.Relations)
		if e != nil {
			return nil, e
		}
		h.Rules = append(h.Rules, HolocronRule{name, source, premises, conclusion})
	}
	return h, nil
}
func LoadHolocronLogic(path string) (*HolocronLogic, error) {
	raw, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	return CompileHolocronLogic(raw)
}
func (h *HolocronLogic) validate(s HolocronStatement) error {
	if strings.TrimSpace(s.Subject) == "" || h.Relations[s.Relation] != len(s.Objects) || len(s.Objects) == 0 {
		return fmt.Errorf("invalid relation: %+v", s)
	}
	for _, o := range s.Objects {
		if strings.TrimSpace(o) == "" {
			return fmt.Errorf("empty referent")
		}
	}
	return nil
}
func statementKey(s HolocronStatement) string { b, _ := json.Marshal(s); return string(b) }
func bindStatement(p, s HolocronStatement, b map[string]string) (map[string]string, bool) {
	if p.Relation != s.Relation || len(p.Objects) != len(s.Objects) {
		return nil, false
	}
	n := map[string]string{}
	for k, v := range b {
		n[k] = v
	}
	f := func(k, v string) bool {
		if x, ok := n[k]; ok {
			return x == v
		}
		n[k] = v
		return true
	}
	if !f(p.Subject, s.Subject) {
		return nil, false
	}
	for i, v := range p.Objects {
		if !f(v, s.Objects[i]) {
			return nil, false
		}
	}
	return n, true
}

// Closure applies only source rules to an explicit finite set of referents.
// It preserves the statements and traces their derivations; it never infers
// subject/object identities from unrestricted prose.
func (h *HolocronLogic) Closure(inputs []HolocronStatement, limit int) ([]HolocronDerivation, error) {
	if limit < 1 || limit > 10000 {
		return nil, fmt.Errorf("invalid derivation limit")
	}
	facts := []HolocronStatement{}
	seen := map[string]bool{}
	for _, s := range inputs {
		if e := h.validate(s); e != nil {
			return nil, e
		}
		k := statementKey(s)
		if !seen[k] {
			facts = append(facts, s)
			seen[k] = true
		}
	}
	out := []HolocronDerivation{}
	for {
		added := false
		for _, r := range h.Rules {
			snapshot := append([]HolocronStatement(nil), facts...)
			var visit func(int, map[string]string, []HolocronStatement) error
			visit = func(i int, b map[string]string, used []HolocronStatement) error {
				if i == len(r.Premises) {
					c := HolocronStatement{Subject: b[r.Conclusion.Subject], Relation: r.Conclusion.Relation}
					for _, v := range r.Conclusion.Objects {
						c.Objects = append(c.Objects, b[v])
					}
					if e := h.validate(c); e != nil {
						return e
					}
					k := statementKey(c)
					if seen[k] {
						return nil
					}
					if len(out) >= limit {
						return fmt.Errorf("closure exceeds derivation limit")
					}
					seen[k] = true
					facts = append(facts, c)
					out = append(out, HolocronDerivation{c, r.Name, append([]HolocronStatement(nil), used...)})
					added = true
					return nil
				}
				for _, s := range snapshot {
					if next, ok := bindStatement(r.Premises[i], s, b); ok {
						if e := visit(i+1, next, append(used, s)); e != nil {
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
			return out, nil
		}
	}
}
