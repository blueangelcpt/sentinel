import { createMemoryHistory, createRouter, createWebHashHistory, createWebHistory, type RouteRecordRaw } from 'vue-router'
import OverviewView from '@/views/OverviewView.vue'

declare module 'vue-router' { interface RouteMeta { title: string; nav?: string; bare?: boolean } }

/** Every machine, disk and sensor has its own address. */
const routes: RouteRecordRaw[] = [
  { path: '/', name: 'overview', component: OverviewView, meta: { title: 'Overview', nav: 'overview' } },
  { path: '/machines', name: 'machines', component: () => import('@/views/MachinesView.vue'), meta: { title: 'Machines', nav: 'machines' } },
  { path: '/machines/:machine/:tab?', name: 'machine', component: () => import('@/views/MachineView.vue'), meta: { title: 'Machine', nav: 'machines' } },
  { path: '/storage/:view(disks|racks|volumes|pools)?', name: 'storage', component: () => import('@/views/StorageView.vue'), meta: { title: 'Storage', nav: 'storage' } },
  { path: '/disks/:machine/:disk', name: 'disk', component: () => import('@/views/DiskView.vue'), meta: { title: 'Disk', nav: 'storage' } },
  { path: '/temperatures', name: 'temperatures', component: () => import('@/views/ThermalView.vue'), meta: { title: 'Temperatures', nav: 'temperatures' } },
  { path: '/performance', name: 'performance', component: () => import('@/views/PerformanceView.vue'), meta: { title: 'Performance', nav: 'performance' } },
  { path: '/alerts', name: 'alerts', component: () => import('@/views/AlertsView.vue'), meta: { title: 'Alerts', nav: 'alerts' } },
  { path: '/events', name: 'events', component: () => import('@/views/EventsView.vue'), meta: { title: 'Events', nav: 'events' } },
  { path: '/settings/:section?', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { title: 'Settings', nav: 'settings' } },
  { path: '/monitor', name: 'monitor', component: () => import('@/views/MonitorView.vue'), meta: { title: 'Monitor', bare: true } },
  { path: '/welcome', name: 'welcome', component: () => import('@/views/WelcomeView.vue'), meta: { title: 'Set up Sentinel', bare: true } },
  { path: '/:rest(.*)*', redirect: '/' },
]
export const router = createRouter({
  history: import.meta.env.VITE_ROUTER === 'memory' ? createMemoryHistory() : import.meta.env.VITE_ROUTER === 'hash' ? createWebHashHistory() : createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
})

/**
 * Pages are fetched when first opened. After a server update, a tab that was
 * already open asks for files that are gone, so the page is loaded afresh. At
 * most once in ten seconds, so a file that is really missing cannot cause a loop.
 */
let outdated = false
addEventListener('vite:preloadError', () => (outdated = true))
router.onError((_error, to) => {
  if (!outdated) return
  outdated = false
  const last = Number(sessionStorage.getItem('sentinel.refreshed'))
  if (Date.now() - last < 10_000) return
  sessionStorage.setItem('sentinel.refreshed', String(Date.now()))
  location.assign(router.resolve(to.fullPath).href)
})
