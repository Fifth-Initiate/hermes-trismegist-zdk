import json,os,subprocess,sys,tempfile,unittest
from pathlib import Path
ROOT=Path(__file__).resolve().parent
class Host:
 def __init__(self,root):
  self.p=subprocess.Popen([sys.executable,str(ROOT/'mcp.py')],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,env=dict(os.environ,ZOE_PUNCH_STATE_DIR=root))
  self.n=0
 def call(self,name,**args):
  self.n+=1
  self.p.stdin.write(json.dumps({'jsonrpc':'2.0','id':self.n,'method':'tools/call','params':{'name':name,'arguments':args}})+'\n');self.p.stdin.flush()
  line=self.p.stdout.readline()
  if not line:raise RuntimeError(self.p.stderr.read())
  r=json.loads(line)['result']
  return r['isError'],r['content'][0]['text']
 def get(self,name,**args):
  err,s=self.call(name,**args)
  assert not err,s
  return json.loads(s)
 def close(self):
  self.p.stdin.close();self.p.wait(timeout=30);self.p.stdout.close();self.p.stderr.close()
class CheckpointTest(unittest.TestCase):
 def test_restart_and_wake_are_inert(self):
  with tempfile.TemporaryDirectory() as d:
   h=Host(d)
   self.assertEqual(h.get('magic_punch_state')['steps'],0)
   h.get('magic_punch_boot',tape=[17],genome=7,pairing=3,budget=2)
   h.get('magic_colony_boot',bound=7,capacity=1,budget=1)
   h.get('magic_dialogue_open',participants=['One','Two'],active='One')
   h.get('magic_dialogue_push',actor='One',kind='advance')
   h.get('magic_dialogue_push',actor='One',kind='message',message='pending')
   h.get('magic_dialogue_pass',actor='One')
   names=['magic_punch_state','magic_colony_state','magic_dialogue_state']
   before=[h.get(n) for n in names]
   phased=h.get('magic_phase');self.assertTrue(phased['phased'])
   frozen=json.loads((Path(d)/(phased['checkpoint']+'.json')).read_text())
   self.assertTrue(h.call('magic_dialogue_pass',actor='Two')[0])
   self.assertTrue(h.call('magic_punch_resume',budget=1)[0])
   h.close()
   h=Host(d)
   self.assertEqual([h.get(n) for n in names],before)
   self.assertEqual(h.get('magic_phase_state'),phased)
   self.assertTrue(h.call('magic_wake',phrase='wrong')[0])
   wake=h.get('magic_wake',phrase='Hello, Zoë')
   self.assertFalse(wake['phased'])
   thawed=json.loads((Path(d)/(wake['checkpoint']+'.json')).read_text())
   self.assertEqual(thawed['previous'],phased['checkpoint'])
   for field in ('vm','colony','dialogue'):self.assertEqual(frozen[field],thawed[field])
   self.assertEqual([h.get(n) for n in names],before)
   h.close()
   h=Host(d)
   self.assertEqual([h.get(n) for n in names],before)
   self.assertFalse(h.get('magic_phase_state')['phased'])
   h.get('magic_dialogue_pass',actor='Two')
   self.assertEqual(len(h.get('magic_dialogue_state')['stack']),1)
   h.close()
   self.assertGreater(len(list(Path(d).glob('*.json'))),2)
if __name__=='__main__':unittest.main()
