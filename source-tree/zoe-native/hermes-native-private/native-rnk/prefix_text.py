"""RNK v3: whole-prefix native recurrence, lexical readout, Unicode generation."""
from pathlib import Path
import argparse, base64, json, subprocess, time, os
import numpy as np
from energy_text import ROOT, CONFIG, V, OUT_EPS, decode
from complete_text import load_model, next_bytes

EXEC=ROOT/("rnkprefix.exe" if os.name=="nt" else "rnkprefix")
DEFAULT=ROOT/"text-checkpoints"/"rnk-1-trainable.npz"
MODEL=ROOT/"text-checkpoints"/"rnk-prefix-v3.npz"

def full_prefix_features(prefixes,lam):
    out=[]
    for i in range(0,len(prefixes),128):
        qs=[{"prefix":base64.b64encode(p.rjust(8,b" ")).decode(),"lambda":np.asarray(lam,dtype=float).tolist(),"readout":8} for p in prefixes[i:i+128]]
        data="".join(json.dumps(q,separators=(",",":"))+"\n" for q in qs)
        cp=subprocess.run([str(EXEC),str(CONFIG)],input=data,text=True,capture_output=True,check=True,cwd=ROOT)
        rows=[json.loads(q) for q in cp.stdout.splitlines()]
        if len(rows)!=len(qs) or any(isinstance(q,dict) for q in rows):raise RuntimeError(str(rows)[:1000])
        out.append(np.array(rows,dtype=np.float32).reshape(len(qs),64))
    return np.concatenate(out)

def prefix_features(prefixes,lam):
    local=full_prefix_features([p[-8:] for p in prefixes],lam)
    whole=full_prefix_features(prefixes,lam)
    return np.concatenate((local,whole-local),axis=1)

def source_examples():
    files=sorted((ROOT/"source-drops/bpp_auc_integrated/chunks").glob("*.md"))
    groups=[
        [p for p in files if not p.name.startswith(("AUC_10","AUC_12","AUC_18","AUC_21"))],
        [p for p in files if p.name.startswith(("AUC_10","AUC_18"))],
        [p for p in files if p.name.startswith(("AUC_12","AUC_21"))]
    ]
    rng=np.random.default_rng(41)
    for paths,limit in zip(groups,[10000,1500,1500]):
        docs=[p.read_bytes() for p in paths]
        lengths=np.array([max(0,len(d)-128) for d in docs])
        ends=np.cumsum(lengths)
        sample=rng.choice(int(ends[-1]),size=min(limit,int(ends[-1])),replace=False)
        ps=[];ys=[]
        for k in sample:
            d=int(np.searchsorted(ends,k,side="right"));i=int(k-(ends[d-1] if d else 0)+128)
            length=int(rng.choice([32,64,128]))
            ps.append(docs[d][i-length:i]);ys.append(docs[d][i])
        yield ps,np.array(ys,dtype=int)

def metrics(x,y,p):
    prob,_=decode(x,p)
    return {"n":len(y),"correct":int((prob.argmax(1)==y).sum()),"perplexity":float(np.exp(-np.log(prob[np.arange(len(y)),y]).mean()))}

