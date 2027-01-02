import json, sys, zipfile, hashlib, base64
from pathlib import Path
from transport import sentence, encode, phase_transport, binary_transport
from eigenomy import emit, refine, coarsen, half_turn_jet, recover_jet, transport_source_emission
ROOT=Path(__file__).resolve().parents[2]
ARCHIVE=ROOT/'research'/'G10-integrative-working-checkpoint.zip'
def bounded(v,max_len=128):
    if not isinstance(v,list) or not 0<len(v)<=max_len: raise ValueError('vector length outside admitted domain')
    return v
def source(d):
    with zipfile.ZipFile(ARCHIVE) as z:
        if d['op']=='manifest':return {'archive':ARCHIVE.name,'entries':[{'name':x.filename,'size_bytes':x.file_size,'archive_timestamp':x.date_time,'crc32':f'{x.CRC:08x}'} for x in z.infolist() if not x.is_dir()]}
        name=d['name']; entry=z.getinfo(name)
        start=d.get('start',0);count=d.get('count',262144)
        if entry.is_dir() or type(start) is not int or type(count) is not int or not 0<=start<=entry.file_size or not 1<=count<=1048576:raise ValueError('invalid byte bounds')
        with z.open(entry) as f:f.seek(start);data=f.read(count)
        r={'name':name,'size_bytes':entry.file_size,'start':start,'end':start+len(data),'next_start':start+len(data) if start+len(data)<entry.file_size else None,'slice_sha256':hashlib.sha256(data).hexdigest(),'bytes_base64':base64.b64encode(data).decode('ascii')}
        if d.get('encoding')=='utf8':
            try:r['text']=data.decode('utf8')
            except UnicodeDecodeError:pass
        return r
def main(d):
    op=d.get('op')
    if op=='transport':
        text=d['text'];p=d.get('p',2)
        if not isinstance(text,str) or len(text)>8192 or type(p) is not int or not 1<=p<=128:raise ValueError('text or period outside admitted domain')
        return sentence(text,z=d.get('z',.5),p=p,table=d.get('table','core'),profile=d.get('profile','trig-reciprocal'))
    if op=='binary':return binary_transport(d['x'],d['prime'])
    if op=='phase':
        steps=d.get('steps',307)
        if type(steps) is not int or not 0<=steps<=1000000:raise ValueError('steps outside admitted domain')
        return phase_transport(d['center'],steps)
    if op=='emit':return emit(d['amount'])
    if op=='refine':return {'vector':[str(x) for x in refine(bounded(d['vector']),bounded(d.get('weights',['1/2','1/2'])))]}
    if op=='coarsen':return {'vector':[str(x) for x in coarsen(bounded(d['vector'],8192),d['width'])]}
    if op=='jet':return {'jet':[str(x) for x in half_turn_jet(bounded(d['vector']))]}
    if op=='recover':return {'vector':[str(x) for x in recover_jet(bounded(d['jet'],256))]}
    if op=='source':return transport_source_emission()
    if op=='scm':
        from dataclasses import asdict
        sys.path.insert(0,str(ROOT/'native'/'june1-scm'))
        from system_memory import AffineTransport,SystemMemory
        m=SystemMemory(AffineTransport(bounded(d['matrix'],64),d['offset']))
        decisions=m.add_batch(bounded(d['vectors'],256))
        return {'decisions':[asdict(x) for x in decisions],'accepted':[{'index':i,'value':v.tolist()} for i,v in m.states],'rejected':[{'index':i,'value':v.tolist(),'decision':asdict(a)} for i,v,a in m.rejected]}
    if op in ('manifest','read'):return source(d)
    if op=='spectrograph':return json.loads((ROOT/'research'/'spectrograph'/'source-geometry.json').read_text())
    raise ValueError('unknown operation')
if __name__=='__main__':
    try:
        raw=sys.stdin.buffer.read(65537)
        if len(raw)>65536:raise ValueError('input exceeds 65536 bytes')
        print(json.dumps(main(json.loads(raw)),default=encode,allow_nan=False))
    except (ValueError,TypeError,KeyError,ArithmeticError,OSError) as e:print(json.dumps({'error':str(e)}));sys.exit(1)
