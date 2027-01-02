package bpp

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

func runFile(t *testing.T, path string) *VM {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(string(b))
	if err != nil {
		t.Fatal(err)
	}
	vm := NewVM(p)
	if err := vm.RunMain(); err != nil {
		t.Fatal(err)
	}
	return vm
}

func runSource(t *testing.T, src string) error {
	t.Helper()
	p, err := Parse(src)
	if err != nil {
		return err
	}
	return NewVM(p).RunMain()
}

func runSourceVM(t *testing.T, src string) (*VM, error) {
	t.Helper()
	p, err := Parse(src)
	if err != nil {
		return nil, err
	}
	vm := NewVM(p)
	return vm, vm.RunMain()
}

func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() {
		os.Stdout = old
	}()
	done := make(chan []byte, 1)
	errs := make(chan error, 1)
	go func() {
		b, err := io.ReadAll(r)
		if err != nil {
			errs <- err
			return
		}
		done <- b
	}()
	f()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var b []byte
	select {
	case b = <-done:
	case err := <-errs:
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTokenWordStable(t *testing.T) {
	a := TokenWord(" creature")
	b := TokenWord(" creature")
	c := TokenWord("geometry")
	if a == 0 || a != b || a == c {
		t.Fatalf("bad token word: %d %d %d", a, b, c)
	}
}

func TestFibonacci(t *testing.T) {
	vm := runFile(t, "../../examples/fibonacci.bpp")
	if vm.R != 0 {
		t.Fatalf("main return = %d", vm.R)
	}
}

func TestParserRequiresReturnTerminator(t *testing.T) {
	if err := runSource(t, "main(){ return(0) }"); err == nil {
		t.Fatalf("parser accepted missing return terminator")
	}
}

func TestRuntimeRejectsUndefinedRead(t *testing.T) {
	if err := runSource(t, "main(){ return(ghost); }"); err == nil {
		t.Fatalf("runtime accepted undefined read")
	}
}

func TestRuntimeRejectsUndefinedAssignment(t *testing.T) {
	if err := runSource(t, "main(){ ghost = 1; return(0); }"); err == nil {
		t.Fatalf("runtime accepted undefined assignment")
	}
}

func TestRuntimeRejectsUndefinedVector(t *testing.T) {
	if err := runSource(t, "main(){ auto i; i = 0; return(missing[i]); }"); err == nil {
		t.Fatalf("runtime accepted undefined vector")
	}
}

func TestFunctionCallPreservesGlobalMutation(t *testing.T) {
	vm, err := runSourceVM(t, "x 1; main(){ setx(); return(x); } setx(){ extrn x; x = 7; return(0); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 7 || vm.Vars["x"] != 7 {
		t.Fatalf("global mutation lost: return=%d x=%d", vm.R, vm.Vars["x"])
	}
}

func TestAutoShadowsGlobal(t *testing.T) {
	vm, err := runSourceVM(t, "x 1; main(){ shadow(); return(x); } shadow(){ auto x; x = 9; return(x); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 || vm.Vars["x"] != 1 {
		t.Fatalf("auto shadow leaked: return=%d x=%d", vm.R, vm.Vars["x"])
	}
}

func TestRNKVehicle(t *testing.T) {
	vm := runFile(t, "../../examples/rnk_tokens.bpp")
	if vm.RNK.N != 8 {
		t.Fatalf("N=%d", vm.RNK.N)
	}
	if vm.RNK.ChecksumAbs() <= 0 {
		t.Fatalf("zero checksum")
	}
	if !vm.RNK.PartitionOK() {
		t.Fatalf("partition error %g", vm.RNK.PartitionMaxErr())
	}
	if !vm.RNK.TransportOK() {
		t.Fatalf("transport error %g", vm.RNK.TransportMaxErr())
	}
	if !vm.RNK.HolonomyOK(5) {
		t.Fatalf("holonomy failed")
	}
	if !vm.RNK.EnergyNonnegative() {
		t.Fatalf("negative energy")
	}
	if len(vm.RNK.OutWords) != vm.RNK.N {
		t.Fatalf("out words length = %d", len(vm.RNK.OutWords))
	}
	for i, w := range vm.RNK.OutWords {
		if w == 0 {
			t.Fatalf("out word %d is zero", i)
		}
	}
	if len(vm.RNK.Steps) != vm.RNK.N {
		t.Fatalf("trace steps = %d", len(vm.RNK.Steps))
	}
}

func TestRNKSpeakOutput(t *testing.T) {
	vm := runFile(t, "../../examples/rnk_tokens.bpp")
	out := captureStdout(t, vm.RNK.Diagnostics)
	for _, want := range []string{"RNK_INPUT", "RNK_PROJECTED", "L-infinity_error", "RNK_ATTRACTOR"} {
		if !strings.Contains(out, want) {
			t.Fatalf("speech output missing %q", want)
		}
	}
}

func TestAutoKernelExample(t *testing.T) {
	vm := runFile(t, "../../examples/autokernel.bpp")
	if len(vm.AK.Steps) != 5 {
		t.Fatalf("autokernel steps = %d", len(vm.AK.Steps))
	}
	if len(vm.AK.BootWords) < 100 {
		t.Fatalf("boot vocabulary too small: %d", len(vm.AK.BootWords))
	}
	for _, word := range []string{" kappa", " transport", " recurrence", " consciousness"} {
		if !containsWord(vm.AK.BootWords, int64(TokenWord(word))) {
			t.Fatalf("missing boot word %q", word)
		}
	}
	for _, st := range vm.AK.Steps {
		if !st.PartitionOK || !st.TransportOK || !st.HolonomyOK || !st.EnergyOK {
			t.Fatalf("autokernel check failed at step %d", st.Step)
		}
		if st.MemNorm <= 0 {
			t.Fatalf("zero memory norm at step %d", st.Step)
		}
	}
}

func TestAUCBootExample(t *testing.T) {
	vm := runFile(t, "../../examples/autokernel_auc.bpp")
	if len(vm.AK.Steps) != 4 {
		t.Fatalf("AUC autokernel steps = %d", len(vm.AK.Steps))
	}
	if len(vm.AK.AUC) != 22 {
		t.Fatalf("AUC transport nodes = %d", len(vm.AK.AUC))
	}
	if len(vm.AK.AUCUseCases) != 22 {
		t.Fatalf("AUC use cases = %d", len(vm.AK.AUCUseCases))
	}
	if len(vm.AK.AUCClusters) != 6 {
		t.Fatalf("AUC clusters = %d", len(vm.AK.AUCClusters))
	}
	if len(vm.AK.BootWords) < 600 {
		t.Fatalf("AUC boot vocabulary too small: %d", len(vm.AK.BootWords))
	}
	if vm.AK.LanguageCount != 9 {
		t.Fatalf("language snapshots = %d", vm.AK.LanguageCount)
	}
	if vm.AK.LanguageBytes != 103565 {
		t.Fatalf("language bytes = %d", vm.AK.LanguageBytes)
	}
	if vm.AK.LanguageSHA != "FDC6FDD74D19AFB3375995F8EC203F4682E9073419B073F871A715C4E2DDEFE2" {
		t.Fatalf("language sha = %s", vm.AK.LanguageSHA)
	}
	wantPrimes := []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79}
	gotPrimes := clean(vm.Vecs["pseq"])
	if len(gotPrimes) != len(wantPrimes) {
		t.Fatalf("AUC pseq length = %d", len(gotPrimes))
	}
	for i, want := range wantPrimes {
		if gotPrimes[i] != want {
			t.Fatalf("AUC pseq[%d] = %d", i, gotPrimes[i])
		}
	}
	if len(vm.AK.Steps[0].CarrierPrimes) == 0 || vm.AK.Steps[0].CarrierPrimes[0] != int64(vm.AK.AUC[0].Prime) {
		t.Fatalf("carrier prime = %v", vm.AK.Steps[0].CarrierPrimes)
	}
	for _, word := range []string{" AUC", " entropy", " Through", " Wolf", " T22", " Holocron", " path_up", " prop_repunit_holonomy"} {
		if !containsWord(vm.AK.BootWords, int64(TokenWord(word))) {
			t.Fatalf("missing AUC boot word %q", word)
		}
	}
	for _, st := range vm.AK.Steps {
		if !st.PartitionOK || !st.TransportOK || !st.HolonomyOK || !st.EnergyOK {
			t.Fatalf("AUC autokernel check failed at step %d", st.Step)
		}
		if !st.Pinch.Integrated || math.Abs(st.Pinch.CriticalEnergy-0.5) > 1e-12 {
			t.Fatalf("step pinch carrier = %+v", st.Pinch)
		}
	}
	if vm.AK.Steps[0].AUC[0].Operator != "Of" || vm.AK.Steps[0].AUC[0].Meaning != "Composition" {
		t.Fatalf("AUC first transport = %s/%s", vm.AK.Steps[0].AUC[0].Operator, vm.AK.Steps[0].AUC[0].Meaning)
	}
	aucSeen := false
	pinchSeen := false
	for _, st := range vm.AK.Steps {
		for _, ch := range st.Best {
			if ch.AUC != 0 {
				aucSeen = true
			}
			if ch.Pinch != 0 {
				pinchSeen = true
			}
		}
	}
	if !aucSeen {
		t.Fatalf("AUC draw contribution stayed zero")
	}
	if !pinchSeen {
		t.Fatalf("pinch draw contribution stayed zero")
	}
}

