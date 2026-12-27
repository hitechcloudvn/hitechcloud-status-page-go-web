// Command example receives HiTechCloud Status Page webhooks with fiber.
//
//	HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Status Page account at https://<your host>/webhooks/status-page.
package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"
	statuspageweb "github.com/hitechcloudvn/hitechcloud-status-page-go-web"
	statuspagefiber "github.com/hitechcloudvn/hitechcloud-status-page-go-web/fiber"
)

func main() {
	client, err := statuspageweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	app := fiber.New()
	app.Use(statuspagefiber.Client(client))
	app.Post("/webhooks/status-page", statuspagefiber.Webhook(), func(c fiber.Ctx) error {
		e, _ := statuspagefiber.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
	})
	log.Fatal(app.Listen(":8080"))
}
