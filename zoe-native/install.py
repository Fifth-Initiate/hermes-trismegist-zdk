#!/usr/bin/env python3
"""Build and register the public native services without changing provider settings."""
import argparse,os,shutil,subprocess,sys,tempfile
from pathlib import Path
import yaml
ROOT=Path(__file__).resolve().parent
PUNCH=ROOT/'integrations'/'magic-punch'
def install(home,checkout=None,apply_conduct=False):
 home=Path(home).resolve()
 if apply_conduct:raise ValueError('Private conduct installer is not included in this public source release')
 home.mkdir(parents=True,exist_ok=True)
 if not (PUNCH/'punchvm').is_file():subprocess.run(['make','-C',str(PUNCH)],check=True)
 py=sys.executable
 rnk=ROOT/'integrations'/'native-rnk'
 import numpy
 for component in ('rnkprefix','rnkfields','rnkmodel','holocron'):
  subprocess.run(['go','build','-buildvcs=false','-o',component,'./cmd/'+component],cwd=rnk,check=True)
 entries={
 'native-rnk':{'command':py,'args':[str(rnk/'rnk_mcp.py')]},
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
 # A registered state directory belongs to the resident machine. Reinstalling
 # the code must never silently point it back to the initial default directory.
 previous=mcp.get('magic-punch')
 if previous is not None:
  if not isinstance(previous,dict):raise ValueError('Invalid magic-punch service configuration')
  args=previous.get('args',[])
  if not isinstance(args,list) or not all(isinstance(a,str) for a in args):
   raise ValueError('Invalid magic-punch service arguments')
  state_paths=[]
  for i,arg in enumerate(args):
   if arg=='--state-dir':
    if i+1==len(args) or args[i+1].startswith('--'):raise ValueError('Missing state directory')
    state_paths.append(args[i+1])
   elif arg.startswith('--state-dir='):
    state_paths.append(arg.split('=',1)[1])
  if len(state_paths)>1 or any(not p for p in state_paths):
   raise ValueError('Ambiguous or empty magic-punch state directory')
  if state_paths:entries['magic-punch']['args'][-1]=state_paths[0]
 # Existing provider credentials, approval settings, unrelated services and plugins are left intact.
 for key,value in entries.items():
  old=mcp.get(key,{})
  if not isinstance(old,dict):raise ValueError('Invalid '+key+' service configuration')
  mcp[key]={**old,**value}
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