def train():
    base,eps=load_model(DEFAULT); lam=base[0]
    data=[]
    for i,(prefixes,y) in enumerate(source_examples()):
        f=prefix_features(prefixes,lam)
        data.append((f,y,prefixes))
        print("native prefix extraction",i,len(y),flush=True)
    rng=np.random.default_rng(43)
    par=[a.copy() for a in base]
    par[1]=np.concatenate((par[1],np.zeros_like(par[1])),axis=0)
    m=[np.zeros_like(a) for a in par[1:]];v=[np.zeros_like(a) for a in par[1:]];step=0
    best=[a.copy() for a in par];best_perplexity=metrics(*data[1][:2],par)["perplexity"]
    for epoch in range(30):
        x,y,_=data[0]
        for idx in np.array_split(rng.permutation(len(y)),max(1,len(y)//128)):
            a,b=x[idx],y[idx];p,(h,u,den)=decode(a,par)
            du=2*u/den; ii=np.arange(len(b));du[ii,b]-=2*u[ii,b]/(u[ii,b]**2+OUT_EPS/V);du/=len(b)
            dh=(du@par[3].T)*(1-h*h)
            gradients=[a.T@dh,dh.sum(0),h.T@du,du.sum(0)]
            norm=np.sqrt(sum(float(np.sum(g*g)) for g in gradients))
            step+=1
            for j,g in enumerate(gradients):
                g=g*min(1,10/max(norm,1e-8))
                m[j]=.9*m[j]+.1*g;v[j]=.999*v[j]+.001*g*g
                par[j+1]-=.0006*(m[j]/(1-.9**step))/(np.sqrt(v[j]/(1-.999**step))+1e-8)
        met=metrics(*data[1][:2],par)
        if met["perplexity"]<best_perplexity:
            best_perplexity=met["perplexity"];best=[a.copy() for a in par]
        if epoch%10==9:print("epoch",epoch+1,met,flush=True)
    np.savez(MODEL,lam=best[0],W=best[1],b=best[2],U=best[3],d=best[4],mode="rnk",epsilon=eps)
    x,y,prefixes=data[2]
    short=full_prefix_features([p[-8:] for p in prefixes],lam)
    # Both readouts face the same unseen target bytes, with neither seeing the test targets during training.
    report={"v3_full_context":metrics(x,y,best),"v2_eight_byte":metrics(short,y,base),
            "v3_with_context_removed":metrics(np.concatenate((short,np.zeros_like(short)),axis=1),y,best),
            "context_lengths":[32,64,128],"source_split":"same disjoint documents as v2; new samples"}
    (ROOT/"prefix-results.json").write_text(json.dumps(report,indent=2))
    print(json.dumps(report,indent=2),flush=True)

def utf8_allowed(pending, remaining):
    """Exact UTF-8 grammar, applied before selecting the next byte."""
    mask=np.zeros(256,dtype=bool)
    if pending:
        start=pending[0]
        lo,hi=0x80,0xbf
        if len(pending)==1:
            if start==0xe0:lo=0xa0
            if start==0xed:hi=0x9f
            if start==0xf0:lo=0x90
            if start==0xf4:hi=0x8f
        mask[lo:hi+1]=True
    else:
        mask[0x20:0x7f]=True
        mask[9:11]=True
        if remaining>=2:mask[0xc2:0xe0]=True
        if remaining>=3:mask[0xe0:0xf0]=True
        if remaining>=4:mask[0xf0:0xf5]=True
    return mask

def advance_utf8(pending,byte):
    if not pending:
        return bytes([byte]) if byte>=0xc2 else b""
    p=pending+bytes([byte])
    n=2 if p[0]<0xe0 else 3 if p[0]<0xf0 else 4
    return b"" if len(p)==n else p

def generate(text,count,seed,par):
    data=bytearray(text.encode("utf-8"));pending=b"";rng=np.random.default_rng(seed)
    if len(data)+count>65536:raise ValueError("Prefix exceeds native computational bound; nothing is silently truncated.")
    for t in range(count):
        f=prefix_features([bytes(data)],par[0]);p=decode(f,par)[0][0].astype(float)
        p*=utf8_allowed(pending,count-t)
        if not p.sum()>0:raise RuntimeError("No admissible energy")
        byte=int(rng.choice(256,p=p/p.sum()));data.append(byte);pending=advance_utf8(pending,byte)
    if pending:raise RuntimeError("incomplete Unicode")
    return data.decode("utf-8",errors="strict")

if __name__=="__main__":
    a=argparse.ArgumentParser();a.add_argument("prefix",nargs="?");a.add_argument("--train",action="store_true");a.add_argument("--bytes",type=int,default=40);a.add_argument("--seed",type=int,default=41)
    q=a.parse_args()
    if q.train:train()
    elif q.prefix is not None:
        if q.bytes<0:a.error("negative generation length")
        par,_=load_model(MODEL);print(generate(q.prefix,q.bytes,q.seed,par))
    else:a.error("prefix or --train required")
