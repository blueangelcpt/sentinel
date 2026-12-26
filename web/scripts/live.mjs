/**
 * Checks the built console against a real server with a real agent.
 * Usage: node scripts/live.mjs <build dir> <empty work dir>
 */
import { spawn, execFileSync } from 'node:child_process'
import { existsSync, mkdirSync, readFileSync, writeFileSync, statSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { chromium } from 'playwright'

const [build, work] = process.argv.slice(2).map((p) => resolve(p))
mkdirSync(work, { recursive: true })
let failed = 0
const check = (n, ok, extra = '') => { if (!ok) failed++; console.log(`${ok ? 'ok  ' : 'FAIL'} ${n} ${extra}`) }
const until = async (f, ms = 15000) => { const end = Date.now() + ms; while (Date.now() < end) { try { if (await f()) return true } catch { /* not yet */ } await new Promise((r) => setTimeout(r, 200)) } return false }
const DASH = 'http://127.0.0.1:18420'
writeFileSync(join(work, 'server.json'), JSON.stringify({ dataDir: join(work, 'data'), dashboard: { listen: '127.0.0.1:18420' }, agents: { listen: '127.0.0.1:18421' } }))
const procs = new Set()
const start = (bin, args) => {
  const p = spawn(bin, args, { cwd: work, stdio: ['ignore', 'inherit', 'inherit'] }); procs.add(p); p.on('exit', () => procs.delete(p)); return p
}
const stop = (p) => new Promise((r) => { if (p.exitCode !== null) return r(); p.on('exit', r); p.kill('SIGTERM') })
const server = () => start(join(build, 'sentinel-server'), ['-config', join(work, 'server.json')])
let srv = server(), agent
const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {})
try {
  check('server starts', await until(async () => (await fetch(DASH + '/api/v1/session')).ok))
  check('data folder is private', (statSync(join(work, 'data')).mode & 0o77) === 0 && (statSync(join(work, 'data/sentinel.db')).mode & 0o77) === 0)
  const page = await (await browser.newContext({ viewport: { width: 1920, height: 1080 }, acceptDownloads: true })).newPage()
  const errors = []
  page.on('pageerror', (e) => errors.push(e.message))
  page.on('console', (m) => { if (m.type() === 'error' || /Vue warn/.test(m.text())) errors.push(m.text().slice(0, 200)) })
  const shot = (n) => page.screenshot({ path: join(work, n + '.png') })

  await page.goto(DASH); await page.getByLabel('Setup code').waitFor(); await shot('1-setup')
  await page.getByLabel('Setup code').fill(readFileSync(join(work, 'data/setup-code.txt'), 'utf8').trim())
  await page.getByLabel('User name').fill('tester')
  await page.getByLabel('Password', { exact: true }).fill('a long test password'); await page.getByLabel('Password again').fill('a long test password')
  await page.getByRole('button', { name: 'Create account' }).click()
  await page.getByRole('heading', { name: 'Add your first computer' }).waitFor()
  check('setup code file is removed', !existsSync(join(work, 'data/setup-code.txt')))
  await page.getByRole('button', { name: 'Linux' }).click()
  const [dl] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: 'Download' }).click()])
  await dl.saveAs(join(work, 'agent.zip')); await shot('2-add')
  execFileSync('unzip', ['-qo', join(work, 'agent.zip'), '-d', work])

  agent = start(join(work, 'sentinel-agent/sentinel-agent'), ['run', '-dir', join(work, 'agent'), '-config', join(work, 'sentinel-agent/sentinel-agent.json')])
  const t0 = Date.now()
  await page.getByRole('heading', { name: /is reporting/ }).waitFor({ timeout: 20000 })
  check('computer appears by itself', true, `after ${Date.now() - t0} ms`)
  await page.goto(DASH + '/'); await page.getByText('Live', { exact: true }).waitFor(); await page.waitForTimeout(6000); await shot('3-overview')
  check('address is not loopback', !(await page.evaluate(() => document.body.innerText)).includes('127.0.0.1'))
  const fleet = await page.evaluate(() => fetch('/api/v1/fleet').then((r) => r.json())), m = fleet.machines[0]
  const temp = m.sensors['cpu.temp'].value
  check('CPU temperature is real', temp > 10 && temp < 110, `${temp} °C`)
  check('no invented readings', Object.values(m.sensors).every((s) => s.availability === 'ok' || s.value === null))
  const disk = m.disks[0].id
  for (const [i, r] of ['machines', `machines/${m.id}`, `machines/${m.id}/processor`, `machines/${m.id}/graphics`, `machines/${m.id}/memory`, `machines/${m.id}/storage`, `machines/${m.id}/network`, `machines/${m.id}/sensors`, `machines/${m.id}/hardware`, `machines/${m.id}/history`, 'storage', 'storage/racks', 'storage/volumes', 'storage/pools', `disks/${m.id}/${disk}`, 'temperatures', 'performance', 'alerts', 'events', 'monitor', 'settings/computers', 'settings/disks', 'settings/thresholds', 'settings/collection', 'settings/notifications', 'settings/display'].entries()) {
    const n = errors.length
    await page.goto(`${DASH}/${r}`); await page.waitForTimeout(600)
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
    if (errors.length > n || wide > 0) check(`/${r.replace(m.id, ':id')}`, false, `${wide > 0 ? `+${wide}px ` : ''}${errors.slice(n).join(' | ')}`)
    if ([1, 2, 5, 7, 10, 15].includes(i)) await shot(`4-${r.replace(m.id, 'id').replace(/\W+/g, '-')}`)
  }
  check('every screen opens without errors', !errors.length, errors.slice(0, 2).join(' | '))

  // A tab from before an update asks for page files that are gone.
  await page.goto(DASH + '/'); await page.getByText('Live', { exact: true }).waitFor()
  let gone = 1
  await page.route('**/assets/EventsView-*.js', (r) => (gone-- > 0 ? r.fulfill({ status: 404, body: '' }) : r.continue()))
  await page.locator('nav').getByRole('link', { name: 'Events' }).click()
  check('a tab from before an update still opens pages', await until(() => page.evaluate(() => location.pathname === '/events' && !!document.querySelector('main')?.innerText.includes('Connectivity')), 8000))
  await page.unroute('**/assets/EventsView-*.js')

  await page.goto(DASH + '/'); await page.getByText('Live', { exact: true }).waitFor()
  await stop(srv)
  check('losing the server freezes the console', await until(() => page.getByText('Lost connection to the Sentinel server.').isVisible()))
  srv = server()
  check('console and agent reconnect by themselves', await until(async () => (await page.getByText('Live', { exact: true }).isVisible()) && (await page.evaluate(async () => { const f = await (await fetch('/api/v1/fleet')).json(); return f.machines[0].connectivity === 'online' && f.at - f.machines[0].lastSeenAt < 4000 })), 40000))
  errors.length = 0
  await page.getByRole('button', { name: 'Display options' }).click(); await page.getByRole('menuitem', { name: /Sign out/ }).click()
  await page.getByRole('button', { name: 'Sign in' }).waitFor(); await shot('5-signin')
  await page.getByLabel('User name').fill('tester'); await page.getByLabel('Password').fill('a long test password'); await page.getByRole('button', { name: 'Sign in' }).click()
  check('signing in again returns to the readings', await until(() => page.getByText('Live', { exact: true }).isVisible()))
  await page.goto(`${DASH}/machines/${m.id}/processor`); await page.getByRole('button', { name: /^5 min/ }).click(); await page.waitForTimeout(1500); await shot('6-charts')
  const stat = (p) => { const f = readFileSync(`/proc/${p.pid}/stat`, 'utf8').split(') ')[1].split(' '); return { cpu: (Number(f[11]) + Number(f[12])) / 100, mb: Math.round(Number(f[21]) * 4096 / 1e6) } }
  const a0 = stat(agent), s0 = stat(srv); await page.waitForTimeout(10000); const a1 = stat(agent), s1 = stat(srv)
  console.log(`agent ${((a1.cpu - a0.cpu) * 10).toFixed(1)} % of one core, ${a1.mb} MB; server ${((s1.cpu - s0.cpu) * 10).toFixed(1)} %, ${s1.mb} MB`)
} catch (e) { check('run', false, String(e).slice(0, 600)) } finally {
  await browser.close(); await Promise.all([...procs].map(stop))
}
console.log(failed ? `${failed} failed` : 'All live checks passed'); process.exit(failed ? 1 : 0)
