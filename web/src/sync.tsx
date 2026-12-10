import {useTranslation} from './i18n'
import {useEffect,useState} from 'react'
type Run={Start:string;End:string;State:string;DurationMS:number;Found:number;New:number;Updated:number;Offline:number;WiFi:{Enriched:number};Endpoints:{Path:string;Result:string;DurationMS:number}[]}
type Status={inProgress?:boolean;latest:Run|null;next?:string;mean?:number;median?:number;max?:number;success?:number;samples:number}
export function Sync({request}:{request:<T>(path:string)=>Promise<T>}) {
 const {t,language}=useTranslation()
 const number=(v:number|undefined,digits=0)=>v===undefined?"—":new Intl.NumberFormat(language,{maximumFractionDigits:digits}).format(v)
 const [status,set]=useState<Status>()
 const [error,fail]=useState(false)
 useEffect(()=>{let active=true;async function refresh(){try{const value=await request<Status>('sync');if(active){set(value);fail(false)}}catch{if(active)fail(true)}}void refresh();const timer=setInterval(refresh,30000);return()=>{active=false;clearInterval(timer)}},[request])
 const [cert,setCert]=useState<{enabled:boolean;expires:string;warning:boolean}>()
 useEffect(()=>{let active=true;const check=()=>request<{enabled:boolean;expires:string;warning:boolean}>('certificate').then(v=>{if(active)setCert(v)}).catch(()=>{if(active)setCert(undefined)});void check();const id=setInterval(check,3600000);return()=>{active=false;clearInterval(id)}},[request])
 const m=status?.latest
 return <section className="card diagnostic"><h2>{t('sync.title')}</h2>
 {cert?.enabled && <p role={cert.warning?'alert':undefined}>{cert.warning?t('sync.renew')+' ':''}{t('sync.validUntil')} {new Date(cert.expires).toLocaleDateString(language)}. <a href="/api/certificate?download=1">{t('sync.download')}</a></p>}
 {status?.inProgress && <p role="status">{t('sync.running')}</p>}
 {error && <p role="alert">{t('sync.unavailable')}</p>}
 {m && status ? <><p>{t('sync.state')} {({connected:t('sync.connected'),partial:t('sync.partial'),error:t('sync.error'),unconfigured:t('sync.unconfigured')} as Record<string,string>)[m.State]}. {t('sync.last')} {new Date(m.End).toLocaleString(language)}. {t('sync.next')} {status.next && new Date(status.next).toLocaleTimeString(language)}.</p>
 <p>{t('sync.duration')} {number(m.DurationMS)} ms · {t('sync.mean')} {number(status.mean)} ms · {t('sync.median')} {number(status.median)} ms · {t('sync.max')} {number(status.max)} ms · {t('sync.success')} {number(status.success,1)}% {t('sync.in')} {number(status.samples)} {t('sync.samples')}.</p>
 <p>{number(m.Found)} {t('sync.found')} · {number(m.New)} {t('sync.new')} · {number(m.Updated)} {t('sync.updated')} · {number(m.Offline)} {t("sync.offlineCount")} · {number(m.WiFi.Enriched)} {t('sync.enriched')}</p>
 <details><summary>{t('sync.rest')} ({m.Endpoints?.length ?? 0})</summary><ul>{m.Endpoints?.map(e=><li key={e.Path}>{e.Path} · {e.DurationMS} ms · {e.Result}</li>)}</ul></details></>:<p>{t('sync.wait')}</p>}</section>
}
