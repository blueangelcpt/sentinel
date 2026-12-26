import { defineStore } from 'pinia'
import { reactive, toRefs, watch } from 'vue'

export type Density = 'comfortable' | 'compact'
export interface TableState { order: string[]; hidden: string[]; widths: Record<string, number>; sort: { key: string; dir: 1 | -1 } | null; group: string | null }
export type MonitorView = 'machines' | 'thermal' | 'storage' | 'selected' | 'custom'
export type Panel = 'machines' | 'table' | 'thermal' | 'racks' | 'alerts' | 'pools'

const defaults = () => ({
  navExpanded: true,
  summaryOpen: true,
  layout: 'grid' as 'grid' | 'table',
  density: 'comfortable' as Density,
  /** 'all', 'group:<name>' or 'machine:<id>' */
  scope: 'all',
  machineOrder: [] as string[],
  bits: true,
  maskSerials: false,
  nasView: 'bays' as 'bays' | 'heat',
  pinned: [] as string[],
  gpuChoice: {} as Record<string, string>,
  tables: {} as Record<string, TableState>,
  monitor: {
    view: 'machines' as MonitorView, density: 'compact' as Density, clock: true, rotate: false, rotateSeconds: 30,
    selected: [] as string[], panels: ['machines', 'alerts'] as Panel[],
  },
})
export type Prefs = ReturnType<typeof defaults>
const KEY = 'sentinel.prefs.v1'

export const usePrefs = defineStore('prefs', () => {
  const base = defaults()
  try {
    const saved = JSON.parse(localStorage.getItem(KEY) ?? '{}') as Partial<Prefs>
    Object.assign(base, saved, { monitor: { ...base.monitor, ...saved.monitor } })
  } catch { /* storage blocked or corrupt: run on defaults */ }
  if (matchMedia('(max-width: 1500px)').matches && !hasSaved()) base.navExpanded = false
  const state = reactive(base)
  watch(state, () => { try { localStorage.setItem(KEY, JSON.stringify(state)) } catch { /* in-memory only */ } }, { deep: true })
  const togglePin = (id: string) => { state.pinned = state.pinned.includes(id) ? state.pinned.filter((p) => p !== id) : [...state.pinned, id] }
  const reset = () => Object.assign(state, defaults())
  return { ...toRefs(state), togglePin, reset }
})
function hasSaved() { try { return localStorage.getItem(KEY) !== null } catch { return false } }
