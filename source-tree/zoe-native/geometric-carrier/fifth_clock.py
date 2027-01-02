"""Unimodular 3:2 phase carriage, independent local phase, exact RNK energy."""
from fractions import Fraction as F
from math import floor

def rational(s):
    if not isinstance(s, str):
        raise ValueError("phase and energy coordinates are exact rational strings")
    return F(s)

def phase(s):
    winding=floor(s)
    return {"turns":str(s),"winding":winding,"phase":str(s-winding)}

def coordinate(u,v,c):
    # [t,d]^T = [[1,-1],[2,-3]] [u,v]^T, determinant -1.
    t=u-v
    d=2*u-3*v
    w=floor(d+F(1,2))
    delta=d-w
    assert (3*t-d,2*t-d)==(u,v)
    return {"neptune":phase(u),"pluto":phase(v),"charon":phase(c),
            "common":phase(t),"defect":str(d),"defect_winding":w,
            "signed_phase_residual":str(delta),
            "phase_lattice_closed":delta==0,"lift_closed":d==0,
            "returned":[str(3*t-d),str(2*t-d),str(c)]}, delta

def partition(energies,epsilon,delta):
    # Same RNK partition as the existing reciprocal incidence carrier:
    # every energy is inside one positive normalizer, with the explicit
    # null floor separately retained. The phase residual is its own energy.
    if epsilon<=0:raise ValueError("positive RNK null floor")
    if any(e<0 for e in energies):raise ValueError("nonnegative active energy")
    defect=delta**2
    denom=epsilon+defect+sum(energies,F(0))
    active=[e/denom for e in energies]
    null=epsilon/denom
    mismatch=defect/denom
    assert sum(active,F(0))+null+mismatch==1
    return {"denominator":str(denom),"epsilon":str(epsilon),
            "active_energies":list(map(str,energies)),
            "active":list(map(str,active)),
            "phase_residual_energy":str(defect),
            "phase_residual":str(mismatch),"null_floor":str(null),
            "residual":str(null+mismatch),"total":"1"}

def fifth_clock(neptune,pluto,charon,advance,local_advance,energies,epsilon):
    u,v,c,s,l,e=map(rational,(neptune,pluto,charon,advance,local_advance,epsilon))
    if not isinstance(energies,list):raise ValueError("active energies must be an array")
    values=list(map(rational,energies))
    before,d=coordinate(u,v,c)
    after,d2=coordinate(u+3*s,v+2*s,c+l)
    assert d==d2 and before["defect"]==after["defect"]
    # Retrieve the previous address from the actual advanced registers.
    u2,v2,c2=map(F,after["returned"])
    returned=(u2-3*s,v2-2*s,c2-l)
    assert returned==(u,v,c)
    t2=u2-v2
    defect=2*u2-3*v2
    aligned=(3*t2,2*t2,c2)
    assert (aligned[0]-defect,aligned[1]-defect,aligned[2])==(u2,v2,c2)
    return {"basis":[[1,-1],[2,-3]],"determinant":-1,
            "inverse":[[3,-1],[2,-1]],"start":before,"end":after,
            "common_advance":str(s),"local_advance":str(l),
            "inverse_return":list(map(str,returned)),
            "aligned_view":{"coordinates":list(map(str,aligned)),"retained_defect":str(defect),
                            "inverse":list(map(str,(aligned[0]-defect,aligned[1]-defect,aligned[2])))},
            "partition":partition(values,e,d2)}
