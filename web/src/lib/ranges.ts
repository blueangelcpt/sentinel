export interface Range { id: string; from: number; to: number; live: boolean }
const M = 60_000, H = 60 * M, D = 24 * H
export const RANGES = [
  { id: '5m', label: 'Last 5 minutes', short: '5 min', ms: 5 * M }, { id: '15m', label: 'Last 15 minutes', short: '15 min', ms: 15 * M },
  { id: '1h', label: 'Last hour', short: '1 h', ms: H }, { id: '6h', label: 'Last 6 hours', short: '6 h', ms: 6 * H }, { id: '24h', label: 'Last 24 hours', short: '24 h', ms: D },
  { id: '7d', label: 'Last 7 days', short: '7 d', ms: 7 * D }, { id: '30d', label: 'Last 30 days', short: '30 d', ms: 30 * D }, { id: '90d', label: 'Last 90 days', short: '90 d', ms: 90 * D },
]
export const preset = (id: string): Range => { const r = RANGES.find((x) => x.id === id) ?? RANGES[2]!; const to = Date.now(); return { id: r.id, from: to - r.ms, to, live: true } }
