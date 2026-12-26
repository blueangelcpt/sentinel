<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { FileDown, ImageDown, Table2 } from '@lucide/vue'
import type { HistoryResult, Limits, Quantity } from '@/telemetry/schema'
import { clock, DASH, day, stamp, toAxis, unitOf } from '@/lib/format'
import { init, joinCrosshair, type ECharts, type EChartsCoreOption } from '@/lib/echarts'
import { saveFile, toCsv } from '@/lib/export'
import type { Range } from '@/lib/ranges'
import { vTip } from '@/lib/tip'
import { rem, say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'

/**
 * Time series for one unit. Charts with the same `group` share a crosshair.
 * The line is the average per bucket; the band is min to max, so a two-second
 * spike stays visible at 90 days. Buckets with no telemetry leave a gap.
 */
export interface Trace { id: string; label: string; color?: number }
const props = withDefaults(defineProps<{ title: string; traces: Trace[]; quantity: Quantity; range: Range; height?: number; group?: string; limits?: Limits | null; events?: boolean; tools?: boolean; stats?: boolean }>(), { height: 180, stats: true, tools: false, events: false, group: 'main', limits: null })
const emit = defineEmits<{ zoom: [from: number, to: number] }>()
const fleet = useFleet(), prefs = usePrefs()
const COLORS = ['#338ced', '#e76624', '#00a888', '#d28e05', '#e24d8b', '#9887ef']
const el = ref<HTMLElement | null>(null), data = shallowRef<HistoryResult | null>(null), failed = ref(false), table = ref(false)
const color = (t: Trace, i: number) => COLORS[(t.color ?? i) % COLORS.length]!
const unit = computed(() => unitOf(props.quantity, prefs.bits))
const digits = computed(() => (props.quantity === 'frequency' || props.quantity === 'capacity' ? 2 : props.quantity === 'percent' || props.quantity === 'rpm' || props.quantity === 'power' || props.quantity === 'count' ? 0 : 1))
const show = (v: number | null | undefined) => (v === null || v === undefined ? DASH : toAxis(props.quantity, v, prefs.bits).toFixed(digits.value))
let leave = () => {}
let chart: ECharts | null = null, ro: ResizeObserver | null = null, abort: AbortController | null = null, timer = 0
const live = () => (props.range.live ? { from: Date.now() - (props.range.to - props.range.from), to: Date.now() } : { from: props.range.from, to: props.range.to })
let shown = live()

async function load() {
  abort?.abort(); abort = new AbortController()
  const mine = abort
  if (!props.traces.length) { data.value = null; draw(); return }
  const { from, to } = live()
  const width = el.value?.clientWidth ?? 600
  const buckets = Math.max(40, Math.min(360, Math.round(width / 3), Math.round((to - from) / 1000 / (fleet.server?.sampleSeconds ?? 2))))
  try {
    const r = await fleet.provider().history({ keys: props.traces.map((t) => t.id), from, to, buckets }, mine.signal)
    if (mine.signal.aborted) return
    data.value = r; shown = { from, to }; failed.value = false; draw()
  } catch (e) { if (!mine.signal.aborted) { failed.value = true; console.warn('History request failed', e) } }
}
const esc = (s: string) => s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]!)
const marks = computed(() => {
  if (!props.events) return []
  const ids = new Set(props.traces.map((t) => t.id.split('/')[0]))
  return fleet.events.filter((e) => e.machineId && ids.has(e.machineId))
})
function bounds(): { min?: number; max?: number; interval?: number; scale?: boolean } {
  let lo = Infinity, hi = -Infinity
  for (const s of Object.values(data.value?.series ?? {})) for (let i = 0; i < s.min.length; i++) { const a = s.min[i], b = s.max[i]; if (a != null && b != null) { lo = Math.min(lo, a); hi = Math.max(hi, b) } }
  if (props.quantity === 'percent') return { min: 0, max: 100, interval: 25 }
  if (!Number.isFinite(lo)) return { min: 0, max: 1 }
  const a = toAxis(props.quantity, lo, prefs.bits), b = toAxis(props.quantity, hi, prefs.bits)
  if (props.quantity === 'temperature') {
    const l = props.limits
    const top = l && b > l.warn - 15 ? Math.max(b, b > l.warn ? l.crit : l.warn) : b
    const step = top - a > 45 ? 20 : top - a > 12 ? 10 : 5
    return { min: Math.floor((a - 2) / step) * step, max: Math.ceil((top + 1) / step) * step, interval: step }
  }
  if (props.quantity === 'capacity') return { scale: true }
  return { min: 0 }
}
/** A reading with gaps on both sides has no line to show it, so it gets a dot. */
const dots = (a: (number | string | undefined)[][]) => a.map((p, j) => (p[1] !== '-' && (a[j - 1]?.[1] ?? '-') === '-' && (a[j + 1]?.[1] ?? '-') === '-' ? { value: p, symbol: 'circle', symbolSize: 4 } : p))
function draw() {
  if (!chart) return
  const r = data.value, k = rem(), { from, to } = shown, span = to - from
  const series: Record<string, unknown>[] = [], limitLines: Record<string, unknown>[] = []
  if (r) props.traces.forEach((t, i) => {
    const s = r.series[t.id]; if (!s) return
    const c = color(t, i), at = (a: (number | null)[]) => a.map((v, j) => [r.times[j], v === null ? '-' : toAxis(props.quantity, v, prefs.bits)])
    if (props.traces.length <= 3) {
      series.push({ id: `${t.id}:lo`, name: t.id, type: 'line', stack: t.id, stackStrategy: 'all', data: at(s.min), symbol: 'none', silent: true, lineStyle: { opacity: 0 }, tooltip: { show: false } },
        { id: `${t.id}:hi`, name: t.id, type: 'line', stack: t.id, stackStrategy: 'all', data: s.max.map((v, j) => [r.times[j], v === null || s.min[j] == null ? '-' : toAxis(props.quantity, v, prefs.bits) - toAxis(props.quantity, s.min[j]!, prefs.bits)]), symbol: 'none', silent: true, lineStyle: { opacity: 0 }, areaStyle: { color: c, opacity: 0.22 } })
    }
    if (i === 0) {
      const b = bounds(), l = props.limits
      // Limits are two-point series rather than markLines, whose colours leak between items when the chart refreshes.
      for (const [v, name, col] of l ? ([[l.warn, 'Warning', '#fbbf24'], [l.crit, 'Critical', '#f87171']] as const) : []) if (b.max === undefined || v <= b.max) limitLines.push({ id: name, tooltip: { show: false }, name, type: 'line', data: [[from, v], [to, v]], silent: true, symbol: 'circle', symbolSize: 0.01, showSymbol: true, z: 3, itemStyle: { color: col }, lineStyle: { color: col, type: 'dashed', width: 1, opacity: 0.8 }, label: { show: true, position: 'right', offset: [2 * k, -8 * k], color: col, fontSize: 10 * k, fontFamily: 'IBM Plex Sans', formatter: (p: { dataIndex: number }) => (p.dataIndex === 0 ? `${name} ${v}` : '') } })
      const flags: Record<string, unknown>[] = []
      for (const e of marks.value) if (e.at >= from && e.at <= to) flags.push({ xAxis: e.at, lineStyle: { color: '#8a99ac', type: 'dotted', width: 1 }, label: { formatter: '◆', position: 'end', distance: 2, color: '#a5b3c5', fontSize: 9 * k } })
      // Own series: mixed styles inside one markLine bleed into each other.
      if (flags.length) series.push({ id: 'events', name: 'events', type: 'line', data: [], silent: true, markLine: { silent: true, symbol: 'none', animation: false, data: flags } })
    }
    series.push({ id: t.id, name: t.id, type: 'line', data: dots(at(s.avg)), symbol: 'none', showSymbol: true, showAllSymbol: true, connectNulls: false, sampling: undefined, lineStyle: { color: c, width: 1.5 }, itemStyle: { color: c }, z: 4 })
  })
  series.push(...limitLines)
  const option: EChartsCoreOption = {
    animation: false, backgroundColor: 'transparent',
    grid: { left: 42 * k, right: 10 * k, top: 14 * k, bottom: 20 * k },
    xAxis: { type: 'time', min: from, max: to, axisLine: { lineStyle: { color: '#3a485a' } }, axisTick: { show: false }, splitLine: { show: false }, splitNumber: Math.max(3, Math.round((el.value?.clientWidth ?? 600) / (170 * k))),
      axisLabel: { color: '#8a99ac', fontSize: 10.5 * k, fontFamily: 'IBM Plex Mono', hideOverlap: true, formatter: (v: number) => (span > 2.5 * 864e5 ? day(v) : span < 6 * 6e4 ? clock(v) : clock(v, false) === '00:00' ? day(v) : clock(v, false)) }, axisPointer: { show: true, label: { show: false } } },
    // null clears what an earlier draw set; leaving it out would keep it.
    yAxis: { type: 'value', min: null, max: null, interval: null, scale: false, ...bounds(), splitNumber: props.height < 130 ? 2 : 4, splitLine: { lineStyle: { color: '#1f2a37' } }, axisLabel: { color: '#8a99ac', fontSize: 10.5 * k, fontFamily: 'IBM Plex Mono', formatter: (v: number) => String(Number(v.toFixed(props.quantity === 'capacity' ? 3 : 2))) } },
    tooltip: { trigger: 'axis', confine: true, transitionDuration: 0, backgroundColor: '#1e2936', borderColor: '#3a485a', borderWidth: 1, padding: [6, 9], textStyle: { color: '#e6edf5', fontSize: 12 * k, fontFamily: 'IBM Plex Sans' }, axisPointer: { type: 'line', lineStyle: { color: '#8a99ac', type: 'solid', width: 1 } },
      formatter: (ps: { seriesName: string; dataIndex: number }[]) => {
        const p = ps.find((x) => props.traces.some((t) => t.id === x.seriesName)), res = data.value; if (!p || !res) return ''
        const j = p.dataIndex, step = (res.times[1] ?? 0) - (res.times[0] ?? 0)
        const rows = props.traces.map((t, i) => { const s = res.series[t.id]; const a = s?.avg[j], lo = s?.min[j], hi = s?.max[j]
          return `<div style="display:flex;gap:8px;align-items:center"><i style="width:10px;height:2px;background:${color(t, i)}"></i>${esc(t.label)}<b style="margin-left:auto;padding-left:14px;font:500 1em 'IBM Plex Mono'">${a == null ? 'No data' : `${show(a)} ${unit.value}`}</b>${a != null && show(lo) !== show(hi) ? `<span style="color:#a5b3c5;font-family:'IBM Plex Mono'">${show(lo)} to ${show(hi)}</span>` : ''}</div>` })
        const ev = marks.value.filter((e) => Math.abs(e.at - (res.times[j] ?? 0)) <= Math.max(step, span / 120)).map((e) => `<div style="color:#a5b3c5;max-width:280px;white-space:normal">◆ ${esc(e.text)}</div>`)
        return `<div style="color:#a5b3c5;font-family:'IBM Plex Mono'">${stampS(res.times[j] ?? 0)}</div>${rows.join('')}${ev.join('')}`
      } },
    series,
  }
  chart.setOption(option, { replaceMerge: ['series'] })
}
const stampS = (t: number) => `${day(t)} ${clock(t, props.range.to - props.range.from < 864e5)}`

