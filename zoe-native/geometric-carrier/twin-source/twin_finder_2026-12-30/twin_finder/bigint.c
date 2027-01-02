#include "bigint.h"
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

#define KARA_THRESH 24

static inline uint64_t u128_lo(__uint128_t x) { return (uint64_t)x; }
static inline uint64_t u128_hi(__uint128_t x) { return (uint64_t)(x >> 64); }

/* ======================== Low-level limb kernels ======================== */

static uint64_t limbs_add(uint64_t *dst, const uint64_t *a, size_t an,
                          const uint64_t *b, size_t bn) {
    if (an < bn) {
        const uint64_t *t = a; a = b; b = t;
        size_t tn = an; an = bn; bn = tn;
    }
    __uint128_t carry = 0;
    size_t i = 0;
    for (; i < bn; i++) {
        carry += (__uint128_t)a[i] + b[i];
        dst[i] = (uint64_t)carry;
        carry >>= 64;
    }
    for (; i < an; i++) {
        carry += (__uint128_t)a[i];
        dst[i] = (uint64_t)carry;
        carry >>= 64;
    }
    return (uint64_t)carry;
}

static uint64_t limbs_add_same(uint64_t *dst, const uint64_t *a, const uint64_t *b, size_t n) {
    __uint128_t carry = 0;
    for (size_t i = 0; i < n; i++) {
        carry += (__uint128_t)a[i] + b[i];
        dst[i] = (uint64_t)carry;
        carry >>= 64;
    }
    return (uint64_t)carry;
}

static uint64_t limbs_sub_same(uint64_t *dst, const uint64_t *a, const uint64_t *b, size_t n) {
    uint64_t borrow = 0;
    for (size_t i = 0; i < n; i++) {
        __uint128_t ai = a[i];
        __uint128_t bi = (__uint128_t)b[i] + borrow;
        dst[i] = (uint64_t)(ai - bi);
        borrow = (ai < bi) ? 1 : 0;
    }
    return borrow;
}

static uint64_t limbs_sub(uint64_t *dst, const uint64_t *a, size_t an,
                          const uint64_t *b, size_t bn) {
    uint64_t borrow = 0;
    size_t i = 0;
    for (; i < bn; i++) {
        __uint128_t ai = a[i];
        __uint128_t bi = (__uint128_t)b[i] + borrow;
        dst[i] = (uint64_t)(ai - bi);
        borrow = (ai < bi) ? 1 : 0;
    }
    for (; i < an; i++) {
        __uint128_t ai = a[i];
        dst[i] = (uint64_t)(ai - borrow);
        borrow = (ai < borrow) ? 1 : 0;
    }
    return borrow;
}

static int limbs_cmp_same(const uint64_t *a, const uint64_t *b, size_t n) {
    for (size_t i = n; i-- > 0;) {
        if (a[i] != b[i]) return (a[i] > b[i]) ? 1 : -1;
    }
    return 0;
}

/* Schoolbook multiplication: dst[0..an+bn-1] = a[0..an-1] * b[0..bn-1] */
static void limbs_mul_base(uint64_t *dst, const uint64_t *a, size_t an,
                           const uint64_t *b, size_t bn) {
    memset(dst, 0, (an + bn) * sizeof(uint64_t));
    for (size_t i = 0; i < an; i++) {
        uint64_t ai = a[i];
        if (ai == 0) continue;
        __uint128_t carry = 0;
        uint64_t *di = dst + i;
        for (size_t j = 0; j < bn; j++) {
            __uint128_t p = (__uint128_t)ai * b[j] + di[j] + carry;
            di[j] = (uint64_t)p;
            carry = p >> 64;
        }
        di[bn] = (uint64_t)carry;
    }
}

/* Schoolbook squaring: dst[0..2n-1] = a[0..n-1]^2 */
static void limbs_sqr_base(uint64_t *dst, const uint64_t *a, size_t n) {
    memset(dst, 0, 2 * n * sizeof(uint64_t));
    /* Cross terms (a[i] * a[j] for i < j) */
    for (size_t i = 0; i < n; i++) {
        uint64_t ai = a[i];
        if (ai == 0) continue;
        __uint128_t carry = 0;
        uint64_t *di = dst + i;
        for (size_t j = i + 1; j < n; j++) {
            __uint128_t p = (__uint128_t)ai * a[j] + di[j] + carry;
            di[j] = (uint64_t)p;
            carry = p >> 64;
        }
        di[n] = (uint64_t)carry;
    }
    /* Double cross terms (left shift by 1) */
    uint64_t c = 0;
    for (size_t i = 1; i < 2 * n - 1; i++) {
        uint64_t next_c = dst[i] >> 63;
        dst[i] = (dst[i] << 1) | c;
        c = next_c;
    }
    dst[2 * n - 1] = c;

    /* Add diagonal terms a[i]^2 */
    __uint128_t carry = 0;
    for (size_t i = 0; i < n; i++) {
        __uint128_t sq = (__uint128_t)a[i] * a[i];
        __uint128_t sum0 = (__uint128_t)dst[2 * i] + u128_lo(sq) + carry;
        dst[2 * i] = (uint64_t)sum0;
        __uint128_t sum1 = (__uint128_t)dst[2 * i + 1] + u128_hi(sq) + (sum0 >> 64);
        dst[2 * i + 1] = (uint64_t)sum1;
        carry = sum1 >> 64;
    }
}

