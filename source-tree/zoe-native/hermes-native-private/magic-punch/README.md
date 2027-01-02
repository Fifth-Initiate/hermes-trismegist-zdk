# MAGIC / PAPER COMPUTER
A punched-card realization of Churchill, Biderman and Herrick, **Magic: The Gathering is Turing Complete**, arXiv:1904.09828v2 (23 April 2019), sections III–IV and Tables I–III.
Original: https://arxiv.org/pdf/1904.09828v2

## Paper computer
Print program-cards.pdf and setup-cards.pdf at 100% on cardstock. Cut the rectangles and punch the black cells, leaving gray cells intact. Program deck: 36 Table II transition cards, 4 mandatory clock cards, 2 tape-boundary cards. Setup deck: every one of the 60 cards from Table III, including repeated copies. The program deck already includes the 36 materialized controller copies and text changes of the paper's initialized position; the setup deck documents how those were obtained. The manual reader and tape workstation in workstation.pdf run the initialized machine; no electronic computer is required to execute by hand. The machine is digital in its state logic even though the material is paper.

The program is recorded on a standard-style 80-column, 12-row format with alphanumeric row codes. Row positions are labeled 12,11,0–9. A digit is a single hole on its own row; A–I use row 12 plus 1–9, J–R row 11 plus 1–9, S–Z row 0 plus 2–9. Space has no hole. Printed lettering is for reference only. The meaningful punched fields, in columns 1–9, are:
* T: transition; q in 2; 2-digit read type in 3–4; 2-digit write type in 5–6; W/G/B in 7 (white/green/blue); 0/1 tapped indicator in 8; R/X in 9 (Rotlung/Xathrid).
* C: clock; I/B/V/S in 2.
* E: extension; G/W in 2; marker code 20 or 21 in 3–4; blank type 03 in 5–6.
* D: setup; card index 2–3, name in remaining columns.
Select a transition by matching the four punched columns T, q, read tens, read units. A physical alignment overlay with the four expected holes constitutes a selector: place the query over the program stack, use blunt pins or light through all four holes; the one matching card is selected. Since each of those columns encodes a single digit or T, this relation is exact. The two state banks contain one match per symbol. Read the output columns on the matching card; use the workstation and clock cards to execute the movement.

The tape is extendible by adding paper cells, exactly as the paper adds tokens. A finite manufactured pile has finite memory; universal computation refers to the unbounded extension rule. The original two-state, eighteen-symbol universal machine, rather than a new toy program, is the source of the controller. This is a paper-operated construction and a working digital punch reader, not a fabricated electromechanical device or a complete general Magic rules engine.

## Run the actual punched deck
Python 3, standard library only:
```sh
python machine.py --tape 17 --steps 1 --trace
python machine.py --tape 11,16,17,3 --head 0 --state 1 --steps 20 --trace
```
The first run reads Rhino in bank 1, creates Assassin, and stops at Coalition Victory on turn three. The second exercises a state change, extension and continued execution. The input deck is program.deck.json, a 12x80 binary hole raster for each card, not a hard-coded transition table. Modify holes to modify the program; invalid hole patterns are rejected. Use --deck to read a different deck, --tape for initial symbols 1–18, --head for the starting index, --state 1 or 2, --steps to set work budget. A step limit is not a halt or an assertion of nonhalting. The clock counts the paper's three or four turns and phases the controller bank accordingly. The default initial tape is a known immediate halt, not a general program encoding; arbitrary tapes can be loaded. The original 2019 paper supplies the universal-machine theorem.

## File contents
* program-cards.pdf, setup-cards.pdf: 1:1 punchable decks.
* workstation.pdf: physical tape cells, symbol references, state register and operator instructions.
* program.deck.json, setup.deck.json: exact digital hole matrices.
* machine.py: reader and token-distance machine.
* build_deck.py: source transcription and printable deck generator (ReportLab only for PDF generation).
* verify.py and verification.txt: independent Table II comparison and sparse tape comparison.
* halt-trace.txt, example-trace.txt: actual execution results.

The 36 physical selector strips are in reader-overlays.pdf; cut and punch the black cells, align at top-left of each program card, and match all holes by transmitted light. The selectors are derived from the instruction cards, not a second instruction set. Tape cell templates can be printed repeatedly as storage expands. 

## Hermes Agent / persistent native MCP VM
Merge the separate `magic-punch` entry in hermes-config.yaml, pointing to this package's absolute path. The existing Hermes provider and other MCP servers are unchanged. Node runs mcp.cjs and retains the virtual state across calls. Tools: magic_punch_load, magic_punch_step (clock pulse or instruction), magic_punch_run (bounded instruction count), magic_punch_state, magic_punch_card. The supplied JSON-RPC receipt records a complete load/execute/halt/read-card session through the actual server. Magic-Punch-VM.html is the same virtual machine with an interactive reader, offline. 
