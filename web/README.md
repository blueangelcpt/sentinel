# Sentinel web console

Live hardware monitoring for the computers on a local network. Vue 3, TypeScript (strict), Vite, Pinia, Vue Router, ECharts and hand-written SCSS.

## Run it

Node 22 or later.

```sh
npm install
npm run dev          # demo fleet, no server needed
npm run build        # production bundle in dist/, talks to the Sentinel server
npm run build:demo   # static demo in dist-demo/, works from any path
npm run typecheck
```

To develop against a real server, put this in `.env.local`:

```
VITE_SENTINEL_PROVIDER=http
VITE_SENTINEL_API=http://192.168.1.10:8420
```

## Deploy

Serve `dist/` from the Sentinel server. Requests go to `/api/v1` on the same origin, and unknown paths must return `index.html` (the app uses clean URLs). Fonts are bundled, so nothing loads from the internet.

## Where things are

| Path | What it holds |
| --- | --- |
| `src/telemetry/` | The data contract (`schema.ts`), the provider interface, and the HTTP provider |
| `src/fixtures/` | Demo fleet. The production build fails if any of it is bundled |
| `src/stores/` | `fleet` (live state) and `prefs` (saved in this browser) |
| `src/components/` | Reusable components, described in `docs/components.md` |
| `src/views/` | One file per screen |
| `src/styles/` | Tokens and base styles, described in `docs/design-system.md` |
| `docs/api.md` | Endpoints and stream messages the server must provide |

## Demo states

Settings, Demo data switches between an empty installation, 1, 7 and 30 machines, and can drop the server connection. The 30-machine fleet includes stale, sleeping and maintenance machines.

## Checks

```sh
npm run dev -- --port 5199
npx playwright install chromium   # once, or set CHROME=/path/to/chrome
npm run inspect
```

`npm run inspect -- layout:1920`, `axe` or `behaviour` runs one part. To check the built console against a real server and agent, run `node scripts/live.mjs ../build <empty folder>`.

The full run renders all 31 routes at seven sizes, runs axe against WCAG 2.2 A and AA, and exercises sorting, search, alerts, thresholds, bay swapping, export, zoom, loss of connection and first-run pairing. Screenshots land in `inspection/`.
