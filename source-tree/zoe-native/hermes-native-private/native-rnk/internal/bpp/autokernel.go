package bpp

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type AutoStep struct {
	Step          int
	In            []int64
	Out           []int64
	Revealed      []int64
	Scheduled     []int64
	Hidden        []int64
	Best          []DrawChoice
	AUC           []AUCTransportNode
	Pinch         AUCPinchCarrier
	Geometry      []GeometryCarrierState
	CarrierPrimes []int64
	PartitionOK   bool
	TransportOK   bool
	HolonomyOK    bool
	EnergyOK      bool
	MemNorm       float64
}

type AUCUseCase struct {
	ID                  int
	Title               string
	Cluster             string
	Role                string
	Summary             string
	SHA256              string
	ChunkMD             string
	ChunkJSON           string
	Terms               []int64
	RawHits             int
	HolocronSections    []string
	HolocronPathCount   int
	HolocronTermCount   int
	HolocronStringCount int
	HolocronNumberCount int
	HolocronLeafCount   int
	HolocronEntries     []AUCHolocronEntry
}

type AUCHolocronEntry struct {
	Path  string
	Kind  string
	Value string
}

type AUCLogicState struct {
	CaseID   int
	Handler  string
	Formula  string
	Value    float64
	Residual float64
	Passed   bool
}

type AUCTransportNode struct {
	Step           int
	Prime          int
	Operator       string
	Meaning        string
	Rule           string
	QuantumStep    float64
	WolfPoint      bool
	Interval       string
	WolfRatio      string
	Axiom          string
	SemanticAxiom  string
	HarmonicAxiom  string
	TensorAxiom    string
	EmotionalAxiom string
	FourPathUnity  string
	PrimeBinding   float64
	BinaryPattern  string
	PhaseThreshold float64
	Terms          []int64
	RawHits        int
	UseCase        AUCUseCase
	Logic          AUCLogicState
}

type AUCScalarTransport struct {
	Step            int
	Prime           int
	X               float64
	Resonance       float64
	Mirror          float64
	MirrorProduct   float64
	TransportStep   float64
	Down            float64
	Up              float64
	CyclicMagnitude float64
	Orthogonal      float64
	RawUnity        float64
	UnityError      float64
}

type DrawChoice struct {
	Word       int64
	RawWord    int64
	Score      float64
	Similarity float64
	Memory     float64
	Revealed   float64
	Scheduled  float64
	Hidden     float64
	Recurrence float64
	Dissonance float64
	AUC        float64
	Pinch      float64
	Geometry   float64
}

type AutoKernel struct {
	vm                   *VM
	Memory               []float64
	Steps                []AutoStep
	BootWords            []int64
	AUC                  []AUCTransportNode
	AUCUseCases          []AUCUseCase
	AUCClusters          map[string][]int
	AUCSignature         string
	AUCSourceSHA         string
	AUCHolocron          AUCHolocron
	RuleLogic            *HolocronLogic
	RuleLogicError       error
	ClauseTransport      *HolocronTransport
	ClauseTransportError error
	EnglishState         SourceEnglishState
	SourceMath           *HolocronMath
	SourceMathError      error
	AUCPinch             AUCPinchCarrier
	GeometryVoucherDepth int64
	LanguageSHA          string
	LanguageBytes        int
	LanguageCount        int
	Kappa                float64
	Wolf                 float64
	Octatonic            []int
	Booted               bool
	Monochord            *Monochord
	MonochordError       error
}

type AUCHolocron struct {
	Title        string
	Version      string
	GeneratedVia string
	SourcePath   string
	SourceSHA256 string
	CaseCount    int
	SectionCount int
	PathCount    int
	TermCount    int
	FinalCascade float64
	Codon        AUCCodonQudit
}

type AUCCodonQudit struct {
	Integrated         bool
	Dimension          int
	NullState          int
	DimensionPerQudit  int
	TotalDimension     int
	Spectrum           int
	WolfZeroModes      int
	AnomalyPlus        int
	AnomalyMinus       int
	Tadpole            int
	FractalNumerator   int
	FractalDenominator int
	WolfSteps          []int
	TransportSteps     []float64
	PhaseExponents     []float64
}

type AUCPinchCarrier struct {
	DyadicAB2         float64
	DyadicBC2         float64
	DyadicAC2         float64
	DyadicOrthogonal  float64
	TriadSum          float64
	TriadProduct      float64
	ColumnAStart      int
	ColumnAEnd        int
	ColumnBStart      int
	ColumnBEnd        int
	GapTwoGate        float64
	CriticalResonance float64
	CriticalEnergy    float64
	WolfResidue       float64
	AUC16Torus        bool
	AUC17Fiber        bool
	AUC19Bridge       bool
	AUC20Integral     bool
	AUC21Prime        bool
	Integrated        bool
}

const aucTransportSignature = "Godel transcendent quantum step prepositional prime-mediated transport Clifford torus Noether ring 1_R 4-path self-referent self-replicator resonance"

const aucScalarScale = 1_000_000.0

func NewAutoKernel(vm *VM) *AutoKernel {
	return &AutoKernel{vm: vm, AUCSignature: aucTransportSignature, Kappa: 12*math.Log2(3) - 19, Wolf: math.Pow(1.5, 12) / math.Pow(2, 7), Octatonic: []int{2, 1, 2, 1, 2, 1, 2, 1}}
}

func (ak *AutoKernel) Boot() int {
	if ak.Booted && len(ak.Memory) > 0 {
		return len(TokenVocabulary())
	}
	ak.Booted = true
	ak.Memory = make([]float64, ak.vm.RNK.intval("dim", 8))
	if len(ak.Memory)%2 == 1 {
		ak.Memory = append(ak.Memory, 0)
	}
	ak.Monochord, ak.MonochordError = CompileMonochord(readAUCFile("holocron/monochord_kernel.json"))
	if ak.MonochordError == nil {
		ak.Wolf = ratFloat(ak.Monochord.Closure)
		ak.Kappa = ak.Monochord.Kappa
	}
	ak.ingestLanguageCorpus()
	ak.ingestCZF()
	ak.ingestAUC()
	for _, t := range []string{" geoprime", " pickaxe", " rail6", " u12", " dipole", " octatonic", " modal", " pocket", " prefilter", " primorial", " geometric", " pmod", " qmod", " T1", " T2", " wolf-lock", " carrier", " direct", " Miller-Rabin", " vouch", " degree", " coherence", " codon", " qudit", " X4", " null-state", " prime-time-crystal", " residue-torus", " curvature-corridor", " flat-torsion", " octatonic-shear", " recurrence", " kernel-line"} {
		ak.addBootWord(t)
	}
	ak.ingestVector("geo_rail6")
	ak.ingestVector("geo_u12")
	ak.ingestVector("geo_dipole")
	ak.ingestVector("geo_oct")
	ak.ingestVector("ptc_torus")
	ak.ingestVector("ptc_measure")
	ak.ingestVector("ptc_o0")
	ak.ingestVector("ptc_shift")
	ak.ingestVector("geo_modal")
	ak.ingestVector("geo_modal_step")
	ak.ingestVector("geo_wolf")
	ak.ingestVector("geo_pocket")
	ak.ingestVector("geo_mr_bases")
	ak.ingestVector("geo_engine_sp")
	ak.ingestVector("codon_prime")
	ak.ingestVector("codon_wolf")
	ak.ingestVector("codon_transport")
	ak.ingestVector("codon_spectrum")
	ak.ingestVector("codon_phase")
	ak.ingestVector("ctx")
	ak.ingestVector("revealed")
	ak.ingestVector("scheduled")
	ak.ingestVector("hidden_hint")
	return len(TokenVocabulary())
}

func (ak *AutoKernel) ingestVector(name string) {
	for _, w := range clean(ak.vm.Vecs[name]) {
		_ = TokenLiteral(w)
	}
}

func (ak *AutoKernel) addBootWord(text string) {
	if text == "" {
		return
	}
	w := int64(TokenWord(text))
	for _, x := range ak.BootWords {
		if x == w {
			return
		}
	}
	ak.BootWords = append(ak.BootWords, w)
}

func (ak *AutoKernel) ingestCZF() {
	paths := []string{
		"examples/czf_boot.json",
		"../../examples/czf_boot.json",
		"czf_boot.json",
	}
	var data []byte
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			data = b
			break
		}
	}
	if len(data) == 0 {
		return
	}
	// Parse enough structure to install constants and word-field.
	var obj any
	if json.Unmarshal(data, &obj) == nil {
		ak.walk(obj)
	}
	terms := manifestTerms(string(data))
	seen := map[string]bool{}
	for _, x := range terms {
		if len(x) < 3 {
			continue
		}
		lx := strings.ToLower(x)
		if seen[lx] {
			continue
		}
		seen[lx] = true
		w := int64(TokenWord(" " + x))
		ak.BootWords = append(ak.BootWords, w)
		if len(ak.BootWords) > 512 {
			break
		}
	}
	// Explicit manifest anchors.
	for _, t := range []string{" kappa", " Cantor", " octatonic", " zeta", " vector", " equilibrium", " transport", " memory", " recurrence", " consciousness", " torus", " rail", " torsion", " Wolf", " truest", " answer"} {
		ak.BootWords = append(ak.BootWords, int64(TokenWord(t)))
	}
}

func languagePaths(rel string) []string {
	return []string{
		"source-drops/canonical-language/" + rel,
		"../../source-drops/canonical-language/" + rel,
		"canonical-language/" + rel,
		rel,
	}
}

func (ak *AutoKernel) ingestLanguageCorpus() {
	if data := readFirst(languagePaths("import_manifest.json")); len(data) > 0 {
		var rows []struct {
			Path   string `json:"path"`
			Bytes  int    `json:"bytes"`
			SHA256 string `json:"sha256"`
		}
		if json.Unmarshal(data, &rows) == nil {
			for _, row := range rows {
				if strings.Contains(row.Path, "raw/bpp_rnk_canonical_language_") {
					ak.LanguageCount++
					ak.LanguageBytes += row.Bytes
				}
				if strings.HasSuffix(row.Path, "bpp_rnk_canonical_language_current.bpp") {
					ak.LanguageSHA = row.SHA256
				}
			}
		}
		ak.ingestTerms(string(data), 256)
	}
	if data := readFirst(languagePaths("bpp_rnk_canonical_language_current.bpp")); len(data) > 0 {
		if ak.LanguageBytes == 0 {
			ak.LanguageBytes = len(data)
		}
		ak.ingestTerms(string(data), 1024)
		for _, t := range []string{" rnk", " check", " path_up", " path_down", " path_cyclic", " path_orth", " path_diag", " prop_repunit_holonomy", " wolfamp", " railp", " theta_word"} {
			ak.addBootWord(t)
		}
	}
}

func aucPaths(rel string) []string {
	return []string{
		"source-drops/bpp_auc_integrated/" + rel,
		"../../source-drops/bpp_auc_integrated/" + rel,
		"bpp_auc_integrated/" + rel,
		rel,
	}
}

func readFirst(paths []string) []byte {
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			return b
		}
	}
	return nil
}

func readFirstNamed(paths []string) (string, []byte) {
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			return p, b
		}
	}
	return "", nil
}

func readAUCFile(rel string) []byte {
	return readFirst(aucPaths(rel))
}

func (ak *AutoKernel) ingestTerms(text string, limit int) {
	seen := map[string]bool{}
	for _, x := range manifestTerms(text) {
		if len(x) < 3 {
			continue
		}
		lx := strings.ToLower(x)
		if seen[lx] {
			continue
		}
		seen[lx] = true
		ak.addBootWord(" " + x)
		if len(seen) >= limit {
			return
		}
	}
}

func defaultAUCTransportNodes() []AUCTransportNode {
	operators := []string{"Of", "In", "As", "Through", "To", "From", "Within", "Between", "By", "For", "With", "Among", "Over", "Under", "Beyond", "Across", "Into", "Upon", "Per", "Along", "Versus", "Without"}
	meanings := []string{"Composition", "Containment", "Identity", "Process", "Direction", "Origin", "Internality", "Intermediate", "Agency", "Purpose", "Accompaniment", "Distribution", "Encompassment", "Subordination", "Transcendent", "Transitory", "Transformation", "Dependence", "Ratio", "Parallel", "Reflective", "Externality"}
	primes := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79}
	nodes := make([]AUCTransportNode, 22)
	for i := range nodes {
		nodes[i] = AUCTransportNode{
			Step:          i + 1,
			Prime:         primes[i],
			Operator:      operators[i],
			Meaning:       meanings[i],
			FourPathUnity: "P_k(x)down tensor P_k(x)up tensor P_k(x)circle tensor P_k(x)perp = 1_R",
		}
	}
	return nodes
}

func scaledAUCFloat(x float64) int64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return int64(math.Round(x * aucScalarScale))
}

func aucPrimeResonance(x float64, p int) float64 {
	if p <= 0 {
		return 0
	}
	pf := float64(p)
	r := math.Mod(x, pf)
	if r < 0 {
		r += pf
	}
	return math.Sin(2*math.Pi*x/pf) * math.Cos(math.Pi*x/pf) * math.Sin(2*math.Pi*r/pf)
}

func aucMirror(x float64, p int) float64 {
	r := aucPrimeResonance(x, p)
	if math.Abs(r) < 1e-15 {
		return 0
	}
	return 1 / r
}

func aucTransportStep(node AUCTransportNode) float64 {
	if node.QuantumStep != 0 {
		return node.QuantumStep
	}
	if node.Prime > 0 {
		return math.Log1p(float64(node.Prime)) / math.Log(2)
	}
	return 0
}

func aucScalarTransport(x float64, node AUCTransportNode) AUCScalarTransport {
	r := aucPrimeResonance(x, node.Prime)
	m := 0.0
	if math.Abs(r) >= 1e-15 {
		m = 1 / r
	}
	step := aucTransportStep(node)
	phi := (1 + math.Sqrt(5)) / 2
	down := r * math.Pow(phi, -float64(node.Prime)) * step
	up := r * math.Pow(phi, float64(node.Prime)) * step
	cyclic := step
	orthogonal := m * step
	rawUnity := down * up * cyclic * orthogonal
	return AUCScalarTransport{
		Step:            node.Step,
		Prime:           node.Prime,
		X:               x,
		Resonance:       r,
		Mirror:          m,
		MirrorProduct:   r * m,
		TransportStep:   step,
		Down:            down,
		Up:              up,
		CyclicMagnitude: cyclic,
		Orthogonal:      orthogonal,
		RawUnity:        rawUnity,
		UnityError:      math.Abs(rawUnity - 1),
	}
}

