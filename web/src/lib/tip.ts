import type { Directive } from 'vue'

/** v-tip="'text'": one shared tooltip, on hover and keyboard focus, Esc to dismiss (WCAG 1.4.13). */
let box: HTMLElement | null = null
let owner: HTMLElement | null = null
let timer = 0
type Tipped = HTMLElement & { _tip?: string | null }

const hide = () => {
  clearTimeout(timer)
  if (owner?.getAttribute('aria-describedby') === 'tip') owner.removeAttribute('aria-describedby')
  owner = null
  if (box) box.hidden = true
}
const show = (el: Tipped) => {
  if (!el._tip) return
  if (!box) {
    box = Object.assign(document.createElement("div"), { id: "tip", className: "tip" })
    box.setAttribute('role', 'tooltip')
    document.body.append(box)
    box.addEventListener('pointerleave', hide)
    addEventListener('keydown', (e) => { if (e.key === 'Escape') hide() })
    addEventListener('scroll', hide, true)
  }
  const host = document.fullscreenElement ?? document.body
  if (box.parentElement !== host) host.append(box)
  owner = el
  box.textContent = el._tip
  box.hidden = false
  if (el.getAttribute('aria-label') !== el._tip) el.setAttribute('aria-describedby', 'tip')
  const r = el.getBoundingClientRect(), b = box.getBoundingClientRect()
  const top = r.bottom + 6 + b.height > innerHeight ? r.top - b.height - 6 : r.bottom + 6
  box.style.left = `${Math.max(8, Math.min(innerWidth - b.width - 8, r.left + r.width / 2 - b.width / 2))}px`
  box.style.top = `${top}px`
}
export const vTip: Directive<Tipped, string | null | undefined> = {
  mounted(el, { value }) {
    el._tip = value ?? null
    const enter = () => { clearTimeout(timer); timer = window.setTimeout(() => show(el), 250) }
    const focus = () => { if (el.matches(':focus-visible')) show(el) }
    el.addEventListener('pointerenter', enter); el.addEventListener('pointerleave', hide)
    el.addEventListener('focusin', focus); el.addEventListener('focusout', hide); el.addEventListener('click', hide)
  },
  updated(el, { value }) { el._tip = value ?? null; if (owner === el && box && value) box.textContent = value },
  beforeUnmount(el) { if (owner === el) hide(); clearTimeout(timer) },
}
