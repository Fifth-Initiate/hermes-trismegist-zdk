#!/usr/bin/env python3
"""Exercise every configured native service and the original RNK readout."""
import json,math,subprocess,sys
from pathlib import Path
import yaml

home=Path(sys.argv[1]);cfg=yaml.safe_load((home/'config.yaml').read_text())
result={}
for name,count in {'bowery':16,'native-rnk':5,'magic-punch':16,'geometric-carrier':7}.items():
    spec=cfg['mcp_servers'][name];requests=[{'jsonrpc':'2.0','id':1,'method':'tools/list'}]
    if name=='native-rnk':
        requests.append({'jsonrpc':'2.0','id':2,'method':'tools/call','params':{'name':'rnk_partition','arguments':{'prefix':'Of 2 in 3'}}})
    cp=subprocess.run([spec['command'],*spec['args']],input=''.join(json.dumps(x)+'\n' for x in requests),text=True,capture_output=True,check=True,timeout=120)
    replies={r['id']:r['result'] for r in map(json.loads,cp.stdout.splitlines())}
    if len(replies[1]['tools']) < count:raise RuntimeError(f'Unexpected tool count: {name}')
    result[name]={'tools':len(replies[1]['tools'])}
    if name=='native-rnk':
        assert not replies[2].get('isError')
        raw=json.loads(replies[2]['content'][0]['text']);x=raw['probabilities']+[raw['residual']]
        assert len(x)==257 and math.isclose(sum(x),1,rel_tol=0,abs_tol=1e-6) and all(t>=0 for t in x)
        result[name]['partition_sum']=sum(x);result[name]['null']=raw['residual']
print(json.dumps(result,indent=2))
