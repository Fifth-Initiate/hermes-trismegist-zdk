"""Directed interior transport from The Grain, moving weights inside fixed weights.

Compare the same physical block under forward and reciprocal traversal of the
original native kernel. Source geometry, source allocations and null remain
separate from the directed boundary flow; all transport is exact rational.
"""
from fractions import Fraction as Q
from pathlib import Path
import argparse,json,subprocess
ROOT=Path(__file__).resolve().parent

def flow(parent,initial,final):
    c=Q(parent);a=tuple(map(Q,initial));b=tuple(map(Q,final))
    if len(a)!=len(b) or not a or min(a+b)<0 or sum(a)!=1 or sum(b)!=1 or c<0:raise ValueError('same nonnegative unit partitions required')
    delta=tuple(c*(y-x) for x,y in zip(a,b));f=[];v=Q(0)
    for j,d in enumerate(delta):v-=d;f.append(v)
    assert f[-1]==0
    assert tuple((f[j-1] if j else Q(0))-f[j] for j in range(len(f)))==delta
    returned=tuple(x*c+d for x,d in zip(a,delta));assert returned==tuple(c*x for x in b)
    return {'delta':delta,'interior_boundary_flow':tuple(f[:-1]),'terminal_boundary':f[-1],'returned':returned}

def carry(a_path,b_path,base,cols=128,width=800,height=200):
    a=json.loads(Path(a_path).read_text());b=json.loads(Path(b_path).read_text())
    if a['source_blocks']!=b['source_blocks'] or a['source_flags']!=b['source_flags']:raise ValueError('reciprocal input geometry differs')
    if not a.get('native_alpha_exact') or not b.get('native_alpha_exact'):raise ValueError('native exact partitions required')
    keys=a['source_blocks'];rows=[];source_total=Q(0);dest_total=Q(0);changes=0
    for k,x,y in zip(keys,a['native_alpha_exact'],b['native_alpha_exact']):
        d=flow(1,x,y);source_total+=sum(map(Q,x));dest_total+=sum(d['returned']);changes+=any(d['delta']);rows.append({'block':k,'initial':x,'final':y,'delta':[str(v) for v in d['delta']],'interior_boundary_flow':[str(v) for v in d['interior_boundary_flow']],'terminal_boundary':'0','returned':[str(v) for v in d['returned']]})
    assert source_total==dest_total==len(keys)
    # Opposite directed flows are rendered as opposing colors; the exact
    # signed rational magnitudes remain the operative record, not the RGB view.
    channels=len(rows[0]['interior_boundary_flow']);nr=channels*((len(rows)+cols-1)//cols);g=bytearray([30,20,40]*(cols*nr));mx=max(abs(Q(v)) for row in rows for v in row['interior_boundary_flow']) or Q(1)
    for i,row in enumerate(rows):
        for j,raw in enumerate(row['interior_boundary_flow']):
            v=Q(raw);u=int(215*abs(v)/mx);pos=3*((nr-1-(i//cols*channels+j))*cols+i%cols);g[pos:pos+3]=bytes((30+u,20+u//4,40) if v>0 else (30,20+u//2,40+u) if v<0 else (30,20,40))
    p=Path(str(base)+'.ppm');p.write_bytes(f'P6\n{cols} {nr}\n255\n'.encode()+g)
    for ext in ('png','svg','pdf'):subprocess.run([str(ROOT/'cracked'),'grid',str(p),str(base)+'.'+ext,str(width),str(height)],check=True)
    result={'source_total':str(source_total),'returned_total':str(dest_total),'physical_blocks_changed':changes,'blocks':len(keys),'interior_coordinates':channels,'terminal_boundary':'0','native_partitions':'forward and reciprocal traversal, same source block identity','rows':rows}
    Path(str(base)+'.json').write_text(json.dumps(result,separators=(',',':'))+'\n');return {k:v for k,v in result.items() if k!='rows'}
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('forward');p.add_argument('reverse');p.add_argument('output');p.add_argument('--columns',type=int,default=128);p.add_argument('--width',type=int,default=800);p.add_argument('--height',type=int,default=200);x=p.parse_args();print(json.dumps(carry(x.forward,x.reverse,x.output,x.columns,x.width,x.height)))