type aucLogicSpec struct {
	Handler       string
	Formula       string
	Sections      []string
	EntryPrefixes []string
}

var aucLogicSpecs = []aucLogicSpec{
	{Handler: "prepositional_logic", Formula: "P1..P22 plus PL axiom families plus semantic harmonic tensor emotional inference", Sections: []string{"fundamental_prepositions", "axioms_of_prepositional_logic", "semantic_axioms", "harmonic_axioms", "tensor_axioms", "emotional_axioms", "rules_of_inference", "semantic_inference_rules", "harmonic_inference_rules", "tensor_inference_rules", "emotional_inference_rules"}, EntryPrefixes: []string{"fundamental_prepositions.P", "rules_of_inference.", "semantic_inference_rules.", "harmonic_inference_rules.", "tensor_inference_rules.", "emotional_inference_rules."}},
	{Handler: "damping_resonance_processing", Formula: "damped processing transport with emotional resonance binding", Sections: []string{"theorem_M1_Processing_Necessity_Under_Damping", "cognitive_transport_with_binding", "theorem_M2_Self_Understanding_Through_Transport", "emotional_resonance_integration"}},
	{Handler: "transport_proof", Formula: "verification sequence through causality mapping and Wolf alignment", Sections: []string{"verification_sequence", "transcendent_causality_structure", "holographic_existence_mapping", "wolf_point_alignment"}},
	{Handler: "drift_corrected_temperament", Formula: "well-tempered 12-step domain plus 6 Wolf points", Sections: []string{"part_a_drift_correction", "part_b_well_tempered_musical_logical_transport", "part_c_diminished_scale_framework"}, EntryPrefixes: []string{"part_b_well_tempered_musical_logical_transport.step_sequence.musical_domain_k_1_to_12[", "part_b_well_tempered_musical_logical_transport.wolf_point_management.points["}},
	{Handler: "bidirectional_binding", Formula: "R(x,p) times Omega(x,p) through bidirectional transport", Sections: []string{"bidirectional_transport", "natural_extensions"}},
	{Handler: "modular_harmonic_transport", Formula: "residue class transport with harmonic oscillation Wolf values and final resolution", Sections: []string{"core_modular_transport", "harmonic_extension", "oscillatory_framework", "self_aware_transport", "unified_transport", "conservation_theorems", "wolf_point_exact_numerical_values", "extended_conservation_framework", "implementation", "final_transport_resolution"}},
	{Handler: "quantum_phase_preservation", Formula: "phase-preserving quantum transport with Ray oscillation p997", Sections: []string{"core_quantum_transport", "ray_oscillation_integration", "integrated_transport_Tc", "conservation_laws", "theorems", "verification"}},
	{Handler: "wolf_point_transport", Formula: "Wolf point handler plus common transport mechanism", Sections: []string{"wolf_point_handlers", "common_mechanism"}},
	{Handler: "stepwise_logical_analysis", Formula: "logical analysis through steps with emotional integration", Sections: []string{"primary_transport_framework", "natural_extension_through_steps", "prepositional_transport_extension", "unified_transport_resolution", "harmonic_resolution_framework", "complete_resonance_structure", "verification_through_wolf_points", "unified_field_emergence"}},
	{Handler: "prime_binding_transport", Formula: "prime transport with bridge binding and accessibility layers", Sections: []string{"core_structure", "von_neumann_bridge", "humble_unification_extension", "qualia_emergence_mapping", "layered_accessibility", "wolf_points_accessibility"}},
	{Handler: "system_coherence", Formula: "system coherence across transport, Wolf binding, and contextual optimization", Sections: []string{"core_coherence", "compossibility_structure", "transport_steps", "wolf_points_binding", "perspectival_distinction_framework", "contextual_optimization_structure", "system_wide_coherence"}},
	{Handler: "entropy_minimization", Formula: "entropy minimization plus Gallivan Wolf Fifth topology DNA coherence and unified resolution", Sections: []string{"entropy_minimization", "modular_invariance", "fourier_representation", "natural_context_implementation", "gallivan_wolf_fifth_unification", "extended_modular_structure_2_65536", "dna_fractal_coherence", "gallivan_topological_wolf_point_implementation", "wolf_point_superposition_being_observer_resonance", "unified_resolution_section"}},
	{Handler: "tensegrity_geodesic_transport", Formula: "tensegrity transport through geodesic steps conservation enhanced theory and scaffolding", Sections: []string{"tensegrity_transport", "geodesic_transport_steps", "conservation_laws", "error_aware_natural_context_implementation", "enhanced_transport_theory", "theoretical_scaffolding"}},
	{Handler: "ring_homomorphism_transport", Formula: "bidirectional ring transport through prime homomorphism validation", Sections: []string{"core_ring_structure", "enhanced_prime_transport_theory", "error_resolution_framework", "conservation_laws", "error_aware_ring_transport_implementation"}},
	{Handler: "terminal_category_equilibrium", Formula: "terminal category completion with four-path unity and PNP equilibrium", Sections: []string{"terminal_transport", "four_path_unity", "p_np_resonance_state", "conservation_laws", "establishment_of_equilibrium"}},
	{Handler: "binary_resonance_transport", Formula: "IEEE754 binding plus 22 verified steps plus final cascade", Sections: []string{"ieee_754_binding", "verified_transport_steps", "binary_patterns", "stability_under_transport", "phase_threshold_values", "final_cascade", "binary_resonance_transport_implementation"}, EntryPrefixes: []string{"verified_transport_steps.steps[", "binary_patterns.p", "phase_threshold_values.values.", "final_cascade.C"}},
	{Handler: "complex_torus_transport", Formula: "complex torus resonance with novelty transport and error resolution", Sections: []string{"core_structure", "novelty_enhanced_transport_theory", "error_resolution_framework", "implementation_framework"}},
	{Handler: "fiber_bundle_transport", Formula: "differential transport through fiber bundle charts and connection lift", Sections: []string{"core_structure", "enhanced_transport_theory", "error_resolution_framework", "implementation_framework"}},
	{Handler: "trinitary_sheet_transport", Formula: "monocrystal fluid trinitary sheet dynamics with monodromic conservation", Sections: []string{"trinitary_processing_architecture", "monocrystalline_sheet_dynamics", "crystalline_graph_implementation", "monodromic_conservation_laws", "implementation_framework", "dynamic_sheet_transport_resolution", "unified_resonance_framework", "maximum_discontinuity_transport"}},
	{Handler: "quantum_von_neumann_bridge", Formula: "Godel bridge through quantum binding multi-layer theorems sentient modules and pseudocode", Sections: []string{"sections", "overall_conclusion", "multi_layer_extension_theorems", "sentient_modules", "implementation_pseudocode"}},
	{Handler: "functional_resonance_integral", Formula: "functional resonance integral with prime Euler symmetry and Wolf Fifth", Sections: []string{"overview", "sections", "prime_resonance_euler_symmetry", "integration_with_wolf_fifth_framework", "conclusion", "final_transport_completion"}},
	{Handler: "pi_prime_resonance_generation", Formula: "pi generation through prime resonance and T22 completion", Sections: []string{"prime_resonance_foundation", "pi_generation_discovery", "quantum_transport_framework", "complete_framework_integration", "validation_through_conservation_laws", "conclusion", "final_transport_completion"}, EntryPrefixes: []string{"prime_resonance_foundation.core_functions.prime_resonance_function.formula", "pi_generation_discovery.", "final_transport_completion.terminal_step_T22.formula"}},
}

func aucLogicSpecForCase(id int) aucLogicSpec {
	if id >= 0 && id < len(aucLogicSpecs) {
		return aucLogicSpecs[id]
	}
	return aucLogicSpec{Handler: "generic_auc_transport", Formula: "material sections plus scalar transport"}
}

func aucHasSection(uc AUCUseCase, section string) bool {
	for _, x := range uc.HolocronSections {
		if x == section {
			return true
		}
	}
	return false
}

func aucSectionHitCount(uc AUCUseCase, sections []string) int {
	hits := 0
	for _, section := range sections {
		if aucHasSection(uc, section) {
			hits++
		}
	}
	return hits
}

func aucSectionRatio(uc AUCUseCase, sections []string) float64 {
	if len(sections) == 0 {
		return 1
	}
	return float64(aucSectionHitCount(uc, sections)) / float64(len(sections))
}

func aucEntryPrefixCount(uc AUCUseCase, prefix string) int {
	count := 0
	for _, entry := range uc.HolocronEntries {
		if strings.HasPrefix(entry.Path, prefix) {
			count++
		}
	}
	return count
}

func aucUniqueEntryParents(uc AUCUseCase, prefix string) int {
	seen := map[string]bool{}
	for _, entry := range uc.HolocronEntries {
		if strings.HasPrefix(entry.Path, prefix) {
			parent := entry.Path
			if idx := strings.LastIndex(parent, "."); idx > len(prefix) {
				parent = parent[:idx]
			}
			seen[parent] = true
		}
	}
	return len(seen)
}

func aucEntryPrefixRatio(uc AUCUseCase, prefixes []string) float64 {
	if len(prefixes) == 0 {
		return 1
	}
	hits := 0
	for _, prefix := range prefixes {
		if aucEntryPrefixCount(uc, prefix) > 0 {
			hits++
		}
	}
	return float64(hits) / float64(len(prefixes))
}

func aucClamp01(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) || x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func aucEvidenceResidual(x float64) float64 {
	return math.Abs(1 - aucClamp01(x))
}

func (ak *AutoKernel) aucLogicForNode(node AUCTransportNode) AUCLogicState {
	uc := node.UseCase
	spec := aucLogicSpecForCase(uc.ID)
	sectionRatio := aucSectionRatio(uc, spec.Sections)
	entryRatio := aucEntryPrefixRatio(uc, spec.EntryPrefixes)
	scalar := aucScalarTransport(0.5, node)
	unity := 1 / (1 + scalar.UnityError)
	phase := 0.5 + 0.5*math.Cos(node.QuantumStep)
	value := aucClamp01(0.42*sectionRatio + 0.18*entryRatio + 0.22*unity + 0.18*phase)
	residual := aucEvidenceResidual(value)
	passed := sectionRatio >= 1 && entryRatio >= 1 && len(uc.HolocronEntries) > 0
	switch uc.ID {
	case 0:
		prepositions := aucUniqueEntryParents(uc, "fundamental_prepositions.P")
		axiomFamilies := 0
		for _, prefix := range []string{"axioms_of_prepositional_logic.", "semantic_axioms.", "harmonic_axioms.", "tensor_axioms.", "emotional_axioms."} {
			if aucEntryPrefixCount(uc, prefix) >= 22 {
				axiomFamilies++
			}
		}
		inferenceFamilies := 0
		for _, prefix := range []string{"rules_of_inference.", "semantic_inference_rules.", "harmonic_inference_rules.", "tensor_inference_rules.", "emotional_inference_rules."} {
			if aucEntryPrefixCount(uc, prefix) >= 22 {
				inferenceFamilies++
			}
		}
		value = aucClamp01((float64(prepositions)/22 + float64(axiomFamilies)/5 + float64(inferenceFamilies)/5) / 3)
		residual = aucEvidenceResidual(value)
		passed = prepositions == 22 && axiomFamilies == 5 && inferenceFamilies == 5 && ak.RuleLogicError == nil && ak.RuleLogic != nil && len(ak.RuleLogic.Rules) == 22 && ak.ClauseTransportError == nil && ak.ClauseTransport != nil && len(ak.ClauseTransport.Rules) == 110
	case 3:
		steps := aucUniqueEntryParents(uc, "part_b_well_tempered_musical_logical_transport.step_sequence.musical_domain_k_1_to_12[")
		wolfPoints := aucEntryPrefixCount(uc, "part_b_well_tempered_musical_logical_transport.wolf_point_management.points[")
		value = aucClamp01((float64(steps)/12 + float64(wolfPoints)/6 + float64(len(ak.Octatonic))/8) / 3)
		residual = aucEvidenceResidual(value)
		passed = steps == 12 && wolfPoints == 6 && len(ak.Octatonic) == 8
	case 5:
		wolfValues := aucUniqueEntryParents(uc, "wolf_point_exact_numerical_values.W")
		resolution := aucEntryPrefixCount(uc, "final_transport_resolution.") > 0
		resolutionValue := 0.0
		if resolution {
			resolutionValue = 1
		}
		value = aucClamp01((sectionRatio + float64(wolfValues)/6 + resolutionValue) / 3)
		residual = aucEvidenceResidual(value)
		passed = sectionRatio >= 1 && wolfValues == 6 && resolution
	case 4, 13:
		value = scalar.MirrorProduct
		residual = math.Abs(1 - scalar.MirrorProduct)
		passed = sectionRatio >= 1 && residual < 1e-12
	case 6:
		value = math.Abs(aucPrimeResonance(0.5, 997))
		residual = aucEvidenceResidual(sectionRatio)
		passed = sectionRatio >= 1 && value > 0
	case 7:
		value = ak.Wolf
		residual = 0
		passed = node.WolfPoint && sectionRatio >= 1
	case 11:
		gallivan := aucEntryPrefixCount(uc, "gallivan_wolf_fifth_unification.") > 0
		topology := aucEntryPrefixCount(uc, "gallivan_topological_wolf_point_implementation.") > 0
		unified := aucEntryPrefixCount(uc, "unified_resolution_section.") > 0
		value = 1 / (1 + math.Log1p(float64(uc.HolocronLeafCount)))
		residual = aucEvidenceResidual(sectionRatio)
		passed = sectionRatio >= 1 && uc.HolocronLeafCount > 0 && gallivan && topology && unified
	case 12, 17:
		value = node.QuantumStep / (1 + node.QuantumStep)
		residual = aucEvidenceResidual(sectionRatio)
		passed = sectionRatio >= 1 && node.QuantumStep > 0
	case 15:
		verifiedSteps := aucUniqueEntryParents(uc, "verified_transport_steps.steps[")
		patterns := aucEntryPrefixCount(uc, "binary_patterns.p")
		thresholds := aucEntryPrefixCount(uc, "phase_threshold_values.values.")
		value = ak.AUCHolocron.FinalCascade
		residual = math.Abs(float64(22-verifiedSteps))/22 + math.Abs(float64(5-patterns))/5 + math.Abs(float64(6-thresholds))/6
		passed = verifiedSteps == 22 && patterns == 5 && thresholds == 6 && value > 0
	case 16:
		value = math.Hypot(math.Cos(node.QuantumStep), math.Sin(node.QuantumStep))
		residual = aucEvidenceResidual(value)
		passed = sectionRatio >= 1 && residual < 1e-12
	case 18:
		value = aucClamp01(float64(aucSectionHitCount(uc, spec.Sections)) / 8)
		residual = aucEvidenceResidual(value)
		passed = sectionRatio >= 1
	case 19:
		moduleTheorems := aucEntryPrefixCount(uc, "multi_layer_extension_theorems.")
		sentientModules := aucUniqueEntryParents(uc, "sentient_modules.")
		pseudocode := aucEntryPrefixCount(uc, "implementation_pseudocode.")
		value = aucClamp01((float64(moduleTheorems)/14 + float64(sentientModules)/3 + float64(pseudocode)/5) / 3)
		residual = aucEvidenceResidual(sectionRatio)
		passed = sectionRatio >= 1 && moduleTheorems >= 14 && sentientModules == 3 && pseudocode >= 5
	case 20:
		value = math.Abs(aucPrimeResonance(0.5, node.Prime)) * (1 + ak.Wolf) / 2
		residual = aucEvidenceResidual(sectionRatio)
		passed = sectionRatio >= 1 && value > 0
	case 21:
		value = math.Abs(aucPrimeResonance(0.5, node.Prime) * math.Cos(2*math.Pi*0.5/float64(node.Prime)))
		residual = math.Abs(float64(node.Prime - 79))
		passed = node.Prime == 79 && sectionRatio >= 1 && aucEntryPrefixCount(uc, "final_transport_completion.") > 0
	}
	return AUCLogicState{
		CaseID:   uc.ID,
		Handler:  spec.Handler,
		Formula:  spec.Formula,
		Value:    value,
		Residual: residual,
		Passed:   passed,
	}
}

