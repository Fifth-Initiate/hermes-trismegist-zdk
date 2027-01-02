package bpp

import (
    "os"
    "testing"
)

func TestSourceReferentNumberBoundary(t *testing.T) {
    raw, e := os.ReadFile("../../source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json")
    if e != nil {t.Fatal(e)}
    h,e:=CompileHolocronTransport(raw)
    if e!=nil {t.Fatal(e)}
    single,e:=h.ReadEnglish("prepositional", "The object is in the vessel.")
    if e!=nil || len(single.Candidates)==0 {t.Fatalf("source singular not recognized: %+v %v",single,e)}
    plural,e:=h.ReadEnglish("prepositional", "The objects are in the vessel.")
    if e!=nil {t.Fatal(e)}
    if len(plural.Candidates)!=0 {t.Fatalf("source now recognizes plural: %+v",plural)}
    invalid,e:=h.ReadEnglish("prepositional", "The objects is in the vessel.")
    if e!=nil || len(invalid.Candidates)==0 {t.Fatalf("source now distinguishes number: %+v %v",invalid,e)}
    t.Logf("actual source matches singular and ungrammatical plural; rejects grammatical plural: %d %d %d", len(single.Candidates),len(invalid.Candidates),len(plural.Candidates))
}
