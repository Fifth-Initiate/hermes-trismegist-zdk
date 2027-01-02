# Doppler construction and source provenance

- 2025-09-04, [Apex-Fold Computational Geometry](https://chatgpt.com/c/6870d528-30d8-8006-8fe9-d2b200edacf4?messageId=8cebc90a-5f8c-4b3e-930f-d6166677c14f). Original frequency-ratio shear D=f'/f, θ' = θ + 2π log₂(D).
- 2026-05-23, [Monochord reciprocity](https://chatgpt.com/c/6a0cf0a9-9b90-83e8-a50a-1694cab2ab2f?messageId=bb7c6ee4-3166-496b-aff3-c538a29d20bb). Preserve the whole while expressing reciprocal length/frequency.
- 2026-08-22, [Reciprocal source/receiver phase transport](https://chatgpt.com/c/69e26dd5-2280-83ea-bbb4-166d1f5374ca?messageId=43ee985f-2ef2-43fb-9ed0-391e7cc4d6a1).
- 2026-11-29, [Standing-wave fixed relation](https://chatgpt.com/c/6b09df77-be7c-83e8-b3f5-9bdfbf9bdc7f?messageId=9813de0b-20ce-4d11-bc7f-540323031971) and [directed conjugation](https://chatgpt.com/c/6b09df77-be7c-83e8-b3f5-9bdfbf9bdc7f?messageId=6c04c9c9-9dbd-496e-abb5-c73505886495).
- 2026-12-08, [Retrograde transport](https://chatgpt.com/c/6b1735d7-c260-83e8-90cd-b52ddd796dfd?messageId=8502973e-5e4f-428d-87eb-f90c9cf108b1).

Implementation: the native input card determines whether its four-spell cycle executes in 3 or 4 clock pulses. D=4/duration; reciprocal D^-1, shear ±2π log₂(D). The buffer commits its candidate only after matching the original clock interval and checking reciprocal closure, retaining the previous actual tape and clock state. The 29-card inherited bus and original transition card bytes are unchanged. Logical 30 and 31 are the candidate and return buffer addresses (reflected physical 15 and 31). The cos/sin pair retains the signed quadrature; no one-dimensional magnitude is used to decide a transition. This is a computational use of the source's phase law, not a model of real acoustic propagation or a physical soliton. The fifth-bit bus is not an implementation of the full von Neumann CA rule table.

The original source's stated half-angle anchors contain an arithmetic error: s(θ)=1/2+i·cot(θ/2)/2 gives ±1/(2√3) at θ=2π/3,4π/3, not ±√3/2; the latter occurs at π/3,5π/3. This construction uses the exact shear on the circle, not the erroneous anchor.

The original conversation search is partial; this provenance records the sources actually retrieved, not a claim that every historical Doppler discussion was accessible.

