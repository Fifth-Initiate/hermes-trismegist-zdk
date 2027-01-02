#!/usr/bin/env python3
"""Install the cumulatively retained Zoë native services into an explicit Hermes home."""
import argparse,os,shutil,subprocess,sys,tempfile
from pathlib import Path
import yaml
ROOT=Path(__file__).resolve().parent
SRC=ROOT/'hermes-native-private'
PUNCH=ROOT/'autonomous-magic-punch'
def install(home,checkout=None,apply_conduct=False):
 home=Path(home).resolve()
 if apply_conduct:
  if checkout is None:raise ValueError('--conduct requires --checkout')
  subprocess.run([sys.executable,str(SRC/'hermes-conduct/install.py'),'--checkout',str(Path(checkout).resolve()),'--home',str(home),'--apply'],check=True)
 home.mkdir(parents=True,exist_ok=True)
 node=shutil.which('node')
 if not node:raise RuntimeError('Node 24 is needed for the original Bowery service')
 import numpy
 if not (PUNCH/'punchvm').is_file():subprocess.run(['make','-C',str(PUNCH)],check=True)
 py=sys.executable
 entries={
 'bowery':{'command':node,'args':[str(SRC/'bowery/mcp.mjs'),'--db',str(home/'bowery-carrier.sqlite'),'--read-only']},
 'native-rnk':{'command':py,'args':[str(SRC/'native-rnk/rnk_mcp.py')]},
 'magic-punch':{'command':py,'args':[str(PUNCH/'mcp.py'),'--state-dir',str(home/'magic-punch-state')]},
 'geometric-carrier':{'command':py,'args':[str(ROOT/'geometric-carrier/mcp.py')]}
 }
 config=home/'config.yaml'
 if config.is_symlink():raise RuntimeError('Refuse to overwrite symlink')
 existing=yaml.safe_load(config.read_text()) if config.exists() else {}
 if existing is None:existing={}
 if not isinstance(existing,dict):raise ValueError('Hermes configuration must be a mapping')
 mcp=existing.setdefault('mcp_servers',{})
 if not isinstance(mcp,dict):raise ValueError('mcp_servers must be a mapping')
 # Existing provider credentials, approval settings, unrelated services and plugins are left intact.
 for key,value in entries.items():mcp[key]=value
 if config.exists():
  backup=home/'config.yaml.before-zoe-native'
  if not backup.exists():shutil.copy2(config,backup)
 fd,path=tempfile.mkstemp(prefix='.zoe-',dir=home)
 try:
  with os.fdopen(fd,'w') as f:yaml.safe_dump(existing,f,sort_keys=False,allow_unicode=True);f.flush();os.fsync(f.fileno())
  os.replace(path,config)
 finally:
  if os.path.exists(path):os.unlink(path)
 print(str(config))
 return config
if __name__=='__main__':
 p=argparse.ArgumentParser();p.add_argument('--home',required=True);p.add_argument('--checkout');p.add_argument('--conduct',action='store_true');a=p.parse_args()
 install(a.home,a.checkout,a.conduct)
