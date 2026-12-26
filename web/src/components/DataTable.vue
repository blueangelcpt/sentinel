<script setup lang="ts" generic="T">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowDown, ArrowUp, ChevronDown, ChevronRight, Columns3, RotateCcw } from '@lucide/vue'
import { usePrefs, type TableState } from '@/stores/prefs'
import { rem, useWidth } from '@/lib/use'
import EmptyState from './EmptyState.vue'
import MenuButton, { type MenuItem } from './MenuButton.vue'

export interface Column<R> { key: string; label: string; width: number; /** Width when the table is short of room. */ slim?: number; num?: boolean; /** Sort value. Omit for unsortable. null sorts last. */ sort?: (r: R) => string | number | null; hidden?: boolean; fixed?: boolean; tip?: string }
/**
 * Dense table: sort, resize, reorder, hide and group columns, expand rows.
 * Layout persists per `id`. Sorting on a live value re-ranks every 10 s, not
 * on every reading, so rows do not jump while being read.
 */
const props = defineProps<{ id: string; columns: Column<T>[]; rows: T[]; rowKey: (r: T) => string; label: string; groups?: Record<string, { label: string; of: (r: T) => string }>; expandable?: boolean; empty?: string; rowClass?: (r: T) => string | undefined; hideTools?: boolean; defaultGroup?: string }>()
const prefs = usePrefs()
const fresh = (): TableState => ({ order: props.columns.map((c) => c.key), hidden: props.columns.filter((c) => c.hidden).map((c) => c.key), widths: {}, sort: null, group: props.defaultGroup ?? null })
const state = computed<TableState>(() => prefs.tables[props.id] ?? fresh())
const save = (p: Partial<TableState>) => { prefs.tables = { ...prefs.tables, [props.id]: { ...state.value, ...p } } }
const cols = computed(() => {
  const by = new Map(props.columns.map((c) => [c.key, c]))
  const known = state.value.order.filter((k) => by.has(k))
  return [...known, ...props.columns.map((c) => c.key).filter((k) => !known.includes(k))].map((k) => by.get(k)!).filter((c) => !state.value.hidden.includes(c.key))
})
const box = ref<HTMLElement | null>(null)
const { width: room } = useWidth(box)
const full = computed(() => cols.value.reduce((a, c) => a + (state.value.widths[c.key] ?? c.width), props.expandable ? 28 : 0))
const slim = computed(() => room.value > 0 && room.value / rem() < full.value && props.columns.some((c) => c.slim))
const w = (c: Column<T>) => state.value.widths[c.key] ?? (slim.value ? c.slim ?? c.width : c.width)

const order = ref<string[]>([])
function rank() {
  const s = state.value.sort, c = s && props.columns.find((x) => x.key === s.key)
  const list = [...props.rows]
  if (s && c?.sort) list.sort((a, b) => { const x = c.sort!(a), y = c.sort!(b); if (x === null) return y === null ? 0 : 1; if (y === null) return -1; return (typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y), 'en', { numeric: true })) * s.dir })
  order.value = list.map(props.rowKey)
}
watch(() => [state.value.sort?.key, state.value.sort?.dir, props.rows.map(props.rowKey).join()], rank, { immediate: true })
let timer = 0
onMounted(() => (timer = window.setInterval(rank, 10_000))); onBeforeUnmount(() => clearInterval(timer))
const sections = computed(() => {
  const by = new Map(props.rows.map((r) => [props.rowKey(r), r]))
  const list = order.value.map((k) => by.get(k)).filter((r) => r !== undefined) as T[]
  const g = state.value.group ? props.groups?.[state.value.group] : undefined
  if (!g) return [{ name: null as string | null, rows: list }]
  const out = new Map<string, T[]>()
  for (const r of list) { const n = g.of(r); out.set(n, [...(out.get(n) ?? []), r]) }
  return [...out].sort(([a], [b]) => a.localeCompare(b)).map(([name, rows]) => ({ name: name as string | null, rows }))
})
const toggleSort = (c: Column<T>) => { const s = state.value.sort; const first = c.num ? -1 : 1; save({ sort: s?.key !== c.key ? { key: c.key, dir: first } : s.dir === first ? { key: c.key, dir: first === 1 ? -1 : 1 } : null }) }
const aria = (c: Column<T>) => (state.value.sort?.key === c.key ? (state.value.sort.dir === 1 ? 'ascending' : 'descending') : 'none')

