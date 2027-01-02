// Standalone model-independent MCP server for Hermes Agent.
// The hole matrix, not its human-readable labels, supplies the instruction stream.
const fs=require('fs'),path=require('path'),{createInterface}=require('readline');
const {PunchVM,decode,names}=require('./vm.js');
const deck=JSON.parse(fs.readFileSync(path.join(__dirname,'program.deck.json'),'utf8'));let machine=null;
const schema=(name,description,properties,required=[])=>({name,description,inputSchema:{type:'object',properties,required,additionalProperties:false}});
const num=(minimum,maximum)=>({type:'integer',minimum,maximum});
const tools=[
schema('magic_punch_load','Initialize the 2019 punched-card machine with an input tape and head.',{tape:{type:'array',items:num(1,18),minItems:1,maxItems:10000},head:num(0,9999),bank:num(1,2)},['tape']),
schema('magic_punch_step','Execute one mandatory clock card or one complete controller instruction.',{clock_only:{type:'boolean'}}),
schema('magic_punch_run','Execute up to an explicit number of instructions; report halted or budget reached.',{instructions:num(1,10000)},['instructions']),
schema('magic_punch_state','Read the active punched-card machine state.',{}),
schema('magic_punch_card','Read the exact encoded hole matrix and decoded 80 columns of a program card.',{card_id:num(1,42)},['card_id'])
];
function snapshot(){if(!machine)throw Error('Load a tape first');return {bank:machine.state,head:machine.head,steps:machine.steps,turns:machine.turns,halted:machine.halted,current_card:machine.current?.id??null,controller:machine.control?.id??null,tape:[...machine.cells].sort((a,b)=>a[0]-b[0]).map(([i,t])=>({position:i,symbol:t.sym,name:names[t.sym],colour:t.col,size:t.size,owner:t.owner,tapped:t.tap})),events:machine.log}}
function invoke(name,a){
 if(name==='magic_punch_load'){machine=new PunchVM(deck,a.tape,a.head??0,a.bank??1);return snapshot()}
 if(name==='magic_punch_card'){let d=deck[a.card_id-1];if(!d)throw Error('Invalid card');return {id:d.id,holes:d.holes,decoded:decode(d.holes)}}
 if(!machine)throw Error('Load tape before executing');
 if(name==='magic_punch_step'){if(!machine.halted){a.clock_only?machine.micro():machine.step()}return snapshot()}
 if(name==='magic_punch_run'){if(!Number.isInteger(a.instructions)||a.instructions<1||a.instructions>10000)throw Error('Invalid instruction budget');let n=machine.steps;while(!machine.halted&&machine.steps-n<a.instructions)machine.step();return {...snapshot(),status:machine.halted?'halted':'budget_reached'}}
 if(name==='magic_punch_state')return snapshot();
 throw Error('Unknown tool');
}
const rl=createInterface({input:process.stdin,crlfDelay:Infinity});
const send=(id,result)=>process.stdout.write(JSON.stringify({jsonrpc:'2.0',id,result})+'\n');
(async()=>{for await(const line of rl){try{const m=JSON.parse(line);if(!Object.hasOwn(m,'id'))continue;switch(m.method){case'initialize':send(m.id,{protocolVersion:m.params?.protocolVersion||'2024-11-05',capabilities:{tools:{}},serverInfo:{name:'magic-punch-vm',version:'1.0.0'}});break;case'ping':send(m.id,{});break;case'tools/list':send(m.id,{tools});break;case'tools/call':try{send(m.id,{content:[{type:'text',text:JSON.stringify(invoke(m.params.name,m.params.arguments||{}))}]})}catch(e){send(m.id,{isError:true,content:[{type:'text',text:e.message}]})}break;default:process.stdout.write(JSON.stringify({jsonrpc:'2.0',id:m.id,error:{code:-32601,message:'Method not found'}})+'\n')}}catch(e){process.stderr.write(e.message+'\n')}}})();
