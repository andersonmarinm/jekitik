import { useEffect, useState, type FormEvent } from 'react'

type History = { id: string; desired: string; created: string; expires: string | null; actor: string }
type Result = {
  desired: string
  preview: { protected: boolean; ipv4: string[]; ipv6: string[]; objects: string[]; risks: string[]; rollback: string }
  execution?: { after: { ipv4: string[]; ipv6: string[] }; restored: { ipv4: string[]; ipv6: string[] } }
  history: History[]
}
const names: Record<string, string> = { block: 'Bloqueio solicitado', allow: 'Liberação solicitada', default: 'Política padrão' }
const format = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short', timeZone: 'America/Sao_Paulo' })

export function AccessPolicy({ id, request }: { id: string; request: <T>(path: string, body?: object) => Promise<T> }) {
  const path = 'devices/' + encodeURIComponent(id) + '/access'
  const [result, setResult] = useState<Result>()
  const [failure, setFailure] = useState('')
  const [saved, setSaved] = useState(false)
  const [busy, setBusy] = useState(false)
  const [now,setNow]=useState(Date.now())
  const expiry=result?.history[0]?.expires
  useEffect(()=>{if(!expiry)return;const id=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(id)},[expiry])
  const [period, setPeriod] = useState('15m')
  const [desired, setDesired] = useState('block')
  useEffect(() => {
    let active = true
    const load = () => request<Result>(path).then(value => {
      if (active) setResult(value)
    }).catch(() => {
      if (active) setFailure('Prévia indisponível.')
    })
    void load()
    return () => { active = false }
  }, [path, request])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const confirmation = new FormData(event.currentTarget)
    if (confirmation.get('confirm') !== 'on') return
    setBusy(true)
    setSaved(false)
    setFailure('')
    try {
      const requestID = Array.from(crypto.getRandomValues(new Uint8Array(16)), byte => byte.toString(16).padStart(2, '0')).join('')
      const until = period === 'custom' && desired !== 'default'
        ? new Date(String(confirmation.get('until'))).toISOString()
        : undefined
      const updated = await request<Result>(path, { desired, period, requestID, until })
      setResult(updated)
      setSaved(true)
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'Falha ao registrar a simulação.')
    } finally {
      setBusy(false)
    }
  }

  return <section className="access-preview" aria-label="Controle de acesso">
    <h2>Controle de acesso</h2>
    <p className="notice">Modo de simulação. Estado da internet no RouterOS: não verificado.</p>
    {result && <>
      <p>Política solicitada: <strong>{names[result.desired]}</strong></p>
      {expiry&&new Date(expiry).getTime()>now&&<p>Prazo da simulação · {Math.ceil((new Date(expiry).getTime()-now)/1000)} s restantes</p>}
      {result.preview.protected && <p role="status">Dispositivo protegido contra simulação de bloqueio.</p>}
      <details>
        <summary>Prévia do plano de aplicação</summary>
        <dl>
          <div><dt>IPv4</dt><dd>{result.preview.ipv4.join(', ') || 'Sem endereços elegíveis'}</dd></div>
          <div><dt>IPv6</dt><dd>{result.preview.ipv6.join(', ') || 'Sem endereços elegíveis'}</dd></div>
          <div><dt>Objetos previstos</dt><dd>{result.preview.objects.join(', ')}</dd></div>
          <div><dt>Rollback previsto</dt><dd>{result.preview.rollback}</dd></div>
        </dl>
        {result.execution && <p>Após a reconciliação simulada, a lista de bloqueio contém {result.execution.after.ipv4.length} IPv4 e {result.execution.after.ipv6.length} IPv6 deste dispositivo. O rollback da simulação restaura {result.execution.restored.ipv4.length} IPv4 e {result.execution.restored.ipv6.length} IPv6. As conexões existentes são preservadas.</p>}
        <ul>{result.preview.risks.map(risk => <li key={risk}>{risk}</li>)}</ul>
      </details>
      <form onSubmit={submit}>
        <fieldset className="access-actions"><legend>Política desejada em simulação</legend>{[['allow','Liberar'],['block','Bloquear'],['default','Padrão']].map(([value,title])=><button key={value} className={'choice-'+value} type="button" aria-pressed={desired===value} onClick={()=>setDesired(value)}>{title}</button>)}</fieldset>
        {desired !== 'default' && <label>Período<select value={period} onChange={event => setPeriod(event.target.value)}>
          <option value="15m">15 minutos</option><option value="30m">30 minutos</option><option value="1h">1 hora</option>
          <option value="2h">2 horas</option><option value="4h">4 horas</option><option value="tomorrow">Até amanhã</option>
          <option value="custom">Personalizado (hora local do navegador)</option><option value="indefinite">Indeterminado</option>
        </select></label>}
        {desired !== 'default' && period === 'custom' && <label>Expiração<input required type="datetime-local" name="until" /></label>}
        <label className="checkbox"><input type="checkbox" required name="confirm" /> Confirmar registro da simulação</label>
        <button disabled={busy || (desired === 'block' && result.preview.protected)} className="primary">{busy ? 'Registrando…' : 'Registrar simulação'}</button>
      </form>
      {result.history.length > 0 && <details><summary>Histórico de simulações</summary><ul>
        {result.history.map(entry => <li key={entry.id}>{names[entry.desired]} por {entry.actor} em {format.format(new Date(entry.created))}
          {entry.expires && ' · Expira em ' + format.format(new Date(entry.expires))}</li>)}
      </ul></details>}
    </>}
    {saved && <p role="status">Simulação registrada no histórico.</p>}
    {failure && <p role="alert" className="error">{failure}</p>}
  </section>
}
