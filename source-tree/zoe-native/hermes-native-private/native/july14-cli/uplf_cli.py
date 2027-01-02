"""Source-derived CLI adapter to the carried parser and native transport.
Explicit local operations; never executes code embedded in a document.
"""
from __future__ import annotations
import argparse, hashlib, json, pathlib, sys, time
from decimal import Decimal
from fractions import Fraction
ROOT=pathlib.Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'native'))
sys.path.insert(0,str(ROOT/'march10-jsondsl'))
import transport
from carried_parser import parse_source,address_records

def emit(value, pretty=False):
    print(json.dumps(value,ensure_ascii=False,indent=2 if pretty else None,
                     default=lambda v: str(v) if isinstance(v,Decimal) else transport.encode(v),allow_nan=False))

def digest(data): return hashlib.sha256(data).hexdigest()

def curvature(seq):
    if len(seq)<3 or any(type(x) is not int for x in seq):
        raise ValueError('at least three integer addresses required')
    return [c-2*b+a for a,b,c in zip(seq,seq[1:],seq[2:])]

def prime(n):
    import math
    return type(n) is int and n>=2 and all(n%d for d in range(2,math.isqrt(n)+1))

def r3s0nate(seq,d_now,d_previous,pulse,anchor,committed_checksum):
    vals=[tuple(Fraction(x) for x in row) for row in (d_now,d_previous,pulse)]
    if len({len(x) for x in vals})!=1:raise ValueError('pulse dimensions differ')
    actual=tuple(a+b for a,b in zip(vals[0],vals[1]))
    data=json.dumps(sorted(seq),separators=(',',':')).encode()
    checksum=digest(data)
    echo=digest(anchor.encode()+bytes.fromhex(checksum))
    expected=digest(anchor.encode()+bytes.fromhex(committed_checksum))
    locks={'torsion':all(d==0 for d in curvature(seq)),
           'prime_occupancy':all(prime(p) for p in seq),
           'pulse':actual==vals[2], 'committed_checksum':checksum==committed_checksum,
           'anchor_reverberate':echo==expected}
    return {'locks':locks,'result':all(locks.values()),'checksum':checksum,
            'anchor_reverberate':echo,'curvature':curvature(seq),'pulse_actual':[str(v) for v in actual]}

def process(text):
    tree=parse_source(text)
    out={'source':text,'source_sha256':digest(text.encode()),'addresses':list(address_records(tree))}
    if isinstance(tree,dict) and isinstance(tree.get('text'),str):
        z=tree.get('z',Decimal('0.5'));p=tree.get('p',2)
        if isinstance(z,Decimal):z=float(z)
        out['transport']=transport.sentence(tree['text'],z=z,p=p,table=tree.get('table','core'),profile=tree.get('profile','trig-reciprocal'))
    return out

def seal():
    return {'anchor':'{#$/#p{[(0)]}/#R#3/#$}','wolf':str(transport.W),'kappa':str(transport.kappa()),
            'config_sha256':digest((ROOT/'native'/'config.json').read_bytes()),'prepositions':transport.CONFIG['prepositions']}

def snapshot(directory,ext,out_dir=None):
    root=pathlib.Path(directory).resolve();dest=pathlib.Path(out_dir).resolve() if out_dir else None
    items=[]
    for path in root.rglob('*'+ext):
        if not path.is_file() or path.is_symlink():continue
        if dest and (path.resolve()==dest or dest in path.resolve().parents):continue
        items.append(path)
    return sorted(items)

def main():
    p=argparse.ArgumentParser(description=__doc__);s=p.add_subparsers(dest='cmd',required=True)
    q=s.add_parser('process');q.add_argument('source',nargs='?',default='-');q.add_argument('--pretty',action='store_true')
    q=s.add_parser('step');q.add_argument('preposition');q.add_argument('--table',default='core',choices=['core','binary'])
    q=s.add_parser('seal');q.add_argument('--pretty',action='store_true')
    q=s.add_parser('axioms');q.add_argument('index',nargs='?',type=int)
    q=s.add_parser('delta2-check');q.add_argument('sequence',nargs='*',type=int);q.add_argument('-f','--file')
    q=s.add_parser('repl');q.add_argument('--pretty',action='store_true')
    for cmd in ('watch','batch'):
        q=s.add_parser(cmd);q.add_argument('directory');q.add_argument('--ext',default='.json');q.add_argument('--pretty',action='store_true')
        if cmd=='watch':q.add_argument('--interval',type=float,default=2.0)
        else:q.add_argument('--out')
    a=p.parse_args()
    try:
        if a.cmd=='process':emit(process(sys.stdin.read() if a.source=='-' else pathlib.Path(a.source).read_text(encoding='utf-8')),a.pretty)
        elif a.cmd=='step':emit({'preposition':a.preposition.lower(),'step':transport.step(transport.PREPOSITIONS[a.preposition.lower()],a.table),'table':a.table})
        elif a.cmd=='seal':emit(seal(),a.pretty)
        elif a.cmd=='axioms':
            rows=transport.CONFIG['prepositions'];
            if a.index is not None:
                if not 1<=a.index<=len(rows):raise ValueError('index outside transport register')
                rows=rows[a.index-1]
            emit(rows,True)
        elif a.cmd=='delta2-check':
            seq=[int(x) for x in pathlib.Path(a.file).read_text().split()] if a.file else a.sequence
            d=curvature(seq);emit({'sequence':seq,'curvature':d,'flat':all(x==0 for x in d),'prime_occupancy':all(prime(x) for x in seq)})
            return 0 if all(x==0 for x in d) else 1
        elif a.cmd=='repl':
            for line in sys.stdin:
                if not line.strip():break
                try:emit(process(line),a.pretty)
                except (ValueError,TypeError,KeyError,ArithmeticError) as e:emit({'error':str(e)})
        elif a.cmd=='watch':
            if a.interval<=0:raise ValueError('positive interval required')
            seen={}
            while True:
                for f in snapshot(a.directory,a.ext):
                    try:
                        b=f.read_bytes();key=digest(b)
                        if seen.get(f)==key:continue
                        emit({'file':str(f),'result':process(b.decode('utf-8'))},a.pretty);seen[f]=key
                    except (OSError,ValueError,TypeError,ArithmeticError) as e:emit({'file':str(f),'error':str(e)})
                time.sleep(a.interval)
        else:
            root=pathlib.Path(a.directory).resolve();out=pathlib.Path(a.out).resolve() if a.out else root/'.uplf'
            if out==root:raise ValueError('output must differ from input')
            paths=snapshot(root,a.ext,out);count=0
            for f in paths:
                dst=(out/f.relative_to(root)).with_suffix('.uplf.json');result=process(f.read_text(encoding='utf-8'));dst.parent.mkdir(parents=True,exist_ok=True)
                dst.write_text(json.dumps(result,default=transport.encode,ensure_ascii=False,indent=2,allow_nan=False));count+=1
                if a.pretty:emit(result,True)
            emit({'files':count,'output':str(out)})
    except KeyboardInterrupt:return 0
    except (OSError,ValueError,TypeError,KeyError,ArithmeticError) as e:p.error(str(e))
    return 0
if __name__=='__main__':raise SystemExit(main())
