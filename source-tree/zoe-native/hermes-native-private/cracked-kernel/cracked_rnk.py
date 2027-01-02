"""Carry exact prime incidence through the existing B++ RNK native carrier.

The 8 input flags are the four source rail occupancies followed by the four
source twin incidences. Use the original signed-bit embedding convention.
RNK acts on the field; it never decides primality. Alpha including the null
coordinate is retained without changing the native energy equation.
"""
import argparse,csv,json,math,subprocess,sys
from fractions import Fraction as Q
from pathlib import Path
ROOT=Path(__file__).resolve().parent

def native_rnk(csvpath,base,rnkroot,cols=128,width=800,height=None,direction="forward",mode="rnk-exact"):
    rows=list(csv.DictReader(Path(csvpath).open())); blocks={}
    for r in rows:
        k=int(r['block']);blocks.setdefault(k,{})[int(r['residue'])]=r
    keys=sorted(blocks)
    if not 1<=len(keys)<=4096:raise ValueError('Native RNK supports 1–4096 contiguous blocks')
    if keys!=list(range(keys[0],keys[0]+len(keys))):raise ValueError('noncontiguous address field')
    signed=[];flags=[]
    for k in keys:
        b=blocks[k];v=[int(b[r][field]) for field in ('prime','twin_incident') for r in (1,5,7,11)];flags.append(v);signed.append([(2*i-1)/math.sqrt(8) for i in v])
    rn=Path(rnkroot);exe=rn/('rnkmodel.exe' if sys.platform=='win32' else 'rnkmodel')
    if direction not in ('forward','reverse'):raise ValueError('direction')
    if mode not in ('rnk','rnk-exact'):raise ValueError('mode')
    execution=signed if direction=='forward' else signed[::-1]
    cp=subprocess.run([str(exe),str(rn/'examples/rnk_tokens.bpp')],input=json.dumps({'x':execution,'mode':mode})+'\n',text=True,capture_output=True,check=True)
    result=json.loads(cp.stdout)
    if direction=='reverse':result={k:(v[::-1] if isinstance(v,list) and len(v)==len(keys) else v) for k,v in result.items()}
    a=result['alpha'];e=result['energy'];exact=result.get('exact_alpha')
    if mode=='rnk-exact':
        if not exact or any(sum(map(Q,row))!=1 for row in exact):raise RuntimeError('invalid native rational allocation')
    if len(a)!=len(keys) or any(len(v)!=5 for v in a):raise RuntimeError('unexpected native partition shape')
    if any(abs(sum(v)-1)>1e-12 or min(v)<0 for v in a):raise RuntimeError('native energy partition invariant invalid')
    if cols<1 or cols>len(keys):raise ValueError('column range')
    h=5*((len(keys)+cols-1)//cols);height=height or math.ceil(h*width/cols)
    field=bytearray([30,20,40]*(cols*h));palette=[(130,20,40),(255,110,40),(70,255,150),(130,70,255),(255,245,180)]
    for j,v in enumerate(a):
        for lane,x in enumerate(v):
            y=5*(j//cols)+lane;i=3*((h-1-y)*cols+j%cols)
            field[i:i+3]=bytes(min(255,round(b+c*x)) for b,c in zip((30,20,40),palette[lane]))
    base=Path(base);pp=Path(str(base)+'.ppm');pp.write_bytes(f'P6\n{cols} {h}\n255\n'.encode()+field)
    for ext in ('png','svg','pdf'):
        subprocess.run([str(ROOT/'cracked'),'grid',str(pp),str(base)+'.'+ext,str(width),str(height)],check=True)
    out={'source_blocks':keys,'source_flags':flags,'native_input_signed':signed,'native_execution_blocks':keys if direction=='forward' else keys[::-1],'native_direction':direction,'native_partition_mode':mode,'native_alpha_exact':exact,'native_energy':e,'native_alpha':a,'native_output':result['output'],'native_candidates':result['candidates'],'partition_coordinates':['candidate_0','candidate_1','candidate_2','candidate_3','null'],'config_source':(rn/'examples/rnk_tokens.bpp').read_text(),'source_grid':[cols,h],'raster':[width,height]}
    Path(str(base)+'.json').write_text(json.dumps(out,separators=(',',':'))+'\n')
    return {'blocks':len(keys),'source_grid':[cols,h],'raster':[width,height],'max_partition_error':max(abs(sum(v)-1) for v in a),'exact_partition_total':str(sum(sum(map(Q,row)) for row in exact)) if exact else None,'direction':direction}

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('cells');p.add_argument('base');p.add_argument('--rnk-root',required=True);p.add_argument('--columns',type=int,default=128);p.add_argument('--width',type=int,default=800);p.add_argument('--height',type=int);p.add_argument('--direction',choices=['forward','reverse'],default='forward');p.add_argument('--mode',choices=['rnk','rnk-exact'],default='rnk-exact');q=p.parse_args();print(json.dumps(native_rnk(q.cells,q.base,q.rnk_root,q.columns,q.width,q.height,q.direction,q.mode)))
