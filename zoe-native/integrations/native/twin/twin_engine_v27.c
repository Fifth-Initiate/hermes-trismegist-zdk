/*
 * TWIN PRIME ENGINE v27.1
 *
 * Geometry carried into code:
 *
 *   1.  kappa = 12*log2(3) - 19 > 0.
 *       The carrier is S^1_12 and the transport is driven by kappa.
 *
 *   2.  The admissible twin columns beyond 3 are (5,7) and (11,1) mod 12.
 *       Candidates are therefore restricted to p ≡ 5 or 11 (mod 12), q = p + 2.
 *
 *   3.  The triadic coherence functional on T_p = {p-2,p,p+2} is evaluated exactly
 *       as an integer numerator over 8.  The valid centered twin corridor requires
 *       numerator = -2, i.e. C(p) = -1/4.
 *
 *   4.  The near-return warp Delta_k is computed from a continued-fraction
 *       approximant to 12/kappa with Delta_x ≡ 0 (mod 12).
 *
 *   5.  Around each projected toroidal hit, a dense local band on the admissible
 *       columns is batch-sieved before Miller–Rabin.
 *
 * Build:
 *   gcc -O3 -march=native -o twin_engine_v27 twin_engine_v27.c -lgmp -lmpfr -lm
 */

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>
#include <time.h>
#include <math.h>
#include <unistd.h>
#include <getopt.h>
#include <gmp.h>
#include <mpfr.h>

#define VERSION "27.1.0"
#define DEFAULT_BITS       4096UL
#define DEFAULT_ROUNDS     25
#define DEFAULT_COUNT      1
#define DEFAULT_OUT        "primes"
#define DEFAULT_BAND       192UL
#define DEFAULT_WARP_Q_MIN 51UL

static const unsigned long SP[] = {
    5,7,11,13,17,19,23,29,31,37,41,43,47,53,59,61,67,71,73,79,
    83,89,97,101,103,107,109,113,127,131,137,139,149,151,157,163,
    167,173,179,181,191,193,197,199,211,223,227,229,233,239,241,251,
    257,263,269,271,277,281,283,293,307,311,313,317,331,337,347,349,
    353,359,367,373,379,383,389,397,401,409,419,421,431,433,439,443,
    449,457,461,463,467,479,487,491,499,503,509,521,523,541,547,557,
    563,569,571,577,587,593,599,601,607,613,617,619,631,641,643,647,
    653,659,661,673,677,683,691,701,709,719,727,733,739,743,751,757,
    761,769,773,787,797,809,811,821,823,827,829,839,853,857,859,863,
    877,881,883,887,907,911,919,929,937,941,947,953,967,971,977,983,
    991,997
};
#define NSP (sizeof(SP)/sizeof(SP[0]))

static void die(const char *msg) {
    fprintf(stderr, "ERROR: %s\n", msg);
    exit(1);
}

static inline int prefilter_pair(const mpz_t p, const mpz_t q) {
    for (size_t i = 0; i < NSP; ++i) {
        unsigned long s = SP[i];
        if (mpz_cmp_ui(p, s) > 0 && mpz_tdiv_ui(p, s) == 0) return 0;
        if (mpz_cmp_ui(q, s) > 0 && mpz_tdiv_ui(q, s) == 0) return 0;
    }
    return 1;
}

static void write_pair(const char *base, const char *tag,
                       const mpz_t p, const mpz_t q,
                       size_t bits, double sec) {
    char fname[512];
    snprintf(fname, sizeof(fname), "./%s_%s_%zubit.txt", base, tag, bits);
    FILE *fp = fopen(fname, "a");
    if (!fp) return;
    fprintf(fp, "# %zu-bit | %s | %.6f sec\n", bits, tag, sec);
    gmp_fprintf(fp, "p = %Zd\nq = %Zd\n\n", p, q);
    fclose(fp);
}

static inline int triadic_projection_num_ui(unsigned long n_mod3) {
    return (n_mod3 == 0UL) ? 2 : -1;
}