const stat = computed(() => props.traces.map((t, i) => {
  const s = data.value?.series[t.id]; let lo: number | null = null, hi: number | null = null, sum = 0, n = 0, last: number | null = null
  s?.avg.forEach((v, j) => { if (v === null) return; sum += v; n++; last = v; const a = s.min[j]!, b = s.max[j]!; if (lo === null || a < lo) lo = a; if (hi === null || b > hi) hi = b })
  return { t, c: color(t, i), lo, hi, avg: n ? sum / n : null, last, gap: s ? s.avg.some((v) => v === null) : false }
}))
const none = computed(() => data.value !== null && stat.value.every((s) => s.avg === null))

// Drag across the plot to zoom every chart on the page to that span.
const sel = ref<{ a: number; b: number } | null>(null)
function down(e: PointerEvent) { if (e.button || e.pointerType === 'touch') return; const x = e.clientX - el.value!.getBoundingClientRect().left; sel.value = { a: x, b: x }; el.value!.setPointerCapture(e.pointerId) }
function move(e: PointerEvent) { if (sel.value) sel.value = { a: sel.value.a, b: e.clientX - el.value!.getBoundingClientRect().left } }
function up() {
  const s = sel.value; sel.value = null
  if (!s || !chart || Math.abs(s.a - s.b) < 8) return
  const [x1, x2] = [Math.min(s.a, s.b), Math.max(s.a, s.b)].map((x) => Number(chart!.convertFromPixel({ xAxisIndex: 0 }, x))) as [number, number]
  const from = Math.max(shown.from, x1), to = Math.min(shown.to, x2)
  if (to - from >= 20_000) emit('zoom', from, to)
}
const slug = () => props.title.toLowerCase().replace(/\W+/g, '-')
async function csv() {
  const r = data.value; if (!r) return
  const head = ['time', ...props.traces.flatMap((t) => ['min', 'avg', 'max'].map((x) => `${t.label} ${x} (${unit.value || 'count'})`))]
  const num = (v: number | null | undefined) => (v == null ? null : Number(toAxis(props.quantity, v, prefs.bits).toFixed(3)))
  const rows = r.times.map((t, j) => [new Date(t).toISOString(), ...props.traces.flatMap((x) => { const s = r.series[x.id]; return [num(s?.min[j]), num(s?.avg[j]), num(s?.max[j])] })])
  if (await saveFile(`sentinel-${slug()}.csv`, toCsv([head, ...rows]))) say('CSV exported')
}
async function png() {
  if (!chart || !el.value) return
  // Compose title and legend around the plot, so the image stands alone.
  const img = new Image(); img.src = chart.getDataURL({ pixelRatio: 2, backgroundColor: '#121922' }); await img.decode()
  const c = document.createElement('canvas'), pad = 24, line = 34; c.width = img.width + pad * 2; c.height = img.height + pad * 2 + 44 + props.traces.length * line
  const g = c.getContext('2d')!; g.fillStyle = '#121922'; g.fillRect(0, 0, c.width, c.height); g.fillStyle = '#e6edf5'; g.font = '600 26px "IBM Plex Sans"'; g.fillText(`${props.title}${unit.value ? ` (${unit.value})` : ''}, ${stamp(shown.from)} to ${stamp(shown.to)}`, pad, pad + 22); g.drawImage(img, pad, pad + 40)
  g.font = '400 22px "IBM Plex Sans"'; stat.value.forEach((s, i) => { const y = pad + 40 + img.height + 28 + i * line; g.fillStyle = s.c; g.fillRect(pad, y - 9, 24, 4); g.fillStyle = '#a5b3c5'; g.fillText(`${s.t.label}   min ${show(s.lo)}   avg ${show(s.avg)}   max ${show(s.hi)}`, pad + 34, y) })
  const blob = await new Promise<Blob | null>((ok) => c.toBlob(ok, 'image/png'))
  if (blob && (await saveFile(`sentinel-${slug()}.png`, blob))) say('Image exported')
}
const plan = () => { clearInterval(timer); if (props.range.live) timer = window.setInterval(() => { if (fleet.link === 'live' && !document.hidden && !sel.value) void load() }, Math.max((fleet.server?.sampleSeconds ?? 2) * 1000, Math.min(60_000, (props.range.to - props.range.from) / 200))) }

