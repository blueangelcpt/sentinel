import adata from '@/assets/vendors/adata.svg?url'
import amd from '@/assets/vendors/amd.svg?url'
import apple from '@/assets/vendors/apple.svg?url'
import crucial from '@/assets/vendors/crucial.svg?url'
import hitachi from '@/assets/vendors/hitachi.svg?url'
import intel from '@/assets/vendors/intel.svg?url'
import arc from '@/assets/vendors/intel-arc-graphics.svg?url'
import xe from '@/assets/vendors/intel-xe-graphics.svg?url'
import nvidia from '@/assets/vendors/nvidia.svg?url'
import rog from '@/assets/vendors/rog.svg?url'
import samsung from '@/assets/vendors/samsung-ssd.svg?url'
import seagate from '@/assets/vendors/seagate.svg?url'
import toshiba from '@/assets/vendors/toshiba.svg?url'
import ubuntu from '@/assets/vendors/ubuntu.svg?url'
import wd from '@/assets/vendors/western-digital.svg?url'
import windows from '@/assets/vendors/windows.svg?url'
import type { Disk, Machine } from '@/telemetry/schema'

/** `scale`: lettering is wide, so it is drawn lower than a symbol to look the same size. */
export interface Brand { name: string; src: string; scale: number }
const INTEL: Brand = { name: 'Intel', src: intel, scale: 0.8 }, AMD: Brand = { name: 'AMD', src: amd, scale: 0.85 }
const NVIDIA: Brand = { name: 'NVIDIA', src: nvidia, scale: 0.85 }, APPLE: Brand = { name: 'Apple', src: apple, scale: 1 }

type Rule = [RegExp, Brand]
const CHIPS: Rule[] = [[/\bApple\b/i, APPLE], [/\b(AMD|Radeon|Ryzen|EPYC|Athlon)\b/i, AMD], [/\b(NVIDIA|GeForce|Quadro)\b/i, NVIDIA]]
const CPU: Rule[] = [...CHIPS, [/\b(Intel|Xeon|Celeron|Pentium)\b/i, INTEL]]
const GPU: Rule[] = [
  ...CHIPS,
  [/\bIntel\b.*\bArc\b/i, { name: 'Intel Arc', src: arc, scale: 0.7 }],
  [/\bIris\b.*\bXe\b/i, { name: 'Intel Iris Xe', src: xe, scale: 1.1 }],
  [/\bIntel\b/i, INTEL],
]
/** Many disks do not report a maker, but start their model name in the maker's own way. */
const DISKS: Rule[] = [
  [/^(WD|WDC|Western Digital)\b|^WD\d/i, { name: 'Western Digital', src: wd, scale: 0.8 }],
  [/^Seagate\b|^ST\d{3}/i, { name: 'Seagate', src: seagate, scale: 1 }],
  [/^(Crucial\b|CT\d+\w*SSD)/i, { name: 'Crucial', src: crucial, scale: 0.75 }],
  [/^Hitachi\b/i, { name: 'Hitachi', src: hitachi, scale: 0.55 }],
  [/^Toshiba\b/i, { name: 'Toshiba', src: toshiba, scale: 0.55 }],
  [/^(ASUS\s+)?ROG\b/i, { name: 'ASUS ROG', src: rog, scale: 1.05 }],
  [/^ADATA\b/i, { name: 'ADATA', src: adata, scale: 1.15 }],
  [/^(Intel\b|SSDPE)/i, INTEL],
  [/^Apple\b/i, APPLE],
]
/** The logo says SSD, so it is not for Samsung's hard disks. */
const SSDS: Rule[] = [[/\bSamsung\b/i, { name: 'Samsung', src: samsung, scale: 1.2 }]]
const find = (rules: Rule[], text: string): Brand | null => rules.find(([r]) => r.test(text.trim()))?.[1] ?? null

export const cpuBrand = (model: string) => find(CPU, model)
export const gpuBrand = (model: string) => find(GPU, model)
/** What the disk says about its maker comes first; the model only helps when it says nothing. */
export const diskBrand = (d: Pick<Disk, 'vendor' | 'model' | 'kind'>) => find(d.kind === 'hdd' ? DISKS : [...DISKS, ...SSDS], d.vendor.trim() || d.model)
export const diskMaker = (d: Pick<Disk, 'vendor' | 'model' | 'kind'>) => d.vendor.trim() || diskBrand(d)?.name || ''

const WINDOWS: Brand = { name: 'Windows', src: windows, scale: 0.9 }, UBUNTU: Brand = { name: 'Ubuntu', src: ubuntu, scale: 1.1 }
export const osBrand = (m: Pick<Machine, 'os' | 'osVersion'>): Brand | null =>
  m.os === 'windows' ? WINDOWS : m.os === 'macos' ? APPLE : /\bUbuntu\b/i.test(m.osVersion) ? UBUNTU : null
