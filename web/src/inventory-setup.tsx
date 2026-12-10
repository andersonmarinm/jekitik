import {useTranslation,localizeMessage} from './i18n'
import {useCallback,useEffect,useRef,useState} from 'react'
import {TriangleAlert,Router,RefreshCw,CheckCircle} from 'lucide-react'
import {Interfaces} from './interfaces'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Setup={Required:boolean;Monitored:number;StartedAt:number;State:string;Found:number;WiFi:number}
type SyncStatus={monitored?:number;routerConfigured?:boolean;inProgress?:boolean;latest?:{State:string;Found:number;End:string}|null}
export function InventoryWizard({request,done,logout}:{request:Request;done:()=>void;logout:()=>void}){
 const {t,language}=useTranslation()
 const [status,setStatus]=useState<Setup>(),[busy,setBusy]=useState(false),[error,setError]=useState(''),[accept,setAccept]=useState(false)
 const generation=useRef(0),live=useRef(true),operating=useRef(false)
 const refresh=useCallback(async()=>{
  if(!live.current||operating.current)return
  const id=++generation.current
  try{const v=await request<Setup>('inventory/setup');if(live.current&&id===generation.current){setStatus(v);setError('')}}
  catch(e){if(live.current&&id===generation.current)setError(e instanceof Error?e.message:t('inventory.queryError'))}
 },[request])
 useEffect(()=>{live.current=true;void refresh();const t=setInterval(refresh,2500);return()=>{live.current=false;generation.current++;clearInterval(t)}},[refresh])
 useEffect(()=>{if(status&&!status.Required)done()},[status,done])
 useEffect(()=>{setAccept(false)},[status?.StartedAt,status?.State])
 async function action(Action:'start'|'finish'){
  if(operating.current)return
  operating.current=true;const id=++generation.current;setBusy(true);setError('')
  try{const v=await request<Setup>('inventory/setup',{Action,AcceptFailure:accept});if(live.current&&id===generation.current)setStatus(v)}
  catch(e){if(live.current&&id===generation.current)setError(e instanceof Error?e.message:t('inventory.prepareError'))}
  finally{if(id===generation.current){operating.current=false;setBusy(false)}}
 }
 const state=status?.State
 const failed=state==='partial'||state==='error'
 return <section className="card onboarding inventory-wizard">
  <div className="card-heading"><span className="tile blue"><Router/></span><div><h1>{t('inventory.configure')}</h1><p>{t('inventory.step')}</p></div></div>
  <p className="notice">{t('inventory.scope')}</p>
  <Interfaces request={request} initiallyExpanded onSelection={()=>{setAccept(false);void refresh()}}/>
  <p aria-live="polite">{status?status.Monitored+t('inventory.count'):t('inventory.query')}</p>
  {error&&<p className="error" role="alert">{localizeMessage(language,error)}</p>}
  {state==='waiting'&&<p role="status" className="notice">{t('inventory.wait')}</p>}
  {state==='connected'&&<div className="notice" role="status"><CheckCircle size={18}/> {t('inventory.complete')} {status?.Found} {t('inventory.found')} {status?.WiFi} {t('inventory.wifi')} {status?.Found===0?t('inventory.noDevices'):''}</div>}
  {failed&&<><p className="notice" role="alert">{state==='partial'?t('inventory.partial'):t('inventory.failed')} {t('inventory.retryHelp')}</p><label className="checkbox"><input type="checkbox" checked={accept} onChange={e=>setAccept(e.target.checked)}/> {t('inventory.accept')}</label></>}
  <div className="inventory-wizard-actions">
   <button className="primary" disabled={busy||!status?.Monitored||state==='waiting'} onClick={()=>void action('start')}><RefreshCw size={17}/> {failed?t('inventory.retry'):t('inventory.sync')}</button>
   <button disabled={busy||!(state==='connected'||(failed&&accept))} onClick={()=>void action('finish')}>{t('inventory.open')}</button>
  </div>
  <button className="icon" disabled={busy} onClick={logout}>{t('common.logout')}</button>
 </section>
}
export function InventoryNotice({request,configure}:{request:Request;configure:()=>void}){
 const {t,language}=useTranslation()
 const [status,setStatus]=useState<SyncStatus>(),[error,setError]=useState(false)
 useEffect(()=>{let active=true,running=false;async function load(){if(running||document.hidden)return;running=true;try{const v=await request<SyncStatus>('sync');if(active){setStatus(v);setError(false)}}catch{if(active)setError(true)}finally{running=false}}void load();const t=setInterval(load,10000);return()=>{active=false;clearInterval(t)}},[request])
 if(error)return <section className="card inventory-notice" role="status"><TriangleAlert/><div><strong>{t('inventory.statusUnavailable')}</strong><p>{t('inventory.stale')}</p></div></section>
 if(!status)return null
 const scope=status.monitored,latest=status.latest
 if(status.routerConfigured===false)return <section className="card inventory-notice"><TriangleAlert/><div><strong>{t('inventory.noRouter')}</strong><p>{t('inventory.configureFirst')}</p><button onClick={configure}>{t('inventory.configureConnection')}</button></div></section>
 if(scope===0)return <section className="card inventory-notice"><TriangleAlert/><div><strong>{t('inventory.notConfigured')}</strong><p>{t('inventory.selectInterfaces')}</p><button onClick={configure}>{t('inventory.configureInterfaces')}</button></div></section>
 if(status.inProgress||!latest||latest.State==='unconfigured')return <section className="card inventory-notice" role="status"><RefreshCw/><div><strong>{t('sync.title')}</strong><p>{t('inventory.awaiting')}</p></div></section>
 if(latest.State==='error'||latest.State==='partial')return <section className="card inventory-notice" role="status"><TriangleAlert/><div><strong>{latest.State==='partial'?t('inventory.partiallyUpdated'):t('inventory.syncFailure')}</strong><p>{t('inventory.sourcesUnavailable')}</p></div></section>
 if(latest.State==='connected'&&latest.Found===0)return <section className="card inventory-notice" role="status"><CheckCircle/><div><strong>{t('inventory.active')}</strong><p>{t('inventory.emptyLast')}</p><button onClick={configure}>{t('inventory.review')}</button></div></section>
 return null
}