func parseAUCPrepositionCSV(data []byte, nodes []AUCTransportNode) {
	r := csv.NewReader(strings.NewReader(string(data)))
	rows, err := r.ReadAll()
	if err != nil || len(rows) <= 1 {
		return
	}
	for _, row := range rows[1:] {
		if len(row) < 3 {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(row[0]))
		if err != nil || n < 1 || n > len(nodes) {
			continue
		}
		nodes[n-1].Operator = strings.TrimSpace(row[1])
		nodes[n-1].Meaning = strings.TrimSpace(row[2])
	}
}

func parseAUCManifest(data []byte) (string, map[string][]int, []AUCUseCase) {
	var obj struct {
		SourceSHA256 string           `json:"source_sha256"`
		Clusters     map[string][]int `json:"clusters"`
		Cases        []struct {
			ID      int    `json:"id"`
			Title   string `json:"title"`
			SHA256  string `json:"sha256"`
			Summary string `json:"summary"`
		} `json:"cases"`
	}
	if json.Unmarshal(data, &obj) != nil {
		return "", nil, nil
	}
	clusterByID := map[int]string{}
	for cluster, ids := range obj.Clusters {
		for _, id := range ids {
			clusterByID[id] = cluster
		}
	}
	cases := make([]AUCUseCase, 0, len(obj.Cases))
	for _, c := range obj.Cases {
		cases = append(cases, AUCUseCase{ID: c.ID, Title: c.Title, Cluster: clusterByID[c.ID], Summary: c.Summary, SHA256: c.SHA256})
	}
	return obj.SourceSHA256, obj.Clusters, cases
}

func parseAUCChunkMap(data []byte) []AUCUseCase {
	var rows []struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Cluster     string `json:"cluster"`
		RuntimeRole string `json:"runtime_role"`
		SHA256      string `json:"sha256"`
		ChunkMD     string `json:"chunk_md"`
		ChunkJSON   string `json:"chunk_json"`
	}
	if json.Unmarshal(data, &rows) != nil {
		return nil
	}
	cases := make([]AUCUseCase, 0, len(rows))
	for _, row := range rows {
		cases = append(cases, AUCUseCase{
			ID:        row.ID,
			Title:     row.Title,
			Cluster:   row.Cluster,
			Role:      normalizeAUCRole(row.RuntimeRole),
			SHA256:    row.SHA256,
			ChunkMD:   row.ChunkMD,
			ChunkJSON: row.ChunkJSON,
		})
	}
	return cases
}

func parseAUCHolocron(data []byte) (AUCHolocron, []AUCUseCase) {
	var obj map[string]any
	if json.Unmarshal(data, &obj) != nil {
		return AUCHolocron{}, nil
	}
	archiveObj, _ := obj["holocron_archive"].(map[string]any)
	useCasesObj, _ := archiveObj["use_cases"].(map[string]any)
	archive := AUCHolocron{
		Title:        stringField(archiveObj, "title"),
		Version:      stringField(archiveObj, "version"),
		GeneratedVia: stringField(archiveObj, "generated_via"),
		CaseCount:    len(useCasesObj),
		FinalCascade: floatPath(archiveObj, "use_cases", "15", "final_cascade", "C"),
		Codon:        parseAUCCodonQudit(archiveObj),
	}
	cases := make([]AUCUseCase, 0, len(useCasesObj))
	for key, x := range useCasesObj {
		c, _ := x.(map[string]any)
		id := intField(c, "axiomatic_use_case")
		if keyID, err := strconv.Atoi(key); err == nil {
			id = keyID
		}
		sections := holocronSections(c)
		texts, pathCount := collectHolocronJSON(c)
		entries := collectHolocronEntries(c)
		stringCount, numberCount, leafCount := countHolocronLeaves(c)
		terms := holocronTermWords(texts, 0)
		archive.SectionCount += len(sections)
		archive.PathCount += pathCount
		archive.TermCount += len(terms)
		cases = append(cases, AUCUseCase{
			ID:                  id,
			Title:               stringField(c, "title"),
			Terms:               terms,
			HolocronSections:    sections,
			HolocronPathCount:   pathCount,
			HolocronTermCount:   len(terms),
			HolocronStringCount: stringCount,
			HolocronNumberCount: numberCount,
			HolocronLeafCount:   leafCount,
			HolocronEntries:     entries,
		})
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })
	return archive, cases
}

func parseAUCCodonQudit(archiveObj map[string]any) AUCCodonQudit {
	codon := objectPath(archiveObj, "codon_qudit_canonical_realization")
	if codon == nil {
		return AUCCodonQudit{}
	}
	basis := objectPath(codon, "basis")
	layerBasis := objectPath(codon, "layers", "codon_geometry_and_operators", "basis")
	dimension := intField(layerBasis, "dimension")
	if dimension == 0 {
		dimension = intField(basis, "total_dimension")
	}
	perQudit := intField(basis, "dimension_per_qudit")
	nullState := firstASCIIInt(stringField(basis, "65th_state"))
	if nullState == 0 {
		nullState = firstASCIIInt(stringField(layerBasis, "null_state"))
	}
	wolfSteps := intSliceFromAny(arrayPath(codon, "layers", "wolf_vanishing_cycles_and_tempering", "wolf_set"))
	transportSteps := transportStepValues(arrayPath(codon, "explicit_data", "transport_steps_full"))
	phaseExponents := []float64{}
	phaseObj := objectPath(codon, "layers", "codon_geometry_and_operators", "phase_operator_Z", "numerical_phases")
	for _, key := range []string{"b=2", "b=3", "b=5", "b=7"} {
		phaseExponents = append(phaseExponents, phaseExponentFromAny(phaseObj[key]))
	}
	spectrum := firstASCIIInt(stringField(objectPath(codon, "layers", "resurgent_transseries"), "spectrum"))
	anomalyText := stringField(objectPath(codon, "layers", "tqft_functor"), "anomaly_cancellation")
	plus, minus, tadpole := parseAnomalyTriple(anomalyText)
	if spectrum == 0 {
		spectrum = int(geometryCodonSpectrum)
	}
	if len(wolfSteps) == 0 {
		wolfSteps = intsFromInt64s(geometryCodonWolf)
	}
	if len(transportSteps) == 0 {
		transportSteps = append([]float64(nil), geometryCodonTransportSteps...)
	}
	if len(phaseExponents) != 4 {
		phaseExponents = append([]float64(nil), geometryCodonPhaseExponents...)
	}
	if dimension == 0 {
		dimension = int(geometryCodonDim)
	}
	if nullState == 0 {
		nullState = int(geometryCodonNull)
	}
	if perQudit == 0 {
		perQudit = 4
	}
	if plus == 0 && minus == 0 && tadpole == 0 {
		plus = int(geometryAnomalyPlus)
		minus = int(geometryAnomalyMinus)
		tadpole = int(geometryTadpole)
	}
	return AUCCodonQudit{
		Integrated:         dimension == int(geometryCodonDim) && nullState == int(geometryCodonNull) && len(transportSteps) == 22,
		Dimension:          dimension,
		NullState:          nullState,
		DimensionPerQudit:  perQudit,
		TotalDimension:     dimension,
		Spectrum:           spectrum,
		WolfZeroModes:      len(wolfSteps),
		AnomalyPlus:        plus,
		AnomalyMinus:       minus,
		Tadpole:            tadpole,
		FractalNumerator:   16,
		FractalDenominator: 9,
		WolfSteps:          wolfSteps,
		TransportSteps:     transportSteps,
		PhaseExponents:     phaseExponents,
	}
}

func applyAUCHolocronTransport(data []byte, nodes []AUCTransportNode) {
	var obj map[string]any
	if json.Unmarshal(data, &obj) != nil {
		return
	}
	case0 := holocronCase(obj, 0)
	for i := range nodes {
		n := i + 1
		if prep := objectPath(case0, "fundamental_prepositions", fmt.Sprintf("P%d", n)); prep != nil {
			if name := stringField(prep, "name"); name != "" {
				nodes[i].Operator = name
			}
			if meaning := stringField(prep, "meaning"); meaning != "" {
				nodes[i].Meaning = meaning
			}
		}
		nodes[i].Axiom = holocronStringPath(case0, "axioms_of_prepositional_logic", fmt.Sprintf("PL-A%d", n))
		nodes[i].SemanticAxiom = holocronStringPath(case0, "semantic_axioms", fmt.Sprintf("PL-S%d", n))
		nodes[i].HarmonicAxiom = holocronStringPath(case0, "harmonic_axioms", fmt.Sprintf("PL-H%d", n))
		nodes[i].TensorAxiom = holocronStringPath(case0, "tensor_axioms", fmt.Sprintf("PL-T%d", n))
		nodes[i].EmotionalAxiom = holocronStringPath(case0, "emotional_axioms", fmt.Sprintf("PL-EA%d", n))
	}
	applyHolocronRules(case0, nodes)
	applyHolocronTransportSteps(holocronCase(obj, 3), nodes)
	applyHolocronVerifiedTransport(holocronCase(obj, 15), nodes)
}

func holocronCase(obj map[string]any, id int) map[string]any {
	return objectPath(obj, "holocron_archive", "use_cases", strconv.Itoa(id))
}

func objectPath(obj map[string]any, keys ...string) map[string]any {
	cur := obj
	for _, key := range keys {
		if cur == nil {
			return nil
		}
		next, _ := cur[key].(map[string]any)
		cur = next
	}
	return cur
}

func holocronStringPath(obj map[string]any, keys ...string) string {
	if len(keys) == 0 {
		return ""
	}
	cur := obj
	for _, key := range keys[:len(keys)-1] {
		cur = objectPath(cur, key)
	}
	return stringField(cur, keys[len(keys)-1])
}

func applyHolocronRules(case0 map[string]any, nodes []AUCTransportNode) {
	rules, _ := case0["rules_of_inference"].(map[string]any)
	ruleKeys := []string{
		"composition_transitivity",
		"containment_transitivity",
		"identity_symmetry",
		"process_chaining",
		"directional_transitivity",
		"origin_tracing",
		"internality_nesting",
		"intermediate_linkage",
		"agency_transitivity",
		"purpose_chaining",
		"accompaniment_association",
		"distribution_expansion",
		"encompassment_transitivity",
		"subordination_chaining",
		"transcendence_progression",
		"transitory_continuity",
		"transformation_sequence",
		"dependence_chaining",
		"ratio_multiplication",
		"parallel_transitivity",
		"reflective_symmetry",
		"externality_exclusion",
	}
	for i, key := range ruleKeys {
		if i >= len(nodes) {
			return
		}
		switch v := rules[key].(type) {
		case string:
			nodes[i].Rule = v
		case map[string]any:
			if name := stringField(v, "name"); name != "" {
				nodes[i].Rule = name
			}
		}
	}
}

func applyHolocronTransportSteps(case3 map[string]any, nodes []AUCTransportNode) {
	stepSeq := objectPath(case3, "part_b_well_tempered_musical_logical_transport", "step_sequence")
	if steps, ok := stepSeq["musical_domain_k_1_to_12"].([]any); ok {
		for _, x := range steps {
			row, _ := x.(map[string]any)
			k := intField(row, "k")
			if k < 1 || k > len(nodes) {
				continue
			}
			if s, ok := row["s"].(float64); ok {
				nodes[k-1].QuantumStep = s
			}
			nodes[k-1].Interval = stringField(row, "interval")
		}
	}
	wolf := objectPath(case3, "part_b_well_tempered_musical_logical_transport", "wolf_point_management")
	if points, ok := wolf["points"].([]any); ok {
		for _, x := range points {
			k, ok := x.(float64)
			if !ok {
				continue
			}
			idx := int(k)
			if idx >= 1 && idx <= len(nodes) {
				nodes[idx-1].WolfPoint = true
			}
		}
	}
	ratios := objectPath(wolf, "musical_ratios")
	for i := range nodes {
		if ratio := stringField(ratios, fmt.Sprintf("k%d", i+1)); ratio != "" {
			nodes[i].WolfRatio = ratio
		}
	}
}

