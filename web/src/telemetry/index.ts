import type { TelemetryProvider } from './provider'

/** __FIXTURES__ is a build-time constant, so production builds drop the fixture import entirely. */
export async function createProvider(): Promise<TelemetryProvider> {
  if (__FIXTURES__) {
    const { FixtureProvider } = await import('@/fixtures/fixtureProvider')
    return new FixtureProvider()
  }
  const { HttpProvider } = await import('./httpProvider')
  return new HttpProvider()
}
