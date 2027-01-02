#ifndef TWIN_FINDER_BIGINT_H
#define TWIN_FINDER_BIGINT_H

#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>

/*
 * Zero-GMP native unsigned big integer & Montgomery modular arithmetic.
 * Little-endian uint64_t limbs. Designed for 64..65536+ bit integers.
 */

typedef struct {
    uint64_t *limbs;
    size_t len;     /* number of active limbs (normalized: top limb != 0 unless zero) */
    size_t cap;     /* allocated capacity in limbs */
} bn_t;

void bn_init(bn_t *a, size_t cap);
void bn_free(bn_t *a);
void bn_reserve(bn_t *a, size_t cap);
void bn_norm(bn_t *a);
void bn_zero(bn_t *a);
void bn_set_u64(bn_t *a, uint64_t v);
void bn_copy(bn_t *dst, const bn_t *src);
int  bn_cmp(const bn_t *a, const bn_t *b);
bool bn_is_zero(const bn_t *a);
size_t bn_bitlen(const bn_t *a);
int  bn_get_bit(const bn_t *a, size_t bit);
void bn_set_bit(bn_t *a, size_t bit);

void bn_add(bn_t *dst, const bn_t *a, const bn_t *b);
void bn_add_u64(bn_t *dst, const bn_t *a, uint64_t v);
/* Requires a >= b */
void bn_sub(bn_t *dst, const bn_t *a, const bn_t *b);
void bn_sub_u64(bn_t *dst, const bn_t *a, uint64_t v);

void bn_shl(bn_t *dst, const bn_t *a, size_t bits);
void bn_shr(bn_t *dst, const bn_t *a, size_t bits);

void bn_mul_u64(bn_t *dst, const bn_t *a, uint64_t v);
/* Returns remainder a % v; writes quotient to q if q != NULL */
uint64_t bn_div_u64(bn_t *q, const bn_t *a, uint64_t v);
uint32_t bn_mod_u32(const bn_t *a, uint32_t m);

/* Full multiplication (Karatsuba for large operands) */
void bn_mul(bn_t *dst, const bn_t *a, const bn_t *b);
/* Full division: a = q * b + r (either q or r may be NULL) */
void bn_divmod(bn_t *q, bn_t *r, const bn_t *a, const bn_t *b);

/* String conversions (caller frees returned buffer) */
char *bn_to_hex(const bn_t *a);
char *bn_to_dec(const bn_t *a);
bool  bn_from_hex(bn_t *a, const char *hex);

/*
 * Fast fixed-width Montgomery arithmetic context for odd modulus m of n limbs.
 * Uses CIOS for n <= 32 limbs and Newton-lifted Karatsuba REDC for n > 32 limbs.
 */
typedef struct {
    size_t n;              /* limb count of modulus */
    bool use_kara;         /* true if n > 32 */
    uint64_t m0_inv;       /* -m[0]^(-1) mod 2^64 */
    uint64_t *m;           /* modulus limbs [n] */
    uint64_t *m_inv;       /* -m^(-1) mod 2^(64*n) [n], used when use_kara */
    uint64_t *r_mod_m;     /* R mod m [n] = Montgomery(1) */
    uint64_t *m_minus_1;   /* m - 1 [n] */
    uint64_t *r_minus_1;   /* (m - 1) * R mod m = m - r_mod_m [n] */
    uint64_t *scratch;     /* preallocated scratch workspace for zero-malloc MR */
    size_t scratch_cap;
} mont_ctx_t;

void mont_init(mont_ctx_t *ctx, size_t max_limbs);
void mont_free(mont_ctx_t *ctx);
/* Prepare context for odd modulus m (must have m->len <= max_limbs) */
void mont_set_mod(mont_ctx_t *ctx, const bn_t *m);

/*
 * Miller-Rabin single-base test for base a (a >= 2, small prime <= 1000).
 * Uses fast Montgomery squaring + O(n) small-base multiplication (no full mul for a).
 */
bool mr_test_base(mont_ctx_t *ctx, const bn_t *n, uint64_t base);

/*
 * Multi-base Miller-Rabin test using the first num_bases prime bases
 * (always starts with Angela's 7 bases: 2, 3, 5, 7, 11, 13, 17, then 19..71).
 */
bool mr_is_probable_prime(mont_ctx_t *ctx, const bn_t *n, int num_bases);

#endif /* TWIN_FINDER_BIGINT_H */
