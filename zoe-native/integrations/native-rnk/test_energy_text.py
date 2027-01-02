import unittest
import numpy as np
from complete_text import load_model,next_bytes,DEFAULT,complete
from energy_text import check_native,extract,features,decode,ROOT,N,M

class NativeEnergyText(unittest.TestCase):
    def test_native_signal_path_and_gradient(self):
        r=check_native();self.assertLess(r["native_full_cymatic_max_error"],1e-6)
    def test_checkpoint_executes_and_normalizes(self):
        m,eps=load_model(DEFAULT)
        self.assertTrue(np.all(np.isfinite(m[0])))
        p=next_bytes(b"the unit",m,eps)
        self.assertEqual(p.shape,(256,))
        self.assertAlmostEqual(float(p.sum()),1,places=6)
        self.assertTrue(np.all(p>=0))
    def test_same_suffix_has_same_state(self):
        m,eps=load_model(DEFAULT)
        np.testing.assert_array_equal(next_bytes(b"earlier text the unit",m,eps),next_bytes(b"other stuff the unit",m,eps))
    def test_checkpoint_is_trained(self):
        m,eps=load_model(DEFAULT)
        self.assertTrue(np.any(m[0]!=np.array([1,.5,.25])))
        raw=np.load(ROOT/"verification/heldout-text-features.npz")
        p,_=decode(features(raw["b"],raw["f"],raw["c"],m[0],eps)[0],m)
        self.assertEqual(int(np.sum(p.argmax(-1)==raw["y"])),492)
    def test_reproducible_emission(self):
        m,eps=load_model(DEFAULT)
        a=complete(b"the unit",8,17,m,eps)
        b=complete(b"the unit",8,17,m,eps)
        self.assertEqual(a,b);self.assertEqual(len(a),16)
        
if __name__=="__main__":unittest.main()
