import type {DNSDetail} from './dashboard-metrics'
import {ReleaseCenter,useReleaseStatus,productVersion,technicalRevision} from './release-update'
import { Overview, Install, Update } from './mobile'
import {Schedules} from './schedules'
import { useEffect, useState, type FormEvent } from 'react'
import { ArrowUpCircle, Activity, ArrowRight, CalendarClock, Gauge, LayoutDashboard, ListFilter, LockKeyhole, LogOut, Menu, MonitorSmartphone, Monitor, ChevronDown, Check, Moon, Router, ShieldBan, Sun, X } from 'lucide-react'
import { createRoot } from 'react-dom/client'
import '@fontsource-variable/inter'
import logo from './assets/jekitik-logo.png'
import itBlack from './assets/itexpert-black.webp?no-inline'
import itWhite from './assets/itexpert-white.webp?no-inline'
import itCompact from './assets/lg-IT.webp?no-inline'
import { Protections } from './protections'
import { Sync } from './sync'
import { Interfaces } from './interfaces'
import {InventoryWizard,InventoryNotice} from './inventory-setup'
import { Devices } from './devices'
import {Onboarding} from './onboarding'
import {DNS} from './dns'
import {WANPanel} from './dashboard-metrics'
import { Language, detectLanguage, getLanguage, saveLanguage, labels } from './i18n/preferences'
import { translate, LanguageContext, apiErrorMessage, localizeMessage } from './i18n'
import './style.css'

const modules = [
  { name: 'dashboard', icon: LayoutDashboard, color: 'blue', description: 'dashboardDescription' },
  { name: 'devices', icon: MonitorSmartphone, color: 'green', description: 'devicesDescription' },
  { name: 'access', icon: ShieldBan, color: 'red', description: 'accessDescription' },
  { name: 'schedules', icon: CalendarClock, color: 'yellow', description: 'schedulesDescription' },
  { name: 'dns', icon: ListFilter, color: 'purple', description: 'dnsDescription' },
  { name: 'traffic', icon: Gauge, color: 'teal', description: 'trafficDescription' },
  { name: 'settings', icon: Router, color: 'blue', description: 'settingsDescription' },
  { name: 'updates', icon: ArrowUpCircle, color: 'green', description: 'updatesDescription' },
] as const

type Session = { language?:string; username: string; setup: boolean; setupEnabled: boolean; routerConfigured?:boolean; onboardingRequired?:boolean; inventorySetupRequired?:boolean }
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
  if (!response.ok) throw Object.assign(new Error(apiErrorMessage(data)), {checks:data.checks})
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
   {variant==='menu'&&<img className="itexpert-compact" src={itCompact} alt="IT Expert" width={888} height={876}/>}
   {variant==='login'&&<span className="itexpert-line" aria-hidden="true"/>}
 </div>
}

function Access({ session, onLogin, language }: { session: Session; onLogin: (name: string) => void; language:Language }) {
  const t=(key:Parameters<typeof translate>[1])=>translate(language,key)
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
      setError(failure instanceof Error ? failure.message : t('common.communicationError'))
    } finally {
      setBusy(false)
    }
  }
  return <main className="entry">
    <section className="login-card">
      <Brand />
      <div className="entry-heading"><LockKeyhole size={23} /><h1>{session.setup ? t('login.firstAccess') : t('login.signIn')}</h1>
        <p>{session.setup ? t('login.setupHelp') : t('login.signInHelp')}</p>
      </div>
      {session.setup && !session.setupEnabled ? <p role="status" className="notice">{t('login.setupRequired')}</p> :
        <form onSubmit={submit}>
          <label>{t('login.username')}<input name="username" required minLength={3} maxLength={64} autoComplete="username" /></label>
          <label>{t('login.password')}<input name="password" type={visible ? 'text' : 'password'} required minLength={12} maxLength={256} autoComplete={session.setup ? 'new-password' : 'current-password'} /></label>
          <label className="checkbox"><input type="checkbox" checked={visible} onChange={event => setVisible(event.target.checked)} /> {t('login.showPassword')}</label>
          {session.setup && <label>{t('login.token')}<input name="token" type="password" required autoComplete="off" /><small className="setup-help">{t('login.tokenHelp')}</small></label>}
          {error && <p className="error" role="alert">{localizeMessage(language,error)}</p>}
          <button className="primary" disabled={busy}>{busy ? t('common.wait') : session.setup ? t('login.createAdmin') : t('login.enter')}<ArrowRight size={17} /></button>
        </form>}
      <div className="login-signature"><p>© 2026 — JekiTik · IT Expert</p><p>{t('common.version')} {productVersion}</p><ITExpertFooter variant="login"/></div>
    </section>
  </main>
}

