"""Run the unchanged v3 checkpoint over the original document-disjoint test split."""
from pathlib import Path
import hashlib, json
import numpy as np
from prefix_text import prefix_features, MODEL
from complete_text import load_model
from energy_text import decode
from rnk_readout import partition_readout

root=Path(__file__).resolve().parent
source=root.parent/'native/bpp/source-drops/bpp_auc_integrated/chunks'
files=sorted(source.glob('*.md'))
groups=[[p for p in files if not p.name.startswith(('AUC_10','AUC_12','AUC_18','AUC_21'))],[p for p in files if p.name.startswith(('AUC_10','AUC_18'))],[p for p in files if p.name.startswith(('AUC_12','AUC_21'))]]
rng=np.random.default_rng(41)
for paths,limit in zip(groups,[10000,1500,1500]):
    docs=[p.read_bytes() for p in paths]
    ends=np.cumsum([max(0,len(d)-128) for d in docs])
    sample=rng.choice(int(ends[-1]),size=min(limit,int(ends[-1])),replace=False)
    ps=[]; ys=[]
    for k in sample:
        d=int(np.searchsorted(ends,k,side='right'));i=int(k-(ends[d-1] if d else 0)+128)
        length=int(rng.choice([32,64,128]));ps.append(docs[d][i-length:i]);ys.append(docs[d][i])
par,_=load_model(MODEL); x=prefix_features(ps,par[0]); y=np.array(ys)
old=decode(x,par)[0]; p=partition_readout(x,par); residual=p[:,-1]
assert np.max(np.abs(p.sum(1)-1))<1e-14
np.testing.assert_array_equal(old.argmax(1),p[:,:-1].argmax(1))
# Test actual changed eligibility per record: exclude the prior winning byte.
mask=np.ones((len(y),256),dtype=bool); idx=old.argmax(1);mask[np.arange(len(y)),idx]=False
blocked=partition_readout(x,par,admissible=mask)
np.testing.assert_array_equal(blocked[np.arange(len(y)),idx],np.zeros(len(y)))
np.testing.assert_allclose(blocked[:,-1],residual+p[np.arange(len(y)),idx],atol=1e-15,rtol=1e-14)
np.testing.assert_array_equal(blocked[:,:-1][mask],p[:,:-1][mask])
report={'source_files':[{ 'name':f.name,'sha256':hashlib.sha256(f.read_bytes()).hexdigest()} for f in groups[2]],'checkpoint_sha256':hashlib.sha256(MODEL.read_bytes()).hexdigest(),'heldout_prefixes':len(y),'identical_argmax':int(np.sum(old.argmax(1)==p[:,:-1].argmax(1))),'correct_bytes':int(np.sum(y==p[:,:-1].argmax(1))),'max_partition_error':float(np.max(np.abs(p.sum(1)-1))),'average_explicit_residual':float(residual.mean()),'total_exactly_excluded_coordinates':len(y),'unchanged_other_coordinates':int(mask.sum()),'max_residual_error':float(np.max(np.abs(blocked[:,-1]-(residual+p[np.arange(len(y)),idx]))))}
(root/'verification'/'partitioned-readout.json').write_text(json.dumps(report,indent=2)+'\n');print(json.dumps(report,indent=2))
