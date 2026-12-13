import { spawn } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { randomBytes, randomInt } from 'node:crypto'
import { DatabaseSync } from 'node:sqlite'

const binary = process.argv[2]
if (!binary) throw new Error('Informe o caminho do executável Jekitik')

const root = mkdtempSync(join(tmpdir(), 'jekitik-ui-'))
const port = randomInt(19000, 29000)
const evidenceDir = process.env.JEKITIK_TEST_EVIDENCE_DIR
const chromeBin = process.env.CHROME_BIN ?? (process.platform === 'darwin'
  ? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
  : 'google-chrome')
const url = 'http://127.0.0.1:' + port
const token = randomBytes(24).toString('hex')
const password = randomBytes(24).toString('hex')
const app = spawn(binary, [], { env: { JEKITIK_LISTEN: '127.0.0.1:' + port, JEKITIK_DATA: root, JEKITIK_SETUP_TOKEN: token, JEKITIK_DEFAULT_REST_URL: 'https://router.example.local:8443', JEKITIK_DEFAULT_REST_IP: '192.168.88.1' } })
let chrome
const chromeArgs = process.env.GITHUB_ACTIONS === 'true' && process.platform === 'linux'
  ? ['--no-sandbox', '--disable-dev-shm-usage']
  : []
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms))
async function retry(callback, attempts = 100) {
  for (let i = 0; i < attempts; i++) {
    try {
      const result = await callback()
      if (result) return result
    } catch {}
    await sleep(100)
  }
  throw new Error('Tempo limite da verificação no navegador')
}
async function stopProcess(child) {
  if (!child?.pid || child.exitCode !== null || child.signalCode !== null) return
  await new Promise(resolve => {
    child.once('close', resolve)
    child.kill()
  })
}

