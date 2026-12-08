import {useState,type FormEvent} from 'react'
import {Router,Copy,ShieldCheck,Terminal,ArrowRight} from 'lucide-react'
type Request=<T>(path:string,payload?:object)=>Promise<T>
export function Onboarding({request,done,logout}:{request:Request;done:()=>void;logout:()=>void}){
 const [url,setURL]=useState('https://'),[source,setSource]=useState(/^\d+\.\d+\.\d+\.\d+$/.test(location.hostname)?location.hostname:''),[ca,setCA]=useState('')
 const [script,setScript]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[copied,setCopied]=useState(false)
 async function generate(e:FormEvent){e.preventDefault();setBusy(true);setError('');setCopied(false);setScript('');try{const v=await request<{script:string}>('onboarding/generate',{URL:url,Source:source,CA:ca});setScript(v.script)}catch(e){setError(e instanceof Error?e.message:'Falha ao gerar script.')}finally{setBusy(false)}}
 async function connect(){setBusy(true);setError('');try{await request('onboarding/connect',{});setScript('');done()}catch(e){setError(e instanceof Error?e.message:'Falha na conexão.')}finally{setBusy(false)}}
 async function copy(){try{await navigator.clipboard.writeText(script);setCopied(true)}catch{setError('Selecione o script e copie manualmente.')}}
 return <section className="card onboarding"><div className="card-heading"><span className="tile blue"><Router/></span><div><h1>Conectar ao MikroTik</h1><p>Primeiro acesso · Configure a integração da sua rede.</p></div></div>
 <p>1. Informe a URL HTTPS da RB e o IP de origem do container. O Jekitik gera uma senha exclusiva para a conta de leitura <strong>jekitik</strong>.</p>
 <form onSubmit={generate}><label>URL REST HTTPS do MikroTik<input value={url} onChange={e=>{setURL(e.target.value);setScript('')}} required placeholder="https://router.exemplo.local:443" type="url"/></label><label>IPv4 de origem do container<input value={source} onChange={e=>{setSource(e.target.value);setScript('')}} required placeholder="192.168.88.10"/></label>
 <details><summary>Certificado de autoridade privada (opcional)</summary><label>CA em PEM<textarea value={ca} onChange={e=>{setCA(e.target.value);setScript('')}} rows={4} maxLength={32768}/></label></details>
 <p className="notice">O serviço www-ssl deve estar ativo com certificado válido e REST HTTPS autorizado para o IP informado. Restrinja o firewall à rede administrativa. Não habilite REST HTTP. <a href="https://github.com/andersonmarinm/jekitik" target="_blank" rel="noreferrer">Ver documentação</a>.</p>
 <button className="primary" disabled={busy}><Terminal size={18}/>Gerar script</button></form>
 {script&&<section className="onboarding-script"><h2>2. Copie e cole no Terminal da RB</h2><p>O script contém uma senha confidencial. Use somente uma sessão administrativa confiável. Não compartilhe, fotografe ou salve em histórico desprotegido. O script não sobrescreve usuários existentes.</p><textarea aria-label="Script de integração" readOnly value={script} rows={10} spellCheck={false} autoComplete="off"/><button className="primary" disabled={busy} onClick={copy}><Copy size={18}/>{copied?'Copiado':'Copiar script'}</button><h2>3. Teste a conexão</h2><p>Depois de executar o script na RB, confirme a integração. A senha será mantida somente no volume local, com permissões restritas.</p><button className="primary" disabled={busy} onClick={connect}><ShieldCheck size={18}/>Testar e conectar <ArrowRight size={16}/></button></section>}
 {error&&<p role="alert" className="error">{error}</p>}<button className="icon" disabled={busy} onClick={logout}>Sair</button></section>
}