function Dashboard({language}:{language:Language}) {
  const t=(key:Parameters<typeof translate>[1])=>translate(language,key)
  const [router, setRouter] = useState<RouterStatus>()
  const [status, setStatus] = useState<Parameters<typeof translate>[1]>('dashboard.awaiting')
  const [diagnosticError,setDiagnosticError]=useState('')
  const [busy, setBusy] = useState(false)
  async function diagnose() {
    setBusy(true)
    setRouter(undefined)
    setDiagnosticError('')
    setStatus('dashboard.querying')
    try {
      const result = await api<RouterStatus>('router')
      setRouter(result)
      setStatus(result.status === 'connected' ? 'dashboard.connected' : 'dashboard.unconfigured')
    } catch (failure) {
      setStatus('common.communicationError');setDiagnosticError(failure instanceof Error?failure.message:'')
    } finally {
      setBusy(false)
    }
  }
  const resource = router?.resource
  return <>
    <div className="summary">
      <article className="card stat"><span className="tile green"><Activity size={20} /></span><div><span>Jekitik</span><strong>{t('dashboard.operational')}</strong></div></article>
      <article className="card stat"><span className="tile blue"><Router size={20} /></span><div><span>MikroTik</span><strong aria-live="polite">{diagnosticError?localizeMessage(language,diagnosticError):t(status)}</strong></div></article>
      <article className="card stat"><span className="tile teal"><Gauge size={20} /></span><div><span>{t('dashboard.equipment')}</span><strong>{resource?.["board-name"]||t('dashboard.notQueried')}</strong></div></article>
    </div>
    <section className="card diagnostic">
      <div className="card-heading"><span className="tile blue"><Router size={22} /></span><div><h2>{t('dashboard.diagnostics')}</h2><p>{t('dashboard.diagnosticsHelp')}</p></div></div>
      {resource ? <dl>{[
        [t('dashboard.protocol'),router?.protocol?.toUpperCase()], [t('dashboard.model'), resource['board-name']], [t('dashboard.arch'), resource['architecture-name']], ['RouterOS', resource.version],
        ['CPU', resource.cpu], [t('dashboard.cpuLoad'), resource['cpu-load'] ? resource['cpu-load'] + '%' : undefined],
        [t('dashboard.uptime'), resource.uptime],
      ].map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value || t('common.unavailable')}</dd></div>)}</dl> :
        <p className="notice">{router?.status === 'unconfigured' ? t('dashboard.configure') : t('dashboard.readOnly')}</p>}
      <button type="button" className="primary" disabled={busy} onClick={diagnose}>{busy ? t('common.querying') : t('dashboard.testConnection')} <ArrowRight size={17} /></button>
    </section>
  </>
}

function Footer() {
  return <footer>© 2026 — IT Expert · JekiTik {productVersion}</footer>
}

