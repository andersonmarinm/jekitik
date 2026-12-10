import {useTranslation,localizeMessage} from './i18n'
import {useEffect,useState,type FormEvent} from 'react'
type Rule={kind:string;value:string}
type Rules={items:Rule[];configured:string[]|null}
export function Protections({request}:{request:<T>(path:string,body?:object)=>Promise<T>}){
 const {t,language}=useTranslation()
 const [data,set]=useState<Rules>()
 const [error,fail]=useState('')
 useEffect(()=>{let active=true;request<Rules>('protections').then(v=>{if(active)set(v)}).catch(e=>{if(active)fail(e.message)});return()=>{active=false}},[request])
 async function change(rule:Rule,enabled:boolean){try{set(await request<Rules>('protections',{...rule,enabled}));fail('')}catch(e){fail(e instanceof Error?e.message:t('common.saveError'))}}
 function submit(e:FormEvent<HTMLFormElement>){e.preventDefault();const f=new FormData(e.currentTarget);void change({kind:String(f.get('kind')),value:String(f.get('value')).trim()},true)}
 return <section className="card diagnostic"><h2>{t('protection.title')}</h2><form onSubmit={submit}><label>{t('protection.identify')}<select name="kind"><option value="cidr">{t('protection.cidr')}</option><option value="device">{t('protection.device')}</option></select></label><label>{t('protection.value')}<input name="value" required /></label><button>{t('protection.add')}</button></form>
 {data?.configured?.map(v=><p key={v}>{v} · {t('protection.configured')}</p>)}{data?.items.map(r=><p key={r.kind+r.value}>{r.value} <button onClick={()=>void change(r,false)}>{t('protection.remove')}</button></p>)}{error&&<p role="alert">{localizeMessage(language,error)}</p>}</section>
}
