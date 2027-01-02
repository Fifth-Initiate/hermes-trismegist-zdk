"""Exercise the public native MCP service over its existing stdio entrypoint."""
import json,subprocess,sys
from pathlib import Path

def run(requests):
    p=subprocess.run([sys.executable,str(Path(__file__).with_name('mcp.py'))],
        input=''.join(json.dumps(r)+'\n' for r in requests),text=True,capture_output=True,check=True)
    return [json.loads(line)['result'] for line in p.stdout.splitlines()]

def req(i,method,params):
    return {'jsonrpc':'2.0','id':i,'method':method,'params':params}

P=1<<66048
K=P//51
p=(1<<65535)+3;q=p+2
args={'p':hex(p),'q':hex(q),'K':hex(K),'P':hex(P)}
results=run([req(1,'tools/list',{}),req(2,'tools/call',{'name':'phasor_twin_pair','arguments':args}),req(3,'tools/call',{'name':'phasor_twin_pair','arguments':{'p':'5','q':'7','K':'1','P':'64'}}),req(4,'tools/call',{'name':'phasor_twin_pair','arguments':dict(args,q=hex(q+2))})])
assert len(results[0]['tools'])==7
assert not results[1]['isError'],results[1]
v=json.loads(results[1]['content'][0]['text'])
for n,x in [(p,v['first']),(q,v['second'])]:
    u,h,w=(int(x[k],16) for k in ('u','h','w'))
    assert int(x['returned'],16)==n==6*u+x['rail']%6
    assert u*K==12*P*w+h
assert int(v['reciprocal']['numerator'],16)==p+q
assert int(v['reciprocal']['denominator'],16)==p*q
assert not results[2]['isError'] and results[3]['isError']
print('Native MCP: seven operations; exact 65536-bit reciprocal return, seed and invalid gap.')
