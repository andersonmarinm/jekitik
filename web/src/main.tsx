import {ReleaseCenter,useReleaseStatus,productVersion,technicalRevision} from './release-update'
import { Overview, Install, Update } from './mobile'
import {Schedules} from './schedules'
import { useEffect, useState, type FormEvent } from 'react'
import { ArrowUpCircle, Activity, ArrowRight, CalendarClock, Gauge, LayoutDashboard, ListFilter, LockKeyhole, LogOut, Menu, MonitorSmartphone, Moon, Router, ShieldBan, Sun, X } from 'lucide-react'
import { createRoot } from 'react-dom/client'
import '@fontsource-variable/inter'
import logo from './assets/jekitik-logo.png'
import itBlack from './assets/itexpert-black.webp?no-inline'
import itWhite from './assets/itexpert-white.webp?no-inline'
import { Protections } from './protections'
import { Sync } from './sync'
import { Interfaces } from './interfaces'
import {InventoryWizard,InventoryNotice} from './inventory-setup'
import { Devices } from './devices'
import {Onboarding} from './onboarding'
import {DNS} from './dns'
import {WANPanel} from './dashboard-metrics'
import './style.css'

const modules = [
  { name: 'Dashboard', icon: LayoutDashboard, color: 'blue', description: 'Estado dos serviços e diagnóstico do roteador.' },
  { name: 'Dispositivos', icon: MonitorSmartphone, color: 'green', description: 'Descoberta e identificação de dispositivos na rede.' },
  { name: 'Controle de acesso', icon: ShieldBan, color: 'red', description: 'Políticas de bloqueio e liberação de internet.' },
  { name: 'Horários', icon: CalendarClock, color: 'yellow', description: 'Programação semanal de acesso à internet.' },
  { name: 'Filtro DNS', icon: ListFilter, color: 'purple', description: 'Categorias, listas externas e exceções de domínio.' },
  { name: 'Monitor de tráfego', icon: Gauge, color: 'teal', description: 'Acompanhe o tráfego, o consumo e as interfaces WAN.' },
  { name: 'Configurações', icon: Router, color: 'blue', description: 'Selecione as interfaces para descoberta de dispositivos.' },
  { name: 'Atualização', icon: ArrowUpCircle, color: 'green', description: 'Verifique novas versões e prepare a atualização do JekiTik.' },
]

type Session = { username: string; setup: boolean; setupEnabled: boolean; routerConfigured?:boolean; onboardingRequired?:boolean; inventorySetupRequired?:boolean }
type RouterStatus = { status: 'connected' | 'unconfigured'; resource?: Record<string, string>; protocol?:string }
type Theme = 'auto' | 'light' | 'dark'

async function api<T>(path: string, payload?: object): Promise<T> {
  const response = await fetch('/api/' + path, payload ? {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload), signal:AbortSignal.timeout(15000),
  } : {cache:"no-store",signal:AbortSignal.timeout(15000)})
  if(response.status===401 && path!=='login')window.dispatchEvent(new Event('session-expired'))
  const data = await response.json()
  if (!response.ok) throw Object.assign(new Error(data.error ?? 'Não foi possível concluir a operação.'), {checks:data.checks})
  return data
}

function Brand() {
  return <div className="brand">
    <img src={logo} alt="JekiTik" width={2138} height={735} />
    <small>Smart Network Control</small>
  </div>
}

function ITExpertFooter({variant}:{variant:'menu'|'login'}){
 return <div className={'itexpert-footer itexpert-'+variant} aria-label="IT Expert">
   {variant==='login'&&<span className="itexpert-line" aria-hidden="true"/>}
   <span className="itexpert-mark"><img className="itexpert-black" src={itBlack} alt="IT Expert" width={144} height={35}/><img className="itexpert-white" src={itWhite} alt="IT Expert" width={144} height={35}/></span>
   {variant==='login'&&<span className="itexpert-line" aria-hidden="true"/>}
 </div>
}