const expanded = ref(new Set<string>())
const toggle = (k: string) => { const n = new Set(expanded.value); if (!n.delete(k)) n.add(k); expanded.value = n }

const setW = (c: Column<T>, v: number) => save({ widths: { ...state.value.widths, [c.key]: Math.max(44, Math.min(600, Math.round(v))) } })
function drag(e: PointerEvent, c: Column<T>) {
  const x = e.clientX, start = w(c), scale = parseFloat(getComputedStyle(document.documentElement).fontSize) / 16
  const el = e.currentTarget as HTMLElement; el.setPointerCapture(e.pointerId)
  const mv = (ev: PointerEvent) => setW(c, start + (ev.clientX - x) / scale)
  el.addEventListener('pointermove', mv); el.addEventListener('lostpointercapture', () => el.removeEventListener('pointermove', mv), { once: true })
}
const moving = ref<string | null>(null), target = ref<string | null>(null)
function shift(key: string, before: string) { if (key === before) return; const all = cols.value.map((c) => c.key).concat(state.value.hidden); const next = all.filter((k) => k !== key); const from = all.indexOf(key), to = all.indexOf(before); next.splice(next.indexOf(before) + (from < to ? 1 : 0), 0, key); save({ order: next }) }
const nudge = (c: Column<T>, d: -1 | 1) => { const ks = cols.value.map((x) => x.key), i = ks.indexOf(c.key), j = ks[i + d]; if (j) shift(c.key, j) }
function headKey(e: KeyboardEvent, c: Column<T>) { if (e.altKey && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) { e.preventDefault(); nudge(c, e.key === 'ArrowLeft' ? -1 : 1) } }

