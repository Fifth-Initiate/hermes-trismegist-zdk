#!/usr/bin/env python3
"""Read-only native geometry MCP; detached from the saved state writer."""
import json,sys
from carrier import card_carrier,oriented_neighbors,rotor,twin_pair_coordinate
from inheritance import census
from twin_transport import transduce
from fifth_clock import fifth_clock
def tool(name,description,properties,required=()):
    return {"name":name,"description":description,"inputSchema":{"type":"object","properties":properties,"required":list(required),"additionalProperties":False}}
TOOLS=[
 tool("phasor_twin_pair","Exact reciprocal transport of supplied gap-two corridor coordinates with original fixed-point K/P. Returns hexadecimal integer coordinates, not a primality certificate.",{"p":{"type":"string"},"q":{"type":"string"},"K":{"type":"string"},"P":{"type":"string"}},("p","q","K","P")),
 tool("phasor_inheritance","Read original Brassica chromosome lineage and source Citrus hybrid ancestry, with exact reciprocal common/difference coordinates.",{}),
 tool("phasor_card_carrier","Transform an explicitly supplied 19-bit selector. The resident colony state supplies its live carrier.",{"selector":{"type":"integer","minimum":0,"maximum":524287}},("selector",)),
 tool("phasor_rotor","Read the Hamiltonian quarter-period flow, exact reciprocal return and local Chebyshev admissibility.",{"q":{"type":"string"},"p":{"type":"string"},"quarter_turns":{"type":"integer"},"epsilon":{"type":"string"}},("q","p","quarter_turns","epsilon")),
 tool("phasor_oriented_neighbors","Read axial local neighbors, quaternion orientation and Chebyshev residual admissibility in their own frame; exact rational inputs.",{"i":{"type":"integer"},"j":{"type":"integer"},"quaternion":{"type":"array","items":{"type":"string"},"minItems":4,"maxItems":4},"epsilon":{"type":"string"}},("i","j","quaternion","epsilon"))
, tool("phasor_twin_transduction","Carry the original Grok zero-seed run incidences through the existing exact rotor, preserving each native source address and RNK reciprocal partition.",{"quarter_turns":{"type":"integer"},"bits":{"type":"integer","minimum":64,"maximum":4096},"threads":{"type":"integer","minimum":1,"maximum":8}})
, tool("phasor_fifth_clock","Exact reciprocal Neptune–Pluto 3:2 phase synchronizer with independent local Charon address, signed winding and RNK residual partition. Read-only transport.",{"neptune":{"type":"string"},"pluto":{"type":"string"},"charon":{"type":"string"},"advance":{"type":"string"},"local_advance":{"type":"string"},"energies":{"type":"array","items":{"type":"string"}},"epsilon":{"type":"string"}},("neptune","pluto","charon","advance","local_advance","energies","epsilon"))
]
for line in sys.stdin:
    try:
        r=json.loads(line);id=r.get("id")
        if id is None:continue
        method=r.get("method");params=r.get("params",{})
        if method=="initialize":out={"protocolVersion":params.get("protocolVersion","2024-11-05"),"capabilities":{"tools":{"listChanged":False}},"serverInfo":{"name":"zoe-geometric-carrier","version":"1.2.0"}}
        elif method=="ping":out={}
        elif method=="tools/list":out={"tools":TOOLS}
        elif method=="tools/call":
            a=params.get("arguments",{});name=params.get("name")
            try:
                if name=="phasor_inheritance":v=census()
                elif name=="phasor_card_carrier":v=card_carrier(a["selector"])
                elif name=="phasor_rotor":v=rotor(a["q"],a["p"],a["quarter_turns"],a["epsilon"])
                elif name=="phasor_twin_transduction":v=transduce(a.get("quarter_turns",0),a.get("bits"),a.get("threads",1))
                elif name=="phasor_fifth_clock":v=fifth_clock(a["neptune"],a["pluto"],a["charon"],a["advance"],a["local_advance"],a["energies"],a["epsilon"])
                elif name=="phasor_twin_pair":v=twin_pair_coordinate(a["p"],a["q"],a["K"],a["P"])
                elif name=="phasor_oriented_neighbors":v=oriented_neighbors(a["i"],a["j"],a["quaternion"],a["epsilon"])
                else:raise ValueError("Unknown geometry operation")
                out={"content":[{"type":"text","text":json.dumps(v,separators=(",",":"))}],"isError":False}
            except (ValueError,KeyError,TypeError,ZeroDivisionError) as e:out={"content":[{"type":"text","text":str(e)}],"isError":True}
        else:
            print(json.dumps({"jsonrpc":"2.0","id":id,"error":{"code":-32601,"message":"Method not found"}}),flush=True);continue
        print(json.dumps({"jsonrpc":"2.0","id":id,"result":out},separators=(",",":")),flush=True)
    except Exception as e:
        print(json.dumps({"jsonrpc":"2.0","id":None,"error":{"code":-32603,"message":str(e)}}),flush=True)
