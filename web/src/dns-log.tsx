import {metricLabel} from './i18n/metric-labels'
import {useTranslation} from './i18n'
import {useEffect,useState} from 'react'
import {Globe,ShieldCheck,ShieldBan,RefreshCw} from 'lucide-react'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Rule={Kind:string;Target:string;Decision:string}
type Event={ID:number;At:number;Client:string;Domain:string;App:string;Category:string;Type:string;Decision:string;Policy:string;Rcode:number;Latency:number;Cached:boolean;RuleEligible:boolean}
type Page={events:Event[];next:number}
const labels={allow:'dnsLog.allow',block:'dnsLog.block',would_block:'dnsLog.simulated',error:'dnsLog.error'} as const
export function DNSLog({request,rules,busy,onRule,mode}:{request:Request;rules:Rule[];busy:boolean;onRule:(r:Rule)=>Promise<void>;mode:string}){
 const {t,language}=useTranslation()
 const [filter,setFilter]=useState('all'),[draft,setDraft]=useState(''),[search,setSearch]=useState(''),[cursors,setCursors]=useState([0]),[page,setPage]=useState<Page>(),[refresh,setRefresh]=useState(0),[loading,setLoading]=useState(true),[error,setError]=useState('')
 const cursor=cursors[cursors.length-1]
 useEffect(()=>{let live=true;setLoading(true);setPage(undefined);setError('');const q=new URLSearchParams({decision:filter,q:search});if(cursor)q.set('before',String(cursor));request<Page>('dns/log?'+q).then(v=>{if(live)setPage(v)}).catch(()=>{if(live)setError('query_failed')}).finally(()=>{if(live)setLoading(false)});return()=>{live=false}},[request,filter,search,cursor,refresh])
 return <div className="card dns-log"><h2>{t('dnsLog.title')}</h2><p>{t('dnsLog.help')} {mode==='filter'?t('dnsLog.active'):t('dnsLog.inactive')}</p>
 <div className="segments">{[['all',t('dnsLog.all')],['allow',t('dnsLog.allowed')],['block',t('dnsLog.blocked')],['would_block',t('dnsLog.wouldBlock')],['error',t('dnsLog.errors')]].map(([v,n])=><button key={v} aria-pressed={filter===v} onClick={()=>{setFilter(v);setCursors([0])}}>{n}</button>)}</div>
 <form className="dns-log-search" onSubmit={e=>{e.preventDefault();setSearch(draft);setCursors([0]);setRefresh(v=>v+1)}}><label>{t('dnsLog.searchLabel')}<input value={draft} maxLength={253} onChange={e=>setDraft(e.target.value)}/></label><button type="submit">{t('common.search')}</button><button type="button" onClick={()=>{setCursors([0]);setRefresh(v=>v+1)}}><RefreshCw size={16}/> {t('common.refresh')}</button></form>
 {loading&&<p role="status">{t('dnsLog.querying')}</p>}{error&&<p role="alert" className="error">{t('dnsLog.queryError')}</p>}
 {page?.events.map(e=>{const rule=rules.find(r=>r.Kind==='domain'&&r.Target===e.Domain);return <div className="dns-domain-row dns-log-row" key={e.ID}><Globe size={18}/><div className="dns-domain-info"><strong>{e.Domain}</strong><small>{new Date(e.At*1000).toLocaleString(language)} · {e.Client} · {e.Type}</small><span className={'dns-log-decision decision-'+e.Decision}>{Object.hasOwn(labels,e.Decision)?t(labels[e.Decision as keyof typeof labels]):e.Decision}</span>{rule&&<small>{t('dnsLog.currentRule')} {rule.Decision==='allow'?t('dnsLog.release'):t('dnsLog.deny')}</small>}<details><summary>{t('common.details')}</summary><p>{e.App||t('common.unidentified')} · {metricLabel(language,e.Category)} · {e.Policy||t('dnsLog.noRule')} · RCODE {e.Rcode} · {e.Latency} ms</p></details></div><div className="dns-domain-actions"><button disabled={busy||!e.RuleEligible||rule?.Decision==='allow'} aria-label={t('dnsLog.releaseDomain')+' '+e.Domain} onClick={()=>void onRule({Kind:'domain',Target:e.Domain,Decision:'allow'})}><ShieldCheck size={16}/> {t('dnsLog.release')}</button><button disabled={busy||!e.RuleEligible||rule?.Decision==='block'} aria-label={t('dnsLog.blockDomain')+' '+e.Domain} onClick={()=>void onRule({Kind:'domain',Target:e.Domain,Decision:'block'})}><ShieldBan size={16}/> {t('dnsLog.deny')}</button></div></div>})}
 {page&&!page.events.length&&<p>{t('dnsLog.empty')}</p>}
 <div className="segments"><button disabled={loading||cursors.length===1} onClick={()=>setCursors(v=>v.slice(0,-1))}>{t('common.previous')}</button><span>{t('common.page')} {cursors.length.toLocaleString(language)}</span><button disabled={loading||!page?.next} onClick={()=>page?.next&&setCursors(v=>[...v,page.next])}>{t('common.next')}</button></div>
 <small>{t('dnsLog.retention')}</small></div>
}
