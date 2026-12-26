import type { FleetSnapshot, HistoryQuery, HistoryResult } from './schema'
import { SignInNeeded, type PairingTicket, type ProviderHandlers, type Session, type TelemetryProvider } from './provider'

/** Messages on GET /api/v1/stream (Server-Sent Events, one JSON object each). */
type StreamMessage = {
  [K in Exclude<keyof ProviderHandlers, 'link' | 'signedOut'>]: { type: K; data: Parameters<ProviderHandlers[K]>[0] }
}[Exclude<keyof ProviderHandlers, 'link' | 'signedOut'>]

const SILENCE_MS = 12_000

export class HttpProvider implements TelemetryProvider {
  readonly kind = 'http' as const
  constructor(private readonly base = '/api/v1') {}

  private async call<T>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
    const res = await fetch(this.base + path, {
      method,
      signal: signal ?? null,
      credentials: 'same-origin',
      headers: body === undefined ? {} : { 'content-type': 'application/json' },
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    })
    if (res.status === 401) throw new SignInNeeded()
    if (!res.ok) {
      const why = await res.json().then((x: { error?: string }) => x.error, () => undefined)
      throw new Error(why ?? `${method} ${path} returned ${res.status}`)
    }
    return (res.status === 204 ? undefined : await res.json()) as T
  }

  readonly auth = {
    session: () => this.call<Session>('GET', '/session'),
    setup: (code: string, user: string, password: string) => this.call<Session>('POST', '/setup', { code, user, password }),
    login: (user: string, password: string) => this.call<Session>('POST', '/login', { user, password }),
    logout: () => this.call<void>('POST', '/logout'),
    replaceEnrolmentKey: () => this.call<void>('POST', '/enrolment-key'),
  }

  load() { return this.call<FleetSnapshot>('GET', '/fleet') }

  subscribe(h: ProviderHandlers) {
    let source: EventSource | null = null
    let attempt = 0
    let closed = false
    let retry = 0
    let watchdog = 0

    // Reconnecting is done here, not by EventSource, so that silence counts
    // as a loss and an expired session leads to the sign-in screen.
    const lost = () => {
      clearTimeout(watchdog)
      source?.close(); source = null
      if (closed) return
      h.link('lost')
      clearTimeout(retry)
      retry = window.setTimeout(() => void again(), Math.min(15_000, 500 * 2 ** attempt++))
    }
    const again = async () => {
      try {
        if (!(await this.auth.session()).user) { if (!closed) h.signedOut(); return }
      } catch { lost(); return }
      if (!closed) open()
    }
    const alive = () => { clearTimeout(watchdog); watchdog = window.setTimeout(lost, SILENCE_MS) }
    const open = () => {
      source = new EventSource(this.base + '/stream')
      alive()
      source.onmessage = (e: MessageEvent<string>) => {
        alive()
        const m = JSON.parse(e.data) as StreamMessage
        const handler = h[m.type] as ((d: unknown) => void) | undefined
        handler?.(m.data)
        if (m.type === 'snapshot') { attempt = 0; h.link('live') }
      }
      source.onerror = lost
    }
    h.link('connecting')
    open()
    return () => { closed = true; clearTimeout(retry); clearTimeout(watchdog); source?.close() }
  }

  history(q: HistoryQuery, signal?: AbortSignal) { return this.call<HistoryResult>('POST', '/history', q, signal) }

  acknowledge: TelemetryProvider['acknowledge'] = (id, on) => this.call('PUT', `/alerts/${enc(id)}/acknowledged`, { on })
  mute: TelemetryProvider['mute'] = (id, until) => this.call('PUT', `/alerts/${enc(id)}/muted`, { until })
  setLimits: TelemetryProvider['setLimits'] = (cls, l) => this.call('PUT', `/limits/${cls}`, l)
  setLimitOverride: TelemetryProvider['setLimitOverride'] = (id, l) => this.call('PUT', `/limit-overrides/${enc(id)}`, l)
  updateMachine: TelemetryProvider['updateMachine'] = (id, p) => this.call('PATCH', `/machines/${enc(id)}`, p)
  updateDisk: TelemetryProvider['updateDisk'] = (m, d, p) => this.call('PATCH', `/machines/${enc(m)}/disks/${enc(d)}`, p)
  updateServer: TelemetryProvider['updateServer'] = (p) => this.call('PATCH', '/settings', p)
  startPairing: TelemetryProvider['startPairing'] = (os) => this.call<PairingTicket>('POST', '/pairing', { os })
  decide: TelemetryProvider['decide'] = (id, approve) => this.call('PUT', `/pairing/${enc(id)}`, { approve })
  revoke: TelemetryProvider['revoke'] = (id) => this.call('DELETE', `/machines/${enc(id)}/credentials`)
}

const enc = encodeURIComponent
