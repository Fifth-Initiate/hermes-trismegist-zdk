#!/usr/bin/env python3
"""Build and register the public native services without changing provider settings."""
import argparse,os,platform,shutil,subprocess,sys,tempfile
from pathlib import Path
import yaml
ROOT=Path(__file__).resolve().parent
PUNCH=ROOT/'integrations'/'magic-punch'
def install(home,checkout=None,apply_conduct=False):
 home=Path(home).resolve()
 if apply_conduct:raise ValueError('Private conduct installer is not included in this public source release')
 machine=platform.machine().lower()
 arch={'x86_64':'amd64','amd64':'amd64','aarch64':'arm64','arm64':'arm64'}.get(machine)
 if sys.platform!='linux' or arch is None:raise ValueError('The native installer requires Linux x86_64 or aarch64')
 home.mkdir(parents=True,exist_ok=True)
 subprocess.run(['make','-B','-C',str(PUNCH)],check=True)
 goenv={**os.environ,'GOOS':'linux','GOARCH':arch,'CGO_ENABLED':'0'}
 py=sys.executable
 rnk=ROOT/'integrations'/'native-rnk'
 import numpy
 for component in ('rnkprefix','rnkfields','rnkmodel','holocron'):
  subprocess.run(['go','build','-buildvcs=false','-o',component,'./cmd/'+component],cwd=rnk,env=goenv,check=True)
 node=shutil.which('node')
 if not node or not subprocess.check_output([node,'--version'],text=True).startswith('v24.'):raise RuntimeError('Node 24 is required for Bowery')
 integrations=ROOT/'integrations';(integrations/'bin').mkdir(exist_ok=True)
 subprocess.run(['go','build','-buildvcs=false','-o',str(integrations/'bin'/('bpp-session-linux-'+arch)),'./cmd/bpp-session'],cwd=rnk,env=goenv,check=True)
 for engine,source in [('repaired','twin_engine_v27_repaired.c'),('direct','twin_engine_direct_fixed.c')]:
  subprocess.run(['gcc','-O3','-o',str(integrations/'bin'/('twin-engine-'+engine+'-linux-'+arch)),str(integrations/'native/twin'/source),'-lgmp','-lm'],check=True)
 cracked=integrations/'cracked-kernel'
 subprocess.run(['gcc','-O3','-o',str(cracked/'cracked'),str(cracked/'src/cracked.c'),'-lgmp','-lz','-lm'],check=True)
 twin=ROOT/'geometric-carrier/twin-source'
 source=twin/'twin_finder_2026-12-30/twin_finder'
 subprocess.run(['make','-B','-C',str(source)],check=True)
 (twin/'build').mkdir(exist_ok=True);shutil.copy2(source/'twin_finder',twin/'build/twin_finder')
 entries={
 'bowery':{'command':node,'args':[str(integrations/'bowery/mcp.mjs'),'--db',str(home/'bowery-carrier.sqlite'),'--read-only']},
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
 # Retain an already configured local Bowery store and explicit owner/read-only choice.
 previous_bowery=mcp.get('bowery')
 if previous_bowery is not None:
  if not isinstance(previous_bowery,dict):raise ValueError('Invalid Bowery configuration')
  oldargs=previous_bowery.get('args',[])
  if not isinstance(oldargs,list) or not all(isinstance(x,str) for x in oldargs):raise ValueError('Invalid Bowery arguments')
  if oldargs and oldargs[0].endswith('mcp.mjs'):
   entries['bowery']['args']=[str(integrations/'bowery/mcp.mjs'),*oldargs[1:]]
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
