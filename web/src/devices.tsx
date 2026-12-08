import { AccessPolicy } from './access'
import { useEffect, useState, type FormEvent } from 'react'
import { ArrowLeft, Camera, CircleHelp, Cpu, Gamepad2, Laptop, Monitor, Printer, Router, Server, Smartphone, Tablet, Tv } from 'lucide-react'

const types = {
  iphone: ['iPhone', Smartphone], android: ['Smartphone Android', Smartphone], samsung: ['Samsung', Smartphone],
  ipad: ['iPad', Tablet], tablet: ['Tablet', Tablet], macbook: ['MacBook', Laptop],
  windows: ['Notebook Windows', Laptop], desktop: ['Desktop', Monitor], imac: ['iMac', Monitor],
  tv: ['Smart TV', Tv], console: ['Videogame', Gamepad2], printer: ['Impressora', Printer],
  server: ['Servidor', Server], camera: ['Câmera IP', Camera], iot: ['Equipamento IoT', Cpu],
  motorola: ['Motorola', Smartphone], xiaomi: ['Xiaomi', Smartphone], appletv: ['Apple TV', Tv],
  windows10: ['Windows 10', Laptop], windows11: ['Windows 11', Laptop], macos: ['macOS', Monitor],
  linux: ['Linux', Monitor], notebook: ['Notebook', Laptop], smarttv: ['Smart TV', Tv],
  xbox: ['Xbox', Gamepad2], playstation: ['PlayStation', Gamepad2], nintendo: ['Nintendo', Gamepad2],
  switch: ['Switch', Router], router: ['Roteador', Router], unknown: ['Desconhecido', CircleHelp],
} as const
type Kind = keyof typeof types
type Overrides = { name: string; vendor: string; kind: string; icon: string }
type Device = {
  id: string; firstSeen: string; firstSeenEstimated: boolean; ssids: string[]; mac: string; hostname: string; vendor: string; kind: string; confidence: string; private: boolean
  addresses: string[]; interfaces: string[]; vlans: string[]; online: boolean; lastSeen: string
  previousWiFi?: { Radio:string; SSID:string; Seen:string }
  wifi?: { Radio: string; AP: string; SSID: string; Frequency: string; Band: string; Signal: string; TX: string; RX: string; Uptime: string; Seen: string }
  overrides: Overrides
}
type Inventory = { devices: Device[]; state: string; lastSync: string }
type Request = <T>(path: string, payload?: object) => Promise<T>

const kindOf = (value: string): Kind => Object.hasOwn(types, value) ? value as Kind : 'unknown'
const nameOf = (device: Device) => device.overrides.name || device.hostname || device.mac
const vendorOf = (device: Device) => device.overrides.vendor || device.vendor || 'Desconhecido'
const typeOf = (device: Device) => {
  if (device.overrides.kind) return types[kindOf(device.overrides.kind)][0]
  const kind = kindOf(device.kind)
  const family = { windows10: 'Computador', windows11: 'Computador', macos: 'Computador', linux: 'Computador',
    iphone: 'Smartphone', ipad: 'Tablet', macbook: 'Notebook', imac: 'Desktop', appletv: 'Dispositivo de streaming',
    samsung: 'Dispositivo Samsung', motorola: 'Dispositivo Motorola', xiaomi: 'Dispositivo Xiaomi',
    xbox: 'Videogame', playstation: 'Videogame', nintendo: 'Videogame' } as Record<string, string>
  return family[kind] ?? types[kind][0]
}
const dateFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short', timeZone: 'America/Sao_Paulo' })
const when = (date: string) => dateFormat.format(new Date(date))

function DeviceIcon({ device }: { device: Device }) {
  const Icon = types[kindOf(device.overrides.icon || device.overrides.kind || device.kind)][1]
  return <span className="tile green"><Icon size={20} aria-hidden="true" /></span>
}

