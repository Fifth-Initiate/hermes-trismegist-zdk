"""Bounded local colony of native punch-card computations.

Citrus-inspired ancestry is a data vector, not a biological genome.
No network, self-installation, code generation, or external propagation.
"""
from fractions import Fraction as F
from pathlib import Path
from math import gcd, log2, log, sin, cos, pi, tau, sqrt, floor
from dataclasses import dataclass
import json, subprocess, hashlib
EXE=Path(__file__).with_name("punchvm")
RAILS=(1,5,7,11)
W=F(531441,524288)
MASK=(1<<19)-1
PHI=(1+sqrt(5))/2
GOLDEN=137.508*pi/180 # exact conversion of the original HVC source's decimal
def primes(n):
    a=bytearray(b'\x01')*(n+1);a[:2]=b'\x00\x00'
    for p in range(2,int(sqrt(n))+1):
        if a[p]:a[p*p:n+1:p]=b'\x00'*((n-p*p)//p+1)
    return [p for p in range(2,n+1) if a[p]]
def mobius(n):
    k=0;p=2
    while p*p<=n:
        if n%p==0:
            n//=p;k+=1
            if n%p==0:return 0
        p+=1
    return (-1)**(k+(n>1))
def ramanujan(q,n):
    return sum(d*mobius(q//d) for d in range(1,q+1) if q%d==0 and n%d==0)
def hvc(depth,pos,siblings):
    return ((depth*GOLDEN)%tau,F(pos,siblings or 1),F(1,depth+1))
def hvc_read(depth,pos,siblings):
    h,v,c=hvc(depth,pos,siblings)
    return [h,float(v),float(c)]
def cross(a,b):
    v=tuple((x+y)/2 for x,y in zip(a,b))
    assert sum(v)==1
    return v
def ancestry(v):
    return [str(x) for x in v]
def parent(i):
    return tuple(F(j==i) for j in range(5))
def deck_run(tape,mask,pair,budget):
    r=subprocess.run([str(EXE),"--tape",",".join(map(str,tape)),"--genome",str(mask),
                      "--pairing",str(pair),"--steps",str(budget)],check=True,capture_output=True,text=True,timeout=10)
    o=json.loads(r.stdout)
    assert o["genome"]^o["complement"]==MASK and o["gamete_a"]+o["gamete_b"]==29
    assert o["doppler"]["committed"]==o["steps"]
    return o
@dataclass(frozen=True)
class Site:
    p:int
    q:int
    @property
    def centre(self):return (self.p+self.q)//2
    @property
    def rail(self):return (self.p%12,self.q%12)
    @property
    def phase(self):return tau*log2(F(self.p,5))
    @property
    def score(self):return ramanujan(12,self.q-self.p)**2+ramanujan(5,self.q-self.p)**2
def address(s):
    return {"p":s.p,"q":s.q,"centre":s.centre,"mod12":list(s.rail),
            "mod6":[s.p%6,s.q%6],"octave_winding":floor(s.phase/tau),
            "phase":s.phase%tau,"residue_phase":[tau*float(F(r,12)*W)%tau for r in s.rail],"fivefold":log(s.p)*sin(tau*(s.p%5)/5),
            "ramanujan":[ramanujan(12,s.q-s.p),ramanujan(5,s.q-s.p)],
            "score":s.score}
class Colony:
    def __init__(self,bound=127,capacity=8,tape=(17,),budget=4):
        if type(bound)!=int or not 7<=bound<=2000 or type(capacity)!=int or not 2<=capacity<=16:raise ValueError("bounded colony: 7..2000, 2..16 sites")
        if not tape or len(tape)>64 or any(type(x)!=int or not 1<=x<=18 for x in tape):raise ValueError("invalid tape")
        if type(budget)!=int or not 1<=budget<=128:raise ValueError("budget 1..128")
        self.tape=tuple(tape);self.budget=budget;self.capacity=capacity
        self.primes=primes(bound);self.ps=set(self.primes)
        self.sites=[Site(p,p+2) for p in self.primes if p+2 in self.ps]
        self.sites=self.sites[:max(2,capacity*2)]
        self.available={i:1 for i in range(len(self.sites))}
        self.queen=tuple(F(1,4) if i<4 else F(0) for i in range(5))
        self.queen_genome=0;self.generation=0;self.history=[];self.offspring=[];self.next_id=0
    def goldbach(self,s):
        z=2*s.centre
        return [Site(p,z-p) for p in self.primes if p<=z-p and z-p in self.ps]
    def advance(self,rounds=1):
        if type(rounds)!=int or not 1<=rounds<=8:raise ValueError("1..8 generations")
        for _ in range(rounds):
            self.generation+=1
            # one finite habitat per site; no outside processes or unbounded growth
            # nearest unoccupied reciprocal sites rotate through the source order.
            ids=sorted(self.available,key=lambda j:(self.available[j]<=0,(j-self.generation+1)%len(self.sites)))
            ids=[j for j in ids if self.available[j]>0][:self.capacity]
            if not ids:
                self.available={j:1 for j in self.available};continue
            dances=[];new=[];cost=0
            for rank,j in enumerate(ids):
                s=self.sites[j];self.available[j]-=1;cost+=1
                pairs=self.goldbach(s)
                # The actual complementary-pair carrier retains the centre. The fourth
                # founder family is joined by an explicit fifth founder (separate lineage).
                a=pairs[(self.generation-1+rank)%len(pairs)]
                lineage=cross(self.queen,parent((self.generation-1)%5))
                # Exact binary address of the selected pair feeds the existing native AAC
                # mask; native generation reconstructs the original 29-card deck.
                selector=(a.p^a.q)&MASK;donor=(a.p<<9|a.q)&MASK
                mask=(self.queen_genome&selector)|(donor&(MASK^selector));pair=(a.centre+s.centre)%66
                o=deck_run(self.tape,mask,pair,self.budget)
                d=o["doppler"]
                # Both voices share the same immutable tape and clock source; use
                # original logarithmic phase and its conjugate, retaining the sign.
                theta=s.phase+tau*log2(float(W))*self.generation
                forward=(theta+d["phase"])%tau;retrograde=(-theta+d["phase"])%tau
                common=[(cos(forward)+cos(retrograde))/2,(sin(forward)+sin(retrograde))/2]
                dance={"site":address(s),"complementary":address(a),"hvc":hvc_read(self.generation,rank,len(ids)),
                       "forward":forward,"retrograde":retrograde,"common":common,
                       "duration":o["turns"],"native":o,"patriline":self.generation%5,
                       "kinship_within":"3/4","ancestry":ancestry(lineage)}
                # exact state remains as data, including halted children
                child={"id":self.next_id,"mother_generation":self.generation-1,
                       "parents":[ancestry(self.queen),ancestry(parent((self.generation-1)%5))],
                       "ancestry":ancestry(lineage),"parent_genomes":[self.queen_genome,donor],"crossover":selector,"native_genome":mask,"pairing":pair,"site":j,
                       "state_hash":hashlib.sha256(json.dumps(o,sort_keys=True).encode()).hexdigest()}
                self.next_id+=1;new.append(child);dances.append(dance)
            # Drone's exact integer mass; queen stores accepted data and recirculates resources.
            total=sum(x["complementary"]["score"] for x in dances)
            if total:
                for x in dances:x["recruitment"]=str(F(x["complementary"]["score"],total))
            else:
                for x in dances:x["recruitment"]=str(F(1,len(dances)))
            assert sum(F(x["recruitment"]) for x in dances)==1
            strongest=max(range(len(dances)),key=lambda i:(F(dances[i]["recruitment"]),-i))
            self.queen=tuple(F(x) for x in new[strongest]["ancestry"]);self.queen_genome=new[strongest]["native_genome"]
            for j in ids:self.available[j]+=1
            assert sum(self.available.values())==len(self.sites)
            self.offspring=new
            self.history.append({"generation":self.generation,"queen":ancestry(self.queen),
                                 "workers":dances,"offspring":new,"drone_pair_count":sum(len(self.goldbach(self.sites[j])) for j in ids),
                                 "resource_exchange":{"used":cost,"returned":cost,"available":sum(self.available.values())}})
            self.history=self.history[-8:]
        return self.state()
    def state(self):
        return {"generation":self.generation,"capacity":self.capacity,"habitat":len(self.sites),
                "queen":ancestry(self.queen),"queen_genome":self.queen_genome,"offspring":self.offspring,"history":self.history}
if __name__=="__main__":
    print(json.dumps(Colony().advance(5),separators=(",",":")))
