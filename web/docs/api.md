# Server API

Implemented in `internal/server/console.go`. Everything except the first four rows needs a signed-in session; without one the answer is 401. Errors are `{ "error": text }`.

Base path `/api/v1`, JSON, times in epoch milliseconds, sizes and rates in bytes.

| Method | Path | Body or result |
| --- | --- | --- |
| GET | `/session` | `{ setup, user }`. `setup` is true until an administrator exists |
| POST | `/setup` | `{ code, user, password }` |
| POST | `/login` | `{ user, password }` |
| POST | `/logout` | |
| GET | `/fleet` | `FleetSnapshot` |
| POST | `/history` | `HistoryQuery` to `HistoryResult` |
| PUT | `/alerts/:id/acknowledged` | `{ on }` |
| PUT | `/alerts/:id/muted` | `{ until }`, `null` to unmute |
| PUT | `/limits/:class` | `Limits` |
| PUT | `/limit-overrides/:sensorId` | `Limits` or `null`. The id is `machine/sensor`, URL-encoded |
| PATCH | `/machines/:id` | Name, role, icon, group, bays, layout, maintenance |
| PATCH | `/machines/:id/disks/:diskId` | Label, bay |
| PATCH | `/settings` | Sampling, retention, notifications |
| POST | `/pairing` | `{ os }` to `PairingTicket`: install steps |
| GET | `/agent-package/:file` | Zip with the agent, its configuration and install scripts |
| POST | `/enrolment-key` | Replaces the key. Earlier packages then need approval |
| PUT | `/pairing/:id` | `{ approve }` |
| DELETE | `/machines/:id/credentials` | |

## Stream

Server-Sent Events at `/stream`. One JSON message each: `{ "type": …, "data": … }`.

| Type | Data |
| --- | --- |
| `snapshot` | `FleetSnapshot`, always first |
| `frame` | `TelemetryFrame`, changed values only |
| `machine` | Partial `Machine` with `id` |
| `machineAdded`, `machineRemoved` | `Machine`, or its id |
| `alerts` | The full alert list |
| `event` | `FleetEvent` |
| `pending` | Machines waiting for approval |

The server sends a frame at least every 5 seconds. After 12 silent seconds the console treats the link as lost. It reconnects with backoff.

## Rules the server must keep

- `null` means no measurement. Send `0` only for a measured zero.
- History may return fewer buckets than asked: never finer than what is stored.
- History buckets carry minimum, average and maximum. Averages alone hide spikes.
- A bucket without telemetry is `null` in all three.
- Set `usageAttributable: false` when used space cannot be pinned to one disk.
- `lastSeenAt` and `connectivity` come from the server, never from the browser clock.

## Agents

A separate TLS 1.3 listener (`internal/server/agents.go`). Types are in `internal/model`.

| Method | Path | |
| --- | --- | --- |
| POST | `/agent/v1/enrol` | 200 enrolled, 202 waiting for approval, 403 rejected, 409 identity in use |
| POST | `/agent/v1/report` | Readings, and the inventory when it changed. 401 means enrol again |
