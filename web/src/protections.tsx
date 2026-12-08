import {useEffect,useState,type FormEvent} from 'react'
type Rule={kind:string;value:string}
type Rules={items:Rule[];configured:string[]|null}
export function Protections({request}:{request:<T>(path:string,body?:object)=>Promise<T>}){
 const [data,set]=useState<Rules>()
 const [error,fail]=useState('')
 useEffect(()=>{let active=true;request<Rules>('protections').then(v=>{if(active)set(v)}).catch(e=>{if(active)fail(e.message)});return()=>{active=false}},[request])
 async function change(rule:Rule,enabled:boolean){try{set(await request<Rules>('protections',{...rule,enabled}));fail('')}catch(e){fail(e instanceof Error?e.message:'Falha ao salvar.')}}
 function submit(e:FormEvent<HTMLFormElement>){e.preventDefault();const f=new FormData(e.currentTarget);void change({kind:String(f.get('kind')),value:String(f.get('value')).trim()},true)}
 return <section className="card diagnostic"><h2>Proteção administrativa</h2><form onSubmit={submit}><label>Identificar por<select name="kind"><option value="cidr">Rede CIDR</option><option value="device">ID do dispositivo</option></select></label><label>Rede ou ID<input name="value" required /></label><button>Adicionar proteção</button></form>
 {data?.configured?.map(v=><p key={v}>{v} · Configurada no servidor</p>)}{data?.items.map(r=><p key={r.kind+r.value}>{r.value} <button onClick={()=>void change(r,false)}>Retirar proteção</button></p>)}{error&&<p role="alert">{error}</p>}</section>
}
