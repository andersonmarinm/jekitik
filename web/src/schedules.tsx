import {useTranslation,localizeMessage} from './i18n'
import {metricLabel} from './i18n/metric-labels'
import { useEffect, useState, type FormEvent } from 'react'
type Rule = {
  Profile: string
  Action: string
  Days?: number[]
  Start?: string
  End?: string
  From?: string
  Until?: string
}
type Assignment = { Profile: string; Device: string; Group: string }
type Group = { Name: string; Devices: string[] }
type Config = {
  Revision: number
  Rules: Rule[] | null
  Assignments: Assignment[] | null
  Groups: Group[] | null
}
type Data = {
 zone:string
  config: Config
  preview: { At: string; Action: string }[]
  history: [number, number][]
}
type Device = {
  id: string
  mac: string
  hostname: string
  overrides: { name: string }
}
type Request = <T>(path: string, body?: object) => Promise<T>
const days = ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb']
const label: Record<string, string> = {
  allow: 'Liberado',
  block: 'Bloqueado',
  default: 'Padrão',
}

const name = (d: Device) => d.overrides.name || d.hostname || d.mac
// Civil times entered for current/future Brazilian schedules use São Paulo time.
function localInstant(input: string, timeZone:string) {
  const target = Date.parse(input + 'Z')
  const fmt = new Intl.DateTimeFormat('sv-SE', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })
  let guess = target
  for (let i = 0; i < 3; i++) {
    const civil = fmt.format(new Date(guess)).replace(' ', 'T')
    if (civil === input) return new Date(guess).toISOString()
    guess += target - Date.parse(civil + 'Z')
  }
  throw new Error('Horário local inexistente.')
}
export function Schedules({ request }: { request: Request }) {
 const {language}=useTranslation(),loc=(value:string)=>metricLabel(language,value)

  const [data, set] = useState<Data>(),
    [devices, setDevices] = useState<Device[]>([]),
    [device, select] = useState(''),
    [error, fail] = useState(''),
    [busy, wait] = useState(false),
    [temporary, temp] = useState(false)
  useEffect(() => {
    let live = true
    request<{ devices: Device[] }>('devices')
      .then((d) => {
        if (live) {
          setDevices(d.devices)
          select(d.devices[0]?.id || '')
        }
      })
      .catch((e) => {
        if (live) fail(e.message)
      })
    return () => {
      live = false
    }
  }, [request])
  const path = 'schedules?device=' + encodeURIComponent(device)
  useEffect(() => {
    let live = true
    const read = () =>
      request<Data>(path)
        .then((d) => {
          if (live) set(d)
        })
        .catch((e) => {
          if (live) fail(e.message)
        })
    void read()
    const timer = setInterval(read, 60000)
    return () => {
      live = false
      clearInterval(timer)
    }
  }, [request, path])
  if (!data) return <p role="status">{error || loc("Carregando horários…")}</p>
  const zone=data.zone || 'America/Sao_Paulo'
  const time=(s:string)=>new Date(s).toLocaleString(language,{timeZone:zone})
  const c = data.config,
    rules = c.Rules || [],
    groups = c.Groups || [],
    assignments = c.Assignments || [],
    profiles = [...new Set(rules.map((r) => r.Profile))]
  async function save(change: Partial<Config>) {
    wait(true)
    try {
      set(await request<Data>(path, { ...c, ...change }))
      fail('')
    } catch (e) {
      fail(String(e))
    } finally {
      wait(false)
    }
  }
  function addRule(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget),
      v = (k: string) => String(f.get(k) || '')
    try {
      const r: Rule = { Profile: v('profile').trim(), Action: v('action') }
      if (temporary) {
        r.From = localInstant(v('from'),zone)
        r.Until = localInstant(v('until'),zone)
      } else {
        r.Days = f.getAll('day').map(Number)
        r.Start = v('start')
        r.End = v('end')
      }
      void save({ Rules: [...rules, r] })
    } catch (e) {
      fail(String(e))
    }
  }
  return (
    <div className="schedule">
      <p>{loc("Simulação ·")} {zone}</p>
      {error && <p role="alert">{localizeMessage(language,error)}</p>}
      <section className="card">
        <h2>{loc("Semana por perfil")}</h2>
        <div className="week-grid">
          {[1, 2, 3, 4, 5, 6, 0].map((day) => (
            <div key={day}>
              <strong>{loc(days[day])}</strong>
              {rules
                .filter((r) => r.Days?.includes(day))
                .map((r, i) => (
                  <p key={i} className={'policy-' + r.Action}>
                    {r.Profile}
                    <br />
                    {r.Start}–{r.End}
                    {r.End! < r.Start! ? loc(" (+1 dia)") : ''}
                    <br />
                    {loc(label[r.Action])}
                  </p>
                ))}
              {!rules.some((r) => r.Days?.includes(day)) && (
                <p className="policy-default">{loc("Padrão")}</p>
              )}
            </div>
          ))}
        </div>
      </section>
      <section className="card">
        <h2>{loc("Faixas e exceções")}</h2>
        <form onSubmit={addRule}>
          <label>
            {loc("Perfil")}
            <input
              name="profile"
              required
              maxLength={80}
              list="schedule-profiles"
            />
          </label>
          <datalist id="schedule-profiles">
            {profiles.map((p) => (
              <option key={p}>{p}</option>
            ))}
          </datalist>
          <label>
            {loc("Política")}
            <select name="action">
              <option value="block">{loc("Bloquear")}</option>
              <option value="allow">{loc("Liberar")}</option>
            </select>
          </label>
          <label>
            <input
              type="checkbox"
              checked={temporary}
              onChange={(e) => temp(e.target.checked)}
            />{' '}
            {loc("Exceção temporária")}
          </label>
          {temporary ? (
            <>
              <label>
                {loc("Desde")}
                <input name="from" type="datetime-local" required />
              </label>
              <label>
                {loc("Até")}
                <input name="until" type="datetime-local" required />
              </label>
            </>
          ) : (
            <>
              <fieldset>
                <legend>{loc("Dias de início")}</legend>
                {days.map((d, i) => (
                  <label key={d}>
                    <input type="checkbox" name="day" value={i} />
                    {loc(d)}
                  </label>
                ))}
              </fieldset>
              <label>
                {loc("Início")}
                <input name="start" type="time" required />
              </label>
              <label>
                {loc("Fim")}
                <input name="end" type="time" required />
              </label>
            </>
          )}
          <button disabled={busy}>{loc("Adicionar faixa")}</button>
        </form>
        {rules.map((r, i) => (
          <p key={i}>
            {r.Profile} · {loc(label[r.Action])} ·{' '}
            {r.Days?.length
              ? r.Days.map((d) => loc(days[d])).join(', ') +
                ' ' +
                r.Start +
                '–' +
                r.End
              : time(r.From!) + ' – ' + time(r.Until!)}{' '}
            <button
              disabled={busy}
              onClick={() => {
                const next = rules.filter((_, n) => n !== i)
                void save({
                  Rules: next,
                  Assignments: assignments.filter((a) =>
                    next.some((v) => v.Profile === a.Profile),
                  ),
                })
              }}
            >
              {loc("Remover faixa")}
            </button>
          </p>
        ))}
      </section>
      <section className="card">
        <h2>{loc("Grupos de dispositivos")}</h2>
        <form
          onSubmit={(e) => {
            e.preventDefault()
            const f = new FormData(e.currentTarget),
              n = String(f.get('group')).trim()
            void save({
              Groups: [
                ...groups.filter((g) => g.Name !== n),
                { Name: n, Devices: f.getAll('device').map(String) },
              ],
            })
          }}
        >
          <label>
            {loc("Nome do grupo")}
            <input name="group" required maxLength={80} />
          </label>
          <label>
            {loc("Dispositivos")}
            <select name="device" multiple required>
              {devices.map((d) => (
                <option value={d.id} key={d.id}>
                  {name(d)}
                </option>
              ))}
            </select>
          </label>
          <button disabled={busy}>{loc("Salvar grupo")}</button>
        </form>
        {groups.map((g) => (
          <p key={g.Name}>
            {g.Name} ·{' '}
            {g.Devices.map((id) => {
              const d = devices.find((x) => x.id === id)
              return d ? name(d) : id
            }).join(', ')}
          </p>
        ))}
      </section>
      <section className="card">
        <h2>{loc("Associações")}</h2>
        <form
          onSubmit={(e) => {
            e.preventDefault()
            const f = new FormData(e.currentTarget),
              v = String(f.get('target'))
            const a = {
              Profile: String(f.get('profile')),
              Group: v.startsWith('g:') ? v.slice(2) : '',
              Device: v.startsWith('d:') ? v.slice(2) : '',
            }
            if (
              !assignments.some(
                (x) =>
                  x.Profile === a.Profile &&
                  x.Device === a.Device &&
                  x.Group === a.Group,
              )
            )
              void save({ Assignments: [...assignments, a] })
          }}
        >
          <label>
            {loc("Perfil")}
            <select name="profile" required>
              {profiles.map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
          </label>
          <label>
            {loc("Destino")}
            <select name="target" required>
              {groups.map((g) => (
                <option key={g.Name} value={'g:' + g.Name}>
                  {loc("Grupo ·")} {g.Name}
                </option>
              ))}
              {devices.map((d) => (
                <option key={d.id} value={'d:' + d.id}>
                  {name(d)}
                </option>
              ))}
            </select>
          </label>
          <button disabled={busy || !profiles.length}>{loc("Associar perfil")}</button>
        </form>
        {assignments.map((a, i) => (
          <p key={i}>
            {a.Profile} ·{' '}
            {a.Group || devices.find((d) => d.id === a.Device)?.mac || a.Device}{' '}
            <button
              disabled={busy}
              onClick={() =>
                void save({
                  Assignments: assignments.filter((_, n) => n !== i),
                })
              }
            >
              {loc("Desassociar")}
            </button>
          </p>
        ))}
      </section>
      <section className="card">
        <h2>{loc("Prévia dos próximos sete dias")}</h2>
        <p>
          {loc("Exceções têm prioridade sobre faixas semanais. Em empate, prevalece o bloqueio.")}
        </p>
        <label>
          {loc("Dispositivo")}
          <select value={device} onChange={(e) => select(e.target.value)}>
            {devices.map((d) => (
              <option key={d.id} value={d.id}>
                {name(d)}
              </option>
            ))}
          </select>
        </label>
        {device &&
          data.preview.map((p, i) => (
            <p key={p.At} className={'policy-' + p.Action}>
              {i === 0 ? loc("Agora") : time(p.At)} · {loc(label[p.Action])}
            </p>
          ))}
      </section>
      <section className="card">
        <h2>{loc("Histórico de configuração")}</h2>
        {data.history.map(([rev, t]) => (
          <p key={rev}>
            {loc("Revisão")} {rev} · {time(new Date(t * 1000).toISOString())}
          </p>
        ))}
      </section>
    </div>
  )
}
