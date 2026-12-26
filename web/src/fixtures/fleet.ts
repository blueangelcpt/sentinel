/**
 * Fictional demonstration fleet. Host names and hardware follow the design
 * brief; serials, addresses and readings are invented.
 */
import type { Machine, Os, Role } from '@/telemetry/schema'
import { attr, Builder, cores, defaultAttributes, gap, GB, GiB, ram, TB, type FixtureMachine } from './builder'
import { DAY, filling, H, load, M, noise, ramp, seedOf, temp, withGaps, type Signal } from './signal'

const MBs = 1e6
const rate = (id: string, base: number, swing: number) => {
  const l = load(id, base, swing, { jitter: 0.6, max: 1e9 })
  return (t: number) => l.fast(t) * MBs
}
const idleDisk = (id: string, mb = 0.4) => rate(id, mb, mb)
const rpm = (id: string, base: number, slow: (t: number) => number, k: number): Signal =>
  (t) => Math.round((base + k * slow(t) + 14 * noise(seedOf(id), t, 40_000)) / 5) * 5
const mem = (id: string, total: number, base: number, swing: number) => {
  const l = load(id, base, swing, { jitter: 0.03, max: 97 })
  return (t: number) => (l.fast(t) / 100) * total * GiB
}
const memory = (b: Builder, used: (t: number) => number, cached: number, swap: number) => b
  .add('mem.used', 'Memory used', 'memory', 'memory', 'os', used)
  .add('mem.pct', 'Memory load', 'memory', 'percent', 'os', (t) => (used(t) / b.machine.memory.totalBytes) * 100)
  .add('mem.cached', 'Memory cached', 'memory', 'memory', 'os', (t) => Math.min(cached * GiB, (b.machine.memory.totalBytes - used(t)) * 0.9))
  .add('mem.swap', b.machine.os === 'windows' ? 'Page file used' : 'Swap used', 'memory', 'memory', 'os', swap * GiB)
const net = (b: Builder, down: Signal, up: Signal) => b
  .add('net.down', 'Download', 'network', 'netrate', 'os', down)
  .add('net.up', 'Upload', 'network', 'netrate', 'os', up)

