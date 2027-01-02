# twin_finder

Zero-GMP, multi-core native C11 twin-prime finder implementing the 72-pocket (`PKM = 72`) + 7,152-prime (`PFLIM = 72271`) Sturmian comma-drift incremental residue bus from `resonance_cockpit_v1.html`.

## Architecture

- **Zero external dependencies**: pure C11 (`bigint.c`, `lattice.c`, `main.c`) linking only `libc` and `libpthread`. Zero GMP.
- **Exact Sturmian comma-drift lattice**: computes the Pythagorean comma `KP = floor((12*log2(3) - 19) * 2^(bits + 512))` via arbitrary-precision arctanh series (`bKS`), stepping `bb = floor(12 * P / KP) = 613` or `614` across both twin columns `T1` (`12n + 5, 12n + 7`) and `T2` (`12n + 11, 12n + 13`) with exact `PKM = 72` pocket tracking (`p mod 72`).
- **Incremental 7,152-prime residue bus (`q <= 72,271`)**:
  - One-time residue initialization at lane start; **zero per-candidate BigInt divisions**.
  - Tier 1 (first 64 primes, `5 <= q <= 331`): eagerly updated per Sturmian step.
  - Tier 2 (remaining 7,088 primes, `337 <= q <= 72271`): lazy scalar-delta check `(r_base[i] + dn % q) % q` with immediate early exit.
  - BigInt `(p, p+2)` is materialized only for full 7,152-prime bus survivors.
- **Fast native Miller-Rabin**:
  - CIOS Montgomery reduction for `<= 2048` bits; Newton/Hensel-lifted Karatsuba squaring + Karatsuba Montgomery REDC for `> 2048` bits (4096..65536+ bits).
  - `O(N)` small-base multiplication (doubling/double-and-add in Montgomery form) eliminates full multiplications during exponentiation.
  - Progressive screening: base-2 MR on `p` -> base-2 MR on `p+2` -> full multi-base MR (default 20 prime bases starting with `2, 3, 5, 7, 11, 13, 17`) on both `p` and `p+2`.
- **Multi-threading**: each thread runs disjoint 1-billion-step Sturmian slices on both `T1` and `T2` with zero lock contention.

## Build

```bash
gcc -O3 -march=native -pthread -std=c11 -Wall -Wextra main.c bigint.c lattice.c -o twin_finder
```

## Usage

```bash
./twin_finder [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--bits <N>` | `32768` | Exact bit width of `p` and `p+2` (supports `512`, `1024`, `4096`, `16384`, `32768`, `65536`, or any `N >= 64`) |
| `--threads <T>` | all CPU cores | Number of worker threads |
| `--out <path>` | `stdout` | Append verified twin pairs `(p, p+2)` with bit width, column, `pocket72`, Sturmian index `j`, hex, and decimal values |
| `--seed <hex\|auto>` | `auto` | Starting offset seed (`0` = canonical `2^(bits-1)` start matching `resonance_cockpit_v1.html`; hex string = deterministic offset in `[2^(bits-1), 3*2^(bits-2))`; `auto` = `/dev/urandom`) |
| `--max-pairs <K>` | `1` | Stop after finding `K` verified twin pairs (`0` = run until `SIGINT`) |
| `--mr-bases <R>` | `20` | Number of Miller-Rabin prime bases in `[7..20]` |

## Examples

```bash
# Default: 32,768-bit twin prime search across all cores
./twin_finder --out twin_32768.txt

# Reproducible canonical-origin 4,096-bit search
./twin_finder --bits 4096 --seed 0 --max-pairs 1 --out twin_4096.txt

# 65,536-bit search on 8 threads with custom hex seed
./twin_finder --bits 65536 --threads 8 --seed deadbeef --out twin_65536.txt
```
