package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type request struct {
	ID     int    `json:"id"`
	Source string `json:"source"`
}
type result struct {
	ID       int                 `json:"id"`
	Source   string              `json:"source,omitempty"`
	ValueRaw string              `json:"value_raw,omitempty"`
	Geometry []bpp.DSLCoordinate `json:"geometry,omitempty"`
	Meaning  []bpp.DSLMeaning    `json:"meaning,omitempty"`
	Error    string              `json:"error,omitempty"`
}

func main() {
	p, err := bpp.ParseUPLF("")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	vm := bpp.NewVM(p)
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 4096), 262144)
	out := json.NewEncoder(os.Stdout)
	for s.Scan() {
		var q request
		err = json.Unmarshal(s.Bytes(), &q)
		if err != nil || len(q.Source) > 65536 {
			out.Encode(result{ID: q.ID, Error: "invalid or oversized source"})
			continue
		}
		r, err := vm.EvalJSONDSL(q.Source)
		if err != nil {
			out.Encode(result{ID: q.ID, Error: err.Error()})
			continue
		}
		out.Encode(result{ID: q.ID, Source: r.Source, ValueRaw: string(r.Value), Geometry: r.Geometry, Meaning: r.Meaning})
	}
	if err = s.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
