package bpp

import (
	"fmt"
	"math"
	"math/big"
	"sort"
)

const (
	geometryUnitDefect    int64 = 1
	geometryTorsionMod    int64 = 6
	geometryPhaseMod      int64 = 12
	geometryPocketMod     int64 = 72
	geometryWolfExcess    int64 = 7153
	geometryPrefilterMax  int64 = 72271
	geometryWolfZero      int64 = 0
	geometryWolfOpposite  int64 = 6
	geometryColumnT1      int64 = 1
	geometryColumnT2      int64 = 2
	geometryMaxDirectN    int64 = 1537228672809129301
	geometryCodonDim      int64 = 64
	geometryCodonNull     int64 = 65
	geometryCodonSpectrum int64 = 70
	geometryWolfZeroModes int64 = 6
	geometryAnomalyPlus   int64 = 9
	geometryAnomalyMinus  int64 = -9
	geometryTadpole       int64 = 0
	geometryTorusRows     int64 = 6
	geometryTorusCols     int64 = 12
	geometryTorusCells    int64 = 72
	geometryFlatThreshold int64 = 2
	geometryRecurrenceCap int64 = 4096
)

var (
	geometryRail6           = []int64{1, 5}
	geometryUnits12         = []int64{1, 5, 7, 11}
	geometryDipoles         = []int64{5, 7, 11, 1}
	geometryOctatonic       = []int64{11, 1, 2, 4, 5, 7, 8, 10}
	geometryModalOrder      = []int64{11, 1, 5, 7}
	geometryModalSteps      = []int64{2, 4, 2, 4}
	geometryWolfLock        = []int64{geometryWolfOpposite}
	geometryOctatonicO0     = []int64{0, 1, 3, 4, 6, 7, 9, 10}
	geometryOctatonicShifts = []int64{0, 2, 4}
	geometryPocketShape     = []int64{geometryTorsionMod, geometryPhaseMod, geometryPocketMod}
	geometryMRBases         = []int64{2, 3, 5}
	geometryEnginePrimes    = []int64{
		5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79,
		83, 89, 97, 101, 103, 107, 109, 113, 127, 131, 137, 139, 149, 151, 157, 163,
		167, 173, 179, 181, 191, 193, 197, 199, 211, 223, 227, 229, 233, 239, 241, 251,
		257, 263, 269, 271, 277, 281, 283, 293, 307, 311, 313, 317, 331, 337, 347, 349,
		353, 359, 367, 373, 379, 383, 389, 397, 401, 409, 419, 421, 431, 433, 439, 443,
		449, 457, 461, 463, 467, 479, 487, 491, 499, 503, 509, 521, 523, 541, 547, 557,
		563, 569, 571, 577, 587, 593, 599, 601, 607, 613, 617, 619, 631, 641, 643, 647,
		653, 659, 661, 673, 677, 683, 691, 701, 709, 719, 727, 733, 739, 743, 751, 757,
		761, 769, 773, 787, 797, 809, 811, 821, 823, 827, 829, 839, 853, 857, 859, 863,
		877, 881, 883, 887, 907, 911, 919, 929, 937, 941, 947, 953, 967, 971, 977, 983,
		991, 997, 1009, 1013, 1019, 1021, 1031, 1033, 1039, 1049, 1051, 1061, 1063,
		1069, 1087, 1091, 1093, 1097, 1103, 1109, 1117, 1123, 1129, 1151, 1153, 1163,
		1171, 1181, 1187, 1193, 1201, 1213, 1217, 1223, 1229, 1231, 1237, 1249, 1259,
		1277, 1279, 1283, 1289, 1291, 1297, 1301, 1303, 1307, 1319, 1321, 1327, 1361,
		1367, 1373, 1381, 1399, 1409, 1423, 1427, 1429, 1433, 1439, 1447, 1451, 1453,
		1459, 1471, 1481, 1483, 1487, 1489, 1493, 1499, 1511, 1523, 1531, 1543, 1549,
		1553, 1559, 1567, 1571, 1579, 1583, 1597, 1601, 1777, 1801, 1933, 2011, 2137,
		2203, 2311, 2333, 2477, 2549, 2633, 2677, 2777, 2833, 2999, 3307, 4001, 4003,
		5099, 5101, 6449, 6451, 7331, 7333, 8627, 8629, 9011, 9013, 9601, 11069, 11071,
		12071, 13001, 13003, 14011, 15137, 16363, 17681, 18041, 18043, 18047, 18049, 19001,
		20021, 32771, 40037, 65537, 65539, 72221, 72223, 72227, 72229, 72251, 72253, 72269, 72271,
	}
	geometryCodonPrimes         = []int64{2, 3, 5, 7}
	geometryCodonWolf           = []int64{8, 12, 15, 19, 21, 22}
	geometryCodonTransportSteps = []float64{
		0.12255624891826586,
		0.983118636731521,
		0.8401968144187392,
		1.2240917092519585,
		0.7071067811865476,
		1.4142135623730951,
		0.6180339887498948,
		1.618033988749895,
		0.5411961001461969,
		1.8477590650225735,
		0.4472135954999579,
		2.23606797749979,
		0.3535533905932738,
		2.8284271247461903,
		0.276393202250021,
		3.618033988749895,
		0.223606797749979,
		4.47213595499958,
		0.1816356037459377,
		5.50753645901296,
		0.1472622089662989,
		6.790123456790123,
	}
	geometryCodonPhaseExponents = []float64{0, 0.6985414350420659, 1, 1.4716441876060632}
	geometrySmallPrimes         = geometryBuildPrefilterPrimes(geometryPrefilterMax)
	geometryPrimeTime           = geometryBuildPrimeTime()
)

