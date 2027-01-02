#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <math.h>
#include <gmp.h>
#include <unistd.h>
#include <getopt.h>

#define VERSION "208.1.0-INVARIANT-FORM"

/*
 * TWIN PRIME ENGINE v208.1 - THE INVARIANT GEOMETRIC FORM
 *
 * 1. GENERATOR
 *    kappa = 12*log2(3) - 19.
 *    Stored as a high-precision decimal constant and loaded into GMP fixed-point form.
 *
 * 2. CANTOR CARRIER
 *    x(k) = floor( (12k + v) * 2^L / N_kappa ),
 *    where N_kappa = floor(kappa * 2^L).
 *
 * 3. TRIADIC COHERENCE
 *    For T_p = {p-2, p, p+2},
 *    C(p) = prod epsilon_3(m) * pi(m).
 *    The value is represented exactly as num/8, where num must equal -2 for C(p) = -1/4.
 *
 * 4. STANDING WAVE NULL
 *    The gap-two corridor condition is exact: q = p + 2.
 *    The factor sin(pi|p-q|/2) vanishes identically there.
 *
 * 5. ANTHYPHAIRESIS
 *    Delta_k is obtained from a continued-fraction convergent of 12/kappa.
 *    Delta_x is the corresponding horizontal shear, constrained to preserve 12-residue.
 *
 * Build:
 *   gcc -O3 -march=native -o twin_engine_direct twin_engine_direct_fixed.c -lgmp -lm
 */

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

/*
 * kappa = 12*log2(3) - 19
 * 0.01955000865387417744486732737379810511777289230977272546903185449...
 * This length supports targets far beyond 4096 bits.
 */
static const char *KAPPA_DEC =
"0.0195500086538741774448673273737981051177728923097727254690318544931787335323027502673656990170589057160802913904119341131074660644480347009632898185349509087342738283600734394092969361024470062049205101624981449494802853588174081207879451465051785433830615718767859225532511386064315801076944528192887588397196193896451988135271654437888521450808088487613551340962151353607523743557752417384725679053134656023586552964823841205307341244306208620025337072096693456374475880893002432463010441196713101694346773727808897539258106115717653032149737626645736010733963719041835555714224501253940630139235311695877792302995107124947943737024254199096437730992119919580468178659551491124684903141311011115581438001020023141463474249727250118019673904762608023932834271401966478030414457044346415463372778930245789671888960475859802666035032074635206261307213133879248697996992049837857148452089782854354914947274144561694167401033562741182082094685641113507820375001518433854873223112113872125009513467273126210183566616231115913211263855363929072961816839846677404536211733657022437960855965545628181896691543213047786647987756718475507875552730220801569366450317007943863778347967682705914102943010533673652021378757223073185580847517827573770212202037674463357393255271465877633838199673763520457091972193755506950559977390269921767280958208420529924646508874333897054302118866549978995104079196378595272555511793259217032010884708589596898177099057737243752870005338100031386887073323968822294408822510254107391173806536646132366279239359138265051284012743698375552397634891245823593600801409836111835844223388443148121701279546408594684242739606482071025086777924900783367974059277379612453920771362623389133094016395976219863142056977607947113856343564495760682739625629782920461008114128965921893458700450013424720716704359016478040665581773557479031406907917451221319164488704340983461303945085922935769106590946955736847876985195978276923155750180218696023351036808306053876733637903323541747683518405233442413376297270652823722894029262555977005874935665525778842109353081405411681653303285957044901947608000720112933369011814934807038728872589428489072313242116165023522502410048645301290591658267096865078218526593396231860587040006145581817546697156995388291118745676078781033451160372903605146810388886536";

static void die(const char *msg) {
    fprintf(stderr, "%s\n", msg);
    exit(1);
}

static inline int prefilter(const mpz_t p, const mpz_t q) {
    for (size_t i = 0; i < NSP; ++i) {
        unsigned long s = SP[i];
        if (mpz_cmp_ui(p, s) > 0 && mpz_tdiv_ui(p, s) == 0) return 0;
        if (mpz_cmp_ui(q, s) > 0 && mpz_tdiv_ui(q, s) == 0) return 0;
    }
    return 1;
}

static void write_result(const char *base, const char *dipole,
                         const mpz_t p, const mpz_t q, size_t bits, double sec) {
    char fname[512];
    snprintf(fname, sizeof(fname), "./%s_twin_%zubit.txt", base, bits);
    FILE *fp = fopen(fname, "a");
    if (!fp) return;
    fprintf(fp, "# %zu-bit | Dipole %s | Coherence C(p) = -1/4 | Standing Null | %.6f sec\n",
            bits, dipole, sec);
    gmp_fprintf(fp, "p = %Zd\nq = %Zd\n\n", p, q);
    fclose(fp);
}

