import {WANPanel,DNSDashboard} from './dashboard-metrics'
import {useEffect,useState} from 'react'
import {Wifi,Radio,MonitorSmartphone,RefreshCw,ShieldBan,Gamepad2,Dices,Mail,Video,Users,EyeOff,TriangleAlert} from 'lucide-react'
type Row={id:string;hostname:string;mac:string;overrides:{name:string};lastSeen:string;online:boolean;ssids:string[];wifi?:{Seen:string}}
export function Overview({load,open,openSSID,openWAN,openCategory}:{openWAN:()=>void;openCategory:(category:string)=>void;open:(id:string)=>void;openSSID:(ssid:string)=>void;load:<T>(path:string,payload?:object)=>Promise<T>}){
 const [rows,set]=useState<Row[]>(),[error,fail]=useState(false),[part,pick]=useState('Online'),[tick,refresh]=useState(0),[showNetworks,setShowNetworks]=useState(false)
 useEffect(()=>{let live=true;load<{devices:Row[]}>('devices').then(v=>{if(live){set(v.devices);fail(false)}}).catch(()=>{if(live){fail(true)}});return()=>{live=false}},[load,tick])
 if(!rows)return <p role="status">{error?'Inventário indisponível.':'Consultando inventário…'} <button onClick={()=>refresh(tick+1)}>Atualizar</button></p>
 const online=rows.filter(r=>r.online).length,offline=rows.length-online,pct=rows.length?online/rows.length*100:0
 const networks=[...new Set(rows.flatMap(r=>r.ssids??[]))].sort((a,b)=>a.localeCompare(b,'pt-BR'))
 return <section className="network-overview"><div className="overview-heading"><h2>Visão geral</h2><button className="icon" aria-label="Atualizar inventário" onClick={()=>refresh(tick+1)}><RefreshCw size={18}/></button></div><div className="signal-stats overview-stats">{[[MonitorSmartphone,'Dispositivos',rows.length],[Wifi,'Online',online],[Radio,'Offline',offline]].map(([I,label,n])=>{const Icon=I as typeof Wifi;return <div key={String(label)}><Icon size={19}/><strong>{String(n)}</strong><span>{String(label)}</span></div>})}<button className="network-stat" aria-expanded={showNetworks} onClick={()=>setShowNetworks(!showNetworks)}><Wifi size={19}/><strong>{networks.length}</strong><span>Redes Wi-Fi</span></button></div>
 {showNetworks&&<section className="card recent wifi-networks"><h2>Redes Wi-Fi observadas</h2><p>{rows.filter(r=>r.online&&(r.wifi||(r.ssids?.length??0)>0)).length} clientes Wi-Fi observados na última coleta. O total de dispositivos inclui também outras interfaces monitoradas.</p>{networks.map(n=><button key={n} onClick={()=>openSSID(n)}><Wifi size={20}/><span><b>{n}</b><small>{rows.filter(r=>r.online&&r.ssids?.includes(n)).length} dispositivos online</small></span><em>Ver clientes ›</em></button>)}{!networks.length&&<p>Nenhuma rede observada.</p>}</section>}
 <WANPanel request={load} refresh={tick} configure={openWAN}/>
 <section className="card recent"><h2>Dispositivos recentes</h2>{[...rows].sort((a,b)=>b.lastSeen.localeCompare(a.lastSeen)).slice(0,3).map(d=><button key={d.id} onClick={()=>open(d.id)}><MonitorSmartphone/><span><b>{d.overrides.name||d.hostname||d.mac}</b><small>{d.ssids?.join(', ')||d.mac}</small></span><em>{d.online?'Online':'Offline'}</em></button>)}{!rows.length&&<p>Nenhum dispositivo identificado.</p>}</section><section className="card distribution"><div><h2>Disponibilidade</h2><p>Último inventário</p><div className="segments">{['Online','Offline'].map(s=><button aria-pressed={part===s} key={s} onClick={()=>pick(s)}>{s}</button>)}</div><p>{part==='Online'?online:offline} dispositivos · {Math.round(part==='Online'?pct:rows.length?100-pct:0)}%</p></div><svg viewBox="0 0 120 120" role="img" aria-label={rows.length+' dispositivos'}><circle cx="60" cy="60" r="48" fill="none" stroke="#8492aa" strokeWidth="12"/><circle cx="60" cy="60" r="48" fill="none" stroke="#14b8a6" strokeWidth="12" pathLength="100" strokeDasharray={pct+' 100'} transform="rotate(-90 60 60)"/><text x="60" y="68" textAnchor="middle" fill="currentColor" fontSize="26">{rows.length}</text></svg></section><DNSDashboard request={load} refresh={tick} openCategory={openCategory}/></section>
}
export function FutureModule({dns}:{dns:boolean}){
 return <section className="card module-preview"><h2>{dns?'Categorias de conteúdo':'Tráfego da rede'}</h2><p>{dns?'Filtro DNS em desenvolvimento. Contagem de bloqueios indisponível.':'Aguardando coleta dos contadores WAN. Limites de banda ainda indisponíveis.'}</p>{dns&&[[Dices,'Jogos de azar'],[Gamepad2,'Jogos online'],[Users,'Redes sociais'],[Video,'Streaming'],[Mail,'Webmail'],[EyeOff,'Conteúdo adulto'],[TriangleAlert,'Malware e phishing']].map(([I,n])=>{const Icon=I as typeof ShieldBan;return <div className="category" key={String(n)}><Icon size={20}/><strong>{String(n)}</strong><span>Indisponível</span></div>})}</section>
}
type Prompt=Event&{prompt:()=>Promise<void>}
let available:Prompt|undefined
window.addEventListener('beforeinstallprompt',e=>{e.preventDefault();available=e as Prompt})
export function Install(){
 const [prompt,set]=useState<Prompt|undefined>(available),[help,show]=useState(false),[standalone,installed]=useState(matchMedia('(display-mode: standalone)').matches)
 useEffect(()=>{const ready=(e:Event)=>{e.preventDefault();set(e as Prompt)},done=()=>installed(true);window.addEventListener('beforeinstallprompt',ready);window.addEventListener('appinstalled',done);return()=>{window.removeEventListener('beforeinstallprompt',ready);window.removeEventListener('appinstalled',done)}},[])
 if(standalone)return null
 return <section className="card module-preview"><button onClick={()=>{if(prompt){void prompt.prompt();set(undefined);available=undefined}else show(!help)}}>Instalar aplicativo</button>{help&&<p>No Safari, toque em Compartilhar e em Adicionar à Tela de Início. Ative Abrir como App Web quando disponível. No Chrome ou Edge, procure a opção de instalação no menu do navegador.</p>}</section>
}
export function Update(){
 const [waiting,set]=useState<ServiceWorker>()
 useEffect(()=>{if(!('serviceWorker' in navigator))return
 let live=true;void navigator.serviceWorker.register('/sw.js',{updateViaCache:'none'}).then(reg=>{const check=()=>{if(live&&reg.waiting&&navigator.serviceWorker.controller)set(reg.waiting)};check();reg.addEventListener('updatefound',()=>reg.installing?.addEventListener('statechange',check))}).catch(()=>{});return()=>{live=false}},[])
 return waiting?<aside role="status">Interface do portal atualizada. Recarregue para usar os novos arquivos. <button onClick={()=>{navigator.serviceWorker.addEventListener('controllerchange',()=>location.reload(),{once:true});waiting.postMessage('activate')}}>Recarregar</button></aside>:null
}