function DeviceDetails({ device, back, save }: { device: Device; back: () => void; save: (overrides: Overrides) => Promise<void> }) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [saved, setSaved] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const read = (name: string) => String(fields.get(name) ?? '')
    setBusy(true)
    setError('')
    setSaved(false)
    try {
      await save({ name: read('name'), vendor: read('vendor'), kind: read('kind'), icon: read('icon') })
      setSaved(true)
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Falha ao salvar identificação.')
    } finally {
      setBusy(false)
    }
  }
  const properties = [
    ['ID do dispositivo', device.id], ['MAC', device.mac], ['IPv4 e IPv6', device.addresses.join(', ')], ['Interfaces', device.interfaces.join(', ')],
    ['VLANs', device.vlans.join(', ')], ['SSIDs', device.ssids.join(', ')],
    [device.firstSeenEstimated ? 'Primeiro registro disponível' : 'Primeira observação', when(device.firstSeen)], ['Última observação', when(device.lastSeen)], ['Confiança', device.confidence],
    ['Fabricante', vendorOf(device)], ['Tipo', typeOf(device)], ['Endereço MAC', device.private ? 'Localmente administrado' : 'Global'],
  ]
  return <section className="card device-detail">
    <button className="icon" onClick={back} aria-label="Voltar para dispositivos"><ArrowLeft size={18} /></button>
    <div className="card-heading detail-title"><DeviceIcon device={device} /><div><h2>{nameOf(device)}</h2><p>{device.online ? 'Online na última coleta' : 'Offline'}</p></div></div>
    <dl>{properties.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value || 'Indisponível'}</dd></div>)}</dl>
    {device.previousWiFi && <p>Associação anterior: {device.previousWiFi.SSID || "SSID indisponível"} · {device.previousWiFi.Radio} · {when(device.previousWiFi.Seen)}</p>}
    {device.wifi && <section><h3>Última associação Wi-Fi observada</h3><p>{when(device.wifi.Seen)}</p><dl>{Object.entries({Rádio:device.wifi.Radio,SSID:device.wifi.SSID,AP:device.wifi.AP,Frequência:device.wifi.Frequency,Banda:device.wifi.Band,Sinal:device.wifi.Signal,TX:device.wifi.TX,RX:device.wifi.RX,Conexão:device.wifi.Uptime}).map(([k,v])=><div key={k}><dt>{k}</dt><dd>{v || 'Indisponível'}</dd></div>)}</dl></section>}
    <form onSubmit={submit}>
      <h2>Editar identificação</h2>
      <label>Nome amigável<input name="name" maxLength={120} defaultValue={device.overrides.name} placeholder={device.hostname || device.mac} /></label>
      <label>Fabricante<input name="vendor" maxLength={120} defaultValue={device.overrides.vendor} placeholder={device.vendor} /></label>
      {(['kind', 'icon'] as const).map(field => <label key={field}>{field === 'kind' ? 'Tipo' : 'Ícone'}
        <select name={field} defaultValue={device.overrides[field]}><option value="">Automático</option>
          {Object.entries(types).map(([id, [label]]) => <option key={id} value={id}>{label}</option>)}</select>
      </label>)}
      {error && <p role="alert" className="error">{error}</p>}
      {saved && <p role="status">Identificação salva.</p>}
      <button className="primary" disabled={busy}>{busy ? 'Salvando…' : 'Salvar identificação'}</button>
    </form>
  </section>
}

