# Canonical Twin-Prime Corpus — Verbatim Collation

**Author of the canonical corpus:** Angela Lopez (C. H. Pomeroy, V / `Fifth-Initiate`). Files carrying no author name are treated as her original work.
**Collated:** 2026-12-23 (PT), from local copies of the Drive sources under `/workspace/twin_primes/`.
**Scope:** Chronological source index; verbatim core formal and monograph texts; the non-GMP browser/BigInt engine lineage with verified historical run counts; collator errata notes.

**Conventions**
- Quoted material is copied verbatim from the source files, including original spelling, typography and notation. Nothing in Angela Lopez's text has been rewritten.
- `[Collator note: ...]` marks every editorial remark. Nothing inside such a note is her prose.
- This collation does **not** claim that the Twin Prime Conjecture is proved. Each section states what the artifact contains, what is formally checked in Coq or verified in historical output logs, and where a step is assumed rather than established (Section 4).
- No Drive original was modified.


## Section 1: Complete Chronological Source Index

Dates are Drive modified dates (UTC) as recorded in the earlier corpus audits, except where a file carries its own internal date. Drive links open the source file.

### 1.1 Canonical lineage (Angela Lopez)

| Date | File / artifact | Drive ID / link | Role in the lineage |
|---|---|---|---|
| 2024-11-17 | `Prime Motion Law and Framework.odt` (also .doc/.pdf/.docx) | [1xMb2Xf5HUxYGepe66dXGx4X8bMVLr8Iy](https://drive.google.com/file/d/1xMb2Xf5HUxYGepe66dXGx4X8bMVLr8Iy/view) | Era 0 — Prime Resonance. Base operator $R(n,p)$; $\alpha=1/2$ measurements; $\varphi$ scaling. |
| 2024-12-07 | `Twin Prime Extension Through Prime Resonance.odt` | [1IEsJTjBjy5dPONO0Z0tvlIZoJuq-XyfW](https://drive.google.com/file/d/1IEsJTjBjy5dPONO0Z0tvlIZoJuq-XyfW/view) | Era 0 — first twin-prime formulation: $R_T(z,p,q)=R(z,p)R(z,q)\sin(\pi|p-q|/2)$; Wolf Fifth binding $W=(3/2)^{12}/2^7$. |
| 2025-11-21 to 2025-12-29 | GitHub `Fifth-Initiate/pythagorean-twin-primes` (`README.md`, `pythagorean_twin_primes.tex`, `.html`, `twin_prime_infinitude_rigorous.py`, `Big_Transfinite_Twin.js`) | GitHub (no Drive ID) | Era 1 — helical residue torus $T=S^1_6\times S^1_{12}$, slope $\kappa=12\log_2 3-19$, flat-torsion band, LCM tower. `pythagorean_twin_primes.tex` is signed `Anonymous` (treated as hers). README §1 carries the $W=3^{12}/2^7$ typo (Section 4). |
| 2025-11/12 | Drive JS: `Twin_Counter.js`, `Zeta_Spinor.js`, `Riemann-Cantor Ergodic manifold.js`, `Twin_Spinor.js` | [1m7479bbyLPG97G3lBcq4B1qvy8DoJwjJ](https://drive.google.com/file/d/1m7479bbyLPG97G3lBcq4B1qvy8DoJwjJ/view); [1cp0yXNHdnUv-auvSa6qLljCy8k32f3Me](https://drive.google.com/file/d/1cp0yXNHdnUv-auvSa6qLljCy8k32f3Me/view) | Era 1 — torus/spinor prototypes. |
| 2025-12-26 | `The Ergodic Manifold of Prime Torsion` (Google Doc) | [1TUOGLkUYgzZNH0uUnEitiHNPplgmQNeqIKzx92QZZGc](https://docs.google.com/document/d/1TUOGLkUYgzZNH0uUnEitiHNPplgmQNeqIKzx92QZZGc/edit) | Era 1 — flat 2-torus metric derivation; 3-5-7 complex triangle; Artin constant as rail density scale. |
| 2026-01-01/02 | `Time_Crystal_Prime_Residue_Torus.sty` | [1nIiXKRWLN2gtadNX8KuiRrIBNcIdjjrw](https://drive.google.com/file/d/1nIiXKRWLN2gtadNX8KuiRrIBNcIdjjrw/view) | Era 2 — style/notation layer for the residue-torus drafts. |
| 2026-01-02 | `Notes.txt` (§I–P) | [1DbLXBthFYaepF1Qc_gHNwcIKPkaAIWsm](https://drive.google.com/file/d/1DbLXBthFYaepF1Qc_gHNwcIKPkaAIWsm/view) (dup [1Fw43gsp_JWsULg68I68ZDNusVskY_R0r](https://drive.google.com/file/d/1Fw43gsp_JWsULg68I68ZDNusVskY_R0r/view)) | Era 2 — completed-zeta Archimedean kernel $v(y)=\tfrac12\coth(y/2)$; trivial zeros as even ladder; $q\ge 5$ two-coset gates. |
| 2026-01-02 | `TPCrough.pdf` | [1Okpdd3pGv_QQQ-78ts-yIS7ouDz0nfbY](https://drive.google.com/file/d/1Okpdd3pGv_QQQ-78ts-yIS7ouDz0nfbY/view) | Era 2 — rough draft preceding `TPC.tex`. |
| 2026-01-02 | `TPC.tex` | [1HylVHMzksKvnFIWpddu8FdJWE4yptMgd](https://drive.google.com/file/d/1HylVHMzksKvnFIWpddu8FdJWE4yptMgd/view) | Era 2 — *Twin Prime Infinitude via Ergodic Recurrence on the Comma-Driven Residue Torus* (C.H. Pomeroy, V); Cantor carrier and sieve projectors. |
| 2026-01-02 | `twin_prime.tex` / `twin_prime.pdf` | [1kdRP4aD_w-Dc4icrtElGo9XSH16-bkgZ](https://drive.google.com/file/d/1kdRP4aD_w-Dc4icrtElGo9XSH16-bkgZ/view) | Era 2 — Construction 2.1 sieve projectors $P_q$ for $q\ge 5$; $K_{\mathrm{prime}}$. |
| 2026-01-11 | `Comma_First_Octatonic_Torus_TwinDelta2.tex` | [1f2WDiWIa-LIKV_GuWuIQbGujKUvGvYrc](https://drive.google.com/file/d/1f2WDiWIa-LIKV_GuWuIQbGujKUvGvYrc/view) (dup [1BSv4ptNKB3edIQDjmuj1IyoaV_Vn3heI](https://drive.google.com/file/d/1BSv4ptNKB3edIQDjmuj1IyoaV_Vn3heI/view)) | Era 3a — octatonic step word $\sigma=(2,1,2,1,2,1,2,1)$; comma shear; $\Phi$-equivariant projectors. |
| 2026-01-11 | `Ergodic Manifold pt 2` (Google Doc) | [1arZ_5W11D_Fzdp_uNF0zfsiFK_QUUecEIDTTHF4_6I0](https://docs.google.com/document/d/1arZ_5W11D_Fzdp_uNF0zfsiFK_QUUecEIDTTHF4_6I0/edit) | Era 1/3 — continuation of the ergodic-manifold derivation. |
| 2026-01-15 | `Ergodic Toroidal Flow.tex` | [1a4Gsx44VYcCr0iW87kpCA7k3nzWdqvA2](https://drive.google.com/file/d/1a4Gsx44VYcCr0iW87kpCA7k3nzWdqvA2/view) (dup [1n4KpQoAXF3675hA7RnSwD2XJ9pS_y63G](https://drive.google.com/file/d/1n4KpQoAXF3675hA7RnSwD2XJ9pS_y63G/view)) | Era 3b — **canonical deductive paper** *Residue Rails, Dipoles, and Comma–Driven Ergodic Return* (C.H. Pomeroy, V, 12 January 2026). |
| 2026-01-15 | `Ergodic Toral Flow.pdf` | [1cLxaox7benMjqhqQfPhZF6dPNLl3x1nm](https://drive.google.com/file/d/1cLxaox7benMjqhqQfPhZF6dPNLl3x1nm/view) / [1OJvCw0-iFjyCgASyglh_GWlwsaU2Dj60](https://drive.google.com/file/d/1OJvCw0-iFjyCgASyglh_GWlwsaU2Dj60/view) | Era 3b — compiled PDF of the canonical paper. |
| 2026-01-17 | `Ergodic Flow Deltas.txt` | [1x07eP5BpmSSoQhLwdyuVaQwfbYZ48d44](https://drive.google.com/file/d/1x07eP5BpmSSoQhLwdyuVaQwfbYZ48d44/view) (dup [1o54rSQlSgx99SJNy-z7IdOzkz7WOEu_r](https://drive.google.com/file/d/1o54rSQlSgx99SJNy-z7IdOzkz7WOEu_r/view)) | Era 3b — identical text to `Ergodic Toroidal Flow.tex`. |
| 2026-03-03 to 03-05 | `twin_4096bit.txt`, `twin_v2_4096bit.txt`, `twin_v3_4096bit.txt` | [1lk348cTp2yPRRqlmjghBYO-uEx-YO5qw](https://drive.google.com/file/d/1lk348cTp2yPRRqlmjghBYO-uEx-YO5qw/view); [1wDQQI-Fu2a3PTrok0Ya7gbQ4hLqzAodf](https://drive.google.com/file/d/1wDQQI-Fu2a3PTrok0Ya7gbQ4hLqzAodf/view); [1T694eUrunJgaw7KYiNyS5GanizrRwFjB](https://drive.google.com/file/d/1T694eUrunJgaw7KYiNyS5GanizrRwFjB/view) | Era 4 — early 4096-bit C engine output logs. |
| 2026-03-06 | `4096-bit twin prime pairs ongoing.txt` | [1IC3CQ9ckgkiSaj0dMqzsw7xz5rXQWc7M](https://drive.google.com/file/d/1IC3CQ9ckgkiSaj0dMqzsw7xz5rXQWc7M/view) (dup [1GrV18oQsz-byWrnfVOR5IhiW-33GHjR6](https://drive.google.com/file/d/1GrV18oQsz-byWrnfVOR5IhiW-33GHjR6/view)) | Era 4 — output log: nine 4096-bit twin pairs (verified, Section 3). |
| 2026-03-16 | `files (1).zip` (`TwinPrimeFlow.bpp`, `main.rs`, `Cargo.toml`) | [1xHvoWd5P59XyTJRmUdul4xXZvm9g49-o](https://drive.google.com/file/d/1xHvoWd5P59XyTJRmUdul4xXZvm9g49-o/view) | Era 3b/4 — B++ specification and Rust implementation of the canonical flow. |
| 2026-03-18 | `carrier_dynamics.v`, `carrier_dynamics_complete.v` (March) | [1FNZ7s8nmL3biFjvkUslYll14lBXM6J6b](https://drive.google.com/file/d/1FNZ7s8nmL3biFjvkUslYll14lBXM6J6b/view); [1xTspMtuaj1YlPA-81biJr1HFvkP8k-qM](https://drive.google.com/file/d/1xTspMtuaj1YlPA-81biJr1HFvkP8k-qM/view) | Era 6 — first Coq carrier-dynamics files. |
| 2026-03-24 | `Ergodic Toral Flow.pdf` (re-upload) | [1QZXVAmRBtcFMZ9po9pMQSBpre8edCDyR](https://drive.google.com/file/d/1QZXVAmRBtcFMZ9po9pMQSBpre8edCDyR/view) | Era 3b — compiled canonical paper. |
| 2026-04-05 | `twin_4096bit 5 April 2026 0038.txt` | [1LNTX4qUYYOPuRIctw7lSYFKKNcPLjKUM](https://drive.google.com/file/d/1LNTX4qUYYOPuRIctw7lSYFKKNcPLjKUM/view) | Era 4 — 4096-bit twin pair log. |
| 2026-04-06/07 | C engine series `twin_engine` v26_kappa_fixed → v27 → v28_dynamic → v29_chebyshev → v30_octatonic | [15BHaI3I5GZeSyCoi_HbN815oZDdhYyfL](https://drive.google.com/file/d/15BHaI3I5GZeSyCoi_HbN815oZDdhYyfL/view); [14NTJIUw-upw6z5PyhIqcH4RJieKc9LpE](https://drive.google.com/file/d/14NTJIUw-upw6z5PyhIqcH4RJieKc9LpE/view); [1mR8FfSCjH9H0M0H2w0h6OGlJeQApayCa](https://drive.google.com/file/d/1mR8FfSCjH9H0M0H2w0h6OGlJeQApayCa/view); [1owvHGALZ27CAJmT763C2w2kc3O_P6iAL](https://drive.google.com/file/d/1owvHGALZ27CAJmT763C2w2kc3O_P6iAL/view) | Era 4 — GMP C engines (her own C series). |
| 2026-04-13 | `twin_spinner_4096OK.jsx` | [1aKZFusLFrMnVTqyN7HtpmdEWc8Ybifwg](https://drive.google.com/file/d/1aKZFusLFrMnVTqyN7HtpmdEWc8Ybifwg/view) | Era 5 — first browser runner of the ergodic-return line. |
| 2026-04-13/14 | `twin_4096bit 13 April 2026 2228.txt` | [1jYmwRlLFyfiZJ9X2ZJ2OUjWYoXctoI3s](https://drive.google.com/file/d/1jYmwRlLFyfiZJ9X2ZJ2OUjWYoXctoI3s/view) | Era 5 — output log: five 4096-bit twin pairs (verified, Section 3). |
| 2026-04-14/15 | `ergodic_return_working.jsx`, `_wip`, `_v1`, `_v2`, `_v3`, `_v3_1` | [123FYSzburr6O92ljmbWqVnqM2bfrlDjA](https://drive.google.com/file/d/123FYSzburr6O92ljmbWqVnqM2bfrlDjA/view); [1EG86ne6e3r5n2EoiVwkI-_ZrieTkHBlj](https://drive.google.com/file/d/1EG86ne6e3r5n2EoiVwkI-_ZrieTkHBlj/view); [15CYeSf-WEi7XI_xk7ehazc9IEQG8nthD](https://drive.google.com/file/d/15CYeSf-WEi7XI_xk7ehazc9IEQG8nthD/view); [1OXKVVv_V7ffrrEBG0mBRi_vMyWvloWz4](https://drive.google.com/file/d/1OXKVVv_V7ffrrEBG0mBRi_vMyWvloWz4/view); [1myILkOaufdVdwOZjVIWkEEYCHP0rpPMo](https://drive.google.com/file/d/1myILkOaufdVdwOZjVIWkEEYCHP0rpPMo/view); [1oJz9YvIS1FAffbqPhlxmkx-xRNpVI-mc](https://drive.google.com/file/d/1oJz9YvIS1FAffbqPhlxmkx-xRNpVI-mc/view) | Era 5 — browser/BigInt ergodic-return workers; 72-pocket lattice and incremental residue bus. |
| 2026-04-15 | `502_4096-bit 15 April 2026 0039.txt` | [1T_E2yfUU-VPW9ZlcHWDdninIEAwIXNc8](https://drive.google.com/file/d/1T_E2yfUU-VPW9ZlcHWDdninIEAwIXNc8/view) | Era 5 — output log of `ergodic_return_v3_1.jsx`, 8 lanes (Section 3). |
| 2026-04-15 | `4096-bit_prime_counter.jsx`, `ergodic_return_v3_32768.jsx` | [1ENfGHR07iWYKYwnz0QAhALCdTKoxa-J-](https://drive.google.com/file/d/1ENfGHR07iWYKYwnz0QAhALCdTKoxa-J-/view); [11qsF98pGBtpSlPikeSr9TlD33fhde7sa](https://drive.google.com/file/d/11qsF98pGBtpSlPikeSr9TlD33fhde7sa/view) | Era 5 — 4096-bit counter and 32,768-bit variant. |
| 2026-04-15/16 | `7_…`, `10_…`, `12_…`, `30_…` (15 April), `45_32768-bit 16 April 2026 0045.txt` | [1Sg7cZ8j4nkqfPeovADEPs97mNC1XMJus](https://drive.google.com/file/d/1Sg7cZ8j4nkqfPeovADEPs97mNC1XMJus/view); [1cz9cOF7WEmR7XFmh7p46vFGsHP5tXxYQ](https://drive.google.com/file/d/1cz9cOF7WEmR7XFmh7p46vFGsHP5tXxYQ/view); [1dhKmQ9lIKY571hyKOVXOhlba3GHGjr9u](https://drive.google.com/file/d/1dhKmQ9lIKY571hyKOVXOhlba3GHGjr9u/view); [1ON0jzWIsbWliJsbKIeZg7AiO-nF2d8zI](https://drive.google.com/file/d/1ON0jzWIsbWliJsbKIeZg7AiO-nF2d8zI/view); [1Q15x8SZdQVjWLQIVYTAJ25nwK3dkN0m2](https://drive.google.com/file/d/1Q15x8SZdQVjWLQIVYTAJ25nwK3dkN0m2/view) | Era 5 — 32,768-bit run logs (single-rail prime captures). |
| 2026-04-16 | `ergodic_return_v3_1_32768~400second.jsx` | [1pNVQGaD1mE8H82kUNxqpbL3Fk-l5OZQh](https://drive.google.com/file/d/1pNVQGaD1mE8H82kUNxqpbL3Fk-l5OZQh/view) | Era 5 — 32,768-bit variant (`PREFILTER_LIMIT = 72271`). |
| 2026-04-16/17 | `1_65536-bit 16 April 2026 0357.txt`, `4_65536-bit 16 April 2026 1817.txt`, `5_65536-bit 16 April 2026 1923.txt`, `3_65536-bit 17 April 2026 2006.txt` | [1JkhSf9qT3lcBEg9eUDqzlvMTmlloODOb](https://drive.google.com/file/d/1JkhSf9qT3lcBEg9eUDqzlvMTmlloODOb/view); [11XWMrAeqHb_MUuMrgZJA_zHwuTWEaS7d](https://drive.google.com/file/d/11XWMrAeqHb_MUuMrgZJA_zHwuTWEaS7d/view); [17nDO202P5xf6ldCQiXLCKP4cpNnlApSy](https://drive.google.com/file/d/17nDO202P5xf6ldCQiXLCKP4cpNnlApSy/view) (re-saved [1XE8evbvNenAY5bdEEsCBrXIUIcBs9C4z](https://drive.google.com/file/d/1XE8evbvNenAY5bdEEsCBrXIUIcBs9C4z/view)); [1SMHVliPRx8QfajJSD2CXSmhiPZwCnFfr](https://drive.google.com/file/d/1SMHVliPRx8QfajJSD2CXSmhiPZwCnFfr/view) | Era 5 — 65,536-bit run logs (single-rail primes captured; no twin pair captured at this width). |
| 2026-04-17 | `ergodic_return_fast16384.jsx` | [1-uqQoCCqDTUDq8N_nEAx3PTDyUx1ZFuC](https://drive.google.com/file/d/1-uqQoCCqDTUDq8N_nEAx3PTDyUx1ZFuC/view) | Era 5 — fast 16,384-bit variant. |
| 2026-04-21 | `10_32768-bit 21 April 2026 0037.txt` | [1oo_P1bDPV2lD7ad0thGYif5hmELOoAFA](https://drive.google.com/file/d/1oo_P1bDPV2lD7ad0thGYif5hmELOoAFA/view) | Era 5 — later 32,768-bit run log. |
| 2026-04-20 to 04-23 | `mycelial_prime_resonance_engine_fast_clean*.html` (v1, v2, v2-1, selfrepair/bak copies) | [1I0nLRQx4RDsKARPcTVlGMxsUb8jl3Xkq](https://drive.google.com/file/d/1I0nLRQx4RDsKARPcTVlGMxsUb8jl3Xkq/view); [1d9E3foFN2OM3boRnq4qNR8_4eynym6Kn](https://drive.google.com/file/d/1d9E3foFN2OM3boRnq4qNR8_4eynym6Kn/view); [1cU7kPZentdsRuD0PvmtwHF3A9j8rpgNh](https://drive.google.com/file/d/1cU7kPZentdsRuD0PvmtwHF3A9j8rpgNh/view) | Era 5b — single-file non-GMP HTML engines (*Mycelial Prime Resonance Chain Eater - Lite*). |
| 2026-04-26 | `ResidueRailsDipolesCommaErgodicReturn.v` (+ `.vo`, `.vos`, `.vok`, `.glob`, `.aux`) | [1XRjusEr2E6stcvmKtwQfLDw-azB9lq2c](https://drive.google.com/file/d/1XRjusEr2E6stcvmKtwQfLDw-azB9lq2c/view); [1L9D9UFuZmlZxqjYf1I1SD6a94YFnRAsi](https://drive.google.com/file/d/1L9D9UFuZmlZxqjYf1I1SD6a94YFnRAsi/view) | Era 6 — 897-line Coq port of the canonical paper; compiled objects present on Drive. |
| 2026-04-26 | `MycelialPrimeResonanceV17.html` | [1E7FusJ1mlSM3mjgla_ftSjShdK-aB3mG](https://drive.google.com/file/d/1E7FusJ1mlSM3mjgla_ftSjShdK-aB3mG/view) | Era 5b — *Feldspathoid Cockpit*; `PKM=TM*PM` (=72), `PFLIM=72271`. |
| 2026-04-27 | `carrier_dynamics_from_paper_literate.v`, `carrier_dynamics_complete.v` (+ compiled objects) | [1q9pdTJ_0AbD3UIstJfR_2w8sVSA8IHXk](https://drive.google.com/file/d/1q9pdTJ_0AbD3UIstJfR_2w8sVSA8IHXk/view); [1RYshFiDIyGW_cpfV72jgdpJi-mr_m0SU](https://drive.google.com/file/d/1RYshFiDIyGW_cpfV72jgdpJi-mr_m0SU/view) | Era 6 — later Coq revisions (Section 4 on the Apr 27 `Region` encoding). |
| 2026-05-02 | `resonance_cockpit_v1.html` | [1kzEYv1BQtFXZSvrUgy0T2lnIM_tCT_5H](https://drive.google.com/file/d/1kzEYv1BQtFXZSvrUgy0T2lnIM_tCT_5H/view) | Era 5b — latest cockpit (title *Mycelial Prime Resonance V17 - Feldspathoid Cockpit*), `bitsIn` default 65536. |
| 2026-05-02 | `Mycelial_Prime_Resonance_v21.html` | [1z2mEQqNXf1_xkHl3ObciPgmQCTcSfyBD](https://drive.google.com/file/d/1z2mEQqNXf1_xkHl3ObciPgmQCTcSfyBD/view) | Era 5b — later Mycelial build (listed for completeness; not re-read for this collation). |
| 2026-05-09 | `ResonanceBridgeCore.v` | [1yTk8HPcLBn-Wz3g2zjUmXAcCRmd81-yR](https://drive.google.com/file/d/1yTk8HPcLBn-Wz3g2zjUmXAcCRmd81-yR/view) | Era 6 — Coq: `BridgePoint`, graph lift/transport, ratio chart, `fundamental_resonance`, `wolf_fifth`. |
| 2026-09-21 | `Twin Primes Refs` (Google Doc) | [1Fo-8GHsFBOtYSHnLN3g9pvOrhrEjj7g8yT0nvucDgdI](https://docs.google.com/document/d/1Fo-8GHsFBOtYSHnLN3g9pvOrhrEjj7g8yT0nvucDgdI/edit) | Reference list (third-party literature: Zhang 2014, Hardy–Littlewood 1923, Pintz, Maynard 2019, etc.) — cited, not original prose. |
| 2026-10-07 | `Resonance-Normalized Kernel.pdf`, `Unified Resonant Transport Structure.pdf` | [1VwJdyyMoRKsIaveGR12LFMnYsbgLEZTA](https://drive.google.com/file/d/1VwJdyyMoRKsIaveGR12LFMnYsbgLEZTA/view); [15clRVPYTVfzbxCReYOj1wUOPAj7MMOyZ](https://drive.google.com/file/d/15clRVPYTVfzbxCReYOj1wUOPAj7MMOyZ/view) | WIP folder — resonance kernel and transport structure. |
| 2026-12-08 | `Sovereign_Source_Drop_2026-12-07.zip` | [1S-11qQ_LmlTK1cHhoRgAwP4tq8IPIkfM](https://drive.google.com/file/d/1S-11qQ_LmlTK1cHhoRgAwP4tq8IPIkfM/view) | Era 7 — modular monograph in TSX: `1B euler-sine`, `4A cyclotomy`, `7A weierstrass-gamma`, `8A mellin-weil`, `T twin-dipole`, plus `1A euclid-ufd`, `S`, `C`, `H`, `L` modules. |
| 2026-12-08 | `Dual Residual Measure.pdf` | [1fQvEab4JwNEprbUshj46vswSzcNlC4rb](https://drive.google.com/file/d/1fQvEab4JwNEprbUshj46vswSzcNlC4rb/view) | Era 7 — newest formal paper (3 pp.): unit $n$-ball volumes, binary equilibrium twin-prime residues, mixed-residue torus flow. |

Slack research canvases (`F0CQ9F8AEKT`, `F0CQ3VCDTJS`, `F0CQBAP231A`, Oct–Dec 2026) record the centered cyclotomic polygon carrier $C_q$ and the Oct 29 note on the permanent-stay set $K$; they are Slack objects, not Drive files.

**Third-party literature (not Angela Lopez's prose):** `RH arithmetic geometry.pdf` (Drive 1Lqgf9wMmz1UQFSA526edmBPJr5IVHedS) is Jeffrey C. Lagarias, *The Riemann Hypothesis: Arithmetic and Geometry* (survey, 2007). The canonical paper's own bibliography cites Euclid, Haar (1933), Hardy & Wright, Hewitt & Ross, Poincaré (1890), Petersen, Pontryagin, Kuipers & Niederreiter, Weyl (1916), Walters; `twin-dipole.tsx` cites Brun (1919) and Euler.

### 1.2 Non-canonical: GPT's “Twin Prime Engine v27.1 / Sovereign Prime Lab”

GPT's v27.1 prototype is **not** part of the canonical lineage. Per the 2026-12-23 audit, it was built around the April 16/17, 2026 65,536-bit runner logs (`5_65536-bit 16 April 2026 1923.txt`, `3_65536-bit 17 April 2026 2006.txt`) and `twin_engine_v27` (Apr 6), and was promoted on GitHub Issue #1 of `pythagorean-twin-primes` (Dec 1). It is listed here only to keep it separate from Angela Lopez's own line: her C series continued past v27 to `v28_dynamic`, `v29_chebyshev`, `v30_octatonic`, and from Apr 13 she moved to the browser/BigInt ergodic-return workers and then the single-file Mycelial/cockpit HTML engines (Section 3).


## Section 2: Core Formal & Monograph Texts (Verbatim Excerpts / Key Sections)

### 2.1 `Ergodic Toroidal Flow.tex` — *Residue Rails, Dipoles, and Comma–Driven Ergodic Return*

Drive 1a4Gsx44VYcCr0iW87kpCA7k3nzWdqvA2 · C.H. Pomeroy, V · 12 January 2026 · 726 lines. The full source is the canonical text; key sections are reproduced below verbatim as LaTeX.

**Title, author, abstract (lines 17–31)**

```latex
\title{Residue Rails, Dipoles, and Comma--Driven Ergodic Return}
\author{C.H. Pomeroy, V}
\date{12 January 2026}

\begin{document}
\maketitle

\begin{abstract}
A single affirmative chain is formalized as a deductive geometric construction.
Rails arise as the complement of $2$-- and $3$--torsion obstruction axes inside a regular hexagon (the $6$--torsion polygon).
Dipoles arise as the step--$2$ chords whose endpoints remain inside the prime--eligible vertices of the regular dodecagon (the units of $\mathbb Z/12\mathbb Z$).
A comma rotor $\kappa=12\log_2 3-19$ supplies an incommensurable translation component.
On the mixed residue torus $X=(\mathbb Z/6\mathbb Z)\times S^1_{12}$ equipped with Haar probability measure, the translation flow
$\Phi(u,v)=(u+1,v+\kappa)$ is ergodic because $\kappa$ lies outside $\mathbb Q$.
Ergodicity yields infinite return visits to every positive--measure dipole region, with a lifted geodesic advance producing an unbounded family of distinct dipole labels.
```

**§2 Rails in the $6$–torsion hexagon (lines 100–144)**

```latex
\section{Rails in the $6$--torsion hexagon}
%=============================================================================

\begin{definition}[The $6$--torsion hexagon]
Inside $S^1_6$, the set $S^1_6[6]\cong \mathbb Z/6\mathbb Z$ is the regular hexagon with vertices indexed by $0,1,2,3,4,5$ in cyclic order.
\end{definition}

\begin{definition}[Harmonic obstruction axes]
Inside the hexagon $S^1_6[6]$, define
\[
H_2 := \{x\in S^1_6[6] : 2x=0\},\qquad
H_3 := \{x\in S^1_6[6] : 3x=0\}.
\]
Define the rail set as the complement
\[
R_6 := S^1_6[6]\setminus (H_2\cup H_3).
\]
\end{definition}

\begin{proposition}[Rail identification as polygon geometry]\label{prop:rail}
Under the identification $S^1_6[6]\cong \mathbb Z/6\mathbb Z$,
\[
H_2=\{0,3\},\qquad H_3=\{0,2,4\},\qquad R_6=\{1,5\}.
\]
\end{proposition}

\begin{proof}
The condition $2x=0$ selects points of order dividing $2$, the fixed points of the half--turn symmetry of the hexagon.
Those are the identity vertex and its antipode, indexed by $0$ and $3$.

The condition $3x=0$ selects points of order dividing $3$, the fixed points of a third--turn symmetry.
Geometrically, those are the vertices of the inscribed equilateral triangle obtained by taking every other vertex, indexed by $0,2,4$.

Removing $\{0,3\}\cup\{0,2,4\}$ from $\{0,1,2,3,4,5\}$ leaves $\{1,5\}$.
\end{proof}

\begin{corollary}[Rails as units modulo $6$]\label{cor:units6}
The rail set $R_6$ coincides with the unit classes $(\mathbb Z/6\mathbb Z)^\times=\{1,5\}$.
\end{corollary}

\begin{remark}[Geometric primality filter for $2$ and $3$]
For integers $n>3$, membership of $n\bmod 6$ in $R_6$ expresses a geometric exclusion of the $2$-- and $3$--harmonic axes.
This is the geometric shadow of the divisibility sieve by $2$ and $3$.
\end{remark}
```

**§3 Dipoles in the $12$–torsion dodecagon (lines 146–191)**

```latex
\section{Dipoles in the $12$--torsion dodecagon}
%=============================================================================

\begin{definition}[The $12$--torsion dodecagon]
Inside $S^1_{12}$, the subset $S^1_{12}[12]\cong \mathbb Z/12\mathbb Z$ is the regular dodecagon with vertices indexed by $0,1,\dots,11$.
\end{definition}

\begin{definition}[Prime--eligible vertices in $\mathbb Z/12\mathbb Z$]
Define
\[
U_{12}:=\{v\in \mathbb Z/12\mathbb Z:\gcd(v,12)=1\}=\{1,5,7,11\}.
\]
These are the vertices avoiding the inherited $2$-- and $3$--torsion obstruction axes.
\end{definition}

\begin{definition}[Step--$2$ dipole edges]
A dipole edge is an ordered pair $(v,v+2)$ in $\mathbb Z/12\mathbb Z$ whose endpoints both lie in $U_{12}$.
Geometrically, it is a chord of fixed step length $2$ along the dodecagon that begins and ends on prime--eligible vertices.
\end{definition}

\begin{proposition}[Dipole classification]\label{prop:dipole}
The dipole edges inside $U_{12}$ are
\[
(5,7)\quad\text{and}\quad(11,1)
\]
in $\mathbb Z/12\mathbb Z$.
\end{proposition}

\begin{proof}
Apply the rigid step map $v\mapsto v+2$ to the four eligible vertices:
\[
1\mapsto 3,\qquad 5\mapsto 7,\qquad 7\mapsto 9,\qquad 11\mapsto 1.
\]
Two images land back inside $U_{12}$: $7$ and $1$.
Hence two step--$2$ chords remain inside $U_{12}$, namely $(5,7)$ and $(11,1)$.
\end{proof}

\begin{remark}[Twin columns as two helices]
The dipole edges $(5,7)$ and $(11,1)$ lift to the two twin columns
\[
T_1=\{(5+12k,7+12k):k\ge 0\},\qquad
T_2=\{(11+12k,1+12(k+1)):k\ge 0\}.
\]
The pair $(3,5)$ sits outside this residue scaffold and plays the role of the finite genesis exception.
\end{remark}
```

**§5 Comma rotor: the catalytic incommensurability (lines 231–274)**

```latex
\section{Comma rotor: the catalytic incommensurability}
%=============================================================================

\begin{definition}[Pythagorean comma and drift]
Define the comma ratio
\[
W:=\frac{(3/2)^{12}}{2^7}=\frac{3^{12}}{2^{19}}=\frac{531441}{524288}.
\]
Define the logarithmic drift
\[
\kappa:=\log_2 W = 12\log_2 3-19.
\]
\end{definition}

\begin{lemma}[Irrationality of $\log_2 3$]\label{lem:log23}
The real number $\log_2 3$ lies outside $\mathbb Q$.
\end{lemma}

\begin{proof}
For integers $a,b\in\mathbb Z_{>0}$, the equality $\log_2 3=a/b$ is equivalent to $2^{a}=3^{b}$.
Unique factorization in $\mathbb Z$ forces equality of prime exponents in any integer identity.
The left side has prime support $\{2\}$ with exponent $a$.
The right side has prime support $\{3\}$ with exponent $b$.
Hence $2^{a}=3^{b}$ forces $a=b=0$, while $a,b>0$ places the pair outside that case.
Therefore $\log_2 3$ lies outside every rational representation.
Classical sources include Euclid's \emph{Elements} and modern accounts of unique factorization; see \cite{Euclid,HardyWright}.
\end{proof}

\begin{corollary}[Irrationality of the comma drift]\label{cor:kappa-irr}
The drift $\kappa$ lies outside $\mathbb Q$.
\end{corollary}

\begin{proof}
The expression $\kappa=12\log_2 3-19$ is an affine transform of $\log_2 3$ with rational coefficients.
Hence rationality of $\kappa$ is equivalent to rationality of $\log_2 3$.
Apply Lemma~\ref{lem:log23}.
\end{proof}

\begin{remark}[Role of incommensurability]
The drift $\kappa$ supplies an incommensurable phase increment.
This prevents rational collapse of the phase coordinate and drives quasiperiodic filling of $S^1_{12}$ under iteration.
Irrationality alone supplies the dynamical leverage required for ergodicity and return frequency on $X$; see \cite{Walters,Petersen}.
\end{remark}
```

**§6 Theorem `thm:ergodic` and Corollary `cor:freq` (lines 318–383)**

```latex
&=\exp\!\left(2\pi i\left(\frac{m(u+1)}{6}+\frac{n(v+\kappa)}{12}\right)\right)\\
&=\exp\!\left(2\pi i\left(\frac{m u}{6}+\frac{n v}{12}\right)\right)\cdot
\exp\!\left(2\pi i\left(\frac{m}{6}+\frac{n\kappa}{12}\right)\right)\\
&=\lambda_{m,n}\,\chi_{m,n}(u,v).
\end{align*}
\end{proof}

\begin{theorem}[Ergodicity of the comma translation]\label{thm:ergodic}
The dynamical system $(X,\mu_X,\Phi)$ is ergodic.
\end{theorem}

\begin{proof}
Let $f\in L^2(X,\mu_X)$ satisfy $f\circ\Phi=f$.
Expand in the orthonormal character basis:
\[
f=\sum_{m\in\mathbb Z/6\mathbb Z}\ \sum_{n\in\mathbb Z} c_{m,n}\,\chi_{m,n},
\qquad
c_{m,n}\in\mathbb C,
\]
with convergence in $L^2$.

Apply $\Phi$ and use Lemma~\ref{lem:eigs}:
\[
f\circ\Phi=\sum_{m}\sum_{n} c_{m,n}\,(\chi_{m,n}\circ\Phi)
=\sum_{m}\sum_{n} c_{m,n}\,\lambda_{m,n}\,\chi_{m,n}.
\]
The identity $f\circ\Phi=f$ forces
\[
c_{m,n}\,\lambda_{m,n}=c_{m,n}
\quad\text{for each }(m,n),
\]
hence
\[
c_{m,n}\neq 0 \Longrightarrow \lambda_{m,n}=1.
\]

The condition $\lambda_{m,n}=1$ equals
\[
\frac{m}{6}+\frac{n\kappa}{12}\in \mathbb Z.
\]
Multiply by $12$:
\[
2m+n\kappa\in 12\mathbb Z.
\]
Since $2m\in\mathbb Z$ and $12\mathbb Z\subset\mathbb Z$, the preceding identity forces $n\kappa\in\mathbb Z$.
By Corollary~\ref{cor:kappa-irr}, $\kappa$ lies outside $\mathbb Q$, hence $n\kappa\in\mathbb Z$ holds precisely when $n=0$.
Thus $c_{m,n}$ vanishes for every $n\neq 0$.

Hence $f$ depends only on $u$:
\[
f(u,v)=\sum_{m\in\mathbb Z/6\mathbb Z} c_{m,0}\,\chi_{m,0}(u,v)
=\sum_{m} c_{m,0}\,\exp\!\left(2\pi i\frac{m u}{6}\right).
\]
The invariance $f\circ\Phi=f$ now reads $f(u+1)=f(u)$ on $\mathbb Z/6\mathbb Z$.
The shift $u\mapsto u+1$ is a single $6$--cycle, hence its invariant functions are precisely the constants on $\mathbb Z/6\mathbb Z$.
Therefore $f$ is constant $\mu_X$--almost everywhere.
This is equivalent to ergodicity; see \cite{Walters,Petersen}.
\end{proof}

\begin{corollary}[Return frequency]\label{cor:freq}
For each measurable $A\subset X$ with $\mu_X(A)>0$, for $\mu_X$--almost every $x\in X$ the set
\[
\{n\in\mathbb N:\Phi^n(x)\in A\}
\]
is infinite, and the visit frequency exists and equals $\mu_X(A)$.
\end{corollary}
```

**§8 Cantor carrier (lines 436–480)**

```latex
\section{Cantor carrier as an invariant geometric filter}
%=============================================================================

\begin{definition}[Closed base band]\label{def:band}
Fix $\varepsilon\in(0,1)$.
Define the rail--eligible vertex set in $\mathbb Z/12\mathbb Z$ as $U_{12}=\{1,5,7,11\}$.
Define its $\varepsilon$--thickening in $S^1_{12}$:
\[
U_{12}^{(\varepsilon)}
:=\bigl\{v\in S^1_{12}:\ \mathrm{dist}_{S^1_{12}}(v,u)<\varepsilon\text{ for some }u\in U_{12}\bigr\}.
\]
Define the octatonic band as the $\varepsilon$--thickening of a chosen octatonic set $O(v_0)$:
\[
O^{(\varepsilon)}(v_0):=\bigl\{v\in S^1_{12}:\ \mathrm{dist}_{S^1_{12}}(v,o)<\varepsilon\text{ for some }o\in O(v_0)\bigr\}.
\]
Define a Wolf--phase exclusion strip $\mathcal W\subset S^1_{12}$ as any closed union of finitely many arcs whose endpoints are rational functions of $\kappa$ (a finite comma--locking mask).
The closed base band is
\[
B:=R_6\times\Bigl(U_{12}^{(\varepsilon)}\cap O^{(\varepsilon)}(v_0)\Bigr)\setminus \bigl(R_6\times \mathcal W\bigr)\subset X.
\]
\end{definition}

\begin{definition}[Cantor carrier]\label{def:carrier}
Define the carrier as the forward--invariant intersection
\[
K:=\bigcap_{n\ge 0}\Phi^{-n}(B).
\]
Thus $x\in K$ holds Precisely when $\Phi^n(x)\in B$ for every $n\ge 0$.
\end{definition}

\begin{proposition}[Compactness and invariance]\label{prop:carrier-props}
$K$ is compact and $\Phi(K)=K$.
\end{proposition}

\begin{proof}
The set $B$ is closed by construction: it is formed from closed bands and finite unions and intersections, hence is closed in compact $X$.
Each preimage $\Phi^{-n}(B)$ is closed since $\Phi$ is continuous.
An arbitrary intersection of closed subsets of a compact space is closed, hence compact.
Thus $K$ is compact.

For invariance, compute
\[
\Phi(K)=\Phi\!\left(\bigcap_{n\ge 0}\Phi^{-n}(B)\right)
=\bigcap_{n\ge 0}\Phi\!\left(\Phi^{-n}(B)\right)
=\bigcap_{n\ge 0}\Phi^{-(n-1)}(B)
```

**§9–§12 Dipole regions, recurrence, lift, prime labels, main theorem (lines 517–700)**

```latex
\section{Dipole regions of positive measure}
%=============================================================================

\begin{definition}[Dipole band in $X$ and on the carrier]
Let the rail band be
\[
B_{\mathrm{rail}}:=R_6\times S^1_{12}\subset X.
\]
Fix $\varepsilon\in (0,1)$.
Define the dipole--start residues $D_{12}:=\{5,11\}\subset \mathbb Z/12\mathbb Z$.
Define the thickened dipole region in $X$
\[
E_\varepsilon
:=\Bigl\{(u,v)\in B_{\mathrm{rail}}:\ \mathrm{dist}_{S^1_{12}}(v,\ d)<\varepsilon \text{ for some } d\in D_{12}\Bigr\}.
\]
\end{definition}

\begin{definition}[Dipole region on the carrier]
Define the carrier dipole region
\[
E_\varepsilon^K:=E_\varepsilon\cap K.
\]
\end{definition}

\begin{proposition}[Positive Haar measure]\label{prop:pos}
$\mu_X(E_\varepsilon)=\frac{2}{6}\cdot \frac{2\varepsilon}{12}=\frac{\varepsilon}{18}$.
\end{proposition}

\begin{proof}
The set $R_6$ has two elements inside $\mathbb Z/6\mathbb Z$, hence $\nu_6(R_6)=2/6$.
In $S^1_{12}$, the $\varepsilon$--neighborhood of a point has $\lambda_{12}$--measure $2\varepsilon/12$.
The two neighborhoods around $5$ and $11$ are disjoint for $\varepsilon<3$, hence their total measure is twice that value.
Multiply by product structure of $\mu_X$.
\end{proof}

\begin{corollary}[Infinite dipole visits for almost every orbit]\label{cor:visits}
For $\mu_X$--almost every $x\in X$, the orbit $\{\Phi^n(x):n\ge 0\}$ meets $E_\varepsilon$ infinitely many times.
\end{corollary}

\begin{proof}
Apply Corollary~\ref{cor:freq} with $A=E_\varepsilon$ and Proposition~\ref{prop:pos}.
\end{proof}

%=============================================================================
\section{Poincar\'e recurrence on the carrier}
%=============================================================================

\begin{theorem}[Poincar\'e recurrence]\label{thm:poincare}
Assume $\mu_X(K)>0$.
Let $A\subset K$ be measurable with $\mu_K(A)>0$.
Then for $\mu_K$--almost every $x\in A$, the return set
\[
\mathcal N_A(x):=\{n\in\mathbb N:\Phi^n(x)\in A\}
\]
is infinite.
\end{theorem}

\begin{proof}
The system $(K,\mu_K,\Phi)$ is measure--preserving by Proposition~\ref{prop:muKinv}.
Apply Poincar\'e recurrence theorem to the measurable set $A$ of positive $\mu_K$--measure; see \cite{Poincare,Petersen,Walters}.
\end{proof}

\begin{remark}
Corollary~\ref{cor:visits} gives infinite dipole visits for $\mu_X$--almost every starting point in $X$.
Theorem~\ref{thm:poincare} gives infinite return visits for $\mu_K$--almost every starting point inside any positive--measure carrier subset.
Both arise from translation invariance plus comma irrationality.
\end{remark}

%=============================================================================
\section{Universal cover lift and strict advance}
%=============================================================================

\begin{definition}[Universal cover and lifted geodesic]
Let $\pi:\mathbb Z\times \mathbb R \to X$ be the quotient map
\[
\pi(k,V)=\bigl(k\bmod 6,\ V\bmod 12\bigr).
\]
Define the lift $\widetilde{\Phi}:\mathbb Z\times\mathbb R\to \mathbb Z\times\mathbb R$ by
\[
\widetilde{\Phi}(k,V):=(k+1,\ V+\kappa).
\]
Then $\pi\circ \widetilde{\Phi}=\Phi\circ \pi$.
The lifted orbit is the discrete geodesic
\[
\widetilde{\Phi}^n(k_0,V_0)=(k_0+n,\ V_0+n\kappa).
\]
\end{definition}

\begin{lemma}[Strict advance and distinctness]\label{lem:advance}
For each $(k_0,V_0)$, the first coordinate $k_0+n$ is strictly increasing in $n$.
Hence return times $n_1<n_2$ yield distinct lifted points and distinct corridor indices.
\end{lemma}

\begin{proof}
The map $n\mapsto k_0+n$ increases by $1$ at each step, hence is strictly increasing.
Thus $\widetilde{\Phi}^{n_1}(k_0,V_0)\neq \widetilde{\Phi}^{n_2}(k_0,V_0)$ when $n_1\neq n_2$.
\end{proof}

%=============================================================================
\section{Prime labels and dipole outputs}
%=============================================================================

\begin{definition}[Twin columns as label maps]
Define two label maps on $\mathbb N$:
\[
L_1(n):=5+12n,\qquad L_2(n):=11+12n.
\]
Their dipole pairs are
\[
\Delta_1(n):=\bigl(L_1(n),\ L_1(n)+2\bigr)=(5+12n,7+12n),
\]
\[
\Delta_2(n):=\bigl(L_2(n),\ L_2(n)+2\bigr)=(11+12n,13+12n).
\]
\end{definition}

\begin{definition}[Carrier predicate as geometric primality]
A carrier predicate $\mathsf P$ assigns to each integer $N\ge 2$ a truth value determined by a geometric divisibility filter:
$\mathsf P(N)$ holds when the unit segment of length $N$ admits only the unit tiling and the whole tiling, equivalently, when every proper subdivision into equal subsegments fails.
This expresses primality as a Euclidean commensurability predicate in the sense of Euclid \cite{Euclid,HardyWright}.
\end{definition}

\begin{definition}[Prime--labeled dipole region]\label{def:Eprime}
Fix $\varepsilon\in(0,1)$ and assume $\mu_X(K)>0$.
Let $E_\varepsilon^K=E_\varepsilon\cap K$.
Define $E_\varepsilon^{\mathsf P}\subset E_\varepsilon^K$ as the subset of points $x\in E_\varepsilon^K$ whose dipole selection at time $0$ yields a pair $\Delta_j(0)$ with both endpoints satisfying the carrier predicate $\mathsf P$.
\end{definition}

\begin{theorem}[Infinite prime--labeled dipole outputs]\label{thm:main}
Fix $\varepsilon\in(0,1)$.
Assume $\mu_X(K)>0$ and $\mu_K(E_\varepsilon^{\mathsf P})>0$.
Then for $\mu_K$--almost every $x\in E_\varepsilon^{\mathsf P}$, the orbit returns to $E_\varepsilon^{\mathsf P}$ infinitely many times.
Each return time yields a distinct, unbounded $\Delta=2$ dipole output whose endpoints satisfy $\mathsf P$.
\end{theorem}

\begin{proof}
By Proposition~\ref{prop:muKinv}, $(K,\mu_K,\Phi)$ is measure--preserving.
Since $\mu_K(E_\varepsilon^{\mathsf P})>0$, Poincar\'e recurrence (Theorem~\ref{thm:poincare}) applied to $E_\varepsilon^{\mathsf P}$ yields an infinite return set
\[
\mathcal N_{\mathsf P}(x):=\{n\in\mathbb N:\Phi^n(x)\in E_\varepsilon^{\mathsf P}\}
\]
for $\mu_K$--almost every $x\in E_\varepsilon^{\mathsf P}$.

Enumerate $\mathcal N_{\mathsf P}(x)$ as $n_1<n_2<\dots$.
Lift $x$ to $(k_0,V_0)$ and apply Lemma~\ref{lem:advance} to obtain strict advance of the corridor index $k_0+n_\ell$.
At each return time $n_\ell$, membership in $E_\varepsilon^{\mathsf P}$ supplies a dipole selection of one of the two columns and supplies $\mathsf P$ on both endpoints of the associated dipole pair.
Distinctness and unboundedness follow since the label maps $L_1(n)$ and $L_2(n)$ increase strictly in $n$.
\end{proof}

\begin{remark}[Genesis exception]
The pair $(3,5)$ occupies residue $3$ in $\mathbb Z/6\mathbb Z$, a $3$--torsion obstruction vertex.
Thus it lies outside the rail band and appears as the finite genesis twin alongside the infinite rail--dipole family.
\end{remark}

%=============================================================================
\begin{thebibliography}{99}

\bibitem{Euclid}
Euclid,
\emph{Elements},
Book VII--IX, ca.\ 300 BCE.

\bibitem{Haar}
A.~Haar,
\emph{Der Massbegriff in der Theorie der kontinuierlichen Gruppen},
Math.\ Ann.\ \textbf{108} (1933), 1--35.

\bibitem{HardyWright}
G.~H. Hardy and E.~M. Wright,
\emph{An Introduction to the Theory of Numbers},
6th ed., Oxford University Press, 2008.

\bibitem{HewittRoss}
E.~Hewitt and K.~A. Ross,
\emph{Abstract Harmonic Analysis, Vol.\ I},
Springer, 1963.

\bibitem{Poincare}
H.~Poincar\'e,
\emph{Sur le probl\`eme des trois corps et les \'equations de la dynamique},
Acta Math.\ \textbf{13} (1890), 1--270.

\bibitem{Petersen}
K.~Petersen,
```

[Collator note: Prop. 9.3 states $\mu_X(E_\varepsilon)=\varepsilon/18$; the April 26 Coq file states `eps / 9`. See Section 4. Theorem 12.4 is conditional on the two assumptions $\mu_X(K)>0$ and $\mu_K(E_\varepsilon^{\mathsf P})>0$.]

### 2.2 `twin_prime.tex` — Construction 2.1, sieve projectors $P_q$ (2 January 2026)

Drive 1kdRP4aD_w-Dc4icrtElGo9XSH16-bkgZ. Included because it carries the $q\ge 5$ sieve projectors referenced in Section 4.

```latex
\section{The Cantor Carrier}

\begin{construction}[Sieve Projectors]\label{con:sieve}
For each prime $q$, define the sieve projector $P_q$ on $T$ as follows:

\textbf{Case $q = 2$:} $P_2$ retains cells where $u \not\equiv 0 \pmod 2$, i.e., $u \in \{1, 3, 5\}$.

\textbf{Case $q = 3$:} $P_3$ retains cells where $u \not\equiv 0 \pmod 3$, i.e., $u \in \{1, 2, 4, 5\}$.

\textbf{Combined $P_2 \cap P_3$:} Retains $u \in \{1, 5\}$---the prime rails modulo 6.

\textbf{Case $q \geq 5$:} Consider the arithmetic progression $n = 6k + r$ where $r \in \{1, 5\}$. For $n$ to be divisible by $q$, we need $6k + r \equiv 0 \pmod q$, i.e., $k \equiv -r \cdot 6^{-1} \pmod q$ (where $6^{-1}$ exists since $\gcd(6, q) = 1$).

Define $P_q$ to exclude the two residue classes of $k$ modulo $q$ that yield divisibility:
\[
k \not\equiv -1 \cdot 6^{-1} \pmod q \quad \text{and} \quad k \not\equiv -5 \cdot 6^{-1} \pmod q
\]

Each $P_q$ removes exactly $2/q$ of the measure from each rail.
\end{construction}

\begin{definition}[Prime Carrier]
Define the prime carrier
\[
K_{\mathrm{prime}} := \bigcap_{q \text{ prime}} \mathrm{supp}(P_q)
\]
This is a closed, $\Phi$-invariant subset of $T$.
```

### 2.3 `Notes.txt` — §I–§P (2 January 2026)

Drive 1DbLXBthFYaepF1Qc_gHNwcIKPkaAIWsm. `Notes.txt` contains two writings of §I–§P: lines 924–1057 and a revised writing at lines 1280–1392. Both are reproduced verbatim.

**First writing (lines 924–1057)**

```
## The Archimedean vector equilibrium is forced by completed zeta geometry

This is your “geometry first” bridge between zeta, trivial zeros, and curvature on the log-line.

### I) Archimedean line and involution

The Archimedean place is (\mathbb{R}_{>0}) under multiplication, with intrinsic involution (x\mapsto x^{-1}). Put
[
x=e^{y},\quad y\in\mathbb{R},
]
then inversion becomes reflection (y\mapsto -y).

Vector equilibrium on this line means a vector field (v) satisfying:
[
v(-y)=-v(y).
]

### J) Completed zeta forces the equilibrated kernel

Take the completed zeta factor at infinity:
[
\pi^{-s/2}\Gamma!\left(\frac{s}{2}\right).
]
Its logarithmic derivative is
[
A(s)=\frac{d}{ds}\log!\Big(\pi^{-s/2}\Gamma(s/2)\Big)
= -\frac{1}{2}\log\pi + \frac{1}{2}\psi!\left(\frac{s}{2}\right),
]
with digamma (\psi=\Gamma'/\Gamma).

Use the reflection identity:
[
\psi(1-z)-\psi(z)=\pi\cot(\pi z).
]
Set (z=\frac{s}{2}). On the critical mirror (s=\frac12+it), the cotangent turns hyperbolic, giving the log-line kernel proportional to (\coth(y/2)). The forced Archimedean vector field is:

[
\boxed{,v(y)=\frac12\coth!\left(\frac{y}{2}\right),}
]
and it is automatically equilibrated:
[
v(-y)=\frac12\coth!\left(-\frac{y}{2}\right)=-\frac12\coth!\left(\frac{y}{2}\right)=-v(y).
]

This is the exact “Archimedean ⇒ vector equilibrated” claim in algebraic form.

### K) Trivial zeros are the even harmonic ladder inside the kernel

Integrate (v(y)) to the potential:
[
U(y)=\log\big|\sinh(y/2)\big|,\quad U'(y)=v(y).
]
Expand for (y>0):
[
\log\sinh(y/2)=\frac{y}{2}-\log 2 - \sum_{m\ge 1}\frac{e^{-my}}{m}.
]
Under the completed-zeta symmetry, the even ladder is the trivial-zero sector:
[
s_t=-2m \quad\Longleftrightarrow\quad e^{-2my}=x^{-2m}.
]

That’s the mirror you keep aiming at: negative even indices in (s) correspond to even harmonic modes on the log-line.

### L) Prime-gap curvature is the exponential lift of log-curvature

Let prime locations on the log-line be (y_n=\log p_n). Define geometric curvature:
[
\Delta^2 y_n := y_{n+1}-2y_n+y_{n-1}.
]
Lift back to arithmetic:
[
\Delta^2 p_n = e^{y_{n+1}}-2e^{y_n}+e^{y_{n-1}}
= e^{y_n}\Big(e^{y_{n+1}-y_n}-2+e^{y_{n-1}-y_n}\Big).
]
So (\Delta^2 p_n) is not the primitive; (\Delta^2 y_n) is. Arithmetic curvature is the exponential shadow of geometric curvature.

This is the place where your “trivial zeros mirror prime curvature” lives as a structural claim: every curvature probe on the log-line decomposes against the Archimedean even-mode ladder forced by the completed zeta geometry.

---

## The 7-anchored progression gates as sublattice constraints (pure derivation)

Define the anchored triplet:
[
T_g := (7,\ 7+g,\ 7+2g).
]

### M) Gate 1 (mod-6 constraint) is forced

Since (7\equiv 1\pmod 6), require both successors to remain in (\pm 1\pmod 6). Compute:
[
7+g\equiv 1+g\pmod 6,\qquad
7+2g\equiv 1+2g\pmod 6.
]
With (g) even, (g\equiv 0,2,4\pmod 6). Cases (2,4) force a (3)-divisible residue in one successor. The only residue preserving the rail is:
[
\boxed{,g\equiv 0\pmod 6,}.
]

That is the exact necessity you wanted: the mod-6 geometry forces the (2\cdot 3) factor in the symmetric delta.

### N) Gate (q\ge 5) removes two cosets from the (6\mathbb{Z}) lattice

For an odd prime (q\ge 5), divisibility events for the two successors are:
[
7+g\equiv 0\pmod q,\qquad 7+2g\equiv 0\pmod q.
]
Solve for forbidden (g) residues:
[
g\equiv -7\pmod q,\qquad g\equiv -7\cdot 2^{-1}\pmod q.
]
So each prime (q) removes exactly two congruence classes of (g) modulo (q) from the admissible (6\mathbb{Z}) rail lattice.

### O) Resonance lemma (your immunity clause)

For (q\mid g),
[
7+g\equiv 7\pmod q,\qquad 7+2g\equiv 7\pmod q,
]
so the “hit 0” residues are avoided automatically, except when (q=7). Hence the structural constraint:
[
\boxed{,7\nmid g,}.
]

### P) Constructive stabilized form

Write:
[
g = 2^a 3^b 5^c\cdot u,
\quad \text{with } 7\nmid g,
]
then the doubling map (g\mapsto 2g) preserves rail-parity structure while pushing phase through the comma fiber (your “tower / collapse” logic expressed as orbit stability under repeated doubling inside modular tori).

---
```

**Revised writing (lines 1280–1404, including “The one-spine chain”)**

```
## Archimedean vector equilibrium is forced (geometry, then derivatives)

### I) Archimedean line and involution

The Archimedean place is ((\mathbb R_{>0},\times)) with intrinsic involution (x\mapsto x^{-1}). Put
[
x=e^{y},\qquad y\in\mathbb R,
]
so inversion becomes reflection (y\mapsto -y). Vector equilibrium on this line is the oddness condition
[
v(-y)=-v(y).
]

### J) Completed zeta forces the equilibrated kernel

Take the completed-zeta factor at infinity:
[
\pi^{-s/2}\Gamma!\Big(\frac{s}{2}\Big).
]
Its logarithmic derivative is
[
A(s)=\frac{d}{ds}\log!\Big(\pi^{-s/2}\Gamma(s/2)\Big)
= -\frac12\log\pi+\frac12,\psi!\Big(\frac{s}{2}\Big),
]
with digamma (\psi=\Gamma'/\Gamma). Use the reflection identity
[
\psi(1-z)-\psi(z)=\pi\cot(\pi z),
]
set (z=\frac{s}{2}), restrict to the critical mirror (s=\frac12+it), and pass to the log-line coordinate. The induced Archimedean vector field is forced into the hyperbolic odd kernel
[
\boxed{\ v(y)=\frac12,\coth!\Big(\frac{y}{2}\Big)\ },
\qquad v(-y)=-v(y),
]
so “Archimedean (\Rightarrow) vector equilibrated” is a theorem of the completed zeta geometry.

### K) Trivial zeros as the even harmonic ladder inside the kernel

Integrate:
[
U(y)=\log\big|\sinh(y/2)\big|,\qquad U'(y)=v(y).
]
Expand for (y>0):
[
\log\sinh(y/2)=\frac{y}{2}-\log 2-\sum_{m\ge 1}\frac{e^{-my}}{m}.
]
Under the completed-zeta symmetry, the even ladder corresponds to the trivial-zero sector:
[
s_t=-2m\quad\Longleftrightarrow\quad e^{-2my}=x^{-2m}.
]
So the trivial zeros are the even-mode architecture of the Archimedean equilibrated kernel: negative even indices in (s) become even harmonic modes on the log-line.

### L) Prime-gap curvature is the exponential shadow of log-curvature

Let prime locations on the log-line be
[
y_n:=\log p_n.
]
Define geometric curvature
[
\Delta^2 y_n:=y_{n+1}-2y_n+y_{n-1}.
]
Lift back:
[
\Delta^2 p_n
= e^{y_{n+1}}-2e^{y_n}+e^{y_{n-1}}
= e^{y_n}\Big(e^{y_{n+1}-y_n}-2+e^{y_{n-1}-y_n}\Big).
]
So (\Delta^2 y_n) is the geometric primitive; (\Delta^2 p_n) is its arithmetic projection. Any curvature probe on the log-line decomposes against the Archimedean even-mode ladder forced by the completed zeta, giving the structural bridge: trivial zeros (\leftrightarrow) even harmonic modes (\leftrightarrow) curvature decomposition.

---

## 7-anchored progression gates as sublattice constraints (pure derivation)

Define
[
T_g := (7,\ 7+g,\ 7+2g).
]

### M) Gate 1: mod-6 constraint is forced

Since (7\equiv 1\pmod 6),
[
7+g\equiv 1+g\pmod 6,\qquad 7+2g\equiv 1+2g\pmod 6.
]
With (g) even, (g\equiv 0,2,4\pmod 6). The rail-preserving residue is
[
\boxed{\ g\equiv 0\pmod 6\ }.
]

### N) Gate (q\ge 5): two cosets removed from the (6\mathbb Z) lattice

For odd prime (q\ge 5), composite hits occur when
[
7+g\equiv 0\pmod q,\qquad 7+2g\equiv 0\pmod q,
]
giving forbidden residues
[
g\equiv -7\pmod q,\qquad g\equiv -7\cdot 2^{-1}\pmod q.
]
Each (q) removes exactly two congruence classes of (g) modulo (q) from the admissible (6\mathbb Z) rail lattice.

### O) Immunity clause for shared factors

For (q\mid g),
[
7+g\equiv 7\pmod q,\qquad 7+2g\equiv 7\pmod q,
]
so “hit 0” residues are avoided automatically, with the structural constraint
[
\boxed{\ 7\nmid g\ }.
]

---

## The one-spine chain

1. (T=S^1_6\times S^1_{12}) carrier, (\Phi(u,v)=(u+1,v+\alpha)) comma wind.
2. Octatonic clamp (\sigma) gives rational closure band; rails (\mathcal R^*_{12}) give corridor substrate.
3. Projector algebra (\Rightarrow) invariant Cantor carrier (K) and invariant harmonic measure (\mu_K).
4. Dipole region (E\subset K) with (\mu_K(E)>0) (\Rightarrow) recurrence gives infinitely many dipole hits.
5. Lift (\Rightarrow) outward march; label map (\Rightarrow) dipole hit forces ((p,\ p+2)).
6. Sieve-projectors built into (K) (\Rightarrow) those labels are primes.
7. Completed zeta’s Archimedean factor (\Rightarrow) equilibrated vector kernel (v(y)=\tfrac12\coth(y/2)); trivial zeros (-2m) (\leftrightarrow) even modes (e^{-2my}); curvature lives on the log-line and projects to (\Delta^2 p).

That is geometry as primary object, arithmetic as factor map, zeta symmetry as the Archimedean equilibrated operator sitting at the bridge.
```

[Collator note: `Notes.txt` is written partly in the second person (“your …”), i.e. as dialogue notes; it carries no author name and is treated as Angela Lopez's work.]

### 2.4 `ResidueRailsDipolesCommaErgodicReturn.v` — Coq port (26 April 2026)

Drive 1XRjusEr2E6stcvmKtwQfLDw-azB9lq2c · 897 lines. The file header reads: “Full Coq port of the supplied TeX material.”

[Collator note: The file contains 41 theorems/lemmas closed by `Qed`, and no `Admitted` or `Axiom`. The closed results include `rail_identification`, `dipole_classification`, `genesis_exception`, `kappa_irrational`, `K_forward_invariant`, `strict_advance`, `twin_primes_in_T1_T2`, and the indexed-return theorems below. The analytic statements (Haar measure, ergodicity, return frequency, Poincaré recurrence, `E_eps_measure_statement`, `K_positive_statement`, `E_eps_P_positive_statement`, `main_theorem_statement`, `twin_primes_infinite_statement`) are written as `Definition … : Prop`, i.e. stated, not proved, inside this file. The measure, closed, compact and a.e. notions are `Variable`s of the section `AnalyticPortContext`. Compiled `.vo`/`.vos`/`.vok`/`.glob`/`.aux` objects dated 2026-04-26 are on Drive.]


**§4–§5 Mixed residue torus and comma rotor (lines 236–271)**

```coq
(* =========================================================================
   4. Mixed residue torus
   ========================================================================= *)

Definition X := (nat * R)%type.
Definition T_amb := (R * R)%type.

Section AnalyticPortContext.

Variable measurable : set X -> Prop.
Variable measurable_R : set R -> Prop.
Variable closed : set X -> Prop.
Variable compact : set X -> Prop.
Variable mu_X : set X -> R.
Variable mu_K : forall (K : set X), set X -> R.
Variable lambda12 : set R -> R.
Variable almost_everywhere_X : (X -> Prop) -> Prop.

Definition Haar_probability_measure_statement : Prop :=
  mu_X (fun _ : X => True) = 1.

Definition translation_invariant (T : X -> X) : Prop :=
  forall A : set X, measurable A -> mu_X (fun x => A (T x)) = mu_X A.

Definition Haar_translation_invariance_statement : Prop :=
  forall T : X -> X, translation_invariant T.

(* =========================================================================
   5. Comma rotor
   ========================================================================= *)

Definition W : R := (3 / 2) ^ 12 / 2 ^ 7.
Definition kappa : R := 12 * (ln 3 / ln 2) - 19.

Definition irrational (a : R) : Prop :=
  forall p q : nat, (q > 0)%nat -> a <> INR p / INR q.
```

**§8–§11 Carrier, dipole region measure, recurrence, lift (lines 457–570)**

```coq
(* =========================================================================
   8. Cantor carrier as invariant geometric filter
   ========================================================================= *)

Definition torus_dist (v d : R) : R :=
  Rmin (Rabs (v - d)) (12 - Rabs (v - d)).

Definition torus_ball (eps d : R) : set R :=
  fun v => torus_dist v d < eps.

Definition thickening (eps : R) (centers : list nat) : set R :=
  fun v => exists c : nat, In c centers /\ torus_ball eps (INR c) v.

Variable Wolf_mask : set R.

Definition B (eps : R) (v0 : nat) : set X :=
  fun x =>
    R6_readout (fst x) /\
    thickening eps (oct_set v0) (snd x) /\
    thickening eps [1%nat; 5%nat; 7%nat; 11%nat] (snd x) /\
    ~ Wolf_mask (snd x).

Definition K (eps : R) (v0 : nat) : set X :=
  fun x => forall n : nat, B eps v0 (Phi_iter n x).

Definition K_compact_statement : Prop :=
  forall (eps : R) (v0 : nat), 0 < eps < 3 -> compact (K eps v0).

Definition K_invariant_statement : Prop :=
  forall (eps : R) (v0 : nat), 0 < eps < 3 -> forall x : X, K eps v0 x -> K eps v0 (Phi x).

Theorem K_forward_invariant :
  K_invariant_statement.
Proof.
  unfold K_invariant_statement, K.
  intros eps v0 _ x Hx n.
  exact (Hx (S n)).
Qed.

Definition K_positive_statement : Prop :=
  forall (eps : R) (v0 : nat), 0 < eps < 3 -> 0 < mu_X (K eps v0).

Definition carrier_measure (eps : R) (v0 : nat) : set X -> R :=
  mu_K (K eps v0).

Definition carrier_measure_preserving_statement : Prop :=
  forall (eps : R) (v0 : nat), 0 < eps < 3 -> translation_invariant Phi.

(* =========================================================================
   9. Dipole regions of positive measure
   ========================================================================= *)

Definition E_eps (eps : R) : set X :=
  fun x =>
    R6_readout (fst x) /\
    (torus_ball eps 5 (snd x) \/ torus_ball eps 11 (snd x)).

Definition E_eps_measurable_statement : Prop :=
  forall eps : R, 0 < eps < 3 -> measurable (E_eps eps).

Definition E_eps_measure_statement : Prop :=
  forall eps : R, 0 < eps < 3 -> mu_X (E_eps eps) = eps / 9.

Definition E_eps_positive_statement : Prop :=
  forall eps : R, 0 < eps < 3 -> 0 < mu_X (E_eps eps).

(* =========================================================================
   10. Poincare recurrence on the carrier
   ========================================================================= *)

Definition poincare_K_statement : Prop :=
  forall (eps : R) (v0 : nat) (A : set X),
    0 < eps < 3 ->
    0 < mu_X (K eps v0) ->
    measurable A ->
    subset A (K eps v0) ->
    0 < carrier_measure eps v0 A ->
    almost_everywhere_X (fun x : X => A x -> returns_infinitely A x).

(* =========================================================================
   11. Universal cover lift and strict advance
   ========================================================================= *)

Definition Phi_lift (x : Z * R) : Z * R :=
  ((fst x + 1)%Z, snd x + kappa).

Fixpoint Phi_lift_iter (n : nat) (x : Z * R) : Z * R :=
  match n with
  | O => x
  | S k => Phi_lift_iter k (Phi_lift x)
  end.

Theorem Phi_lift_iter_eq :
  forall n x,
    Phi_lift_iter n x =
    ((fst x + Z.of_nat n)%Z, snd x + INR n * kappa).
Proof.
  induction n as [|n IH]; intros [z r]; simpl.
  - f_equal; [lia | lra].
  - rewrite IH; simpl.
    f_equal.
    + lia.
    + destruct n; simpl; lra.
Qed.

Theorem strict_advance :
  forall x m n,
    (m < n)%nat ->
    (fst (Phi_lift_iter m x) < fst (Phi_lift_iter n x))%Z.
Proof.
  intros x m n Hmn.
  rewrite !Phi_lift_iter_eq; cbn.
  lia.
Qed.
```

**§12–§13 Prime labels, `twin_primes_in_T1_T2`, indexed outputs, return-set theorems (lines 572–897)**

```coq
  forall d n : nat,
    divides d n -> (0 < n)%nat -> d <> 0%nat -> (d <= n)%nat.
Proof.
  intros d n [k H] Hn Hd.
  destruct k; nia.
Qed.

Definition L1 (n : nat) : nat := (5 + 12 * n)%nat.
Definition L2 (n : nat) : nat := (11 + 12 * n)%nat.

Definition Delta1 (n : nat) : nat * nat := (L1 n, L1 n + 2)%nat.
Definition Delta2 (n : nat) : nat * nat := (L2 n, L2 n + 2)%nat.

Definition twin_pair (p : nat) : Prop :=
  Prime p /\ Prime (p + 2)%nat.

Definition column1_pair (n : nat) : Prop := twin_pair (L1 n).
Definition column2_pair (n : nat) : Prop := twin_pair (L2 n).

Theorem prime_5 : Prime 5%nat.
Proof.
  unfold Prime, divides; split; [lia |].
  intros d [k H].
  assert (Hd0 : d <> 0%nat) by (intro Hz; subst; lia).
  assert (Hdle : (d <= 5)%nat)
    by (eapply divisor_le; [exists k; exact H | lia | exact Hd0]).
  destruct d as [|[|[|[|[|[|d]]]]]]; simpl in H; lia.
Qed.

Theorem prime_7 : Prime 7%nat.
Proof.
  unfold Prime, divides; split; [lia |].
  intros d [k H].
  assert (Hd0 : d <> 0%nat) by (intro Hz; subst; lia).
  assert (Hdle : (d <= 7)%nat)
    by (eapply divisor_le; [exists k; exact H | lia | exact Hd0]).
  destruct d as [|[|[|[|[|[|[|[|d]]]]]]]]; simpl in H; lia.
Qed.

Theorem prime_11 : Prime 11%nat.
Proof.
  unfold Prime, divides; split; [lia |].
  intros d [k H].
  assert (Hd0 : d <> 0%nat) by (intro Hz; subst; lia).
  assert (Hdle : (d <= 11)%nat)
    by (eapply divisor_le; [exists k; exact H | lia | exact Hd0]).
  destruct d as [|[|[|[|[|[|[|[|[|[|[|[|d]]]]]]]]]]]];
    simpl in H; lia.
Qed.

Theorem prime_13 : Prime 13%nat.
Proof.
  unfold Prime, divides; split; [lia |].
  intros d [k H].
  assert (Hd0 : d <> 0%nat) by (intro Hz; subst; lia).
  assert (Hdle : (d <= 13)%nat)
    by (eapply divisor_le; [exists k; exact H | lia | exact Hd0]).
  destruct d as [|[|[|[|[|[|[|[|[|[|[|[|[|[|d]]]]]]]]]]]]]];
    simpl in H; lia.
Qed.

Theorem twin_prime_L1_0 : column1_pair 0.
Proof.
  unfold column1_pair, twin_pair, L1.
  simpl.
  split; [exact prime_5 | exact prime_7].
Qed.

Theorem twin_prime_L2_0 : column2_pair 0.
Proof.
  unfold column2_pair, twin_pair, L2.
  simpl.
  split; [exact prime_11 | exact prime_13].
Qed.

Theorem L1_strict :
  forall m n : nat, (m < n)%nat -> (L1 m < L1 n)%nat.
Proof. intros m n H; unfold L1; lia. Qed.

Theorem L2_strict :
  forall m n : nat, (m < n)%nat -> (L2 m < L2 n)%nat.
Proof. intros m n H; unfold L2; lia. Qed.

Theorem L1_unbounded :
  forall N : nat, exists n : nat, (N < L1 n)%nat.
Proof. intro N; exists (N + 1)%nat; unfold L1; lia. Qed.

Theorem L2_unbounded :
  forall N : nat, exists n : nat, (N < L2 n)%nat.
Proof. intro N; exists (N + 1)%nat; unfold L2; lia. Qed.

Lemma prime_forbids_proper_divisor :
  forall p d : nat,
    Prime p -> divides d p -> d <> 1%nat -> d <> p -> False.
Proof.
  intros p d [_ Hprime] Hdiv Hd1 Hdp.
  destruct (Hprime d Hdiv) as [H | H]; contradiction.
Qed.

Theorem twin_primes_in_T1_T2 :
  forall p : nat,
    twin_pair p ->
    (3 < p)%nat ->
    (exists n : nat, p = L1 n) \/ (exists n : nat, p = L2 n).
Proof.
  intros p [Hp Hp2] Hpgt.
  remember (p mod 12)%nat as r eqn:Hr0.
  symmetry in Hr0.
  assert (Hrlt : (r < 12)%nat).
  { subst r. apply Nat.mod_upper_bound. lia. }
  pose (q := (p / 12)%nat).
  assert (Hdec : p = (12 * q + r)%nat).
  { unfold q. pose proof (Nat.div_mod p 12 ltac:(lia)) as H.
    rewrite Hr0 in H. lia. }
  destruct r as [|[|[|[|[|[|[|[|[|[|[|[|r]]]]]]]]]]]]; try lia.
  - exfalso.
    assert (Hdiv : divides 2 p) by (unfold divides; exists (6 * q)%nat; lia).
    exact (prime_forbids_proper_divisor p 2 Hp Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 3 (p + 2)) by
      (unfold divides; exists (4 * q + 1)%nat; lia).
    exact (prime_forbids_proper_divisor (p + 2) 3 Hp2 Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 2 p) by (unfold divides; exists (6 * q + 1)%nat; lia).
    exact (prime_forbids_proper_divisor p 2 Hp Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 3 p) by (unfold divides; exists (4 * q + 1)%nat; lia).
    exact (prime_forbids_proper_divisor p 3 Hp Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 2 p) by (unfold divides; exists (6 * q + 2)%nat; lia).
    exact (prime_forbids_proper_divisor p 2 Hp Hdiv ltac:(lia) ltac:(lia)).
  - left. exists q. unfold L1. lia.
  - exfalso.
    assert (Hdiv : divides 2 p) by (unfold divides; exists (6 * q + 3)%nat; lia).
    exact (prime_forbids_proper_divisor p 2 Hp Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 3 (p + 2)) by
      (unfold divides; exists (4 * q + 3)%nat; lia).
    exact (prime_forbids_proper_divisor (p + 2) 3 Hp2 Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 2 p) by (unfold divides; exists (6 * q + 4)%nat; lia).
    exact (prime_forbids_proper_divisor p 2 Hp Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 3 p) by (unfold divides; exists (4 * q + 3)%nat; lia).
    exact (prime_forbids_proper_divisor p 3 Hp Hdiv ltac:(lia) ltac:(lia)).
  - exfalso.
    assert (Hdiv : divides 2 p) by (unfold divides; exists (6 * q + 5)%nat; lia).
    exact (prime_forbids_proper_divisor p 2 Hp Hdiv ltac:(lia) ltac:(lia)).
  - right. exists q. unfold L2. lia.
Qed.

Definition E_eps_P (eps : R) (v0 : nat) : set X :=
  fun x =>
    E_eps eps x /\
    K eps v0 x /\
    ((exists n, column1_pair n /\ torus_ball eps 5 (snd x)) \/
     (exists n, column2_pair n /\ torus_ball eps 11 (snd x))).

Definition E_eps_P_at (eps : R) (v0 t : nat) : set X :=
  fun x =>
    E_eps eps x /\
    K eps v0 x /\
    ((column1_pair t /\ torus_ball eps 5 (snd x)) \/
     (column2_pair t /\ torus_ball eps 11 (snd x))).

Definition E_eps_P_measurable_statement : Prop :=
  forall (eps : R) (v0 : nat), 0 < eps < 3 -> measurable (E_eps_P eps v0).

Definition E_eps_P_positive_statement : Prop :=
  forall (eps : R) (v0 : nat),
    0 < eps < 3 ->
    0 < mu_X (K eps v0) ->
    0 < carrier_measure eps v0 (E_eps_P eps v0).

Definition main_theorem_statement : Prop :=
  forall (eps : R) (v0 : nat),
    0 < eps < 3 ->
    almost_everywhere_X
      (fun x : X =>
        E_eps_P eps v0 x ->
        forall N : nat,
          exists n : nat,
            (n > N)%nat /\
            E_eps_P eps v0 (Phi_iter n x) /\
            ((exists k, column1_pair k) \/ (exists k, column2_pair k))).

Theorem indexed_prime_labeled_dipole_outputs :
  forall (eps : R) (v0 : nat) (x : X),
    (forall N : nat,
      exists n : nat,
        (n > N)%nat /\ E_eps_P_at eps v0 n (Phi_iter n x)) ->
    forall N : nat,
      exists n p : nat,
        (n > N)%nat /\
        E_eps_P_at eps v0 n (Phi_iter n x) /\
        twin_pair p /\
        (p = L1 n \/ p = L2 n).
Proof.
  intros eps v0 x Hreturns N.
  destruct (Hreturns N) as [n [Hn Hvisit]].
  destruct Hvisit as [HE [HK [[Hc1 Hb1] | [Hc2 Hb2]]]].
  - exists n, (L1 n).
    split; [exact Hn |].
    split.
    + exact (conj HE (conj HK (or_introl (conj Hc1 Hb1)))).
    + split; [exact Hc1 | left; reflexivity].
  - exists n, (L2 n).
    split; [exact Hn |].
    split.
    + exact (conj HE (conj HK (or_intror (conj Hc2 Hb2)))).
    + split; [exact Hc2 | right; reflexivity].
Qed.

Theorem indexed_prime_labeled_outputs_unbounded :
  forall (eps : R) (v0 : nat) (x : X),
    (forall N : nat,
      exists n : nat,
        (n > N)%nat /\ E_eps_P_at eps v0 n (Phi_iter n x)) ->
    forall N : nat,
      exists p : nat,
        (p > N)%nat /\ twin_pair p.
Proof.
  intros eps v0 x Hreturns N.
  destruct (indexed_prime_labeled_dipole_outputs eps v0 x Hreturns N)
    as [n [p [Hn [_ [Hp [HL1 | HL2]]]]]]; subst p.
  - exists (L1 n). split; [unfold L1; lia | exact Hp].
  - exists (L2 n). split; [unfold L2; lia | exact Hp].
Qed.

Definition twin_primes_infinite_statement : Prop :=
  forall N : nat, exists p : nat, (p > N)%nat /\ twin_pair p.

Theorem twin_primes_infinite_from_indexed_carrier_returns :
  forall (eps : R) (v0 : nat) (x : X),
    (forall N : nat,
      exists n : nat,
        (n > N)%nat /\ E_eps_P_at eps v0 n (Phi_iter n x)) ->
    twin_primes_infinite_statement.
Proof.
  unfold twin_primes_infinite_statement.
  intros eps v0 x Hreturns N.
  exact (indexed_prime_labeled_outputs_unbounded eps v0 x Hreturns N).
Qed.

(* =========================================================================
   13. TeX main proof: recurrence return set + lifted advance + labels
   ========================================================================= *)

Definition infinite_return_set_to_prime_region
    (eps : R) (v0 : nat) (x : X) : Prop :=
  forall N : nat,
    exists n : nat,
      (n > N)%nat /\ E_eps_P_at eps v0 n (Phi_iter n x).

Definition lifted_dipole_output_at (n : nat) (p : nat) : Prop :=
  (twin_pair p /\ (p = L1 n \/ p = L2 n)).

Theorem tex_return_time_yields_lifted_prime_dipole :
  forall (eps : R) (v0 : nat) (x : X) (n : nat),
    E_eps_P_at eps v0 n (Phi_iter n x) ->
    exists p : nat, lifted_dipole_output_at n p.
Proof.
  intros eps v0 x n Hvisit.
  destruct Hvisit as [_ [_ [[Hc1 _] | [Hc2 _]]]].
  - exists (L1 n). unfold lifted_dipole_output_at.
    split; [exact Hc1 | left; reflexivity].
  - exists (L2 n). unfold lifted_dipole_output_at.
    split; [exact Hc2 | right; reflexivity].
Qed.

Theorem tex_infinite_return_times_yield_distinct_lift_indices :
  forall (eps : R) (v0 : nat) (x : X),
    infinite_return_set_to_prime_region eps v0 x ->
    forall N : nat,
      exists n : nat,
        (n > N)%nat /\
        E_eps_P_at eps v0 n (Phi_iter n x) /\
        forall m : nat, (m < n)%nat -> (fst (Phi_lift_iter m (0%Z, snd x)) < fst (Phi_lift_iter n (0%Z, snd x)))%Z.
Proof.
  intros eps v0 x Hrec N.
  destruct (Hrec N) as [n [Hn Hvisit]].
  exists n.
  split; [exact Hn |].
  split; [exact Hvisit |].
  intros m Hmn. apply strict_advance. exact Hmn.
Qed.

Theorem tex_infinite_prime_labeled_dipole_outputs :
  forall (eps : R) (v0 : nat) (x : X),
    infinite_return_set_to_prime_region eps v0 x ->
    forall N : nat,
      exists n p : nat,
        (n > N)%nat /\
        E_eps_P_at eps v0 n (Phi_iter n x) /\
        lifted_dipole_output_at n p /\
        (p > N)%nat.
Proof.
  intros eps v0 x Hrec N.
  destruct (Hrec N) as [n [Hn Hvisit]].
  destruct (tex_return_time_yields_lifted_prime_dipole eps v0 x n Hvisit)
    as [p [Hp [HL1 | HL2]]]; subst p.
  - exists n, (L1 n).
    split; [exact Hn |].
    split; [exact Hvisit |].
    split; [unfold lifted_dipole_output_at; split; [exact Hp | left; reflexivity] |].
    unfold L1. lia.
  - exists n, (L2 n).
    split; [exact Hn |].
    split; [exact Hvisit |].
    split; [unfold lifted_dipole_output_at; split; [exact Hp | right; reflexivity] |].
    unfold L2. lia.
Qed.
```

### 2.5 `ResonanceBridgeCore.v` — Coq (9 May 2026)

Drive 1yTk8HPcLBn-Wz3g2zjUmXAcCRmd81-yR · 403 lines · no author name.

[Collator note: 34 lemmas/theorems closed by `Qed`; no `Admitted` or `Axiom`. It formalizes the resonance operator and the Wolf fifth; it does not contain a twin-prime statement.]


**Bridge point, graph lift and transport (lines 1–28)**

```coq
From Stdlib Require Import Reals Psatz Arith.PeanoNat Lia.

Open Scope R_scope.

Record BridgePoint (X : Type) : Type := {
  bp_base : X;
  bp_coord : R
}.

Arguments bp_base {X} _.
Arguments bp_coord {X} _.

Definition graph_lift {X : Type} (Rcoord : X -> R) (x : X) : BridgePoint X :=
  {| bp_base := x; bp_coord := Rcoord x |}.

Definition graph_transport {X : Type} (Rtarget : X -> R)
    (b : BridgePoint X) : BridgePoint X :=
  {| bp_base := bp_base b; bp_coord := Rtarget (bp_base b) |}.

Definition ratio_chart {X : Type} (Rsource Rtarget : X -> R) (x : X) : R :=
  Rtarget x / Rsource x.

Definition scaled_transport {X : Type} (Rsource Rtarget : X -> R)
    (b : BridgePoint X) : BridgePoint X :=
  {|
    bp_base := bp_base b;
    bp_coord := ratio_chart Rsource Rtarget (bp_base b) * bp_coord b
  |}.
```

**Resonance definitions, antiperiod/period, zeros, `critical_resonance_square` (lines 190–340)**

```coq
Definition sq (x : R) : R := x * x.

Definition unit_resonance (u : R) : R :=
  sq (sin (2 * PI * u)) * cos (PI * u).

Definition fundamental_resonance (p x : R) : R :=
  unit_resonance (x / p).

Theorem fundamental_resonance_rescales_to_unit :
  forall p u : R,
    p <> 0 ->
    fundamental_resonance p (p * u) = unit_resonance u.
Proof.
  intros p u Hp.
  unfold fundamental_resonance.
  replace (p * u / p) with u by (field; exact Hp).
  reflexivity.
Qed.

Theorem unit_resonance_zero :
  unit_resonance 0 = 0.
Proof.
  unfold unit_resonance, sq.
  rewrite Rmult_0_r.
  rewrite Rmult_0_r.
  rewrite sin_0.
  ring.
Qed.

Theorem fundamental_resonance_zero :
  forall p : R,
    fundamental_resonance p 0 = 0.
Proof.
  intro p.
  unfold fundamental_resonance.
  unfold Rdiv.
  rewrite Rmult_0_l.
  exact unit_resonance_zero.
Qed.

Definition discrete_resonance (n p : nat) : R :=
  sin (2 * PI * INR n / INR p) *
  cos (PI * INR n / INR p) *
  sin (2 * PI * INR (Nat.modulo n p) / INR p).

Theorem discrete_resonance_mod_small :
  forall n p : nat,
    (n < p)%nat ->
    discrete_resonance n p = unit_resonance (INR n / INR p).
Proof.
  intros n p Hsmall.
  unfold discrete_resonance, unit_resonance, sq.
  rewrite Nat.mod_small by exact Hsmall.
  assert (Hp : INR p <> 0).
  { apply not_0_INR. lia. }
  replace (2 * PI * INR n / INR p)
    with (2 * PI * (INR n / INR p)) by (field; exact Hp).
  replace (PI * INR n / INR p)
    with (PI * (INR n / INR p)) by (field; exact Hp).
  ring.
Qed.

Theorem unit_resonance_antiperiod_one :
  forall u : R,
    unit_resonance (u + 1) = - unit_resonance u.
Proof.
  intro u.
  unfold unit_resonance, sq.
  replace (2 * PI * (u + 1)) with (2 * PI * u + 2 * INR 1 * PI)
    by (simpl; ring).
  rewrite sin_period.
  replace (PI * (u + 1)) with (PI * u + PI) by ring.
  rewrite neg_cos.
  ring.
Qed.

Theorem unit_resonance_period_two :
  forall u : R,
    unit_resonance (u + 2) = unit_resonance u.
Proof.
  intro u.
  replace (u + 2) with ((u + 1) + 1) by ring.
  rewrite unit_resonance_antiperiod_one.
  rewrite unit_resonance_antiperiod_one.
  ring.
Qed.

Theorem unit_resonance_half_zero :
  unit_resonance (1 / 2) = 0.
Proof.
  unfold unit_resonance, sq.
  replace (2 * PI * (1 / 2)) with PI by field.
  rewrite sin_PI.
  ring.
Qed.

Theorem unit_resonance_one_zero :
  unit_resonance 1 = 0.
Proof.
  unfold unit_resonance, sq.
  replace (2 * PI * 1) with (2 * PI) by ring.
  rewrite sin_2PI.
  ring.
Qed.

Theorem fundamental_resonance_half_period_zero :
  forall p : R,
    p <> 0 ->
    fundamental_resonance p (p * (1 / 2)) = 0.
Proof.
  intros p Hp.
  rewrite fundamental_resonance_rescales_to_unit by exact Hp.
  exact unit_resonance_half_zero.
Qed.

Theorem fundamental_resonance_period_zero :
  forall p : R,
    p <> 0 ->
    fundamental_resonance p p = 0.
Proof.
  intros p Hp.
  replace (fundamental_resonance p p)
    with (fundamental_resonance p (p * 1)) by (f_equal; ring).
  rewrite fundamental_resonance_rescales_to_unit by exact Hp.
  exact unit_resonance_one_zero.
Qed.

Theorem fundamental_resonance_half_at_two :
  fundamental_resonance 2 (1 / 2) = 1 / sqrt 2.
Proof.
  unfold fundamental_resonance, unit_resonance, sq.
  replace (1 / 2 / 2) with (1 / 4) by field.
  replace (2 * PI * (1 / 4)) with (PI / 2) by field.
  replace (PI * (1 / 4)) with (PI / 4) by field.
  rewrite sin_PI2.
  rewrite cos_PI4.
  field.
  exact sqrt2_neq_0.
Qed.

Theorem critical_resonance_square :
  sq (fundamental_resonance 2 (1 / 2)) = 1 / 2.
Proof.
  rewrite fundamental_resonance_half_at_two.
  unfold sq.
  replace (1 / sqrt 2 * (1 / sqrt 2))
    with (1 / (sqrt 2 * sqrt 2)) by (field; exact sqrt2_neq_0).
  rewrite sqrt_sqrt by lra.
  field.
Qed.
```

**Wolf fifth (lines 369–403)**

```coq
Definition perfect_fifth : R := 3 / 2.
Definition octave : R := 2.
Definition wolf_fifth : R := perfect_fifth ^ 12 / octave ^ 7.

Theorem wolf_fifth_exact_value :
  wolf_fifth = 531441 / 524288.
Proof.
  unfold wolf_fifth, perfect_fifth, octave.
  simpl.
  field.
Qed.

Theorem twelve_fifths_are_wolf_times_seven_octaves :
  perfect_fifth ^ 12 = wolf_fifth * octave ^ 7.
Proof.
  unfold wolf_fifth, perfect_fifth, octave.
  simpl.
  field.
Qed.

Theorem wolf_fifth_gt_one :
  1 < wolf_fifth.
Proof.
  rewrite wolf_fifth_exact_value.
  lra.
Qed.

Theorem wolf_fifth_not_unison :
  wolf_fifth <> 1.
Proof.
  intro H.
  pose proof wolf_fifth_gt_one as Hgt.
  rewrite H in Hgt.
  lra.
Qed.
```

### 2.6 `Dual Residual Measure.pdf` (8 December 2026) — full text

Drive 1fQvEab4JwNEprbUshj46vswSzcNlC4rb · 3 pages · no author name. Text below is the PDF text-layer extraction (`pdftotext`); mathematical layout is flattened by extraction, wording unchanged.

```
1

Unit n-Ball Volume, Recurrence, and Explicit Values

Definition 1 (Euclidean Unit n-Ball Volume). For each integer n ≥ 0, define the closed Euclidean
unit ball in Rn by



1/2


n


X
n
2
Bn (1) := x = (x1 , . . . , xn ) ∈ R : kxk2 = 
xj  ≤ 1 ,




j=1
with B0 (1) := {0} of volume V0 (1) := 1, and for n ≥ 1 define its n-dimensional Lebesgue volume by
Z
π n/2
.
Vn (1) :=
dx1 · · · dxn =
Γ n2 + 1
Bn (1)

√
Proposition 1 (Explicit Evaluation for n ∈ {0, 1, 2, 3}). Using Γ(1) = 1, Γ 12 = π, and the functional identity Γ(z + 1) = zΓ(z):
V0 (1) =

π0
1
= = 1,
Γ(1)
1

V1 (1) =

π 1/2
π 1/2
π 1/2


=
=
1
1
1 1/2 = 2,
Γ 32
2Γ 2
2π

V2 (1) =

π 2/2
π
π
=
=
= π,
2
Γ(2)
1 · Γ(1)
Γ 2 +1

V3 (1) =

π 3/2
π 3/2
π 3/2
4π
=

3
5 = 3 1 1/2 = 3 .
Γ 2 +1
Γ 2
·
π
2 2

Theorem 1 (Two-Step Dimensional Volume Recurrence). For every integer n ≥ 0,
Vn+2 (1) =

2π
Vn (1).
n+2

Proof. By Definition 1 and the Gamma recurrence Γ(z + 1) = zΓ(z) applied at z = n2 + 1,


 n

 n
 n
 n + 2 n

n+2
Γ
+1 =Γ
+1 +1 =
+1 Γ
+1 =
Γ
+1 .
2
2
2
2
2
2
Substituting this into the expression for Vn+2 (1) gives
Vn+2 (1) =

2

π (n+2)/2
π · π n/2
2π
π n/2
2π
=


=
=
Vn (1).
n
n+2
n+2
n
n+2 Γ 2 +1
n+2
Γ 2 +1
2 Γ 2 +1

Dual Scale Equivalence, Polignac Gap, and Residual Measure

Definition 2 (Dual Scale Index, Polignac Gap, and Residual Measure). Let {pk }∞
k=1 = {2, 3, 5, 7, . . . }
be the strictly increasing sequence of prime numbers. Define the prime gap at index k by
gk := pk+1 − pk .
Under the index identification n ∼
= k and step increment ∆k ≡ gk , define for a measurable residual
region R at scale k the dual residual measure
µk (R) := V (k) · ρk (residual field),
where V (k) denotes the volume kernel at scale k and ρk (residual field) denotes the residual field
density on R, with local von Neumann L1 neighborhood N (k) and hierarchical depth indices spanning
scales including 3, 32771, and 65539.
1

Proposition 2 (Binary Equilibrium Twin-Prime Residues). Define f : {0, 1} → Z by f (0) := 65539
and f (1) := 65537, with summation upper bound 32 − 23 = 9 − 8 = 1. Then:
2 −23
3X

f (x) = f (0) + f (1) = 65539 + 65537 = 131076,

x=0
1

µ=

1X
131076
f (x) =
= 65538,
2
2
x=0

τ = f (0) − µ = 65539 − 65538 = 1,
f (x) = µ + τ (−1)x = 65538 + (−1)x

for x ∈ {0, 1}.

Moreover, 65537 = 12 · 5461 + 5 ≡ 5 (mod 12), 65539 = 12 · 5461 + 7 ≡ 7 (mod 12), and 65538 =
6 · 10923 + 0 ≡ 0 (mod 6).

3

Norm Bounds and Unit Quaternion Rotors

Definition 3 (L1 and L∞ Norms and Unit Quaternions). For x = (x1 , . . . , xd ) ∈ Rd and (m, n) ∈ R2 ,
define
d
X
kxk1 :=
|xj |,
kxk∞ := max |xj |,
1≤j≤d

j=1

k(m, n)k∞ := max(|m|, |n|),

k(m, n)k1 := |m| + |n|,
subject to the unit bounds
kxk1 ≤ 1,

kxk∞ ≤ 1.

2
2
2
Let H denote the skew-field of quaternions over R generated by i, j, k with
p i = j = k = ijk = −1.
2
2
2
A quaternion q = w + xi + yj + zk ∈ H (w, x, y, z ∈ R) has norm |q| := w + x + y + z 2 and is a
unit quaternion rotor when
q = w + xi + yj + zk,
|q| = 1.

Lemma 1 (Norm Inequalities in Rd ). For every x ∈ Rd with d ≥ 1,
kxk∞ ≤ kxk1 ≤ d kxk∞ .
Proof. For each j ∈ {1, . . . , d}, |xj | ≥ 0 and |xj | ≤ max1≤r≤d |xr | = kxk∞ . Summing over j =
1, . . . , d gives
d
d
X
X
kxk1 =
|xj | ≤
kxk∞ = d kxk∞ .
j=1

j=1

Conversely, choosing an index j0 ∈ {1, . . . , d} with |xj0 | = kxk∞ , non-negativity of |xj | gives
kxk∞ = |xj0 | ≤

d
X

|xj | = kxk1 .

j=1

4

Mixed-Residue Torus Flow, Comma Drift, and Recurrence

Definition 4 (Torsion Sets, Mixed-Residue Torus, and Comma Drift). For L > 0, let SL1 := R/LZ,
and for m ∈ Z>0 let SL1 [m] := {x ∈ SL1 : mx = 0} ∼
= Z/mZ. On Z/6Z, define H2 := {0, 3}, H3 :=
{0, 2, 4}, and R6 := (Z/6Z) \ (H2 ∪ H3 ) = {1, 5}. On Z/12Z, define U12 := {1, 5, 7, 11}. Define the
mixed-residue torus
1 ∼
1
X := S61 [6] × S12
= (Z/6Z) × S12
2

with Haar probability measure µX := ν6 ⊗ λ12 , angular coordinate θ ∈ R/2πZ, comma ratio and drift
W :=

(3/2)12
312
531441
=
=
,
7
19
2
2
524288

κ := log2 W = 12 log2 3 − 19,

and translation map Φ : X → X given by Φ(u, v) := (u + 1 mod 6, v + κ mod 12).
Theorem 2 (Irrationality of κ, Ergodicity of Φ, and Poincaré Recurrence).
κ∈
/ Q, Φ# µX = µX , and

mu
nv
(X, µX , Φ) is ergodic. For characters χm,n (u, v) := exp 2πi 6 + 12 (m ∈ Z/6Z, n ∈ Z),

 m nκ 
(χm,n ◦ Φ)(u, v) = λm,n χm,n (u, v),
λm,n := exp 2πi
+
,
6
12
with reciprocal response − log(1 − λm,n ) and spectral sum
X
Brun =
[− log(1 − λm,n )] |D̂m,n |2 .
m,n

Moreover, on any Φ-invariant subset K ⊂ X with µX (K) > 0 and normalized measure µK (A) :=
µX (A∩K)/µX (K), for every measurable E ⊂ K with µK (E) > 0, the return set {r ∈ Z≥1 : Φr (x) ∈ E}
is infinite for µK -almost every x ∈ E.
Proof. If log2 3 = a/b with a, b ∈ Z>0 , then 2a = 3b , impossible by unique prime factorization in
Z; hence log2 3 ∈
/ Q and κ = 12 log2 3 − 19 ∈
/ Q. Since µX is the Haar probability measure on the
compact group
X
and
Φ
is
group
translation
by (1 mod 6, κ mod 12), Φ# µX = µX .
P
P
2
Let f =
m∈Z/6Z
n∈Z cm,n χm,n ∈ L (X, µX ) satisfy f ◦ Φ = f . Then cm,n (λm,n − 1) = 0
nκ
for all (m, n). Whenever cm,n 6= 0, λm,n = 1 implies m
so 2m + nκ ∈ 12Z, hence
6 + 12 ∈ Z,
P
nκ ∈ Z. Since κ ∈
/ Q, n 6= 0 is impossible, so n = 0. Then f (u, v) = m∈Z/6Z cm,0 e2πimu/6 satisfies
f (u+1, v) = f (u, v), forcing cm,0 = 0 for m 6≡ 0 (mod 6). Thus f = c0,0 µX -a.e., proving ergodicity.
Finally, µK (Φ−1 (A)) = µX (Φ−1 (A ∩ K))/µX (K) = µX (A ∩ K)/µX (K) = µK (A) for measurable
A ⊂ X, so Poincaré recurrence on (K, µK , Φ) yields an infinite return set {r ∈ Z≥1 : Φr (x) ∈ E}
for µK -almost every x ∈ E.

3
```

### 2.7 `Sovereign_Source_Drop_2026-12-07.zip` — monograph spine 1B, 4A, 7A, 8A, T

Drive 1S-11qQ_LmlTK1cHhoRgAwP4tq8IPIkfM. The modules are TSX (`@/components/tex`). Below they are rendered to Markdown: prose and mathematics are verbatim; JSX tags are replaced by the heading/label they encode (`<Thm n="T.4" title="…">` → **Thm. T.4** (…)), `<M>` → inline `$…$`, `<Eq>` → display `$$…$$`.


#### 1B `euler-sine.tsx`

*Euler's infinite product for sine, deduced from the rotor.*


### §1B — Entire factorization of the half-turn

The rotor is the first complete object:

$$R(\\theta)=e^{i\\theta}=\\cos\\theta+i\\sin\\theta$$

Its imaginary part vanishes exactly at integer multiples of $\\pi$: those are the windings that hit the null of $\\operatorname{Im} R$. The entire function $\\sin(\\pi z)$ interpolates that lattice from the circle to the plane. The present section factors that entire function over the same lattice, deduced from the rotor.

$$\\sin\\theta=\\operatorname{Im} R(\\theta)=\\frac{R(\\theta)-R(-\\theta)}{2i}$$

$$R(\\theta)-R(-\\theta)=0\\quad\\Longleftrightarrow\\quad R(2\\theta)=1\\quad\\Longleftrightarrow\\quad \\theta\\in\\pi\\mathbb Z$$

**Def. 1B.1** (Period lattice of the rotor).

The exponential covering

$$p:\\mathbb R\\to S^1,\\qquad p(\\theta)=R(\\theta)=e^{i\\theta}$$

has deck group $2\\pi\\mathbb Z$. The unique positive generator of that return lattice is $2\\pi$. The imaginary part $\\operatorname{Im} R$ vanishes on the half-turn lattice $\\pi\\mathbb Z$. The unique positive generator of that zero lattice is $\\pi$. Half-turn and full return:

$$R(\\pi)=-1,\\qquad R(2\\pi)=1,\\qquad R(\\pi)\\,R(\\pi)=R(2\\pi)$$

**Lem. 1B.2** (Vanishing of the imaginary part).

For real $\\theta$,

$$\\sin\\theta=0\\quad\\Longleftrightarrow\\quad \\theta\\in\\pi\\mathbb Z$$

Each such zero is simple: $\\cos(n\\pi)=(-1)^n$ is a unit.

*Proof.*

The identity $R(\\theta)=R(-\\theta)$ is $e^{i\\theta}=e^{-i\\theta}$, hence $e^{2i\\theta}=1$. The covering of Definition 1B.1 reads that equality as

$$R(2\\theta)=1\\quad\\Longleftrightarrow\\quad 2\\theta\\in 2\\pi\\mathbb Z\\quad\\Longleftrightarrow\\quad \\theta\\in\\pi\\mathbb Z$$

Differentiating the imaginary part along the real line produces $\\cos\\theta$. At $\\theta=n\\pi$ this value is the unit $(-1)^n$, so each zero is simple:

$$\\frac{d}{d\\theta}\\sin\\theta\\Bigm\\vert_{\\theta=n\\pi}=\\cos(n\\pi)=(-1)^n$$

**Lem. 1B.3** (Entire interpolation of the half-turn lattice).

The function

$$\\sin(\\pi z)=\\frac{e^{i\\pi z}-e^{-i\\pi z}}{2i}=\\frac{R(\\pi z)-R(-\\pi z)}{2i}$$

is entire. It vanishes exactly on $\\mathbb Z$, and every zero is simple.

*Proof.*

Each exponential $R(\\pm\\pi z)$ is entire, so the combination is entire. Vanishing is $R(2\\pi z)=1$, hence $z\\in\\mathbb Z$. The derivative is

$$\\frac{d}{dz}\\sin(\\pi z)=\\pi\\cos(\\pi z)$$

and $\\pi\\cos(\\pi n)=\\pi(-1)^n$ is distinct from zero. Simplicity of each lattice point follows.

**Def. 1B.4** (Normalized quotient).

Set

$$f(z)=\\frac{\\sin(\\pi z)}{\\pi z}\\quad(z\\neq 0),\\qquad f(0)=1$$

The singularity at the origin is removable: the Taylor expansion of the rotor gives

$$\\sin(\\pi z)=\\pi z-\\frac{(\\pi z)^3}{6}+\\frac{(\\pi z)^5}{120}-\\cdots$$

hence $f$ is entire, even, and $f(0)=1$. The zeros of $f$ are exactly the nonzero integers, each simple.

**Lem. 1B.5** (Order one).

The function $\\sin(\\pi z)$ is entire of order $1$. The exponent of convergence of its zero lattice is $1$. The Hadamard genus is $1$.

*Proof.*

For $z=x+iy$,

$$\\bigl\\lvert e^{i\\pi z}\\bigr\\rvert=e^{-\\pi y}\\le e^{\\pi\\lvert z\\rvert},\\qquad \\bigl\\lvert e^{-i\\pi z}\\bigr\\rvert=e^{\\pi y}\\le e^{\\pi\\lvert z\\rvert}$$

hence

$$\\lvert\\sin(\\pi z)\\rvert\\le e^{\\pi\\lvert z\\rvert}$$

The maximum modulus on $\\lvert z\\rvert=r$ therefore satisfies $M(r)\\le e^{\\pi r}$, so

$$\\limsup_{r\\to\\infty}\\frac{\\log\\log M(r)}{\\log r}\\le 1$$

Along the imaginary axis, $\\lvert\\sin(\\pi i y)\\rvert=\\lvert\\sinh(\\pi y)\\rvert$ and $\\lvert\\sinh(\\pi y)\\rvert\\sim e^{\\pi\\lvert y\\rvert}/2$, so the same limsup is at least $1$. The order is exactly $1$. The zero lattice is $\\mathbb Z$, and

$$\\sum_{n\\neq 0}\\lvert n\\rvert^{-\\mu}<\\infty\\quad\\Longleftrightarrow\\quad \\mu>1$$

The exponent of convergence is $1$. The series $\\sum 1/\\lvert n\\rvert$ diverges, so the Weierstrass genus is $1$.

**Def. 1B.6** (The two-pi-periodic saw).

Let $\\sigma$ be the $2\\pi$-periodic function given on the fundamental interval by

$$\\sigma(\\theta)=\\frac{\\pi-\\theta}{2}\\qquad(0<\\theta<2\\pi)$$

and extended by $\\sigma(\\theta+2\\pi)=\\sigma(\\theta)$. At each point of the return lattice $2\\pi\\mathbb Z$ the periodic extension has a jump of size $\\pi$: the right limit is $\\pi/2$ and the left limit is $-\\pi/2$. The midpoint of the jump is $0$. This saw is the linear phase on one period of the covering $p$, folded back by the deck group.

**Lem. 1B.7** (Fourier coefficients of the saw).

The Fourier coefficients

$$c_n=\\frac{1}{2\\pi}\\int_0^{2\\pi}\\sigma(\\theta)\\,e^{-in\\theta}\\,d\\theta$$

are

$$c_0=0,\\qquad c_n=\\frac{1}{2in}\\quad(n\\neq 0)$$

Consequently, for $\\theta\\in(0,2\\pi)$,

$$\\sigma(\\theta)=\\sum_{n=1}^{\\infty}\\frac{\\sin(n\\theta)}{n}$$

*Proof.*

For the mean coefficient,

$$c_0=\\frac{1}{2\\pi}\\int_0^{2\\pi}\\frac{\\pi-\\theta}{2}\\,d\\theta=\\frac{1}{4\\pi}\\Bigl[\\pi\\theta-\\tfrac12\\theta^2\\Bigr]_0^{2\\pi}=\\frac{1}{4\\pi}\\bigl(2\\pi^2-2\\pi^2\\bigr)=0$$

The integral of the saw over a full period vanishes by symmetry about the half-turn $\\theta=\\pi$. For $n\\neq 0$ integrate by parts with

$$u=\\frac{\\pi-\\theta}{2},\\qquad dv=e^{-in\\theta}\\,d\\theta,\\qquad du=-\\tfrac12\\,d\\theta,\\qquad v=\\frac{e^{-in\\theta}}{-in}$$

The boundary term is

$$uv\\big\\vert_{\\theta=2\\pi}=\\frac{-\\pi/2}{-in}=\\frac{\\pi}{2in},\\qquad uv\\big\\vert_{\\theta=0}=\\frac{\\pi/2}{-in}=-\\frac{\\pi}{2in}$$

$$\\Bigl[uv\\Bigr]_0^{2\\pi}=\\frac{\\pi}{2in}-\\Bigl(-\\frac{\\pi}{2in}\\Bigr)=\\frac{\\pi}{in}$$

The remaining integral vanishes:

$$\\int_0^{2\\pi}v\\,du=\\frac{1}{2in}\\int_0^{2\\pi}e^{-in\\theta}\\,d\\theta=0$$

hence

$$\\int_0^{2\\pi}\\sigma(\\theta)\\,e^{-in\\theta}\\,d\\theta=\\frac{\\pi}{in},\\qquad c_n=\\frac{1}{2in}$$

Reconstructing the series,

$$\\sum_{n\\neq 0}c_n e^{in\\theta}=\\sum_{n\\neq 0}\\frac{e^{in\\theta}}{2in}=\\sum_{n=1}^{\\infty}\\frac{e^{in\\theta}-e^{-in\\theta}}{2in}=\\sum_{n=1}^{\\infty}\\frac{\\sin(n\\theta)}{n}$$

The same coefficients assemble as a complex logarithm of the rotor increment:

$$\\sum_{n\\neq 0}\\frac{e^{in\\theta}}{n}=i(\\pi-\\theta)\\qquad(0<\\theta<2\\pi)$$

Dirichlet's theorem for functions of bounded variation identifies the sum with $\\sigma(\\theta)$ on the open interval of continuity, and with the midpoint $0$ at each jump. The saw is linear phase on one period of the covering, folded by the deck group; its Fourier coefficients are the reciprocals of the winding indices.

**Cor. 1B.8** (Quarter-turn evaluation).

The quarter-turn $R(\\pi/2)=i$ places the saw at $\\sigma(\\pi/2)=\\pi/4$. Lemma 1B.7 yields

$$\\frac{\\pi}{4}=\\sum_{n=1}^{\\infty}\\frac{\\sin(n\\pi/2)}{n}=1-\\frac13+\\frac15-\\frac17+\\cdots$$

This is the Leibniz series. The unique positive generator $\\pi$ of the half-turn lattice is already present in the Fourier series of the saw, read at the unique positive generator of the four-cycle of $i$.

*Proof.*

The sequence $\\sin(n\\pi/2)$ occupies the four-cycle $1,0,-1,0$ of the imaginary unit:

$$R(\\pi/2)=i,\\qquad i^2=-1,\\qquad i^3=-i,\\qquad i^4=1$$

$$\\sin\\frac{\\pi}{2}=1,\\quad \\sin\\pi=0,\\quad \\sin\\frac{3\\pi}{2}=-1,\\quad \\sin 2\\pi=0$$

The even terms occupy the zeros of that cycle. The odd terms occupy the units, with alternating sign. Substitution of $\\theta=\\pi/2$ into Lemma 1B.7 is the displayed series.

**Lem. 1B.9** (Fourier series of the periodic exponential).

Let $z\\in\\mathbb C\\setminus\\mathbb Z$. The function equal to $e^{iz\\theta}$ on $(0,2\\pi)$ and extended $2\\pi$-periodically is the exponential generating parent of the saw: it carries a jump of size $1-e^{2\\pi i z}$ at each point of the return lattice. Its Fourier coefficients are

$$\\frac{1}{2\\pi}\\int_0^{2\\pi}e^{iz\\theta}e^{-in\\theta}\\,d\\theta=\\frac{e^{2\\pi i z}-1}{2\\pi i(z-n)}$$

Hence, for $\\theta\\in(0,2\\pi)$,

$$e^{iz\\theta}=\\frac{e^{2\\pi i z}-1}{2\\pi i}\\sum_{n\\in\\mathbb Z}\\frac{e^{in\\theta}}{z-n}$$

*Proof.*

The integral is

$$\\frac{1}{2\\pi}\\int_0^{2\\pi}e^{i(z-n)\\theta}\\,d\\theta=\\frac{e^{i(z-n)2\\pi}-1}{2\\pi i(z-n)}$$

and $e^{-in 2\\pi}=1$ reduces the numerator to $e^{2\\pi i z}-1$. Dirichlet's theorem reconstructs the function on the open interval of continuity. The saw of Definition 1B.6 is the first-order term in $z$ of this exponential: the coefficients $1/(2in)$ of Lemma 1B.7 are the linear terms in the expansion of $(e^{2\\pi i z}-1)/(2\\pi i(z-n))$ about the origin, for each $n\\neq 0$.

**Thm. 1B.10** (Cotangent expansion).

For $z\\in\\mathbb C\\setminus\\mathbb Z$,

$$\\pi\\cot(\\pi z)=\\frac1z+\\sum_{n=1}^{\\infty}\\Bigl(\\frac{1}{z-n}+\\frac{1}{z+n}\\Bigr)$$

$$\\pi\\cot(\\pi z)=\\frac1z+\\sum_{n\\neq 0}\\Bigl(\\frac{1}{z-n}+\\frac1n\\Bigr)$$

$$\\pi\\cot(\\pi z)=\\frac1z+\\sum_{n=1}^{\\infty}\\frac{2z}{z^2-n^2}$$

Equivalently, as a symmetric limit,

$$\\pi\\cot(\\pi z)=\\lim_{N\\to\\infty}\\sum_{n=-N}^{N}\\frac{1}{z-n}$$

*Proof.*

Lemma 1B.9, read at the jump by Dirichlet's midpoint rule, equates the average of the one-sided limits to the summed Fourier coefficients. The right limit at $\\theta=0$ is $1$. The left limit, from $\\theta=2\\pi^{-}$, is $e^{2\\pi i z}$. The midpoint is

$$\\frac{1+e^{2\\pi i z}}{2}=\\frac{e^{2\\pi i z}-1}{2\\pi i}\\sum_{n\\in\\mathbb Z}\\frac{1}{z-n}$$

Solving for the sum produces

$$\\sum_{n\\in\\mathbb Z}\\frac{1}{z-n}=\\pi i\\,\\frac{e^{2\\pi i z}+1}{e^{2\\pi i z}-1}$$

The trigonometric identity

$$\\cot w=i\\,\\frac{e^{2iw}+1}{e^{2iw}-1}$$

with $w=\\pi z$ is

$$\\pi\\cot(\\pi z)=\\pi i\\,\\frac{e^{2\\pi i z}+1}{e^{2\\pi i z}-1}$$

The two right-hand sides coincide. The symmetric partial sums of the lattice are

$$\\sum_{n=-N}^{N}\\frac{1}{z-n}=\\frac1z+\\sum_{n=1}^{N}\\Bigl(\\frac{1}{z-n}+\\frac{1}{z+n}\\Bigr)$$

Pairing with the compensating terms $\\pm 1/n$ uses oddness of $1/n$:

$$\\sum_{n=1}^{N}\\Bigl(\\frac{1}{z-n}+\\frac1n+\\frac{1}{z+n}-\\frac1n\\Bigr)=\\sum_{n=1}^{N}\\Bigl(\\frac{1}{z-n}+\\frac{1}{z+n}\\Bigr)$$

The algebraic identification

$$\\frac{1}{z-n}+\\frac{1}{z+n}=\\frac{2z}{z^2-n^2}$$

is the third writing. Sending $N$ to infinity is the theorem. Each pole is simple of residue $1$, matching the simple zeros of $\\sin(\\pi z)$ in Lemma 1B.3: the logarithmic derivative of an entire function with simple zeros at $\\mathbb Z$ is a meromorphic function with simple poles of residue $1$ at $\\mathbb Z$, and the Fourier deduction identifies that logarithmic derivative as $\\pi\\cot(\\pi z)$.

**Thm. 1B.11** (Euler's infinite product for sine).

For every complex $z$,

$$\\sin(\\pi z)=\\pi z\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)$$

Equivalently, as the imaginary part of the rotor,

$$\\sin\\theta=\\theta\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{\\theta^2}{n^2\\pi^2}\\Bigr)$$

*Proof.*

Let

$$f(z)=\\frac{\\sin(\\pi z)}{\\pi z},\\qquad G(z)=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)$$

with $f(0)=1$. Both functions are even:

$$f(-z)=\\frac{\\sin(-\\pi z)}{-\\pi z}=\\frac{\\sin(\\pi z)}{\\pi z}=f(z),\\qquad G(-z)=G(z)$$

On any compact $K\\subset\\mathbb C$ of radius $R$, the tail of the series of logarithms satisfies, for $N>2R$ and $\\lvert u\\rvert=\\lvert z/n\\rvert^2<1/4$,

$$\\sum_{n>N}\\Bigl\\lvert\\log\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)\\Bigr\\rvert\\le 2R^2\\sum_{n>N}n^{-2}$$

The comparison series converges, so the product $G$ converges uniformly on compacta and defines an entire function. The zeros of $G$ are exactly the nonzero integers, each simple, and $G(0)=1$. Termwise logarithmic differentiation is legitimate on compact subsets of $\\mathbb C\\setminus\\mathbb Z$:

$$\\frac{G'(z)}{G(z)}=\\sum_{n=1}^{\\infty}\\frac{-2z/n^2}{1-z^2/n^2}=\\sum_{n=1}^{\\infty}\\frac{2z}{z^2-n^2}$$

The logarithmic derivative of $f$ is

$$\\frac{f'(z)}{f(z)}=\\pi\\cot(\\pi z)-\\frac1z$$

Theorem 1B.10 identifies the two logarithmic derivatives. Therefore

$$\\frac{d}{dz}\\log\\frac{f(z)}{G(z)}=0\\qquad(z\\in\\mathbb C\\setminus\\mathbb Z)$$

At the origin the combination is holomorphic: the expansion

$$\\sin(\\pi z)=\\pi z-\\frac{(\\pi z)^3}{6}+O(z^5)\\quad\\Longrightarrow\\quad f(z)=1-\\frac{\\pi^2 z^2}{6}+O(z^4)$$

$$\\log f(z)=-\\frac{\\pi^2 z^2}{6}+O(z^4),\\qquad \\frac{f'(z)}{f(z)}=-\\frac{\\pi^2 z}{3}+O(z^3)$$

The logarithmic derivative of $f$ vanishes at the origin, matching the vanishing of $\\sum 2z/(z^2-n^2)$ there. The quotient $f/G$ is entire (zeros cancel to first order at each nonzero integer, and the origin is regular) and constant on the complement of the lattice, hence constant everywhere. The value at the origin is $f(0)/G(0)=1$. Thus $f=G$, which is the first displayed identity.

The second writing is the change of scale $z=\\theta/\\pi$. Then $\\sin\\theta=\\sin(\\pi\\cdot\\theta/\\pi)$ and the prefactor $\\pi\\cdot(\\theta/\\pi)=\\theta$ restore the imaginary part of the rotor as a product over the half-turn lattice, measured in the original angular coordinate:

$$\\sin\\theta=\\pi\\cdot\\frac{\\theta}{\\pi}\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{\\theta^2}{n^2\\pi^2}\\Bigr)=\\theta\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{\\theta^2}{n^2\\pi^2}\\Bigr)$$

**Cor. 1B.12** (Cotangent expansion, recovered).

Logarithmic differentiation of Theorem 1B.11 recovers Theorem 1B.10:

$$\\pi\\cot(\\pi z)=\\frac1z+\\sum_{n=1}^{\\infty}\\frac{2z}{z^2-n^2}=\\frac1z+\\sum_{n\\neq 0}\\Bigl(\\frac{1}{z-n}+\\frac1n\\Bigr)$$

*Proof.*

From

$$\\log\\sin(\\pi z)=\\log(\\pi z)+\\sum_{n=1}^{\\infty}\\log\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)$$

differentiation produces

$$\\pi\\cot(\\pi z)=\\frac1z+\\sum_{n=1}^{\\infty}\\frac{-2z/n^2}{1-z^2/n^2}=\\frac1z+\\sum_{n=1}^{\\infty}\\frac{2z}{z^2-n^2}$$

The remaining algebraic identifications are those already written in the proof of Theorem 1B.10. The Fourier deduction and the logarithmic derivative of the product are two readings of one meromorphic identity.

**Cor. 1B.13** (Wallis product).

Substitution of the half-period $z=1/2$ into Theorem 1B.11 yields

$$\\frac{2}{\\pi}=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{1}{4n^2}\\Bigr)=\\prod_{n=1}^{\\infty}\\frac{4n^2-1}{4n^2}$$

$$\\frac{\\pi}{2}=\\prod_{n=1}^{\\infty}\\frac{4n^2}{4n^2-1}=\\prod_{n=1}^{\\infty}\\Bigl(\\frac{2n}{2n-1}\\cdot\\frac{2n}{2n+1}\\Bigr)$$

Writing the partial products in paired form,

$$W_N=\\frac{2}{1}\\cdot\\frac{2}{3}\\cdot\\frac{4}{3}\\cdot\\frac{4}{5}\\cdots\\frac{2N}{2N-1}\\cdot\\frac{2N}{2N+1},\\qquad \\lim_{N\\to\\infty}W_N=\\frac{\\pi}{2}$$

*Proof.*

Theorem 1B.11 at $z=1/2$ is

$$\\sin\\frac{\\pi}{2}=\\pi\\cdot\\frac12\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{(1/2)^2}{n^2}\\Bigr)$$

The left side is $1$, and the general factor is

$$1-\\frac{1}{4n^2}=\\frac{4n^2-1}{4n^2}=\\frac{(2n-1)(2n+1)}{4n^2}$$

hence

$$1=\\frac{\\pi}{2}\\prod_{n=1}^{\\infty}\\frac{4n^2-1}{4n^2},\\qquad \\frac{2}{\\pi}=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{1}{4n^2}\\Bigr)$$

Reciprocation is the second display. The quarter-turn $R(\\pi/2)=i$ that produced Leibniz's series in Corollary 1B.8 produces Wallis's product here: two readings of the same generator $\\pi$, one from the Fourier series of the saw at the quarter-turn, one from the entire product at the corresponding half-integer.

**Prop. 1B.14** (Weierstrass uniqueness).

Let $h$ be an entire function of order $1$, even, with $h(0)=1$, and with simple zeros exactly at the nonzero integers. Then

$$h(z)=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)$$

In particular $f$ of Definition 1B.4 coincides with this product by the genus constraint alone, independently of the Fourier deduction. The two constructions identify.

*Proof.*

The Weierstrass primary factors of genus one are

$$E_1(u)=(1-u)\\,e^{u}$$

The canonical product over the zero lattice $\\mathbb Z\\setminus\\{0\\}$ is

$$P(z)=\\prod_{n\\neq 0}E_1\\Bigl(\\frac zn\\Bigr)=\\prod_{n\\neq 0}\\Bigl(1-\\frac zn\\Bigr)e^{z/n}$$

Convergence of this product on compacta is the comparison $\\sum n^{-2}<\\infty$, which is the genus-one condition of Lemma 1B.5. Pairing the factor at $n$ with the factor at $-n$ cancels the exponential corrections:

$$\\Bigl(1-\\frac zn\\Bigr)e^{z/n}\\,\\Bigl(1+\\frac zn\\Bigr)e^{-z/n}=1-\\frac{z^2}{n^2}$$

hence

$$P(z)=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)$$

The function $P$ is entire of order one, even, $P(0)=1$, with the prescribed zeros. Hadamard's factorization writes any such $h$ as

$$h(z)=e^{az+b}\\,P(z)$$

with a polynomial of degree at most the order. The normalization $h(0)=1$ forces $e^{b}=1$; the principal determination is $b=0$. Evenness of $h$ and of $P$ forces evenness of the exponential prefactor, hence $e^{-az}=e^{az}$ for all $z$, hence $a=0$. Therefore $h=P$. Applied to $f$, this is Theorem 1B.11 read from the Weierstrass side. The Fourier path produces the product by integrating the cotangent; the Weierstrass path produces the same product by even pairing of genus-one factors. Uniqueness of Hadamard factorization identifies the two writings.

**Cor. 1B.15** (Cosine product, as the real part).

The doubling identity of the rotor, $R(2\\theta)=R(\\theta)^2$, yields $\\sin(2\\theta)=2\\sin\\theta\\,\\cos\\theta$, and therefore

$$\\cos(\\pi z)=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{z^2}{(n-\\tfrac12)^2}\\Bigr)$$

$$\\cos\\theta=\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{\\theta^2}{(n-\\tfrac12)^2\\pi^2}\\Bigr)$$

The real part of the rotor is the product over the odd half of the half-turn lattice. The imaginary part, Theorem 1B.11, is the product over the integer lattice itself.

*Proof.*

From $R(2\\theta)=R(\\theta)^2$,

$$\\cos(2\\theta)+i\\sin(2\\theta)=(\\cos\\theta+i\\sin\\theta)^2=\\cos^2\\theta-\\sin^2\\theta+2i\\sin\\theta\\,\\cos\\theta$$

The imaginary part is $\\sin(2\\theta)=2\\sin\\theta\\,\\cos\\theta$. In the scaled coordinate,

$$\\sin(2\\pi z)=2\\sin(\\pi z)\\,\\cos(\\pi z)$$

Theorem 1B.11 on both sines produces

$$2\\pi z\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{4z^2}{n^2}\\Bigr)=2\\cdot\\pi z\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{z^2}{n^2}\\Bigr)\\cdot\\cos(\\pi z)$$

hence

$$\\cos(\\pi z)=\\prod_{n=1}^{\\infty}\\frac{1-4z^2/n^2}{1-z^2/n^2}=\\prod_{n=1}^{\\infty}\\frac{1-z^2/(n/2)^2}{1-z^2/n^2}$$

The numerator product runs over all positive half-integers $n/2$. Splitting even and odd indices, $n=2m$ and $n=2m-1$,

$$1-\\frac{4z^2}{(2m)^2}=1-\\frac{z^2}{m^2},\\qquad 1-\\frac{4z^2}{(2m-1)^2}=1-\\frac{z^2}{(m-\\tfrac12)^2}$$

$$\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{4z^2}{n^2}\\Bigr)=\\prod_{m=1}^{\\infty}\\Bigl(1-\\frac{z^2}{m^2}\\Bigr)\\prod_{m=1}^{\\infty}\\Bigl(1-\\frac{z^2}{(m-\\tfrac12)^2}\\Bigr)$$

Cancellation of the integer product against the denominator leaves the product over half-odd-integers. The angular form is $z=\\theta/\\pi$.

**Thm. 1B.16** (Pi as unique positive generator).

The unique positive real number $\\varpi$ defined by

$$\\varpi=\\min\\{t>0:R(t)=-1\\},\\qquad 2\\varpi=\\min\\{t>0:R(t)=1\\}$$

is $\\varpi=\\pi$. Consequently $\\pi$ is the unique positive generator of the zero lattice of $\\operatorname{Im} R$, and the prefactor in Theorem 1B.11 is that generator.

*Proof.*

The covering $p:\\mathbb R\\to S^1$ is a group homomorphism with kernel $2\\pi\\mathbb Z$. Any positive generator of that kernel is a positive period of $R$. That kernel, as a discrete subgroup of $\\mathbb R$, has a unique positive generator. That generator is $2\\pi$, by the identity $R(2\\pi)=1$ together with the covering degree being one on each interval of length $2\\pi$. The two-element kernel of the squaring map $S^1\\to S^1$, $w\\mapsto w^2$, consists of $\\{\\pm 1\\}$. The unique positive lift of $-1$ under $p$ that occupies the open interval $(0,2\\pi)$ is the half-period $\\pi$. The zero lattice of $\\sin\\theta$ is the preimage $p^{-1}(\\{\\pm 1\\})$ of the real units, which is $\\pi\\mathbb Z$, generated positively by $\\pi$.

Theorem 1B.11 writes

$$\\lim_{z\\to 0}\\frac{\\sin(\\pi z)}{z}=\\pi$$

so the prefactor is this unique positive generator, recovered as the derivative of the interpolating entire function at the origin. Wallis's product, Corollary 1B.13, and Leibniz's series, Corollary 1B.8, are two further readings of the same generator: one from the infinite product at the half-integer, one from the Fourier series of the saw at the quarter-turn.

**Prop. 1B.17** (The product is the imaginary part of the rotor).

Assembling Theorem 1B.11 with Definition 1B.1,

$$R(\\theta)=\\cos\\theta+i\\sin\\theta=\\Biggl(\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{\\theta^2}{(n-\\tfrac12)^2\\pi^2}\\Bigr)\\Biggr)+i\\,\\theta\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{\\theta^2}{n^2\\pi^2}\\Bigr)$$

The entire factorization of the half-turn is the imaginary part of the rotor, written as a product over the integer lattice of zeros. The companion real part is the product over the odd half-lattice, Corollary 1B.15. Both factorizations are deduced from the single object $R$.

*Proof.*

The cosine product is Corollary 1B.15. The sine product is Theorem 1B.11, rewritten in the angular coordinate by Theorem 1B.16. The rotor is their linear combination with coefficients $1$ and $i$, which is Euler's identity $R(\\theta)=\\cos\\theta+i\\sin\\theta$.

**Lem. 1B.18** (Geometric lemma for the Gamma comparison).

The sine product of Theorem 1B.11 is the geometric lemma of a later comparison. Once the Weierstrass product for the Gamma function is written,

$$\\frac{1}{\\Gamma(z)}=z e^{\\gamma z}\\prod_{n=1}^{\\infty}\\Bigl(1+\\frac zn\\Bigr)e^{-z/n}$$

termwise comparison with Theorem 1B.11 produces the reflection identity

$$\\sin(\\pi z)\\,\\Gamma(z)\\,\\Gamma(1-z)=\\pi$$

equivalently

$$\\Gamma(z)\\,\\Gamma(1-z)=\\frac{\\pi}{\\sin(\\pi z)}$$

Construction of the Weierstrass product for $\\Gamma$, and the deduction of this comparison, occupy a later chapter. The sine product stands independently as the entire factorization of the half-turn: it is the imaginary part of the rotor, factored over the unique positive generator of the period lattice.

*Proof.*

The identity is recorded here as a product comparison, to be deduced when both Weierstrass writings occupy the same page. The sine side is complete: Theorem 1B.11, uniqueness in Proposition 1B.14, and the rotor identification in Proposition 1B.17. The Gamma side waits on the construction of $\\Gamma$ as an entire reciprocal of genus one with zeros at the nonpositive integers. The comparison, once available, identifies the prefactor $\\pi$ of Theorem 1B.11 with the identity $\\Gamma(1/2)^2=\\pi$, which is again the unique positive generator of Theorem 1B.16.

#### 4A `cyclotomy.tsx`

*Pythagorean cyclotomy of the Catalan pair.*


### §4A — Pythagorean cyclotomy

The Catalan pair is $(2,3)$. Square-rotation is $i=e^{i\\pi/2}$, a primitive fourth root of unity. Ternary contact is $\\omega=e^{2\\pi i/3}$, a primitive third root of unity. The two orders are four and three; their least common multiple is twelve. Pythagorean cyclotomy is the field generated by a primitive twelfth root of unity: the arithmetic home of the pair.

$$i=R\\bigl(\\tfrac{\\pi}{2}\\bigr),\\qquad \\omega=R\\bigl(\\tfrac{2\\pi}{3}\\bigr),\\qquad \\operatorname{lcm}(4,3)=12$$

The rotor supplies every root of unity as a value of $R$. Cyclotomy is the arithmetic of those values as generators of finite Galois extensions of $\\mathbb Q$. Kappa, from Section 4, occupies a purely transcendental extension of the same pair. The two extensions share the generators two and three, and they share the integer twelve.

**Def. 4A.1** (Cyclotomic field).

For each integer $n\\ge 1$ write $\\xi_n:=e^{2\\pi i/n}=R\\bigl(2\\pi/n\\bigr)$. Then $\\xi_n^n=R(2\\pi)=1$, and the order of $\\xi_n$ is exactly $n$. The group of all $n$-th roots of unity is

$$\\mu_n:=\\{\\xi_n^k:0\\le k<n\\}=\\{z\\in\\mathbb C:z^n=1\\}$$

A root is primitive when its order is exactly $n$. The power $\\xi_n^k$ is primitive if and only if $\\gcd(k,n)=1$, so there are $\\phi(n)=\\lvert(\\mathbb Z/n\\mathbb Z)^\\times\\rvert$ primitive $n$-th roots (Euler totient; the pentagonal chord of Section 3 occupies a different office of the same letter). The cyclotomic field of level $n$ is the simple extension $\\mathbb Q(\\xi_n)\\subset\\mathbb C$. Square-rotation is the case $n=4$: $\\xi_4=i$. Ternary contact is the case $n=3$: $\\xi_3=\\omega$.

**Def. 4A.2** (Cyclotomic polynomial).

The $n$-th cyclotomic polynomial is the monic polynomial whose roots are exactly the primitive $n$-th roots of unity; its degree is $\\phi(n)$:

$$\\Phi_n(x):=\\prod_{\\gcd(k,n)=1}\\bigl(x-\\xi_n^k\\bigr)$$

**Lem. 4A.3** (Product formula).

$$x^n-1=\\prod_{d\\mid n}\\Phi_d(x)$$

Each $\\Phi_n$ is monic in $\\mathbb Z[x]$.

*Proof.*

The roots of $x^n-1$ are the members of $\\mu_n$. Each such root has some order $d$ dividing $n$, hence is a primitive $d$-th root. Grouping by order partitions $\\mu_n$ into the primitive sets of levels $d$ dividing $n$. Both sides are monic, so the identity is an equality of polynomials. Separability: a common root of $x^n-1$ and of the derivative $n x^{n-1}$ would vanish, while the value of $x^n-1$ at zero is $-1$. Hence the $n$ roots are distinct. Integrality proceeds by induction on $n$. The case $n=1$ is $\\Phi_1(x)=x-1$. Write $x^n-1=\\Phi_n\\Psi_n$ with $\\Psi_n=\\prod_{d\\mid n,\\,d<n}\\Phi_d$. The inductive hypothesis places the monic polynomial $\\Psi_n$ in $\\mathbb Z[x]$. Division by a monic polynomial stays inside $\\mathbb Z[x]$, so the quotient $\\Phi_n$ is monic in $\\mathbb Z[x]$.

**Prop. 4A.4** (Levels three, four, and five).

$$\\Phi_3(x)=x^2+x+1,\\qquad \\Phi_4(x)=x^2+1,\\qquad \\Phi_5(x)=x^4+x^3+x^2+x+1$$

*Proof.*

Level one: $\\Phi_1(x)=x-1$. Level two: $x^2-1=(x-1)(x+1)$, hence $\\Phi_2(x)=x+1$. Level three: $x^3-1=(x-1)(x^2+x+1)$, and three is prime, so the second factor is $\\Phi_3$. Directly, $1+\\omega+\\omega^2=0$ is the vanishing of $\\Phi_3$ at ternary contact. Level four: $x^4-1=(x^2-1)(x^2+1)=\\Phi_1\\Phi_2\\Phi_4$, hence $\\Phi_4(x)=x^2+1$. Directly, $i^2+1=0$ is the vanishing of $\\Phi_4$ at square-rotation. Level five: five is prime, so $x^5-1=(x-1)\\Phi_5(x)$, and geometric summation is $(x^5-1)/(x-1)=x^4+x^3+x^2+x+1=\\Phi_5(x)$.

**Thm. 4A.5** (The twelfth cyclotomic polynomial).

$$\\Phi_{12}(x)=x^4-x^2+1$$

*Proof.*

The divisors of twelve are $1,2,3,4,6,12$. Lemma 4A.3 gives $x^{12}-1=\\Phi_1\\Phi_2\\Phi_3\\Phi_4\\Phi_6\\Phi_{12}$. Split the left side as $x^{12}-1=(x^6-1)(x^6+1)$. For the first factor, the divisors of six yield $x^6-1=\\Phi_1\\Phi_2\\Phi_3\\Phi_6$, and

$$x^6-1=(x^3-1)(x^3+1)=(x-1)(x^2+x+1)(x+1)(x^2-x+1)$$

identifies $\\Phi_6(x)=x^2-x+1$. For the second factor, the sum of cubes at $u=x^2$ is $x^6+1=(x^2)^3+1=(x^2+1)(x^4-x^2+1)$. The factor $x^2+1$ is $\\Phi_4$. Therefore

$$x^{12}-1=\\Phi_1\\Phi_2\\Phi_3\\Phi_4\\Phi_6\\cdot(x^4-x^2+1)$$

Comparison with the product formula identifies $\\Phi_{12}(x)=x^4-x^2+1$. Degree four matches the totient: the residues coprime to twelve are the odd classes free of three, namely $1,5,7,11$, four in number, or $\\phi(12)=12(1-1/2)(1-1/3)=4$.

**Thm. 4A.6** (Irreducibility of the cyclotomic polynomial).

For every $n\\ge 1$, the polynomial $\\Phi_n$ is irreducible over $\\mathbb Q$. Consequently $[\\mathbb Q(\\xi_n):\\mathbb Q]=\\phi(n)$.

*Proof.*

Gauss’s lemma: the product of primitive polynomials in $\\mathbb Z[x]$ is primitive. Indeed, a prime $p$ dividing every coefficient of such a product $fg$ would give $\\overline f\\,\\overline g=0$ in the integral domain $\\mathbb F_p[x]$, hence $\\overline f=0$ or $\\overline g=0$, contrary to primitivity. Consequence: if a monic $F\\in\\mathbb Z[x]$ factors as $F=fg$ with $f,g$ monic in $\\mathbb Q[x]$, clearing denominators writes $a F=f_0 g_0$ with $f_0,g_0$ primitive in $\\mathbb Z[x]$ and $a\\in\\mathbb Z$; primitivity of the product forces $a=\\pm 1$, and matching leading coefficients gives $a=1$ with $f,g\\in\\mathbb Z[x]$.

Let $\\xi=\\xi_n$, and let $f$ be the monic minimal polynomial of $\\xi$ over $\\mathbb Q$. Gauss’s lemma places $f\\in\\mathbb Z[x]$. Lemma 4A.3 places $\\Phi_n$ in $\\mathbb Z[x]$ as well, monic, with $f$ as a factor. Write $\\Phi_n=fg$ with $g\\in\\mathbb Z[x]$ monic. The claim is that every primitive $n$-th root is a root of $f$, hence $f=\\Phi_n$.

It is enough to show: if $f(\\xi)=0$ and $p$ is a prime coprime to $n$, then $f(\\xi^p)=0$. Every integer $a$ coprime to $n$ is a product of such primes, and iteration transports the vanishing from $\\xi$ to $\\xi^a$. Suppose, toward a collision, that $f(\\xi^p)$ fails to vanish. Then $g(\\xi^p)=0$, because $\\xi^p$ remains primitive and therefore remains a root of $\\Phi_n$. So $\\xi$ is a root of $g(x^p)$. Hence $f$ divides $g(x^p)$ in $\\mathbb Q[x]$, and Gauss’s lemma upgrades the division to $g(x^p)=f(x)h(x)$ in $\\mathbb Z[x]$. Reduce modulo $p$. In $\\mathbb F_p[x]$ the Frobenius endomorphism is a ring homomorphism, and Fermat’s identity on coefficients gives the Freshman identity

$$\\overline g(x)^p=\\overline g(x^p)=\\overline f(x)\\,\\overline h(x)$$

Every irreducible factor of $\\overline f$ therefore divides $\\overline g$. The two reductions share a common irreducible, so $x^n-1$ has a repeated factor over $\\mathbb F_p$. A repeated root would be a common root of $x^n-1$ and of $n x^{n-1}$. The prime $p$ is coprime to $n$, so $n$ remains invertible in $\\mathbb F_p$. The only root of the derivative is then zero, while the value of $x^n-1$ at zero is $-1$. Collision. Therefore $f(\\xi^p)=0$. Hence every primitive $n$-th root is a root of $f$, and $f=\\Phi_n$. The degree of the simple extension is the degree of that polynomial, which is $\\phi(n)$. Dedekind–Kummer reads the same collision in the ring of integers: a repeated factor of $\\Phi_n$ modulo $p$ would be a repeated prime factor of $p$ in $\\mathbb Z[\\xi_n]$, while ramification of $p$ in the cyclotomic extension occurs only at primes dividing $n$.

**Thm. 4A.7** (Galois group of the cyclotomic field).

The extension $\\mathbb Q(\\xi_n)/\\mathbb Q$ is Galois. Every automorphism sends primitive $n$-th roots to primitive $n$-th roots, and the map $\\sigma\\mapsto a$ defined by $\\sigma(\\xi_n)=\\xi_n^a$ is a group isomorphism

$$\\mathrm{Gal}\\bigl(\\mathbb Q(\\xi_n)/\\mathbb Q\\bigr)\\xrightarrow{\\sim}(\\mathbb Z/n\\mathbb Z)^\\times$$

with $\\sigma_a\\circ\\sigma_b=\\sigma_{ab}$.

*Proof.*

The polynomial $x^n-1$ splits completely in $\\mathbb Q(\\xi_n)$, because every $n$-th root is a power of $\\xi_n$. It is separable by the derivative test of Lemma 4A.3. A splitting field of a separable polynomial is Galois. An automorphism $\\sigma$ preserves $\\xi_n^n=1$, hence sends $\\xi_n$ to some $n$-th root of unity. Automorphisms preserve multiplicative order, so a primitive root remains primitive under the Galois action. Primitive roots are the powers $\\xi_n^a$ with $\\gcd(a,n)=1$, hence $\\sigma(\\xi_n)=\\xi_n^a$ for a unique such class $a$. This is an injective homomorphism into the unit group: an automorphism of $\\mathbb Q(\\xi_n)$ is determined by the image of $\\xi_n$. The two groups have equal finite cardinality $\\phi(n)$ by Theorem 4A.6, so the embedding is an isomorphism. Composition is $(\\sigma_a\\circ\\sigma_b)(\\xi_n)=\\sigma_a(\\xi_n^b)=\\xi_n^{ab}$ .

The general theory is now in hand. For the Catalan pair the conductor is twelve, and the same conclusions admit a fully elementary deduction that never leaves the biquadratic field $\\mathbb Q(i,\\sqrt 3)$. That is the Pythagorean reading: the twelve-point of the rotor is the vertex of a $1{:}2{:}\\sqrt 3$ triangle.

**Thm. 4A.8** (The twelfth cyclotomic field is biquadratic).

Let $\\xi=\\xi_{12}=e^{i\\pi/6}$. Then $\\mathbb Q(\\xi)=\\mathbb Q(i,\\sqrt 3)$, and the extension has degree four over $\\mathbb Q$.

*Proof.*

Write $\\xi$ for $\\xi_{12}$. Then $\\xi^{12}=1$ and, by Theorem 4A.5, $\\xi^4-\\xi^2+1=0$. Palindromic reduction: $\\xi$ is a unit, so multiplication by $\\xi^{-2}$ is legitimate, and $\\xi^2-1+\\xi^{-2}=0$, hence $\\xi^2+\\xi^{-2}=1$. Set $\\gamma:=\\xi+\\xi^{-1}$. Expansion gives

$$\\gamma^2=\\xi^2+2+\\xi^{-2}=(\\xi^2+\\xi^{-2})+2=3$$

Hence $\\gamma^2=3$, so $\\sqrt 3\\in\\mathbb Q(\\xi)$ (the rotor value $R(\\pi/6)$ selects the positive real $\\gamma$ ). Next, from $\\xi^{12}-1=0$ one has $(\\xi^6-1)(\\xi^6+1)=0$. The order of $\\xi$ is twelve, so $\\xi^6$ is distinct from one. Therefore $\\xi^6=-1$. Setting $i:=\\xi^3$ yields $i^2=\\xi^6=-1$, hence $i\\in\\mathbb Q(\\xi)$. The two adjunctions give $\\mathbb Q(i,\\sqrt 3)\\subseteq\\mathbb Q(\\xi)$.

For the reverse inclusion: $\\xi$ and $\\xi^{-1}$ are the two roots of $T^2-\\gamma T+1=0$, because their sum is $\\gamma$ and their product is one. Substituting $\\gamma=\\sqrt 3$,

$$T=\\frac{\\sqrt 3\\pm\\sqrt{3-4}}{2}=\\frac{\\sqrt 3\\pm i}{2}$$

The primitive choice is $\\xi=(\\sqrt 3+i)/2$. Hence $\\xi\\in\\mathbb Q(i,\\sqrt 3)$, and the two fields coincide. Degree from the biquadratic tower. The polynomial $x^2+1$ is the minimal polynomial of $i$ over $\\mathbb Q$: it is monic of degree two, and it is free of rational roots because $x^2+1\\ge 1$ for every real $x$. Thus $[\\mathbb Q(i):\\mathbb Q]=2$. The polynomial $x^2-3$ remains irreducible over $\\mathbb Q(i)$: a root in $\\mathbb Q(i)$ would place $\\sqrt 3$ inside $\\mathbb Q(i)$, but $\\mathbb Q(\\sqrt 3)$ is real, while $i$ lies off the real line, so the two quadratic fields are distinct. Distinct quadratic extensions of $\\mathbb Q$ are unequal as subfields of $\\mathbb C$. Therefore $x^2-3$ stays irreducible over $\\mathbb Q(i)$, and

$$[\\mathbb Q(i,\\sqrt 3):\\mathbb Q(i)]=2,\\qquad [\\mathbb Q(i,\\sqrt 3):\\mathbb Q]=4$$

Combined with the identification of fields, $[\\mathbb Q(\\xi_{12}):\\mathbb Q]=4$. This is the elementary form of Theorem 4A.6 at $n=12$.

**Prop. 4A.9** (Minimal polynomial of the Pythagorean generator).

Let $\\alpha=\\sqrt 3+i$. Then $\\alpha=2\\xi_{12}$, and the minimal polynomial of $\\alpha$ over $\\mathbb Q$ is $x^4-4x^2+16$. The same identity recovers $\\Phi_{12}$ as the minimal polynomial of $\\xi_{12}$.

*Proof.*

From Theorem 4A.8, $\\xi_{12}=(\\sqrt 3+i)/2$, hence $\\alpha=2\\xi_{12}$. Isolate the square-rotation and expand:

$$\\alpha-i=\\sqrt 3,\\qquad (\\alpha-i)^2=3,\\qquad \\alpha^2-2i\\alpha+i^2=3$$

$$\\alpha^2-2i\\alpha=4,\\qquad i=\\frac{\\alpha^2-4}{2\\alpha}$$

Square both sides, using $i^2=-1$:

$$-1=\\frac{(\\alpha^2-4)^2}{4\\alpha^2},\\qquad -4\\alpha^2=\\alpha^4-8\\alpha^2+16$$

$$0=\\alpha^4-4\\alpha^2+16$$

Thus $\\alpha$ is a root of $x^4-4x^2+16$. Substitute $\\alpha=2\\xi$:

$$(2\\xi)^4-4(2\\xi)^2+16=16(\\xi^4-\\xi^2+1)$$

Vanishing of the left side is vanishing of $\\Phi_{12}(\\xi)$. Since $[\\mathbb Q(\\xi):\\mathbb Q]=4$ by Theorem 4A.8, and since $\\Phi_{12}$ is monic of degree four and vanishes at $\\xi$, the polynomial $\\Phi_{12}$ is the minimal polynomial of $\\xi$. Irreducibility of $\\Phi_{12}$ over $\\mathbb Q$ is this degree count, obtained without reduction modulo a prime. Equivalently, a factorization of $x^4-x^2+1$ in $\\mathbb Z[x]$ is free of linear factors because $\\Phi_{12}(\\pm 1)=1-1+1=1$, and a quadratic factorization $(x^2+ax+b)(x^2+cx+d)$ forces $a+c=0$, $ad+bc=0$, $bd=1$, $b+d+ac=-1$. Then $(b,d)=(\\pm 1,\\pm 1)$ with equal signs, and $c=-a$, so $a(d-b)=0$. The branch $a=0$ requires $b+d=-1$, which neither pair of units satisfies. The branch $d=b$ requires $2b-a^2=-1$: for $b=1$ one obtains $a^2=3$, free of square form in $\\mathbb Z$; for $b=-1$ one obtains $a^2=-1$, likewise free of integer solution. Collision in every branch.

**Thm. 4A.10** (Galois group at level twelve).

Write $\\sigma_a$ for the unique automorphism of $\\mathbb Q(\\xi_{12})$ sending $\\xi_{12}$ to $\\xi_{12}^a$. Then

$$\\mathrm{Gal}\\bigl(\\mathbb Q(\\xi_{12})/\\mathbb Q\\bigr)=\\{\\sigma_1,\\sigma_5,\\sigma_7,\\sigma_{11}\\}\\cong(\\mathbb Z/12\\mathbb Z)^\\times\\cong C_2\\times C_2$$

Every non-identity element has order two: $5^2\\equiv 7^2\\equiv 11^2\\equiv 1\\pmod{12}$. On the biquadratic presentation the same group is generated by

$$\\tau:\\,i\\mapsto -i,\\ \\sqrt 3\\mapsto\\sqrt 3,\\qquad \\sigma:\\,i\\mapsto i,\\ \\sqrt 3\\mapsto -\\sqrt 3$$

*Proof.*

Theorem 4A.7 at $n=12$ identifies the Galois group with $(\\mathbb Z/12\\mathbb Z)^\\times=\\{1,5,7,11\\}$. Each of $5,7,11$ squares to the identity class, and the product of any two distinct non-identity classes is the third: $5\\cdot 7\\equiv 11$, $5\\cdot 11\\equiv 7$, $7\\cdot 11\\equiv 5\\pmod{12}$. A group of order four in which every non-identity element has order two is $C_2\\times C_2$. Independently, from Theorem 4A.8: the extension $\\mathbb Q(i,\\sqrt 3)/\\mathbb Q$ is the compositum of two distinct quadratic Galois extensions, hence Galois with group contained in $C_2\\times C_2$. Degree four forces equality. The involution $\\tau$ is complex conjugation on $\\mathbb Q(\\xi_{12})$, sending $\\xi$ to $\\xi^{-1}=\\xi^{11}$, hence $\\tau=\\sigma_{11}$. Tracking the primitive root,

$$\\sigma_5(i)=\\sigma_5(\\xi^3)=\\xi^{15}=\\xi^3=i$$

$$\\sigma_5(\\sqrt 3)=\\sigma_5(\\xi+\\xi^{11})=\\xi^5+\\xi^{55}=\\xi^5+\\xi^7=-\\sqrt 3$$

because $\\xi^6=-1$ sends each of $\\xi$ and $\\xi^{11}$ to its negative counterpart. Hence $\\sigma=\\sigma_5$. The remaining element is the composite $\\sigma\\circ\\tau=\\sigma_5\\circ\\sigma_{11}=\\sigma_{55}=\\sigma_7$ , which sends $i$ to $-i$ and $\\sqrt 3$ to $-\\sqrt 3$.

**Prop. 4A.11** (Twin-corridor classes).

Among the four units modulo twelve, the classes $5$ and $11$ are the twin-corridor classes: odd, coprime to six, and the two units congruent to $5$ modulo six. A prime $p>3$ occupies a twin dipole as lower term exactly when $p\\equiv 5$ or $p\\equiv 11\\pmod{12}$. Those are the residue labels of $\\sigma_5$ and of $\\sigma_{11}$.

*Proof.*

The four units are odd and coprime to three, hence coprime to six. Reducing them modulo six: $1\\equiv 1,\\quad 5\\equiv 5,\\quad 7\\equiv 1,\\quad 11\\equiv 5\\pmod 6$ . The two units congruent to $5$ modulo six are therefore $5$ and $11$. Equivalently they are the two units congruent to $-1$ modulo six. Theorem T.6 already deduced that a twin dipole of primes larger than three occupies one of those two classes at the lower term: the complementary classes $1$ and $7$ send the upper term onto a multiple of three. A prime $p>3$ is unramified in $\\mathbb Q(\\xi_{12})$ — the ramified primes are the Catalan generators two and three, which divide the conductor twelve. Its residue class modulo twelve is its Frobenius element under the isomorphism of Theorem 4A.10. Twin-corridor primes are those whose Frobenius is $\\sigma_5$ or $\\sigma_{11}$.

**Thm. 4A.12** (Three quadratic subfields).

The field $\\mathbb Q(\\xi_{12})$ contains exactly three quadratic subfields, the fixed fields of the three index-two subgroups:

$$\\mathrm{Fix}\\langle\\sigma_5\\rangle=\\mathbb Q(i),\\quad \\mathrm{Fix}\\langle\\sigma_{11}\\rangle=\\mathbb Q(\\sqrt 3),\\quad \\mathrm{Fix}\\langle\\sigma_7\\rangle=\\mathbb Q(\\sqrt{-3})$$

Square-rotation generates the first; the real Pythagorean generator generates the second; ternary contact generates the third, because $\\omega=\\xi_{12}^4$ and $\\mathbb Q(\\omega)=\\mathbb Q(\\sqrt{-3})$.

*Proof.*

A Galois extension of group $C_2\\times C_2$ has exactly three subgroups of index two, hence exactly three quadratic subfields. From the explicit action of Theorem 4A.10:

$$\\sigma_5(i)=i,\\ \\sigma_5(\\sqrt 3)=-\\sqrt 3,\\qquad \\sigma_{11}(i)=-i,\\ \\sigma_{11}(\\sqrt 3)=\\sqrt 3$$

$$\\sigma_7(i)=-i,\\ \\sigma_7(\\sqrt 3)=-\\sqrt 3,\\qquad \\sigma_7(i\\sqrt 3)=i\\sqrt 3$$

The three fixed fields are therefore $\\mathbb Q(i)$, $\\mathbb Q(\\sqrt 3)$, and $\\mathbb Q(\\sqrt{-3})$. Ternary contact sits in the third: $\\xi_{12}^4=e^{2\\pi i/3}=\\omega$, and $\\Phi_3$ is the minimal polynomial of $\\omega$ . Completing the square in $\\omega^2+\\omega+1=0$ yields $(\\omega+\\tfrac12)^2=-3/4$, so $\\mathbb Q(\\omega)=\\mathbb Q(\\sqrt{-3})$. The compositum identity $\\mathbb Q(\\xi_{12})=\\mathbb Q(i,\\omega)=\\mathbb Q(\\xi_4,\\xi_3)$ is the same biquadratic, written as the compositum of square-rotation with ternary contact. Because four and three are coprime, the Chinese remainder theorem on the conductor $12=4\\cdot 3$ recovers

$$(\\mathbb Z/12\\mathbb Z)^\\times\\cong(\\mathbb Z/4\\mathbb Z)^\\times\\times(\\mathbb Z/3\\mathbb Z)^\\times\\cong C_2\\times C_2$$

The inverted lattice of the Galois correspondence is $\\mathbb Q(\\xi_{12})\\supset\\mathbb Q(i),\\,\\mathbb Q(\\sqrt{-3}),\\,\\mathbb Q(\\sqrt 3)\\supset\\mathbb Q$ . Each quadratic is Galois over $\\mathbb Q$. The three involutions are the three ways of sending one Pythagorean generator to its negative while keeping or reversing the other.

**Cor. 4A.13** (Two extensions of one pair).

Kappa occupies the purely transcendental extension $\\mathbb Q(\\log_2 3)$ of $\\mathbb Q$. The cyclotomic home of the Catalan pair occupies $\\mathbb Q(\\xi_{12})$. These are two extensions of one pair of generators. The first is arithmetic: finite, Galois, a field of roots of unity. The second is transcendental: the comma, residual phase of twelve fifths against seven octaves. They share the generators two and three, and they share the integer twelve.

*Proof.*

Theorem 4.4 supplies transcendence of $\\log_2 3$. Theorem 4.5 places $\\kappa=12\\log_2 3-19$ in that same simple transcendental extension: the relation $\\log_2 3=(\\kappa+19)/12$ is an equality in $\\mathbb Q(\\kappa)$, so $\\mathbb Q(\\kappa)=\\mathbb Q(\\log_2 3)$. Linear independence of $\\{1,\\log_2 3\\}$ over $\\mathbb Q$ is Corollary 4.6. This is the transcendental office of the pair $(2,3)$: dyadic logarithm of the ternary generator, residual after twelve fifth-transports against seven octave-transports.

The arithmetic office is the field constructed in this section. Two produces square-rotation through fourfold covering: the order of $i$ is $2^2=4$. Three produces ternary contact through threefold covering: the order of $\\omega$ is three. The compositum of the two cyclotomic fields is the cyclotomic field of the least common multiple of the orders,

$$\\mathbb Q(i,\\omega)=\\mathbb Q(\\xi_4,\\xi_3)=\\mathbb Q(\\xi_{12})$$

by Theorems 4A.8 and 4A.12. The conductor twelve is $2^2\\cdot 3$, assembled from the same two generators. Those generators are precisely the ramified primes of $\\mathbb Q(\\xi_{12})/\\mathbb Q$. The integer twelve that conducts the cyclotomic field is the same integer that counts the fifths in kappa. On the rotor, twelve is the covering degree of the Pythagorean compass $\\mu_{12}$. In the comma, twelve is the number of ternary transports that nearly close against a dyadic lattice. One integer, two extensions: a finite Galois arithmetic of roots of unity, and a transcendental residual of the same winding. The pair $(2,3)$ is the common source.

Square-rotation clothes the unit gap of Section 3: $i^2=-1=2^3-3^2$. Ternary contact clothes the first odd prime as a threefold root. Their compositum is Pythagorean cyclotomy. Twin dipoles occupy two of the four Galois classes of that compositum. Kappa occupies the transcendental extension generated by the same pair. Arithmetic of roots of unity on one side; retained phase of the comma on the other. The Dynamic Field conducts both.

#### 7A `weierstrass-gamma.tsx`

### §7A — Weierstrass product, reflection, duplication

Theorem 7.1 already supplies uniqueness: the unique log-convex map $f:(0,\\infty)\\to(0,\\infty)$ with $f(1)=1$ and $f(s+1)=s\\,f(s)$ is $\\Gamma$. The Gauss limit is the explicit writing of that interpolant on the positive line,

$$\\Gamma(s)=\\lim_{n\\to\\infty}\\frac{n!\\,n^{s}}{s(s+1)\\cdots(s+n)}$$

valid for every $s>0$. The present section extracts the Weierstrass product from that limit, continues $\\Gamma$ as a meromorphic function on the plane, and reads reflection and Legendre duplication as equalities of products. Every estimate is written. Every cancellation is written. The argument is deduction from the Gauss limit, from integral comparison, and from Euler’s sine product.

**Def. 7A.1** (Euler–Mascheroni constant).

Write $H_n=\\sum_{k=1}^n 1/k$ for the partial harmonic sums. The Euler–Mascheroni constant is the limit

$$\\gamma:=\\lim_{n\\to\\infty}\\bigl(H_n-\\log n\\bigr)$$

once that limit is shown to exist as a finite real number.

**Lem. 7A.2** (Existence of the limit by integral comparison).

The sequence $a_n:=H_n-\\log n$ is decreasing and bounded from below by zero. Hence $a_n$ converges to a limit $\\gamma$ satisfying $0\\le\\gamma\\le 1$.

*Proof.*

The map $x\\mapsto 1/x$ is positive and decreasing on $(0,\\infty)$. For each integer $k\\ge 1$ the integral across the unit interval $[k,k+1]$ is trapped between the endpoint values:

$$\\frac{1}{k+1}\\le\\int_k^{k+1}\\frac{dx}{x}\\le\\frac{1}{k}$$

Summing from $k=1$ to $k=n-1$ produces

$$\\sum_{k=1}^{n-1}\\frac{1}{k+1}\\le\\int_1^{n}\\frac{dx}{x}\\le\\sum_{k=1}^{n-1}\\frac{1}{k}$$

The middle integral is $\\log n$. The left sum is $H_n-1$. The right sum is $H_{n-1}$. Thus

$$H_n-1\\le\\log n\\le H_{n-1}=H_n-\\frac{1}{n}$$

The right-hand comparison rearranges as $H_n-\\log n\\ge 1/n>0$, so $a_n$ is bounded from below by zero. The left-hand comparison rearranges as $H_n-\\log n\\le 1$, so $a_n\\le 1$.

Monotonicity remains. The successive difference is

$$a_{n+1}-a_n=\\frac{1}{n+1}-\\log(n+1)+\\log n=\\frac{1}{n+1}-\\log\\Bigl(1+\\frac{1}{n}\\Bigr)$$

For $x>0$ the tangent comparison $\\log(1+x)>x/(1+x)$ holds, because the function $u\\mapsto\\log(1+u)-u/(1+u)$ vanishes at zero and has derivative $u/(1+u)^2>0$ for $u>0$. Substituting $x=1/n$ yields

$$\\log\\Bigl(1+\\frac{1}{n}\\Bigr)>\\frac{1/n}{1+1/n}=\\frac{1}{n+1}$$

Hence $a_{n+1}-a_n<0$, and $a_n$ is strictly decreasing. A decreasing sequence bounded from below converges to a finite limit. That limit is $\\gamma$, and the bounds $0< a_n\\le 1$ pass to the limit as $0\\le\\gamma\\le 1$.

A matching integral remainder records the rate. From the same comparison on each interval $[k,k+1]$ one has

$$0<\\bigl(H_n-\\log n\\bigr)-\\gamma=\\sum_{k=n}^{\\infty}\\Bigl(\\frac{1}{k}-\\log\\bigl(1+\\tfrac{1}{k}\\bigr)\\Bigr)$$

and the expansion $1/k-\\log(1+1/k)=O(k^{-2})$ shows that the tail is $O(n^{-1})$. In particular $H_n-\\log n=\\gamma+O(n^{-1})$.

**Thm. 7A.3** (Weierstrass product).

For every complex $s$ outside the nonpositive integers,

$$\\frac{1}{\\Gamma(s)}=s\\,e^{\\gamma s}\\prod_{n=1}^{\\infty}\\Bigl(1+\\frac{s}{n}\\Bigr)e^{-s/n}$$

The identity is deduced from the Gauss limit by taking logarithms and identifying $\\gamma$.

*Proof.*

Begin on the positive line, where the Gauss limit is already available from Theorem 7.1. Write

$$\\frac{1}{\\Gamma(s)}=\\lim_{N\\to\\infty}\\frac{s(s+1)\\cdots(s+N)}{N!\\,N^{s}}$$

The finite ratio rearranges as a truncated product:

$$\\frac{s(s+1)\\cdots(s+N)}{N!\\,N^{s}}=s\\prod_{n=1}^{N}\\Bigl(1+\\frac{s}{n}\\Bigr)\\,N^{-s}$$

Insert the compensating exponential factors $e^{-s/n}$, which multiply to $\\exp(-s H_N)$:

$$\\prod_{n=1}^{N}\\Bigl(1+\\frac{s}{n}\\Bigr)N^{-s}=\\Biggl(\\prod_{n=1}^{N}\\Bigl(1+\\frac{s}{n}\\Bigr)e^{-s/n}\\Biggr)\\exp\\bigl(s(H_N-\\log N)\\bigr)$$

Equivalently, taking logarithms of the Gauss truncation,

$$\\log\\frac{s(s+1)\\cdots(s+N)}{N!\\,N^{s}}=\\log s+\\sum_{n=1}^{N}\\Biggl(\\log\\Bigl(1+\\frac{s}{n}\\Bigr)-\\frac{s}{n}\\Biggr)+s(H_N-\\log N)$$

The prefactor $s$ is independent of $N$. Sending $N$ to infinity, Lemma 7A.2 replaces $H_N-\\log N$ by $\\gamma$, and the series of logarithms converges by the estimate of Lemma 7A.4. The Gauss limit therefore becomes

$$\\frac{1}{\\Gamma(s)}=s\\,e^{\\gamma s}\\prod_{n=1}^{\\infty}\\Bigl(1+\\frac{s}{n}\\Bigr)e^{-s/n}$$

on $(0,\\infty)$. Both sides are holomorphic on the complement of the nonpositive integers: the right-hand side by Lemma 7A.4, the left-hand side as a locally uniform limit of the Gauss ratios away from those points, and later as the reciprocal of the entire function of Theorem 7A.5. Identity on a nonempty open set extends by analytic continuation to that complement.

**Lem. 7A.4** (Uniform convergence of the product).

Let $K$ be a compact subset of $\\mathbb C\\setminus\\{0,-1,-2,\\ldots\\}$. The infinite product

$$\\prod_{n=1}^{\\infty}\\Bigl(1+\\frac{s}{n}\\Bigr)e^{-s/n}$$

converges uniformly on $K$. The estimate governing convergence is

$$\\Bigl\\lvert\\log\\Bigl(1+\\frac{s}{n}\\Bigr)-\\frac{s}{n}\\Bigr\\rvert=O\\Bigl(\\frac{\\lvert s\\rvert^{2}}{n^{2}}\\Bigr)$$

uniformly for $s\\in K$ and all sufficiently large $n$.

*Proof.*

Fix the compact $K$. Then $R:=\\sup_{s\\in K}\\lvert s\\rvert$ is finite, and the distance from $K$ to the nonpositive integers is a positive number $\\delta$. Choose an integer $N>2R$ large enough that every pole $-m$ with $m\\ge N$ lies outside a $\\delta$-neighbourhood of $K$. For $n\\ge N$ and $s\\in K$ one has $\\lvert s/n\\rvert\\le 1/2$, so the principal branch of $\\log(1+s/n)$ is holomorphic on a neighbourhood of $K$.

For $\\lvert z\\rvert\\le 1/2$ write the integral remainder

$$\\log(1+z)-z=\\int_0^{z}\\Bigl(\\frac{1}{1+t}-1\\Bigr)dt=-\\int_0^{z}\\frac{t}{1+t}\\,dt$$

Along the segment from $0$ to $z$ one has $\\lvert t\\rvert\\le\\lvert z\\rvert\\le 1/2$, hence $\\lvert 1+t\\rvert\\ge 1/2$ and $\\lvert t/(1+t)\\rvert\\le 2\\lvert t\\rvert$. Therefore

$$\\lvert\\log(1+z)-z\\rvert\\le\\int_0^{\\lvert z\\rvert}2u\\,du=\\lvert z\\rvert^{2}$$

Substituting $z=s/n$ yields, uniformly on $K$ for $n\\ge N$,

$$\\Bigl\\lvert\\log\\Bigl(1+\\frac{s}{n}\\Bigr)-\\frac{s}{n}\\Bigr\\rvert\\le\\frac{\\lvert s\\rvert^{2}}{n^{2}}\\le\\frac{R^{2}}{n^{2}}$$

The comparison series $\\sum_{n\\ge N} R^{2}/n^{2}$ converges. The Weierstrass criterion for infinite products of holomorphic functions then applies: writing $f_n(s)=(1+s/n)e^{-s/n}$, one has $\\log f_n(s)=\\log(1+s/n)-s/n$, so

$$\\sum_{n\\ge N}\\bigl\\lvert\\log f_n(s)\\bigr\\rvert\\le R^{2}\\sum_{n\\ge N}n^{-2}<\\infty$$

uniformly on $K$. Uniform convergence of the series of logarithms yields uniform convergence of the product $\\prod_{n\\ge N} f_n(s)$ to a holomorphic function on a neighbourhood of $K$, vanishing-free on $K$ because each $\\lvert\\log f_n\\rvert$ is small for large $n$ and the finite prefix $\\prod_{n=1}^{N-1} f_n$ is holomorphic and vanishing-free on $K$ by the choice of $K$.

The same bound gives an estimate free of the logarithm, for later use on the whole plane. For $\\lvert w\\rvert\\le 1/2$, along the segment one has $\\lvert e^{t}\\rvert\\le e^{1/2}<2$, hence

$$\\lvert e^{w}-1\\rvert=\\Bigl\\lvert\\int_0^{w}e^{t}\\,dt\\Bigr\\rvert\\le 2\\lvert w\\rvert,\\qquad \\lvert e^{w}-1-w\\rvert=\\Bigl\\lvert\\int_0^{w}(e^{t}-1)\\,dt\\Bigr\\rvert\\le\\int_0^{\\lvert w\\rvert}2u\\,du=\\lvert w\\rvert^{2}$$

and therefore

$$\\bigl\\lvert(1-w)e^{w}-1\\bigr\\rvert=\\bigl\\lvert(e^{w}-1-w)-w(e^{w}-1)\\bigr\\rvert\\le\\lvert w\\rvert^{2}+2\\lvert w\\rvert^{2}=3\\lvert w\\rvert^{2}$$

with $w=-s/n$. Thus $\\lvert f_n(s)-1\\rvert\\le 3\\lvert s\\rvert^{2}/n^{2}$ whenever $\\lvert s/n\\rvert\\le 1/2$.

**Thm. 7A.5** (Meromorphic continuation).

The right-hand side of the Weierstrass formula continues $1/\\Gamma$ to an entire function. Consequently $\\Gamma$ continues as a meromorphic function on $\\mathbb C$, with simple poles at $s=0,-1,-2,\\ldots$ and holomorphic and vanishing-free elsewhere.

*Proof.*

Each factor $(1+s/n)e^{-s/n}$ is entire. On an arbitrary compact $K\\subset\\mathbb C$ the bound $\\lvert s\\rvert\\le R$ holds for some $R$, and for $n>2R$ the estimate $\\lvert f_n(s)-1\\rvert\\le 3R^{2}/n^{2}$ of Lemma 7A.4 is available on the whole of $K$. The series $\\sum\\lvert f_n-1\\rvert$ converges uniformly on $K$, so the infinite product of entire functions converges uniformly on compacta of the plane and is entire. Multiplication by the entire prefactor $s\\,e^{\\gamma s}$ preserves entireness. The resulting entire function vanishes exactly where a factor vanishes: at $s=0$ from the prefactor, and at $s=-n$ from the $n$-th product factor. Each such zero is simple, because the remaining factors are nonvanishing there: $e^{\\gamma s}\\ne 0$ everywhere, and $1+s/m=0$ holds for at most one index $m$.

Therefore $1/\\Gamma$ is entire with simple zeros at the nonpositive integers, and $\\Gamma$ is meromorphic on the plane with simple poles at those same points, holomorphic and nonvanishing on the complementary open set.

**Cor. 7A.6** (Residues).

The residue of $\\Gamma$ at $s=-k$, for each integer $k\\ge 0$, is

$$\\operatorname{Res}_{s=-k}\\Gamma(s)=\\frac{(-1)^{k}}{k!}$$

*Proof.*

The functional equation $\\Gamma(s+1)=s\\,\\Gamma(s)$, already granted on $(0,\\infty)$ by Theorem 7.1 and extended meromorphically by Theorem 7A.5, iterates to

$$\\Gamma(s)=\\frac{\\Gamma(s+k+1)}{s(s+1)\\cdots(s+k)}$$

The numerator is holomorphic and equal to $\\Gamma(1)=1$ at $s=-k$. The denominator has a simple zero at $s=-k$, with

$$s(s+1)\\cdots(s+k)=\\bigl(s(s+1)\\cdots(s+k-1)\\bigr)\\,(s+k)$$

Evaluating the first parenthesis at $s=-k$ produces

$$(-k)(-k+1)\\cdots(-1)=(-1)^{k}\\,k\\,(k-1)\\cdots 1=(-1)^{k}\\,k!$$

Hence, in a punctured neighbourhood of $s=-k$,

$$\\Gamma(s)=\\frac{\\Gamma(s+k+1)}{(-1)^{k}\\,k!\\,(s+k)}\\bigl(1+O(s+k)\\bigr)$$

and the simple-pole Laurent coefficient is $1/\\bigl((-1)^{k} k!\\bigr)=(-1)^{k}/k!$. In particular the residue at the origin is $1$, recovering $\\Gamma(s)\\sim 1/s$ from $\\Gamma(s)=\\Gamma(s+1)/s$ and $\\Gamma(1)=1$.

**Thm. 7A.7** (Reflection formula).

For every complex $s$ outside the integers,

$$\\Gamma(s)\\,\\Gamma(1-s)=\\frac{\\pi}{\\sin(\\pi s)}$$

*Proof.*

Form the Weierstrass product for $\\Gamma(s)$ and for $\\Gamma(-s)$. Theorem 7A.3 supplies

$$\\frac{1}{\\Gamma(s)}=s\\,e^{\\gamma s}\\prod_{n=1}^{\\infty}\\Bigl(1+\\frac{s}{n}\\Bigr)e^{-s/n}$$

$$\\frac{1}{\\Gamma(-s)}=(-s)\\,e^{-\\gamma s}\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{s}{n}\\Bigr)e^{s/n}$$

Multiply these identities. The exponential prefactors cancel:

$$e^{\\gamma s}\\,e^{-\\gamma s}=1$$

Each pair of compensating product factors cancels:

$$e^{-s/n}\\,e^{s/n}=1$$

The remaining linear factors multiply as

$$s\\cdot(-s)\\prod_{n=1}^{\\infty}\\Bigl(1+\\frac{s}{n}\\Bigr)\\Bigl(1-\\frac{s}{n}\\Bigr)=-s^{2}\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{s^{2}}{n^{2}}\\Bigr)$$

Therefore

$$\\frac{1}{\\Gamma(s)\\,\\Gamma(-s)}=-s^{2}\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{s^{2}}{n^{2}}\\Bigr)$$

The functional equation at the point $-s$ reads $\\Gamma(1-s)=(-s)\\,\\Gamma(-s)$, which is the identity $\\Gamma(z+1)=z\\,\\Gamma(z)$ with $z=-s$. Consequently

$$\\Gamma(s)\\,\\Gamma(1-s)=\\Gamma(s)\\,(-s)\\,\\Gamma(-s)=-s\\,\\Gamma(s)\\,\\Gamma(-s)$$

Invert:

$$\\frac{1}{\\Gamma(s)\\,\\Gamma(1-s)}=\\frac{1}{-s\\,\\Gamma(s)\\,\\Gamma(-s)}=\\frac{-s^{2}\\prod_{n=1}^{\\infty}(1-s^{2}/n^{2})}{-s}=s\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{s^{2}}{n^{2}}\\Bigr)$$

Euler’s sine product, used here as a named classical theorem, states

$$\\sin(\\pi s)=\\pi s\\prod_{n=1}^{\\infty}\\Bigl(1-\\frac{s^{2}}{n^{2}}\\Bigr)$$

The right-hand side of the inverted Gamma identity is therefore exactly $\\sin(\\pi s)/\\pi$. Hence

$$\\frac{1}{\\Gamma(s)\\,\\Gamma(1-s)}=\\frac{\\sin(\\pi s)}{\\pi}$$

and the reflection formula follows by inversion. The identity of meromorphic functions, once obtained on the complement of the integers, extends across those integers as an identity of meromorphic functions on the plane: both sides have simple poles at the integers, and the residues match by the same product.

**Cor. 7A.8** (Value at the half-integer).

Specialising the reflection formula at $s=1/2$ yields $\\Gamma(1/2)^{2}=\\pi/\\sin(\\pi/2)=\\pi$. Positivity of $\\Gamma$ on $(0,\\infty)$, from Theorem 7.1, selects the positive square root:

$$\\Gamma\\bigl(\\tfrac12\\bigr)=\\sqrt{\\pi}$$

**Thm. 7A.9** (Legendre duplication).

For every complex $s$ outside the poles of either side,

$$\\sqrt{\\pi}\\,\\Gamma(2s)=2^{2s-1}\\,\\Gamma(s)\\,\\Gamma\\bigl(s+\\tfrac12\\bigr)$$

Equivalently, the Gauss multiplication formula restricted to the case of two factors.

*Proof.*

Write the Gauss truncations

$$G_n(z)=\\frac{n!\\,n^{z}}{z(z+1)\\cdots(z+n)}$$

so that $G_n(z)\\to\\Gamma(z)$ for each $z$ off the nonpositive integers. Form the ratio that compares one even index against two odd-even slots of half the index:

$$Q_n(s):=\\frac{G_n(s)\\,G_n(s+1/2)}{G_{2n}(2s)}$$

Then $Q_n(s)\\to\\Gamma(s)\\Gamma(s+1/2)/\\Gamma(2s)$. Expanding the definition,

$$Q_n(s)=\\frac{(n!)^{2}}{(2n)!}\\cdot\\frac{n^{2s+1/2}}{(2n)^{2s}}\\cdot\\frac{(2s)(2s+1)\\cdots(2s+2n)}{\\bigl(s(s+1)\\cdots(s+n)\\bigr)\\bigl((s+1/2)(s+3/2)\\cdots(s+n+1/2)\\bigr)}$$

The power of $n$ simplifies as $n^{2s+1/2}/(2n)^{2s}=n^{1/2}\\,2^{-2s}$. For the Pochhammer quotient, factor two from each of the $2n+1$ terms in the numerator:

$$(2s)(2s+1)\\cdots(2s+2n)=\\prod_{k=0}^{2n}(2s+k)=2^{2n+1}\\prod_{k=0}^{2n}\\Bigl(s+\\frac{k}{2}\\Bigr)$$

Split the product into even and odd indices. For $k=2j$ with $j=0,\\ldots,n$ one obtains the $n+1$ factors $s(s+1)\\cdots(s+n)$. For $k=2j+1$ with $j=0,\\ldots,n-1$ one obtains the $n$ factors $(s+1/2)(s+3/2)\\cdots(s+n-1/2)$. The denominator still contains one extra factor $s+n+1/2$. Therefore

$$\\frac{(2s)(2s+1)\\cdots(2s+2n)}{\\bigl(s\\cdots(s+n)\\bigr)\\bigl((s+1/2)\\cdots(s+n+1/2)\\bigr)}=\\frac{2^{2n+1}}{s+n+1/2}$$

Collecting constants,

$$Q_n(s)=2^{1-2s}\\cdot\\frac{4^{n}(n!)^{2}\\sqrt{n}}{(2n)!}\\cdot\\frac{1}{n+s+1/2}$$

It remains to evaluate the Wallis quotient

$$W_n:=\\frac{4^{n}(n!)^{2}}{(2n)!\\,\\sqrt{n}}$$

so that $4^{n}(n!)^{2}\\sqrt{n}/(2n)! = n\\,W_n$ and

$$Q_n(s)=2^{1-2s}\\,W_n\\cdot\\frac{n}{n+s+1/2}$$

The Gauss truncation at $z=1/2$ identifies $W_n$. Indeed

$$\\Bigl(\\tfrac12\\Bigr)_{n+1}=\\tfrac12\\cdot\\tfrac32\\cdots\\bigl(n+\\tfrac12\\bigr)=\\frac{1\\cdot 3\\cdots(2n+1)}{2^{n+1}}$$

and the odd product is the quotient of a factorial by the even product,

$$1\\cdot 3\\cdots(2n+1)=\\frac{(2n+2)!}{2\\cdot 4\\cdots(2n+2)}=\\frac{(2n+2)!}{2^{n+1}(n+1)!}$$

hence

$$\\Bigl(\\tfrac12\\Bigr)_{n+1}=\\frac{(2n+2)!}{2^{2n+2}(n+1)!}$$

The Gauss truncation becomes

$$G_n\\bigl(\\tfrac12\\bigr)=\\frac{n!\\,n^{1/2}\\,2^{2n+2}(n+1)!}{(2n+2)!}$$

Substitute $(n+1)!=(n+1)\\,n!$ and $(2n+2)!=2(n+1)(2n+1)(2n)!$:

$$G_n\\bigl(\\tfrac12\\bigr)=\\frac{4^{n}(n!)^{2}\\sqrt{n}}{(2n)!}\\cdot\\frac{2}{2n+1}=W_n\\cdot\\frac{2n}{2n+1}$$

Sending $n$ to infinity, the left side tends to $\\Gamma(1/2)=\\sqrt{\\pi}$ by Corollary 7A.8, while $2n/(2n+1)\\to 1$. Therefore $W_n\\to\\sqrt{\\pi}$. Returning to the ratio,

$$\\frac{n}{n+s+1/2}\\to 1,\\qquad Q_n(s)\\to 2^{1-2s}\\sqrt{\\pi}$$

That is

$$\\frac{\\Gamma(s)\\,\\Gamma(s+1/2)}{\\Gamma(2s)}=2^{1-2s}\\sqrt{\\pi}$$

which rearranges as the Legendre identity. Both sides are meromorphic, so the equality on the positive line extends to the plane.

**Prop. 7A.10** (Digamma from the product).

Logarithmic differentiation of the Weierstrass product yields the digamma function

$$\\psi(s):=\\frac{\\Gamma'(s)}{\\Gamma(s)}=-\\gamma-\\frac{1}{s}+\\sum_{n=1}^{\\infty}\\Biggl(\\frac{1}{n}-\\frac{1}{s+n}\\Biggr)$$

on the complement of the nonpositive integers. In particular $\\psi(1)=-\\gamma$, and the recurrence $\\psi(s+1)=\\psi(s)+1/s$ holds.

*Proof.*

From Theorem 7A.3,

$$\\log\\Gamma(s)=-\\log s-\\gamma s-\\sum_{n=1}^{\\infty}\\Biggl(\\log\\Bigl(1+\\frac{s}{n}\\Bigr)-\\frac{s}{n}\\Biggr)$$

on any simply connected domain in the complement of the nonpositive integers, after a holomorphic branch of the logarithm is chosen. Lemma 7A.4 grants locally uniform convergence of the series of holomorphic summands, hence the right-hand side is holomorphic there. Termwise differentiation is legitimate by the same Weierstrass test applied to the differentiated series: on a compact $K$ in the complement, with $n>2R$,

$$\\Biggl\\lvert\\frac{1}{n}-\\frac{1}{s+n}\\Biggr\\rvert=\\frac{\\lvert s\\rvert}{n\\,\\lvert s+n\\rvert}\\le\\frac{2R}{n^{2}}$$

Differentiating term by term produces the displayed formula for $\\psi$. Setting $s=1$ collapses every summand to a telescoping difference:

$$\\psi(1)=-\\gamma-1+\\sum_{n=1}^{\\infty}\\Bigl(\\frac{1}{n}-\\frac{1}{n+1}\\Bigr)=-\\gamma-1+\\lim_{N\\to\\infty}\\Bigl(1-\\frac{1}{N+1}\\Bigr)=-\\gamma$$

The recurrence is the logarithmic derivative of $\\Gamma(s+1)=s\\,\\Gamma(s)$.

**Thm. 7A.11** (Trigamma and log-convexity).

A further differentiation produces the trigamma function

$$\\psi_1(s):=(\\log\\Gamma)''(s)=\\sum_{n=0}^{\\infty}(s+n)^{-2}$$

on the complement of the nonpositive integers. In particular $\\psi_1(s)>0$ for every real $s>0$, which is log-convexity of $\\Gamma$ on $(0,\\infty)$, recovering the curvature hypothesis of Theorem 7.1 from the product.

*Proof.*

Differentiate the series of Proposition 7A.10 term by term. For the summand of index $n\\ge 1$,

$$\\frac{d}{ds}\\Biggl(\\frac{1}{n}-\\frac{1}{s+n}\\Biggr)=(s+n)^{-2}$$

while the polar term contributes $s^{-2}$. The resulting series is

$$\\psi_1(s)=s^{-2}+\\sum_{n=1}^{\\infty}(s+n)^{-2}=\\sum_{n=0}^{\\infty}(s+n)^{-2}$$

Locally uniform convergence of the differentiated series follows from the comparison, on any compact $K$ of radius $R$ in the complement of the poles, and for $n>2R$,

$$\\lvert s+n\\rvert^{-2}\\le\\bigl(n-R\\bigr)^{-2}\\le 4n^{-2}$$

The majorant $\\sum 4n^{-2}$ is a convergent numerical series, independent of $s\\in K$. Termwise differentiation of a locally uniformly convergent series of holomorphic functions is therefore justified, and $\\psi_1$ is holomorphic off the nonpositive integers.

On the positive line each summand $(s+n)^{-2}$ is positive, so the sum is positive. The second derivative of $\\log\\Gamma$ is therefore strictly positive on $(0,\\infty)$, which is the statement that $\\log\\Gamma$ is strictly convex there. This is the log-convexity of $\\Gamma$ assumed in Bohr–Mollerup uniqueness and here deduced from the Weierstrass product. The recurrence

$$\\psi_1(s+1)=\\psi_1(s)-s^{-2}$$

is immediate from shifting the sum, and iterates to

$$\\psi_1(s)=\\sum_{k=0}^{N-1}(s+k)^{-2}+\\psi_1(s+N)$$

As $N\\to\\infty$ one has $\\psi_1(s+N)=O(N^{-1})$ from the integral comparison $\\sum_{n\\ge 0}(s+N+n)^{-2}\\le\\int_{N+s-1}^{\\infty}x^{-2}\\,dx$ for $N+s>1$, recovering the series from the recurrence alone. Thus the Gauss limit, the constant $\\gamma$, the Weierstrass product, the meromorphic continuation, the reflection formula, the Legendre duplication, and the trigamma series are one chain of deductions from the unique log-convex interpolant of the factorial.

#### 8A `mellin-weil.tsx`

### §8A — Mellin inversion and the pairing

Haar measure on the positive reals under multiplication is $dx/x$. The Mellin transform is Fourier analysis on that group.

**Def. 8A.1** (Mellin transform).

$$(\\mathcal{M}f)(s)=\\int_0^\\infty f(x)\\,x^{s}\\frac{dx}{x}$$

for $f$ of sufficient decay at $0$ and at infinity that the integral converge in a strip.

**Lem. 8A.2** (Change to the additive line).

Set $x=e^{u}$, $dx/x=du$, $g(u)=f(e^{u})$. Then

$$(\\mathcal{M}f)(\\sigma+it)=\\int_{-\\infty}^{\\infty} g(u)e^{\\sigma u}e^{itu}\\,du$$

which is the Fourier transform of $g(u)e^{\\sigma u}$ in the additive variable $t$.

*Proof.*

Substitute. The Jacobian of $x\\mapsto e^{u}$ is $e^{u}$, cancelled by the Haar factor $1/x$. The power $x^{s}=e^{su}=e^{\\sigma u}e^{itu}$ .

**Thm. 8A.3** (Mellin inversion).

If $(\\mathcal{M}f)(s)$ is holomorphic in a strip $\\alpha<\\operatorname{Re}s<\\beta$ and of sufficient decay in $t$, then for any $\\sigma$ in the strip,

$$f(x)=\\frac{1}{2\\pi i}\\int_{\\sigma-i\\infty}^{\\sigma+i\\infty}(\\mathcal{M}f)(s)\\,x^{-s}\\,ds$$

*Proof.*

Lemma 8A.2 identifies Mellin with Fourier on the additive line after the weight $e^{\\sigma u}$. Fourier inversion on $L^1\\cap L^2$ (or on Schwartz functions, then by density) recovers $g(u)e^{\\sigma u}$. Multiplying by $e^{-\\sigma u}$ recovers $g$, hence $f$. The contour $\\sigma+i\\mathbb{R}$ is the Fourier line. The factor $1/(2\\pi i)$ is $dt/(2\\pi)$ after $s=\\sigma+it$, $ds=i\\,dt$.

**Def. 8A.4** (Multiplicative inversion).

$$(Wf)(x)=x^{-1}f(x^{-1})$$

**Lem. 8A.5** (W is an involution).

$$W^2=\\mathrm{id}$$

*Proof.*

$(W^2 f)(x)=x^{-1}(Wf)(x^{-1})=x^{-1}\\cdot x\\,f(x)=f(x)$ .

**Thm. 8A.6** (Mellin intertwines W with J).

On the strip of absolute convergence,

$$\\mathcal{M}(Wf)(s)=(\\mathcal{M}f)(1-s)$$

Equivalently $\\mathcal{M}W=J\\mathcal{M}$ where $(JF)(s)=F(1-s)$.

*Proof.*

Substitute $y=x^{-1}$ in

$$\\int_0^\\infty x^{-1}f(x^{-1})x^{s}\\frac{dx}{x}$$

Then $dx/x=-dy/y$, and the two sign changes of orientation and of the two extra factors of $x^{-1}$ produce

$$\\int_0^\\infty f(y)\\,y^{1-s}\\frac{dy}{y}=(\\mathcal{M}f)(1-s)$$

**Cor. 8A.7** (Unique real fixed point of J).

$s=J(s)$ forces $s=1-s$, hence $s=1/2$. This is the midpoint of the monochord and the unique unit chamber $\\lambda(3)=1/2$.

The pairing of residual Chebyshev mass against a test function on the multiplicative group is the explicit formula. Let $h$ be even, Schwartz on the additive line after $u=\\log x$, and let $\\hat h$ be its Fourier transform. Guinand–Weil pairing identifies

$$\\sum_{\\rho}\\hat h(\\rho)=h(0)\\,\\text{(Archimedean)}+\\sum_{n\\ge 1}\\Lambda(n)\\,h(\\log n)$$

The left sum runs over zeros of the completed generating function of covering degrees. The right sum is the Chebyshev measure. Occupancy of residual mass on the chamber $\\operatorname{Re}=1/2$ is the statement that every $\\rho$ in the left sum has real part one half. Li coefficients $\\lambda_n$ are the elementary symmetric data of those zeros; positivity of $\\lambda_n$ is equivalent to occupancy on the chamber.

**Thm. 8A.8** (Archimedean form is Gamma curvature).

The Archimedean contribution to the pairing is the logarithmic derivative of $\\pi^{-s/2}\\Gamma(s/2)$, whose real-part axis is Theorem 7.2. Thus the pairing’s continuous term and the discrete Chebyshev term occupy one involution $J$.

*Proof.*

Logarithmic differentiation of the completed object produces $-Z'/Z$ plus the logarithmic derivative of the Archimedean factor. The former is the Mellin–Stieltjes transform of $d\\psi$. The latter is $-\\tfrac12\\log\\pi+\\tfrac12\\psi(s/2)$, whose second derivative in $\\sigma$ is a positive multiple of trigamma, vanishing in the linear $\\sigma$-term exactly at $\\sigma=1/2$.

#### T `twin-dipole.tsx`

*Twin dipole: two halves of a single pair. Xolotl and Quetzalcoatl arrive together and remain apart.*


### §T — Twin dipole: two halves of a single pair

Xolotl and Quetzalcoatl are twins that remain apart once born, and that always arrive together. One, then the other. Two halves of a single twin pair. Separate, and so also together: parts apart become whole together by two, as twins, once.

That is the geometric object constructed here. A twin pair is a dipole. The dipole is the object. Two points in a list is a later reading. Presentation is the von Neumann bridge of the letters:

$$U\\bigl((p,p+2)\\bigr)=\\bigl((p,p+2),\\,\\Delta(p,p+2)\\bigr)$$

The pair presents together with its corridor certificate. The certificate vanishes exactly on gap two:

$$\\Delta(p,q)=\\sin\\Bigl(\\frac{\\pi\\lvert p-q\\rvert}{2}\\Bigr),\\qquad \\Delta(p,p+2)=\\sin\\pi=0$$

Vanishing marks the corridor. Two denominations occupy that corridor. They occupy it as one event: one, then the other, on the odd axis. They remain distinct once born. After the unique overlap at five, they never occupy a shared vertex again.

**Def. T.1** (Dipole).

A twin dipole is an ordered pair of odd primes $(p,\\,p+2)$. The lower term is the first appearance; the upper term is the second. The interval they span has length two. The midpoint of that interval is the integer $p+1$, which is even, hence composite past two, and so remains off the odd axis. The two primes therefore remain apart: the midpoint they share is spent by the parity singularity.

**Lem. T.2** (Parity singularity, as written in the letters).

Two is the parity singularity: the even prime, and the point where integer motion splits into even and odd phase. Every prime past two occupies the odd axis $\\mathcal O=\\{1+2k:k\\ge 0\\}$. Every gap between such primes is an even integer $2n$ with $n\\ge 1$. The case $n=1$ is the twin dipole.

*Proof.*

An odd integer plus an odd integer is even. The difference of two odd primes is even. Writing that even difference as $2n$ is the definition of $n$. The dipole is the case of unit $n$.

**Lem. T.3** (First odd-prime modulus, as written).

Three is the first odd-prime modulus that makes the split determinant. For every prime $p$ greater than three, primality occupies the residue classes

$$p\\equiv\\pm 1\\pmod{6}$$

*Proof.*

Residues modulo six: classes $0,2,4$ are even, composite past two; class $3$ is divisible by three, composite past three; remaining classes $1$ and $5\\equiv -1\\pmod 6$ . Those two classes are the rails.

**Thm. T.4** (Dipole form past the initial singularity).

A twin dipole past the initial singularity has the form

$$(6m-1,\\,6m+1)$$

Its exterior neighbors carry the mod-three torsion:

$$(6m-1)-2=3(2m-1),\\qquad (6m+1)+2=3(2m+1)$$

*Proof.*

Two residues $\\pm 1\\pmod 6$ at distance two are neighbours of a multiple of six. Writing that multiple as $6m$ gives the displayed pair. Subtracting two from the lower term produces $6m-3=3(2m-1)$. Adding two to the upper term produces $6m+3=3(2m+1)$. Both exteriors lie on the three-rail.

**Thm. T.5** (Unique shared vertex).

Five is the unique prime that occupies two twin dipoles. Those dipoles are

$$(3,5)\\qquad\\text{and}\\qquad(5,7)$$

This is the unique place the twins touch at birth. Thereafter they remain apart.

*Proof.*

A prime occupying two dipoles is the centre of a symmetric triple of gap two: $p-2,\\,p,\\,p+2$ all prime. The three terms occupy three consecutive odd integers, hence all three classes modulo three. Exactly one term is divisible by three. Primality of that term forces it to equal three. Placement of three as centre would require $1$ and $5$ as neighbours, and one is composite as a unit rather than as a prime past one. Placement of three as upper term would require a positive lower term two less than one. Placement of three as lower term gives $3,5,7$. Hence the unique double occupancy is five, as shared member of $(3,5)$ and $(5,7)$.

Xolotl and Quetzalcoatl: two appearances of one Venus, morning and evening, never simultaneous as two suns, always sequential halves of one cycle. The unique touch at birth is the shared vertex five, which is also the shared centre of those two dipoles, and the modular level $X_0(5)$ of the letters. After that vertex, each dipole is a pair of distinct residue classes. They arrive together: corridor vanishing is one event. They remain apart: the midpoint is even, the exteriors lie on the three-rail, and Theorem T.5 forbids a later shared vertex.

**Thm. T.6** (Four classes modulo twelve, two of them live).

Every twin dipole of primes larger than three occupies the classes $5$ or $11\\pmod{12}$ at the lower term. The four units modulo twelve are the Galois group of the Pythagorean cyclotomic field $\\mathbb Q(\\zeta_{12})$. Two of those four units carry live dipoles; the other two send the upper term onto a multiple of three.

*Proof.*

Primes larger than three occupy $1,5,7,11\\pmod{12}$. For a pair $(p,p+2)$:

$$p\\equiv 1\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 3\\pmod{12}$$

$$p\\equiv 7\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 9\\pmod{12}$$

$$p\\equiv 5\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 7\\pmod{12}$$

$$p\\equiv 11\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 1\\pmod{12}$$

Classes three and nine modulo twelve are divisible by three, hence composite past three. Classes five with seven, and eleven with one, are coprime to two and to three. Those are the live rails. They are exactly two of the four units of $(\\mathbb Z/12\\mathbb Z)^\\times$.

**Thm. T.7** (Symmetric triples, as written).

For the form $[p-2n,\\,p,\\,p+2n]$: when three leaves a remainder on $n$, every prime symmetric triple is $3,\\,3+2n,\\,3+4n$ with the two further terms prime. In particular $n=1$ gives the unique triple $3,5,7$ and $n=2$ gives the unique triple $3,7,11$.

*Proof.*

When $n$ occupies $1$ or $2$ modulo three, the difference $2n$ generates $\\mathbb Z/3\\mathbb Z$ , so the three terms occupy all three classes modulo three, and exactly one term is divisible by three. Primality forces that multiple to be three. For $n\\ge 1$ the only placement of three in a positive symmetric triple is as the lower term. For $n=1$ the further terms are $5,7$. For $n=2$ they are $7,11$.

These deductions construct even gaps $2n$ as equal distances among irreducible degrees of the swept interval. Indefinite continuation of prime pairs at each even distance $2n$ is the statement that carries Polignac’s name, attached after this geometry. The dipole at $n=1$ is the twin object: two halves, one corridor, unique shared vertex at five, thereafter apart, always arriving together.

**Prop. T.8** (Octatonic transport, as written).

Whole equals two. Half equals one. Cyclic prepositional transport is diagonal motion on that scalar. The dipole gap is one whole step of the octatonic walk: two odd units, one even midpoint spent by parity.

**Lem. T.9** (Geometric series of an irreducible covering).

For a prime $p$ and $\\operatorname{Re}s>0$,

$$\\sum_{k=0}^{\\infty}p^{-ks}=\\frac{1}{1-p^{-s}}$$

The ratio is $p^{-s}$. Its modulus is $p^{-\\sigma}$, strictly less than one. Convergence of each such series is the geometry of repeated covering by $E_p$: each further winding multiplies the weight by the same ratio. The Euler product of covering degrees is the product of these series over irreducibles, and that product converges for $\\operatorname{Re}s>1$.

*Proof.*

Finite partial sums: $\\sum_{k=0}^{N}r^{k}=(1-r^{N+1})/(1-r)$ for $r=p^{-s}\\neq 1$. Sending $N$ to infinity, $r^{N+1}\\to 0$ because $\\lvert r\\rvert<1$. The identity follows. The Euler product is unique factorization of degrees, already written.

**Thm. T.10** (Brun convergence of the dipole reciprocal).

Brun, 1919: the series of reciprocals of lower terms of twin dipoles converges,

$$\\sum_{\\substack{p\\\\(p,p+2)\\text{ dipole}}}\\frac1p<\\infty$$

This is a named classical theorem, used as stated. Its place here is geometric. A dipole occupies the vanishing corridor

$$\\Delta(p,p+2)=\\sin\\pi=0$$

that node is a single point of the odd axis, the spent midpoint $p+1$ even. Reciprocation $x\\mapsto 1/x$ folds the ray onto the compact chroma $[0,1)$. Full irreducible address $\\sum 1/p$ diverges (Euler: the Euler product at the pole $s=1$ of $Z$). Dipole address occupies a node of that axis, a vanishing of sine, a corridor of gap two. Occupancy of a node is thinner than occupancy of the axis. Brun records that thinness as convergence of the reciprocal series. Convergence is the geometry of a node under reciprocation: the harmonic series of a point, against the harmonic series of a line.

*Proof.*

The vanishing $\\sin\\pi=0$ is the corridor certificate already written. The midpoint of every dipole is even, hence spent by the parity singularity: one degree of freedom is already spent before primality of the two endpoints is asked. Euler’s series $\\sum_p 1/p$ is the logarithmic derivative of the Euler product at the edge of convergence of $Z$. Restricting the sum to those primes whose partner at distance two is likewise irreducible is restriction to the node. Brun’s theorem is the evaluation of that restricted reciprocal series: it converges. Geometric series (Lemma T.9) is the local model of convergence along a covering; Brun is the global model of convergence along a node of two coverings locked at gap two.

## Section 3: Non-GMP Browser/BigInt Engine Lineage & Verified Logs

### 3.1 Progression

| Date (UTC) | File | Drive ID | Engine facts read from the source |
|---|---|---|---|
| 2026-04-13 | `twin_spinner_4096OK.jsx` | [1aKZFusLFrMnVTqyN7HtpmdEWc8Ybifwg](https://drive.google.com/file/d/1aKZFusLFrMnVTqyN7HtpmdEWc8Ybifwg/view) | First browser runner of this line. |
| 2026-04-14/15 | `ergodic_return_working.jsx` → `_v1` → `_v2` → `_v3` → `_v3_1.jsx` | [1oJz9YvIS1FAffbqPhlxmkx-xRNpVI-mc](https://drive.google.com/file/d/1oJz9YvIS1FAffbqPhlxmkx-xRNpVI-mc/view) (`v3_1`) | React + Web Workers; `KAPPA_DEC` decimal of $\kappa$; prefilter prime table ending `…, 72269, 72271`; `MOD72_POCKETS = [11, 17, 29, 41, 59, 71]`; residue `mod 72`. |
| 2026-04-15 | `4096-bit_prime_counter.jsx`, `ergodic_return_v3_32768.jsx` | [1ENfGHR07iWYKYwnz0QAhALCdTKoxa-J-](https://drive.google.com/file/d/1ENfGHR07iWYKYwnz0QAhALCdTKoxa-J-/view); [11qsF98pGBtpSlPikeSr9TlD33fhde7sa](https://drive.google.com/file/d/11qsF98pGBtpSlPikeSr9TlD33fhde7sa/view) | 4096-bit counter; 32,768-bit variant. |
| 2026-04-16 | `ergodic_return_v3_1_32768~400second.jsx` | [1pNVQGaD1mE8H82kUNxqpbL3Fk-l5OZQh](https://drive.google.com/file/d/1pNVQGaD1mE8H82kUNxqpbL3Fk-l5OZQh/view) | `PREFILTER_LIMIT = 72271`; `initResidues` / `bumpResidues` / `prefilterColumnMask` incremental residue bus. |
| 2026-04-17 | `ergodic_return_fast16384.jsx` | [1-uqQoCCqDTUDq8N_nEAx3PTDyUx1ZFuC](https://drive.google.com/file/d/1-uqQoCCqDTUDq8N_nEAx3PTDyUx1ZFuC/view) | `PREFILTER_LIMIT = 72271`; same residue-bus functions. |
| 2026-04-20 to 04-26 | `mycelial_prime_resonance_engine_fast_clean_v2-1.html` | [1cU7kPZentdsRuD0PvmtwHF3A9j8rpgNh](https://drive.google.com/file/d/1cU7kPZentdsRuD0PvmtwHF3A9j8rpgNh/view) | Single-file HTML engine, *Mycelial Prime Resonance Chain Eater - Lite*. |
| 2026-04-26 | `MycelialPrimeResonanceV17.html` | [1E7FusJ1mlSM3mjgla_ftSjShdK-aB3mG](https://drive.google.com/file/d/1E7FusJ1mlSM3mjgla_ftSjShdK-aB3mG/view) | `const D=2n, T=3n, TM=D*T, PM=D*TM, PKM=TM*PM;` → `PKM = 72`; `const KPAD=2048,KSGUARD=96,PFLIM=72271;`; `BigNumWorker` on native `BigInt`; `bitsIn` default 4096. |
| 2026-05-02 | `resonance_cockpit_v1.html` | [1kzEYv1BQtFXZSvrUgy0T2lnIM_tCT_5H](https://drive.google.com/file/d/1kzEYv1BQtFXZSvrUgy0T2lnIM_tCT_5H/view) | Title *Mycelial Prime Resonance V17 - Feldspathoid Cockpit*; `const KPAD = 512, KSGUARD = 96, PFLIM = 72271;`; $\kappa$ computed in `BigInt` by series (`bKS`), no stored decimal; `bitsIn` default **65536**; Liquidus Phase Sieve panel; CSV export. |

[Collator note: The prefilter bound `PFLIM = 72271` is the largest prime ≤ 72,271, and the primes from 5 to 72,271 number exactly **7,152** (counted on the box). `ergodic_return_v3_1.jsx` holds that list explicitly. None of these browser files contains the string “gmp”; arithmetic is JavaScript `BigInt` (plus `Decimal`-style strings in the JSX). `resonance_cockpit_v1.html` does not declare an identifier `PKM`; it declares `TM = D * T`, `PM = D * TM`, which give 6 and 12, and `PKM=TM*PM` (=72) appears in `MycelialPrimeResonanceV17.html`.]

**Verbatim constants, `MycelialPrimeResonanceV17.html` (lines 235, 238)**


```js
    const D=2n, T=3n, TM=D*T, PM=D*TM, PKM=TM*PM;
    const CT1=1, CT2=2, CS={[CT1]:5n,[CT2]:11n};
    const KD="0.0195500086538741774448673273737981051177728923097727254690318544931787335323027502673656990170589057160802913904119341131074660644480347009632898185349509087342738283600734394092969361024470062049205101624981449494802853588174081207879451465051785433830615718767859225532511386064315801076944528192887588397196193896451988135271654437888521450808088487613551340962151353607523743557752417384725679053134656023586552964823841205307341244306208620025337072096693456374475880893002432463010441196713101694346773727808897539258106115717653032149737626645736010733963719041835555714224501253940630139235311695877792302995107124947943737024254199096437730992119919580468178659551491124684903141311011115581438001020023141463474249727250118019673904762608023932834271401966478030414457044346415463372778930245789671888960475859802666035032074635206261307213133879248697996992049837857148452089782854354914947274144561694167401033562741182082094685641113507820375001518433854873223112113872125009513467273126210183566616231115913211263855363929072961816839846677404536211733657022437960855965545628181896691543213047786647987756718475507875552730220801569366450317007943863778347967682705914102943010533673652021378757223073185580847517827573770212202037674463357393255271465877633838199673763520457091972193755506950559977390269921767280958208420529924646508874333897054302118866549978995104079196378595272555511793259217032010884708589596898177099057737243752870005338100031386887073323968822294408822510254107391173806536646132366279239359138265051284012743698375552397634891245823593600801409836111835844223388443148121701279546408594684242739606482071025086777924900783367974059277379612453920771362623389133094016395976219863142056977607947113856343564495760682739625629782920461008114128965921893458700450013424720716704359016478040665581773557479031406907917451221319164488704340983461303945085922935769106590946955736847876985195978276923155750180218696023351036808306053876733637903323541747683518405233442413376297270652823722894029262555977005874935665525778842109353081405411681653303285957044901947608000720112933369011814934807038728872589428489072313242116165023522502410048645301290591658267096865078218526593396231860587040006145581817546697156995388291118745676078781033451160372903605146810388886536";
    const KPAD=2048,KSGUARD=96,PFLIM=72271;
```


**Verbatim constants, `resonance_cockpit_v1.html` (lines 235–237) and $\kappa$ series (lines 279–283)**


```js
    const D = BigInt(2), T = BigInt(3), TM = D * T, PM = D * TM;
    const CT1 = 1, CT2 = 2, CS = { [CT1]: BigInt(5), [CT2]: BigInt(11) };
    const KPAD = 512, KSGUARD = 96, PFLIM = 72271;
```



```js
    // The density of the orbital manifold emerges directly from evaluating this specific scalar limit.
    function bKS(b) {
      const wb = b + KSGUARD;
      return ((lR(T ** PM, D ** BigInt(19), wb) * (BigInt(1) << BigInt(wb))) / lAU(BigInt(3), wb)) >> BigInt(KSGUARD);
    }
```


**Verbatim pocket constants, `ergodic_return_v3_1.jsx` (line 46)**


```js
const MOD72_POCKETS = [11, 17, 29, 41, 59, 71];
```


### 3.2 Verified historical run counts

Re-run on the box on 2026-12-23 with `/workspace/twin_primes/verify_logs.py` (Miller–Rabin bases 2, 3, 5; exact bit length; gap check):

```
[Mar 6] 4096-bit ongoing: 9 pairs, 9/9 VERIFIED 4096-bit twins (MR 2,3,5). Times: min=12.71s, avg=62.14s, max=129.13s
[Apr 13] twin_4096bit … Large ints (>=1200 digits): 10
  Twin pairs found: 5, VERIFIED 4096-bit twins: 5/5
[Apr 15] 502_4096-bit … Counts: p=0, q=0, k=503
```

| Log | Drive ID | Recorded content | Verification |
|---|---|---|---|
| `4096-bit twin prime pairs ongoing.txt` (Mar 6) | 1IC3CQ9ckgkiSaj0dMqzsw7xz5rXQWc7M | 9 entries headed `# 4096-bit twin prime pair`, columns T1/T2, per-pair step counts and seconds | 9/9 verified 4096-bit twin pairs; 12.71 s – 129.13 s, avg 62.14 s. |
| `twin_4096bit 13 April 2026 2228.txt` | 1jYmwRlLFyfiZJ9X2ZJ2OUjWYoXctoI3s | 5 `p:`/`q:` pairs | 5/5 verified 4096-bit twin pairs (bit length 4096, $q-p=2$). |
| `502_4096-bit 15 April 2026 0039.txt` | 1T_E2yfUU-VPW9ZlcHWDdninIEAwIXNc8 | Header `Ergodic Toroidal Flow / Twin Modal Corridor`; `Bit Width 4096`; `Worker Lanes 8`; `Elapsed 952.5s`; `Found 1`; `Candidates 1183055`; `Prefilter 52794`; `P-Hits 504`; `Captured Pairs … 4096-bit T2`; `Captured Primes 502` | Counters as recorded in the log. [Collator note: `verify_logs.py` does not primality-check this file's entries (its `p`-line pattern matches 0 lines because of the log's layout); the 502 single primes are the log's own count.] |

From the lineage audit (logs not on the box for re-check here): `twin_4096bit 5 April 2026 0038.txt` records a 4096-bit twin pair in 16.360 s; the April 15–21 32,768-bit logs and April 16–17 65,536-bit logs record single-rail prime captures, with no twin pair captured at those widths.

[Collator note: These logs are computational output. They establish specific twin pairs and primes at the stated bit widths; they are not part of the deductive argument.]


## Section 4: [Collator note] — Errata & Open Formal Gaps

[Collator note: Everything in this section is editorial, not Angela Lopez's prose.]

**1. $\varepsilon/18$ vs $\varepsilon/9$ (Prop. 9.3, `prop:pos`).** The canonical paper states verbatim:

```latex
\begin{proposition}[Positive Haar measure]\label{prop:pos}
$\mu_X(E_\varepsilon)=\frac{2}{6}\cdot \frac{2\varepsilon}{12}=\frac{\varepsilon}{18}$.
\end{proposition}
```

Its own proof says the two neighborhoods “are disjoint for $\varepsilon<3$, hence their total measure is twice that value”, but the displayed product uses $\frac{2\varepsilon}{12}$ once. With both neighborhoods: $\frac{2}{6}\cdot\frac{4\varepsilon}{12}=\frac{\varepsilon}{9}$. `TwinPrimeFlow.bpp` line 142 shows the same drop:

```
    μ(E_ε) = |Hexagon.Rails|/6 · (2·2ε/12) = (2/6) · (2ε/12) = ε/18 > 0;
```

The April 26 Coq file states the corrected value (`ResidueRailsDipolesCommaErgodicReturn.v`, line 517):

```coq
Definition E_eps_measure_statement : Prop :=
  forall eps : R, 0 < eps < 3 -> mu_X (E_eps eps) = eps / 9.
```

Because recurrence needs only $\mu_X(E_\varepsilon)>0$, either positive value supports the infinite-visit corollary; the constant changes only the visit frequency.

**2. $W = 3^{12}/2^7$ vs $3^{12}/2^{19}$.** The canonical paper defines $W:=\frac{(3/2)^{12}}{2^7}=\frac{3^{12}}{2^{19}}=\frac{531441}{524288}$. The GitHub `README.md` §1 writes:

```
W = \frac{3^{12}}{2^7}=1+\varepsilon ,
]
where (\varepsilon) is irrational.
```

The exponent $2^7$ belongs to $(3/2)^{12}/2^7$; written as $3^{12}/2^7$ it is off by $2^{12}$. On $S^1_{12}=\mathbb R/12\mathbb Z$ the two values give the same rotation, since $\log_2(3^{12}/2^7)-\log_2(3^{12}/2^{19})=12$. Also $W-1=7153/524288$ is rational; the irrational quantity is $\kappa=\log_2 W=12\log_2 3-19$. `ResonanceBridgeCore.v` proves `wolf_fifth = 531441 / 524288`. The Coq port defines `W := (3 / 2) ^ 12 / 2 ^ 7`, which is the correct value.

**3. Empty $K$.** In the canonical paper, Def. `def:carrier` sets $K:=\bigcap_{n\ge 0}\Phi^{-n}(B)$, the points whose whole forward orbit stays in $B$. The residue coordinate advances by $u\mapsto u+1\bmod 6$ at every step, so a point with $u\in R_6=\{1,5\}$ leaves $R_6$ at the next step unless $B$ covers both the residue and its successor; the Oct 29 Slack note records $B\cap\Phi^{-1}(B)=\emptyset\implies K=\emptyset$. If $K=\emptyset$, the hypothesis $\mu_X(K)>0$ of Def. `def:muK`, Theorem `thm:poincare` and Theorem 12.4 cannot hold. The audit's proposed repair is to drop $K$ and state recurrence directly on the return visits $\{n:\Phi^n(x)\in E_\varepsilon\}$ of $(X,\mu_X,\Phi)$, which Corollary `cor:visits` already gives.

**4. Remaining $q\ge 5$ sufficiency gap.** What is established in the canonical paper and checked in the April 26 Coq file: $R_6=\{1,5\}$; dipoles $(5,7)$, $(11,1)$; $\kappa\notin\mathbb Q$; ergodicity of $\Phi$ (paper proof); strict advance of the lift; and (Coq) every twin pair with $p>3$ lies in $T_1$ or $T_2$ (`twin_primes_in_T1_T2`). What is assumed: Theorem 12.4 concludes infinitely many prime-labelled dipole outputs **assuming** $\mu_X(K)>0$ and $\mu_K(E_\varepsilon^{\mathsf P})>0$. Membership in $E_\varepsilon$ encodes only the $2$- and $3$-torsion exclusions; each prime $q\ge 5$ removes two residue classes, as `twin_prime.tex` Construction 2.1 ($P_q$) and `Notes.txt` §N state. The April 26 Coq file keeps `K_positive_statement` and `E_eps_P_positive_statement` as stated `Prop` definitions, and its final theorems derive `twin_primes_infinite_statement` only from the hypothesis of infinitely many indexed returns to `E_eps_P_at`. The April 27 `carrier_dynamics_complete.v` closes `mu_X_K_pos` and `E_eps_P_positive`, but by `simpl` on an abstract `Inductive Region` whose measure `mu_X` is assigned by constructor (e.g. `Carrier _ _ => 1 / 6`, `PrimeDipole eps _ => eps / 108`); that fixes the values syntactically and does not establish the analytic transfer to primality for $q\ge 5$.

Accordingly, the corpus as it stands does not constitute a completed proof of the Twin Prime Conjecture. The deductive chain is complete up to the passage from dipole-corridor returns to returns whose labels are prime against all $q\ge 5$; that passage is the remaining sufficiency gap.
