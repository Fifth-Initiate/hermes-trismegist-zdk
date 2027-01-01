#!/usr/bin/env python3
"""Continue an content-verified original v14 state into the new build.

No source is executed by migration. The original checkpoint and its ancestry
are retained exactly; the destination must be a new directory.
"""
import argparse,base64,hashlib,json,os
from pathlib import Path
from checkpoint import CheckpointStore,restore_colony,restore_dialogue
ROOT=Path(__file__).resolve().parent
FILES=('punchvm','colony.py','priority.py','checkpoint.py','mcp.py')
def fingerprint(root,files):
    return hashlib.sha256(b''.join((root/f).read_bytes() for f in files)).hexdigest()
def migrate(old_source,old_state,destination):
    old_source=Path(old_source).resolve()
    old_state=Path(old_state).resolve()
    destination=Path(destination).resolve()
    if destination.exists():raise ValueError('Migration destination must be new')
    if (old_source/'punchvm').read_bytes()!=(ROOT/'punchvm').read_bytes():raise ValueError('Native executable differs; rebuild with the same toolchain')
    original=CheckpointStore(old_state,fingerprint(old_source,FILES))
    try:
        s=original.load()
        if s is None:raise ValueError('No prior checkpoint')
        data=base64.b64decode(s['vm'],validate=True)
        colony=restore_colony(s['colony']);dialogue=restore_dialogue(s['dialogue'])
        colony.state() # derive current geometry from retained selector before writing
        # Preserve the complete predecessor chain and its content addresses.
        history={};key=original.latest
        while key is not None:
            if key in history or len(key)!=64 or any(c not in '0123456789abcdef' for c in key):
                raise ValueError('Invalid predecessor chain')
            raw=(old_state/(key+'.json')).read_bytes()
            if hashlib.sha256(raw).hexdigest()!=key:raise ValueError('Damaged predecessor')
            history[key]=raw;key=json.loads(raw)['previous']
        successor=CheckpointStore(destination,fingerprint(ROOT,FILES+('../../geometric-carrier/carrier.py',)))
        try:
            for key,raw in history.items():successor.write(destination/(key+'.json'),raw)
            successor.latest=original.latest
            new=successor.save(s['phased'],data,colony,dialogue)
            restored=successor.load()
            assert all(restored[k]==s[k] for k in ('vm','colony','dialogue','phased'))
            return {'previous':original.latest,'current':new,'generation':colony.generation,'selector':colony.queen_genome}
        finally:os.close(successor.fd)
    finally:os.close(original.fd)
if __name__=='__main__':
    p=argparse.ArgumentParser()
    p.add_argument('--old-source',required=True);p.add_argument('--old-state',required=True);p.add_argument('--destination',required=True)
    a=p.parse_args();print(json.dumps(migrate(a.old_source,a.old_state,a.destination)))
