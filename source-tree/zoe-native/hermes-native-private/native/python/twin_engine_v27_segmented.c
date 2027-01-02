#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <stdint.h>
#include <getopt.h>
#include <gmp.h>
#include <unistd.h>

#define VERSION "27.1.0-SEGMENTED-CERT-GATE"
#define DEFAULT_BITS   4096UL
#define DEFAULT_ROUNDS 25
#define DEFAULT_COUNT  1
#define DEFAULT_OUT    "primes"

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

/* kappa = 12*log2(3) - 19 */
static const char *KAPPA_DEC =
"0.0195500086538741774448673273737981051177728923097727254690318544931787335323027502673656990170589057160802913904119341131074660644480347009632898185349509087342738283600734394092969361024470062049205101624981449494802853588174081207879451465051785433830615718767859225532511386064315801076944528192887588397196193896451988135271654437888521450808088487613551340962151353607523743557752417384725679053134656023586552964823841205307341244306208620025337072096693456374475880893002432463010441196713101694346773727808897539258106115717653032149737626645736010733963719041835555714224501253940630139235311695877792302995107124947943737024254199096437730992119919580468178659551491124684903141311011115581438001020023141463474249727250118019673904762608023932834271401966478030414457044346415463372778930245789671888960475859802666035032074635206261307213133879248697996992049837857148452089782854354914947274144561694167401033562741182082094685641113507820375001518433854873223112113872125009513467273126210183566616231115913211263855363929072961816839846677404536211733657022437960855965545628181896691543213047786647987756718475507875552730220801569366450317007943863778347967682705914102943010533673652021378757223073185580847517827573770212202037674463357393255271465877633838199673763520457091972193755506950559977390269921767280958208420529924646508874333897054302118866549978995104079196378595272555511793259217032010884708589596898177099057737243752870005338100031386887073323968822294408822510254107391173806536646132366279239359138265051284012743698375552397634891245823593600801409836111835844223388443148121701279546408594684242739606482071025086777924900783367974059277379612453920771362623389133094016395976219863142056977607947113856343564495760682739625629782920461008114128965921893458700450013424720716704359016478040665581773557479031406907917451221319164488704340983461303945085922935769106590946955736847876985195978276923155750180218696023351036808306053876733637903323541747683518405233442413376297270652823722894029262555977005874935665525778842109353081405411681653303285957044901947608000720112933369011814934807038728872589428489072313242116165023522502410048645301290591658267096865078218526593396231860587040006145581817546697156995388291118745676078781033451160372903605146810388886536";

static void build_scaled_decimal(mpz_t out, const char *dec, unsigned long bits) {
    const char *dot = strchr(dec, '.');
    size_t frac_len = strlen(dot + 1);
    char *digits = (char*)malloc(strlen(dec));
    if (!digits) exit(1);
    size_t j = 0;
    for (size_t i = 0; dec[i]; ++i) if (dec[i] != '.') digits[j++] = dec[i];
    digits[j] = '\0';

    mpz_t numer, denom;
    mpz_inits(numer, denom, NULL);
    mpz_set_str(numer, digits, 10);
    mpz_ui_pow_ui(denom, 10UL, (unsigned long)frac_len);
    mpz_mul_2exp(numer, numer, bits);
    mpz_fdiv_q(out, numer, denom);
    mpz_clears(numer, denom, NULL);
    free(digits);
}

/* Exact factored residue-mask counterpart of the original prefilter.
 * p = 6*n-1, q=6*n+1; for every odd prime s>3, forbidden
 * n residues are +6^{-1} and -6^{-1} modulo s.
 * No geometric approximation or floating-point phase is involved.
 */
static unsigned long inv6mod(unsigned long s) {
    for (unsigned long v=1; v<s; ++v)
        if ((6UL*v)%s==1UL) return v;
    abort();
    return 0;
}
static unsigned long inverses[NSP];
static void init_factored_sieve(void) {
    for (size_t i=0;i<NSP;++i) inverses[i]=inv6mod(SP[i]);
}
static void sieve_window(uint8_t *mark, unsigned long width, const mpz_t n) {
    memset(mark,0,width);
    for (size_t i=0;i<NSP;++i) {
        const unsigned long s=SP[i];
        const unsigned long inverse=inverses[i];
        const unsigned long n_mod=mpz_fdiv_ui(n,s);
        const unsigned long r1=(inverse+s-n_mod)%s;
        const unsigned long r2=((s-inverse)+s-n_mod)%s;
        for (unsigned long j=r1;j<width;j+=s) mark[j]=1;
        for (unsigned long j=r2;j<width;j+=s) mark[j]=1;
    }
}
static inline int prefilter_one(const mpz_t n) {
    for (size_t i = 0; i < NSP; ++i) {
        unsigned long s = SP[i];
        if (mpz_cmp_ui(n, s) > 0 && mpz_tdiv_ui(n, s) == 0) return 0;
    }
    return 1;
}

