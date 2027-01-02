package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 && len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: rnkfields <canonical-bpp-config>")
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
	if len(os.Args) == 3 {
		n, e := strconv.Atoi(os.Args[2])
		if e != nil {
			panic(e)
		}
		m, e := bpp.NativeCymaticMatrix(p, n)
		if e != nil {
			panic(e)
		}
		if e = json.NewEncoder(os.Stdout).Encode(m); e != nil {
			panic(e)
		}
		return
	}
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 4096), 8*1024*1024)
	enc := json.NewEncoder(os.Stdout)
	for s.Scan() {
		var x [][]float64
		if e = json.Unmarshal(s.Bytes(), &x); e != nil {
			panic(e)
		}
		v, e := bpp.NativeEnergyFields(p, x)
		if e != nil {
			panic(e)
		}
		if e = enc.Encode(v); e != nil {
			panic(e)
		}
	}
	if e = s.Err(); e != nil {
		panic(e)
	}
}
