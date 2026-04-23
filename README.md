# pingclaw-tools

Development and testing tools for [PingClaw](https://pingclaw.me). These are standalone utilities that live outside the server, iOS, and Android codebases.

## Tools

| Tool | Description | Doc |
|------|-------------|-----|
| **pingclaw-localtest** | Interactive E2E test suite for a PingClaw server in `--local` mode. Starts the server, pairs the app, and verifies every endpoint. | [docs/localtest.md](docs/localtest.md) |
| **pingclaw-hostedtest** | Interactive E2E test suite for a hosted PingClaw deployment (pingclaw.me). Tests against the live production stack. | [docs/hostedtest.md](docs/hostedtest.md) |
| **pingclaw-webhook-listen** | Prints every incoming POST to stdout. Works as a receiver for both PingClaw webhooks and OpenClaw gateway hooks. | [docs/webhook-listen.md](docs/webhook-listen.md) |

## Install

```bash
go install github.com/pingclaw-me/pingclaw-tools/cmd/pingclaw-localtest@latest
go install github.com/pingclaw-me/pingclaw-tools/cmd/pingclaw-hostedtest@latest
go install github.com/pingclaw-me/pingclaw-tools/cmd/pingclaw-webhook-listen@latest
```

Or run from source:

```bash
git clone https://github.com/pingclaw-me/pingclaw-tools
cd pingclaw-tools
go run ./cmd/pingclaw-webhook-listen
```

## Common workflows

### Verify webhook delivery against pingclaw.me

```bash
# Terminal 1
go run ./cmd/pingclaw-webhook-listen

# Terminal 2
ngrok http 19877

# Terminal 3
export PINGCLAW_TOKEN=ak_your_key
curl -X PUT https://pingclaw.me/pingclaw/webhook \
  -H "Authorization: Bearer $PINGCLAW_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://xxxx.ngrok-free.dev/location","secret":"test"}'
```

### Verify OpenClaw gateway delivery

```bash
# Terminal 1
go run ./cmd/pingclaw-webhook-listen

# Terminal 2
ngrok http 19877

# Terminal 3
export PINGCLAW_TOKEN=ak_your_key
curl -X POST https://pingclaw.me/pingclaw/webhook/openclaw \
  -H "Authorization: Bearer $PINGCLAW_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"gateway_url":"https://xxxx.ngrok-free.dev","hook_token":"test","hook_path":"pingclaw","action":"wake"}'
```

### Full E2E test of a local server

```bash
go run ./cmd/pingclaw-localtest
```

### Full E2E test of production

```bash
go run ./cmd/pingclaw-hostedtest --setup   # first time
go run ./cmd/pingclaw-hostedtest
```

## License

MIT — see [LICENSE](LICENSE).
