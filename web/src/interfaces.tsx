import {useTranslation,localizeMessage} from './i18n'
import { useEffect, useState } from 'react'
import { ChevronRight } from 'lucide-react'

type Link = {name: string; comment: string; enabled: boolean}
type Catalog = {interfaces: Link[]; unavailable: string[]}

export function Interfaces({request,initiallyExpanded=false,onSelection}: {request: <T>(path: string, payload?: object) => Promise<T>;initiallyExpanded?:boolean;onSelection?:()=>void}) {
  const {t,language}=useTranslation()
  const [catalog, setCatalog] = useState<Catalog>()
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  useEffect(() => {
    let active = true
    request<Catalog>('interfaces').then(value => { if(active) setCatalog(value) }).catch(e => { if(active) setError(e.message) })
    return () => { active = false }
  }, [request])
  async function toggle(name: string, enabled: boolean) {
    setSaving(true)
    setError('')
    try {
      await request('interfaces', {name, enabled})
      setCatalog(old => old && {...old, interfaces: old.interfaces.map(i => i.name === name ? {...i, enabled} : i)})
      onSelection?.()
    } catch(e) { setError(e instanceof Error ? e.message : t('common.saveError')) }
    finally { setSaving(false) }
  }
  const monitored = catalog?.interfaces.filter(i => i.enabled) ?? []
  const others = catalog?.interfaces.filter(i => !i.enabled) ?? []
  const row = (i: Link) => <label className="interface-row" key={i.name}>
    <span className="interface-row-text"><strong>{i.name}</strong>{i.comment?.trim() && <small>{i.comment}</small>}</span>
    <input type="checkbox" checked={i.enabled} disabled={saving} aria-label={t('interfaces.monitor')+i.name} onChange={e => void toggle(i.name, e.target.checked)} />
  </label>
  return <section className="card diagnostic interfaces-panel">
    <h2>{t('interfaces.title')}</h2>
    {error && <p role="alert" className="error">{localizeMessage(language,error)}</p>}
    {!catalog && !error && <p>{t('dashboard.querying')}</p>}
    {!!catalog?.unavailable.length && <p className="interface-warning">{t('interfaces.unavailable')} {catalog.unavailable.join(', ')}</p>}
    {catalog && <>
      <div className="interface-monitored">{monitored.length ? monitored.map(row) : <p className="interface-empty">{t('interfaces.empty')}</p>}</div>
      <div className="interface-divider" aria-hidden="true"/>
      <details className="interface-others" open={initiallyExpanded||undefined}>
        <summary>{t('interfaces.others')} <ChevronRight size={18} aria-hidden="true"/></summary>
        <div className="interface-other-list">{others.length ? others.map(row) : <p className="interface-empty">{t('interfaces.noOthers')}</p>}</div>
      </details>
    </>}
  </section>
}
