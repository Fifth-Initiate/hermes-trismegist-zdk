"""Source-grounded UPLF transport. Python 3.10+, standard library only."""
import argparse
import cmath
import json
import math
import re
import struct
from decimal import Decimal, localcontext
from fractions import Fraction
from pathlib import Path

CONFIG = json.loads(Path(__file__).with_name('config.json').read_text())
PREPOSITIONS = {r['name'].lower():i for i,r in enumerate(CONFIG['prepositions'],1)}
W = Fraction(3**12, 2**19)
PHI = (1 + math.sqrt(5))/2
ORDER = ('up', 'down', 'cyclic', 'orthogonal')


def kappa(precision=60):
    with localcontext() as ctx:
        ctx.prec = precision
        return 12*Decimal(3).ln()/Decimal(2).ln()-19


def real_finite(value, name):
    if isinstance(value, bool) or not isinstance(value, (int,float)) or not math.isfinite(value):
        raise ValueError(f'{name} requires a finite real number')
    return value


def resonance(z, p):
    real_finite(z,'z'); real_finite(p,'p')
    if p <= 0: raise ValueError('p requires a positive period')
    # Exact integer/half-period nodes; prevents roundoff from hiding poles.
    if (2*z) % p == 0: return 0.0
    return math.sin(2*math.pi*z/p)*math.cos(math.pi*z/p)*math.sin(2*math.pi*(z%p)/p)


def step(k, table='core'):
    if type(k) is not int or not 1 <= k <= 22: raise ValueError('step requires an integer from 1 through 22')
    if table == 'core': return CONFIG['prepositions'][k-1]['s']
    if table == 'binary': return CONFIG['binary_steps'][k-1]
    raise ValueError('table requires core or binary')


def factors(z=.5,p=2,k=1,table='core',profile='trig-reciprocal'):
    """Three explicit source variants; coordinates stay fixed during composition.

    trig-reciprocal: declared dynamics in weight module and boot config.
    geometric-reciprocal: boot transport_validations.apply_transport_path.
    trig-phase-inverse: boot functions.apply_transport_path (unscaled there).
    """
    r=resonance(z,p); s=step(k,table)
    if profile == 'geometric-reciprocal':
        if type(p) is not int: raise ValueError('geometric profile requires integer p')
        r=sum(z**j for j in range(p))
    elif profile not in ('trig-reciprocal','trig-phase-inverse'):
        raise ValueError('unrecognized profile')
    phase=cmath.exp(2j*math.pi*z/p)
    if profile == 'trig-phase-inverse':
        s=1.0
        orthogonal=phase.conjugate()
    else:
        if abs(r) <= 1e-14: raise ValueError('reciprocal path singular or numerically unresolved at this coordinate')
        orthogonal=1/r
    return {'up':r*PHI**p*s,'down':r*PHI**(-p)*s,'cyclic':phase*s,'orthogonal':orthogonal*s}


def traverse(value=1,z=.5,p=2,k=1,table='core',profile='trig-reciprocal'):
    value=complex(value)
    if not (math.isfinite(value.real) and math.isfinite(value.imag)):raise ValueError('finite input required')
    f=factors(z,p,k,table,profile); state=value; trace=[]
    for name in ORDER:
        before=state;state*=f[name]
        if not (math.isfinite(state.real) and math.isfinite(state.imag)):raise ValueError('transport overflow')
        trace.append({'path':name,'input':before,'factor':f[name],'output':state})
    multiplier=math.prod(f.values())
    return {'profile':profile,'table':table,'coordinate_policy':'fixed z,p,k; sequential state multiplication',
            'trace':trace,'output':state,'multiplier':multiplier,'closure_residual':abs(multiplier-1),
            'unity_verified':abs(multiplier-1)<1e-12}


def sentence(text,**kwargs):
    """Preserve input and token spans; apply each recognized step in order."""
    state=complex(1);events=[]
    for m in re.finditer(r'\b[^\W\d_]+\b',text,re.UNICODE):
        k=PREPOSITIONS.get(m.group().lower())
        if k is None:continue
        result=traverse(state,k=k,**kwargs);state=result['output']
        events.append({'token':m.group(),'span':[m.start(),m.end()],'step':k,'result':result})
    return {'text':text,'transports':events,'output':state}


def mantissa(value):
    return format(int.from_bytes(struct.pack('!d',value),'big'),'064b')[12:62]


def binary_transport(x,prime):
    if str(prime) not in CONFIG['legacy_bindings']:raise ValueError('unsupported binding prime')
    r=resonance(x,prime);binding=CONFIG['legacy_bindings'][str(prime)]
    expected=resonance(.5,prime)
    return {'prime':prime,'resonance':r,'pattern':mantissa(r),'binding':binding,
            'binding_pattern':mantissa(binding),'binding_verified':math.isclose(binding,expected,rel_tol=0,abs_tol=1e-15),
            'legacy_pattern_matches_binding':CONFIG['legacy_patterns'][str(prime)]==mantissa(binding),
            'at_binding_coordinate':x==.5}


def corridor(center):
    if type(center) is not int or center%6:raise ValueError('corridor center requires a multiple of six')
    rails=((center-1)%12,(center+1)%12)
    return {'center':center,'candidates':[center-1,center+1],'rails':rails,
            'column':'JACHIN' if rails==(5,7) else 'BOAZ','primality':'unassessed'}


def phase_transport(start=0,steps=307):
    if type(start) is not int or start%6:raise ValueError('start requires an integer corridor center')
    if type(steps) is not int or steps<0:raise ValueError('steps requires a nonnegative integer')
    with localcontext() as ctx:
        ctx.prec=60
        advance=steps*kappa();phase=(Decimal(start%12)+advance)%12
        residual=advance-6
    return {'start_mod12':start%12,'advance':str(advance),'phase_mod12':str(phase),
            'half_turn_residual':str(residual),'integer_corridor':corridor(start+6*steps),
            'relation':'Continuous phase and integer corridor are distinct coordinates; rounding is not a primality test.'}


def encode(value):
    if isinstance(value,complex):return {'real':value.real,'imag':value.imag}
    if isinstance(value,Fraction):return str(value)
    raise TypeError(type(value).__name__)


def main():
    a=argparse.ArgumentParser(description=__doc__)
    a.add_argument('--text');a.add_argument('--z',type=float,default=.5);a.add_argument('--p',type=int,default=2)
    a.add_argument('--step',type=int,default=1);a.add_argument('--table',choices=['core','binary'],default='core')
    a.add_argument('--profile',choices=['trig-reciprocal','geometric-reciprocal','trig-phase-inverse'],default='trig-reciprocal')
    args=a.parse_args();kw=dict(z=args.z,p=args.p,table=args.table,profile=args.profile)
    try:result=sentence(args.text,**kw) if args.text is not None else traverse(k=args.step,**kw)
    except (ValueError,OverflowError) as e:a.error(str(e))
    print(json.dumps(result,default=encode,indent=2,allow_nan=False))

if __name__=='__main__':main()
