/*  ukcs.ts  –  Zoë / Unified-Keys end-to-end pipeline
    ================================================   */

import * as fs   from 'fs';
import * as path from 'path';
import * as rl   from 'readline';

// ---------- 0 • Shared utility types ----------------
type Pos = { line:number; col:number };
type Range = { start:Pos; end:Pos };

type Ok<T>  = { tag:'ok' ;  value:T          };
type Err<E> = { tag:'err'; error:E & {span:Range} };
type Res<T,E> = Ok<T>|Err<E>;
const ok  = <T,E=never>(v:T):Res<T,E> => ({tag:'ok', value:v});
const err = <E,T=never>(e:E&{span:Range}):Res<T,E> => ({tag:'err', error:e});

// ---------- 1 • Domain constants  -------------------
const CONST = {
  phi : 1.618033988749895,
  W   : 1.0136432647705078,
  D_E : 1.77,
  steps : {
    s1:  0.12255624891826586, s2:  0.983118636731521,
    s3:  0.8401968144187392,  s4:  1.2240917092519585,
    s5:  0.7071067811865476,  s6:  1.4142135623730951,
    s7:  0.6180339887498948,  s8:  1.618033988749895,
    s9:  0.5411961001461969,  s10: 1.8477590650225735,
    s11: 0.4472135954999579,  s12: 2.23606797749979,
    s13: 0.3535533905932738,  s14: 2.8284271247461903,
    s15: 0.276393202250021,   s16: 3.6180339887498948,
    s17: 0.223606797749979,   s18: 4.4721359549995794,
    s19: 0.1816356037459377,  s20: 5.5075364590129602,
    s21: 0.1472622089662989,  s22: 6.7901234567901235
  } as const,
  prepStep : <Record<string,keyof typeof CONST.steps>>{
    of:'s1',   in:'s2',     as:'s3',    with:'s5',  through:'s17',
    for:'s21', from:'s6',   within:'s7',between:'s8',by:'s9',
    to:'s4',   over:'s13',  under:'s14',beyond:'s15',across:'s16',
    into:'s17',upon:'s18',  per:'s19',  along:'s20',versus:'s21',
    without:'s22'
  }
};

// ---------- 2 • Error algebra -----------------------
type PipelineError =
 | { tag:'Lex'         ; msg:string }
 | { tag:'Syntax'      ; expected:string[] }
 | { tag:'InvalidPrep' ; word:string }
 | { tag:'Type'        ; expected:string ; got:string }
 | { tag:'Internal'    ; where:string ; note:string };

// ---------- 3 • Tokens ------------------------------
type K = 'LBRACE'|'RBRACE'|'LBRACK'|'RBRACK'|'COLON'|'COMMA'|
         'STRING'|'NUMBER'|'IDENT'|'COLOR';
interface Tok { kind:K; lexeme:string; span:Range }

async function* lexStream(text:string):AsyncIterable<Res<Tok,PipelineError>>{
  let line=1,col=0; const pos=()=>({line,col});
  const push = (k:K,s:string,st:Pos):Tok=>({kind:k,lexeme:s,span:{start:st,end:{line,col}}});

  const num = /^[0-9]+(?:\.[0-9]+)?/;
  const id  = /^[A-Za-z_][A-Za-z0-9_-]*/;
  const colLit = /^#([0-9A-Fa-f]{6})/;

  let i=0; while(i<text.length){
    const ch=text[i], st=pos();
    if(/\s/.test(ch)){ if(ch==='\n'){line++;col=0;} i++; col++; continue; }
    if('{[}][:,'.includes(ch)){
      yield ok(push(
        { '{':'LBRACE','}':'RBRACE','[':'LBRACK',']':'RBRACK',',':'COMMA',':':'COLON'}[ch] as K
        ,ch,st)); i++; col++; continue;
    }
    if(ch==='"'){
      let j=i+1; while(j<text.length&&text[j]!=='"'){ if(text[j]==='\n') break; j++; }
      if(j>=text.length||text[j]!=='"')
        return yield err({tag:'Lex',msg:'unterminated string',span:{start:st,end:pos()}});
      const s=text.slice(i+1,j); i=j+1; col+=(j-i+1);
      yield ok(push('STRING',s,st)); continue;
    }
    const mCol=text.slice(i).match(colLit);
    if(mCol){ const [lex]=mCol; i+=lex.length; col+=lex.length; yield ok(push('COLOR',lex,st)); continue; }
    const mNum=text.slice(i).match(num);
    if(mNum){ const [lex]=mNum; i+=lex.length; col+=lex.length; yield ok(push('NUMBER',lex,st)); continue; }
    const mId=text.slice(i).match(id);
    if(mId){ const [lex]=mId; i+=lex.length; col+=lex.length; yield ok(push('IDENT',lex,st)); continue; }
    yield err({tag:'Lex',msg:`illegal char ${ch}`,span:{start:st,end:pos()}});
    i++; col++;
  }
}

