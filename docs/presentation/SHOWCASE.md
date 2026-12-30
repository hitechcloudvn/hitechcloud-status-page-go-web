<p align="center"><img src="images/banner-en.png" alt="HiTechCloud Status Page for Go web"></p>

# HiTechCloud Status Page for Go web: showcase

**English** · [Tiếng Việt](SHOWCASE.vi.md) · [Back to README](../../README.md)

Verified HiTechCloud Status Page webhooks for net/http, Gin, Echo and Fiber.

Download: [PowerPoint](hitechcloud-status-page-go-web-en.pptx) · [PDF](hitechcloud-status-page-go-web-en.pdf)

## Trust the event, not the caller

| Before | With this project |
| --- | --- |
| The team hears about an incident from customers | A verified incident event triggers your own notification |
| Raw body, header and time checks are copied into every service | One middleware does them the same way in four frameworks |
| Adding a webhook package pulls in frameworks you do not use | Each adapter is its own module, net/http stays small |

## Incident webhooks in Go

<img src="images/features-en.png" alt="Signature check; Parsed events; Four frameworks; Shared client; Clear failures; Settings from the environment">

## The path of one delivery

<img src="images/flow-en.png" alt="Event happens → The middleware checks it → Handler runs → Bad requests stop">

## Modules and what they do

| Part | What it does |
| --- | --- |
| statuspageweb | net/http handler, middleware, verifier and client |
| statuspagegin | Adapter for Gin |
| statuspageecho | Adapter for Echo v5 |
| statuspagefiber | Adapter for Fiber v3 |
| hitechcloud-go-core | Shared base: configuration and webhook middleware |
| hitechcloud-status-page-sdk/go | API client and VerifyWebhook |
| examples/ | A runnable server for each framework |

## Receive the first event

1. Add the module for your framework
2. Set HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET
3. Mount the handler on your webhook path
4. Send a test delivery from the portal

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-status-page-go-web
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=...
go run ./examples/nethttp
```

## Before production

- **No timestamp in the signature.** Only the body is signed, so store the event ID and ignore deliveries you have already seen
- **Body limit of 2 MiB.** Larger requests are refused with 413; change it with hitechcloud.WithMaxBodyBytes
- **Version 0.1.** The API may still change between minor versions: pin the tag you tested

## Deck preview

[<img src="images/deck-en.png" alt="Deck preview">](hitechcloud-status-page-go-web-en.pdf)
