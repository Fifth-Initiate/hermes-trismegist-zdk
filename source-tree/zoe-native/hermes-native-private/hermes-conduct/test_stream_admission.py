"""Local Hermes entry-point integration regression for observed mixed preambles."""
from pathlib import Path
import os,shutil,sys,tempfile
ROOT=Path(__file__).resolve().parent
sys.path.insert(0,str(Path.cwd()))
from tests.fakes.fake_llm_provider import FakeLLMServer, Text, write_hermes_home
from ruamel.yaml import YAML; yaml=YAML(typ="safe")

with tempfile.TemporaryDirectory(prefix='zoe-stream-admission-') as temp:
    home=Path(temp);os.environ['HERMES_HOME']=str(home)
    from hermes_cli import plugins
    from run_agent import AIAgent
    src=ROOT/'profile/plugins/zoe-conduct'
    shutil.copytree(src,home/'plugins/zoe-conduct')
    cases=[
        ("I'll answer directly. 42","42"),
        ("I'll answer directly: 42","42"),
        ("I'll give you the result, not another preamble. 42","42"),
        ("Can I contact Nous on your behalf?","Can I contact Nous on your behalf?"),
        ("I will not send a message without approval.","I will not send a message without approval."),
    ]
    for raw,expected in cases:
        with FakeLLMServer([Text(raw,chunk_chars=2)]) as srv:
            write_hermes_home(home,srv.base_url)
            config=home/"config.yaml";cfg=yaml.load(config.read_text());cfg.setdefault("plugins",{})["enabled"]=["zoe-conduct"];cfg.setdefault("agent",{}).update(intent_ack_continuation=True,stall_guards=True);cfg.setdefault("tools",{})["tool_search"]={"enabled":"off"};yaml.dump(cfg,config)
            plugins._reset_plugin_managers_for_tests()
            try:
                agent=AIAgent(base_url=srv.base_url,api_key="sk-fake-e2e",provider="custom",model="fake-model",quiet_mode=True,skip_context_files=True,skip_memory=True,enabled_toolsets=["todo"])
                shown=[]
                agent.stream_delta_callback=shown.append
                agent.interim_assistant_callback=lambda text,**_:shown.append(text)
                result=agent.run_conversation("What is six times seven?")
                print(repr(raw),repr(result.get('final_response')),repr(shown), flush=True)
                assert result['final_response']==expected
                assert not any(shown),shown
                assert agent._hold_stream
            finally:
                plugins._reset_plugin_managers_for_tests()
