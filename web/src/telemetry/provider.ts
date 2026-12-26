import type {
  Alert, Disk, FleetEvent, FleetSnapshot, HistoryQuery, HistoryResult, LimitClass, Limits,
  Machine, Os, PendingMachine, ServerSettings, TelemetryFrame,
} from './schema'

export type LinkState = 'connecting' | 'live' | 'lost'

export interface ProviderHandlers {
  /** The whole state, sent when the stream opens and after a lost connection. */
  snapshot(snapshot: FleetSnapshot): void
  frame(frame: TelemetryFrame): void
  /** Inventory, health or connectivity of a machine changed. */
  machine(patch: Partial<Machine> & { id: string }): void
  machineAdded(machine: Machine): void
  machineRemoved(id: string): void
  alerts(alerts: Alert[]): void
  event(event: FleetEvent): void
  pending(pending: PendingMachine[]): void
  link(state: LinkState): void
  /** The session ended; the console must ask for the password again. */
  signedOut(): void
}

export class SignInNeeded extends Error { constructor() { super('Sign in first') } }
export interface Session { setup: boolean; user: string }

/** `code` is absent when the package itself carries the enrolment key. */
export interface PairingTicket { code?: string; expiresAt?: number; steps: { title: string; command?: string; note?: string; href?: string }[] }

/**
 * Everything the console needs from a data source. HttpProvider and
 * FixtureProvider both implement it; stores never know which one they hold.
 */
export interface TelemetryProvider {
  readonly kind: 'http' | 'fixture'
  load(): Promise<FleetSnapshot>
  subscribe(handlers: ProviderHandlers): () => void
  history(query: HistoryQuery, signal?: AbortSignal): Promise<HistoryResult>

  acknowledge(alertId: string, on: boolean): Promise<void>
  mute(alertId: string, until: number | null): Promise<void>

  setLimits(cls: LimitClass, limits: Limits): Promise<void>
  setLimitOverride(sensorId: string, limits: Limits | null): Promise<void>
  updateMachine(id: string, patch: Partial<Pick<Machine, 'name' | 'role' | 'icon' | 'group' | 'bayLayout' | 'bays' | 'connectivity'>>): Promise<void>
  updateDisk(machineId: string, diskId: string, patch: Partial<Pick<Disk, 'label' | 'bay'>>): Promise<void>
  updateServer(patch: Partial<ServerSettings>): Promise<void>

  startPairing(os: Os): Promise<PairingTicket>
  decide(pendingId: string, approve: boolean): Promise<void>
  revoke(machineId: string): Promise<void>

  /** Absent on the fixture provider, which needs no account. */
  auth?: {
    session(): Promise<Session>
    setup(code: string, user: string, password: string): Promise<Session>
    login(user: string, password: string): Promise<Session>
    logout(): Promise<void>
    /** Makes earlier agent packages useless for new computers. */
    replaceEnrolmentKey(): Promise<void>
  }

  /** Present only on the fixture provider. */
  demo?: DemoControls
}

export interface DemoControls {
  setFleet(size: 0 | 1 | 7 | 30): void
  setConnected(on: boolean): void
}
