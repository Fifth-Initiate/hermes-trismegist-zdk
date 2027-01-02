package main

import (
	"bpp_rnk_vehicle/internal/bpp"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	if os.Args[1] == "jsondsl" {
		if len(os.Args) > 5 {
			usage()
			return
		}
		var data []byte
		var e error
		geo := false
		meaning := false
		path := "-"
		for _, a := range os.Args[2:] {
			if a == "--geometry" {
				geo = true
			} else if a == "--meaning" {
				meaning = true
			} else if path == "-" {
				path = a
			} else {
				usage()
				return
			}
		}
		if path == "-" {
			data, e = io.ReadAll(io.LimitReader(os.Stdin, 8*1024*1024+1))
		} else {
			data, e = os.ReadFile(path)
		}
		if e != nil {
			fail(e)
		}
		p, e := bpp.ParseUPLF("")
		if e != nil {
			fail(e)
		}
		r, e := bpp.NewVM(p).EvalJSONDSL(string(data))
		if e != nil {
			fail(e)
		}
		if geo {
			g, e := json.Marshal(r.Geometry)
			if e != nil {
				fail(e)
			}
			fmt.Fprintf(os.Stderr, "%s\n", g)
		}
		if meaning {
			m, e := json.Marshal(r.Meaning)
			if e != nil {
				fail(e)
			}
			fmt.Fprintln(os.Stderr, string(m))
		}
		fmt.Println(string(r.Value))
		return
	}
	if os.Args[1] == "uplf" {
		if len(os.Args) == 2 {
			p, e := bpp.ParseUPLF("")
			if e != nil {
				fail(e)
			}
			vm := bpp.NewVM(p)
			s := bufio.NewScanner(os.Stdin)
			s.Buffer(make([]byte, 4096), 1024*1024)
			for s.Scan() {
				line := strings.TrimSpace(s.Text())
				if line == "" {
					continue
				}
				x, e := vm.EvalUPLF(line)
				if e != nil {
					fmt.Fprintln(os.Stderr, e)
					continue
				}
				fmt.Println(x)
			}
			if e := s.Err(); e != nil {
				fail(e)
			}
			return
		}
		if len(os.Args) != 3 {
			usage()
			return
		}
		src, e := os.ReadFile(os.Args[2])
		if e != nil {
			fail(e)
		}
		p, e := bpp.ParseUPLF(string(src))
		if e != nil {
			fail(e)
		}
		if e = bpp.NewVM(p).RunMain(); e != nil {
			fail(e)
		}
		return
	}
	if len(os.Args) != 3 || os.Args[1] != "run" {
		usage()
		return
	}
	src, e := os.ReadFile(os.Args[2])
	if e != nil {
		fail(e)
	}
	p, e := bpp.Parse(string(src))
	if e != nil {
		fail(e)
	}
	if e = bpp.NewVM(p).RunMain(); e != nil {
		fail(e)
	}
}
func usage() {
	fmt.Fprintln(os.Stderr, "usage: bpp run <file.bpp> | bpp uplf [file.bpp] | bpp jsondsl [file|-] [--geometry] [--meaning]")
	os.Exit(2)
}
