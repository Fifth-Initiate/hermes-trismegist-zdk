"""Measure source-defined v3 readout agreement without changing the generator."""
from pathlib import Path
import json,hashlib,re
import numpy as np
from grammar_probe import PAIRS, score
from prefix_text import prefix_features,MODEL
from complete_text import load_model

root=Path(__file__).resolve().parent
source=root/"source-drops/bpp_auc_integrated/holocron/UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json"
data=json.loads(source.read_text())["holocron_archive"]["use_cases"]["0"]
families=["rules_of_inference","semantic_inference_rules","harmonic_inference_rules","tensor_inference_rules","emotional_inference_rules"]
forms=[(family,key,value) for family in families for key,value in data[family].items()]
# The compiler's referent is a string: the exact source rule's variable
# does not encode grammatical number. Count surfaces, not paraphrased rules.
copular={"is":[], "are":[]}
for family,key,value in forms:
    for word in copular:
        if re.search(r"\b"+word+r"\b",value):
            copular[word].append({"family":family,"key":key,"source":value})

model,_=load_model(MODEL)
rows=[]
for singular,plural in PAIRS:
    f=prefix_features([singular.encode(),plural.encode()],model[0])
    delta=np.linalg.norm(f[0,64:]-f[1,64:])
    common=np.linalg.norm(f[:,64:])
    margins=[score(p,"is ",model,True)-score(p,"are ",model,True) for p in (singular,plural)]
    rows.append({"singular_prefix":singular,"plural_prefix":plural,
                 "local_channels_exactly_equal":bool(np.array_equal(f[0,:64],f[1,:64])),
                 "whole_minus_local_pair_distance":float(delta),
                 "whole_minus_local_joint_norm":float(common),
                 "relative_distinguishing_signal":float(delta/common),
                 "singular_correct_minus_other_log_likelihood":margins[0],
                 "plural_correct_minus_other_log_likelihood":-margins[1],
                 "readout_pair_margin_change":abs(margins[0]-margins[1])})
out={"source_sha256":hashlib.sha256(source.read_bytes()).hexdigest(),
     "checkpoint_sha256":hashlib.sha256(MODEL.read_bytes()).hexdigest(),
     "source_rules_count":len(forms),
     "is_rule_count":len(copular["is"]),"are_rule_count":len(copular["are"]),
     "source_copular_rules":copular,
     "agreement_correct":sum((x["singular_correct_minus_other_log_likelihood"]>0)+(x["plural_correct_minus_other_log_likelihood"]>0) for x in rows),
     "agreement_total":16,"pairs":rows}
(root/"agreement-diagnostic.json").write_text(json.dumps(out,indent=2)+"\n")
print(json.dumps({k:v for k,v in out.items() if k not in ("pairs","source_copular_rules")},indent=2))
print("largest pair's readout margin difference",max(x["readout_pair_margin_change"] for x in rows))
print("range relative distinguishing signal",min(x["relative_distinguishing_signal"] for x in rows),max(x["relative_distinguishing_signal"] for x in rows))
