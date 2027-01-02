"""RNK output partition, retaining the native residual as its own coordinate."""
import numpy as np
from energy_text import OUT_EPS, decode


def partition_readout(features, parameters, epsilon=OUT_EPS, admissible=None):
    _, (_, amplitude, _) = decode(features, parameters)
    energy = np.square(amplitude.astype(np.float64))
    if admissible is not None:
        # Exclusion removes transport, not energy. Reassign it to residual.
        allowed = np.broadcast_to(np.asarray(admissible, dtype=bool), energy.shape)
        residual = epsilon + np.sum(np.where(allowed, 0.0, energy), axis=-1, keepdims=True)
        admitted = np.where(allowed, energy, 0.0)
    else:
        residual = np.full((*energy.shape[:-1], 1), epsilon)
        admitted = energy
    denominator = epsilon + energy.sum(axis=-1, keepdims=True)
    return np.concatenate((admitted, residual), axis=-1) / denominator