static inline int triadic_denomination_sign_ui(unsigned long n_mod3, int is_three, int ge_nine_div3) {
    if (is_three) return +1;
    if (n_mod3 == 0UL && ge_nine_div3) return -1;
    return +1;
}

/* exact numerator over 8 for C(p) */
static int coherence_numerator(const mpz_t p) {
    mpz_t a, c;
    mpz_init(a);
    mpz_init(c);
    mpz_sub_ui(a, p, 2UL);
    mpz_add_ui(c, p, 2UL);

    unsigned long am3 = mpz_fdiv_ui(a, 3UL);
    unsigned long pm3 = mpz_fdiv_ui(p, 3UL);
    unsigned long cm3 = mpz_fdiv_ui(c, 3UL);

    int sa = triadic_denomination_sign_ui(am3, mpz_cmp_ui(a, 3UL) == 0,
                                          (am3 == 0UL && mpz_cmp_ui(a, 9UL) >= 0));
    int sp = triadic_denomination_sign_ui(pm3, mpz_cmp_ui(p, 3UL) == 0,
                                          (pm3 == 0UL && mpz_cmp_ui(p, 9UL) >= 0));
    int sc = triadic_denomination_sign_ui(cm3, mpz_cmp_ui(c, 3UL) == 0,
                                          (cm3 == 0UL && mpz_cmp_ui(c, 9UL) >= 0));

    int num = 1;
    num *= sa * triadic_projection_num_ui(am3);
    num *= sp * triadic_projection_num_ui(pm3);
    num *= sc * triadic_projection_num_ui(cm3);

    mpz_clear(a);
    mpz_clear(c);
    return num;
}

/* exact dyadic corridor certificate */
static inline int standing_gap_two_null(const mpz_t p, const mpz_t q) {
    mpz_t d;
    mpz_init(d);
    mpz_sub(d, q, p);
    int ok = (mpz_cmp_ui(d, 2UL) == 0);
    mpz_clear(d);
    return ok;
}

static void quantize_to_residue_12(mpz_t x, unsigned long residue) {
    unsigned long cur = mpz_fdiv_ui(x, 12UL);
    long diff = (long)residue - (long)cur;
    if (diff > 6) diff -= 12;
    if (diff < -6) diff += 12;
    if (diff > 0) mpz_add_ui(x, x, (unsigned long)diff);
    else if (diff < 0) mpz_sub_ui(x, x, (unsigned long)(-diff));
}

