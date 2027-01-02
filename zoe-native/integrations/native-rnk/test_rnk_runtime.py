import unittest
import numpy as np
from rnk_runtime import NativeRNK
from prefix_text import prefix_features, generate, MODEL
from complete_text import load_model
from energy_text import decode

class ResidentRNKTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.native=NativeRNK()
        cls.original,_=load_model(MODEL)
    @classmethod
    def tearDownClass(cls):
        cls.native.close()
    def test_exact_existing_native_distribution(self):
        for p in (b"", b"The machine", "A longer prefix: π".encode()):
            expected=decode(prefix_features([p],self.original[0]),self.original)[0][0]
            np.testing.assert_array_equal(self.native.distribution(p),expected)
    def test_resident_output_exact_seed_and_utf8(self):
        for prompt,seed in (("The machine ",17),("π ",41)):
            expected=generate(prompt,24,seed,self.original)[len(prompt):]
            self.assertEqual(self.native.complete(prompt,24,seed),expected)
    def test_request_isolation(self):
        p=b"The engine beside the tools "
        first=self.native.distribution(p)
        self.native.distribution(b"Completely unrelated native context")
        np.testing.assert_array_equal(self.native.distribution(p),first)
    def test_no_silent_truncation(self):
        with self.assertRaises(ValueError):
            self.native.complete("a"*65535,2)

if __name__=="__main__":
    unittest.main()
