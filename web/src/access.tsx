import {metricLabel} from './i18n/metric-labels'
import {useTranslation,localizeMessage} from './i18n'
import { useEffect, useState, type FormEvent } from 'react'

type History = { id: string; desired: string; created: string; expires: string | null; actor: string }
type Result = {
  desired: string
  preview: { protected: boolean; ipv4: string[]; ipv6: string[]; objects: string[]; risks: string[]; rollback: string }
  execution?: { after: { ipv4: string[]; ipv6: string[] }; restored: { ipv4: string[]; ipv6: string[] } }
  history: History[]
}
export function AccessPolicy({ id, request }: { id: string; request: <T>(path: string, body?: object) => Promise<T> }) {
  const {t,language}=useTranslation()
  const loc=(value:string)=>metricLabel(language,value)
  const names:Record<string,string>={block:t('access.requestedBlock'),allow:t('access.requestedAllow'),default:t('access.default')}
  const format=new Intl.DateTimeFormat(language,{dateStyle:'short',timeStyle:'short',timeZone:'America/Sao_Paulo'})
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
      if (active) setFailure(t('access.previewError'))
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
      setFailure(error instanceof Error ? error.message : t('access.saveError'))
    } finally {
      setBusy(false)
    }
  }

  return <section className="access-preview" aria-label={t('access')}>
    <h2>{t('access')}</h2>
    <p className="notice">{t('access.simulation')}</p>
    {result && <>
      <p>{loc("Política solicitada:")} <strong>{names[result.desired]}</strong></p>
      {expiry&&new Date(expiry).getTime()>now&&<p>{t('access.expiry')} · {Math.ceil((new Date(expiry).getTime()-now)/1000)} {t('access.remaining')}</p>}
      {result.preview.protected && <p role="status">{t('access.protected')}</p>}
      <details>
        <summary>{t('access.preview')}</summary>
        <dl>
          <div><dt>IPv4</dt><dd>{result.preview.ipv4.join(', ') || t('access.noAddresses')}</dd></div>
          <div><dt>IPv6</dt><dd>{result.preview.ipv6.join(', ') || t('access.noAddresses')}</dd></div>
          <div><dt>{t('access.objects')}</dt><dd>{result.preview.objects.join(', ')}</dd></div>
          <div><dt>{t('access.rollback')}</dt><dd>{localizeMessage(language,result.preview.rollback)}</dd></div>
        </dl>
        {result.execution && <p>{loc("Após a reconciliação simulada, a lista de bloqueio contém")} {result.execution.after.ipv4.length} {loc("IPv4 e")} {result.execution.after.ipv6.length} {loc("IPv6 deste dispositivo. O rollback da simulação restaura")} {result.execution.restored.ipv4.length} {loc("IPv4 e")} {result.execution.restored.ipv6.length} {loc("IPv6. As conexões existentes são preservadas.")}</p>}
        <ul>{result.preview.risks.map(risk => <li key={risk}>{localizeMessage(language,risk)}</li>)}</ul>
      </details>
      <form onSubmit={submit}>
        <fieldset className="access-actions"><legend>{t('access.desired')}</legend>{[['allow',t('dnsLog.release')],['block',t('dnsLog.deny')],['default',t('access.defaultChoice')]].map(([value,title])=><button key={value} className={'choice-'+value} type="button" aria-pressed={desired===value} onClick={()=>setDesired(value)}>{title}</button>)}</fieldset>
        {desired !== 'default' && <label>{t('access.period')}<select value={period} onChange={event => setPeriod(event.target.value)}>
          <option value="15m">{t('access.15m')}</option><option value="30m">{t('access.30m')}</option><option value="1h">{t('access.1h')}</option>
          <option value="2h">{t('access.2h')}</option><option value="4h">{t('access.4h')}</option><option value="tomorrow">{t('access.tomorrow')}</option>
          <option value="custom">{t('access.custom')}</option><option value="indefinite">{t('access.indefinite')}</option>
        </select></label>}
        {desired !== 'default' && period === 'custom' && <label>{t('access.expires')}<input required type="datetime-local" name="until" /></label>}
        <label className="checkbox"><input type="checkbox" required name="confirm" /> {t('access.confirm')}</label>
        <button disabled={busy || (desired === 'block' && result.preview.protected)} className="primary">{busy ? t('access.saving') : t('access.save')}</button>
      </form>
      {result.history.length > 0 && <details><summary>{t('access.history')}</summary><ul>
        {result.history.map(entry => <li key={entry.id}>{names[entry.desired]} {loc("por")} {entry.actor} {loc("em")} {format.format(new Date(entry.created))}
          {entry.expires && loc(' · Expira em ') + format.format(new Date(entry.expires))}</li>)}
      </ul></details>}
    </>}
    {saved && <p role="status">{t('access.saved')}</p>}
    {failure && <p role="alert" className="error">{localizeMessage(language,failure)}</p>}
  </section>
}
