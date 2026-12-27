// Command example receives HiTechCloud Status Page webhooks with echo.
//
//	HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Status Page account at https://<your host>/webhooks/status-page.
package main

import (
	"log"
	"net/http"

	statuspageweb "github.com/hitechcloudvn/hitechcloud-status-page-go-web"
	statuspageecho "github.com/hitechcloudvn/hitechcloud-status-page-go-web/echo"
	"github.com/labstack/echo/v5"
)

func main() {
	client, err := statuspageweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	e := echo.New()
	e.Use(statuspageecho.Client(client))
	e.POST("/webhooks/status-page", func(c *echo.Context) error {
		ev, _ := statuspageecho.Event(c)
		log.Printf("%s %v", ev.Type, ev.Data)
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}, statuspageecho.Webhook())
	log.Fatal(e.Start(":8080"))
}
