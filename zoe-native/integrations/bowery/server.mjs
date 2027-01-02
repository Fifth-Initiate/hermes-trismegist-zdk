import {createServer} from 'node:http';
import {randomBytes,timingSafeEqual} from 'node:crypto';
import {parseArgs} from 'node:util';
import {openCarrier,defaultPath} from './storage.mjs';
const {values}=parseArgs({options:{db:{type:'string',default:defaultPath},owner:{type:'string',default:'local-owner'},port:{type:'string',default:'8765'}}});
const port=Number(values.port);
if(!Number.isInteger(port)||port<1024||port>65535)throw Error('Invalid port');
const db=openCarrier(values.db),uid=values.owner,secret=randomBytes(32).toString('hex'),origin='http://127.0.0.1:'+port;
const server=createServer(async(req,res)=>{try{
 if(req.headers.host!==('127.0.0.1:'+port)){res.writeHead(403).end();return}
 const u=new URL(req.url,origin);if(u.pathname==='/login'&&u.searchParams.get('token')===secret){res.writeHead(303,{'Set-Cookie':'bowery_session='+secret+'; Path=/; HttpOnly; SameSite=Strict','Location':'/','Cache-Control':'no-store','Referrer-Policy':'no-referrer'}).end();return}
 const cookie=(req.headers.cookie||'').split(';').map(x=>x.trim()).find(x=>x.startsWith('bowery_session='))?.slice('bowery_session='.length)||'';
 if(cookie.length!==secret.length||!timingSafeEqual(Buffer.from(cookie),Buffer.from(secret))){res.writeHead(401,{'Content-Type':'text/plain'}).end('Open the local Bowery URL printed by the server.');return}
 if(req.method!=='GET'&&req.headers.origin!==origin){res.writeHead(403).end();return}
 let chunks=[],bytes=0;for await(const c of req){bytes+=c.length;if(bytes>100000){res.writeHead(413).end();return}chunks.push(c)}
 const raw=Buffer.concat(chunks).toString('utf8'),data=raw?JSON.parse(raw):undefined;
 const out=await db.request(uid,u.pathname+u.search,req.method,data);
 res.writeHead(out.status,Object.fromEntries(out.headers));res.end(Buffer.from(await out.arrayBuffer()));
 }catch(e){res.writeHead(400,{'Content-Type':'text/plain'}).end('Invalid request')}});
server.listen(port,'127.0.0.1',()=>console.log('The Bowery: '+origin+'/login?token='+secret));
for(const sig of ['SIGINT','SIGTERM'])process.on(sig,()=>server.close(()=>{db.close();process.exit(0)}));
