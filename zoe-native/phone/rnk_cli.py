#!/usr/bin/env python3
"""Direct local client of the registered native RNK MCP, not a hosted model."""
import argparse,json,subprocess,sys
from pathlib import Path
import yaml

def call(config,method,params):
    server=yaml.safe_load(config.read_text())['mcp_servers']['native-rnk']
    req={'jsonrpc':'2.0','id':1,'method':method,'params':params}
    cp=subprocess.run([server['command'],*server['args']],input=json.dumps(req,ensure_ascii=False)+'\n',
        text=True,capture_output=True,check=True,timeout=120)
    r=json.loads(cp.stdout)['result']
    if r.get('isError'):raise RuntimeError(r.get('content'))
    return json.loads(r['content'][0]['text']) if 'content' in r else r

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--home',type=Path,default=Path.home()/'.hermes')
    sub=p.add_subparsers(dest='op',required=True)
    for name in ['partition','complete']:
        q=sub.add_parser(name);q.add_argument('prefix')
        if name=='complete':
            q.add_argument('--bytes',type=int,default=16)
            q.add_argument('--seed',type=int,default=41)
    sub.add_parser('tools')
    a=p.parse_args()
    if a.op=='tools':r=call(a.home/'config.yaml','tools/list',{})
    else:
        params={'name':'rnk_partition' if a.op=='partition' else 'rnk_complete_partitioned','arguments':{'prefix':a.prefix}}
        if a.op=='complete':params['arguments'].update(bytes=a.bytes,seed=a.seed)
        r=call(a.home/'config.yaml','tools/call',params)
    print(json.dumps(r,ensure_ascii=False,indent=2))

if __name__=='__main__':main()
