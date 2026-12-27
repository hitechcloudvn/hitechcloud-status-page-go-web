# HiTechCloud Status Page cho các framework web Go

[English](README.md)

Gói tích hợp Go cho webhook [HiTechCloud Status Page](https://developers.hitechcloud.vn/sdk) và [SDK Go HiTechCloud Status Page](https://github.com/hitechcloudvn/hitechcloud-status-page-sdk): middleware net/http ở module gốc, adapter Gin, Echo v5 và Fiber v3 ở các module con, xây trên [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core).

| Module | Đường dẫn import |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-status-page-go-web` (package `statuspageweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-status-page-go-web/gin` (package `statuspagegin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-status-page-go-web/echo` (package `statuspageecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-status-page-go-web/fiber` (package `statuspagefiber`) |

## Cài đặt

```bash
go get github.com/hitechcloudvn/hitechcloud-status-page-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-status-page-go-web/gin@v0.1.0     # hoặc /echo, /fiber
```

## Cấu hình

| Biến | Công dụng |
| --- | --- |
| `HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET` | Secret ký webhook (bắt buộc để nhận webhook; không đặt: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_STATUS_PAGE_URL` | Địa chỉ API (mặc định `https://status-page.hitechcloud.vn`) |
| `HITECHCLOUD_STATUS_PAGE_KEY`, `HITECHCLOUD_STATUS_PAGE_SECRET` | Thông tin xác thực API cho client dùng chung |
| `HITECHCLOUD_STATUS_PAGE_TIMEOUT`, `HITECHCLOUD_STATUS_PAGE_MAX_RETRIES` | Thời gian chờ (giây) và số lần thử lại của client |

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

`Client(client)` / `ClientFrom(c)` dùng chung client SDK trong mọi adapter.

## Xác minh webhook

Middleware đọc nguyên văn body, kiểm tra header `X-HiTechCloud-Signature` bằng `VerifyWebhook` của SDK (`sha256_prefixed_body`) rồi mới gọi handler. Khi lỗi trả JSON `{"ok": false, "error": "...", "message": "..."}`:

| Mã | `error` | Khi nào |
| --- | --- | --- |
| 401 | `invalid_signature` | thiếu header, sai chữ ký hoặc JSON không hợp lệ |
| 500 | `webhook_secret_not_configured` | chưa đặt `HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET` |
| 413 | `invalid_body` | body lớn hơn 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Các sự kiện được tài liệu hoá: `incident.created`, `incident.updated`, `incident.resolved`, `maintenance.scheduled`.
Dùng `statuspageweb.NewVerifier(secret)` với `MiddlewareWith`, `HandlerWith` hoặc `WebhookWith` của adapter để tự truyền secret; đặt `Verifier.Tolerance` để đổi khoảng thời gian chấp nhận (giá trị âm sẽ tắt kiểm tra).

## Ví dụ

```bash
HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=... go run ./example      # tương tự echo/, fiber/
```

## Phát triển

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Mỗi bản phát hành gắn tag cho mọi module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Sinh tự động bởi hitechcloud-sdk-generator từ manifest HiTechCloud Status Page; không sửa tay.

## Giấy phép

MIT, xem [LICENSE](LICENSE).
