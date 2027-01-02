#define _POSIX_C_SOURCE 200809L
#include "bigint.h"
#include "lattice.h"

#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <stdbool.h>
#include <string.h>
#include <signal.h>
#include <pthread.h>
#include <unistd.h>
#include <time.h>
#include <stdatomic.h>

/* ---------------- Deterministic PRNG (xoshiro256**) ---------------- */

static uint64_t splitmix64(uint64_t *x) {
    uint64_t z = (*x += 0x9e3779b97f4a7c15ULL);
    z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9ULL;
    z = (z ^ (z >> 27)) * 0x94d049bb133111ebULL;
    return z ^ (z >> 31);
}

typedef struct { uint64_t s[4]; } rng256_t;

static void rng_seed(rng256_t *r, const uint8_t seed[32]) {
    uint64_t acc = 0x243f6a8885a308d3ULL;
    for (int i = 0; i < 4; i++) {
        uint64_t w = 0;
        for (int j = 0; j < 8; j++) w |= ((uint64_t)seed[i * 8 + j]) << (j * 8);
        acc ^= w;
        r->s[i] = splitmix64(&acc);
    }
    if ((r->s[0] | r->s[1] | r->s[2] | r->s[3]) == 0) r->s[0] = 1;
}

static inline uint64_t rotl64(uint64_t x, int k) {
    return (x << k) | (x >> (64 - k));
}

static uint64_t rng_next(rng256_t *r) {
    uint64_t res = rotl64(r->s[1] * 5, 7) * 9;
    uint64_t t = r->s[1] << 17;
    r->s[2] ^= r->s[0];
    r->s[3] ^= r->s[1];
    r->s[1] ^= r->s[2];
    r->s[0] ^= r->s[3];
    r->s[2] ^= t;
    r->s[3] = rotl64(r->s[3], 45);
    return res;
}

/* Fill lower_bound = 2^(bits - 1) + random_offset in [0, 2^(bits - 2)) */
static void build_lower_bound(bn_t *lower, size_t bits, const uint8_t seed[32], bool canonical_zero) {
    bn_zero(lower);
    bn_set_bit(lower, bits - 1);
    if (canonical_zero || bits < 8) return;

    rng256_t rng;
    rng_seed(&rng, seed);

    size_t off_bits = bits - 2;
    size_t nlimbs = (off_bits + 63) / 64;
    bn_t off;
    bn_init(&off, nlimbs);
    for (size_t i = 0; i < nlimbs; i++) {
        off.limbs[i] = rng_next(&rng);
    }
    unsigned rem = (unsigned)(off_bits & 63);
    if (rem > 0) {
        off.limbs[nlimbs - 1] &= ((1ULL << rem) - 1ULL);
    }
    off.len = nlimbs;
    bn_norm(&off);

    bn_add(lower, lower, &off);
    bn_free(&off);
}

/* Parse hex seed into 32-byte digest (returns true if all-zero canonical seed) */
static bool parse_hex_seed(const char *hex, uint8_t out[32], bool *is_zero) {
    memset(out, 0, 32);
    if (hex[0] == '0' && (hex[1] == 'x' || hex[1] == 'X')) hex += 2;
    size_t len = strlen(hex);
    if (len == 0) return false;

    bool all_zero = true;
    uint64_t h[4] = {
        0x6a09e667f3bcc908ULL, 0xbb67ae8584caa73bULL,
        0x3c6ef372fe94f82bULL, 0xa54ff53a5f1d36f1ULL
    };
    for (size_t i = 0; i < len; i++) {
        char c = hex[i];
        uint64_t v;
        if (c >= '0' && c <= '9') v = (uint64_t)(c - '0');
        else if (c >= 'a' && c <= 'f') v = (uint64_t)(c - 'a' + 10);
        else if (c >= 'A' && c <= 'F') v = (uint64_t)(c - 'A' + 10);
        else return false;
        if (v != 0) all_zero = false;
        h[i & 3] = rotl64(h[i & 3] ^ (v + 0x9e3779b97f4a7c15ULL * (i + 1)), 13) * 0xbf58476d1ce4e5b9ULL;
    }
    *is_zero = all_zero;
    if (all_zero) {
        memset(out, 0, 32);
    } else {
        for (int i = 0; i < 4; i++) {
            for (int j = 0; j < 8; j++) out[i * 8 + j] = (uint8_t)(h[i] >> (j * 8));
        }
    }
    return true;
}

