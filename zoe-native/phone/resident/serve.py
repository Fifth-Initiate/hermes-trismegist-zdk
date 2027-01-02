#!/usr/bin/env python3
"""Serve the local browser runtime with its required isolation headers."""
import argparse, http.server, ssl
p=argparse.ArgumentParser()
p.add_argument('--directory',default='.')
p.add_argument('--bind',default='127.0.0.1')
p.add_argument('--port',type=int,default=8443)
p.add_argument('--cert')
p.add_argument('--key')
a=p.parse_args()
if (a.cert is None)!=(a.key is None):p.error('Supply both certificate and private key')
if a.bind not in ('127.0.0.1','localhost','::1') and not a.cert:p.error('A trusted HTTPS certificate is required on LAN addresses')
class Handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self,*args,**kw):super().__init__(*args,directory=a.directory,**kw)
    def end_headers(self):
        self.send_header('Cross-Origin-Opener-Policy','same-origin')
        self.send_header('Cross-Origin-Embedder-Policy','require-corp')
        self.send_header('Cross-Origin-Resource-Policy','same-origin')
        self.send_header('X-Content-Type-Options','nosniff')
        super().end_headers()
server=http.server.ThreadingHTTPServer((a.bind,a.port),Handler)
if a.cert:
    context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(a.cert,a.key)
    server.socket=context.wrap_socket(server.socket,server_side=True)
server.serve_forever()