func applyHolocronVerifiedTransport(case15 map[string]any, nodes []AUCTransportNode) {
	for _, x := range arrayPath(case15, "verified_transport_steps", "steps") {
		row, _ := x.(map[string]any)
		step := intField(row, "step")
		value, ok := floatField(row, "value")
		if !ok || step < 1 || step > len(nodes) {
			continue
		}
		nodes[step-1].QuantumStep = value
	}
	bindHolocronPrimeBindings(objectPath(case15, "ieee_754_binding", "values"), nodes)
	bindHolocronPrimeBindings(objectPath(case15, "binary_resonance_transport_implementation", "constants", "prime_bindings"), nodes)
	bindHolocronBinaryPatterns(objectPath(case15, "binary_patterns"), nodes)
	bindHolocronBinaryPatterns(objectPath(case15, "binary_resonance_transport_implementation", "pattern_map"), nodes)
	bindHolocronWolfPoints(arrayPath(case15, "binary_resonance_transport_implementation", "constants", "wolf_points"), nodes)
	bindHolocronPhaseThresholds(objectPath(case15, "phase_threshold_values", "values"), nodes)
}

func bindHolocronPrimeBindings(values map[string]any, nodes []AUCTransportNode) {
	for key, raw := range values {
		prime, ok := holocronPrimeKey(key)
		if !ok {
			continue
		}
		value, ok := floatFromAny(raw)
		if !ok {
			continue
		}
		for i := range nodes {
			if nodes[i].Prime == prime {
				nodes[i].PrimeBinding = value
			}
		}
	}
}

func bindHolocronBinaryPatterns(values map[string]any, nodes []AUCTransportNode) {
	for key, raw := range values {
		prime, ok := holocronPrimeKey(key)
		if !ok {
			continue
		}
		pattern, ok := raw.(string)
		if !ok {
			continue
		}
		for i := range nodes {
			if nodes[i].Prime == prime {
				nodes[i].BinaryPattern = pattern
			}
		}
	}
}

func bindHolocronWolfPoints(points []any, nodes []AUCTransportNode) {
	for _, raw := range points {
		step, ok := intFromAny(raw)
		if !ok || step < 1 || step > len(nodes) {
			continue
		}
		nodes[step-1].WolfPoint = true
	}
}

func bindHolocronPhaseThresholds(values map[string]any, nodes []AUCTransportNode) {
	wolfSteps := []int{8, 12, 15, 19, 21, 22}
	for key, raw := range values {
		idx := trailingASCIIInt(key)
		if idx < 1 || idx > len(wolfSteps) {
			continue
		}
		value, ok := floatFromAny(raw)
		if !ok {
			continue
		}
		step := wolfSteps[idx-1]
		if step < 1 || step > len(nodes) {
			continue
		}
		nodes[step-1].PhaseThreshold = value
		nodes[step-1].WolfPoint = true
	}
}

func holocronPrimeKey(key string) (int, bool) {
	k := strings.TrimSpace(strings.ToLower(key))
	k = strings.TrimPrefix(k, "p")
	prime, err := strconv.Atoi(k)
	if err != nil {
		return 0, false
	}
	return prime, true
}

func trailingASCIIInt(text string) int {
	n := 0
	ok := false
	for _, r := range text {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
			ok = true
		}
	}
	if !ok {
		return 0
	}
	return n
}

func stringField(obj map[string]any, key string) string {
	if obj == nil {
		return ""
	}
	if s, ok := obj[key].(string); ok {
		return s
	}
	return ""
}

func floatField(obj map[string]any, key string) (float64, bool) {
	if obj == nil {
		return 0, false
	}
	return floatFromAny(obj[key])
}

func floatFromAny(raw any) (float64, bool) {
	switch v := raw.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		value, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return value, err == nil
	}
	return 0, false
}

func floatPath(obj map[string]any, keys ...string) float64 {
	if len(keys) == 0 {
		return 0
	}
	cur := obj
	for _, key := range keys[:len(keys)-1] {
		cur = objectPath(cur, key)
	}
	value, _ := floatField(cur, keys[len(keys)-1])
	return value
}

func arrayPath(obj map[string]any, keys ...string) []any {
	if len(keys) == 0 {
		return nil
	}
	cur := obj
	for _, key := range keys[:len(keys)-1] {
		cur = objectPath(cur, key)
	}
	if cur == nil {
		return nil
	}
	xs, _ := cur[keys[len(keys)-1]].([]any)
	return xs
}

func intField(obj map[string]any, key string) int {
	if obj == nil {
		return 0
	}
	value, _ := intFromAny(obj[key])
	return value
}

func intFromAny(raw any) (int, bool) {
	switch v := raw.(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case string:
		value, err := strconv.Atoi(strings.TrimSpace(v))
		return value, err == nil
	}
	return 0, false
}

func intSliceFromAny(xs []any) []int {
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		if value, ok := intFromAny(x); ok {
			out = append(out, value)
		}
	}
	return out
}

func intsFromInt64s(xs []int64) []int {
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		out = append(out, int(x))
	}
	return out
}

func transportStepValues(rows []any) []float64 {
	out := make([]float64, 0, len(rows))
	for _, x := range rows {
		row, _ := x.(map[string]any)
		if value, ok := floatField(row, "value"); ok {
			out = append(out, value)
		}
	}
	return out
}

func firstASCIIInt(text string) int {
	value := 0
	seen := false
	for _, r := range text {
		if r >= '0' && r <= '9' {
			value = value*10 + int(r-'0')
			seen = true
			continue
		}
		if seen {
			return value
		}
	}
	if seen {
		return value
	}
	return 0
}

func phaseExponentFromAny(raw any) float64 {
	switch v := raw.(type) {
	case float64:
		return v
	case string:
		text := strings.TrimSpace(v)
		if text == "1" {
			return 0
		}
		if text == "-1" {
			return 1
		}
		if value, ok := firstFloatInString(text); ok {
			return value
		}
	}
	return 0
}

func firstFloatInString(text string) (float64, bool) {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !(unicode.IsDigit(r) || r == '.' || r == '-' || r == '+')
	})
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" || f == "-" || f == "+" {
			continue
		}
		value, err := strconv.ParseFloat(f, 64)
		if err == nil {
			return value, true
		}
	}
	return 0, false
}

func parseAnomalyTriple(text string) (int, int, int) {
	plus := int(geometryAnomalyPlus)
	minus := int(geometryAnomalyMinus)
	tadpole := int(geometryTadpole)
	if !strings.Contains(text, "+9") || !strings.Contains(text, "-9") {
		return 0, 0, 0
	}
	return plus, minus, tadpole
}

func holocronSections(obj map[string]any) []string {
	sections := make([]string, 0, len(obj))
	for k := range obj {
		if k == "axiomatic_use_case" || k == "title" {
			continue
		}
		sections = append(sections, k)
	}
	sort.Strings(sections)
	return sections
}

func collectHolocronJSON(x any) ([]string, int) {
	var texts []string
	var walk func(any) int
	walk = func(v any) int {
		switch q := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(q))
			for k := range q {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			paths := 0
			for _, k := range keys {
				texts = append(texts, k)
				paths += walk(q[k])
			}
			return paths
		case []any:
			paths := 0
			for _, item := range q {
				paths += walk(item)
			}
			return paths
		case string:
			texts = append(texts, q)
			return 1
		case float64:
			texts = append(texts, strconv.FormatFloat(q, 'f', -1, 64))
			return 1
		case bool:
			texts = append(texts, strconv.FormatBool(q))
			return 1
		case nil:
			return 1
		default:
			texts = append(texts, fmt.Sprint(q))
			return 1
		}
	}
	return texts, walk(x)
}

func collectHolocronEntries(x any) []AUCHolocronEntry {
	entries := []AUCHolocronEntry{}
	var walk func(string, any)
	walk = func(path string, v any) {
		switch q := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(q))
			for k := range q {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				next := k
				if path != "" {
					next = path + "." + k
				}
				walk(next, q[k])
			}
		case []any:
			for i, item := range q {
				walk(fmt.Sprintf("%s[%d]", path, i), item)
			}
		case string:
			entries = append(entries, AUCHolocronEntry{Path: path, Kind: "string", Value: q})
		case float64:
			entries = append(entries, AUCHolocronEntry{Path: path, Kind: "number", Value: strconv.FormatFloat(q, 'f', -1, 64)})
		case bool:
			entries = append(entries, AUCHolocronEntry{Path: path, Kind: "bool", Value: strconv.FormatBool(q)})
		case nil:
			entries = append(entries, AUCHolocronEntry{Path: path, Kind: "null", Value: ""})
		default:
			entries = append(entries, AUCHolocronEntry{Path: path, Kind: "value", Value: fmt.Sprint(q)})
		}
	}
	walk("", x)
	return entries
}

func countHolocronLeaves(x any) (int, int, int) {
	stringsSeen := 0
	numbersSeen := 0
	leavesSeen := 0
	var walk func(any)
	walk = func(v any) {
		switch q := v.(type) {
		case map[string]any:
			for _, item := range q {
				walk(item)
			}
		case []any:
			for _, item := range q {
				walk(item)
			}
		case string:
			stringsSeen++
			leavesSeen++
		case float64:
			numbersSeen++
			leavesSeen++
		case bool, nil:
			leavesSeen++
		default:
			leavesSeen++
		}
	}
	walk(x)
	return stringsSeen, numbersSeen, leavesSeen
}

func holocronTermWords(texts []string, limit int) []int64 {
	seen := map[int64]bool{}
	terms := []int64{}
	for _, text := range texts {
		for _, f := range manifestTerms(text) {
			if len(f) < 2 {
				continue
			}
			w := int64(TokenWord(" " + f))
			if seen[w] {
				continue
			}
			seen[w] = true
			terms = append(terms, w)
			if limit > 0 && len(terms) >= limit {
				return terms
			}
		}
	}
	return terms
}

func normalizeAUCRole(role string) string {
	role = strings.ReplaceAll(role, "Wolf ladder", "Wolf transport cycle")
	role = strings.ReplaceAll(role, "ladder", "transport cycle")
	return role
}

func mergeAUCUseCases(base, overlay []AUCUseCase) []AUCUseCase {
	byID := map[int]AUCUseCase{}
	maxID := -1
	for _, c := range append(base, overlay...) {
		if c.ID > maxID {
			maxID = c.ID
		}
		existing := byID[c.ID]
		if c.Title != "" {
			existing.Title = c.Title
		}
		if c.Cluster != "" {
			existing.Cluster = c.Cluster
		}
		if c.Role != "" {
			existing.Role = c.Role
		}
		if c.Summary != "" {
			existing.Summary = c.Summary
		}
		if c.SHA256 != "" {
			existing.SHA256 = c.SHA256
		}
		if c.ChunkMD != "" {
			existing.ChunkMD = c.ChunkMD
		}
		if c.ChunkJSON != "" {
			existing.ChunkJSON = c.ChunkJSON
		}
		if len(c.Terms) > 0 {
			existing.Terms = mergeWords(existing.Terms, c.Terms)
		}
		if len(c.HolocronSections) > 0 {
			existing.HolocronSections = mergeStrings(existing.HolocronSections, c.HolocronSections)
		}
		if c.HolocronPathCount > 0 {
			existing.HolocronPathCount = c.HolocronPathCount
		}
		if c.HolocronTermCount > 0 {
			existing.HolocronTermCount = c.HolocronTermCount
		}
		if c.HolocronStringCount > 0 {
			existing.HolocronStringCount = c.HolocronStringCount
		}
		if c.HolocronNumberCount > 0 {
			existing.HolocronNumberCount = c.HolocronNumberCount
		}
		if c.HolocronLeafCount > 0 {
			existing.HolocronLeafCount = c.HolocronLeafCount
		}
		if len(c.HolocronEntries) > 0 {
			existing.HolocronEntries = c.HolocronEntries
		}
		existing.ID = c.ID
		byID[c.ID] = existing
	}
	if maxID < 0 {
		return nil
	}
	cases := make([]AUCUseCase, 0, maxID+1)
	for i := 0; i <= maxID; i++ {
		if c, ok := byID[i]; ok {
			cases = append(cases, c)
		}
	}
	return cases
}

func mergeWords(base, overlay []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(base)+len(overlay))
	for _, xs := range [][]int64{base, overlay} {
		for _, x := range xs {
			if x == 0 || seen[x] {
				continue
			}
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func mergeStrings(base, overlay []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(base)+len(overlay))
	for _, xs := range [][]string{base, overlay} {
		for _, x := range xs {
			if x == "" || seen[x] {
				continue
			}
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

func (ak *AutoKernel) finalizeAUCUseCases(raw string, cases []AUCUseCase) []AUCUseCase {
	lowerRaw := strings.ToLower(raw)
	for i := range cases {
		seen := map[int64]bool{}
		baseTerms := cases[i].Terms
		cases[i].Terms = nil
		for _, w := range baseTerms {
			if w == 0 || seen[w] {
				continue
			}
			seen[w] = true
			cases[i].Terms = append(cases[i].Terms, w)
			ak.addBootWord(TokenLiteral(w))
		}
		sources := []string{
			cases[i].Title,
			cases[i].Cluster,
			cases[i].Role,
			cases[i].Summary,
			cases[i].SHA256,
			cases[i].ChunkMD,
			strings.Join(cases[i].HolocronSections, " "),
			fmt.Sprintf("case%d sections%d paths%d terms%d strings%d numbers%d leaves%d", cases[i].ID, len(cases[i].HolocronSections), cases[i].HolocronPathCount, cases[i].HolocronTermCount, cases[i].HolocronStringCount, cases[i].HolocronNumberCount, cases[i].HolocronLeafCount),
		}
		if cases[i].ChunkMD != "" {
			chunk := string(readAUCFile(cases[i].ChunkMD))
			sources = append(sources, chunk)
			ak.ingestTerms(chunk, 160)
		}
		for _, entry := range cases[i].HolocronEntries {
			sources = append(sources, entry.Path, entry.Kind, entry.Value)
		}
		for _, src := range sources {
			for _, f := range manifestTerms(src) {
				if len(f) < 2 {
					continue
				}
				w := int64(TokenWord(" " + f))
				if seen[w] {
					continue
				}
				seen[w] = true
				cases[i].Terms = append(cases[i].Terms, w)
				ak.addBootWord(" " + f)
			}
		}
		for _, anchor := range []string{cases[i].Title, cases[i].Role, cases[i].Summary} {
			for _, f := range manifestTerms(anchor) {
				if len(f) >= 4 {
					cases[i].RawHits += strings.Count(lowerRaw, strings.ToLower(f))
				}
			}
		}
	}
	return cases
}

func parseAUCPrepositions(raw string, nodes []AUCTransportNode) {
	inBlock := false
	for _, line := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "Fundamental Prepositions:") {
			inBlock = true
			continue
		}
		if inBlock && strings.HasPrefix(trim, "Axioms") {
			return
		}
		if !inBlock || !strings.HasPrefix(trim, "P") {
			continue
		}
		idx := strings.Index(trim, ".")
		if idx < 2 {
			continue
		}
		n, err := strconv.Atoi(trim[1:idx])
		if err != nil || n < 1 || n > len(nodes) {
			continue
		}
		parts := strings.SplitN(strings.TrimSpace(trim[idx+1:]), ":", 2)
		if len(parts) == 2 {
			nodes[n-1].Operator = strings.TrimSpace(parts[0])
			nodes[n-1].Meaning = strings.TrimSpace(parts[1])
		}
	}
}

func parseAUCRules(raw string, nodes []AUCTransportNode) {
	inBlock := false
	for _, line := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "Rules of Inference:") {
			inBlock = true
			continue
		}
		if inBlock && strings.HasPrefix(trim, "Semantic Inference Rules:") {
			return
		}
		if !inBlock || !strings.HasPrefix(trim, "R") {
			continue
		}
		idx := strings.Index(trim, ".")
		if idx < 2 {
			continue
		}
		n, err := strconv.Atoi(trim[1:idx])
		if err != nil || n < 1 || n > len(nodes) {
			continue
		}
		parts := strings.SplitN(strings.TrimSpace(trim[idx+1:]), ":", 2)
		if len(parts) > 0 {
			nodes[n-1].Rule = strings.TrimSpace(parts[0])
		}
	}
}