function Access({ session, onLogin }: { session: Session; onLogin: (name: string) => void }) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [visible, setVisible] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const data = Object.fromEntries(new FormData(event.currentTarget))
      const result = await api<{ username: string }>(session.setup ? 'setup' : 'login', data)
      onLogin(result.username)
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Falha de comunicação.')
    } finally {
      setBusy(false)
    }
  }
  return <main className="entry">
    <section className="login-card">
      <Brand />
      <div className="entry-heading"><LockKeyhole size={23} /><h1>{session.setup ? 'Primeiro acesso' : 'Entrar no Jekitik'}</h1>
        <p>{session.setup ? 'Crie a conta de administrador desta instalação.' : 'Acesse o painel de controle da sua rede.'}</p>
      </div>
      {session.setup && !session.setupEnabled ? <p role="status" className="notice">Defina JEKITIK_SETUP_TOKEN no servidor para iniciar a instalação.</p> :
        <form onSubmit={submit}>
          <label>Usuário<input name="username" required minLength={3} maxLength={64} autoComplete="username" /></label>
          <label>Senha<input name="password" type={visible ? 'text' : 'password'} required minLength={12} maxLength={256} autoComplete={session.setup ? 'new-password' : 'current-password'} /></label>
          <label className="checkbox"><input type="checkbox" checked={visible} onChange={event => setVisible(event.target.checked)} /> Mostrar senha</label>
          {session.setup && <label>Token de instalação<input name="token" type="password" required autoComplete="off" /><small className="setup-help">No MikroTik Apps, procure o segredo bootstrap nos arquivos da instalação. Na instalação manual, use o token definido pelo administrador. Não compartilhe este valor.</small></label>}
          {error && <p className="error" role="alert">{error}</p>}
          <button className="primary" disabled={busy}>{busy ? 'Aguarde…' : session.setup ? 'Criar administrador' : 'Entrar'}<ArrowRight size={17} /></button>
        </form>}
      <div className="login-signature"><p>© 2026 — JekiTik · IT Expert</p><p>Versão {productVersion}</p><ITExpertFooter variant="login"/></div>
    </section>
  </main>
}

function Dashboard() {
  const [router, setRouter] = useState<RouterStatus>()
  const [status, setStatus] = useState('Aguardando diagnóstico')
  const [busy, setBusy] = useState(false)
  async function diagnose() {
    setBusy(true)
    setRouter(undefined)
    setStatus('Consultando o RouterOS…')
    try {
      const result = await api<RouterStatus>('router')
      setRouter(result)
      setStatus(result.status === 'connected' ? 'Conectado' : 'Integração não configurada')
    } catch (failure) {
      setStatus(failure instanceof Error ? failure.message : 'Falha de comunicação.')
    } finally {
      setBusy(false)
    }
  }
  const resource = router?.resource
  return <>
    <div className="summary">
      <article className="card stat"><span className="tile green"><Activity size={20} /></span><div><span>Jekitik</span><strong>Operacional</strong></div></article>
      <article className="card stat"><span className="tile blue"><Router size={20} /></span><div><span>MikroTik</span><strong aria-live="polite">{status}</strong></div></article>
      <article className="card stat"><span className="tile teal"><Gauge size={20} /></span><div><span>Equipamento conectado</span><strong>{resource?.["board-name"]||"Não consultado"}</strong></div></article>
    </div>
    <section className="card diagnostic">
      <div className="card-heading"><span className="tile blue"><Router size={22} /></span><div><h2>Diagnóstico do RouterOS</h2><p>Consulte os recursos do roteador pelo transporte configurado.</p></div></div>
      {resource ? <dl>{[
        ['Protocolo',router?.protocol?.toUpperCase()], ['Modelo', resource['board-name']], ['Arquitetura', resource['architecture-name']], ['RouterOS', resource.version],
        ['CPU', resource.cpu], ['Carga da CPU', resource['cpu-load'] ? resource['cpu-load'] + '%' : undefined],
        ['Tempo de atividade', resource.uptime],
      ].map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value || 'Indisponível'}</dd></div>)}</dl> :
        <p className="notice">{router?.status === 'unconfigured' ? 'Configure a conexão MikroTik no primeiro acesso HTTPS.' : 'O diagnóstico consulta somente informações do equipamento.'}</p>}
      <button type="button" className="primary" disabled={busy} onClick={diagnose}>{busy ? 'Consultando…' : 'Testar conexão'} <ArrowRight size={17} /></button>
    </section>
  </>
}

