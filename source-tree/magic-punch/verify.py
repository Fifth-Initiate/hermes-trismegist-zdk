from machine import *
from random import Random
d=load('program.deck.json')
# Independent transcription as triples in Table II order: next symbol, signed head move, next state.
a=[(18,-1,1),(5,1,1),(18,-1,1),(1,1,1),(4,-1,1),(8,1,1),(10,1,1),(6,-1,1),(6,1,1),(9,-1,1),(12,-1,2),(9,-1,2),(2,-1,2),(15,1,1),(16,-1,1),(17,1,2),(19,0,0),(3,1,1)]
b=[(3,1,2),(3,1,2),(2,-1,2),(5,1,2),(1,-1,2),(11,1,1),(8,1,2),(7,-1,2),(10,1,2),(7,-1,2),(6,1,1),(10,1,2),(15,1,2),(15,1,2),(14,-1,2),(18,1,2),(18,-1,1),(13,-1,2)]
for q,rs in enumerate((a,b),1):
 for s,(w,direction,nq) in enumerate(rs,1):
  m=Machine(d,[3,s,3],1,q);old=m.head;r=m.step()
  assert m.cells[old].symbol==w and m.halted==(nq==0)
  if nq: assert m.head==old+direction and m.state==nq and m.turns==(3 if nq!=q else 4)
  else: assert m.turns==3 and m.cells[old].colour=='B'
# Independent sparse tape machine compared to physical token distance updates including boundaries.
rng=Random(2019);total=halts=extensions=0
for trial in range(100):
 tape=[rng.randrange(1,19) for _ in range(rng.randint(1,12))];head=rng.randrange(len(tape));q=rng.choice([1,2]);m=Machine(d,tape,head,q);sparse=dict(enumerate(tape))
 for _ in range(100):
  r=(a,b)[q-1][sparse.get(head,3)-1];w,move,nq=r
  sparse[head]=w;before=len(m.cells);m.step();total+=1
  extensions+=len(m.cells)>before
  if nq==0:
   assert m.halted;halts+=1;break
  head+=move;q=nq
  assert (head,q)==(m.head,m.state)
  assert all(m.cells[i].symbol==v for i,v in sparse.items())
  assert all(t.symbol==sparse.get(i,3) for i,t in m.cells.items() if t.symbol not in (20,21))
print('All 36 Table II transitions; 100 independent initial tapes;',total,'steps,',extensions,'end extensions,',halts,'halts; exact correspondence.')
