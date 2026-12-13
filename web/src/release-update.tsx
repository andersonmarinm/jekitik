import {useTranslation,localizeMessage} from './i18n'
import {useEffect,useRef,useState} from 'react'
import {ArrowUpCircle,RefreshCw,ShieldCheck} from 'lucide-react'
import itBlack from './assets/itexpert-black.webp?no-inline'
import itWhite from './assets/itexpert-white.webp?no-inline'

export const productVersion='V1.0 Beta3'
export const technicalRevision='V4.6 R25'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Release={Version:string;Revision:number;Series:string;Channel:string;Tag:string;Digest:string;Commit:string;Published:string;Notes:string[]}
export type ReleaseStatus={CurrentVersion:string;CurrentRevision:number;CurrentTag:string;Channel:string;AppNameConfigured:boolean;AppName:string;State:string;CheckedAt:number;Latest:Release|null;Error:string}
type Plan={TargetRevision:number;TargetTag:string;Digest:string;Backup:string;BackupSHA256:string;PreparedAt:number;Command:string;Channel:string;Image:string;Downgrade:boolean}
export function useReleaseStatus(request:Request,enabled:boolean){
 const [status,setStatus]=useState<ReleaseStatus>(),[checking,setChecking]=useState(false),[error,setError]=useState(''),[selectedChannel,setSelectedChannel]=useState('stable')
 const generation=useRef(0),manual=useRef(false),enabledRef=useRef(enabled);enabledRef.current=enabled
 useEffect(()=>{if(!enabled){generation.current++;manual.current=false;setChecking(false);setStatus(undefined);setError('');return}let live=true,timer:ReturnType<typeof setTimeout>
 const run=async()=>{if(!live)return;if(!document.hidden&&!manual.current){const id=++generation.current;try{const v=await request<ReleaseStatus>('releases');if(live&&id===generation.current){setStatus(v);setSelectedChannel(v.Channel);setError('')}}catch{if(live&&id===generation.current){setStatus(undefined);setError('release.queryError')}}}if(live)timer=setTimeout(run,15*60*1000)}
 void run();return()=>{live=false;clearTimeout(timer)}
 },[request,enabled])
 async function check(channel?:string){
  if(manual.current||!enabledRef.current)return
  manual.current=true;const id=++generation.current;setChecking(true);setError('')
  if(channel){setSelectedChannel(channel);setStatus(undefined)}
  try{const v=await request<ReleaseStatus>('releases',channel?{Action:'channel',Channel:channel}:{Action:'check'});if(enabledRef.current&&id===generation.current){setStatus(v);setSelectedChannel(v.Channel)}}
  catch{if(enabledRef.current&&id===generation.current){setStatus(undefined);setError('release.queryError')}}
  finally{if(id===generation.current){manual.current=false;setChecking(false)}}
 }
 return {status,checking,error,check,selectedChannel}
}
export function ReleaseCenter({request,status,checking,error,check,selectedChannel}:{request:Request;status?:ReleaseStatus;checking:boolean;error:string;check:(channel?:string)=>Promise<void>;selectedChannel:string}){
 const {t,language}=useTranslation()
 const fmtDate=(n:number)=>n?new Date(n*1000).toLocaleString(language):t('release.never')
 const [rollbackConfirm,setRollbackConfirm]=useState(false),[confirm,setConfirm]=useState(false),[busy,setBusy]=useState(false),[plan,setPlan]=useState<Plan>(),[message,setMessage]=useState('')
 const latest=!checking&&status?.Channel===selectedChannel?status.Latest:null
 const downgrade=status?.State==='older_channel'&&!!latest
 const available=(status?.State==='available'||downgrade)&&!!latest
 useEffect(()=>{setConfirm(false);setRollbackConfirm(false);setPlan(undefined);setMessage('')},[latest?.Digest,status?.State,status?.Channel])
 async function prepare(){
  if(checking||!available||!latest||!confirm||!status||(downgrade&&!rollbackConfirm))return
  setBusy(true);setPlan(undefined);setMessage('')
  try{setPlan(await request<Plan>('releases',{Action:'prepare',Confirm:true,Revision:latest.Revision,Digest:latest.Digest,Channel:status.Channel,AllowDowngrade:downgrade&&rollbackConfirm}))}catch(e){setMessage(e instanceof Error?e.message:t('release.prepareError'))}finally{setBusy(false)}
 }
 const state=checking?"checking":status?.State
 return <section className="card update-center">
  <div className="update-current"><ShieldCheck size={26}/><div><strong>{status?.CurrentVersion??productVersion}</strong><p>{status?'V4.6 R'+status.CurrentRevision:technicalRevision}</p></div></div>
  <label>{t('release.channel')}<select aria-label={t('release.channel')} value={selectedChannel} disabled={checking||busy} onChange={e=>void check(e.target.value)}><option value="stable">{t('release.stable')}</option><option value="beta">{t('release.beta')}</option></select></label><p>{selectedChannel==="beta"?t('release.betaHelp'):t('release.stableHelp')}</p><div className="update-status" role="status">{state==='checking'?t('release.checking'):state==='available'?t('newVersion'):state==='current'?t('release.current'):state==='older_channel'?t('release.older'):state==='unavailable'?t('release.unavailable'):t('release.pending')}</div>
  <div className="update-release update-changelog" aria-live="polite" aria-busy={checking}>
   <h3>Changelog</h3>
   {latest?<><strong className="changelog-version">{latest.Revision>=24&&latest.Version==='V1.0 Beta2'?'V1.0 Beta3':latest.Revision>=18&&latest.Revision<=23&&latest.Version==='V1.0 Beta2'?'V1.0 Beta2.1':latest.Version} — V{latest.Series} R{latest.Revision}</strong>
   <p>{t('release.channelLabel')} {latest.Channel==='stable'?'Stable':'Beta'} · {t('release.published')} {new Date(latest.Published).toLocaleString(language)}</p>
   {latest.Notes.length>0?<ul>{latest.Notes.map((n,i)=><li key={i}>{n}</li>)}</ul>:<p>{t('release.noNotes')}</p>}
   <a href={'https://github.com/andersonmarinm/jekitik/blob/'+latest.Commit+'/CHANGELOG.md'} target="_blank" rel="noopener noreferrer">{t('release.fullLog')}</a>
   </>:<p>{checking?t('release.loadingNotes'):t('release.noLog')}</p>}
  </div>
  <p>{t('release.lastCheck')} {fmtDate(status?.CheckedAt??0)}</p>
  {(error||status?.Error)&&<p className="notice">{localizeMessage(language,error||status?.Error)}</p>}
  <button type="button" disabled={checking||busy} onClick={()=>void check()}><RefreshCw size={17}/> {checking?t('release.checkingShort'):t('release.check')}</button>
  {available&&latest&&<div className="update-release">
   <details><summary>{t('release.image')}</summary><p>{latest.Tag}</p><p>{latest.Digest}</p><p>Commit: {latest.Commit}</p></details>
   {downgrade&&<p className="notice">{t('release.rollbackWarning')}</p>}<><p className="notice">{t('release.updateWarning')}</p>
    <label className="checkbox"><input type="checkbox" checked={confirm} disabled={busy} onChange={e=>setConfirm(e.target.checked)}/> {t('release.confirm')}</label>
    <>{downgrade&&<label className="checkbox"><input type="checkbox" checked={rollbackConfirm} disabled={busy} onChange={e=>setRollbackConfirm(e.target.checked)}/> {t('release.confirmRollback')}</label>}</><button className="primary" disabled={!confirm||busy||(downgrade&&!rollbackConfirm)} onClick={()=>void prepare()}><ArrowUpCircle size={18}/> {busy?t('release.preparing') : downgrade?t('release.prepareRollback'):t('release.update')}</button>
   </>
  </div>}
  {message&&<p role="alert" className="error">{localizeMessage(language,message)}</p>}
  {plan&&<div className="update-release"><h3>{t('release.prepared')}</h3><p>{t('release.snapshot')} {plan.Backup}</p><details><summary>{t('release.sha')}</summary><p>{plan.BackupSHA256}</p></details><p>{t('release.channelLabel')}: {plan.Channel==="stable"?"Stable":"Beta"}. {t('release.instructions')}</p><pre className="diagnostic-output">{plan.Image}</pre><button onClick={()=>void navigator.clipboard.writeText(plan.Image).catch(()=>setMessage(t('release.manualImage')))}>{t('release.copyImage')}</button>{plan.Command&&<><p>{t('release.verifyName')}</p><pre className="diagnostic-output">{plan.Command}</pre><button onClick={()=>void navigator.clipboard.writeText(plan.Command).catch(()=>setMessage(t('release.manualCommand')))}>{t('release.copyCommand')}</button></>}<p>{t('release.noCleanup')}</p></div>}
  <p className="muted">{t('release.footer')}</p>
  <div className="update-about" aria-label={t('release.about')}><h3>{t('release.about')}</h3><p>{status?.CurrentVersion??productVersion} · {status?'V4.6 R'+status.CurrentRevision:technicalRevision}</p><div className="about-owner"><div><span className="muted">{t('release.owner')}</span><strong>IT Expert</strong></div><span className="itexpert-mark"><img className="itexpert-black" src={itBlack} alt="IT Expert"/><img className="itexpert-white" src={itWhite} alt="IT Expert"/></span></div><div className="about-developer"><span className="muted">{t('release.developer')}</span><strong>Anderson M. Matozinhos</strong><a href="mailto:anderson@itexpert.com.br">anderson@itexpert.com.br</a></div><p>{t('release.license')}: GNU GPLv3</p><a href="https://github.com/andersonmarinm/jekitik" target="_blank" rel="noopener noreferrer">{t('release.github')}</a></div>
 </section>
}
