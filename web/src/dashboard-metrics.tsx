import {useTranslation,localizeMessage} from './i18n'
import {metricLabel} from './i18n/metric-labels'
import {AppIcon,commonApps} from './dns-r14'
import {useCallback,useEffect,useRef,useState} from 'react'
import {ArrowDown,ArrowUp,RefreshCw,Wifi,Globe,Play,Instagram,MessageCircle,Music,Send,Brain,Users,Film,Cloud,Gamepad2} from 'lucide-react'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Choice={Name:string;Label:string;Operator:string;DownMbps:number;UpMbps:number}
type Settings={Manual:boolean;Interval:number;Retention:number;Links:Choice[]}
type Link={Name:string;Type:string;Parent:string;Evidence:string;Address:string;Running:boolean;Valid:boolean}
type Rate={Name:string;At:number;Download:number;Upload:number;RX:number;TX:number;Seconds:number}
type Bucket={Download:number;Upload:number;Count:number;Name:string;At:number;RX:number;TX:number;Seconds:number}
type WAN={settings:Settings;links:Link[]|null;selected:string[]|null;rates:Record<string,Rate>;samples:Rate[];totals:Record<string,Bucket>;history:Bucket[]|null;state:string;warning:string;at:number;period:string;from:number;bucketSeconds:number}
type Metric={Name:string;Total:number;Allowed:number;Blocked:number;WouldBlock:number;Failed:number}
export type DNSDetail={period:string;decision:string;from?:number;through?:number;group?:'domain'|'client';cached?:boolean;latency?:boolean}
type DNSMetrics={period:string;from:number;through:number;total:number;allowed:number;blocked:number;wouldBlock:number;failed:number;domains:number;clients:number;cached:number;latency:number;first:number;last:number;retainedFirst:number;retainedLast:number;apps:Metric[];categories:Metric[];origins:Metric[];mode:string;state:string;at:number;dropped?:number}
function metricFormat(language:import('./i18n/preferences').Language){
 const fmt=(v:number)=>v.toLocaleString(language,{maximumFractionDigits:1})
 const unit=(v:number,units:string[],factor:number)=>{let i=0;while(v>=factor&&i<units.length-1){v/=factor;i++}return fmt(v)+' '+units[i]}
 return {fmt,speed:(v:number)=>unit(v,['bps','Kbps','Mbps','Gbps'],1000),bytes:(v:number)=>unit(v,['B','KB','MB','GB','TB'],1000),date:(v:number)=>v>0?new Date(v*1000).toLocaleString(language):metricLabel(language,'Sem amostra')}
}
const periodOptions=[['60s','60 segundos'],['5m','5 minutos'],['1h','1 hora'],['today','Hoje'],['7d','7 dias'],['30d','30 dias']]
const statusLabel:Record<string,string>={initial:'Coleta inicial',active:'Medição válida',partial:'Amostra parcial',waiting_sample:'Aguardando segunda amostra',selection_required:'Selecione WANs independentes',communication_error:'Falha na comunicação',storage_error:'Falha no histórico',unconfigured:'Conexão RouterOS não configurada',offline:'Interfaces selecionadas inativas',stale:'Dados desatualizados',counter_unavailable:'Contadores não retornados pelo RouterOS'}
function useMetric<T>(request:Request,path:string,ms:number,refresh=0){
 const {language}=useTranslation(),loc=(value:string)=>metricLabel(language,value)

 const [data,setData]=useState<T>(),[error,setError]=useState(''),[busy,setBusy]=useState(false)
 const running=useRef(false)
 const seq=useRef(0)
 useEffect(()=>{let live=true;let timer:ReturnType<typeof setTimeout>;const generation=++seq.current
  const run=async()=>{if(!live)return;if(document.hidden||running.current){timer=setTimeout(run,ms);return}running.current=true;setBusy(true)
   try{const v=await request<T>(path);if(live&&generation===seq.current){setData(v);setError('')}}catch(e){if(live)setError(e instanceof Error?e.message:loc('Falha de comunicação.'))}finally{running.current=false;if(live){setBusy(false);timer=setTimeout(run,ms)}}
  }
  void run()
  const resume=()=>{if(!document.hidden){clearTimeout(timer);if(!running.current)void run()}}
  document.addEventListener('visibilitychange',resume);window.addEventListener('online',resume)
  return()=>{live=false;clearTimeout(timer);document.removeEventListener('visibilitychange',resume);window.removeEventListener('online',resume)}
 },[request,path,ms,refresh])
 return {data,error,busy}
}
function TrafficGraph({rates,history,period,links=1,interval=5,bucketSeconds=300}:{rates:Rate[];history:Bucket[]|null;period:string;links?:number;interval?:number;bucketSeconds?:number}){
 const {language}=useTranslation(),loc=(value:string)=>metricLabel(language,value)
 const {fmt,speed,bytes,date}=metricFormat(language)

 const short=['60s','5m'].includes(period)
 const grouped=new Map<number,{down:number;up:number;count:number}>()
 if(short){for(const r of rates){const a=grouped.get(r.At)??{down:0,up:0,count:0};a.down+=r.Download;a.up+=r.Upload;a.count++;grouped.set(r.At,a)}}else{for(const r of history??[]){grouped.set(r.At,{down:r.Download,up:r.Upload,count:r.Count})}}
 const all=[...grouped.entries()].filter(([,v])=>v.count===links).sort((a,b)=>a[0]-b[0]);const maxPoints=180
 // Aggregate display points without inventing measurements in gaps.
 const stride=Math.max(1,Math.ceil(all.length/maxPoints)),points=all.filter((_,i)=>i%stride===0||i===all.length-1)
 if(points.length<2)return <p>{loc("Histórico insuficiente para o gráfico; aguardando novas amostras.")}</p>
 const max=Math.max(1,...points.flatMap(p=>[p[1].down,p[1].up])),lo=points[0][0],hi=points.at(-1)![0],span=Math.max(1,hi-lo)
 const line=(k:'down'|'up')=>{let path='',prior=0;for(const [at,p] of points){const move=!prior||at-prior>(short?interval*3+5:bucketSeconds)*stride+5;path+=(move?'M':'L')+(4+(at-lo)*312/span)+','+(94-p[k]*84/max)+' ';prior=at}return path}
 return <><svg className="traffic-chart" viewBox="0 0 320 100" role="img" aria-label={loc("Tráfego observado, download verde e upload azul")}>{[10,38,66,94].map(y=><line key={y} x1="4" x2="316" y1={y} y2={y} stroke="currentColor" opacity=".14"/>)}<path d={line('down')} fill="none" stroke="#22c55e" strokeWidth="2" vectorEffect="non-scaling-stroke"/><path d={line('up')} fill="none" stroke="#3b82f6" strokeWidth="2" vectorEffect="non-scaling-stroke"/></svg><div className="metric-legend"><small>{date(lo)}</small><small>{date(hi)}</small></div><p className="muted">{loc("Pico exibido:")} {speed(max)}. {short?loc("Amostras observadas; lacunas não são medidas."):loc("Média por janela de ")+fmt(bucketSeconds/60)+loc(" min somente sobre tempo observado; janelas sem todas as WANs não entram no gráfico.")}</p></>
}
export function WANPanel({request,details=false,refresh=0,configure}:{request:Request;details?:boolean;refresh?:number;configure?:()=>void}){
 const {language}=useTranslation(),loc=(value:string)=>metricLabel(language,value)
 const {fmt,speed,bytes,date}=metricFormat(language)

 const [period,setPeriod]=useState('60s'),[tick,setTick]=useState(0),[draft,setDraft]=useState<Settings>(),[saving,setSaving]=useState(false),[message,setMessage]=useState('')
 const {data:d,error,busy}=useMetric<WAN>(request,'wan?period='+period,period==='60s'||period==='5m'?5000:15000,tick+refresh)
 const begin=()=>{if(d)setDraft({...d.settings,Links:d.settings.Links??[]})}
 const selected=d?.selected??[],rates=Object.values(d?.rates??{}),totals=Object.values(d?.totals??{})
 const complete=d?.state==='active'&&!error&&selected.length>0&&rates.length===selected.length
 const totalDown=rates.reduce((n,v)=>n+v.Download,0),totalUp=rates.reduce((n,v)=>n+v.Upload,0)
 const hasTotals=totals.length>0
 const save=async()=>{if(!draft)return;setSaving(true);setMessage('');try{await request('wan',draft);setDraft(undefined);setMessage(loc('Seleção de monitoramento salva localmente. Aguardando novas amostras.'));setTick(n=>n+1)}catch(e){setMessage(e instanceof Error?e.message:loc('Falha ao salvar'))}finally{setSaving(false)}}
 return <section className="card wan-panel"><div className="overview-heading"><h2>{loc("Tráfego de internet")}</h2><button className="icon" aria-label={loc("Atualizar tráfego")} disabled={busy} onClick={()=>setTick(n=>n+1)}><RefreshCw size={17}/></button></div>
 <p>{d?loc(statusLabel[d.state]??d.state):loc("Consultando coletor WAN…")}{error?loc(" · Falha de atualização; últimos dados mantidos."):''}</p>{d?.warning&&<p className="notice">{d.warning}</p>}
 <div className="metric-dual"><div><span className="wan-down"><ArrowDown size={18}/> {loc("Download")}</span><strong className="wan-down">{complete?speed(totalDown):'—'}</strong></div><div><span className="wan-up"><ArrowUp size={18}/> {loc("Upload")}</span><strong className="wan-up">{complete?speed(totalUp):'—'}</strong></div></div>
 <div className="metric-legend"><small>{selected.length?selected.join(' · '):loc("Sem WAN confirmada")}</small><small>{date(d?.at??0)}</small></div>
 <label>{loc("Período")}<select value={period} onChange={e=>setPeriod(e.target.value)}>{periodOptions.map(([v,n])=><option key={v} value={v}>{loc(n)}</option>)}</select></label>
 {d&&d.period===period?<TrafficGraph rates={d.samples??[]} history={d.history} period={period} links={selected.length||1} interval={d.settings.Interval} bucketSeconds={d.bucketSeconds}/>:<p>{loc("Aguardando dados do período.")}</p>}
 <div className="metric-dual"><div><small>{loc("Download observado no período")}</small><strong>{hasTotals&&d?.period===period?bytes(totals.reduce((n,x)=>n+x.RX,0)):'—'}</strong></div><div><small>{loc("Upload observado no período")}</small><strong>{hasTotals&&d?.period===period?bytes(totals.reduce((n,x)=>n+x.TX,0)):'—'}</strong></div></div>
 <p className="muted">{loc("Contadores das interfaces WAN selecionadas, não medição de disponibilidade da internet. Períodos sem coleta e resets não são estimados.")}</p>
 {!details&&configure&&<button onClick={configure}>{loc("Detalhar e configurar WANs")}</button>}
 {details&&<><h3>{loc("Interfaces e configuração")}</h3><p>{loc("Detecção automática pela lista WAN. DHCP e PPPoE aparecem como candidatos; confirme limites independentes de contabilização. Não altera o MikroTik.")}</p><button disabled={!d} onClick={begin}>{loc("Configurar interfaces e coleta")}</button>
 {draft&&<div className="wan-settings"><label className="checkbox"><input type="checkbox" checked={draft.Manual} onChange={e=>setDraft({...draft,Manual:e.target.checked})}/> {loc("Seleção manual de WANs independentes")}</label><label>{loc("Intervalo (segundos, 5–60)")}<input type="number" min="5" max="60" value={draft.Interval} onChange={e=>setDraft({...draft,Interval:Number(e.target.value)})}/></label><label>{loc("Retenção (dias, 1–30)")}<input type="number" min="1" max="30" value={draft.Retention} onChange={e=>setDraft({...draft,Retention:Number(e.target.value)})}/></label>
 {(d?.links??[]).map(l=>{const c=draft.Links.find(x=>x.Name===l.Name);const update=(v:Partial<Choice>)=>setDraft(x=>x&&({...x,Links:x.Links.map(y=>y.Name===l.Name?{...y,...v}:y)}));return <div className="wan-option" key={l.Name}><label className="checkbox"><input type="checkbox" disabled={!draft.Manual} checked={!!c} onChange={e=>setDraft({...draft,Links:e.target.checked?[...draft.Links,{Name:l.Name,Label:'',Operator:'',DownMbps:0,UpMbps:0}]:draft.Links.filter(x=>x.Name!==l.Name)})}/>{l.Name} · {l.Type} · {l.Evidence||loc("Sem evidência WAN")}{l.Parent?loc(" · Pai: ")+l.Parent:''}</label>{c&&draft.Manual&&<div className="metric-dual"><label>{loc("Nome personalizado")}<input value={c.Label} maxLength={80} onChange={e=>update({Label:e.target.value})}/></label><label>{loc("Operadora")}<input value={c.Operator} maxLength={80} onChange={e=>update({Operator:e.target.value})}/></label><label>{loc("Download nominal Mbps")}<input type="number" min={0} value={c.DownMbps} onChange={e=>update({DownMbps:Number(e.target.value)})}/></label><label>{loc("Upload nominal Mbps")}<input type="number" min={0} value={c.UpMbps} onChange={e=>update({UpMbps:Number(e.target.value)})}/></label></div>}</div>})}
 <div className="segments"><button disabled={saving} onClick={()=>setDraft(undefined)}>{loc("Cancelar")}</button><button className="primary" disabled={saving} onClick={()=>void save()}>{loc("Salvar configuração WAN")}</button></div></div>}{message&&<p role="status">{localizeMessage(language,message)}</p>}
 {selected.map(n=>{const l=d?.links?.find(x=>x.Name===n),r=d?.rates[n],t=d?.totals[n],c=d?.settings.Links?.find(x=>x.Name===n);return <div className="wan-option" key={n}><h3>{c?.Label||n}</h3><p>{n} · {l?.Type} · {l?.Running?loc("Interface ativa"):loc("Interface inativa")} · {l?.Address||loc("IP não identificado")} {c?.Operator&&' · '+c.Operator}</p><p>↓ {r&&!error&&['active','partial'].includes(d?.state??'')?speed(r.Download):'—'} · ↑ {r&&!error&&['active','partial'].includes(d?.state??'')?speed(r.Upload):'—'}</p>{r&&c&&['active','partial'].includes(d?.state??'')&&<p>{loc("Utilização nominal: ↓")} {c.DownMbps>0?fmt(r.Download/(c.DownMbps*10000))+'%':'—'} · ↑ {c.UpMbps>0?fmt(r.Upload/(c.UpMbps*10000))+'%':'—'}</p>}<p>{loc("Consumo observado: ↓")} {t?bytes(t.RX):'—'} · ↑ {t?bytes(t.TX):'—'}</p><TrafficGraph rates={(d?.samples??[]).filter(x=>x.Name===n)} history={null} period={period==='60s'?'60s':'5m'} interval={d?.settings.Interval??5}/></div>})}
 <p className="muted">{loc("Limites de velocidade e aplicação de QoS não fazem parte deste monitoramento.")}</p></>}
 </section>
}
const appVisual:Record<string,{color:string;Icon:typeof Globe;mark?:string}>={'YouTube':{color:'#ef4444',Icon:Play},'Instagram':{color:'#db2777',Icon:Instagram},'Google':{color:'#4285f4',Icon:Globe,mark:'G'},'Netflix':{color:'#e50914',Icon:Film,mark:'N'},'WhatsApp':{color:'#16a34a',Icon:MessageCircle},'TikTok':{color:'#0d9488',Icon:Music},'Facebook':{color:'#1877f2',Icon:Users,mark:'f'},'Spotify':{color:'#15803d',Icon:Music},'Telegram':{color:'#0284c7',Icon:Send},'ChatGPT':{color:'#0f766e',Icon:Brain},'OneDrive':{color:'#2563eb',Icon:Cloud},'Roblox':{color:'#6b7280',Icon:Gamepad2}}
const palette=['#2563eb','#7c3aed','#0d9488','#e11d48','#d97706','#0891b2','#65a30d','#db2777','#6366f1','#475569']
const modes:Record<string,string>={disabled:'Desativado',monitor:'Monitoramento (não bloqueia)',filter:'Filtragem ativa'}

