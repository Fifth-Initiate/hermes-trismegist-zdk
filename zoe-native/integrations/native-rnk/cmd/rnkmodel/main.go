package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type request struct {
	X    [][]float64 `json:"x"`
	Mode string      `json:"mode"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: rnkmodel <original-bpp-config>")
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
	s.Buffer(make([]byte, 4096), 8*1024*1024)
	enc := json.NewEncoder(os.Stdout)
	for s.Scan() {
		var q request
		if e = json.Unmarshal(s.Bytes(), &q); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		v, e := bpp.RunRNKVectors(p, q.X, q.Mode)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		if e = enc.Encode(v); e != nil {
			panic(e)
		}
	}
	if e = s.Err(); e != nil {
		panic(e)
	}
}
