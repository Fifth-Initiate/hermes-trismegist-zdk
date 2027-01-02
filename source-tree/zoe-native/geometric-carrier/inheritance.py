"""Source-declared, ordered lineage edges, with exact reciprocal ancestry vectors."""
from fractions import Fraction as F
from collections import OrderedDict
# Source figure 2: four focal continental founders plus kumquat in its own edge;
# the Australian branch is independently represented, not mislabeled as the
# fifth progenitor of the commercial varieties.
CITRUS_FOUNDERS=("mandarin","pummelo","citron","micrantha","kumquat")
CITRUS_EDGES=OrderedDict([
 ("sour orange",("mandarin","pummelo")),
 ("lemon",("sour orange","citron")),
 ("Rangpur lime",("mandarin","citron")),
 ("red rough lemon",("mandarin","citron")),
 ("Mexican lime",("micrantha","citron")),
 ("calamondin",("kumquat","mandarin")),
])
# Known edges with ancestry proportions deliberately unspecified (source
# sweet orange is complex prior admixture / backcross, not a fixed simple F1).
OTHER_CITRUS_EDGES={"grapefruit":["pummelo","sweet orange"],"eremorange":["sweet orange","Australian desert lime"],"Australian finger lime admixture":["Australian finger lime","Australian round lime"]}
def channels(a,b):
    if len(a)!=len(b):raise ValueError("common basis required")
    common=tuple((x+y)/2 for x,y in zip(a,b))
    delta=tuple((x-y)/2 for x,y in zip(a,b))
    aa=tuple(x+y for x,y in zip(common,delta))
    bb=tuple(x-y for x,y in zip(common,delta))
    assert aa==a and bb==b
    assert sum(x*x for x in a+b)==2*sum(x*x for x in common+delta)
    return common,delta
def strings(v):return [str(x) for x in v]
def record(a,b):
    m,d=channels(a,b)
    return {"first":strings(a),"second":strings(b),"common":strings(m),"antisymmetric":strings(d),
            "first_return":strings(tuple(x+y for x,y in zip(m,d))),
            "second_return":strings(tuple(x-y for x,y in zip(m,d)))}
def census():
    vec={s:tuple(F(i==j) for i in range(len(CITRUS_FOUNDERS))) for j,s in enumerate(CITRUS_FOUNDERS)}
    entries=[]
    for child,(left,right) in CITRUS_EDGES.items():
        z=record(vec[left],vec[right]);vec[child]=tuple(F(x) for x in z["common"])
        assert sum(vec[child])==1
        entries.append({"child":child,"parents":[left,right],"idealized_ancestry":z})
    # Actual Brassica diagram: gametic chromosome contribution by A/C lineage.
    # Retain directed parent counts, not an assumption of equal viable gametes.
    basis=("A_n","A_r","A_s","C_n","C_o")
    def V(**x):return tuple(F(x.get(b,0)) for b in basis)
    crosses=[
       ("cultivated B. napus × B. rapa IMB",V(A_n=10,C_n=9),V(A_r=10),(9,20,8)),
       ("resynthesized B. napus × B. rapa IMB",V(A_r=10,C_o=9),V(A_r=10),(76,39,26)),
       ("resynthesized B. napus × B. rapa SI",V(A_r=10,C_o=9),V(A_s=10),(4,14,3)),
       ("B. oleracea TO × autotetraploid B. rapa IMB",V(C_o=9),V(A_r=20),(8,7,6))]
    br=[]
    for label,a,b,desc in crosses:
        out=tuple(x+y for x,y in zip(a,b))
        assert sum(out)==29 and sum(out[:3])==20 and sum(out[3:])==9
        br.append({"cross":label,"ordered_parent_chromosome_contributions":record(a,b),"child_chromosomes":strings(out),"observed_selfed_plants_F2_F3_F4":list(desc)})
    return {"brassica_basis":list(basis),"brassica":br,"citrus_basis":list(CITRUS_FOUNDERS),"citrus_idealized_crosses":entries,
            "source_known_edges_without_exact_parental_proportion":OTHER_CITRUS_EDGES,
            "reciprocal_operator":"a=m+d, b=m-d; norm²(a)+norm²(b)=2(norm²(m)+norm²(d)); applied within each typed lineage basis"}