onMounted(() => {
  chart = init(el.value!, null, { renderer: 'canvas' }); leave = joinCrosshair(props.group, chart)
  ro = new ResizeObserver(() => { chart?.resize(); draw() }); ro.observe(el.value!)
  void load(); plan()
})
watch(() => [props.traces.map((t) => t.id).join('|'), props.range.id, props.range.from, props.range.to], () => { void load(); plan() })
watch(() => [props.limits, prefs.bits, marks.value.length], draw)
onBeforeUnmount(() => { clearInterval(timer); abort?.abort(); ro?.disconnect(); leave(); chart?.dispose(); chart = null })
</script>
<template>
  <figure class="hc">
    <figcaption><h3 class="clip">{{ title }} <span v-if="unit" class="muted">{{ unit }}</span></h3>
      <span v-if="tools" class="bar tl"><button type="button" class="btn quiet icon" :aria-pressed="table" aria-label="Show as table" v-tip="'Show as table'" @click="table = !table"><Table2 :size="14" /></button><button type="button" class="btn quiet icon" aria-label="Export CSV" v-tip="'Export CSV'" @click="csv"><FileDown :size="14" /></button><button type="button" class="btn quiet icon" aria-label="Export PNG" v-tip="'Export PNG'" @click="png"><ImageDown :size="14" /></button></span></figcaption>
    <div class="plot" :style="{ height: `${height / 16}rem` }"><div ref="el" class="cv" role="img" :aria-label="`${title}. ${stat.map((s) => `${s.t.label}: minimum ${show(s.lo)}, average ${show(s.avg)}, maximum ${show(s.hi)} ${unit}`).join('. ')}`" @pointerdown="down" @pointermove="move" @pointerup="up" @pointercancel="sel = null" />
      <span v-if="sel" class="sel" :style="{ left: `${Math.min(sel.a, sel.b)}px`, width: `${Math.abs(sel.a - sel.b)}px` }" />
      <p v-if="failed && !data" class="msg sub">History could not be loaded. <button type="button" class="link" @click="load">Try again</button></p><p v-else-if="none" class="msg sub">No telemetry in this period</p></div>
    <table v-if="stats" class="mono st"><thead><tr><th><span class="sr">Series</span></th><th>Min</th><th>Avg</th><th>Max</th></tr></thead><tbody><tr v-for="s in stat" :key="s.t.id"><th><i :style="{ background: s.c }" /><span class="clip">{{ s.t.label }}</span><span v-if="s.gap && !none" class="muted gap">has gaps</span></th><td>{{ show(s.lo) }}</td><td>{{ show(s.avg) }}</td><td>{{ show(s.hi) }}</td></tr></tbody></table>
    <div v-if="table && data" class="tb" tabindex="0"><table class="mono"><thead><tr><th>Time</th><th v-for="t in traces" :key="t.id">{{ t.label }}</th></tr></thead><tbody><tr v-for="(t, j) in data.times" :key="t"><td>{{ stampS(t) }}</td><td v-for="x in traces" :key="x.id">{{ show(data.series[x.id]?.avg[j]) }}</td></tr></tbody></table></div>
  </figure>
