#!/usr/bin/env python3
"""Original Ulam chronology, existing directed-edge buckyball and exact residue wheel."""
import argparse, json, math, csv
from pathlib import Path
from fractions import Fraction
import numpy as np

def source_carrier():
    doc=json.loads((Path(__file__).parent/'source/buckyball.json').read_text())
    base=np.array(doc['baseVertices'],dtype=float)
    v=np.array(doc['vertices'],dtype=float)
    faces=doc['faces']
    # Face entries may be objects: use the source's vertex index lists.
    print('face example',faces[0]) if False else None
    if isinstance(faces[0],dict):
        faces=[f.get('vertices',f.get('indices')) for f in faces]
    E={tuple(sorted((a,b))) for f in faces for a,b in zip(f,f[1:]+f[:1])}
    assert (len(v),len(E),len(faces))==(60,90,32)
    assert sorted(map(len,faces))==[5]*12+[6]*20
    axis=base[0]/np.linalg.norm(base[0])
    theta=2*math.pi/5
    axis_cross=np.array([[0,-axis[2],axis[1]],[axis[2],0,-axis[0]],[-axis[1],axis[0],0]])
    R=np.eye(3)*math.cos(theta)+(1-math.cos(theta))*np.outer(axis,axis)+math.sin(theta)*axis_cross
    dist=np.linalg.norm(v@R.T-v[:,None,:],axis=2)
    # row i, column j = distance between rotated j and original i.
    perm=np.argmin(dist,axis=0)
    assert max(dist[perm,np.arange(60)])<1e-12 and len(set(perm))==60
    assert {tuple(sorted((int(perm[a]),int(perm[b])))) for a,b in E}==E
    orbits=[]; seen=set()
    for i in range(60):
        if i in seen: continue
        orbit=[i]
        for j in range(4): orbit.append(int(perm[orbit[-1]]))
        assert int(perm[orbit[-1]])==i and len(set(orbit))==5
        seen.update(orbit);orbits.append(orbit)
    assert len(orbits)==12
    return v,faces,E,orbits,R

def ulam(n):
    if n==1:return (0,0)
    r=(math.isqrt(n-1)+1)//2
    off=(2*r+1)**2-n
    if off<2*r:return (r-off,-r)
    if off<4*r:return (-r,-r+off-2*r)
    if off<6*r:return (-r+off-4*r,r)
    return (r,r-(off-6*r))

