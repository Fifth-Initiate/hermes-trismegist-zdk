import numpy as np

ERROR_BOUND = 1e-6

class SystemMemory:
    def __init__(self, transport_fn):
        """
        transport_fn: a function that maps a state-vector x -> T(x),
                      and if it has a .jacobian(x) method, we use that
                      to compute det(J) for cache_validation.
        """
        self.transport = transport_fn
        self._states = []  # list of np.ndarray

    @property
    def states(self):
        return list(self._states)

    def _redundancy_check(self):
        """Purge any state s where ‖T(s) – s‖₂ ≥ ERROR_BOUND."""
        valid = []
        for s in self._states:
            diff = self.transport(s) - s
            if np.linalg.norm(diff) < ERROR_BOUND:
                valid.append(s)
            else:
                print(f"[redundancy_check] Purging invalid state (||T(s)-s||={np.linalg.norm(diff):.3e})")
        self._states = valid

    def _cache_validation(self, previous_state):
        """
        Check the newest state s_n:
          • If transport_fn provides a Jacobian J at s_n, require |det J – 1| < ERROR_BOUND
          • Otherwise, skip determinant check.
          • If it fails, roll back to previous_state.
        """
        if not self._states:
            return

        s_n = self._states[-1]
        det_ok = True

        # If the transport function exposes a .jacobian(x) method:
        if hasattr(self.transport, "jacobian"):
            J = self.transport.jacobian(s_n)
            detJ = np.linalg.det(J)
            if abs(detJ - 1) >= ERROR_BOUND:
                det_ok = False
                print(f"[cache_validation] det(J)={detJ:.6f} deviates from 1 by {abs(detJ-1):.3e}, rolling back")

        if not det_ok:
            # Roll back
            self._states.pop()
            if previous_state is not None:
                self._states.append(previous_state)

    def add_state(self, state_vector):
        """
        Add a new state (NumPy array), then run redundancy and cache checks.
        """
        s = np.array(state_vector, dtype=float)
        prev = self._states[-1] if self._states else None

        # 1) Append
        self._states.append(s)

        # 2) Redundancy purge
        self._redundancy_check()

        # 3) Cache validation on the (potentially modified) new tail
        self._cache_validation(prev)

    def purge_all(self):
        """Completely clears memory."""
        self._states.clear()

    def __repr__(self):
        return f"<SystemMemory states={len(self._states)}>"

# Example usage
if __name__ == "__main__":
    # A dummy transport: shifts every vector by +1, but has Jacobian=I
    class DummyT:
        def __call__(self, x): return x + 1e-7  # tiny shift
        def jacobian(self, x): return np.eye(len(x))

    mem = SystemMemory(DummyT())
    for vec in [[0,0,0], [0.5,0.5,0.5], [1,1,1]]:
        mem.add_state(vec)
        print("States now:", mem.states)