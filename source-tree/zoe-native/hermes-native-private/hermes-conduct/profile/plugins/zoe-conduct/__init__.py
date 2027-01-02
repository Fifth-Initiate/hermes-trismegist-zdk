"""Owner opt-in presentation contract. No model, policy, or tool access changes."""
from agent.intent_ack_wording import delivery_promise_only
import re

# Match only complete, initial speech-act announcements, not broad negative
# statements, questions, refusals, approvals, or qualifications of an answer.
_BOUNDARY = re.compile(r"(?<=[.!…])\s+|:\s+")
def completed_reply(response_text, **_):
    if not isinstance(response_text,str) or not response_text.strip():
        return None
    text=response_text
    while True:
        b=_BOUNDARY.search(text)
        if b is None:
            break
        head=text[:b.start()].rstrip(":").strip()
        rest=text[b.end():]
        if not rest.strip() or not delivery_promise_only(head):
            break
        text=rest
    return text if text!=response_text else None

def register(ctx):
    ctx.register_hook("transform_llm_output", completed_reply, hold_stream=True)
