importScripts("wasm_exec.js");
let ready=false, config;
(async()=>{
 try{
  const go=new Go();
  const [wasm,source]=await Promise.all([fetch("rnk.wasm"),fetch("rnk_tokens.bpp")]);
  if(!wasm.ok||!source.ok)throw new Error("Could not load native kernel or original BPP configuration");
  config=await source.text();
  const instance=await WebAssembly.instantiate(await wasm.arrayBuffer(),go.importObject);
  go.run(instance.instance).catch(e=>postMessage({type:"error",error:String(e)}));
  if(typeof self.hermesRNK!=="function")throw new Error("Native Go entry point unavailable");
  ready=true;postMessage({type:"ready"});
 }catch(e){postMessage({type:"error",error:String(e)})}
})();
onmessage=e=>{
 if(!ready){postMessage({type:"error",error:"Kernel not ready"});return}
 try{const r=JSON.parse(self.hermesRNK(config,e.data.json));postMessage({type:"result",...r})}
 catch(e){postMessage({type:"error",error:String(e)})}
};
