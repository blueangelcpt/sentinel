import { fileURLToPath } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv, type Plugin } from 'vite'

/**
 * Styles are authored in px for legibility and shipped in rem, so the whole
 * console scales from one place (html font-size, see styles/base.scss) on 4K
 * panels. 1px and 2px hairlines are left alone.
 */
const pxToRem = {
  postcssPlugin: 'px-to-rem',
  Declaration(d: { value: string }) {
    if (!d.value.includes('px')) return
    d.value = d.value.replace(/(-?\d*\.?\d+)px/g, (all, n: string) =>
      Math.abs(Number(n)) <= 2 ? all : `${Number(n) / 16}rem`)
  },
}

/** Demo fixtures must never reach a production bundle by accident. */
const guardFixtures = (provider: string): Plugin => ({
  name: 'guard-fixtures',
  generateBundle(_o, bundle) {
    if (provider !== 'http') return
    for (const [name, chunk] of Object.entries(bundle)) {
      if (chunk.type === 'chunk' && chunk.moduleIds.some((m) => m.includes('/src/fixtures/'))) {
        this.error(`Fixture code found in production chunk ${name}`)
      }
    }
  },
})

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  const provider = env.VITE_SENTINEL_PROVIDER ?? 'http'
  return {
    base: env.VITE_BASE ?? '/',
    plugins: [vue(), guardFixtures(provider)],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    css: { postcss: { plugins: [pxToRem] } },
    define: { __FIXTURES__: JSON.stringify(provider === 'fixture') },
    server: { proxy: { '/api': { target: env.VITE_SENTINEL_API ?? 'http://127.0.0.1:8420', ws: true } } },
    build: { outDir: mode === 'demo' ? 'dist-demo' : 'dist', chunkSizeWarningLimit: 700, target: 'es2022' },
  }
})
