"""Exact signed-phase addressing of the September 26 torsion-prime register.
The address transform is reversible. It is not itself a source of secret entropy.
An independently uniform single-use residue is required for the one-time mask.
"""
from math import prod
from secrets import randbelow

PRIMES=(2,3,5,7,11)
HALF=prod(PRIMES)
PERIOD=2*HALF
COEFFICIENTS=tuple((HALF//p)*pow(HALF//p,-1,p) for p in PRIMES)

def _canonical(values):
    r=tuple(values)
    if len(r)!=len(PRIMES) or any(type(a) is not int or not 0<=a<2*p for a,p in zip(r,PRIMES)):
        raise ValueError('five canonical signed residues required')
    if len({a%2 for a in r})!=1:
        raise ValueError('incompatible shared parity')
    return r

def address(n):
    if type(n) is not int: raise TypeError('integer address required')
    return tuple(n%(2*p) for p in PRIMES)

def recover(r):
    r=_canonical(r);e=r[0]%2
    k=sum(c*((a-e)//2) for c,a in zip(COEFFICIENTS,r))%HALF
    return 2*k+e

def transport(a,b):
    a,b=_canonical(a),_canonical(b)
    return tuple((x+y)%(2*p) for x,y,p in zip(a,b,PRIMES))

def inverse(a):
    a=_canonical(a)
    return tuple((-x)%(2*p) for x,p in zip(a,PRIMES))

def conceal(symbol,mask):
    if type(symbol) is not int or not 0<=symbol<PERIOD: raise ValueError('symbol out of address domain')
    if type(mask) is not int or not 0<=mask<PERIOD: raise ValueError('mask out of address domain')
    return transport(address(symbol),address(mask))

def reveal(cipher,mask):
    if type(mask) is not int or not 0<=mask<PERIOD: raise ValueError('mask out of address domain')
    return recover(transport(cipher,inverse(address(mask))))

def new_single_use_mask():return randbelow(PERIOD)

if __name__=='__main__':
    # public arithmetic witness, not a secret or a key-generation recommendation
    m,k=97,1009;c=conceal(m,k)
    print({'period':PERIOD,'crt_coefficients':COEFFICIENTS,'symbol':m,'public_witness_mask':k,'carried_phase':c,'returned_symbol':reveal(c,k)})