/* triadic projection values encoded with denominator 2: {2,-1,-1}/2 */
static int triadic_projection_num(const mpz_t n) {
    unsigned long rem = mpz_fdiv_ui(n, 3UL);
    return (rem == 0UL) ? 2 : -1;
}

static int triadic_denomination_sign(const mpz_t n) {
    if (mpz_cmp_ui(n, 3UL) == 0) return +1;
    if (mpz_divisible_ui_p(n, 3UL)) return -1;
    return +1;
}

/* C(p) = num/8 exactly. For prime centers p > 5 the exact value is -2/8 = -1/4. */
static int evaluate_coherence_numerator(const mpz_t p) {
    mpz_t m_minus, m_plus;
    mpz_inits(m_minus, m_plus, NULL);
    mpz_sub_ui(m_minus, p, 2UL);
    mpz_add_ui(m_plus, p, 2UL);

    int num = 1;
    num *= triadic_denomination_sign(m_minus) * triadic_projection_num(m_minus);
    num *= triadic_denomination_sign(p)       * triadic_projection_num(p);
    num *= triadic_denomination_sign(m_plus)  * triadic_projection_num(m_plus);

    mpz_clears(m_minus, m_plus, NULL);
    return num;
}

/* exact gap-two corridor certificate */
static int standing_gap_two_null(const mpz_t p, const mpz_t q) {
    mpz_t diff;
    mpz_init(diff);
    mpz_sub(diff, q, p);
    int ok = (mpz_cmp_ui(diff, 2UL) == 0);
    mpz_clear(diff);
    return ok;
}

/* nearest residue snap into the admissible rail modulo 12 */
static void quantize_to_rail(mpz_t x, unsigned long target_residue) {
    unsigned long current = mpz_fdiv_ui(x, 12UL);
    long diff = (long)target_residue - (long)current;
    if (diff > 6)  diff -= 12;
    if (diff < -6) diff += 12;
    if (diff > 0) mpz_add_ui(x, x, (unsigned long)diff);
    else if (diff < 0) mpz_sub_ui(x, x, (unsigned long)(-diff));
}

/* kappa fixed-point load: N_kappa = floor(kappa * 2^L) */
static void build_scaled_kappa(mpz_t N_kappa, unsigned long L) {
    const char *s = KAPPA_DEC;
    const char *dot = strchr(s, '.');
    if (!dot) die("KAPPA_DEC missing decimal point");

    size_t frac_len = strlen(dot + 1);
    mpz_t numer, scale, pow2;
    mpz_inits(numer, scale, pow2, NULL);

    char *digits = (char *)malloc(strlen(s));
    if (!digits) die("malloc failed");

    size_t j = 0;
    for (size_t i = 0; s[i]; ++i) {
        if (s[i] != '.') digits[j++] = s[i];
    }
    digits[j] = '\0';

    if (mpz_set_str(numer, digits, 10) != 0) die("failed to parse KAPPA_DEC");
    free(digits);

    mpz_ui_pow_ui(scale, 10UL, (unsigned long)frac_len);
    mpz_ui_pow_ui(pow2, 2UL, L);

    mpz_mul(numer, numer, pow2);
    mpz_fdiv_q(N_kappa, numer, scale);

    mpz_clears(numer, scale, pow2, NULL);
}

/* continued fraction convergent of 12/kappa using long double seed */
static void get_topological_warp(mpz_t delta_k, mpz_t delta_x) {
    long double kappa = 12.0L * (logl(3.0L) / logl(2.0L)) - 19.0L;
    long double alpha = 12.0L / kappa;

    mpz_t p0, p1, p2, q0, q1, q2, a;
    mpz_inits(p0, p1, p2, q0, q1, q2, a, NULL);
    mpz_set_ui(p0, 0); mpz_set_ui(p1, 1);
    mpz_set_ui(q0, 1); mpz_set_ui(q1, 0);

    int found = 0;
    for (int i = 0; i < 128; ++i) {
        long double ai = floorl(alpha);
        mpz_set_ui(a, (unsigned long)ai);

        mpz_mul(p2, a, p1); mpz_add(p2, p2, p0);
        mpz_mul(q2, a, q1); mpz_add(q2, q2, q0);
        mpz_set(p0, p1); mpz_set(p1, p2);
        mpz_set(q0, q1); mpz_set(q1, q2);

        if (mpz_divisible_ui_p(p1, 12UL) && mpz_cmp_ui(q1, 51UL) >= 0) {
            mpz_set(delta_x, p1);
            mpz_set(delta_k, q1);
            found = 1;
            break;
        }

        long double frac = alpha - ai;
        if (fabsl(frac) < 1e-30L) break;
        alpha = 1.0L / frac;
    }

    if (!found) {
        mpz_set(delta_x, p1);
        mpz_set(delta_k, q1);
    }

    mpz_clears(p0, p1, p2, q0, q1, q2, a, NULL);
}