function Footer() {
  return <footer>© 2026 — Jekitik {productVersion}</footer>
}

function App() {
  const [session, setSession] = useState<Session>()
  const [failure, setFailure] = useState('')
  const [initialDevice,initDevice]=useState('')
  const [initialSSID,initSSID]=useState('')
 const [initialCategory,initCategory]=useState('')
  const [compact, setCompact]=useState(false)
  const [down,setDown]=useState(false)
  const [active, setActive] = useState(0)
  const [open, setOpen] = useState(false)
  const release=useReleaseStatus(api,!!session?.username&&!down)
  const [theme, setTheme] = useState<Theme>(() => {
    const stored = localStorage.getItem('jekitik-theme')
    return stored === 'light' || stored === 'dark' ? stored : 'auto'
  })
  useEffect(() => {
    let live=true,seq=0
    const check=async()=>{const n=++seq;try{const r=await fetch('/api/session',{cache:'no-store',signal:AbortSignal.timeout(6000)});if(!r.ok)throw Error();const v=await r.json();if(live&&n===seq){setSession(v);setDown(false)}}catch{if(live&&n===seq)setDown(true)}}
    const offline=()=>{seq++;setDown(true)}
    const expired=()=>{setSession(s=>s&&({...s,username:''}));setActive(0)}
    void check();const timer=setInterval(check,15000);window.addEventListener('online',check);window.addEventListener('offline',offline);window.addEventListener('pageshow',check);window.addEventListener('session-expired',expired)
    return()=>{live=false;clearInterval(timer);window.removeEventListener('online',check);window.removeEventListener('offline',offline);window.removeEventListener('pageshow',check);window.removeEventListener('session-expired',expired)}
  }, [])
  useEffect(() => {
    document.documentElement.dataset.theme = theme
    localStorage.setItem('jekitik-theme', theme)
  }, [theme])
  async function logout() {
    try {
      await api('logout', {})
      setSession(previous => previous && { ...previous, username: '' })
      setActive(0)
      setFailure('')
    } catch {
      setFailure('Não foi possível encerrar a sessão.')
    }
  }
  if(down)return <main className="entry"><Brand/><h1>Portal indisponível</h1><p>Confira a rede e a confiança no certificado HTTPS do portal.</p><button onClick={()=>location.reload()}>Reconectar</button></main>
  if (!session) return <main className="entry"><p role="status">{failure || 'Carregando Jekitik…'}</p></main>
  if (!session.username) return <Access session={session} onLogin={()=>{void api<Session>("session").then(setSession).catch(()=>setFailure("Não foi possível carregar a sessão. Tente novamente."))}} />
  if(session.onboardingRequired && !session.routerConfigured)return <main className="entry"><Brand/><Onboarding request={api} logout={logout} done={()=>{setSession(s=>s&&({...s,routerConfigured:true,onboardingRequired:false,inventorySetupRequired:true}));setActive(0)}}/><Footer/></main>
  if(session.routerConfigured&&session.inventorySetupRequired)return <main className="entry"><Brand/><InventoryWizard request={api} logout={logout} done={()=>{setSession(s=>s&&({...s,inventorySetupRequired:false}));setActive(0)}}/><Footer/></main>
  const current = modules[active]
  const CurrentIcon = current.icon
  return <div className={compact?"shell compact":"shell"}>
    <aside id="navigation" className={open ? 'side open' : 'side'}>
      <Brand />
      <div className="sidebar-compact-mark" role="img" aria-label="JekiTik">
        <img src="/icons/jekitik-192.png" alt="" width={52} height={52}/>
        <span aria-hidden="true"><b>J</b><b>Tik</b></span>
      </div>
      <nav aria-label="Módulos principais">{modules.slice(0,7).map(({ name, icon: Icon, color }, index) =>
        <button type="button" title={name} aria-label={name} key={name} aria-current={active === index ? 'page' : undefined} onClick={() => { initDevice('');initSSID('');initCategory('');setActive(index); setOpen(false) }}>
          <span className={'tile ' + color}><Icon size={18} /></span><span className="nav-label">{name}</span>
        </button>)}<div className="release-nav"><button type="button" aria-label={release.status?.State==='available'?'Nova versão disponível':'Atualizações do JekiTik'} title={release.status?.State==='available'?'Nova versão disponível':'Atualizações do JekiTik'} data-available={release.status?.State==='available'} aria-current={active===7?'page':undefined} onClick={()=>{setActive(7);setOpen(false);window.scrollTo(0,0)}}><span className="tile green"><ArrowUpCircle size={18}/></span><span className="nav-label release-nav-label">{release.status?.State==='available'?'Nova versão disponível':'Atualizações'}</span></button></div></nav>
      <ITExpertFooter variant="menu"/>
    </aside>
    <div className="workspace">
      <header>
        <img className="compact-brand" src="/icons/jekitik-32.png" width={32} height={32} alt="JekiTik" />
        <button className="icon mobile" type="button" aria-label={open ? 'Fechar menu' : 'Abrir menu'} aria-expanded={open} aria-controls="navigation" onClick={() => setOpen(!open)}>{open ? <X size={20} /> : <Menu size={20} />}</button>
        <button className="icon collapse" aria-label="Alternar menu compacto" aria-pressed={compact} onClick={()=>setCompact(!compact)}><Menu size={18}/></button><div className="breadcrumb">Jekitik <span>/</span> {current.name}</div>
        <div className="actions">
          {theme === 'dark' ? <Moon size={16} /> : <Sun size={16} />}
          <select aria-label="Tema" value={theme} onChange={event => setTheme(event.target.value as Theme)}>
            <option value="auto">Automático</option><option value="light">Claro</option><option value="dark">Escuro</option>
          </select>
          <span className="avatar" title={session.username}>{session.username.slice(0, 2).toUpperCase()}</span>
          <button className="icon" title="Sair" aria-label="Encerrar sessão" type="button" onClick={logout}><LogOut size={18} /></button>
        </div>
      </header>
      <main className="content">
        <div className="title"><span className={'tile ' + current.color}><CurrentIcon size={26} /></span><div><h1>{current.name}</h1><p>{current.description}</p></div></div>
        {failure && <p role="alert" className="error">{failure}</p>}
        {active === 0 ? <><InventoryNotice request={api} configure={()=>{setActive(6);window.scrollTo(0,0)}}/><Overview load={api} openWAN={()=>{setActive(5);window.scrollTo(0,0)}} openCategory={c=>{initCategory(c);setActive(4);window.scrollTo(0,0)}} open={id=>{initSSID('');initDevice(id);setActive(1)}} openSSID={ssid=>{initDevice('');initSSID(ssid);setActive(1);window.scrollTo(0,0)}}/><Dashboard /><Sync request={api} /></> : (active === 1 || active === 2) ? <Devices initial={initialDevice} initialSSID={initialSSID} key={active+'-'+initialSSID} request={api} /> : active === 3 ? <Schedules request={api}/> : active === 6 ? <><Interfaces request={api} /><Protections request={api} /><details><summary>Conexão MikroTik</summary><Onboarding request={api} done={()=>{}} logout={logout} editing/></details><Install/></> : active===7 ? <ReleaseCenter request={api} {...release}/> : active===4 ? <DNS request={api} initialCategory={initialCategory}/> : <WANPanel request={api} details/>}
      </main>
      <Footer />
      <nav className="dock" aria-label="Navegação rápida">{[0,1,2,4,6].map((v,i)=>{const Icon=i===4?Menu:modules[v].icon;return <button key={v} aria-current={(i===4?open||[3,5,6,7].includes(active):active===v)?'page':undefined} onClick={()=>{if(i===4)setOpen(!open);else{initDevice('');initSSID('');initCategory('');setActive(v);setOpen(false)}window.scrollTo(0,0)}}><Icon size={19}/>{['Início','Dispositivos','Acesso','DNS','Mais'][i]}</button>})}</nav>
    </div>
  </div>
}

createRoot(document.getElementById('root')!).render(<><Update/><App /></>)
