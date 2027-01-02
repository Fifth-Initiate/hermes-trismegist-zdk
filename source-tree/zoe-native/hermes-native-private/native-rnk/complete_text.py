"""Native RNK v2 next-byte completion, without a separate branch selector."""
from pathlib import Path
import argparse, json
import numpy as np
from energy_text import ROOT,N,encode,extract,features,decode

DEFAULT=ROOT/"text-checkpoints"/"rnk-1-trainable.npz"

def load_model(path):
    a=np.load(path,allow_pickle=False)
    if str(a["mode"])!="rnk":raise ValueError("Only the native energy partition is served")
    return [a[k] for k in ("lam","W","b","U","d")],float(a["epsilon"])

def next_bytes(prefix,model,eps):
    if len(prefix)<N:prefix=b" "*(N-len(prefix))+prefix
    x=np.frombuffer(prefix[-N:],dtype=np.uint8)[None,:]
    b,f,c,_,native_eps=extract(x)
    if native_eps!=eps:raise ValueError("Native configuration and checkpoint differ")
    p,_=decode(features(b,f,c,model[0],eps)[0],model)
    return p[0]

def complete(prefix,n,seed,model,eps):
    rng=np.random.default_rng(seed);data=bytearray(prefix)
    for _ in range(n):
        p=next_bytes(data,model,eps).astype(np.float64)
        p/=p.sum()
        data.append(int(rng.choice(256,p=p)))
    return bytes(data)

def main():
    a=argparse.ArgumentParser()
    a.add_argument("prefix")
    a.add_argument("--weights",type=Path,default=DEFAULT)
    a.add_argument("--bytes",type=int,default=0)
    a.add_argument("--seed",type=int,default=17)
    args=a.parse_args()
    if not 0<=args.bytes<=256:a.error("bytes must be within [0,256]")
    model,eps=load_model(args.weights)
    if args.bytes:
        print(complete(args.prefix.encode(),args.bytes,args.seed,model,eps).decode(errors="replace"))
    else:
        p=next_bytes(args.prefix.encode(),model,eps)
        print(json.dumps([{"byte":int(i),"probability":float(p[i])} for i in np.argsort(p)[-10:][::-1]],indent=2))
if __name__=="__main__":main()