function App() {
  const [session, setSession] = useState<Session>()
  const [failure, setFailure] = useState('')
  const [initialDevice,initDevice]=useState('')
  const [initialSSID,initSSID]=useState('')
 const [initialCategory,initCategory]=useState('')
 const [initialDNSDetail,setInitialDNSDetail]=useState<DNSDetail>()
  const [compact, setCompact]=useState(false)
  const [down,setDown]=useState(false)
  const [active, setActive] = useState(0)
  const [open, setOpen] = useState(false)
  const release=useReleaseStatus(api,!!session?.username&&!down)
  const [language, setLanguage] = useState<Language>(()=>getLanguage())
  const [languageMenu,setLanguageMenu]=useState(false)
  const [themeMenu,setThemeMenu]=useState(false)
  const [languageError,setLanguageError]=useState('')
  const [savingLanguage,setSavingLanguage]=useState(false)
  useEffect(()=>{
    const stored=session?.language
    setLanguage(stored==='auto'?detectLanguage():stored==='pt-BR'||stored==='en'||stored==='es'?stored:getLanguage(session?.username))
  },[session?.username,session?.language])
  useEffect(()=>{document.documentElement.lang=language},[language])
  const words=labels[language]
  const t=(key:Parameters<typeof translate>[1])=>translate(language,key)
  async function chooseLanguage(value:Language|'auto'){
    setLanguageMenu(false)
    if(savingLanguage)return
    setSavingLanguage(true)
    setLanguageError('')
    try{
      if(session?.username){
        const result=await api<{language:string}>('preferences/language',{language:value})
        setSession(old=>old&&({...old,language:result.language}))
      }
      saveLanguage(value,session?.username)
      setLanguage(value==='auto'?detectLanguage():value)
    }catch{setLanguageError(words.saveError)}
    finally{setSavingLanguage(false)}
  }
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
      setFailure(t('logoutError'))
    }
  }
  const render=(content:React.ReactNode)=><LanguageContext.Provider value={language}><Update/>{content}</LanguageContext.Provider>
  if(down)return render(<main className="entry"><Brand/><h1>{t('offline')}</h1><p>{t('offlineHelp')}</p><button onClick={()=>location.reload()}>{t('reconnect')}</button></main>)
  if (!session) return render(<main className="entry"><p role="status">{failure?localizeMessage(language,failure):t('loading')}</p></main>)
  if (!session.username) return render(<Access session={session} language={language} onLogin={()=>{void api<Session>("session").then(setSession).catch(()=>setFailure(t('sessionError')))}} />)
  if(session.onboardingRequired && !session.routerConfigured)return render(<main className="entry"><Brand/><Onboarding request={api} logout={logout} done={()=>{setSession(s=>s&&({...s,routerConfigured:true,onboardingRequired:false,inventorySetupRequired:true}));setActive(0)}}/><Footer/></main>)
  if(session.routerConfigured&&session.inventorySetupRequired)return render(<main className="entry"><Brand/><InventoryWizard request={api} logout={logout} done={()=>{setSession(s=>s&&({...s,inventorySetupRequired:false}));setActive(0)}}/><Footer/></main>)
  const current = modules[active]
  const CurrentIcon = current.icon
  return render(<div className={compact?"shell compact":"shell"}>
    <aside id="navigation" className={open ? 'side open' : 'side'}>
      <Brand />
      <div className="sidebar-compact-mark" role="img" aria-label="JekiTik">
        <img src="/icons/jekitik-192.png" alt="" width={52} height={52}/>
        <span aria-hidden="true"><b>J</b><b>Tik</b></span>
      </div>
      <nav aria-label={t('mainModules')}>{modules.slice(0,7).map(({ name, icon: Icon, color }, index) =>
        <button type="button" title={t(name)} aria-label={t(name)} key={name} aria-current={active === index ? 'page' : undefined} onClick={() => { initDevice('');initSSID('');initCategory('');setInitialDNSDetail(undefined);setActive(index); setOpen(false) }}>
          <span className={'tile ' + color}><Icon size={18} /></span><span className="nav-label">{t(name)}</span>
        </button>)}<div className="release-nav"><button type="button" aria-label={release.status?.State==='available'?t('newVersion'):t('jekitikUpdates')} title={release.status?.State==='available'?t('newVersion'):t('jekitikUpdates')} data-available={release.status?.State==='available'} aria-current={active===7?'page':undefined} onClick={()=>{setActive(7);setOpen(false);window.scrollTo(0,0)}}><span className="tile green"><ArrowUpCircle size={18}/></span><span className="nav-label release-nav-label">{release.status?.State==='available'?t('newVersion'):t('updatesPlural')}</span></button></div></nav>
      <ITExpertFooter variant="menu"/>
    </aside>
    <div className="workspace">
      <header>
        <img className="compact-brand" src="/icons/jekitik-32.png" width={32} height={32} alt="JekiTik" />
        <button className="icon mobile" type="button" aria-label={open ? t('closeMenu') : t('openMenu')} aria-expanded={open} aria-controls="navigation" onClick={() => setOpen(!open)}>{open ? <X size={20} /> : <Menu size={20} />}</button>
        <button className="icon collapse" aria-label={t('compactMenu')} aria-pressed={compact} onClick={()=>setCompact(!compact)}><Menu size={18}/></button><div className="breadcrumb">Jekitik <span>/</span> {t(current.name)}</div>
        <div className="actions">
          <div className="header-picker" onKeyDown={e=>{if(e.key==='Escape')setThemeMenu(false)}} onBlur={e=>{if(!e.currentTarget.contains(e.relatedTarget))setThemeMenu(false)}}>
            <button type="button" className="icon compact-theme" aria-label={words.theme} title={words.theme} aria-expanded={themeMenu} onClick={()=>{setThemeMenu(!themeMenu);setLanguageMenu(false)}}><Sun size={16}/></button>
            {themeMenu&&<div className="header-options">{(['light','dark','auto'] as const).map(value=>{const Icon=value==='light'?Sun:value==='dark'?Moon:Monitor;return <button type="button" key={value} aria-pressed={theme===value} onClick={()=>{setTheme(value);setThemeMenu(false)}}><Icon size={16}/>{words[value]}{theme===value&&<Check size={14}/>}</button>})}</div>}
          </div>
          <div className="header-picker" onKeyDown={e=>{if(e.key==='Escape')setLanguageMenu(false)}} onBlur={e=>{if(!e.currentTarget.contains(e.relatedTarget))setLanguageMenu(false)}}>
            <button type="button" className="icon compact-language" disabled={savingLanguage} aria-label={words.language} title={words.language} aria-expanded={languageMenu} onClick={()=>{setLanguageMenu(!languageMenu);setThemeMenu(false)}}>{language.slice(0,2).toUpperCase()}<ChevronDown size={10}/></button>
            {languageMenu&&<div className="header-options">{(['pt-BR','en','es'] as const).map(value=><button type="button" key={value} aria-pressed={language===value} onClick={()=>chooseLanguage(value)}>{labels[value].name}{language===value&&<Check size={14}/>}</button>)}<button type="button" onClick={()=>chooseLanguage('auto')}>{words.auto}</button></div>}
          </div>
          <span className="avatar" title={session.username}>{session.username.slice(0, 2).toUpperCase()}</span>
          <button className="icon" title={words.logout} aria-label={words.logout} type="button" onClick={logout}><LogOut size={18} /></button>
        </div>
      </header>
      <main className="content">
        <div className="title"><span className={'tile ' + current.color}><CurrentIcon size={26} /></span><div><h1>{t(current.name)}</h1><p>{t(current.description)}</p></div></div>
        {(failure||languageError) && <p role="alert" className="error">{localizeMessage(language,failure||languageError)}</p>}
        {active === 0 ? <><InventoryNotice request={api} configure={()=>{setActive(6);window.scrollTo(0,0)}}/><Overview load={api} openWAN={()=>{setActive(5);window.scrollTo(0,0)}} openDetail={detail=>{initCategory('');setInitialDNSDetail(detail);setActive(4);window.scrollTo(0,0)}} openCategory={c=>{setInitialDNSDetail(undefined);initCategory(c);setActive(4);window.scrollTo(0,0)}} open={id=>{initSSID('');initDevice(id);setActive(1)}} openSSID={ssid=>{initDevice('');initSSID(ssid);setActive(1);window.scrollTo(0,0)}}/><Dashboard language={language}/><Sync request={api} /></> : (active === 1 || active === 2) ? <Devices initial={initialDevice} initialSSID={initialSSID} key={active+'-'+initialSSID} request={api} /> : active === 3 ? <Schedules request={api}/> : active === 6 ? <><Interfaces request={api} /><Protections request={api} /><details><summary>{t('routerConnection')}</summary><Onboarding request={api} done={()=>{}} logout={logout} editing/></details><Install/></> : active===7 ? <ReleaseCenter request={api} {...release}/> : active===4 ? <DNS request={api} initialCategory={initialCategory} initialDetail={initialDNSDetail}/> : <WANPanel request={api} details/>}
      </main>
      <Footer />
      <nav className="dock" aria-label={t('quickNav')}>{[0,1,2,4,6].map((v,i)=>{const Icon=i===4?Menu:modules[v].icon;return <button key={v} aria-current={(i===4?open||[3,5,6,7].includes(active):active===v)?'page':undefined} onClick={()=>{if(i===4)setOpen(!open);else{initDevice('');initSSID('');initCategory('');setInitialDNSDetail(undefined);setActive(v);setOpen(false)}window.scrollTo(0,0)}}><Icon size={19}/>{[t('home'),t('devices'),t('accessShort'),'DNS',t('more')][i]}</button>})}</nav>
    </div>
  </div>)
}

createRoot(document.getElementById('root')!).render(<App/>)
