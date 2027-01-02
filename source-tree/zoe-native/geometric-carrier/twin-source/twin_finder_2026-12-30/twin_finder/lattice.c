#include "lattice.h"
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

/* Modular inverse of a mod m (gcd(a, m) == 1) */
static uint32_t mod_inv_u32(uint32_t a, uint32_t m) {
    int64_t t = 0, nt = 1;
    int64_t r = (int64_t)m, nr = (int64_t)(a % m);
    while (nr != 0) {
        int64_t q = r / nr;
        int64_t tmp = t - q * nt; t = nt; nt = tmp;
        tmp = r - q * nr; r = nr; nr = tmp;
    }
    return (uint32_t)(t < 0 ? t + (int64_t)m : t);
}

/* Sieve all primes 5 <= p <= PFLIM (72,271 -> 7,152 primes) */
static size_t build_primes(uint32_t *out) {
    uint8_t *comp = (uint8_t *)calloc(LATTICE_PFLIM + 1, 1);
    size_t count = 0;
    for (uint32_t n = 2; n <= LATTICE_PFLIM; n++) {
        if (comp[n]) continue;
        if (n >= 5) out[count++] = n;
        if ((uint64_t)n * n <= LATTICE_PFLIM) {
            for (uint32_t m = n * n; m <= LATTICE_PFLIM; m += n) comp[m] = 1;
        }
    }
    free(comp);
    return count;
}

/*
 * lAU(3, wb) = floor(2^wb * ln(2)) via 2 * sum_{i>=0} 1 / ((2i+1) * 3^(2i+1))
 * Computed with single-limb div_u64 for O(wb^2 / 64) speed.
 */
static void compute_lAU3(bn_t *out, size_t wb) {
    bn_t u, t, sum;
    size_t limbs = (wb >> 6) + 4;
    bn_init(&u, limbs);
    bn_init(&t, limbs);
    bn_init(&sum, limbs);

    /* u = 2^wb / 3 */
    bn_set_bit(&u, wb);
    bn_div_u64(&u, &u, 3);

    for (uint64_t i = 0; !bn_is_zero(&u); i++) {
        bn_div_u64(&t, &u, 2 * i + 1);
        if (bn_is_zero(&t)) break;
        bn_add(&sum, &sum, &t);
        bn_div_u64(&u, &u, 9);
    }

    bn_shl(out, &sum, 1); /* 2 * sum */
    bn_free(&u);
    bn_free(&t);
    bn_free(&sum);
}

/*
 * lR(3^12, 2^19, wb) = floor(2^wb * ln(531441 / 524288))
 * yn = 531441 - 524288 = 7153, yd = 531441 + 524288 = 1055729.
 * yn^2 = 51165409, yd^2 = 1114563721441 (both fit in uint64_t!).
 */
static void compute_lR_comma(bn_t *out, size_t wb) {
    const uint64_t YN  = 7153ULL;
    const uint64_t YD  = 1055729ULL;
    const uint64_t YN2 = YN * YN;
    const uint64_t YD2 = YD * YD;

    bn_t u, t, sum;
    size_t limbs = (wb >> 6) + 4;
    bn_init(&u, limbs);
    bn_init(&t, limbs);
    bn_init(&sum, limbs);

    /* u = (2^wb * yn) / yd */
    bn_set_bit(&u, wb);
    bn_mul_u64(&u, &u, YN);
    bn_div_u64(&u, &u, YD);

    for (uint64_t i = 0; !bn_is_zero(&u); i++) {
        bn_div_u64(&t, &u, 2 * i + 1);
        if (bn_is_zero(&t)) break;
        bn_add(&sum, &sum, &t);
        bn_mul_u64(&u, &u, YN2);
        bn_div_u64(&u, &u, YD2);
    }

    bn_shl(out, &sum, 1);
    bn_free(&u);
    bn_free(&t);
    bn_free(&sum);
}

