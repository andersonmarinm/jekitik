import {useEffect,useRef,useState} from 'react'
import {ArrowUpCircle,RefreshCw,ShieldCheck} from 'lucide-react'

export const productVersion='V1.0 Beta2.1'
export const technicalRevision='V4.6 R19'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Release={Version:string;Revision:number;Series:string;Channel:string;Tag:string;Digest:string;Commit:string;Published:string;Notes:string[]}
export type ReleaseStatus={CurrentVersion:string;CurrentRevision:number;CurrentTag:string;Channel:string;AppNameConfigured:boolean;AppName:string;State:string;CheckedAt:number;Latest:Release|null;Error:string}
type Plan={TargetRevision:number;TargetTag:string;Digest:string;Backup:string;BackupSHA256:string;PreparedAt:number;Command:string;Channel:string;Image:string;Downgrade:boolean}
const fmtDate=(n:number)=>n?new Date(n*1000).toLocaleString('pt-BR'):'Ainda não verificado'
export function useReleaseStatus(request:Request,enabled:boolean){
 const [status,setStatus]=useState<ReleaseStatus>(),[checking,setChecking]=useState(false),[error,setError]=useState(''),[selectedChannel,setSelectedChannel]=useState('stable')
 const generation=useRef(0),manual=useRef(false),enabledRef=useRef(enabled);enabledRef.current=enabled
 useEffect(()=>{if(!enabled){generation.current++;manual.current=false;setChecking(false);setStatus(undefined);setError('');return}let live=true,timer:ReturnType<typeof setTimeout>
 const run=async()=>{if(!live)return;if(!document.hidden&&!manual.current){const id=++generation.current;try{const v=await request<ReleaseStatus>('releases');if(live&&id===generation.current){setStatus(v);setSelectedChannel(v.Channel);setError('')}}catch{if(live&&id===generation.current){setStatus(undefined);setError('Não foi possível consultar a central de atualização.')}}}if(live)timer=setTimeout(run,15*60*1000)}
 void run();return()=>{live=false;clearTimeout(timer)}
 },[request,enabled])
 async function check(channel?:string){
  if(manual.current||!enabledRef.current)return
  manual.current=true;const id=++generation.current;setChecking(true);setError('')
  if(channel){setSelectedChannel(channel);setStatus(undefined)}
  try{const v=await request<ReleaseStatus>('releases',channel?{Action:'channel',Channel:channel}:{Action:'check'});if(enabledRef.current&&id===generation.current){setStatus(v);setSelectedChannel(v.Channel)}}
  catch{if(enabledRef.current&&id===generation.current){setStatus(undefined);setError('Não foi possível consultar a central de atualização.')}}
  finally{if(id===generation.current){manual.current=false;setChecking(false)}}
 }
 return {status,checking,error,check,selectedChannel}
}
export function ReleaseCenter({request,status,checking,error,check,selectedChannel}:{request:Request;status?:ReleaseStatus;checking:boolean;error:string;check:(channel?:string)=>Promise<void>;selectedChannel:string}){
 const [rollbackConfirm,setRollbackConfirm]=useState(false),[confirm,setConfirm]=useState(false),[busy,setBusy]=useState(false),[plan,setPlan]=useState<Plan>(),[message,setMessage]=useState('')
 const latest=!checking&&status?.Channel===selectedChannel?status.Latest:null
 const downgrade=status?.State==='older_channel'&&!!latest
 const available=(status?.State==='available'||downgrade)&&!!latest
 useEffect(()=>{setConfirm(false);setRollbackConfirm(false);setPlan(undefined);setMessage('')},[latest?.Digest,status?.State,status?.Channel])
 async function prepare(){
  if(checking||!available||!latest||!confirm||!status||(downgrade&&!rollbackConfirm))return
  setBusy(true);setPlan(undefined);setMessage('')
  try{setPlan(await request<Plan>('releases',{Action:'prepare',Confirm:true,Revision:latest.Revision,Digest:latest.Digest,Channel:status.Channel,AllowDowngrade:downgrade&&rollbackConfirm}))}catch(e){setMessage(e instanceof Error?e.message:'Falha ao preparar atualização.')}finally{setBusy(false)}
 }
 const state=checking?"checking":status?.State
 return <section className="card update-center">
  <div className="update-current"><ShieldCheck size={26}/><div><strong>{status?.CurrentVersion??productVersion}</strong><p>{status?'V4.6 R'+status.CurrentRevision:technicalRevision}</p></div></div>
  <label>Canal de atualização<select aria-label="Canal de atualização" value={selectedChannel} disabled={checking||busy} onChange={e=>void check(e.target.value)}><option value="stable">Stable — Versão corrente</option><option value="beta">Beta — Versão em desenvolvimento</option></select></label><p>{selectedChannel==="beta"?"Beta: pode apresentar falhas e mudanças ainda em validação.":"Stable: versões promovidas para uso corrente."}</p><div className="update-status" role="status">{state==='checking'?'Verificando canal…':state==='available'?'Nova versão disponível':state==='current'?'Você está na versão anunciada':state==='older_channel'?'O canal selecionado oferece uma revisão anterior':state==='unavailable'?'Não foi possível verificar novas versões':'Verificação de versão pendente'}</div>
  <div className="update-release update-changelog" aria-live="polite" aria-busy={checking}>
   <h3>Changelog</h3>
   {latest?<><strong className="changelog-version">{(latest.Revision===18||latest.Revision===19)&&latest.Version==='V1.0 Beta2'?'V1.0 Beta2.1':latest.Version} — V{latest.Series} R{latest.Revision}</strong>
   <p>Canal {latest.Channel==='stable'?'Stable':'Beta'} · Publicada em {new Date(latest.Published).toLocaleString('pt-BR')}</p>
   {latest.Notes.length>0?<ul>{latest.Notes.map((n,i)=><li key={i}>{n}</li>)}</ul>:<p>Não há notas publicadas para esta revisão.</p>}
   <a href={'https://github.com/andersonmarinm/jekitik/blob/'+latest.Commit+'/CHANGELOG.md'} target="_blank" rel="noopener noreferrer">Ver changelog completo no GitHub</a>
   </>:<p>{checking?'Consultando as novidades e correções do canal selecionado…':'Changelog indisponível até a confirmação da versão publicada.'}</p>}
  </div>
  <p>Última verificação: {fmtDate(status?.CheckedAt??0)}</p>
  {(error||status?.Error)&&<p className="notice">{error||status?.Error}</p>}
  <button type="button" disabled={checking||busy} onClick={()=>void check()}><RefreshCw size={17}/> {checking?'Verificando…':'Verificar atualizações'}</button>
  {available&&latest&&<div className="update-release">
   <details><summary>Identificação da imagem OCI</summary><p>{latest.Tag}</p><p>{latest.Digest}</p><p>Commit: {latest.Commit}</p></details>
   {downgrade&&<p className="notice">Atenção: retornar a uma revisão anterior pode exigir restaurar um backup compatível. Verifique as migrações e a compatibilidade do volume antes de executar.</p>}<><p className="notice">A atualização será executada pelo administrador no RouterOS Apps. O portal prepara uma cópia SQLite local; a troca da imagem reinicia o container e pode interromper DNS e acesso ao portal. Garanta contingência e backup externo do volume e segredos antes de continuar.</p>
    <label className="checkbox"><input type="checkbox" checked={confirm} disabled={busy} onChange={e=>setConfirm(e.target.checked)}/> Confirmei o backup externo, a janela de manutenção e a contingência DNS. Aceito substituir a cópia SQLite local anterior.</label>
    <>{downgrade&&<label className="checkbox"><input type="checkbox" checked={rollbackConfirm} disabled={busy} onChange={e=>setRollbackConfirm(e.target.checked)}/> Confirmo o retorno para uma revisão anterior e verifiquei a compatibilidade do volume.</label>}</><button className="primary" disabled={!confirm||busy||(downgrade&&!rollbackConfirm)} onClick={()=>void prepare()}><ArrowUpCircle size={18}/> {busy?'Preparando…' : downgrade?'Preparar retorno de versão':'Atualizar JekiTik'}</button>
   </>
  </div>}
  {message&&<p role="alert" className="error">{message}</p>}
  {plan&&<div className="update-release"><h3>Atualização preparada — execução pendente</h3><p>Snapshot SQLite verificado: {plan.Backup}</p><details><summary>SHA-256 do backup</summary><p>{plan.BackupSHA256}</p></details><p>Canal: {plan.Channel==="stable"?"Stable":"Beta"}. No RouterOS, edite somente a imagem do serviço portal no YAML do app desta instância para a tag imutável verificada abaixo, preservando volume, rede e segredos. Depois use Apps → Update.</p><pre className="diagnostic-output">{plan.Image}</pre><button onClick={()=>void navigator.clipboard.writeText(plan.Image).catch(()=>setMessage("Copie a imagem manualmente."))}>Copiar imagem</button>{plan.Command&&<><p>Após conferir o nome real do app:</p><pre className="diagnostic-output">{plan.Command}</pre><button onClick={()=>void navigator.clipboard.writeText(plan.Command).catch(()=>setMessage("Copie o comando manualmente."))}>Copiar comando</button></>}<p>Não use Cleanup nem Remove. Após o reinício, reabra o portal e confira a revisão instalada. Se o canal mudar entre preparação e execução, confira a versão novamente. O snapshot não substitui backup do volume e segredos.</p></div>}
  <p className="muted">O canal verifica a publicação oficial e os digests OCI. Nenhum pacote é instalado automaticamente pelo portal. A atualização do navegador/PWA é independente.</p>
  <div className="update-about" aria-label="Sobre o JekiTik"><h3>Sobre o JekiTik</h3><p>{status?.CurrentVersion??productVersion} · {status?'V4.6 R'+status.CurrentRevision:technicalRevision}</p><p>GNU GPLv3</p><a href="https://github.com/andersonmarinm/jekitik" target="_blank" rel="noopener noreferrer">Projeto no GitHub</a></div>
 </section>
}
