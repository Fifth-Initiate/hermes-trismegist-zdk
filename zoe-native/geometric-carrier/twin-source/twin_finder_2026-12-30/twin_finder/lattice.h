#ifndef TWIN_FINDER_LATTICE_H
#define TWIN_FINDER_LATTICE_H

#include "bigint.h"
#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>

/*
 * Angela Lopez's 72-pocket (PKM = 72) + 7,152-prime (PFLIM = 72271)
 * Sturmian comma-drift lattice and incremental residue bus.
 * Faithfully matches BigNumWorker in resonance_cockpit_v1.html.
 */

#define LATTICE_D       2
#define LATTICE_T       3
#define LATTICE_TM      6
#define LATTICE_PM      12
#define LATTICE_PKM     72
#define LATTICE_KPAD    512
#define LATTICE_KSGUARD 96
#define LATTICE_PFLIM   72271
#define LATTICE_NPRIMES 7152
#define LATTICE_TIER1   64

#define COL_T1 1   /* p = 12*n + 5,  q = 12*n + 7  */
#define COL_T2 2   /* p = 12*n + 11, q = 12*n + 13 */

typedef struct {
    uint32_t primes[LATTICE_NPRIMES]; /* 5 <= q <= 72271 (7,152 primes) */
    uint32_t bP[LATTICE_NPRIMES];     /* T1 blocked n mod q for p = 12n + 5 */
    uint32_t bQ[LATTICE_NPRIMES];     /* T1 blocked n mod q for q = 12n + 7 */
    uint32_t cP[LATTICE_NPRIMES];     /* T2 blocked n mod q for p = 12n + 11 */
    uint32_t cQ[LATTICE_NPRIMES];     /* T2 blocked n mod q for q = 12n + 13 */
    /* Precomputed step deltas mod sp[i] for Tier-1 eager bus */
    uint32_t step0_mod[LATTICE_TIER1]; /* bb % sp[i] */
    uint32_t step1_mod[LATTICE_TIER1]; /* (bb + 1) % sp[i] */
} sieve_bus_t;

typedef struct {
    size_t bits;
    size_t pr;       /* bits + KPAD */
    bn_t P;          /* 2^pr */
    bn_t KP;         /* floor(kappa * 2^pr), kappa = 12*log2(3) - 19 */
    uint64_t bb;     /* floor(12 * P / KP) == 613 */
    bn_t bf;         /* (12 * P) % KP */
    sieve_bus_t bus;
} lattice_ctx_t;

/* Per-lane Sturmian state + incremental residue bus (zero BigInt div per step) */
typedef struct {
    int col;                        /* COL_T1 or COL_T2 */
    uint32_t c;                     /* 5 or 11 */
    bn_t j;                         /* Sturmian step index */
    bn_t n_base;                    /* base n from which dn is measured */
    bn_t frac;                      /* current fractional phase in [0, KP) */
    uint64_t dn;                    /* n = n_base + dn (exact scalar offset) */
    uint32_t pocket72;              /* p mod 72 (PKM = 72) */
    /* Tier 1 (0..63): eagerly updated r[i] = n mod primes[i] */
    uint32_t r_tier1[LATTICE_TIER1];
    /* Tier 2 (64..7151): r_base[i] = n_base mod primes[i], checked lazily via dn */
    uint32_t r_base[LATTICE_NPRIMES];
    /* Pointer to column's blocked residue arrays */
    const uint32_t *tp;
    const uint32_t *tq;
} lane_t;

/* Initialize global lattice context (computes KP, bb, bf, and 7,152-prime bus) */
void lattice_ctx_init(lattice_ctx_t *ctx, size_t bits);
void lattice_ctx_free(lattice_ctx_t *ctx);

/*
 * Initialize a lane starting at or above lower_bound, then jump forward by
 * j_offset Sturmian steps (used to assign disjoint slices across threads).
 */
void lane_init(lane_t *lane, const lattice_ctx_t *ctx, int col,
               const bn_t *lower_bound, uint64_t j_offset);
void lane_free(lane_t *lane);

/*
 * Advance lane by 1 Sturmian step and run the 7,152-prime incremental residue bus.
 * Returns true iff candidate (p, p+2) survives all 7,152 primes q <= 72271.
 * Performs ZERO BigInt divisions.
 */
bool lane_step_and_filter(lane_t *lane, const lattice_ctx_t *ctx);

/* Materialize exact p = 12 * (n_base + dn) + c and q = p + 2 for a bus survivor */
void lane_materialize_pq(const lane_t *lane, bn_t *p, bn_t *q);

#endif /* TWIN_FINDER_LATTICE_H */
