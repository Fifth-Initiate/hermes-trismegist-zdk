import json,os,sys,tempfile
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import MagicMock,patch
sys.path.insert(0,str(Path.cwd()))
def response(text):
    msg=SimpleNamespace(content=text,tool_calls=None,reasoning=None,reasoning_content=None,reasoning_details=None,refusal=None,annotations=None)
    return SimpleNamespace(choices=[SimpleNamespace(message=msg,finish_reason='stop')],model='hermes3-local',usage=None)
with tempfile.TemporaryDirectory(prefix='zoe-admission-') as home:
    os.environ['HERMES_HOME']=home
    Path(home,'config.yaml').write_text('agent:\n  intent_ack_continuation: true\n  stall_guards: true\ndisplay:\n  streaming: false\n  interim_assistant_messages: false\n  show_commentary: false\nstreaming:\n  enabled: false\nfallback_providers: []\n')
    from run_agent import AIAgent
    with patch('tools.schemas.get_tool_definitions',return_value=[]),patch('tools.schemas.check_toolset_requirements',return_value={}),patch('agent.process_bootstrap.OpenAI'),patch('hermes_cli.plugins.discover_plugins',return_value=None):
        agent=AIAgent(model='hermes3-local',api_key='test-key-1234567890',base_url='https://openrouter.ai/api/v1',quiet_mode=True,skip_memory=True,skip_context_files=True)
    agent.client=MagicMock()
    agent._cached_system_prompt='Return the answer.'
    agent._use_prompt_caching=False
    agent.compression_enabled=False
    agent.save_trajectories=False
    agent.tool_delay=0
    assert agent._intent_ack_continuation is True
    def execute(stages,question):
        agent.client.chat.completions.create.reset_mock()
        agent.client.chat.completions.create.side_effect=[response(s) for s in stages]
        with patch.object(agent,'_persist_session'),patch.object(agent,'_save_trajectory'),patch.object(agent,'_cleanup_task_resources'),patch.object(agent,'_emit_interim_assistant_message') as interim:
            result=agent.run_conversation(question,conversation_history=None)
            calls=agent.client.chat.completions.create.call_count
            print(json.dumps({'question':question,'calls':calls,'final':result.get('final_response'),'completed':result.get('completed'),'failure':result.get('failure_reason'),'hidden':[(m.get('content'),m.get('display_kind')) for m in result.get('messages',[]) if m.get('display_kind')=='hidden'],'interim_calls':interim.call_count},ensure_ascii=False),flush=True)
            assert interim.call_count==0
            return result,calls
    r,n=execute(["I'll give you the result, not another preamble.","42"],'What is six times seven?')
    assert n==2 and r['final_response']=='42' and r.get('completed')
    assert any(m.get('display_kind')=='hidden' and m.get('content')=="I'll give you the result, not another preamble." for m in r['messages'])
    r,n=execute(["I'll answer directly.","I'll answer directly.","I'll answer directly."],'What is one thousand divided by ten?')
    assert n==3 and not r.get('completed') and r.get('failure_reason')=='invalid_response'
    assert 'announcement' in r['final_response']
    r,n=execute(["Which file should I open?"],'Open that file.')
    assert n==1 and r['final_response']=="Which file should I open?"
    r,n=execute(["Yes."],'Is 2+2=4?')
    assert n==1 and r['final_response']=='Yes.'
    print('Actual Hermes conversation loop with scripted provider boundary: completed response, bounded failure, user decision, direct answer preserved.')
