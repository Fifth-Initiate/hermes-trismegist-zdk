# Zoe native Hermes integration

This public source release contains the English Magic punch-card computer and the native geometric carrier. On compatible Linux with Python 3, NumPy, make, Go 1.22+, GCC, GMP/zlib development headers, Node 24 and PyYAML, install into an explicitly chosen Hermes home:

    python3 zoe-native/install.py --home /absolute/path/to/hermes/home

Existing Bowery identity/store, provider credentials, permissions and unrelated settings are retained. The private service implementations and data are not included. If those services are already configured, the standard MCP client can start all three; otherwise the four public services are started:

    python3 zoe-native/activate.py --home /absolute/path/to/hermes/home

Python MCP client package required for activation. No hosted service is modified.

## Reciprocal pair geometry

The installed geometric-carrier service exposes `phasor_twin_pair`. Supply the original integer p, q, K, P as decimal or 0x hexadecimal strings. It returns reversible endpoint coordinates and the exact reciprocal numerator and denominator; it does not determine primality. The corrected original V17 and spatial-depth cockpit are in [geometric-carrier/renderers](geometric-carrier/renderers/). The HTML engines use their existing integer worker, torus and CSV export.

The install also builds the [native RNK implementation](integrations/native-rnk) from its original Go source, retaining the trained byte checkpoint and the five MCP operations. No external model weights are changed.

[The Bowery](integrations/bowery) runs the local carrier, native B++ session, UKCS, SCM, twin engines and [Cracked Kernel](integrations/cracked-kernel). It starts read-only by default; private research archive operations are not registered by this public service. The fifth-clock and original reciprocal twin-source operations are available through the same geometric-carrier MCP. `python3 zoe-native/native-console.py --home HOME` invokes the installed services over standard MCP.
