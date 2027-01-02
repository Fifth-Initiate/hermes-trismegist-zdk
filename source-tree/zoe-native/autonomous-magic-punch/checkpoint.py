"""Host-owned data-only checkpoints; no execution or replay at restore."""
import base64, hashlib, json, os, stat, tempfile, fcntl
from pathlib import Path
from fractions import Fraction
from colony import Colony, Site
from priority import Dialogue

def canonical(obj):
    return json.dumps(obj,sort_keys=True,separators=(',',':'),ensure_ascii=False,allow_nan=False).encode()

def sha(b): return hashlib.sha256(b).hexdigest()

class CheckpointStore:
    def __init__(self,root,build):
        self.root=Path(root).expanduser().absolute()
        if any(c.isspace() for c in str(self.root)): raise ValueError('Checkpoint path requires no whitespace')
        self.root.mkdir(mode=0o700,parents=True,exist_ok=True)
        s=self.root.lstat()
        if not stat.S_ISDIR(s.st_mode) or s.st_uid!=os.getuid() or s.st_mode&0o077:
            raise RuntimeError('Checkpoint directory must be private and host-owned')
        self.fd=os.open(self.root/'lock',os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
        fcntl.flock(self.fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        self.build=build
        self.latest=None
    def write(self,path,data):
        fd,tmp=tempfile.mkstemp(dir=self.root)
        try:
            with os.fdopen(fd,'wb') as f:f.write(data);f.flush();os.fsync(f.fileno())
            os.replace(tmp,path)
            d=os.open(self.root,os.O_RDONLY|os.O_DIRECTORY)
            try:os.fsync(d)
            finally:os.close(d)
        finally:
            if os.path.exists(tmp):os.unlink(tmp)
    def load(self):
        pointer=self.root/'LATEST'
        if not pointer.exists():return None
        key=pointer.read_text().strip()
        if len(key)!=64 or any(c not in '0123456789abcdef' for c in key):raise ValueError('Invalid checkpoint pointer')
        data=(self.root/(key+'.json')).read_bytes()
        if sha(data)!=key:raise ValueError('Checkpoint checksum mismatch')
        s=json.loads(data)
        if s['format']!=1 or s['build']!=self.build:raise ValueError('Checkpoint requires the original native build')
        self.latest=key
        return s
    def save(self,phase,vm,colony,dialogue):
        s={'format':1,'build':self.build,'previous':self.latest,'phased':phase,
           'vm':base64.b64encode(vm).decode(),'colony':colony_data(colony),'dialogue':dialogue_data(dialogue)}
        data=canonical(s);key=sha(data)
        self.write(self.root/(key+'.json'),data)
        self.write(self.root/'LATEST',(key+'\n').encode())
        self.latest=key
        return key

def colony_data(c):
    return dict(tape=list(c.tape),budget=c.budget,capacity=c.capacity,primes=c.primes,
                sites=[[s.p,s.q] for s in c.sites],available=[[k,v] for k,v in sorted(c.available.items())],
                queen=[str(x) for x in c.queen],queen_genome=c.queen_genome,seed_field=c.seed_field,
                generation=c.generation,history=c.history,offspring=c.offspring,next_id=c.next_id)
def restore_colony(d):
    c=Colony.__new__(Colony)
    c.tape=tuple(d['tape']);c.budget=d['budget'];c.capacity=d['capacity'];c.primes=d['primes'];c.ps=set(c.primes)
    c.sites=[Site(*s) for s in d['sites']];c.available=dict(d['available']);c.queen=tuple(Fraction(x) for x in d['queen'])
    for k in ('queen_genome','seed_field','generation','history','offspring','next_id'):setattr(c,k,d[k])
    return c
def dialogue_data(d):
    if d is None:return None
    return dict(seats=list(d.seats),active=d.active,priority=d.priority,stack=d.stack,passed=d.passed,
                turn=d.turn,next_id=d.next_id,events=d.events)
def restore_dialogue(s):
    if s is None:return None
    d=Dialogue(s['seats'],s['seats'][s['active']])
    for k in ('active','priority','stack','passed','turn','next_id','events'):setattr(d,k,s[k])
    return d
