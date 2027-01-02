"""The March JSONDSL as inert source data plus a retained HVC graph.
No embedded logic or code is executed by this parser.
"""
from decimal import Decimal
from fractions import Fraction
from pathlib import Path
import hashlib, json

def unique_pairs(pairs):
    obj = {}
    for k, v in pairs:
        if k in obj:
            raise ValueError(f'duplicate key: {k!r}')
        obj[k] = v
    return obj

def bad_constant(x):
    raise ValueError(f'invalid JSON constant: {x}')

def parse_source(text):
    return json.loads(text, object_pairs_hook=unique_pairs,
                      parse_float=Decimal, parse_constant=bad_constant)

def address_records(value, path=(), depth=0, position=0, siblings=1):
    # Source 137.508-degree depth step, expressed as an exact multiple of pi.
    h = (depth * Fraction(11459,15000)) % 2
    yield {'path': path, 'value_type': type(value).__name__,
           'h_pi': str(h), 'v': str(Fraction(position,siblings)),
           'c': str(Fraction(1,depth+1))}
    if isinstance(value, dict):
        entries=list(value.items())
    elif isinstance(value, list):
        entries=list(enumerate(value))
    else:
        entries=[]
    for index,(k,v) in enumerate(entries):
        yield from address_records(v,path+(k,),depth+1,index,len(entries))

def read_address(tree,path):
    for p in path:
        tree=tree[p]
    return tree

def verify(path):
    source=path.read_bytes()
    tree=parse_source(source.decode('utf-8'))
    records=list(address_records(tree))
    assert len({r['path'] for r in records}) == len(records)
    for r in records:
        assert type(read_address(tree,r['path'])).__name__==r['value_type']
    return tree,records,hashlib.sha256(source).hexdigest()

if __name__=='__main__':
    tree,records,digest=verify(Path(__file__).with_name('original-integrated.json'))
    assert len(tree['UPLF']['PARSER']['Functions']) == 66
    assert len(tree['UPLF']['AXIOMATIC_USE_CASES']) == 1
    assert parse_source('{"color":"literal","s":"[a,b]","n":-1.25e-3}')['n']==Decimal('-0.00125')
    for malformed in ('{"a":1,"a":2}', '[1 2]', '[1,]', '[]{}', '{"x":NaN}', '1e+', ''):
        try: parse_source(malformed)
        except ValueError: pass
        else: raise AssertionError(malformed)
    print(json.dumps({'source_sha256':digest,'records':len(records),'parser_functions':66,'AUC_entries':1,'invalid_cases_rejected':7},indent=2))
