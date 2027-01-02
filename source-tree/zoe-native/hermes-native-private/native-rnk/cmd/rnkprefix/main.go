package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type request struct {
	Prefix  []byte     `json:"prefix"`
	Lambda  [3]float64 `json:"lambda"`
	Readout int        `json:"readout"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: rnkprefix <canonical B++ config>")
		os.Exit(2)
	}
	src, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	p, e := bpp.Parse(string(src))
	if e != nil {
		panic(e)
	}
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 4096), 1024*1024)
	out := json.NewEncoder(os.Stdout)
	for s.Scan() {
		var q request
		if e := json.Unmarshal(s.Bytes(), &q); e != nil {
			_ = out.Encode(map[string]string{"error": e.Error()})
			continue
		}
		v, e := bpp.RNKBytePrefix(p, q.Prefix, q.Lambda, q.Readout)
		if e != nil {
			_ = out.Encode(map[string]string{"error": e.Error()})
			continue
		}
		if e = out.Encode(v); e != nil {
			panic(e)
		}
	}
	if e = s.Err(); e != nil {
		panic(e)
	}
}
