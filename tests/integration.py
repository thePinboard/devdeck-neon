"""Run in a disposable Linux desktop only. Requires xdotool, xev, pactl and a test sink."""
import pathlib,subprocess,sys,os,json,tempfile,ssl,time,hashlib,base64,urllib.request,urllib.error
from websockets.sync.client import connect
from websockets.exceptions import ConnectionClosed
P=pathlib.Path
project=P(__file__).resolve().parents[1]
binary=P(os.environ.get('DEVDECK_TEST_BINARY',project/'dist/devdeck'))
network_only='--network-only' in sys.argv
scratch=P(tempfile.mkdtemp(prefix='deck-qa-'))
def agent():
 env=dict(os.environ,XDG_CONFIG_HOME=str(scratch))
 p=subprocess.Popen([str(binary),'--background'],env=env)
 time.sleep(.65);assert p.poll() is None
 return p
def api(op,**data):
 text=json.dumps(dict(Op=op,**data)).encode()
 base='http://127.0.0.1:8766'
 r=urllib.request.Request(base+'/api',data=text,headers={'Origin':base,'Content-Type':'application/json','X-DevDeck':(scratch/'DevDeck/running').read_text()})
 return json.load(urllib.request.build_opener(urllib.request.ProxyHandler({})).open(r,timeout=4))
def qr():
 d=api('qr',IP='127.0.0.1');(scratch/'qr.png').write_bytes(base64.b64decode(d['QR']));return d['Code'].split('|')
def send(ws,d):
 ws.send(json.dumps(dict(V=1,**d)))
def take(ws,what=None):
 for i in range(10):
  x=json.loads(ws.recv(timeout=5))
  if not what or x['Type']==what:return x
 raise AssertionError(what)
def open_ws(pin,**kw):
 ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT);ctx.check_hostname=False;ctx.verify_mode=ssl.CERT_NONE
 s=connect('wss://127.0.0.1:8765/v1',ssl=ctx,proxy=None,ping_interval=None)
 assert hashlib.sha256(s.socket.getpeercert(binary_form=True)).hexdigest()==pin
 send(s,kw);return s
def check_result(ws,cmd,ok=True):
 start=time.monotonic();send(ws,cmd);r=take(ws,'result')
 assert r['OK']==ok,(cmd.get('ID'),r);return round(1000*(time.monotonic()-start),1)
def cmd(*a):return subprocess.check_output(a,text=True).strip()
def test():
 global p
 d=api('load');assert not d['Devices'] and d['Version']=='1.1.0' and len(d['Deck']['Pages'])==12
 q=qr();jars=str(project/'android/build/deps/*')
 subprocess.run(['javac','-cp',os.pathsep.join(map(str,sorted((project/'android/build/deps').glob('*.jar')))),'-d',str(scratch),str(project/'android/src/app/devdeck/mobile/Wire.java'),str(project/'tests/WireCheck.java')],check=True)
 subprocess.run(['java','-cp',str(scratch)+':'+jars,'app.devdeck.mobile.WireCheck',str(scratch/'qr.png')],check=True,timeout=25)
 assert len(api('status')['Devices'])==1
 ws=open_ws(q[3],Pair=q[4],Name='Duplicate');assert take(ws)['Type']=='expired';ws.close()
 ws=open_ws(q[3],Token='invalid');assert take(ws)['Type']=='revoked';ws.close()
 print('PASS: consumed QR and unauthenticated client rejected')
 q=qr();ws=open_ws(q[3],Pair=q[4],Name='Test');answer=take(ws,'hello');token=answer['Token'];layout=take(ws,'layout')
 stamp=take(ws,'state')['Stamp'];common=dict(Rev=layout['Rev'],Stamp=stamp)
 assert 'https://' not in json.dumps(layout) and 'CTRL+' not in json.dumps(layout)
 check_result(ws,dict(**common,Type='trigger',ID='invalid'),False)
 check_result(ws,dict(**common,Type='input',Key='type',Text='sample'),False)
 check_result(ws,dict(**common,Type='trigger',ID='sys14'),False)
 check_result(ws,dict(**common,Type='slider',Key='brightness',Value=180),False)
 check_result(ws,dict(Rev=layout['Rev'],Stamp='stale',Type='trigger',ID='copy'),False)
 print('PASS: no raw actions, input opt-in, hold, stale stamp, range guards')
 if not network_only:
  ms=check_result(ws,dict(**common,Type='slider',Key='volume',Value=37))
  assert '37%' in cmd('pactl','get-sink-volume','@DEFAULT_SINK@')
  print('PASS: live PulseAudio volume 37% (round trip',ms,'ms)')
  trace=scratch/'xev.log'
  with trace.open('w') as stream:
   xev=subprocess.Popen(['stdbuf','-oL','xev','-name','DevDeckTest','-event','keyboard'],stdout=stream,stderr=subprocess.STDOUT)
   try:
    time.sleep(.35);win=cmd('xdotool','search','--name','DevDeckTest').splitlines()[0];cmd('xdotool','windowfocus',win)
    stamp=take(ws,'state')['Stamp']
    ms=check_result(ws,dict(Rev=layout['Rev'],Stamp=stamp,Type='trigger',ID='copy'))
    time.sleep(.25);log=trace.read_text()
    assert 'Control_L' in log and '0x63, c' in log,log[-600:]
    print('PASS: Ctrl+C on X11 (round trip',ms,'ms)')
   finally:xev.terminate();xev.wait()
 d=api('load');d['Deck']['Pages'][0]['Keys'][0]['Label']='Geändert';rev=api('save',Deck=d['Deck'],Rev=d['Rev']);assert rev>d['Rev']
 updated=take(ws,'layout');assert updated['Rev']==rev
 try:api('save',Deck=d['Deck'],Rev=d['Rev']);raise AssertionError('stale layout')
 except urllib.error.HTTPError as e:assert e.code==409
 ws.close();p.terminate();p.wait();p=agent()
 ws=open_ws(q[3],Token=token);assert take(ws)['Type']=='hello'
 assert take(ws,'layout')['Data']['Pages'][0]['Keys'][0]['Label']=='Geändert'
 print('PASS: editor sync, stale edit blocked, agent restart and trusted reconnect')
 ident=hashlib.sha256(token.encode()).hexdigest()
 assert api('revoke',ID=ident)
 try:
  for _ in range(3):ws.recv(timeout=3)
  raise AssertionError('open')
 except ConnectionClosed:pass
 ws=open_ws(q[3],Token=token);assert take(ws)['Type']=='revoked'
 print('PASS: live revocation and no reconnect')
if __name__=='__main__':
 assert os.getenv('DEVDECK_DISPOSABLE')=='1'
 p=agent()
 try:test()
 finally:p.terminate();p.wait()

