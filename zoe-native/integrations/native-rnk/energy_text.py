"""RNK Energy Partition v2: native energy-driven next-byte prediction.

No independent branch selector. Train the canonical three lambda coefficients,
together with a lexical readout; the original native energy law, candidates,
signed geometry, contraction and cymatic recurrence are retained. The finite
text experiment is not a general-purpose or deployed language model.
"""
import pathlib, subprocess, json, hashlib, os, time
import numpy as np
ROOT=pathlib.Path(__file__).resolve().parent
N=8; D=8; V=256
OUT_EPS=1e-3
GO=ROOT/("rnkfields.exe" if os.name=="nt" else "rnkfields")
CONFIG=ROOT/"examples/rnk_tokens.bpp"
M=np.array(json.loads((ROOT/"cymatic-matrix.json").read_text()),dtype=np.float64)

def encode(x):
    # Bit coordinates, not learned selection indices. Signed bit amplitude
    # gives 256 distinguishable vectors and preserves signs through native Walsh.
    return (np.unpackbits(np.asarray(x,dtype=np.uint8)[...,None],axis=-1).astype(np.float64)*2-1)/np.sqrt(8)

def extract(x):
    inputs="".join(json.dumps(k.tolist(),separators=(",",":"))+"\n" for k in encode(x))
    cp=subprocess.run([str(GO),str(CONFIG)],input=inputs,text=True,capture_output=True,check=True,cwd=ROOT)
    r=[json.loads(line) for line in cp.stdout.splitlines()]
    b=np.array([z["basis"] for z in r]);f=np.array([z["factors"] for z in r]);c=np.array([z["candidates"] for z in r])
    e=np.array([z["native_energy"] for z in r]);l=np.array(r[0]["native_lambda"]);eps=r[0]["epsilon"]
    native=np.einsum("btkj,bj->btk",f,np.tanh(b@l)**2)
    np.testing.assert_allclose(native,e,atol=1e-11,rtol=1e-11)
    return b.astype(np.float32),f.astype(np.float32),c.astype(np.float32),l.astype(np.float32),eps

def features(b,f,c,l,eps,mode="rnk",temperature=1.0):
    a=np.tanh(b@l); e=np.einsum("btkj,bj->btk",f,a*a,optimize=True)
    if mode=="rnk":
        S=eps+e.sum(-1,keepdims=True);w=e/S
    else:
        raw=np.concatenate((e,np.full((*e.shape[:-1],1),eps,dtype=e.dtype)),axis=-1)*temperature
        q=np.exp(raw-raw.max(-1,keepdims=True));w=(q/q.sum(-1,keepdims=True))[...,:-1];S=None
    mix=np.einsum("btk,btkd->btd",w,c,optimize=True).reshape(len(b),-1)@M.astype(np.float32)
    return mix,(a,e,w,S)

def decode(mix,par):
    W,b,U,d=par[1:]
    t=np.tanh(mix@W+b)
    u=t@U+d
    E=u*u
    S=E.sum(-1,keepdims=True)+OUT_EPS
    prob=(E+OUT_EPS/V)/S
    return prob,(t,u,S)

def loss_grad(b,f,c,y,par,eps,mode,temperature,train_lambda):
    mix,(a,e,w,S)=features(b,f,c,par[0],eps,mode,temperature)
    p,(h,u,den)=decode(mix,par)
    ii=np.arange(len(y));loss=-np.log(p[ii,y]).mean()
    du=2*u/den;du[ii,y]-=2*u[ii,y]/(u[ii,y]**2+OUT_EPS/V);du/=len(y)
    gU=h.T@du;gd=du.sum(0)
    dh=(du@par[3].T)*(1-h*h)
    gW=mix.T@dh;gb=dh.sum(0)
    dmix=(dh@par[1].T)@M.astype(np.float32).T
    da=np.einsum("btd,btkd->btk",dmix.reshape(len(y),N,D),c,optimize=True)
    mean=(w*da).sum(-1,keepdims=True)
    de=(da-mean)/S if mode=="rnk" else temperature*w*(da-mean)
    dint=np.einsum("btk,btkj->bj",de,f,optimize=True)
    dl=np.einsum("bj,bji->i",dint*2*a*(1-a*a),b)
    if not train_lambda:dl*=0
    return loss,[dl,gW,gb,gU,gd]

