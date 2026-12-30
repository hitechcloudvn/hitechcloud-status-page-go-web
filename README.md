<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud Status Page for Go web: Verified HiTechCloud Status Page webhooks for net/http, Gin, Echo and Fiber"></p>

# HiTechCloud Status Page for Go web

**English** · [Tiếng Việt](README.vi.md)

Go middleware that receives webhooks from HiTechCloud Status Page. It checks the signature, parses the event and only then calls your handler, so you can post the incident to your chat with confidence in the sender. It also shares one SDK client between handlers. For Go services built with net/http, Gin, Echo v5 or Fiber v3; the root module needs Go 1.21 or newer.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud-status-page-go-web-en.pptx), [PDF](docs/presentation/hitechcloud-status-page-go-web-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="Incident webhooks in Go: Signature check; Parsed events; Four frameworks; Shared client; Clear failures; Settings from the environment"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Event happens → The middleware checks it → Handler runs → Bad requests stop"></p>

## Modules

[![CI](https://github.com/hitechcloudvn/hitechcloud-status-page-go-web/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-status-page-go-web/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Import path |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-status-page-go-web` (package `statuspageweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-status-page-go-web/gin` (package `statuspagegin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-status-page-go-web/echo` (package `statuspageecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-status-page-go-web/fiber` (package `statuspagefiber`) |

Built on [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core) and the Go client of the [HiTechCloud Status Page SDK](https://github.com/hitechcloudvn/hitechcloud-status-page-sdk). Each adapter is a separate module, so a net/http service does not download the other frameworks.

## Installation

```bash
go get github.com/hitechcloudvn/hitechcloud-status-page-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-status-page-go-web/gin@v0.1.0     # or /echo, /fiber
```

## Configuration

| Variable | Purpose |
| --- | --- |
| `HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET` | Webhook signing secret (required to receive webhooks; unset: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_STATUS_PAGE_URL` | API base URL (default `https://status-page.hitechcloud.vn`) |
| `HITECHCLOUD_STATUS_PAGE_KEY`, `HITECHCLOUD_STATUS_PAGE_SECRET` | API credentials for the shared client |
| `HITECHCLOUD_STATUS_PAGE_TIMEOUT`, `HITECHCLOUD_STATUS_PAGE_MAX_RETRIES` | Client timeout (seconds) and retries |

Reading a status page needs no key: leave `_KEY` and `_SECRET` empty.

## net/http

```go
client, err := statuspageweb.NewClientFromEnv()
mux.Handle("/webhooks/status-page", statuspageweb.Handler(func(w http.ResponseWriter, r *http.Request, e statuspageweb.Event) {
	switch e.Type {
	case "incident.created":
		// e.Data
	}
}))
handler := statuspageweb.ClientMiddleware(client)(mux) // statuspageweb.ClientFrom(r.Context())
```

## Gin, Echo, Fiber

```go
r.POST("/webhooks/status-page", statuspagegin.Webhook(), func(c *gin.Context) {
	e, _ := statuspagegin.Event(c)
})

e.POST("/webhooks/status-page", handler, statuspageecho.Webhook())        // statuspageecho.Event(c)

app.Post("/webhooks/status-page", statuspagefiber.Webhook(), handler)      // statuspagefiber.Event(c)
```

`Client(client)` / `ClientFrom(c)` share the SDK client in every adapter.

## Webhook verification

The middleware reads the raw body, checks the `X-HiTechCloud-Signature` header with the SDK's `VerifyWebhook` (`sha256_prefixed_body`) and only then calls the handler. Failures answer JSON `{"ok": false, "error": "...", "message": "..."}`:

| Status | `error` | When |
| --- | --- | --- |
| 401 | `invalid_signature` | missing header, bad signature or invalid JSON |
| 500 | `webhook_secret_not_configured` | `HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET` is not set |
| 413 | `invalid_body` | body larger than 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Documented events: `incident.created`, `incident.updated`, `incident.resolved`, `maintenance.scheduled`.
Use `statuspageweb.NewVerifier(secret)` with `MiddlewareWith`, `HandlerWith` or the adapters' `WebhookWith` to pass the secret yourself; set `Verifier.Tolerance` to change the timestamp window (negative disables it).

## Examples

```bash
HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=... go run ./example      # also echo/, fiber/
```

## Development

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Releases tag every module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Generated by hitechcloud-sdk-generator from the HiTechCloud Status Page manifest; do not edit by hand.

## License

MIT, see [LICENSE](LICENSE).

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