static inline int prefilter_pair(const mpz_t p, const mpz_t q) {
    return prefilter_one(p) && prefilter_one(q);
}

static void write_pair(const char *base, const char *tag,
                       const mpz_t a, const mpz_t b,
                       size_t bits, unsigned long gap, double sec) {
    char fname[512];
    snprintf(fname, sizeof(fname), "./%s_%s_%zubit.txt", base, tag, bits);
    FILE *fp = fopen(fname, "a");
    if (!fp) {
        snprintf(fname, sizeof(fname), "/tmp/%s_%s_%zubit.txt", base, tag, bits);
        fp = fopen(fname, "a");
    }
    if (!fp) return;
    fprintf(fp, "# %zu-bit | gap=%lu | %.6f sec\n", bits, gap, sec);
    gmp_fprintf(fp, "p = %Zd\nq = %Zd\n\n", a, b);
    fflush(fp);
    fsync(fileno(fp));
    fclose(fp);
}

/* exact numerator for coherence = num/8 */
static int triadic_projection_num(const mpz_t n) {
    unsigned long rem = mpz_fdiv_ui(n, 3UL);
    return rem == 0UL ? 2 : -1;
}

static int triadic_denomination_sign(const mpz_t n) {
    if (mpz_cmp_ui(n, 3UL) == 0) return +1;
    if (mpz_divisible_ui_p(n, 3UL)) return -1;
    return +1;
}

static int coherence_num_centered(const mpz_t center) {
    mpz_t a, c;
    mpz_inits(a, c, NULL);
    mpz_sub_ui(a, center, 2UL);
    mpz_add_ui(c, center, 2UL);
    int num = 1;
    num *= triadic_denomination_sign(a)      * triadic_projection_num(a);
    num *= triadic_denomination_sign(center) * triadic_projection_num(center);
    num *= triadic_denomination_sign(c)      * triadic_projection_num(c);
    mpz_clears(a, c, NULL);
    return num;
}

static void compute_delta_k(mpz_t Delta_k, mpz_t Delta_x, const mpz_t kappa_scaled, unsigned long L) {
    mpz_t num, den, prod, tmp;
    mpz_inits(num, den, prod, tmp, NULL);
    mpz_ui_pow_ui(den, 2UL, L);
    mpz_mul_ui(num, den, 12UL);              /* 12 * 2^L */

    /* Delta_k = round((12*2^L)/kappa_scaled) */
    mpz_fdiv_q(Delta_k, num, kappa_scaled);
    mpz_mul(tmp, Delta_k, kappa_scaled);
    mpz_mul_ui(prod, num, 1UL);
    mpz_sub(prod, prod, tmp);                /* remainder after floor */
    mpz_mul_ui(prod, prod, 2UL);
    if (mpz_cmp(prod, kappa_scaled) >= 0) mpz_add_ui(Delta_k, Delta_k, 1UL);

    /* Delta_x = nearest multiple of 12 to Delta_k * kappa */
    mpz_mul(prod, Delta_k, kappa_scaled);    /* scaled */
    mpz_fdiv_q(tmp, prod, den);              /* floor(real) */
    mpz_tdiv_q_ui(Delta_x, tmp, 12UL);
    mpz_mul_ui(Delta_x, Delta_x, 12UL);
    mpz_add_ui(tmp, Delta_x, 12UL);
    if (mpz_cmp_ui(tmp, 0UL) > 0) {
        mpz_t d0, d1;
        mpz_inits(d0, d1, NULL);
        mpz_sub(d0, tmp, tmp);               /* reset */
        mpz_sub(d0, tmp, tmp);               /* harmless */
        mpz_sub(d0, tmp, tmp);               /* harmless */
        mpz_set(d0, prod);
        mpz_submul(d0, Delta_x, den);
        mpz_set(d1, prod);
        mpz_submul(d1, tmp, den);
        if (mpz_sgn(d0) < 0) mpz_neg(d0, d0);
        if (mpz_sgn(d1) < 0) mpz_neg(d1, d1);
        if (mpz_cmp(d1, d0) < 0) mpz_set(Delta_x, tmp);
        mpz_clears(d0, d1, NULL);
    }

    mpz_clears(num, den, prod, tmp, NULL);
}

static void add_phase(mpz_t phase_scaled, const mpz_t delta_scaled, const mpz_t mod_scaled) {
    mpz_add(phase_scaled, phase_scaled, delta_scaled);
    mpz_fdiv_r(phase_scaled, phase_scaled, mod_scaled);
}

