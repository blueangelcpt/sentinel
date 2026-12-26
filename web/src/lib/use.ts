import { onBeforeUnmount, onMounted, readonly, ref, type Ref } from 'vue'

/** Shared clocks, so a hundred "last seen" labels cost one timer. */
const clocks = new Map<number, { now: Ref<number>; users: number; id: number }>()
export function useNow(every = 1000) {
  let c = clocks.get(every)
  if (!c) { c = { now: ref(Date.now()), users: 0, id: 0 }; clocks.set(every, c) }
  const entry = c
  onMounted(() => { entry.now.value = Date.now(); if (entry.users++ === 0) entry.id = window.setInterval(() => (entry.now.value = Date.now()), every) })
  onBeforeUnmount(() => { if (--entry.users === 0) clearInterval(entry.id) })
  return readonly(entry.now)
}

export function useWidth(el: Ref<HTMLElement | null>) {
  const width = ref(0), height = ref(0)
  let ro: ResizeObserver | null = null
  onMounted(() => {
    ro = new ResizeObserver(([e]) => { if (e) { width.value = e.contentRect.width; height.value = e.contentRect.height } })
    if (el.value) { ro.observe(el.value); width.value = el.value.clientWidth; height.value = el.value.clientHeight }
  })
  onBeforeUnmount(() => ro?.disconnect())
  return { width, height }
}
export const rem = () => parseFloat(getComputedStyle(document.documentElement).fontSize) / 16

export function useMedia(query: string) {
  const mq = matchMedia(query), on = ref(mq.matches)
  const f = () => (on.value = mq.matches)
  onMounted(() => mq.addEventListener('change', f))
  onBeforeUnmount(() => mq.removeEventListener('change', f))
  return on
}

export const toast = ref<{ text: string; id: number } | null>(null)
export const say = (text: string) => {
  const id = Date.now(); toast.value = { text, id }
  setTimeout(() => { if (toast.value?.id === id) toast.value = null }, 3500)
}
export async function copy(value: string, what: string) {
  try { await navigator.clipboard.writeText(value); say(`${what} copied`) }
  catch { say(`Copying was blocked by the browser. ${what}: ${value}`) }
}
