"""Compatibility entry point for verified binary transport."""
from transport import binary_transport, mantissa, resonance, CONFIG, phase_transport

PRIME_BINDINGS = {int(k): v for k,v in CONFIG['legacy_bindings'].items()}
BINARY_PATTERNS = {p: mantissa(b) for p,b in PRIME_BINDINGS.items()}
LEGACY_BINARY_PATTERNS = dict(CONFIG['legacy_patterns'])

def verify_coherence(res, pattern, binding, prime):
    import math
    expected = PRIME_BINDINGS.get(prime)
    return (expected is not None and math.isfinite(res) and
            binding == expected and pattern == mantissa(res) and
            math.isclose(binding,resonance(.5,prime),rel_tol=0,abs_tol=1e-15))

def transport_binary(x, prime):
    result = binary_transport(x,prime)
    result['verified'] = verify_coherence(result['resonance'],result['pattern'],result['binding'],prime)
    return result

def euler_half_turn_transport(boaz_center_mod12, num_steps=307):
    return phase_transport(boaz_center_mod12,num_steps)

if __name__ == '__main__':
    import json
    print(json.dumps([transport_binary(.5,p) for p in PRIME_BINDINGS],indent=2))