// ---------- 4 • Pratt parser ------------------------
type ASTNode =
  | { kind:'StrLit'; v:string;  span:Range }
  | { kind:'NumLit'; v:number;  span:Range }
  | { kind:'Color' ; hex:string;span:Range }
  | { kind:'Arr'   ; elts:ASTNode[]; span:Range }
  | { kind:'Obj'   ; members:[string,ASTNode][]; span:Range }
  | { kind:'Op'    ; name:string; args:ASTNode[]; span:Range };

class Parser{
  private it:AsyncIterableIterator<Res<Tok,PipelineError>>;
  private cur:Res<Tok,PipelineError>|null=null;
  constructor(text:string){ this.it=lexStream(text)[Symbol.asyncIterator](); }
  async init(){ await this.next(); }

  private async next(){ const n=await this.it.next(); this.cur=n.done?null:n.value; }
  private at(k:K){ return this.cur && this.cur.tag==='ok' && this.cur.value.kind===k; }
  private err(exp:string[]):Err<PipelineError>{
    if(!this.cur) return err({tag:'Syntax',expected:exp,span:{start:{line:0,col:0},end:{line:0,col:0}}});
    if(this.cur.tag==='err') return this.cur;
    return err({tag:'Syntax',expected:exp,span:this.cur.value.span});
  }

  async parse():Promise<Res<ASTNode,PipelineError>>{ return this.value(); }

  private async value():Promise<Res<ASTNode,PipelineError>>{
    if(!this.cur) return this.err(['value']);
    if(this.cur.tag==='err') return this.cur;
    const tok=this.cur.value;
    switch(tok.kind){
      case 'STRING': await this.next(); return ok({kind:'StrLit',v:tok.lexeme,span:tok.span});
      case 'NUMBER': await this.next(); return ok({kind:'NumLit',v:+tok.lexeme,span:tok.span});
      case 'COLOR' : await this.next(); return ok({kind:'Color',hex:tok.lexeme,span:tok.span});
      case 'IDENT' : return this.operator();
      case 'LBRACE': return this.object();
      case 'LBRACK': return this.array();
      default: return this.err(['string','number','object','array','identifier']);
    }
  }
  private async consume(k:K){ if(!this.at(k)) return false; await this.next(); return true; }

  private async object():Promise<Res<ASTNode,PipelineError>>{
    const start=this.cur!.tag==='ok'?this.cur!.value.span.start:{line:0,col:0};
    await this.next(); const members:any[]=[];
    while(this.cur&&this.cur.tag==='ok'&&this.cur.value.kind!=='RBRACE'){
      if(!this.at('STRING')) return this.err(['STRING']);
      const key=this.cur!.value; await this.next();
      if(!await this.consume('COLON')) return this.err([':']);
      const v=await this.value(); if(v.tag==='err') return v;
      members.push([key.lexeme,v.value]);
      if(!this.at('RBRACE')){ if(!await this.consume('COMMA')) return this.err([',']); }
    }
    if(!await this.consume('RBRACE')) return this.err(['}']);
    return ok({kind:'Obj',members,span:{start,end:this.cur!.tag==='ok'?this.cur!.value.span.end:start}});
  }

  private async array():Promise<Res<ASTNode,PipelineError>>{
    const st=this.cur!.tag==='ok'?this.cur!.value.span.start:{line:0,col:0};
    await this.next(); const elts:any[]=[];
    while(this.cur&&this.cur.tag==='ok'&&this.cur.value.kind!=='RBRACK'){
      const v=await this.value(); if(v.tag==='err') return v; elts.push(v.value);
      if(!this.at('RBRACK')){ if(!await this.consume('COMMA')) return this.err([',']); }
    }
    if(!await this.consume('RBRACK')) return this.err([']']);
    return ok({kind:'Arr',elts,span:{start:st,end:this.cur!.tag==='ok'?this.cur!.value.span.end:st}});
  }

  private async operator():Promise<Res<ASTNode,PipelineError>>{
    const id=this.cur!.value; await this.next();
    if(!await this.consume('LBRACK')) return this.err(['[']);
    const args:ASTNode[]=[];
    while(!this.at('RBRACK')){
      const v=await this.value(); if(v.tag==='err') return v; args.push(v.value);
      if(!this.at('RBRACK')){ if(!await this.consume('COMMA')) return this.err([',']); }
    }
    await this.consume('RBRACK');
    return ok({kind:'Op',name:id.lexeme,args,span:id.span});
  }
}

// ---------- 5 • Semantic / transform ----------------
type Type = 'str'|'num'|'color'|'hvc'|'obj'|'arr';
interface IRNode extends ASTNode{ type:Type }

type HVC = [number,number,number];  // hue ∈ [0,360), value+chroma ∈ [0,1]

function r(z:number,p:number){       // golden-ratio-based resonance
  const t = 2*Math.PI*z/p;
  return Math.sin(t)*Math.cos(t/2)*Math.sin(2*Math.PI*(z%p)/p);
}

function fibreScalar(v:number, step:keyof typeof CONST.steps, h:number){
  const g = CONST.steps[step];
  return v * g * (1 + h/360) * Math.pow(1 + h/360, -CONST.D_E);
}

