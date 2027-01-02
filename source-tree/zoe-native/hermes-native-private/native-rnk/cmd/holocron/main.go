package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func fail(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }
func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Fprintln(os.Stderr, "holocron <original holocron.json> [derive|transport|math|english|english-rnk] [native config]")
		os.Exit(2)
	}
	mode := "derive"
	if len(os.Args) >= 3 {
		mode = os.Args[2]
	}
	source, e := os.ReadFile(os.Args[1])
	if e != nil {
		fail(e)
	}
	raw, e := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if e != nil {
		fail(e)
	}
	var result any
	switch mode {
	case "derive":
		h, e := bpp.CompileHolocronLogic(source)
		if e != nil {
			fail(e)
		}
		var q []bpp.HolocronStatement
		if e = json.Unmarshal(raw, &q); e != nil {
			fail(e)
		}
		result, e = h.Closure(q, 10000)
		if e != nil {
			fail(e)
		}
	case "transport":
		h, e := bpp.CompileHolocronTransport(source)
		if e != nil {
			fail(e)
		}
		var q []bpp.HolocronClause
		if e = json.Unmarshal(raw, &q); e != nil {
			fail(e)
		}
		result, e = h.Closure(q, 10000)
		if e != nil {
			fail(e)
		}
	case "english":
		h, e := bpp.CompileHolocronTransport(source)
		if e != nil {
			fail(e)
		}
		var q struct {
			Family string   `json:"family"`
			Text   []string `json:"text"`
		}
		if e = json.Unmarshal(raw, &q); e != nil {
			fail(e)
		}
		result, e = h.ReadAndTransport(q.Family, q.Text)
		if e != nil {
			fail(e)
		}
	case "english-rnk":
		if len(os.Args) != 4 {
			fail(fmt.Errorf("english-rnk requires the native B++ configuration"))
		}
		config, e := os.ReadFile(os.Args[3])
		if e != nil {
			fail(e)
		}
		p, e := bpp.Parse(string(config))
		if e != nil {
			fail(e)
		}
		h, e := bpp.CompileHolocronTransport(source)
		if e != nil {
			fail(e)
		}
		var q struct {
			Family string     `json:"family"`
			Text   []string   `json:"text"`
			Lambda [3]float64 `json:"lambda"`
		}
		if e = json.Unmarshal(raw, &q); e != nil {
			fail(e)
		}
		result, e = h.ReadAndTransportRNK(p, q.Family, q.Text, q.Lambda)
		if e != nil {
			fail(e)
		}
	case "math":
		h, e := bpp.CompileHolocronMath(source)
		if e != nil {
			fail(e)
		}
		var q bpp.HolocronMathRequest
		if e = json.Unmarshal(raw, &q); e != nil {
			fail(e)
		}
		result, e = h.Eval(q)
		if e != nil {
			fail(e)
		}
	default:
		fail(fmt.Errorf("unknown operation mode %s", mode))
	}
	if e = json.NewEncoder(os.Stdout).Encode(result); e != nil {
		fail(e)
	}
}