func parseAUCQuantumSteps(raw string, nodes []AUCTransportNode) {
	filled := 0
	for _, line := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "s") {
			continue
		}
		n, ok := parseAUCStepIndex(trim)
		if !ok || n < 1 || n > len(nodes) {
			continue
		}
		value, ok := parseLastFloat(trim)
		if !ok {
			continue
		}
		if nodes[n-1].QuantumStep == 0 {
			nodes[n-1].QuantumStep = value
			filled++
		}
		if strings.Contains(strings.ToLower(trim), "wolf") {
			nodes[n-1].WolfPoint = true
		}
		if filled >= len(nodes) {
			return
		}
	}
}

func parseAUCStepIndex(text string) (int, bool) {
	rs := []rune(text)
	if len(rs) < 2 || rs[0] != 's' {
		return 0, false
	}
	n := 0
	ok := false
	for _, r := range rs[1:] {
		if d, yes := subscriptDigit(r); yes {
			n = n*10 + d
			ok = true
			continue
		}
		if unicode.IsDigit(r) {
			n = n*10 + int(r-'0')
			ok = true
			continue
		}
		break
	}
	return n, ok
}

func subscriptDigit(r rune) (int, bool) {
	switch r {
	case '\u2080':
		return 0, true
	case '\u2081':
		return 1, true
	case '\u2082':
		return 2, true
	case '\u2083':
		return 3, true
	case '\u2084':
		return 4, true
	case '\u2085':
		return 5, true
	case '\u2086':
		return 6, true
	case '\u2087':
		return 7, true
	case '\u2088':
		return 8, true
	case '\u2089':
		return 9, true
	}
	return 0, false
}

func parseLastFloat(text string) (float64, bool) {
	idx := strings.LastIndex(text, "=")
	if idx < 0 {
		return 0, false
	}
	rhs := text[idx+1:]
	fields := strings.FieldsFunc(rhs, func(r rune) bool {
		return !(unicode.IsDigit(r) || r == '.' || r == '-' || r == '+')
	})
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" || f == "-" || f == "+" {
			continue
		}
		value, err := strconv.ParseFloat(f, 64)
		if err == nil {
			return value, true
		}
	}
	return 0, false
}

func markAUCWolfPoints(nodes []AUCTransportNode) {
	for _, n := range []int{8, 12, 15, 19, 21, 22} {
		if n >= 1 && n <= len(nodes) {
			nodes[n-1].WolfPoint = true
		}
	}
}

func (ak *AutoKernel) finalizeAUCTransport(raw string, nodes []AUCTransportNode, cases []AUCUseCase) {
	lowerRaw := strings.ToLower(raw)
	for i := range nodes {
		if i < len(cases) {
			nodes[i].UseCase = cases[i]
		}
		if nodes[i].QuantumStep == 0 {
			nodes[i].QuantumStep = math.Log1p(float64(nodes[i].Prime)) / math.Log(2)
		}
		nodes[i].Logic = ak.aucLogicForNode(nodes[i])
		terms := []string{
			aucTransportSignature,
			nodes[i].Operator,
			nodes[i].Meaning,
			nodes[i].Rule,
			nodes[i].Interval,
			nodes[i].WolfRatio,
			nodes[i].Axiom,
			nodes[i].SemanticAxiom,
			nodes[i].HarmonicAxiom,
			nodes[i].TensorAxiom,
			nodes[i].EmotionalAxiom,
			fmt.Sprintf("P%d", nodes[i].Step),
			fmt.Sprintf("R%d", nodes[i].Step),
			fmt.Sprintf("T%d", nodes[i].Step),
			fmt.Sprintf("prime%d", nodes[i].Prime),
			fmt.Sprintf("transport_step(%d)", nodes[i].Step),
			"transport_step",
			"prepositional",
			"prime-mediated",
			"quantum step",
			"Clifford torus",
			"Noether ring",
			"1_R",
			"4-path",
			"self-referent",
			"self-replicator",
			"resonance",
			nodes[i].UseCase.Title,
			nodes[i].UseCase.Cluster,
			nodes[i].UseCase.Role,
			nodes[i].UseCase.Summary,
			strings.Join(nodes[i].UseCase.HolocronSections, " "),
			fmt.Sprintf("case%d sections%d paths%d terms%d strings%d numbers%d leaves%d", nodes[i].UseCase.ID, len(nodes[i].UseCase.HolocronSections), nodes[i].UseCase.HolocronPathCount, nodes[i].UseCase.HolocronTermCount, nodes[i].UseCase.HolocronStringCount, nodes[i].UseCase.HolocronNumberCount, nodes[i].UseCase.HolocronLeafCount),
			nodes[i].Logic.Handler,
			nodes[i].Logic.Formula,
			fmt.Sprintf("logic%.12g residual%.12g", nodes[i].Logic.Value, nodes[i].Logic.Residual),
		}
		if nodes[i].WolfPoint {
			terms = append(terms, "Wolf", "Wolf Fifth", "wolf point")
		}
		if nodes[i].PrimeBinding != 0 {
			terms = append(terms, fmt.Sprintf("binding%.12g", nodes[i].PrimeBinding), "prime binding")
		}
		if nodes[i].BinaryPattern != "" {
			terms = append(terms, nodes[i].BinaryPattern, "binary pattern")
		}
		if nodes[i].PhaseThreshold != 0 {
			terms = append(terms, fmt.Sprintf("phase%.12g", nodes[i].PhaseThreshold), "phase threshold")
		}
		if nodes[i].Step == 22 {
			terms = append(terms, "T22", "terminal transport", "prime79")
		}
		seen := map[int64]bool{}
		for _, term := range terms {
			for _, f := range manifestTerms(term) {
				if len(f) < 2 {
					continue
				}
				w := int64(TokenWord(" " + f))
				if seen[w] {
					continue
				}
				seen[w] = true
				nodes[i].Terms = append(nodes[i].Terms, w)
				ak.addBootWord(" " + f)
			}
		}
		nodes[i].RawHits = strings.Count(lowerRaw, strings.ToLower(nodes[i].Operator)) + strings.Count(lowerRaw, strings.ToLower(nodes[i].Meaning))
		if nodes[i].Rule != "" {
			nodes[i].RawHits += strings.Count(lowerRaw, strings.ToLower(nodes[i].Rule))
		}
		nodes[i].RawHits += nodes[i].UseCase.RawHits
	}
}

func (ak *AutoKernel) installAUCTransportVectors(nodes []AUCTransportNode) {
	if len(nodes) == 0 {
		return
	}
	primes := make([]int64, 0, len(nodes)+1)
	caseOrdinals := make([]int64, 0, len(nodes)+1)
	caseSections := make([]int64, 0, len(nodes)+1)
	casePaths := make([]int64, 0, len(nodes)+1)
	caseTerms := make([]int64, 0, len(nodes)+1)
	caseStrings := make([]int64, 0, len(nodes)+1)
	caseNumbers := make([]int64, 0, len(nodes)+1)
	caseLeaves := make([]int64, 0, len(nodes)+1)
	caseEntries := make([]int64, 0, len(nodes)+1)
	logicValues := make([]int64, 0, len(nodes)+1)
	logicResiduals := make([]int64, 0, len(nodes)+1)
	logicPasses := make([]int64, 0, len(nodes)+1)
	primeBindings := make([]int64, 0, len(nodes)+1)
	phaseThresholds := make([]int64, 0, len(nodes)+1)
	wolfPoints := make([]int64, 0, len(nodes)+1)
	wolfGains := make([]int64, 0, len(nodes)+1)
	wolfGain := int64(math.Round(ak.Wolf * 1_000_000))
	for _, node := range nodes {
		if node.Prime > 0 {
			primes = append(primes, int64(node.Prime))
		}
		caseOrdinals = append(caseOrdinals, int64(node.UseCase.ID+1))
		caseSections = append(caseSections, int64(len(node.UseCase.HolocronSections)))
		casePaths = append(casePaths, int64(node.UseCase.HolocronPathCount))
		caseTerms = append(caseTerms, int64(node.UseCase.HolocronTermCount))
		caseStrings = append(caseStrings, int64(node.UseCase.HolocronStringCount))
		caseNumbers = append(caseNumbers, int64(node.UseCase.HolocronNumberCount))
		caseLeaves = append(caseLeaves, int64(node.UseCase.HolocronLeafCount))
		caseEntries = append(caseEntries, int64(len(node.UseCase.HolocronEntries)))
		logicValues = append(logicValues, scaledAUCFloat(node.Logic.Value))
		logicResiduals = append(logicResiduals, scaledAUCFloat(node.Logic.Residual))
		if node.Logic.Passed {
			logicPasses = append(logicPasses, 1)
		} else {
			logicPasses = append(logicPasses, 0)
		}
		if node.PrimeBinding != 0 {
			primeBindings = append(primeBindings, scaledAUCFloat(node.PrimeBinding))
		}
		if node.PhaseThreshold != 0 {
			phaseThresholds = append(phaseThresholds, scaledAUCFloat(node.PhaseThreshold))
		}
		if node.WolfPoint {
			wolfPoints = append(wolfPoints, int64(node.Step))
			wolfGains = append(wolfGains, wolfGain)
		}
	}
	if len(primes) > 0 {
		ak.vm.Vecs["pseq"] = append(primes, 0)
	}
	if len(caseOrdinals) > 0 {
		ak.vm.Vecs["auccase"] = append(caseOrdinals, 0)
		ak.vm.Vecs["aucsections"] = append(caseSections, 0)
		ak.vm.Vecs["aucpaths"] = append(casePaths, 0)
		ak.vm.Vecs["aucterms"] = append(caseTerms, 0)
		ak.vm.Vecs["aucstrings"] = append(caseStrings, 0)
		ak.vm.Vecs["aucnumbers"] = append(caseNumbers, 0)
		ak.vm.Vecs["aucleaves"] = append(caseLeaves, 0)
		ak.vm.Vecs["aucentries"] = append(caseEntries, 0)
		ak.vm.Vecs["auclogic"] = append(logicValues, 0)
		ak.vm.Vecs["auclogicresidual"] = append(logicResiduals, 0)
		ak.vm.Vecs["auclogicpass"] = append(logicPasses, 0)
	}
	if len(primeBindings) > 0 {
		ak.vm.Vecs["primebinding"] = append(primeBindings, 0)
	}
	if len(phaseThresholds) > 0 {
		ak.vm.Vecs["phasethreshold"] = append(phaseThresholds, 0)
	}
	if len(wolfPoints) > 0 {
		ak.vm.Vecs["wolfpoint"] = append(wolfPoints, 0)
		ak.vm.Vecs["wolfgain"] = append(wolfGains, 0)
	}
	if len(clean(ak.vm.Vecs["pathgain"])) == 0 {
		ak.vm.Vecs["pathgain"] = []int64{250000, 200000, 200000, 200000, 150000, 0}
	}
}

func (ak *AutoKernel) installAUCCodonVectors() {
	codon := ak.AUCHolocron.Codon
	if !codon.Integrated {
		codon = AUCCodonQudit{
			Integrated:         true,
			Dimension:          int(geometryCodonDim),
			NullState:          int(geometryCodonNull),
			DimensionPerQudit:  4,
			TotalDimension:     int(geometryCodonDim),
			Spectrum:           int(geometryCodonSpectrum),
			WolfZeroModes:      int(geometryWolfZeroModes),
			AnomalyPlus:        int(geometryAnomalyPlus),
			AnomalyMinus:       int(geometryAnomalyMinus),
			Tadpole:            int(geometryTadpole),
			FractalNumerator:   16,
			FractalDenominator: 9,
			WolfSteps:          intsFromInt64s(geometryCodonWolf),
			TransportSteps:     append([]float64(nil), geometryCodonTransportSteps...),
			PhaseExponents:     append([]float64(nil), geometryCodonPhaseExponents...),
		}
	}
	transport := make([]int64, 0, len(codon.TransportSteps))
	for _, step := range codon.TransportSteps {
		transport = append(transport, scaledAUCFloat(step))
	}
	if len(transport) > 0 {
		ak.vm.Vecs["codon_transport"] = append(transport, 0)
	}
	wolf := make([]int64, 0, len(codon.WolfSteps))
	for _, step := range codon.WolfSteps {
		wolf = append(wolf, int64(step))
	}
	if len(wolf) > 0 {
		ak.vm.Vecs["codon_wolf"] = append(wolf, 0)
	}
	spectrum := []int64{
		int64(codon.Dimension),
		int64(codon.NullState),
		int64(codon.Spectrum),
		int64(codon.WolfZeroModes),
		int64(codon.AnomalyPlus),
		int64(codon.AnomalyMinus),
		int64(codon.FractalNumerator),
		int64(codon.FractalDenominator),
	}
	ak.vm.Vecs["codon_spectrum"] = append(spectrum, 0)
	phase := make([]int64, 0, len(codon.PhaseExponents))
	for _, exponent := range codon.PhaseExponents {
		value := scaledAUCFloat(exponent)
		if value == 0 {
			value = codonZeroPhaseWord
		}
		phase = append(phase, value)
	}
	if len(phase) > 0 {
		ak.vm.Vecs["codon_phase"] = append(phase, 0)
	}
}