/*
 * Recursive Karatsuba multiplication for equal-length operands:
 * dst[0..2n-1] = a[0..n-1] * b[0..n-1].
 * scratch must have at least 4*n + 64 limbs.
 */
static void limbs_mul_kara(uint64_t *dst, const uint64_t *a, const uint64_t *b,
                           size_t n, uint64_t *scratch) {
    if (n <= KARA_THRESH) {
        limbs_mul_base(dst, a, n, b, n);
        return;
    }

    size_t lo = n >> 1;
    size_t hi = n - lo; /* hi >= lo */

    const uint64_t *a0 = a, *a1 = a + lo;
    const uint64_t *b0 = b, *b1 = b + lo;

    uint64_t *sa = scratch;               /* hi limbs */
    uint64_t *sb = sa + hi;               /* hi limbs */
    uint64_t *z1 = sb + hi;               /* 2*hi + 1 limbs */
    uint64_t *next_sc = z1 + 2 * hi + 1;

    /* z0 = a0 * b0 into dst[0..2*lo-1] */
    limbs_mul_kara(dst, a0, b0, lo, next_sc);
    /* z2 = a1 * b1 into dst[2*lo..2*n-1] */
    limbs_mul_kara(dst + 2 * lo, a1, b1, hi, next_sc);

    /* sa = a0 + a1 (hi limbs + carry ca), sb = b0 + b1 (hi limbs + carry cb) */
    uint64_t ca = limbs_add(sa, a1, hi, a0, lo);
    uint64_t cb = limbs_add(sb, b1, hi, b0, lo);

    /* z1 = sa_lo * sb_lo (2*hi limbs) */
    limbs_mul_kara(z1, sa, sb, hi, next_sc);
    uint64_t z1_top = 0;

    if (ca) {
        z1_top += limbs_add_same(z1 + hi, z1 + hi, sb, hi);
    }
    if (cb) {
        z1_top += limbs_add_same(z1 + hi, z1 + hi, sa, hi);
    }
    if (ca && cb) {
        z1_top += 1;
    }
    z1[2 * hi] = z1_top;

    /* z1 -= z0 (2*lo limbs) */
    limbs_sub(z1, z1, 2 * hi + 1, dst, 2 * lo);
    /* z1 -= z2 (2*hi limbs) */
    limbs_sub(z1, z1, 2 * hi + 1, dst + 2 * lo, 2 * hi);

    /* dst += z1 << (64 * lo) */
    size_t z1_len = 2 * hi + 1;
    if (lo + z1_len > 2 * n) z1_len = 2 * n - lo;
    uint64_t carry = limbs_add_same(dst + lo, dst + lo, z1, z1_len);
    for (size_t i = lo + z1_len; carry && i < 2 * n; i++) {
        uint64_t s = dst[i] + carry;
        carry = (s < dst[i]) ? 1 : 0;
        dst[i] = s;
    }
}

/*
 * Recursive Karatsuba squaring:
 * dst[0..2n-1] = a[0..n-1]^2.
 * scratch must have at least 4*n + 64 limbs.
 */
static void limbs_sqr_kara(uint64_t *dst, const uint64_t *a, size_t n, uint64_t *scratch) {
    if (n <= KARA_THRESH) {
        limbs_sqr_base(dst, a, n);
        return;
    }

    size_t lo = n >> 1;
    size_t hi = n - lo;

    const uint64_t *a0 = a, *a1 = a + lo;

    uint64_t *sa = scratch;               /* hi limbs */
    uint64_t *z1 = sa + hi;               /* 2*hi + 1 limbs */
    uint64_t *next_sc = z1 + 2 * hi + 1;

    /* z0 = a0^2 into dst[0..2*lo-1] */
    limbs_sqr_kara(dst, a0, lo, next_sc);
    /* z2 = a1^2 into dst[2*lo..2*n-1] */
    limbs_sqr_kara(dst + 2 * lo, a1, hi, next_sc);

    /* sa = a0 + a1 (hi limbs + carry ca) */
    uint64_t ca = limbs_add(sa, a1, hi, a0, lo);

    /* z1 = sa_lo^2 */
    limbs_sqr_kara(z1, sa, hi, next_sc);
    uint64_t z1_top = 0;

    if (ca) {
        /* add 2 * sa_lo << (64*hi) + 1 << (128*hi) */
        z1_top += limbs_add_same(z1 + hi, z1 + hi, sa, hi);
        z1_top += limbs_add_same(z1 + hi, z1 + hi, sa, hi);
        z1_top += 1;
    }
    z1[2 * hi] = z1_top;

    /* z1 -= z0, z1 -= z2 */
    limbs_sub(z1, z1, 2 * hi + 1, dst, 2 * lo);
    limbs_sub(z1, z1, 2 * hi + 1, dst + 2 * lo, 2 * hi);

    /* dst += z1 << (64 * lo) */
    size_t z1_len = 2 * hi + 1;
    if (lo + z1_len > 2 * n) z1_len = 2 * n - lo;
    uint64_t carry = limbs_add_same(dst + lo, dst + lo, z1, z1_len);
    for (size_t i = lo + z1_len; carry && i < 2 * n; i++) {
        uint64_t s = dst[i] + carry;
        carry = (s < dst[i]) ? 1 : 0;
        dst[i] = s;
    }
}

