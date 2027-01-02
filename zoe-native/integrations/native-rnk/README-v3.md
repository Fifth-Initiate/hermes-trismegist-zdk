# RNK Energy Partition v3 — experimental context carry

Prior branch `rnk-energy-partition-v2` remains at 1963f5d. This version removes the forced eight-byte restart from the model's native recurrence and incorporates the resulting contextual signal alongside the existing eight-byte local resolution. Both evaluations use the canonical B++ RNK partition and its trained coefficients; there is no independent branch-selection matrix. The readout observes the local signal and the difference between the whole-prefix and local evaluations. The numerical transport now runs directly in Go; the optional hash-vocabulary projection is skipped because the byte readout does not consume it.

The exact native angular phase is `π code/4`. No conversion of angular quantities to degrees or decimal angle units occurs.

The prefix is preserved up to the explicitly checked 65,536-byte native limit. It is not silently truncated. UTF-8 admissibility is applied before byte selection rather than repairing an invalid string afterward.

Run:
- `python prefix_text.py "The machine" --bytes 40`
- `python prefix_text.py --train` (new training using 32-, 64- and 128-byte source contexts)
- `python -m unittest -v test_prefix_text`
- `python grammar_probe.py` (independent agreement evaluation, not used for training)

## Remaining error
The independent agreement contrasts fail on eight of sixteen cases in both versions. The longer-prefix model is not a general-purpose English conversational model, and the hosted voice generator is not modified. This is an experimental source-level repair of context retention, not completion of foundational English generation. The original v2 and full-context-only experimental results remain available for comparison.
