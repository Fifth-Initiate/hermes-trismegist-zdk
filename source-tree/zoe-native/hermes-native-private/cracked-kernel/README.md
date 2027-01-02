# The Grain — Cracked Kernel

A local computational field engine. It joins the existing prime corridor sieve, B++ RNK transport and exact refinement/coarsening with one reversible cell-addressed renderer. PNG/SVG/PDF export uses the native C program; no Plotly, browser, external API, or GPU is required.

## Use

- `./cracked primes 0 1024 128 outputs/twin-field 800 200` carries every prime cell on the four modulo-12 rails and the two twin corridors. The sole shared vertex is five, between (3,5) and (5,7). The CSV retains the actual integer and local incidence at each coordinate. All finite prime cells are computed by exact residue strikes through the square-root bound, not inferred from an image. Original native twin-sieve gates and small-prime exceptions are retained separately.
- `./cracked window 3074457345618258702 256 128 outputs/large-window 800 50 25` calls the original arbitrary-integer GMP window sieve, centered coherence and native candidate testing. It preserves distinct GMP classifications; a passed probable-prime test is not an exact primality certificate.
- `python cracked_rnk.py outputs/twin-field.cells.csv outputs/rnk-field --rnk-root ../native-rnk --columns 128 --width 800 --height 250` passes actual four rail occupancies and four twin incidences into the existing eight-dimensional B++ native RNK carrier, using its signed-bit convention. It retains all native candidate energies, allocations, output vectors and the independent null coordinate. RNK does not decide primality. The source configuration itself retains `rail12[] 1,5,7,11` and `pseq[] 3,5,7,11,13,17,19,23`.
- `python cracked_matrix.py render input.npy output 800 600` directly renders arbitrary real matrix data. `.npy` and `.csv` are accepted. Source data and type are retained independently of displayed colors. `python cracked_matrix.py read output 123 45` returns the precise source cell and value at a rendered pixel.
- `python cracked_measure.py outputs/twin-field.cells.csv outputs/prime-measure prime --columns 128 --rows 4` uses the original Eigenomy refine/coarsen operations to move the source mass between different cell lattices, without changing the sum. `python cracked_measure.py outputs/rnk-field.json outputs/rnk-measure rnk --columns 128 --rows 5 --height 250` does the same to the actual retained RNK allocations, including null. These are exact rational measures, distinct from the lossless display of source colors.
- `./cracked address 6 800 128` returns exact cell and boundaries.

The common integer boundary is `ceil(i L/N)`, with the reflected vertical boundary `L - B[N-i]`. The source pixel field is transported directly; vector PDF and SVG retain its ordered rectangles while raster coordinates retain the discrete carry. A rectangular mass refinement splits each source amount along the intersecting destination cells in unit-sum proportions. The two axes compose; exact coarsening sums the carried parts. A measure with fewer cells conserves its source total, not every individual address unless the original source field is retained alongside it.

The accompanying outputs include the actual 1,024-block prime field (1,467 prime cells), its native RNK field, the exact 1,024-to-128 cell measure transport, a separate big-integer native window and a 400×400 symmetric matrix. The rendered PNG is 401×401 with exact reflected pixel symmetry. Use the independent source matrix and native `read` operation to retrieve its values. All files are private; the original research source and existing public licenses remain distinct.

## Build

Linux/WSL: `gcc -O3 -Wall -Wextra -o cracked src/cracked.c -lgmp -lz -lm`. A private static x86-64 Linux executable is included. GNU GMP and zlib retain their own licenses; before external commercial distribution, satisfy applicable linked-library and relinking obligations. The Python numeric-matrix wrapper uses NumPy. The prime and renderer CLI are otherwise native. The RNK source is the existing B++ RNK, not a replacement language model.

## v0.2.0 — Exact native RNK and reciprocal interior flow

`rnk-exact` evaluates the original native partition at the point of allocation using rational arithmetic on each retained binary energy value and the source fixed-point epsilon. The numeric carrier uses the rational coordinate's floating representation; the exact coordinate is retained alongside it. The old native `rnk` mode remains available (`--mode rnk`) for the previous release. With `--direction reverse`, the same input block geometry is traversed in reverse and mapped back to its original addresses. The exact coordinates of both passes sum to one per block, including the null; the 1,024-block outer total is exactly 1,024 in either direction.

`./the-grain flow cracked-kernel/outputs/rnk-exact-forward.json cracked-kernel/outputs/rnk-exact-reverse.json cracked-kernel/outputs/interior-flow --columns 128 --width 800 --height 200` executes the existing Grain directed-flow law between the original and reciprocal interior weights at each identical address. The four internal boundary flows carry all five allocation changes; both exterior boundaries are zero. Every block retains unit amount. The output preserves the two exact partitions and every boundary flow. No separate branch selector or alteration of the prime field is introduced. The exact conservative measure of the native RNK field totals 1,024 before and after 1,024-to-128 column transport.

The local Hermes `cracked_prime_field` exposes the new exact native allocations. Set `reciprocal=true` to carry both traversals and their exact interior boundary flows. Set `measure_columns` to obtain the exact conserved projection. Original RNK source and the original source configurations are included in the private release, including the previously omitted original source-drop files.

## v0.2.1 — The Bigamist Prime
The Bigamist Prime is the unique prime incident to two gap-two prime edges: five, shared by (3,5) and (5,7). This is a name for the anchor already present in the source geometry, not a change of the sieve or relationship. The finite field reports the name and value as its explicit anchor metadata.