static bool read_urandom(uint8_t out[32]) {
    FILE *f = fopen("/dev/urandom", "rb");
    if (!f) return false;
    size_t n = fread(out, 1, 32, f);
    fclose(f);
    return n == 32;
}

static double now_sec(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec + (double)ts.tv_nsec * 1e-9;
}

/* ---------------- Global worker coordination ---------------- */

static volatile sig_atomic_t g_sigint = 0;
static void on_sigint(int sig) { (void)sig; g_sigint = 1; }

typedef struct {
    const lattice_ctx_t *lctx;
    const bn_t *lower_bound;
    size_t bits;
    int num_threads;
    int mr_bases;
    uint64_t max_pairs; /* 0 = unlimited */
    const char *out_path;
    double t_start;

    pthread_mutex_t out_mu;
    FILE *out_fp;

    atomic_uint_fast64_t pairs_found;
    atomic_uint_fast64_t total_ticks;
    atomic_uint_fast64_t total_bus_surv;
    atomic_uint_fast64_t total_mr_p;
    atomic_uint_fast64_t total_mr_q;
    atomic_bool stop;
} shared_state_t;

typedef struct {
    int tid;
    shared_state_t *st;
} worker_arg_t;

static void record_pair(shared_state_t *st, int tid, const lane_t *lane,
                        const bn_t *p, const bn_t *q) {
    uint64_t idx = atomic_fetch_add(&st->pairs_found, 1) + 1;
    if (st->max_pairs > 0 && idx > st->max_pairs) {
        atomic_store(&st->stop, true);
        return;
    }

    char *p_hex = bn_to_hex(p);
    char *q_hex = bn_to_hex(q);
    char *p_dec = bn_to_dec(p);
    char *q_dec = bn_to_dec(q);
    char *j_dec = bn_to_dec(&lane->j);
    double elapsed = now_sec() - st->t_start;
    size_t p_bits = bn_bitlen(p);
    size_t q_bits = bn_bitlen(q);
    const char *col_str = (lane->col == COL_T1) ? "T1" : "T2";

    pthread_mutex_lock(&st->out_mu);
    fprintf(stderr,
            "[FOUND #%llu] bits=(%zu,%zu) col=%s pocket72=%u thread=%d elapsed=%.3fs\n"
            "  p_hex=0x%.32s...%s\n",
            (unsigned long long)idx, p_bits, q_bits, col_str, lane->pocket72,
            tid, elapsed, p_hex, (strlen(p_hex) > 32) ? (p_hex + strlen(p_hex) - 16) : "");

    FILE *fp = st->out_fp ? st->out_fp : stdout;
    fprintf(fp,
            "PAIR #%llu\n"
            "bits_p: %zu\n"
            "bits_q: %zu\n"
            "column: %s\n"
            "pocket72: %u\n"
            "sturmian_j: %s\n"
            "elapsed_sec: %.6f\n"
            "p_hex: 0x%s\n"
            "q_hex: 0x%s\n"
            "p_dec: %s\n"
            "q_dec: %s\n\n",
            (unsigned long long)idx, p_bits, q_bits, col_str, lane->pocket72,
            j_dec, elapsed, p_hex, q_hex, p_dec, q_dec);
    fflush(fp);
    pthread_mutex_unlock(&st->out_mu);

    free(p_hex);
    free(q_hex);
    free(p_dec);
    free(q_dec);
    free(j_dec);

    if (st->max_pairs > 0 && idx >= st->max_pairs) {
        atomic_store(&st->stop, true);
    }
}