</template>
<style scoped lang="scss">
.hc { min-width: 0; } figcaption { display: flex; align-items: center; justify-content: space-between; min-height: 24px; h3 { .muted { font-weight: 400; margin-left: 4px; } } } .tl { gap: 0; }
.plot { position: relative; } .cv { position: absolute; inset: 0; cursor: crosshair; } .sel { position: absolute; top: 14px; bottom: 20px; background: var(--accent-soft); border: solid var(--accent); border-width: 0 1px; pointer-events: none; } .msg { position: absolute; inset: 0; display: grid; place-content: center; pointer-events: none; button { pointer-events: auto; } }
table { width: 100%; border-collapse: collapse; font-size: var(--fs-s); } .st { table-layout: fixed; th:not(:first-child), td { width: 58px; text-align: right; font-weight: 400; } thead th { color: var(--text-3); font-weight: 400; font-size: var(--fs-xs); font-family: var(--sans); } tbody th { display: flex; align-items: center; gap: 7px; font: 400 var(--fs-s) var(--sans); color: var(--text-2); text-align: left; min-width: 0; i { width: 12px; height: 2px; flex: none; } .gap { white-space: nowrap; } } td { height: 20px; } }
.tb { position: relative; max-height: 220px; overflow: auto; margin-top: 8px; border: 1px solid var(--line); th, td { padding: 2px 10px; text-align: right; white-space: nowrap; &:first-child { text-align: left; } } th { position: sticky; top: 0; background: var(--surface-2); font-weight: 500; } }
</style>
