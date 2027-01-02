"""The Grain / Eigenomy: exact emission, dated refinement and common-zero recovery.
Source: eigenomy.pdf §§4,6,8; draft1_the_grain (3).pdf §3.
All amounts are rational, in the caller's declared unit; no currency is minted.
"""
from fractions import Fraction
import json
from pathlib import Path
from math import comb


def rational(x):
    if isinstance(x, (bool, float)):
        raise ValueError('Use integers or exact decimal/fraction strings')
    return Fraction(x)


def emit(amount):
    b = rational(amount)
    if b < 0:
        raise ValueError('Emission must be nonnegative')
    return {'emitted': str(b), 'emitter': str(9*b/10), 'tithe': str(b/10)}


def refine(c, weights=('1/2','1/2')):
    c = tuple(map(rational,c)); a = tuple(map(rational,weights))
    if not c or not a or any(x < 0 for x in a) or sum(a) != 1:
        raise ValueError('A nonempty vector and nonnegative unit-sum weights are required')
    return tuple(x*w for x in c for w in a)


def coarsen(values, width):
    if type(width) is not int or width < 1 or len(values)%width:
        raise ValueError('Refinement width must divide the number of cells')
    v = tuple(map(rational, values))
    return tuple(sum(v[k:k+width],Fraction(0)) for k in range(0,len(v),width))


def half_turn_jet(c):
    """Polynomial coordinate q=e^(z/(2N)); F=(1+q)/2 Σ c_k q^(2k).
    Return exact Taylor coefficients of F at q=-1, i.e. derivatives / factorial.
    F(-1)=0, with the remaining jet encoding the whole vector.
    """
    d=refine(c)
    return tuple(sum((d[k]*comb(k,j)*(-1)**(k-j) for k in range(j,len(d))),Fraction(0)) for j in range(len(d)))


def recover_jet(jet):
    """Undo the coordinate translation q+1 and the balanced two-cell refinement."""
    j=tuple(map(rational,jet))
    if not j or len(j)%2 or j[0]:
        raise ValueError('A balanced-refinement half-turn jet is required')
    d=tuple(sum((j[k]*comb(k,i) for k in range(i,len(j))),Fraction(0)) for i in range(len(j)))
    if any(d[k]!=d[k+1] for k in range(0,len(d),2)):
        raise ValueError('Jet is outside the balanced refinement image')
    return coarsen(d,2)


def transport_source_emission():
    config=json.loads(Path(__file__).with_name('config.json').read_text(), parse_float=str)
    rows=config['prepositions']
    values=tuple(rational(r['s']) for r in rows)
    refined=refine(values)
    jet=half_turn_jet(values)
    restored=recover_jet(jet)
    return {'source':config['provenance'], 'unit':'source coefficient (not money or energy)',
            'labels':[r['name'] for r in rows], 'source_vector':[str(x) for x in values],
            'refinement':[str(x) for x in refined], 'half_turn_jet':[str(x) for x in jet],
            'recovered':[str(x) for x in restored], 'total':str(sum(restored)),
            'allocation_in_declared_unit':emit(sum(restored))}

if __name__=='__main__':
    print(json.dumps(transport_source_emission(),indent=2))