/* bKS(b): floor(kappa * 2^b) matching resonance_cockpit_v1.html */
static void compute_bKS(bn_t *out, size_t b) {
    size_t guard = LATTICE_KSGUARD + 32; /* extra 32 bits absorbs iterative ULP drift */
    size_t wb = b + guard;
    bn_t num, den, q;
    bn_init(&num, (wb >> 5) + 8);
    bn_init(&den, (wb >> 6) + 8);
    bn_init(&q,   (wb >> 6) + 8);

    compute_lR_comma(&num, wb);
    compute_lAU3(&den, wb);

    bn_shl(&num, &num, wb);
    bn_divmod(&q, NULL, &num, &den);
    bn_shr(out, &q, guard);

    bn_free(&num);
    bn_free(&den);
    bn_free(&q);
}

/* Ceiling division ceil(v / d) for unsigned bn_t */
static void bn_ceildiv(bn_t *q, const bn_t *v, const bn_t *d) {
    if (bn_is_zero(v)) { bn_zero(q); return; }
    bn_t tmp;
    bn_init(&tmp, v->len + 1);
    bn_add(&tmp, v, d);
    bn_sub_u64(&tmp, &tmp, 1);
    bn_divmod(q, NULL, &tmp, d);
    bn_free(&tmp);
}

static void bn_ceildiv_u64(bn_t *q, const bn_t *v, uint64_t d) {
    if (bn_is_zero(v)) { bn_zero(q); return; }
    bn_t tmp;
    bn_init(&tmp, v->len + 1);
    bn_add_u64(&tmp, v, d - 1);
    bn_div_u64(q, &tmp, d);
    bn_free(&tmp);
}

void lattice_ctx_init(lattice_ctx_t *ctx, size_t bits) {
    memset(ctx, 0, sizeof(*ctx));
    ctx->bits = bits;
    ctx->pr = bits + LATTICE_KPAD;

    size_t limbs = (ctx->pr >> 6) + 8;
    bn_init(&ctx->P, limbs);
    bn_init(&ctx->KP, limbs);
    bn_init(&ctx->bf, limbs);

    bn_set_bit(&ctx->P, ctx->pr);
    compute_bKS(&ctx->KP, ctx->pr);

    /* bb = (12 * P) / KP, bf = (12 * P) % KP */
    bn_t pmP, bb_bn;
    bn_init(&pmP, limbs + 2);
    bn_init(&bb_bn, 4);
    bn_mul_u64(&pmP, &ctx->P, LATTICE_PM);
    bn_divmod(&bb_bn, &ctx->bf, &pmP, &ctx->KP);
    ctx->bb = (bb_bn.len > 0) ? bb_bn.limbs[0] : 0;

    bn_free(&pmP);
    bn_free(&bb_bn);

    /* Build 7,152-prime blocked residue table matching bBR() */
    size_t cnt = build_primes(ctx->bus.primes);
    if (cnt != LATTICE_NPRIMES) {
        fprintf(stderr, "Internal error: expected %d primes <= %d, got %zu\n",
                LATTICE_NPRIMES, LATTICE_PFLIM, cnt);
        abort();
    }

    for (size_t i = 0; i < LATTICE_NPRIMES; i++) {
        uint32_t sp = ctx->bus.primes[i];
        uint32_t inv = mod_inv_u32(12, sp);
        ctx->bus.bP[i] = (uint32_t)(((uint64_t)(sp - (5 % sp)) * inv) % sp);
        ctx->bus.bQ[i] = (uint32_t)(((uint64_t)(sp - (7 % sp)) * inv) % sp);
        ctx->bus.cP[i] = (uint32_t)(((uint64_t)(sp - (11 % sp)) * inv) % sp);
        ctx->bus.cQ[i] = (uint32_t)(((uint64_t)(sp - (13 % sp)) * inv) % sp);
    }

    for (size_t i = 0; i < LATTICE_TIER1; i++) {
        uint32_t sp = ctx->bus.primes[i];
        ctx->bus.step0_mod[i] = (uint32_t)(ctx->bb % sp);
        ctx->bus.step1_mod[i] = (uint32_t)((ctx->bb + 1) % sp);
    }
}

