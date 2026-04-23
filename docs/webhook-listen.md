# pingclaw-webhook-listen

A minimal HTTP server that prints every incoming POST to stdout. Works as a receiver for both PingClaw webhooks and OpenClaw gateway hooks — it accepts any POST on any path and pretty-prints the JSON body.

## Quick start

```bash
cd pingclaw-tools

# Terminal 1 — start the listener
go run ./cmd/pingclaw-webhook-listen

# Terminal 2 — expose it via ngrok
ngrok http 19877

# Terminal 3 — register a webhook
export PINGCLAW_TOKEN=ak_your_api_key_here
curl -X PUT https://pingclaw.me/pingclaw/webhook \
  -H "Authorization: Bearer $PINGCLAW_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://xxxx.ngrok-free.dev/location","secret":"test"}'
```

Then open the PingClaw app and tap "Share location now." The delivery appears in Terminal 1.

## What it does

- Listens on port 19877 (configurable via `--port` or `PORT`)
- Accepts any POST to any path — works for both `/location` (webhooks) and `/hooks/pingclaw` (OpenClaw)
- Pretty-prints the JSON body with numbered events, timestamps, path, and bearer token preview
- Returns 200 to every request (so PingClaw considers delivery successful)
- Ignores non-POST requests with a one-line log
- No auth verification — accepts all requests (this is a debugging tool)

## Example output

```
Listening on :19877 — accepts any POST, any path

Waiting for POSTs...

─────────────────────────────────────────────
  #1  [14:23:07]  POST /location
  Bearer: d8a3f2b91c4e1f7a…
─────────────────────────────────────────────
  {
    "event": "location_update",
    "user_id": "usr_abc123",
    "timestamp": "2026-04-23T14:23:06Z",
    "server_time": "2026-04-23T14:23:07Z",
    "location": {
      "lat": 39.9312,
      "lng": -75.3610,
      "accuracy_metres": 5
    }
  }
─────────────────────────────────────────────

─────────────────────────────────────────────
  #2  [14:23:07]  POST /hooks/pingclaw
  Bearer: whsec_ea83e813cf…
─────────────────────────────────────────────
  {
    "text": "Location update: 39.9312, -75.3610 ±5m (gps)",
    "mode": "now"
  }
─────────────────────────────────────────────
```

## Options

| Option | Default | Description |
|--------|---------|-------------|
| `--port` | `19877` | Port to listen on |
| `PORT` env | `19877` | Port (flag takes priority) |

## Testing webhooks

```bash
go run ./cmd/pingclaw-webhook-listen
ngrok http 19877

export PINGCLAW_TOKEN=ak_your_key
curl -X PUT https://pingclaw.me/pingclaw/webhook \
  -H "Authorization: Bearer $PINGCLAW_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://xxxx.ngrok-free.dev/location","secret":"test"}'
```

## Testing OpenClaw gateway hooks

```bash
go run ./cmd/pingclaw-webhook-listen
ngrok http 19877

export PINGCLAW_TOKEN=ak_your_key
curl -X POST https://pingclaw.me/pingclaw/webhook/openclaw \
  -H "Authorization: Bearer $PINGCLAW_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"gateway_url":"https://xxxx.ngrok-free.dev","hook_token":"test","hook_path":"pingclaw","action":"wake"}'
```

## Testing both at once

Register both a webhook and an OpenClaw gateway pointing at the same listener. Location updates from the phone will produce two events per update — one on `/location` (webhook) and one on `/hooks/pingclaw` (OpenClaw).

## Notes

- JSON bodies are pretty-printed. Non-JSON bodies are printed as-is.
- The bearer token is truncated in the output (first 16 chars) for readability.
- Works with any PingClaw server — local (`--local` mode) or hosted (pingclaw.me).
- For hosted servers, you need a tunnel (ngrok, Tailscale Funnel) so the server can reach your machine.
