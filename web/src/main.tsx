import {Schedules} from './schedules'
import { useEffect, useState, type FormEvent } from 'react'
import { Activity, ArrowRight, CalendarClock, CircleHelp, Gauge, LayoutDashboard, ListFilter, LockKeyhole, LogOut, Menu, MonitorSmartphone, Moon, Router, ShieldBan, Sun, X } from 'lucide-react'
import { createRoot } from 'react-dom/client'
import '@fontsource-variable/inter'
import logo from './assets/jekitik-logo.png'
import { Protections } from './protections'
import { Sync } from './sync'
import { Interfaces } from './interfaces'
import { Devices } from './devices'
import './style.css'

const modules = [
  { name: 'Dashboard', icon: LayoutDashboard, color: 'blue', description: 'Estado dos serviços e diagnóstico do roteador.' },
  { name: 'Dispositivos', icon: MonitorSmartphone, color: 'green', description: 'Descoberta e identificação de dispositivos na rede.' },
  { name: 'Controle de acesso', icon: ShieldBan, color: 'red', description: 'Políticas de bloqueio e liberação de internet.' },
  { name: 'Horários', icon: CalendarClock, color: 'yellow', description: 'Programação semanal de acesso à internet.' },
  { name: 'Filtro DNS', icon: ListFilter, color: 'purple', description: 'Categorias, listas externas e exceções de domínio.' },
  { name: 'Controle de banda', icon: Gauge, color: 'teal', description: 'Consumo de rede e limites de velocidade.' },
  { name: 'Configurações', icon: Router, color: 'blue', description: 'Selecione as interfaces para descoberta de dispositivos.' },
]

type Session = { username: string; setup: boolean; setupEnabled: boolean }
type RouterStatus = { status: 'connected' | 'unconfigured'; resource?: Record<string, string> }
type Theme = 'auto' | 'light' | 'dark'

async function api<T>(path: string, payload?: object): Promise<T> {
  const response = await fetch('/api/' + path, payload && {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  const data = await response.json()
  if (!response.ok) throw new Error(data.error ?? 'Não foi possível concluir a operação.')
  return data
}

function Brand() {
  return <div className="brand">
    <img src={logo} alt="JekiTik" width={2138} height={735} />
    <small>Smart Network Control</small>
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
          {session.setup && <label>Token de instalação<input name="token" type="password" required autoComplete="off" /></label>}
          {error && <p className="error" role="alert">{error}</p>}
          <button className="primary" disabled={busy}>{busy ? 'Aguarde…' : session.setup ? 'Criar administrador' : 'Entrar'}<ArrowRight size={17} /></button>
        </form>}
    </section>
    <Footer />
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
      <article className="card stat"><span className="tile teal"><Gauge size={20} /></span><div><span>Plataforma de homologação</span><strong>RB5009 · ARM64</strong></div></article>
    </div>
    <section className="card diagnostic">
      <div className="card-heading"><span className="tile blue"><Router size={22} /></span><div><h2>Diagnóstico do RouterOS</h2><p>Consulte os recursos do roteador pela API segura.</p></div></div>
      {resource ? <dl>{[
        ['Modelo', resource['board-name']], ['Arquitetura', resource['architecture-name']], ['RouterOS', resource.version],
        ['CPU', resource.cpu], ['Carga da CPU', resource['cpu-load'] ? resource['cpu-load'] + '%' : undefined],
        ['Tempo de atividade', resource.uptime],
      ].map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value || 'Indisponível'}</dd></div>)}</dl> :
        <p className="notice">{router?.status === 'unconfigured' ? 'Defina as variáveis de integração no servidor para conectar um MikroTik.' : 'O diagnóstico consulta somente informações do equipamento.'}</p>}
      <button type="button" className="primary" disabled={busy} onClick={diagnose}>{busy ? 'Consultando…' : 'Testar conexão'} <ArrowRight size={17} /></button>
    </section>
  </>
}

function Footer() {
  return <footer>© 2026 — Jekitik V1.0 Beta1</footer>
}

function App() {
  const [session, setSession] = useState<Session>()
  const [failure, setFailure] = useState('')
  const [active, setActive] = useState(0)
  const [open, setOpen] = useState(false)
  const [theme, setTheme] = useState<Theme>(() => {
    const stored = localStorage.getItem('jekitik-theme')
    return stored === 'light' || stored === 'dark' ? stored : 'auto'
  })
  useEffect(() => {
    api<Session>('session').then(setSession).catch(() => setFailure('Não foi possível consultar a sessão.'))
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
  if (!session) return <main className="entry"><p role="status">{failure || 'Carregando Jekitik…'}</p></main>
  if (!session.username) return <Access session={session} onLogin={username => setSession({ ...session, username, setup: false })} />
  const current = modules[active]
  const CurrentIcon = current.icon
  return <div className="shell">
    <aside id="navigation" className={open ? 'side open' : 'side'}>
      <Brand />
      <nav aria-label="Módulos principais">{modules.map(({ name, icon: Icon, color }, index) =>
        <button type="button" key={name} aria-current={active === index ? 'page' : undefined} onClick={() => { setActive(index); setOpen(false) }}>
          <span className={'tile ' + color}><Icon size={18} /></span>{name}
        </button>)}</nav>
      <div className="side-bottom"><CircleHelp size={17} /> Jekitik V1.0 Beta1</div>
    </aside>
    <div className="workspace">
      <header>
        <img className="compact-brand" src="/icons/jekitik-32.png" width={32} height={32} alt="JekiTik" />
        <button className="icon mobile" type="button" aria-label={open ? 'Fechar menu' : 'Abrir menu'} aria-expanded={open} aria-controls="navigation" onClick={() => setOpen(!open)}>{open ? <X size={20} /> : <Menu size={20} />}</button>
        <div className="breadcrumb">Jekitik <span>/</span> {current.name}</div>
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
        {active === 0 ? <><Dashboard /><Sync request={api} /></> : (active === 1 || active === 2) ? <Devices key={active} request={api} /> : active === 3 ? <Schedules request={api}/> : active === 6 ? <><Interfaces request={api} /><Protections request={api} /></> : <section className="card pending"><h2>Em desenvolvimento</h2><p>Este módulo será disponibilizado na fase correspondente do projeto.</p></section>}
      </main>
      <Footer />
    </div>
  </div>
}

createRoot(document.getElementById('root')!).render(<App />)