/* ======================== bn_t basic operations ======================== */

void bn_init(bn_t *a, size_t cap) {
    if (cap < 4) cap = 4;
    a->limbs = (uint64_t *)calloc(cap, sizeof(uint64_t));
    if (!a->limbs) { fprintf(stderr, "OOM in bn_init\n"); abort(); }
    a->len = 0;
    a->cap = cap;
}

void bn_free(bn_t *a) {
    free(a->limbs);
    a->limbs = NULL;
    a->len = 0;
    a->cap = 0;
}

void bn_reserve(bn_t *a, size_t cap) {
    if (cap <= a->cap) return;
    size_t ncap = a->cap ? a->cap : 4;
    while (ncap < cap) ncap <<= 1;
    uint64_t *nl = (uint64_t *)realloc(a->limbs, ncap * sizeof(uint64_t));
    if (!nl) { fprintf(stderr, "OOM in bn_reserve\n"); abort(); }
    memset(nl + a->cap, 0, (ncap - a->cap) * sizeof(uint64_t));
    a->limbs = nl;
    a->cap = ncap;
}

void bn_norm(bn_t *a) {
    while (a->len > 0 && a->limbs[a->len - 1] == 0) a->len--;
}

void bn_zero(bn_t *a) {
    a->len = 0;
}

void bn_set_u64(bn_t *a, uint64_t v) {
    if (v == 0) {
        a->len = 0;
    } else {
        bn_reserve(a, 1);
        a->limbs[0] = v;
        a->len = 1;
    }
}

void bn_copy(bn_t *dst, const bn_t *src) {
    if (dst == src) return;
    bn_reserve(dst, src->len);
    if (src->len > 0) memcpy(dst->limbs, src->limbs, src->len * sizeof(uint64_t));
    dst->len = src->len;
}

int bn_cmp(const bn_t *a, const bn_t *b) {
    if (a->len != b->len) return (a->len > b->len) ? 1 : -1;
    return limbs_cmp_same(a->limbs, b->limbs, a->len);
}

bool bn_is_zero(const bn_t *a) {
    return a->len == 0;
}

size_t bn_bitlen(const bn_t *a) {
    if (a->len == 0) return 0;
    uint64_t top = a->limbs[a->len - 1];
    return (a->len - 1) * 64 + (64 - (size_t)__builtin_clzll(top));
}

int bn_get_bit(const bn_t *a, size_t bit) {
    size_t idx = bit >> 6;
    if (idx >= a->len) return 0;
    return (int)((a->limbs[idx] >> (bit & 63)) & 1ULL);
}

void bn_set_bit(bn_t *a, size_t bit) {
    size_t idx = bit >> 6;
    if (idx >= a->len) {
        bn_reserve(a, idx + 1);
        memset(a->limbs + a->len, 0, (idx + 1 - a->len) * sizeof(uint64_t));
        a->len = idx + 1;
    }
    a->limbs[idx] |= (1ULL << (bit & 63));
}

void bn_add(bn_t *dst, const bn_t *a, const bn_t *b) {
    size_t mlen = (a->len > b->len) ? a->len : b->len;
    bn_reserve(dst, mlen + 1);
    uint64_t c = limbs_add(dst->limbs, a->limbs, a->len, b->limbs, b->len);
    dst->len = mlen;
    if (c) {
        dst->limbs[dst->len++] = c;
    }
    bn_norm(dst);
}

void bn_add_u64(bn_t *dst, const bn_t *a, uint64_t v) {
    if (a->len == 0) { bn_set_u64(dst, v); return; }
    bn_reserve(dst, a->len + 1);
    __uint128_t carry = (__uint128_t)a->limbs[0] + v;
    dst->limbs[0] = (uint64_t)carry;
    carry >>= 64;
    for (size_t i = 1; i < a->len; i++) {
        carry += a->limbs[i];
        dst->limbs[i] = (uint64_t)carry;
        carry >>= 64;
    }
    dst->len = a->len;
    if (carry) dst->limbs[dst->len++] = (uint64_t)carry;
}

void bn_sub(bn_t *dst, const bn_t *a, const bn_t *b) {
    bn_reserve(dst, a->len);
    limbs_sub(dst->limbs, a->limbs, a->len, b->limbs, b->len);
    dst->len = a->len;
    bn_norm(dst);
}

void bn_sub_u64(bn_t *dst, const bn_t *a, uint64_t v) {
    if (a->len == 0) { dst->len = 0; return; }
    bn_reserve(dst, a->len);
    uint64_t borrow = (a->limbs[0] < v) ? 1 : 0;
    dst->limbs[0] = a->limbs[0] - v;
    for (size_t i = 1; i < a->len; i++) {
        uint64_t ai = a->limbs[i];
        dst->limbs[i] = ai - borrow;
        borrow = (ai < borrow) ? 1 : 0;
    }
    dst->len = a->len;
    bn_norm(dst);
}

