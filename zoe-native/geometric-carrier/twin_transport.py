"""Original Grok source records, lifted into the native reciprocal phase carrier."""
import json
import sys
import subprocess
# The exact source addresses and squared norms need more than 4300 decimal digits.
sys.set_int_max_str_digits(20000)
from fractions import Fraction as F
from pathlib import Path
from math import isqrt
from carrier import rotor

ROOT=Path(__file__).resolve().parent/'twin-source'

def ulam(n):
    if n==1:return (0,0)
    r=(isqrt(n-1)+1)//2
    off=(2*r+1)**2-n
    if off<2*r:return (r-off,-r)
    if off<4*r:return (-r,-r+off-2*r)
    if off<6*r:return (-r+off-4*r,r)
    return (r,r-(off-6*r))

def encode_incidence(record, slots, quarter_turns):
    src=record['source_exact']
    p,q=int(src['p_dec']),int(src['q_dec'])
    if q-p!=2 or int(src['p_hex'],16)!=p or int(src['q_hex'],16)!=q:
        raise ValueError('Source incidence does not return')
    if (p.bit_length(),q.bit_length(),p%72)!=(int(src['bits_p']),int(src['bits_q']),int(src['pocket72'])):
        raise ValueError('Source address does not return')
    m,d=F(p+1,p*q),F(1,p*q)
    if (m+d,m-d)!=(F(1,p),F(1,q)):raise ValueError('Reciprocal incidence')
    phase=rotor(str(m),str(d),quarter_turns,str(m))
    a,b=map(F,phase['returned'])
    assert (a+b,a-b)==(F(1,p),F(1,q))
    # Preserve both primitive rotor periods in the common 360-address lift.
    assert (p%360,q%360)==(record['p_mod360'],record['q_mod360'])
    assert (slots[str(p%60)],slots[str(q%60)])==(record['p_buckyball_vertex'],record['q_buckyball_vertex'])
    assert list(map(str,ulam(p)))==record['p_ulam_xy'] and list(map(str,ulam(q)))==record['q_ulam_xy']
    return {**record,'reciprocal_center':str(m),'reciprocal_half_width':str(d),
            'native_quarter_rotor':phase,'returned_reciprocal_endpoints':[str(a+b),str(a-b)],
            'source_recovered':[str(1/(a+b)),str(1/(a-b))]},2*m

def native_source_record(source,slots):
    p,q=int(source['p_dec']),int(source['q_dec'])
    a=p%12;t=p-a
    return {'source_file':'native-twin-finder/stdout','source_exact':source,
            'p_mod60':p%60,'q_mod60':q%60,'p_mod72':p%72,'q_mod72':q%72,
            'p_mod360':p%360,'q_mod360':q%360,
            'p_buckyball_vertex':slots[str(p%60)],'q_buckyball_vertex':slots[str(q%60)],
            'p_ulam_xy':list(map(str,ulam(p))),'q_ulam_xy':list(map(str,ulam(q))),
            'p_360_winding':str(p//360),'q_360_winding':str(q//360),
            'source_lower_cell':str(t),'source_torus_κ_coefficients':[str(12*t),str(-19*t)]}

def run_native(bits,threads,slots):
    if type(bits) is not int or not 64<=bits<=4096:raise ValueError('existing Hermes native bit range 64–4096')
    if type(threads) is not int or not 1<=threads<=8:raise ValueError('original source run uses at most eight threads')
    binary=ROOT/'build/twin_finder'
    result=subprocess.run([str(binary),'--bits',str(bits),'--threads',str(threads),'--seed','0','--max-pairs','1','--mr-bases','20'],capture_output=True,text=True,timeout=120,check=True)
    blocks=result.stdout.strip().split('PAIR #')[1:]
    records=[]
    for block in blocks:
        values=dict(line.split(': ',1) for line in block.splitlines()[1:] if ': ' in line)
        records.append(native_source_record(values,slots))
    if not records:raise ValueError('Native source returned no pair')
    return records,{'stdout':result.stdout,'stderr':result.stderr}

def transduce(quarter_turns=0,bits=None,threads=None):
    if type(quarter_turns) is not int:raise ValueError('integer turn count required')
    slots=json.loads((ROOT/'buckyball-spin.json').read_text())['slot_to_vertex']
    native_output=None
    if bits is None:
        records=json.loads((ROOT/'native-rotor-transfer.json').read_text())
    else:
        records,native_output=run_native(bits,threads,slots)
    out=[];weights=[]
    for record in records:
        incidence,weight=encode_incidence(record,slots,quarter_turns)
        out.append(incidence);weights.append(weight)
    # The original RNK reciprocal-incidence measure: epsilon + sum(edge weights).
    epsilon=F(1);norm=epsilon+sum(weights)
    active=[w/norm for w in weights];residue=epsilon/norm
    assert sum(active)+residue==1
    return {'incidences':out,'partition':{'epsilon':str(epsilon),'active':[str(w) for w in active],
           'residual':str(residue),'total':'1'},'source':'twin_finder_2026-12-30.tar.gz','native_output':native_output}
