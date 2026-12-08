import {useEffect,useState} from 'react'
type Run={Start:string;End:string;State:string;DurationMS:number;Found:number;New:number;Updated:number;Offline:number;WiFi:{Enriched:number};Endpoints:{Path:string;Result:string;DurationMS:number}[]}
type Status={latest:Run|null;next?:string;mean?:number;median?:number;max?:number;success?:number;samples:number}
export function Sync({request}:{request:<T>(path:string)=>Promise<T>}) {
 const [status,set]=useState<Status>()
 const [error,fail]=useState(false)
 useEffect(()=>{let active=true;async function refresh(){try{const value=await request<Status>('sync');if(active){set(value);fail(false)}}catch{if(active)fail(true)}}void refresh();const timer=setInterval(refresh,30000);return()=>{active=false;clearInterval(timer)}},[request])
 const m=status?.latest
 return <section className="card diagnostic"><h2>Sincronização do inventário</h2>
 {error && <p role="alert">Diagnóstico temporariamente indisponível.</p>}
 {m && status ? <><p>Estado: {({connected:'conectado',partial:'parcial',error:'falha',unconfigured:'sem configuração'} as Record<string,string>)[m.State]}. Última conclusão: {new Date(m.End).toLocaleString('pt-BR')}. Próxima coleta prevista: {status.next && new Date(status.next).toLocaleTimeString('pt-BR')}.</p>
 <p>Última duração: {m.DurationMS} ms · Média: {status.mean?.toFixed(0)} ms · Mediana: {status.median} ms · Máxima: {status.max} ms · Sucesso: {status.success?.toFixed(1)}% em {status.samples} coletas.</p>
 <p>{m.Found} encontrados · {m.New} novos · {m.Updated} revisados · {m.Offline} offline · {m.WiFi.Enriched} enriquecidos por Wi-Fi.</p>
 <details><summary>Consultas REST ({m.Endpoints?.length ?? 0})</summary><ul>{m.Endpoints?.map(e=><li key={e.Path}>{e.Path} · {e.DurationMS} ms · {e.Result}</li>)}</ul></details></>:<p>Aguardando a primeira sincronização.</p>}</section>
}
