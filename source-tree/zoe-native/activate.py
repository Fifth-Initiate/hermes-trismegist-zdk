#!/usr/bin/env python3
"""Start the three configured MCP services together through the standard MCP client."""
import argparse,asyncio,json
from pathlib import Path
import yaml
from contextlib import AsyncExitStack
from mcp import ClientSession,StdioServerParameters
from mcp.client.stdio import stdio_client
async def run(home):
 cfg=yaml.safe_load((Path(home)/'config.yaml').read_text())
 async with AsyncExitStack() as stack:
  sessions={}
  for name in ('bowery','native-rnk','magic-punch','geometric-carrier'):
   spec=cfg['mcp_servers'][name]
   reader,writer=await stack.enter_async_context(stdio_client(StdioServerParameters(command=spec['command'],args=spec['args'])))
   s=await stack.enter_async_context(ClientSession(reader,writer));await s.initialize();sessions[name]=s
  for name,s in sessions.items():
   l=await s.list_tools()
   print(json.dumps({'service':name,'tools':[t.name for t in l.tools]},ensure_ascii=False),flush=True)
  # Use the real native services, not copied outputs.
  ans=await sessions['bowery'].call_tool('uplf_transport',{'text':'Of 2 in 3'})
  print(json.dumps({'service':'bowery','result':ans.model_dump(mode='json')},ensure_ascii=False),flush=True)
  ans=await sessions['native-rnk'].call_tool('rnk_source_transport',{'text':['Of 2 in 3']})
  print(json.dumps({'service':'native-rnk','result':ans.model_dump(mode='json')},ensure_ascii=False),flush=True)
  ans=await sessions['magic-punch'].call_tool('magic_punch_state',{})
  print(json.dumps({'service':'magic-punch','result':ans.model_dump(mode='json')},ensure_ascii=False),flush=True)
  ans=await sessions['magic-punch'].call_tool('magic_colony_state',{})
  colony=json.loads(ans.content[0].text)
  print(json.dumps({'service':'magic-punch-colony','generation':colony['generation'],'offspring':len(colony['offspring']),'queen':colony['queen'],'queen_genome':colony['queen_genome']},ensure_ascii=False),flush=True)
  ans=await sessions['geometric-carrier'].call_tool('phasor_card_carrier',{})
  carrier=json.loads(ans.content[0].text)
  print(json.dumps({'service':'geometric-carrier','depth':carrier['depth'],'sites':carrier['sites'],'selector':carrier['returned_selector'],'norm_squared':carrier['unit_tensor_norm2']}),flush=True)
  # Keep all underlying native service processes resident until the caller stops this session.
  await asyncio.Event().wait()
if __name__=='__main__':
 p=argparse.ArgumentParser();p.add_argument('--home',required=True);a=p.parse_args()
 asyncio.run(run(a.home))
