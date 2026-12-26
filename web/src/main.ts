import { createPinia } from 'pinia'
import { createApp } from 'vue'
import '@fontsource/inter/latin-400.css'
import '@fontsource/inter/latin-500.css'
import '@fontsource/inter/latin-600.css'
import '@fontsource/ibm-plex-mono/latin-400.css'
import '@fontsource/ibm-plex-mono/latin-500.css'
import '@fontsource/ibm-plex-mono/latin-600.css'
import './styles/tokens.scss'
import './styles/base.scss'
import App from './App.vue'
import { router } from './router'
import { useFleet } from './stores/fleet'
import { createProvider } from './telemetry'

const app = createApp(App).use(createPinia()).use(router)
app.mount('#app')
void createProvider().then((p) => useFleet().start(p))
