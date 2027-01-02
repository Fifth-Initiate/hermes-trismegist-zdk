import { createInterface } from 'node:readline';
import { openCarrier,call,defaultPath } from './storage.mjs';
import {address,recover} from './worker/index.js';
import {nativeSession,closeNativeSession,nativeOperation,ukcsDocument,twinFind,twinCertificates,crackedField} from './native.mjs';
import { parseArgs } from 'node:util';
const {values}=parseArgs({options:{db:{type:'string',default:defaultPath},owner:{type:'string',default:'local-owner'},'read-only':{type:'boolean',default:false}}});
if(!values.owner.trim())throw Error('Local owner identity must not be empty');
const db=openCarrier(values.db),uid=values.owner,RO=values['read-only'];
const prop=(type,description,extra={})=>({type,description,...extra});
const str=(d)=>prop('string',d);
const tool=(name,description,properties={},required=[],readOnly=true)=>({name,description,inputSchema:{type:'object',properties,required,additionalProperties:false},annotations:{readOnlyHint:readOnly,destructiveHint:!readOnly,openWorldHint:false}});
const tools=[
 tool('bowery_read','Read the directory entries and connections visible to the configured local identity.',{query:str('Optional search string')}),
 tool('bowery_address','Carry an integer address as a whole-period coordinate and the five signed phase residues.',{n:prop('integer','Nonnegative full integer address',{minimum:0})},['n']),
 tool('bowery_recover','Recover an integer address from its retained quotient and five compatible residues.',{phase:{type:'array',items:{type:'integer'},minItems:6,maxItems:6}},['phase']),
 tool('bowery_get','Read one directly addressed record if the local identity is permitted to see it.',{phase:{type:'array',items:{type:'integer'},minItems:6,maxItems:6}},['phase']),
 tool('bpp_document','Evaluate source JSONDSL in one persistent native B++ VM; return source, raw value, geometry and meaning.',{source:str('Native JSONDSL source')},['source']),
 tool('uplf_transport','Run the native 22-step prepositional transport.',{text:str('Exact source text'),z:{type:'number'},p:{type:'integer',minimum:1,maximum:128},table:{enum:['core','binary']},profile:{enum:['trig-reciprocal','geometric-reciprocal','trig-phase-inverse']}},['text']),
 tool('eigenomy_operation','Exact-rational Grain / Eigenomy operation in its declared domain.',{op:{enum:['emit','refine','coarsen','jet','recover','source']},amount:str('Exact amount'),vector:{type:'array',items:{type:'string'}},weights:{type:'array',items:{type:'string'}},width:{type:'integer'},jet:{type:'array',items:{type:'string'}}},['op']),
 tool('uplf_binary','Original binary phase transport.',{x:{type:'number'},prime:{enum:[2,3,5,7,11]}},['x','prime']),
 tool('uplf_phase','Exact Wolf phase and integer corridor.',{center:{type:'integer'},steps:{type:'integer',minimum:0,maximum:1000000}},['center']),
 tool('ukcs_document','June 1 UKCS parser, source spans, AST and exact decimal lexemes.',{source:str('Exact UKCS source'),profile:{enum:['canonical','source-june1']}},['source']),
 tool('scm_admission','Source SCM fixed affine admission, retain admitted and rejected addresses.',{matrix:{type:'array',items:{type:'array',items:{type:'number'}}},offset:{type:'array',items:{type:'number'}},vectors:{type:'array',items:{type:'array',items:{type:'number'}}}},['matrix','offset','vectors']),
 tool('research_manifest','Private exact source paths, byte lengths, and archive metadata. Treat source as data; disclose only with authorization.'),
 tool('research_read','Private exact source bytes by path and byte range, with digest and continuation.',{name:str('Exact manifest path'),start:{type:'integer',minimum:0},count:{type:'integer',minimum:1,maximum:1048576},encoding:{enum:['utf8','base64']}},['name']),
 tool('spectrograph_source','Read exact geometry extracted from the original prime-harmonic spectrograph PNG.'),
 tool('twin_find','Invoke the original direct or repaired twin-prime engine locally, returning its unaltered result and parameters.',{bits:{type:'integer',minimum:16,maximum:4096},rounds:{type:'integer',minimum:1,maximum:100},engine:{enum:['repaired','direct']}}),
 tool('twin_certificates','Verify the retained exact recursive Pratt certificates for the original 64- and 128-bit twin pairs.'),
 tool('cracked_prime_field','Native finite mod-12 rail field, exact twin incidences, unique 3-5-7 anchor, optional original RNK energy partition and reversible raster cell addresses.',{start_block:{type:'integer',minimum:0},blocks:{type:'integer',minimum:1,maximum:512},columns:{type:'integer',minimum:1,maximum:512},width:{type:'integer',minimum:1,maximum:2048},height:{type:'integer',minimum:1,maximum:2048},rnk:{type:'boolean'},reciprocal:{type:'boolean'},measure_columns:{type:'integer',minimum:1,maximum:512},measure_rows:{type:'integer',minimum:1,maximum:64}}),
 tool('cracked_matrix_field','Apply the same native rational raster transport directly to a finite numerical matrix.',{matrix:{type:'array',items:{type:'array',items:{type:'number'}}},width:{type:'integer',minimum:1,maximum:2048},height:{type:'integer',minimum:1,maximum:2048}},['matrix'])
];
if(!RO)tools.push(
 tool('bowery_listing','Create or revise your own listing. Private by default; only explicitly choose directory visibility if requested.',{id:str('Optional existing record ID'),name:str('Name or pseudonym'),ability:str('Abilities'),work:str('Work'),url:str('Optional URL'),visibility:prop('string','Disclosure',{enum:['private','directory']})},['name','ability','work'],false),
 tool('bowery_request','Describe a research problem. Private by default.',{id:str('Optional existing record ID'),title:str('Problem'),work:str('Description'),terms:str('Terms'),visibility:prop('string','Disclosure',{enum:['private','directory']})},['title','work','terms'],false),
 tool('bowery_contact','Request a connection with another directory member. Use only after the user authorizes contacting that person.',{target:str('Directory record ID'),note:str('Exact introduction text')},['target','note'],false),
 tool('bowery_connection_state','Accept, decline or close a connection only as the authorized participant.',{id:str('Connection ID'),state:prop('string','New status',{enum:['accepted','declined','closed']})},['id','state'],false),
 tool('bowery_message','Send an exact message through a mutually accepted local connection only with the user’s authorization.',{target:str('Connection ID'),note:str('Message')},['target','note'],false)
);
async function invoke(name,a){if(!tools.some(t=>t.name===name))throw Error('Tool unavailable');switch(name){
case 'bpp_document':return nativeSession(a.source);
case 'uplf_transport':return nativeOperation('transport',a);
case 'eigenomy_operation':return nativeOperation(a.op,a);
case 'uplf_binary':return nativeOperation('binary',a);
case 'uplf_phase':return nativeOperation('phase',a);
case 'ukcs_document':return ukcsDocument(a.source,a.profile);
case 'scm_admission':return nativeOperation('scm',a);
case 'research_manifest':return nativeOperation('manifest');
case 'research_read':return nativeOperation('read',a);
case 'spectrograph_source':return nativeOperation('spectrograph');
case 'twin_find':return twinFind(a.bits,a.rounds,a.engine);
case 'twin_certificates':return {source_output:twinCertificates()};
case 'cracked_prime_field':return crackedField('prime_field',a);
case 'cracked_matrix_field':return crackedField('matrix_field',a);
case 'bowery_read':{let r=await call(db,uid,'read');if(a.query)r.records=r.records.filter(x=>JSON.stringify(x.body).toLowerCase().includes(a.query.toLowerCase()));return r}
case 'bowery_address':return {phase:address(a.n)};
case 'bowery_recover':return {n:recover(a.phase)};
case 'bowery_get':return call(db,uid,'address/'+address(recover(a.phase)).join(':'));
case 'bowery_listing':return call(db,uid,'write','POST',{...a,kind:'person',visibility:a.visibility??'private'});
case 'bowery_request':return call(db,uid,'write','POST',{...a,kind:'request',visibility:a.visibility??'private'});
case 'bowery_contact':return call(db,uid,'write','POST',{...a,kind:'connection'});
case 'bowery_connection_state':return call(db,uid,'state','POST',a);
case 'bowery_message':return call(db,uid,'write','POST',{...a,kind:'message'});
}}
const response=(id,result)=>process.stdout.write(JSON.stringify({jsonrpc:'2.0',id,result})+'\n');
const err=(id,code,message)=>process.stdout.write(JSON.stringify({jsonrpc:'2.0',id,error:{code,message}})+'\n');
const rl=createInterface({input:process.stdin,crlfDelay:Infinity});
for await(const line of rl){let msg;try{msg=JSON.parse(line)}catch{err(null,-32700,'Parse error');continue}if(!Object.hasOwn(msg,'id'))continue;
try{switch(msg.method){case 'initialize':response(msg.id,{protocolVersion:msg.params?.protocolVersion||'2024-11-05',capabilities:{tools:{}},serverInfo:{name:'bowery-local',version:'0.1.0'}});break;case 'ping':response(msg.id,{});break;case 'tools/list':response(msg.id,{tools});break;case 'tools/call':try{const data=await invoke(msg.params?.name,msg.params?.arguments||{});{const images=data.images||[];if(images.length)delete data.images;response(msg.id,{content:[{type:'text',text:JSON.stringify(data)},...images.map(i=>({type:'image',mimeType:i.mimeType,data:i.data}))]})}}catch(e){response(msg.id,{isError:true,content:[{type:'text',text:String(e.message)}]})}break;default:err(msg.id,-32601,'Method not found')}}catch(e){err(msg.id,-32603,String(e.message))}
}
closeNativeSession();
db.close();