void lattice_ctx_free(lattice_ctx_t *ctx) {
    bn_free(&ctx->P);
    bn_free(&ctx->KP);
    bn_free(&ctx->bf);
}

/* Fold dn into n_base and refresh r_base[] (rarely needed: every ~10^15 steps) */
static void lane_rebase(lane_t *lane, const lattice_ctx_t *ctx) {
    if (lane->dn == 0) return;
    bn_add_u64(&lane->n_base, &lane->n_base, lane->dn);
    uint64_t dn = lane->dn;
    lane->dn = 0;
    for (size_t i = LATTICE_TIER1; i < LATTICE_NPRIMES; i++) {
        uint32_t sp = ctx->bus.primes[i];
        uint32_t r = lane->r_base[i] + (uint32_t)(dn % sp);
        if (r >= sp) r -= sp;
        lane->r_base[i] = r;
    }
}

void lane_init(lane_t *lane, const lattice_ctx_t *ctx, int col,
               const bn_t *lower_bound, uint64_t j_offset) {
    memset(lane, 0, sizeof(*lane));
    lane->col = col;
    lane->c = (col == COL_T1) ? 5U : 11U;
    lane->tp = (col == COL_T1) ? ctx->bus.bP : ctx->bus.cP;
    lane->tq = (col == COL_T1) ? ctx->bus.bQ : ctx->bus.cQ;

    size_t limbs = (ctx->pr >> 6) + 8;
    bn_init(&lane->j, limbs);
    bn_init(&lane->n_base, limbs);
    bn_init(&lane->frac, limbs);

    /*
     * Faithful port of iLane(col):
     * nT = ceil((lower - c) / 12)
     * num = KP * nT - c * P  (clamped to 0 if negative)
     * j = ceil(num / (12 * P)) + j_offset
     * s = c * P + 12 * P * j
     * n = s / KP, frac = s % KP
     */
    bn_t nT, kp_nT, cP, num, twelveP, s, p;
    bn_init(&nT, limbs);
    bn_init(&kp_nT, limbs * 2);
    bn_init(&cP, limbs + 2);
    bn_init(&num, limbs * 2);
    bn_init(&twelveP, limbs + 2);
    bn_init(&s, limbs * 2);
    bn_init(&p, limbs);

    bn_t lower_minus_c;
    bn_init(&lower_minus_c, limbs);
    if (lower_bound->len > 1 || (lower_bound->len == 1 && lower_bound->limbs[0] > lane->c)) {
        bn_sub_u64(&lower_minus_c, lower_bound, lane->c);
    }
    bn_ceildiv_u64(&nT, &lower_minus_c, LATTICE_PM);
    bn_free(&lower_minus_c);

    bn_mul(&kp_nT, &ctx->KP, &nT);
    bn_mul_u64(&cP, &ctx->P, lane->c);
    if (bn_cmp(&kp_nT, &cP) > 0) {
        bn_sub(&num, &kp_nT, &cP);
    } else {
        bn_zero(&num);
    }

    bn_mul_u64(&twelveP, &ctx->P, LATTICE_PM);
    bn_ceildiv(&lane->j, &num, &twelveP);

    if (j_offset > 0) {
        bn_add_u64(&lane->j, &lane->j, j_offset);
    }

    /* s = c * P + 12 * P * j */
    bn_mul(&s, &twelveP, &lane->j);
    bn_add(&s, &s, &cP);
    bn_divmod(&lane->n_base, &lane->frac, &s, &ctx->KP);

    /* Ensure p = 12 * n + c >= lower_bound */
    for (;;) {
        bn_mul_u64(&p, &lane->n_base, LATTICE_PM);
        bn_add_u64(&p, &p, lane->c);
        if (bn_cmp(&p, lower_bound) >= 0) break;
        /* Single Sturmian step */
        uint64_t step = ctx->bb;
        bn_add(&lane->frac, &lane->frac, &ctx->bf);
        if (bn_cmp(&lane->frac, &ctx->KP) >= 0) {
            bn_sub(&lane->frac, &lane->frac, &ctx->KP);
            step += 1;
        }
        bn_add_u64(&lane->n_base, &lane->n_base, step);
        bn_add_u64(&lane->j, &lane->j, 1);
    }

    lane->dn = 0;

    /* Initialize pocket72 = (12 * n_base + c) mod 72 */
    uint32_t n_mod6 = bn_mod_u32(&lane->n_base, 6);
    lane->pocket72 = (12U * n_mod6 + lane->c) % LATTICE_PKM;

    /* One-time initialization of all 7,152 residues r[i] = n_base % primes[i] */
    for (size_t i = 0; i < LATTICE_NPRIMES; i++) {
        uint32_t r = bn_mod_u32(&lane->n_base, ctx->bus.primes[i]);
        lane->r_base[i] = r;
        if (i < LATTICE_TIER1) lane->r_tier1[i] = r;
    }

    bn_free(&nT);
    bn_free(&kp_nT);
    bn_free(&cP);
    bn_free(&num);
    bn_free(&twelveP);
    bn_free(&s);
    bn_free(&p);
}

