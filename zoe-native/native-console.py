#!/usr/bin/env python3
"""Owner-local console for the installed native MCP profile; no remote listener."""
import argparse,asyncio,json,sys,yaml
from pathlib import Path
from contextlib import AsyncExitStack
from mcp import ClientSession,StdioServerParameters
from mcp.client.stdio import stdio_client
ORDER=('bowery','native-rnk','magic-punch','geometric-carrier')
async def run(home,log):
    cfg=yaml.safe_load((Path(home)/'config.yaml').read_text())
    def emit(obj):
        line=json.dumps(obj,ensure_ascii=False,separators=(',',':'))
        print(line,flush=True)
        if log:
            with open(log,'a',encoding='utf-8') as f:f.write(line+'\n')
    async with AsyncExitStack() as stack:
        sessions={};catalog={}
        for name in ORDER:
            if name not in cfg['mcp_servers']:continue
            spec=cfg['mcp_servers'][name]
            reader,writer=await stack.enter_async_context(stdio_client(StdioServerParameters(command=spec['command'],args=spec['args'])))
            session=await stack.enter_async_context(ClientSession(reader,writer))
            await session.initialize()
            sessions[name]=session
            tools=(await session.list_tools()).tools
            catalog[name]={tool.name:tool.model_dump(mode='json') for tool in tools}
        emit({'ready':True,'services':{k:list(v) for k,v in catalog.items()}})
        while True:
            line=await asyncio.to_thread(sys.stdin.readline)
            if not line:break
            try:
                obj=json.loads(line)
                if obj=={'exit':True}:break
                if obj=={'list':True}:emit({'catalog':catalog});continue
                if set(obj)!={'service','tool','arguments'}:raise ValueError('Expected service, tool, arguments')
                svc=obj['service'];name=obj['tool'];args=obj['arguments']
                if svc not in catalog or name not in catalog[svc] or not isinstance(args,dict):raise ValueError('Unknown operation or invalid arguments')
                result=await sessions[svc].call_tool(name,args)
                emit({'service':svc,'tool':name,'result':result.model_dump(mode='json')})
            except Exception as error:
                emit({'error':str(error)})
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--home',required=True);p.add_argument('--log');a=p.parse_args()
    asyncio.run(run(a.home,a.log))
