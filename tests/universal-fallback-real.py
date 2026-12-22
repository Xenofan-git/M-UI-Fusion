import os,subprocess,tempfile,socket,threading,socketserver,http.server,select,struct,time,json,urllib.request
from pathlib import Path
from contextlib import ExitStack
core=os.environ.get('MUI_LAB_CORE')
if not core: raise SystemExit('Set MUI_LAB_CORE to a local Mihomo test binary (all fixtures are loopback-only).')
class HTTP(http.server.BaseHTTPRequestHandler):
 def do_GET(self):
  if self.path=='/check':
   self.send_response(204);self.end_headers();return
  data=b'local-fallback-fixture';self.send_response(200);self.send_header('Content-Length',str(len(data)));self.end_headers();self.wfile.write(data)
 def log_message(self,*a):pass
class Srv(socketserver.ThreadingTCPServer):
 allow_reuse_address=True; daemon_threads=True
class Socks(socketserver.BaseRequestHandler):
 def handle(self):
  s=self.request;s.settimeout(3)
  def rx(n):
   out=b''
   while len(out)<n:
    chunk=s.recv(n-len(out))
    if not chunk:raise EOFError()
    out+=chunk
   return out
  try:
   if not self.server.up:return
   p=rx(2);assert p[0]==5;rx(p[1]);s.sendall(b'\x05\x00')
   ver,cmd,rsv,atyp=rx(4);assert ver==5 and cmd==1
   host=socket.inet_ntoa(rx(4)) if atyp==1 else rx(rx(1)[0]).decode() if atyp==3 else None
   port=struct.unpack('!H',rx(2))[0]
   assert host=='127.0.0.1' and port==target
   with socket.create_connection((host,port),timeout=2) as t:
    s.sendall(b'\x05\x00\x00\x01\x00\x00\x00\x00\x00\x00')
    while True:
     act,_,_=select.select([s,t],[],[],3)
     if not act:break
     for a in act:
      data=a.recv(32768)
      if not data:return
      (t if a is s else s).sendall(data)
  except (OSError,ValueError,AssertionError,EOFError):return
def free():
 with socket.socket() as s:s.bind(('127.0.0.1',0));return s.getsockname()[1]
def serve(s):threading.Thread(target=s.serve_forever,daemon=True).start();return s
def waitport(port):
 end=time.monotonic()+15
 while time.monotonic()<end:
  try:
   with socket.create_connection(('127.0.0.1',port),timeout=.5):return
  except OSError:time.sleep(.1)
 raise AssertionError('port not ready '+str(port))
