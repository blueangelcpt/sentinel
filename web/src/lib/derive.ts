import type { Disk, Machine, Sensor, Volume } from '@/telemetry/schema'

export const val = (m: Machine, key: string) => m.sensors[key]?.value ?? null

/** Readings from a machine we cannot reach are history, not telemetry. */
export const isLive = (m: Machine) => m.connectivity === 'online' || m.connectivity === 'maintenance'

/**
 * Volumes that may be added together: pools plus filesystems outside pools.
 * Pool members and parity are left out, so no byte is counted twice.
 */
export const topVolumes = (m: Machine): Volume[] => m.volumes.filter((v) => !v.poolId && !v.note?.startsWith('SnapRAID'))
export const storageTotals = (m: Machine) => {
  let used = 0, total = 0, known = true
  for (const v of topVolumes(m)) {
    const u = val(m, `vol.${v.id}.used`)
    if (u === null) known = false
    used += u ?? 0; total += v.totalBytes
  }
  return { used: known && total ? used : null, total, pct: known && total ? (used / total) * 100 : null }
}
/** Default order of concern: a 52 °C mechanical disk outranks a 55 °C NVMe drive. */
const LIMIT = { hdd: 45, ssd: 60, nvme: 70 } as const
export const diskConcern = (kind: Disk['kind'], v: number) => v + (v >= LIMIT[kind] ? 1000 : 0)
export const hottestDisk = (m: Machine): { disk: Disk; sensor: Sensor } | null => {
  let best: { disk: Disk; sensor: Sensor } | null = null
  for (const disk of m.disks) {
    const sensor = m.sensors[`disk.${disk.id}.temp`]
    if (sensor && sensor.value !== null && (!best || diskConcern(disk.kind, sensor.value) > diskConcern(best.disk.kind, best.sensor.value!))) best = { disk, sensor }
  }
  return best
}
/** The adapter doing the work: discrete first, then the busiest. */
export const activeGpu = (m: Machine) =>
  [...m.gpus].sort((a, b) => Number(b.kind === 'discrete') - Number(a.kind === 'discrete') || (val(m, `${b.id}.util`) ?? -1) - (val(m, `${a.id}.util`) ?? -1))[0] ?? null
export const fullestVolume = (m: Machine) => {
  let best: { volume: Volume; pct: number } | null = null
  for (const volume of topVolumes(m)) {
    const pct = val(m, `vol.${volume.id}.pct`)
    if (pct !== null && (!best || pct > best.pct)) best = { volume, pct }
  }
  return best
}
export const smartSummary = (m: Machine) => {
  const n = (s: Disk['smart']) => m.disks.filter((d) => d.smart === s).length
  if (n('failed')) return { level: 'critical' as const, text: `${n('failed')} failed` }
  if (n('attention')) return { level: 'warning' as const, text: `${n('attention')} needs attention` }
  if (n('unavailable')) return { level: 'unknown' as const, text: `SMART on ${m.disks.length - n('unavailable')} of ${m.disks.length}` }
  return { level: 'healthy' as const, text: 'SMART passed' }
}
export const fansOf = (m: Machine) => Object.values(m.sensors).filter((s) => s.component === 'cooling')
export const median = (xs: number[]) => {
  if (!xs.length) return 0
  const s = [...xs].sort((a, b) => a - b), i = s.length >> 1
  return s.length % 2 ? s[i]! : (s[i - 1]! + s[i]!) / 2
}
/** Outlier: well above peers of the same kind, by median and spread. */
export const deviations = (xs: (number | null)[]) => {
  const ok = xs.filter((x): x is number => x !== null)
  const mid = median(ok), mad = median(ok.map((x) => Math.abs(x - mid)))
  const cut = Math.max(5, mad * 4)
  return { mid, items: xs.map((x) => (x === null ? null : { delta: x - mid, outlier: ok.length >= 3 && Math.abs(x - mid) >= cut })) }
}
