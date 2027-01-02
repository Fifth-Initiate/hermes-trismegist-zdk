package main

import (
	"bpp_rnk_vehicle/internal/uplfc"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: uplfc <priority-zero.json> <holocron.json> <output.bpp>")
		os.Exit(2)
	}
	a, e := os.ReadFile(os.Args[1])
	if e != nil {
		fail(e)
	}
	b, e := os.ReadFile(os.Args[2])
	if e != nil {
		fail(e)
	}
	s, e := uplfc.Compile(a, b)
	if e != nil {
		fail(e)
	}
	if e = os.WriteFile(os.Args[3], []byte(s), 0644); e != nil {
		fail(e)
	}
}
func fail(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }
