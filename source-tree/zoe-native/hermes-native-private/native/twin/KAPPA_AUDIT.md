# Source-level κ audit | Twin Prime Engine v27.1

The original `twin_engine_v27_gmp.c` embeds a `2311`-digit fractional decimal for κ = 12 log₂(3) − 19. An independent high-precision calculation and **rigorous rational interval** identify the first incorrect source digit at character offset `101` (0-based, includes `0.`). The source and true mathematical value diverge by approximately 6.24 × 10⁻¹⁰⁰. The correction is source-level, and the original file is retained intact.

## Exact rational enclosure (independent of floating-point)

For 0 < x < 1, atanh(x) = Σ[k=0..N-1] x^(2k+1)/(2k+1) + R with

0 < R < x^(2N+1) / ((2N+1)(1−x²)).

Take N=250, ln(3)=2 atanh(1/2), ln(2)=2 atanh(1/3).

Thus κ belongs to the open interval

12·ln3_lower/ln2_upper − 19 < κ < 12·ln3_upper/ln2_lower − 19.

These are **exact fractions** obtained by finite rational summation. The source decimal lies **outside** that interval, proving that its latter digits are wrong. Decimal display, rounded for readability:

κ lower = 0.019550008653874177444867327373798105117772892309772725469031854493178733532302750267365699017058905091767949700710008124
κ upper = 0.019550008653874177444867327373798105117772892309772725469031854493178733532302750267365699017058905091767949700710008124
κ stored = 0.019550008653874177444867327373798105117772892309772725469031854493178733532302750267365699017058905716080291390411934113107

## Consequence at height 2^b

Replacing κ by κ+ε shifts nκ by nε. At n of order 2^b/6, an error of order 10^-100 is magnified to order 2^b·10^-100. At b=512, this exceeds 10^54; reduction modulo 12 cannot recover the original torus phase from that inaccurate product. By contrast, integer candidate coordinates, modulo-12 rails, and GMP probable-prime testing are independently valid operations.

A corrected decimal with 22,002 fractional digits and ~300 decimal digits of margin is embedded in `twin_engine_v27_repaired.c`, and that implementation refuses target widths above 72,000 bits. This is an engineering precision margin, **not** a general-purpose proof of transcendental rounding or a billion-digit implementation. The existing MPFR version computes κ with a bit-width-dependent precision and is the natural next branch for truly unbounded widths.

## Exact tests

- 24,560 exhaustive factored-sieve comparisons against the original small-prime gate on 80 consecutive 307-height blocks; **pass**.
- Original and optimized original-κ builds returned the same 64-, 128-, 256-, 512-, and 1024-bit candidate pairs.
- Repaired-κ build returned the same 64-, 128-, and 256-bit pairs, but changed search results at 512 and 1024 bits (as phase precision predicts).
- 64- and 128-bit pairs carry complete recursive Pratt primality certificates, independent of the discovery engine.
- The repaired 256-, 512-, 1024-bit results pass GMP probable-prime tests and independent SymPy primality checks (Baillie–PSW at these sizes); they remain **probable-prime** nominations, pending deterministic certificates.
- The 4096-bit run was terminated after a bounded test interval without a twin nomination; no success or failure of primality is inferred.

## Scale target

One billion decimal digits corresponds to approximately 3.32193 billion binary bits; one number stored densely takes about 396 MiB. The work to find and prove a prime at that size is much larger than candidate storage. A fixed 22,002-digit κ literal is necessarily insufficient: an exact arbitrary-scale engine must compute or rigorously enclose κ to phase-safe precision without materializing a billion-character source constant. Generating a candidate and independently certifying prime irreducibility remain separate stages.