void bn_shl(bn_t *dst, const bn_t *a, size_t bits) {
    if (a->len == 0) { dst->len = 0; return; }
    if (bits == 0) { bn_copy(dst, a); return; }
    size_t wshift = bits >> 6;
    unsigned bshift = (unsigned)(bits & 63);
    size_t nlen = a->len + wshift + (bshift ? 1 : 0);
    bn_reserve(dst, nlen);
    if (bshift == 0) {
        memmove(dst->limbs + wshift, a->limbs, a->len * sizeof(uint64_t));
        memset(dst->limbs, 0, wshift * sizeof(uint64_t));
        dst->len = a->len + wshift;
    } else {
        uint64_t carry = 0;
        for (size_t i = a->len; i-- > 0;) {
            uint64_t hi = a->limbs[i] >> (64 - bshift);
            if (i + 1 == a->len) {
                dst->limbs[i + wshift + 1] = hi;
            } else {
                dst->limbs[i + wshift + 1] |= hi;
            }
            dst->limbs[i + wshift] = a->limbs[i] << bshift;
        }
        (void)carry;
        memset(dst->limbs, 0, wshift * sizeof(uint64_t));
        dst->len = nlen;
        bn_norm(dst);
    }
}

void bn_shr(bn_t *dst, const bn_t *a, size_t bits) {
    if (a->len == 0) { dst->len = 0; return; }
    size_t wshift = bits >> 6;
    unsigned bshift = (unsigned)(bits & 63);
    if (wshift >= a->len) { dst->len = 0; return; }
    size_t nlen = a->len - wshift;
    bn_reserve(dst, nlen);
    if (bshift == 0) {
        memmove(dst->limbs, a->limbs + wshift, nlen * sizeof(uint64_t));
    } else {
        for (size_t i = 0; i < nlen; i++) {
            uint64_t lo = a->limbs[i + wshift] >> bshift;
            uint64_t hi = (i + wshift + 1 < a->len) ? (a->limbs[i + wshift + 1] << (64 - bshift)) : 0;
            dst->limbs[i] = lo | hi;
        }
    }
    dst->len = nlen;
    bn_norm(dst);
}

void bn_mul_u64(bn_t *dst, const bn_t *a, uint64_t v) {
    if (a->len == 0 || v == 0) { dst->len = 0; return; }
    bn_reserve(dst, a->len + 1);
    __uint128_t carry = 0;
    for (size_t i = 0; i < a->len; i++) {
        __uint128_t p = (__uint128_t)a->limbs[i] * v + carry;
        dst->limbs[i] = (uint64_t)p;
        carry = p >> 64;
    }
    dst->len = a->len;
    if (carry) dst->limbs[dst->len++] = (uint64_t)carry;
}

uint64_t bn_div_u64(bn_t *q, const bn_t *a, uint64_t v) {
    if (a->len == 0) {
        if (q) q->len = 0;
        return 0;
    }
    if (q) bn_reserve(q, a->len);
    __uint128_t rem = 0;
    for (size_t i = a->len; i-- > 0;) {
        __uint128_t cur = (rem << 64) | a->limbs[i];
        uint64_t qi = (uint64_t)(cur / v);
        rem = cur % v;
        if (q) q->limbs[i] = qi;
    }
    if (q) {
        q->len = a->len;
        bn_norm(q);
    }
    return (uint64_t)rem;
}

uint32_t bn_mod_u32(const bn_t *a, uint32_t m) {
    uint64_t rem = 0;
    for (size_t i = a->len; i-- > 0;) {
        __uint128_t cur = ((__uint128_t)rem << 64) | a->limbs[i];
        rem = (uint64_t)(cur % m);
    }
    return (uint32_t)rem;
}

void bn_mul(bn_t *dst, const bn_t *a, const bn_t *b) {
    if (a->len == 0 || b->len == 0) { dst->len = 0; return; }
    size_t nlen = a->len + b->len;
    uint64_t *res = (uint64_t *)calloc(nlen, sizeof(uint64_t));
    if (!res) { fprintf(stderr, "OOM in bn_mul\n"); abort(); }

    if (a->len == b->len && a->len > KARA_THRESH) {
        uint64_t *sc = (uint64_t *)malloc((4 * a->len + 128) * sizeof(uint64_t));
        limbs_mul_kara(res, a->limbs, b->limbs, a->len, sc);
        free(sc);
    } else {
        limbs_mul_base(res, a->limbs, a->len, b->limbs, b->len);
    }

    bn_reserve(dst, nlen);
    memcpy(dst->limbs, res, nlen * sizeof(uint64_t));
    dst->len = nlen;
    bn_norm(dst);
    free(res);
}

