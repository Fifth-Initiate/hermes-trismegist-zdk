"""Resident native RNK inference, using the recovered v3 checkpoint and B++ VM.

The transport and output energy equations are those in prefix_model.go and
energy_text.decode. The worker remains resident; request prefixes remain isolated.
"""
import base64
import json
import subprocess
import threading
from pathlib import Path
import numpy as np

from prefix_text import EXEC, CONFIG, MODEL, utf8_allowed, advance_utf8
from complete_text import load_model
from energy_text import decode, ROOT
from rnk_readout import partition_readout
import os
HOLOCRON=ROOT/("holocron.exe" if os.name=="nt" else "holocron")
HOLOCRON_SOURCE=ROOT/"source-drops"/"bpp_auc_integrated"/"holocron"/"UPLF_Axiomatic_Use_Cases_Holocron_v1_8.json"

class NativeRNK:
    def __init__(self, model=MODEL):
        self.par, self.epsilon = load_model(Path(model))
        if self.par[1].shape[0] != 128:
            raise ValueError("The resident runtime requires a v3 whole-prefix checkpoint")
        self.lock = threading.RLock()
        self.process = subprocess.Popen(
            [str(EXEC), str(CONFIG)], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
            text=True, bufsize=1, cwd=ROOT)

    def close(self):
        with self.lock:
            if self.process.stdin:
                self.process.stdin.close()
                self.process.wait(timeout=10)
            if self.process.stdout:
                self.process.stdout.close()

    def __enter__(self):
        return self

    def __exit__(self, *unused):
        self.close()

    def _native(self, prefix):
        prefix = prefix.rjust(8, b" ")
        if len(prefix) > 65536:
            raise ValueError("Native prefix limit is 65536 bytes")
        q = {"prefix":base64.b64encode(prefix).decode(),
             "lambda":self.par[0].astype(float).tolist(), "readout":8}
        with self.lock:
            self.process.stdin.write(json.dumps(q, separators=(",", ":"))+"\n")
            self.process.stdin.flush()
            response = self.process.stdout.readline()
            if not response:
                raise RuntimeError(f"Native RNK worker exited: {self.process.poll()}")
            result = json.loads(response)
        if isinstance(result, dict):
            raise RuntimeError(result.get("error", "native RNK error"))
        return np.asarray(result, dtype=np.float32).reshape(1, 64)

    def features(self, prefix):
        local = self._native(prefix[-8:])
        whole = self._native(prefix)
        return np.concatenate((local, whole-local), axis=1)

    def distribution(self, prefix):
        probability, _ = decode(self.features(prefix), self.par)
        return probability[0]

    def source_transport(self, text, family=""):
        if not isinstance(text,list) or not 1<=len(text)<=32 or any(type(t) is not str or len(t.encode("utf-8"))>65536 for t in text):
            raise ValueError("source statements outside admitted bounds")
        q={"text":text,"family":family,"lambda":self.par[0].astype(float).tolist()}
        cp=subprocess.run([str(HOLOCRON),str(HOLOCRON_SOURCE),"english-rnk",str(CONFIG)],
                          input=json.dumps(q),text=True,capture_output=True,cwd=ROOT,timeout=60)
        if cp.returncode:raise RuntimeError(cp.stderr.strip())
        return json.loads(cp.stdout)

    def partition(self, prefix, admissible=None):
        return partition_readout(self.features(prefix), self.par, admissible=admissible)[0]

    def complete_partitioned(self, text, count, seed=41):
        if type(count) is not int or count < 0:
            raise ValueError("Completion length must be a nonnegative integer")
        data = bytearray(text.encode("utf-8"))
        if len(data)+count > 65536:
            raise ValueError("Native prefix plus completion exceeds 65536 bytes")
        initial = len(data)
        pending = b""
        rng = np.random.default_rng(seed)
        for t in range(count):
            mass = self.partition(bytes(data), utf8_allowed(pending, count-t))
            # A single draw in the partition; no second normalization after exclusion.
            selected = min(int(np.searchsorted(np.cumsum(mass), rng.random(), side="right")), 256)
            if selected == 256:
                if pending:
                    del data[-len(pending):]
                return {"continuation": bytes(data[initial:]).decode("utf-8"),
                        "termination": "null", "residual": float(mass[-1])}
            data.append(selected)
            pending = advance_utf8(pending, selected)
        if pending:
            raise RuntimeError("Incomplete Unicode")
        return {"continuation": bytes(data[initial:]).decode("utf-8"), "termination": "length"}

    def complete(self, text, count, seed=41):
        if type(count) is not int or count < 0:
            raise ValueError("Completion length must be a nonnegative integer")
        data = bytearray(text.encode("utf-8"))
        if len(data)+count > 65536:
            raise ValueError("Native prefix plus completion exceeds 65536 bytes")
        pending = b""
        rng = np.random.default_rng(seed)
        for t in range(count):
            p = self.distribution(bytes(data)).astype(float)
            p *= utf8_allowed(pending, count-t)
            if p.sum() <= 0:
                raise RuntimeError("No admissible energy")
            b = int(rng.choice(256, p=p/p.sum()))
            data.append(b)
            pending = advance_utf8(pending, b)
        if pending:
            raise RuntimeError("Incomplete Unicode")
        return bytes(data).decode("utf-8")[len(text):]

def serve_stdio():
    """One JSON request per line. Explicit bytes rather than guessed token counts."""
    import sys
    with NativeRNK() as rnk:
        for line in sys.stdin:
            try:
                q = json.loads(line)
                if q["operation"] == "complete":
                    result = {"text": rnk.complete(q["prefix"],q["bytes"],q.get("seed",41))}
                elif q["operation"] == "distribution":
                    result = {"probabilities":rnk.distribution(q["prefix"].encode()).astype(float).tolist()}
                else:
                    raise ValueError("Unknown RNK operation")
                print(json.dumps({"result":result},ensure_ascii=False),flush=True)
            except (ValueError, KeyError, TypeError, RuntimeError) as ex:
                print(json.dumps({"error":str(ex)}),flush=True)

if __name__ == "__main__":
    serve_stdio()
