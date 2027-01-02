"""The Grain's exact refinement/coarsening on a common rectangular carrier."""
from fractions import Fraction as Q
from pathlib import Path
import csv,json,subprocess,sys,math
ROOT=Path(__file__).resolve().parent
# Use the original Eigenomy operations, not an independent approximation.
for p in (ROOT.parent/'native'/'python',ROOT.parent/'grain-source'):
    if (p/'eigenomy.py').exists():sys.path.insert(0,str(p));break
from eigenomy import refine,coarsen

def interval_weights(n,m):
    if n<1 or m<1:raise ValueError('positive axis lengths required')
    for i in range(n):
        a,b=i*m,(i+1)*m
        js=range(a//n,(b-1)//n+1)
        weights=tuple(Q(min(b,(j+1)*n)-max(a,j*n),m) for j in js)
        if sum(weights)!=1:raise ArithmeticError('unit refinement failed')
        yield tuple(js),weights

def axis_mass(values,output):
    buckets=[[] for _ in range(output)]
    for v,(js,w) in zip(values,interval_weights(len(values),output)):
        carried=refine((v,),w)
        for j,child in zip(js,carried):buckets[j].append(child)
    return tuple(coarsen(b,len(b))[0] if b else Q(0) for b in buckets)

def transport(matrix,cols,rows):
    m=tuple(tuple(Q(v) for v in r) for r in matrix)
    if not m or not m[0] or any(len(r)!=len(m[0]) for r in m):raise ValueError('rectangular source required')
    if cols*rows>1000000 or len(m)*len(m[0])>4000000:raise ValueError('measure bounds')
    x=[axis_mass(r,cols) for r in m];columns=[axis_mass(c,rows) for c in zip(*x)];y=tuple(zip(*columns))
    total=sum(map(sum,m));out=sum(map(sum,y));assert total==out
    return y,total

def carry_records(source,base,kind,cols,rows,width,height):
    p=Path(source);base=Path(base)
    if kind=='prime':
        cells=list(csv.DictReader(p.open()));blocks={}
        for r in cells:blocks.setdefault(int(r['block']),{})[int(r['residue'])]=int(r['prime'])
        keys=sorted(blocks);m=[[Q(blocks[k][v]) for k in keys] for v in (1,5,7,11)]
    elif kind=='rnk':
        z=json.loads(p.read_text());m=list(zip(*[list(map(Q,r)) for r in z['native_alpha_exact']])) if z.get('native_alpha_exact') else list(zip(*[[Q.from_float(float(q)) for q in r] for r in z['native_alpha']]));keys=z['source_blocks']
    else:raise ValueError('prime or rnk required')
    result,total=transport(m,cols,rows);out={'kind':kind,'source_blocks':keys,'source_shape':[len(m[0]),len(m)],'destination_shape':[cols,rows],'source_total':str(total),'destination_total':str(sum(map(sum,result))),'mass_cells':[[str(x) for x in row] for row in result],'unit':'prime-count measure' if kind=='prime' else 'retained native dimensionless RNK allocation'}
    Path(str(base)+'.json').write_text(json.dumps(out,indent=2)+'\n');mx=max(v for r in result for v in r) or Q(1);data=bytearray();
    for r in result[::-1]:
        for v in r:
            u=int(255*v/mx);data.extend((u//2,u,40+u*215//255))
    pp=Path(str(base)+'.ppm');pp.write_bytes(f'P6\n{cols} {rows}\n255\n'.encode()+data)
    for ext in ('png','svg','pdf'):subprocess.run([str(ROOT/'cracked'),'grid',str(pp),str(base)+'.'+ext,str(width),str(height)],check=True)
    return {k:out[k] for k in ('source_shape','destination_shape','source_total','destination_total','unit')}
if __name__=='__main__':
    import argparse
    a=argparse.ArgumentParser();a.add_argument('source');a.add_argument('base');a.add_argument('kind',choices=['prime','rnk']);a.add_argument('--columns',type=int,required=True);a.add_argument('--rows',type=int,required=True);a.add_argument('--width',type=int,default=800);a.add_argument('--height',type=int,default=200);d=a.parse_args();print(json.dumps(carry_records(d.source,d.base,d.kind,d.columns,d.rows,d.width,d.height)))
