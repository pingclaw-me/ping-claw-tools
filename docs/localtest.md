# pingclaw-localtest

Interactive end-to-end test for a PingClaw server running in `--local` mode (SQLite, no Redis, no social auth). Starts the server, walks you through connecting the iOS or Android app, and verifies every API, database, webhook, and OpenClaw interaction.

## Quick start

```bash
cd pingclaw-tools
go run ./cmd/pingclaw-localtest
```

The tool handles everything: it cleans up any old database, starts the server on port 19876, prints a pairing token, and prompts you at each step.

## Requirements

- Go 1.25+
- The `pingclaw-server` source tree must be available — localtest runs `go run ./cmd/pingclaw-server` from the server directory
- A phone on the same Wi-Fi network with the PingClaw app installed

## What it tests

The test runs 12 phases with ~35 individual checks. Each phase builds on the previous one.

### Phase 1 — Server startup
Deletes any old `test_pingclaw.db`, starts the server with `--local --debug`, extracts the bootstrap pairing token from stdout, and verifies the user and token exist in SQLite.

### Phase 2 — App pairing
Prints your LAN IP and pairing token. You pair the app manually (Self-Hosted Server flow). Verifies `/pingclaw/auth/me` returns the user.

### Phase 3 — Location sharing
You enable location sharing in the app. Verifies `GET /pingclaw/location` returns coordinates and that the data export includes location.

### Phase 4 — Dashboard / web session
Generates a web code, exchanges it for a web session, generates an API key, and verifies all three token types work for their intended endpoints. Also checks MCP endpoint reachability and the public config endpoint.

### Phase 5 — Share Now
You tap "Share location now" in the app. Verifies the location timestamp is recent (within 2 minutes).

### Phase 6 — Webhook
Starts a local webhook receiver on port 19877, registers it with the server, verifies it in the database, tests the delivery endpoint, then has you send another location update and verifies the receiver got the payload.

### Phase 7 — OpenClaw gateway
Same pattern as webhooks: starts a receiver on port 19878, registers an OpenClaw gateway destination, tests verification delivery, sends a location update, and verifies both the OpenClaw receiver and the webhook receiver got payloads (concurrent delivery).

### Phase 8 — Integration activity tracking
Verifies `GET /pingclaw/integrations/status` returns an activity map with timestamps.

### Phase 9 — Validation and error handling
Sends malformed requests, invalid webhook URLs, and missing auth headers. Verifies the server rejects them correctly.

### Phase 10 — Token rotation and sign-out
Rotates the API key (verifies old key is rejected), rotates the pairing token (verifies old token is rejected), generates a new web session (verifies old session is revoked), and confirms web codes are single-use.

### Phase 11 — Disable location sharing
You turn off location sharing in the app. Verifies the cached location is still readable (24h TTL).

### Phase 12 — Delete account
Deletes the webhook, OpenClaw destination, and account. Verifies all database tables are empty and the token no longer authenticates.

## Ports

| Port  | Used for |
|-------|----------|
| 19876 | PingClaw server |
| 19877 | Webhook receiver |
| 19878 | OpenClaw hook receiver |

## Output

- Console: pass/fail for each test step
- `localtest.log`: full API request/response log for debugging failures

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `19876` | Server port (also set via constant in source) |
| `DATABASE_URL` | `test_pingclaw.db` | SQLite database path |
