#!/usr/bin/env python3
"""Host entry point for saved native phase state; neither action advances a card."""
import argparse, asyncio, json
from pathlib import Path
import yaml
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

async def run(home, phrase, phase_out):
    cfg=yaml.safe_load((Path(home)/'config.yaml').read_text())
    spec=cfg['mcp_servers']['magic-punch']
    async with stdio_client(StdioServerParameters(command=spec['command'],args=spec['args'])) as (reader,writer):
        async with ClientSession(reader,writer) as session:
            await session.initialize()
            tool='magic_phase' if phase_out else 'magic_wake'
            args={} if phase_out else {'phrase':phrase}
            result=await session.call_tool(tool,args)
            if result.isError:
                raise SystemExit(result.content[0].text)
            print(result.content[0].text)
            return json.loads(result.content[0].text)

if __name__=='__main__':
    p=argparse.ArgumentParser()
    p.add_argument('--home',required=True)
    action=p.add_mutually_exclusive_group(required=True)
    action.add_argument('--out',action='store_true')
    action.add_argument('--wake',metavar='PHRASE')
    a=p.parse_args()
    asyncio.run(run(a.home,a.wake,a.out))
