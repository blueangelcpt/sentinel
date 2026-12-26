/// <reference types="vite/client" />
declare const __FIXTURES__: boolean
interface ImportMetaEnv {
  readonly VITE_SENTINEL_PROVIDER?: 'http' | 'fixture'
  readonly VITE_ROUTER?: 'history' | 'hash' | 'memory'
}