type geometryPrimeTimeTable struct {
	CellPrime   [6][12]int64
	CellFlat    [6][12]int64
	CellTwin    [6][12]int64
	Corridor    [6][12]bool
	Octatonic   [6][12]bool
	Gamma       [6][12]bool
	Edge        [6][12]bool
	Kernel      [6][12]bool
	PrimeCoded  [6][12]bool
	FlatCutoff  int64
	RCells      int64
	CCells      int64
	OctCells    int64
	GammaCells  int64
	EdgeCells   int64
	KernelCells int64
	PrimeEvents int64
}

type GeometryCarrierState struct {
	Position        int64
	Slot            int64
	Bits            int64
	Window          int64
	Offset          int64
	N               int64
	P               int64
	Q               int64
	Column          int64
	Pocket          int64
	PhaseScaled     int64
	ModalVertex     int64
	ModalStep       int64
	Codon           int64
	CodonPrime      int64
	CodonNext       int64
	WolfStep        int64
	Wolf            bool
	PickaxeClear    bool
	EngineClear     bool
	MRVouched       bool
	TwinVouched     bool
	Denominator     int64
	VoucherDepth    int64
	TransportScaled int64
	HolonomyScaled  int64
	Spectrum        int64
	Tadpole         int64
	TorusU          int64
	TorusV          int64
	CellPrime       int64
	CellFlat        int64
	Corridor        bool
	Octatonic       bool
	Gamma           bool
	Edge            bool
	Kernel          bool
	PrimeCoded      bool
	RecurrenceGap   int64
}

func geometryAppendZero(xs []int64) []int64 {
	out := append([]int64(nil), xs...)
	return append(out, 0)
}

func geometryAppendResidues(xs []int64) []int64 {
	out := make([]int64, 0, len(xs)+1)
	for _, x := range xs {
		out = append(out, x+1)
	}
	return append(out, 0)
}

func installGeometryVectors(v *VM) {
	v.Vecs["geo_rail6"] = geometryAppendZero(geometryRail6)
	v.Vecs["geo_u12"] = geometryAppendZero(geometryUnits12)
	v.Vecs["geo_dipole"] = geometryAppendZero(geometryDipoles)
	v.Vecs["geo_oct"] = geometryAppendZero(geometryOctatonic)
	v.Vecs["ptc_torus"] = geometryAppendZero([]int64{geometryTorusRows, geometryTorusCols, geometryTorusCells})
	v.Vecs["ptc_measure"] = geometryAppendZero([]int64{geometryPrimeTime.RCells, geometryPrimeTime.CCells, geometryPrimeTime.OctCells, geometryPrimeTime.GammaCells, geometryPrimeTime.EdgeCells, geometryPrimeTime.KernelCells, geometryPrimeTime.PrimeEvents})
	v.Vecs["ptc_o0"] = geometryAppendResidues(geometryOctatonicO0)
	v.Vecs["ptc_shift"] = geometryAppendResidues(geometryOctatonicShifts)
	v.Vecs["geo_modal"] = geometryAppendZero(geometryModalOrder)
	v.Vecs["geo_modal_step"] = geometryAppendZero(geometryModalSteps)
	v.Vecs["geo_wolf"] = geometryAppendZero(geometryWolfLock)
	v.Vecs["geo_pocket"] = geometryAppendZero(geometryPocketShape)
	v.Vecs["geo_mr_bases"] = geometryAppendZero(geometryMRBases)
	v.Vecs["geo_engine_sp"] = geometryAppendZero(geometryEnginePrimes)
	v.Vecs["codon_prime"] = geometryAppendZero(geometryCodonPrimes)
	v.Vecs["codon_wolf"] = geometryAppendZero(geometryCodonWolf)
	v.Vecs["codon_spectrum"] = geometryAppendZero([]int64{geometryCodonDim, geometryCodonNull, geometryCodonSpectrum, geometryWolfZeroModes, geometryAnomalyPlus, geometryAnomalyMinus, 16, 9})
	transport := make([]int64, 0, len(geometryCodonTransportSteps))
	for _, step := range geometryCodonTransportSteps {
		transport = append(transport, scaledAUCFloat(step))
	}
	v.Vecs["codon_transport"] = geometryAppendZero(transport)
	phases := make([]int64, 0, len(geometryCodonPhaseExponents))
	for _, phase := range geometryCodonPhaseExponents {
		value := scaledAUCFloat(phase)
		if value == 0 {
			value = codonZeroPhaseWord
		}
		phases = append(phases, value)
	}
	v.Vecs["codon_phase"] = geometryAppendZero(phases)
}