function blue(t0: number): FixtureMachine {
  const cpu = load('blue.cpu', 16, 11, { diurnal: 9, spikes: 38 })
  const gpu = load('blue.gpu', 9, 8, { diurnal: 7, spikes: 22 })
  const b = new Builder({
    id: 'blue', name: 'BLUE', role: 'workstation', group: 'Workstations', os: 'windows', osVersion: 'Windows 11 Pro 24H2',
    ip: '192.168.1.20', board: 'MSI MAG B550 Tomahawk', agentVersion: '0.9.4', connectivity: 'online',
    bootedAt: t0 - 4.3 * DAY, lastSeenAt: t0, battery: null, bays: null,
    cpu: { model: 'AMD Ryzen 7 5800X', short: 'Ryzen 7 5800X', sockets: 1, threads: 16, baseGhz: 3.8, boostGhz: 4.7, tdpWatts: 105, throttling: 'none', cores: cores(8) },
    memory: ram(32, 'DDR4', 2, 'CMK32GX4M2D3600C18', 3600, 4, 5),
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'LibreHardwareMonitor', temp('blue.ct', 38, cpu.slow, 0.62, 1.6), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'os', (t) => (3.9 + cpu.fast(t) / 140) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'LibreHardwareMonitor', (t) => 24 + cpu.fast(t) * 0.95)
  b.cores('LibreHardwareMonitor', (i) => load(`blue.c${i}`, 15 - i, 14, { spikes: 45 }).fast, (i) => temp(`blue.c${i}t`, 36 + (i % 3), cpu.slow, 0.6, 2))
  b.gpu({ model: 'NVIDIA GeForce RTX 3070', short: 'RTX 3070', kind: 'discrete', vramBytes: 8 * GiB, driver: '566.36' }, 'NVML', {
    util: gpu.fast, temp: temp('blue.gt', 37, gpu.slow, 0.5), hotspot: temp('blue.gh', 46, gpu.slow, 0.55),
    memtemp: gap('unsupported', 'NVIDIA does not expose GDDR6 temperature on this card'),
    vram: (t) => (1.6 + gpu.slow(t) / 30) * GiB, clock: (t) => (0.6 + gpu.fast(t) / 90) * 1e9, memclock: 1.75e9,
    power: (t) => 24 + gpu.fast(t) * 1.7, fan: 0, compute: 0, enc: 0, dec: (t) => Math.max(0, Math.round(6 * noise(4, t, 5 * M))),
  })
  memory(b, mem('blue.m', 32, 44, 9), 9.4, 1.2)
  const sys = filling(612 * GB, 0.9 * GB, t0), data = filling(1.21 * TB, 1.4 * GB, t0)
  b.disk({ id: 'nvme0', bay: 1, label: 'System', device: 'PhysicalDrive0', kind: 'nvme', vendor: 'Samsung', model: '970 EVO Plus 1TB', serial: 'S4EWNX0R418823K', firmware: '2B2QEXM7', capacityBytes: 1 * TB, hours: 14210 },
    { temp: temp('blue.d0', 43, cpu.slow, 0.12), read: rate('blue.r0', 6, 9), write: rate('blue.w0', 4, 6), used: sys })
  b.disk({ id: 'ssd0', bay: 2, label: 'Games', device: 'PhysicalDrive1', kind: 'ssd', vendor: 'Crucial', model: 'MX500 CT2000MX500SSD1', serial: '2214E61B7F09', firmware: 'M3CR045', capacityBytes: 2 * TB, hours: 9860 },
    { temp: temp('blue.d1', 34, cpu.slow, 0.05), read: idleDisk('blue.r1'), write: idleDisk('blue.w1', 0.2), used: data })
  b.volume({ id: 'c', label: 'Windows (C:)', mount: 'C:\\', fs: 'NTFS', kind: 'filesystem', totalBytes: 0.999 * TB, diskIds: ['nvme0'] }, sys)
  b.volume({ id: 'd', label: 'Games (D:)', mount: 'D:\\', fs: 'NTFS', kind: 'filesystem', totalBytes: 2 * TB, diskIds: ['ssd0'] }, data)
  net(b, rate('blue.nd', 1.9, 2.4), rate('blue.nu', 0.3, 0.3))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'LibreHardwareMonitor', temp('blue.b', 34, cpu.slow, 0.1), 'board')
    .add('board.vrm', 'VRM', 'board', 'temperature', 'LibreHardwareMonitor', temp('blue.v', 41, cpu.slow, 0.2), 'vrm')
    .add('fan.cpu', 'CPU fan', 'cooling', 'rpm', 'LibreHardwareMonitor', rpm('blue.f', 720, cpu.slow, 11), 'cpu-fan')
    .add('fan.case1', 'Case fan front', 'cooling', 'rpm', 'LibreHardwareMonitor', rpm('blue.f1', 640, cpu.slow, 4))
    .add('fan.case2', 'Case fan rear', 'cooling', 'rpm', 'LibreHardwareMonitor', rpm('blue.f2', 700, cpu.slow, 4))
  b.machine.capabilities = [
    { name: 'CPU, board and fan sensors', state: 'ok', detail: 'LibreHardwareMonitor library, running as service' },
    { name: 'GPU telemetry', state: 'ok', detail: 'NVML 566.36' }, { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.4' },
  ]
  return b.done()
}

function aquaron(t0: number): FixtureMachine {
  const cpu = load('aq.cpu', 31, 14, { spikes: 30 })
  const gpu = load('aq.gpu', 82, 11, { jitter: 0.2 })
  const b = new Builder({
    id: 'aquaron', name: 'Aquaron', role: 'ai', group: 'Workstations', os: 'linux', osVersion: 'Ubuntu 24.04.1 LTS',
    ip: '192.168.1.31', board: 'ASUS PRIME Z270-A', agentVersion: '0.9.4', connectivity: 'online',
    bootedAt: t0 - 12.7 * DAY, lastSeenAt: t0, battery: null, bays: { count: 4, columns: 1 },
    cpu: { model: 'Intel Core i5-7500', short: 'Core i5-7500', sockets: 1, threads: 4, baseGhz: 3.4, boostGhz: 3.8, tdpWatts: 65, throttling: 'none', cores: cores(4) },
    memory: ram(32, 'DDR4', 2, 'F4-2666C19-16GVK', 2666),
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'coretemp', temp('aq.ct', 34, cpu.slow, 0.55), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'cpufreq', (t) => (3.4 + cpu.fast(t) / 280) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'RAPL', (t) => 11 + cpu.fast(t) * 0.52)
  b.cores('coretemp', (i) => load(`aq.c${i}`, 30 + (i === 0 ? 14 : -3), 16, { spikes: 34 }).fast, (i) => temp(`aq.c${i}t`, 33 + i, cpu.slow, 0.52, 1.5))
  b.gpu({ model: 'Intel Arc Pro B60', short: 'Arc Pro B60', kind: 'discrete', vramBytes: 24 * GiB, driver: 'xe 6.14' }, 'xe hwmon', {
    util: gpu.fast, temp: temp('aq.gt', 40, gpu.slow, 0.39), hotspot: gap('unsupported', 'The xe driver does not report hotspot temperature'),
    memtemp: temp('aq.gm', 50, gpu.slow, 0.34), vram: (t) => (19.2 + 0.6 * noise(77, t, 20 * M)) * GiB,
    clock: (t) => (1.9 + gpu.fast(t) / 200) * 1e9, memclock: 2.375e9, power: (t) => 38 + gpu.fast(t) * 1.45,
    fan: gap('missing-dependency', 'Needs kernel 6.16 or later for xe fan readings'), compute: gpu.fast, enc: 0, dec: 0,
  })
  b.gpu({ model: 'Intel HD Graphics 630', short: 'HD 630', kind: 'integrated', vramBytes: null, driver: 'i915 6.14' }, 'i915', {
    util: 0, temp: gap('unsupported', 'Integrated graphics share the CPU package sensor'), clock: 0.35e9, enc: 0, dec: 0, compute: 0,
  })
  memory(b, mem('aq.m', 32, 71, 6), 6.8, 2.1)
  const sys = filling(388 * GB, 1.1 * GB, t0), models = filling(1.44 * TB, 7 * GB, t0), sets = filling(2.52 * TB, 3 * GB, t0)
  b.disk({ id: 'nvme0', bay: null, label: 'System', device: 'nvme0n1', kind: 'nvme', vendor: 'WD', model: 'Black SN770 1TB', serial: '22459H806213', firmware: '731100WD', capacityBytes: 1 * TB, hours: 11420 },
    { temp: temp('aq.d0', 47, gpu.slow, 0.06), read: rate('aq.r0', 12, 14), write: rate('aq.w0', 5, 6), used: sys })
  b.disk({ id: 'ssd0', bay: 1, label: 'Models', device: 'sda', kind: 'ssd', vendor: 'Samsung', model: '870 EVO 2TB', serial: 'S6PNNM0T512077L', firmware: 'SVT02B6Q', capacityBytes: 2 * TB, hours: 7210 },
    { temp: temp('aq.d1', 33, gpu.slow, 0.04), read: rate('aq.r1', 84, 60), write: idleDisk('aq.w1'), used: models })
  b.disk({ id: 'hdd0', bay: 2, label: 'Datasets', device: 'sdb', kind: 'hdd', vendor: 'WD', model: 'WD40EFPX', serial: 'WD-WX12D93K7R4A', firmware: '81.00A81', capacityBytes: 4 * TB, hours: null, smart: 'unavailable', smartDetail: 'The agent cannot run smartctl on this disk. Add it to the disk group.', attributes: [] },
    { temp: gap('no-permission', 'smartctl needs access to /dev/sdb'), read: rate('aq.r2', 9, 9), write: idleDisk('aq.w2'), used: sets })
  b.volume({ id: 'root', label: 'System', mount: '/', fs: 'ext4', kind: 'filesystem', totalBytes: 0.983 * TB, diskIds: ['nvme0'] }, sys)
  b.volume({ id: 'models', label: 'Models', mount: '/srv/models', fs: 'xfs', kind: 'filesystem', totalBytes: 1.999 * TB, diskIds: ['ssd0'] }, models)
  b.volume({ id: 'data', label: 'Datasets', mount: '/srv/datasets', fs: 'ext4', kind: 'filesystem', totalBytes: 3.94 * TB, diskIds: ['hdd0'] }, sets)
  net(b, rate('aq.nd', 3.1, 3.6), rate('aq.nu', 1.2, 1.1))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'nct6775', temp('aq.b', 33, gpu.slow, 0.08), 'board')
    .add('fan.cpu', 'CPU fan', 'cooling', 'rpm', 'nct6775', rpm('aq.f', 860, cpu.slow, 9), 'cpu-fan')
    .add('fan.case1', 'Case fan', 'cooling', 'rpm', 'nct6775', rpm('aq.f1', 790, gpu.slow, 4))
  b.bays(4, 1)
  b.machine.capabilities = [
    { name: 'CPU and board sensors', state: 'ok', detail: 'lm-sensors, coretemp and nct6775' },
    { name: 'GPU telemetry', state: 'ok', detail: 'xe hwmon' },
    { name: 'GPU fan speed', state: 'missing-dependency', detail: 'The xe driver in kernel 6.14 has no fan interface', fix: 'sudo apt install linux-generic-hwe-24.04' },
    { name: 'Disk SMART', state: 'no-permission', detail: 'Readable on 2 of 3 disks. /dev/sdb is refused.', fix: 'sudo usermod -aG disk sentinel && sudo systemctl restart sentinel-agent' },
  ]
  return b.done()
}

function nastergal(t0: number): FixtureMachine {
  const cpu = load('na.cpu', 11, 8, { diurnal: 5, spikes: 26 })
  const b = new Builder({
    id: 'nastergal', name: 'Nastergal', role: 'nas', group: 'Servers', os: 'linux', osVersion: 'Debian 12.8',
    ip: '192.168.1.10', board: 'ASRock Z97 Extreme6', agentVersion: '0.9.4', connectivity: 'online',
    bootedAt: t0 - 86.2 * DAY, lastSeenAt: t0, battery: null, bays: { count: 12, columns: 2 },
    cpu: { model: 'Intel Core i5-4690', short: 'Core i5-4690', sockets: 1, threads: 4, baseGhz: 3.5, boostGhz: 3.9, tdpWatts: 84, throttling: 'none', cores: cores(4) },
    memory: ram(16, 'DDR3', 2, 'BLS8G3D1609DS1S00', 1600),
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'coretemp', temp('na.ct', 38, cpu.slow, 0.6), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'cpufreq', (t) => (0.9 + cpu.fast(t) / 24) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'RAPL', (t) => 9 + cpu.fast(t) * 0.7)
  b.cores('coretemp', (i) => load(`na.c${i}`, 11, 9, { spikes: 30 }).fast, (i) => temp(`na.c${i}t`, 37 + (i % 2), cpu.slow, 0.55, 1.5))
  b.gpu({ model: 'Intel HD Graphics 4600', short: 'HD 4600', kind: 'integrated', vramBytes: null, driver: 'i915 6.1' }, 'i915', {
    util: 0, temp: gap('unsupported', 'Integrated graphics share the CPU package sensor'), clock: 0.35e9, enc: 0, dec: 0, compute: 0,
  })
  memory(b, mem('na.m', 16, 38, 5), 8.1, 0)
  // [label, vendor, model, serial, TB, fill now, idle temperature, hours]
  const rows: [string, string, string, string, number, number, number, number][] = [
    ['disk1', 'Seagate', 'ST8000DM004', 'ZCT2W1QK', 8, 0.86, 36.1, 41230], ['disk2', 'Seagate', 'ST8000DM004', 'ZCT2W3LM', 8, 0.85, 36.8, 41228],
    ['disk3', 'WD', 'WD80EFAX', 'VAHB7K4L', 8, 0.84, 37.4, 38114], ['disk4', 'WD', 'WD80EFAX', 'VAHB9R2D', 8, 0.84, 37.9, 38110],
    ['disk5', 'WD', 'WD40EFRX', 'WD-WCC7K3PN5X1U', 4, 0.79, 35.2, 58902], ['disk6', 'WD', 'WD40EFRX', 'WD-WCC7K6TR9A8Z', 4, 0.78, 35.7, 58897],
    ['disk7', 'Seagate', 'ST8000DM004', 'ZCT3F8HB', 8, 0.86, 43.1, 40377], ['disk8', 'Toshiba', 'HDWG480', '31U0A0BVFAXH', 8, 0.81, 38.6, 21960],
    ['disk9', 'WD', 'WD40EFRX', 'WD-WCC7K1JH2C7E', 4, 0.72, 35.0, 57341], ['disk10', 'WD', 'WD40EFRX', 'WD-WCC4E0KT8S6P', 4, 0.70, 36.3, 66018],
    ['parity', 'Toshiba', 'HDWG480', '31V0A05ZFAXH', 8, 0.88, 38.2, 21951],
  ]
  const useds: ((t: number) => number)[] = []
  rows.forEach(([label, vendor, model, serial, size, fill, idle, hours], i) => {
    const bay = i + 1, id = `bay${String(bay).padStart(2, '0')}`, parity = label === 'parity'
    const used = filling(size * TB * fill, (parity ? 9 : 1.6 + (i % 4)) * GB, t0)
    let tf = temp(`na.d${bay}`, idle, cpu.slow, 0.04, 0.5)
    if (bay === 7) tf = ramp(tf, t0 - 15 * M, 3 * M, 8.6)
    const failing = bay === 10
    const attributes = defaultAttributes('hdd', hours, serial).map((a) => {
      if (!failing) return a
      if (a.id === 5) return attr(5, a.name, 98, 98, 10, 24, 'deteriorating',
        [[-60, 0], [-41, 0], [-40, 8], [-19, 8], [-18, 16], [-3, 16], [-2, 24], [0, 24]].map(([d, raw]) => ({ at: t0 + d! * DAY, raw: raw! })))
      if (a.id === 197) return attr(197, a.name, 100, 100, 0, 8, 'deteriorating',
        [[-60, 0], [-6, 0], [-5, 8], [0, 8]].map(([d, raw]) => ({ at: t0 + d! * DAY, raw: raw! })))
      return a
    })
    b.disk({ id, bay, label, device: `sd${'bcdefghijkl'[i]}`, kind: 'hdd', vendor, model, serial, firmware: vendor === 'Seagate' ? '0001' : vendor === 'WD' ? '82.00A82' : 'GX2B', capacityBytes: size * TB, hours,
      attributable: !parity, attributes, ...(failing ? { smart: 'attention' as const, smartDetail: 'Overall self-test still passes, but reallocated and pending sectors are rising.' } : {}) },
    { temp: withGaps(tf, [[t0 - 3.4 * H, t0 - 2.9 * H]]), read: rate(`na.r${bay}`, bay === 3 ? 38 : bay === 7 ? 96 : 0.05, bay === 3 ? 30 : bay === 7 ? 22 : 0.1), write: rate(`na.w${bay}`, bay === 9 ? 14 : 0.02, bay === 9 ? 12 : 0.05), ...(parity ? {} : { used }) })
    b.volume({ id: `d${bay}`, label: parity ? 'Parity' : `Disk ${bay}`, mount: parity ? '/mnt/parity' : `/mnt/${label}`, fs: 'xfs', kind: 'filesystem', totalBytes: size * TB * 0.9995, diskIds: [id], ...(parity ? { note: 'SnapRAID parity. Holds no files, so it adds nothing to the pool.' } : { poolId: 'media' }) }, used)
    if (!parity) useds.push(used)
  })
  const sys = filling(41 * GB, 0.05 * GB, t0)
  b.disk({ id: 'boot', bay: null, label: 'Boot', device: 'sda', kind: 'ssd', vendor: 'Kingston', model: 'SA400S37120G', serial: '50026B7380A4E1C2', firmware: 'SBFKB1H5', capacityBytes: 120 * GB, hours: 52110 },
    { temp: temp('na.boot', 31, cpu.slow, 0.05), read: idleDisk('na.rb', 0.2), write: idleDisk('na.wb', 0.5), used: sys })
  const total = rows.slice(0, 10).reduce((a, r) => a + r[4] * TB * 0.9995, 0)
  b.volume({ id: 'root', label: 'System', mount: '/', fs: 'ext4', kind: 'filesystem', totalBytes: 117 * GB, diskIds: ['boot'] }, sys)
  b.volume({ id: 'media', label: 'media', mount: '/srv/media', fs: 'fuse.mergerfs', kind: 'pool', technology: 'mergerfs', totalBytes: total, diskIds: rows.slice(0, 10).map((_, i) => `bay${String(i + 1).padStart(2, '0')}`) },
    (t) => useds.reduce((a, f) => a + f(t), 0))
  net(b, rate('na.nd', 14, 11), rate('na.nu', 29, 18))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'nct6791', temp('na.b', 35, cpu.slow, 0.1), 'board')
    .add('fan.cpu', 'CPU fan', 'cooling', 'rpm', 'nct6791', rpm('na.f', 1050, cpu.slow, 8), 'cpu-fan')
    .add('fan.case1', 'Drive cage fan 1', 'cooling', 'rpm', 'nct6791', rpm('na.f1', 910, cpu.slow, 2))
    .add('fan.case2', 'Drive cage fan 2', 'cooling', 'rpm', 'nct6791', ramp(rpm('na.f2', 900, cpu.slow, 2) as (t: number) => number, t0 - 17 * M, 60_000, -480))
  b.bays(12, 2)
  b.machine.capabilities = [
    { name: 'CPU, board and fan sensors', state: 'ok', detail: 'lm-sensors, coretemp and nct6791' },
    { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.3, all 12 disks' },
    { name: 'Storage pools', state: 'ok', detail: 'mergerFS 2.40.2, SnapRAID 12.3' },
  ]
  return b.done()
}

function phantom(t0: number): FixtureMachine {
  const cpu = load('ph.cpu', 18, 10, { diurnal: 8, spikes: 32 })
  const gpu = load('ph.gpu', 12, 9, { diurnal: 9 })
  const b = new Builder({
    id: 'phantom', name: 'Phantom', role: 'htpc', group: 'Servers', os: 'linux', osVersion: 'Debian 12.8',
    ip: '192.168.1.12', board: 'Gigabyte B85M-D3H', agentVersion: '0.9.2', connectivity: 'online',
    bootedAt: t0 - 31.4 * DAY, lastSeenAt: t0, battery: null, bays: null,
    cpu: { model: 'Intel Core i5-4570', short: 'Core i5-4570', sockets: 1, threads: 4, baseGhz: 3.2, boostGhz: 3.6, tdpWatts: 84, throttling: 'none', cores: cores(4) },
    memory: ram(16, 'DDR3', 4, 'HX316C10F/4', 1600),
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'coretemp', temp('ph.ct', 42, cpu.slow, 0.6), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'cpufreq', (t) => (0.9 + cpu.fast(t) / 30) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'RAPL', (t) => 9 + cpu.fast(t) * 0.68)
  b.cores('coretemp', (i) => load(`ph.c${i}`, 18, 12, { spikes: 40 }).fast, (i) => temp(`ph.c${i}t`, 41 + (i % 2), cpu.slow, 0.55, 1.5))
  b.gpu({ model: 'NVIDIA GeForce GT 730', short: 'GT 730', kind: 'discrete', vramBytes: 2 * GiB, driver: '470.256' }, 'NVML', {
    util: gpu.fast, temp: temp('ph.gt', 39, gpu.slow, 0.45), vram: (t) => (0.42 + gpu.slow(t) / 200) * GiB,
    clock: 0.902e9, memclock: 0.9e9, power: gap('unsupported', 'GT 730 has no power sensor'), fan: gap('unsupported', 'Passively cooled card'),
    compute: 0, enc: 0, dec: (t) => Math.max(0, gpu.fast(t) * 1.4),
  })
  memory(b, mem('ph.m', 16, 52, 6), 5.2, 0.4)
  const sys = filling(116.2 * GB, 0.21 * GB, t0), med = filling(1.83 * TB, 0.6 * GB, t0)
  b.disk({ id: 'ssd0', bay: 1, label: 'System', device: 'sda', kind: 'ssd', vendor: 'SanDisk', model: 'SD8SBAT128G', serial: '162107421190', firmware: 'Z2333000', capacityBytes: 128 * GB, hours: 47811 },
    { temp: temp('ph.d0', 36, cpu.slow, 0.06), read: idleDisk('ph.r0'), write: rate('ph.w0', 1.4, 1.2), used: sys })
  b.disk({ id: 'hdd0', bay: 2, label: 'Recordings', device: 'sdb', kind: 'hdd', vendor: 'Seagate', model: 'ST3000VN007', serial: 'Z7307Q4C', firmware: 'SC60', capacityBytes: 3 * TB, hours: 39204 },
    { temp: temp('ph.d1', 38, cpu.slow, 0.05, 0.5), read: rate('ph.r1', 5, 4), write: idleDisk('ph.w1'), used: med })
  b.volume({ id: 'root', label: 'System', mount: '/', fs: 'ext4', kind: 'filesystem', totalBytes: 125.4 * GB, diskIds: ['ssd0'] }, sys)
  b.volume({ id: 'rec', label: 'Recordings', mount: '/srv/recordings', fs: 'ext4', kind: 'filesystem', totalBytes: 2.95 * TB, diskIds: ['hdd0'] }, med)
  net(b, rate('ph.nd', 1.1, 1.2), rate('ph.nu', 2.6, 2.4))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'it87', temp('ph.b', 39, cpu.slow, 0.12), 'board')
    .add('fan.cpu', 'CPU fan', 'cooling', 'rpm', 'it87', rpm('ph.f', 1120, cpu.slow, 9), 'cpu-fan')
    .add('fan.case1', 'Case fan', 'cooling', 'rpm', 'it87', gap('error', 'Read failed 41 times in the last hour (it87: bus timeout)'))
  b.machine.capabilities = [
    { name: 'CPU and board sensors', state: 'ok', detail: 'lm-sensors, coretemp and it87' },
    { name: 'Case fan speed', state: 'error', detail: 'it87 times out intermittently', fix: 'echo "options it87 ignore_resource_conflict=1" | sudo tee /etc/modprobe.d/it87.conf' },
    { name: 'GPU telemetry', state: 'ok', detail: 'NVML 470 legacy branch' }, { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.3' },
  ]
  return b.done()
}

function spaceship(t0: number): FixtureMachine {
  const cpu = load('sp.cpu', 66, 5, { jitter: 0.8 })
  const gpu = load('sp.gpu', 47, 9)
  const fanStop = t0 - 26 * M
  const hot = ramp(temp('sp.ct', 34, cpu.slow, 0.6), fanStop, 4 * M, 24)
  const b = new Builder({
    id: 'spaceship', name: 'Spaceship', role: 'streaming', group: 'Workstations', os: 'windows', osVersion: 'Windows 11 Pro 24H2',
    ip: '192.168.1.24', board: 'ASUS TUF Gaming Z690-Plus', agentVersion: '0.9.4', connectivity: 'online',
    bootedAt: t0 - 0.36 * DAY, lastSeenAt: t0, battery: null, bays: null,
    cpu: { model: 'Intel Core i7-12700K', short: 'Core i7-12700K', sockets: 1, threads: 20, baseGhz: 3.6, boostGhz: 5.0, tdpWatts: 125, throttling: 'thermal', cores: [...cores(8, 'performance'), ...cores(4, 'efficiency', 8)] },
    memory: ram(32, 'DDR5', 2, 'KF552C40BBK2-32', 5200, 4, 5),
  })
  const throttle = (t: number) => (t > fanStop ? 0.82 : 1)
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'LibreHardwareMonitor', (t) => Math.min(100, hot(t)), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'os', (t) => (4.7 + 0.1 * noise(9, t, 8000)) * throttle(t) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'LibreHardwareMonitor', (t) => (52 + cpu.fast(t) * 1.4) * throttle(t))
  b.cores('LibreHardwareMonitor', (i) => load(`sp.c${i}`, i < 8 ? 74 - i * 2 : 52, 12).fast,
    (i) => { const f = temp(`sp.c${i}t`, i < 8 ? -1 - (i % 3) : -11, () => 0, 0, 1.5); return (t) => Math.min(100, hot(t) + f(t)) })
  b.gpu({ model: 'NVIDIA GeForce RTX 4070 SUPER', short: 'RTX 4070 S', kind: 'discrete', vramBytes: 12 * GiB, driver: '566.36' }, 'NVML', {
    util: gpu.fast, temp: temp('sp.gt', 40, gpu.slow, 0.48), hotspot: temp('sp.gh', 51, gpu.slow, 0.5), memtemp: temp('sp.gm', 52, gpu.slow, 0.4),
    vram: (t) => (6.8 + gpu.slow(t) / 60) * GiB, clock: 2.61e9, memclock: 2.63e9, power: (t) => 48 + gpu.fast(t) * 1.6,
    fan: rpm('sp.gf', 820, gpu.slow, 12), compute: 6, enc: load('sp.enc', 58, 6).fast, dec: 0,
  })
  b.gpu({ model: 'Intel UHD Graphics 770', short: 'UHD 770', kind: 'integrated', vramBytes: null, driver: '32.0.101.6078' }, 'IGCL', {
    util: load('sp.ig', 4, 3).fast, temp: gap('unsupported', 'Integrated graphics share the CPU package sensor'), clock: 0.3e9, enc: 0, dec: 4, compute: 0,
  })
  memory(b, mem('sp.m', 32, 63, 5), 5.5, 3.4)
  const sys = filling(498 * GB, 2 * GB, t0), rec = filling(2.61 * TB, 41 * GB, t0)
  b.disk({ id: 'nvme0', bay: 1, label: 'System', device: 'PhysicalDrive0', kind: 'nvme', vendor: 'Samsung', model: '980 PRO 1TB', serial: 'S5GXNF0T206391D', firmware: '5B2QGXA7', capacityBytes: 1 * TB, hours: 8120 },
    { temp: temp('sp.d0', 45, cpu.slow, 0.15), read: rate('sp.r0', 3, 4), write: rate('sp.w0', 4, 4), used: sys })
  b.disk({ id: 'nvme1', bay: 2, label: 'Recordings', device: 'PhysicalDrive1', kind: 'nvme', vendor: 'Crucial', model: 'P3 Plus 4TB', serial: '2331E86C1D4A', firmware: 'P9CR40D', capacityBytes: 4 * TB, hours: 5230 },
    { temp: temp('sp.d1', 46, cpu.slow, 0.12), read: idleDisk('sp.r1'), write: rate('sp.w1', 26, 5), used: rec })
  b.volume({ id: 'c', label: 'Windows (C:)', mount: 'C:\\', fs: 'NTFS', kind: 'filesystem', totalBytes: 0.999 * TB, diskIds: ['nvme0'] }, sys)
  b.volume({ id: 'r', label: 'Recordings (R:)', mount: 'R:\\', fs: 'NTFS', kind: 'filesystem', totalBytes: 4 * TB, diskIds: ['nvme1'] }, rec)
  net(b, rate('sp.nd', 0.9, 0.6), rate('sp.nu', 6.4, 0.7))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'LibreHardwareMonitor', ramp(temp('sp.b', 40, cpu.slow, 0.05), fanStop, 8 * M, 5), 'board')
    .add('board.vrm', 'VRM', 'board', 'temperature', 'LibreHardwareMonitor', ramp(temp('sp.v', 50, cpu.slow, 0.15), fanStop, 6 * M, 8), 'vrm')
    .add('fan.cpu', 'CPU fan', 'cooling', 'rpm', 'LibreHardwareMonitor', (t) => (t >= fanStop ? 0 : 1480 + 5 * Math.round(4 * noise(12, t, 30_000))), 'cpu-fan')
    .add('fan.case1', 'Case fan front', 'cooling', 'rpm', 'LibreHardwareMonitor', rpm('sp.f1', 900, cpu.slow, 5))
    .add('fan.case2', 'Case fan rear', 'cooling', 'rpm', 'LibreHardwareMonitor', rpm('sp.f2', 940, cpu.slow, 5))
  b.machine.capabilities = [
    { name: 'CPU, board and fan sensors', state: 'ok', detail: 'LibreHardwareMonitor library, running as service' },
    { name: 'GPU telemetry', state: 'ok', detail: 'NVML 566.36 and IGCL' }, { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.4' },
  ]
  return b.done()
}

function macIntel(t0: number): FixtureMachine {
  const seen = t0 - 2.17 * DAY
  const cpu = load('mi.cpu', 14, 9), gpu = load('mi.gpu', 5, 4)
  const helper = gap('missing-dependency', 'Install the Sentinel SMC helper to read this sensor')
  const b = new Builder({
    id: 'macbook-pro-intel', name: 'MacBook Pro Intel', role: 'laptop', group: 'Laptops', os: 'macos', osVersion: 'macOS 15.1 Sequoia',
    ip: '192.168.1.41', board: 'MacBookPro16,1', agentVersion: '0.9.1', connectivity: 'offline',
    bootedAt: seen - 6 * DAY, lastSeenAt: seen, battery: { state: 'discharging' }, bays: null,
    cpu: { model: 'Intel Core i7-9750H', short: 'Core i7-9750H', sockets: 1, threads: 12, baseGhz: 2.6, boostGhz: 4.5, tdpWatts: 45, throttling: 'unknown', cores: cores(6) },
    memory: ram(16, 'DDR4', 2, 'Soldered', 2666, 2, 2),
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'SMC', temp('mi.ct', 46, cpu.slow, 0.8), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'powermetrics', (t) => (2.2 + cpu.fast(t) / 50) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'powermetrics', (t) => 5 + cpu.fast(t) * 0.4)
  b.cores('SMC', (i) => load(`mi.c${i}`, 14, 10).fast, (i) => temp(`mi.c${i}t`, 45 + (i % 3), cpu.slow, 0.8, 1.5))
  b.gpu({ model: 'AMD Radeon Pro 5300M', short: 'Pro 5300M', kind: 'discrete', vramBytes: 4 * GiB, driver: 'Metal 3' }, 'IOKit', { util: gpu.fast, temp: temp('mi.gt', 44, gpu.slow, 0.6), vram: 0.6 * GiB, enc: 0, dec: 0 })
  b.gpu({ model: 'Intel UHD Graphics 630', short: 'UHD 630', kind: 'integrated', vramBytes: null, driver: 'Metal 3' }, 'IOKit', { util: 3 })
  memory(b, mem('mi.m', 16, 58, 6), 3.1, 0.7)
  const used = filling(341 * GB, 0.6 * GB, t0)
  b.disk({ id: 'nvme0', bay: null, label: 'Internal', device: 'disk0', kind: 'nvme', vendor: 'Apple', model: 'AP0512N', serial: 'C02D21700NMLVDQ', firmware: '1161.140', capacityBytes: 500 * GB, hours: 6120 }, { temp: temp('mi.d', 37, cpu.slow, 0.1), read: idleDisk('mi.r'), write: idleDisk('mi.w'), used })
  b.volume({ id: 'apfs', label: 'Macintosh HD', mount: '/', fs: 'APFS', kind: 'pool', technology: 'apfs', totalBytes: 499.9 * GB, diskIds: ['nvme0'], note: 'APFS container. System and Data volumes share its free space.' }, used)
  net(b, rate('mi.nd', 0.4, 0.4), rate('mi.nu', 0.1, 0.1))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'SMC', helper, 'board')
    .add('fan.case1', 'Left fan', 'cooling', 'rpm', 'SMC', 1830).add('fan.case2', 'Right fan', 'cooling', 'rpm', 'SMC', 1695)
    .add('bat.pct', 'Battery charge', 'power', 'percent', 'IOKit', (t) => 64 + Math.min(30, (seen - t) / (5 * M)))
  for (const [k, f] of b.signals) b.signals.set(k, (t) => (t > seen ? null : f(t)))
  b.machine.capabilities = [
    { name: 'CPU sensors', state: 'ok', detail: 'SMC and powermetrics' },
    { name: 'Board temperature', state: 'missing-dependency', detail: 'The SMC helper is not installed', fix: 'sudo sentinel-agent helper install' },
    { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.4' },
  ]
  return b.done()
}

function macM4(t0: number): FixtureMachine {
  const cpu = load('m4.cpu', 12, 8, { diurnal: 8, spikes: 34 }), gpu = load('m4.gpu', 7, 6, { diurnal: 5 })
  const b = new Builder({
    id: 'macbook-pro-m4', name: 'MacBook Pro M4', role: 'laptop', group: 'Laptops', os: 'macos', osVersion: 'macOS 15.1 Sequoia',
    ip: '192.168.1.42', board: 'Mac16,1', agentVersion: '0.9.4', connectivity: 'online',
    bootedAt: t0 - 9.1 * DAY, lastSeenAt: t0, battery: { state: 'external' }, bays: null,
    cpu: { model: 'Apple M4', short: 'Apple M4', sockets: 1, threads: 10, baseGhz: 2.9, boostGhz: 4.4, tdpWatts: 22, throttling: 'none', cores: [...cores(4, 'performance'), ...cores(6, 'efficiency', 4)] },
    memory: { totalBytes: 24 * GiB, unified: true, type: 'LPDDR5X unified', swapBytes: 1 * GiB, modules: [{ slot: 'On package', bytes: 24 * GiB, speed: 7500, part: null }] },
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'SMC', temp('m4.ct', 37, cpu.slow, 0.7), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'powermetrics', (t) => (1.4 + cpu.fast(t) / 34) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'powermetrics', (t) => 1.2 + cpu.fast(t) * 0.17)
  b.cores('SMC', (i) => load(`m4.c${i}`, i < 4 ? 9 : 19, 11, { spikes: 40 }).fast, (i) => temp(`m4.c${i}t`, i < 4 ? 37 : 35, cpu.slow, 0.65, 1.2))
  b.gpu({ model: 'Apple M4 10-core GPU', short: 'M4 GPU', kind: 'integrated', vramBytes: null, driver: 'Metal 3' }, 'IOKit', { util: gpu.fast, temp: temp('m4.gt', 36, gpu.slow, 0.5), clock: (t) => (0.4 + gpu.fast(t) / 90) * 1e9, power: (t) => 0.2 + gpu.fast(t) * 0.12, enc: 0, dec: 0 })
  memory(b, mem('m4.m', 24, 55, 6), 5.6, 0)
  const used = filling(212 * GB, 0.8 * GB, t0)
  b.disk({ id: 'nvme0', bay: null, label: 'Internal', device: 'disk0', kind: 'nvme', vendor: 'Apple', model: 'AP0512Z', serial: '0BA02C1184631E2A', firmware: '2313.61', capacityBytes: 500 * GB, hours: 912 }, { temp: temp('m4.d', 33, cpu.slow, 0.1), read: idleDisk('m4.r', 1), write: idleDisk('m4.w', 1), used })
  b.volume({ id: 'apfs', label: 'Macintosh HD', mount: '/', fs: 'APFS', kind: 'pool', technology: 'apfs', totalBytes: 494.4 * GB, diskIds: ['nvme0'], note: 'APFS container. System and Data volumes share its free space.' }, used)
  net(b, rate('m4.nd', 0.8, 0.9), rate('m4.nu', 0.2, 0.2))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'SMC', gap('unsupported', 'Apple Silicon has no separate board sensor'), 'board')
    .add('fan.case1', 'Fan', 'cooling', 'rpm', 'SMC', 0)
    .add('bat.pct', 'Battery charge', 'power', 'percent', 'IOKit', 80)
  b.machine.capabilities = [{ name: 'CPU and GPU sensors', state: 'ok', detail: 'SMC and powermetrics' }, { name: 'Board temperature', state: 'unsupported', detail: 'Apple Silicon has no separate board sensor' }, { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.4' }]
  return b.done()
}

const extras: [string, Role, Os, string, Machine['connectivity']][] = [
  ['Rack 01', 'server', 'linux', 'Lab', 'online'], ['Rack 02', 'server', 'linux', 'Lab', 'online'], ['Rack 03', 'server', 'linux', 'Lab', 'maintenance'],
  ['Rack 04', 'server', 'linux', 'Lab', 'online'], ['Rack 05', 'server', 'linux', 'Lab', 'stale'], ['Rack 06', 'server', 'linux', 'Lab', 'online'],
  ['Bench 1', 'workstation', 'windows', 'Workshop', 'online'], ['Bench 2', 'workstation', 'windows', 'Workshop', 'sleeping'], ['Bench 3', 'workstation', 'linux', 'Workshop', 'online'],
  ['Studio', 'workstation', 'macos', 'Office', 'online'], ['Reception', 'workstation', 'windows', 'Office', 'online'], ['Accounts', 'workstation', 'windows', 'Office', 'online'],
  ['Meeting room', 'htpc', 'linux', 'Office', 'sleeping'], ['Print host', 'server', 'linux', 'Office', 'online'], ['Backup', 'server', 'linux', 'Servers', 'online'],
  ['Gateway', 'server', 'linux', 'Servers', 'online'], ['Build 1', 'server', 'linux', 'Lab', 'online'], ['Build 2', 'server', 'linux', 'Lab', 'online'],
  ['Travel 1', 'laptop', 'windows', 'Laptops', 'offline'], ['Travel 2', 'laptop', 'macos', 'Laptops', 'online'], ['Travel 3', 'laptop', 'windows', 'Laptops', 'online'],
  ['Kiosk', 'htpc', 'linux', 'Office', 'online'], ['Render', 'ai', 'linux', 'Lab', 'online'],
]

export function generic(t0: number, i: number, name: string, role: Role, os: Os, group: string, conn: Machine['connectivity']): FixtureMachine {
  const id = name.toLowerCase().replace(/\W+/g, '-')
  const away = conn === 'offline' ? 9 * H : conn === 'sleeping' ? 2.4 * H : conn === 'stale' ? 95_000 : 0
  const seen = t0 - away
  const n = Math.abs(seedOf(id))
  const cpu = load(`${id}.cpu`, 8 + (n % 45), 12, { spikes: 25 })
  const b = new Builder({
    id, name, role, group, os, osVersion: { linux: 'Debian 12.8', windows: 'Windows 11 Pro 24H2', macos: 'macOS 15.1 Sequoia' }[os],
    ip: `192.168.1.${60 + i}`, board: 'OEM board', agentVersion: '0.9.4', connectivity: conn, bootedAt: seen - ((n % 60) + 1) * DAY, lastSeenAt: seen,
    battery: role === 'laptop' ? { state: 'discharging' } : null, bays: null,
    cpu: { model: 'Intel Core i5-12400', short: 'Core i5-12400', sockets: 1, threads: 12, baseGhz: 2.5, boostGhz: 4.4, tdpWatts: 65, throttling: 'none', cores: cores(6) },
    memory: ram(16, 'DDR4', 2, 'Generic', 3200, 2),
  })
  b.add('cpu.util', 'CPU load', 'processor', 'percent', 'os', cpu.fast)
    .add('cpu.temp', 'CPU package', 'processor', 'temperature', 'coretemp', temp(`${id}.ct`, 34 + (n % 8), cpu.slow, 0.5), 'cpu')
    .add('cpu.clock', 'CPU clock', 'processor', 'frequency', 'os', (t) => (2.5 + cpu.fast(t) / 60) * 1e9)
    .add('cpu.power', 'CPU package power', 'processor', 'power', 'RAPL', (t) => 9 + cpu.fast(t) * 0.5)
  b.cores('coretemp', (k) => load(`${id}.c${k}`, 8 + (n % 45), 14).fast, (k) => temp(`${id}.t${k}`, 33 + (n % 8), cpu.slow, 0.5, 1.4))
  b.gpu({ model: 'Intel UHD Graphics 730', short: 'UHD 730', kind: 'integrated', vramBytes: null, driver: 'i915' }, 'i915', { util: load(`${id}.g`, 3, 3).fast })
  memory(b, mem(`${id}.m`, 16, 30 + (n % 40), 5), 4, 0)
  const used = filling((90 + (n % 280)) * GB, 0.3 * GB, t0)
  b.disk({ id: 'nvme0', bay: null, label: 'System', device: 'nvme0n1', kind: 'nvme', vendor: 'WD', model: 'SN570 500GB', serial: `22${n}`.slice(0, 12), firmware: '234100WD', capacityBytes: 500 * GB, hours: n % 30000 }, { temp: temp(`${id}.d`, 38 + (n % 7), cpu.slow, 0.1), read: idleDisk(`${id}.r`), write: idleDisk(`${id}.w`), used })
  b.volume({ id: 'root', label: 'System', mount: os === 'windows' ? 'C:\\' : '/', fs: os === 'windows' ? 'NTFS' : 'ext4', kind: 'filesystem', totalBytes: 498 * GB, diskIds: ['nvme0'] }, used)
  net(b, rate(`${id}.nd`, 0.5, 0.6), rate(`${id}.nu`, 0.2, 0.2))
  b.add('board.temp', 'Motherboard', 'board', 'temperature', 'nct6775', temp(`${id}.b`, 33, cpu.slow, 0.1), 'board')
    .add('fan.cpu', 'CPU fan', 'cooling', 'rpm', 'nct6775', rpm(`${id}.f`, 900, cpu.slow, 8), 'cpu-fan')
  if (role === 'laptop') b.add('bat.pct', 'Battery charge', 'power', 'percent', 'os', 71)
  if (away) for (const [k, f] of b.signals) b.signals.set(k, (t) => (t > seen ? null : f(t)))
  b.machine.capabilities = [{ name: 'CPU and board sensors', state: 'ok', detail: 'coretemp' }, { name: 'Disk SMART', state: 'ok', detail: 'smartctl 7.3' }]
  return b.done()
}

export function buildFleet(t0: number, size: 0 | 1 | 7 | 30): FixtureMachine[] {
  if (size === 0) return []
  if (size === 1) return [blue(t0)]
  const core = [blue(t0), aquaron(t0), spaceship(t0), nastergal(t0), phantom(t0), macM4(t0), macIntel(t0)]
  return size === 7 ? core : [...core, ...extras.map(([n, r, o, g, c], i) => generic(t0, i, n, r, o, g, c))]
}