/* Knuth Algorithm D full BigInt division */
void bn_divmod(bn_t *q_out, bn_t *r_out, const bn_t *a, const bn_t *b) {
    if (b->len == 0) { fprintf(stderr, "Division by zero\n"); abort(); }
    int cmp = bn_cmp(a, b);
    if (cmp < 0) {
        if (q_out) q_out->len = 0;
        if (r_out) bn_copy(r_out, a);
        return;
    }
    if (b->len == 1) {
        uint64_t rem = bn_div_u64(q_out, a, b->limbs[0]);
        if (r_out) bn_set_u64(r_out, rem);
        return;
    }

    size_t n = b->len;
    size_t m = a->len - n;
    unsigned s = (unsigned)__builtin_clzll(b->limbs[n - 1]);

    uint64_t *vn = (uint64_t *)calloc(n, sizeof(uint64_t));
    uint64_t *un = (uint64_t *)calloc(a->len + 1, sizeof(uint64_t));
    uint64_t *q  = (uint64_t *)calloc(m + 1, sizeof(uint64_t));

    if (s > 0) {
        for (size_t i = n - 1; i > 0; i--)
            vn[i] = (b->limbs[i] << s) | (b->limbs[i - 1] >> (64 - s));
        vn[0] = b->limbs[0] << s;

        un[a->len] = a->limbs[a->len - 1] >> (64 - s);
        for (size_t i = a->len - 1; i > 0; i--)
            un[i] = (a->limbs[i] << s) | (a->limbs[i - 1] >> (64 - s));
        un[0] = a->limbs[0] << s;
    } else {
        memcpy(vn, b->limbs, n * sizeof(uint64_t));
        memcpy(un, a->limbs, a->len * sizeof(uint64_t));
        un[a->len] = 0;
    }

    uint64_t vn1 = vn[n - 1];
    uint64_t vn2 = vn[n - 2];

    for (size_t j = m + 1; j-- > 0;) {
        __uint128_t num = ((__uint128_t)un[j + n] << 64) | un[j + n - 1];
        __uint128_t qhat, rhat;
        if (un[j + n] >= vn1) {
            qhat = ~((uint64_t)0);
            rhat = num - qhat * vn1;
        } else {
            qhat = num / vn1;
            rhat = num % vn1;
        }
        while (rhat < ((__uint128_t)1 << 64) &&
               qhat * vn2 > ((rhat << 64) | un[j + n - 2])) {
            qhat--;
            rhat += vn1;
        }

        /* Multiply and subtract: un[j..j+n] -= qhat * vn[0..n-1] */
        __uint128_t k = 0;
        int64_t borrow = 0;
        for (size_t i = 0; i < n; i++) {
            __uint128_t p = qhat * vn[i];
            __uint128_t sub = (uint64_t)p + k;
            k = (p >> 64) + (sub >> 64);
            uint64_t sub_lo = (uint64_t)sub;
            uint64_t prev = un[j + i];
            uint64_t b2 = (prev < sub_lo) ? 1 : 0;
            uint64_t diff = prev - sub_lo;
            if (borrow) {
                if (diff == 0) b2 = 1;
                diff -= 1;
            }
            un[j + i] = diff;
            borrow = (int64_t)b2;
        }
        uint64_t prev = un[j + n];
        uint64_t sub_hi = (uint64_t)k + (uint64_t)borrow;
        bool neg = (prev < sub_hi);
        un[j + n] = prev - sub_hi;

        q[j] = (uint64_t)qhat;
        if (neg) {
            q[j]--;
            __uint128_t c = 0;
            for (size_t i = 0; i < n; i++) {
                c += (__uint128_t)un[j + i] + vn[i];
                un[j + i] = (uint64_t)c;
                c >>= 64;
            }
            un[j + n] += (uint64_t)c;
        }
    }

    if (q_out) {
        bn_reserve(q_out, m + 1);
        memcpy(q_out->limbs, q, (m + 1) * sizeof(uint64_t));
        q_out->len = m + 1;
        bn_norm(q_out);
    }
    if (r_out) {
        bn_reserve(r_out, n);
        if (s > 0) {
            for (size_t i = 0; i < n - 1; i++)
                r_out->limbs[i] = (un[i] >> s) | (un[i + 1] << (64 - s));
            r_out->limbs[n - 1] = un[n - 1] >> s;
        } else {
            memcpy(r_out->limbs, un, n * sizeof(uint64_t));
        }
        r_out->len = n;
        bn_norm(r_out);
    }

    free(vn);
    free(un);
    free(q);
}

/* ======================== String conversions ======================== */

char *bn_to_hex(const bn_t *a) {
    if (a->len == 0) {
        char *s = (char *)malloc(2);
        s[0] = '0'; s[1] = '\0';
        return s;
    }
    char *buf = (char *)malloc(a->len * 16 + 2);
    char *p = buf;
    p += sprintf(p, "%llx", (unsigned long long)a->limbs[a->len - 1]);
    for (size_t i = a->len - 1; i-- > 0;) {
        p += sprintf(p, "%016llx", (unsigned long long)a->limbs[i]);
    }
    return buf;
}

char *bn_to_dec(const bn_t *a) {
    if (a->len == 0) {
        char *s = (char *)malloc(2);
        s[0] = '0'; s[1] = '\0';
        return s;
    }
    /* Chunk by 10^19 (fits in uint64_t) */
    const uint64_t BASE = 10000000000000000000ULL;
    size_t max_chunks = (size_t)((double)bn_bitlen(a) * 0.30103 / 19.0) + 4;
    uint64_t *chunks = (uint64_t *)malloc(max_chunks * sizeof(uint64_t));
    size_t nchunks = 0;

    bn_t tmp;
    bn_init(&tmp, a->len);
    bn_copy(&tmp, a);
    while (!bn_is_zero(&tmp)) {
        chunks[nchunks++] = bn_div_u64(&tmp, &tmp, BASE);
    }
    bn_free(&tmp);

    char *buf = (char *)malloc(nchunks * 19 + 4);
    char *p = buf;
    p += sprintf(p, "%llu", (unsigned long long)chunks[nchunks - 1]);
    for (size_t i = nchunks - 1; i-- > 0;) {
        p += sprintf(p, "%019llu", (unsigned long long)chunks[i]);
    }
    free(chunks);
    return buf;
}

