import { DatabaseSync } from 'node:sqlite';
import { mkdirSync,readFileSync,chmodSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { homedir } from 'node:os';
import worker from './worker/index.js';
export const defaultPath=resolve(homedir(),'.bowery','carrier.sqlite');
export function openCarrier(path=defaultPath){
 if(path!==':memory:')mkdirSync(dirname(resolve(path)),{recursive:true,mode:0o700});
 const db=new DatabaseSync(path);
 if(path!==':memory:')try{chmodSync(path,0o600)}catch{}
 db.exec('PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;');
 db.exec('PRAGMA journal_mode=WAL;');
 if(!db.prepare("SELECT name FROM sqlite_master WHERE name='carrier' AND type='table'").get()){
  db.exec('BEGIN IMMEDIATE;');
  try{if(!db.prepare("SELECT name FROM sqlite_master WHERE name='carrier' AND type='table'").get())db.exec(readFileSync(new URL('./drizzle/carrier.sql',import.meta.url),'utf8'));db.exec('COMMIT;')}catch(e){db.exec('ROLLBACK;');throw e}
 }
 const DB={prepare(sql){let values=[];return {bind(...v){values=v;return this},async first(){return db.prepare(sql).get(...values)},async all(){return {results:db.prepare(sql).all(...values)}},async run(){return {meta:{changes:db.prepare(sql).run(...values).changes}}}}}};
 return {async request(uid,path,method='GET',data){return worker.fetch(new Request('http://127.0.0.1'+path,{method,headers:{'content-type':'application/json','oai-authenticated-user-id':uid},...(data===undefined?{}:{body:JSON.stringify(data)})}),{DB})},close(){db.close()}};
}
export async function call(carrier,uid,path,method='GET',data){const res=await carrier.request(uid,'/api/'+path,method,data),body=await res.json();if(!res.ok)throw Error(body.error||'Request failed');return body}
