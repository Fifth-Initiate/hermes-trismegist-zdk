//go:build js && wasm

package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"encoding/json"
	"fmt"
	"syscall/js"
)

type req struct {
	X [][]float64 `json:"x"`
}
type reply struct {
	OK     bool                `json:"ok"`
	Result *bpp.RNKModelResult `json:"result,omitempty"`
	Error  string              `json:"error,omitempty"`
}

func calculate(_ js.Value, args []js.Value) (out any) {
	defer func() {
		if e := recover(); e != nil {
			out = encoded(reply{Error: fmt.Sprint(e)})
		}
	}()
	if len(args) != 2 {
		return encoded(reply{Error: "Expected original BPP configuration and JSON vector matrix"})
	}
	p, e := bpp.Parse(args[0].String())
	if e != nil {
		return encoded(reply{Error: e.Error()})
	}
	var q req
	if e = json.Unmarshal([]byte(args[1].String()), &q); e != nil {
		return encoded(reply{Error: e.Error()})
	}
	v, e := bpp.RunRNKVectors(p, q.X, "rnk-exact")
	if e != nil {
		return encoded(reply{Error: e.Error()})
	}
	return encoded(reply{OK: true, Result: &v})
}
func encoded(v reply) string {
	b, e := json.Marshal(v)
	if e != nil {
		return `{"ok":false,"error":"native output encoding failed"}`
	}
	return string(b)
}
func main() {
	js.Global().Set("hermesRNK", js.FuncOf(calculate))
	select {}
}
