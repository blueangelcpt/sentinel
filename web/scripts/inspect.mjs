/**
 * Renders the demo at the target sizes, runs axe, and exercises the main
 * interactions. Start `npm run dev -- --port 5199` first, then `npm run inspect`.
 * `npm run inspect -- layout:1920` (any width), `axe`, or `behaviour` runs one part, so
 * parts can run side by side.
 * Set CHROME to use an installed browser instead of Playwright's own.
 */
import { mkdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { chromium } from 'playwright'

const arg = process.argv[2] ?? ''
const part = /^(layout:\d+|axe|behaviour)$/.test(arg) ? arg : ''
const only = part ? '' : arg
const runs = (name) => !part || part === name
const base = process.env.BASE ?? 'http://127.0.0.1:5199'
const axe = readFileSync(createRequire(import.meta.url).resolve('axe-core/axe.min.js'), 'utf8')
mkdirSync('inspection', { recursive: true })
const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {})
let failed = 0
const check = (name, ok, extra = '') => { if (!ok) failed++; console.log(`${ok ? 'ok  ' : 'FAIL'} ${name} ${extra}`) }
const open = async (path, w = 1920, h = 1080, reducedMotion = 'no-preference') => {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, reducedMotion, permissions: ['clipboard-read', 'clipboard-write'] })
  const page = await ctx.newPage()
  page.errors = []
  page.on('pageerror', (e) => page.errors.push(e.message))
  page.on('console', (m) => { if (m.type() === 'error' || /Vue warn/.test(m.text())) page.errors.push(m.text().slice(0, 200)) })
  await page.goto(base + path); await page.waitForTimeout(1800)
  return page
}
const overflow = (p) => p.evaluate(() => document.documentElement.scrollWidth - innerWidth)
const button = (p, name) => p.getByRole('button', { name, exact: false }).first()

// 1. Layout at every size
const ROUTES = ['/', '/machines', '/machines/nastergal', '/machines/spaceship/processor', '/machines/aquaron/graphics', '/machines/macbook-pro-m4/memory', '/machines/nastergal/storage', '/machines/spaceship/network', '/machines/aquaron/sensors', '/machines/aquaron/hardware', '/machines/spaceship/history', '/machines/nastergal/events',
  '/storage', '/storage/racks', '/storage/volumes', '/storage/pools', '/disks/nastergal/bay10', '/temperatures', '/performance', '/alerts', '/events',
  ...['computers', 'add', 'disks', 'thresholds', 'collection', 'notifications', 'display', 'demo'].map((s) => `/settings/${s}`), '/monitor', '/welcome']
for (const [w, h] of only ? [[820, 1180], [390, 844], [320, 640]] : [[1920, 1080], [2560, 1440], [3840, 2160], [1366, 768], [820, 1180], [390, 844], [320, 640]]) {
  if (!runs(`layout:${w}`)) continue
  const p = await open('/', w, h); const bad = []
  for (const r of ROUTES) {
    await p.goto(base + r); await p.waitForTimeout(500)
    const o = await overflow(p); if (o > 0) bad.push(`${r} +${o}px ${await p.evaluate(() => [...document.querySelectorAll('main *')].filter((e) => e.getBoundingClientRect().right > innerWidth + 1 && !e.closest('.scroll,.tm,.sc,.tabs,.seg,.st')).slice(0, 2).map((e) => e.className?.baseVal ?? e.className).join('/'))}`)
    if ([1920, 1366, 390].includes(w)) await p.screenshot({ path: `inspection/${w}${r.replace(/\W+/g, '-').replace(/-$/, '') || '-overview'}.png` })
  }
  check(`no page overflow at ${w}x${h}, ${ROUTES.length} routes`, !bad.length, bad.join(', '))
  check(`no runtime errors at ${w}`, !p.errors.filter((e) => !/requestFullscreen/.test(e)).length, [...new Set(p.errors)].slice(0, 3).join(' | '))
  await p.context().close()
}

