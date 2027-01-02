"""Maintain the exact original ordered MCP registry across extensions."""
import json
from pathlib import Path

MASTER = json.loads(Path(__file__).with_name("registry-master.json").read_text())

def enforce_registry(tools, *, extension=False):
    if tools[:len(MASTER)] != MASTER:
        raise RuntimeError("Existing registry addresses or schemas changed")
    names = [tool["name"] for tool in tools]
    if len(names) != len(set(names)):
        raise RuntimeError("Duplicate operation address")
    if not extension and len(tools) != len(MASTER):
        raise RuntimeError("New operations require the extension profile")
    return tools