def candidates(limit):
    if limit>=5:yield 3
    if limit>=7:yield 5
    # Both mod-12 corridors; mod-5 exclusion is the fivefold pocket.
    residues=[r for r in range(60) if r%12 in (5,11) and math.gcd(r*(r+2),60)==1]
    assert residues==[11,17,29,41,47,59]
    for k in range(limit//60+1):
        for r in residues:
            p=60*k+r
            if p+2<=limit:yield p

def sieve(n):
    a=bytearray(b'\1')*(n+1);a[:2]=b'\0\0'
    for p in range(2,math.isqrt(n)+1):
        if a[p]:a[p*p::p]=b'\0'*((n-p*p)//p+1)
    return a

def run(limit,out):
    v,F,E,orbits,R=source_carrier()
    prime=sieve(limit)
    C=list(candidates(limit)); P=[p for p in C if prime[p] and prime[p+2]]
    assert P==[p for p in range(2,limit-1) if prime[p] and prime[p+2]]
    def vert(n):return orbits[n%12][n%5]
    source_slot={vert(n):n for n in range(60)}
    assert len(source_slot)==60
    # one genuine spin of the buckyball advances integer address by twelve on
    # the mod-5 clock only after TWO turns: 12 ≡ 2 mod 5. Use R² here.
    for n in range(60):
        assert vert(n+12)==orbits[n%12][(n%5+2)%5]
    # geometric measures remain exact fractions; no float used to decide prime membership.
    total=Fraction(0)
    with (out/'twin-incidences.csv').open('w') as f:
        wr=csv.writer(f);wr.writerow(['p','q','winding60','p_mod12','q_mod12','p_mod5','q_mod5','p_vertex','q_vertex','p_ulam_x','p_ulam_y','q_ulam_x','q_ulam_y','center_num','center_den','half_width_num','half_width_den','source_rail_a','source_unwrapped_t','comma_three_exponent','comma_two_exponent'])
        for p in P:
            q=p+2
            m=Fraction(p+1,p*q); d=Fraction(1,p*q)
            assert (m+d,m-d)==(Fraction(1,p),Fraction(1,q))
            total+=2*m
            wr.writerow([p,q,p//60,p%12,q%12,p%5,q%5,vert(p),vert(q),*ulam(p),*ulam(q),m.numerator,m.denominator,d.numerator,d.denominator,p%12,p-(p%12),12*(p-(p%12)),-19*(p-(p%12))])
    # RNK original residual epsilon=1, both incidences of five retained.
    # Store exact weights symbolically / common denominator to avoid duplicating it per edge.
    norm=1+total
    residual=1/norm
    import sys
    sys.set_int_max_str_digits(0)
    counts={r:sum(p%60==r for p in P) for r in [3,5,11,17,29,41,47,59]}
    result=dict(limit=limit,candidates=len(C),pairs=len(P),occupied_pockets=counts,
                spin_radians='2pi/5',source_mesh={'vertices':60,'edges':90,'faces':32,'pentagons':12,'hexagons':20},
                spin_orbits=orbits,slot_to_vertex={str(n):vert(n) for n in range(60)},
                RNK={'epsilon':'1','active_total':str(total/norm),'residual':str(residual),'total':'1'},
                complete_finite_census=True)
    (out/'buckyball-spin.json').write_text(json.dumps(result,indent=2))
    import matplotlib
    matplotlib.use('Agg')
    import matplotlib.pyplot as plt
    from mpl_toolkits.mplot3d.art3d import Line3DCollection
    fig=plt.figure(figsize=(17,7),facecolor='#101722')
    a=fig.add_subplot(131,projection='3d',facecolor='#101722')
    a.add_collection3d(Line3DCollection([[v[u],v[w]] for u,w in sorted(E)],colors='#73818c',linewidths=.9))
    live=[11,17,29,41,47,59]; col=['#2ee6d6' if r%12==5 else '#ffbf55' for r in live]
    for r,c in zip(live,col):
        i,j=vert(r),vert(r+2);a.scatter(*v[i],c=c,s=70);a.scatter(*v[j],c=c,s=40,marker='D')
        a.plot(*np.array([v[i],v[j]]).T,color=c,linewidth=1.4,alpha=.7)
        a.text(*v[i]*1.12,str(r),color=c,fontsize=10)
    a.set(xlim=(-1.8,1.8),ylim=(-1.8,1.8),zlim=(-1.8,1.8));a.set_box_aspect((1,1,1));a.set_axis_off();a.set_title('Buckyball · six live mod-60 pockets',color='white')
    b=fig.add_subplot(132,facecolor='#101722')
    # actual original Ulam integer chronology (small visual window only).
    cap=min(limit,4096); xy=np.array([ulam(n) for n in range(1,cap+1)])
    b.plot(xy[:,0],xy[:,1],color='#344451',linewidth=.35)
    for p in P:
        if p+2>cap:break
        x,y=ulam(p);w,z=ulam(p+2);c='#2ee6d6' if p%12==5 else '#ffbf55'
        b.plot([x,w],[y,z],color=c,linewidth=.7);b.scatter([x,w],[y,z],color=c,s=4)
    b.set_aspect('equal');b.axis('off');b.set_title(f'Ulam chronology · first {cap:,} addresses',color='white')
    c=fig.add_subplot(133,projection='3d',facecolor='#101722')
    theta=np.linspace(0,2*math.pi,37); phi=np.linspace(0,2*math.pi,25)
    T,U=np.meshgrid(theta,phi)
    c.plot_wireframe((1.5+.25*np.cos(U))*np.cos(T),(1.5+.25*np.cos(U))*np.sin(T),.25*np.sin(U),color='#40505d',alpha=.45,linewidth=.45)
    kap=12*math.log2(3)-19
    for ar,color in [(5,'#2ee6d6'),(11,'#ffbf55')]:
        values=np.array([p for p in P if p%12==ar],dtype=float)
        th=2*math.pi*(values%12)/12; ph=2*math.pi*np.mod(kap*(values-ar),1)
        c.scatter((1.5+.25*np.cos(ph))*np.cos(th),(1.5+.25*np.cos(ph))*np.sin(th),.25*np.sin(ph),c=color,s=6)
    c.set(xlim=(-1.8,1.8),ylim=(-1.8,1.8),zlim=(-.5,.5));c.set_box_aspect((1,1,.5));c.set_axis_off();c.set_title('Original residual torus · retained winding',color='white')
    fig.suptitle('ULAM / FIVEFOLD ROTOR',color='white',fontsize=18)
    fig.text(.5,.06,f'{len(P):,} actual twin pairs through {limit:,} · exact finite census · source geometry retained',ha='center',color='#c5d1d9')
    fig.savefig(out/'ulam-buckyball.png',dpi=160,bbox_inches='tight',facecolor=fig.get_facecolor());plt.close(fig)
    print({k:result[k] for k in ['limit','candidates','pairs','occupied_pockets','source_mesh']})
if __name__=='__main__':
    p=argparse.ArgumentParser(); p.add_argument('--limit',type=int,default=65539);p.add_argument('--out',type=Path,default=Path('.')); a=p.parse_args()
    if a.limit<7:raise ValueError('limit >= 7')
    a.out.mkdir(parents=True,exist_ok=True);run(a.limit,a.out)
