import importlib.util
import math
import unittest
from pathlib import Path
import transport as t

class TransportTests(unittest.TestCase):
    def test_exact_wolf(self):
        self.assertEqual((t.W.numerator,t.W.denominator),(531441,524288))
        self.assertAlmostEqual(float(t.kappa()),math.log2(float(t.W)),places=14)
    def test_complete_map(self):
        self.assertEqual(len(t.PREPOSITIONS),22)
        self.assertEqual([t.PREPOSITIONS[x] for x in ('through','with','for')],[4,11,10])
    def test_punctuation_and_verbatim(self):
        text='Through, WITH; for. Among!'
        r=t.sentence(text);self.assertEqual(r['text'],text)
        self.assertEqual([x['step'] for x in r['transports']],[4,11,10,12])
        for x in r['transports']:self.assertEqual(text[slice(*x['span'])],x['token'])
    def test_all_prepositions(self):
        self.assertEqual(len(t.sentence(' '.join(t.PREPOSITIONS))['transports']),22)
    def test_sequential_trace(self):
        r=t.traverse();self.assertEqual([x['path'] for x in r['trace']],list(t.ORDER))
        for a,b in zip(r['trace'],r['trace'][1:]):self.assertEqual(a['output'],b['input'])
    def test_composition_identity(self):
        for k in (1,4,11,22):
            r=t.traverse(z=.5,p=3,k=k)
            expected=t.resonance(.5,3)*t.cmath.exp(2j*math.pi*.5/3)*t.step(k)**4
            self.assertAlmostEqual(abs(r['multiplier']-expected),0,places=12)
            self.assertFalse(r['unity_verified'])
    def test_singularities(self):
        for z in (0,1,2,-1):
            with self.assertRaises(ValueError):t.traverse(z=z,p=2)
    def test_invalid_domains(self):
        for p in (0,-2,float('nan')):
            with self.assertRaises(ValueError):t.resonance(.5,p)
        for k in (0,23,1.5,True):
            with self.assertRaises(ValueError):t.step(k)
    def test_three_profiles(self):
        self.assertAlmostEqual(t.traverse(profile='trig-phase-inverse')['multiplier'].real,.5)
        self.assertAlmostEqual(t.traverse(profile='geometric-reciprocal')['multiplier'].imag,1.5*t.step(1)**4)
    def test_binary_binding_and_tamper_evidence(self):
        for p in (2,3,5,7,11):
            r=t.binary_transport(.5,p)
            self.assertTrue(r['binding_verified']);self.assertFalse(r['legacy_pattern_matches_binding'])
            self.assertEqual(r['pattern'],r['binding_pattern'])
        with self.assertRaises(ValueError):t.binary_transport(.5,13)
    def test_binary_other_coordinate(self):
        r=t.binary_transport(.25,3)
        self.assertFalse(r['at_binding_coordinate']);self.assertNotEqual(r['pattern'],r['binding_pattern'])
    def test_phase_start_used(self):
        a=t.phase_transport(0);b=t.phase_transport(6)
        self.assertAlmostEqual(float(b['phase_mod12']),(float(a['phase_mod12'])+6)%12)
        self.assertNotEqual(a['integer_corridor']['rails'],b['integer_corridor']['rails'])
    def test_candidate_only(self):
        self.assertEqual(t.corridor(1842)['rails'],(5,7))
        self.assertEqual(t.corridor(1842)['primality'],'unassessed')
        self.assertEqual(1841,7*263)
    def test_anchor_and_rails(self):
        self.assertEqual(3+7,2*5)
        def prime(n):return n>=2 and all(n%d for d in range(2,math.isqrt(n)+1))
        triples=[]
        for p in range(3,10000,2):
            if all(prime(q) for q in (p-2,p,p+2)):triples.append((p-2,p,p+2))
            if p>3 and prime(p) and prime(p+2):self.assertIn((p%12,(p+2)%12),((5,7),(11,1)))
        self.assertEqual(triples,[(3,5,7)])

class AdapterTests(unittest.TestCase):
    def test_binary_recovery_terminates(self):
        import uplf_transport as b
        for p in b.PRIME_BINDINGS:
            self.assertTrue(b.transport_binary(.5,p)['verified'])
        with self.assertRaises(ValueError):b.transport_binary(.5,13)
    def test_corruption_rejected(self):
        import uplf_transport as b
        r=b.transport_binary(.5,3)
        self.assertFalse(b.verify_coherence(r['resonance'],'0'*50,r['binding'],3))
        self.assertFalse(b.verify_coherence(r['resonance'],r['pattern'],0,3))
    def test_nlp_uses_complete_map(self):
        from nlp_engine import NLP_Engine
        e=NLP_Engine()
        self.assertEqual(e.prep_map,t.PREPOSITIONS)
        for word in t.PREPOSITIONS:
            r=e.transport_through_sentence(word+',')
            self.assertEqual(r['transports'][0]['step'],t.PREPOSITIONS[word])
        with self.assertRaises(KeyError):e.map_preposition('banana')
        with self.assertRaises(ValueError):e.integrative_path(0,2,1,1)

if __name__=='__main__':unittest.main()
