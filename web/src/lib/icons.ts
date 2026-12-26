import {
  BrainCircuit, Command, Disc3, Fan, Gpu, HardDrive, Laptop, MemoryStick, Monitor, Network, Plug, Radio,
  Server, SquareTerminal, Tv, Grid2x2, Cpu, CircuitBoard, Database,
} from '@lucide/vue'
import type { Component } from 'vue'
import type { ComponentKind, DiskKind, Os, Role } from '@/telemetry/schema'

export const ROLE: Record<Role, { icon: Component; label: string }> = {
  workstation: { icon: Monitor, label: 'Workstation' }, server: { icon: Server, label: 'Server' }, nas: { icon: Database, label: 'Network storage' },
  laptop: { icon: Laptop, label: 'Laptop' }, htpc: { icon: Tv, label: 'Media PC' }, streaming: { icon: Radio, label: 'Streaming workstation' },
  ai: { icon: BrainCircuit, label: 'AI workstation' },
}
export const OS: Record<Os, { icon: Component; label: string }> = {
  windows: { icon: Grid2x2, label: 'Windows' }, linux: { icon: SquareTerminal, label: 'Linux' }, macos: { icon: Command, label: 'macOS' },
}
export const DISK: Record<DiskKind, { icon: Component; label: string }> = {
  hdd: { icon: Disc3, label: 'Mechanical disk' }, ssd: { icon: HardDrive, label: 'SATA SSD' }, nvme: { icon: MemoryStick, label: 'NVMe drive' },
}
export const COMPONENT: Record<ComponentKind, { icon: Component; label: string }> = {
  processor: { icon: Cpu, label: 'Processor' }, graphics: { icon: Gpu, label: 'Graphics' }, memory: { icon: MemoryStick, label: 'Memory' },
  storage: { icon: HardDrive, label: 'Storage' }, network: { icon: Network, label: 'Network' }, board: { icon: CircuitBoard, label: 'Motherboard' },
  cooling: { icon: Fan, label: 'Cooling' }, power: { icon: Plug, label: 'Power' },
}
