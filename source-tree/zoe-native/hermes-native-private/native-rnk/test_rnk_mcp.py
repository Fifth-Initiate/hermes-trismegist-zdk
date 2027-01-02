import unittest,subprocess,sys,json
from rnk_runtime import NativeRNK

class MCPTests(unittest.TestCase):
    def test_protocol_and_real_native_execution(self):
        m=lambda i,method,params=None: {"jsonrpc":"2.0","id":i,"method":method,"params":params or {}}
        p="A retained prefix contains π."
        arguments={"prefix":p,"bytes":16,"seed":41}
        requests=[m(1,"initialize",{"protocolVersion":"2024-11-05"}),
                  {"jsonrpc":"2.0","method":"notifications/initialized"},
                  m(2,"tools/list"),
                  m(3,"tools/call",{"name":"rnk_complete","arguments":arguments}),
                  m(4,"tools/call",{"name":"rnk_distribution","arguments":{"prefix":p}}),
                  m(5,"tools/call",{"name":"rnk_complete","arguments":{"prefix":"a"*65535,"bytes":2}}),
                  m(6,"tools/call",{"name":"rnk_partition","arguments":{"prefix":p}}),
                  m(7,"tools/call",{"name":"rnk_complete_partitioned","arguments":arguments})]
        cp=subprocess.run([sys.executable,"rnk_mcp.py"],input="".join(json.dumps(x)+"\n" for x in requests),text=True,capture_output=True,check=True)
        replies={x["id"]:x["result"] for x in map(json.loads,cp.stdout.splitlines())}
        self.assertEqual(set(replies),{1,2,3,4,5,6,7})
        self.assertEqual(replies[1]["serverInfo"]["name"],"native-rnk-v3")
        self.assertEqual({t["name"] for t in replies[2]["tools"]},{"rnk_complete","rnk_distribution","rnk_partition","rnk_complete_partitioned","rnk_source_transport"})
        self.assertTrue(replies[5]["isError"])
        actual=lambda i:json.loads(replies[i]["content"][0]["text"])
        with NativeRNK() as native:
            self.assertEqual(actual(3)["continuation"],native.complete(p,16,41))
            self.assertEqual(actual(4)["probabilities"],native.distribution(p.encode()).astype(float).tolist())
            self.assertAlmostEqual(sum(actual(4)["probabilities"]),1,places=6)
            exact=native.partition(p.encode())
            self.assertEqual(actual(6)["probabilities"],exact[:-1].tolist())
            self.assertEqual(actual(6)["residual"],exact[-1])
            self.assertEqual(actual(7),native.complete_partitioned(p,16,41))

if __name__=="__main__":
    unittest.main()