static void jump_phase(mpz_t phase_scaled, const mpz_t kappa_scaled, const mpz_t mod_scaled,
                       unsigned long jump) {
    mpz_t step;
    mpz_init(step);
    mpz_mul_ui(step, kappa_scaled, jump);
    add_phase(phase_scaled, step, mod_scaled);
    mpz_clear(step);
}

static void nearest_window_jump(mpz_t jump_out,
                                const mpz_t phase_scaled,
                                const mpz_t kappa_scaled,
                                const mpz_t scale2L,
                                const mpz_t mod12scaled,
                                unsigned long window_half) {
    mpz_t target5, target11, d5, d11;
    mpz_inits(target5, target11, d5, d11, NULL);
    mpz_mul_ui(target5, scale2L, 5UL);
    mpz_mul_ui(target11, scale2L, 11UL);

    mpz_sub(d5, target5, phase_scaled);
    mpz_fdiv_r(d5, d5, mod12scaled);
    mpz_sub(d11, target11, phase_scaled);
    mpz_fdiv_r(d11, d11, mod12scaled);

    if (mpz_cmp(d11, d5) < 0) mpz_set(d5, d11);
    mpz_fdiv_q(jump_out, d5, kappa_scaled);
    if (mpz_cmp_ui(jump_out, window_half) > 0) mpz_sub_ui(jump_out, jump_out, window_half);

    mpz_clears(target5, target11, d5, d11, NULL);
}

