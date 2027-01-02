import {spawn,spawnSync} from 'node:child_process';
import {fileURLToPath} from 'node:url';
import {resolve,dirname} from 'node:path';
import {createInterface} from 'node:readline';
const here=dirname(fileURLToPath(import.meta.url)),root=resolve(here,'..');
function linuxArch(){
 const arch={x64:'amd64',arm64:'arm64'}[process.arch];
 if(process.platform!=='linux'||!arch)throw Error('Native execution requires Linux x64 or arm64');
 return arch;
}
function run(command,args,input,timeout=10000){
 const r=spawnSync(command,args,{input,encoding:'utf8',timeout,maxBuffer:8*1024*1024,windowsHide:true,shell:false});
 if(r.error)throw r.error;
 if(r.status!==0)throw Error((r.stdout||r.stderr||'Native operation failed').slice(0,1500));
 return r;
}
export function nativeOperation(op,fields={}){
 const python=process.platform==='win32'?'python':'python3',script=resolve(root,'native','python','bridge.py');
 return JSON.parse(run(python,[script],JSON.stringify({...fields,op})).stdout)
}
let session=null,seq=0;
export function nativeSession(source){
 if(typeof source!=='string'||Buffer.byteLength(source,'utf8')>65536)return Promise.reject(Error('Document must be source text at most 65536 bytes'));
 if(!session){const binary=resolve(root,'bin',process.platform==='win32'&&process.arch==='x64'?'bpp-session-windows-amd64.exe':'bpp-session-linux-'+linuxArch());
   let p=spawn(binary,[],{stdio:['pipe','pipe','pipe'],windowsHide:true,shell:false});
   let pending=new Map(),s={p,pending};session=s;
   const close=e=>{for(const x of pending.values()){clearTimeout(x.timeout);x.reject(e)}pending.clear();if(session===s)session=null};
   p.on('error',close);p.on('exit',()=>close(Error('Native session ended')));p.stderr.on('data',()=>{});p.stdin.on('error',close);
   const rl=createInterface({input:p.stdout,crlfDelay:Infinity});
   rl.on('line',l=>{try{let r=JSON.parse(l),x=pending.get(r.id);if(!x)return;pending.delete(r.id);clearTimeout(x.timeout);if(r.error)x.reject(Error(r.error));else x.resolve({source:r.source,value_raw:r.value_raw,geometry:r.geometry,meaning:r.meaning})}catch{close(Error('Invalid native session output'));p.kill()}});
 }
 return new Promise((resolve,reject)=>{const s=session,id=++seq;let timeout=setTimeout(()=>{s.pending.delete(id);s.p.kill();reject(Error('Native session exceeded time bound and terminated'))},10000);s.pending.set(id,{resolve,reject,timeout});s.p.stdin.write(JSON.stringify({id,source})+'\n')})
}
export function closeNativeSession(){if(session){session.p.stdin.end();session.p.kill();session=null}}
export async function ukcsDocument(source,profile='canonical'){if(typeof source!=='string'||Buffer.byteLength(source,'utf8')>65536)throw Error('Document must be source text at most 65536 bytes');if(!['canonical','source-june1'].includes(profile))throw Error('Unknown source profile');const {ukcs}=await import('../native/june1-scm/ukcs.ts');return ukcs(source,profile)}

import {mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
export function twinFind(bits=64,rounds=25,engine='repaired'){
 if(process.platform!=='linux')throw Error('Use the supplied C source in WSL or Linux for this engine');
 if(!Number.isInteger(bits)||bits<16||bits>4096||!Number.isInteger(rounds)||rounds<1||rounds>100||!['direct','repaired'].includes(engine))throw Error('Invalid search bounds');
 const dir=mkdtempSync(resolve(tmpdir(),'bowery-twin-'));
 try{let binary=resolve(root,'bin','twin-engine-'+engine+'-linux-'+linuxArch());let r=run(binary,['-b',String(bits),'-r',String(rounds),'-n','1','-o',resolve(dir,'pair')],'',120000);
 return {engine,bits,rounds,source_output:r.stdout}}finally{rmSync(dir,{recursive:true,force:true})}
}
export function twinCertificates(){return run(process.execPath,[resolve(root,'native','twin','verify_pratt.mjs')],'').stdout}

export function crackedField(op,fields={}){
 if(process.platform!=='linux')throw Error('Cracked Kernel uses the supplied native executable on Linux or WSL.');
 const r=run('python3',[resolve(root,'cracked-kernel','cracked_bridge.py')],JSON.stringify({...fields,op}),120000);return JSON.parse(r.stdout);
}
