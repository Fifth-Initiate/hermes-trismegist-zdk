#!/usr/bin/env python3
"""Stdio MCP transport to the resident autonomous native punch-card computer."""
import argparse,atexit,json,os,subprocess,sys,tempfile,base64,hashlib
from pathlib import Path
from colony import Colony
from priority import Dialogue
from checkpoint import CheckpointStore,restore_colony,restore_dialogue
DIALOGUE=None
COLONY=Colony()
ROOT=Path(__file__).resolve().parent
EXE=ROOT/'punchvm'
BUILD=hashlib.sha256(b''.join((ROOT/p).read_bytes() for p in ('punchvm','colony.py','priority.py','checkpoint.py','mcp.py','../../geometric-carrier/carrier.py'))).hexdigest()
PARSER=argparse.ArgumentParser()
PARSER.add_argument('--state-dir',default=os.environ.get('ZOE_PUNCH_STATE_DIR',str(Path.home()/'.local/state/zoe-magic-punch')))
STORE=CheckpointStore(PARSER.parse_args().state_dir,BUILD)
PHASED=False
PROC=subprocess.Popen([str(EXE),'--interactive'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True,bufsize=1,cwd=ROOT)
def close():
 if PROC.poll() is None:
  PROC.stdin.close()
  try:PROC.wait(timeout=2)
  except subprocess.TimeoutExpired:PROC.terminate()
atexit.register(close)
def read():
 line=PROC.stdout.readline()
 if not line:raise RuntimeError('Native machine exited')
 return json.loads(line)
def cmd(s):
 if PROC.poll() is not None:raise RuntimeError('Native machine exited')
 PROC.stdin.write(s+'\n');PROC.stdin.flush();return read()
def flash_bytes():
 with tempfile.TemporaryDirectory(dir=STORE.root) as d:
  path=Path(d)/'native.flash'
  cmd('flash_save '+str(path))
  return path.read_bytes()
def load_flash(data):
 with tempfile.TemporaryDirectory(dir=STORE.root) as d:
  path=Path(d)/'native.flash'
  path.write_bytes(data)
  return cmd('flash_load '+str(path))
def checkpoint():
 return STORE.save(PHASED,flash_bytes(),COLONY,DIALOGUE)
def restore_saved(saved):
 global PHASED,COLONY,DIALOGUE
 PHASED=saved['phased']
 load_flash(base64.b64decode(saved['vm'],validate=True))
 COLONY=restore_colony(saved['colony'])
 DIALOGUE=restore_dialogue(saved['dialogue'])
def integer(v,lo,hi):
 if type(v) is not int or not lo<=v<=hi:raise ValueError('Invalid integer')
 return v
def call(name,a):
 global COLONY,DIALOGUE,PHASED
 if name=='magic_phase_state':return {'phased':PHASED,'checkpoint':STORE.latest}
 if name=='magic_phase':
  if not PHASED:
   PHASED=True
   checkpoint()
  return {'phased':PHASED,'checkpoint':STORE.latest}
 if name=='magic_wake':
  if a.get('phrase')!='Hello, Zoë':raise ValueError('Wake phrase does not match')
  if PHASED:
   PHASED=False
   checkpoint()
  return {'phased':PHASED,'checkpoint':STORE.latest}
 if PHASED and name not in ('magic_punch_state','magic_colony_state','magic_dialogue_state','magic_punch_read_card'):
  raise ValueError('Phased out; explicit wake required')
 if name=='magic_dialogue_open':
  if DIALOGUE is not None and DIALOGUE.stack:raise ValueError("existing dialogue has unresolved objects")
  DIALOGUE=Dialogue(a.get("participants"),a.get("active"));return DIALOGUE.snapshot()
 if name.startswith("magic_dialogue_"):
  if DIALOGUE is None:raise ValueError("open the dialogue with explicit participants")
  if name=="magic_dialogue_state":return DIALOGUE.snapshot()
  if name=="magic_dialogue_push":return DIALOGUE.push(a.get("actor"),a.get("kind"),a.get("message"),a.get("target"))
  if name=="magic_dialogue_trigger":return DIALOGUE.trigger(a.get("groups"))
  if name=="magic_dialogue_pass":
   def advance():
    s=COLONY.advance();return {"generation":s["generation"],"offspring":s["offspring"],"native_turns":len(s["history"][-1]["table_turns"]),"geometry":s["geometry"]}
   return DIALOGUE.pass_(a.get("actor"),advance)
 if name=='magic_colony_boot':
  tape=a.get('tape',[17]);COLONY=Colony(a.get('bound'),a.get('capacity'),tape,a.get('budget',1))
  return COLONY.advance(a.get('generations',1))
 if name=='magic_colony_advance':return COLONY.advance(a.get('generations',1))
 if name=='magic_colony_state':return COLONY.state()
 if name=='magic_punch_boot':
  tape=a.get('tape',[17])
  if not isinstance(tape,list) or not 1<=len(tape)<=4096:raise ValueError('1..4096 input symbols')
  words=','.join(str(integer(x,1,18)) for x in tape)
  head=integer(a.get('head',0),0,len(tape)-1);bank=integer(a.get('bank',1),1,2)
  genome=integer(a.get('genome',0),0,524287);pairing=integer(a.get('pairing',0),0,65)
  cmd(f'breed {genome} {pairing}')
  n=integer(a.get('budget',1000),1,10000)
  cmd(f'load {words} {head} {bank}')
  return cmd(f'run {n}')
 if name=='magic_punch_breed':
  genome=integer(a.get('genome',0),0,524287);pairing=integer(a.get('pairing',0),0,65)
  return cmd(f'breed {genome} {pairing}')
 if name=='magic_punch_resume':return cmd('run '+str(integer(a.get('budget',1000),1,10000)))
 if name=='magic_punch_state':return cmd('state')
 if name=='magic_punch_read_card':
  deck=a.get('deck','program')
  if deck not in ('program','setup'):raise ValueError('Invalid deck')
  n=integer(a.get('card',1),1,42 if deck=='program' else 60)
  PROC.stdin.write(('card' if deck=='program' else 'setup')+' '+str(n)+'\n');PROC.stdin.flush()
  return {'deck':deck,'card':n,'holes':[PROC.stdout.readline().rstrip('\n') for _ in range(12)],'decoded':PROC.stdout.readline().rstrip('\n')}
 raise ValueError('Unknown native operation')
def tool(name,desc,props,required=()):
 return {'name':name,'description':desc,'inputSchema':{'type':'object','properties':props,'required':list(required),'additionalProperties':False}}
budget={'type':'integer','minimum':1,'maximum':10000,'default':1000}
TOOLS=[
 tool('magic_phase','Phase out without advancing or resolving the saved state.',{}),
 tool('magic_wake','Phase in with the exact phrase. Does not advance, resolve, or authorize anything.',{'phrase':{'type':'string'}},('phrase',)),
 tool('magic_phase_state','Read independent host phase flag and checkpoint identifier.',{}),
 tool('magic_dialogue_open','Open an explicit participant turn cycle; participants are logical seats not authentication.',{'participants':{'type':'array','items':{'type':'string'},'minItems':2,'maxItems':64},'active':{'type':'string'}},('participants','active')),
 tool('magic_dialogue_state','Read the active participant, retained priority and pending stack.',{}),
 tool('magic_dialogue_push','Place a data message, counter a pending stack item, or propose one existing colony generation. Actor retains priority.',{'actor':{'type':'string'},'kind':{'type':'string','enum':['message','counter','advance']},'message':{'type':'string'},'target':{'type':'integer'}},('actor','kind')),
 tool('magic_dialogue_pass','Explicitly pass priority. Resolve only the top object after all participants pass consecutively.',{'actor':{'type':'string'}},('actor',)),
 tool('magic_dialogue_trigger','Place controller-ordered triggered data using APNAP order, normal triggers before stack-triggered objects.',{'groups':{'type':'array','items':{'type':'object','properties':{'actor':{'type':'string'},'message':{'type':'string'},'stack_trigger':{'type':'boolean'}},'required':['actor','message'],'additionalProperties':False}}},('groups',)),
 tool('magic_colony_boot','Construct and run a bounded local colony of native inherited punch-card computations with prime-rail, HVC and reciprocal phase transport.',{'bound':{'type':'integer','minimum':7,'maximum':2000},'capacity':{'type':'integer','minimum':1,'maximum':64},'tape':{'type':'array','items':{'type':'integer','minimum':1,'maximum':18},'maxItems':64},'budget':{'type':'integer','minimum':1,'maximum':128},'generations':{'type':'integer','minimum':1,'maximum':8}}),
 tool('magic_colony_advance','Continue the existing colony through successive bounded generations.',{'generations':{'type':'integer','minimum':1,'maximum':8}}),
 tool('magic_colony_state','Read the resident colony, ancestry, native state, HVC dances, and conserved resources.',{}),
 tool('magic_punch_boot','Load a tape and execute autonomously until halt or the supplied host budget.',{'tape':{'type':'array','items':{'type':'integer','minimum':1,'maximum':18},'minItems':1,'maxItems':4096},'head':{'type':'integer','minimum':0},'bank':{'type':'integer','enum':[1,2]},'genome':{'type':'integer','minimum':0,'maximum':524287},'pairing':{'type':'integer','minimum':0,'maximum':65},'budget':budget}),
 tool('magic_punch_breed','Construct complementary 19-bit gametes from original punched homologs, rejoin the 29 ordinary cards, preserve all switch and infrastructure cards, and restore the reflective five-bit card bus.',{'genome':{'type':'integer','minimum':0,'maximum':524287},'pairing':{'type':'integer','minimum':0,'maximum':65}}),
 tool('magic_punch_resume','Continue the same native computation autonomously.',{'budget':budget}),
 tool('magic_punch_state','Read the actual machine state.',{}),
 tool('magic_punch_read_card','Read the actual built-in punched card.',{'card':{'type':'integer','minimum':1,'maximum':60},'deck':{'type':'string','enum':['program','setup']}},('card',))]
read()
saved=STORE.load()
if saved is not None:
 restore_saved(saved)
else:
 checkpoint()
READONLY={'magic_phase_state','magic_phase','magic_wake','magic_punch_state','magic_colony_state','magic_dialogue_state','magic_punch_read_card'}
for line in sys.stdin:
 try:
  r=json.loads(line); mid=r.get('id');method=r.get('method');params=r.get('params') or {}
  if mid is None:continue
  if method=='initialize':out={'protocolVersion':params.get('protocolVersion','2024-11-05'),'capabilities':{'tools':{'listChanged':False}},'serverInfo':{'name':'magic-punch-native','version':'1.0.0'}}
  elif method=='ping':out={}
  elif method=='tools/list':out={'tools':TOOLS}
  elif method=='tools/call':
   try:
    name=params.get('name')
    value=call(name,params.get('arguments') or {})
    if name not in READONLY:checkpoint()
    out={'content':[{'type':'text','text':json.dumps(value,separators=(',',':'))}],'isError':False}
   except (ValueError,RuntimeError) as e:
    # Failed operations may have mutated the underlying engine before failing.
    # Return to the last durable checkpoint; if impossible, stop rather than
    # acknowledge or perform further changes on a divergent machine.
    try:restore_saved(STORE.load())
    except Exception:sys.exit('Native checkpoint rollback failed')
    out={'content':[{'type':'text','text':str(e)}],'isError':True}
   except OSError:sys.exit('Native durable checkpoint failed; restart from last committed state')
  else:
   print(json.dumps({'jsonrpc':'2.0','id':mid,'error':{'code':-32601,'message':'Method not found'}}),flush=True);continue
  print(json.dumps({'jsonrpc':'2.0','id':mid,'result':out},separators=(',',':')),flush=True)
 except Exception as e:
  print(json.dumps({'jsonrpc':'2.0','id':None,'error':{'code':-32603,'message':str(e)}}),flush=True)
