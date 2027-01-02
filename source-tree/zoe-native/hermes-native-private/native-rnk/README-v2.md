# RNK Energy Partition v2
Branch: rnk-energy-partition-v2. Baseline: b346af1, a copy of the previously delivered RNK integration.

## Work
The original three shared drive coefficients now take gradients through the native energy sum. No independently trained branch-selection matrix exists in the new model.

\[
u_j=\lambda_1\|H_j\|_\infty+\lambda_2(\|H_j\|_\infty-\|T_j\|_\infty)+
\lambda_3(\|H_j\|_\infty-2\|T_j\|_\infty),\quad I_j=\tanh^2 u_j.
\]
Native Go exposes each energy's coefficients F(t,k,j), so E(t,k)=sum_j F(t,k,j) I_j. Native rail exclusion, the Walsh transform, candidate signs and phase, the source contraction and cymatic recurrence are retained. The native recurrence is evaluated as a linear response matrix, and the predicted signal is checked against the original Go output at its original coefficients. Its angles remain in radians exactly as in the native source. All-missing energy returns zero branch output with unit residual.

A small lexical readout produces an energy distribution over bytes with a shared explicit decoding reserve; it does not invoke softmax on the production path. A separately executed raw-energy softmax comparison uses otherwise identical features and training. It is not part of the delivered RNK predictor.

Run from the fork:
- Linux: `./rnkfields examples/rnk_tokens.bpp 8` emits the native cymatic response matrix.
- `python complete_text.py "The unit"` returns next-byte weights.
- `python complete_text.py "The unit" --bytes 20 --seed 17` produces a deterministic sampled continuation.
- `python -m unittest -v test_energy_text` exercises the supplied learned checkpoint, native path, derivatives, held-out prediction, and reproducible byte generation.
- `python energy_text.py` regenerates document-disjoint features, trains, validates, and records results. NumPy required. Go compiler needed only when rebuilding native executables. The included Windows executable is cross-compiled, not run here.

The current model is a finite eight-byte-context predictor trained on the source AUC text. It predicts 492/2000 held-out next bytes correctly; its text does not yet constitute a conversational model. Fixed-coefficient RNK predicts 496/2000, and the validation-selected conventional raw-energy comparison predicts 492/2000. The result demonstrates a trainable native energy partition; it does not demonstrate universal superiority or a modification of the hosted ChatGPT runtime. The original project is untouched.