bool bn_from_hex(bn_t *a, const char *hex) {
    if (!hex) return false;
    if (hex[0] == '0' && (hex[1] == 'x' || hex[1] == 'X')) hex += 2;
    size_t len = strlen(hex);
    if (len == 0) { a->len = 0; return true; }
    size_t nlimbs = (len + 15) / 16;
    bn_reserve(a, nlimbs);
    memset(a->limbs, 0, nlimbs * sizeof(uint64_t));
    for (size_t i = 0; i < len; i++) {
        char ch = hex[len - 1 - i];
        uint64_t v;
        if (ch >= '0' && ch <= '9') v = (uint64_t)(ch - '0');
        else if (ch >= 'a' && ch <= 'f') v = (uint64_t)(ch - 'a' + 10);
        else if (ch >= 'A' && ch <= 'F') v = (uint64_t)(ch - 'A' + 10);
        else return false;
        a->limbs[i >> 4] |= (v << ((i & 15) * 4));
    }
    a->len = nlimbs;
    bn_norm(a);
    return true;
}

/* ======================== Montgomery & Miller-Rabin ======================== */

static uint64_t inv_mod64(uint64_t a) {
    uint64_t x = 1;
    for (int i = 0; i < 6; i++) {
        x *= (uint64_t)2 - a * x;
    }
    return x;
}

void mont_init(mont_ctx_t *ctx, size_t max_limbs) {
    memset(ctx, 0, sizeof(*ctx));
    ctx->m         = (uint64_t *)calloc(max_limbs, sizeof(uint64_t));
    ctx->m_inv     = (uint64_t *)calloc(max_limbs, sizeof(uint64_t));
    ctx->r_mod_m   = (uint64_t *)calloc(max_limbs, sizeof(uint64_t));
    ctx->m_minus_1 = (uint64_t *)calloc(max_limbs, sizeof(uint64_t));
    ctx->r_minus_1 = (uint64_t *)calloc(max_limbs, sizeof(uint64_t));
    /* Scratch layout:
     * T[2n] + q[2n] + U[2n] + x[n] + tmp[n] + kara_scratch[4n + 128] = 12n + 128
     */
    ctx->scratch_cap = 14 * max_limbs + 256;
    ctx->scratch   = (uint64_t *)calloc(ctx->scratch_cap, sizeof(uint64_t));
}

void mont_free(mont_ctx_t *ctx) {
    free(ctx->m);
    free(ctx->m_inv);
    free(ctx->r_mod_m);
    free(ctx->m_minus_1);
    free(ctx->r_minus_1);
    free(ctx->scratch);
    memset(ctx, 0, sizeof(*ctx));
}

/*
 * Newton/Hensel lift g = m^(-1) mod 2^(64*n), then m_inv = -g mod 2^(64*n).
 * Uses Karatsuba multiplication for large steps.
 */
static void compute_neg_inv_mod_R(uint64_t *m_inv, const uint64_t *m, size_t n, uint64_t *sc) {
    uint64_t *g = m_inv;
    memset(g, 0, n * sizeof(uint64_t));
    g[0] = inv_mod64(m[0]);

    uint64_t *prod = sc;              /* 2n */
    uint64_t *corr = prod + 2 * n;    /* 2n */
    uint64_t *ksc  = corr + 2 * n;    /* 4n + 128 */

    size_t k = 1;
    while (k < n) {
        size_t k2 = k * 2;
        if (k2 > n) k2 = n;
        size_t diff = k2 - k; /* diff <= k */

        /* prod = m[0..k2-1] * g[0..k-1] (only need low k2 limbs) */
        if (k <= KARA_THRESH) {
            limbs_mul_base(prod, m, k2, g, k);
        } else {
            /* Zero-pad g to k2 limbs? Better: split m = m_lo (k) + m_hi (diff)*B^k
             * prod_lo = m[0..k-1] * g[0..k-1] (2k limbs)
             * prod_hi = m[k..k2-1] * g[0..diff-1] (only need low diff limbs)
             */
            limbs_mul_kara(prod, m, g, k, ksc);
            /* Add (m[k..k+diff-1] * g[0..diff-1]) << (64*k) mod 2^(64*k2) */
            if (diff <= KARA_THRESH) {
                limbs_mul_base(corr, m + k, diff, g, diff);
            } else {
                limbs_mul_kara(corr, m + k, g, diff, ksc);
            }
            limbs_add_same(prod + k, prod + k, corr, diff);
        }

        /* h = prod[k..k+diff-1] (since prod[0..k-1] == 1) */
        const uint64_t *h = prod + k;

        /* corr = g[0..diff-1] * h[0..diff-1] mod 2^(64*diff) */
        if (diff <= KARA_THRESH) {
            limbs_mul_base(corr, g, diff, h, diff);
        } else {
            limbs_mul_kara(corr, g, h, diff, ksc);
        }

        /* g[k..k+diff-1] = -corr[0..diff-1] mod 2^(64*diff) */
        uint64_t borrow = 0;
        for (size_t i = 0; i < diff; i++) {
            __uint128_t bi = (__uint128_t)corr[i] + borrow;
            g[k + i] = (uint64_t)(0 - bi);
            borrow = (bi != 0) ? 1 : 0;
        }
        k = k2;
    }

    /* Negate g mod 2^(64*n): m_inv = -g */
    uint64_t borrow = 0;
    for (size_t i = 0; i < n; i++) {
        __uint128_t bi = (__uint128_t)g[i] + borrow;
        m_inv[i] = (uint64_t)(0 - bi);
        borrow = (bi != 0) ? 1 : 0;
    }
}

