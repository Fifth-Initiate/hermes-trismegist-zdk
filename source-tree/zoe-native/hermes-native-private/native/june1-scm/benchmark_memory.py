# Both paths use the same fixed affine operator and retain every input address.
# The reference takes a full vectorized residual pass over the committed prefix at each append.
import json,time,statistics
import numpy as np
from system_memory import AffineTransport,SystemMemory,ERROR_BOUND
def strong_reference(a,b,X):
    accepted=np.empty(len(X),dtype=bool);active=np.empty_like(X);ids=[];n=0
    det=np.linalg.det(a);good=np.isfinite(det) and abs(det-1)<ERROR_BOUND
    for idx,v in enumerate(X):
        active[n]=v
        residual=np.linalg.norm(active[:n+1]@a.T+b-active[:n+1],axis=1)
        mask=np.isfinite(residual)&(residual<ERROR_BOUND)&good
        if n and not mask[:n].all():raise AssertionError("fixed operator changed state validity")
        keep=bool(mask[-1]);accepted[idx]=keep
        if keep:ids.append(idx);n+=1
    return accepted,ids
def optimized(t,X):
    m=SystemMemory(t);result=m.add_batch(X)
    return np.asarray([v.accepted for v in result]),[k for k,_ in m.states]
rng=np.random.default_rng(20250601)
n=6000;d=16; a=np.eye(d);a[0,1]=1;b=np.zeros(d);X=rng.normal(size=(n,d));X[::4,1]=0
t=AffineTransport(a,b)
ref=strong_reference(a,b,X[:100]);opt=optimized(t,X[:100]);assert np.array_equal(ref[0],opt[0]) and ref[1]==opt[1]
rs=[];os=[]
for _ in range(5):
 start=time.perf_counter();r=strong_reference(a,b,X);rs.append(time.perf_counter()-start)
 start=time.perf_counter();o=optimized(t,X);os.append(time.perf_counter()-start)
 assert np.array_equal(r[0],o[0]) and r[1]==o[1]
# Count residual evaluations independently from elapsed time; only accepted prefixes are rescanned.
prior=0;ref_evals=0
for accepted in r[0]:
 ref_evals+=prior+1
 prior+=int(accepted)
k=statistics.median(rs)/statistics.median(os)
print(json.dumps({"states":n,"dimensions":d,"accepted":prior,"rejected":n-prior,"ref_residual_evaluations":ref_evals,"cached_residual_evaluations":n,"reference_median_ms":statistics.median(rs)*1e3,"cached_median_ms":statistics.median(os)*1e3,"measured_ratio":k,"same_admissions":True,"repetitions":5},indent=2))
