<script setup lang="ts">
import { computed, ref } from 'vue'
import { useFleet } from '@/stores/fleet'
import BrandMark from './BrandMark.vue'
const fleet = useFleet(), setup = computed(() => !!fleet.session?.setup)
const code = ref(''), user = ref(''), password = ref(''), again = ref(''), err = ref(''), busy = ref(false)
async function submit() {
  err.value = ''
  if (setup.value && password.value !== again.value) { err.value = 'The two passwords are not the same.'; return }
  busy.value = true
  try {
    const auth = fleet.provider().auth!
    if (setup.value) await auth.setup(code.value, user.value, password.value)
    else await auth.login(user.value, password.value)
    await fleet.reload()
  } catch (e) { err.value = `${e instanceof Error ? e.message : String(e)}.` }
  finally { busy.value = false; password.value = again.value = '' }
}
</script>
<template>
  <main class="si"><form class="panel" @submit.prevent="submit">
    <header><BrandMark :size="26" /><div><h1>{{ setup ? 'Create the administrator' : 'Sign in to Sentinel' }}</h1><p v-if="setup" class="sub">This account manages the server. The setup code is printed when the server starts, and saved as setup-code.txt in its data folder.</p></div></header>
    <label v-if="setup">Setup code<input v-model="code" class="field mono" required autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX" /></label>
    <label>User name<input v-model="user" class="field" required maxlength="40" autocomplete="username" autocapitalize="none" spellcheck="false" /></label>
    <label>Password<input v-model="password" class="field" type="password" required :minlength="setup ? 10 : undefined" maxlength="200" :autocomplete="setup ? 'new-password' : 'current-password'" /></label>
    <label v-if="setup">Password again<input v-model="again" class="field" type="password" required maxlength="200" autocomplete="new-password" /></label>
    <p v-if="err" class="critical" role="alert">{{ err }}</p>
    <button type="submit" class="btn primary" :disabled="busy">{{ busy ? 'One moment' : setup ? 'Create account' : 'Sign in' }}</button>
  </form></main>
</template>
<style scoped lang="scss">.si { min-height: 100dvh; display: grid; place-items: center; padding: 16px; } form { display: grid; gap: 14px; width: min(400px, 100%); padding: 20px; } header { display: flex; gap: 12px; align-items: flex-start; padding: 0; border: 0; height: auto; h1 { font-size: 18px; line-height: 1.4; } p { margin-top: 4px; } } label { display: grid; gap: 4px; color: var(--text-2); .field { width: 100%; } } .btn { justify-self: start; }</style>
