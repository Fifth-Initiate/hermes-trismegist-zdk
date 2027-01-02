import './arg-module.js';
import initialize from './out.js';
const status=document.getElementById('status');
if(!crossOriginIsolated||typeof SharedArrayBuffer==='undefined')throw new Error(status.textContent='A secure cross-origin-isolated origin is required for local execution.');
const terminal=new Terminal({convertEol:false,fontSize:13,theme:{background:'#090d11'}});
terminal.open(document.getElementById('terminal'));
terminal.resize(Math.max(32,Math.floor(innerWidth/8)),Math.max(9,Math.floor((innerHeight-40)/16)));
const {master,slave}=openpty();terminal.loadAddon(master);
const mod=globalThis.Module;
mod.pty=slave;mod.mainScriptUrlOrBlob=new URL('out.js',location.href).href;
let info='t:'+Math.round(Date.now()/1000)+'\nm: resident\n';
const relay=new URL(location.href).searchParams.get('relay');
if(relay){
 const u=new URL(relay);
 if(u.protocol!=='wss:'||u.username||u.password)throw new Error('Use an authenticated, trusted local WSS relay; do not place credentials in the address.');
 mod.websocket={url:u.href};
 const mac=new Uint8Array(5);crypto.getRandomValues(mac);
 info+='n: 02:'+Array.from(mac,v=>v.toString(16).padStart(2,'0')).join(':')+'\n';
}
const waiters=[];
slave.onReadable(()=>{while(waiters.length)waiters.shift()()});
mod.preRun.push(m=>{
 m.TTY.stream_ops.poll=(stream,timeout,notify)=>{
  if(slave.readable)return 1;
  if(notify){const cb=()=>notify();waiters.push(cb);notify.registerCleanupFunc(()=>{const i=waiters.indexOf(cb);if(i>=0)waiters.splice(i,1)})}
  return 0;
 };
 const fs=m.FS;
 if(!fs.filesystems.IDBFS)throw new Error('Persistent filesystem support missing');
 try{fs.mkdir('/resident')}catch(e){}
 fs.mount(fs.filesystems.IDBFS,{},'/resident');
 m.addRunDependency('resident-restore');
 fs.syncfs(true,err=>{
  if(err){status.textContent='Could not restore private storage: '+err;return}
  try{fs.mkdir('/pack')}catch(e){}
  fs.writeFile('/pack/info',info);
  m.removeRunDependency('resident-restore');
 });
});
try{
 const instance=await initialize(mod);
 status.textContent=relay?'Hermes local runtime · local-network relay':'Hermes local runtime · offline';
 setInterval(()=>instance.FS.syncfs(false,e=>{if(e)status.textContent='Storage synchronization failed: '+e}),3000);
 addEventListener('visibilitychange',()=>{if(document.visibilityState==='hidden')instance.FS.syncfs(false,()=>{})});
}catch(e){status.textContent='Hermes could not start: '+String(e);throw e}
