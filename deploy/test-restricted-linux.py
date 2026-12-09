import os,sys,subprocess,socket,struct,time,tempfile,urllib.request,urllib.error,json,http.cookiejar,threading,shutil,ssl
base=sys.argv[1]
assert open('/proc/sys/net/ipv4/ip_unprivileged_port_start').read().strip()=='1024'
assert os.geteuid()==0
assert os.stat('/proc/self/ns/net').st_ino!=os.stat('/proc/1/ns/net').st_ino, 'Execute somente em namespace de rede isolado'
root=tempfile.mkdtemp(prefix='r11-test-',dir=base)
os.chown(root,65532,65532);os.chmod(root,0o700)
plain=base+'/jekitik-no-cap'
shutil.copyfile(base+'/jekitik',plain);os.chmod(plain,0o755)
origin='http://127.0.0.1:18443'
cookies=http.cookiejar.CookieJar();opener=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPCookieProcessor(cookies))
token=os.urandom(24).hex();password=os.urandom(24).hex()
def api(path,body=None,expect=200):
 req=urllib.request.Request(origin+'/api/'+path,data=None if body is None else json.dumps(body).encode(),headers={'Content-Type':'application/json','Origin':origin})
 try:
  with opener.open(req,timeout=10) as r: code=r.status; data=json.load(r)
 except urllib.error.HTTPError as e: code=e.code;data=json.load(e)
 assert code==expect,(path,code,data)
 return data
proc=None
def start(binary,bounding):
 global proc,origin,opener
 env={'JEKITIK_DATA':root,'JEKITIK_LISTEN':'127.0.0.1:18443','JEKITIK_DNS_BIND':'127.0.0.2','JEKITIK_SETUP_TOKEN':token}
 if binary!=plain:
  env.pop('JEKITIK_LISTEN')
  env['JEKITIK_TLS_HOST']='127.0.0.1'
  origin='https://127.0.0.1'
 else:origin='http://127.0.0.1:18443'
 proc=subprocess.Popen(['setpriv','--reuid=65532','--regid=65532','--clear-groups','--bounding-set='+bounding,'--inh-caps=-all','--ambient-caps=-all',binary],env=env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
 for _ in range(100):
  if proc.poll() is not None: raise RuntimeError('process exited')
  try:
   if binary!=plain:
    ctx=ssl.create_default_context(cafile=root+'/tls-identity/public.pem')
    opener=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPCookieProcessor(cookies),urllib.request.HTTPSHandler(context=ctx))
   api('session');return
  except (OSError,urllib.error.URLError):time.sleep(.05)
 raise RuntimeError('portal not responding')
def stop():
 global proc
 if proc:proc.terminate();proc.wait(timeout=8);proc=None
cfg={'Mode':'monitor','ACL':['127.0.0.0/8'],'Upstreams':['127.0.0.1:15353'],'Routes':[],'Scoped':[],'Block':'notice','Retention':7}
def query(name,proto):
 q=struct.pack('!HHHHHH',4321,0x0100,1,0,0,0)+b''.join(bytes([len(x)])+x.encode() for x in name.split('.'))+b'\x00\x00\x01\x00\x01'
 if proto=='udp':
  with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as s:s.settimeout(2);s.sendto(q,('127.0.0.2',53));r=s.recv(4096)
 else:
  with socket.create_connection(('127.0.0.2',53),2) as s:
   s.sendall(struct.pack('!H',len(q))+q);f=s.makefile('rb');n=struct.unpack('!H',f.read(2))[0];r=f.read(n)
 assert r[:2]==q[:2] and r[3]&15==0 and struct.unpack('!H',r[6:8])[0]==1
 return socket.inet_ntoa(r[-4:])
up=socket.socket(socket.AF_INET,socket.SOCK_DGRAM);up.bind(('127.0.0.1',15353));up.settimeout(.25)
shutdown=threading.Event()
def upstream():
 while not shutdown.is_set():
  try:q,addr=up.recvfrom(4096)
  except socket.timeout:continue
  end=12
  while q[end]:end+=q[end]+1
  end+=5
  r=q[:2]+struct.pack('!HHHHH',0x8180,1,1,0,0)+q[12:end]+b'\xc0\x0c'+struct.pack('!HHIH',1,1,60,4)+socket.inet_aton('192.0.2.8')
  up.sendto(r,addr)
threading.Thread(target=upstream,daemon=True).start()
try:
 start(plain,'-all')
 api('setup',{'username':'test-admin','password':password,'token':token})
 err=api('dns/service',{'Confirm':True,'Config':cfg},400)
 assert 'permission denied' in err['error'].lower(),err
 d=api('dns/service');assert d['config']['Mode']=='monitor' and d['state']=='failed' and d['attempt']['Code']=='permission_denied'
 diag=api('dns/diagnostics',{'Action':'ports','Confirm':True})['diagnostics']
 assert diag['uid']==65532 and diag['gid']==65532
 ports={(p['Protocol'],p['Port']):p for p in diag['ports']}
 for key in [('udp','53'),('tcp','53'),('tcp','80')]:assert ports[key]['Code']=='permission_denied',ports
 for key in [('udp','1053'),('tcp','1053'),('tcp','8080')]:assert ports[key]['Status']=='bind_ok',ports
 print('SEM CAPABILITY: EACCES nas portas 53 UDP/TCP e 80; altas OK; configuração preservada',flush=True)
 stop()
 start(base+'/jekitik','-all,+net_bind_service')
 api('login',{'username':'test-admin','password':password})
 d=api('dns/service');assert d['config']['Mode']=='monitor' and d['attempt']['Code']=='permission_denied'
 d=api('dns/diagnostics',{'Action':'retry','Confirm':True});assert d['live'] and d['effectiveMode']=='monitor',d
 diag=d['diagnostics'];assert diag['uid']==65532 and diag['gid']==65532 and int(diag['CapEff'],16)==0 and int(diag['CapPrm'],16)==1024 and int(diag['CapBnd'],16)==1024,diag
 for proto in ['udp','tcp']:assert query('test.example',proto)=='192.0.2.8'
 api('dns/rules',{'Kind':'suffix','Target':'blocked.example','Decision':'block'})
 cfg['Mode']='filter';api('dns/service',{'Confirm':True,'Config':cfg})
 for proto in ['udp','tcp']:assert query('blocked.example',proto)=='127.0.0.2'
 req=urllib.request.Request('http://127.0.0.2/',headers={'Host':'blocked.example'})
 try:opener.open(req,timeout=2);raise AssertionError('expected 403')
 except urllib.error.HTTPError as e:assert e.code==403 and 'Acesso bloqueado' in e.read().decode()
 print('COM CAPABILITY: UID 65532; CapEff=0, CapPrm=0x400, CapBnd=0x400; HTTPS 443, UDP/TCP 53 e HTTP 80 aprovados',flush=True)
 stop();start(base+'/jekitik','-all,+net_bind_service');api('login',{'username':'test-admin','password':password})
 d=api('dns/service');assert d['live'] and d['effectiveMode']=='filter'
 assert query('blocked.example','udp')=='127.0.0.2'
 print('REINÍCIO: filtragem persistida e DNS 53 funcional',flush=True)
finally:
 stop();shutdown.set();up.close();shutil.rmtree(root);os.unlink(plain)
