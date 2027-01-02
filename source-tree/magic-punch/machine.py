"""Punch-card interpreter for Churchill/Biderman/Herrick (2019) Table II.
Only the executable hole matrix determines transitions. Labels are not instructions.
"""
from dataclasses import dataclass
import argparse,json,pathlib
ROWS=('12','11','0','1','2','3','4','5','6','7','8','9')
CODES={' ':(),**{str(n):(str(n),) for n in range(10)}}
for letters,zone,start in [('ABCDEFGHI','12',1),('JKLMNOPQR','11',1),('STUVWXYZ','0',2)]:
    for i,c in enumerate(letters,start): CODES[c]=(zone,str(i))
REVERSE={frozenset(v):k for k,v in CODES.items()}
def encode(text):
    text=text.ljust(80)
    if len(text)!=80: raise ValueError('80 columns required')
    return [''.join('1' if r in CODES[c] else '0' for c in text) for r in ROWS]
def decode(holes):
    if len(holes)!=12 or any(len(r)!=80 or set(r)-{'0','1'} for r in holes): raise ValueError('12 by 80 binary hole matrix required')
    return ''.join(REVERSE[frozenset(r for r,bit in zip(ROWS,col) if bit=='1')] for col in zip(*holes))
NAMES=['','Aetherborn','Basilisk','Cephalid','Demon','Elf','Faerie','Giant','Harpy','Illusion','Juggernaut','Kavu','Leviathan','Myr','Noggle','Orc','Pegasus','Rhino','Sliver','Assassin','Lhurgoyf','Rat']
@dataclass
class Token:
    symbol:int
    colour:str
    size:int
    owner:str='B'
    tapped:bool=False
class Machine:
    def __init__(self,deck,tape,head=0,state=1):
        self.rules={};self.clock=[];self.ends={}
        for h in deck:
            s=decode(h['holes'])
            if s[0]=='T':
                k=(int(s[1]),int(s[2:4]))
                if k in self.rules:raise ValueError('duplicate trigger')
                self.rules[k]=(int(s[4:6]),s[6],bool(int(s[7])),s[8])
            elif s[0]=='C':self.clock.append(s[1])
            elif s[0]=='E':self.ends[s[1]]=(int(s[2:4]),int(s[4:6]))
            else:raise ValueError('unknown opcode')
        assert set(self.rules)=={(q,a) for q in (1,2) for a in range(1,19)}
        assert self.clock==list('IBVS') and set(self.ends)=={'G','W'}
        if not tape or not 0<=head<len(tape) or state not in (1,2) or any(not 1<=a<=18 for a in tape):raise ValueError('invalid state or tape')
        self.cells={i:Token(a,'G' if i<head else 'W',abs(i-head)+2) for i,a in enumerate(tape)}
        for i,c in [(-1,'G'),(len(tape),'W')]:
            marker,_=self.ends[c];self.cells[i]=Token(marker,c,abs(i-head)+2)
        self.head=head;self.state=state;self.turns=0;self.steps=0;self.halted=False;self.events=[]
    def snapshot(self):
        return {'state':self.state,'head':self.head,'turns':self.turns,'steps':self.steps,'halted':self.halted,'tokens':[{'position':i,'symbol':a.symbol,'name':NAMES[a.symbol],'colour':a.colour,'size':a.size,'owner':a.owner,'tapped':a.tapped} for i,a in sorted(self.cells.items())]}
    def step(self):
        if self.halted: raise ValueError('halted')
        self.events=[]
        # INFEST: the size-two tape cell expires. Expand boundary through the marker and blank trigger.
        hot=[i for i,t in self.cells.items() if t.size==2]
        assert hot==[self.head], hot
        p=self.head;old=self.cells.pop(p);assert old.owner=='B'
        sym=old.symbol
        if sym in (20,21):
            col=old.colour;marker,blank=self.ends[col];assert marker==sym
            self.cells[p+(-1 if col=='G' else 1)]=Token(marker,col,3)
            self.events.append(f'Boundary {NAMES[marker]} extends; read {NAMES[blank]}')
            sym=blank
        write,col,tap,kind=self.rules[(self.state,sym)]
        assert kind==('X' if tap else 'R')
        for t in self.cells.values():t.owner='B'
        self.cells[p]=Token(write,col,2,'A',tap)
        self.events.append(f'Infest: {NAMES[sym]} -> {kind} -> {NAMES[write]} {col}'+(' tapped' if tap else ''))
        # The physical clock is read from punched spell cards, not a transition table in the interpreter.
        count=1
        for op in self.clock[1:]:
            if op=='B':
                for t in self.cells.values():
                    if t.colour==col:t.size+=2
                self.cells[p].tapped=False
                self.events.append(f'Cleansing Beam: +2 to {col}')
                if tap:self.events.append('Mesmeric Orb: skip Coalition Victory')
                count+=1
            elif op=='V':
                if tap:continue
                count+=1
                if col=='B':
                    self.events.append('Coalition Victory: Alice wins')
                    self.halted=True;break
                self.events.append('Coalition Victory: no blue token, continue')
            elif op=='S':
                assert col in ('G','W')
                for t in self.cells.values():t.size-=1
                count+=1;self.head+=-1 if col=='W' else 1
                self.events.append('Soul Snuffers: -1 to all; new head '+str(self.head))
        self.turns+=count;self.steps+=1
        if not self.halted:
            self.state=1+((self.state-1+count)%2)
            assert all(t.size==abs(i-self.head)+2 for i,t in self.cells.items())
            assert self.cells[self.head].owner=='B'
        return self.snapshot()
def load(path):return json.loads(pathlib.Path(path).read_text())
if __name__=='__main__':
    here=pathlib.Path(__file__).parent
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--deck',default=str(here/'program.deck.json'));p.add_argument('--tape',default='17');p.add_argument('--head',type=int,default=0);p.add_argument('--state',type=int,default=1);p.add_argument('--steps',type=int,default=100);p.add_argument('--trace',action='store_true')
    a=p.parse_args();m=Machine(load(a.deck),list(map(int,a.tape.split(','))),a.head,a.state)
    for _ in range(a.steps):
        if m.halted:break
        m.step()
        if a.trace:print(json.dumps({'events':m.events,**m.snapshot()}))
    print(json.dumps(m.snapshot(),indent=2))