func geometryMod(value, modulus int64) int64 {
	residue := value % modulus
	if residue < 0 {
		return residue + modulus
	}
	return residue
}

func geometryAt(xs []int64, index int64) int64 {
	if len(xs) == 0 {
		return 0
	}
	return xs[geometryMod(index, int64(len(xs)))]
}

func geometryColumn(pMod, qMod int64) int64 {
	p := geometryMod(pMod, geometryPhaseMod)
	q := geometryMod(qMod, geometryPhaseMod)
	if p == 5 && q == 7 {
		return geometryColumnT1
	}
	if p == 11 && q == 1 {
		return geometryColumnT2
	}
	return 0
}

func geometryColumnForP(p int64) int64 {
	switch geometryMod(p, geometryPhaseMod) {
	case 5:
		return geometryColumnT1
	case 11:
		return geometryColumnT2
	default:
		return 0
	}
}

func geometryColumnName(column int64) string {
	switch column {
	case geometryColumnT1:
		return "T1"
	case geometryColumnT2:
		return "T2"
	default:
		return "T0"
	}
}

func geometryColumnStart(column int64) int64 {
	switch column {
	case geometryColumnT1:
		return 5
	case geometryColumnT2:
		return 11
	default:
		return 0
	}
}

func geometryColumnEnd(column int64) int64 {
	switch column {
	case geometryColumnT1:
		return 7
	case geometryColumnT2:
		return 1
	default:
		return 0
	}
}

func geometryPairQ(p int64) int64 {
	return p + 2
}

func geometryMetricOK(column, pMod, qMod int64) bool {
	return column != 0 && geometryColumn(pMod, qMod) == column
}

func geometryPairOK(p, q int64) bool {
	return q-p == 2 && geometryMetricOK(geometryColumnForP(p), p, q)
}

func geometryDirectP(n int64) int64 {
	if n <= 0 || n > geometryMaxDirectN {
		return 0
	}
	return geometryTorsionMod*n - 1
}

func geometryDirectQ(n int64) int64 {
	p := geometryDirectP(n)
	if p == 0 {
		return 0
	}
	return geometryPairQ(p)
}

func geometryDirectColumn(n int64) int64 {
	return geometryColumnForP(geometryDirectP(n))
}

func geometryDirectPocket(n int64) int64 {
	return geometryPocket(geometryDirectP(n))
}

func geometryDirectOK(n int64) bool {
	p := geometryDirectP(n)
	return p > 0 && geometryPairOK(p, geometryDirectQ(n))
}

func geometryKappa() float64 {
	return geometryPhaseModFloat()*math.Log2(3) - 19
}

func geometryPhaseModFloat() float64 {
	return float64(geometryPhaseMod)
}

func geometryEngineStride() int64 {
	return int64(math.Floor(float64(geometryTorsionMod) / geometryKappa()))
}

func geometryEngineWindowHalf() int64 {
	return int64(math.Floor(0.5 / geometryKappa()))
}

func geometryEngineWindowWidth() int64 {
	return 2 * geometryEngineWindowHalf()
}

func geometryEngineGapSteps() int64 {
	return geometryEngineStride() - geometryEngineWindowWidth()
}

func geometryEngineTapCount() int64 {
	return int64(len(geometryEnginePrimes))
}

func geometryEnginePrimeAt(index int64) int64 {
	return geometryAt(geometryEnginePrimes, index)
}

func geometryEngineBaseN(bits int64) int64 {
	if bits < 2 || bits > 62 {
		return 0
	}
	lower := int64(1) << (bits - 1)
	return (lower + 1 + geometryTorsionMod - 1) / geometryTorsionMod
}

func geometryEngineNForWindow(bits, window, offset int64) int64 {
	base := geometryEngineBaseN(bits)
	if base == 0 {
		return 0
	}
	if window < 0 {
		window = 0
	}
	width := geometryEngineWindowWidth()
	if offset < 0 {
		offset = 0
	}
	if offset >= width {
		offset = width - 1
	}
	return base + window*geometryEngineStride() + offset
}

func geometryEnginePForN(n int64) int64 {
	return geometryDirectP(n)
}

func geometryEngineQForN(n int64) int64 {
	return geometryDirectQ(n)
}

func geometryEngineColumnForN(n int64) int64 {
	return geometryDirectColumn(n)
}

func geometryPocket(value int64) int64 {
	return geometryMod(value, geometryPocketMod)
}

func geometryPocketForKColumn(k, column int64) int64 {
	start := geometryColumnStart(column)
	if start == 0 {
		return 0
	}
	return geometryPocket(geometryMod(k, geometryTorsionMod)*geometryPhaseMod + start)
}

func geometryModalVertex(index int64) int64 {
	return geometryAt(geometryModalOrder, index)
}

