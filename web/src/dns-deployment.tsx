import {useTranslation,localizeMessage} from './i18n'
import {useState} from 'react'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Network={Address:string;Gateway:string;Domain:string;DNS:string;Options:string;OptionSet:string}
type Plan={network:Network;apply:string;rollback:string;executed:boolean}
export function DNSDeployment({request}:{request:Request}){
 const {t,language}=useTranslation()
 const [networks,setNetworks]=useState<Network[]>([]),[network,setNetwork]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[plan,setPlan]=useState<Plan>(),[confirm,setConfirm]=useState(false)
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');try{await fn()}catch(e){setError(e instanceof Error?e.message:t('deployment.error'))}finally{setBusy(false)}}
 return <div className="card"><h2>{t('deployment.title')}</h2><p>{t('deployment.help')}</p><button disabled={busy} onClick={()=>void run(async()=>{setPlan(undefined);setNetwork('');setConfirm(false);const v=await request<{networks:Network[]}>('dns/deployment');setNetworks(v.networks)})}>{t('deployment.query')}</button>{networks.length>0&&<><label>{t('deployment.network')}<select value={network} onChange={e=>{setNetwork(e.target.value);setPlan(undefined);setConfirm(false)}}><option value="">{t('common.select')}</option>{networks.map(n=><option key={n.Address} value={n.Address}>{n.Address} · {t("deployment.currentDNS")} {n.DNS||t('deployment.inherited')}</option>)}</select></label><label className="checkbox"><input type="checkbox" checked={confirm} onChange={e=>{setConfirm(e.target.checked);setPlan(undefined)}}/>{t('deployment.confirm')}</label><button disabled={busy||!network||!confirm} onClick={()=>void run(async()=>setPlan(await request<Plan>('dns/deployment',{Network:network,Confirm:true})))}>{t('deployment.generate')}</button></>}{plan&&<><p className="notice">{t('deployment.warning')}</p><label>{t('deployment.apply')}<textarea readOnly rows={9} value={plan.apply}/></label><label>{t('deployment.rollback')}<textarea readOnly rows={9} value={plan.rollback}/></label></>}{error&&<p role="alert" className="error">{localizeMessage(language,error)}</p>}</div>
}