// Fixed semantic palette: never use the order of API results to assign a category color.
const categoryColors:Record<string,string>={
 'Streaming de vídeo':'#ef4444','Streaming de música':'#ec4899','Redes sociais':'#3b82f6',
 'Mensageria':'#22c55e','Inteligência artificial':'#8b5cf6','Conteúdo adulto':'#f97316',
 'Jogos':'#a855f7','Apostas e jogos de azar':'#eab308','Não classificados':'#64748b',
 'Produtividade':'#14b8a6','Armazenamento em nuvem':'#06b6d4','Educação':'#059669',
 'Comércio eletrônico':'#d97706','Notícias':'#7088b5','Serviços financeiros':'#65a30d',
 'Publicidade':'#db2777','Rastreamento':'#7c3aed','Malware':'#b91c1c','Phishing':'#ca8a04',
 'Serviços de anonimização':'#78716c','VPN e Proxy':'#4f46e5','Atualizações de sistemas':'#0284c7',
 'Serviços essenciais':'#0f766e','Webmail':'#2563eb','Downloads e compartilhamento de arquivos':'#0891b2',
 'Torrent e P2P':'#c2410c','DNS criptografado':'#6366f1','Mineração de criptomoedas':'#84cc16'
}
function categoryColor(name:string){
 if(Object.hasOwn(categoryColors,name))return categoryColors[name]
 // Stable fallback for future/legacy labels, independent of rank and period.
 let hash=0;for(const c of name)hash=(Math.imul(hash,31)+c.charCodeAt(0))|0
 return palette[(hash>>>0)%palette.length]
}
function CategoryChart({data,openCategory}:{data?:DNSMetrics;openCategory?:(category:string)=>void}){
 const {language}=useTranslation(),loc=(value:string)=>metricLabel(language,value)
 const {fmt,speed,bytes,date}=metricFormat(language)

 const [selected,setSelected]=useState('')
 const cats=(data?.categories??[]).filter(c=>c.Total>0)
 const total=data?.total??0
 const detail=cats.find(c=>c.Name===selected)
 const toggle=(name:string)=>setSelected(old=>old===name?'':name)
 let offset=0
 return <section className="card dns-category-chart">
  <h2>{loc("Consultas por categoria")}</h2>
  <svg className="category-donut" viewBox="0 0 260 260" role="group" aria-label={loc("Distribuição de consultas reais por categoria")}>
   <circle className="category-donut-track" cx="130" cy="130" r="105" fill="none" strokeWidth="32"/>
   {cats.map(c=>{const start=offset,p=total?100*c.Total/total:0;offset+=p;return <circle className="category-donut-segment" key={c.Name} data-category={c.Name} cx="130" cy="130" r="105" fill="none" stroke={categoryColor(c.Name)} strokeWidth="32" pathLength="100" strokeDasharray={p+' '+(100-p)} strokeDashoffset={-start} transform="rotate(-90 130 130)" role="button" tabIndex={0} aria-label={loc("Detalhes de ")+loc(c.Name)} aria-pressed={selected===c.Name} onClick={()=>toggle(c.Name)} onKeyDown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();toggle(c.Name)}}}/>})}
   <text className="category-donut-total" x="130" y="128" textAnchor="middle" fill="currentColor" fontSize="34" fontWeight="700">{data?fmt(total):'—'}</text>
   <text className="category-donut-label" x="130" y="151" textAnchor="middle" fontSize="13">{loc("Consultas")}</text>
  </svg>
  {cats.length>0?<div className="category-legend" aria-label={loc("Legenda de categorias")}>{cats.map(c=><button type="button" className="category-legend-item" key={c.Name} aria-pressed={selected===c.Name} onClick={()=>toggle(c.Name)}><svg width="12" height="12" viewBox="0 0 12 12" aria-hidden="true"><circle cx="6" cy="6" r="5" fill={categoryColor(c.Name)}/></svg><span>{loc(c.Name)}</span></button>)}</div>:<p className="category-empty">{data?loc("Sem consultas registradas no período."):loc("Aguardando dados.")}</p>}
  {detail&&<div className="category-detail" role="region" aria-label={loc("Detalhes de ")+loc(detail.Name)}>
   <div className="category-detail-heading"><strong>{loc(detail.Name)}</strong><button type="button" aria-label={loc("Fechar detalhes da categoria")} onClick={()=>setSelected('')}>{loc("Fechar")}</button></div>
   <dl>{[['Consultas',fmt(detail.Total)],['Percentual',total?fmt(detail.Total/total*100)+'%':'—'],['Permitidas',fmt(detail.Allowed)],['Bloqueadas',fmt(detail.Blocked)],['Seriam bloqueadas',fmt(detail.WouldBlock)],['Erros',fmt(detail.Failed)]].map(([label,value])=><div key={label}><dt>{loc(label)}</dt><dd>{value}</dd></div>)}</dl>
   {openCategory&&detail.Name!=='Não classificados'&&Object.hasOwn(categoryColors,detail.Name)&&<button type="button" onClick={()=>openCategory(detail.Name)}>{loc("Abrir categoria no Filtro DNS")}</button>}
  </div>}
 </section>
}
export function DNSDashboard({request,refresh=0,openCategory,openDetail}:{request:Request;refresh?:number;openCategory?:(category:string)=>void;openDetail?:(detail:DNSDetail)=>void}){
 const {language,t}=useTranslation(),loc=(value:string)=>metricLabel(language,value)
 const {fmt,speed,bytes,date}=metricFormat(language)

 const [period,setPeriod]=useState('today'),[filter,setFilter]=useState<'Total'|'Blocked'|'Allowed'>('Total'),[tick,setTick]=useState(0)
 const {data:result,error,busy}=useMetric<DNSMetrics>(request,'dns/dashboard?period='+period,15000,refresh+tick)
 const d=result?.period===period?result:undefined
 const drill=(name:string):DNSDetail=>({period,from:d?.from,through:d?.through,decision:({'Permitidas':'allow','Bloqueadas':'block','Seriam bloqueadas':'would_block','Erros':'error'} as Record<string,string>)[name]??'all',group:name==='Domínios'?'domain':name==='IPs de origem'?'client':undefined,cached:name==='Cache hits',latency:name==='Latência ms'})
 const ranking=[...(d?.apps??[])].filter(x=>x[filter]>0).sort((a,b)=>b[filter]-a[filter]).slice(0,10)
 const total=d?filter==='Total'?d.total:filter==='Blocked'?d.blocked:d.allowed:0
 const shown=ranking.length?ranking:d?.total===0&&filter==='Total'?commonApps.map(Name=>({Name,Total:0,Allowed:0,Blocked:0,WouldBlock:0,Failed:0})):[]
 return <><section className="card dns-live-dashboard"><div className="overview-heading"><h2>{loc("Consultas por aplicativo")}</h2><button className="icon" aria-label={loc("Atualizar consultas")} disabled={busy} onClick={()=>setTick(n=>n+1)}><RefreshCw size={17}/></button></div><p>{d?(d.state==='failed'?loc("Falha operacional"):d.state==='active_previous'?loc("Configuração anterior ativa; nova tentativa falhou"):loc(modes[d.mode]??d.mode)):loc("Consultando servidor DNS…")}{error?loc(" · Falha de atualização; últimos dados mantidos."):''}</p><label>{loc("Período DNS")}<select value={period} onChange={e=>setPeriod(e.target.value)}>{[['1h','Última hora'],['today','Hoje'],['24h','24 horas'],['7d','7 dias'],['30d','30 dias'],['retained','Histórico retido']].map(([v,n])=><option key={v} value={v}>{loc(n)}</option>)}</select></label><div className="segments">{([['Total','Mais consultados'],['Blocked','Bloqueados'],['Allowed','Permitidos']] as const).map(([v,n])=><button key={v} aria-pressed={filter===v} onClick={()=>setFilter(v)}>{loc(n)}</button>)}</div>
 {shown.map((a,i)=>{const visual=appVisual[a.Name]??{color:palette[i%palette.length],Icon:Globe};return <div className="metric-ranking" key={a.Name}><AppIcon name={a.Name}/><div className="metric-ranking-body"><div className="metric-legend"><strong>{a.Name}</strong><small>{fmt(a[filter])} · {total?fmt(a[filter]/total*100):'0'}%</small></div><svg className="metric-track" viewBox="0 0 100 5" preserveAspectRatio="none" aria-hidden="true"><rect width={total?100*a[filter]/total:0} height="5" fill={visual.color}/></svg>{a.Blocked>0&&<small className="dns-blocked">{fmt(a.Blocked)} {loc("bloqueadas")}</small>}</div></div>})}
 {!ranking.length&&<p>{!d?loc("Aguardando dados."):d.total===0?loc("Catálogo inicial, sem atividade registrada no período. Clientes devem usar o JekiTik como DNS."):loc("Nenhuma consulta corresponde ao filtro.")}</p>}
 <div className="signal-stats compact-dns-stats">{[['Consultas',d?.total],['Permitidas',d?.allowed],['Bloqueadas',d?.blocked],['Seriam bloqueadas',d?.wouldBlock],['Erros',d?.failed],['IPs de origem',d?.clients],['Domínios',d?.domains],['Cache hits',d?.cached],['Latência ms',!d?.total?undefined:fmt(d.latency)]].map(([n,v])=><button type="button" key={n} data-metric={n} disabled={!d||!openDetail} onClick={()=>openDetail?.(drill(String(n)))}><strong>{v??'—'}</strong><span>{loc(String(n))}</span></button>)}</div></section>
 <CategoryChart key={period} data={d} openCategory={openCategory}/>
 <section className="card"><h2>{loc("Consultas por IP de origem")}</h2><p>{loc("IPs observados, não identidade permanente dos dispositivos.")}</p><details><summary>{t("common.details")}</summary><p>{loc("Bloqueio efetivo:")} {d&&d.total?fmt(d.blocked/d.total*100)+'%':'—'}{loc(". “Seriam bloqueadas” já estão incluídas nas permitidas.")}</p><p className="muted">{loc("Cobertura registrada:")} {date(d?.first??0)} — {date(d?.last??0)}{loc(". Histórico disponível desde")} {date(d?.retainedFirst??0)}{loc(". Atualizado:")} {date(d?.at??0)}{loc(". Eventos descartados/limites desde a partida:")} {d?.dropped??'—'}{loc(". Consultas DNS não equivalem a acessos.")}</p></details>{(d?.origins??[]).map(a=><div className="metric-ranking" key={a.Name}><span className="app-symbol source-symbol"><Wifi size={17}/></span><div className="metric-ranking-body"><div className="metric-legend"><strong>{a.Name}</strong><small>{a.Total} {loc("consultas ·")} {a.Blocked} {loc("bloqueadas")}</small></div><svg className="metric-track" viewBox="0 0 100 5" preserveAspectRatio="none" aria-hidden="true"><rect width={d?.total?100*a.Total/d.total:0} height="5" fill="#0d9488"/></svg></div></div>)}{!d?.origins.length&&<p>{loc("Nenhuma origem registrada.")}</p>}</section></>
}
