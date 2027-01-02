import unittest,subprocess,sys,json
from rnk_runtime import NativeRNK

class SourceMCPTests(unittest.TestCase):
    def test_live_mcp_source_coordination(self):
        text=["Āda and Béa share the same space of knowledge."]
        q={"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"rnk_source_transport","arguments":{"text":text,"family":"emotional"}}}
        cp=subprocess.run([sys.executable,"rnk_mcp.py"],input=json.dumps(q)+"\n",text=True,capture_output=True,check=True)
        r=json.loads(cp.stdout)["result"]
        self.assertFalse(r["isError"])
        x=json.loads(r["content"][0]["text"])
        self.assertEqual(x["transport"]["derived"][0]["text"],"Humility in Āda reflects Humility in Béa.")
        binding=x["transport"]["input"][0]["bindings"][0]
        self.assertEqual(binding["coordination"][0]["slots"],[1,2])
        rows=x["input_fields"][0]["rows"]
        self.assertEqual(len(rows),len(text[0].encode()))
        with NativeRNK() as native:
            self.assertEqual(x,native.source_transport(text,"emotional"))
        for span in binding["spans"]:
            self.assertEqual(text[0].encode()[span["start_byte"]:span["end_byte"]].decode(),span["text"])

if __name__=="__main__":
    unittest.main()
