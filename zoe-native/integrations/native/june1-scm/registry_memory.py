from pathlib import Path
import csv, json,time,statistics
import numpy as np
from system_memory import AffineTransport,SystemMemory,ERROR_BOUND
path=Path(__file__).resolve().parents[3]/"source/additional/native/prime-triples-audited.csv"
rows=list(csv.DictReader(path.open()))
X=np.array([[int(r[k]) for k in ("a","b","c")] for r in rows],dtype=float)
u=np.ones(3);c=np.array([1.,-2.,1.]);A=np.eye(3)+np.outer(u,c);b=np.zeros(3);t=AffineTransport(A,b)
assert t.determinant==1
expected=[int(r["curvature"])==0 for r in rows]
def strong_reference():
    active=np.empty_like(X);n=0;accepted=[];ref_evals=0
    for v in X:
        active[n]=v;ref_evals+=n+1
        ok=np.linalg.norm(active[:n+1]@A.T-active[:n+1],axis=1)<ERROR_BOUND
        assert ok[:-1].all()
        accepted.append(bool(ok[-1]));n+=int(ok[-1])
    return accepted,ref_evals
def cached():
    m=SystemMemory(t);return [r.accepted for r in m.add_batch(X)],m
t_ref=[];t_cache=[]
for i in range(7):
    s=time.perf_counter();ref,evals=strong_reference();t_ref.append(time.perf_counter()-s)
    s=time.perf_counter();result,m=cached();t_cache.append(time.perf_counter()-s)
    assert ref==result==expected
assert [idx+1 for idx,_ in m.states]==[int(r["row"]) for r,ok in zip(rows,expected) if ok]
assert [idx+1 for idx,_,_ in m.rejected]==[int(r["row"]) for r,ok in zip(rows,expected) if not ok]
print(json.dumps({"actual_rows":len(rows),"flat":m.count,"curved":len(m.rejected),"flat_and_all_prime":sum(ok and r["all_prime"]=="1" for r,ok in zip(rows,expected)),"curved_rows":[idx+1 for idx,_,_ in m.rejected],"computed_determinant":t.determinant,"reference_residual_evaluations":evals,"cached_residual_evaluations":len(rows),"same_ordered_admissions":True,"reference_median_ms":statistics.median(t_ref)*1000,"cached_median_ms":statistics.median(t_cache)*1000,"ratio":statistics.median(t_ref)/statistics.median(t_cache)},indent=2))