def corpus(seed=17):
    files=sorted((ROOT/"source-drops/bpp_auc_integrated/chunks").glob("*.md"))
    train=[p for p in files if p.name[:6] not in ("AUC_10","AUC_12","AUC_18","AUC_21")]
    val=[p for p in files if p.name.startswith(("AUC_10","AUC_18"))]
    test=[p for p in files if p.name.startswith(("AUC_12","AUC_21"))]
    assert not set(train)&set(val) and not set(train)&set(test) and not set(val)&set(test)
    rng=np.random.default_rng(seed)
    result=[];meta={}
    for name,group,limit in zip(("train","validation","test"),(train,val,test),(14000,2000,2000)):
        xs=[];ys=[]
        for f in group:
            z=np.frombuffer(f.read_bytes(),dtype=np.uint8)
            if len(z)>N:
                xs.append(np.lib.stride_tricks.sliding_window_view(z,N+1)[:,:N])
                ys.append(z[N:])
        x=np.concatenate(xs);y=np.concatenate(ys)
        # Random sample without replacement, document-disjoint splits.
        ix=rng.choice(len(x),size=min(limit,len(x)),replace=False);x=x[ix];y=y[ix]
        meta[name]={"available_windows":len(np.concatenate(ys)),"sampled_windows":len(y),"files":[{"name":p.name,"sha256":hashlib.sha256(p.read_bytes()).hexdigest()} for p in group]}
        result.append((x,y))
    return result,meta

def check_native():
    rng=np.random.default_rng(49);x=rng.integers(0,256,size=(7,N),dtype=np.uint8)
    b,f,c,l,eps=extract(x)
    mix,_=features(b,f,c,l,eps)
    req="".join(json.dumps({"x":z.tolist(),"mode":"rnk"})+"\n" for z in encode(x))
    native=subprocess.run([str(ROOT/("rnkmodel.exe" if os.name=="nt" else "rnkmodel")),str(CONFIG)],input=req,text=True,capture_output=True,check=True)
    native=np.array([json.loads(line)["output"] for line in native.stdout.splitlines()]).reshape(len(x),-1)
    np.testing.assert_allclose(mix,native,atol=1e-6,rtol=1e-6)
    # Exactly excluded energies (no allocation across branches).
    bb=np.zeros((1,N,3),dtype=np.float32);ff=np.zeros((1,N,4,N),dtype=np.float32);cc=np.ones((1,N,4,D),dtype=np.float32)
    out,_=features(bb,ff,cc,l,eps);np.testing.assert_array_equal(out,np.zeros_like(out))
    # Check derivative against finite differences for the three original lambda values.
    par=init(l,32,11);g0=loss_grad(b,f,c,np.arange(7),par,eps,"rnk",1,True)[1][0]
    for k in range(3):
        h=1e-3
        p0=[z.copy() for z in par];p1=[z.copy() for z in par]
        p0[0][k]+=h;p1[0][k]-=h
        v0=loss_grad(b,f,c,np.arange(7),p0,eps,"rnk",1,True)[0]
        v1=loss_grad(b,f,c,np.arange(7),p1,eps,"rnk",1,True)[0]
        np.testing.assert_allclose(g0[k],(v0-v1)/(2*h),atol=1e-3,rtol=0.08)
    return {"native_full_cymatic_max_error":float(np.max(np.abs(mix-native))),"zero_energy":"exact zero transport","lambda_gradient":"finite difference passed"}

def init(l,width,seed):
    rng=np.random.default_rng(seed)
    return [l.copy(),rng.normal(0,.11,(N*D,width)).astype(np.float32),np.zeros(width,dtype=np.float32),rng.normal(0,.04,(width,V)).astype(np.float32),np.ones(V,dtype=np.float32)*.4]

def metrics(data,par,eps,mode,temp):
    b,f,c,y=data;n=len(y);loss=0;correct=0
    for i in range(0,n,256):
        sl=slice(i,i+256);p,_=decode(features(b[sl],f[sl],c[sl],par[0],eps,mode,temp)[0],par)
        loss-=np.log(p[np.arange(len(y[sl])),y[sl]]).sum();correct+=(p.argmax(-1)==y[sl]).sum()
    return {"n":n,"next_byte_accuracy":float(correct/n),"cross_entropy_nats":float(loss/n),"perplexity":float(np.exp(loss/n))}