static void *worker_main(void *arg) {
    worker_arg_t *wa = (worker_arg_t *)arg;
    shared_state_t *st = wa->st;
    const lattice_ctx_t *lctx = st->lctx;
    int tid = wa->tid;

    /* Disjoint 1-billion-step Sturmian slices per thread */
    const uint64_t SLICE_STRIDE = 1000000000ULL;
    uint64_t j_off = (uint64_t)tid * SLICE_STRIDE;

    lane_t lanes[2];
    lane_init(&lanes[0], lctx, COL_T1, st->lower_bound, j_off);
    lane_init(&lanes[1], lctx, COL_T2, st->lower_bound, j_off);

    size_t max_limbs = (st->bits >> 6) + 4;
    mont_ctx_t mctx;
    mont_init(&mctx, max_limbs);

    bn_t p, q;
    bn_init(&p, max_limbs);
    bn_init(&q, max_limbs);

    uint64_t local_ticks = 0;
    uint64_t local_surv = 0;
    uint64_t turn = 0;

    while (!atomic_load_explicit(&st->stop, memory_order_relaxed) && !g_sigint) {
        lane_t *lane = &lanes[turn & 1];
        turn++;
        local_ticks++;

        if (local_ticks >= 1024ULL) {
            atomic_fetch_add_explicit(&st->total_ticks, local_ticks, memory_order_relaxed);
            local_ticks = 0;
        }

        if (!lane_step_and_filter(lane, lctx)) {
            continue;
        }
        local_surv++;
        /* Flush counters before entering potentially long MR test */
        if (local_ticks > 0) {
            atomic_fetch_add_explicit(&st->total_ticks, local_ticks, memory_order_relaxed);
            local_ticks = 0;
        }
        atomic_fetch_add_explicit(&st->total_bus_surv, local_surv, memory_order_relaxed);
        local_surv = 0;

        /* Materialize exact (p, p+2) only for 7,152-prime bus survivors */
        lane_materialize_pq(lane, &p, &q);
        if (bn_bitlen(&p) != st->bits || bn_bitlen(&q) != st->bits) {
            continue;
        }

        /* Stage 1: Fast single-base Miller-Rabin (base 2) on p */
        atomic_fetch_add_explicit(&st->total_mr_p, 1, memory_order_relaxed);
        mont_set_mod(&mctx, &p);
        if (!mr_test_base(&mctx, &p, 2)) {
            continue;
        }

        /* Stage 2: Fast single-base Miller-Rabin (base 2) on q = p + 2 */
        atomic_fetch_add_explicit(&st->total_mr_q, 1, memory_order_relaxed);
        mont_set_mod(&mctx, &q);
        if (!mr_test_base(&mctx, &q, 2)) {
            continue;
        }

        /* Stage 3: Full multi-base Miller-Rabin verification on BOTH q and p */
        if (!mr_is_probable_prime(&mctx, &q, st->mr_bases)) {
            continue;
        }
        mont_set_mod(&mctx, &p);
        if (!mr_is_probable_prime(&mctx, &p, st->mr_bases)) {
            continue;
        }

        /* Verified twin prime pair! */
        record_pair(st, tid, lane, &p, &q);
    }

    /* Flush remaining counters */
    if (local_ticks > 0) atomic_fetch_add_explicit(&st->total_ticks, local_ticks, memory_order_relaxed);
    if (local_surv > 0) {
        atomic_fetch_add_explicit(&st->total_bus_surv, local_surv, memory_order_relaxed);
    }

    bn_free(&p);
    bn_free(&q);
    mont_free(&mctx);
    lane_free(&lanes[0]);
    lane_free(&lanes[1]);
    return NULL;
}

