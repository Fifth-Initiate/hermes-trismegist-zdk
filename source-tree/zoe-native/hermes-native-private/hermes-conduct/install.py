#!/usr/bin/env python3
"""Source-level Hermes conduct correction. Applies only to an explicit local checkout and profile."""
import argparse
import ast
import difflib
import hashlib
import json
import os
import re
import shutil
import tempfile
from pathlib import Path

BASE = Path(__file__).resolve().parent
UPSTREAM = BASE / "upstream/agent/model_guidance/follow_through.py"
TARGET = Path("agent/model_guidance/follow_through.py")
ASSEMBLY_TARGET = Path("agent/system_prompt.py")
ASSEMBLY_UPSTREAM = BASE / "upstream" / ASSEMBLY_TARGET
ADMISSION_TARGETS = (Path("agent/intent_ack_wording.py"), Path("agent/turn_final_response.py"))
NAMES = ("FOLLOW_THROUGH_GUIDANCE", "GPT_REPLY_GUIDANCE")
OLD_TEXT = {
    "FOLLOW_THROUGH_GUIDANCE": [
        ("Find the cause, fix it, test the fix, then explain what was wrong and what you changed.",
         "Find the cause, correct it, and establish the result before answering. Give the result itself; describe the process when it is needed to use the result or when the user asks."),
        ("Choose routine details yourself and state the choice.",
         "Choose routine details yourself. State a choice when it materially affects the result."),
    ],
    "GPT_REPLY_GUIDANCE": [],
}
NEW_GPT_REPLY = (
    "# Answers and action\n"
    "Answer each direct question with its answer. Read the entire utterance in context; use its exact referents and relations. "
    "Complete authorized work before presenting the completed result. Use tools when they advance the task. "
    "A correction changes the operation before the next answer. Keep self-correction, tool-call narration, promises, "
    "and routine progress out of the answer. For long work, preserve internal state and carry out the next action. "
    "When a person needs to supply essential information or approval, present the concrete decision. "
    "If the task cannot be completed, state the precise material blocker. Never fabricate an accomplishment. "
    "A concise answer stands by its own substantive content."
)

def literal_assignment(text, name):
    matches = [node for node in ast.parse(text).body
               if isinstance(node, ast.Assign)
               and any(isinstance(t, ast.Name) and t.id == name for t in node.targets)]
    if len(matches) != 1:
        raise ValueError(f"Expected one assignment to {name}, found {len(matches)}")
    return matches[0], ast.literal_eval(matches[0].value)

def canonical_values():
    text = UPSTREAM.read_text()
    old = {key: literal_assignment(text, key)[1] for key in NAMES}
    new = dict(old)
    for key, changes in OLD_TEXT.items():
        for before, after in changes:
            if new[key].count(before) != 1:
                raise RuntimeError("Original source sentence is absent or ambiguous")
            new[key] = new[key].replace(before, after)
    new["FOLLOW_THROUGH_GUIDANCE"] += "\n\n" + NEW_GPT_REPLY
    new["GPT_REPLY_GUIDANCE"] = NEW_GPT_REPLY
    return old, new

def repair_source(text):
    old, new = canonical_values()
    lines = text.splitlines(keepends=True)
    edits = []
    for name in NAMES:
        node, value = literal_assignment(text, name)
        if value == new[name]:
            continue
        if value != old[name]:
            raise ValueError(f"{name} differs from the retrieved upstream source; preserve it and reconcile that version before applying")
        start, end = node.lineno - 1, node.end_lineno
        # Replace only the literal assignment, preserving every other source line.
        if node.col_offset != 0:
            raise ValueError("Expected a top-level assignment")
        edits.append((start, end, f"{name} = {new[name]!r}\n"))
    for start, end, val in sorted(edits, reverse=True):
        lines[start:end] = [val]
    result = "".join(lines)
    ast.parse(result)
    assert all(literal_assignment(result,key)[1] == new[key] for key in NAMES)
    return result

def repair_assembly(text):
    """One attended conduct root rather than two independently loaded instructions."""
    tree = ast.parse(text)
    fn = next((n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name=="_guidance_parts"),None)
    if fn is None: raise ValueError("Hermes guidance assembly is missing")
    anchor = ast.parse("if follow_through is FOLLOW_THROUGH_GUIDANCE and _gets_gpt_reply_guidance(agent):\n    parts.append(GPT_REPLY_GUIDANCE)").body[0]
    matches = [n for n in ast.walk(fn) if isinstance(n,ast.If) and ast.dump(n)==ast.dump(anchor)]
    if not matches:
        if any(isinstance(n,ast.Name) and n.id=="GPT_REPLY_GUIDANCE" for n in ast.walk(fn)):
            raise ValueError("Unrecognized GPT-specific guidance branch")
        if "Zoë conduct root" in text: return text
        raise ValueError("Unrecognized Hermes guidance assembly; preserve source for reconciliation")
    if len(matches)!=1: raise ValueError("Ambiguous GPT-specific branch")
    node=matches[0];lines=text.splitlines(keepends=True)
    lines[node.lineno-1:node.end_lineno]=["        # Zoë conduct root: the attended guidance already includes the answer conduct.\n"]
    out="".join(lines);ast.parse(out)
    return out

def merge(a, b):
    for key, value in b.items():
        if isinstance(value, dict) and isinstance(a.get(key),dict):
            merge(a[key], value)
        else:
            a[key] = value
    return a

