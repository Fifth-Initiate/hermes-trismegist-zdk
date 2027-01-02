# Zoe native Hermes integration

This public source release contains the English Magic punch-card computer and the native geometric carrier. On compatible Linux with Python 3, NumPy, make, Go 1.22+ and PyYAML, install into an explicitly chosen Hermes home:

    python3 zoe-native/install.py --home /absolute/path/to/hermes/home

Existing separately installed Bowery MCP service, provider credentials, permissions and unrelated settings are retained. The private service implementations and data are not included. If those services are already configured, the standard MCP client can start all three; otherwise the public native RNK, Magic and geometric-carrier services are started:

    python3 zoe-native/activate.py --home /absolute/path/to/hermes/home

Python MCP client package required for activation. No hosted service is modified.

## Reciprocal pair geometry

The installed geometric-carrier service exposes `phasor_twin_pair`. Supply the original integer p, q, K, P as decimal or 0x hexadecimal strings. It returns reversible endpoint coordinates and the exact reciprocal numerator and denominator; it does not determine primality. The corrected original V17 and spatial-depth cockpit are in [geometric-carrier/renderers](geometric-carrier/renderers/). The HTML engines use their existing integer worker, torus and CSV export.

The install also builds the [native RNK implementation](integrations/native-rnk) from its original Go source, retaining the trained byte checkpoint and the five MCP operations. No external model weights are changed.
