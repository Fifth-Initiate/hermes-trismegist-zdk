#!/usr/bin/env python3
"""Independent check of twin_finder output files: exact bit width, q = p+2,
no prime divisor <= 72,271, and 40-base Miller-Rabin on p and q."""
import sys, re
def small_primes(n):
    s = bytearray([1])*(n+1); s[0:2] = b'\0\0'
    for i in range(2, int(n**0.5)+1):
        if s[i]: s[i*i::i] = bytearray(len(s[i*i::i]))
    return [i for i in range(n+1) if s[i]]
SP = small_primes(72271); BASES = SP[:40]
def mr(n):
    d, r = n-1, 0
    while d % 2 == 0: d//=2; r+=1
    for a in BASES:
        x = pow(a, d, n)
        if x in (1, n-1): continue
        for _ in range(r-1):
            x = x*x % n
            if x == n-1: break
        else: return False
    return True
for path in sys.argv[1:]:
    t = open(path).read()
    for blk in t.split('PAIR #')[1:]:
        f = dict(re.findall(r'^(\w+):\s*(\S+)', blk, re.M))
        p = int(f.get('p_dec') or f.get('p'), 0) if (f.get('p_dec') or f.get('p')) else int(f['p_hex'], 16)
        q = p + 2; bits = int(f['bits_p'])
        ok = (p.bit_length()==bits and q.bit_length()==bits and all(p%s and q%s for s in SP if s < p) and mr(p) and mr(q))
        print(f"{path}: {bits}-bit col={f.get('column')} pocket72={f.get('pocket72')} p mod 72={p%72} -> {'VERIFIED' if ok else 'FAIL'}")