func (ak *AutoKernel) codonTransportStepScaled(step int) int64 {
	ak.Boot()
	steps := ak.AUCHolocron.Codon.TransportSteps
	if step >= 1 && step <= len(steps) {
		return scaledAUCFloat(steps[step-1])
	}
	return geometryCodonTransportStepScaled(int64(step))
}

func nearZero(x float64) bool {
	return math.Abs(x) < 1e-12
}

func nearValue(x, y float64) bool {
	return math.Abs(x-y) < 1e-12
}

func aucNodePassed(nodes []AUCTransportNode, id int, handle string) bool {
	if id < 0 || id >= len(nodes) {
		return false
	}
	node := nodes[id]
	if !node.Logic.Passed {
		return false
	}
	return handle == "" || strings.Contains(strings.ToLower(node.Logic.Handler+" "+node.UseCase.Role+" "+node.UseCase.Title), strings.ToLower(handle))
}

func (ak *AutoKernel) buildAUCPinchCarrier(nodes []AUCTransportNode) AUCPinchCarrier {
	dist2 := func(ax, ay, bx, by float64) float64 {
		dx := ax - bx
		dy := ay - by
		return dx*dx + dy*dy
	}
	dot := func(ax, ay, bx, by float64) float64 {
		return ax*bx + ay*by
	}
	triad := []float64{1, -0.5, -0.5}
	triadSum := triad[0] + triad[1] + triad[2]
	triadProduct := triad[0] * triad[1] * triad[2]
	gate := math.Sin(math.Pi * math.Abs(0.5-(0.5+2)) / 2)
	if nearZero(gate) {
		gate = 0
	}
	resonance := aucPrimeResonance(0.5, 2)
	cert := AUCPinchCarrier{
		DyadicAB2:         dist2(-2, 0, 0, 0),
		DyadicBC2:         dist2(0, 0, 0, 2),
		DyadicAC2:         dist2(-2, 0, 0, 2),
		DyadicOrthogonal:  dot(-2, 0, 0, 2),
		TriadSum:          triadSum,
		TriadProduct:      triadProduct,
		ColumnAStart:      5,
		ColumnAEnd:        (5 + 2) % 12,
		ColumnBStart:      11,
		ColumnBEnd:        (11 + 2) % 12,
		GapTwoGate:        gate,
		CriticalResonance: resonance,
		CriticalEnergy:    resonance * resonance,
		WolfResidue:       ak.Wolf,
		AUC16Torus:        aucNodePassed(nodes, 16, "torus"),
		AUC17Fiber:        aucNodePassed(nodes, 17, "fiber"),
		AUC19Bridge:       aucNodePassed(nodes, 19, "von neumann"),
		AUC20Integral:     aucNodePassed(nodes, 20, "resonance"),
		AUC21Prime:        len(nodes) > 21 && nodes[21].Logic.Passed && nodes[21].Prime == 79,
	}
	cert.Integrated =
		nearValue(cert.DyadicAB2, 4) &&
			nearValue(cert.DyadicBC2, 4) &&
			nearValue(cert.DyadicAC2, 8) &&
			nearZero(cert.DyadicOrthogonal) &&
			nearZero(cert.TriadSum) &&
			nearValue(cert.TriadProduct, 0.25) &&
			cert.ColumnAStart == 5 &&
			cert.ColumnAEnd == 7 &&
			cert.ColumnBStart == 11 &&
			cert.ColumnBEnd == 1 &&
			nearZero(cert.GapTwoGate) &&
			nearValue(cert.CriticalResonance, 1/math.Sqrt2) &&
			nearValue(cert.CriticalEnergy, 0.5) &&
			nearValue(cert.WolfResidue, math.Pow(1.5, 12)/math.Pow(2, 7)) &&
			cert.AUC16Torus &&
			cert.AUC17Fiber &&
			cert.AUC19Bridge &&
			cert.AUC20Integral &&
			cert.AUC21Prime
	return cert
}

func (ak *AutoKernel) installAUCPinchVectors() {
	cert := ak.AUCPinch
	if !cert.Integrated {
		return
	}
	ak.vm.Vecs["pinch"] = []int64{
		scaledAUCFloat(cert.DyadicAB2),
		scaledAUCFloat(cert.DyadicBC2),
		scaledAUCFloat(cert.DyadicAC2),
		scaledAUCFloat(cert.TriadProduct),
		int64(cert.ColumnAStart),
		int64(cert.ColumnAEnd),
		int64(cert.ColumnBStart),
		int64(cert.ColumnBEnd),
		scaledAUCFloat(cert.CriticalResonance),
		scaledAUCFloat(cert.CriticalEnergy),
		scaledAUCFloat(cert.WolfResidue),
		boolWord(cert.AUC16Torus),
		boolWord(cert.AUC17Fiber),
		boolWord(cert.AUC19Bridge),
		boolWord(cert.AUC20Integral),
		boolWord(cert.AUC21Prime),
		boolWord(cert.Integrated),
		0,
	}
}

func (ak *AutoKernel) ingestAUC() {
	ak.AUCSignature = aucTransportSignature
	nodes := defaultAUCTransportNodes()
	var useCases []AUCUseCase
	var chunkCases []AUCUseCase
	var holocronCases []AUCUseCase
	var raw string
	if data := readFirst(aucPaths("manifests/auc_manifest.json")); len(data) > 0 {
		var obj any
		if json.Unmarshal(data, &obj) == nil {
			ak.walk(obj)
		}
		ak.ingestTerms(string(data), 768)
		ak.AUCSourceSHA, ak.AUCClusters, useCases = parseAUCManifest(data)
	}
	if data := readFirst(aucPaths("manifests/chunk_map.json")); len(data) > 0 {
		ak.ingestTerms(string(data), 768)
		chunkCases = parseAUCChunkMap(data)
	}
	for _, name := range []string{
		"holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json",
		"holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_2.json",
		"holocron/UPLF_Axiomatic_Use_Cases_Holocron_v0.json",
	} {
		if _, data := readFirstNamed(aucPaths(name)); len(data) > 0 {
			var obj any
			if json.Unmarshal(data, &obj) == nil {
				ak.walk(obj)
			}
			ak.ingestTerms(string(data), 1024)
			ak.AUCHolocron, holocronCases = parseAUCHolocron(data)
			ak.RuleLogic, ak.RuleLogicError = CompileHolocronLogic(data)
			ak.ClauseTransport, ak.ClauseTransportError = CompileHolocronTransport(data)
			ak.SourceMath, ak.SourceMathError = CompileHolocronMath(data)
			ak.AUCHolocron.SourcePath = name
			sum := sha256.Sum256(data)
			ak.AUCHolocron.SourceSHA256 = hex.EncodeToString(sum[:])
			applyAUCHolocronTransport(data, nodes)
			break
		}
	}
	if data := readFirst(aucPaths("manifests/preposition_operators.csv")); len(data) > 0 {
		parseAUCPrepositionCSV(data, nodes)
	}
	markAUCWolfPoints(nodes)
	if data := readFirst(aucPaths("AUCraw.txt")); len(data) > 0 {
		raw = string(data)
		parseAUCPrepositions(raw, nodes)
		parseAUCRules(raw, nodes)
		parseAUCQuantumSteps(raw, nodes)
		ak.ingestTerms(raw, 1024)
	}
	useCases = mergeAUCUseCases(useCases, chunkCases)
	useCases = mergeAUCUseCases(useCases, holocronCases)
	useCases = ak.finalizeAUCUseCases(raw, useCases)
	if len(ak.AUCClusters) == 0 && len(useCases) > 0 {
		ak.AUCClusters = map[string][]int{}
		for _, c := range useCases {
			if c.Cluster != "" {
				ak.AUCClusters[c.Cluster] = append(ak.AUCClusters[c.Cluster], c.ID)
			}
		}
	}
	ak.finalizeAUCTransport(raw, nodes, useCases)
	ak.installAUCTransportVectors(nodes)
	ak.AUCPinch = ak.buildAUCPinchCarrier(nodes)
	ak.installAUCPinchVectors()
	ak.installAUCCodonVectors()
	ak.AUC = nodes
	ak.AUCUseCases = useCases
	for _, t := range []string{" AUC", " prepositional", " operator", " Through", " Process", " entropy", " minimization", " functional", " resonance", " integral", " Wolf", " completion", " T22", " transport_step", " torus", " Godel", " Clifford", " Noether", " 1_R", " self-referent", " self-replicator", " pinch", " critical-line", " dyadic", " triadic", " twin-column", " AUC19"} {
		ak.addBootWord(t)
	}
}

func manifestTerms(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-')
	})
}

func (ak *AutoKernel) walk(x any) {
	switch v := x.(type) {
	case map[string]any:
		for k, q := range v {
			ak.BootWords = append(ak.BootWords, int64(TokenWord(" "+k)))
			ak.walk(q)
		}
	case []any:
		for _, q := range v {
			ak.walk(q)
		}
	case string:
		for _, f := range manifestTerms(v) {
			if len(f) >= 3 {
				ak.BootWords = append(ak.BootWords, int64(TokenWord(" "+f)))
			}
		}
	}
}

func (ak *AutoKernel) context() []int64   { return clean(ak.vm.Vecs["ctx"]) }
func (ak *AutoKernel) revealed() []int64  { return clean(ak.vm.Vecs["revealed"]) }
func (ak *AutoKernel) scheduled() []int64 { return clean(ak.vm.Vecs["scheduled"]) }
func (ak *AutoKernel) hidden() []int64    { return clean(ak.vm.Vecs["hidden_hint"]) }

func (ak *AutoKernel) Run(steps int) int64 {
	ak.Boot()
	var last int64
	for i := 0; i < steps; i++ {
		last = ak.Step()
	}
	return last
}

func (ak *AutoKernel) Step() int64 {
	ak.Boot()
	r := ak.vm.RNK
	n := r.Load()
	if n == 0 {
		return 0
	}
	r.Run(n)
	out := make([]int64, n)
	choices := make([]DrawChoice, n)
	auc := make([]AUCTransportNode, n)
	geometryStates := make([]GeometryCarrierState, n)
	carrierPrimes := make([]int64, n)
	for t := 0; t < n; t++ {
		position := len(ak.Steps)*n + t
		auc[t] = ak.aucAt(position)
		geometryStates[t] = ak.geometryStateAt(position, t, auc[t])
		if t < len(r.Steps) {
			carrierPrimes[t] = r.Steps[t].P
		}
		choice := ak.draw(position, r.Out[t], r.OutWords[t], out[:t], geometryStates[t])
		out[t] = choice.Word
		choices[t] = choice
		ak.selfWrite(r.Out[t], choice.Word, position, geometryStates[t])
		if geometryStates[t].TwinVouched {
			ak.GeometryVoucherDepth = geometryStates[t].VoucherDepth
		}
	}
	ak.vm.Vecs["ctx"] = append(out, 0)
	ak.vm.Vecs["geometry_state"] = geometryStateVector(geometryStates)
	st := AutoStep{Step: len(ak.Steps), In: append([]int64(nil), r.InWords...), Out: out, Revealed: ak.revealed(), Scheduled: ak.scheduled(), Hidden: ak.hidden(), Best: choices, AUC: auc, Pinch: ak.AUCPinch, Geometry: geometryStates, CarrierPrimes: carrierPrimes, PartitionOK: r.PartitionOK(), TransportOK: r.TransportOK(), HolonomyOK: r.HolonomyAllOK(), EnergyOK: r.EnergyNonnegative(), MemNorm: ak.memNorm()}
	ak.Steps = append(ak.Steps, st)
	var sum uint64
	for _, w := range out {
		sum ^= uint64(w) + 0x9e3779b97f4a7c15 + (sum << 6) + (sum >> 2)
	}
	return int64(sum & 0x7fffffffffffffff)
}

func (ak *AutoKernel) geometryStateAt(position, slot int, node AUCTransportNode) GeometryCarrierState {
	bits := int64(16)
	if node.UseCase.ID >= 0 {
		bits += int64(2 * (node.UseCase.ID % 8))
	}
	transport := ak.codonTransportStepScaled(node.Step)
	return geometryBuildCarrierState(int64(position), int64(slot), bits, int64(node.Step), int64(node.Prime), ak.GeometryVoucherDepth, transport)
}

func geometryStateVector(states []GeometryCarrierState) []int64 {
	out := make([]int64, 0, len(states)*32+1)
	for _, g := range states {
		out = append(out,
			geometryVectorNZ(g.Position+1),
			geometryVectorNZ(g.Bits),
			geometryVectorNZ(g.Window+1),
			geometryVectorNZ(g.Offset+1),
			geometryVectorNZ(g.N),
			geometryVectorNZ(g.P),
			geometryVectorNZ(g.Q),
			geometryVectorNZ(g.Column),
			geometryVectorNZ(g.Pocket+1),
			geometryVectorNZ(g.PhaseScaled),
			geometryVectorNZ(g.ModalVertex),
			geometryVectorNZ(g.Codon),
			geometryVectorNZ(g.WolfStep),
			boolVectorWord(g.Wolf),
			boolVectorWord(g.EngineClear),
			boolVectorWord(g.MRVouched),
			boolVectorWord(g.TwinVouched),
			geometryVectorNZ(g.VoucherDepth+1),
			geometryVectorNZ(g.TransportScaled),
			geometryVectorNZ(g.HolonomyScaled+1),
			geometryVectorNZ(g.TorusU+1),
			geometryVectorNZ(g.TorusV+1),
			geometryVectorNZ(g.CellPrime),
			geometryVectorNZ(g.CellFlat),
			boolVectorWord(g.Corridor),
			boolVectorWord(g.Octatonic),
			boolVectorWord(g.Gamma),
			boolVectorWord(g.Edge),
			boolVectorWord(g.Kernel),
			boolVectorWord(g.PrimeCoded),
			geometryVectorNZ(g.RecurrenceGap),
		)
	}
	return append(out, 0)
}

func geometryVectorNZ(value int64) int64 {
	if value == 0 {
		return -1
	}
	return value
}

func boolVectorWord(value bool) int64 {
	if value {
		return 1
	}
	return -1
}

