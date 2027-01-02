#!/usr/bin/env python3
"""Run the actual self-hosted Hermes agent on an authorized local inference endpoint."""
import argparse,json,os,sys
from pathlib import Path

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--checkout",type=Path,required=True)
    ap.add_argument("--home",type=Path,required=True)
    ap.add_argument("--key-file",type=Path,required=True)
    ap.add_argument("--query")
    ap.add_argument("--operator",help="Explicit local UPLF/B++/RNK tool address, supplied as an operator rather than prose")
    ap.add_argument("--arguments",help="Exact JSON arguments for an explicit operator")
    args=ap.parse_args()
    os.environ["HERMES_HOME"]=str(args.home.resolve())
    sys.path.insert(0,str(args.checkout.resolve()))
    from hermes_cli.config import load_config
    from run_agent import AIAgent
    from tools.mcp.manager import register_mcp_servers
    from tools.mcp.runtime import shutdown_mcp_servers
    configuration=load_config()
    model=configuration["model"]
    base=model["base_url"]
    if base!="http://127.0.0.1:18081/v1":
        raise SystemExit("This local launcher is scoped to the private loopback inference endpoint.")
    if args.operator:
        if args.query is not None or args.arguments is None:
            ap.error("An explicit operator requires exact JSON arguments, without a separate query.")
        import asyncio
        from mcp.client.stdio import stdio_client,StdioServerParameters
        from mcp import ClientSession
        cfg=configuration["mcp_servers"]["bowery"]
        async def execute():
            async with stdio_client(StdioServerParameters(command=cfg["command"],args=cfg["args"])) as (r,w):
                async with ClientSession(r,w,read_timeout_seconds=120) as session:
                    await session.initialize()
                    available={tool.name for tool in (await session.list_tools()).tools}
                    if args.operator not in available:
                        raise ValueError("The designated operator is absent from the existing local tool registry.")
                    result=await session.call_tool(args.operator,json.loads(args.arguments))
                    if result.is_error: raise RuntimeError(result.content)
                    for content in result.content:
                        if getattr(content,"type",None)=="text":print(content.text)
        asyncio.run(execute())
        return
    register_mcp_servers({"bowery":configuration["mcp_servers"]["bowery"]})
    try:
        a=AIAgent(model=model["default"],provider="custom",base_url=base,
            api_key=args.key_file.read_text().strip(),enabled_toolsets=["mcp-bowery"],
            quiet_mode=True,skip_memory=True,skip_background_review=True,
            load_soul_identity=True,platform="discord")
        history=None
        while True:
            if args.query is not None:
                query=args.query
            else:
                try: query=input("> ")
                except EOFError:break
            if query.strip()=="/exit":break
            result=a.run_conversation(query,conversation_history=history)
            history=result.get("messages",history)
            final=result.get("final_response")
            if final:
                print(final,flush=True)
            elif result.get("error"):
                print(result["error"],file=sys.stderr,flush=True)
            if args.query is not None:break
    finally:
        shutdown_mcp_servers()

if __name__=="__main__":main()
