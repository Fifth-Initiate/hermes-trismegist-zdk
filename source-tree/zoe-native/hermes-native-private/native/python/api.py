"""Local, free-use HTTP interface to the existing UPLF transport and Eigenomy operators."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import argparse
from transport import sentence, encode
from eigenomy import emit, refine, recover_jet, half_turn_jet, transport_source_emission

class Handler(BaseHTTPRequestHandler):
    def reply(self, status, value):
        data=json.dumps(value,default=encode,allow_nan=False).encode()
        self.send_response(status); self.send_header('Content-Type','application/json'); self.send_header('Content-Length',str(len(data))); self.end_headers(); self.wfile.write(data)
    def do_GET(self):
        if self.path=='/v1/eigenomy/source':
            self.reply(200,transport_source_emission())
        else:
            self.reply(404,{'error':'Unknown route'})
    def do_POST(self):
        try:
            n=int(self.headers.get('Content-Length','0'))
            if n<1 or n>65536: raise ValueError('Input size must be 1–65536 bytes')
            d=json.loads(self.rfile.read(n))
            if not isinstance(d,dict): raise ValueError('JSON object required')
            if self.path=='/v1/transport':
                if not isinstance(d['text'],str) or len(d['text'])>8192: raise ValueError('Text limit 8192 characters')
                p=d.get('p',2)
                if type(p) is not int or not 1<=p<=128: raise ValueError('p must be an integer 1–128')
                result=sentence(d['text'],z=d.get('z',.5),p=p,table=d.get('table','core'),profile=d.get('profile','trig-reciprocal'))
            elif self.path=='/v1/eigenomy/emit': result=emit(d['amount'])
            elif self.path=='/v1/eigenomy/refine':
                c=d['vector']; w=d.get('weights',['1/2','1/2'])
                if not isinstance(c,list) or not isinstance(w,list) or len(c)>128 or len(w)>128 or len(c)*len(w)>8192: raise ValueError('Refinement size limit')
                result={'refined':[str(x) for x in refine(c,w)]}
            elif self.path=='/v1/eigenomy/jet':
                c=d['vector']
                if not isinstance(c,list) or len(c)>128: raise ValueError('Vector size limit 128')
                result={'jet':[str(x) for x in half_turn_jet(c)]}
            elif self.path=='/v1/eigenomy/recover':
                j=d['jet']
                if not isinstance(j,list) or len(j)>256: raise ValueError('Jet size limit 256')
                result={'vector':[str(x) for x in recover_jet(j)]}
            else: self.reply(404,{'error':'Unknown route'}); return
            self.reply(200,result)
        except (ValueError,KeyError,TypeError,ArithmeticError) as e:
            self.reply(400,{'error':str(e)})

if __name__=='__main__':
    a=argparse.ArgumentParser(description=__doc__); a.add_argument('--port',type=int,default=8787); args=a.parse_args()
    ThreadingHTTPServer(('127.0.0.1',args.port),Handler).serve_forever()
