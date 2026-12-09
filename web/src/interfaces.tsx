import { useEffect, useState } from 'react'

type Link = {name: string; comment: string; type: string; vlan: string; ipv4: string[] | null; ipv6: string[] | null; devices: number; enabled: boolean}
type Catalog = {interfaces: Link[]; unavailable: string[]}

export function Interfaces({request}: {request: <T>(path: string, payload?: object) => Promise<T>}) {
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
    } catch(e) { setError(e instanceof Error ? e.message : 'Falha ao salvar.') }
    finally { setSaving(false) }
  }
  return <section className="card diagnostic"><h2>Interfaces monitoradas</h2><p>Somente interfaces não dinâmicas. Os rádios dinâmicos continuam sendo consultados automaticamente para identificar clientes Wi-Fi.</p>
    {error && <p role="alert">{error}</p>}
    {!catalog && !error && <p>Consultando o RouterOS…</p>}
    {!!catalog?.unavailable.length && <p>Fontes indisponíveis: {catalog.unavailable.join(', ')}</p>}
    {catalog?.interfaces.map(i => <article key={i.name}>
      <label className="checkbox"><input type="checkbox" checked={i.enabled} disabled={saving} onChange={e => void toggle(i.name, e.target.checked)} />{i.name}</label>
      <p>{i.comment && i.comment + ' · '}{i.type}{i.vlan && ' · VLAN ' + i.vlan} · {i.devices} dispositivos identificados · {i.enabled ? 'Monitorada' : ['wifi','wlan','cap'].includes(i.type.toLowerCase()) ? 'Fonte auxiliar de rádio' : 'Não monitorada'}</p>
      <p>IPv4: {i.ipv4?.join(', ') || '—'} · IPv6: {i.ipv6?.join(', ') || '—'}</p>
    </article>)}
  </section>
}