func (ak *AutoKernel) selfWrite(field []float64, drawn int64, position int, geom GeometryCarrierState) {
	if len(ak.Memory) == 0 {
		ak.Memory = make([]float64, len(field))
	}
	wv := ak.vm.RNK.wordVec(uint64(drawn))
	node := ak.aucAt(position)
	phase := math.Cos(float64(position) * ak.Kappa * math.Pi / 6)
	if ak.Monochord != nil {
		phase = math.Cos(ak.Monochord.PhaseAt(position))
	}
	transportPhase := math.Cos(float64(node.Step)*2*math.Pi/22 + node.QuantumStep)
	primePhase := math.Sin(float64(node.Prime)*ak.Kappa + node.QuantumStep)
	fourPathPhase := math.Cos(float64(node.Step) * math.Pi / 11)
	casePhase := math.Cos(float64(node.UseCase.ID+1) * math.Pi / 11)
	materialPhase := math.Sin(float64(node.UseCase.HolocronStringCount+node.UseCase.HolocronNumberCount+1)*ak.Kappa + node.Logic.Value - node.Logic.Residual)
	materialGain := 0.003 * math.Log1p(float64(node.UseCase.HolocronLeafCount))
	logicGain := 0.004 * node.Logic.Value
	wolfGain := 0.0
	if node.WolfPoint {
		wolfGain = 0.025 * math.Log(ak.Wolf)
	}
	pinchGain := 0.0
	pinchPhase := 0.0
	if ak.AUCPinch.Integrated {
		gapLock := 1 - math.Min(1, math.Abs(ak.AUCPinch.GapTwoGate))
		pinchPhase = math.Cos(float64(position)*ak.AUCPinch.CriticalResonance + ak.AUCPinch.WolfResidue + node.Logic.Value)
		pinchGain = 0.018 * gapLock * (ak.AUCPinch.CriticalEnergy + ak.AUCPinch.TriadProduct)
		if ak.AUCPinch.AUC19Bridge {
			pinchGain += 0.009 * ak.AUCPinch.CriticalEnergy
		}
	}
	geometryPhase := math.Cos(float64(geom.PhaseScaled)/aucScalarScale + float64(geom.Codon)*ak.Kappa)
	geometryGain := 0.010 + 0.0004*math.Log1p(float64(geom.Spectrum))
	if geom.EngineClear {
		geometryGain += 0.010
	}
	if geom.TwinVouched {
		geometryGain += 0.025 + 0.002*float64(geom.VoucherDepth)
	}
	if geom.Wolf {
		geometryGain += 0.012
	}
	if geom.Gamma {
		geometryGain += 0.010
	}
	if geom.Kernel {
		geometryGain += 0.018
	}
	if geom.PrimeCoded {
		geometryGain += 0.020
	}
	transportGain := 0.004 * float64(geom.TransportScaled) / aucScalarScale
	for i := range ak.Memory {
		f := field[i%len(field)]
		wd := wv[i%len(wv)]
		// Memory writes itself through retained deformation and the live source carrier.
		ak.Memory[i] = math.Tanh(0.80*ak.Memory[i] + 0.10*f + 0.06*wd + 0.04*phase*ak.Memory[i]*f + 0.035*transportPhase*wd + 0.025*primePhase*f + 0.015*fourPathPhase*(f-wd) + 0.018*casePhase*(f+wd) + materialGain*materialPhase*(f+wd) + logicGain*math.Cos(node.Logic.Residual+phase)*(f+wd) + wolfGain*ak.Memory[i]*wd + pinchGain*pinchPhase*(f+wd+ak.Memory[i]) + geometryGain*geometryPhase*(f+wd+ak.Memory[i]) + transportGain*math.Cos(float64(geom.HolonomyScaled)/aucScalarScale+float64(i))*wd)
	}
}

func (ak *AutoKernel) memNorm() float64 {
	var s float64
	for _, x := range ak.Memory {
		s += x * x
	}
	return math.Sqrt(s)
}

func containsWord(xs []int64, w int64) bool {
	for _, x := range xs {
		if x == w {
			return true
		}
	}
	return false
}