void mont_set_mod(mont_ctx_t *ctx, const bn_t *m) {
    size_t n = m->len;
    ctx->n = n;
    ctx->use_kara = (n > 32);
    memcpy(ctx->m, m->limbs, n * sizeof(uint64_t));
    ctx->m0_inv = (uint64_t)(0 - inv_mod64(m->limbs[0]));

    /* m_minus_1 = m - 1 (m is odd) */
    memcpy(ctx->m_minus_1, ctx->m, n * sizeof(uint64_t));
    ctx->m_minus_1[0] -= 1;

    /* Compute r_mod_m = 2^(64*n) mod m */
    unsigned lz = (unsigned)__builtin_clzll(ctx->m[n - 1]);
    if (lz == 0) {
        /* 2^(64*n - 1) <= m < 2^(64*n), so 2^(64*n) mod m = 2^(64*n) - m */
        uint64_t borrow = 0;
        for (size_t i = 0; i < n; i++) {
            __uint128_t bi = (__uint128_t)ctx->m[i] + borrow;
            ctx->r_mod_m[i] = (uint64_t)(0 - bi);
            borrow = (bi != 0) ? 1 : 0;
        }
    } else {
        /* Start with 2^(64*n - 1 - lz) < m, shift left lz + 1 times mod m */
        memset(ctx->r_mod_m, 0, n * sizeof(uint64_t));
        ctx->r_mod_m[n - 1] = 1ULL << (63 - lz);
        for (unsigned i = 0; i <= lz; i++) {
            uint64_t c = 0;
            for (size_t j = 0; j < n; j++) {
                uint64_t nc = ctx->r_mod_m[j] >> 63;
                ctx->r_mod_m[j] = (ctx->r_mod_m[j] << 1) | c;
                c = nc;
            }
            if (c || limbs_cmp_same(ctx->r_mod_m, ctx->m, n) >= 0) {
                limbs_sub_same(ctx->r_mod_m, ctx->r_mod_m, ctx->m, n);
            }
        }
    }

    /* r_minus_1 = m - r_mod_m */
    limbs_sub_same(ctx->r_minus_1, ctx->m, ctx->r_mod_m, n);

    if (ctx->use_kara) {
        compute_neg_inv_mod_R(ctx->m_inv, ctx->m, n, ctx->scratch);
    }
}

/* Word-by-word Montgomery REDC for n <= 32 */
static void mont_redc_small(const mont_ctx_t *ctx, uint64_t *res, uint64_t *T) {
    size_t n = ctx->n;
    const uint64_t *m = ctx->m;
    uint64_t m0i = ctx->m0_inv;
    uint64_t extra = 0;

    for (size_t i = 0; i < n; i++) {
        uint64_t u = T[i] * m0i;
        __uint128_t carry = 0;
        for (size_t j = 0; j < n; j++) {
            __uint128_t p = (__uint128_t)u * m[j] + T[i + j] + carry;
            T[i + j] = (uint64_t)p;
            carry = p >> 64;
        }
        __uint128_t sum = (__uint128_t)T[i + n] + carry + extra;
        T[i + n] = (uint64_t)sum;
        extra = (uint64_t)(sum >> 64);
    }
    memcpy(res, T + n, n * sizeof(uint64_t));
    if (extra || limbs_cmp_same(res, m, n) >= 0) {
        limbs_sub_same(res, res, m, n);
    }
}

/* Karatsuba Montgomery REDC for n > 32: res = T * R^(-1) mod m */
static void mont_redc_kara(const mont_ctx_t *ctx, uint64_t *res, const uint64_t *T) {
    size_t n = ctx->n;
    uint64_t *q   = ctx->scratch + 2 * n;      /* 2n limbs */
    uint64_t *U   = q + 2 * n;                 /* 2n limbs */
    uint64_t *ksc = U + 2 * n;                 /* 4n + 128 limbs */

    /* q = (T[0..n-1] * m_inv[0..n-1]) mod R (low n limbs of q) */
    limbs_mul_kara(q, T, ctx->m_inv, n, ksc);

    /* U = q[0..n-1] * m[0..n-1] */
    limbs_mul_kara(U, q, ctx->m, n, ksc);

    /* U += T; low n limbs are guaranteed 0, propagate carry to upper n limbs */
    uint64_t carry = limbs_add_same(U, U, T, 2 * n);

    memcpy(res, U + n, n * sizeof(uint64_t));
    if (carry || limbs_cmp_same(res, ctx->m, n) >= 0) {
        limbs_sub_same(res, res, ctx->m, n);
    }
}

