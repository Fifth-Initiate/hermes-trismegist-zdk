"""Render numeric matrix data directly through Cracked Kernel. No plotting engine."""
from pathlib import Path
import argparse,hashlib,json,math,subprocess
import numpy as np
ROOT=Path(__file__).resolve().parent
PALETTE=np.asarray([(30,20,40),(75,20,109),(155,43,121),(225,102,79),(253,196,48),(255,245,180)],dtype=float)

def carry_matrix(source,base,width,height):
    source=Path(source);base=Path(base)
    a=np.load(source,allow_pickle=False) if source.suffix=='.npy' else np.loadtxt(source,delimiter=',')
    if a.ndim!=2 or not a.size or a.size>4000000 or a.dtype.kind not in 'biuf':raise ValueError('two-dimensional real numeric matrix required')
    nr,nc=a.shape;scale=max(1,math.ceil(nc/width),math.ceil(nr/height));width*=scale;height*=scale
    m=np.isfinite(a);lo=float(a[m].min()) if m.any() else 0.;hi=float(a[m].max()) if m.any() else 0.
    t=np.where(m,(a.astype(float)-lo)/(hi-lo or 1),0);rgb=np.stack([np.rint(np.interp(t,np.linspace(0,1,len(PALETTE)),PALETTE[:,k])) for k in range(3)],axis=-1).astype(np.uint8)
    rgb[~m]=(30,20,40);pp=Path(str(base)+'.ppm');pp.write_bytes(f'P6\n{nc} {nr}\n255\n'.encode()+rgb[::-1].tobytes())
    for ext in ('png','svg','pdf'):
        subprocess.run([str(ROOT/'cracked'),'grid',str(pp),str(base)+'.'+ext,str(width),str(height)],check=True)
    # Source values, original dtype, row/column order, and exact addresses remain independent of visual RGB quantization.
    np.save(str(base)+'.npy',a,allow_pickle=False)
    meta={'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'source_shape':[nr,nc],'source_dtype':str(a.dtype),'raster_size':[width,height],'scale':scale,'input_range':[lo,hi],'horizontal_boundaries':[((i*width+nc-1)//nc) for i in range(nc+1)],'vertical_boundaries':[height-(((nr-i)*height+nr-1)//nr) for i in range(nr+1)],'palette':PALETTE.astype(int).tolist(),'source_value_file':base.name+'.npy','source_row_zero':'bottom','unmapped_nonfinite':int((~m).sum())}
    Path(str(base)+'.json').write_text(json.dumps(meta,indent=2)+'\n');return meta

def read_pixel(base,x,y):
    base=Path(base);meta=json.loads(Path(str(base)+'.json').read_text());w,h=meta['raster_size'];nr,nc=meta['source_shape']
    if not (0<=x<w and 0<=y<h):raise ValueError('outside raster')
    i=x*nc//w;j=(h-1-y)*nr//h;a=np.load(str(base)+'.npy',allow_pickle=False);v=a[j,i].item()
    return {'pixel':[x,y],'cell':[j,i],'value':v if not isinstance(v,float) or math.isfinite(v) else str(v),'dtype':str(a.dtype)}
if __name__=='__main__':
    p=argparse.ArgumentParser();sub=p.add_subparsers(dest='op',required=True);a=sub.add_parser('render');a.add_argument('source');a.add_argument('base');a.add_argument('width',type=int);a.add_argument('height',type=int);b=sub.add_parser('read');b.add_argument('base');b.add_argument('x',type=int);b.add_argument('y',type=int);q=p.parse_args();print(json.dumps(carry_matrix(q.source,q.base,q.width,q.height) if q.op=='render' else read_pixel(q.base,q.x,q.y)))