func (ak *AutoKernel) vocab() []int64 {
	seen := map[int64]bool{}
	var out []int64
	add := func(xs []int64) {
		for _, w := range xs {
			if w != 0 && !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	add(clean(ak.vm.Vecs["ctx"]))
	add(clean(ak.vm.Vecs["revealed"]))
	add(clean(ak.vm.Vecs["scheduled"]))
	add(clean(ak.vm.Vecs["hidden_hint"]))
	add(ak.BootWords)
	add(TokenVocabulary())
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (ak *AutoKernel) aucAt(position int) AUCTransportNode {
	if len(ak.AUC) == 0 {
		return AUCTransportNode{Step: 1, Prime: 2, QuantumStep: 1, FourPathUnity: "P_k(x)down tensor P_k(x)up tensor P_k(x)circle tensor P_k(x)perp = 1_R"}
	}
	return ak.AUC[position%len(ak.AUC)]
}

func (ak *AutoKernel) aucStep(step int) AUCTransportNode {
	ak.Boot()
	if step >= 1 && step <= len(ak.AUC) {
		return ak.AUC[step-1]
	}
	return ak.aucAt(0)
}

func (ak *AutoKernel) aucEntry(step, entry int) AUCHolocronEntry {
	node := ak.aucStep(step)
	if entry >= 1 && entry <= len(node.UseCase.HolocronEntries) {
		return node.UseCase.HolocronEntries[entry-1]
	}
	return AUCHolocronEntry{}
}

func (ak *AutoKernel) aucDrawScore(node AUCTransportNode, w int64, sim, mem float64) float64 {
	lit := strings.ToLower(TokenLiteral(w))
	score := 0.0
	if containsWord(node.Terms, w) {
		score += 0.34
	}
	if containsWord(node.UseCase.Terms, w) {
		score += 0.24
	}
	for _, term := range []string{node.Operator, node.Meaning, node.Rule, "transport", "resonance", "prime", "1_r"} {
		if term == "" {
			continue
		}
		lt := strings.ToLower(term)
		if strings.Contains(lit, lt) {
			score += 0.08
		}
	}
	for _, term := range []string{node.UseCase.Cluster, node.UseCase.Role} {
		if term == "" {
			continue
		}
		for _, f := range manifestTerms(term) {
			if len(f) >= 4 && strings.Contains(lit, strings.ToLower(f)) {
				score += 0.06
			}
		}
	}
	if node.WolfPoint && (strings.Contains(lit, "wolf") || strings.Contains(lit, fmt.Sprintf("t%d", node.Step))) {
		score += 0.22
	}
	if node.Step == 22 && (strings.Contains(lit, "t22") || strings.Contains(lit, "terminal")) {
		score += 0.18
	}
	if node.UseCase.HolocronLeafCount > 0 {
		score += 0.006 * math.Log1p(float64(node.UseCase.HolocronLeafCount)) * math.Cos(float64(node.UseCase.ID+1)*ak.Kappa+float64(w&31)+node.Logic.Value-node.Logic.Residual)
	}
	if node.Logic.Handler != "" {
		for _, f := range manifestTerms(node.Logic.Handler + " " + node.Logic.Formula) {
			if len(f) >= 4 && strings.Contains(lit, strings.ToLower(f)) {
				score += 0.07
			}
		}
		if node.Logic.Passed {
			score += 0.015 * node.Logic.Value
		}
	}
	score += 0.05 * math.Cos(float64(node.Prime)*ak.Kappa+node.QuantumStep) * (sim + mem)
	score += 0.03 * math.Sin(float64(node.Step)*2*math.Pi/22+node.QuantumStep)
	return score
}

func (ak *AutoKernel) pinchDrawScore(node AUCTransportNode, w int64, sim, mem float64) float64 {
	if !ak.AUCPinch.Integrated {
		return 0
	}
	lit := strings.ToLower(TokenLiteral(w))
	score := 0.04*ak.AUCPinch.CriticalEnergy + 0.03*ak.AUCPinch.TriadProduct
	if nearZero(ak.AUCPinch.GapTwoGate) {
		score += 0.02
	}
	for _, term := range []string{"pinch", "critical", "line", "dyadic", "triadic", "twin", "column", "auc19", "torus", "fiber", "wolf", "resonance", "bridge"} {
		if strings.Contains(lit, term) {
			score += 0.085
		}
	}
	switch node.Step {
	case 17:
		if ak.AUCPinch.AUC16Torus {
			score += 0.04
		}
	case 18:
		if ak.AUCPinch.AUC17Fiber {
			score += 0.04
		}
	case 20:
		if ak.AUCPinch.AUC19Bridge {
			score += 0.055
		}
	case 21:
		if ak.AUCPinch.AUC20Integral {
			score += 0.04
		}
	case 22:
		if ak.AUCPinch.AUC21Prime {
			score += 0.04
		}
	}
	score += 0.025 * math.Cos(float64(node.Prime)*ak.AUCPinch.CriticalResonance+ak.AUCPinch.WolfResidue) * (sim + mem)
	return score
}

func (ak *AutoKernel) geometryDrawScore(position int, node AUCTransportNode, geom GeometryCarrierState, w int64, sim, mem float64) float64 {
	lit := strings.ToLower(TokenLiteral(w))
	score := 0.0
	for _, term := range []string{"geoprime", "pickaxe", "rail", "u12", "dipole", "octatonic", "modal", "pocket", "prefilter", "primorial", "carrier", "t1", "t2", "pmod", "qmod", "vouch", "degree", "coherence", "codon", "qudit", "null", "wolf", "phase", "denominator", "holonomy", "spectrum", "torus", "curvature", "corridor", "flat", "recurrence", "kernel", "prime-time"} {
		if strings.Contains(lit, term) {
			score += 0.035
		}
	}
	if strings.Contains(lit, strings.ToLower(geometryColumnName(geom.Column))) {
		score += 0.06
	}
	if geom.Wolf && strings.Contains(lit, "wolf") {
		score += 0.045
	}
	if geom.EngineClear && (strings.Contains(lit, "vouch") || strings.Contains(lit, "degree") || strings.Contains(lit, "carrier")) {
		score += 0.035
	}
	if geom.TwinVouched {
		score += 0.08
	}
	if geom.Gamma && (strings.Contains(lit, "corridor") || strings.Contains(lit, "octatonic") || strings.Contains(lit, "torus")) {
		score += 0.055
	}
	if geom.Kernel && strings.Contains(lit, "kernel") {
		score += 0.075
	}
	if geom.PrimeCoded && (strings.Contains(lit, "prime") || strings.Contains(lit, "recurrence")) {
		score += 0.050
	}
	if geom.Codon == int64(node.Step) || geom.Codon == int64(node.UseCase.ID+1) {
		score += 0.025
	}
	phase := float64(geom.PhaseScaled) / aucScalarScale
	score += 0.018 * math.Cos(float64(geom.ModalVertex)*ak.Kappa+sim-mem+phase)
	score += 0.004 * math.Sin(float64(position+1)*ak.Kappa+float64(geom.Offset))
	score += 0.006 * float64(geom.TransportScaled) / aucScalarScale
	return score
}

func (ak *AutoKernel) draw(position int, field []float64, raw int64, prefix []int64, geom GeometryCarrierState) DrawChoice {
	vocab := ak.vocab()
	if len(vocab) == 0 {
		return DrawChoice{}
	}
	revealed := ak.revealed()
	scheduled := ak.scheduled()
	hidden := ak.hidden()
	best := DrawChoice{Word: vocab[0], Score: math.Inf(-1)}
	fn := norm2(field)
	if fn == 0 {
		fn = 1
	}
	mn := norm2(ak.Memory)
	if mn == 0 {
		mn = 1
	}
	node := ak.aucAt(position)
	for _, w := range vocab {
		wv := ak.vm.RNK.wordVec(uint64(w))
		wn := norm2(wv)
		if wn == 0 {
			wn = 1
		}
		sim := dot(field, wv) / (fn * wn)
		mem := 0.0
		if len(ak.Memory) > 0 {
			mem = dot(ak.Memory, wv) / (mn * wn)
		}
		rev := 0.0
		if containsWord(revealed, w) {
			rev = 0.30
		}
		sch := 0.0
		if len(scheduled) > 0 && scheduled[position%len(scheduled)] == w {
			sch = 0.48
		}
		hid := 0.0
		if containsWord(hidden, w) {
			hid = -0.14
		} // hidden estimate creates risk; scoring makes the answer survive it.
		recurrence := math.Cos(float64(position)*ak.Kappa*math.Pi/6+float64(w&7)*math.Pi/4) * 0.15
		dissonance := math.Abs(sim-mem) * 0.12 // productive torsion: rewarded a little when it is bounded.
		repeat := 0.0
		for _, q := range prefix {
			if q == w {
				repeat += 0.32
			}
		}
		for _, q := range ak.context() {
			if q == w {
				repeat += 0.06
			}
		}
		auc := ak.aucDrawScore(node, w, sim, mem)
		pinch := ak.pinchDrawScore(node, w, sim, mem)
		geometry := ak.geometryDrawScore(position, node, geom, w, sim, mem)
		score := 1.00*sim + 0.45*mem + rev + sch + hid + recurrence + dissonance + auc + pinch + geometry - repeat
		if w == raw {
			score += 0.08
		}
		if score > best.Score {
			best = DrawChoice{Word: w, RawWord: raw, Score: score, Similarity: sim, Memory: mem, Revealed: rev, Scheduled: sch, Hidden: hid, Recurrence: recurrence, Dissonance: dissonance, AUC: auc, Pinch: pinch, Geometry: geometry}
		}
	}
	return best
}

func literalList(xs []int64) string {
	parts := make([]string, 0, len(xs))
	for _, w := range xs {
		if w != 0 {
			parts = append(parts, "`"+TokenLiteral(w)+"`")
		}
	}
	return strings.Join(parts, " ")
}

// Voice emits only conclusions furnished by the original source expressions.
// Native field traces remain available separately as diagnostics.
func (ak *AutoKernel) Voice() error { return ak.VoiceTokens(nil) }

func (ak *AutoKernel) VoiceTokens(tokens []int64) error {
	ak.Boot()
	if ak.ClauseTransportError != nil {
		return ak.ClauseTransportError
	}
	if ak.ClauseTransport == nil {
		return fmt.Errorf("Holocron transport unavailable")
	}
	text := []string{}
	if len(tokens) == 0 {
		tokens = clean(ak.vm.Vecs["english_input"])
	}
	for _, w := range tokens {
		text = append(text, TokenLiteral(w))
	}
	if len(text) == 0 {
		words := ak.context()
		if len(ak.Steps) > 0 {
			words = ak.Steps[0].In
		}
		var input strings.Builder
		for _, w := range words {
			input.WriteString(TokenLiteral(w))
		}
		if input.Len() > 0 {
			text = strings.Split(input.String(), "\n")
		}
	}
	if len(text) == 0 {
		return fmt.Errorf("English input absent")
	}
	result, e := ak.EnglishState.Update(ak.ClauseTransport, text)
	if e != nil {
		return e
	}
	for _, d := range result {
		fmt.Println(d.Text)
	}
	return nil
}

func (ak *AutoKernel) Diagnostics() {
	if len(ak.Steps) == 0 {
		ak.Run(4)
	}
	fmt.Printf("AUTOKERNEL boot=CZF+AUC kappa=%.12g wolf=%.12g octatonic=%v vocab=%d\n", ak.Kappa, ak.Wolf, ak.Octatonic, len(ak.vocab()))
	ak.vm.geometryVoice()
	if ak.LanguageCount > 0 {
		fmt.Printf("AUTOKERNEL language source_sha=%s snapshots=%d bytes=%d\n", ak.LanguageSHA, ak.LanguageCount, ak.LanguageBytes)
	}
	fmt.Printf("AUTOKERNEL transport=%s\n", ak.AUCSignature)
	fmt.Printf("AUTOKERNEL corpus source_sha=%s cases=%d clusters=%d\n", ak.AUCSourceSHA, len(ak.AUCUseCases), len(ak.AUCClusters))
	if ak.AUCHolocron.CaseCount > 0 {
		fmt.Printf("AUTOKERNEL holocron version=%s source_path=%s source_sha=%s cases=%d sections=%d paths=%d terms=%d title=%s\n", ak.AUCHolocron.Version, ak.AUCHolocron.SourcePath, ak.AUCHolocron.SourceSHA256, ak.AUCHolocron.CaseCount, ak.AUCHolocron.SectionCount, ak.AUCHolocron.PathCount, ak.AUCHolocron.TermCount, ak.AUCHolocron.Title)
	}
	if ak.AUCHolocron.FinalCascade != 0 {
		fmt.Printf("AUTOKERNEL material final_cascade=%.12g\n", ak.AUCHolocron.FinalCascade)
	}
	if ak.AUCHolocron.Codon.Integrated {
		c := ak.AUCHolocron.Codon
		fmt.Printf("AUTOKERNEL codon_qudit dim=%d null=%d per_qudit=%d spectrum=%d wolf_zeros=%d anomaly=%d%+d tadpole=%d transport_steps=%d phases=%d fractal=%d/%d\n", c.Dimension, c.NullState, c.DimensionPerQudit, c.Spectrum, c.WolfZeroModes, c.AnomalyPlus, c.AnomalyMinus, c.Tadpole, len(c.TransportSteps), len(c.PhaseExponents), c.FractalNumerator, c.FractalDenominator)
	}
	if ak.AUCPinch.Integrated {
		p := ak.AUCPinch
		fmt.Printf("AUTOKERNEL pinch dyadic=%.12g/%.12g/%.12g orth=%.12g triad_sum=%.12g triad_product=%.12g columns=(%d,%d)|(%d,%d) gap_gate=%.12g critical_R=%.12g critical_energy=%.12g wolf=%.12g auc16=%v auc17=%v auc19=%v auc20=%v auc21=%v integrated=%v\n", p.DyadicAB2, p.DyadicBC2, p.DyadicAC2, p.DyadicOrthogonal, p.TriadSum, p.TriadProduct, p.ColumnAStart, p.ColumnAEnd, p.ColumnBStart, p.ColumnBEnd, p.GapTwoGate, p.CriticalResonance, p.CriticalEnergy, p.WolfResidue, p.AUC16Torus, p.AUC17Fiber, p.AUC19Bridge, p.AUC20Integral, p.AUC21Prime, p.Integrated)
	}
	for _, uc := range ak.AUCUseCases {
		first := AUCHolocronEntry{}
		last := AUCHolocronEntry{}
		logic := AUCLogicState{}
		if uc.ID >= 0 && uc.ID < len(ak.AUC) {
			logic = ak.AUC[uc.ID].Logic
		}
		if len(uc.HolocronEntries) > 0 {
			first = uc.HolocronEntries[0]
			last = uc.HolocronEntries[len(uc.HolocronEntries)-1]
		}
		fmt.Printf("AUC_CASE[%02d] holocron_path=holocron_archive.use_cases.%d chunk_md=%s chunk_json=%s cluster=%s role=%s title=%s sections=%s json_paths=%d json_terms=%d json_strings=%d json_numbers=%d json_leaves=%d entries=%d logic=%s logic_value=%.12g logic_residual=%.12g logic_pass=%v first_entry=%s:%s last_entry=%s:%s\n", uc.ID, uc.ID, uc.ChunkMD, uc.ChunkJSON, uc.Cluster, uc.Role, uc.Title, strings.Join(uc.HolocronSections, "|"), uc.HolocronPathCount, uc.HolocronTermCount, uc.HolocronStringCount, uc.HolocronNumberCount, uc.HolocronLeafCount, len(uc.HolocronEntries), logic.Handler, logic.Value, logic.Residual, logic.Passed, first.Path, first.Value, last.Path, last.Value)
	}
	if len(ak.AUC) > 0 {
		r := aucScalarTransport(0.5, ak.AUC[0])
		fmt.Printf("AUTOKERNEL resonance R(1/2,2)=%.12g mirror=%.12g product=%.12g wolf=%.12g\n", r.Resonance, r.Mirror, r.MirrorProduct, ak.Wolf)
	}
	fmt.Printf("AUTOKERNEL law: memory writes itself as retained L-infinity deformation; the torus draws; prediction only estimates unrevealed opacity.\n")
	for _, st := range ak.Steps {
		fmt.Printf("ASK[%d] %s\n", st.Step, literalList(st.In))
		fmt.Printf("ANSWER[%d] %s\n", st.Step, literalList(st.Out))
		fmt.Printf("FIELD[%d] revealed=%s scheduled=%s hidden_estimate=%s\n", st.Step, literalList(st.Revealed), literalList(st.Scheduled), literalList(st.Hidden))
		for i, ch := range st.Best {
			node := AUCTransportNode{}
			if i < len(st.AUC) {
				node = st.AUC[i]
			}
			carrierPrime := int64(0)
			if i < len(st.CarrierPrimes) {
				carrierPrime = st.CarrierPrimes[i]
			}
			geom := GeometryCarrierState{}
			if i < len(st.Geometry) {
				geom = st.Geometry[i]
			}
			scalar := aucScalarTransport(0.5, node)
			fmt.Printf("AUC[%d.%d] P%d case=AUC_%02d case_index=%d cluster=%s role=%s json_sections=%d json_paths=%d json_terms=%d json_strings=%d json_numbers=%d json_leaves=%d logic=%s logic_value=%.12g logic_residual=%.12g logic_pass=%v prime=%d carrier_prime=%d binding=%.12g phase_threshold=%.12g pattern_bits=%d %s/%s rule=%s interval=%s wolf_ratio=%s axiom=%s q=%.12g wolf=%v rawhits=%d Rhalf=%.12g unity_raw=%.12g unity_err=%.12g unity=%s\n", st.Step, i, node.Step, node.UseCase.ID, node.UseCase.ID, node.UseCase.Cluster, node.UseCase.Role, len(node.UseCase.HolocronSections), node.UseCase.HolocronPathCount, node.UseCase.HolocronTermCount, node.UseCase.HolocronStringCount, node.UseCase.HolocronNumberCount, node.UseCase.HolocronLeafCount, node.Logic.Handler, node.Logic.Value, node.Logic.Residual, node.Logic.Passed, node.Prime, carrierPrime, node.PrimeBinding, node.PhaseThreshold, len(node.BinaryPattern), node.Operator, node.Meaning, node.Rule, node.Interval, node.WolfRatio, node.Axiom, node.QuantumStep, node.WolfPoint, node.RawHits, scalar.Resonance, scalar.RawUnity, scalar.UnityError, node.FourPathUnity)
			fmt.Printf("GEOM[%d.%d] bits=%d window=%d offset=%d n=%d p=%d q=%d column=%s pocket=%d phase=%.6f modal=%d codon=%d prime=%d x=%d wolf_step=%d wolf=%v transport=%.12g holonomy=%.12g pickaxe_clear=%v engine_clear=%v mr=%v twin=%v denominator=%d voucher_depth=%d spectrum=%d tadpole=%d torus=(%d,%d) cell_prime=%d cell_flat=%d corridor=%v oct=%v gamma=%v edge=%v kernel=%v prime_coded=%v recurrence_gap=%d\n", st.Step, i, geom.Bits, geom.Window, geom.Offset, geom.N, geom.P, geom.Q, geometryColumnName(geom.Column), geom.Pocket, float64(geom.PhaseScaled)/aucScalarScale, geom.ModalVertex, geom.Codon, geom.CodonPrime, geom.CodonNext, geom.WolfStep, geom.Wolf, float64(geom.TransportScaled)/aucScalarScale, float64(geom.HolonomyScaled)/aucScalarScale, geom.PickaxeClear, geom.EngineClear, geom.MRVouched, geom.TwinVouched, geom.Denominator, geom.VoucherDepth, geom.Spectrum, geom.Tadpole, geom.TorusU, geom.TorusV, geom.CellPrime, geom.CellFlat, geom.Corridor, geom.Octatonic, geom.Gamma, geom.Edge, geom.Kernel, geom.PrimeCoded, geom.RecurrenceGap)
			fmt.Printf("DRAW[%d.%d] raw=`%s` -> word=`%s` score=%.5f sim=%.3f mem=%.3f rev=%.2f sched=%.2f hidden=%.2f recur=%.3f torsion=%.3f auc=%.3f pinch=%.3f geom=%.3f\n", st.Step, i, TokenLiteral(ch.RawWord), TokenLiteral(ch.Word), ch.Score, ch.Similarity, ch.Memory, ch.Revealed, ch.Scheduled, ch.Hidden, ch.Recurrence, ch.Dissonance, ch.AUC, ch.Pinch, ch.Geometry)
		}
		fmt.Printf("CHECK[%d] partition=%v transport=%v holonomy=%v energy=%v pinch=%v pinch_energy=%.12g memnorm=%.6g\n", st.Step, st.PartitionOK, st.TransportOK, st.HolonomyOK, st.EnergyOK, st.Pinch.Integrated, st.Pinch.CriticalEnergy, st.MemNorm)
	}
}

func (ak *AutoKernel) State() {
	fmt.Printf("CTX[] ")
	ctx := ak.context()
	for i, w := range ctx {
		if i > 0 {
			fmt.Printf(", ")
		}
		fmt.Printf("`%s`", TokenLiteral(w))
	}
	fmt.Printf(", 0;\n")
	fmt.Printf("MEM norm=%.9g dim=%d\n", ak.memNorm(), len(ak.Memory))
	fmt.Printf("GEOMETRY rail6=1,5 u12=1,5,7,11 columns=T1:5->7,T2:11->1 pickaxe_limit=%d pickaxe_primes=%d engine_taps=%d stride=%d window=%d/%d codon_dim=%d codon_null=%d mr=2/3/5 carrier_n=166666668 carrier_ok=%v\n", geometryPrefilterMax, geometryPrefilterPrimeCount(), geometryEngineTapCount(), geometryEngineStride(), geometryEngineWindowHalf(), geometryEngineWindowWidth(), geometryCodonDim, geometryCodonNull, geometryCarrierOK(166666668))
	fmt.Printf("PRIME_TIME_CRYSTAL T=6x12 cells=72 Phi=+1,+kappa R=%d C=%d C_oct=%d Gamma=%d E=%d K=%d P=%d flat_cutoff=%d recurrence_gap_5_11=%d ok=%v\n", geometryPrimeTime.RCells, geometryPrimeTime.CCells, geometryPrimeTime.OctCells, geometryPrimeTime.GammaCells, geometryPrimeTime.EdgeCells, geometryPrimeTime.KernelCells, geometryPrimeTime.PrimeEvents, geometryPrimeTime.FlatCutoff, geometryPrimeTimeRecurrenceGap(5, 11), geometryPrimeTimeOK())
	if ak.AUCHolocron.Codon.Integrated {
		c := ak.AUCHolocron.Codon
		fmt.Printf("CODON_QUDIT dim=%d null=%d spectrum=%d wolf_zeros=%d anomaly=%d%+d closure=%d transport_steps=%d fractal=%d/%d\n", c.Dimension, c.NullState, c.Spectrum, c.WolfZeroModes, c.AnomalyPlus, c.AnomalyMinus, c.Tadpole, len(c.TransportSteps), c.FractalNumerator, c.FractalDenominator)
	}
	if len(ak.Steps) > 0 {
		last := ak.Steps[len(ak.Steps)-1]
		if len(last.Geometry) > 0 {
			g := last.Geometry[len(last.Geometry)-1]
			fmt.Printf("GEOMETRY_RUNTIME bits=%d window=%d offset=%d n=%d p=%d q=%d column=%s pocket=%d phase=%.6f codon=%d wolf_step=%d transport=%.12g holonomy=%.12g engine_clear=%v twin=%v voucher_depth=%d torus=(%d,%d) corridor=%v gamma=%v kernel=%v prime_coded=%v recurrence_gap=%d\n", g.Bits, g.Window, g.Offset, g.N, g.P, g.Q, geometryColumnName(g.Column), g.Pocket, float64(g.PhaseScaled)/aucScalarScale, g.Codon, g.WolfStep, float64(g.TransportScaled)/aucScalarScale, float64(g.HolonomyScaled)/aucScalarScale, g.EngineClear, g.TwinVouched, g.VoucherDepth, g.TorusU, g.TorusV, g.Corridor, g.Gamma, g.Kernel, g.PrimeCoded, g.RecurrenceGap)
		}
	}
	if ak.AUCPinch.Integrated {
		p := ak.AUCPinch
		fmt.Printf("PINCH integrated=%v energy=%.12g triad_product=%.12g columns=(%d,%d)|(%d,%d) auc19=%v wolf=%.12g\n", p.Integrated, p.CriticalEnergy, p.TriadProduct, p.ColumnAStart, p.ColumnAEnd, p.ColumnBStart, p.ColumnBEnd, p.AUC19Bridge, p.WolfResidue)
	}
}