export function Devices({ request, initial="" }: { request: Request; initial?:string }) {
  const [inventory, setInventory] = useState<Inventory>()
  const [failure, setFailure] = useState('')
  const [selected, setSelected] = useState(initial)
  const [layout, setLayout] = useState('cards')
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('all')
  const [sort, setSort] = useState('name')
  useEffect(() => {
    let loading = false
    let active = true
    async function load() {
      if (loading) return
      loading = true
      try {
        const result = await request<Inventory>('devices')
        if (active) { setInventory(result); setFailure('') }
      } catch (error) {
        if (active) setFailure(error instanceof Error ? error.message : 'Inventário indisponível.')
      } finally { loading = false }
    }
    void load()
    const timer = window.setInterval(load, 15000)
    return () => { active = false; window.clearInterval(timer) }
  }, [request])
  const current = inventory?.devices.find(device => device.id === selected)
  if (current) return <><DeviceDetails key={current.mac} device={current} back={() => setSelected('')} save={async overrides => {
    await request('devices/' + encodeURIComponent(current.id), overrides)
    setInventory(await request<Inventory>('devices'))
  }} /><AccessPolicy key={current.id} id={current.id} request={request} /></>
  const term = query.trim().toLocaleLowerCase('pt-BR')
  const devices = (inventory?.devices ?? []).filter(device => {
    const search = [nameOf(device), vendorOf(device), typeOf(device), device.mac, ...device.addresses, ...device.interfaces, ...device.vlans, ...device.ssids]
    return (filter === 'all' || device.online === (filter === 'online')) && search.some(value => value.toLocaleLowerCase('pt-BR').includes(term))
  }).sort((a, b) => sort === 'activity' ? b.lastSeen.localeCompare(a.lastSeen) : nameOf(a).localeCompare(nameOf(b), 'pt-BR'))
  const status = inventory?.state === 'error' ? 'A coleta falhou. O painel mostra o último estado salvo.' :
    inventory?.state === 'partial' ? 'Coleta parcial. O estado offline não é atualizado quando faltam fontes principais.' :
    inventory?.state === 'unconfigured' ? 'Aguardando a primeira coleta. Confira a configuração do RouterOS e das interfaces gerenciadas.' : ''
  return <section aria-label="Inventário de dispositivos">
    {failure && <p role="alert" className="notice">{failure}</p>}
    {status && <p role="status" className="notice">{status}</p>}
    <div className="device-toolbar card">
      <label>Pesquisar<input placeholder="Nome, IP, MAC ou interface" value={query} onChange={event => setQuery(event.target.value)} /></label>
      <label>Estado<select value={filter} onChange={event => setFilter(event.target.value)}><option value="all">Todos</option><option value="online">Online</option><option value="offline">Offline</option></select></label>
      <label>Ordenar<select value={sort} onChange={event => setSort(event.target.value)}><option value="name">Nome</option><option value="activity">Mais recentes</option></select></label>
      <label>Visualização<select value={layout} onChange={event => setLayout(event.target.value)}><option value="cards">Cartões</option><option value="table">Tabela</option></select></label>
    </div>
    {!inventory ? <p role="status">{failure ? 'Aguardando nova tentativa…' : 'Carregando dispositivos…'}</p> :
      devices.length === 0 ? <p role="status">Nenhum dispositivo corresponde à seleção.</p> :
      layout === 'cards' ? <div className="device-grid">{devices.map(device =>
        <button key={device.id} className="card device-card" onClick={() => setSelected(device.id)}>
          <DeviceIcon device={device} /><strong>{nameOf(device)}</strong>
          <span>{vendorOf(device)} · {typeOf(device)}</span><span>{device.mac} · {device.online ? 'Online' : 'Offline'}</span>
          <span>{device.ssids?.join(', ') || 'SSID indisponível'}</span><span>{device.addresses.join(', ') || 'IP indisponível'}</span>
          <span>{device.interfaces.join(', ') || 'Interface indisponível'}{device.vlans.length > 0 && ' · VLAN ' + device.vlans.join(', ')}</span>
          <span>{when(device.lastSeen)} · {device.confidence}</span>
        </button>)}</div> : <div className="card device-table" tabIndex={0}><table>
          <thead><tr>{['Dispositivo', 'Fabricante / tipo', 'IP / MAC', 'Estado', 'Última observação', 'Interface / VLAN', 'Confiança'].map(label => <th key={label} scope="col">{label}</th>)}</tr></thead>
          <tbody>{devices.map(device => <tr key={device.id}><th scope="row"><button onClick={() => setSelected(device.id)}><DeviceIcon device={device} />{nameOf(device)}</button></th>
            <td>{vendorOf(device)} / {typeOf(device)}</td><td>{device.addresses.join(', ') || '—'}<br />{device.mac}</td>
            <td>{device.online ? 'Online' : 'Offline'}</td><td>{when(device.lastSeen)}</td>
            <td>{device.interfaces.join(', ') || '—'} / {device.vlans.join(', ') || '—'}</td><td>{device.confidence}</td></tr>)}</tbody>
        </table></div>}
  </section>
}