func geometryModalStep(index int64) int64 {
	return geometryAt(geometryModalSteps, index)
}

func geometryWolfLockValue(index int64) int64 {
	if geometryMod(index, 2) == 0 {
		return geometryWolfZero
	}
	return geometryWolfOpposite
}

func geometryWolfLocked(value int64) bool {
	residue := geometryMod(value, geometryPhaseMod)
	return residue == geometryWolfZero || residue == geometryWolfOpposite
}

func geometryBuildPrefilterPrimes(limit int64) []int64 {
	composite := make([]bool, limit+1)
	primes := []int64{}
	for n := int64(2); n <= limit; n++ {
		if composite[n] {
			continue
		}
		if n >= 5 {
			primes = append(primes, n)
		}
		if n*n <= limit {
			for m := n * n; m <= limit; m += n {
				composite[m] = true
			}
		}
	}
	return primes
}

func geometryBuildPrimeTime() geometryPrimeTimeTable {
	var table geometryPrimeTimeTable
	primes := make([]int64, 0, len(geometrySmallPrimes)+2)
	primes = append(primes, 2, 3)
	primes = append(primes, geometrySmallPrimes...)
	primeSet := map[int64]bool{}
	for _, p := range primes {
		primeSet[p] = true
		if p >= 5 {
			u, v := geometryPrimeTimeCell(p)
			table.CellPrime[u][v]++
		}
	}
	for i := 1; i+1 < len(primes); i++ {
		p := primes[i]
		if p < 5 {
			continue
		}
		left := primes[i] - primes[i-1]
		right := primes[i+1] - primes[i]
		d2 := right - left
		if d2 < 0 {
			d2 = -d2
		}
		if d2 <= geometryFlatThreshold {
			u, v := geometryPrimeTimeCell(p)
			table.CellFlat[u][v]++
		}
	}
	flatCounts := []int64{}
	for _, u := range geometryRail6 {
		for _, v := range geometryUnits12 {
			count := table.CellFlat[u][v]
			if count > 0 {
				flatCounts = append(flatCounts, count)
			}
		}
	}
	sort.Slice(flatCounts, func(i, j int) bool { return flatCounts[i] < flatCounts[j] })
	table.FlatCutoff = 1
	if len(flatCounts) > 0 {
		table.FlatCutoff = flatCounts[(3*len(flatCounts))/4]
	}
	for u := int64(0); u < geometryTorusRows; u++ {
		for v := int64(0); v < geometryTorusCols; v++ {
			rail := geometryPrimeTimeRail(u, v)
			oct := geometryPrimeTimeOctatonicCell(u, v)
			table.Octatonic[u][v] = oct
			if rail {
				table.RCells++
			}
			if oct {
				table.OctCells++
			}
			if rail && table.CellFlat[u][v] >= table.FlatCutoff {
				table.Corridor[u][v] = true
				table.CCells++
			}
			if table.Corridor[u][v] && oct {
				table.Gamma[u][v] = true
				table.GammaCells++
			}
		}
	}
	for u := int64(0); u < geometryTorusRows; u++ {
		for v := int64(0); v < geometryTorusCols; v++ {
			if table.Gamma[u][v] && geometryPrimeTimeEdgeStart(u, v) {
				qu := geometryMod(u+2, geometryTorusRows)
				qv := geometryMod(v+2, geometryTorusCols)
				if geometryPrimeTimeRail(qu, qv) {
					table.Edge[u][v] = true
					table.Kernel[u][v] = true
					table.EdgeCells++
					table.KernelCells++
				}
			}
		}
	}
	for _, p := range geometrySmallPrimes {
		u, v := geometryPrimeTimeCell(p)
		if table.Kernel[u][v] && primeSet[p+2] {
			table.CellTwin[u][v]++
			table.PrimeCoded[u][v] = true
			table.PrimeEvents++
		}
	}
	return table
}

func geometryPrimeTimeCell(value int64) (int64, int64) {
	return geometryMod(value, geometryTorusRows), geometryMod(value, geometryTorusCols)
}

func geometryPrimeTimeRail(u, v int64) bool {
	ru := geometryMod(u, geometryTorusRows)
	rv := geometryMod(v, geometryTorusCols)
	return (ru == 1 || ru == 5) && (rv == 1 || rv == 5 || rv == 7 || rv == 11)
}

func geometryPrimeTimeEdgeStart(u, v int64) bool {
	return geometryMod(u, geometryTorusRows) == 5 && (geometryMod(v, geometryTorusCols) == 5 || geometryMod(v, geometryTorusCols) == 11)
}

func geometryPrimeTimeOctatonicCell(u, v int64) bool {
	shear := int64(math.Round(geometryKappa() * float64(geometryMod(u, geometryTorusRows))))
	target := geometryMod(v-shear, geometryTorusCols)
	for _, shift := range geometryOctatonicShifts {
		for _, base := range geometryOctatonicO0 {
			if geometryMod(base+shift, geometryTorusCols) == target {
				return true
			}
		}
	}
	return false
}

