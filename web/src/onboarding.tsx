import {useTranslation,localizeMessage} from './i18n'
import {metricLabel} from './i18n/metric-labels'
import {useEffect,useRef,useState,type FormEvent} from 'react'
import {Router,Copy,ShieldCheck,Terminal,ArrowRight} from 'lucide-react'
type Request=<T>(path:string,payload?:object)=>Promise<T>
type Protocol='ssh'|'api'|'api-ssl'|'rest'
type Generated={script:string;manual?:boolean}
type Check={name:string;state:'ok'|'failed'|'unavailable';detail?:string}
type Service={protocol:Protocol;port:number;tcp:boolean;fingerprint?:string}
const ports:Record<Protocol,number>={ssh:22,api:8728,'api-ssl':8729,rest:443}
const descriptions:Record<Protocol,string>={
 ssh:'Criptografado, sem certificado HTTPS do RouterOS. Prefira chave exclusiva e confira a fingerprint por um canal confiável.',
 api:'Sem criptografia. Use somente em segmento local comprovadamente isolado, com firewall e restrição de origem. Nunca exponha à internet.',
 'api-ssl':'API criptografada; exige certificado confiável que identifique o roteador.',
 rest:'REST HTTPS com conta dedicada e validação do certificado do RouterOS.'
}
export function Onboarding({request,done,logout,editing=false}:{request:Request;done:()=>void;logout:()=>void;editing?:boolean}){
 const {language}=useTranslation(),loc=(value:string)=>metricLabel(language,value)

 const [protocol,setProtocol]=useState<Protocol>('api'),[port,setPort]=useState(String(ports.api))
 const [url,setURL]=useState('https://'),[source,setSource]=useState(/^\d+\.\d+\.\d+\.\d+$/.test(location.hostname)?location.hostname:''),[ca,setCA]=useState('')
 const [username,setUsername]=useState('jekitik'),[password,setPassword]=useState(''),[mode,setMode]=useState<'generate'|'manual'>('generate')
 const [script,setScript]=useState(''),[ready,setReady]=useState(false),[error,setError]=useState(''),[busy,setBusy]=useState(false),[copied,setCopied]=useState(false),[restart,setRestart]=useState(false)
 const [connectIP,setConnectIP]=useState(''),[confirmReset,setConfirmReset]=useState(false),[resetNotice,setResetNotice]=useState(false)
 const [discovery,setDiscovery]=useState(''),[tlsHost,setTLSHost]=useState(''),[fingerprint,setFingerprint]=useState(''),[isolated,setIsolated]=useState(false)
 const [checks,setChecks]=useState<Check[]>([]),[rollback,setRollback]=useState(false)
 const [services,setServices]=useState<Service[]>([]),[detecting,setDetecting]=useState(false)
 const sourceEdited=useRef(false),ipEdited=useRef(false),urlEdited=useRef(false)
 useEffect(()=>{let live=true;request<{url:string;connectIP?:string;sourceIP?:string;discovery?:string;rollbackAvailable?:boolean}>('onboarding/defaults').then(v=>{
   if(live&&!urlEdited.current&&v.url)setURL(current=>current==='https://'?v.url:current)
   if(live&&!ipEdited.current&&v.connectIP)setConnectIP(current=>current||v.connectIP||'')
   if(live&&!sourceEdited.current&&v.sourceIP)setSource(v.sourceIP)
   if(live&&v.discovery)setDiscovery(v.discovery)
   if(live)setRollback(!!v.rollbackAvailable)
 }).catch(()=>{});return()=>{live=false}},[request])
 function changed(){setResetNotice(false);setScript('');setReady(false);setRestart(false);setCopied(false);setChecks([])}
 function changeProtocol(p:Protocol){setProtocol(p);setPort(String(ports[p]));setPassword('');setIsolated(false);setError('');changed()}
 function captureError(e:unknown,fallback:string){
   setError(e instanceof Error?e.message:fallback)
   if(e&&typeof e==='object'&&'checks' in e&&Array.isArray(e.checks))setChecks(e.checks as Check[])
 }
 async function reset(){setBusy(true);setError('');try{await request('onboarding/reset',{confirm:true});changed();setPassword('');setConfirmReset(false);setResetNotice(true)}catch(e){captureError(e,loc("Falha ao descartar tentativa."))}finally{setBusy(false)}}
 async function generate(e:FormEvent){e.preventDefault();setBusy(true);setError('');changed();try{
  const common={Protocol:protocol,ConnectIP:connectIP,Source:source,Username:username,...(mode==='manual'?{Password:password}:{})}
  const fields=protocol==='rest'?{URL:url,CA:ca}:protocol==='ssh'?{Port:Number(port),Fingerprint:fingerprint}:protocol==='api-ssl'?{Port:Number(port),TLSHost:tlsHost,CA:ca}:{Port:Number(port),Isolated:isolated}
  const v=await request<Generated>('onboarding/generate',{...common,...fields})
  setScript(v.script);setReady(v.manual===true||v.script.length>0);setPassword('')
 }catch(e){captureError(e,loc("Falha ao preparar configuração."))}finally{setBusy(false)}}
 async function connect(){setBusy(true);setError('');setChecks([]);try{
  const v=await request<{connected:boolean;restartRequired?:boolean;checks?:Check[]}>('onboarding/connect',{})
  setChecks(v.checks??[]);setScript('');setReady(false);if(v.restartRequired){setRestart(true)}else{done()}
 }catch(e){captureError(e,loc("Falha na conexão."))}finally{setBusy(false)}}
 async function restore(){if(!window.confirm(loc("Validar e restaurar a conexão anterior? Será necessário reiniciar somente este container.")))return
  setBusy(true);setError('');try{const v=await request<{checks?:Check[]}>('onboarding/rollback',{confirm:true});changed();setChecks(v.checks??[]);setRestart(true)}catch(e){captureError(e,loc("Falha ao restaurar conexão."))}finally{setBusy(false)}}
 async function detect(){setDetecting(true);setError('');try{const v=await request<{services:Service[]}>('onboarding/services');setServices(v.services)}catch(e){captureError(e,loc("Falha na descoberta."))}finally{setDetecting(false)}}
 async function copy(){try{await navigator.clipboard.writeText(script);setCopied(true)}catch{setError(loc("Selecione o script e copie manualmente."))}}
 return <section className="card onboarding"><div className="card-heading"><span className="tile blue"><Router/></span><div><h1>{editing?loc("Alterar conexão MikroTik"):loc("Conectar ao MikroTik")}</h1><p>{loc("Escolha como o JekiTik consulta seu RouterOS.")}</p></div></div>
 <form onSubmit={generate}>
 <label>{loc("Método de comunicação")}<select aria-label={loc("Método de comunicação")} value={protocol} disabled={busy||restart} onChange={e=>changeProtocol(e.target.value as Protocol)}><option value="api">{loc("API nativa — rede isolada (padrão)")}</option><option value="ssh">{loc("SSH — criptografado (recomendado para segurança)")}</option><option value="api-ssl">{loc("API-SSL — criptografada")}</option><option value="rest">{loc("REST HTTPS — avançado")}</option></select></label>
 <p className="notice">{loc(descriptions[protocol])}</p>
 <button type="button" className="icon" disabled={busy||detecting} onClick={detect}>{detecting?loc("Consultando gateway…"):loc("Detectar serviços no gateway")}</button>
 {!!services.length&&<details open><summary>{loc("Serviços detectados (somente TCP)")}</summary>{services.map(s=><p key={s.protocol+':'+s.port}>{s.protocol.toUpperCase()} · {s.port} · {s.tcp?loc("Porta acessível"):loc("Indisponível")}{s.fingerprint&&<><br/>{loc("Fingerprint SSH observada (não verificada):")} <code style={{overflowWrap:'anywhere'}}>{s.fingerprint}</code></>}</p>)}<p>{loc("Uma porta acessível não comprova o protocolo, a identidade ou as permissões. Compare a fingerprint com a fonte administrativa confiável antes de confirmar.")}</p></details>}
 {protocol==='rest'&&<>
 <label>{loc("URL REST HTTPS do MikroTik (inclua a porta, se diferente de 443)")}<input value={url} onChange={e=>{urlEdited.current=true;setURL(e.target.value);changed()}} required placeholder="https://router.exemplo.local:8443" type="url"/></label>
 {discovery==='detected'&&<p className="notice">{loc("Endereço HTTPS detectado. Confirme a URL.")}</p>}
 {discovery==='manual'&&<p className="notice">{loc("Não foi possível identificar um único serviço REST HTTPS confiável. Informe hostname e porta manualmente.")}</p>}
 </>}
 <label>{protocol==='rest'?loc("IP privado de conexão (opcional)"):loc("IP privado do MikroTik")}<input value={connectIP} onChange={e=>{ipEdited.current=true;setConnectIP(e.target.value);changed()}} required={protocol!=='rest'} placeholder="192.168.88.1"/></label>
 {protocol!=='rest'&&<label>{loc("Porta TCP")}<input aria-label={loc("Porta TCP")} type="number" min={1} max={65535} value={port} required onChange={e=>{setPort(e.target.value);changed()}}/></label>}
 <label>{loc("IPv4 de origem do container")}<input value={source} onChange={e=>{sourceEdited.current=true;setSource(e.target.value);changed()}} required placeholder="192.168.88.10"/></label>
 <label>{loc("Usuário dedicado")}<input value={username} onChange={e=>{setUsername(e.target.value);changed()}} required minLength={3} maxLength={24} pattern="[A-Za-z0-9][A-Za-z0-9_.-]{2,23}" autoComplete="off"/></label>
 {protocol==='ssh'&&<label>{loc("Fingerprint SHA256 da chave SSH do roteador")}<input value={fingerprint} onChange={e=>{setFingerprint(e.target.value);changed()}} placeholder="SHA256:…" required autoComplete="off"/><small>{loc("Confirme com a chave pública do próprio roteador ou em uma estação administrativa já confiável. Não aceite uma fingerprint desconhecida apenas para prosseguir.")}</small></label>}
 {protocol==='api'&&<label className="checkbox"><input type="checkbox" checked={isolated} required onChange={e=>{setIsolated(e.target.checked);changed()}}/>{loc("Confirmo que a API sem TLS está restrita a uma rede local isolada, protegida por firewall e sem exposição à internet.")}</label>}
 {protocol==='api-ssl'&&<label>{loc("Hostname do certificado (opcional se contém o IP)")}<input value={tlsHost} onChange={e=>{setTLSHost(e.target.value);changed()}} placeholder="router.exemplo.local"/></label>}
 <label>{loc("Modo de configuração")}<select value={mode} onChange={e=>{setMode(e.target.value==='manual'?'manual':'generate');setPassword('');changed()}}><option value="generate">{protocol==='ssh'?loc("Gerar script e chave pública SSH"):loc("Gerar script de criação de conta")}</option><option value="manual">{loc("Usar conta dedicada já provisionada")}</option></select></label>
 {mode==='manual'&&<label>{loc("Senha da conta dedicada")}<input type="password" value={password} onChange={e=>{setPassword(e.target.value);changed()}} autoComplete="new-password" required minLength={12} maxLength={256}/></label>}
 {(protocol==='rest'||protocol==='api-ssl')&&<details><summary>{loc("Certificado de autoridade privada (opcional)")}</summary><label>{loc("CA em PEM")}<textarea value={ca} onChange={e=>{setCA(e.target.value);changed()}} rows={4} maxLength={32768}/></label></details>}
 <p className="notice">{loc("Use uma conta de leitura exclusiva, restrita ao IP do container. O script não habilita serviços, nem altera firewall ou contas existentes. Se a porta estiver desabilitada ou a origem não for permitida, revise a configuração no WinBox antes de executar o script.")}</p>
 <button className="primary" disabled={busy||restart}><Terminal size={18}/>{mode==='manual'?loc("Preparar conexão"):loc("Gerar script")}</button></form>
 {script&&<section className="onboarding-script"><h2>{loc("Script de criação de conta")}</h2><p>{protocol==='ssh'?loc("Contém apenas a chave pública SSH. A chave privada permanece no JekiTik."):loc("Contém uma senha gerada; copie somente para o terminal administrativo e não compartilhe.")} {loc("Execute após autorização administrativa.")}</p><textarea aria-label={loc("Script de integração")} readOnly value={script} rows={10} spellCheck={false} autoComplete="off"/><button className="primary" disabled={busy} onClick={copy}><Copy size={18}/>{copied?loc("Copiado"):loc("Copiar script")}</button></section>}
 {ready&&<section><h2>{loc("Validar conexão")}</h2><p>{loc("As consultas obrigatórias serão testadas antes de confirmar a configuração. A conta anterior não será alterada.")}</p><button className="primary" disabled={busy} onClick={connect}><ShieldCheck size={18}/>{loc("Testar e conectar")} <ArrowRight size={16}/></button></section>}
 {!!checks.length&&<section><h2>{loc("Diagnóstico da conexão")}</h2>{checks.map(c=><p key={c.name}>{c.state==='ok'?'✓':c.state==='failed'?'✕':'—'} {localizeMessage(language,c.name)} · {c.state==='ok'?loc("Confirmado"):c.state==='failed'?loc("Falhou"):loc("Indisponível")}{c.detail?' — '+localizeMessage(language,c.detail):''}</p>)}</section>}
 {restart&&<p role="status" className="notice">{loc("Conexão validada e salva. Reinicie somente este container pelo fluxo administrativo autorizado para ativá-la. Até lá, a sessão atual usa a configuração anterior.")}</p>}
 <button type="button" className="icon" disabled={busy||restart} onClick={()=>setConfirmReset(true)}>{loc("Descartar tentativa pendente")}</button>
 {confirmReset&&<section><p className="notice">{loc("Descarta apenas os parâmetros e a credencial pendentes deste portal. Contas criadas no RouterOS permanecem intactas.")}</p><button type="button" className="primary" disabled={busy} onClick={reset}>{loc("Confirmar descarte")}</button><button type="button" className="icon" disabled={busy} onClick={()=>setConfirmReset(false)}>{loc("Voltar")}</button></section>}
 {editing&&rollback&&<button type="button" className="icon" disabled={busy||restart} onClick={restore}>{loc("Restaurar conexão anterior")}</button>}
 {resetNotice&&<p role="status" className="notice">{loc("Tentativa descartada. Escolha o modo de configuração e prepare novamente.")}</p>}
 {error&&<p role="alert" className="error">{localizeMessage(language,error)}</p>}{!editing&&<button className="icon" disabled={busy} onClick={logout}>{loc("Sair")}</button>}</section>
}
