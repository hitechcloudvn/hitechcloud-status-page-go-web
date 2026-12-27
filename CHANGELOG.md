# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [0.1.0] - 2026-12-27

### Added
- `Verifier` implementing `hitechcloud.Verifier[Event]` with the HiTechCloud Status Page Go SDK (`sha256_prefixed_body` signatures), secret from `HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET`.
- `Event` with type, id, data and the full payload.
- net/http: `Middleware`, `Handler`, `EventFrom`, `ClientMiddleware`, `ClientFrom`; configuration helpers `LoadConfig`, `ClientOptions`, `NewClientFromEnv`.
- Sub-modules `gin`, `echo` (Echo v5) and `fiber` (Fiber v3) with `Webhook`, `Event`, `Client`, `ClientFrom`.