static void print_usage(const char *prog) {
    fprintf(stderr,
        "Usage: %s [options]\n"
        "  Zero-GMP multi-core twin-prime finder on the 72-pocket (PKM=72) +\n"
        "  7,152-prime (PFLIM=72271) Sturmian comma-drift incremental residue bus.\n\n"
        "Options:\n"
        "  --bits <N>        Exact bit width of p and p+2 (default: 32768)\n"
        "  --threads <T>     Worker threads (default: all CPU cores)\n"
        "  --out <path>      Write verified twin pairs to file (default: stdout)\n"
        "  --seed <hex|auto> Seed for starting offset (0 = canonical 2^(bits-1), default: auto)\n"
        "  --max-pairs <K>   Stop after K twin pairs (0 = unlimited, default: 1)\n"
        "  --mr-bases <R>    Multi-base Miller-Rabin rounds in [7..20] (default: 20)\n"
        "  --help            Show this message\n",
        prog);
}

int main(int argc, char **argv) {
    size_t bits = 32768;
    long ncpu = sysconf(_SC_NPROCESSORS_ONLN);
    int threads = (ncpu > 0) ? (int)ncpu : 4;
    const char *out_path = NULL;
    const char *seed_arg = "auto";
    uint64_t max_pairs = 1;
    int mr_bases = 20;

    for (int i = 1; i < argc; i++) {
        if (strcmp(argv[i], "--bits") == 0 && i + 1 < argc) {
            bits = (size_t)strtoull(argv[++i], NULL, 10);
        } else if (strcmp(argv[i], "--threads") == 0 && i + 1 < argc) {
            threads = atoi(argv[++i]);
        } else if (strcmp(argv[i], "--out") == 0 && i + 1 < argc) {
            out_path = argv[++i];
        } else if (strcmp(argv[i], "--seed") == 0 && i + 1 < argc) {
            seed_arg = argv[++i];
        } else if (strcmp(argv[i], "--max-pairs") == 0 && i + 1 < argc) {
            max_pairs = strtoull(argv[++i], NULL, 10);
        } else if (strcmp(argv[i], "--mr-bases") == 0 && i + 1 < argc) {
            mr_bases = atoi(argv[++i]);
        } else if (strcmp(argv[i], "--help") == 0 || strcmp(argv[i], "-h") == 0) {
            print_usage(argv[0]);
            return 0;
        } else {
            fprintf(stderr, "Unknown option: %s\n", argv[i]);
            print_usage(argv[0]);
            return 1;
        }
    }

    if (bits < 64) {
        fprintf(stderr, "Error: --bits must be >= 64\n");
        return 1;
    }
    if (threads < 1) threads = 1;
    if (mr_bases < 7) mr_bases = 7;
    if (mr_bases > 20) mr_bases = 20;

    uint8_t seed_bytes[32];
    bool canonical_zero = false;
    char seed_hex_disp[65];

    if (strcmp(seed_arg, "auto") == 0) {
        if (!read_urandom(seed_bytes)) {
            fprintf(stderr, "Error: failed to read /dev/urandom\n");
            return 1;
        }
        for (int i = 0; i < 32; i++) sprintf(seed_hex_disp + i * 2, "%02x", seed_bytes[i]);
        seed_hex_disp[64] = '\0';
    } else {
        if (!parse_hex_seed(seed_arg, seed_bytes, &canonical_zero)) {
            fprintf(stderr, "Error: invalid --seed hex value: %s\n", seed_arg);
            return 1;
        }
        if (canonical_zero) {
            snprintf(seed_hex_disp, sizeof(seed_hex_disp), "0 (canonical 2^(bits-1))");
        } else {
            for (int i = 0; i < 32; i++) sprintf(seed_hex_disp + i * 2, "%02x", seed_bytes[i]);
            seed_hex_disp[64] = '\0';
        }
    }

    signal(SIGINT, on_sigint);
    signal(SIGTERM, on_sigint);

    double t0 = now_sec();
    fprintf(stderr,
            "twin_finder (zero-GMP native) | bits=%zu threads=%d mr_bases=%d max_pairs=%llu\n"
            "lattice: PKM=%d PM=%d PFLIM=%d (%d primes) | seed=%s\n",
            bits, threads, mr_bases, (unsigned long long)max_pairs,
            LATTICE_PKM, LATTICE_PM, LATTICE_PFLIM, LATTICE_NPRIMES, seed_hex_disp);

    lattice_ctx_t lctx;
    lattice_ctx_init(&lctx, bits);

    bn_t lower_bound;
    bn_init(&lower_bound, (bits >> 6) + 4);
    build_lower_bound(&lower_bound, bits, seed_bytes, canonical_zero);

    fprintf(stderr, "lattice init: %.3fs (bb=%llu, KP_bits=%zu)\n",
            now_sec() - t0, (unsigned long long)lctx.bb, bn_bitlen(&lctx.KP));

    shared_state_t st;
    memset(&st, 0, sizeof(st));
    st.lctx = &lctx;
    st.lower_bound = &lower_bound;
    st.bits = bits;
    st.num_threads = threads;
    st.mr_bases = mr_bases;
    st.max_pairs = max_pairs;
    st.out_path = out_path;
    st.t_start = now_sec();
    pthread_mutex_init(&st.out_mu, NULL);
    atomic_init(&st.pairs_found, 0);
    atomic_init(&st.total_ticks, 0);
    atomic_init(&st.total_bus_surv, 0);
    atomic_init(&st.total_mr_p, 0);
    atomic_init(&st.total_mr_q, 0);
    atomic_init(&st.stop, false);

    if (out_path) {
        st.out_fp = fopen(out_path, "a");
        if (!st.out_fp) {
            perror("fopen --out");
            bn_free(&lower_bound);
            lattice_ctx_free(&lctx);
            return 1;
        }
    }

    pthread_t *tids = (pthread_t *)malloc((size_t)threads * sizeof(pthread_t));
    worker_arg_t *wargs = (worker_arg_t *)malloc((size_t)threads * sizeof(worker_arg_t));

    for (int i = 0; i < threads; i++) {
        wargs[i].tid = i;
        wargs[i].st = &st;
        pthread_create(&tids[i], NULL, worker_main, &wargs[i]);
    }

    /* Lightweight status reporter every 5s while running */
    double last_report = now_sec();
    while (!atomic_load(&st.stop) && !g_sigint) {
        struct timespec slp = {0, 100000000L}; /* 100ms */
        nanosleep(&slp, NULL);
        double now = now_sec();
        if (now - last_report >= 5.0) {
            double dt = now - st.t_start;
            uint64_t ticks = atomic_load(&st.total_ticks);
            uint64_t surv  = atomic_load(&st.total_bus_surv);
            uint64_t mrp   = atomic_load(&st.total_mr_p);
            uint64_t mrq   = atomic_load(&st.total_mr_q);
            uint64_t pairs = atomic_load(&st.pairs_found);
            fprintf(stderr,
                    "[status %.1fs] ticks=%llu (%.0f/s) bus_surv=%llu mr_p=%llu mr_q=%llu pairs=%llu\n",
                    dt, (unsigned long long)ticks, (double)ticks / dt,
                    (unsigned long long)surv, (unsigned long long)mrp,
                    (unsigned long long)mrq, (unsigned long long)pairs);
            last_report = now;
        }
    }

    for (int i = 0; i < threads; i++) {
        pthread_join(tids[i], NULL);
    }

    double total_dt = now_sec() - st.t_start;
    fprintf(stderr,
            "done in %.3fs | ticks=%llu bus_surv=%llu mr_p=%llu mr_q=%llu pairs=%llu\n",
            total_dt,
            (unsigned long long)atomic_load(&st.total_ticks),
            (unsigned long long)atomic_load(&st.total_bus_surv),
            (unsigned long long)atomic_load(&st.total_mr_p),
            (unsigned long long)atomic_load(&st.total_mr_q),
            (unsigned long long)atomic_load(&st.pairs_found));

    if (st.out_fp) fclose(st.out_fp);
    pthread_mutex_destroy(&st.out_mu);
    free(tids);
    free(wargs);
    bn_free(&lower_bound);
    lattice_ctx_free(&lctx);
    return 0;
}
