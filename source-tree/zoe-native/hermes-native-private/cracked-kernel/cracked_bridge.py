"""Local Hermes/B++ RNK bridge for Cracked Kernel. Private in-memory result."""
from pathlib import Path
import base64,csv,json,math,subprocess,sys,tempfile
from cracked_rnk import native_rnk
from cracked_matrix import carry_matrix
from cracked_measure import carry_records
from grain_flow import carry as carry_flow
import numpy as np
ROOT=Path(__file__).resolve().parent
RNK=ROOT.parent/'native-rnk' if (ROOT.parent/'native-rnk').exists() else ROOT.parent.parent/'native-rnk'
# In bundle, cracked-kernel is directly under the private root.

def main(d):
    op=d.get('op');w=d.get('width',800);h=d.get('height',200)
    if type(w) is not int or type(h) is not int or not 1<=w<=2048 or not 1<=h<=2048:raise ValueError('pixel bounds 1..2048')
    with tempfile.TemporaryDirectory(prefix='cracked-kernel-') as t:
        base=Path(t)/'field'
        if op=='prime_field':
            k=d.get('start_block',0);count=d.get('blocks',128);cols=d.get('columns',128);with_rnk=d.get('rnk',True)
            if type(k) is not int or k<0 or k>83333333332 or type(count) is not int or not 1<=count<=512 or type(cols) is not int or not 1<=cols<=count:raise ValueError('finite window bounds')
            p=subprocess.run([str(ROOT/'cracked'),'primes',str(k),str(count),str(cols),str(base),str(w),str(h)],capture_output=True,text=True,check=True)
            result={'geometry':json.loads(p.stdout),'cells':list(csv.DictReader(Path(str(base)+'.cells.csv').open())),'images':[{'name':'prime_field','mimeType':'image/png','data':base64.b64encode(Path(str(base)+'.png').read_bytes()).decode()}]}
            if with_rnk:
                rbase=Path(t)/'rnk';rh=max(h,5*math.ceil(count/cols));ret=native_rnk(str(base)+'.cells.csv',rbase,RNK,cols,w,rh);raw=json.loads(Path(str(rbase)+'.json').read_text());result['rnk']={**ret,**{k:raw[k] for k in ('source_blocks','source_flags','native_energy','native_alpha','native_alpha_exact','partition_coordinates')}};result['images'].append({'name':'rnk_field','mimeType':'image/png','data':base64.b64encode(Path(str(rbase)+'.png').read_bytes()).decode()})
            if with_rnk and d.get('reciprocal',False):
                reverse=Path(t)/'rnk-reverse';native_rnk(str(base)+'.cells.csv',reverse,RNK,cols,w,rh,direction='reverse');fbase=Path(t)/'flow';result['interior_flow']=carry_flow(str(rbase)+'.json',str(reverse)+'.json',fbase,cols,w,max(h,4*math.ceil(count/cols)));result['interior_flow']['rows']=json.loads(Path(str(fbase)+'.json').read_text())['rows'];result['images'].append({'name':'interior_flow','mimeType':'image/png','data':base64.b64encode(Path(str(fbase)+'.png').read_bytes()).decode()})
            if 'measure_columns' in d:
                mc=d['measure_columns'];mr=d.get('measure_rows',4)
                if type(mc) is not int or not 1<=mc<=512 or type(mr) is not int or not 1<=mr<=64:raise ValueError('measure bounds')
                if mc>w or mr>h:raise ValueError('measure image cannot fit its lattice')
                mbase=Path(t)/'prime-measure';result['prime_measure']=carry_records(str(base)+'.cells.csv',mbase,'prime',mc,mr,w,h)
                result['prime_measure']['mass_cells']=json.loads(Path(str(mbase)+'.json').read_text())['mass_cells'];result['images'].append({'name':'prime_measure','mimeType':'image/png','data':base64.b64encode(Path(str(mbase)+'.png').read_bytes()).decode()})
                if with_rnk:
                    mbase=Path(t)/'rnk-measure';result['rnk_measure']=carry_records(str(rbase)+'.json',mbase,'rnk',mc,d.get('measure_rows',5),w,max(h,5));result['rnk_measure']['mass_cells']=json.loads(Path(str(mbase)+'.json').read_text())['mass_cells'];result['images'].append({'name':'rnk_measure','mimeType':'image/png','data':base64.b64encode(Path(str(mbase)+'.png').read_bytes()).decode()})
            return result
        if op=='matrix_field':
            x=d['matrix'];a=np.asarray(x)
            if a.ndim!=2 or not 1<=a.size<=65536 or a.dtype.kind not in 'biuf' or not np.isfinite(a).all():raise ValueError('finite real rectangular matrix required')
            source=Path(t)/'matrix.npy';np.save(source,a,allow_pickle=False);meta=carry_matrix(source,base,w,h)
            return {'geometry':meta,'images':[{'name':'matrix_field','mimeType':'image/png','data':base64.b64encode(Path(str(base)+'.png').read_bytes()).decode()}]}
        raise ValueError('unknown operation')
if __name__=='__main__':
    try:print(json.dumps(main(json.loads(sys.stdin.buffer.read(2000000))),allow_nan=False,separators=(',',':')))
    except (ValueError,TypeError,KeyError,subprocess.CalledProcessError,ArithmeticError,OSError) as e:print(json.dumps({'error':str(e)}));sys.exit(1)
