const ROWS=['12','11','0','1','2','3','4','5','6','7','8','9'];
const codes={' ':[]};for(let n=0;n<10;n++)codes[n]=[String(n)];
for(const [letters,zone,start] of [['ABCDEFGHI','12',1],['JKLMNOPQR','11',1],['STUVWXYZ','0',2]])[...letters].forEach((c,i)=>codes[c]=[zone,String(i+start)]);
const reverse=new Map(Object.entries(codes).map(([c,h])=>[h.sort().join(','),c]));
function decode(h){if(h.length!==12||h.some(r=>!/^([01]{80})$/.test(r)))throw Error('Invalid punched card');return Array.from({length:80},(_,i)=>{let v=reverse.get(ROWS.filter((_,j)=>h[j][i]==='1').sort().join(','));if(v===undefined)throw Error('Invalid punches at column '+(i+1));return v}).join('')}
const names=['','Aetherborn','Basilisk','Cephalid','Demon','Elf','Faerie','Giant','Harpy','Illusion','Juggernaut','Kavu','Leviathan','Myr','Noggle','Orc','Pegasus','Rhino','Sliver','Assassin','Lhurgoyf','Rat'];
class PunchVM{
 constructor(deck,tape,head=0,state=1){
  if(!tape.length||!Number.isInteger(head)||head<0||head>=tape.length||![1,2].includes(state)||tape.some(n=>!Number.isInteger(n)||n<1||n>18))throw Error('Invalid tape or head');
  this.deck=deck;this.prog=new Map;this.clock=[];this.ends={};
  for(const h of deck){let s=decode(h.holes);if(s[0]==='T'){let k=s.slice(1,4);if(this.prog.has(k))throw Error('Duplicate transition');this.prog.set(k,h)}else if(s[0]==='C'){this.clock.push(h)}else if(s[0]==='E'){this.ends[s[1]]=h}else throw Error('Unknown opcode')}
  if(this.prog.size!==36||this.clock.map(h=>decode(h.holes)[1]).join('')!=='IBVS'||!this.ends.G||!this.ends.W)throw Error('Incomplete deck');
  this.cells=new Map(tape.map((sym,i)=>[i,{sym,col:i<head?'G':'W',size:2+Math.abs(i-head),owner:'B',tap:false}]));
  for(const [i,col] of [[-1,'G'],[tape.length,'W']])this.cells.set(i,{sym:+decode(this.ends[col].holes).slice(2,4),col,size:2+Math.abs(i-head),owner:'B',tap:false})
  this.head=head;this.state=state;this.turns=0;this.steps=0;this.phase=0;this.startTurns=0;this.halted=false;this.log=[];this.current=null;this.control=null;
 }
 micro(){
  if(this.halted)return;
  const op=decode(this.clock[this.phase].holes)[1];this.current=this.clock[this.phase];let t=this.cells.get(this.head);
  if(op==='I'){
   this.startTurns=this.turns;this.log=[];
   if(!t||t.size!==2||t.owner!=='B')throw Error('Head invariant failed');
   let sym=t.sym;this.cells.delete(this.head);
   if(sym===20||sym===21){const h=this.ends[t.col];const s=decode(h.holes);const marker=+s.slice(2,4);if(marker!==sym)throw Error('Wrong boundary');
    this.cells.set(this.head+(t.col==='G'?-1:1),{sym:marker,col:t.col,size:3,owner:'B',tap:false});sym=+s.slice(4,6);this.log.push('Boundary card creates blank '+names[sym]);}
   this.control=this.prog.get(String(this.state)+String(sym).padStart(2,'0'));if(!this.control)throw Error('No matching card');
   const s=decode(this.control.holes);this.write=+s.slice(4,6);this.col=s[6];this.change=s[7]==='1';if(s[8]!== (this.change?'X':'R'))throw Error('Invalid controller form');
   for(const t of this.cells.values())t.owner='B';this.cells.set(this.head,{sym:this.write,col:this.col,size:2,owner:'A',tap:this.change});
   this.log.push('INFEST  '+names[sym]+' → '+names[this.write]+'  '+this.col+'  '+(this.change?'Xathrid / tapped':'Rotlung'));this.phase=1;
  }else if(op==='B'){
   for(const t of this.cells.values())if(t.col===this.col)t.size+=2;
   this.cells.get(this.head).tap=false;this.log.push('CLEANSING BEAM  +2 '+this.col);
   this.phase=this.change?3:2;if(this.change)this.log.push('MESMERIC ORB  skip Coalition Victory');
  }else if(op==='V'){
   this.log.push(this.col==='B'?'COALITION VICTORY  HALT':'COALITION VICTORY  continue');
   if(this.col==='B'){this.halted=true;this.steps++}else this.phase=3;
  }else if(op==='S'){
   for(const t of this.cells.values())t.size--;
   this.head+=this.col==='W'?-1:1;
   this.state=1+((this.state-1+(this.turns+1-this.startTurns))%2);
   this.log.push('SOUL SNUFFERS  head '+this.head+' · bank '+this.state);
   if([...this.cells].some(([i,t])=>t.size!==2+Math.abs(i-this.head)))throw Error('Distance invariant failed');
   this.steps++;this.phase=0;
  }
  this.turns++;
 }
 step(){let n=this.steps;while(this.steps===n&&!this.halted)this.micro()}
}
if(typeof module!=='undefined')module.exports={PunchVM,decode,names};
