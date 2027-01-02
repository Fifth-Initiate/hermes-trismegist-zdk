#!/usr/bin/env python3

import hashlib
import math
import time
import argparse

# === 5D QUANTUM KEY GENERATOR (FULL EXECUTABLE) ===
def generate_5D_key(time_input: float) -> str:
    """
    Generates a deterministic cryptographic key using 5D projections.

    Parameters:
      - time_input: A floating-point representation of time (entropy source).

    Returns:
      - A cryptographic key (SHA-256 hash) derived from 5D transformations.
    """
    invRootTwo = 1 / math.sqrt(2)
    x = invRootTwo * math.sin(time_input) * math.cos(time_input * 2)
    y = invRootTwo * math.sin(time_input) * math.sin(time_input * 2)
    z = invRootTwo * math.cos(time_input * 2)
    w = invRootTwo * math.sin(time_input * 3) * math.cos(time_input * 2)
    v = invRootTwo * math.cos(time_input * 4) * math.sin(time_input * 3)

    hue = time_input % 1
    saturation = 0.8
    lightness = 0.5 + 0.2 * math.sin(time_input)

    entropy_string = f"{x:.12f}{y:.12f}{z:.12f}{w:.12f}{v:.12f}{hue:.6f}{saturation:.6f}{lightness:.6f}"
    key = hashlib.sha256(entropy_string.encode()).hexdigest()
    return key

# === MAIN EXECUTION FUNCTION ===
def main():
    parser = argparse.ArgumentParser(description='5D Quantum Cryptographic Key Generator')
    parser.add_argument('--time', type=float, default=time.time(),
                        help='Specify a time input (default: current system time)')
    args = parser.parse_args()

    key = generate_5D_key(args.time)

    print(f'🔑 Generated 5D Quantum Key: {key}')

if __name__ == '__main__':
    main()