def profile_config(original, package_root, home=None):
    import yaml
    cfg = yaml.safe_load(original) if original.strip() else {}
    if cfg is None: cfg = {}
    if not isinstance(cfg,dict): raise ValueError("Profile configuration must be a mapping")
    patch = yaml.safe_load((BASE/"profile/display.yaml").read_text())
    # Preserve existing credentials, models, provider, approval and security policy.
    # Override presentation settings on every existing surface as well as defaults.
    platforms = cfg.get("display",{}).get("platforms",{})
    if isinstance(platforms,dict):
        for platform, val in platforms.items():
            if isinstance(val,dict):
                patch["display"]["platforms"].setdefault(platform,{})
                patch["display"]["platforms"][platform].update({
                    "streaming":False,"show_reasoning":False,"interim_assistant_messages":False,
                    "tool_progress":"off","show_commentary":False,
                })
    merge(cfg, patch)
    plugins = cfg.setdefault("plugins", {})
    enabled = plugins.setdefault("enabled", [])
    if not isinstance(enabled, list): raise ValueError("plugins.enabled must be a list")
    if "zoe-conduct" not in enabled: enabled.append("zoe-conduct")
    mcp = cfg.setdefault("mcp_servers",{})
    if not isinstance(mcp,dict): raise ValueError("mcp_servers must be a mapping")
    bowery=package_root/"bowery/mcp.mjs"
    if not bowery.is_file(): raise ValueError("The original local UPLF MCP source is missing")
    node=shutil.which("node") or "node"
    if home is None: home=package_root/"hermes-conduct"/"profile"
    old_entry={"command":"node","args":[str(bowery),"--read-only"]}
    if "bowery" not in mcp or mcp["bowery"]==old_entry:
        mcp["bowery"]={"command":node,"args":[str(bowery),"--db",str(home/"bowery-carrier.sqlite"),"--read-only"]}
    return yaml.safe_dump(cfg,sort_keys=False,allow_unicode=True)

def atomic_write(path, text):
    path.parent.mkdir(parents=True,exist_ok=True)
    if path.is_symlink(): raise ValueError(f"Refusing an unexpected symlink: {path}")
    if path.exists() and path.read_text()==text: return False
    if path.exists():
        backup=path.with_name(path.name+".before-zoe-conduct")
        if not backup.exists(): shutil.copy2(path,backup)
    fd,temp=tempfile.mkstemp(prefix=".zoe-",dir=path.parent)
    try:
        with os.fdopen(fd,"w",encoding="utf-8",newline="") as f:
            f.write(text);f.flush();os.fsync(f.fileno())
        if path.exists():os.chmod(temp,path.stat().st_mode & 0o777)
        else:os.chmod(temp,0o600)
        os.replace(temp,path)
    finally:
        if os.path.exists(temp):os.unlink(temp)
    return True

def admission_source_changes(checkout):
    changes = []
    for target in ADMISSION_TARGETS:
        path = checkout / target
        original = (BASE / "upstream" / target).read_text()
        replacement = (BASE / "source" / target).read_text()
        current = path.read_text()
        if current not in (original, replacement):
            raise ValueError(f"{target} does not match either retained source version")
        ast.parse(replacement)
        changes.append((path, current, replacement))
    return changes

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--checkout",type=Path,required=True)
    ap.add_argument("--home",type=Path,required=True)
    ap.add_argument("--apply",action="store_true",help="Persist the explicit source and profile changes; default is read-only")
    ap.add_argument("--replace-soul",action="store_true",help="Replace an existing custom SOUL.md; preserve backup")
    a=ap.parse_args()
    checkout=a.checkout.resolve();home=a.home.resolve()
    source=checkout/TARGET
    if not source.is_file() or not (checkout/"run_agent.py").is_file():
        ap.error("Select an installed Hermes Agent source checkout (run_agent.py and agent/model_guidance/follow_through.py)")
    current=source.read_text()
    updated=repair_source(current)
    assembly=checkout/ASSEMBLY_TARGET
    if not assembly.is_file(): ap.error("Hermes prompt assembly is missing")
    assembly_before=assembly.read_text()
    assembly_after=repair_assembly(assembly_before)
    admission_changes=admission_source_changes(checkout)
    soul=home/"SOUL.md";config=home/"config.yaml"
    new_soul=(BASE/"profile/SOUL.md").read_text()
    if soul.exists() and soul.read_text()!=new_soul and not a.replace_soul:
        ap.error("An existing SOUL.md is preserved. Explicit --replace-soul authorizes a backed-up replacement.")
    new_config=profile_config(config.read_text() if config.exists() else "",BASE.parent,home)
    receipt={"source":str(source),"source_changed":current!=updated,
             "source_before_sha256":hashlib.sha256(current.encode()).hexdigest(),
             "source_after_sha256":hashlib.sha256(updated.encode()).hexdigest(),
             "assembly_changed":assembly_before!=assembly_after,
             "assembly_before_sha256":hashlib.sha256(assembly_before.encode()).hexdigest(),
             "assembly_after_sha256":hashlib.sha256(assembly_after.encode()).hexdigest(),
             "profile":str(home),"apply":a.apply}
    receipt["admission_sources"] = [
        {"path":str(path), "changed":current!=replacement,
         "before_sha256":hashlib.sha256(current.encode()).hexdigest(),
         "after_sha256":hashlib.sha256(replacement.encode()).hexdigest()}
        for path,current,replacement in admission_changes]
    if a.apply:
        for path,value in ((source,updated),(assembly,assembly_after),(soul,new_soul),(config,new_config),
                           *((path,replacement) for path,_,replacement in admission_changes)):
            atomic_write(path,value)
        plugin_source = BASE / "profile/plugins/zoe-conduct"
        plugin_home = home / "plugins/zoe-conduct"
        for filename in ("__init__.py", "plugin.yaml"):
            atomic_write(plugin_home / filename, (plugin_source / filename).read_text())
        receipt["saved"]=True
    print(json.dumps(receipt,ensure_ascii=False,indent=2))

if __name__=="__main__": main()
