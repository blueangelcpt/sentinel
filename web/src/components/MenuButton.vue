<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, type Component } from 'vue'
import { Check } from '@lucide/vue'
defineOptions({ inheritAttrs: false })
export interface MenuItem { label: string; icon?: Component; run: () => void; checked?: boolean; danger?: boolean; hint?: string; keep?: boolean; divider?: boolean }
const props = defineProps<{ items: MenuItem[]; label: string }>()
const open = ref(false), btn = ref<HTMLButtonElement | null>(null), menu = ref<HTMLElement | null>(null)
const style = ref<Record<string, string>>({})
const host = ref<Element>(document.body)
const items = () => [...(menu.value?.querySelectorAll<HTMLElement>('[role^=menuitem]') ?? [])]
async function show(focusLast = false) {
  host.value = document.fullscreenElement ?? document.body
  open.value = true; await nextTick()
  const r = btn.value!.getBoundingClientRect(), b = menu.value!.getBoundingClientRect()
  const below = r.bottom + 4 + b.height < innerHeight
  style.value = { left: `${Math.max(8, Math.min(innerWidth - b.width - 8, r.right - b.width))}px`, top: `${below ? r.bottom + 4 : Math.max(8, r.top - 4 - b.height)}px` }
  items().at(focusLast ? -1 : 0)?.focus()
  addEventListener('pointerdown', outside, true); addEventListener('scroll', outside, true)
}
function hide(refocus = true) { if (!open.value) return; open.value = false; removeEventListener('pointerdown', outside, true); removeEventListener('scroll', outside, true); if (refocus) btn.value?.focus() }
function outside(e: Event) { if (!menu.value?.contains(e.target as Node) && !btn.value?.contains(e.target as Node)) hide(false) }
function key(e: KeyboardEvent) {
  const list = items(), i = list.indexOf(document.activeElement as HTMLElement)
  const go = (n: number) => { e.preventDefault(); list[(n + list.length) % list.length]?.focus() }
  if (e.key === 'ArrowDown') go(i + 1); else if (e.key === 'ArrowUp') go(i - 1); else if (e.key === 'Home') go(0); else if (e.key === 'End') go(-1)
  else if (e.key === 'Escape') { e.stopPropagation(); hide() } else if (e.key === 'Tab') hide(false)
  else if (e.key.length === 1) { const n = props.items.findIndex((x) => x.label.toLowerCase().startsWith(e.key.toLowerCase())); if (n >= 0) go(n) }
}
const pick = (it: MenuItem) => { if (!it.keep) hide(); it.run() }
onBeforeUnmount(() => hide(false))
</script>
<template>
  <button ref="btn" type="button" v-bind="$attrs" class="btn quiet" aria-haspopup="menu" :aria-expanded="open" :aria-label="label" @click="open ? hide() : show()" @keydown.down.prevent="show()" @keydown.up.prevent="show(true)"><slot>{{ label }}</slot></button>
  <Teleport :to="host">
    <div v-if="open" ref="menu" class="menu" role="menu" :aria-label="label" :style="style" @keydown="key">
      <template v-for="it in props.items" :key="it.label">
        <hr v-if="it.divider" />
        <button type="button" tabindex="-1" :role="it.checked === undefined ? 'menuitem' : 'menuitemcheckbox'" :aria-checked="it.checked" :class="{ danger: it.danger }" @click="pick(it)">
          <Check v-if="it.checked" class="ic" /><component :is="it.icon" v-else-if="it.icon" class="ic" /><span v-else class="ic" />
          <span>{{ it.label }}</span><span v-if="it.hint" class="muted hint">{{ it.hint }}</span>
        </button>
      </template>
    </div>
  </Teleport>
</template>
<style scoped lang="scss">
.menu { position: fixed; z-index: 90; min-width: 180px; max-height: calc(100vh - 16px); overflow: auto; padding: 4px; border: 1px solid #3a485a; border-radius: var(--r-l); background: var(--surface-3);
  button { display: flex; align-items: center; gap: 8px; width: 100%; min-height: 28px; padding: 4px 8px; border-radius: var(--r-s); &:hover, &:focus-visible { background: #2b3949; } }
  .ic { width: 14px; height: 14px; color: var(--text-2); flex: none; } .danger { color: var(--crit); .ic { color: inherit; } } .hint { margin-left: auto; padding-left: 16px; font-size: var(--fs-s); }
  hr { border: 0; border-top: 1px solid #3a485a; margin: 4px 0; } }
</style>
