import type { LimitClass, LimitTable, Limits, Severity } from '@/telemetry/schema'

/** Shipped defaults. The server's table replaces them as soon as it loads. */
export const DEFAULT_LIMITS: LimitTable = {
  cpu: { warn: 85, crit: 95, direction: 'above' },
  gpu: { warn: 83, crit: 92, direction: 'above' },
  'gpu-hotspot': { warn: 95, crit: 105, direction: 'above' },
  'gpu-memory': { warn: 95, crit: 105, direction: 'above' },
  board: { warn: 60, crit: 75, direction: 'above' },
  vrm: { warn: 90, crit: 105, direction: 'above' },
  hdd: { warn: 45, crit: 55, direction: 'above' },
  ssd: { warn: 60, crit: 70, direction: 'above' },
  nvme: { warn: 70, crit: 80, direction: 'above' },
  volume: { warn: 85, crit: 95, direction: 'above' },
  pool: { warn: 80, crit: 92, direction: 'above' },
  'cpu-fan': { warn: 400, crit: 200, direction: 'below' },
}

export const LIMIT_LABELS: Record<LimitClass, { label: string; unit: string }> = {
  cpu: { label: 'Processor', unit: '°C' }, gpu: { label: 'Graphics core', unit: '°C' },
  'gpu-hotspot': { label: 'Graphics hotspot', unit: '°C' }, 'gpu-memory': { label: 'Graphics memory', unit: '°C' },
  board: { label: 'Motherboard', unit: '°C' }, vrm: { label: 'Voltage regulators', unit: '°C' },
  hdd: { label: 'Mechanical disks', unit: '°C' }, ssd: { label: 'SATA SSDs', unit: '°C' }, nvme: { label: 'NVMe drives', unit: '°C' },
  volume: { label: 'Filesystem fill', unit: '%' }, pool: { label: 'Storage pool fill', unit: '%' },
  'cpu-fan': { label: 'CPU fan, minimum', unit: 'rpm' },
}

export const isBreached = (v: number, limit: number, d: Limits['direction']) => (d === 'above' ? v >= limit : v <= limit)

export const severityOf = (v: number | null, l: Limits | null | undefined): Severity | null =>
  v === null || !l ? null : isBreached(v, l.crit, l.direction) ? 'critical' : isBreached(v, l.warn, l.direction) ? 'warning' : null