try {
  await retry(async () => (await fetch(url + '/api/session')).ok)
  const db = new DatabaseSync(root + '/jekitik.db')
  const insert = db.prepare('INSERT INTO devices VALUES (?, ?, ?, ?, ?)')
  for (const [index, name, kind] of [[1, 'iPhone de teste', 'iphone'], [2, 'Notebook de teste', 'windows'], [3, 'TV de teste', 'tv']]) {
    insert.run('02:00:00:00:00:0' + index, JSON.stringify({
      hostname: name, vendor: 'Fabricante de teste', kind, confidence: 'provável', private: true,
      ssids: ['Rede de teste'], addresses: ['192.0.2.' + index, '2001:db8::' + index], interfaces: ['vlan-lab'], vlans: ['10'],
    }), Math.floor(Date.now() / 1000), index === 3 ? 0 : 1, '{}')
  }
  db.exec("INSERT INTO device_identity(mac,first_seen) SELECT mac,last_seen FROM devices")
  const dnsInsert=db.prepare("INSERT INTO dns_query_events(at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached) VALUES(?,?,?,?,?,?,?,?,?,?,?)")
  for(let i=0;i<250;i++)dnsInsert.run(Math.floor(Date.now()/1000),'192.0.2.2','www.youtube.com','YouTube','Streaming de vídeo','A',i%5===0?'block':'allow','',0,4,0)
  // Multi-category fixture: ranks change between 1h and retained periods.
  for(const [name,app,domain,count,age] of [['Mensageria','WhatsApp','fixture.example.org',80,0],['Inteligência artificial','ChatGPT','ai.example.org',35,0],['Não classificados','','unknown.example.org',20,0],['Streaming de música','Spotify','music.example.org',12,0],['Apostas e jogos de azar','','bet.example.org',4,0],['Mensageria','WhatsApp','fixture.example.org',300,7200]]){
    for(let i=0;i<count;i++)dnsInsert.run(Math.floor(Date.now()/1000)-age,'192.0.2.2',domain,app,name,'A','allow','',0,4,0)
  }
  db.prepare("INSERT INTO dns_snapshots(observed,domains) VALUES(?,?)").run(Math.floor(Date.now()/1000),JSON.stringify([{Domain:'www.youtube.com',App:'YouTube',Category:'Streaming de vídeo'},{Domain:'cache.example.org',App:'',Category:'Não classificados'}]))
  db.close()

  chrome = spawn(chromeBin, [
    ...chromeArgs,
    '--headless=new', '--disable-gpu', '--disable-background-networking', '--no-first-run',
    '--user-data-dir=' + root + '/chrome', '--remote-debugging-port=0', 'about:blank',
  ], { stdio: ['ignore', 'ignore', 'inherit'] })
  chrome.on('error', error => console.error('Falha ao iniciar Chrome:', error.message))
  const debugPort = await retry(() => readFileSync(root + '/chrome/DevToolsActivePort', 'utf8').split('\n')[0], 300)
  const pages = await (await fetch('http://127.0.0.1:' + debugPort + '/json/list')).json()
  const ws = new WebSocket(pages.find(page => page.type === 'page').webSocketDebuggerUrl)
  await new Promise((resolve, reject) => {
    ws.addEventListener('open', resolve, { once: true })
    ws.addEventListener('error', reject, { once: true })
  })
  let next = 0
  const pending = new Map()
  ws.addEventListener('message', event => {
    const message = JSON.parse(event.data)
    const waiter = pending.get(message.id)
    if (waiter) {
      pending.delete(message.id)
      if (message.error) waiter.reject(message.error)
      else waiter.resolve(message.result)
    }
  })
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++next
    pending.set(id, { resolve, reject })
    ws.send(JSON.stringify({ id, method, params }))
  })
  const evalPage = async expression => {
    const result = await send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true })
    if (result.exceptionDetails) throw new Error('Falha na execução de comando no navegador')
    return result.result.value
  }
  const click = label => evalPage(`[...document.querySelectorAll('button')].find(el=>el.textContent.includes(${JSON.stringify(label)})).click()`)
  const screenshot = async file => {
    if (!evidenceDir) return
    await evalPage('document.fonts.ready.then(() => true)')
    const shot = await send('Page.captureScreenshot', { format: 'png' })
    writeFileSync(join(evidenceDir, file), Buffer.from(shot.data, 'base64'))
  }
  await send('Page.enable')
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false, screenWidth:1280,screenHeight:800 })
  await send('Page.navigate', { url })
  await retry(() => evalPage('Boolean(document.querySelector("form input[name=token]"))'))
  await evalPage("localStorage.setItem('jekitik-language','pt-BR')")
  await send('Page.reload')
  await retry(() => evalPage('Boolean(document.querySelector("form input[name=token]")) && document.documentElement.lang==="pt-BR"'))
  await retry(() => evalPage('document.querySelector(".brand img").naturalWidth > 0'))
  await retry(()=>evalPage('document.querySelector(".login-card .itexpert-login .itexpert-black")?.naturalWidth===144 && document.querySelector(".login-card .itexpert-login .itexpert-white")?.naturalWidth===144'))
  for(const theme of ['light','dark']){
    await evalPage('document.documentElement.dataset.theme='+JSON.stringify(theme))
    await retry(()=>evalPage('getComputedStyle(document.querySelector(".itexpert-login .itexpert-'+(theme==='light'?'black':'white')+'")).display!=="none" && getComputedStyle(document.querySelector(".itexpert-login .itexpert-'+(theme==='light'?'white':'black')+'")).display==="none"'))
  }

  await retry(()=>evalPage('document.querySelectorAll(".itexpert-login .itexpert-line").length===2'))
  await screenshot('primeiro-acesso.png')
  // Beta2 update UI: simulate the authenticated release API only in this browser.
  // Actual manifest validation, OCI digest checks and SQLite backup are tested in Go.
  await evalPage(`{
    window.originalReleaseFetch=window.fetch;
    window.releaseFixture={CurrentVersion:'V1.0 Beta2.1',CurrentRevision:23,CurrentTag:'1.0.0-beta.2-v4.6-r23',Channel:'beta',AppNameConfigured:true,AppName:'jekitik',State:'available',CheckedAt:Math.floor(Date.now()/1000),Latest:{Version:'V1.0 Beta2',Revision:24,Series:'4.6',Channel:'beta',Tag:'1.0.0-beta.2-v4.6-r24',Digest:'sha256:'+'a'.repeat(64),Commit:'b'.repeat(40),Published:new Date().toISOString(),Notes:['Novidade Beta: recurso experimental','Correção Beta: ajuste visual']},Error:''};
    window.releasePrepared=0;
    window.fetch=async(input,options)=>{
      if(input==='/api/releases'){
        if(options?.method==='POST'&&JSON.parse(options.body).Action==='prepare'){
          const body=JSON.parse(options.body);if(!body.Confirm||body.Channel!=='beta'||body.Revision!==24||body.Digest!==window.releaseFixture.Latest.Digest)throw Error('Invalid preparation');
          window.releasePrepared++;
          return new Response(JSON.stringify({TargetRevision:24,TargetTag:window.releaseFixture.Latest.Tag,Digest:body.Digest,Backup:'update-backups/pre-update.db',BackupSHA256:'c'.repeat(64),PreparedAt:Math.floor(Date.now()/1000),Command:'/app/update jekitik',Channel:'beta',Image:'ghcr.io/andersonmarinm/jekitik:1.0.0-beta.2-v4.6-r24',Downgrade:false}),{status:200});
        }
        if(options?.method==='POST'&&JSON.parse(options.body).Action==='channel'){
          const c=JSON.parse(options.body).Channel;window.releaseFixture={...window.releaseFixture,Channel:c,State:c==='stable'?'current':'available',Latest:{...window.releaseFixture.Latest,Channel:c,Revision:c==='stable'?23:24,Tag:'1.0.0-beta.2-v4.6-r'+(c==='stable'?23:24),Notes:c==='stable'?['Stable: revisão corrente aprovada no teste']:['Novidade Beta: recurso experimental','Correção Beta: ajuste visual']}};
        }
        return new Response(JSON.stringify(window.releaseFixture),{status:200});
      }
      return window.originalReleaseFetch(input,options);
    };
  }`)
  await evalPage(`for(const [name,value] of Object.entries(${JSON.stringify({ username: 'teste', password, token })})) {
    document.querySelector('input[name='+name+']').value=value;
  } document.querySelector('form').requestSubmit();`)
  await retry(() => evalPage('Boolean(document.querySelector("nav"))'))
  for(const [label,lang,title] of [['EN — English','en','Dashboard'],['ES — Español','es','Panel'],['PT — Português','pt-BR','Dashboard']]){
    await evalPage('document.querySelector(".compact-language").click()')
    await click(label)
    await retry(()=>evalPage('document.documentElement.lang==='+JSON.stringify(lang)+' && document.querySelector("h1")?.textContent==='+JSON.stringify(title)))
    const actual=await evalPage('fetch("/api/session").then(r=>r.json()).then(s=>s.language)')
    if(actual!==lang)throw Error('Idioma não persistido no servidor: '+lang)
  }
  await retry(()=>evalPage('document.querySelector(".compact-theme svg.lucide-sun")!==null'))


  // R20 wizard UI fixture, independent of the RouterOS transport integration tests.
  await evalPage(`{
    window.originalWizardFetch=window.fetch;window.wizardRequired=true;window.wizardSelected=false;window.wizardState='selection';window.wizardStarted=0;window.wizardQueries=0;
    window.noticeFixture={monitored:0,routerConfigured:true,latest:null};
    window.fetch=async(input,options)=>{
      const result=v=>new Response(JSON.stringify(v),{status:200,headers:{'Content-Type':'application/json'}});
      if(input==='/api/session'){
        const r=await window.originalWizardFetch(input,options);const s=await r.json();return result({...s,routerConfigured:true,onboardingRequired:false,inventorySetupRequired:window.wizardRequired});
      }
      if(input==='/api/interfaces'){
        if(options?.method==='POST'){window.wizardSelected=JSON.parse(options.body).enabled;return result({enabled:window.wizardSelected})}
        return result({interfaces:[{name:'vlan-wizard',comment:'Rede de teste inicial',enabled:window.wizardSelected}],unavailable:[]});
      }
      if(input==='/api/inventory/setup'){
        if(options?.method==='POST'){const p=JSON.parse(options.body);if(p.Action==='start'){if(!window.wizardSelected)throw Error('empty scope');window.wizardState='waiting';window.wizardStarted=Date.now();window.wizardQueries=0}
          else if(p.Action==='finish'){if(window.wizardState!=='connected')throw Error('premature finish');window.wizardRequired=false;window.wizardState='complete'}}
        else if(window.wizardState==='waiting'&&++window.wizardQueries>=1)window.wizardState='connected';
        return result({Required:window.wizardRequired,Monitored:window.wizardSelected?1:0,StartedAt:window.wizardStarted,State:window.wizardState,Found:window.wizardState==='connected'?3:0,WiFi:1});
      }
      if(input==='/api/sync')return result({...window.noticeFixture,samples:0});
      return window.originalWizardFetch(input,options);
    };
    window.dispatchEvent(new Event('pageshow'));
  }`)
  await retry(()=>evalPage('document.querySelector(".inventory-wizard h1")?.textContent==="Configurar monitoramento" && document.querySelector(".inventory-wizard .interface-others")?.open===true'))
  await retry(()=>evalPage('document.querySelector(".inventory-wizard-actions button.primary")?.disabled===true'))
  await evalPage(`document.querySelector('input[aria-label="Monitorar vlan-wizard"]').click()`)
  await retry(()=>evalPage('document.querySelector(".inventory-wizard-actions button.primary")?.disabled===false'))
  await click('Sincronizar inventário')
  await retry(()=>evalPage('document.querySelector(".inventory-wizard")?.innerText.includes("Primeira sincronização concluída: 3")'))
  await click('Abrir Dashboard')
  await retry(()=>evalPage('document.querySelector(".inventory-notice")?.innerText.includes("Monitoramento não configurado")'))
  await click('Configurar interfaces')
  await retry(()=>evalPage('document.querySelector("h1")?.textContent==="Configurações"'))
  await evalPage('window.noticeFixture={monitored:1,routerConfigured:true,latest:{State:"partial",Start:new Date().toISOString(),End:new Date().toISOString(),Found:1,DurationMS:1,New:0,Updated:1,Offline:0,WiFi:{Enriched:0},Endpoints:[]}}')
  await click('Dashboard')
  await retry(()=>evalPage('document.querySelector(".inventory-notice")?.innerText.includes("Inventário parcialmente atualizado")'))
  await click('Configurações')
  await evalPage('window.noticeFixture.latest.State="connected";window.noticeFixture.latest.Found=0')
  await click('Dashboard')
  await retry(()=>evalPage('document.querySelector(".inventory-notice")?.innerText.includes("Nenhum dispositivo observado na última coleta")'))
  await evalPage('window.fetch=window.originalWizardFetch;delete window.originalWizardFetch;delete window.noticeFixture;window.dispatchEvent(new Event("pageshow"))')
  await retry(()=>evalPage('Boolean(document.querySelector(".side nav"))'))
  await retry(()=>evalPage('document.querySelector(".side nav > .release-nav")?.previousElementSibling?.getAttribute("aria-label")==="Configurações" && document.querySelector(".side .itexpert-menu")?.previousElementSibling?.tagName==="NAV" && !document.querySelector(".side .more-info") && !document.querySelector(".side-bottom") && document.querySelectorAll(".itexpert-menu .itexpert-line").length===0'))
  await retry(()=>evalPage('document.querySelector(".itexpert-menu .itexpert-mark img")?.complete===true'))
  const menuAlignment=await evalPage('(()=>{const f=document.querySelector(".itexpert-menu"),m=f.querySelector(".itexpert-mark");return {offset:m.getBoundingClientRect().left-f.getBoundingClientRect().left,width:f.getBoundingClientRect().width,mark:m.getBoundingClientRect().width}})()')
  if(menuAlignment.width<=0||menuAlignment.mark<=0||menuAlignment.offset < -1||menuAlignment.offset > 8)throw Error("Alinhamento IT Expert: "+JSON.stringify(menuAlignment))
  for(const theme of ['light','dark']){
    await evalPage('document.documentElement.dataset.theme='+JSON.stringify(theme))
    await retry(()=>evalPage('getComputedStyle(document.querySelector(".itexpert-menu .itexpert-'+(theme==='light'?'black':'white')+'")).display!=="none" && getComputedStyle(document.querySelector(".itexpert-menu .itexpert-'+(theme==='light'?'white':'black')+'")).display==="none"'))
  }


  await evalPage('document.querySelector(".release-nav button").click()')
  await retry(()=>evalPage('document.querySelector("h1")?.textContent==="Atualização"'))
  await retry(()=>evalPage('document.querySelector(".update-center")?.lastElementChild?.className==="update-about" && document.querySelector(".update-about").innerText.includes("Sobre o JekiTik") && document.querySelector(".update-about").innerText.includes("V4.6 R23") && document.querySelector(".update-about").innerText.includes("GNU GPLv3")'))

  await retry(()=>evalPage('document.querySelector(".update-about").innerText.includes("Anderson M. Matozinhos") && document.querySelector(".update-about a[href^=mailto]").getAttribute("href")==="mailto:anderson@itexpert.com.br"'))
  for(const theme of ['light','dark']){
    await evalPage('document.documentElement.dataset.theme='+JSON.stringify(theme))
    await retry(()=>evalPage('(()=>{const panel=document.querySelector(".update-about"),a=panel.querySelector(".itexpert-"+'+JSON.stringify(theme==='light'?'black':'white')+'),b=panel.querySelector(".itexpert-"+'+JSON.stringify(theme==='light'?'white':'black')+');return a.complete&&a.naturalWidth===144&&getComputedStyle(a).display!=="none"&&getComputedStyle(b).display==="none"})()'))
    await screenshot('r25-about-'+theme+'.png')
  }
  await evalPage(`{const el=document.querySelector('select[aria-label="Canal de atualização"]');el.value='stable';el.dispatchEvent(new Event('change',{bubbles:true}))}`)
  await retry(()=>evalPage('document.querySelector(".update-status")?.textContent==="Você está na versão anunciada"'))
  await retry(()=>evalPage('document.querySelector(".update-changelog")?.innerText.includes("Stable: revisão corrente aprovada no teste") && !document.querySelector(".update-changelog").innerText.includes("Novidade Beta")'))

  await evalPage(`{const el=document.querySelector('select[aria-label="Canal de atualização"]');el.value='beta';el.dispatchEvent(new Event('change',{bubbles:true}))}`)
  await retry(()=>evalPage('document.querySelector(".release-nav button").textContent.includes("Nova versão disponível") && document.querySelector(".update-center").innerText.includes("V4.6 R24")'))
  await retry(()=>evalPage('document.querySelector(".update-changelog")?.innerText.includes("Novidade Beta: recurso experimental") && document.querySelector(".update-changelog").innerText.includes("Correção Beta: ajuste visual") && !document.querySelector(".update-changelog").innerText.includes("Stable: revisão corrente aprovada no teste")'))
  await retry(()=>evalPage('document.querySelector(".update-changelog a")?.href.includes("/blob/"+"b".repeat(40)+"/CHANGELOG.md")'))

  await retry(()=>evalPage('[...document.querySelectorAll(".update-center button")].find(el=>el.textContent.includes("Atualizar JekiTik")).disabled===true'))
  await evalPage('document.querySelector(".update-center input[type=checkbox]").click()')
  await click('Atualizar JekiTik')
  await retry(()=>evalPage('window.releasePrepared===1 && document.querySelector(".update-center").innerText.includes("Atualização preparada — execução pendente") && [...document.querySelectorAll(".update-center pre")].some(el=>el.textContent==="/app/update jekitik")&&[...document.querySelectorAll(".update-center pre")].some(el=>el.textContent==="ghcr.io/andersonmarinm/jekitik:1.0.0-beta.2-v4.6-r24")'))
  await send('Emulation.setDeviceMetricsOverride',{width:390,height:844,deviceScaleFactor:1,mobile:true})
  await evalPage('document.querySelector(".dock button:last-child").click()')
  await retry(()=>evalPage('document.querySelector(".side.open .release-nav button").getBoundingClientRect().width>0'))
  await evalPage('document.querySelector(".release-nav button").click()')
  if(!await evalPage('document.documentElement.scrollWidth<=innerWidth'))throw Error('Atualização excedeu viewport móvel')
  await screenshot('beta2-update-mobile.png')
  await send('Emulation.setDeviceMetricsOverride',{width:1280,height:800,deviceScaleFactor:1,mobile:false})
  await evalPage('window.releaseFixture={...window.releaseFixture,State:"unavailable",Latest:null};')
  await click('Verificar atualizações')
  await retry(()=>evalPage('document.querySelector(".update-status")?.textContent==="Não foi possível verificar novas versões" && !document.querySelector(".update-center input[type=checkbox]") && document.querySelector(".update-changelog")?.innerText.includes("Changelog indisponível") && !document.querySelector(".update-changelog").innerText.includes("Novidade Beta")'))
  await evalPage('window.fetch=window.originalReleaseFetch;delete window.originalReleaseFetch;delete window.releaseFixture;delete window.releasePrepared')
  await click('Dashboard')
  await click('Configurações')

  // R16 UI fixture: intercept only the interface endpoint on the disposable browser.
  // Real persistence and dynamic-interface exclusion remain covered by TestMonitoredInterfaces.
  await evalPage(`{
    window.originalInterfaceFetch=window.fetch;
    window.interfaceFixture=[
      {name:'ether1',comment:'sw.wan.itexpert',enabled:false,type:'ether',ipv4:['192.0.2.1/24'],devices:0},
      {name:'vlan-lab',comment:'Rede de laboratório',enabled:true,type:'vlan',ipv6:['2001:db8::/64'],devices:12},
      {name:'bridge-lan',comment:'',enabled:true,type:'bridge'},
      {name:'ether2',comment:'Comentário longo para verificar quebra de linha sem rolagem horizontal',enabled:false,type:'ether'}
    ];
    window.interfaceFail=false;window.interfacePosts=0;
    window.fetch=async (input,options)=>{
      if(typeof input==='string'&&input==='/api/interfaces'){
        if(options?.method==='POST'){
          window.interfacePosts++;
          if(window.interfaceFail)return new Response(JSON.stringify({error:'Falha simulada ao salvar.'}),{status:500});
          const change=JSON.parse(options.body);window.interfaceFixture.find(i=>i.name===change.name).enabled=change.enabled;
          return new Response(JSON.stringify({enabled:change.enabled}),{status:200});
        }
        return new Response(JSON.stringify({interfaces:window.interfaceFixture,unavailable:[]}),{status:200});
      }
      return window.originalInterfaceFetch(input,options);
    };
  }`)
  await click('Dashboard')
  await click('Configurações')
  await retry(()=>evalPage('document.querySelectorAll(".interface-monitored .interface-row").length===2 && document.querySelector(".interface-others")?.open===false'))
  await retry(()=>evalPage('!document.querySelector(".interface-other-list").getClientRects().length && !document.querySelector(".interfaces-panel").innerText.includes("ether1") && !document.querySelector(".interfaces-panel").innerText.includes("IPv4:") && !document.querySelector(".interfaces-panel").innerText.includes("dispositivos identificados")'))
  await evalPage('document.querySelector(".interface-others summary").click()')
  await retry(()=>evalPage('document.querySelector(".interface-others").open && document.querySelector(".interface-other-list").innerText.includes("ether1")'))
  await retry(()=>evalPage('document.querySelector(".interface-monitored").innerText.includes("Rede de laboratório") && document.querySelector(".interface-other-list").innerText.includes("sw.wan.itexpert")'))
  await evalPage(`document.querySelector('input[aria-label="Monitorar ether1"]').click()`)
  await retry(()=>evalPage('document.querySelector(".interface-monitored").innerText.includes("ether1") && window.interfacePosts===1 && document.querySelector(".interface-others").open'))
  await evalPage(`document.querySelector('input[aria-label="Monitorar vlan-lab"]').click()`)
  await retry(()=>evalPage('document.querySelector(".interface-other-list").innerText.includes("vlan-lab") && window.interfacePosts===2'))
  await evalPage(`window.interfaceFail=true;document.querySelector('input[aria-label="Monitorar ether2"]').click()`)
  await retry(()=>evalPage('document.querySelector(".interfaces-panel [role=alert]")?.innerText.includes("Falha simulada") && document.querySelector(\'input[aria-label="Monitorar ether2"]\').checked===false && window.interfacePosts===3'))
  await evalPage('window.interfaceFail=false;document.querySelector(".interface-others summary").click()')
  await retry(()=>evalPage('document.querySelector(".interface-others").open===false'))
  for(const width of [320,390,768,1366]){
    await send('Emulation.setDeviceMetricsOverride',{width,height:844,deviceScaleFactor:1,mobile:width<600})
    await evalPage('document.querySelector(".interface-others summary").click()')
    if(!await evalPage('document.documentElement.scrollWidth<=innerWidth'))throw Error('Interfaces excedem viewport '+width)
    await evalPage('document.querySelector(".interface-others summary").click()')
  }
  await screenshot('interfaces-clean.png')
  await click('Dashboard')
  await click('Configurações')
  await retry(()=>evalPage('document.querySelector(".interface-monitored")?.innerText.includes("ether1") && !document.querySelector(".interface-monitored")?.innerText.includes("vlan-lab") && document.querySelector(".interface-others")?.open===false'))
  await evalPage('window.fetch=window.originalInterfaceFetch;delete window.originalInterfaceFetch;delete window.interfaceFixture;delete window.interfaceFail;delete window.interfacePosts')
  await send('Emulation.setDeviceMetricsOverride',{width:1280,height:800,deviceScaleFactor:1,mobile:false})
  await click('Dashboard')
  await click('Configurações')
  await retry(()=>evalPage('document.querySelector("select[aria-label=\\"Método de comunicação\\"]")?.value==="api"'))
  await retry(()=>evalPage('document.querySelector(".onboarding input[type=number]")?.value==="8728" && !document.querySelector(".onboarding input[type=url]") && document.querySelector(".onboarding input[type=checkbox]")?.checked===false && document.querySelector(".onboarding input[type=checkbox]")?.required===true'))
  await evalPage(`{const el=document.querySelector('select[aria-label="Método de comunicação"]');el.value='ssh';el.dispatchEvent(new Event('change',{bubbles:true}))}`)
  await retry(()=>evalPage('document.querySelector(".onboarding input[type=number]")?.value==="22" && !document.querySelector(".onboarding input[type=url]") && !document.querySelector(".onboarding input[type=checkbox]")'))
  await evalPage(`{const el=document.querySelector('select[aria-label="Método de comunicação"]');el.value='api';el.dispatchEvent(new Event('change',{bubbles:true}))}`)
  await evalPage(`{const el=document.querySelector('select[aria-label="Método de comunicação"]');el.value='api-ssl';el.dispatchEvent(new Event('change',{bubbles:true}))}`)
  await retry(()=>evalPage('document.querySelector(".onboarding input[type=number]")?.value==="8729" && !!document.querySelector(".onboarding textarea")'))
  await evalPage(`{const el=document.querySelector('select[aria-label="Método de comunicação"]');el.value='rest';el.dispatchEvent(new Event('change',{bubbles:true}))}`)
  await retry(()=>evalPage('document.querySelector(".onboarding input[type=url]")?.value === "https://router.example.local:8443"'))
  await retry(()=>evalPage('[...document.querySelectorAll(".onboarding input")].some(el=>el.value==="192.168.88.1")'))
  // The settings accordion starts closed. Open it before exercising visible controls.
  await evalPage(`{const panel=document.querySelector('.onboarding').closest('details');if(panel)panel.open=true;}`)
  await evalPage(`[...document.querySelectorAll('.onboarding button')].find(el=>el.textContent.trim()==='Descartar tentativa pendente').click()`)
  await retry(()=>evalPage('[...document.querySelectorAll(".onboarding button")].some(el=>el.textContent.trim()==="Confirmar descarte"&&el.getClientRects().length>0)'))
  await evalPage(`[...document.querySelectorAll('.onboarding button')].find(el=>el.textContent.trim()==='Voltar').click()`)
  await retry(()=>evalPage('![...document.querySelectorAll(".onboarding button")].some(el=>el.textContent.trim()==="Confirmar descarte")'))
  await evalPage(`{const el=document.querySelector('.onboarding input[type=url]'); const setter=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set; setter.call(el,'https://another.example.local'); el.dispatchEvent(new Event('input',{bubbles:true}));}`)
  await retry(()=>evalPage('document.querySelector(".onboarding input[type=url]")?.value === "https://another.example.local"'))
  await click('Dashboard')
  await click('Dispositivos')
  await retry(() => evalPage('document.body.innerText.includes("Notebook de teste")'))
  await screenshot('dispositivos-desktop.png')
  await click('Dashboard')
  await retry(()=>evalPage('Boolean(document.querySelector(".network-stat"))'))
  for(const theme of ['light','dark']){
    await evalPage('document.documentElement.dataset.theme='+JSON.stringify(theme))
    await evalPage('document.querySelector(".collapse").click()')
    await retry(()=>evalPage('(()=>{const mark=document.querySelector(".sidebar-compact-mark"),img=mark.querySelector("img"),letters=mark.querySelectorAll("b");return document.querySelector(".shell.compact")&&getComputedStyle(mark).display==="grid"&&img.complete&&img.naturalWidth===192&&img.getBoundingClientRect().width>=45&&mark.innerText==="JTik"&&letters[0].textContent==="J"&&letters[1].textContent==="Tik"&&getComputedStyle(letters[0]).color==="rgb(0, 191, 255)"&&getComputedStyle(letters[1]).color==="rgb(192, 38, 255)"&&getComputedStyle(document.querySelector(".side>.brand")).display==="none"&&document.documentElement.scrollWidth<=innerWidth})()'))
    await retry(()=>evalPage('(()=>{const a=document.querySelector(".sidebar-compact-mark img"),b=document.querySelector(".itexpert-compact"),f=document.querySelector(".itexpert-menu .itexpert-mark"),x=a.getBoundingClientRect(),y=b.getBoundingClientRect();return b.complete&&b.naturalWidth===888&&b.naturalHeight===876&&getComputedStyle(b).display==="block"&&getComputedStyle(f).display==="none"&&Math.abs(x.width-y.width)<1&&Math.abs(x.left+x.width/2-y.left-y.width/2)<1})()'))
    await screenshot('r24-itexpert-compact-'+theme+'.png')
    await evalPage('document.querySelector(".collapse").click()')
    await retry(()=>evalPage('getComputedStyle(document.querySelector(".sidebar-compact-mark")).display==="none" && getComputedStyle(document.querySelector(".side>.brand")).display!=="none" && getComputedStyle(document.querySelector(".itexpert-compact")).display==="none"'))
  }

  await retry(()=>evalPage('document.querySelector(".wan-panel")?.innerText.includes("Conexão RouterOS não configurada")'))
  await retry(()=>evalPage('document.querySelector(".dns-live-dashboard")?.innerText.includes("YouTube") && document.querySelector(".dns-live-dashboard")?.innerText.includes("250") && document.querySelector(".dns-live-dashboard")?.innerText.includes("50 bloqueadas")'))
  await retry(()=>evalPage('Boolean(document.querySelector(".dns-live-dashboard .brand-app-icon[data-brand=true] svg path"))'))
  await retry(()=>evalPage('document.querySelectorAll(".compact-dns-stats > button").length===9 && !document.querySelector(".dns-live-dashboard").innerText.includes("Cobertura registrada:")'))
  await evalPage('document.querySelector(".compact-dns-stats [data-metric=Bloqueadas]").click()')
  await retry(()=>evalPage('document.querySelectorAll(".dns-log-row").length===50 && [...document.querySelectorAll(".dns-log-decision")].every(x=>x.innerText==="Bloqueado")'))
  await screenshot('r25-dashboard-blocked-log.png')
  await click('Dashboard')
  await retry(()=>evalPage('Boolean(document.querySelector(".compact-dns-stats [data-metric=Domínios]:not(:disabled)"))'))
  await evalPage('document.querySelector(".compact-dns-stats [data-metric=Domínios]").click()')
  await retry(()=>evalPage('document.querySelector(".dns-log")?.innerText.includes("fixture.example.org") && !document.querySelector(".dns-log-row")'))
  await click('Dashboard')
  // R15: clean legend, optional metrics, stable colors and navigation.
  await retry(()=>evalPage('document.querySelectorAll(".category-legend-item").length===6'))
  await retry(()=>evalPage('!document.querySelector(".category-detail") && [...document.querySelectorAll(".category-legend-item")].every(el=>el.children.length===2 && el.textContent.trim()===el.querySelector("span").textContent.trim())'))
  const chartColors=await evalPage('Object.fromEntries([...document.querySelectorAll(".category-donut-segment")].map(el=>[el.dataset.category,el.getAttribute("stroke")]))')
  if(chartColors['Streaming de vídeo']!=='#ef4444'||chartColors['Mensageria']!=='#22c55e'||chartColors['Não classificados']!=='#64748b')throw Error('Cores semânticas incorretas')
  await retry(()=>evalPage('[...document.querySelectorAll(".category-legend-item")].every(el=>el.querySelector("circle").getAttribute("fill")===[...document.querySelectorAll(".category-donut-segment")].find(s=>s.dataset.category===el.innerText.trim()).getAttribute("stroke"))'))
  await evalPage(`[...document.querySelectorAll('.category-legend-item')].find(el=>el.innerText.trim()==='Streaming de vídeo').click()`)
  await retry(()=>evalPage('document.querySelector(".category-detail")?.innerText.includes("250") && document.querySelector(".category-detail")?.innerText.includes("50") && document.querySelector(".category-detail")?.innerText.includes("Bloqueadas")'))
  await evalPage('document.querySelector(".category-detail-heading button").click()')
  await retry(()=>evalPage('!document.querySelector(".category-detail")'))
  await evalPage(`document.querySelector('.category-donut-segment[data-category="Mensageria"]').dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true}))`)
  await retry(()=>evalPage('document.querySelector(".category-detail")?.getAttribute("aria-label")==="Detalhes de Mensageria"'))
  await evalPage('document.querySelector(".category-detail-heading button").click()')
  const setDNSPeriod=async value=>{await evalPage(`{const el=document.querySelector('.dns-live-dashboard select');el.value=${JSON.stringify(value)};el.dispatchEvent(new Event('change',{bubbles:true}))}`)}
  await setDNSPeriod('1h')
  await retry(()=>evalPage('document.querySelector(".category-donut-total")?.textContent==="401"'))
  const hourColors=await evalPage('Object.fromEntries([...document.querySelectorAll(".category-donut-segment")].map(el=>[el.dataset.category,el.getAttribute("stroke")]))')
  await setDNSPeriod('retained')
  await retry(()=>evalPage('document.querySelector(".category-donut-total")?.textContent==="701"'))
  const retainedColors=await evalPage('Object.fromEntries([...document.querySelectorAll(".category-donut-segment")].map(el=>[el.dataset.category,el.getAttribute("stroke")]))')
  if(Object.keys(hourColors).some(name=>hourColors[name]!==retainedColors[name]))throw Error('Cor alterada ao mudar período/ranking')
  await evalPage(`[...document.querySelectorAll('.category-legend-item')].find(el=>el.innerText.trim()==='Streaming de vídeo').click()`)
  await click('Abrir categoria no Filtro DNS')
  await retry(()=>evalPage('document.querySelector("h1")?.textContent==="Filtro DNS" && document.querySelector(".category-toggle-name")?.textContent==="Streaming de vídeo"'))
  await click('Dashboard')
  await retry(()=>evalPage('Boolean(document.querySelector(".category-donut-total"))'))
  await screenshot('dns-category-chart-desktop.png')
  // R24: language changes preserve raw category identifiers, period and selected chart detail.
  const chooseLocale=async(label,lang)=>{
    await evalPage('document.querySelector(".compact-language").click()')
    await click(label)
    await retry(()=>evalPage('document.documentElement.lang==='+JSON.stringify(lang)))
  }
  for(const [label,lang,wan,dns,category] of [
    ['EN — English','en','Internet traffic','Queries by application','Video streaming'],
    ['ES — Español','es','Tráfico de internet','Consultas por aplicación','Streaming de vídeo'],
  ]){
    await chooseLocale(label,lang)
    await retry(()=>evalPage('document.querySelector(".wan-panel h2")?.textContent==='+JSON.stringify(wan)+' && document.querySelector(".dns-live-dashboard h2")?.textContent==='+JSON.stringify(dns)))
    await retry(()=>evalPage('[...document.querySelectorAll(".category-legend-item")].some(el=>el.textContent.trim()==='+JSON.stringify(category)+') && [...document.querySelectorAll(".category-donut-segment")].some(el=>el.dataset.category==='+JSON.stringify("Streaming de vídeo")+')'))
  }
  // A stable backend code is translated at render time, even for an existing error.
  await chooseLocale('PT — Português','pt-BR')
  await evalPage(`{window.r24PreviousFetch=window.fetch;window.fetch=(input,options)=>input==='/api/router'?Promise.resolve(new Response(JSON.stringify({error:'Não foi possível consultar o RouterOS. Verifique a conexão, o certificado e a conta de leitura.',code:'router_query_failed'}),{status:502})):window.r24PreviousFetch(input,options)}`)
  await click('Testar conexão')
  await retry(()=>evalPage('document.querySelector(".summary").innerText.includes("Não foi possível consultar o RouterOS.")'))
  await chooseLocale('EN — English','en')
  await retry(()=>evalPage('document.querySelector(".summary").innerText.includes("Could not query RouterOS.")'))
  await screenshot('r24-dashboard-en.png')
  await chooseLocale('ES — Español','es')
  await retry(()=>evalPage('document.querySelector(".summary").innerText.includes("No se pudo consultar RouterOS.")'))
  await screenshot('r24-dashboard-es.png')
  await chooseLocale('PT — Português','pt-BR')
  await evalPage('window.fetch=window.r24PreviousFetch;delete window.r24PreviousFetch')
  await screenshot('r24-dashboard-pt.png')
  await retry(()=>evalPage('(()=>{const a=document.querySelector(".actions"),els=a.children;return els[0].querySelector(".compact-theme svg.lucide-sun")&&els[1].querySelector(".compact-language")&&els[2].classList.contains("avatar")&&els[3].querySelector("svg.lucide-log-out")&&els[0].textContent.trim()===""})()'))
  await click('Detalhar e configurar WANs')
  await retry(()=>evalPage('document.body.innerText.includes("Configurar interfaces e coleta") && document.querySelector("h1")?.textContent==="Monitor de tráfego"'))
  await click('Dashboard')
  await retry(()=>evalPage('Boolean(document.querySelector(".network-stat"))'))

  await click('Redes Wi-Fi')
  await click('Rede de teste')
  await retry(()=>evalPage('[...document.querySelectorAll("select")].some(el=>el.getAttribute("aria-label")==="Rede Wi-Fi (SSID)"&&el.value==="Rede de teste")'))
  await click('Dashboard')
  await click('Dispositivos')
  await retry(()=>evalPage('document.body.innerText.includes("Notebook de teste")'))
  await evalPage(`const view=[...document.querySelectorAll('select')].find(el=>el.value==='cards'); view.value='table'; view.dispatchEvent(new Event('change',{bubbles:true}));`)
  await retry(() => evalPage('Boolean(document.querySelector("table tbody tr"))'))
  await click('Notebook de teste')
  await retry(() => evalPage('document.body.innerText.includes("Primeira observação") && document.body.innerText.includes("Rede de teste")'))
  await evalPage('document.querySelector(".device-detail input[name=name]").value="Nome temporário R24"')
  await chooseLocale('EN — English','en')
  await retry(()=>evalPage('document.querySelector(".device-detail input[name=name]")?.value==="Nome temporário R24" && document.querySelector(".device-detail select[name=kind] option[value=printer]")?.textContent==="Printer"'))
  await chooseLocale('ES — Español','es')
  await retry(()=>evalPage('document.querySelector(".device-detail input[name=name]")?.value==="Nome temporário R24" && document.querySelector(".device-detail select[name=kind] option[value=printer]")?.textContent==="Impresora"'))
  await chooseLocale('PT — Português','pt-BR')
  await evalPage(`document.querySelector('input[name=name]').value='Notebook de laboratório'; document.querySelector('.device-detail form').requestSubmit();`)
  await retry(() => evalPage('document.body.innerText.includes("Identificação salva.")'))
  await retry(() => evalPage('Boolean(document.querySelector(".access-preview form"))'))
  await evalPage(`document.querySelector('.access-preview input[name=confirm]').checked=true; document.querySelector('.access-preview form').requestSubmit();`)
  await retry(() => evalPage('document.body.innerText.includes("Simulação registrada no histórico.")'))
  await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 860, deviceScaleFactor: 1, mobile: true })
  await evalPage(`document.querySelector('.compact-theme').click()`)
  await click('Escuro')
  await retry(() => evalPage('document.documentElement.dataset.theme === "dark"'))
  if (!await evalPage('document.documentElement.scrollWidth <= innerWidth')) throw new Error('Estouro horizontal em viewport móvel')
  await screenshot('dispositivo-mobile.png')
  await send('Emulation.setDeviceMetricsOverride', {width:1280,height:800,deviceScaleFactor:1,mobile:false})
  await click('Filtro DNS')
  await retry(()=>evalPage('document.body.innerText.includes("DNS · Monitoramento e políticas") && document.body.innerText.includes("Domínios distintos na última amostra")'))
  await click('Servidor DNS')
  await retry(()=>evalPage('document.body.innerText.includes("JekiTik DNS Server") && document.querySelector("select[aria-label=\\"Modo servidor DNS\\"]")?.value==="disabled"'))
  await click('Diagnóstico')
  await click('Testar portas e permissões')
  await retry(()=>evalPage('document.body.innerText.includes("UID/GID:")'))
  await click('Página de bloqueio')
  await retry(()=>evalPage('document.body.innerText.includes("Acesso bloqueado")'))
  await screenshot('dns-servidor-aviso.png')
  await click('Aplicativos')
  await retry(()=>evalPage('document.querySelectorAll(".app-toggle-row").length>=10 && !document.querySelector(".app-toggle-row select") && !document.querySelector(".clean-app-filter details[open]") && Boolean(document.querySelector(".app-toggle-row .brand-app-icon[data-brand=true] svg path"))'))
  const appSwitch='button[role=switch][aria-label="Bloquear aplicativo Instagram"]'
  await retry(()=>evalPage('document.querySelector('+JSON.stringify(appSwitch)+')?.getAttribute("aria-checked")==="false"'))
  await evalPage('document.querySelector('+JSON.stringify(appSwitch)+').click()')
  await retry(()=>evalPage('document.querySelector('+JSON.stringify(appSwitch)+')?.getAttribute("aria-checked")==="true" && !document.querySelector('+JSON.stringify(appSwitch)+').disabled'))
  await click('Listas e políticas')
  await retry(()=>evalPage('[...document.querySelectorAll(".category")].some(el=>el.innerText.includes("Instagram")&&el.innerText.includes("app · Bloquear"))'))
  await click('Aplicativos')
  await retry(()=>evalPage('document.querySelector('+JSON.stringify(appSwitch)+')?.getAttribute("aria-checked")==="true"'))
  await evalPage('document.querySelector('+JSON.stringify(appSwitch)+').click()')
  await retry(()=>evalPage('document.querySelector('+JSON.stringify(appSwitch)+')?.getAttribute("aria-checked")==="false" && !document.querySelector('+JSON.stringify(appSwitch)+').disabled'))
  for(const width of [320,390,768,1280]){
    await send('Emulation.setDeviceMetricsOverride',{width,height:844,deviceScaleFactor:1,mobile:width<600})
    for(const theme of ['light','dark']){
      await evalPage('document.documentElement.dataset.theme='+JSON.stringify(theme))
      if(!await evalPage('document.documentElement.scrollWidth<=innerWidth && [...document.querySelectorAll(".app-toggle-row")].every(el=>{const a=el.querySelector(".brand-app-icon").getBoundingClientRect(),b=el.querySelector(".category-toggle-name").getBoundingClientRect(),c=el.querySelector("button").getBoundingClientRect();return a.left<b.left&&b.right<=c.left+1&&c.width>=44&&c.height>=44})'))throw Error("Aplicativos: layout inválido "+width+" "+theme)
    }
  }
  await screenshot('dns-aplicativos-clean.png')
  await click('Filtro de conteúdo')
  await retry(()=>evalPage(`Boolean(document.querySelector('button[role=switch][aria-label="Bloquear Streaming de vídeo"]')) && !document.querySelector('button[role=switch][aria-label="Bloquear Streaming de vídeo"]').disabled`))
  await evalPage(`document.querySelector('button[role=switch][aria-label="Bloquear Streaming de vídeo"]').click()`)
  await retry(()=>evalPage(`document.querySelector('button[role=switch][aria-label="Bloquear Streaming de vídeo"]')?.getAttribute("aria-checked")==="true"`))
  await retry(()=>evalPage(`document.querySelector('button[role=switch][aria-label="Bloquear Conteúdo adulto"]')?.disabled===false`))
  if(!await evalPage('document.documentElement.scrollWidth <= innerWidth'))throw Error('Filtro excedeu viewport')
  await retry(()=>evalPage('document.querySelectorAll(".category-toggle-row").length >= 20 && !document.querySelector(".category-toggle-row select")'))
  await retry(()=>evalPage(`document.querySelector('button[role=switch][aria-label="Bloquear Malware"]')?.disabled===true`))
  await screenshot('dns-filtro-clean.png')
  await click('Domínios')
  await retry(()=>evalPage('document.querySelectorAll(".dns-domain-row").length===2'))
  await evalPage(`document.querySelector('button[aria-label="Liberar domínio cache.example.org"]').click()`)
  await retry(()=>evalPage(`document.querySelector('button[aria-label="Liberar domínio cache.example.org"]').disabled && document.querySelector('button[aria-label="Liberar domínio cache.example.org"]').innerText.includes("Regra de liberação")`))
  await click('Log')
  await retry(()=>evalPage('document.querySelectorAll(".dns-log-row").length===100'))
  await click('Bloqueados')
  await retry(()=>evalPage('document.querySelectorAll(".dns-log-row").length===50 && [...document.querySelectorAll(".dns-log-decision")].every(el=>el.innerText==="Bloqueado")'))
  await evalPage(`document.querySelector('.dns-log-row button[aria-label="Liberar domínio www.youtube.com"]').click()`)
  await retry(()=>evalPage(`document.querySelector('.dns-log-row button[aria-label="Liberar domínio www.youtube.com"]').disabled && !document.querySelector('.dns-log-row button[aria-label="Bloquear domínio www.youtube.com"]').disabled && document.querySelector(".dns-log-decision").innerText==="Bloqueado"`))
  await evalPage(`document.querySelector('.dns-log-row button[aria-label="Bloquear domínio www.youtube.com"]').click()`)
  await retry(()=>evalPage(`document.querySelector('.dns-log-row button[aria-label="Bloquear domínio www.youtube.com"]').disabled && !document.querySelector('.dns-log-row button[aria-label="Liberar domínio www.youtube.com"]').disabled`))
  await click('Permitidos')
  await retry(()=>evalPage('document.querySelectorAll(".dns-log-row").length===100 && [...document.querySelectorAll(".dns-log-decision")].every(el=>el.innerText==="Permitido")'))
  await click('Próxima')
  await retry(()=>evalPage('document.querySelector(".dns-log").innerText.includes("Página 2") && document.querySelectorAll(".dns-log-row").length===100'))
  await click('Anterior')
  await retry(()=>evalPage('document.querySelector(".dns-log").innerText.includes("Página 1") && document.querySelectorAll(".dns-log-row").length===100'))
  await send('Emulation.setDeviceMetricsOverride',{width:320,height:844,deviceScaleFactor:1,mobile:true})
  await retry(()=>evalPage('document.documentElement.scrollWidth<=innerWidth'))
  await screenshot('dns-log-mobile.png')
  await send('Emulation.setDeviceMetricsOverride',{width:1280,height:800,deviceScaleFactor:1,mobile:false})

  await click('Regras manuais')
  await retry(()=>evalPage('document.querySelector(".dns-manual-rules").innerText.includes("cache.example.org")'))
  await click('Bloqueados')
  await retry(()=>evalPage('document.querySelector(".dns-manual-rules").innerText.includes("www.youtube.com")'))
  await evalPage(`[...document.querySelectorAll(".dns-manual-rules .dns-domain-row")].find(el=>el.innerText.includes("www.youtube.com")).querySelector("button").click()`)
  await retry(()=>evalPage('document.querySelector(".dns-manual-rules form input").value==="www.youtube.com"'))
  await evalPage(`{const el=document.querySelector(".dns-manual-rules form input");Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,"value").set.call(el,"edited.example.org");el.dispatchEvent(new Event("input",{bubbles:true}));}`)
  await click('Salvar')
  await retry(()=>evalPage('document.querySelector(".dns-manual-rules").innerText.includes("edited.example.org") && !document.querySelector(".dns-manual-rules").innerText.includes("www.youtube.com")'))
  await screenshot('r25-manual-rules.png')
  await evalPage(`{window.r25Confirm=window.confirm;window.confirm=()=>true;[...document.querySelectorAll(".dns-manual-rules .dns-domain-row")].find(el=>el.innerText.includes("edited.example.org")).querySelectorAll("button")[1].click()}`)
  await retry(()=>evalPage('!document.querySelector(".dns-manual-rules").innerText.includes("edited.example.org")'))
  await evalPage('window.confirm=window.r25Confirm;delete window.r25Confirm')
  await click('Listas externas')
  await retry(()=>evalPage('document.body.innerText.includes("HaGeZi NSFW")'))
  await click('Listas e políticas')
  await retry(()=>evalPage('document.body.innerText.includes("Dry Run")'))
  await screenshot('dns-politicas.png')
  await click('Horários')
  await retry(()=>evalPage('Boolean(document.querySelector("input[name=profile]"))'))
  await evalPage(`{const f=document.querySelector('input[name=profile]').form;f.elements.profile.value='Semana de teste';f.elements.start.value='22:00';f.elements.end.value='06:00';f.querySelector('input[name=day][value="1"]').checked=true;f.requestSubmit()}`)
  await retry(()=>evalPage('document.querySelector(".week-grid").innerText.includes("Semana de teste")'))
  await click('Associar perfil')
  await retry(()=>evalPage('document.body.innerText.includes("Desassociar")'))
  await click('Dashboard')
  await click('Horários')
  await retry(()=>evalPage('document.body.innerText.includes("Revisão 2") && document.body.innerText.includes("Desassociar")'))
  await retry(()=>evalPage('Boolean(navigator.serviceWorker.controller)'))
  for(const width of [320,360,390,430,768,1024,1366,1920]){
    await send('Emulation.setDeviceMetricsOverride',{width,height:width<600?844:900,deviceScaleFactor:1,mobile:width<600})
    await click('Dashboard')
    await retry(()=>evalPage('Boolean(document.querySelector(".distribution svg"))'))
    if(!await evalPage('document.documentElement.scrollWidth <= innerWidth'))throw Error('Dashboard excedeu '+width)
    await retry(()=>evalPage('document.querySelectorAll(".category-legend-item").length===6'))
    for(const theme of ['light','dark']){
      await evalPage(`document.querySelector('.compact-theme').click()`)
      await click(theme==='light'?'Claro':'Escuro')
      await retry(()=>evalPage('document.documentElement.dataset.theme==='+JSON.stringify(theme)))
      if(!await evalPage(`(()=>{const card=document.querySelector('.dns-category-chart').getBoundingClientRect(),chart=document.querySelector('.category-donut').getBoundingClientRect(),legend=document.querySelector('.category-legend').getBoundingClientRect();return chart.width>=218&&chart.width<=261&&Math.abs(chart.left+chart.width/2-card.left-card.width/2)<2&&legend.top>=chart.bottom&&legend.left>=card.left&&legend.right<=card.right&&document.documentElement.scrollWidth<=innerWidth&&!document.querySelector('.category-detail')})()`))throw Error('Layout do gráfico inválido '+width+' '+theme)
    }

    if(!evidenceDir||![390,768,1366].includes(width))continue
    for(const theme of ['light','dark']){
      await evalPage(`document.querySelector('.compact-theme').click()`)
      await click(theme==='light'?'Claro':'Escuro')
      for(const [slug,label] of [['dashboard','Dashboard'],['inventario','Dispositivos'],['acesso','Controle de acesso'],['horarios','Horários'],['dns','Filtro DNS'],['banda','Monitor de tráfego'],['config','Configurações']]){
        await click(label)
        await retry(()=>evalPage('document.querySelector("h1")?.innerText==='+JSON.stringify(label)))
        if(slug==='inventario'||slug==='acesso')await retry(()=>evalPage('document.body.innerText.includes("Notebook de laboratório")'))
        if(slug==='acesso'){await click('Notebook de laboratório');await retry(()=>evalPage('Boolean(document.querySelector(".access-preview form"))'))}
        await screenshot(width+'-'+theme+'-'+slug+'.png')
      }
      if(width===390){await evalPage('document.querySelector(".dock button:last-child").click()');await screenshot(width+'-'+theme+'-mais.png');await evalPage('document.querySelector(".dock button:last-child").click()')}
      if(width===1366){await click('Dashboard');await evalPage('document.querySelector(".collapse").click()');await screenshot(width+'-'+theme+'-compacto.png');await evalPage('document.querySelector(".collapse").click()')}
    }
  }
  const privateCache=await evalPage("caches.keys().then(async keys=>(await Promise.all(keys.map(async k=>(await (await caches.open(k)).keys()).map(r=>new URL(r.url).pathname)))).flat().some(p=>p.startsWith('/api/')))")
  if(privateCache)throw Error('API no cache PWA')
  await send('Network.enable')
  const connection={latency:0,downloadThroughput:-1,uploadThroughput:-1}
  await send('Network.emulateNetworkConditions',{...connection,offline:true})
  await retry(()=>evalPage('document.body.innerText.includes("Portal indisponível")'))
  if(await evalPage('Boolean(document.querySelector(".device-detail"))'))throw Error('Ficha privada offline')
  await send('Network.emulateNetworkConditions',{...connection,offline:false})
  await retry(()=>evalPage('Boolean(document.querySelector(".workspace"))'))
  await send('Emulation.setDeviceMetricsOverride',{width:390,height:844,deviceScaleFactor:1,mobile:true})
  await evalPage(`document.querySelector('button[aria-label="Encerrar sessão"]').click()`)
  await retry(()=>evalPage('Boolean(document.querySelector("input[name=password]"))'))
  await screenshot('390-login.png')
  await send('Page.reload')
  await retry(()=>evalPage('Boolean(document.querySelector("input[name=password]"))'))
  // Gracefully close Chromium before deleting the disposable profile.
  await Promise.race([send('Browser.close').catch(()=>{}),sleep(2000)])
  ws.close()
  console.log('Chrome: marca, primeiro acesso, cartões, tabela, edição persistente, Dry Run, tema escuro e viewport móvel verificados.')
} finally {
  await Promise.all([stopProcess(chrome), stopProcess(app)])
  await sleep(750)
  rmSync(root, { recursive: true, force: true, maxRetries: 12, retryDelay: 250 })
}