static int execute_invariant_vehicle(unsigned long target_bits, int rounds,
                                     int count, const char *outbase) {
    unsigned long L = target_bits + 4096UL;

    mpz_t N_kappa, k_rotor, Delta_k, Delta_x, x_coord, p, q, temp, base_x;
    mpz_inits(N_kappa, k_rotor, Delta_k, Delta_x, x_coord, p, q, temp, base_x, NULL);

    build_scaled_kappa(N_kappa, L);
    get_topological_warp(Delta_k, Delta_x);

    mpz_ui_pow_ui(base_x, 2UL, target_bits - 1UL);

    /* k_rotor ~ floor(base_x * kappa / 12) using fixed-point N_kappa */
    mpz_mul(temp, base_x, N_kappa);
    mpz_tdiv_q_2exp(temp, temp, L);
    mpz_tdiv_q_ui(k_rotor, temp, 12UL);

    struct timespec ts, te;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    int found = 0;
    double last_log = -1.0;
    unsigned long steps = 0;

    fprintf(stderr, "\n  INVARIANT VEHICLE v%s\n", VERSION);
    fprintf(stderr, "  Target: %lu-bit | Continuous Scaling: 2^%lu\n", target_bits, L);
    gmp_fprintf(stderr, "  Anthyphairetic Warp (Delta_k): %Zd | Shear (Delta_x): %Zd\n\n",
                Delta_k, Delta_x);

    while (found < count) {
        ++steps;

        const unsigned long phases[2]   = {0UL, 6UL};
        const unsigned long residues[2] = {11UL, 5UL};
        const char *labels[2]           = {"{11,1}", "{5,7}"};

        for (int i = 0; i < 2; ++i) {
            /* x(k) = floor((12k + v) * 2^L / N_kappa) */
            mpz_mul_ui(temp, k_rotor, 12UL);
            mpz_add_ui(temp, temp, phases[i]);
            mpz_mul_2exp(temp, temp, L);
            mpz_tdiv_q(x_coord, temp, N_kappa);

            quantize_to_rail(x_coord, residues[i]);

            if (mpz_sizeinbase(x_coord, 2) < target_bits) continue;

            mpz_set(p, x_coord);
            mpz_add_ui(q, p, 2UL);

            if (!standing_gap_two_null(p, q)) continue;
            if (evaluate_coherence_numerator(p) != -2) continue;
            if (!prefilter(p, q)) continue;
            if (mpz_probab_prime_p(p, rounds) <= 0) continue;
            if (mpz_probab_prime_p(q, rounds) <= 0) continue;

            clock_gettime(CLOCK_MONOTONIC, &te);
            double sec = (double)(te.tv_sec - ts.tv_sec)
                       + (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
            size_t bits = mpz_sizeinbase(p, 2);

            write_result(outbase, labels[i], p, q, bits, sec);
            gmp_fprintf(stdout,
                        "\n  ACTUALIZED Locus | %s | %.6f sec\n"
                        "  C(p) = -1/4 | Corridor Null = 0\n"
                        "  p = %Zd\n  q = %Zd\n",
                        labels[i], sec, p, q);

            ++found;
            if (found >= count) break;
        }

        mpz_add(k_rotor, k_rotor, Delta_k);

        clock_gettime(CLOCK_MONOTONIC, &te);
        double cur = (double)(te.tv_sec - ts.tv_sec)
                   + (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
        if (cur - last_log >= 1.0) {
            gmp_fprintf(stderr,
                        "  [Warp Epochs: %lu | Rotor: %Zd | %.1f sec]\r",
                        steps, k_rotor, cur);
            fflush(stderr);
            last_log = cur;
        }
    }

    mpz_clears(N_kappa, k_rotor, Delta_k, Delta_x, x_coord, p, q, temp, base_x, NULL);
    return 0;
}

int main(int argc, char **argv) {
    unsigned long bits = 4096UL;
    int rounds = 25;
    int count = 1;
    const char *outbase = "primes";

    int opt;
    while ((opt = getopt(argc, argv, "b:r:n:o:")) != -1) {
        switch (opt) {
            case 'b': bits = strtoul(optarg, NULL, 10); break;
            case 'r': rounds = atoi(optarg); break;
            case 'n': count = atoi(optarg); break;
            case 'o': outbase = optarg; break;
            default:
                fprintf(stderr,
                        "usage: %s [-b bits] [-r rounds] [-n count] [-o outbase]\n",
                        argv[0]);
                return 2;
        }
    }

    if (bits < 8UL) bits = 8UL;
    if (rounds < 1) rounds = 1;
    if (count < 1) count = 1;

    return execute_invariant_vehicle(bits, rounds, count, outbase);
}
