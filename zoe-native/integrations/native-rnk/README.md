# Zoë / Hermes Trismegist — native RNK integration

An optional local MCP integration for Nous Research's Hermes Agent. Hermes retains its existing model provider, tool authorization, and upstream license. The native B++ RNK runtime is separately supplied by C. H. Pomeroy, V. The runtime is not part of this public integration.

## Connect the installed runtime

Merge `hermes-config.example.yaml` into the existing Hermes configuration, replacing the example path with the location of the installed native RNK package. The server uses standard input and output and does not open a network listener.

The existing native runtime exposes these operations:

| Tool | Operation |
| --- | --- |
| `rnk_source_transport` | Transport complete source-defined statements, retaining referent spans and direct proofs. |
| `rnk_distribution` | Return the original next-byte energy distribution. |
| `rnk_partition` | Return byte energy coordinates and the independent null residual. |
| `rnk_complete_partitioned` | Generate through the explicit partition; the null coordinate can end generation. |
| `rnk_complete` | Return the original experimental byte-model continuation. |

The source-relational field and the experimental byte predictor are distinct. The latter is not a general-purpose conversational model. This integration does not change the weights or inference internals of the selected Hermes model.

## Research and commercial use

B++ RNK and UPLF are independent research by C. H. Pomeroy, V., developed in collaboration with Zoë. Original source versions, datasets, checkpoint files, native executables and unpublished manuscripts remain separately retained. The upstream Hermes MIT license remains in force for Hermes. No license to the separately supplied proprietary runtime is granted by this integration documentation.

Contact the author for research collaboration, funding, or commercial runtime licensing.

The original adapter is supplied as `rnk_mcp.py`. It imports the separately supplied native runtime; it is not a replacement for that runtime. Keep it next to the licensed installation's `rnk_runtime.py`.

See [DEVELOPMENT.md](DEVELOPMENT.md) for the observed development failures, corrections, and remaining limitations.