static void compute_warp(mpz_t delta_k, mpz_t delta_x,
                         mpfr_t warp_error, const mpfr_t alpha,
                         unsigned long q_min, mpfr_prec_t prec) {
    mpfr_t x, ai, frac, err, best_err, tfr, cand_fr;
    mpfr_inits2(prec, x, ai, frac, err, best_err, tfr, cand_fr, NULL);
    mpfr_set(x, alpha, MPFR_RNDN);
    mpfr_set_inf(best_err, 1);

    mpz_t p_nm2, p_nm1, p_n, q_nm2, q_nm1, q_n;
    mpz_t cand_p, cand_q, tmp1, tmp2, best_p, best_q, ai_z, t_z;
    mpz_inits(p_nm2, p_nm1, p_n, q_nm2, q_nm1, q_n,
              cand_p, cand_q, tmp1, tmp2, best_p, best_q, ai_z, t_z, NULL);

    mpz_set_ui(p_nm2, 0); mpz_set_ui(p_nm1, 1);
    mpz_set_ui(q_nm2, 1); mpz_set_ui(q_nm1, 0);
    mpz_set_ui(best_p, 0); mpz_set_ui(best_q, 0);

    int found = 0;

    for (int step = 0; step < 128; ++step) {
        mpfr_floor(ai, x);
        mpfr_sub(frac, x, ai, MPFR_RNDN);
        mpfr_get_z(ai_z, ai, MPFR_RNDN);

        mpz_mul(tmp1, ai_z, p_nm1); mpz_add(p_n, tmp1, p_nm2);
        mpz_mul(tmp2, ai_z, q_nm1); mpz_add(q_n, tmp2, q_nm2);

        if (mpz_cmp_ui(ai_z, 1UL) > 0) {
            unsigned long ai_ui = mpz_get_ui(ai_z);
            for (unsigned long t = 1; t < ai_ui; ++t) {
                mpz_set_ui(t_z, t);
                mpz_mul(tmp1, t_z, p_nm1); mpz_add(cand_p, tmp1, p_nm2);
                mpz_mul(tmp2, t_z, q_nm1); mpz_add(cand_q, tmp2, q_nm2);
                if (mpz_cmp_ui(cand_q, q_min) < 0) continue;
                if (mpz_fdiv_ui(cand_p, 12UL) != 0UL) continue;

                mpfr_set_z(cand_fr, cand_q, MPFR_RNDN);
                mpfr_mul(cand_fr, cand_fr, alpha, MPFR_RNDN);
                mpfr_set_z(tfr, cand_p, MPFR_RNDN);
                mpfr_sub(err, cand_fr, tfr, MPFR_RNDN);
                mpfr_abs(err, err, MPFR_RNDN);
                if (mpfr_less_p(err, best_err)) {
                    mpfr_set(best_err, err, MPFR_RNDN);
                    mpz_set(best_p, cand_p);
                    mpz_set(best_q, cand_q);
                    found = 1;
                }
            }
        }

        if (mpz_cmp_ui(q_n, q_min) >= 0 && mpz_fdiv_ui(p_n, 12UL) == 0UL) {
            mpfr_set_z(cand_fr, q_n, MPFR_RNDN);
            mpfr_mul(cand_fr, cand_fr, alpha, MPFR_RNDN);
            mpfr_set_z(tfr, p_n, MPFR_RNDN);
            mpfr_sub(err, cand_fr, tfr, MPFR_RNDN);
            mpfr_abs(err, err, MPFR_RNDN);
            if (mpfr_less_p(err, best_err)) {
                mpfr_set(best_err, err, MPFR_RNDN);
                mpz_set(best_p, p_n);
                mpz_set(best_q, q_n);
                found = 1;
            }
        }

        if (mpfr_zero_p(frac)) break;
        mpfr_ui_div(x, 1UL, frac, MPFR_RNDN);

        mpz_set(p_nm2, p_nm1); mpz_set(p_nm1, p_n);
        mpz_set(q_nm2, q_nm1); mpz_set(q_nm1, q_n);
    }

    if (!found) die("failed to compute warp with Delta_x ≡ 0 (mod 12)");

    mpz_set(delta_x, best_p);
    mpz_set(delta_k, best_q);
    mpfr_set(warp_error, best_err, MPFR_RNDN);

    mpfr_clears(x, ai, frac, err, best_err, tfr, cand_fr, NULL);
    mpz_clears(p_nm2, p_nm1, p_n, q_nm2, q_nm1, q_n,
               cand_p, cand_q, tmp1, tmp2, best_p, best_q, ai_z, t_z, NULL);
}

/*
 * Batch sieve on the local band p = base + 12*j, q = p+2.
 * j ranges over [-band, band].
 */
static void sieve_band(uint8_t *mark, long band, const mpz_t base) {
    size_t width = (size_t)(2 * band + 1);
    memset(mark, 0, width * sizeof(uint8_t));

    for (size_t idx = 0; idx < NSP; ++idx) {
        unsigned long s = SP[idx];
        if (s <= 3) continue;

        unsigned long base_mod = mpz_fdiv_ui(base, s);
        unsigned long step_mod = 12UL % s;

        for (long j = -band; j <= band; ++j) {
            long jm = j % (long)s;
            if (jm < 0) jm += (long)s;
            unsigned long pmod = (base_mod + (unsigned long)jm * step_mod) % s;
            unsigned long qmod = (pmod + 2UL) % s;
            if (pmod == 0UL || qmod == 0UL) {
                mark[(size_t)(j + band)] = 1;
            }
        }
    }
}