def fit(data,l,eps,mode,temp,train_lambda,seed=17,epochs=25):
    rng=np.random.default_rng(seed);par=init(l,64,seed)
    m=[np.zeros_like(z) for z in par];v=[np.zeros_like(z) for z in par];step=0
    best=None;best_loss=1e9;best_epoch=0
    for epoch in range(epochs):
        for batch in np.array_split(rng.permutation(len(data[0][-1])),max(1,len(data[0][-1])//128)):
            loss,g=loss_grad(*(z[batch] for z in data[0]),par,eps,mode,temp,train_lambda)
            norm=np.sqrt(sum(float(np.sum(a*a)) for a in g));g=[a*min(1,10/max(norm,1e-8)) for a in g]
            step+=1
            for k,d in enumerate(g):
                m[k]=.9*m[k]+.1*d;v[k]=.999*v[k]+.001*d*d
                par[k]-=.002*(m[k]/(1-.9**step))/(np.sqrt(v[k]/(1-.999**step))+1e-8)
        ev=metrics(data[1],par,eps,mode,temp)
        if ev["cross_entropy_nats"]<best_loss:
            best_loss=ev["cross_entropy_nats"];best=[z.copy() for z in par];best_epoch=epoch+1
        if epoch%5==4:print(mode,temp,train_lambda,"epoch",epoch+1,ev,flush=True)
    label=f"{mode}-{temp:g}-{'trainable' if train_lambda else 'fixed'}"
    cp=ROOT/"text-checkpoints";cp.mkdir(exist_ok=True)
    np.savez(cp/(label+".npz"),lam=best[0],W=best[1],b=best[2],U=best[3],d=best[4],epsilon=eps,mode=mode,temperature=temp)
    return {"mode":mode,"temperature":temp,"trainable_canonical_lambda":train_lambda,"lambda":best[0].tolist(),"best_epoch":best_epoch,"validation":metrics(data[1],best,eps,mode,temp),"checkpoint":label+".npz"},best

def main():
    start=time.time();checks=check_native();print(checks,flush=True)
    windows,meta=corpus()
    data=[]
    for name,(x,y) in zip(("train","validation","test"),windows):
        path=ROOT/f"text-features-{name}.npz"
        if path.exists():
            a=np.load(path);b,f,c,l,eps=a["b"],a["f"],a["c"],a["l"],float(a["eps"])
            np.testing.assert_array_equal(a["y"],y);np.testing.assert_array_equal(a["x"],x)
        else:
            b,f,c,l,eps=extract(x);np.savez_compressed(path,x=x,y=y,b=b,f=f,c=c,l=l,eps=eps)
        data.append((b,f,c,y));print(name,len(y),flush=True)
    trials=[]
    for mode,temp,train_l in (("rnk",1,True),("rnk",1,False),("softmax-energy",.25,True),("softmax-energy",1,True),("softmax-energy",4,True)):
        report,par=fit(data,l,eps,mode,temp,train_l);trials.append((report,par))
    # Select raw-energy comparator by validation, before opening held-out test outcomes.
    control=min([a for a in trials if a[0]["mode"]=="softmax-energy"],key=lambda a:a[0]["validation"]["cross_entropy_nats"])
    selected=[trials[0],trials[1],control]
    for r,p in selected:r["heldout_test"]=metrics(data[2],p,eps,r["mode"],r["temperature"])
    freq=np.bincount(data[0][-1],minlength=V)+1;freq=freq/freq.sum();y=data[2][-1]
    unigram={"accuracy":float(np.mean(y==freq.argmax())),"perplexity":float(np.exp(-np.log(freq[y]).mean()))}
    report={"source":"original native RNK with canonical lambda training; no independent selector","checks":checks,"data":meta,"trials":[a[0] for a in trials],"unigram_control":unigram,"seconds":time.time()-start}
    (ROOT/"energy-text-results.json").write_text(json.dumps(report,indent=2));print(json.dumps(report,indent=2),flush=True)

if __name__=="__main__":main()