// 2. Accessibility, WCAG 2.2 A and AA
for (const [w, routes] of [[1440, ROUTES], [390, ['/', '/storage', '/alerts']]]) {
  if (!runs('axe')) continue
  const p = await open('/', w, 900); const found = new Map()
  for (const r of routes) {
    await p.goto(base + r); await p.waitForTimeout(500); await p.evaluate(axe)
    const res = await p.evaluate(() => window.axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'] }))
    for (const v of res.violations) { const e = found.get(v.id) ?? { n: 0, at: r, ex: v.nodes[0].html.slice(0, 160), why: v.nodes[0].any[0]?.message ?? v.help }; e.n += v.nodes.length; e.all = [...new Set([...(e.all ?? []), ...v.nodes.map((n) => `${n.target.join(' ')} ${n.any[0]?.data?.contrastRatio ?? ''}`.slice(-110))])].slice(0, 6); found.set(v.id, e) }
  }
  check(`axe finds nothing at ${w}`, !found.size, JSON.stringify([...found], null, 1))
  await p.context().close()
}

// 3. Behaviour
if (!only && runs('behaviour')) {
  const p = await open('/')
  // Live updates must not move anything
  const boxes = () => p.evaluate(() => [...document.querySelectorAll('.mc .tv, .mc .ub, .mc .bay, .mc .dt')].map((e) => { const r = e.getBoundingClientRect(); return `${r.x.toFixed(1)},${r.y.toFixed(1)},${r.width.toFixed(1)}` }).join())
  const text = () => p.evaluate(() => document.querySelector('.grid').innerText)
  const a = await boxes(), t = await text(); await p.waitForTimeout(6500)
  check('values change during live updates', t !== (await text())); check('nothing moves during live updates', a === (await boxes()))
  check('seven machines fit 1920x1080 without scrolling', await p.evaluate(() => document.documentElement.scrollHeight <= innerHeight))

  await p.keyboard.press('/'); await p.keyboard.type('ZCT3F8HB'); await p.waitForTimeout(100); await p.keyboard.press('Enter'); await p.waitForTimeout(800)
  check('serial number search opens the disk', p.url().endsWith('/disks/nastergal/bay07'))

  await p.goto(`${base}/machines`); await p.waitForTimeout(800)
  await button(p, 'CPU temp').click(); await p.waitForTimeout(200)
  check('sorting puts the hottest CPU first', (await p.locator('tbody tr').first().innerText()).includes('Spaceship'))
  const th = p.locator('th').filter({ hasText: 'CPU temp' }); const w0 = (await th.boundingBox()).width
  await th.getByRole('separator').focus(); for (let i = 0; i < 5; i++) await p.keyboard.press('ArrowRight')
  check('columns resize from the keyboard', (await th.boundingBox()).width > w0 + 20)
  await button(p, 'CPU temp').focus(); await p.keyboard.press('Alt+ArrowLeft'); await p.waitForTimeout(100)
  const heads = await p.locator('thead th').allInnerTexts(); check('columns reorder from the keyboard', heads.findIndex((x) => /CPU temp/.test(x)) < heads.findIndex((x) => /^\s*CPU\s*$/.test(x)))
  await button(p, 'Columns').click(); await p.getByRole('menuitemcheckbox', { name: 'Board' }).click(); await p.keyboard.press('Escape')
  check('columns hide', !(await p.locator('thead').innerText()).includes('Board'))
  await p.reload(); await p.waitForTimeout(1200); check('table layout survives a reload', !(await p.locator('thead').innerText()).includes('Board'))

  await p.goto(`${base}/alerts`); await p.waitForTimeout(800); const n0 = await p.getByRole('button', { name: 'Acknowledge', exact: true }).count()
  await p.getByRole('button', { name: 'Acknowledge', exact: true }).first().click(); await p.waitForTimeout(200)
  check('acknowledging removes an alert from Active', (await p.getByRole('button', { name: 'Acknowledge', exact: true }).count()) === n0 - 1)
  await p.getByRole('button', { name: /^More actions/ }).first().click(); await p.getByRole('menuitem', { name: 'Mute for 1 hour' }).click(); await p.waitForTimeout(200)
  check('muting removes an alert from Active', (await p.getByRole('button', { name: 'Acknowledge', exact: true }).count()) === n0 - 2)

  await p.goto(`${base}/settings/thresholds`); await p.waitForTimeout(800)
  await p.locator('li', { hasText: 'Mechanical disks' }).locator('input').first().fill('38'); await p.keyboard.press('Tab'); await p.waitForTimeout(2600)
  await p.getByRole('link', { name: /^Alerts/ }).click(); await p.waitForTimeout(500)
  check('lowering a limit raises matching alerts', (await p.getByText('Disk temperature').count()) > 2)

  await p.goto(`${base}/storage/racks`); await p.waitForTimeout(800); await button(p, 'Arrange bays').click()
  await p.getByRole('button', { name: /^Bay 01/ }).first().click(); await p.getByRole('button', { name: /^Bay 12/ }).click(); await p.waitForTimeout(400)
  check('bays swap from two selections', /disk1/.test(await p.getByRole('button', { name: /^Bay 12/ }).first().innerText()))

  await p.goto(`${base}/performance?s=nastergal/disk.bay07.temp&range=6h`); await p.waitForTimeout(1200)
  const [dl] = await Promise.all([p.waitForEvent('download'), button(p, 'Export CSV').click()]); const csv = readFileSync(await dl.path(), 'utf8')
  check('CSV leaves gaps empty', /Z,,,\r?\n/.test(csv), dl.suggestedFilename())
  const [png] = await Promise.all([p.waitForEvent('download'), button(p, 'Export PNG').click()]); check('PNG exports', png.suggestedFilename().endsWith('.png'))
  const plot = await p.locator('.cv').first().boundingBox(); await p.mouse.move(plot.x + 300, plot.y + 80); await p.mouse.down(); await p.mouse.move(plot.x + 700, plot.y + 80, { steps: 5 }); await p.mouse.up(); await p.waitForTimeout(500)
  check('dragging zooms', await button(p, 'Custom').getAttribute('aria-pressed') === 'true')

  await p.goto(`${base}/machines/spaceship/history`); await p.waitForTimeout(1800); const lane = await p.locator('.cv').first().boundingBox(); await p.mouse.move(lane.x + 600, lane.y + 80); await p.waitForTimeout(500)
  const times = await p.evaluate(() => [...document.querySelectorAll('.cv')].map((c) => /\d\d:\d\d:\d\d/.exec([...c.children].at(-1).innerText)?.[0]))
  check('crosshairs share one time', times.length === 4 && new Set(times).size === 1 && !!times[0], times.join())
  await p.goto(`${base}/settings/demo`); await p.waitForTimeout(800); await button(p, 'Disconnect the server').click(); await p.getByRole('link', { name: 'Overview' }).first().click(); await p.waitForTimeout(500)
  const f = await text(); await p.waitForTimeout(4500); check('readings freeze when the server is lost', f === (await text()) && await p.getByRole('alert').isVisible())
  check('unexpected errors', !p.errors.length, p.errors.slice(0, 3).join(' | '))
  await p.context().close()
}
if (!only && runs('behaviour')) {
  const p = await open('/settings/demo'); await button(p, 'Empty, first run').click(); await p.waitForTimeout(500)
  await button(p, 'Linux').click(); await p.waitForTimeout(6000); await button(p, 'Approve').click(); await p.waitForTimeout(800)
  check('first run ends on a live machine', await p.getByRole('heading', { name: 'Homelab is reporting' }).isVisible()); await p.screenshot({ path: 'inspection/first-run-done.png' })
  await p.goto(`${base}/monitor`); await p.waitForTimeout(6000); await p.screenshot({ path: 'inspection/monitor.png' })
  check('monitor fits one screen', await p.evaluate(() => document.documentElement.scrollHeight <= innerHeight)); await p.keyboard.press('Escape'); await p.waitForTimeout(400); check('Escape leaves the monitor', !p.url().includes('monitor'))
}
await browser.close()
console.log(failed ? `${failed} failed` : 'All checks passed'); process.exit(failed ? 1 : 0)