static int run_engine(unsigned long target_bits, int rounds, int count,
                      const char *outbase, unsigned long band_radius,
                      unsigned long warp_q_min) {
    mpfr_prec_t prec = (mpfr_prec_t)(target_bits + 4096UL);

    mpfr_t kappa, alpha, tmp, twelve, six, half, two_pow, warp_error;
    mpfr_inits2(prec, kappa, alpha, tmp, twelve, six, half, two_pow, warp_error, NULL);
    mpfr_set_ui(twelve, 12UL, MPFR_RNDN);
    mpfr_set_ui(six, 6UL, MPFR_RNDN);
    mpfr_set_d(half, 0.5, MPFR_RNDN);

    mpfr_set_ui(kappa, 3UL, MPFR_RNDN);
    mpfr_log2(kappa, kappa, MPFR_RNDN);
    mpfr_mul(kappa, kappa, twelve, MPFR_RNDN);
    mpfr_sub_ui(kappa, kappa, 19UL, MPFR_RNDN);

    mpfr_div(alpha, twelve, kappa, MPFR_RNDN);

    mpfr_div(tmp, half, kappa, MPFR_RNDN);
    unsigned long window_half = mpfr_get_ui(tmp, MPFR_RNDD);
    mpfr_div(tmp, six, kappa, MPFR_RNDN);
    unsigned long stride = mpfr_get_ui(tmp, MPFR_RNDD);
    unsigned long window_width = 2UL * window_half + 1UL;

    if (band_radius < window_half) band_radius = window_half;

    mpz_t Delta_k, Delta_x;
    mpz_inits(Delta_k, Delta_x, NULL);
    compute_warp(Delta_k, Delta_x, warp_error, alpha, warp_q_min, prec);

    mpfr_set_ui(two_pow, 1UL, MPFR_RNDN);
    mpfr_mul_2ui(two_pow, two_pow, target_bits - 1UL, MPFR_RNDN);
    mpfr_div(tmp, two_pow, alpha, MPFR_RNDN);

    mpz_t k_rotor, base_proj, cand_p, cand_q;
    mpz_inits(k_rotor, base_proj, cand_p, cand_q, NULL);
    mpfr_get_z(k_rotor, tmp, MPFR_RNDD);

    const unsigned long phase_anchors[2] = {0UL, 6UL};
    const unsigned long columns[2] = {11UL, 5UL};
    const char *labels[2] = {"{11,1}", "{5,7}"};

    uint8_t *mark = malloc((size_t)(2 * band_radius + 1) * sizeof(uint8_t));
    if (!mark) die("malloc failed for sieve band");

    struct timespec ts, te;
    clock_gettime(CLOCK_MONOTONIC, &ts);

    unsigned long epochs = 0;
    int found = 0;

    fprintf(stderr,
            "\n  TWIN PRIME ENGINE v%s\n"
            "  target >= %lu bits\n"
            "  stride=%lu  window=%lu  band=%lu\n",
            VERSION, target_bits, stride, window_width, band_radius);
    gmp_fprintf(stderr, "  Delta_k=%Zd  Delta_x=%Zd\n", Delta_k, Delta_x);
    fprintf(stderr, "  |alpha*Delta_k - Delta_x| = ");
    mpfr_out_str(stderr, 10, 12, warp_error, MPFR_RNDN);
    fprintf(stderr, "\n\n");

    while (found < count) {
        ++epochs;

        for (int col = 0; col < 2 && found < count; ++col) {
            mpz_mul_ui(base_proj, k_rotor, 12UL);
            mpz_add_ui(base_proj, base_proj, phase_anchors[col]);
            mpfr_set_z(tmp, base_proj, MPFR_RNDN);
            mpfr_div(tmp, tmp, kappa, MPFR_RNDN);
            mpfr_get_z(base_proj, tmp, MPFR_RNDD);
            quantize_to_residue_12(base_proj, columns[col]);

            sieve_band(mark, (long)band_radius, base_proj);

            for (long j = -(long)band_radius; j <= (long)band_radius && found < count; ++j) {
                if (mark[(size_t)(j + (long)band_radius)]) continue;

                mpz_set(cand_p, base_proj);
                if (j > 0) mpz_add_ui(cand_p, cand_p, 12UL * (unsigned long)j);
                else if (j < 0) mpz_sub_ui(cand_p, cand_p, 12UL * (unsigned long)(-j));
                mpz_add_ui(cand_q, cand_p, 2UL);

                if (mpz_sizeinbase(cand_p, 2) < target_bits) continue;
                if (!standing_gap_two_null(cand_p, cand_q)) continue;
                if (coherence_numerator(cand_p) != -2) continue;
                if (!prefilter_pair(cand_p, cand_q)) continue;
                if (mpz_probab_prime_p(cand_p, rounds) <= 0) continue;
                if (mpz_probab_prime_p(cand_q, rounds) <= 0) continue;

                clock_gettime(CLOCK_MONOTONIC, &te);
                double elapsed = (double)(te.tv_sec - ts.tv_sec)
                               + (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
                size_t bits = mpz_sizeinbase(cand_p, 2);

                write_pair(outbase, "twin", cand_p, cand_q, bits, elapsed);
                gmp_fprintf(stdout,
                            "\n  twin | %s | %zu-bit | %.6f sec\n"
                            "  C(p) = -1/4 | corridor = 0 | j = %ld\n"
                            "  p = %Zd\n  q = %Zd\n",
                            labels[col], bits, elapsed, j, cand_p, cand_q);
                ++found;
            }
        }

        mpz_add(k_rotor, k_rotor, Delta_k);

        if (epochs % 128UL == 0UL) {
            clock_gettime(CLOCK_MONOTONIC, &te);
            double elapsed = (double)(te.tv_sec - ts.tv_sec)
                           + (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
            gmp_fprintf(stderr,
                        "  [epochs=%lu rotor=%Zd found=%d time=%.1f sec]\r",
                        epochs, k_rotor, found, elapsed);
            fflush(stderr);
        }
    }

    free(mark);
    mpz_clears(Delta_k, Delta_x, k_rotor, base_proj, cand_p, cand_q, NULL);
    mpfr_clears(kappa, alpha, tmp, twelve, six, half, two_pow, warp_error, NULL);
    return 0;
}

static void usage(const char *prog) {
    fprintf(stderr,
            "Usage: %s [-b bits] [-r rounds] [-n count] [-o outbase] [-B band] [-Q min_warp_q]\n",
            prog);
}

int main(int argc, char **argv) {
    unsigned long bits = DEFAULT_BITS;
    int rounds = DEFAULT_ROUNDS;
    int count = DEFAULT_COUNT;
    const char *outbase = DEFAULT_OUT;
    unsigned long band = DEFAULT_BAND;
    unsigned long warp_q_min = DEFAULT_WARP_Q_MIN;

    int opt;
    while ((opt = getopt(argc, argv, "b:r:n:o:B:Q:h")) != -1) {
        switch (opt) {
            case 'b': bits = strtoul(optarg, NULL, 10); break;
            case 'r': rounds = atoi(optarg); break;
            case 'n': count = atoi(optarg); break;
            case 'o': outbase = optarg; break;
            case 'B': band = strtoul(optarg, NULL, 10); break;
            case 'Q': warp_q_min = strtoul(optarg, NULL, 10); break;
            case 'h': usage(argv[0]); return 0;
            default: usage(argv[0]); return 1;
        }
    }

    if (bits < 16UL) bits = 16UL;
    if (rounds < 1) rounds = 1;
    if (count < 1) count = 1;
    if (band < 8UL) band = 8UL;
    if (warp_q_min < 8UL) warp_q_min = 8UL;

    return run_engine(bits, rounds, count, outbase, band, warp_q_min);
}
