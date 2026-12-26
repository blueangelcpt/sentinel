/**
 * Deterministic signal generator. Every demo reading is a pure function of
 * time, so live values and any history range always agree with each other.
 */
const hash = (seed: number, n: number) => {
  let h = Math.imul(seed ^ 0x9e3779b9, 0x85ebca6b) ^ Math.imul(n | 0, 0xc2b2ae35)
  h = Math.imul(h ^ (h >>> 15), 0x27d4eb2d)
  h ^= h >>> 13
  return ((h >>> 0) / 4294967296) * 2 - 1
}
export const seedOf = (s: string) => {
  let h = 2166136261
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619)
  return h
}
/** Smooth noise in [-1, 1] with the given period. */
export const noise = (seed: number, t: number, period: number) => {
  const x = t / period
  const i = Math.floor(x)
  const f = x - i
  const u = f * f * (3 - 2 * f)
  return hash(seed, i) * (1 - u) + hash(seed, i + 1) * u
}
const S = 1000, M = 60 * S, H = 60 * M
export const DAY = 24 * H
export { S, M, H }

export type Signal = (t: number) => number | null
type Num = (t: number) => number

export const constant = (v: number): Num => () => v

/** Load-like signal. `slow` carries what a heatsink feels, `fast` is what a scheduler shows. */
export const load = (id: string, base: number, swing: number, o: { diurnal?: number; spikes?: number; jitter?: number; max?: number } = {}) => {
  const s = seedOf(id)
  const slow: Num = (t) => {
    const hour = ((t / H + 2) % 24 + 24) % 24
    const day = (o.diurnal ?? 0) * Math.max(-0.6, Math.sin(((hour - 9) / 24) * 2 * Math.PI))
    return base + day + swing * (0.55 * noise(s, t, 5 * H) + 0.45 * noise(s + 1, t, 34 * M))
  }
  const fast: Num = (t) => {
    let v = slow(t) + swing * (0.4 * noise(s + 2, t, 3 * M) + (o.jitter ?? 0.35) * noise(s + 3, t, 9 * S))
    // Short bursts: about one 25-second window in 40.
    if (o.spikes && hash(s + 4, Math.floor(t / (25 * S))) > 0.95) v += o.spikes
    return Math.min(o.max ?? 100, Math.max(0, v))
  }
  return { slow, fast }
}

export const temp = (id: string, idle: number, slow: Num, k: number, wobble = 0.8): Num => {
  const s = seedOf(id)
  return (t) => idle + k * Math.max(0, slow(t)) + wobble * (0.7 * noise(s, t, 4 * M) + 0.3 * noise(s + 1, t, 17 * S))
}

/** Adds a step that ramps in over `rise` starting at `from` and stays. */
export const ramp = (f: Num, from: number, rise: number, by: number): Num => (t) =>
  f(t) + (t <= from ? 0 : by * (1 - Math.exp(-(t - from) / rise)))

export const filling = (nowBytes: number, perDay: number, t0: number): Num => (t) => nowBytes + (perDay * (t - t0)) / DAY

/** Removes telemetry inside outage windows. */
export const withGaps = (f: Num, gaps: [number, number][]): Signal => (t) =>
  gaps.some(([a, b]) => t >= a && t < b) ? null : f(t)
