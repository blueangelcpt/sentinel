import { LineChart } from 'echarts/charts'
import { GridComponent, MarkLineComponent, TooltipComponent } from 'echarts/components'
import { init, use, type ECharts } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'

// Only what the history chart draws. Importing 'echarts' whole would triple this chunk.
use([LineChart, GridComponent, TooltipComponent, MarkLineComponent, CanvasRenderer])
export { init }

/**
 * Shared crosshair. Peers follow the time under the pointer, not its pixel or
 * data index, so charts of different widths and series counts stay in step.
 * (echarts.connect matches by series, which fails when limits add series.)
 */
const groups = new Map<string, Set<ECharts>>()
export function joinCrosshair(group: string, chart: ECharts) {
  const peers = groups.get(group) ?? new Set<ECharts>()
  groups.set(group, peers.add(chart))
  const zr = chart.getZr()
  const others = () => [...peers].filter((c) => c !== chart && c.getOption())
  const move = (e: { offsetX: number; offsetY: number }) => {
    if (!chart.containPixel('grid', [e.offsetX, e.offsetY])) return out()
    const t = Number(chart.convertFromPixel({ xAxisIndex: 0 }, e.offsetX))
    for (const c of others()) c.dispatchAction({ type: 'showTip', x: Number(c.convertToPixel({ xAxisIndex: 0 }, t)), y: c.getHeight() / 2 })
  }
  const out = () => { for (const c of others()) c.dispatchAction({ type: 'hideTip' }) }
  zr.on('mousemove', move); zr.on('globalout', out)
  return () => { peers.delete(chart); zr.off('mousemove', move); zr.off('globalout', out) }
}
export type { ECharts, EChartsCoreOption } from 'echarts/core'
