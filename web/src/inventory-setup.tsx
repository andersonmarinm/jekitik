import {useCallback,useEffect,useRef,useState} from 'react'
import {TriangleAlert,Router,RefreshCw,CheckCircle} from 'lucide-react'
import {Interfaces} from './interfaces'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Setup={Required:boolean;Monitored:number;StartedAt:number;State:string;Found:number;WiFi:number}
type SyncStatus={monitored?:number;routerConfigured?:boolean;inProgress?:boolean;latest?:{State:string;Found:number;End:string}|null}
export function InventoryWizard({request,done,logout}:{request:Request;done:()=>void;logout:()=>void}){
 const [status,setStatus]=useState<Setup>(),[busy,setBusy]=useState(false),[error,setError]=useState(''),[accept,setAccept]=useState(false)
 const generation=useRef(0),live=useRef(true),operating=useRef(false)
 const refresh=useCallback(async()=>{
  if(!live.current||operating.current)return
  const id=++generation.current
  try{const v=await request<Setup>('inventory/setup');if(live.current&&id===generation.current){setStatus(v);setError('')}}
  catch(e){if(live.current&&id===generation.current)setError(e instanceof Error?e.message:'Falha ao consultar a configuração.')}
 },[request])
 useEffect(()=>{live.current=true;void refresh();const t=setInterval(refresh,2500);return()=>{live.current=false;generation.current++;clearInterval(t)}},[refresh])
 useEffect(()=>{if(status&&!status.Required)done()},[status,done])
 useEffect(()=>{setAccept(false)},[status?.StartedAt,status?.State])
 async function action(Action:'start'|'finish'){
  if(operating.current)return
  operating.current=true;const id=++generation.current;setBusy(true);setError('')
  try{const v=await request<Setup>('inventory/setup',{Action,AcceptFailure:accept});if(live.current&&id===generation.current)setStatus(v)}
  catch(e){if(live.current&&id===generation.current)setError(e instanceof Error?e.message:'Falha ao preparar a coleta.')}
  finally{if(id===generation.current){operating.current=false;setBusy(false)}}
 }
 const state=status?.State
 const failed=state==='partial'||state==='error'
 return <section className="card onboarding inventory-wizard">
  <div className="card-heading"><span className="tile blue"><Router/></span><div><h1>Configurar monitoramento</h1><p>Etapa final · selecione as interfaces de rede que deseja monitorar.</p></div></div>
  <p className="notice">A seleção define o escopo de descoberta. Não modifica DHCP, firewall, NAT ou interfaces no MikroTik.</p>
  <Interfaces request={request} initiallyExpanded onSelection={()=>{setAccept(false);void refresh()}}/>
  <p aria-live="polite">{status?status.Monitored+' interface(s) monitorada(s)':'Consultando seleção…'}</p>
  {error&&<p className="error" role="alert">{error}</p>}
  {state==='waiting'&&<p role="status" className="notice">Primeira coleta solicitada. Aguardando resposta do inventário…</p>}
  {state==='connected'&&<div className="notice" role="status"><CheckCircle size={18}/> Primeira sincronização concluída: {status?.Found} dispositivo(s) encontrado(s), {status?.WiFi} enriquecido(s) por Wi-Fi. {status?.Found===0?'Nenhum dispositivo observado no escopo selecionado.':''}</div>}
  {failed&&<><p className="notice" role="alert">{state==='partial'?'A coleta foi parcial; dados válidos foram preservados.':'Não foi possível concluir a coleta.'} Revise a seleção ou tente novamente.</p><label className="checkbox"><input type="checkbox" checked={accept} onChange={e=>setAccept(e.target.checked)}/> Compreendo que a coleta está incompleta e desejo abrir a Dashboard mesmo assim.</label></>}
  <div className="inventory-wizard-actions">
   <button className="primary" disabled={busy||!status?.Monitored||state==='waiting'} onClick={()=>void action('start')}><RefreshCw size={17}/> {failed?'Tentar sincronizar novamente':'Sincronizar inventário'}</button>
   <button disabled={busy||!(state==='connected'||(failed&&accept))} onClick={()=>void action('finish')}>Abrir Dashboard</button>
  </div>
  <button className="icon" disabled={busy} onClick={logout}>Sair</button>
 </section>
}
export function InventoryNotice({request,configure}:{request:Request;configure:()=>void}){
 const [status,setStatus]=useState<SyncStatus>(),[error,setError]=useState(false)
 useEffect(()=>{let active=true,running=false;async function load(){if(running||document.hidden)return;running=true;try{const v=await request<SyncStatus>('sync');if(active){setStatus(v);setError(false)}}catch{if(active)setError(true)}finally{running=false}}void load();const t=setInterval(load,10000);return()=>{active=false;clearInterval(t)}},[request])
 if(error)return <section className="card inventory-notice" role="status"><TriangleAlert/><div><strong>Estado do inventário indisponível</strong><p>Não foi possível consultar a sincronização. Os dados exibidos podem estar desatualizados.</p></div></section>
 if(!status)return null
 const scope=status.monitored,latest=status.latest
 if(status.routerConfigured===false)return <section className="card inventory-notice"><TriangleAlert/><div><strong>Conexão MikroTik não configurada</strong><p>Configure a comunicação antes de monitorar a rede.</p><button onClick={configure}>Configurar conexão</button></div></section>
 if(scope===0)return <section className="card inventory-notice"><TriangleAlert/><div><strong>Monitoramento não configurado</strong><p>Selecione as interfaces para iniciar a descoberta de dispositivos e redes Wi-Fi.</p><button onClick={configure}>Configurar interfaces</button></div></section>
 if(status.inProgress||!latest||latest.State==='unconfigured')return <section className="card inventory-notice" role="status"><RefreshCw/><div><strong>Sincronização do inventário</strong><p>Aguardando coleta das interfaces selecionadas.</p></div></section>
 if(latest.State==='error'||latest.State==='partial')return <section className="card inventory-notice" role="status"><TriangleAlert/><div><strong>{latest.State==='partial'?'Inventário parcialmente atualizado':'Falha na sincronização do inventário'}</strong><p>Algumas fontes do RouterOS estão indisponíveis. Os dados anteriores podem estar desatualizados; consulte a sincronização na Dashboard.</p></div></section>
 if(latest.State==='connected'&&latest.Found===0)return <section className="card inventory-notice" role="status"><CheckCircle/><div><strong>Monitoramento ativo</strong><p>Nenhum dispositivo observado na última coleta. Verifique o escopo selecionado se esperava encontrar clientes.</p><button onClick={configure}>Revisar interfaces</button></div></section>
 return null
}
