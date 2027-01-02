import unittest,numpy as np
from prefix_text import full_prefix_features,prefix_features,utf8_allowed,advance_utf8,generate,MODEL,DEFAULT
from complete_text import load_model,next_bytes
from energy_text import decode
class TestPrefix(unittest.TestCase):
    def test_actual_short_path(self):
        p,eps=load_model(DEFAULT);prefix=b"the model";f=full_prefix_features([prefix[-8:]],p[0])
        np.testing.assert_allclose(decode(f,p)[0][0],next_bytes(prefix,p,eps),atol=1e-6)
    def test_far_context(self):
        p,_=load_model(DEFAULT)
        a=b"The engine in the workshop beside the tools ";b=b"The engines in the workshop beside the tools "
        self.assertEqual(a[-8:],b[-8:])
        f=prefix_features([a,b],p[0])
        np.testing.assert_array_equal(f[0,:64],f[1,:64])
        self.assertFalse(np.array_equal(f[0,64:],f[1,64:]))
    def test_utf8_grammar(self):
        for lead,good,bad in [(0xe0,0xa0,0x80),(0xed,0x9f,0xa0),(0xf0,0x90,0x80),(0xf4,0x8f,0x90)]:
            p=advance_utf8(b"",lead);m=utf8_allowed(p,3)
            self.assertTrue(m[good]);self.assertFalse(m[bad])
        self.assertFalse(utf8_allowed(b"",1)[0xc2])
    def test_unicode_output(self):
        p,_=load_model(MODEL)
        self.assertTrue(generate("The machine ",20,17,p).startswith("The machine "))
if __name__=='__main__':unittest.main()
