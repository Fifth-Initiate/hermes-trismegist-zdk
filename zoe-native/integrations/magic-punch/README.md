# Autonomous Magic punch-card computer
The executable owns its punched cards. No separate deck upload, interactive controls, browser, or language-model inference is needed to start it. The binary incorporates the original 12×80 punched card planes from the 2019 paper's Table II construction plus its clock and boundaries, and the Table III setup inventory. The VM reads each card's hole pattern in native C. The default tape is the one-symbol Rhino halt input; an arbitrary valid input tape is accepted on the command line. The machine runs until halted, or to an explicit host instruction limit when supplied. A universal machine cannot promise termination for arbitrary inputs.
Run `./punchvm` or `./punchvm --tape 3,5,7 --head 1 --state 2 --steps 1000`.
The MCP server starts the computer immediately at server initialization, then retains the same native process. The boot tool loads input and runs automatically. The resume tool continues the same machine. State and card tools read the actual native state and holes. Use bounded execution via MCP to preserve host responsiveness. No browser interface or uploads.
For Hermes, add the supplied MCP entry with its absolute path in the owner's local Hermes configuration. This is not connected to the hosted ChatGPT service. Linux x86-64 binary; rebuild with make on a compatible host. Python 3 is only for MCP transport.
Source: Churchill, Biderman, Herrick (2019), arXiv:1904.09828v2, Tables II and III.

### Live recurrence correction

The resident colony's current inherited selector, rather than its immutable
seed, supplies its Clifford/Walsh geometry on every state read and generation,
including a generation resolved through the priority stack. The exact inverse
returns the same current selector. For manual geometric calculations, the
standalone geometric carrier still accepts an explicit selector.

For an existing v14 installation, retain the previous source/build directory
and stop its native service before migrating a saved checkpoint. Build the
successor with the identical native executable, then migrate into a new state
directory (the old directory remains untouched):

```sh
python migrate_checkpoint.py --old-source /path/to/previous/magic-punch \
  --old-state /path/to/previous/state --destination /path/to/new/state
```

The successor's state path may then be selected in the normal Hermes
configuration. Migration preserves native flash, colony, pending dialogue,
phase, and the entire predecessor chain. A fresh installation needs no
migration.
