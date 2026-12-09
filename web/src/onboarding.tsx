import {useEffect,useRef,useState,type FormEvent} from 'react'
import {Router,Copy,ShieldCheck,Terminal,ArrowRight} from 'lucide-react'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Generated={script:string;manual?:boolean}
export function Onboarding({request,done,logout,editing=false}:{request:Request;done:()=>void;logout:()=>void;editing?:boolean}){
 const [url,setURL]=useState('https://'),[source,setSource]=useState(/^\d+\.\d+\.\d+\.\d+$/.test(location.hostname)?location.hostname:''),[ca,setCA]=useState('')
 const [username,setUsername]=useState('jekitik'),[password,setPassword]=useState(''),[mode,setMode]=useState<'generate'|'manual'>('manual')
 const [script,setScript]=useState(''),[ready,setReady]=useState(false),[error,setError]=useState(''),[busy,setBusy]=useState(false),[copied,setCopied]=useState(false),[restart,setRestart]=useState(false)
 const [connectIP,setConnectIP]=useState(''),[confirmReset,setConfirmReset]=useState(false),[resetNotice,setResetNotice]=useState(false)
 const [discovery,setDiscovery]=useState(''),sourceEdited=useRef(false)
 const ipEdited=useRef(false)
 const urlEdited=useRef(false)
 useEffect(()=>{let live=true;request<{url:string;connectIP?:string;sourceIP?:string;discovery?:string}>('onboarding/defaults').then(v=>{if(live&&!urlEdited.current&&v.url)setURL(current=>current==='https://'?v.url:current);if(live&&!ipEdited.current&&v.connectIP)setConnectIP(current=>current||v.connectIP||'');if(live&&!sourceEdited.current&&v.sourceIP)setSource(v.sourceIP);if(live&&v.discovery)setDiscovery(v.discovery)}).catch(()=>{});return()=>{live=false}},[request])
 async function reset(){setBusy(true);setError('');try{await request('onboarding/reset',{confirm:true});changed();setPassword('');setConfirmReset(false);setResetNotice(true)}catch(e){setError(e instanceof Error?e.message:'Falha ao descartar tentativa.')}finally{setBusy(false)}}
 function changed(){setResetNotice(false);setScript('');setReady(false);setRestart(false);setCopied(false)}
 async function generate(e:FormEvent){e.preventDefault();setBusy(true);setError('');changed();try{
  const v=await request<Generated>('onboarding/generate',{URL:url,ConnectIP:connectIP,Source:source,Username:username,CA:ca,...(mode==='manual'?{Password:password}:{})})
  setScript(v.script);setReady(v.manual===true||v.script.length>0);setPassword('')
 }catch(e){setError(e instanceof Error?e.message:'Falha ao preparar configuração.')}finally{setBusy(false)}}
 async function connect(){setBusy(true);setError('');try{
  const v=await request<{connected:boolean;restartRequired?:boolean}>('onboarding/connect',{})
  setScript('');setReady(false);if(v.restartRequired){setRestart(true)}else{done()}
 }catch(e){setError(e instanceof Error?e.message:'Falha na conexão.')}finally{setBusy(false)}}
 async function copy(){try{await navigator.clipboard.writeText(script);setCopied(true)}catch{setError('Selecione o script e copie manualmente.')}}
 return <section className="card onboarding"><div className="card-heading"><span className="tile blue"><Router/></span><div><h1>{editing?'Alterar conexão MikroTik':'Conectar ao MikroTik'}</h1><p>REST HTTPS com conta dedicada e validação de certificado.</p></div></div>
 <form onSubmit={generate}><label>URL REST HTTPS do MikroTik (inclua a porta, se diferente de 443)<input value={url} onChange={e=>{urlEdited.current=true;setURL(e.target.value);changed()}} required placeholder="https://router.exemplo.local:8443" type="url"/></label>
 {discovery==='detected'&&<p className="notice">Endereço HTTPS detectado no gateway. Confirme a URL antes de testar a credencial.</p>}
 {discovery==='manual'&&<p className="notice">Não foi possível identificar um único serviço REST HTTPS confiável nas portas usuais. Informe o hostname e a porta do www-ssl manualmente.</p>}
 <label>IP privado de conexão (opcional)<input value={connectIP} onChange={e=>{ipEdited.current=true;setConnectIP(e.target.value);changed()}} placeholder="192.168.88.1"/><small>Conecta diretamente ao IP privado, mantendo o hostname da URL e a validação TLS. Não altera o DNS.</small></label>
 <label>IPv4 de origem do container<input value={source} onChange={e=>{sourceEdited.current=true;setSource(e.target.value);changed()}} required placeholder="192.168.88.10"/></label>
 <label>Usuário REST dedicado<input value={username} onChange={e=>{setUsername(e.target.value);changed()}} required minLength={3} maxLength={24} pattern="[A-Za-z0-9][A-Za-z0-9_.-]{2,23}" autoComplete="off"/></label>
 <label>Modo de configuração<select value={mode} onChange={e=>{setMode(e.target.value==='manual'?'manual':'generate');setPassword('');changed()}}><option value="manual">Usar conta dedicada já provisionada</option><option value="generate">Gerar script de criação de conta</option></select></label>
 {mode==='manual'&&<label>Senha REST<input type="password" value={password} onChange={e=>{setPassword(e.target.value);changed()}} autoComplete="new-password" required minLength={12} maxLength={256}/></label>}
 <details><summary>Certificado de autoridade privada (opcional)</summary><label>CA em PEM<textarea value={ca} onChange={e=>{setCA(e.target.value);changed()}} rows={4} maxLength={32768}/></label></details>
 <p className="notice">Use uma conta de leitura exclusiva e restrita ao IP deste container. A aplicação usa somente HTTPS e valida TLS. O script não altera serviços, firewall ou contas existentes; se REST HTTP estiver ativo, a criação automática será recusada até revisão administrativa. Não reutilize credenciais de produção.</p>
 <button className="primary" disabled={busy}><Terminal size={18}/>{mode==='manual'?'Preparar conexão':'Gerar script'}</button></form>
 {script&&<section className="onboarding-script"><h2>Script de criação de conta</h2><p>Contém uma senha gerada. Execute somente após autorização administrativa. Não compartilhe nem grave em histórico desprotegido.</p><textarea aria-label="Script de integração" readOnly value={script} rows={10} spellCheck={false} autoComplete="off"/><button className="primary" disabled={busy} onClick={copy}><Copy size={18}/>{copied?'Copiado':'Copiar script'}</button></section>}
 {ready&&<section><h2>Validar conexão</h2><p>As consultas obrigatórias serão testadas antes de confirmar a configuração. A conta de produção não será alterada.</p><button className="primary" disabled={busy} onClick={connect}><ShieldCheck size={18}/>Testar e conectar <ArrowRight size={16}/></button></section>}
 {restart&&<p role="status" className="notice">Nova conexão validada e salva. Reinicie somente este container pelo fluxo administrativo autorizado para ativá-la. A sessão atual ainda usa a configuração anterior.</p>}
 <button type="button" className="icon" disabled={busy} onClick={()=>setConfirmReset(true)}>Descartar tentativa pendente</button>
 {confirmReset&&<section><p className="notice">Descarta apenas os parâmetros e a senha pendentes deste portal. Se você já executou um script no MikroTik, a conta criada continua lá. A conexão ativa e os dados não serão alterados.</p><button type="button" className="primary" disabled={busy} onClick={reset}>Confirmar descarte</button><button type="button" className="icon" disabled={busy} onClick={()=>setConfirmReset(false)}>Voltar</button></section>}
 {resetNotice&&<p role="status" className="notice">Tentativa descartada. Escolha o modo de configuração e prepare novamente.</p>}
 {error&&<p role="alert" className="error">{error}</p>}{!editing&&<button className="icon" disabled={busy} onClick={logout}>Sair</button>}</section>
}