const colMenu = computed<MenuItem[]>(() => [
  ...props.columns.filter((c) => !c.fixed).map((c) => ({ label: c.label, checked: !state.value.hidden.includes(c.key), keep: true, run: () => save({ hidden: state.value.hidden.includes(c.key) ? state.value.hidden.filter((k) => k !== c.key) : [...state.value.hidden, c.key] }) })),
  { label: 'Reset columns', icon: RotateCcw, run: () => save(fresh()), divider: true },
])
const setGroup = (e: Event) => save({ group: (e.target as HTMLSelectElement).value || null })
const cell = (n: number) => `${n / 16}rem`
const total = computed(() => cols.value.reduce((a, c) => a + w(c), props.expandable ? 28 : 0))
</script>
<template>
  <div class="dt">
    <div v-if="!hideTools" class="bar tools"><slot name="tools" />
      <label v-if="groups" class="bar push"><span class="sub">Group by</span><select class="field" :value="state.group ?? ''" @change="setGroup"><option value="">Nothing</option><option v-for="(g, k) in groups" :key="k" :value="k">{{ g.label }}</option></select></label>
      <MenuButton :class="{ push: !groups }" :items="colMenu" label="Columns"><Columns3 :size="15" />Columns</MenuButton>
    </div>
    <div ref="box" class="scroll" :class="{ slim }" tabindex="0" role="region" :aria-label="label">
      <table :style="{ minWidth: cell(total) }"><caption class="sr">{{ label }}. Column headers sort. Alt and arrow keys move a column.</caption>
        <colgroup><col v-if="expandable" :style="{ width: cell(28) }" /><col v-for="c in cols" :key="c.key" :style="{ width: cell(w(c)) }" /></colgroup>
        <thead><tr><th v-if="expandable"><span class="sr">Expand</span></th>
          <th v-for="c in cols" :key="c.key" scope="col" :class="{ num: c.num, target: target === c.key }" :aria-sort="c.sort ? aria(c) : undefined" draggable="true"
            @dragstart="moving = c.key" @dragover.prevent="target = c.key" @dragend="moving = target = null" @drop.prevent="moving && shift(moving, c.key); moving = target = null">
            <button v-if="c.sort" type="button" :title="c.tip ?? c.label" @click="toggleSort(c)" @keydown="headKey($event, c)"><span class="clip">{{ c.label }}</span><component :is="state.sort.dir === 1 ? ArrowUp : ArrowDown" v-if="state.sort?.key === c.key" :size="12" /></button><span v-else class="clip">{{ c.label }}</span>
            <span class="grip" role="separator" tabindex="0" aria-orientation="vertical" :aria-label="`Resize ${c.label}`" :aria-valuenow="w(c)" aria-valuemin="44" aria-valuemax="600" draggable="true" @dragstart.stop.prevent @pointerdown.stop="drag($event, c)" @keydown.left.prevent="setW(c, w(c) - 8)" @keydown.right.prevent="setW(c, w(c) + 8)" @dblclick="setW(c, c.width)" />
          </th></tr></thead>
        <tbody v-for="s in sections" :key="s.name ?? ''">
          <tr v-if="s.name !== null" class="grp"><th :colspan="cols.length + (expandable ? 1 : 0)" scope="rowgroup"><span>{{ s.name }}</span> <span class="muted mono">{{ s.rows.length }}</span></th></tr>
          <template v-for="r in s.rows" :key="rowKey(r)">
            <tr :class="rowClass?.(r)"><td v-if="expandable" class="x"><button type="button" :aria-expanded="expanded.has(rowKey(r))" aria-label="Details" @click="toggle(rowKey(r))"><component :is="expanded.has(rowKey(r)) ? ChevronDown : ChevronRight" :size="14" /></button></td>
              <td v-for="c in cols" :key="c.key" :class="{ num: c.num }"><slot :name="c.key" :row="r">{{ c.sort?.(r) ?? '—' }}</slot></td></tr>
            <tr v-if="expanded.has(rowKey(r))" class="exp"><td :colspan="cols.length + 1"><slot name="expand" :row="r" /></td></tr>
          </template>
        </tbody>
      </table>
      <EmptyState v-if="!rows.length" :title="empty ?? 'Nothing to show'" />
    </div>
  </div>
</template>
<style scoped lang="scss">
.dt { min-width: 0; } .tools { padding: 6px 8px; border-bottom: 1px solid var(--line); min-height: 40px; }
.scroll { position: relative; overflow: auto; max-height: var(--dt-max, none); &:focus-visible { outline-offset: -2px; } }
table { width: 100%; table-layout: fixed; border-collapse: separate; border-spacing: 0; }
th, td { padding: 0 8px; height: 32px; text-align: left; border-bottom: 1px solid var(--line); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 400; }
thead th { position: sticky; top: 0; z-index: 3; height: 30px; background: var(--surface-2); color: var(--text-2); font-size: var(--fs-s); overflow: visible; button { display: inline-flex; align-items: center; gap: 3px; max-width: 100%; height: 26px; &:hover { color: var(--text); } } &[aria-sort='ascending'], &[aria-sort='descending'] { color: var(--text); font-weight: 500; } }
.num { text-align: right; button { flex-direction: row-reverse; } :deep(.mv), :deep(.tv) { vertical-align: middle; } }
.grip { position: absolute; z-index: 2; top: 4px; bottom: 4px; right: -4px; width: 8px; cursor: col-resize; touch-action: none; &::after { content: ''; position: absolute; inset: 0 3px; border-left: 1px solid var(--line); } &:hover::after, &:focus-visible::after { border-color: var(--accent); } }
th:last-child .grip { right: 0; }
.target { box-shadow: inset 2px 0 var(--accent); }
tbody tr:hover > td { background: var(--surface-2); } tbody:last-child tr:last-child td { border-bottom: 0; }
.grp th { height: 28px; background: var(--nav); color: var(--text-2); font-weight: 500; }
.x { padding: 0 0 0 6px; button { display: grid; place-items: center; width: 22px; height: 24px; color: var(--text-2); } }
.exp td { height: auto; padding: 12px 16px; background: var(--bg) !important; white-space: normal; }
</style>
