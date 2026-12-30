<p align="center"><img src="images/banner-vi.png" alt="HiTechCloud Status Page cho Go web"></p>

# Showcase: HiTechCloud Status Page cho Go web

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Webhook HiTechCloud Status Page đã kiểm chữ ký cho net/http, Gin, Echo và Fiber.

Tải về: [PowerPoint](hitechcloud-status-page-go-web-vi.pptx) · [PDF](hitechcloud-status-page-go-web-vi.pdf)

## Tin vào chữ ký, không tin người gọi

| Trước đây | Với dự án này |
| --- | --- |
| Đội vận hành biết sự cố qua lời khách hàng | Sự kiện sự cố đã kiểm chữ ký kích hoạt thông báo của bạn |
| Đoạn kiểm thân thô, header và thời gian bị chép vào từng dịch vụ | Một middleware làm việc đó như nhau trong bốn framework |
| Thêm gói webhook là kéo theo framework không dùng tới | Mỗi adapter là một module riêng, bản net/http vẫn gọn |

## Webhook sự cố trong Go

<img src="images/features-vi.png" alt="Kiểm chữ ký; Sự kiện đã đọc; Bốn framework; Client dùng chung; Lỗi rõ ràng; Cấu hình từ biến môi trường">

## Đường đi của một webhook

<img src="images/flow-vi.png" alt="Có sự kiện → Middleware kiểm tra → Handler chạy → Yêu cầu sai bị chặn">

## Các module và nhiệm vụ

| Thành phần | Nhiệm vụ |
| --- | --- |
| statuspageweb | Handler, middleware, verifier và client cho net/http |
| statuspagegin | Adapter cho Gin |
| statuspageecho | Adapter cho Echo v5 |
| statuspagefiber | Adapter cho Fiber v3 |
| hitechcloud-go-core | Nền chung: cấu hình và middleware webhook |
| hitechcloud-status-page-sdk/go | Client API và VerifyWebhook |
| examples/ | Máy chủ mẫu chạy được cho từng framework |

## Nhận sự kiện đầu tiên

1. Thêm module cho framework bạn dùng
2. Đặt HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET
3. Gắn handler vào đường dẫn webhook
4. Gửi thử một webhook từ cổng quản lý

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-status-page-go-web
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=...
go run ./examples/nethttp
```

## Trước khi chạy thật

- **Chữ ký không có timestamp.** Chỉ phần thân được ký, hãy lưu mã sự kiện và bỏ qua lần gửi đã nhận
- **Giới hạn thân 2 MiB.** Yêu cầu lớn hơn bị từ chối với mã 413; đổi bằng hitechcloud.WithMaxBodyBytes
- **Phiên bản 0.1.** API còn có thể thay đổi giữa các bản nhỏ: hãy ghim đúng tag đã thử

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](hitechcloud-status-page-go-web-vi.pdf)
