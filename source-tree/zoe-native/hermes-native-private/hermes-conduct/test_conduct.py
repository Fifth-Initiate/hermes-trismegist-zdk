import ast
import hashlib
import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
import yaml
import install

class ConductTests(unittest.TestCase):
    def test_correct_original_source_and_preserve_other_definitions(self):
        source = install.UPSTREAM.read_text()
        patched = install.repair_source(source)
        self.assertNotEqual(source, patched)
        self.assertEqual(install.repair_source(patched), patched)
        before={n.targets[0].id:ast.dump(n.value)
                for n in ast.parse(source).body if isinstance(n,ast.Assign)
                and len(n.targets)==1 and isinstance(n.targets[0],ast.Name)}
        after={n.targets[0].id:ast.dump(n.value)
               for n in ast.parse(patched).body if isinstance(n,ast.Assign)
               and len(n.targets)==1 and isinstance(n.targets[0],ast.Name)}
        self.assertEqual(set(before),set(after))
        self.assertEqual({k for k in before if before[k]!=after[k]},set(install.NAMES))
        d={};exec(compile(patched,"follow_through.py","exec"),d)
        self.assertIn("approval",d["GPT_REPLY_GUIDANCE"])
        self.assertNotIn("first say",d["GPT_REPLY_GUIDANCE"])
        self.assertIn("Never fabricate",d["GPT_REPLY_GUIDANCE"])
        self.assertIn("Act in the same turn",d["FOLLOW_THROUGH_GUIDANCE"])
        self.assertIn("approval for something destructive",d["FOLLOW_THROUGH_GUIDANCE"])

    def test_upstream_actual_dispatch_loads_corrected_guidance(self):
        # Execute the exact upstream model-selection function and guidance dispatcher
        # in isolation from provider/auth/setup dependencies.
        orig=install.UPSTREAM.read_text()
        guidance={};exec(compile(install.repair_source(orig),"follow_through.py","exec"),guidance)
        src=install.repair_assembly(install.ASSEMBLY_UPSTREAM.read_text())
        tree=ast.parse(src)
        names={"_gets_gpt_reply_guidance","_guidance_parts"}
        chosen=[n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name in names]
        self.assertEqual(len(chosen),2)
        import types
        # Upstream one-shot predicate is a source dependency, not an AI or simulated response.
        module=types.ModuleType("agent.oneshot_footprint")
        module.agent_is_oneshot=lambda a:False
        previous=sys.modules.get("agent.oneshot_footprint")
        sys.modules["agent.oneshot_footprint"]=module
        try:
            ns=dict(guidance,Any=object,_NO_PROGRESS_NOTES_PLATFORMS=frozenset({"api_server","curator","batch","homeassistant","raft","a2a"}),
                    TASK_COMPLETION_GUIDANCE="completion",PARALLEL_TOOL_CALL_GUIDANCE="parallel",STEER_CHANNEL_NOTE="steer",
                    _tool_guidance_block=lambda a:"tools",
                    _follow_through_block=lambda a:guidance["FOLLOW_THROUGH_GUIDANCE"])
            exec(compile(ast.Module(body=chosen,type_ignores=[]),"system_prompt.py","exec"),ns)
            for m in ["gpt-any","codex-any"]:
                a=types.SimpleNamespace(model=m,platform="discord",valid_tool_names=["uplf_transport"])
                parts=ns["_guidance_parts"](a)
                self.assertIn(guidance["FOLLOW_THROUGH_GUIDANCE"],parts)
                self.assertNotIn(guidance["GPT_REPLY_GUIDANCE"],parts)
                self.assertEqual(" ".join(parts).count("# Answers and action"),1)
                self.assertNotIn("first say"," ".join(parts))
            a=types.SimpleNamespace(model="claude",platform="discord",valid_tool_names=["uplf_transport"])
            self.assertIn(guidance["FOLLOW_THROUGH_GUIDANCE"],ns["_guidance_parts"](a))
            self.assertNotIn(guidance["GPT_REPLY_GUIDANCE"],ns["_guidance_parts"](a))
            self.assertEqual(install.repair_assembly(src),src)
        finally:
            if previous is None:sys.modules.pop("agent.oneshot_footprint",None)
            else:sys.modules["agent.oneshot_footprint"]=previous

    def test_decline_changed_upstream(self):
        value=install.UPSTREAM.read_text().replace("Answer the question first","Answer slowly")
        with self.assertRaises(ValueError):install.repair_source(value)

    def test_config_preserves_other_values_and_safety(self):
        original={"model":{"provider":"local","default":"local-model"},
                  "approval":{"mode":"ask"},
                  "display":{"platforms":{"matrix":{"streaming":True,"tool_progress":"all"}}},
                  "mcp_servers":{"existing":{"command":"my-tool","args":[]}}}
        result=yaml.safe_load(install.profile_config(yaml.safe_dump(original),install.BASE.parent))
        self.assertEqual(result["model"],original["model"])
        self.assertEqual(result["approval"],original["approval"])
        self.assertFalse(result["display"]["interim_assistant_messages"])
        self.assertFalse(result["display"]["suppress_warning_notifications"])
        self.assertFalse(result["display"]["platforms"]["matrix"]["streaming"])
        self.assertEqual(result["mcp_servers"]["bowery"]["args"][-1],"--read-only")
        self.assertEqual(result["mcp_servers"]["existing"],original["mcp_servers"]["existing"])
        self.assertTrue(result["agent"]["task_completion_guidance"])
        self.assertTrue(result["agent"]["intent_ack_continuation"])

    def test_installer_persistence_and_no_duplicate_replacement(self):
        with tempfile.TemporaryDirectory(dir="/tmp") as tmp:
            work=Path(tmp)
            src=work/"checkout"/install.TARGET
            src.parent.mkdir(parents=True)
            src.write_text(install.UPSTREAM.read_text())
            assembly=work/"checkout"/install.ASSEMBLY_TARGET
            assembly.write_text(install.ASSEMBLY_UPSTREAM.read_text())
            for target in install.ADMISSION_TARGETS:
                destination=work/"checkout"/target
                destination.parent.mkdir(parents=True,exist_ok=True)
                destination.write_text((install.BASE/"upstream"/target).read_text())
            (work/"checkout/run_agent.py").write_text("# checkout fixture")
            home=work/"home"
            command=[sys.executable,str(install.BASE/"install.py"),"--checkout",str(work/"checkout"),"--home",str(home),"--apply"]
            a=json.loads(subprocess.check_output(command,text=True))
            b=json.loads(subprocess.check_output(command,text=True))
            self.assertTrue(a["saved"]);self.assertTrue(a["source_changed"])
            self.assertFalse(b["source_changed"])
            self.assertTrue(all(item["changed"] for item in a["admission_sources"]))
            self.assertTrue(all(not item["changed"] for item in b["admission_sources"]))
            for target in install.ADMISSION_TARGETS:
                self.assertEqual((work/"checkout"/target).read_text(),(install.BASE/"source"/target).read_text())
            self.assertTrue(a["assembly_changed"]);self.assertFalse(b["assembly_changed"])
            self.assertEqual(src.read_text(),install.repair_source(install.UPSTREAM.read_text()))
            self.assertEqual(src.with_name(src.name+".before-zoe-conduct").read_text(),install.UPSTREAM.read_text())
            self.assertEqual((home/"SOUL.md").read_text(),(install.BASE/"profile/SOUL.md").read_text())

    def test_original_uplf_native_mcp(self):
        original="Read what you were told. Use your own wording."
        proc=subprocess.run(["node",str(install.BASE.parent/"bowery/mcp.mjs"),"--read-only","--db",":memory:"],
          input=json.dumps({"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"uplf_transport","arguments":{"text":original}}})+"\n",
          capture_output=True,text=True,timeout=20,check=True)
        r=json.loads(proc.stdout)["result"]
        self.assertNotIn("isError",r)
        data=json.loads(r["content"][0]["text"])
        self.assertEqual(data["text"],original)

if __name__=="__main__": unittest.main()
