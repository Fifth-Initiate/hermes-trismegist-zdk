package bpp

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestEnglishVoiceDoesNotEmitDiagnostics(t *testing.T) {
	p, e := Parse("dim 8; english_input[] `Water is in the vessel.`, `the vessel is in the enclosure.`,0; main(){autovoice();return(0);}")
	if e != nil {
		t.Fatal(e)
	}
	v := NewVM(p)
	old := os.Stdout
	r, w, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	os.Stdout = w
	err := v.RunMain()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "Water is in the enclosure." {
		t.Fatalf("unexpected voice %q", out)
	}
	if len(v.AK.Steps) != 0 {
		t.Fatal("voice triggered unrelated recurrence")
	}
}
func TestSpeakUsesOriginalStatementForms(t *testing.T) {
	p, e := Parse("dim 8; english_input[] `The expression refers to the definition.`, `the definition refers to the referent.`,0; main(){speak();return(0);}")
	if e != nil {
		t.Fatal(e)
	}
	v := NewVM(p)
	old := os.Stdout
	r, w, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	os.Stdout = w
	err := v.RunMain()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "The expression refers to the referent." {
		t.Fatalf("unexpected speech %q", out)
	}
}

func TestVoiceRetainsSourceAcrossCalls(t *testing.T) {
	p, e := Parse("dim 8; main(){speak(`Water is in the vessel.`);speak(`The error is present.`);speak(`the vessel is in the enclosure.`);speak(`the vessel is in the enclosure.`);return(0);}")
	if e != nil {
		t.Fatal(e)
	}
	v := NewVM(p)
	old := os.Stdout
	r, w, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	os.Stdout = w
	err := v.RunMain()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "Water is in the enclosure.\n" {
		t.Fatalf("unexpected output %q", out)
	}
	s := v.AK.EnglishState
	if len(s.Frames) != 4 || len(s.Valuation) != 2 || len(s.Released) != 1 {
		t.Fatalf("unexpected state %+v", s)
	}
	if s.Frames[1].Input[0].Original != "The error is present." || s.Frames[1].Complete {
		t.Fatal("unread input not retained exactly")
	}
}
