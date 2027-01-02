// Independent, exact arithmetic certificate checker. Node 18+ or modern browser.
// Every prime factor of n-1 is recursively proved prime; no probabilistic tests.
const fs = await import('node:fs');
function fail(msg) { throw new Error(msg); }
function bint(x) { if (typeof x !== 'string' || !/^\d+$/.test(x)) fail('invalid decimal'); return BigInt(x); }
function powmod(a,e,m){ let v=1n; a%=m; while(e){ if(e&1n)v=v*a%m; a=a*a%m; e>>=1n; }return v; }
function gcd(a,b){a=a<0n?-a:a;b=b<0n?-b:b;while(b){[a,b]=[b,a%b];}return a;}
let checked=0;
function verifyProof(node) {
  const n=bint(node.n);
  if(n===2n){if(node.factors.length!==0)fail('2 has factors');return;}
  if(n<3n||!(n&1n))fail('not an odd prime candidate');
  const f=node.factors;
  if(!Array.isArray(f)||f.length===0)fail('factorization missing');
  let product=1n, last=1n;
  for(const entry of f){
    const q=bint(entry.p); const e=entry.exp;
    if(q<=last||!Number.isInteger(e)||e<1)fail('factor ordering/exponent');
    if(!entry.proof||bint(entry.proof.n)!==q)fail('factor proof address');
    verifyProof(entry.proof);
    product*=q**BigInt(e);last=q;
  }
  if(product!==n-1n)fail('n-1 factorization incomplete');
  const a=bint(node.base);
  if(a<2n||a>=n||powmod(a,n-1n,n)!==1n)fail('Fermat witness invalid');
  for(const {p} of f){const q=bint(p);if(gcd(powmod(a,(n-1n)/q,n)-1n,n)!==1n)fail('Pratt gcd witness invalid');}
  checked++;
}
function verifyPair(pair){
 const p=bint(pair.p),q=bint(pair.q);
 if(q-p!==2n||!([5n,11n].includes(p%12n))||p.toString(2).length!==pair.bits||q.toString(2).length!==pair.bits)fail('gap, rail or bit length invalid');
 if(bint(pair.proof_p.n)!==p||bint(pair.proof_q.n)!==q)fail('certificate and candidate mismatch');
 verifyProof(pair.proof_p);verifyProof(pair.proof_q);
 return {bits:pair.bits,p:p.toString(),q:q.toString()};
}
const doc=JSON.parse(fs.readFileSync(new URL('./pratt_certificates.json',import.meta.url),'utf8'));
if(doc.schema!=='pratt-prime-certificate-v1')fail('schema');
const results=doc.pairs.map(verifyPair);
for(const v of results)console.log('PROVED twin pair '+v.bits+'-bit: '+v.p+' and '+v.q);
const bad=structuredClone(doc.pairs[0]);bad.p=(bint(bad.p)+12n).toString();
try{verifyPair(bad);fail('negative test did not fail');}catch(e){if(e.message==='negative test did not fail')throw e;}
console.log('PASS: '+results.length+' exact twin-prime certificates; '+checked+' checked recursive nodes; tampered pair rejected');