func geometryPrimeTimeCellPrime(u, v int64) int64 {
	return geometryPrimeTime.CellPrime[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeCellFlat(u, v int64) int64 {
	return geometryPrimeTime.CellFlat[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeCellTwin(u, v int64) int64 {
	return geometryPrimeTime.CellTwin[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeCorridor(u, v int64) bool {
	return geometryPrimeTime.Corridor[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeOctatonic(u, v int64) bool {
	return geometryPrimeTime.Octatonic[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeGamma(u, v int64) bool {
	return geometryPrimeTime.Gamma[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeEdge(u, v int64) bool {
	return geometryPrimeTime.Edge[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeKernel(u, v int64) bool {
	return geometryPrimeTime.Kernel[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimePrimeCoded(u, v int64) bool {
	return geometryPrimeTime.PrimeCoded[geometryMod(u, geometryTorusRows)][geometryMod(v, geometryTorusCols)]
}

func geometryPrimeTimeFlowU(u, step int64) int64 {
	return geometryMod(u+step, geometryTorusRows)
}

func geometryPrimeTimeFlowVScaled(v, step int64) int64 {
	phase := math.Mod(float64(geometryMod(v, geometryTorusCols))+float64(step)*geometryKappa(), float64(geometryTorusCols))
	if phase < 0 {
		phase += float64(geometryTorusCols)
	}
	return scaledAUCFloat(phase)
}

func geometryPrimeTimeFlowVCell(v, step int64) int64 {
	return geometryMod(int64(math.Floor(float64(geometryPrimeTimeFlowVScaled(v, step))/aucScalarScale)), geometryTorusCols)
}

func geometryPrimeTimeRecurrenceGap(u, v int64) int64 {
	startU := geometryMod(u, geometryTorusRows)
	startV := geometryMod(v, geometryTorusCols)
	for step := int64(1); step <= geometryRecurrenceCap; step++ {
		nextU := geometryPrimeTimeFlowU(startU, step)
		nextV := geometryPrimeTimeFlowVCell(startV, step)
		if geometryPrimeTimeKernel(nextU, nextV) {
			return step
		}
	}
	return 0
}

func geometryPrimeTimeOK() bool {
	return geometryPrimeTime.RCells == 8 &&
		geometryPrimeTime.CCells > 0 &&
		geometryPrimeTime.GammaCells > 0 &&
		geometryPrimeTime.EdgeCells > 0 &&
		geometryPrimeTime.KernelCells > 0 &&
		geometryPrimeTime.PrimeEvents > 0 &&
		geometryPrimeTimeKernel(5, 11) &&
		geometryPrimeTimePrimeCoded(5, 11) &&
		geometryPrimeTimeRecurrenceGap(5, 11) > 0
}

func geometryPrefilterPrimeCount() int64 {
	return int64(len(geometrySmallPrimes))
}

func geometryPrefilterPBlocker(p int64) int64 {
	if p < 0 {
		p = -p
	}
	for _, sp := range geometrySmallPrimes {
		if p%sp == 0 {
			return sp
		}
	}
	return 0
}

func geometryPrefilterQBlocker(p int64) int64 {
	q := geometryPairQ(p)
	if q < 0 {
		q = -q
	}
	for _, sp := range geometrySmallPrimes {
		if q%sp == 0 {
			return sp
		}
	}
	return 0
}

func geometryPrefilterClear(p int64) bool {
	return geometryPrefilterPBlocker(p) == 0 && geometryPrefilterQBlocker(p) == 0
}

func geometryEnginePrefilterPBlocker(p int64) int64 {
	if p < 0 {
		p = -p
	}
	for _, sp := range geometryEnginePrimes {
		if p%sp == 0 {
			return sp
		}
	}
	return 0
}

func geometryEnginePrefilterQBlocker(p int64) int64 {
	q := geometryPairQ(p)
	if q < 0 {
		q = -q
	}
	for _, sp := range geometryEnginePrimes {
		if q%sp == 0 {
			return sp
		}
	}
	return 0
}

func geometryEnginePrefilterClear(p int64) bool {
	return geometryEnginePrefilterPBlocker(p) == 0 && geometryEnginePrefilterQBlocker(p) == 0
}

func geometryMillerRabinBaseOK(n, base int64) bool {
	if n == 2 || n == 3 {
		return true
	}
	if n < 2 || n%2 == 0 {
		return false
	}
	if base >= n {
		return true
	}
	d := n - 1
	r := int64(0)
	for d%2 == 0 {
		d /= 2
		r++
	}
	mod := big.NewInt(n)
	x := new(big.Int).Exp(big.NewInt(base), big.NewInt(d), mod)
	if x.Cmp(big.NewInt(1)) == 0 || x.Cmp(big.NewInt(n-1)) == 0 {
		return true
	}
	for j := int64(1); j < r; j++ {
		x.Mul(x, x).Mod(x, mod)
		if x.Cmp(big.NewInt(n-1)) == 0 {
			return true
		}
	}
	return false
}

func geometryMillerRabinVouched(n int64) bool {
	for _, base := range geometryMRBases {
		if !geometryMillerRabinBaseOK(n, base) {
			return false
		}
	}
	return true
}

func geometryTwinVouched(p int64) bool {
	q := geometryPairQ(p)
	return geometryPairOK(p, q) && geometryEnginePrefilterClear(p) && geometryMillerRabinVouched(p) && geometryMillerRabinVouched(q)
}

func geometryCarrierOK(n int64) bool {
	p := geometryDirectP(n)
	return geometryDirectOK(n) && geometryTwinVouched(p)
}

func geometryTriadicProjection(n int64) int64 {
	if geometryMod(n, 3) == 0 {
		return 2
	}
	return -1
}

func geometryTriadicSign(n int64) int64 {
	if n == 3 {
		return 1
	}
	if geometryMod(n, 3) == 0 {
		return -1
	}
	return 1
}

func geometryCoherenceNominate(center int64) int64 {
	return geometryTriadicSign(center-2) * geometryTriadicProjection(center-2) *
		geometryTriadicSign(center) * geometryTriadicProjection(center) *
		geometryTriadicSign(center+2) * geometryTriadicProjection(center+2)
}

func geometryCodonRho(prime int64) int64 {
	for i, p := range geometryCodonPrimes {
		if prime == p {
			return int64(i)
		}
	}
	return -1
}

func geometryCodonPrime(index int64) int64 {
	return geometryAt(geometryCodonPrimes, index)
}

func geometryCodonIndex(b1, b2, b3 int64) int64 {
	r1 := geometryCodonRho(b1)
	r2 := geometryCodonRho(b2)
	r3 := geometryCodonRho(b3)
	if r1 < 0 || r2 < 0 || r3 < 0 {
		return 0
	}
	return 16*r1 + 4*r2 + r3 + 1
}

func geometryCodonX(prime int64) int64 {
	r := geometryCodonRho(prime)
	if r < 0 {
		return 0
	}
	return geometryCodonPrime(r + 1)
}

func geometryCodonXPow(prime, power int64) int64 {
	r := geometryCodonRho(prime)
	if r < 0 {
		return 0
	}
	return geometryCodonPrime(r + power)
}

func geometryCodonWolfStep(step int64) bool {
	for _, w := range geometryCodonWolf {
		if step == w {
			return true
		}
	}
	return false
}

func geometryCodonWolfFromM(m int64) int64 {
	return exactFifthCell(m)
}

func geometryCodonTransportStepScaled(step int64) int64 {
	if step < 1 || step > int64(len(geometryCodonTransportSteps)) {
		return 0
	}
	return scaledAUCFloat(geometryCodonTransportSteps[step-1])
}

// The terminal zero is a structural delimiter in B++ vectors.
// All phase exponents in this source table are nonnegative. Reserve -1
// for the carrier's zero-phase word; numerical accessors return true zero.
const codonZeroPhaseWord int64 = -1

func geometryCodonPhaseScaled(index int64) int64 {
	return scaledAUCFloat(geometryAtFloat(geometryCodonPhaseExponents, index))
}

func geometryAtFloat(xs []float64, index int64) float64 {
	if len(xs) == 0 {
		return 0
	}
	return xs[geometryMod(index, int64(len(xs)))]
}

func geometryPhaseScaledForN(n int64) int64 {
	if n <= 0 {
		return 0
	}
	phase := math.Mod(5+float64(n)*geometryKappa(), float64(geometryPhaseMod))
	if phase < 0 {
		phase += float64(geometryPhaseMod)
	}
	return scaledAUCFloat(phase)
}

func geometryCircularDistanceScaled(a, b int64) int64 {
	mod := geometryPhaseMod * int64(aucScalarScale)
	delta := a - b
	if delta < 0 {
		delta = -delta
	}
	if delta > mod/2 {
		return mod - delta
	}
	return delta
}

func geometryNearestModalFromPhaseScaled(phase int64) int64 {
	best := geometryModalOrder[0]
	bestDistance := int64(math.MaxInt64)
	for _, vertex := range geometryModalOrder {
		distance := geometryCircularDistanceScaled(phase, vertex*int64(aucScalarScale))
		if distance < bestDistance {
			best = vertex
			bestDistance = distance
		}
	}
	return best
}

func geometryHolonomyPhaseScaled(step int64) int64 {
	if geometryCodonWolfStep(step) {
		return 0
	}
	parity := step % 2
	return scaledAUCFloat(float64(step)/11 + float64(parity))
}

func geometryBuildCarrierState(position, slot, bits, nodeStep, nodePrime, voucherDepth, transportScaled int64) GeometryCarrierState {
	width := geometryEngineWindowWidth()
	window := int64(0)
	offset := slot
	if width > 0 {
		window = position / width
		offset = position % width
	}
	n := geometryEngineNForWindow(bits, window, offset)
	p := geometryEnginePForN(n)
	q := geometryEngineQForN(n)
	column := geometryEngineColumnForN(n)
	phase := geometryPhaseScaledForN(n)
	modal := geometryNearestModalFromPhaseScaled(phase)
	pBlocker := geometryEnginePrefilterPBlocker(p)
	qBlocker := geometryEnginePrefilterQBlocker(p)
	denominator := pBlocker
	if denominator == 0 {
		denominator = qBlocker
	}
	engineClear := denominator == 0
	pickaxeClear := geometryPrefilterClear(p)
	mr := false
	if engineClear {
		mr = geometryMillerRabinVouched(p) && geometryMillerRabinVouched(q)
	}
	twin := geometryPairOK(p, q) && engineClear && mr
	if twin {
		voucherDepth++
	}
	codonPrime := geometryCodonPrime(nodeStep - 1)
	second := geometryCodonPrime(nodePrime)
	third := geometryCodonPrime(modal)
	wolfStep := geometryCodonWolfFromM(nodeStep)
	torusU, torusV := geometryPrimeTimeCell(p)
	return GeometryCarrierState{
		Position:        position,
		Slot:            slot,
		Bits:            bits,
		Window:          window,
		Offset:          offset,
		N:               n,
		P:               p,
		Q:               q,
		Column:          column,
		Pocket:          geometryDirectPocket(n),
		PhaseScaled:     phase,
		ModalVertex:     modal,
		ModalStep:       geometryModalStep(slot),
		Codon:           geometryCodonIndex(codonPrime, second, third),
		CodonPrime:      codonPrime,
		CodonNext:       geometryCodonX(codonPrime),
		WolfStep:        wolfStep,
		Wolf:            geometryCodonWolfStep(nodeStep) || geometryCodonWolfStep(wolfStep),
		PickaxeClear:    pickaxeClear,
		EngineClear:     engineClear,
		MRVouched:       mr,
		TwinVouched:     twin,
		Denominator:     denominator,
		VoucherDepth:    voucherDepth,
		TransportScaled: transportScaled,
		HolonomyScaled:  geometryHolonomyPhaseScaled(nodeStep),
		Spectrum:        geometryCodonSpectrum,
		Tadpole:         geometryTadpole,
		TorusU:          torusU,
		TorusV:          torusV,
		CellPrime:       geometryPrimeTimeCellPrime(torusU, torusV),
		CellFlat:        geometryPrimeTimeCellFlat(torusU, torusV),
		Corridor:        geometryPrimeTimeCorridor(torusU, torusV),
		Octatonic:       geometryPrimeTimeOctatonic(torusU, torusV),
		Gamma:           geometryPrimeTimeGamma(torusU, torusV),
		Edge:            geometryPrimeTimeEdge(torusU, torusV),
		Kernel:          geometryPrimeTimeKernel(torusU, torusV),
		PrimeCoded:      geometryPrimeTimePrimeCoded(torusU, torusV),
		RecurrenceGap:   geometryPrimeTimeRecurrenceGap(torusU, torusV),
	}
}

func geometryOK() bool {
	return geometryUnitDefect == 1 &&
		geometryTorsionMod == 6 &&
		geometryPhaseMod == 12 &&
		geometryPocketMod == 72 &&
		geometryWolfExcess == 7153 &&
		geometryColumn(5, 7) == geometryColumnT1 &&
		geometryColumn(11, 1) == geometryColumnT2 &&
		geometryColumnForP(5) == geometryColumnT1 &&
		geometryColumnForP(11) == geometryColumnT2 &&
		geometryPairOK(5, 7) &&
		geometryMetricOK(geometryColumnT1, 5, 7) &&
		geometryPocketForKColumn(18880, geometryColumnT1) == 53 &&
		geometryModalVertex(0) == 11 &&
		geometryModalStep(1) == 4 &&
		geometryWolfLockValue(0) == 0 &&
		geometryWolfLockValue(1) == 6 &&
		geometryWolfLocked(6) &&
		geometryPrefilterPrimeCount()+geometryUnitDefect == geometryWolfExcess &&
		geometryEngineTapCount() == 306 &&
		geometryEnginePrimeAt(0) == 5 &&
		geometryEnginePrimeAt(305) == 72271 &&
		geometryEngineStride() == 306 &&
		geometryEngineWindowHalf() == 25 &&
		geometryEngineWindowWidth() == 50 &&
		geometryEngineGapSteps() == 256 &&
		geometryEngineBaseN(16) == 5462 &&
		geometryEngineNForWindow(16, 1, 0) == 5768 &&
		geometryEnginePForN(5462) == 32771 &&
		geometryEngineQForN(5462) == 32773 &&
		geometryEngineColumnForN(5462) == geometryColumnT2 &&
		geometryPhaseScaledForN(5462) > 0 &&
		geometryPrefilterClear(1000000007) &&
		geometryEnginePrefilterClear(1000000007) &&
		geometryMillerRabinVouched(1000000007) &&
		geometryTwinVouched(1000000007) &&
		geometryDirectP(166666668) == 1000000007 &&
		geometryDirectQ(166666668) == 1000000009 &&
		geometryCarrierOK(166666668) &&
		geometryCoherenceNominate(5) == 2 &&
		geometryCodonIndex(2, 3, 5) == 7 &&
		geometryCodonIndex(7, 7, 7) == geometryCodonDim &&
		geometryCodonX(7) == 2 &&
		geometryCodonXPow(2, 4) == 2 &&
		geometryCodonWolfFromM(4) == 8 &&
		geometryCodonWolfFromM(0) == 22 &&
		geometryCodonWolfStep(21) &&
		geometryCodonTransportStepScaled(8) == scaledAUCFloat(1.618033988749895) &&
		geometryCodonPhaseScaled(3) == scaledAUCFloat(1.4716441876060632) &&
		geometryCodonSpectrum == 70 &&
		geometryWolfZeroModes == 6 &&
		geometryAnomalyPlus+geometryAnomalyMinus+geometryTadpole == 0 &&
		geometryPrimeTimeOK() &&
		len(geometryRail6) == 2 &&
		len(geometryUnits12) == 4 &&
		len(geometryDipoles) == 4 &&
		len(geometryOctatonic) == 8 &&
		len(geometryModalOrder) == 4 &&
		len(geometryModalSteps) == 4
}

func (v *VM) geometryVoice() {
	fmt.Printf("BPP GEOMETRY rail6=1,5 u12=1,5,7,11 dipoles=5->7|11->1 columns=T1:5->7,T2:11->1 oct=11-1-2-4-5-7-8-10 modal=11->1->5->7 steps=2,4,2,4 pocket=6x12=72 wolf_lock=0|6 wolf_shear=7153 pickaxe_limit=72271 pickaxe_primes=%d engine_taps=%d stride=%d window=%d/%d codon=4^3=64 null=65 X4=I wolf=8,12,15,19,21,22 mr=2/3/5 ok=%v\n", geometryPrefilterPrimeCount(), geometryEngineTapCount(), geometryEngineStride(), geometryEngineWindowHalf(), geometryEngineWindowWidth(), geometryOK())
}

func (v *VM) primeTimeVoice(u, w, step int64) {
	flowU := geometryPrimeTimeFlowU(u, step)
	flowV := geometryPrimeTimeFlowVScaled(w, step)
	fmt.Printf("BPP PTC T=6x12 cells=72 Phi=+1,+kappa R=%d/72 C=%d/72 C_oct=%d/72 Gamma=%d/72 E=%d/72 K=%d/72 P=%d flat_cutoff=%d recurrence_gap=%d ok=%v\n", geometryPrimeTime.RCells, geometryPrimeTime.CCells, geometryPrimeTime.OctCells, geometryPrimeTime.GammaCells, geometryPrimeTime.EdgeCells, geometryPrimeTime.KernelCells, geometryPrimeTime.PrimeEvents, geometryPrimeTime.FlatCutoff, geometryPrimeTimeRecurrenceGap(u, w), geometryPrimeTimeOK())
	fmt.Printf("BPP PTC_CELL u=%d v=%d prime=%d flat=%d twin=%d corridor=%v oct=%v gamma=%v edge=%v kernel=%v prime_coded=%v flow_u=%d flow_v=%.6f\n", geometryMod(u, geometryTorusRows), geometryMod(w, geometryTorusCols), geometryPrimeTimeCellPrime(u, w), geometryPrimeTimeCellFlat(u, w), geometryPrimeTimeCellTwin(u, w), geometryPrimeTimeCorridor(u, w), geometryPrimeTimeOctatonic(u, w), geometryPrimeTimeGamma(u, w), geometryPrimeTimeEdge(u, w), geometryPrimeTimeKernel(u, w), geometryPrimeTimePrimeCoded(u, w), flowU, float64(flowV)/aucScalarScale)
}

func (v *VM) geometryMetricVoice(column, pMod, qMod, steps, prefilter int64) {
	pocket := geometryPocketForKColumn(steps, column)
	ok := geometryMetricOK(column, pMod, qMod)
	fmt.Printf("BPP GEOPRIME column=%s pmod=%d qmod=%d steps=%d pocket=%d prefilter=%d carrier_ok=%v\n", geometryColumnName(column), geometryMod(pMod, geometryPhaseMod), geometryMod(qMod, geometryPhaseMod), steps, pocket, prefilter, ok)
}

func (v *VM) geometryCarrierVoice(n int64) {
	p := geometryDirectP(n)
	q := geometryDirectQ(n)
	fmt.Printf("BPP CARRIER n=%d p=%d q=%d column=%s pocket=%d pickaxe_clear=%v engine_clear=%v mr_p=%v mr_q=%v twin_vouched=%v coherence=%d\n", n, p, q, geometryColumnName(geometryDirectColumn(n)), geometryDirectPocket(n), geometryPrefilterClear(p), geometryEnginePrefilterClear(p), geometryMillerRabinVouched(p), geometryMillerRabinVouched(q), geometryTwinVouched(p), geometryCoherenceNominate(p))
}