with ExitStack() as stack:
 http=serve(http.server.ThreadingHTTPServer(('127.0.0.1',0),HTTP));stack.callback(http.shutdown);target=http.server_address[1]
 a,b,c=(serve(Srv(('127.0.0.1',0),Socks)) for _ in range(3))
 for s in (a,b,c):s.up=True;stack.callback(s.shutdown)
 mixed,api,vport=free(),free(),free()
 path=Path(stack.enter_context(tempfile.TemporaryDirectory(prefix='mui-fallback-lab-')))
 uid='11111111-2222-4333-8444-555555555555'
 subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN=localhost','-addext','subjectAltName=DNS:localhost','-keyout',str(path/'lab.key'),'-out',str(path/'lab.crt')],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
 fp=subprocess.check_output(['openssl','x509','-in',str(path/'lab.crt'),'-noout','-fingerprint','-sha256'],text=True).split('=')[1].strip()
 vcfg={'mode':'rule','log-level':'error','ipv6':False,'listeners':[{'name':'lab-vless','type':'vless','listen':'127.0.0.1','port':vport,'users':[{'username':'lab','uuid':uid}],'certificate':(path/'lab.crt').read_text(),'private-key':(path/'lab.key').read_text()}],'rules':[f'AND,((IP-CIDR,127.0.0.1/32),(DST-PORT,{target})),DIRECT','MATCH,REJECT']}
 (path/'vless.json').write_text(json.dumps(vcfg));v=subprocess.Popen([core,'-d',str(path/'vl'),'-f',str(path/'vless.json')],stdout=subprocess.DEVNULL,stderr=subprocess.STDOUT)
 stack.callback(lambda:v.poll() is None and v.terminate());waitport(vport)
 proxy=lambda name,s:{'name':name,'type':'socks5','server':'127.0.0.1','port':s.server_address[1]}
 check=f'http://127.0.0.1:{target}/check'
 cfg={'listeners':[{'name':'gateway-socks','type':'socks','listen':'127.0.0.1','port':mixed,'proxy':'Internet','users':[{'username':'lab','password':'fixture-only'}]}],'bind-address':'127.0.0.1','allow-lan':False,'external-controller':f'127.0.0.1:{api}','mode':'rule','log-level':'error','ipv6':False,'proxies':[proxy('SubA',a),proxy('SubB',b),proxy('SOCKS',c),{'name':'VLESS','type':'vless','server':'127.0.0.1','port':vport,'uuid':uid,'tls':True,'servername':'localhost','fingerprint':fp,'network':'tcp'}],'proxy-groups':[{'name':'Subscription','type':'url-test','proxies':['SubA','SubB'],'url':check,'interval':1,'lazy':False,'timeout':1000},{'name':'Automatic','type':'fallback','proxies':['Subscription','SOCKS','VLESS'],'url':check,'interval':1,'lazy':False,'timeout':1000},{'name':'Internet','type':'select','proxies':['Automatic','SOCKS','VLESS','Subscription'],'default-selected':'Automatic'}],'rules':['MATCH,REJECT']}
 # JSON is a valid YAML document.
 (path/'config.yaml').write_text(json.dumps(cfg))
 log=open(path/'mihomo.log','w+');stack.callback(log.close)
 m=subprocess.Popen([core,'-d',str(path),'-f',str(path/'config.yaml')],stdout=log,stderr=log);stack.callback(lambda:m.poll() is None and m.terminate());waitport(api)
 opener=urllib.request.build_opener(urllib.request.ProxyHandler({}))
 def get(n):return json.load(opener.open(f'http://127.0.0.1:{api}/proxies/{n}',timeout=2))
 def http_req():
  p=subprocess.run(['curl','-fsS','--noproxy','','--max-time','4','--proxy',f'socks5h://127.0.0.1:{mixed}','--proxy-user','lab:fixture-only',f'http://127.0.0.1:{target}/payload'],capture_output=True,timeout=5)
  return p.returncode==0 and p.stdout==b'local-fallback-fixture'
 def wait_group(name, seconds=20):
  start=time.monotonic()
  while time.monotonic()-start<seconds:
   if get('Automatic').get('now')==name and http_req():
    print(f'PASS active={name} payload received; elapsed={time.monotonic()-start:.2f}s',flush=True);return
   time.sleep(.4)
  raise AssertionError(f'not switched to {name}: {get("Automatic")}; VLESS {get("VLESS")}')
 assert get('Internet')['now']=='Automatic'
 wait_group('Subscription');a.up=b.up=False
 wait_group('SOCKS');c.up=False
 wait_group('VLESS');a.up=True
 wait_group('Subscription')
 # Explicit selector manual switch without touching subscription or fallback.
 req=urllib.request.Request(f'http://127.0.0.1:{api}/proxies/Internet',data=b'{"name":"VLESS"}',method='PUT',headers={'Content-Type':'application/json'})
 with opener.open(req,timeout=2) as res:assert res.status==204
 assert get('Internet')['now']=='VLESS' and http_req()
 print('PASS manual selection of VLESS through the same authenticated SOCKS5 port',flush=True)
 a.up=b.up=c.up=False;v.terminate();v.wait(timeout=5)
 req=urllib.request.Request(f'http://127.0.0.1:{api}/proxies/Internet',data=b'{"name":"Automatic"}',method='PUT',headers={'Content-Type':'application/json'})
 with opener.open(req,timeout=2) as res:assert res.status==204
 assert not http_req(), 'all unavailable must not leak directly'
 print('PASS all proxies down: no direct fallback',flush=True)
