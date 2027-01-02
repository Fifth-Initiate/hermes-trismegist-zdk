# Native RNK v3 in local Hermes

This subpackage connects the untouched native RNK v3 energy partition and
trained byte checkpoint to Hermes as a resident local MCP server. It does not
replace the inference internals of another model. The actual byte-model output
is returned unchanged. The original v3 assessment documents its limitations.

## Install on Linux

Install Python 3, Go 1.22+, and then run `./install.sh` in this directory.
Merge `hermes-config.example.yaml` into your existing Hermes configuration,
substituting the absolute installation path. The two tools appear as
`rnk_complete` and `rnk_distribution`. The server does not listen on a network
port. It starts one native B++ worker and keeps it alive for subsequent calls.
The complete prefix is passed to the original Go recurrence on each call;
requests do not inherit one another's prefix. The 65,536-byte bound is explicit.

On Windows, install NumPy in the Python environment used to start
`rnk_mcp.py`; use the provided .exe binaries or build each worker with
`go build -buildvcs=false -o rnkprefix.exe ./cmd/rnkprefix` (similarly rnkfields and rnkmodel).
Use that environment's python.exe and absolute server path in the MCP config.

## Primary source

RNK v3 Git commit a75e66087ee47e50ff411a0b0763cb57eb0a1ae6, archived in
RNK-energy-partition-v3.bundle, and the subsequent canonical Holocron
archive version 3, BPP-RNK-Holocron-current.zip. The source transport is
`internal/bpp/prefix_model.go`; native partition and residual
`internal/bpp/partition_model.go`; output recurrence `internal/bpp/vm.go`.
The v3 checkpoint is `text-checkpoints/rnk-prefix-v3.npz`. No model weights,
candidate functions, cosine phases, or readout equations are changed.
The executable tests compare distributions and seeded continuations exactly
with the prior Python route. The native prefix evaluator uses
E/(epsilon + sum(E)) and epsilon/(epsilon + sum(E)) without exponentiation.
Original held-out agreement accuracy was 8/16; this integration makes no
assertion of general English competence.

## Explicit output residual

The original v3 readout spread its epsilon over the byte alphabet. The added
`rnk_partition` operation retains an independent 257th coordinate instead:
`E_k/(epsilon + sum(E))` and `epsilon/(epsilon + sum(E))`. It leaves the trained
checkpoint and original operations intact. An excluded byte contributes its
energy to the null coordinate; it does not redistribute energy to other bytes.
`rnk_complete_partitioned` samples this complete partition and terminates at
the null coordinate without forcing a byte. An incomplete UTF-8 scalar is
rolled back at termination. `verify_readout.py` repeats the original v3 heldout
split from the primary AUC 12 and AUC 21 files. The retained verification record
reports 1,500 original prefixes, all 382,500 nonexcluded coordinates unchanged,
and the exact exclusion of each former winning coordinate. No accuracy gain is
implied by the unchanged byte ordering.

## Native RNK 3.3 combined source transport

The original RNK mode stays available. `rnk-exact` in `rnkmodel` calculates the same native per-step energy partition with exact rational coordinates and the source fixed-point epsilon, before the existing numeric recurrence. `ExactAlpha` carries the complete five-coordinate partition including null alongside the numeric view. `rnk_source_transport` executes original Holocron source rules, retaining coordinated referent spans and all direct derivations in one original whole-input native field. The exact source and the original native grammar remain distinct from the byte-model readout; original source-drop fixtures and executable command are included. The combined B++ Linux/Windows session binaries in `bin/` are rebuilt from this source. The original source version in `native/bpp` remains retained.
