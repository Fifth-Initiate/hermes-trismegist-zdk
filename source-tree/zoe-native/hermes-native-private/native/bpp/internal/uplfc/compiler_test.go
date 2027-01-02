package uplfc

import "testing"

func TestOrderedOccurrenceAndNull(t *testing.T) {
	im := &Image{Nodes: []Node{{}}}
	r, e := im.read([]byte(`{"id":0,"id":1,"content":null,"content":"","main":{"n":0.00},"main":[]}`))
	if e != nil {
		t.Fatal(e)
	}
	xs := im.children(r)
	if len(xs) != 6 {
		t.Fatalf("collapsed members: %v", xs)
	}
	if im.val(xs[0]) != "0" || im.val(xs[1]) != "1" || im.Nodes[xs[2]].Kind != null || im.Nodes[xs[3]].Kind != stringValue || im.val(im.child(xs[4], "n")) != "0.00" || im.Nodes[xs[5]].Kind != array {
		t.Fatal("lost source distinction")
	}
}