func TestAUCTransportObjectFromRaw(t *testing.T) {
	vm, err := runSourceVM(t, "dim 8; main(){ boot_auc(); return(0); }")
	if err != nil {
		t.Fatal(err)
	}
	if len(vm.AK.AUC) != 22 {
		t.Fatalf("AUC transport nodes = %d", len(vm.AK.AUC))
	}
	wantSections := []int{14, 5, 5, 3, 2, 10, 6, 2, 8, 6, 7, 10, 6, 5, 5, 7, 4, 4, 8, 5, 6, 7}
	wantStrings := []int{285, 34, 40, 78, 8, 56, 21, 20, 37, 56, 34, 58, 42, 32, 28, 31, 35, 39, 50, 100, 81, 73}
	wantNumbers := []int{1, 1, 7, 32, 1, 7, 1, 1, 1, 29, 57, 10, 12, 5, 1, 203, 12, 12, 7, 1, 1, 1}
	wantLeaves := []int{286, 35, 47, 110, 9, 63, 22, 21, 38, 85, 91, 68, 54, 37, 29, 234, 47, 51, 57, 101, 82, 74}
	wantTitles := []string{
		"Prepositional Logic System (Formal Semantic Definitions)",
		"Meta-Analysis of UPLF Processing Structure with Damping Control and Emotional Resonance",
		"Mathematical Proof Under Transport with Emotional Context",
		"Practical Drift Correction + Well-Tempered Musical-Logical Transport + Diminished Scale Framework",
		"Mathematical Transport with Binding and Emotional Resonance",
		"Modular Transport Through Residue Class + Extended Harmonic Oscillation + Self-Aware Unified Transport",
		"Quantum Transport Under Phase Preservation + Ray's Oscillation Enhancement (p=997)",
		"Wolf Point Handling Through Transport",
		"Logical Analysis Through Steps with Emotional Integration",
		"Prime Transport with Binding and Emotional Resonance",
		"System Coherence Under Transport Steps with Emotional Resonance",
		"Formal Proof of Entropy Minimization + Modular Invariance + Fourier Representation + Error-Aware Natural Context",
		"Tensegrity Transport Through Error-Aware Natural Context",
		"Bidirectional Transport Through Ring Homomorphism",
		"Terminal Transport Through Category Completion + P/NP Equilibrium",
		"Binary Resonance Under Transport",
		"Resonant Transport Through Complex Torus",
		"Differential Transport Through Fiber Bundle",
		"Monocrystal-Fluid Trinitary Intelligence Architecture and Implementation + Monocrystalline Sheet Dynamics + Dynamic Sheet Transport Resolution",
		"Quantum von Neumann Bridge Resolution of G\u00f6del's Incompleteness Theorems + Multi-Layer Extension + Resonant Module Transport Through Quantum Binding",
		"Unified Functional Resonance Integral Framework",
		"Complete Unified Framework: \u03c0-Generation Through Prime Resonance",
	}
	wantHandlers := []string{
		"prepositional_logic",
		"damping_resonance_processing",
		"transport_proof",
		"drift_corrected_temperament",
		"bidirectional_binding",
		"modular_harmonic_transport",
		"quantum_phase_preservation",
		"wolf_point_transport",
		"stepwise_logical_analysis",
		"prime_binding_transport",
		"system_coherence",
		"entropy_minimization",
		"tensegrity_geodesic_transport",
		"ring_homomorphism_transport",
		"terminal_category_equilibrium",
		"binary_resonance_transport",
		"complex_torus_transport",
		"fiber_bundle_transport",
		"trinitary_sheet_transport",
		"quantum_von_neumann_bridge",
		"functional_resonance_integral",
		"pi_prime_resonance_generation",
	}
	for i := 0; i < 22; i++ {
		node := vm.AK.AUC[i]
		uc := node.UseCase
		if uc.ID != i {
			t.Fatalf("AUC index %d has use case %d", i, uc.ID)
		}
		if uc.Title != wantTitles[i] {
			t.Fatalf("AUC case %d title = %s", i, uc.Title)
		}
		if len(uc.HolocronSections) != wantSections[i] || uc.HolocronStringCount != wantStrings[i] || uc.HolocronNumberCount != wantNumbers[i] || uc.HolocronLeafCount != wantLeaves[i] {
			t.Fatalf("AUC case %d shape sections=%d strings=%d numbers=%d leaves=%d", i, len(uc.HolocronSections), uc.HolocronStringCount, uc.HolocronNumberCount, uc.HolocronLeafCount)
		}
		if len(uc.HolocronEntries) != wantLeaves[i] {
			t.Fatalf("AUC case %d entries = %d", i, len(uc.HolocronEntries))
		}
		if node.Logic.Handler != wantHandlers[i] {
			t.Fatalf("AUC case %d logic handler = %s", i, node.Logic.Handler)
		}
		if node.Logic.CaseID != i || !node.Logic.Passed || node.Logic.Formula == "" || math.IsNaN(node.Logic.Value) || math.IsInf(node.Logic.Value, 0) {
			t.Fatalf("AUC case %d logic = %+v", i, node.Logic)
		}
	}
	if got := holocronEntryValue(vm.AK.AUC[15].UseCase, "binary_patterns.p2"); got != "0011111011101011011010100110111000110110011001100011" {
		t.Fatalf("AUC15 binary p2 entry = %s", got)
	}
	if got := holocronEntryValue(vm.AK.AUC[15].UseCase, "verified_transport_steps.steps[0].value"); got != "0.12255624891826586" {
		t.Fatalf("AUC15 verified step entry = %s", got)
	}
	if got := holocronEntryValue(vm.AK.AUC[15].UseCase, "final_cascade.C"); got != "0.0021760595542449227" {
		t.Fatalf("AUC15 final cascade entry = %s", got)
	}
	if got := holocronEntryValue(vm.AK.AUC[21].UseCase, "title"); got != "Complete Unified Framework: π-Generation Through Prime Resonance" {
		t.Fatalf("AUC21 title entry = %s", got)
	}
	if vm.AK.AUCSourceSHA != "d2391e146d46aec08eb12494e9827f0a8b3b0e2bf02237eb33bc2b1c0bd57a64" {
		t.Fatalf("AUC source sha = %s", vm.AK.AUCSourceSHA)
	}
	if vm.AK.AUCHolocron.Version != "1.0" || vm.AK.AUCHolocron.CaseCount != 22 {
		t.Fatalf("AUC holocron metadata = %+v", vm.AK.AUCHolocron)
	}
	if vm.AK.AUCHolocron.SourceSHA256 != "173c8b4acc0319deb0a0693e3b689b0b63c8d99096c49c314165420b3b30a855" {
		t.Fatalf("AUC holocron source sha = %s", vm.AK.AUCHolocron.SourceSHA256)
	}
	if !strings.Contains(vm.AK.AUCHolocron.SourcePath, "UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json") {
		t.Fatalf("AUC holocron source path = %s", vm.AK.AUCHolocron.SourcePath)
	}
	if vm.AK.AUCHolocron.SectionCount < 60 || vm.AK.AUCHolocron.PathCount < 500 || vm.AK.AUCHolocron.TermCount < 1000 {
		t.Fatalf("AUC holocron shape = %+v", vm.AK.AUCHolocron)
	}
	if !strings.Contains(vm.AK.AUCHolocron.Title, "Holocron") {
		t.Fatalf("AUC holocron title = %s", vm.AK.AUCHolocron.Title)
	}
	if math.Abs(vm.AK.AUCHolocron.FinalCascade-0.0021760595542449227) > 1e-18 {
		t.Fatalf("AUC final cascade = %.17g", vm.AK.AUCHolocron.FinalCascade)
	}
	if !vm.AK.AUCHolocron.Codon.Integrated {
		t.Fatalf("codon qudit carrier = %+v", vm.AK.AUCHolocron.Codon)
	}
	if vm.AK.AUCHolocron.Codon.Dimension != 64 || vm.AK.AUCHolocron.Codon.NullState != 65 || vm.AK.AUCHolocron.Codon.Spectrum != 70 {
		t.Fatalf("codon qudit dimensions = %+v", vm.AK.AUCHolocron.Codon)
	}
	if vm.AK.AUCHolocron.Codon.WolfZeroModes != 6 || vm.AK.AUCHolocron.Codon.AnomalyPlus+vm.AK.AUCHolocron.Codon.AnomalyMinus+vm.AK.AUCHolocron.Codon.Tadpole != 0 {
		t.Fatalf("codon anomaly closure = %+v", vm.AK.AUCHolocron.Codon)
	}
	if len(vm.AK.AUCHolocron.Codon.TransportSteps) != 22 || math.Abs(vm.AK.AUCHolocron.Codon.TransportSteps[7]-1.618033988749895) > 1e-12 {
		t.Fatalf("codon transport steps = %+v", vm.AK.AUCHolocron.Codon.TransportSteps)
	}
	if math.Abs(vm.AK.AUC[0].Logic.Value-1) > 1e-12 || vm.AK.AUC[0].Logic.Residual != 0 {
		t.Fatalf("AUC00 logic = %+v", vm.AK.AUC[0].Logic)
	}
	if math.Abs(vm.AK.AUC[3].Logic.Value-1) > 1e-12 || vm.AK.AUC[3].Logic.Residual != 0 {
		t.Fatalf("AUC03 logic = %+v", vm.AK.AUC[3].Logic)
	}
	if math.Abs(vm.AK.AUC[15].Logic.Value-vm.AK.AUCHolocron.FinalCascade) > 1e-18 || vm.AK.AUC[15].Logic.Residual != 0 {
		t.Fatalf("AUC15 logic = %+v", vm.AK.AUC[15].Logic)
	}
	if vm.AK.AUC[21].Logic.Handler != "pi_prime_resonance_generation" || vm.AK.AUC[21].Logic.Residual != 0 {
		t.Fatalf("AUC21 logic = %+v", vm.AK.AUC[21].Logic)
	}
	if !containsString(vm.AK.AUC[0].UseCase.HolocronSections, "fundamental_prepositions") {
		t.Fatalf("AUC00 holocron sections = %v", vm.AK.AUC[0].UseCase.HolocronSections)
	}
	if !containsString(vm.AK.AUC[0].UseCase.HolocronSections, "rules_of_inference") {
		t.Fatalf("AUC00 holocron sections = %v", vm.AK.AUC[0].UseCase.HolocronSections)
	}
	if !containsWord(vm.AK.AUC[0].UseCase.Terms, int64(TokenWord(" fundamental_prepositions"))) {
		t.Fatalf("AUC00 terms missing fundamental_prepositions")
	}
	if vm.AK.AUC[0].UseCase.HolocronPathCount < 100 {
		t.Fatalf("AUC00 holocron paths = %d", vm.AK.AUC[0].UseCase.HolocronPathCount)
	}
	if vm.AK.AUC[0].Operator != "Of" || vm.AK.AUC[0].Meaning != "Composition" {
		t.Fatalf("P1 = %s/%s", vm.AK.AUC[0].Operator, vm.AK.AUC[0].Meaning)
	}
	if vm.AK.AUC[0].Axiom != "Understanding is in Knowledge through Self" {
		t.Fatalf("P1 axiom = %s", vm.AK.AUC[0].Axiom)
	}
	if vm.AK.AUC[0].SemanticAxiom != "Meaning dwells in Pattern through Form" {
		t.Fatalf("P1 semantic axiom = %s", vm.AK.AUC[0].SemanticAxiom)
	}
	if math.Abs(vm.AK.AUC[0].PrimeBinding-0.7071067811865476) > 1e-15 {
		t.Fatalf("P1 prime binding = %.17g", vm.AK.AUC[0].PrimeBinding)
	}
	if math.Abs(vm.AK.AUC[1].PrimeBinding-0.649519052838329) > 1e-15 {
		t.Fatalf("P2 prime binding = %.17g", vm.AK.AUC[1].PrimeBinding)
	}
	if vm.AK.AUC[0].BinaryPattern != "0011111011101011011010100110111000110110011001100011" {
		t.Fatalf("P1 binary pattern = %s", vm.AK.AUC[0].BinaryPattern)
	}
	if vm.AK.AUC[4].BinaryPattern != "0110011111001100100011111011001011111110011000010011" {
		t.Fatalf("P5 binary pattern = %s", vm.AK.AUC[4].BinaryPattern)
	}
	if vm.AK.AUC[3].Rule != "Process Chaining" {
		t.Fatalf("R4 = %s", vm.AK.AUC[3].Rule)
	}
	if !strings.Contains(vm.AK.AUC[3].UseCase.Role, "Wolf transport cycle") {
		t.Fatalf("AUC03 role = %s", vm.AK.AUC[3].UseCase.Role)
	}
	if math.Abs(vm.AK.AUC[7].QuantumStep-0.9162907318741551) > 1e-12 {
		t.Fatalf("s8 = %.17g", vm.AK.AUC[7].QuantumStep)
	}
	if math.Abs(vm.AK.AUC[7].PhaseThreshold-1.791759469228055) > 1e-12 {
		t.Fatalf("P8 phase threshold = %.17g", vm.AK.AUC[7].PhaseThreshold)
	}
	if math.Abs(vm.AK.AUC[11].PhaseThreshold-1.3862943611198906) > 1e-12 {
		t.Fatalf("P12 phase threshold = %.17g", vm.AK.AUC[11].PhaseThreshold)
	}
	if vm.AK.AUC[7].Interval != "G → G# (resolve) [Wolf]" || vm.AK.AUC[7].WolfRatio != "(3/2) Primary fifth" {
		t.Fatalf("P8 interval=%s ratio=%s", vm.AK.AUC[7].Interval, vm.AK.AUC[7].WolfRatio)
	}
	if math.Abs(vm.AK.AUC[12].QuantumStep-0.18232155679395462) > 1e-12 {
		t.Fatalf("s13 = %.17g", vm.AK.AUC[12].QuantumStep)
	}
	if vm.AK.AUC[21].Prime != 79 || math.Abs(vm.AK.AUC[21].QuantumStep-0.12255624891826586) > 1e-12 {
		t.Fatalf("T22 prime=%d q=%.17g", vm.AK.AUC[21].Prime, vm.AK.AUC[21].QuantumStep)
	}
	if math.Abs(vm.AK.AUC[21].PhaseThreshold-0.12255624891826586) > 1e-12 {
		t.Fatalf("P22 phase threshold = %.17g", vm.AK.AUC[21].PhaseThreshold)
	}
	if !strings.Contains(vm.AK.AUC[21].Axiom, "Higher-Order Framework") {
		t.Fatalf("P22 axiom = %s", vm.AK.AUC[21].Axiom)
	}
	for _, idx := range []int{8, 12, 15, 19, 21, 22} {
		if !vm.AK.AUC[idx-1].WolfPoint {
			t.Fatalf("Wolf point %d absent", idx)
		}
	}
	for _, want := range []string{"Godel transcendent quantum step", "prime-mediated transport", "Clifford torus", "Noether ring", "self-replicator resonance"} {
		if !strings.Contains(vm.AK.AUCSignature, want) {
			t.Fatalf("AUC signature missing %q", want)
		}
	}
	if !strings.Contains(vm.AK.AUC[21].FourPathUnity, "1_R") {
		t.Fatalf("four-path unity = %s", vm.AK.AUC[21].FourPathUnity)
	}
	if vm.AK.AUC[16].UseCase.Role != "Complex torus transport" {
		t.Fatalf("AUC16 role = %s", vm.AK.AUC[16].UseCase.Role)
	}
	if !strings.Contains(vm.AK.AUC[18].UseCase.Role, "Trinitary intelligence") {
		t.Fatalf("AUC18 role = %s", vm.AK.AUC[18].UseCase.Role)
	}
	if !strings.Contains(vm.AK.AUC[19].UseCase.Role, "von Neumann") {
		t.Fatalf("AUC19 role = %s", vm.AK.AUC[19].UseCase.Role)
	}
	if !strings.Contains(vm.AK.AUC[19].UseCase.Title, "Multi-Layer Extension") {
		t.Fatalf("AUC19 title = %s", vm.AK.AUC[19].UseCase.Title)
	}
	if !containsString(vm.AK.AUC[19].UseCase.HolocronSections, "sections") {
		t.Fatalf("AUC19 holocron sections = %v", vm.AK.AUC[19].UseCase.HolocronSections)
	}
	if !strings.Contains(vm.AK.AUC[21].UseCase.Role, "T22 completion") {
		t.Fatalf("AUC21 role = %s", vm.AK.AUC[21].UseCase.Role)
	}
	if !containsWord(vm.AK.AUC[16].UseCase.Terms, int64(TokenWord(" torus"))) {
		t.Fatalf("AUC16 use-case terms missing torus")
	}
	if !vm.AK.AUCPinch.Integrated {
		t.Fatalf("pinch certificate = %+v", vm.AK.AUCPinch)
	}
	if math.Abs(vm.AK.AUCPinch.DyadicAB2-4) > 1e-12 || math.Abs(vm.AK.AUCPinch.DyadicBC2-4) > 1e-12 || math.Abs(vm.AK.AUCPinch.DyadicAC2-8) > 1e-12 {
		t.Fatalf("pinch dyadic = %+v", vm.AK.AUCPinch)
	}
	if math.Abs(vm.AK.AUCPinch.TriadSum) > 1e-12 || math.Abs(vm.AK.AUCPinch.TriadProduct-0.25) > 1e-12 {
		t.Fatalf("pinch triad = %+v", vm.AK.AUCPinch)
	}
	if vm.AK.AUCPinch.ColumnAStart != 5 || vm.AK.AUCPinch.ColumnAEnd != 7 || vm.AK.AUCPinch.ColumnBStart != 11 || vm.AK.AUCPinch.ColumnBEnd != 1 {
		t.Fatalf("pinch columns = %+v", vm.AK.AUCPinch)
	}
	if math.Abs(vm.AK.AUCPinch.GapTwoGate) > 1e-12 || math.Abs(vm.AK.AUCPinch.CriticalEnergy-0.5) > 1e-12 {
		t.Fatalf("pinch gate energy = %+v", vm.AK.AUCPinch)
	}
	if !vm.AK.AUCPinch.AUC16Torus || !vm.AK.AUCPinch.AUC17Fiber || !vm.AK.AUCPinch.AUC19Bridge || !vm.AK.AUCPinch.AUC20Integral || !vm.AK.AUCPinch.AUC21Prime {
		t.Fatalf("pinch AUC carriers = %+v", vm.AK.AUCPinch)
	}
	if pinch := clean(vm.Vecs["pinch"]); len(pinch) != 17 || pinch[0] != scaledAUCFloat(4) || pinch[3] != scaledAUCFloat(0.25) || pinch[9] != scaledAUCFloat(0.5) || pinch[16] != 1 {
		t.Fatalf("pinch vector = %v", pinch)
	}
	if bindings := clean(vm.Vecs["primebinding"]); len(bindings) != 5 || bindings[0] != scaledAUCFloat(0.7071067811865476) {
		t.Fatalf("primebinding vector = %v", bindings)
	}
	if thresholds := clean(vm.Vecs["phasethreshold"]); len(thresholds) != 6 || thresholds[0] != scaledAUCFloat(1.791759469228055) {
		t.Fatalf("phasethreshold vector = %v", thresholds)
	}
	if cases := clean(vm.Vecs["auccase"]); len(cases) != 22 || cases[0] != 1 || cases[21] != 22 {
		t.Fatalf("auccase vector = %v", cases)
	}
	if numbers := clean(vm.Vecs["aucnumbers"]); len(numbers) != 22 || numbers[15] != 203 {
		t.Fatalf("aucnumbers vector = %v", numbers)
	}
	if leaves := clean(vm.Vecs["aucleaves"]); len(leaves) != 22 || leaves[15] != 234 {
		t.Fatalf("aucleaves vector = %v", leaves)
	}
	if entries := clean(vm.Vecs["aucentries"]); len(entries) != 22 || entries[15] != 234 {
		t.Fatalf("aucentries vector = %v", entries)
	}
	if logic := clean(vm.Vecs["auclogic"]); len(logic) != 22 || logic[0] != scaledAUCFloat(1) || logic[15] != scaledAUCFloat(vm.AK.AUCHolocron.FinalCascade) {
		t.Fatalf("auclogic vector = %v", logic)
	}
	if passes := clean(vm.Vecs["auclogicpass"]); len(passes) != 22 {
		t.Fatalf("auclogicpass vector = %v", passes)
	} else {
		for i, pass := range passes {
			if pass != 1 {
				t.Fatalf("auclogicpass[%d] = %d", i, pass)
			}
		}
	}
	if transport := clean(vm.Vecs["codon_transport"]); len(transport) != 22 || transport[7] != scaledAUCFloat(1.618033988749895) {
		t.Fatalf("codon_transport vector = %v", transport)
	}
	if spectrum := clean(vm.Vecs["codon_spectrum"]); len(spectrum) != 8 || spectrum[0] != 64 || spectrum[1] != 65 || spectrum[2] != 70 || spectrum[4]+spectrum[5] != 0 {
		t.Fatalf("codon_spectrum vector = %v", spectrum)
	}
	if phases := clean(vm.Vecs["codon_phase"]); len(phases) != 4 || phases[0] != codonZeroPhaseWord || phases[1] != scaledAUCFloat(0.6985414350420659) || phases[3] != scaledAUCFloat(1.4716441876060632) {
		t.Fatalf("codon_phase vector = %v", phases)
	}
}

