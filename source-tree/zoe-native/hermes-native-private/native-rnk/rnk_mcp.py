"""Hermes local MCP transport for the native RNK v3 model, over stdio."""
import json
import sys
from rnk_runtime import NativeRNK

TOOLS = [
    {"name":"rnk_source_transport","description":"Run native Holocron English transport with its complete-input RNK field and source-defined coordinated referent slots, spans and direct proofs.","inputSchema":{"type":"object","properties":{"text":{"type":"array","items":{"type":"string"},"minItems":1,"maxItems":32},"family":{"type":"string","default":""}},"required":["text"],"additionalProperties":False}},
    {
        "name": "rnk_complete",
        "description": "Run the local source-defined RNK byte model with its original v3 coefficients and retained prefix. Returns the actual generated UTF-8 continuation, not an LLM paraphrase. Experimental byte model; not a conversational model.",
        "inputSchema": {"type":"object","properties":{
            "prefix":{"type":"string"},
            "bytes":{"type":"integer","minimum":0,"maximum":65536},
            "seed":{"type":"integer","minimum":0,"default":41}
        },"required":["prefix","bytes"],"additionalProperties":False}
    },
    {
        "name": "rnk_distribution",
        "description": "Return the 256 next-byte energy-normalized probabilities from the retained native RNK v3 prefix. Index is the byte value.",
        "inputSchema":{"type":"object","properties":{"prefix":{"type":"string"}},"required":["prefix"],"additionalProperties":False}
    },
    {"name": "rnk_partition", "description": "Return byte coordinates and explicit unallocated residual, whose sum is one. Zero energy gets zero transport.", "inputSchema": {"type":"object","properties":{"prefix":{"type":"string"}},"required":["prefix"],"additionalProperties":False}},
    {"name": "rnk_complete_partitioned", "description": "Generate through native energy partition including its null coordinate. A null draw terminates generation without forcing a byte.", "inputSchema":{"type":"object","properties":{"prefix":{"type":"string"},"bytes":{"type":"integer","minimum":0,"maximum":65536},"seed":{"type":"integer","minimum":0}},"required":["prefix","bytes"],"additionalProperties":False}}
]

def emit(msg):
    print(json.dumps(msg,ensure_ascii=False,separators=(",",":")),flush=True)

def call(rnk, method, arguments):
    if method=="rnk_source_transport":return rnk.source_transport(arguments["text"],arguments.get("family",""))
    prefix=arguments["prefix"]
    if type(prefix) is not str:
        raise ValueError("prefix must be a string")
    if method=="rnk_complete":
        return {"continuation":rnk.complete(prefix,arguments["bytes"],arguments.get("seed",41))}
    if method=="rnk_distribution":
        return {"probabilities":rnk.distribution(prefix.encode("utf-8")).astype(float).tolist()}
    if method=="rnk_partition":
        p=rnk.partition(prefix.encode("utf-8"))
        return {"probabilities":p[:-1].tolist(),"residual":float(p[-1])}
    if method=="rnk_complete_partitioned":
        return rnk.complete_partitioned(prefix,arguments["bytes"],arguments.get("seed",41))
    raise ValueError("unknown tool")

def main():
    with NativeRNK() as rnk:
        for line in sys.stdin:
            try:
                m=json.loads(line)
            except ValueError:
                emit({"jsonrpc":"2.0","id":None,"error":{"code":-32700,"message":"Parse error"}})
                continue
            if not isinstance(m,dict) or m.get("jsonrpc")!="2.0":
                emit({"jsonrpc":"2.0","id":None,"error":{"code":-32600,"message":"Invalid Request"}})
                continue
            if "id" not in m:
                continue
            request_id=m["id"]
            method=m.get("method")
            params=m.get("params",{})
            if method=="initialize":
                res={"protocolVersion":params.get("protocolVersion","2024-11-05"),
                     "capabilities":{"tools":{"listChanged":False}},
                     "serverInfo":{"name":"native-rnk-v3","version":"3.3.0"}}
            elif method=="ping":
                res={}
            elif method=="tools/list":
                res={"tools":TOOLS}
            elif method=="tools/call":
                try:
                    result=call(rnk,params["name"],params.get("arguments",{}))
                    res={"content":[{"type":"text","text":json.dumps(result,ensure_ascii=False)}],"isError":False}
                except (ValueError,RuntimeError,KeyError,TypeError,TimeoutError) as e:
                    res={"content":[{"type":"text","text":str(e)}],"isError":True}
            else:
                emit({"jsonrpc":"2.0","id":request_id,"error":{"code":-32601,"message":"Method not found"}})
                continue
            emit({"jsonrpc":"2.0","id":request_id,"result":res})

if __name__=="__main__":
    main()
