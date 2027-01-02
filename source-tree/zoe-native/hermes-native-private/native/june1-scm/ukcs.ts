/* June 1 2025 UKCS source, data-only implementation of token -> AST -> typed IR -> value.
   Source legacy mapping and inherited canonical mapping are explicit separate profiles.
   Source spans use UTF-16 offsets, one-based lines/columns, exclusive end.
*/
import {readFileSync} from "node:fs";
import {pathToFileURL} from "node:url";
type Pos={offset:number,line:number,col:number};
type Span={start:Pos,end:Pos};
type Tok={kind:string,text:string,span:Span};
type AST={kind:string,span:Span,v?:unknown,hex?:string,elts?:AST[],members?:[string,AST][],name?:string,args?:AST[]};
type IR=AST&{type:string,value?:unknown,step?:number,hvc?:[number,number,number],elts?:IR[],members?:[string,IR][]};
type Profile="source-june1"|"canonical";
const stepValues=[0.12255624891826586,0.983118636731521,0.8401968144187392,1.2240917092519585,0.7071067811865476,1.4142135623730951,0.6180339887498948,1.618033988749895,0.5411961001461969,1.8477590650225735,0.4472135954999579,2.23606797749979,0.3535533905932738,2.8284271247461903,0.276393202250021,3.6180339887498948,0.223606797749979,4.4721359549995794,0.1816356037459377,5.5075364590129602,0.1472622089662989,6.7901234567901235];
const sourceMapping=new Map(Object.entries({of:1,in:2,as:3,with:5,through:17,for:21,from:6,within:7,between:8,by:9,to:4,over:13,under:14,beyond:15,across:16,into:17,upon:18,per:19,along:20,versus:21,without:22}));
const canonicalData=JSON.parse(readFileSync(new URL("./config.json",import.meta.url),"utf8")).prepositions;
const canonicalMapping=new Map<string,number>(canonicalData.map((r:any,i:number)=>[r.name.toLowerCase(),i+1]));
const canonicalValues=canonicalData.map((r:any)=>r.s);
class Failure extends Error{
 readonly tag:string; readonly span:Span;
 constructor(tag:string,message:string,span:Span){super(message);this.tag=tag;this.span=span}
}
class Lexer{
 private i=0; private line=1;private col=1;
 readonly source:string;
 constructor(source:string){this.source=source}
 pos():Pos{return {offset:this.i,line:this.line,col:this.col}}
 advance(s:string){for(let i=0;i<s.length;i++){const c=s[i];if(c==="\n"){this.line++;this.col=1}else this.col++}this.i+=s.length}
 read():Tok{
  const w=/\s*/y;w.lastIndex=this.i;this.advance(w.exec(this.source)![0]);
  const start=this.pos(),c=this.source[this.i];
  if(c===undefined)return {kind:"EOF",text:"",span:{start,end:start}};
  const token=(kind:string,text:string)=>{this.advance(text);return {kind,text,span:{start,end:this.pos()}}};
  if("{}[]:,".includes(c))return token(c,c);
  if(c==='"'){
    // No spaces are part of the grammar: use the exact JSON quoted-token expression.
    const quoted=/"(?:[^"\\\u0000-\u001f]|\\(?:["\\/bfnrt]|u[0-9a-fA-F]{4}))*"/y;
    quoted.lastIndex=this.i;const m=quoted.exec(this.source);if(m)return token("STRING",m[0]);
    throw new Failure("Lex","malformed quoted string",{start,end:start})
  }
  for(const [kind,pattern] of [["COLOR",/#[0-9a-fA-F]{6}(?![0-9a-fA-F])/y],["NUMBER",/-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/y],["IDENT",/[A-Za-z_][A-Za-z0-9_-]*/y]] as const){
    pattern.lastIndex=this.i;const m=pattern.exec(this.source);if(m)return token(kind,m[0])
  }
  this.advance(c);throw new Failure("Lex","illegal token",{start,end:this.pos()})
 }
}
class Parser{
 private lex:Lexer;private tok:Tok;private depth=0;private count=0;
 constructor(s:string){this.lex=new Lexer(s);this.tok=this.lex.read()}
 next(){const t=this.tok;this.tok=this.lex.read();return t}
 at(k:string){return this.tok.kind===k}
 take(k:string){if(!this.at(k))throw new Failure("Syntax","expected "+k,this.tok.span);return this.next()}
 parse():AST{const v=this.value();this.take("EOF");return v}
 value():AST{
  if(++this.depth>128||++this.count>250000)throw new Failure("Bounds","structure exceeds parser limits",this.tok.span)
  try{
    if(this.at("STRING")){const t=this.next();return {kind:"StrLit",v:JSON.parse(t.text),span:t.span}}
    if(this.at("NUMBER")){const t=this.next();return {kind:"NumLit",v:t.text,span:t.span}}
    if(this.at("COLOR")){const t=this.next();return {kind:"Color",hex:t.text,span:t.span}}
    for(const v of ["true","false","null"]){if(this.at("IDENT")&&this.tok.text===v){const t=this.next();return {kind:v==="null"?"NullLit":"BoolLit",v:JSON.parse(v),span:t.span}}}
    if(this.at("{")){
      const start=this.next().span.start, members:[string,AST][]=[],keys=new Set<string>();
      if(!this.at("}"))while(true){
        const keyt=this.take("STRING"),key=JSON.parse(keyt.text);if(keys.has(key))throw new Failure("Syntax","duplicate object member",keyt.span);keys.add(key);
        this.take(":");members.push([key,this.value()]);if(this.at("}"))break;this.take(",");
      }
      return {kind:"Obj",members,span:{start,end:this.take("}").span.end}}
    }
    if(this.at("[")){
      const start=this.next().span.start,elts:AST[]=[];
      if(!this.at("]"))while(true){elts.push(this.value());if(this.at("]"))break;this.take(",")}
      return {kind:"Arr",elts,span:{start,end:this.take("]").span.end}}
    }
    if(this.at("IDENT")){
      const id=this.next(),args:AST[]=[];this.take("[");
      if(!this.at("]"))while(true){args.push(this.value());if(this.at("]"))break;this.take(",")}
      return {kind:"Op",name:id.text,args,span:{start:id.span.start,end:this.take("]").span.end}}
    }
    throw new Failure("Syntax","expected value",this.tok.span)
  }finally{this.depth--}
 }
}
function color(hex:string):[number,number,number]{
 const [r,g,b]=hex.slice(1).match(/../g)!.map(x=>parseInt(x,16)/255),max=Math.max(r,g,b),min=Math.min(r,g,b),c=max-min;
 let sector=c===0?0:max===r?(g-b)/c:max===g?2+(b-r)/c:4+(r-g)/c;
 return [((sector%6)+6)%6*Math.PI/3,max,c];
}
function analyze(n:AST,profile:Profile):IR{
 switch(n.kind){
  case "StrLit":return {...n,type:"str",value:n.v};
  case "NumLit":return {...n,type:"decimal",value:{decimal:n.v}};
  case "NullLit":return {...n,type:"null",value:null};
  case "BoolLit":return {...n,type:"bool",value:n.v};
  case "Color":{const hvc=color(n.hex!);return {...n,type:"hvc",hvc,value:hvc}}
  case "Arr":return {...n,type:"arr",elts:n.elts!.map(e=>analyze(e,profile))};
  case "Obj":return {...n,type:"obj",members:n.members!.map(([k,v])=>[k,analyze(v,profile)])};
  case "Op":{
   if(n.name!=="prep")throw new Failure("Type","unsupported operator",n.span);
   if(n.args?.length!==1||n.args[0].kind!=="StrLit")throw new Failure("Type","prep requires one quoted word",n.span);
   const map=profile==="source-june1"?sourceMapping:canonicalMapping,vs=profile==="source-june1"?stepValues:canonicalValues,step=map.get(String(n.args[0].v).toLowerCase());
   if(step===undefined)throw new Failure("InvalidPrep","word absent from selected source register",n.args[0].span);
   return {...n,type:"num",step,value:vs[step-1]};
  }
  default: throw new Failure("Internal","unsupported AST form",n.span)
 }
}
function evaluate(n:IR):unknown{
 if(n.kind==="Obj")return Object.fromEntries(n.members!.map(([k,v])=>[k,evaluate(v)]));
 if(n.kind==="Arr")return n.elts!.map(evaluate);return n.value;
}
export function publicAnnounce(M:{W:string[],R:Record<string,[string,string][]>,V:Record<string,string[]>},phi:string){
 const W=M.W.filter(w=>M.V[phi]?.includes(w)),keep=new Set(W);
 return {W,R:Object.fromEntries(Object.entries(M.R).map(([a,e])=>[a,e.filter(([x,y])=>keep.has(x)&&keep.has(y))])),V:Object.fromEntries(Object.entries(M.V).map(([a,w])=>[a,w.filter(x=>keep.has(x))]))}
}
export function ukcs(source:string,profile:Profile="canonical"){
 if(typeof source!=="string"||source.length>2_000_000||!["source-june1","canonical"].includes(profile))throw RangeError("source/profile outside bounds");
 try{const ast=new Parser(source).parse(),ir=analyze(ast,profile);return {tag:"ok",profile,source,ast,ir,value:evaluate(ir)}}
 catch(e){if(e instanceof Failure)return {tag:"err",profile,source,error:{tag:e.tag,message:e.message,span:e.span}};throw e}
}
if(process.argv[1]&&pathToFileURL(process.argv[1]).href===import.meta.url){
 const [file,profile]=process.argv.slice(2);if(!file)throw Error("usage: node ukcs.ts file [canonical|source-june1]");
 const out=ukcs(readFileSync(file,"utf8"),(profile??"canonical") as Profile);console.log(JSON.stringify(out,null,2));if(out.tag==="err")process.exitCode=1
}