static int run_walk(unsigned long target_bits, int rounds, int want, const char *outbase) {
    unsigned long L = target_bits + 4096UL;

    mpz_t scale2L, mod12scaled, kappa_scaled, Delta_k, Delta_x;
    mpz_inits(scale2L, mod12scaled, kappa_scaled, Delta_k, Delta_x, NULL);
    mpz_ui_pow_ui(scale2L, 2UL, L);
    mpz_mul_ui(mod12scaled, scale2L, 12UL);
    build_scaled_decimal(kappa_scaled, KAPPA_DEC, L);
    compute_delta_k(Delta_k, Delta_x, kappa_scaled, L);

    unsigned long stride = mpz_get_ui(Delta_k) / 2UL;
    if (stride == 0UL) stride = 1UL;

    mpz_t half_scaled;
    mpz_init(half_scaled);
    mpz_ui_pow_ui(half_scaled, 2UL, L - 1UL);      /* 0.5 * 2^L */
    mpz_t wh;
    mpz_init(wh);
    mpz_fdiv_q(wh, half_scaled, kappa_scaled);
    unsigned long window_half = mpz_get_ui(wh);
    if (window_half < 2UL) window_half = 2UL;
    unsigned long window_width = 2UL * window_half;

    mpz_t n, base, six, phase_scaled, jump, p, q;
    mpz_inits(n, base, six, phase_scaled, jump, p, q, NULL);
    mpz_set_ui(six, 6UL);
    mpz_ui_pow_ui(base, 2UL, target_bits - 1UL);
    mpz_cdiv_q(n, base, six);

    /* phase = (n * kappa) mod 12 */
    mpz_mul(phase_scaled, n, kappa_scaled);
    mpz_fdiv_r(phase_scaled, phase_scaled, mod12scaled);

    nearest_window_jump(jump, phase_scaled, kappa_scaled, scale2L, mod12scaled, window_half);
    unsigned long jump_ul = mpz_get_ui(jump);
    mpz_add_ui(n, n, jump_ul);
    jump_phase(phase_scaled, kappa_scaled, mod12scaled, jump_ul);

    mpz_mul(p, n, six);
    mpz_sub_ui(p, p, 1UL);
    mpz_add_ui(q, p, 2UL);

    struct timespec ts, te;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    int found = 0;
    double last_log = -1.0;
    unsigned long windows = 0;

    fprintf(stderr,
            "\n  TWIN PRIME ENGINE v%s\n"
            "  Target: >=%lu-bit | Rounds: %d | Want: %d twin(s)\n",
            VERSION, target_bits, rounds, want);
    gmp_fprintf(stderr,
            "  kappa_scaled bits=%lu\n"
            "  Delta_k=%Zd | Delta_x=%Zd\n",
            mpz_sizeinbase(kappa_scaled, 2), Delta_k, Delta_x);
    fprintf(stderr,
            "  stride=%lu | window=%lu\n\n",
            stride, window_width);

    init_factored_sieve();
    uint8_t *mask=calloc(window_width,sizeof(uint8_t));
    if (!mask) abort();
    unsigned long long filtered=0, tested=0;
    while (found < want) {
        ++windows;
        sieve_window(mask,window_width,n);

        for (unsigned long w = 0; w < window_width; ++w) {
            if (mpz_sizeinbase(p, 2) >= target_bits) {
                unsigned long r = mpz_fdiv_ui(p, 12UL);
                if (!mask[w] && (r == 5UL || r == 11UL)) {
                    /* Cross-check: the factored sieve is exactly the original gate. */
                    if (!prefilter_pair(p,q)) abort();
                    ++filtered;
                    /* basepoint coherence on T_p = {p-2,p,p+2} */
                    int coh = coherence_num_centered(p);

                    if (coh == -2) ++tested;
                    if (coh == -2 && mpz_probab_prime_p(p, rounds) > 0 && mpz_probab_prime_p(q, rounds) > 0) {
                        clock_gettime(CLOCK_MONOTONIC, &te);
                        double elapsed = (double)(te.tv_sec - ts.tv_sec) +
                                         (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
                        size_t bits = mpz_sizeinbase(p, 2);
                        write_pair(outbase, "twin", p, q, bits, 2UL, elapsed);
                        gmp_fprintf(stdout,
                                    "\n  twin | %zu-bit | gap=2 | %.6f sec\n"
                                    "  rail={%lu,%lu} | centered coherence=-1/4\n"
                                    "  p = %Zd\n"
                                    "  q = %Zd\n",
                                    bits, elapsed, r, (r + 2UL) % 12UL, p, q);
                        ++found;
                        if (found >= want) break;
                    }
                }
            }

            mpz_add_ui(n, n, 1UL);
            mpz_add_ui(p, p, 6UL);
            mpz_add_ui(q, q, 6UL);
            add_phase(phase_scaled, kappa_scaled, mod12scaled);
        }
        if (found >= want) break;

        unsigned long tail = stride > window_width ? stride - window_width : 1UL;
        mpz_add_ui(n, n, tail);
        mpz_addmul_ui(p, six, tail);
        mpz_addmul_ui(q, six, tail);
        jump_phase(phase_scaled, kappa_scaled, mod12scaled, tail);

        clock_gettime(CLOCK_MONOTONIC, &te);
        double elapsed = (double)(te.tv_sec - ts.tv_sec) +
                         (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
        if (elapsed - last_log >= 1.0) {
            fprintf(stderr, "  [windows=%lu | elapsed=%.1f sec]\r", windows, elapsed);
            fflush(stderr);
            last_log = elapsed;
        }
    }

    clock_gettime(CLOCK_MONOTONIC, &te);
    double total = (double)(te.tv_sec - ts.tv_sec) +
                   (double)(te.tv_nsec - ts.tv_nsec) * 1e-9;
    fprintf(stderr, "\n  Done: %lu windows | %.6f sec total | sieve_survivors=%llu | probable_prime_tests=%llu\n", windows, total, filtered, tested);
    free(mask);

    mpz_clears(scale2L, mod12scaled, kappa_scaled, Delta_k, Delta_x, half_scaled, wh,
               n, base, six, phase_scaled, jump, p, q, NULL);
    return 0;
}

static void usage(const char *prog) {
    fprintf(stderr,
        "Twin Prime Engine v%s\n"
        "Usage: %s [options]\n"
        "  -b BITS    minimum bit width (default: %lu)\n"
        "  -r ROUNDS  Miller-Rabin rounds (default: %d)\n"
        "  -n COUNT   twin pairs to find (default: %d)\n"
        "  -o BASE    output file basename (default: %s)\n"
        "  -h         help\n",
        VERSION, prog, DEFAULT_BITS, DEFAULT_ROUNDS, DEFAULT_COUNT, DEFAULT_OUT);
}

int main(int argc, char **argv) {
    unsigned long bits = DEFAULT_BITS;
    int rounds = DEFAULT_ROUNDS;
    int count = DEFAULT_COUNT;
    const char *outbase = DEFAULT_OUT;

    int opt;
    while ((opt = getopt(argc, argv, "b:r:n:o:h")) != -1) {
        switch (opt) {
            case 'b': bits = strtoul(optarg, NULL, 10); break;
            case 'r': rounds = atoi(optarg); break;
            case 'n': count = atoi(optarg); break;
            case 'o': outbase = optarg; break;
            case 'h': usage(argv[0]); return 0;
            default: usage(argv[0]); return 1;
        }
    }

    if (bits < 16UL) { fprintf(stderr, "ERROR: minimum 16 bits\n"); return 1; }
    if (rounds < 1) rounds = 1;
    if (count < 1) count = 1;

    return run_walk(bits, rounds, count, outbase);
}
