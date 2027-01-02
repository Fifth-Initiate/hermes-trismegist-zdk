#!/usr/bin/env python3
"""Exact finite Clifford factor and residual operations from the original phasor source."""
from fractions import Fraction as F
from functools import reduce
from pathlib import Path
import sys
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'integrations'/'magic-punch'))
from colony import MASK

# Two binary phase coordinates. The normalized four-corner Walsh transform
# has the rational unit +1 eigenvector h(a,b)=(-1)^(ab)/2.
H=tuple(tuple(F((-1)**((a&b).bit_count()),2) for b in range(4)) for a in range(4))
h=(F(1,2),F(1,2),F(1,2),F(-1,2))
def W(x):return tuple(sum(a*b for a,b in zip(row,x)) for row in H)
def norm2(x):return sum(t*t for t in x)
assert W(h)==h and norm2(h)==1
def delta(n):return tuple(F(i==n) for i in range(4))
def exact(n):return str(n)
def vec(x):return list(map(exact,x))

def sites(d):
    if type(d)!=int or d<0:raise ValueError("nonnegative depth")
    out=[(0,0)]
    for j in range(d):
        bit=1<<j
        # Previous prefix stays unchanged by the 00 branch.
        out=out+[(r+bit,s) for r,s in out]+[(r+bit,s+bit) for r,s in out]
    assert len(out)==3**d
    return tuple(out)

def card_carrier(mask):
    if type(mask)!=int or not 0<=mask<=MASK:raise ValueError("19-bit inherited selector")
    original=tuple(delta(2*((mask>>i)&1)) for i in range(MASK.bit_length()))
    depth=0
    while 3**depth<len(original):depth+=1
    address=sites(depth)
    # Exact separable embedding: no exponential-size dense array is allocated.
    extension=original+(h,)*(len(address)-len(original))
    spectral=tuple(W(f) for f in extension)
    returned=tuple(W(f) for f in spectral)
    assert returned==extension
    recovered=sum((1 if f==delta(2) else 0)<<i for i,f in enumerate(returned[:len(original)]))
    assert recovered==mask and all(f==h for f in returned[len(original):])
    assert all(norm2(f)==1 for f in extension+spectral)
    assert spectral[:len(original)]==tuple(map(W,original))
    assert spectral[len(original):]==extension[len(original):]
    return {"depth":depth,"sites":len(address),"source_bits":len(original),"reference_factors":len(address)-len(original),
            "selector":mask,"complement":MASK^mask,"returned_selector":recovered,
            "unit_tensor_norm2":"1","logical_dense_dimension":str(4**len(address)),
            "ordered_factors":[{"site":list(a),"corner":vec(b),"walsh":vec(c)} for a,b,c in zip(address,extension,spectral)]}

# Quaternion exact multiplication and inverse conjugation. Unit norm is
# checked rationally, avoiding a numerical phase/address collapse.
def mul(a,b):
    w,x,y,z=a;u,v,s,t=b
    return (w*u-x*v-y*s-z*t,w*v+x*u+y*t-z*s,w*s-x*t+y*u+z*v,w*t+x*s-y*v+z*u)
def conj(a):return (a[0],-a[1],-a[2],-a[3])
def rotate(q,v):
    a=mul(mul(q,(F(0),*v)),conj(q))
    assert a[0]==0
    return a[1:]
def oriented_neighbors(i,j,q,epsilon):
    if type(i)!=int or type(j)!=int:raise ValueError("integer local lattice address")
    if not isinstance(q,list) or len(q)!=4:raise ValueError("four rational quaternion coordinates")
    q=tuple(F(x) for x in q)
    if norm2(q)!=1:raise ValueError("unit quaternion required")
    eps=F(epsilon)
    if eps<0:raise ValueError("nonnegative residual bound")
    origin=rotate(q,(F(i),F(j),F(0)))
    result=[]
    for dx,dy in ((0,0),(-1,0),(0,-1),(1,0),(0,1)):
        u=(F(i+dx),F(j+dy),F(0));x=rotate(q,u)
        residue=rotate(conj(q),x)
        assert residue==u and norm2(x)==norm2(u)
        result.append({"local":[i+dx,j+dy],"world":vec(x),"returned":vec(residue),
                       "local_l1_step":abs(dx)+abs(dy),"within_local_chebyshev_bound":max(map(abs,residue))<=eps})
    # Directional L1/L∞ dual bound is applied in the same rotated coordinate frame.
    return {"origin":vec(origin),"q":vec(q),"epsilon":str(eps),"neighbors":result}

def rotor(q,p,quarter_turns,epsilon):
    """Hamiltonian source's exact quarter-period flow; no floating thresholds."""
    q,p,eps=F(q),F(p),F(epsilon)
    if type(quarter_turns)!=int or eps<0:raise ValueError("integer turns and nonnegative bound")
    start=q,p
    for _ in range(quarter_turns%4):q,p=p,-q
    end=q,p
    for _ in range((-quarter_turns)%4):q,p=p,-q
    assert (q,p)==start
    energy=norm2(start)/2
    assert norm2(end)/2==energy
    assert sum(map(abs,start))==sum(map(abs,end)) and max(map(abs,start))==max(map(abs,end))
    return {"start":vec(start),"end":vec(end),"returned":vec((q,p)),"hamiltonian":str(energy),
            "l1":str(sum(map(abs,end))),"linfinity":str(max(map(abs,end))),"admitted":max(map(abs,end))<=eps}

# Exact reciprocal pair coordinate, shared with the original V17/cockpit torus.
def _address(value):
    if not isinstance(value,str) or not value or len(value)>40000:
        raise ValueError("address must be a bounded decimal or hexadecimal string")
    if value.startswith("0x"):
        if not value[2:] or any(c not in "0123456789abcdefABCDEF" for c in value[2:]):
            raise ValueError("invalid hexadecimal address")
        n=int(value,16)
    else:
        if any(c not in "0123456789" for c in value):
            raise ValueError("invalid decimal address")
        n=0
        for i in range(0,len(value),9):
            ch=value[i:i+9];n=n*10**len(ch)+int(ch)
    if n.bit_length()>131072:raise ValueError("address exceeds carrier width")
    return n

def twin_pair_coordinate(p,q,K,P):
    """Transport the two supplied addresses without rounding or asserting primality."""
    p,q,K,P=map(_address,(p,q,K,P))
    if q-p!=2 or p<3 or (p!=3 and p%12 not in (5,11)):
        raise ValueError("gap-two corridor or the (3,5) seed required")
    if P<=0 or P&(P-1) or not 0<K<P:
        raise ValueError("positive fixed-point coefficient K/P with power-of-two P required")
    def lift(x):
        u,r=divmod(x,6);w,h=divmod(u*K,12*P)
        rail=x%12
        return {"u":hex(u),"rail":rail,"h":hex(h),"w":hex(w),
                "returned":hex(6*u+rail%6)}
    a,b=lift(p),lift(q)
    return {"K":hex(K),"P":hex(P),"first":a,"second":b,
            "reciprocal":{"numerator":hex(p+q),"denominator":hex(p*q)},
            "third_address":hex(q+2),"third_divisible_by_three":(q+2)%3==0,
            "gap":2,"primality_determined":False}
