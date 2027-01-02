"""Source-derived SCM invariant carrier for fixed, explicitly specified affine transports.
June 1 source: ||T(s)-s||_2 < 1e-6 and |det(J)-1| < 1e-6.
This implementation supplies an immutable operator domain, transactional admission,
and retained rejected records rather than destructive silent purges.
"""
from dataclasses import dataclass
import numpy as np

ERROR_BOUND=1e-6

def _vector(value, dimension):
    x=np.asarray(value,dtype=np.float64)
    if x.shape != (dimension,) or not np.isfinite(x).all():
        raise ValueError("finite vector in the operator domain required")
    return np.array(x,copy=True)

class AffineTransport:
    __slots__=("_a","_b","_det","_dim")
    def __init__(self,matrix,offset):
        a=np.asarray(matrix,dtype=np.float64)
        if a.ndim!=2 or a.shape[0]!=a.shape[1] or not 1<=a.shape[0]<=256 or not np.isfinite(a).all():
            raise ValueError("finite square matrix required")
        dim=a.shape[0]
        # bytes own the immutable storage; arrays obtained from this buffer cannot be made writable.
        object.__setattr__(self,"_a",np.frombuffer(a.tobytes(),dtype=np.float64).reshape(dim,dim))
        object.__setattr__(self,"_b",np.frombuffer(_vector(offset,dim).tobytes(),dtype=np.float64))
        object.__setattr__(self,"_dim",dim)
        object.__setattr__(self,"_det",float(np.linalg.det(self._a)))
    def __setattr__(self,key,value): raise AttributeError("immutable transport")
    @property
    def dimension(self): return self._dim
    @property
    def determinant(self): return self._det
    def __call__(self,x): return self._a@x+self._b
    def residual(self,x):
        return np.linalg.norm(self(x)-x,axis=-1)
    def residual_batch(self,x):
        return np.linalg.norm(x@self._a.T+self._b-x,axis=1)
    def det_ok(self): return np.isfinite(self._det) and abs(self._det-1)<ERROR_BOUND

@dataclass(frozen=True)
class Admission:
    index:int
    residual:float
    determinant:float
    accepted:bool

class SystemMemory:
    def __init__(self,transport):
        if type(transport) is not AffineTransport: raise TypeError("fixed affine transport required")
        self._transport=transport
        self._states=[]
        self._rejected=[]
        self._next=0
    @property
    def states(self): return tuple((idx,np.array(v,copy=True)) for idx,v in self._states)
    @property
    def rejected(self): return tuple((idx,np.array(v,copy=True),decision) for idx,v,decision in self._rejected)
    @property
    def count(self): return len(self._states)
    def add_state(self,value):
        x=_vector(value,self._transport.dimension)
        residual=float(self._transport.residual(x))
        return self._commit(x,residual)
    def add_batch(self,values):
        u=np.asarray(values,dtype=np.float64)
        if u.ndim!=2 or u.shape[1]!=self._transport.dimension or not np.isfinite(u).all():
            raise ValueError("finite matrix of vectors required")
        u=np.array(u,copy=True)
        # BLAS may associate floating point operations differently from a vector product.
        # Keep source's single-vector evaluation at threshold and for receipt reproducibility.
        return [self.add_state(x) for x in u]
    def _commit(self,x,residual):
        idx=self._next; self._next+=1
        valid=np.isfinite(residual) and residual<ERROR_BOUND and self._transport.det_ok()
        decision=Admission(idx,residual,self._transport.determinant,bool(valid))
        stored=np.frombuffer(x.tobytes(),dtype=np.float64)
        if valid:self._states.append((idx,stored))
        else:self._rejected.append((idx,stored,decision))
        return decision
    def rebase(self,transport):
        """Explicit new epoch: reconsider every carried record, including prior rejections.
        Return a new carrier; source remains available and original addresses are retained.
        """
        if type(transport) is not AffineTransport or transport.dimension!=self._transport.dimension:
            raise ValueError("transport domain mismatch")
        target=SystemMemory(transport)
        records=list(self._states)+[(i,x) for i,x,_ in self._rejected]
        for idx,x in sorted(records,key=lambda item:item[0]):
            if target._next!=idx:raise RuntimeError("source address integrity")
            target.add_state(x)
        return target
