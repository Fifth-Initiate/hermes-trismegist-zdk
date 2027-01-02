"use strict";
const status=document.querySelector("#status"),run=document.querySelector("#run"),vectors=document.querySelector("#vectors"),result=document.querySelector("#result"),raw=document.querySelector("#raw");
const example="[[0,0,0,0,0,0,0,0],\n [1,0,0,0,0,0,0,0]]";
let worker;
function start(){
 worker=new Worker("worker.js");
 worker.onerror=e=>{status.textContent="Kernel error: "+e.message;run.disabled=true};
 worker.onmessage=e=>{
  const r=e.data;
  if(r.type==="ready"){status.textContent="Kernel ready • execution on this device";run.disabled=false}
  else if(r.type==="result"){
   run.disabled=false;
   if(!r.ok){status.textContent="Input error: "+r.error;return}
   status.textContent="Native partition complete";raw.textContent=JSON.stringify(r.result,null,2);
   result.replaceChildren();
   r.result.exact_alpha.forEach((row,i)=>{
    const block=document.createElement("div");block.className="row";
    const title=document.createElement("strong");title.textContent="Vector "+(i+1);block.append(title);
    const bar=document.createElement("div");bar.className="bar";bar.setAttribute("aria-hidden","true");
    r.result.alpha[i].forEach(v=>{const segment=document.createElement("span");segment.className="segment";segment.style.width=(v*100)+"%";bar.append(segment)});block.append(bar);
    const dl=document.createElement("dl");
    row.forEach((v,j)=>{const dt=document.createElement("dt"),dd=document.createElement("dd");dt.textContent=j===4?"Null":"Path "+(j+1);dd.textContent=v;dl.append(dt,dd)});block.append(dl);result.append(block)
   })
  }else{status.textContent="Kernel error: "+r.error;run.disabled=false}
 };
}
run.onclick=()=>{try{
 const x=JSON.parse(vectors.value);
 if(!Array.isArray(x)||x.length<1||x.length>128||x.some(row=>!Array.isArray(row)||row.length!==8||row.some(v=>typeof v!=="number"||!Number.isFinite(v)||Math.abs(v)>1e6)))throw new Error("Enter 1–128 rows of eight finite coordinates, each within ±1,000,000.");
 run.disabled=true;status.textContent="Executing exact native RNK…";worker.postMessage({json:JSON.stringify({x})})
 }catch(e){status.textContent=e.message}};
document.querySelector("#example").onclick=()=>{vectors.value=example};
if("serviceWorker" in navigator){navigator.serviceWorker.register("sw.js").then(()=>navigator.serviceWorker.ready).then(()=>document.querySelector("#cache").textContent="Offline assets cached.").catch(()=>document.querySelector("#cache").textContent="Offline cache unavailable.")}
start();