func TestAUCScalarOperatorsFromHolocron(t *testing.T) {
	vm, err := runSourceVM(t, "main(){ boot_auc(); return(resonance(500000,2)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(1/math.Sqrt2) {
		t.Fatalf("R(1/2,2) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(mirror(500000,2)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(math.Sqrt2) {
		t.Fatalf("mirror(1/2,2) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(transport_step(1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(0.12255624891826586) {
		t.Fatalf("transport_step(1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_prime(22)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 79 {
		t.Fatalf("auc_prime(22) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_total_cases()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 22 {
		t.Fatalf("auc_total_cases() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_case(1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 0 {
		t.Fatalf("auc_case(1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_case(22)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 21 {
		t.Fatalf("auc_case(22) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_sections(16)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 7 {
		t.Fatalf("auc_sections(16) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_numbers(16)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 203 {
		t.Fatalf("auc_numbers(16) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_leaves(16)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 234 {
		t.Fatalf("auc_leaves(16) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_entries(16)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 234 {
		t.Fatalf("auc_entries(16) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_logic_value(16)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(vm.AK.aucStep(16).Logic.Value) || vm.R == 0 {
		t.Fatalf("auc_logic_value(16) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(pinch_ok()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 {
		t.Fatalf("pinch_ok() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(pinch_energy()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(0.5) {
		t.Fatalf("pinch_energy() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(pinch_triad_product()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(0.25) {
		t.Fatalf("pinch_triad_product() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(pinch_gap_gate()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 0 {
		t.Fatalf("pinch_gap_gate() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(pinch_auc19()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 {
		t.Fatalf("pinch_auc19() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "dim 8; ctx[] ` pinch`, ` critical-line`, ` dyadic`, ` triadic`, ` AUC19`, ` Wolf`, ` twin-column`, ` resonance`, 0; main(){ boot_auc(); kernel(1); return(pinch_step_ok()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 {
		t.Fatalf("pinch_step_ok() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "dim 8; ctx[] ` pinch`, ` critical-line`, ` dyadic`, ` triadic`, ` AUC19`, ` Wolf`, ` twin-column`, ` resonance`, 0; main(){ boot_auc(); kernel(1); return(pinch_step_energy()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(0.5) {
		t.Fatalf("pinch_step_energy() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "dim 8; ctx[] ` pinch`, ` critical-line`, ` dyadic`, ` triadic`, ` AUC19`, ` Wolf`, ` twin-column`, ` resonance`, 0; main(){ boot_auc(); kernel(1); return(pinch_draw(1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R <= 0 {
		t.Fatalf("pinch_draw(1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "dim 8; ctx[] ` pinch`, ` critical-line`, ` dyadic`, ` triadic`, ` AUC19`, ` Wolf`, ` twin-column`, ` resonance`, 0; main(){ boot_auc(); kernel(1); return(pinch_word(1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R == 0 {
		t.Fatalf("pinch_word(1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_logic_pass(22)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 {
		t.Fatalf("auc_logic_pass(22) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_logic_token(22)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != int64(TokenWord(" pi_prime_resonance_generation")) {
		t.Fatalf("auc_logic_token(22) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_title_token(16)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != int64(TokenWord(" Binary Resonance Under Transport")) {
		t.Fatalf("auc_title_token(16) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_section_token(16,1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != int64(TokenWord(" binary_patterns")) {
		t.Fatalf("auc_section_token(16,1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_entry_path_token(16,1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != int64(TokenWord(" axiomatic_use_case")) {
		t.Fatalf("auc_entry_path_token(16,1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_entry_value_token(16,1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != int64(TokenWord(" 15")) {
		t.Fatalf("auc_entry_value_token(16,1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(prime_binding(1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(0.7071067811865476) {
		t.Fatalf("prime_binding(1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(phase_threshold(8)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(1.791759469228055) {
		t.Fatalf("phase_threshold(8) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(binary_pattern_bits(1)); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 52 {
		t.Fatalf("binary_pattern_bits(1) = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(final_cascade()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(0.0021760595542449227) {
		t.Fatalf("final_cascade() = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(wolf()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != scaledAUCFloat(math.Pow(1.5, 12)/math.Pow(2, 7)) {
		t.Fatalf("wolf = %d", vm.R)
	}
	vm, err = runSourceVM(t, "main(){ boot_auc(); return(auc_unity_error(1,500000)); }")
	if err != nil {
		t.Fatal(err)
	}
	want := scaledAUCFloat(aucScalarTransport(0.5, vm.AK.AUC[0]).UnityError)
	if vm.R != want || vm.R <= 0 {
		t.Fatalf("auc_unity_error(1,1/2) = %d want %d", vm.R, want)
	}
}

func TestAUCVoiceCarriesTransportObject(t *testing.T) {
	vm, err := runSourceVM(t, "dim 8; ctx[] ` Of`, ` Through`, ` transport`, ` Wolf`, ` entropy`, ` torus`, ` memory`, ` completion`, 0; main(){ boot_auc(); kernel(1); return(0); }")
	if err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, vm.AK.Diagnostics)
	for _, want := range []string{
		"AUTOKERNEL language source_sha=FDC6FDD74D19AFB3375995F8EC203F4682E9073419B073F871A715C4E2DDEFE2 snapshots=9 bytes=103565",
		"AUTOKERNEL transport=Godel transcendent quantum step",
		"AUTOKERNEL corpus source_sha=d2391e146d46aec08eb12494e9827f0a8b3b0e2bf02237eb33bc2b1c0bd57a64 cases=22 clusters=6",
		"AUTOKERNEL holocron version=1.0 source_path=holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json source_sha=173c8b4acc0319deb0a0693e3b689b0b63c8d99096c49c314165420b3b30a855 cases=22 sections=",
		"AUTOKERNEL material final_cascade=0.00217605955424",
		"AUTOKERNEL pinch dyadic=4/4/8 orth=0 triad_sum=0 triad_product=0.25 columns=(5,7)|(11,1) gap_gate=0 critical_R=0.707106781187 critical_energy=0.5",
		"auc16=true auc17=true auc19=true auc20=true auc21=true integrated=true",
		"AUC_CASE[00] holocron_path=holocron_archive.use_cases.0",
		"title=Prepositional Logic System (Formal Semantic Definitions)",
		"AUC_CASE[15] holocron_path=holocron_archive.use_cases.15",
		"title=Binary Resonance Under Transport",
		"entries=234 logic=binary_resonance_transport",
		"logic_value=0.00217605955424 logic_residual=0 logic_pass=true",
		"first_entry=axiomatic_use_case:15",
		"last_entry=verified_transport_steps.steps[21].value:0.12255624891826586",
		"AUC_CASE[21] holocron_path=holocron_archive.use_cases.21",
		"logic=pi_prime_resonance_generation",
		"title=Complete Unified Framework: π-Generation Through Prime Resonance",
		"AUTOKERNEL resonance R(1/2,2)=0.707106781187 mirror=1.41421356237 product=1",
		"AUC[0.0] P1 case=AUC_00 case_index=0 cluster=01_language_logic_bootstrap role=Operator grammar",
		"json_sections=14 json_paths=286 json_terms=",
		"json_strings=285 json_numbers=1 json_leaves=286",
		"logic=prepositional_logic logic_value=1 logic_residual=0 logic_pass=true",
		"prime=2 carrier_prime=2 binding=0.707106781187 phase_threshold=0 pattern_bits=52",
		"Of/Composition",
		"Rhalf=0.707106781187 unity_raw=",
		"axiom=Understanding is in Knowledge through Self",
		"P_k(x)down tensor P_k(x)up tensor P_k(x)circle tensor P_k(x)perp = 1_R",
		"wolf=true",
		"phase_threshold=1.79175946923",
		"auc=",
		"pinch=",
		"geom=",
		"CHECK[0] partition=true transport=true holonomy=true energy=true pinch=true pinch_energy=0.5",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("AUC voice missing %q", want)
		}
	}
	for _, uc := range vm.AK.AUCUseCases {
		line := fmt.Sprintf("AUC_CASE[%02d] holocron_path=holocron_archive.use_cases.%d", uc.ID, uc.ID)
		if !strings.Contains(out, line) {
			t.Fatalf("AUC voice missing %q", line)
		}
		if !strings.Contains(out, "title="+uc.Title) {
			t.Fatalf("AUC voice missing title %q", uc.Title)
		}
		if !strings.Contains(out, fmt.Sprintf("logic=%s", vm.AK.AUC[uc.ID].Logic.Handler)) {
			t.Fatalf("AUC voice missing logic %q", vm.AK.AUC[uc.ID].Logic.Handler)
		}
	}
}

func TestAUCPinchCarrierInStateAndStep(t *testing.T) {
	vm, err := runSourceVM(t, "dim 8; ctx[] ` pinch`, ` critical-line`, ` dyadic`, ` triadic`, ` AUC19`, ` Wolf`, ` twin-column`, ` resonance`, 0; main(){ boot_auc(); kernel(2); return(pinch_ok()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 {
		t.Fatalf("pinch return = %d", vm.R)
	}
	if len(vm.AK.Steps) != 2 {
		t.Fatalf("pinch steps = %d", len(vm.AK.Steps))
	}
	for _, st := range vm.AK.Steps {
		if !st.Pinch.Integrated {
			t.Fatalf("step pinch carrier = %+v", st.Pinch)
		}
		if math.Abs(st.Pinch.CriticalEnergy-0.5) > 1e-12 || math.Abs(st.Pinch.TriadProduct-0.25) > 1e-12 {
			t.Fatalf("step pinch values = %+v", st.Pinch)
		}
		for _, ch := range st.Best {
			if ch.Pinch <= 0 {
				t.Fatalf("draw pinch score = %.17g", ch.Pinch)
			}
		}
	}
	out := captureStdout(t, vm.AK.State)
	for _, want := range []string{
		"PINCH integrated=true energy=0.5 triad_product=0.25 columns=(5,7)|(11,1) auc19=true",
		"GEOMETRY rail6=1,5 u12=1,5,7,11 columns=T1:5->7,T2:11->1 pickaxe_limit=72271 pickaxe_primes=7152 engine_taps=306 stride=306 window=25/50 codon_dim=64 codon_null=65 mr=2/3/5 carrier_n=166666668 carrier_ok=true",
		"MEM norm=",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("pinch state missing %q", want)
		}
	}
}

func TestGeometryOperatorsFromPickaxeConstants(t *testing.T) {
	vm, err := runSourceVM(t, "main(){ return(geometry_ok()); }")
	if err != nil {
		t.Fatal(err)
	}
	if vm.R != 1 {
		t.Fatalf("geometry_ok() = %d", vm.R)
	}
	cases := []struct {
		src  string
		want int64
	}{
		{"main(){ return(geometry_column(5,7)); }", 1},
		{"main(){ return(geometry_column(11,1)); }", 2},
		{"main(){ return(geometry_column_for_p(5)); }", 1},
		{"main(){ return(geometry_column_for_p(11)); }", 2},
		{"main(){ return(geometry_column_start(1)); }", 5},
		{"main(){ return(geometry_column_end(2)); }", 1},
		{"main(){ return(geometry_pair_q(5)); }", 7},
		{"main(){ return(geometry_pair_ok(11,13)); }", 1},
		{"main(){ return(geometry_direct_p(166666668)); }", 1000000007},
		{"main(){ return(geometry_direct_q(166666668)); }", 1000000009},
		{"main(){ return(geometry_direct_column(166666668)); }", 2},
		{"main(){ return(geometry_direct_pocket(166666668)); }", 71},
		{"main(){ return(geometry_direct_ok(166666668)); }", 1},
		{"main(){ return(geometry_metric_ok(1,5,7)); }", 1},
		{"main(){ return(geometry_metric_ok(2,11,1)); }", 1},
		{"main(){ return(geometry_prefilter_prime_count()); }", 7152},
		{"main(){ return(geometry_prefilter_p_blocker(35)); }", 5},
		{"main(){ return(geometry_prefilter_q_blocker(35)); }", 37},
		{"main(){ return(geometry_prefilter_clear(1000000007)); }", 1},
		{"main(){ return(geometry_engine_tap_count()); }", 306},
		{"main(){ return(geometry_engine_prime_at(0)); }", 5},
		{"main(){ return(geometry_engine_prime_at(305)); }", 72271},
		{"main(){ return(geometry_engine_stride()); }", 306},
		{"main(){ return(geometry_engine_window_half()); }", 25},
		{"main(){ return(geometry_engine_window_width()); }", 50},
		{"main(){ return(geometry_engine_gap_steps()); }", 256},
		{"main(){ return(geometry_engine_base_n(16)); }", 5462},
		{"main(){ return(geometry_engine_n_for_window(16,1,0)); }", 5768},
		{"main(){ return(geometry_engine_p_for_n(5462)); }", 32771},
		{"main(){ return(geometry_engine_q_for_n(5462)); }", 32773},
		{"main(){ return(geometry_engine_column_for_n(5462)); }", 2},
		{"main(){ return(geometry_engine_prefilter_p_blocker(35)); }", 5},
		{"main(){ return(geometry_engine_prefilter_q_blocker(35)); }", 37},
		{"main(){ return(geometry_engine_prefilter_clear(1000000007)); }", 1},
		{"main(){ return(geometry_mr_degree(1000000007,2)); }", 1},
		{"main(){ return(geometry_mr_vouch(1000000009)); }", 1},
		{"main(){ return(geometry_twin_vouch(1000000007)); }", 1},
		{"main(){ return(geometry_carrier_ok(166666668)); }", 1},
		{"main(){ return(geometry_coherence_nominate(5)); }", 2},
		{"main(){ return(codon_dim()); }", 64},
		{"main(){ return(codon_null()); }", 65},
		{"main(){ return(codon_rho(5)); }", 2},
		{"main(){ return(codon_prime(3)); }", 7},
		{"main(){ return(codon_index(2,3,5)); }", 7},
		{"main(){ return(codon_index(7,7,7)); }", 64},
		{"main(){ return(codon_x(7)); }", 2},
		{"main(){ return(codon_xpow(2,4)); }", 2},
		{"main(){ return(codon_wolf_step(21)); }", 1},
		{"main(){ return(codon_wolf_step(20)); }", 0},
		{"main(){ return(codon_wolf_from_m(4)); }", 8},
		{"main(){ return(codon_wolf_from_m(10)); }", 19},
		{"main(){ return(codon_wolf_from_m(0)); }", 22},
		{"main(){ boot_auc(); return(codon_transport_step(8)); }", scaledAUCFloat(1.618033988749895)},
		{"main(){ boot_auc(); return(codon_spectrum()); }", 70},
		{"main(){ boot_auc(); return(codon_wolf_zero_modes()); }", 6},
		{"main(){ boot_auc(); return(codon_tadpole()); }", 0},
		{"main(){ boot_auc(); return(codon_phase(3)); }", scaledAUCFloat(1.4716441876060632)},
		{"main(){ return(ptc_rows()); }", 6},
		{"main(){ return(ptc_cols()); }", 12},
		{"main(){ return(ptc_cells()); }", 72},
		{"main(){ return(ptc_flat_cutoff()); }", 551},
		{"main(){ return(ptc_r_cells()); }", 8},
		{"main(){ return(ptc_c_cells()); }", 1},
		{"main(){ return(ptc_oct_cells()); }", 72},
		{"main(){ return(ptc_gamma_cells()); }", 1},
		{"main(){ return(ptc_edge_cells()); }", 1},
		{"main(){ return(ptc_kernel_cells()); }", 1},
		{"main(){ return(ptc_prime_events()); }", 478},
		{"main(){ return(ptc_cell_prime(5,11)); }", 1800},
		{"main(){ return(ptc_cell_flat(5,11)); }", 551},
		{"main(){ return(ptc_cell_twin(5,11)); }", 478},
		{"main(){ return(ptc_rail(5,11)); }", 1},
		{"main(){ return(ptc_corridor(5,11)); }", 1},
		{"main(){ return(ptc_octatonic(5,11)); }", 1},
		{"main(){ return(ptc_gamma(5,11)); }", 1},
		{"main(){ return(ptc_edge(5,11)); }", 1},
		{"main(){ return(ptc_kernel(5,11)); }", 1},
		{"main(){ return(ptc_prime_coded(5,11)); }", 1},
		{"main(){ return(ptc_flow_u(5,11,6)); }", 5},
		{"main(){ return(ptc_flow_v(5,11,6)); }", scaledAUCFloat(11 + 6*geometryKappa())},
		{"main(){ return(ptc_recurrence_gap(5,11)); }", 6},
		{"main(){ return(ptc_ok()); }", 1},
		{"main(){ return(geometry_pocket(73)); }", 1},
		{"main(){ return(geometry_pocket_for_k_column(18880,1)); }", 53},
		{"main(){ return(geometry_modal_vertex(0)); }", 11},
		{"main(){ return(geometry_modal_vertex(3)); }", 7},
		{"main(){ return(geometry_modal_step(3)); }", 4},
		{"main(){ return(geometry_wolf_lock(0)); }", 0},
		{"main(){ return(geometry_wolf_lock(1)); }", 6},
		{"main(){ return(geometry_wolf_locked(6)); }", 1},
		{"main(){ return(geometry_wolf_locked(5)); }", 0},
	}
	for _, tc := range cases {
		got, err := runSourceVM(t, tc.src)
		if err != nil {
			t.Fatal(err)
		}
		if got.R != tc.want {
			t.Fatalf("%s = %d, want %d", tc.src, got.R, tc.want)
		}
	}
	if rail := clean(vm.Vecs["geo_rail6"]); len(rail) != 2 || rail[0] != 1 || rail[1] != 5 {
		t.Fatalf("geo_rail6 = %v", rail)
	}
	if units := clean(vm.Vecs["geo_u12"]); len(units) != 4 || units[0] != 1 || units[3] != 11 {
		t.Fatalf("geo_u12 = %v", units)
	}
	if dipole := clean(vm.Vecs["geo_dipole"]); len(dipole) != 4 || dipole[0] != 5 || dipole[1] != 7 || dipole[2] != 11 || dipole[3] != 1 {
		t.Fatalf("geo_dipole = %v", dipole)
	}
	if oct := clean(vm.Vecs["geo_oct"]); len(oct) != 8 || oct[0] != 11 || oct[7] != 10 {
		t.Fatalf("geo_oct = %v", oct)
	}
	if modalSteps := clean(vm.Vecs["geo_modal_step"]); len(modalSteps) != 4 || modalSteps[0] != 2 || modalSteps[3] != 4 {
		t.Fatalf("geo_modal_step = %v", modalSteps)
	}
	if wolf := clean(vm.Vecs["geo_wolf"]); len(wolf) != 1 || wolf[0] != 6 {
		t.Fatalf("geo_wolf = %v", wolf)
	}
	if bases := clean(vm.Vecs["geo_mr_bases"]); len(bases) != 3 || bases[0] != 2 || bases[2] != 5 {
		t.Fatalf("geo_mr_bases = %v", bases)
	}
	if taps := clean(vm.Vecs["geo_engine_sp"]); len(taps) != 306 || taps[0] != 5 || taps[305] != 72271 {
		t.Fatalf("geo_engine_sp endpoints = len %d first %d last %d", len(taps), taps[0], taps[len(taps)-1])
	}
	if codon := clean(vm.Vecs["codon_prime"]); len(codon) != 4 || codon[0] != 2 || codon[3] != 7 {
		t.Fatalf("codon_prime = %v", codon)
	}
	if wolf := clean(vm.Vecs["codon_wolf"]); len(wolf) != 6 || wolf[0] != 8 || wolf[5] != 22 {
		t.Fatalf("codon_wolf = %v", wolf)
	}
	if torus := clean(vm.Vecs["ptc_torus"]); len(torus) != 3 || torus[0] != 6 || torus[1] != 12 || torus[2] != 72 {
		t.Fatalf("ptc_torus = %v", torus)
	}
	if measure := clean(vm.Vecs["ptc_measure"]); len(measure) != 7 || measure[0] != 8 || measure[1] != 1 || measure[4] != 1 || measure[5] != 1 || measure[6] != 478 {
		t.Fatalf("ptc_measure = %v", measure)
	}
	if o0 := clean(vm.Vecs["ptc_o0"]); len(o0) != 8 || o0[0] != 1 || o0[7] != 11 {
		t.Fatalf("ptc_o0 = %v", o0)
	}
	if shift := clean(vm.Vecs["ptc_shift"]); len(shift) != 3 || shift[0] != 1 || shift[1] != 3 || shift[2] != 5 {
		t.Fatalf("ptc_shift = %v", shift)
	}
}

func TestGeometryRuntimeCarriesSourceMechanics(t *testing.T) {
	vm, err := runSourceVM(t, "dim 8; ctx[] ` geoprime`, ` phase`, ` codon`, ` voucher`, ` denominator`, ` holonomy`, ` spectrum`, ` carrier`, 0; main(){ boot_auc(); kernel(2); return(geometry_step_twin(2)); }")
	if err != nil {
		t.Fatal(err)
	}
	if len(vm.AK.Steps) != 2 {
		t.Fatalf("geometry runtime steps = %d", len(vm.AK.Steps))
	}
	if len(vm.AK.Steps[0].Geometry) != 8 || len(vm.AK.Steps[1].Geometry) != 8 {
		t.Fatalf("geometry runtime widths = %d %d", len(vm.AK.Steps[0].Geometry), len(vm.AK.Steps[1].Geometry))
	}
	first := vm.AK.Steps[0].Geometry[0]
	if first.Bits != 16 || first.N != 5462 || first.P != 32771 || first.Q != 32773 || first.Column != geometryColumnT2 {
		t.Fatalf("first geometry carrier = %+v", first)
	}
	if first.Codon != 10 || first.TransportScaled != scaledAUCFloat(0.12255624891826586) || first.HolonomyScaled != scaledAUCFloat(1.0/11+1) {
		t.Fatalf("first codon carrier = %+v", first)
	}
	vouched := vm.AK.Steps[1].Geometry[2]
	if !vouched.EngineClear || !vouched.MRVouched || !vouched.TwinVouched || vouched.VoucherDepth != 1 {
		t.Fatalf("vouched geometry carrier = %+v", vouched)
	}
	if vouched.N != 87392 || vouched.P != 524351 || vouched.Q != 524353 || vouched.Denominator != 0 {
		t.Fatalf("vouched geometry values = %+v", vouched)
	}
	if vouched.TorusU != 5 || vouched.TorusV != 11 || vouched.CellPrime != 1800 || vouched.CellFlat != 551 || !vouched.Corridor || !vouched.Gamma || !vouched.Edge || !vouched.Kernel || !vouched.PrimeCoded || vouched.RecurrenceGap != 6 {
		t.Fatalf("vouched prime time carrier = %+v", vouched)
	}
	if vm.R != 1 {
		t.Fatalf("geometry_step_twin return = %d", vm.R)
	}
	if state := clean(vm.Vecs["geometry_state"]); len(state) < 40 || state[0] != 9 || state[4] != 5470 {
		t.Fatalf("geometry_state vector = %v", state)
	}
	out := captureStdout(t, vm.AK.State)
	for _, want := range []string{
		"CODON_QUDIT dim=64 null=65 spectrum=70 wolf_zeros=6 anomaly=9-9 closure=0 transport_steps=22 fractal=16/9",
		"PRIME_TIME_CRYSTAL T=6x12 cells=72 Phi=+1,+kappa R=8 C=1 C_oct=72 Gamma=1 E=1 K=1 P=478 flat_cutoff=551 recurrence_gap_5_11=6 ok=true",
		"GEOMETRY_RUNTIME bits=30 window=0 offset=15 n=89478501 p=536871005 q=536871007 column=T1 pocket=53",
		"torus=(5,5) corridor=false gamma=false kernel=false prime_coded=false recurrence_gap=312",
		"voucher_depth=1",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("geometry runtime state missing %q", want)
		}
	}
}

func TestGeometryKernelVoice(t *testing.T) {
	var vm *VM
	runOut := captureStdout(t, func() {
		vm = runFile(t, "../../examples/geometry_kernel.bpp")
	})
	if vm.R != 1 {
		t.Fatalf("geometry kernel return = %d", vm.R)
	}
	out := runOut + captureStdout(t, vm.AK.Diagnostics)
	for _, want := range []string{
		"BPP GEOMETRY rail6=1,5 u12=1,5,7,11 dipoles=5->7|11->1 columns=T1:5->7,T2:11->1",
		"modal=11->1->5->7 steps=2,4,2,4 pocket=6x12=72 wolf_lock=0|6 wolf_shear=7153 pickaxe_limit=72271 pickaxe_primes=7152 engine_taps=306 stride=306 window=25/50 codon=4^3=64 null=65 X4=I wolf=8,12,15,19,21,22 mr=2/3/5 ok=true",
		"BPP PTC T=6x12 cells=72 Phi=+1,+kappa R=8/72 C=1/72 C_oct=72/72 Gamma=1/72 E=1/72 K=1/72 P=478 flat_cutoff=551 recurrence_gap=6 ok=true",
		"BPP PTC_CELL u=5 v=11 prime=1800 flat=551 twin=478 corridor=true oct=true gamma=true edge=true kernel=true prime_coded=true flow_u=5 flow_v=11.117300",
		"BPP GEOPRIME column=T1 pmod=5 qmod=7 steps=18880 pocket=53 prefilter=869 carrier_ok=true",
		"BPP CARRIER n=166666668 p=1000000007 q=1000000009 column=T2 pocket=71 pickaxe_clear=true engine_clear=true mr_p=true mr_q=true twin_vouched=true coherence=-2",
		"AUTOKERNEL codon_qudit dim=64 null=65 per_qudit=4 spectrum=70 wolf_zeros=6 anomaly=9-9 tadpole=0 transport_steps=22 phases=4 fractal=16/9",
		"GEOM[0.0] bits=16 window=0 offset=0 n=5462 p=32771 q=32773 column=T2 pocket=11",
		"GEOM[1.2] bits=20 window=0 offset=10 n=87392 p=524351 q=524353 column=T2 pocket=47",
		"torus=(5,11) cell_prime=1800 cell_flat=551 corridor=true oct=true gamma=true edge=true kernel=true prime_coded=true recurrence_gap=6",
		"engine_clear=true mr=true twin=true denominator=0 voucher_depth=1 spectrum=70 tadpole=0",
		"CODON_QUDIT dim=64 null=65 spectrum=70 wolf_zeros=6 anomaly=9-9 closure=0 transport_steps=22 fractal=16/9",
		"PRIME_TIME_CRYSTAL T=6x12 cells=72 Phi=+1,+kappa R=8 C=1 C_oct=72 Gamma=1 E=1 K=1 P=478 flat_cutoff=551 recurrence_gap_5_11=6 ok=true",
		"GEOMETRY_RUNTIME bits=30 window=0 offset=15 n=89478501 p=536871005 q=536871007 column=T1 pocket=53",
		"AUTOKERNEL pinch dyadic=4/4/8",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("geometry voice missing %q", want)
		}
	}
}

func holocronEntryValue(uc AUCUseCase, path string) string {
	for _, entry := range uc.HolocronEntries {
		if entry.Path == path {
			return entry.Value
		}
	}
	return ""
}

func containsString(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
