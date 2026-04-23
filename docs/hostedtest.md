# pingclaw-hostedtest

Interactive end-to-end test for a PingClaw server running on pingclaw.me (or any hosted deployment). Tests against the live production stack: PostgreSQL, Redis, Apple/Google OAuth. Unlike localtest, this does **not** start or manage the server.

## Quick start

```bash
cd pingclaw-tools

# First time — interactive setup wizard
go run ./cmd/pingclaw-hostedtest --setup

# Run the tests
go run ./cmd/pingclaw-hostedtest
```

The `--setup` wizard creates a `hostedtest.env` file with your configuration. The test loads it automatically on subsequent runs.

## Requirements

- Go 1.25+
- A phone with the PingClaw app signed in to the hosted service
- (Optional) PostgreSQL connection string for database verification
- (Optional) ngrok or Tailscale Funnel for webhook/OpenClaw tests

## Configuration

### Environment variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PINGCLAW_URL` | No | `https://pingclaw.me` | Base URL of the server to test |
| `PINGCLAW_DATABASE_URL` | No | — | PostgreSQL connection string for direct DB verification. If not set, database checks are skipped. |
| `PINGCLAW_TUNNEL_URL` | No | — | Public URL for receiving webhooks and OpenClaw hooks (e.g. ngrok). If not set, webhook/OpenClaw tests are skipped. |
| `PINGCLAW_WEBHOOK_PORT` | No | `19877` | Local port for the webhook/OpenClaw receiver |
| `PINGCLAW_OPENCLAW_PORT` | No | `19878` | (Unused — the combined receiver uses `PINGCLAW_WEBHOOK_PORT`) |

### Setup wizard

```bash
go run ./cmd/pingclaw-hostedtest --setup
```

Prompts for each variable, shows your public IP (for adding to database trusted sources), and writes `hostedtest.env`. The env file is loaded automatically — no need to source it.

## What it tests

### Phase 1 — Server health
Verifies the server is reachable and the public config endpoint responds.

### Phase 2 — Apple Sign-In
You sign in with Apple on the phone, generate a sign-in code, and enter it. The test exchanges the code for a web session and verifies auth.

### Phase 3 — Location sharing
You enable location sharing. Verifies location is stored and appears in the data export.

### Phase 4 — Dashboard operations
Generates an API key, verifies it reads location, and checks the MCP endpoint responds.

### Phase 5 — Share Now
You tap Share Now. Verifies the timestamp is recent.

### Phase 6 — Webhooks and OpenClaw (requires tunnel)
Starts a combined receiver on one port, registers a webhook and an OpenClaw gateway destination through the tunnel, tests delivery, then has you send a location update and verifies both receivers got payloads.

### Phase 7 — Integration activity tracking
Verifies `GET /pingclaw/integrations/status` returns activity timestamps.

### Phase 8 — Token rotation
Rotates the API key and pairing token, verifying old values are rejected.

### Phase 9 — Google Sign-In (optional)
Optionally tests Google sign-in by creating a separate account. You can skip by pressing Enter.

### Phase 10 — Disable location
You turn off location sharing. Verifies cached location is still readable.

### Phase 11 — Account deletion
Deletes the test account and verifies the token is rejected. If database access is configured, verifies the user is removed.

## Webhook testing with ngrok

```bash
# Terminal 1
ngrok http 19877

# Terminal 2
export PINGCLAW_TUNNEL_URL=https://xxxx.ngrok-free.app
go run ./cmd/pingclaw-hostedtest
```

The test starts a combined HTTP server that handles both webhook deliveries (`POST /location`) and OpenClaw hooks (`POST /hooks/pingclaw`) on the same port, so only one tunnel is needed.

## Database access

If `PINGCLAW_DATABASE_URL` is set, hostedtest runs additional verification queries:
- Confirms the user exists in `users`
- Confirms Apple/Google identity in `user_identities`
- Confirms webhook in `user_webhooks`
- Confirms user is removed after deletion

Your public IP must be in the database's trusted sources (shown by the setup wizard).

## Output

- Console: pass/fail/skip for each test step
- `hostedtest.log`: full API request/response log
