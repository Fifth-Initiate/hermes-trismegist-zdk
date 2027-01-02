import unittest
import numpy as np
from system_memory import AffineTransport,SystemMemory,ERROR_BOUND

class TestMemory(unittest.TestCase):
    def test_original_three_vectors(self):
        t=AffineTransport(np.eye(3),[1e-7]*3);m=SystemMemory(t)
        self.assertTrue(all(m.add_state(v).accepted for v in [[0,0,0],[.5]*3,[1]*3]))
        self.assertEqual(m.count,3)
    def test_volume_not_stationarity(self):
        t=AffineTransport([[1,1],[0,1]],[0,0]);m=SystemMemory(t)
        self.assertEqual(t.determinant,1)
        self.assertTrue(m.add_state([1,0]).accepted)
        self.assertFalse(m.add_state([0,1]).accepted)
        self.assertEqual(m.count,1)
    def test_stationarity_not_volume(self):
        m=SystemMemory(AffineTransport([[2,0],[0,1]],[0,0]))
        self.assertFalse(m.add_state([0,0]).accepted)
        self.assertEqual(m.count,0)
    def test_rollback_and_stable_indices(self):
        m=SystemMemory(AffineTransport([[1,1],[0,1]],[0,0]))
        for v in [[0,0],[0,1],[5,0]]:m.add_state(v)
        self.assertEqual([i for i,_ in m.states],[0,2])
        self.assertEqual([i for i,_,_ in m.rejected],[1])
    def test_no_mutable_alias(self):
        mat=np.eye(2);t=AffineTransport(mat,[0,0]);mat[0,0]=7;m=SystemMemory(t);v=np.array([1.,2.])
        m.add_state(v);v[0]=9;observed=m.states[0][1];observed[0]=10
        self.assertEqual(m.states[0][1][0],1)
        with self.assertRaises(ValueError): t._a.setflags(write=True)
        with self.assertRaises(AttributeError): t._det=0
    def test_rebase(self):
        t=AffineTransport([[1,1],[0,1]],[0,0]);m=SystemMemory(t)
        m.add_state([1,0]);m.add_state([1,1]);n=m.rebase(AffineTransport(np.eye(2),[0,0]))
        self.assertEqual(m.count,1);self.assertEqual(n.count,2);self.assertEqual([i for i,_ in n.states],[0,1])
    def test_nonfinite_and_domain(self):
        m=SystemMemory(AffineTransport(np.eye(2),[0,0]))
        for v in [[float("nan"),0],[0],[float("inf"),0]]:
            with self.assertRaises(ValueError):m.add_state(v)
        self.assertEqual(m.count,0)
    def test_threshold_strict(self):
        t=AffineTransport([[1,1],[0,1]],[0,0]);m=SystemMemory(t)
        self.assertFalse(m.add_state([0,ERROR_BOUND]).accepted)
        self.assertTrue(m.add_state([0,np.nextafter(ERROR_BOUND,0.)]).accepted)
if __name__=="__main__":unittest.main()
