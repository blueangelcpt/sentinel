import type { Availability, Quantity } from '@/telemetry/schema'

export interface Measure { n: string; u: string }
export const DASH = '—'

const scale = (v: number, step: number, units: string[]): [number, string] => {
  let i = 0
  while (Math.abs(v) >= step * 0.9995 && i < units.length - 1) { v /= step; i++ }
  return [v, units[i]!]
}

export const fmtCapacity = (v: number): Measure => {
  const [n, u] = scale(v, 1000, ['B', 'kB', 'MB', 'GB', 'TB', 'PB'])
  return { n: u === 'GB' || u === 'MB' ? n.toFixed(0) : n >= 100 ? n.toFixed(0) : n >= 10 ? n.toFixed(1) : n.toFixed(2), u }
}
export const fmtMemory = (v: number): Measure => {
  if (v === 0) return { n: '0', u: 'GiB' }
  const g = v / 1024 ** 3
  return { n: g % 1 === 0 ? String(g) : g.toFixed(1), u: 'GiB' }
}
export const fmtRate = (bytes: number, bits: boolean): Measure => {
  const v = bits ? (bytes * 8) / 1e6 : bytes / 1e6
  return { n: v === 0 ? '0' : v < 0.095 ? '<0.1' : v >= 99.95 ? v.toFixed(0) : v.toFixed(1), u: bits ? 'Mb/s' : 'MB/s' }
}
export function fmt(q: Quantity, v: number, bits = true): Measure {
  switch (q) {
    case 'temperature': return { n: v.toFixed(0), u: '°C' }
    case 'percent': return { n: v.toFixed(0), u: '%' }
    case 'memory': return fmtMemory(v)
    case 'capacity': return fmtCapacity(v)
    case 'netrate': return fmtRate(v, bits)
    case 'diskrate': return fmtRate(v, false)
    case 'rpm': return { n: v.toFixed(0), u: 'rpm' }
    case 'power': return { n: v.toFixed(0), u: 'W' }
    case 'frequency': return { n: (v / 1e9).toFixed(2), u: 'GHz' }
    case 'count': return { n: v.toFixed(0), u: '' }
  }
}
export const text = (q: Quantity, v: number | null, bits = true) => {
  if (v === null) return DASH
  const m = fmt(q, v, bits)
  return m.u === '%' || !m.u ? m.n + (m.u ? ' ' + m.u : '') : `${m.n} ${m.u}`
}
export const unitOf = (q: Quantity, bits = true) =>
  ({ temperature: '°C', percent: '%', memory: 'GiB', capacity: 'TB', netrate: bits ? 'Mb/s' : 'MB/s', diskrate: 'MB/s', rpm: 'rpm', power: 'W', frequency: 'GHz', count: '' })[q]
/** Value in the unit a chart axis uses. */
export const toAxis = (q: Quantity, v: number, bits = true) =>
  q === 'memory' ? v / 1024 ** 3 : q === 'capacity' ? v / 1e12 : q === 'netrate' ? (bits ? v * 8 : v) / 1e6 : q === 'diskrate' ? v / 1e6 : q === 'frequency' ? v / 1e9 : v

export const duration = (ms: number, parts = 2) => {
  const s = Math.max(0, Math.round(ms / 1000))
  if (s < 60) return `${s} s`
  const d = Math.floor(s / 86400), h = Math.floor((s % 86400) / 3600), m = Math.floor((s % 3600) / 60)
  const out = d ? [`${d} d`, h ? `${h} h` : ''] : h ? [`${h} h`, m ? `${m} min` : ''] : [`${m} min`]
  return out.filter(Boolean).slice(0, parts).join(' ')
}
const two = (n: number) => String(n).padStart(2, '0')
export const clock = (t: number, seconds = true) => { const d = new Date(t); return `${two(d.getHours())}:${two(d.getMinutes())}${seconds ? ':' + two(d.getSeconds()) : ''}` }
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
export const day = (t: number) => { const d = new Date(t); return `${d.getDate()} ${MONTHS[d.getMonth()]}` }
export const stamp = (t: number, now = Date.now()) => (new Date(t).toDateString() === new Date(now).toDateString() ? clock(t, false) : `${day(t)} ${clock(t, false)}`)

export const AVAILABILITY: Record<Exclude<Availability, 'ok'>, { short: string; label: string }> = {
  unsupported: { short: 'n/a', label: 'Not supported' },
  'no-permission': { short: 'denied', label: 'Missing permission' },
  'missing-dependency': { short: 'setup', label: 'Missing dependency' },
  error: { short: 'error', label: 'Collection error' },
}
export const bayName = (bay: number | null) => (bay === null ? DASH : `Bay ${two(bay)}`)
export const hours = (h: number) => h.toLocaleString('en-GB').replace(/,/g, ' ')
export const maskSerial = (s: string) => '•'.repeat(Math.max(0, Math.min(6, s.length - 4))) + s.slice(-4)
