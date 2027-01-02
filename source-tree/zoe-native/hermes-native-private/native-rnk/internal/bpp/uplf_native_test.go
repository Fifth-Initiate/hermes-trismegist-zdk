package bpp

import (
	"bpp_rnk_vehicle/internal/uplfc"
	"os"
	"reflect"
	"testing"
)

func TestUPLFOrderedNative(t *testing.T) {
	early, e := os.ReadFile("../../source-drops/uplf-priority-zero/priority-zero.json")
	if e != nil {
		t.Fatal(e)
	}
	holo, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
	if e != nil {
		t.Fatal(e)
	}
	im, e := uplfc.Build(early, holo)
	if e != nil {
		t.Fatal(e)
	}
	src, e := uplfc.Compile(early, holo)
	if e != nil {
		t.Fatal(e)
	}
	p, e := Parse(src)
	if e != nil {
		t.Fatal(e)
	}
	vm := NewVM(p)
	if e = vm.RunMain(); e != nil {
		t.Fatal(e)
	}
	if vm.R != 1 {
		t.Fatalf("native corrected transport status %d", vm.R)
	}
	nodes, words := vm.Vecs["uplf_nodes"], vm.Vecs["uplf_payload"]
	decode := func(off, n int64) string {
		b := make([]byte, n)
		for i := int64(0); i < n; i++ {
			b[i] = byte(words[off+i/7] >> uint(8*(i%7)))
		}
		return string(b)
	}
	for i, n := range im.Nodes {
		r := nodes[i*7 : (i+1)*7]
		if int(r[0]) != n.Kind || int(r[1]) != n.Parent || int(r[6]) != n.End || decode(r[2], r[3]) != n.Key || decode(r[4], r[5]) != n.Value {
			t.Fatalf("ordered machine record %d", i)
		}
	}
	if !reflect.DeepEqual(vm.Vecs["uplf_report"], []int64{1, 1, 1, 22, 6, 0, 22, 19550, 12, -19, 1, 2, 1, 1, 2000000, 1, 22, 1, 2}) {
		t.Fatalf("report=%v", vm.Vecs["uplf_report"])
	}
	if !reflect.DeepEqual(vm.Vecs["uplf_state"], []int64{0, -2, 2, 8, 0, 531441, 524288, 1, 0, 65, 12, -19}) {
		t.Fatalf("state=%v", vm.Vecs["uplf_state"])
	}
	if vm.Vecs["uplf_ordinal"][0] != 0 || vm.Vars["uplf_ordinal_n"] != 2 {
		t.Fatal("empty ordinal lost")
	}
	if !reflect.DeepEqual(vm.Vecs["uplf_untap_actual"], []int64{0, -375000}) {
		t.Fatalf("source example %v", vm.Vecs["uplf_untap_actual"])
	}
	if !reflect.DeepEqual(vm.Vecs["uplf_factor_exponents"][12:], []int64{-2, 0, -3, -1}) {
		t.Fatal("orthogonal inverse")
	}
	for i, x := range vm.Vecs["uplf_transport_committed"] {
		if x != 1 {
			t.Fatalf("uncommitted corrected transport %d", i+1)
		}
	}
	for _, k := range im.Wolf {
		if vm.Vecs["uplf_holonomy"][k-1] != 0 || vm.Vecs["uplf_holonomy_domain"][k-1] != 2 {
			t.Fatalf("Wolf point %d", k)
		}
	}
	// Source's singular case must never be treated as a valid multiplicative inverse.
	r, e := vm.call("uplf_repair", []int64{0, 1})
	if e != nil || r != 0 {
		t.Fatalf("zero inverse: %d %v", r, e)
	}
	r, e = vm.call("uplf_r", []int64{500000, 2})
	if e != nil || r != 707107 {
		t.Fatalf("critical R %d %v", r, e)
	}
	t.Logf("%d ordered nodes, %d packed payload cells; 22 corrected transports; archived scalar failures retained", len(im.Nodes), len(words))
}

func TestUPLFNegativeInitializer(t *testing.T) {
	vm, e := runSourceVM(t, "a[] 0,-2,2; main(){return a[1]+a[2];}")
	if e != nil || vm.R != 0 {
		t.Fatalf("signed zero-preserving vector %v", e)
	}
}
