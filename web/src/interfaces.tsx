import { useEffect, useState } from 'react'
import { ChevronRight } from 'lucide-react'

type Link = {name: string; comment: string; enabled: boolean}
type Catalog = {interfaces: Link[]; unavailable: string[]}

export function Interfaces({request,initiallyExpanded=false,onSelection}: {request: <T>(path: string, payload?: object) => Promise<T>;initiallyExpanded?:boolean;onSelection?:()=>void}) {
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
    } catch(e) { setError(e instanceof Error ? e.message : 'Falha ao salvar.') }
    finally { setSaving(false) }
  }
  const monitored = catalog?.interfaces.filter(i => i.enabled) ?? []
  const others = catalog?.interfaces.filter(i => !i.enabled) ?? []
  const row = (i: Link) => <label className="interface-row" key={i.name}>
    <span className="interface-row-text"><strong>{i.name}</strong>{i.comment?.trim() && <small>{i.comment}</small>}</span>
    <input type="checkbox" checked={i.enabled} disabled={saving} aria-label={'Monitorar '+i.name} onChange={e => void toggle(i.name, e.target.checked)} />
  </label>
  return <section className="card diagnostic interfaces-panel">
    <h2>Interfaces monitoradas</h2>
    {error && <p role="alert" className="error">{error}</p>}
    {!catalog && !error && <p>Consultando o RouterOS…</p>}
    {!!catalog?.unavailable.length && <p className="interface-warning">Fontes indisponíveis: {catalog.unavailable.join(', ')}</p>}
    {catalog && <>
      <div className="interface-monitored">{monitored.length ? monitored.map(row) : <p className="interface-empty">Nenhuma interface monitorada.</p>}</div>
      <div className="interface-divider" aria-hidden="true"/>
      <details className="interface-others" open={initiallyExpanded||undefined}>
        <summary>Demais interfaces <ChevronRight size={18} aria-hidden="true"/></summary>
        <div className="interface-other-list">{others.length ? others.map(row) : <p className="interface-empty">Nenhuma outra interface disponível.</p>}</div>
      </details>
    </>}
  </section>
}