void lane_free(lane_t *lane) {
    bn_free(&lane->j);
    bn_free(&lane->n_base);
    bn_free(&lane->frac);
}

bool lane_step_and_filter(lane_t *lane, const lattice_ctx_t *ctx) {
    /* 1. Sturmian comma-drift step: frac += bf; if (frac >= KP) { frac -= KP; carry=1; } */
    uint64_t carry = 0;
    bn_add(&lane->frac, &lane->frac, &ctx->bf);
    if (bn_cmp(&lane->frac, &ctx->KP) >= 0) {
        bn_sub(&lane->frac, &lane->frac, &ctx->KP);
        carry = 1;
    }
    uint64_t step = ctx->bb + carry;
    lane->dn += step;
    bn_add_u64(&lane->j, &lane->j, 1);

    /* Update PKM = 72 pocket incrementally: p += 12 * step (mod 72) */
    lane->pocket72 = (lane->pocket72 + (uint32_t)((12ULL * step) % LATTICE_PKM)) % LATTICE_PKM;

    /* Guard against dn overflow (every ~10^15 steps) */
    if (__builtin_expect(lane->dn > (UINT64_MAX - 1000000ULL), 0)) {
        lane_rebase(lane, ctx);
    }

    /* 2. Tier-1 incremental residue bus (64 small primes, 5 <= q <= 331) */
    const uint32_t *sp = ctx->bus.primes;
    const uint32_t *delta = carry ? ctx->bus.step1_mod : ctx->bus.step0_mod;
    const uint32_t *tp = lane->tp;
    const uint32_t *tq = lane->tq;
    uint32_t *r1 = lane->r_tier1;

    bool pass = true;
    for (size_t i = 0; i < LATTICE_TIER1; i++) {
        uint32_t r = r1[i] + delta[i];
        uint32_t p = sp[i];
        if (r >= p) r -= p;
        r1[i] = r;
        if (r == tp[i] || r == tq[i]) pass = false;
    }
    if (!pass) return false;

    /* 3. Tier-2 lazy-delta incremental residue bus (7,088 primes, 337 <= q <= 72271) */
    uint64_t dn = lane->dn;
    const uint32_t *rb = lane->r_base;
    for (size_t i = LATTICE_TIER1; i < LATTICE_NPRIMES; i++) {
        uint32_t p = sp[i];
        uint32_t r = rb[i] + (uint32_t)(dn % p);
        if (r >= p) r -= p;
        if (r == tp[i] || r == tq[i]) return false;
    }
    return true;
}

void lane_materialize_pq(const lane_t *lane, bn_t *p, bn_t *q) {
    bn_t n;
    bn_init(&n, lane->n_base.len + 2);
    bn_add_u64(&n, &lane->n_base, lane->dn);
    bn_mul_u64(p, &n, LATTICE_PM);
    bn_add_u64(p, p, lane->c);
    bn_add_u64(q, p, 2);
    bn_free(&n);
}