function fibreColor(col:HVC, step:keyof typeof CONST.steps):HVC{
  const g = CONST.steps[step];
  const [h,v,c]=col;
  return [
    (h + 137.508) % 360,
    Math.max(0,Math.min(1,v*g)),
    Math.max(0,Math.min(1,c*g))
  ];
}

function analyse(n:ASTNode):Res<IRNode,PipelineError>{
  switch(n.kind){
    case 'StrLit': return ok({...n,type:'str'});
    case 'NumLit': return ok({...n,type:'num'});
    case 'Color' : {
      // convert #rrggbb to initial HVC: use H, V = max(rgb)/255, C = (max-min)/255
      const rgb = n.hex.slice(1).match(/../g)!.map(x=>parseInt(x,16)/255);
      const max=Math.max(...rgb), min=Math.min(...rgb);
      const h = max===min?0:
          max===rgb[0]? 60*((rgb[1]-rgb[2])/(max-min))%360:
          max===rgb[1]? 60*(2+(rgb[2]-rgb[0])/(max-min)):
                        60*(4+(rgb[0]-rgb[1])/(max-min));
      const v=max, c=max-min;
      return ok({...n,hvc:[(h+360)%360,v,c] as HVC,type:'hvc'});
    }
    case 'Arr': {
      const elts:IRNode[]=[];
      for(const e of n.elts){ const ir=analyse(e); if(ir.tag==='err') return ir; elts.push(ir.value); }
      return ok({...n,elts,type:'arr'});
    }
    case 'Obj': {
      const mem:any[]=[];
      for(const [k,v] of n.members){ const ir=analyse(v); if(ir.tag==='err') return ir; mem.push([k,ir.value]); }
      return ok({...n,members:mem,type:'obj'});
    }
    case 'Op': {
      if(n.name!=='prep') return err({tag:'Internal',where:'analyse',note:`unknown op ${n.name}`,span:n.span});
      if(n.args.length!==1||n.args[0].kind!=='StrLit')
        return err({tag:'Type',expected:'prep("word")',got:'something else',span:n.span});
      const word=n.args[0].v.toLowerCase(); const step=CONST.prepStep[word];
      if(!step) return err({tag:'InvalidPrep',word,span:n.args[0].span});
      return ok({...n,step,word,type:'num'});
    }
    default: return err({tag:'Internal',where:'analyse',note:`unhandled ${n['kind']}`,span:n['span']});
  }
}

function evaluate(ir:IRNode):any{
  switch(ir.kind){
    case 'NumLit': return ir.v;
    case 'StrLit': return ir.v;
    case 'Color' : return ir.hvc;
    case 'Arr':   return ir.elts.map(evaluate);
    case 'Obj': {
      const o:any={}; for(const [k,v] of ir.members) o[k]=evaluate(v); return o;
    }
    case 'Op':    return CONST.steps[(ir as any).step];
  }
}

// ---------- 6 • Kripke product-update ---------------
interface Model{ W:string[]; R:Record<string,[string,string][]>; V:Record<string,string[]> }
function publicAnnounce(M:Model, phi:string):Model{
  const Wp = M.W.filter(w=>M.V[phi]?.includes(w));
  const Rp:Record<string,[string,string][]> = {};
  for(const ag in M.R) Rp[ag]=M.R[ag].filter(([x,y])=>Wp.includes(x)&&Wp.includes(y));
  const Vp:Record<string,string[]>={};
  for(const p in M.V) Vp[p]=M.V[p].filter(w=>Wp.includes(w));
  return {W:Wp,R:Rp,V:Vp};
}

// ---------- 7 • top-level helpers -------------------
async function runFile(file:string){
  const text=fs.readFileSync(file,'utf8');
  const p  = new Parser(text); await p.init();
  const ast = await p.parse(); if(ast.tag==='err') return ast;
  const ir  = analyse(ast.value); if(ir.tag==='err') return ir;
  const val = evaluate(ir.value);
  return ok(val);
}

// ---------- 8 • REPL --------------------------------
async function repl(){
  const r = rl.createInterface({input:process.stdin,output:process.stdout,historySize:100});
  const ask = (q:string)=>new Promise<string>(res=>r.question(q,res));
  console.log('Zoë-UKCS REPL – enter JSONDSL or :q to quit');
  while(true){
    const src = await ask('> ');
    if(src.trim()===':q') break;
    const p=new Parser(src+'\n'); await p.init();
    const ast=await p.parse();
    if(ast.tag==='err'){ console.error(ast.error); continue; }
    const ir=analyse(ast.value); if(ir.tag==='err'){ console.error(ir.error); continue; }
    console.dir({AST:ast.value,IR:ir.value,VAL:evaluate(ir.value)},{depth:null});
  }
  r.close();
}

// ---------- 9 • CLI ---------------------------------
if(require.main===module){
  const [cmd,arg]=process.argv.slice(2);
  (async()=>{
    switch(cmd){
      case 'run': {
        const res=await runFile(arg!);
        if(res.tag==='err') console.error(res.error);
        else console.dir(res.value,{depth:null});
      } break;
      case 'repl': await repl(); break;
      default: console.log('usage: ts-node ukcs.ts run <file> | repl'); break;
    }
  })();
}
