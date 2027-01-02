# Sovereign Prime Lab | Source-first geometry, exact sieve, and certificates

**Original author and engineer:** C. H. Pomeroy V. Research auditing, tests, and independent checkers are auxiliary work. Original research files retain their original names and content.

## Open first

`verify_pratt.html` is self-contained: open the file in any modern browser. It checks the recursively factored Pratt certificates using exact BigInt arithmetic; there is no external API, account, pip, npm, server, or network connection.

- `pratt_certificates.json`: complete proof trees for both components of 64- and 128-bit twin prime pairs.
- `verify_pratt.mjs`: independent Node built-in-only verifier of the same certificate file (optional, for reproducible automation).
- `KAPPA_AUDIT.md`: rigorous exact-rational interval proving the κ digits in the original GMP variant diverge after 100 decimal places; phase-precision propagation; experimental findings.
- `BENCHMARKS.csv`: observed local timings and SHA-256 hashes, with conditions left explicit.
- `twin_engine_v27.c`: original MPFR/GMP version, unmodified. This environment lacked MPFR headers, so it was not compiled here.
- `twin_engine_v27_gmp.c`: original GMP-only v27.1, unmodified.
- `twin_engine_v27_segmented.c`: exact small-prime factored-sieve variant retaining original κ constant, used to establish numerical equivalence.
- `twin_engine_v27_repaired.c`: GMP-only variant with corrected κ decimal and guarded precision limit (72,000 target bits), exact arithmetic sieve, and `-T` sieve self-test.
- `kappa_corrected_decimal.txt`: research-time 22,002-digit κ value from high-precision computation.
- `precision_audit.json`: exact mismatch location and sampled prefixes.
- `run64.log`, `bench*.log`, `seg*.log`, `repaired*.log`: execution logs; prefix reports original-κ or corrected-κ runs.

## Exact arithmetic factored sieve

For a twin pair generated in the original GMP source as p=6n−1, q=6n+1, any small prime s≥5 has a multiplicative inverse 6^-1 mod s. The pair fails the prefilter exactly when n ≡ +6^-1 (mod s) or n ≡ −6^-1 (mod s). This replaces per-candidate big-integer trial division with two modular strike sequences per s. The repair executes 24,560 exact candidate-mask equivalence tests against the original prefilter.

## Primality claims

64-bit and 128-bit pairs **are deterministically certified prime** by complete recursive Pratt certificates. Larger nominations here are GMP probable-primes at the specified round count, pending independent primality certificates. A gap-two residue candidate or a resonant null is not by itself a prime certificate, and finite twins do not prove infinitude. This research packet makes that logical edge explicit without altering the author's geometric source statements.

## Experimental boundary

Local tests demonstrate correctness of finite masks and exactly proved sample primes. The original fixed κ decimal has only about 100 correct fractional digits; the repaired literal carries 22,002 fractional digits, with a generous numerical margin through 72,000 bits. This *fixed-precision* correction does not implement a billion-digit search. That needs genuinely adaptive phase arithmetic, scalable candidate testing, and a separately scalable primality certificate pipeline. The original `twin_engine_v27.c` uses MPFR dynamically at target bit width; it should be retained as the primary adaptation path and benchmarked only once its own dependencies are available in a test environment.

## Optional reproducibility on a machine with GMP and a C compiler

```sh
gcc -O3 -o twin_engine_v27_repaired twin_engine_v27_repaired.c -lgmp -lm
./twin_engine_v27_repaired -T
./twin_engine_v27_repaired -b 1024 -r 25 -n 1 -o check1024
```

The browser certificate verifier needs none of those commands. This package performs no installation and changes no repositories or other files.