/* res = a^2 * R^(-1) mod m */
static void mont_sqr(const mont_ctx_t *ctx, uint64_t *res, const uint64_t *a) {
    size_t n = ctx->n;
    uint64_t *T = ctx->scratch; /* 2n limbs */
    if (!ctx->use_kara) {
        limbs_sqr_base(T, a, n);
        mont_redc_small(ctx, res, T);
    } else {
        uint64_t *ksc = ctx->scratch + 6 * n;
        limbs_sqr_kara(T, a, n, ksc);
        mont_redc_kara(ctx, res, T);
    }
}

/* x = (2 * x) mod m in place */
static inline void mont_dbl(const mont_ctx_t *ctx, uint64_t *x) {
    size_t n = ctx->n;
    uint64_t c = 0;
    for (size_t i = 0; i < n; i++) {
        uint64_t nc = x[i] >> 63;
        x[i] = (x[i] << 1) | c;
        c = nc;
    }
    if (c || limbs_cmp_same(x, ctx->m, n) >= 0) {
        limbs_sub_same(x, x, ctx->m, n);
    }
}

/* dst = (a + b) mod m */
static inline void mont_add(const mont_ctx_t *ctx, uint64_t *dst,
                            const uint64_t *a, const uint64_t *b) {
    size_t n = ctx->n;
    uint64_t c = limbs_add_same(dst, a, b, n);
    if (c || limbs_cmp_same(dst, ctx->m, n) >= 0) {
        limbs_sub_same(dst, dst, ctx->m, n);
    }
}

/* x = (x * small_a) mod m in O(n) via binary double-and-add on small_a >= 2 */
static void mont_mul_small(const mont_ctx_t *ctx, uint64_t *x, uint64_t a, uint64_t *tmp) {
    if (a == 2) {
        mont_dbl(ctx, x);
        return;
    }
    size_t n = ctx->n;
    memcpy(tmp, x, n * sizeof(uint64_t));
    int top = 63 - __builtin_clzll(a);
    for (int bit = top - 1; bit >= 0; bit--) {
        mont_dbl(ctx, x);
        if ((a >> bit) & 1ULL) {
            mont_add(ctx, x, x, tmp);
        }
    }
}

bool mr_test_base(mont_ctx_t *ctx, const bn_t *n_bn, uint64_t base) {
    size_t n = ctx->n;
    /* Check if base >= n */
    if (n == 1 && base >= ctx->m[0]) return true;

    /* Factor n - 1 = d * 2^r */
    size_t r = 0;
    while (bn_get_bit(n_bn, r) == 0 && r == 0) r++; /* n is odd, so check n-1 */
    /* Actually n is odd so n-1 has trailing zeros starting from bit 1 */
    r = 1;
    while (r < n * 64) {
        size_t w = r >> 6;
        if (w >= n) break;
        if ((ctx->m_minus_1[w] >> (r & 63)) & 1ULL) break;
        r++;
    }

    size_t bitlen_n = bn_bitlen(n_bn);
    /* d = (n - 1) >> r, MSB of d is at bit (bitlen_n - 1 - r) */
    size_t d_top = bitlen_n - 1 - r;

    /* Allocate x and tmp from the tail of ctx->scratch (beyond 10n + 128) */
    uint64_t *x   = ctx->scratch + 11 * n + 128;
    uint64_t *tmp = x + n;

    /* Start with x = base * R mod m (MSB of d is always 1) */
    memcpy(x, ctx->r_mod_m, n * sizeof(uint64_t));
    mont_mul_small(ctx, x, base, tmp);

    /* Left-to-right binary exponentiation: x = base^d * R mod m */
    for (size_t bit = d_top; bit-- > 0;) {
        mont_sqr(ctx, x, x);
        /* Check bit (bit + r) of m_minus_1 */
        size_t pos = bit + r;
        if ((ctx->m_minus_1[pos >> 6] >> (pos & 63)) & 1ULL) {
            mont_mul_small(ctx, x, base, tmp);
        }
    }

    /* Check x == R mod m (1) or x == (m-1)*R mod m (-1) */
    if (memcmp(x, ctx->r_mod_m, n * sizeof(uint64_t)) == 0 ||
        memcmp(x, ctx->r_minus_1, n * sizeof(uint64_t)) == 0) {
        return true;
    }

    for (size_t i = 1; i < r; i++) {
        mont_sqr(ctx, x, x);
        if (memcmp(x, ctx->r_minus_1, n * sizeof(uint64_t)) == 0) {
            return true;
        }
    }
    return false;
}

static const uint64_t MR_PRIMES[20] = {
    2, 3, 5, 7, 11, 13, 17, 19, 23, 29,
    31, 37, 41, 43, 47, 53, 59, 61, 67, 71
};

bool mr_is_probable_prime(mont_ctx_t *ctx, const bn_t *n_bn, int num_bases) {
    if (num_bases < 1) num_bases = 1;
    if (num_bases > 20) num_bases = 20;
    for (int i = 0; i < num_bases; i++) {
        if (!mr_test_base(ctx, n_bn, MR_PRIMES[i])) return false;
    }
    return true;
}
